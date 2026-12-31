// Manager work DB MCP (docs/prd/agent-auth-pool.md AC-N6): a codex-manager session's
// SQLite database, served by the loopback k3s-mcp-proxy sidecar from the
// database directory of the session's slot PVC. The workload container never
// mounts that directory; it reaches the database only through this endpoint,
// which the managed config.toml registers as the `db` MCP server.
//
// The versioned work records are the whole surface a chat session gets. Raw SQL
// is a debug tool: it is neither listed nor callable unless the deployment
// opts the sidecar in with MANAGER_WORK_DB_RAW_SQL=debug, and even then only by the
// lane a person talks to — never a paired manager's monitor lane.
package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const (
	// Keep in sync with control-plane/internal/adapter/k8s (ManagerWorkDBDirEnvVar,
	// ManagerWorkDBMCPURLEnvVar, managerWorkDBMCPPath).
	managerWorkDBDirEnv    = "MANAGER_WORK_DB_DIR"
	managerWorkDBMCPURLEnv = "MANAGER_WORK_DB_MCP_URL"
	managerWorkDBRawSQLEnv = "MANAGER_WORK_DB_RAW_SQL"
	managerWorkDBMCPPath   = "/manager-work-db/mcp"
	// managerWorkDBLanePathPrefix is where a manager's two lanes reach the same
	// database as themselves: <prefix>/<role>/<incarnation> (AC-N11). The role
	// is in the address rather than in an argument because the address is in the
	// lane's own managed config.toml, which the platform rewrites on every boot
	// and the model can neither read nor change — and because the only way the
	// model reaches this sidecar at all is a server that config registered.
	// So a parent lane cannot call as the monitor: it has no address to call.
	managerWorkDBLanePathPrefix = managerWorkDBMCPPath + "/lane"

	// managerWorkDBRawSQLDebug is the only value that turns raw SQL on. A spelling
	// the operator meant as "on" (true, 1, yes) is refused rather than read as
	// off, so a debug session never starts without the tools it was given.
	managerWorkDBRawSQLDebug = "debug"

	managerWorkDBFileName      = "manager-work.db"
	managerWorkDBMCPServerName = "session-platform-manager-work-db"
	// previousManagerWorkDBFileName is the name a slot's database had before
	// the manager work DB rename. Slots written by an earlier image still hold
	// it; without adopting it a recreated chat would open an empty database.
	previousManagerWorkDBFileName = "session.db"

	// managerWorkDBMaxRows bounds one raw_query result; a larger result says it
	// was truncated rather than flooding the conversation.
	managerWorkDBMaxRows = 1000
	// managerWorkDBMaxResultBytes bounds the encoded rows for the same reason.
	managerWorkDBMaxResultBytes = 1 << 20
	// managerWorkDBCallTimeout bounds one statement, busy waits included.
	managerWorkDBCallTimeout = 30 * time.Second
)

// managerWorkDB opens the database on first use and again after a failed open, so
// a directory that was not ready when the sidecar started costs a tool error,
// not the sidecar (which also carries the K3s MCP).
type managerWorkDB struct {
	resume           *parentCoordinator
	directChanged    chan struct{}
	directEndpoint   string
	workerEndpoint   string
	gitHubAPI        string
	reclaimURL       string
	reclaimTokenFile string
	path             string
	// rawSQL is the debug opt-in: false leaves raw_query and raw_exec out of
	// tools/list and refuses them in tools/call. The record tools do not read
	// it — their statements are this type's methods, not model-supplied SQL.
	rawSQL bool
	logger *slog.Logger
	// monitorLane is the lane this sidecar hands the parent's requests to
	// (session_work_lane.go). Nil for a pod that does not run the pair, and
	// nil is not a degraded mode — it is a sidecar with no second lane to hand
	// anything to, which is what every unpaired manager is.
	monitorLane *monitorLaneClient
	answers     answerFollow
	turnEnds    turnEnds
	// monitorOn says the monitor lane has a schedule. Set before the result
	// loop starts.
	monitorOn   func() bool
	parentAgent *agentLoopbackClient
	// maintenance is the operator's roster-retirement path. It is built with
	// the handler rather than on demand so one slot has exactly one of it, and
	// it is reachable only over loopback and never as an MCP tool
	// (session_work_round_maintenance.go).
	maintenance *workRoundMaintenance

	mu sync.Mutex
	db *sql.DB
}

