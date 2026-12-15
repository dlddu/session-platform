package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// managerWorkDBCall posts one JSON-RPC request to the handler and returns the
// decoded response.
func managerWorkDBCall(t *testing.T, h http.Handler, method string, params any) jsonRPCResponse {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, managerWorkDBMCPPath, bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: HTTP %d %s", method, rec.Code, rec.Body.String())
	}
	var resp jsonRPCResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	return resp
}

// managerWorkDBTool calls a tool and returns its decoded text payload and isError.
func managerWorkDBTool(t *testing.T, h http.Handler, name, sql string, params ...any) (map[string]any, bool) {
	t.Helper()
	args := map[string]any{"sql": sql}
	if params != nil {
		args["params"] = params
	}
	resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": name, "arguments": args})
	if resp.Error != nil {
		t.Fatalf("%s %q: JSON-RPC error %+v", name, sql, resp.Error)
	}
	result := resp.Result.(map[string]any)
	content := result["content"].([]any)[0].(map[string]any)
	var payload map[string]any
	if err := json.Unmarshal([]byte(content["text"].(string)), &payload); err != nil {
		t.Fatal(err)
	}
	return payload, result["isError"].(bool)
}

// newTestManagerWorkDB builds the default sidecar: the ledger alone, raw SQL off.
func newTestManagerWorkDB(t *testing.T) (*managerWorkDB, http.Handler) {
	t.Helper()
	return newTestManagerWorkDBWithRawSQL(t, false)
}

// newTestManagerWorkDBWithRawSQL builds the debug sidecar (MANAGER_WORK_DB_RAW_SQL=debug).
func newTestManagerWorkDBWithRawSQL(t *testing.T, rawSQL bool) (*managerWorkDB, http.Handler) {
	t.Helper()
	db, err := newManagerWorkDB(t.TempDir(), rawSQL, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// Most of these tests are about a slot that already exists, and an existing
	// slot still carries the retired bookkeeping until its owner converts it.
	// The live schema does not build that table any more, so it is built here —
	// which also means a test for a converted slot says so by dropping it, and
	// the production path's own behaviour is pinned separately
	// (TestAFreshSlotNeverBuildsTheRetiredBookkeeping).
	unmigratedSlot(t, db)
	return db, managerWorkDBLaneHandler(db, workCaller{})
}

// managerWorkDBLaneHandler serves one lane's address. workCaller{} is the manager
// that runs a single lane, which is what every slot before the pair registers.
func managerWorkDBLaneHandler(db *managerWorkDB, caller workCaller) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		db.serveMCP(w, r, caller)
	})
}

// workToolNames is the whole surface, and now the same one for every slot this
// image serves (AC-N10). Nothing the transition needed is in this image: the
// ledger tools, the migration, the rollback export, the retirement, its
// snapshot pair and the state report they were read through are all gone, and
// none is re-offered under another name. A call to one of those names is
// answered with what is true instead rather than being listed.
//
// The order says what each group is: the agreed records first, then the
// parent's own bookkeeping beside a task, then its monitoring loops, then the
// three review calls for the one status a person's judgement owns
// (session_work_review.go, AC-N13), and last the one-off that writes the
// cancelled status onto tasks whose cancellation only that bookkeeping
// recorded (session_work_cancel.go, AC-N12).
const workToolNames = "task_get,task_list,task_put,task_delete," +
	"turn_append,turn_patch,turn_list,turn_dispatch,turn_collect," +
	"task_book_get,task_book_put,task_completion_verdict_put," +
	"monitor_get,monitor_list,monitor_put,monitor_delete," +
	"task_review_open,task_review_resume,task_review_complete," +
	"task_cancel_backfill"

