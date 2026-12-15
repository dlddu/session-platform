// The slot owner's path for converting one slot off the retired bookkeeping.
//
// It is a separate route from the roster's (session_work_round_maintenance.go)
// and shares only what the two genuinely have in common: taking a consistent
// online copy and comparing it against the live slot (workRoundBackup). The
// roster's route, arguments, permissions, answers and checks are untouched —
// two maintenance paths that drifted into one would mean a change to either
// could move the other's evidence.
//
// The verbs, in the order an owner uses them:
//
//	POST .../preflight       — writes nothing. Says which slot and which target,
//	                           and what is still unaccounted for, row by row.
//	POST .../backup          — a new consistent copy into a new run directory.
//	                           Never overwrites: an existing copy is a refusal.
//	POST .../apply {run_id}  — one transaction: re-compare against the copy,
//	                           carry what is recoverable, restore the stored
//	                           triggers to this image's own bodies, re-run the
//	                           preflight, drop the target.
//	GET  .../runs[/<id>]     — read a run back, including a failed one.
//
// Nothing here is reachable by a model: it is an operator route on the sidecar's
// own address, and the drop happens only when a person asks for it by run id.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// managerWorkDBBookMaintenancePath is the prefix the owner calls under.
	managerWorkDBBookMaintenancePath = "/manager-work-db/maintenance/task-book"
	// workBookMaintenanceDir is where this target's runs live, beside but never
	// inside the roster's: one target's run must not be readable as the other's.
	workBookMaintenanceDir = "maintenance/task-book"
)

// errBookApplyDrifted is the slot having been written since the copy was
// verified. The original is left exactly as it is and the owner takes a new
// copy; nothing is applied against evidence that has moved.
var errBookApplyDrifted = errors.New("the slot changed after its copy was verified")

// errBookNotReady is the slot still carrying rows nothing can account for.
var errBookNotReady = errors.New("this slot is not ready to convert")

var errBookBackupUnverified = errors.New("task-book conversion requires a verified backup of this slot")

// workBookMaintenance owns one slot's conversion runs.
type workBookMaintenance struct {
	db *managerWorkDB
	mu sync.Mutex
}

func newWorkBookMaintenance(db *managerWorkDB) *workBookMaintenance {
	return &workBookMaintenance{db: db}
}

func (m *workBookMaintenance) root() string {
	return filepath.Join(filepath.Dir(m.db.path), workBookMaintenanceDir)
}

func (m *workBookMaintenance) runDir(id string) string { return filepath.Join(m.root(), id) }

func (m *workBookMaintenance) serve(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, managerWorkDBBookMaintenancePath)
	switch {
	case rest == "/preflight" && r.Method == http.MethodPost:
		m.preflight(w, r)
	case rest == "/backup" && r.Method == http.MethodPost:
		m.backup(w, r)
	case rest == "/apply" && r.Method == http.MethodPost:
		m.apply(w, r)
	case rest == "/runs" && r.Method == http.MethodGet:
		m.listRuns(w)
	case strings.HasPrefix(rest, "/runs/") && r.Method == http.MethodGet:
		m.readRun(w, strings.TrimPrefix(rest, "/runs/"))
	default:
		http.Error(w, "task-book maintenance accepts POST "+managerWorkDBBookMaintenancePath+
			"/preflight, POST .../backup, POST .../apply and GET .../runs[/<run id>]", http.StatusNotFound)
	}
}