func newManagerWorkDB(dir string, rawSQL bool, logger *slog.Logger) (*managerWorkDB, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" || !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("%s must be an absolute path", managerWorkDBDirEnv)
	}
	if logger == nil {
		logger = slog.Default()
	}
	db := &managerWorkDB{
		path:   filepath.Join(filepath.Clean(dir), managerWorkDBFileName),
		rawSQL: rawSQL,
		logger: logger,
	}
	db.maintenance = newWorkRoundMaintenance(db)
	return db, nil
}

// handle returns the open database. journal_mode stays DELETE: the slot lives
// on NFS (EFS) in production, where WAL's shared memory does not work, and the
// sidecar is the only process that opens the file.
func (s *managerWorkDB) handle(ctx context.Context) (*sql.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.db, nil
	}
	if info, err := os.Stat(filepath.Dir(s.path)); err != nil {
		return nil, fmt.Errorf("manager work database directory: %w", err)
	} else if !info.IsDir() {
		return nil, fmt.Errorf("manager work database directory %s is not a directory", filepath.Dir(s.path))
	}
	if err := adoptPreviousManagerWorkDBFile(s.path, s.logger); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+s.path+
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("open manager work database: %w", err)
	}
	s.db = db
	s.logger.Info("manager work database open", "path", s.path)
	return db, nil
}

// adoptPreviousManagerWorkDBFile renames a slot's database from its previous
// file name to path when only the previous one exists. The hot journal moves
// first: SQLite finds it by the database's name, and a database renamed without
// its journal would lose the rollback of an interrupted transaction. A crash
// between the two renames is finished by the next open.
func adoptPreviousManagerWorkDBFile(path string, logger *slog.Logger) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("manager work database: %w", err)
	}
	previous := filepath.Join(filepath.Dir(path), previousManagerWorkDBFileName)
	if _, err := os.Stat(previous); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("previous manager work database: %w", err)
	}
	if err := os.Rename(previous+"-journal", path+"-journal"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("adopt previous manager work database journal: %w", err)
	}
	if err := os.Rename(previous, path); err != nil {
		return fmt.Errorf("adopt previous manager work database: %w", err)
	}
	logger.Info("manager work database adopted from previous file name", "from", previous, "to", path)
	return nil
}

func (s *managerWorkDB) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

type managerWorkDBStatement struct {
	SQL    string `json:"sql"`
	Params []any  `json:"params"`
}

type managerWorkDBQueryResult struct {
	Columns   []string `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated,omitempty"`
}

type managerWorkDBExecResult struct {
	RowsAffected int64 `json:"rowsAffected"`
	LastInsertID int64 `json:"lastInsertId"`
}

func (s *managerWorkDB) query(ctx context.Context, stmt managerWorkDBStatement) (managerWorkDBQueryResult, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return managerWorkDBQueryResult{}, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return managerWorkDBQueryResult{}, err
	}
	defer conn.Close()
	defer conn.ExecContext(context.Background(), "ROLLBACK")
	rows, err := conn.QueryContext(ctx, stmt.SQL, stmt.Params...)
	if err != nil {
		return managerWorkDBQueryResult{}, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return managerWorkDBQueryResult{}, err
	}
	result := managerWorkDBQueryResult{Columns: columns, Rows: [][]any{}}
	size := 0
	for rows.Next() {
		if len(result.Rows) == managerWorkDBMaxRows || size > managerWorkDBMaxResultBytes {
			result.Truncated = true
			break
		}
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return managerWorkDBQueryResult{}, err
		}
		for i, v := range values {
			values[i] = managerWorkDBValue(v)
		}
		if encoded, err := json.Marshal(values); err == nil {
			size += len(encoded)
		}
		result.Rows = append(result.Rows, values)
	}
	return result, rows.Err()
}

