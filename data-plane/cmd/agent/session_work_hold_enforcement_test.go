package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The two duties and the control, as approved anonymous shapes. #7 states a
// prohibition beside past clean/remote observations; #24 states a prohibition
// beside an unpushed branch and commit; the control is the same kind of task
// with no duty at all. Every value is invented for this fixture.
const (
	holdFixtureSeven = `{"preservation":{"state":"remote_preserved",` +
		`"commit":"7777777777777777777777777777777777777777","path":"보관 경로 칠",` +
		`"workspace_copy":"작업 사본 칠","do_not_archive_or_delete":true,` +
		`"uncommitted":false,"unpushed":false,` +
		`"snapshot_observation":{"at":"2026-12-07T00:00:00Z","evidence":"그때의 관측 메모 칠",` +
		`"initiated_by_parent":false,"local_tmp_commit_preserved":false,"state":"관측 상태 칠"}}}`
	holdFixtureTwentyFour = `{"preservation":{` +
		`"preserve":true,"unpushed_branch":"가상 가지 이십사",` +
		`"unpushed_commit":"2424242424242424242424242424242424242424"}}`
)

// Issue the assignment and collect the SID's actual loopback worker receipt.
func collectHoldWorker(t *testing.T, s *managerWorkDB, id, sid string) {
	t.Helper()
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	cli.task = true
	runner := newFakeClaudeRunner()
	runner.output = func(_ int, opts runnerOptions) {
		_ = json.NewEncoder(opts.Stdout).Encode(map[string]any{"type": "item.completed", "item": map[string]string{"type": "agent_message", "phase": "final_answer", "text": "synthetic result"}})
	}
	worker, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
	call := remoteFixtureCalls(t, s, workerGateway(t, map[string]string{sid: server.URL}))
	key := id + "-" + sid
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": key + "-turn", "turn": map[string]any{"instruction": key}})["turn"].(map[string]any)
	taken := mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "request_id": key + "-claim", "turn_id": turn["id"], "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z"}})
	dispatch := func(state string) {
		args := map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": key + state, "dispatch_state": state, "operation_target": sid, "operation_key": key, "claim_token": taken["claim_token"]}
		fillWorkCASArgs(t, s, "turn_dispatch", args)
		if out := call("db", "turn_dispatch", args); out["dispatch_state"] != state {
			t.Fatal(out)
		}
	}
	dispatch(dispatchIntended)
	receipt := call("k3s", "session_write", map[string]any{"id": sid, "payload": key})
	dispatch(dispatchDispatched)
	waitForIdleLane(t, worker)
	call("k3s", "session_read", map[string]any{"id": sid, "offset": 0})
	out, code := laneTool(t, s, workCaller{}, turnCollectTool, map[string]any{"task_id": id, "turn_id": turn["id"], "close": true})
	if code != "" || receipt["ticket"] == nil || out["collected"] != collectedClosed || out["ticket"] != receipt["ticket"] {
		t.Fatalf("collect %s: %v %v", sid, code, out)
	}
}