// managerWorkDBToolNames is what the model is offered by one sidecar.
func managerWorkDBToolNames(t *testing.T, h http.Handler) []string {
	t.Helper()
	list := managerWorkDBCall(t, h, "tools/list", map[string]any{})
	var names []string
	for _, tool := range list.Result.(map[string]any)["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	return names
}

// AC-N6: raw SQL is neither listed nor callable without the debug opt-in; the
// ledger is the whole surface a chat session gets.
func TestManagerWorkDBMCP_RawSQLIsDebugOnly(t *testing.T) {
	_, h := newTestManagerWorkDB(t)
	if names := managerWorkDBToolNames(t, h); strings.Join(names, ",") != workToolNames {
		t.Fatalf("tools = %v, want the work records alone", names)
	}
	for _, name := range []string{"raw_query", "raw_exec"} {
		resp := managerWorkDBCall(t, h, "tools/call", map[string]any{
			"name": name, "arguments": map[string]any{"sql": "SELECT 1"},
		})
		if resp.Error == nil || resp.Error.Code != jsonRPCInvalidParams || !strings.Contains(resp.Error.Message, managerWorkDBRawSQLEnv) {
			t.Fatalf("%s = %+v, want a refusal naming the opt-in", name, resp.Error)
		}
	}
	// A raw call carrying no arguments is refused for being raw, not for the
	// SQL it never carried.
	resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": "raw_exec"})
	if resp.Error == nil || !strings.Contains(resp.Error.Message, "raw_exec is off") {
		t.Fatalf("argument-less raw_exec = %+v", resp.Error)
	}
	if r := managerWorkDBCall(t, h, "tools/call", map[string]any{
		"name": "task_get", "arguments": map[string]any{"id": "absent"},
	}); r.Error != nil {
		t.Fatalf("task_get = %+v, want a tool result: the work records do not need the opt-in", r.Error)
	}
}

// The opt-in is the deployment's exact value: unset is off, and a value that
// was meant as "on" is an error rather than a silent off.
func TestManagerWorkDBRawSQLFromEnv(t *testing.T) {
	for raw, want := range map[string]bool{"": false, " debug ": true} {
		t.Setenv(managerWorkDBRawSQLEnv, raw)
		got, err := managerWorkDBRawSQLFromEnv()
		if err != nil || got != want {
			t.Errorf("%q = %v, %v; want %v, no error", raw, got, err, want)
		}
	}
	for _, raw := range []string{"true", "1", "yes", "DEBUG", "off"} {
		t.Setenv(managerWorkDBRawSQLEnv, raw)
		if _, err := managerWorkDBRawSQLFromEnv(); err == nil {
			t.Errorf("%q was accepted", raw)
		}
	}
}

// AC-N6: with the debug opt-in the raw pair is back, ahead of the ledger.
func TestManagerWorkDBMCP_RawExecThenRawQuery(t *testing.T) {
	db, h := newTestManagerWorkDBWithRawSQL(t, true)

	init := managerWorkDBCall(t, h, "initialize", map[string]any{})
	if init.Error != nil || init.Result.(map[string]any)["serverInfo"].(map[string]any)["name"] != managerWorkDBMCPServerName {
		t.Fatalf("initialize = %+v", init)
	}
	if names := managerWorkDBToolNames(t, h); strings.Join(names, ",") != "raw_query,raw_exec,"+workToolNames {
		t.Fatalf("tools = %v, want raw and the work tools", names)
	}

	if out, isErr := managerWorkDBTool(t, h, "raw_exec",
		"CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT, score REAL, meta TEXT); "+
			"CREATE INDEX notes_body ON notes(body)"); isErr {
		t.Fatalf("create: %v", out)
	}
	out, isErr := managerWorkDBTool(t, h, "raw_exec", "INSERT INTO notes (body, score, meta) VALUES (?, ?, ?)",
		"hello", 1.5, map[string]any{"k": "v"})
	if isErr || out["rowsAffected"] != float64(1) || out["lastInsertId"] != float64(1) {
		t.Fatalf("insert = %v (isError %v)", out, isErr)
	}
	out, isErr = managerWorkDBTool(t, h, "raw_query", "SELECT id, body, score, json_extract(meta, '$.k') AS k FROM notes WHERE id = ?", 1)
	if isErr {
		t.Fatalf("select: %v", out)
	}
	if cols, _ := json.Marshal(out["columns"]); string(cols) != `["id","body","score","k"]` {
		t.Errorf("columns = %s", cols)
	}
	if rows, _ := json.Marshal(out["rows"]); string(rows) != `[[1,"hello",1.5,"v"]]` {
		t.Errorf("rows = %s", rows)
	}

	// The file is the slot's: it is where the next pod finds it.
	if _, err := os.Stat(db.path); err != nil {
		t.Fatalf("database file: %v", err)
	}
	if filepath.Base(db.path) != managerWorkDBFileName {
		t.Fatalf("database file = %s", db.path)
	}
}

// A statement SQLite refuses is a tool result the model can read, not a
// protocol failure; a malformed call is the protocol failure.
func TestManagerWorkDBMCP_Errors(t *testing.T) {
	_, h := newTestManagerWorkDBWithRawSQL(t, true)
	out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT * FROM missing")
	if !isErr || !strings.Contains(out["error"].(string), "missing") {
		t.Fatalf("missing table = %v (isError %v), want SQLite's message", out, isErr)
	}
	for name, params := range map[string]any{
		"empty sql":     map[string]any{"name": "raw_exec", "arguments": map[string]any{"sql": "  "}},
		"unknown field": map[string]any{"name": "raw_exec", "arguments": map[string]any{"sql": "SELECT 1", "x": 1}},
		"unknown tool":  map[string]any{"name": "drop_everything", "arguments": map[string]any{"sql": "SELECT 1"}},
	} {
		if resp := managerWorkDBCall(t, h, "tools/call", params); resp.Error == nil || resp.Error.Code != jsonRPCInvalidParams {
			t.Errorf("%s: response = %+v, want invalid params", name, resp)
		}
	}
}

func TestManagerWorkDBMCP_QueryIsBounded(t *testing.T) {
	_, h := newTestManagerWorkDBWithRawSQL(t, true)
	if out, isErr := managerWorkDBTool(t, h, "raw_exec",
		"CREATE TABLE n (v INTEGER); "+
			"WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x < 1500) INSERT INTO n SELECT x FROM c"); isErr {
		t.Fatalf("seed: %v", out)
	}
	out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT v FROM n")
	if isErr || len(out["rows"].([]any)) != managerWorkDBMaxRows || out["truncated"] != true {
		t.Fatalf("rows = %d, truncated = %v (isError %v)", len(out["rows"].([]any)), out["truncated"], isErr)
	}
}

func TestManagerWorkDBMCP_BlobsAreJSONSafe(t *testing.T) {
	_, h := newTestManagerWorkDBWithRawSQL(t, true)
	out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT x'ff00' AS b, CAST('text' AS BLOB) AS t")
	if isErr {
		t.Fatal(out)
	}
	if rows, _ := json.Marshal(out["rows"]); string(rows) != `[[{"base64":"/wA="},"text"]]` {
		t.Fatalf("rows = %s", rows)
	}
}

// A database directory that is missing when a call comes costs that call,
// and the next call opens it once it exists (the sidecar keeps serving the
// K3s MCP meanwhile).
func TestManagerWorkDBMCP_OpensLazily(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "db")
	db, err := newManagerWorkDB(dir, true, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	h := managerWorkDBLaneHandler(db, workCaller{})
	if _, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT 1"); !isErr {
		t.Fatal("a missing directory must fail the call")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT 1 AS one"); isErr {
		t.Fatalf("after mkdir: %v", out)
	}
	if _, err := newManagerWorkDB("relative", false, testLogger()); err == nil {
		t.Fatal("a relative directory must be refused")
	}
}

