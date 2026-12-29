package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const monitorReclaimTool = "reclaim_snapshot_workload_pod"

var errReclaimRefused = errors.New("control plane refused before deletion")

// workReclaimClaimDDL keeps one claim per reclaimed pod UID. Until version 10
// these rows sat beside the write replies under the key monitor-pod/<UID>;
// they are a pod's outcome, not a tool's answer, so they have their own table.
const workReclaimClaimDDL = `CREATE TABLE IF NOT EXISTS sp_work_reclaim_claims (uid TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, outcome TEXT NOT NULL);
`

type monitorProofKey struct{}
type monitorPodTarget struct {
	Session string `json:"session_id"`
	Name    string `json:"name"`
	UID     string `json:"uid"`
	Node    string `json:"node"`
}

func newMonitorProof(path string) (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	proof := hex.EncodeToString(key)
	digest := sha256.Sum256([]byte(proof))
	f, err := os.CreateTemp(filepath.Dir(path), ".monitor-verifier-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(digest[:])
	if err := errors.Join(writeErr, f.Chmod(0444), f.Close()); err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return "", err
	}
	return proof, nil
}

// canReclaim does not look at the raw SQL debug switch. That pair is the
// parent's alone, and the parent is the slot's administrator: rows it writes
// with raw_exec are as trusted as the ones its typed tools write, so a debug
// sidecar keeps its monitor's recovery tool rather than losing it.
func (s *managerWorkDB) canReclaim(ctx context.Context, caller workCaller) bool {
	if s.monitorLane == nil || caller.lane != laneMonitor || caller.incarnation == "" || s.reclaimURL == "" {
		return false
	}
	header, _ := ctx.Value(monitorProofKey{}).(string)
	proof, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || len(proof) != 64 {
		return false
	}
	digest := sha256.Sum256([]byte(proof))
	verifier, err := os.ReadFile(os.Getenv("MONITOR_LANE_PROOF_FILE"))
	return err == nil && subtle.ConstantTimeCompare(digest[:], verifier) == 1
}

func monitorReclaimDefinition() map[string]any {
	props := map[string]any{}
	for _, k := range []string{"session_id", "name", "uid", "node"} {
		props[k] = map[string]string{"type": "string"}
	}
	return map[string]any{"name": monitorReclaimTool, "description": "Reclaim one explicitly authorized leftover pod of a snapshotted worker after checking this slot's stored results. Verify absence separately.", "inputSchema": map[string]any{"type": "object", "properties": props, "additionalProperties": false, "required": []string{"session_id", "name", "uid", "node"}}}
}

func (s *managerWorkDB) callMonitorReclaim(ctx context.Context, caller workCaller, raw json.RawMessage) (any, *jsonRPCError) {
	if !s.canReclaim(ctx, caller) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "authenticated monitor required"}
	}
	var target monitorPodTarget
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&target); err != nil || !workID.MatchString(target.Session) || !workID.MatchString(target.UID) || target.Name == "" || target.Node == "" {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "session_id, name, uid and node required"}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	outcome, err := s.reclaimStoredWorker(ctx, target)
	if err != nil {
		return managerWorkDBToolResult(map[string]string{"error": err.Error()}, true), nil
	}
	return managerWorkDBToolResult(map[string]any{"target": target, "outcome": outcome}, false), nil
}