func (s *managerWorkDB) exec(ctx context.Context, stmt managerWorkDBStatement) (managerWorkDBExecResult, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return managerWorkDBExecResult{}, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return managerWorkDBExecResult{}, err
	}
	defer conn.Close()
	defer conn.ExecContext(context.Background(), "ROLLBACK")
	res, err := conn.ExecContext(ctx, stmt.SQL, stmt.Params...)
	if err != nil {
		return managerWorkDBExecResult{}, err
	}
	// SQLite answers both; an error here would only mean a driver that does
	// not, which is reported as zero rather than failing a statement that ran.
	affected, _ := res.RowsAffected()
	lastID, _ := res.LastInsertId()
	return managerWorkDBExecResult{RowsAffected: affected, LastInsertID: lastID}, nil
}

// managerWorkDBValue makes a scanned value JSON-safe: text stays text, a blob
// that is not UTF-8 becomes {"base64": ...}, and a time is RFC 3339.
func managerWorkDBValue(v any) any {
	switch t := v.(type) {
	case []byte:
		if utf8.Valid(t) {
			return string(t)
		}
		return map[string]string{"base64": base64.StdEncoding.EncodeToString(t)}
	case time.Time:
		return t.UTC().Format(time.RFC3339Nano)
	default:
		return v
	}
}

// managerWorkDBToolDefinitions lists the work records, and the raw SQL pair only
// for a sidecar opted into debug: a tool the model cannot see is one it cannot
// be talked into using.
//
// The same principle decides what a manager lane is shown. A parent lane reads
// the work records and does not write them (AC-N11), so the writes are not in
// its list at all — being told "that is not yours" on every attempt would be a
// worse way to learn a rule than never being offered it. The guard behind the
// list stays, for a client holding an older one.
func managerWorkDBToolDefinitions(rawSQL bool, caller workCaller) []map[string]any {
	if !rawSQLOffered(rawSQL, caller) {
		return laneToolDefinitions(caller.lane)
	}
	statement := func(what string) map[string]any {
		return map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sql": map[string]any{"type": "string", "description": what},
				"params": map[string]any{
					"type":        "array",
					"description": "Values bound to the statement's ? placeholders, in order.",
					"items":       map[string]any{},
				},
			},
			"required":             []string{"sql"},
			"additionalProperties": false,
		}
	}
	return append([]map[string]any{
		{
			"name": "raw_query",
			"description": fmt.Sprintf("Debug tool (this sidecar is opted in with %s=%s). Run one SQL statement on this session's SQLite database "+
				"and return its columns and rows (at most %d rows): SELECT and other statements that return rows.",
				managerWorkDBRawSQLEnv, managerWorkDBRawSQLDebug, managerWorkDBMaxRows),
			"inputSchema": statement("The SQLite statement to run."),
		},
		{
			"name": "raw_exec",
			"description": "Debug tool. Run SQL that changes this session's SQLite database (CREATE, INSERT, UPDATE, DELETE, ...) and " +
				"return the rows affected and the last insert rowid. These are SQLite connection counters, NOT committed change totals (DDL/ROLLBACK can retain old values). Without params, several statements separated by ; run in order. Open transactions are rolled back at call end, so a transaction begins and commits within one call.",
			"inputSchema": statement("The SQLite statement or statements to run."),
		},
	}, laneToolDefinitions(caller.lane)...)
}

// rawSQLOffered is whether one caller gets the raw SQL pair: only on a sidecar
// opted into debug, and only for the lane a person talks to — a paired
// manager's parent, or a manager running a single lane. The monitor never gets
// it. It owns writing the work records (AC-N11), and a debug statement is a way
// to write them past every guard those writes carry; the person debugging is in
// the parent's conversation, so that is where the tool belongs.
func rawSQLOffered(rawSQL bool, caller workCaller) bool {
	return rawSQL && caller.lane != laneMonitor
}