func TestAPreservationDutyIsCarriedAndEnforcedAtReclaim(t *testing.T) {
	for _, tc := range []struct{ name, record, field string }{
		{"branch", holdFixtureTwentyFour, "preserve"}, {"snapshot", holdFixtureSeven, "do_not_archive_or_delete"},
		{"explicit", strings.Replace(holdFixtureSeven, `"state":`, `"target":"worker-held","state":`, 1), "do_not_archive_or_delete"},
		{"ambiguous", holdFixtureTwentyFour, "preserve"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const id = "held-task"
			const sid = "worker-held"
			const other = "worker-research"
			ctx := context.Background()
			dir := t.TempDir()
			s := aSlotOnDisk(t, dir)
			newWorkTask(t, s, id, "seed", map[string]any{"session_id": sid})
			collectHoldWorker(t, s, id, sid)
			sessions := []workBookSession{{ID: sid, Ownership: "owned", Purpose: "dedicated", Cleanup: "retained", Reason: "original branch", NextAction: "retain"}}
			if tc.name != "branch" {
				sessions[0].Reason = "original snapshot"
				sessions = append(sessions, workBookSession{ID: "past-research", Ownership: "reused", Purpose: "prior research"})
			}
			if tc.name == "ambiguous" || tc.name == "explicit" {
				task := workTaskFieldsOf(t, s, id, workStatusPlanned)
				task["session_id"] = other
				mustWork(t, s, "task_put", map[string]any{"id": id, "request_id": "reassign", "expected_version": taskVersionOf(t, s, id), "task": task})
				collectHoldWorker(t, s, id, other)
			} else {
				newWorkTask(t, s, "research", "other-task", map[string]any{"session_id": other})
				collectHoldWorker(t, s, "research", other)
			}
			workExec(t, s, "UPDATE sp_work_tasks SET status='completed'")
			if tc.name == "explicit" {
				workInTx(t, s, func(tx *sql.Tx) error { return verifyWorkerResults(ctx, tx, other) })
			}
			seedTaskBook(t, s, id, nil)
			raw, _ := json.Marshal(sessions)
			workExec(t, s, "UPDATE sp_work_task_book SET sessions=?,details=? WHERE task_id=?", string(raw), tc.record, id)
			o := newBookOperator(t, s)
			code, pre := o.preflight()
			if code != 200 {
				t.Fatal(pre)
			}
			code, run := o.backup()
			if code != 200 || run["backup"].(map[string]any)["integrity_check"] != "ok" {
				t.Fatal(run)
			}
			code, applied := o.apply(run["run_id"].(string))
			if tc.name == "ambiguous" {
				if pre["ready"] != false || code != 409 || !strings.Contains(applied["error"].(string), "preservation.preserve") {
					t.Fatalf("%v %v", pre, applied)
				}
				if workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id=?", id)["d"] != tc.record {
					t.Fatal("source changed")
				}
				for _, table := range []string{"sp_work_preserved_obligation", "sp_work_preserved_observation", "sp_work_session_hold"} {
					if workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"] != int64(0) {
						t.Fatal(table)
					}
				}
				return
			}
			if code != 200 || applied["phase"] != workRoundPhaseApplied {
				t.Fatal(applied)
			}
			s.Close()
			again, err := newManagerWorkDB(dir, false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer again.Close()
			for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
				ans, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
				if err != nil {
					t.Fatal(err)
				}
				detail := ans.(map[string]any)
				duties := detail["preserved_obligations"].([]workPreservedObligation)
				if len(duties) != 1 || duties[0].Target != sid || duties[0].Forbids != "archive_or_delete" || duties[0].Field != tc.field || duties[0].SourcePath != "preservation."+tc.field {
					t.Fatal(duties)
				}
				switch tc.name {
				case "branch":
					if !strings.Contains(duties[0].Basis, "original branch") || !strings.Contains(duties[0].Basis, "preservation.unpushed_commit") {
						t.Fatal(duties)
					}
				case "snapshot":
					if !strings.Contains(duties[0].Basis, "original snapshot") || !strings.Contains(duties[0].Basis, "preservation.snapshot_observation") {
						t.Fatal(duties)
					}
				}
				obs := map[string]workPreservedObservation{}
				for _, v := range detail["preserved_observations"].([]workPreservedObservation) {
					obs[v.SourcePath] = v
				}
				wants := map[string]string{"unpushed_branch": "가상 가지 이십사", "unpushed_commit": "2424242424242424242424242424242424242424"}
				if tc.name != "branch" {
					wants = map[string]string{"commit": "7777777777777777777777777777777777777777", "path": "보관 경로 칠", "workspace_copy": "작업 사본 칠", "snapshot_observation.evidence": "그때의 관측 메모 칠"}
					for _, path := range []string{"unpushed", "uncommitted", "snapshot_observation.initiated_by_parent", "snapshot_observation.local_tmp_commit_preserved"} {
						if flag := obs["preservation."+path].Bool; flag == nil || *flag {
							t.Fatal(path)
						}
					}
				}
				for key, want := range wants {
					if obs["preservation."+key].Text != want {
						t.Fatal(key, obs)
					}
				}
			}
			calls := 0
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/api/v1/internal/monitor/sessions/"+other+"/reclaim-workload-pod" {
					t.Error(r.URL.Path)
				}
				json.NewEncoder(w).Encode(map[string]any{"sessionId": other, "outcome": "accepted", "target": map[string]string{"name": "pod", "uid": other, "node": "node", "namespace": "synthetic"}})
			}))
			defer backend.Close()
			again.reclaimURL = backend.URL
			again.reclaimTokenFile = filepath.Join(t.TempDir(), "proof")
			if err := os.WriteFile(again.reclaimTokenFile, []byte("synthetic"), 0600); err != nil {
				t.Fatal(err)
			}
			proofPath := filepath.Join(t.TempDir(), "monitor")
			t.Setenv("MONITOR_LANE_PROOF_FILE", proofPath)
			proof, err := newMonitorProof(proofPath)
			if err != nil {
				t.Fatal(err)
			}
			again.monitorLane = &monitorLaneClient{}
			call := func(target string) map[string]any {
				t.Helper()
				args, _ := json.Marshal(monitorPodTarget{target, "pod", target, "node"})
				result, rpcErr := again.callMonitorReclaim(context.WithValue(ctx, monitorProofKey{}, "Bearer "+proof), workCaller{lane: laneMonitor, incarnation: "m"}, args)
				if rpcErr != nil {
					t.Fatal(rpcErr)
				}
				var payload map[string]any
				item := result.(map[string]any)["content"].([]map[string]any)[0]
				if err := json.Unmarshal([]byte(item["text"].(string)), &payload); err != nil {
					t.Fatal(err)
				}
				return payload
			}
			if got := call(sid); !strings.Contains(fmt.Sprint(got["error"]), "preservation duty") || calls != 0 {
				t.Fatalf("held: %v, calls %d", got, calls)
			}
			if got := call(other); got["outcome"] != "accepted" || calls != 1 {
				t.Fatalf("other: %v, calls %d", got, calls)
			}
			if n := workRow(t, again, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id=? AND response IS NOT NULL", id)["n"].(int64); n == 0 {
				t.Fatal("lost the held result")
			}

		})
	}
}