// preflight writes nothing. It names the slot and the target so an owner can
// see it is about to act on the one it means, and reports what is still
// unaccounted for.
func (m *workBookMaintenance) preflight(w http.ResponseWriter, r *http.Request) {
	db, err := m.db.handle(r.Context())
	if err != nil {
		writeMaintenanceError(w, http.StatusServiceUnavailable, err)
		return
	}
	report, err := workBookPreflight(r.Context(), db)
	if err != nil {
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	report["slot"] = m.db.path
	report["target"] = workRetiredBookTables
	writeMaintenanceJSON(w, http.StatusOK, report)
}

// backup takes a new consistent copy. The run directory is created
// exclusively, so two owners racing produce one run and one refusal, and
// workRoundBackup refuses a destination that already holds a copy — a retry is
// a new run beside the old one, never an overwrite of it.
func (m *workBookMaintenance) backup(w http.ResponseWriter, r *http.Request) {
	db, err := m.db.handle(r.Context())
	if err != nil {
		writeMaintenanceError(w, http.StatusServiceUnavailable, err)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := workClock().UTC()
	run := workRoundRun{
		ID: now.Format("20060102T150405Z"), Phase: workRoundPhaseCopying,
		Slot: m.db.path, StartedAt: now.Format(time.RFC3339Nano),
	}
	if err := os.MkdirAll(m.root(), 0o700); err != nil {
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	// A retry inside the same clock second is still its own run, with its own
	// directory and its own copy: a retry must never land on the copy whose
	// evidence it is replacing.
	base := run.ID
	for attempt := 2; ; attempt++ {
		err := os.Mkdir(m.runDir(run.ID), 0o700)
		if err == nil {
			break
		}
		if !os.IsExist(err) || attempt > 64 {
			writeMaintenanceError(w, http.StatusConflict,
				fmt.Errorf("cannot start a run at %s: %w", run.ID, err))
			return
		}
		run.ID = fmt.Sprintf("%s-%d", base, attempt)
	}
	report, err := workSlotCopy(r.Context(), db,
		m.db.path, filepath.Join(m.runDir(run.ID), workRoundBackupName), now)
	if err == nil {
		err = workBookBackupVerified(report, m.db.path)
	}
	if err == nil {
		run.BookEvidence, err = workBookVerifyCopy(r.Context(), db, report.Path)
	}
	if err != nil {
		run.Phase, run.Error = workRoundPhaseFailed, err.Error()
		run.FinishedAt = workClock().UTC().Format(time.RFC3339Nano)
		_ = m.writeRun(run)
		writeMaintenanceError(w, http.StatusConflict, err)
		return
	}
	run.Report = &report
	run.Phase = workRoundPhaseVerified
	run.FinishedAt = workClock().UTC().Format(time.RFC3339Nano)
	if err := m.writeRun(run); err != nil {
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	writeMaintenanceJSON(w, http.StatusOK, run)
}

// apply converts the slot. Everything it does is in one transaction, so a
// failure anywhere leaves the slot exactly as it was and the run says why.
func (m *workBookMaintenance) apply(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RunID string `json:"run_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeMaintenanceError(w, http.StatusBadRequest,
			fmt.Errorf("apply takes {\"run_id\":\"...\"}: %w", err))
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	run, err := m.loadRun(body.RunID)
	if err != nil {
		writeMaintenanceError(w, http.StatusNotFound, err)
		return
	}
	switch run.Phase {
	case workRoundPhaseApplied:
		// A retried apply is the same answer, not a second conversion.
		writeMaintenanceJSON(w, http.StatusOK, run)
		return
	case workRoundPhaseVerified:
	default:
		writeMaintenanceError(w, http.StatusConflict,
			fmt.Errorf("run %s is %s; only a verified run may be applied", run.ID, run.Phase))
		return
	}
	if run.Report == nil {
		writeMaintenanceError(w, http.StatusConflict, errors.New("the run carries no verified copy"))
		return
	}
	if run.Slot != m.db.path {
		writeMaintenanceError(w, http.StatusConflict,
			fmt.Errorf("run %s is a run of %s, not of this slot", run.ID, run.Slot))
		return
	}
	db, err := m.db.handle(r.Context())
	if err != nil {
		writeMaintenanceError(w, http.StatusServiceUnavailable, err)
		return
	}
	run.Phase = workRoundPhaseApplying
	if err := m.writeRun(run); err != nil {
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	carried, err := workBookConvert(r.Context(), db, m.db.path, filepath.Join(m.runDir(body.RunID), workRoundBackupName), *run.Report, run.BookEvidence)
	if err != nil {
		// The transaction rolled back, so the slot and its target are as they
		// were. The run keeps the reason; a drift is retried with a new copy.
		run.Phase, run.Error = workRoundPhaseFailed, err.Error()
		run.FinishedAt = workClock().UTC().Format(time.RFC3339Nano)
		_ = m.writeRun(run)
		status := http.StatusConflict
		if !errors.Is(err, errBookApplyDrifted) && !errors.Is(err, errBookNotReady) &&
			!errors.Is(err, errBookBackupUnverified) {
			status = http.StatusInternalServerError
		}
		writeMaintenanceError(w, status, err)
		return
	}
	run.Phase, run.Error = workRoundPhaseApplied, ""
	run.AppliedAt = workClock().UTC().Format(time.RFC3339Nano)
	run.Dropped = append([]string{}, workRetiredBookTables...)
	run.Preserved = carried
	if err := m.writeRun(run); err != nil {
		m.db.logger.Error("the slot was converted but the run could not be recorded",
			"run", run.ID, "err", err)
	}
	writeMaintenanceJSON(w, http.StatusOK, run)
}

// workBookRequiredTables are the tables a copy must have been compared on
// before it can authorize this conversion: the records a person reads, and the
// dispatch records the carried facts are checked against. The target itself is
// required too when the slot still has it — a copy taken of a slot that has
// already converted authorizes nothing, because there is nothing to convert.
var workBookRequiredTables = []string{
	"sp_work_meta", "sp_work_tasks", "sp_work_turns", "sp_work_turn_admin",
}

// workBookBackupVerified is this target's own condition on a copy. A copy
// without a path, taken of another slot, whose integrity check did not pass, or
// whose counts were never compared, authorizes nothing.
func workBookBackupVerified(report workRoundBackupReport, source string) error {
	switch {
	case report.Path == "" || report.Source != source:
		return fmt.Errorf("%w: the report names %q, not this slot", errBookBackupUnverified, report.Source)
	case report.Integrity != "ok":
		return fmt.Errorf("%w: the copy's integrity check said %q", errBookBackupUnverified, report.Integrity)
	case report.TakenAt == "":
		return fmt.Errorf("%w: the report has no time on it", errBookBackupUnverified)
	}
	for _, table := range append(append([]string{}, workBookRequiredTables...), workRetiredBookTables...) {
		if _, ok := report.Rows[table]; !ok {
			return fmt.Errorf("%w: the copy was not checked for %s", errBookBackupUnverified, table)
		}
	}
	return nil
}

// workBookCarriedRelations are the records a conversion must leave behind it,
// reported so the run is evidence of scope and not only of success.
var workBookCarriedRelations = []string{
	"sp_work_review_subject", "sp_work_task_settlement",
	"sp_work_task_restriction", "sp_work_session_hold", "sp_work_preserved_record", "sp_work_preserved_observation",
	"sp_work_preserved_obligation",
}

// workBookConvert is the whole conversion, in one transaction.
//
// The order is deliberate. The copy is re-compared against the live slot first,
// inside the transaction that will do the dropping, so a slot written since the
// copy was verified is refused before anything is carried. Then what is
// recoverable is carried; then the stored triggers are restored to this image's
// own bodies, because a slot written by an older image carries trigger bodies
// that name the table about to go; then the preflight runs again on the carried
// state and must be ready; and only then is the target dropped.
func workBookConvert(ctx context.Context, db *sql.DB, slot, copyPath string, verified workRoundBackupReport, authorized *workBookEvidence) ([]string, error) {
	if err := workBookBackupVerified(verified, slot); err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Acquire SQLite's writer reservation before reading the live inputs.
	// A zero-row UPDATE obtains it without changing data or firing row triggers.
	if _, err := tx.ExecContext(ctx, "UPDATE sp_work_meta SET version=version WHERE 0"); err != nil {
		return nil, err
	}
	if authorized == nil || verified.Path != copyPath {
		return nil, fmt.Errorf("%w: take a new backup for this run", errBookBackupUnverified)
	}
	copy, err := workBookCopyEvidence(ctx, copyPath)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot verify backup: %v", errBookBackupUnverified, err)
	}
	if copy != *authorized {
		return nil, fmt.Errorf("%w: the backup has changed; take a new backup", errBookBackupUnverified)
	}

	// (1) The fence: the rows the copy was compared on must still match. A
	// write that landed in between is the owner's signal to take a new copy.
	for table, counted := range verified.Rows {
		var live int64
		present, err := workTableExists(ctx, tx, table)
		if err != nil {
			return nil, err
		}
		if !present {
			return nil, fmt.Errorf("%w: %s is gone since the copy", errBookApplyDrifted, table)
		}
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&live); err != nil {
			return nil, err
		}
		if live != counted {
			return nil, fmt.Errorf("%w: %s holds %d rows, the copy was verified at %d",
				errBookApplyDrifted, table, live, counted)
		}
	}
	var version int64
	if err := tx.QueryRowContext(ctx, "SELECT version FROM sp_work_meta").Scan(&version); err != nil {
		return nil, err
	}
	if version != verified.SchemaVersion {
		return nil, fmt.Errorf("%w: the schema version is %d, the copy was verified at %d",
			errBookApplyDrifted, version, verified.SchemaVersion)
	}

	if err := workBookCheckLive(ctx, tx, copy.InputsSHA256); err != nil {
		return nil, err
	}

	// (2) Carry what is recoverable. Each of these is idempotent, so an apply
	// retried after a crash carries nothing twice.
	// carryReviewSubjects and carrySessionHolds are idempotent and keep what is
	// already there; the restrictions are re-derived from the record this run
	// verified, because an earlier carry is not evidence about a newer original
	// (reconcileTaskRestrictions).
	for _, carry := range []func(context.Context, *sql.Tx) error{
		carryReviewSubjects, reconcileTaskRestrictions, carrySessionHolds,
		reconcilePreservedRecords, reconcilePreservedObligations,
	} {
		if err := carry(ctx, tx); err != nil {
			return nil, err
		}
	}

	// (3) The stored triggers. A slot an older image wrote carries bodies that
	// join the table about to go, so dropping it would break an ordinary turn
	// write. They are replaced with this image's own, which protect the same
	// thing from the official records — dropped and recreated rather than left,
	// because SQLite keeps the body as it was written.
	for _, name := range workBookStoredTriggers {
		if _, err := tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS "+name); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, workReviewDecisionDDL); err != nil {
		return nil, err
	}

	// (4) The preflight again, on the carried state. This is the condition: a
	// row nothing accounts for stops this slot here, with the target intact.
	report, err := workBookPreflightTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	if !report["ready"].(bool) {
		return nil, fmt.Errorf("%w: %v", errBookNotReady, report["blocker_counts"])
	}

	// (5) The target itself.
	for _, table := range workRetiredBookTables {
		if _, err := tx.ExecContext(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
			return nil, err
		}
	}
	// The carried records are checked to be there before the transaction is
	// allowed to commit, so "converted" and "the facts are readable" are one
	// state rather than two.
	carried := []string{}
	for _, table := range workBookCarriedRelations {
		present, err := workTableExists(ctx, tx, table)
		if err != nil {
			return nil, err
		}
		if !present {
			return nil, fmt.Errorf("the conversion would leave no %s behind", table)
		}
		carried = append(carried, table)
	}
	sort.Strings(carried)
	return carried, tx.Commit()
}

// workBookStoredTriggers are the trigger names this image owns on the review
// path. They are recreated from workReviewDecisionDDL during a conversion.
var workBookStoredTriggers = []string{
	"sp_work_review_refuses_turn", "sp_work_review_preserves_offer",
}

func (m *workBookMaintenance) listRuns(w http.ResponseWriter) {
	entries, err := os.ReadDir(m.root())
	if err != nil && !os.IsNotExist(err) {
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	runs := []workRoundRun{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		run, err := m.loadRun(entry.Name())
		if err != nil {
			continue
		}
		runs = append(runs, run)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].ID < runs[j].ID })
	writeMaintenanceJSON(w, http.StatusOK, map[string]any{"slot": m.db.path, "runs": runs})
}

func (m *workBookMaintenance) readRun(w http.ResponseWriter, id string) {
	run, err := m.loadRun(id)
	if err != nil {
		writeMaintenanceError(w, http.StatusNotFound, err)
		return
	}
	writeMaintenanceJSON(w, http.StatusOK, run)
}

func (m *workBookMaintenance) loadRun(id string) (workRoundRun, error) {
	var run workRoundRun
	if id == "" || strings.ContainsAny(id, "/\\.") {
		return run, fmt.Errorf("run id %q is not a run of this slot", id)
	}
	raw, err := os.ReadFile(filepath.Join(m.runDir(id), workRoundRunRecordName))
	if err != nil {
		return run, fmt.Errorf("no task-book run %s on this slot: %w", id, err)
	}
	return run, json.Unmarshal(raw, &run)
}

func (m *workBookMaintenance) writeRun(run workRoundRun) error {
	raw, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(m.runDir(run.ID), workRoundRunRecordName), raw, 0o600)
}