// laneToolDefinitions is the work surface one lane is offered: everything for a
// manager that runs a single lane or for the monitor that owns the records, and
// for the parent that does not — the reads, the relay, the selection, and the
// five writes a selection unlocks.
//
// Those five are listed for the parent even though it may not call them on an
// unselected task, and that is deliberate. This list does not read the
// selection (toolDefinitions below), so it cannot tell which task is selected
// right now; a list that hid them would hide them from the lane that is *supposed*
// to use them the moment a person asks for one task to be carried here. The
// boundary is where it has always been — the guard — and the refusal says
// exactly which call takes the selection (session_work_direct.go).
//
// What stays out is the part no selection moves: deleting a task and
// the cancellation one-off (isLaneOnlyLedgerWrite).
func laneToolDefinitions(lane string) []map[string]any {
	all := workToolDefinitions(lane)
	if lane != laneParent {
		return all
	}
	offered := make([]map[string]any, 0, len(all))
	for _, definition := range all {
		if name, _ := definition["name"].(string); isLaneOnlyLedgerWrite(name) {
			continue
		}
		offered = append(offered, definition)
	}
	return offered
}

// toolDefinitions is what this sidecar's tools/list answers.
//
// What depends on the database is the calls a slot has outlived. The generic
// bookkeeping pair is left out once that bookkeeping has been retired, where
// the only answer to either call is a refusal (session_work_book_retired.go). A
// model shown the pair calls it — the monitor spent a request on nearly every
// review answer learning it was over. The cancellation one-off goes with it,
// because the bookkeeping is the only thing it reads, and the reservation
// ledger's read is left out where that ledger is empty, because nothing adds to
// it any more (session_work_round.go). Everything else is the same surface
// everywhere, and a sidecar whose volume is not ready yet answers the whole
// list, not a shorter one that looks like a deployment without these tools.
//
// The refusals stay in place for a client holding an older list: it is told what
// to call instead (session_work.go), because a list is a hint and a guard is a
// guarantee.
func (s *managerWorkDB) toolDefinitions(ctx context.Context, caller workCaller) []map[string]any {
	defs := managerWorkDBToolDefinitions(s.rawSQL, caller)
	var outlived []any
	if s.bookkeepingRetired(ctx) {
		outlived = append(outlived, taskBookGetTool, taskBookPutTool, taskCancelBackfillTool)
	}
	if caller.lane == laneMonitor && s.roundLedgerEmpty(ctx) {
		outlived = append(outlived, roundInspect)
	}
	defs = slices.DeleteFunc(defs, func(definition map[string]any) bool {
		return slices.Contains(outlived, definition["name"])
	})
	defs = append(defs, gitHubReadDefinitions()...)
	if s.canResume(ctx, caller) {
		defs = append(defs, resumeDefinition())
	}
	if s.canReclaim(ctx, caller) {
		defs = append(defs, monitorReclaimDefinition())
	}
	if s.parentAgent != nil && caller.lane != laneMonitor {
		defs = append(defs, parentReplyDefinition(), chatAnswerDefinition())
	}
	if s.servesParentChecks() {
		defs = append(defs, parentCheckDefinitions(caller.lane)...)
	}
	return defs
}