func (s *managerWorkDB) reclaimStoredWorker(ctx context.Context, target monitorPodTarget) (string, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return "", err
	}
	key := target.UID
	fingerprint := receiptDigest(os.Getenv(sessionIDEnv), target)
	// Commit the claim before the network call. Any crash or lost response leaves
	// one durable pending claim; an ordinary round never reissues that call.
	claimed := false
	var outcome string
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		var previous string
		err := tx.QueryRowContext(ctx, "SELECT fingerprint,outcome FROM sp_work_reclaim_claims WHERE uid=?", key).Scan(&previous, &outcome)
		if err == nil {
			if previous != fingerprint {
				return errors.New("UID already claimed for different coordinates")
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err := verifyWorkerResults(ctx, tx, target.Session); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO sp_work_reclaim_claims(uid,fingerprint,outcome) VALUES(?,?,'pending')", key, fingerprint)
		claimed = err == nil
		return err
	})
	if err != nil || !claimed {
		return outcome, err
	}
	var refusal error
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		refusal = verifyWorkerResults(ctx, tx, target.Session)
		if refusal == nil {
			var err error
			outcome, err = s.submitMonitorReclaim(ctx, target)
			if err != nil && !errors.Is(err, errReclaimRefused) {
				return err
			}
			refusal = err
		}
		if refusal != nil {
			_, err := tx.ExecContext(ctx, "DELETE FROM sp_work_reclaim_claims WHERE uid=? AND fingerprint=? AND outcome='pending'", key, fingerprint)
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE sp_work_reclaim_claims SET outcome=? WHERE uid=? AND fingerprint=? AND outcome='pending'", outcome, key, fingerprint)
		return err
	})
	return outcome, errors.Join(err, refusal)
}

func verifyWorkerResults(ctx context.Context, tx *sql.Tx, sid string) error {
	var heldTask string
	err := tx.QueryRowContext(ctx, `SELECT task_id FROM sp_work_session_hold
      WHERE session_id=? AND retained=1 ORDER BY task_id LIMIT 1`, sid).Scan(&heldTask)
	if err == nil {
		return fmt.Errorf("task %s has a retained session hold for %s", heldTask, sid)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Which tasks this worker session touched, from the records that say so:
	// the task's own session_id, and the dispatch record's target on any of its
	// turns. The retired bookkeeping carried a third, hand-maintained list of
	// session relations; it is not read any more, so a relation that exists
	// *only* there is surfaced by the slot's preflight rather than silently
	// widening or narrowing this check (session_work_task_book_retire.go).
	const tasks = `SELECT k.id,k.status FROM sp_work_tasks k
 WHERE k.session_id=?1
 OR EXISTS(SELECT 1 FROM sp_work_preserved_obligation d WHERE d.task_id=k.id AND d.target IN (?1,'session/'||?1))
 OR EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE t.task_id=k.id AND a.operation_target IN (?1,'session/'||?1))`
	rows, err := tx.QueryContext(ctx, tasks, sid)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			return err
		}
		if status != "completed" && status != "review" {
			return fmt.Errorf("task %s still needs its worker (%s)", id, status)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("worker is absent from this slot")
	}
	for _, id := range ids {
		// A preservation duty standing against this task forbids reclaiming its
		// work, and says so by name. It is checked before the receipts because
		// a refusal on the duty is the answer whatever the receipts say — and a
		// task with no duty is unaffected.
		if duty, forbidden, err := workReclaimForbidden(ctx, tx, id, sid); err != nil {
			return err
		} else if forbidden {
			return fmt.Errorf("task %s is under a preservation duty (%s at %s) that forbids %s; "+
				"nothing about this worker was changed", id, duty.Field, duty.SourcePath, duty.Forbids)
		}
		if err := verifyTaskWorkerTurns(ctx, tx, id, sid); err != nil {
			return err
		}
	}
	return nil
}