// The nested booleans #7 states are each carried as the explicit false they
// are, told apart from absence — the sentence map used to skip non-string
// values and then let the slot through as ready.
func TestNestedExplicitFalsesAreCarriedIndividually(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "h-nested"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	seedTaskBook(t, s, id, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		strings.Replace(holdFixtureSeven, `"state":`, `"target":"nested-worker","state":`, 1), id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	s.Close()
	again, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		byPath := map[string]workPreservedObservation{}
		for _, one := range answer.(map[string]any)["preserved_observations"].([]workPreservedObservation) {
			byPath[one.SourcePath] = one
		}
		for _, path := range []string{
			"preservation.snapshot_observation.initiated_by_parent",
			"preservation.snapshot_observation.local_tmp_commit_preserved",
		} {
			one, found := byPath[path]
			if !found {
				t.Fatalf("%s lost %s entirely: %v", lane.lane, path, byPath)
			}
			if one.ValueKind != workObservationBool || one.Bool == nil || *one.Bool {
				t.Fatalf("%s %s is not the explicit false it was: %+v", lane.lane, path, one)
			}
		}
		// A sibling that was never written stays absent.
		if _, found := byPath["preservation.snapshot_observation.remote_confirmed"]; found {
			t.Fatalf("%s invented a nested observation", lane.lane)
		}
		// The non-boolean siblings in the same container survive too.
		for _, path := range []string{
			"preservation.snapshot_observation.at",
			"preservation.snapshot_observation.evidence",
			"preservation.snapshot_observation.state",
		} {
			if _, found := byPath[path]; !found {
				t.Fatalf("%s lost the sibling %s", lane.lane, path)
			}
		}
	}
}