// callTool runs one tool. A statement that fails is a tool result with
// isError, so the model sees SQLite's message; only a malformed call is a
// JSON-RPC error.
func (s *managerWorkDB) callTool(ctx context.Context, caller workCaller, params json.RawMessage) (any, *jsonRPCError) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil || call.Name == "" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "tools/call needs a name and arguments"}
	}
	// The lane is checked before the arguments, like the raw SQL opt-in below: a
	// parent lane writing the records has to learn which lane owns them, not
	// that the record it sent was malformed. This is the guard behind the list —
	// it answers a client holding a list from before the pair, and it is what
	// makes the role an enforced boundary rather than a filtered menu.
	//
	// It covers the calls no selection moves. The five a selection does move are
	// refused one layer in, in the write's own transaction, because the answer
	// depends on which task the call names and on a row that could change
	// between reading it here and writing there (session_work_direct.go,
	// checkDirectWrite). A parent on an unselected task gets a refusal that
	// names task_direct_claim either way; what differs is only that the second one
	// could not have been given without looking at the arguments.
	if caller.lane == laneParent && isLaneOnlyLedgerWrite(call.Name) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" is the monitor lane's to call, and a selection does not move it: this manager's parent lane reads the work records, " +
			"creates planned tasks, writes the one task a person selected for it (" + directClaimTool + "), and never makes this call. " +
			"Hand the request to the monitor with " + laneAskTool + " and read what came of it with " + laneAnswerTool}
	}
	// Taking and handing back a selection are the parent's own: the monitor is
	// the lane a selection takes a task *away* from, and a manager running a
	// single lane has no other lane to take it from. Both learn that rather
	// than having their arguments read.
	//
	// A single lane is refused all three, the read included. The other two
	// lanes each have a reason to read it — the parent to find the selection it
	// lost track of, the monitor to know which task to skip — but a lane that
	// writes every record has nothing to learn from an answer that can only
	// ever be "nothing is held", and answering it would offer a boundary this
	// manager does not have (directToolDefinitions offers it nothing either).
	if isDirectTool(call.Name) && caller.lane == "" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" moves one task's records from a monitor lane to a parent lane; this manager work database is serving a single lane, " +
			"which already writes every record, so there is nothing for a selection to move"}
	}
	if directMutates(call.Name) && caller.lane != laneParent {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" is the parent lane's: a person selects one task to be carried through the conversation they are in, " +
			"and you are the monitor. Read " + directGetTool + " to see which task that is and leave it alone this round."}
	}
	// The handover's own refusals are specific for the same reason — a caller
	// that cannot use these tools has to learn which lane they belong to, not
	// that its arguments were wrong (session_work_lane.go).
	if call.Name == resumeTool {
		return s.callResume(ctx, caller, call.Arguments)
	}
	if call.Name == monitorReclaimTool {
		return s.callMonitorReclaim(ctx, caller, call.Arguments)
	}
	if isLaneHandoverTool(call.Name) {
		return s.callLaneHandover(ctx, caller, call.Name, call.Arguments)
	}
	if call.Name == parentReplyTool && s.parentAgent != nil {
		return s.directReplyContext(ctx, caller, call.Arguments)
	}
	if isParentCheckTool(call.Name) {
		return s.callParentCheck(ctx, caller, call.Name, call.Arguments)
	}
	if call.Name == chatAnswerTool && s.parentAgent != nil {
		return s.callChatAnswer(ctx, caller, call.Arguments)
	}
	if isGitHubReadTool(call.Name) {
		return s.callGitHubRead(ctx, call.Name, call.Arguments)
	}
	if isWorkTool(call.Name) {
		return s.callWork(ctx, caller, call.Name, call.Arguments)
	}
	// A name this image removed is answered with the call that does the job
	// instead. The ledger tools, the migration, the rollback export and now the
	// retirement with its snapshot tools are gone (AC-N10), and a parent that
	// still holds an older tools/list learns the successor rather than "unknown
	// tool" (session_work.go).
	if successor := workRemovedToolSuccessor(call.Name); successor != "" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" is not a tool on this slot any more; use " + successor}
	}
	// The name is checked before the arguments: a raw call on a sidecar that is
	// not opted in has to say so, not fail on the SQL it was never going to run.
	if call.Name != "raw_query" && call.Name != "raw_exec" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "unknown tool " + call.Name}
	}
	if !s.rawSQL {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" is off: this manager work database offers the work record tools, and raw SQL only where the sidecar has " +
			managerWorkDBRawSQLEnv + "=" + managerWorkDBRawSQLDebug}
	}
	if !rawSQLOffered(s.rawSQL, caller) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: call.Name +
			" is the parent lane's debug tool: raw SQL is offered only to the lane a person talks to, never to the monitor. " +
			"Read and write the work records with their own tools"}
	}
	var stmt managerWorkDBStatement
	if len(call.Arguments) > 0 {
		decoder := json.NewDecoder(strings.NewReader(string(call.Arguments)))
		decoder.DisallowUnknownFields()
		decoder.UseNumber()
		if err := decoder.Decode(&stmt); err != nil {
			return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "arguments must be {sql, params?}: " + err.Error()}
		}
	}
	if strings.TrimSpace(stmt.SQL) == "" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "sql must not be empty"}
	}
	stmt.Params = managerWorkDBParams(stmt.Params)
	ctx, cancel := context.WithTimeout(ctx, managerWorkDBCallTimeout)
	defer cancel()
	var (
		result any
		err    error
	)
	if call.Name == "raw_query" {
		result, err = s.query(ctx, stmt)
	} else {
		result, err = s.exec(ctx, stmt)
	}
	if err != nil {
		s.logger.Info("manager work database statement failed", "tool", call.Name, "err", err)
		return managerWorkDBToolResult(map[string]string{"error": err.Error()}, true), nil
	}
	return managerWorkDBToolResult(result, false), nil
}

