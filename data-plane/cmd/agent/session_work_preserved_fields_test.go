package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The eleven unlinked terminal records, as approved synthetic values. They are
// held here, outside any database, so the comparison after conversion is
// against something the conversion never saw. No value below is a real
// identifier and none is a credential: the credential fields carry only the
// observation that cleanup was recorded.
var preservedFieldFixtures = []string{
	`{"state":"summary_in_parent_ledger","full_report":"가상 인쇄 도록에 쓰인 표본, 접지, 색인과 촬영 방향을 조사한 기록.","key_findings":{"claude":"첫 표본의 워터마크는 안쪽 여백에 있었다.","codex":"두 번째 표본의 색인에서 중복 항목을 확인했다.","constraints":"세 번째 표본은 표지 사진만 판독할 수 있었다.","not_performed":"네 번째 표본의 제본 강도는 시험하지 않았다.","proposed_followup":"다섯 번째 표본은 다음 판본과 대조하자는 의견을 남겼다."},"local_source_changes":false,"unpushed":false}`,
	`{"state":"remote_confirmed_by_worker","working_tree_clean":true,"unpushed":false}`,
	`{"state":"remote_confirmed_by_worker","local_source_changes":false,"unpushed":false}`,
	`{"state":"remote_confirmed_by_worker","links":["https://specimen.invalid/panel/fern"]}`,
	`{"state":"remote_confirmed_by_worker","links":["https://specimen.invalid/panel/reed","https://specimen.invalid/proof/reed"]}`,
	`{"state":"worker_verified_remote","links":["https://specimen.invalid/panel/iris"],"working_tree_clean":true,"unpushed":false}`,
	`{"state":"remote_preserved","working_tree_clean":true,"unpushed":false}`,
	`{"state":"squash_result_in_main_and_PR","backup_ref":"refs/heads/specimen-heather","final_cursor":346,"final_seq":4,"local_head":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","remote_original_commits":["bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","cccccccccccccccccccccccccccccccccccccccc"],"remote_recheck":"기록 당시 가상 도록의 원격 대조에서 병합 결과와 보관 참조를 확인했다.","required_extra_files":false,"toolchain":"모의 조판기 2판","credential_cleanup":"검사 종료 때 임시 인증 파일이 제거됐다고 기록했다.","working_tree_clean":true,"unpushed":false}`,
	`{"state":"remote_preserved_worker_verified","app_head":"dddddddddddddddddddddddddddddddddddddddd","platform_head":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","dirty":0,"running_builds_or_pollers":false,"temporary_r_stub_present":false,"unpushed":false,"credential_cleanup":"작업을 마칠 때 임시 인증 설정을 해제했다고 기록했다."}`,
	`{"background_pollers":"none","remote":"기록 당시 도록 교정본이 가상 원격 보관처에 있었고 미전송 변경이 없었다.","source":"작업 종료 메모에 임시 인증 파일 정리를 확인했다고 적혀 있었다.","working_tree":"기록 당시 작업 트리는 깨끗했다."}`,
	`{"state":"remote_verified_by_worker","heads":{"cover":"1111111111111111111111111111111111111111","index":"2222222222222222222222222222222222222222","plates":"3333333333333333333333333333333333333333"},"session_cleanup":"당시 전용 모의 세션 삭제를 확인했다고 기록했다.","credential_cleanup":"당시 검사자가 임시 인증 설정 정리를 확인했다고 적었다.","uncommitted_files":0,"unpushed_commits":0}`,
}

// seedUnlinkedTerminal writes the eleven records onto terminal tasks with no
// official session, no legacy session relation and no dispatch: one cancelled,
// ten completed.
func seedUnlinkedTerminal(t *testing.T, s *managerWorkDB, payloads []string) []string {
	t.Helper()
	var ids []string
	for i, payload := range payloads {
		id := fmt.Sprintf("uf-%02d", i)
		status := workStatusCompleted
		if i == 0 {
			status = workStatusCancelled
		}
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": status})
		workExec(t, s, "UPDATE sp_work_tasks SET session_id=NULL WHERE id=?", id)
		seedTaskBook(t, s, id, map[string]any{})
		workExec(t, s, `UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?`,
			`{"preservation":`+payload+`}`, id)
		ids = append(ids, id)
	}
	return ids
}