// A credential value is never copied into any container, text column, ordinary
// read or refusal — at any depth — while its non-sensitive siblings survive.
func TestACredentialValueIsNeverCopiedAnywhere(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "h-credential"
	// A harmless synthetic marker standing where a credential would sit.
	const marker = "SYNTHETIC-CREDENTIAL-MARKER-DO-NOT-COPY"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	seedTaskBook(t, s, id, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		`{"preservation":{"state":"remote_preserved","target":"자격 대상",`+
			`"latest":{"branch":"가상 가지","temporary_credentials":"`+marker+`","uncommitted":0,"unpushed":0,"untracked":0},`+
			`"merge_handoff":{"credentials":"`+marker+`","remote":"가상 원격","seq":7,"source":"가상 출처","turn_id":9,"worktrees":"가상 작업트리"},`+
			`"credential_cleanup":"임시 인증 파일을 정리했다고 기록했다.",`+
			`"token_revoked":"아직 정리하지 않았다고 적혀 있다."}}`, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	// Nowhere in the slot does the marker appear.
	for _, table := range []string{
		"sp_work_preserved_observation", "sp_work_preserved_record",
		"sp_work_task_restriction", "sp_work_tasks", "sp_work_turns",
	} {
		var columns []string
		for _, row := range workRows(t, s, "SELECT name FROM pragma_table_info('"+table+"')") {
			columns = append(columns, "coalesce(cast("+row["name"].(string)+" as text),'')")
		}
		got := workRow(t, s, "SELECT count(*) AS n FROM "+table+" WHERE "+
			strings.Join(columns, "||")+" LIKE ?", "%"+marker+"%")["n"].(int64)
		if got != 0 {
			t.Fatalf("the credential marker reached %d row(s) of %s", got, table)
		}
	}
	// And not into the ordinary read either, on either lane.
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		answer, err := s.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		byPath := map[string]workPreservedObservation{}
		for _, one := range answer.(map[string]any)["preserved_observations"].([]workPreservedObservation) {
			if strings.Contains(one.Text, marker) {
				t.Fatalf("%s answered the credential marker at %s", lane.lane, one.SourcePath)
			}
			byPath[one.SourcePath] = one
		}
		// The credential subjects carry their observation, and the two states
		// are told apart.
		if got := byPath["preservation.credential_cleanup"].Text; got != workCleanupRecorded {
			t.Fatalf("%s cleanup state = %q, want %q", lane.lane, got, workCleanupRecorded)
		}
		if got := byPath["preservation.token_revoked"].Text; got != workCleanupNotRecorded {
			t.Fatalf("%s not-cleaned state = %q, want %q", lane.lane, got, workCleanupNotRecorded)
		}
		if got := byPath["preservation.latest.temporary_credentials"].Text; strings.Contains(got, marker) {
			t.Fatalf("%s nested credential leaked: %q", lane.lane, got)
		}
		if got := byPath["preservation.merge_handoff.credentials"].Text; strings.Contains(got, marker) {
			t.Fatalf("%s nested credential leaked: %q", lane.lane, got)
		}
		// Non-sensitive siblings in the same containers survive, including the
		// three zeros and the references.
		for path, want := range map[string]int64{
			"preservation.latest.uncommitted":    0,
			"preservation.latest.unpushed":       0,
			"preservation.latest.untracked":      0,
			"preservation.merge_handoff.seq":     7,
			"preservation.merge_handoff.turn_id": 9,
		} {
			one, found := byPath[path]
			if !found || one.Int == nil || *one.Int != want {
				t.Fatalf("%s lost %s: %+v", lane.lane, path, one)
			}
		}
		for _, path := range []string{
			"preservation.latest.branch", "preservation.merge_handoff.remote",
			"preservation.merge_handoff.source", "preservation.merge_handoff.worktrees",
		} {
			if _, found := byPath[path]; !found {
				t.Fatalf("%s lost the sibling %s", lane.lane, path)
			}
		}
	}
}