func verifyTaskWorkerTurns(ctx context.Context, tx *sql.Tx, id, sid string) error {
	// A later assignment can change the task's current SID. Check each worker
	// turn against its own dispatch record: the worker's receipt and end are
	// there, and its accepted seq and final are on the turn — including a turn
	// still open because a question about the result is pending on it
	// (session_work_collect.go).
	// ended and responded are read apart from preserved, which conflates them
	// with the dispatch state and the accepted seq. Telling "this turn produced
	// nothing" from "this turn's result has not arrived yet" needs them
	// separately, and those two cases must not share an answer.
	rows, err := tx.QueryContext(ctx, `SELECT t.id,coalesce(a.operation_target,''),length(trim(coalesce(a.ticket,'')))>0,
 COALESCE(a.dispatch_state='dispatched' AND t.session_seq>0 AND length(trim(coalesce(t.response,'')))>0
 AND length(trim(coalesce(t.ended_at,a.worker_ended_at,'')))>0,0),
 length(trim(coalesce(t.ended_at,a.worker_ended_at,'')))>0,
 length(trim(coalesce(t.response,'')))>0
 FROM sp_work_turns t LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id
 WHERE t.task_id=? AND (t.session_seq IS NOT NULL OR t.instruction IS NOT NULL OR a.turn_id IS NOT NULL)
 ORDER BY t.id`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	bound := false
	for rows.Next() {
		var n int64
		var assigned string
		var received, preserved, ended, responded bool
		if err := rows.Scan(&n, &assigned, &received, &preserved, &ended, &responded); err != nil {
			return err
		}
		if assigned != "" && assigned != sid && assigned != "session/"+sid && (received || preserved) {
			continue
		}
		if assigned == "" {
			return fmt.Errorf("task %s turn %d lacks a collected worker receipt", id, n)
		}
		// A turn that ended holding neither a receipt nor an answer produced
		// nothing, so there is nothing of it to lose. Reading it as unpreserved
		// work made a duplicate dispatch — two turns sent to the same worker at
		// the same moment, one of which never ran — block the reclaim of a pod
		// forever, because the task it belongs to is finished and no retry can
		// put a result on a turn that ended empty.
		//
		// `ended` is what keeps this narrow. A turn with no answer and no end is
		// work still in flight, and that is the case this guard exists for.
		if ended && !received && !responded {
			continue
		}
		// A receipt and a recorded result are two ways of saying the same thing:
		// the ledger holds what this turn produced. Requiring the receipt *and*
		// nothing else on the worker's own turns — while accepting either on
		// another worker's, four lines above — had no safety behind it. What it
		// had was an era: turns from before the platform handed receipts to the
		// sender carry none and never can, so one of them anywhere in a finished
		// task sealed the pod in place.
		if !received && !preserved {
			return fmt.Errorf("task %s turn %d lacks a collected worker receipt", id, n)
		}
		if !preserved {
			return fmt.Errorf("task %s turn %d lacks its collected final and end", id, n)
		}
		bound = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !bound {
		return fmt.Errorf("task %s lacks a preserved result bound to this worker", id)
	}
	return nil
}

func (s *managerWorkDB) submitMonitorReclaim(ctx context.Context, target monitorPodTarget) (string, error) {
	token, err := os.ReadFile(s.reclaimTokenFile)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]string{"uid": target.UID, "node": target.Node, "name": target.Name})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.reclaimURL, "/")+"/api/v1/internal/monitor/sessions/"+target.Session+"/reclaim-workload-pod", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.Header.Get("X-Session-Reclaim") == "refused" {
		reason := resp.Header.Get("X-Session-Reclaim-Reason")
		switch reason {
		case "caller-not-manager-pod", "target-malformed", "grant-absent-or-not-pinned",
			"grant-missing", "grant-read-failed", "grant-not-immutable-or-deleting",
			"grant-not-pinned", "grant-pins-unavailable", "grant-does-not-name-this-target",
			"caller-is-the-target", "grant-slot-malformed", "caller-does-not-mount-the-slot",
			"caller-does-not-hold-the-slot-lease", "grant-names-no-worker-tenant":
			return "", fmt.Errorf("%w (HTTP %d): %s", errReclaimRefused, resp.StatusCode, reason)
		}
		return "", fmt.Errorf("%w (HTTP %d)", errReclaimRefused, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("control plane returned %d; reconcile the pending receipt", resp.StatusCode)
	}
	var receipt struct {
		Session string `json:"sessionId"`
		Outcome string
		Target  struct{ Name, UID, Node, Namespace string }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&receipt); err != nil {
		return "", err
	}
	if receipt.Session != target.Session || receipt.Target.Name != target.Name || receipt.Target.UID != target.UID || receipt.Target.Node != target.Node || receipt.Target.Namespace == "" {
		return "", errors.New("receipt target changed")
	}
	switch receipt.Outcome {
	case "absent", "accepted", "terminating":
		return receipt.Outcome, nil
	}
	return "", errors.New("unrecognized pod receipt")
}