// Every field of all eleven records is carried and readable afterwards, on both
// lanes, after a restart — the booleans as booleans, the zero counts as zero,
// the lists as lists, and an absent field as absent.
//
// The loss this pins: these records were refused wholesale because the reader
// accepted only a handful of key names, so 32/32 could not convert at all; and
// when only the prose was carried, a record whose whole content was
// `unpushed=false` or `local_source_changes=false` recovered nothing an owner
// could act on.
func TestEveryObservedPreservationFieldIsCarried(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	ids := seedUnlinkedTerminal(t, s, preservedFieldFixtures)

	o := newBookOperator(t, s)
	// Before the carry the preflight reports these as pending — the conversion
	// carries them inside its own transaction and re-checks there. What must
	// not appear is an unplaceable field: these shapes are all placeable.
	code, report := o.preflight()
	if code != http.StatusOK {
		t.Fatalf("preflight = %d %v", code, report)
	}
	for _, raw := range report["blockers"].([]any) {
		if blocker := raw.(map[string]any); blocker["kind"] == workBookBlockerUnplaceable {
			t.Fatalf("an approved shape was reported unplaceable: %+v", blocker)
		}
	}
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, applied := o.apply(run["run_id"].(string))
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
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
		for i, id := range ids {
			var want map[string]any
			if err := json.Unmarshal([]byte(preservedFieldFixtures[i]), &want); err != nil {
				t.Fatal(err)
			}
			answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
			if err != nil {
				t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
			}
			detail := answer.(map[string]any)
			observed, _ := detail["preserved_observations"].([]workPreservedObservation)
			found := false
			_ = found
			byField := map[string]workPreservedObservation{}
			for _, one := range observed {
				byField[one.Field] = one
			}
			records, _ := detail["preserved_records"].([]workPreservedRecord)
			for field, stated := range want {
				switch field {
				case "state", "target", "source", "basis":
					continue // the record's own facts, checked below
				case "full_report", "key_findings":
					continue // prose, checked below
				}
				// A container is carried as its children, each at its own path,
				// so the container name itself holds nothing.
				switch stated.(type) {
				case []any, map[string]any:
					for _, one := range observed {
						if strings.HasPrefix(one.SourcePath, "preservation."+field+".") ||
							strings.HasPrefix(one.SourcePath, "preservation."+field+"[") {
							found = true
						}
					}
					if !found {
						t.Fatalf("%s %s lost every child of %q", lane.lane, id, field)
					}
					continue
				}
				got, found := byField[field]
				if !found {
					t.Fatalf("%s %s lost the field %q entirely: %+v", lane.lane, id, field, observed)
				}
				if workObservationCredentialFields[field] {
					if got.Text != workObservationRecorded {
						t.Fatalf("%s %s credential field %q carried something other than the observation: %+v",
							lane.lane, id, field, got)
					}
					continue
				}
				switch expected := stated.(type) {
				case bool:
					if got.Bool == nil || *got.Bool != expected {
						t.Fatalf("%s %s %q = %+v, want bool %v", lane.lane, id, field, got, expected)
					}
				case float64:
					if got.Int == nil || *got.Int != int64(expected) {
						t.Fatalf("%s %s %q = %+v, want int %v", lane.lane, id, field, got, expected)
					}
				case string:
					if got.Text != expected {
						t.Fatalf("%s %s %q = %q, want %q", lane.lane, id, field, got.Text, expected)
					}
				default:
					// Lists and objects are carried per element, each at its
					// own path, so the container itself holds no text.
					if listed, isList := expected.([]any); isList {
						for index, item := range listed {
							at := fmt.Sprintf("%s[%d]", field, index)
							element, there := byField[at]
							if !there {
								// Indexed paths are keyed by path, not field.
								for _, one := range observed {
									if one.SourcePath == "preservation."+at {
										element, there = one, true
									}
								}
							}
							if !there {
								t.Fatalf("%s %s lost %s", lane.lane, id, at)
							}
							if text, isText := item.(string); isText && element.Text != text {
								t.Fatalf("%s %s %s = %q, want %q", lane.lane, id, at, element.Text, text)
							}
						}
						continue
					}
				}
				if got.Category == "" {
					t.Fatalf("%s %s %q was filed under no category: %+v", lane.lane, id, field, got)
				}
			}
			// A field nobody wrote is absent, not false and not zero.
			if _, stated := want["dirty"]; !stated {
				if _, found := byField["dirty"]; found {
					t.Fatalf("%s %s invented a dirty observation", lane.lane, id)
				}
			}
			// The record's own facts come through the record rows.
			if state, stated := want["state"].(string); stated {
				kept := false
				for _, one := range records {
					if one.State == state {
						kept = true
					}
				}
				if !kept {
					t.Fatalf("%s %s lost its state %q: %+v", lane.lane, id, state, records)
				}
			}
		}
	}

	// The unique report and the five named findings, each on its own.
	var kept []workPreservedRecord
	workInTx(t, again, func(tx *sql.Tx) error {
		var err error
		kept, err = readPreservedRecords(ctx, tx, ids[0])
		return err
	})
	byPath := map[string]workPreservedRecord{}
	for _, one := range kept {
		byPath[one.SourcePath] = one
	}
	if byPath["preservation.full_report"].ResultText !=
		"가상 인쇄 도록에 쓰인 표본, 접지, 색인과 촬영 방향을 조사한 기록." {
		t.Fatalf("the unique report was lost: %+v", kept)
	}
	for _, role := range []string{"claude", "codex", "constraints", "not_performed", "proposed_followup"} {
		one, found := byPath["preservation.key_findings."+role]
		if !found || one.Role != role || one.ResultText == "" {
			t.Fatalf("the finding filed as %q was lost: %+v", role, kept)
		}
	}
}

