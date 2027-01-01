package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestWorkReviewPRArtifacts(t *testing.T) {
	const pr = "https://github.com/dlddu/plugin-marketplace/pull/265"
	for _, tc := range []struct {
		name, body    string
		past, current []string
		warn          bool
	}{
		{"missing", pr, nil, nil, true},
		{"ordinary", pr, nil, []string{"report.md", pr + "/files"}, true},
		{"registered", pr, nil, []string{pr}, false},
		{"history", pr, []string{" http://github.com/DLDDU/plugin-marketplace/pull/265/?x=1#ref "}, nil, false},
		{"partial", pr + " " + pr + " [other](" + pr + "1)", nil, []string{pr}, true},
		{"reference", "참고 " + pr, nil, nil, true},
		{"plain", "no PR", nil, []string{"report.md"}, false},
		{"external", "https://example.org/?next=" + pr + " " + pr + "/files " + pr + "x " + pr + "@evil.test", nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			newWorkTask(t, s, "task-a", "c1", map[string]any{"status": workStatusRunning})
			if tc.past != nil {
				mustWork(t, s, "turn_append", map[string]any{"task_id": "task-a", "request_id": "past", "turn": map[string]any{"artifacts": tc.past}})
			}
			turn := mustWork(t, s, "turn_append", map[string]any{"task_id": "task-a", "request_id": "current", "turn": map[string]any{"explanation": tc.body, "artifacts": tc.current}})["turn"].(map[string]any)
			tv, bv := taskGuardsOf(t, s, "task-a")
			review := repoApproval()
			review["basis"] = tc.body
			args := map[string]any{"task_id": "task-a", "request_id": "open", "turn_id": turn["id"], "expected_version": taskVersionOf(t, s, "task-a"), "expected_turn_version": tv, "expected_book_version": bv, "review": review}
			for i, id := range []string{"open", "open", "fresh"} {
				args["request_id"] = id
				out := mustWork(t, s, taskReviewOpenTool, args)
				warning, ok := out["warning"].(string)
				if ok != tc.warn || ok && (!strings.Contains(warning, "artifacts") || strings.Contains(warning, pr)) || out["already_open"] != (i == 2) {
					t.Fatalf("open %d: %v", i, out)
				}
			}
			turns := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any)
			last := turns[len(turns)-1].(map[string]any)
			if len(last["artifacts"].([]any)) != len(tc.current) || last["explanation"] != tc.body || last["question"] != review["question"] {
				t.Fatal(last)
			}
		})
	}
}

func TestReviewPRResponseBoundary(t *testing.T) {
	const pr = "https://github.com/dlddu/plugin-marketplace/pull/265"
	for _, body := range []string{pr + "?token=private#issue", "PR: <" + pr + ">", "[" + pr + "](" + pr + ")"} {
		if got := unlinkedReviewPRs(workTurn{Response: &body}, nil); len(got) != 1 || !got["dlddu/plugin-marketplace#265"] {
			t.Fatal(body, got)
		}
		if got := unlinkedReviewPRs(workTurn{Response: &body, Artifacts: []string{pr}}, nil); len(got) != 0 {
			t.Fatal(got)
		}
	}
	for _, bad := range []string{"https://user@github.com/a/b/pull/2", "https://github.com.evil/a/b/pull/2", "https://github.com/a/b/pull/0", pr + "/commits", pr + "%2Ffiles", pr + "99999999999999999999", "file://github.com/a/b/pull/2", "x" + pr, "https://evil.example/" + pr} {
		if got := unlinkedReviewPRs(workTurn{Response: &bad}, nil); len(got) != 0 {
			t.Fatal(got)
		}
	}
}

func TestWorkReviewPRRepairPreservesOpenDecision(t *testing.T) {
	const pr = "https://github.com/dlddu/plugin-marketplace/pull/265"
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": workStatusRunning})
	review := repoApproval()
	review["basis"] = pr
	first := openOneReview(t, s, "task-a", "repair", review)
	if first["warning"] == nil {
		t.Fatal(first)
	}
	id := first["review"].(map[string]any)["turn_id"]
	tv, bv := taskGuardsOf(t, s, "task-a")
	patch := map[string]any{"task_id": "task-a", "request_id": "ordinary", "turn_id": id, "turn": map[string]any{"artifacts": []string{"note"}}}
	mustWork(t, s, "turn_patch", patch)
	patch["request_id"] = "stale"
	patch["turn"] = map[string]any{"artifacts": []string{pr}}
	patch["expected_turn_version"] = tv
	wantWorkCode(t, s, "turn_patch", patch, "conflict")
	delete(patch, "expected_turn_version")
	delete(patch, "expected_version")
	patch["request_id"] = "merged"
	patch["turn"] = map[string]any{"artifacts": []string{"note", pr}}
	mustWork(t, s, "turn_patch", patch)
	again := mustWork(t, s, taskReviewOpenTool, map[string]any{"task_id": "task-a", "turn_id": id, "request_id": "recheck", "expected_version": taskVersionOf(t, s, "task-a"), "expected_turn_version": tv, "expected_book_version": bv, "review": review})
	if again["warning"] != nil || again["already_open"] != true || !reflect.DeepEqual(first["review"], again["review"]) {
		t.Fatal(again)
	}
}