// managerWorkDBParams turns decoded JSON numbers into int64 where they are whole,
// so an integer parameter binds as an INTEGER rather than a REAL.
func managerWorkDBParams(params []any) []any {
	out := make([]any, len(params))
	for i, p := range params {
		switch v := p.(type) {
		case json.Number:
			if n, err := v.Int64(); err == nil {
				out[i] = n
			} else if f, err := v.Float64(); err == nil {
				out[i] = f
			} else {
				out[i] = v.String()
			}
		case nil, string, bool:
			out[i] = v
		default:
			// Arrays and objects have no SQLite type; they bind as their JSON
			// text, which SQLite's json functions read.
			encoded, _ := json.Marshal(v)
			out[i] = string(encoded)
		}
	}
	return out
}

func managerWorkDBToolResult(payload any, isError bool) map[string]any {
	encoded, err := json.Marshal(payload)
	if err != nil {
		encoded = []byte(`{"error":"result could not be encoded"}`)
		isError = true
	}
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(encoded)}},
		"isError": isError,
	}
}

// serveMCP is the MCP endpoint: the same JSON-RPC-over-POST shape as
// the session MCP (session_mcp.go). caller is which lane of the manager this
// address belongs to, decided by the path and not by anything in the request.
func (s *managerWorkDB) serveMCP(w http.ResponseWriter, r *http.Request, caller workCaller) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "manager work DB MCP accepts POST", http.StatusMethodNotAllowed)
		return
	}
	var req jsonRPCRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSessionMCPRequestBytes)).Decode(&req); err != nil {
		writeJSONRPCError(w, nil, jsonRPCParseError, "malformed JSON-RPC request")
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		writeJSONRPCError(w, req.ID, jsonRPCInvalidRequest, "not a JSON-RPC 2.0 request")
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if (caller.lane == laneMonitor || caller.lane == laneParent) && s.reclaimURL != "" {
		r = r.WithContext(context.WithValue(r.Context(), monitorProofKey{}, r.Header.Get("Authorization")))
	}
	switch req.Method {
	case "initialize":
		writeJSONRPCResult(w, req.ID, map[string]any{
			"protocolVersion": sessionMCPProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": managerWorkDBMCPServerName, "version": sessionMCPServerVersion},
		})
	case "tools/list":
		writeJSONRPCResult(w, req.ID, map[string]any{"tools": s.toolDefinitions(r.Context(), caller)})
	case "tools/call":
		result, rpcErr := s.callTool(r.Context(), caller, req.Params)
		if rpcErr != nil {
			writeJSONRPCError(w, req.ID, rpcErr.Code, rpcErr.Message)
			return
		}
		writeJSONRPCResult(w, req.ID, result)
	case "ping":
		writeJSONRPCResult(w, req.ID, map[string]any{})
	default:
		writeJSONRPCError(w, req.ID, jsonRPCMethodNotFound, "manager work DB MCP does not implement "+req.Method)
	}
}

