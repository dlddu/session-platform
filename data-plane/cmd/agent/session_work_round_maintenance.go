// The operator's way in to retiring the round roster from one slot.
//
// Why it is an HTTP route on the sidecar rather than a second command: the
// sidecar is the only process that opens the slot's database
// (manager_work_db_mcp.go), and a maintenance binary exec'd beside it would be
// a second writer on an NFS file in DELETE journal mode. Serving it from the
// process that already owns the handle keeps that invariant and solves the
// other constraint at the same time — `kubectl exec` is capped at 30 seconds
// here, and a 1.5 GiB VACUUM INTO is not. The POST returns a run id in
// milliseconds and the copy keeps going inside the sidecar; the operator comes
// back later and reads the run.
//
// It is not an MCP tool and never appears in any tools/list: a model must not be
// able to reach it. It is on the loopback listener only, so the one way to call
// it is from inside that pod.
//
// A run's record is a file beside its copy, not memory, so a sidecar restart
// does not lose the evidence an operator is coming back for. The directory is
// under the slot's own database directory: the copy of a slot belongs to that
// slot's storage, which is the same persistent volume whose access control the
// database already has, so no new place to protect comes into being.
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
	// managerWorkDBMaintenancePath is the prefix the operator calls under. The
	// shape is <prefix>/round-item/<verb>, with runs/<id> for reading one back.
	managerWorkDBMaintenancePath = "/manager-work-db/maintenance/round-item"
	// workRoundMaintenanceDir is where runs live, under the slot's database
	// directory. One directory per run holds the copy and the record.
	workRoundMaintenanceDir = "maintenance/round-item"
	// workRoundRunRecordName is the record an operator reads back.
	workRoundRunRecordName = "run.json"
	// workRoundBackupName is the copy itself.
	workRoundBackupName = "slot-backup.db"
)

// Run phases. A run is created at phaseCopying, reaches phaseVerified when its
// copy passed, and phaseApplied once the roster is gone. phaseFailed carries
// the reason; a failed run is kept so the operator can read why.
const (
	workRoundPhaseCopying  = "copying"
	workRoundPhaseVerified = "verified"
	workRoundPhaseApplying = "applying"
	workRoundPhaseApplied  = "applied"
	workRoundPhaseFailed   = "failed"
)