// The database endpoint takes only its own path; every other request still
// reaches the K3s MCP proxy behind it.
func TestWithManagerWorkDBMCP_Routes(t *testing.T) {
	db, _ := newTestManagerWorkDB(t)
	var proxied []string
	proxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied = append(proxied, r.URL.Path)
		w.WriteHeader(http.StatusTeapot)
	})
	h := withManagerWorkDBMCP(proxy, db)
	if resp := managerWorkDBCall(t, h, "ping", map[string]any{}); resp.Error != nil {
		t.Fatalf("ping = %+v", resp)
	}
	for _, path := range []string{"/mcp", "/healthz", managerWorkDBMCPPath + "/x"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}")))
		if rec.Code != http.StatusTeapot {
			t.Errorf("%s: HTTP %d, want the proxy", path, rec.Code)
		}
	}
	if len(proxied) != 3 {
		t.Fatalf("proxied = %v", proxied)
	}
}

// Raw SQL on a debug sidecar is the parent lane's alone: a paired manager's
// monitor is neither shown the pair nor allowed to call it, while the parent
// and a single-lane manager (the lane a person talks to) keep it.
func TestManagerWorkDBMCP_RawSQLIsParentLaneOnly(t *testing.T) {
	db, _ := newTestManagerWorkDBWithRawSQL(t, true)
	hasRaw := func(h http.Handler) bool {
		for _, name := range managerWorkDBToolNames(t, h) {
			if name == "raw_query" || name == "raw_exec" {
				return true
			}
		}
		return false
	}

	monitor := managerWorkDBLaneHandler(db, workCaller{lane: laneMonitor, incarnation: "m1"})
	if hasRaw(monitor) {
		t.Fatalf("monitor tools = %v, want no raw SQL", managerWorkDBToolNames(t, monitor))
	}
	for _, name := range []string{"raw_query", "raw_exec"} {
		resp := managerWorkDBCall(t, monitor, "tools/call", map[string]any{
			"name": name, "arguments": map[string]any{"sql": "SELECT 1"},
		})
		if resp.Error == nil || resp.Error.Code != jsonRPCInvalidParams || !strings.Contains(resp.Error.Message, "parent lane") {
			t.Fatalf("monitor %s = %+v, want a refusal naming the parent lane", name, resp.Error)
		}
	}

	for _, caller := range []workCaller{{lane: laneParent, incarnation: "p1"}, {}} {
		h := managerWorkDBLaneHandler(db, caller)
		if !hasRaw(h) {
			t.Fatalf("lane %q tools = %v, want raw SQL on a debug sidecar", caller.lane, managerWorkDBToolNames(t, h))
		}
		if out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT 1 AS one"); isErr {
			t.Fatalf("lane %q raw_query = %v", caller.lane, out)
		}
	}
}