// withManagerWorkDBMCP puts the database endpoints in front of the K3s MCP proxy:
// the session's own `db` MCP, and the work record views the control plane reads
// (session_work_http.go). Every path is matched exactly and none is the K3s
// MCP's, so every other request still reaches the proxy and its deny filter
// unchanged.
func withManagerWorkDBMCP(proxy http.Handler, db *managerWorkDB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if caller, ok, bad := managerWorkDBLaneCaller(r.URL.Path); ok {
			if bad != "" {
				http.Error(w, bad, http.StatusNotFound)
				return
			}
			db.serveMCP(w, r, caller)
			return
		}
		// The operator's maintenance path, by prefix: it has verbs and a run id
		// under it. A model cannot reach it — it is on no tools/list — and it
		// is on the loopback listener only, so the way in is an exec into this
		// pod (session_work_round_maintenance.go).
		if strings.HasPrefix(r.URL.Path, managerWorkDBBookMaintenancePath) {
			newWorkBookMaintenance(db).serve(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, managerWorkDBMaintenancePath) {
			if db.maintenance == nil {
				http.Error(w, "this slot serves no maintenance path", http.StatusNotFound)
				return
			}
			db.maintenance.serve(w, r)
			return
		}
		switch r.URL.Path {
		case managerWorkDBMCPPath:
			// The address a manager with one lane registers. It keeps the whole
			// surface: there is no other lane for the records to belong to, so
			// narrowing it would take writes away from the only caller there is.
			db.serveMCP(w, r, workCaller{})
		case managerWorkDBReviewAnswersPath:
			db.serveReviewAnswers(w, r)
		case managerWorkDBWorkTasksPath:
			db.serveWorkTasks(w, r)
		case managerWorkDBWorkTurnsPath:
			db.serveWorkTurns(w, r)
		case managerWorkDBWorkMonitorPath:
			db.serveWorkMonitor(w, r)
		default:
			proxy.ServeHTTP(w, r)
		}
	})
}

// managerWorkDBLaneCaller reads a lane address under this prefix
// (laneCallerFromPath, manager_lane.go), so a path that is not one of this
// prefix's is left to the routes beside it and a malformed one under it is
// refused by name rather than falling through to the K3s MCP proxy.
//
// The incarnation has the id shape every record here uses, and it is not a
// secret: what it proves is only that a caller presenting a different one is a
// different run of that lane, which is what makes a claim left behind by a lane
// that is gone recoverable exactly once.
func managerWorkDBLaneCaller(path string) (caller workCaller, underPrefix bool, refusal string) {
	return laneCallerFromPath(managerWorkDBLanePathPrefix, path)
}

func managerWorkDBLaneMCPPath(lane, incarnation string) string {
	return laneMCPPath(managerWorkDBLanePathPrefix, lane, incarnation)
}

// errManagerWorkDBMCPURL is a MANAGER_WORK_DB_MCP_URL the workload agent will not
// register: the database is the sidecar's, so only a loopback address is one.
var errManagerWorkDBMCPURL = errors.New(managerWorkDBMCPURLEnv + " must be an http URL on 127.0.0.1")

func managerWorkDBMCPURLFromEnv() (string, error) {
	raw := strings.TrimSpace(os.Getenv(managerWorkDBMCPURLEnv))
	if raw == "" {
		return "", nil
	}
	if !strings.HasPrefix(raw, "http://127.0.0.1:") {
		return "", errManagerWorkDBMCPURL
	}
	return raw, nil
}

// managerWorkDBRawSQLFromEnv reads the debug opt-in. Unset is off; any value other
// than the one that means debug is an error, because a typo that silently
// served the record tools alone would look like raw SQL had been removed.
func managerWorkDBRawSQLFromEnv() (bool, error) {
	switch raw := strings.TrimSpace(os.Getenv(managerWorkDBRawSQLEnv)); raw {
	case "":
		return false, nil
	case managerWorkDBRawSQLDebug:
		return true, nil
	default:
		return false, fmt.Errorf("%s must be unset or %q, not %q", managerWorkDBRawSQLEnv, managerWorkDBRawSQLDebug, raw)
	}
}