// workRoundRun is one maintenance run as an operator reads it. Error carries a
// refusal in words rather than a code, because the person reading it is
// deciding what to do next, not branching on it.
type workRoundRun struct {
	ID           string                 `json:"run_id"`
	Phase        string                 `json:"phase"`
	Slot         string                 `json:"slot"`
	StartedAt    string                 `json:"started_at"`
	FinishedAt   string                 `json:"finished_at,omitempty"`
	AppliedAt    string                 `json:"applied_at,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Report       *workRoundBackupReport `json:"backup,omitempty"`
	BookEvidence *workBookEvidence      `json:"book_evidence,omitempty"`
	// Dropped names what the apply actually removed, so the record is evidence
	// of scope and not only of success.
	Dropped []string `json:"dropped,omitempty"`
	// Preserved names what the apply checked was still there afterwards.
	Preserved []string `json:"preserved,omitempty"`
}

// workRoundMaintenance owns the runs of one slot. The mutex makes "one run at a
// time" true inside this process; the run directory's exclusive creation makes
// it true across processes, which is what matters after a restart.
type workRoundMaintenance struct {
	db      *managerWorkDB
	mu      sync.Mutex
	running string
}

func newWorkRoundMaintenance(db *managerWorkDB) *workRoundMaintenance {
	return &workRoundMaintenance{db: db}
}

func (m *workRoundMaintenance) root() string {
	return filepath.Join(filepath.Dir(m.db.path), workRoundMaintenanceDir)
}

func (m *workRoundMaintenance) runDir(id string) string { return filepath.Join(m.root(), id) }

// serve routes the three things an operator does. Everything is explicit: there
// is no verb that both copies and drops, because the point of the copy is that
// a person looks at it before the drop.
func (m *workRoundMaintenance) serve(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, managerWorkDBMaintenancePath)
	switch {
	case rest == "/backup" && r.Method == http.MethodPost:
		m.startBackup(w, r)
	case rest == "/apply" && r.Method == http.MethodPost:
		m.apply(w, r)
	case rest == "/runs" && r.Method == http.MethodGet:
		m.listRuns(w)
	case strings.HasPrefix(rest, "/runs/") && r.Method == http.MethodGet:
		m.readRun(w, strings.TrimPrefix(rest, "/runs/"))
	default:
		http.Error(w, "maintenance accepts POST "+managerWorkDBMaintenancePath+"/backup, "+
			"POST "+managerWorkDBMaintenancePath+"/apply, GET "+managerWorkDBMaintenancePath+"/runs and "+
			"GET "+managerWorkDBMaintenancePath+"/runs/<run id>", http.StatusNotFound)
	}
}

// startBackup creates the run directory, answers with the run, and leaves the
// copy running. The directory is created exclusively, so two operators racing
// each other produce one run and one refusal rather than two copies of the same
// slot into the same place.
func (m *workRoundMaintenance) startBackup(w http.ResponseWriter, r *http.Request) {
	db, err := m.db.handle(r.Context())
	if err != nil {
		writeMaintenanceError(w, http.StatusServiceUnavailable, err)
		return
	}
	m.mu.Lock()
	if m.running != "" {
		busy := m.running
		m.mu.Unlock()
		writeMaintenanceError(w, http.StatusConflict,
			fmt.Errorf("run %s is still copying this slot; read it with GET %s/runs/%s", busy, managerWorkDBMaintenancePath, busy))
		return
	}
	now := workClock()
	id := now.UTC().Format("20060102T150405Z")
	dir := m.runDir(id)
	if err := os.MkdirAll(m.root(), 0o700); err != nil {
		m.mu.Unlock()
		writeMaintenanceError(w, http.StatusInternalServerError, fmt.Errorf("maintenance directory: %w", err))
		return
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		m.mu.Unlock()
		if os.IsExist(err) {
			writeMaintenanceError(w, http.StatusConflict,
				fmt.Errorf("run %s already exists; read it with GET %s/runs/%s", id, managerWorkDBMaintenancePath, id))
			return
		}
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	run := workRoundRun{ID: id, Phase: workRoundPhaseCopying, Slot: m.db.path, StartedAt: now.UTC().Format(time.RFC3339Nano)}
	if err := m.writeRun(run); err != nil {
		m.mu.Unlock()
		writeMaintenanceError(w, http.StatusInternalServerError, err)
		return
	}
	m.running = id
	m.mu.Unlock()

	// Detached from this request on purpose: the exec that started it is
	// allowed to be killed at 30 seconds, and the copy is not.
	go func() {
		ctx := context.WithoutCancel(r.Context())
		report, err := workRoundBackup(ctx, db, m.db.path, filepath.Join(dir, workRoundBackupName), workClock())
		finished := workClock().UTC().Format(time.RFC3339Nano)
		m.mu.Lock()
		m.running = ""
		m.mu.Unlock()
		done := run
		done.FinishedAt = finished
		if err != nil {
			done.Phase, done.Error = workRoundPhaseFailed, err.Error()
		} else {
			done.Phase, done.Report = workRoundPhaseVerified, &report
		}
		if writeErr := m.writeRun(done); writeErr != nil {
			m.db.logger.Error("could not record the maintenance run", "run", done.ID, "err", writeErr)
		}
	}()
	writeMaintenanceJSON(w, http.StatusAccepted, run)
}

// apply drops the roster for a run whose copy verified. The re-check against
// the slot as it is now lives in workRoundDropRetired, inside the transaction
// that deletes, so nothing can move between the check and the drop.
func (m *workRoundMaintenance) apply(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RunID string `json:"run_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeMaintenanceError(w, http.StatusBadRequest, fmt.Errorf("apply takes {\"run_id\":\"...\"}: %w", err))
		return
	}
	run, err := m.loadRun(body.RunID)
	if err != nil {
		writeMaintenanceError(w, http.StatusNotFound, err)
		return
	}
	switch run.Phase {
	case workRoundPhaseApplied:
		// A retried apply is the same answer, not a second drop.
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
	indexesBefore, _ := workRoundDroppedIndexesOf(r.Context(), db)
	if err := workRoundDropRetired(r.Context(), db, m.db.path, *run.Report); err != nil {
		run.Phase, run.Error = workRoundPhaseFailed, err.Error()
		_ = m.writeRun(run)
		status := http.StatusConflict
		if !errors.Is(err, errRoundDropEvidenceMoved) && !errors.Is(err, errRoundBackupUnverified) {
			status = http.StatusInternalServerError
		}
		writeMaintenanceError(w, status, err)
		return
	}
	run.Phase, run.Error = workRoundPhaseApplied, ""
	run.AppliedAt = workClock().UTC().Format(time.RFC3339Nano)
	run.Dropped = append([]string{workRoundDroppedTable}, indexesBefore...)
	run.Preserved = append(append([]string{}, workRoundCoreTables...), workRoundOptionalTables...)
	if err := m.writeRun(run); err != nil {
		m.db.logger.Error("the roster was dropped but the run could not be recorded", "run", run.ID, "err", err)
	}
	writeMaintenanceJSON(w, http.StatusOK, run)
}

// workRoundDroppedIndexesOf is the index list for the record, read before the
// drop so the run can say what it took.
func workRoundDroppedIndexesOf(ctx context.Context, db *sql.DB) ([]string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	return workRoundDroppedIndexNames(ctx, tx)
}

func (m *workRoundMaintenance) listRuns(w http.ResponseWriter) {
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
		if run, err := m.loadRun(entry.Name()); err == nil {
			runs = append(runs, run)
		}
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].ID < runs[j].ID })
	writeMaintenanceJSON(w, http.StatusOK, map[string]any{"slot": m.db.path, "runs": runs})
}

func (m *workRoundMaintenance) readRun(w http.ResponseWriter, id string) {
	run, err := m.loadRun(id)
	if err != nil {
		writeMaintenanceError(w, http.StatusNotFound, err)
		return
	}
	writeMaintenanceJSON(w, http.StatusOK, run)
}

// loadRun reads one run's record. The id is checked against the record shape
// this file writes so a path cannot be walked out of the run directory.
func (m *workRoundMaintenance) loadRun(id string) (workRoundRun, error) {
	if !workID.MatchString(id) {
		return workRoundRun{}, fmt.Errorf("run id must be 1..128 letters, digits, _ or -")
	}
	raw, err := os.ReadFile(filepath.Join(m.runDir(id), workRoundRunRecordName))
	if err != nil {
		return workRoundRun{}, fmt.Errorf("no maintenance run %s on this slot", id)
	}
	var run workRoundRun
	if err := json.Unmarshal(raw, &run); err != nil {
		return workRoundRun{}, fmt.Errorf("run %s has an unreadable record", id)
	}
	return run, nil
}

// writeRun replaces a run's record atomically, so an operator reading it while
// it changes never sees half a record.
func (m *workRoundMaintenance) writeRun(run workRoundRun) error {
	dir := m.runDir(run.ID)
	raw, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, workRoundRunRecordName+".tmp")
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, workRoundRunRecordName))
}

func writeMaintenanceJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeMaintenanceError(w http.ResponseWriter, status int, err error) {
	writeMaintenanceJSON(w, status, map[string]string{"error": err.Error()})
}