func TestHistoricalDutyEvidence(t *testing.T) {
	for _, shape := range []string{"A", "B", "full-commit", "reassigned", "equal-owners", "missing-cursor", "other-commit", "ambiguous-prefix", "other-snapshot", "other-snapshot-commit", "competing-relation", "other-source", "other-artifact"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			s := aSlotOnDisk(t, dir)
			const id = "synthetic-work"
			sid := "worker-" + rand.Text()
			newWorkTask(t, s, id, "create", map[string]any{"session_id": sid})
			workExec(t, s, "UPDATE sp_work_tasks SET status='completed' WHERE id=?", id)
			seq := int64(24)
			rel := workBookSession{ID: sid, Ownership: "owned", Cleanup: "snapshot", Reason: "retain refs/heads/folio and abcdef19", NextOffset: 170, Seq: &seq, EndSeq: &seq}
			const commit = "abcdef19abcdef19abcdef19abcdef19abcdef19"
			payload := map[string]any{"preserve": true, "unpushed_branch": "refs/heads/folio", "unpushed_commit": commit}
			var rest []workBookSession
			snapshot := shape == "B" || strings.HasPrefix(shape, "other-snapshot") || shape == "competing-relation"
			if snapshot {
				seq = 2
				rel.Cleanup = "retained"
				rel.Reason = "dedicated snapshot preserved"
				rel.NextAction = "keep this snapshot"
				rest = []workBookSession{{ID: "research", Ownership: "reused", Purpose: "historical investigation"}}
				workExec(t, s, `INSERT INTO sp_work_session_hold VALUES (?, 'research','completed',1,0,'original-hold')`, id)
				payload = map[string]any{"state": "snapshot", "commit": commit, "path": "folio/tree", "workspace_copy": "denied", "unpushed": false, "do_not_archive_or_delete": true, "snapshot_observation": map[string]any{"at": "2026-11-20", "state": "snapshot", "evidence": "stored snapshot", "initiated_by_parent": false, "local_tmp_commit_preserved": false}}
			}
			workExec(t, s, `INSERT INTO sp_work_task_restriction(task_id,seq,action,target,restrictions,source,quoted,recorded_at,source_path,statement_kind) VALUES(?,1,'read','paper','["one copy"]','separate-review','keep limit','original-time','separate.limits','limit')`, id)
			for n := int64(1); n <= seq; n++ {
				var accepted any
				if !snapshot {
					accepted = n
				}
				workExec(t, s, "INSERT INTO sp_work_turns(task_id,session_seq,requested_at,ended_at,response) VALUES(?,?,'start','end','finished')", id, accepted)
				if !snapshot {
					target := sid
					if shape == "reassigned" && n == 1 {
						target = "previous-worker"
					}
					workExec(t, s, "INSERT INTO sp_work_turn_admin(turn_id,operation_key,operation_target,dispatch_state,dispatched_at) SELECT max(id),?,?,'dispatched','start' FROM sp_work_turns", fmt.Sprint(n), target)
				}
			}
			counts := workRow(t, s, `SELECT count(*) AS turns,count(session_seq) AS sequenced,count(a.turn_id) AS admins,count(a.ticket) AS tickets FROM sp_work_turns t LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE task_id=?`, id)
			wantAssigned := seq
			if snapshot {
				wantAssigned = 0
			}
			if counts["turns"] != seq || counts["admins"] != wantAssigned || counts["sequenced"] != wantAssigned || counts["tickets"] != int64(0) {
				t.Fatal(counts)
			}
			switch shape {
			case "full-commit":
				rel.Reason = "retain refs/heads/folio at " + commit
			case "equal-owners":
				rest = append(rest, workBookSession{ID: "other", Ownership: "owned"})
			case "missing-cursor":
				rel.NextOffset = 0
			case "other-commit":
				rel.Reason = "retain refs/heads/folio and abcdef18"
			case "ambiguous-prefix":
				newWorkTask(t, s, "independent", "other-record", nil)
				seedTaskBook(t, s, "independent", map[string]any{"preservation": map[string]any{"state": "old", "commit": "abcdef1900000000000000000000000000000000"}})
			case "other-snapshot-commit":
				rel.Reason = "dedicated snapshot of fedcba98"
			case "other-snapshot":
				rel.NextAction = "discard this snapshot"
			case "competing-relation":
				rest[0].Cleanup = "retained"
				rest[0].Reason = "preserved this snapshot: folio/tree"
			case "other-artifact":
				workExec(t, s, `INSERT INTO sp_work_preserved_observation(task_id,seq,category,field,source_path,value_kind,text_value,recorded_at)
                  VALUES(?,1,'local','unpushed_commit','preservation.unpushed_commit','text','different saved commit','original-time')`, id)
			case "other-source":
				workExec(t, s, `INSERT INTO sp_work_preserved_obligation VALUES (?,9,'archive_or_delete','preserve','another-worker','independent','preservation.preserve','','earlier')`, id)
			}
			seedTaskBook(t, s, id, map[string]any{"preservation": payload})
			sessions, err := json.Marshal(append([]workBookSession{rel}, rest...))
			if err != nil {
				t.Fatal(err)
			}
			workExec(t, s, "UPDATE sp_work_task_book SET sessions=? WHERE task_id=?", string(sessions), id)
			o := newBookOperator(t, s)
			digest := func() string {
				t.Helper()
				var sum string
				workInTx(t, s, func(tx *sql.Tx) error { var err error; sum, err = workBookInputsDigest(t.Context(), tx); return err })
				return sum
			}
			original := digest()
			code, pre := o.preflight()
			if code != 200 {
				t.Fatal(pre)
			}
			code, run := o.backup()
			if code != 200 || run["backup"].(map[string]any)["integrity_check"] != "ok" {
				t.Fatal(run)
			}
			code, applied := o.apply(run["run_id"].(string))
			if shape != "A" && shape != "B" && shape != "full-commit" {
				if digest() != original || pre["ready"] != false || code != 409 || !workTableIsThere(t, s, "sp_work_task_book") {
					t.Fatalf("pre=%v apply=%v", pre, applied)
				}
				for _, table := range []string{"sp_work_preserved_obligation", "sp_work_preserved_observation", "sp_work_preserved_record"} {
					if workRow(t, s, "SELECT count(*) AS n FROM "+table+" WHERE derived_from='legacy_book'")["n"] != int64(0) {
						t.Fatal(table)
					}
				}
				return
			}
			if pre["ready"] != true || code != 200 {
				t.Fatalf("pre=%v apply=%v", pre, applied)
			}
			s.Close()
			again, err := newManagerWorkDB(dir, false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer again.Close()
			for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
				out, err := again.work(context.Background(), lane, "task_get", workArgs{ID: id})
				if err != nil {
					t.Fatal(err)
				}
				detail := out.(map[string]any)
				prior := detail["restrictions"].([]workTaskRestriction)
				if len(prior) != 1 || prior[0].Source != "separate-review" || prior[0].SourcePath != "separate.limits" || prior[0].Standing != "current" || prior[0].Quoted != "keep limit" || prior[0].RecordedAt != "original-time" {
					t.Fatal(prior)
				}
				duties := detail["preserved_obligations"].([]workPreservedObligation)
				field := "preserve"
				evidence := "session_seq"
				if snapshot {
					field = "do_not_archive_or_delete"
					evidence = "ended_at"
					holds := detail["session_holds"].([]workSessionHold)
					if len(holds) != 1 || holds[0].Session != "research" || holds[0].RecordedAt != "original-hold" || !holds[0].Retained {
						t.Fatal(holds)
					}
				}
				if len(duties) != 1 || duties[0].Target != sid || duties[0].SourcePath != "preservation."+field || duties[0].Forbids != "archive_or_delete" || !strings.Contains(duties[0].Basis, evidence) || strings.Contains(duties[0].Basis, "ticket") || snapshot && strings.Contains(duties[0].Basis, "dispatch") {
					t.Fatal(duties)
				}
				obs := map[string]workPreservedObservation{}
				for _, one := range detail["preserved_observations"].([]workPreservedObservation) {
					obs[one.SourcePath] = one
				}
				if snapshot {
					if obs["preservation.workspace_copy"].Text != "denied" || obs["preservation.unpushed"].Bool == nil || *obs["preservation.unpushed"].Bool || obs["preservation.commit"].Text != commit || obs["preservation.path"].Text != "folio/tree" || obs["preservation.snapshot_observation.evidence"].Text != "stored snapshot" {
						t.Fatal(obs)
					}
				} else if obs["preservation.unpushed_branch"].Text != "refs/heads/folio" || obs["preservation.unpushed_commit"].Text != commit {
					t.Fatal(obs)
				}
				if _, ok := obs["preservation.untracked"]; ok {
					t.Fatal("invented flag")
				}
				t.Log(lane.lane, duties[0].Basis)
			}
			calls := 0
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; http.Error(w, "unexpected reclaim", 500) }))
			defer backend.Close()
			again.reclaimURL = backend.URL
			again.reclaimTokenFile = filepath.Join(t.TempDir(), "local-proof")
			if err := os.WriteFile(again.reclaimTokenFile, []byte("fixture"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := again.reclaimStoredWorker(context.Background(), monitorPodTarget{sid, "pod", sid, "node"}); err == nil || !strings.Contains(err.Error(), "preservation duty") {
				t.Fatal(err)
			}
			if snapshot {
				if _, err := again.reclaimStoredWorker(context.Background(), monitorPodTarget{"research", "pod", "research", "node"}); err == nil || !strings.Contains(err.Error(), "session hold") {
					t.Fatal(err)
				}
			}
			if calls != 0 || workRow(t, again, "SELECT count(*) AS n FROM sp_work_reclaim_claims")["n"] != int64(0) {
				t.Fatal("refusal reached backend or left a claim")
			}

		})
	}
}