// A slot written before the rename keeps its rows: the first open adopts the
// previous file, journal included, and a slot that already has the new file is
// left alone even if a previous one is beside it.
func TestManagerWorkDB_AdoptsPreviousFile(t *testing.T) {
	dir := t.TempDir()
	previous := filepath.Join(dir, previousManagerWorkDBFileName)
	old, err := newManagerWorkDB(dir, true, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	old.path = previous
	h := withManagerWorkDBMCP(http.NotFoundHandler(), old)
	if out, isErr := managerWorkDBTool(t, h, "raw_exec", "CREATE TABLE kept (v TEXT); INSERT INTO kept VALUES ('row')"); isErr {
		t.Fatalf("seed previous file: %v", out)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(previous+"-journal", nil, 0o600); err != nil {
		t.Fatal(err)
	}

	db, h := func() (*managerWorkDB, http.Handler) {
		db, err := newManagerWorkDB(dir, true, testLogger())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db, withManagerWorkDBMCP(http.NotFoundHandler(), db)
	}()
	out, isErr := managerWorkDBTool(t, h, "raw_query", "SELECT v FROM kept")
	if isErr {
		t.Fatalf("read adopted file: %v", out)
	}
	if rows, _ := json.Marshal(out["rows"]); string(rows) != `[["row"]]` {
		t.Fatalf("rows = %s, want the previous file's row", rows)
	}
	if _, err := os.Stat(previous); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("previous file still there: %v", err)
	}
	if _, err := os.Stat(previous + "-journal"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("previous journal still there: %v", err)
	}
	if filepath.Base(db.path) != managerWorkDBFileName {
		t.Fatalf("database file = %s", db.path)
	}

	if err := os.WriteFile(previous, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := adoptPreviousManagerWorkDBFile(db.path, testLogger()); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(previous); err != nil || string(b) != "stale" {
		t.Errorf("previous file beside an existing database was touched: %q, %v", b, err)
	}
}