// The two minimal counter-examples: a record whose whole content beyond its
// state is one false boolean. Carrying only prose recovers nothing here.
func TestAStateWithOneFalseBooleanStillCarriesThatBoolean(t *testing.T) {
	for _, field := range []string{"unpushed", "local_source_changes"} {
		t.Run(field, func(t *testing.T) {
			s := aSlotOnDisk(t, t.TempDir())
			ctx := context.Background()
			ids := seedUnlinkedTerminal(t, s, []string{
				fmt.Sprintf(`{"state":"remote_confirmed_by_worker","%s":false}`, field),
			})
			o := newBookOperator(t, s)
			if code, report := o.preflight(); code != http.StatusOK {
				t.Fatalf("preflight = %d %v", code, report)
			}
			code, run := o.backup()
			if code != http.StatusOK {
				t.Fatalf("backup = %d %v", code, run)
			}
			if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
				applied["phase"] != workRoundPhaseApplied {
				t.Fatalf("apply = %d %v", code, applied)
			}
			var observed []workPreservedObservation
			workInTx(t, s, func(tx *sql.Tx) error {
				var err error
				observed, err = readPreservedObservations(ctx, tx, ids[0])
				return err
			})
			if len(observed) != 1 {
				t.Fatalf("%s carried %d observations: %+v", field, len(observed), observed)
			}
			one := observed[0]
			if one.Field != field || one.ValueKind != workObservationBool ||
				one.Bool == nil || *one.Bool {
				t.Fatalf("%s was not carried as the false it was: %+v", field, one)
			}
			if one.Category != workObservationLocal {
				t.Fatalf("%s was filed under %q", field, one.Category)
			}
		})
	}
}

// A field this image still cannot place is refused by name, before anything
// changes, and a field whose name says credential is never read for its value.
func TestAnUnplaceableObservationIsStillRefusedByName(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	seedUnlinkedTerminal(t, s, []string{
		`{"state":"remote_preserved","specimen_mounting_jig":"이 이미지가 자리를 모르는 사실."}`,
	})
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	report, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if report["ready"].(bool) {
		t.Fatalf("an unplaceable field reported ready: %v", report)
	}
	named := false
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerUnplaceable && blocker.Value == "specimen_mounting_jig" {
			named = true
			if blocker.Grounds == "" || blocker.Question == "" {
				t.Fatalf("the field was named with nothing to act on: %+v", blocker)
			}
		}
	}
	if !named {
		t.Fatalf("the unplaceable field was not named: %v", report["blockers"])
	}
	before := workRow(t, s, "SELECT count(*) AS n FROM sp_work_task_book")["n"]
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, refused := o.apply(run["run_id"].(string)); code != http.StatusConflict {
		t.Fatalf("apply = %d %v, want 409", code, refused)
	}
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("a refused apply dropped the target")
	}
	for _, table := range []string{"sp_work_preserved_record", "sp_work_preserved_observation"} {
		if n := workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"].(int64); n != 0 {
			t.Fatalf("a refused apply wrote %d rows into %s", n, table)
		}
	}
	if now := workRow(t, s, "SELECT count(*) AS n FROM sp_work_task_book")["n"]; now != before {
		t.Fatalf("the refusal changed the record count")
	}
	// A credential-shaped name is classified by name, never by value.
	if !workObservationSecretShaped("some_token_file") || !workObservationSecretShaped("credential_blob") {
		t.Fatal("a credential-shaped name was not recognised as one")
	}
}

var _ = sql.ErrNoRows
