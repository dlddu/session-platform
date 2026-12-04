package main

import (
	"testing"
)

// A task at `review` that nobody can act on used to come back as the bare word
// and nothing else. This is the defect the projection exists for, asserted on
// the answer a reader actually gets.
func TestReviewRowWithNoRecordedBasisSaysSoInsteadOfOnlyReview(t *testing.T) {
	s, _ := newTestSessionDB(t)
	seedStoredStatus(t, s, "parked", workStatusReview)

	answer := mustWork(t, s, "task_get", map[string]any{"id": "parked"})["task"].(map[string]any)
	if answer["status"] != workStatusReview {
		t.Fatalf("status = %v, want %s", answer["status"], workStatusReview)
	}
	wait, ok := answer["review_wait"].(map[string]any)
	if !ok {
		t.Fatalf("a task at review came back with no review_wait: %v", answer)
	}
	if wait["kind"] != workWaitUnexplained {
		t.Fatalf("kind = %v, want %s", wait["kind"], workWaitUnexplained)
	}
	if wait["basis"] != "no recorded basis" {
		t.Fatalf("basis = %v, want the honest account of what was found", wait["basis"])
	}
	if wait["next_owner"] != workWaitOwnerPerson {
		t.Fatalf("next_owner = %v; an unexplained row goes to a person", wait["next_owner"])
	}
}

// A task that is not waiting on a judgement gets no wait at all. Attaching an
// empty one to every answer would put a field on most tasks that means nothing.
func TestOnlyATaskShownAtReviewCarriesAWait(t *testing.T) {
	s, _ := newTestSessionDB(t)
	newWorkTask(t, s, "planned-one", "c1", nil)

	answer := mustWork(t, s, "task_get", map[string]any{"id": "planned-one"})["task"].(map[string]any)
	if answer["status"] != workStatusPlanned {
		t.Fatalf("status = %v", answer["status"])
	}
	if _, carried := answer["review_wait"]; carried {
		t.Fatalf("a planned task carries a review wait: %v", answer)
	}
}

// A recorded technical wait explains the row without moving it. The status byte
// is a judgement somebody made, and this projection does not overturn it — the
// way out of review stays the person's own submitted request.
func TestRecordedTechnicalWaitExplainsAReviewRowWithoutResumingIt(t *testing.T) {
	s, _ := newTestSessionDB(t)
	seedStoredStatus(t, s, "ci-parked", workStatusReview)
	mustWork(t, s, "task_get", map[string]any{"id": "ci-parked"})
	seedTaskBook(t, s, "ci-parked", map[string]any{workReviewWaitKey: map[string]any{
		"kind": workWaitTechnical, "reason": "PR #1 의 head 에서 ci-success 실패",
		"next_owner": "implementation", "release": "새 head 에서 ci-success 성공하면",
	}})

	answer := mustWork(t, s, "task_get", map[string]any{"id": "ci-parked"})["task"].(map[string]any)
	if answer["status"] != workStatusReview {
		t.Fatalf("a recorded wait moved the task to %v; nothing here resumes work", answer["status"])
	}
	if storedStatusOf(t, s, "ci-parked") != workStatusReview {
		t.Fatalf("the stored byte was rewritten")
	}
	wait := answer["review_wait"].(map[string]any)
	if wait["kind"] != workWaitTechnical {
		t.Fatalf("kind = %v, want %s", wait["kind"], workWaitTechnical)
	}
	if wait["next_owner"] != "implementation" {
		t.Fatalf("next_owner = %v", wait["next_owner"])
	}
	if wait["reason"] == nil || wait["release"] == nil {
		t.Fatalf("a technical wait without a reason or a release cannot be told from work that stopped: %v", wait)
	}
	// A technical wait offers nothing to answer: telling somebody to wait and
	// asking them a question cannot both be true.
	if _, asked := wait["question"]; asked {
		t.Fatalf("a technical wait put a question in front of the person: %v", wait)
	}
}

// A recorded decision is a card the person can answer on the spot: the question
// and the sentences they may send come back on the first read of the task, with
// the official route beside them.
func TestRecordedDecisionSurfacesTheQuestionAndItsChoices(t *testing.T) {
	s, _ := newTestSessionDB(t)
	seedStoredStatus(t, s, "decide", workStatusReview)
	mustWork(t, s, "task_get", map[string]any{"id": "decide"})
	seedTaskBook(t, s, "decide", map[string]any{workReviewWaitKey: map[string]any{
		"kind":     workWaitDecision,
		"reason":   "턴에 보존된 근거: 변경은 로컬에 있고 테스트는 실행되지 않았다",
		"question": "보존된 변경의 어느 범위를 검증할까요?",
		"choices": []any{
			map[string]any{"label": "전체", "request_text": "보존된 변경 전체에 대해 테스트를 실행해 주세요."},
			map[string]any{"label": "변경 파일만", "request_text": "변경된 파일로 한정해 테스트를 실행해 주세요."},
		},
		"next_owner": workWaitOwnerPerson,
		"release":    "사용자가 답한 요청을 제출하면",
		"route":      "작업 상세 카드에서 선택 또는 직접 입력해 요청 제출",
	}})

	wait := mustWork(t, s, "task_get", map[string]any{"id": "decide"})["task"].(map[string]any)["review_wait"].(map[string]any)
	if wait["kind"] != workWaitDecision {
		t.Fatalf("kind = %v, want %s", wait["kind"], workWaitDecision)
	}
	if wait["question"] != "보존된 변경의 어느 범위를 검증할까요?" {
		t.Fatalf("the question did not come back verbatim: %v", wait["question"])
	}
	offered, _ := wait["choices"].([]any)
	if len(offered) != 2 {
		t.Fatalf("choices = %v, want the two sentences that were recorded", wait["choices"])
	}
	first := offered[0].(map[string]any)
	if first["label"] == nil || first["request_text"] == nil {
		t.Fatalf("a choice came back without something to show or something to send: %v", first)
	}
	if wait["route"] == nil {
		t.Fatalf("a decision without a route leaves the person to find the door themselves: %v", wait)
	}
	if wait["next_owner"] != workWaitOwnerPerson {
		t.Fatalf("next_owner = %v, want the person", wait["next_owner"])
	}
}

// What the record must say to be acted on, and what each refusal reports. A
// malformed statement is reported rather than guessed at — the row stays
// unexplained, which is what sends somebody to look.
func TestAMalformedRecordedWaitIsReportedRatherThanGuessedAt(t *testing.T) {
	real := map[string]any{"label": "진행", "request_text": "계속 진행해 주세요."}
	for name, record := range map[string]any{
		"not an object":             "waiting",
		"no kind":                   map[string]any{"reason": "r", "next_owner": "o", "release": "x"},
		"unknown kind":              map[string]any{"kind": "parked", "reason": "r", "next_owner": "o", "release": "x"},
		"no reason":                 map[string]any{"kind": workWaitTechnical, "next_owner": "o", "release": "x"},
		"no next owner":             map[string]any{"kind": workWaitTechnical, "reason": "r", "release": "x"},
		"no release":                map[string]any{"kind": workWaitTechnical, "reason": "r", "next_owner": "o"},
		"technical that asks":       map[string]any{"kind": workWaitTechnical, "reason": "r", "next_owner": "o", "release": "x", "question": "정말요?"},
		"decision with no question": map[string]any{"kind": workWaitDecision, "reason": "r", "next_owner": "o", "release": "x", "route": "경로", "choices": []any{real}},
		"decision with no route":    map[string]any{"kind": workWaitDecision, "reason": "r", "next_owner": "o", "release": "x", "question": "무엇을 할까요?", "choices": []any{real}},
		"decision with no choice":   map[string]any{"kind": workWaitDecision, "reason": "r", "next_owner": "o", "release": "x", "route": "경로", "question": "무엇을 할까요?"},
		"decision offering only free input": map[string]any{"kind": workWaitDecision, "reason": "r",
			"next_owner": "o", "release": "x", "route": "경로", "question": "무엇을 할까요?",
			"choices": []any{map[string]any{"label": "직접 입력", "request_text": "직접 입력"}}},
	} {
		statement := readReviewWaitRecord(map[string]any{workReviewWaitKey: record})
		if !statement.present {
			t.Fatalf("%s: a record that is there read as silence", name)
		}
		if statement.stated {
			t.Fatalf("%s: acted on a statement it should have refused", name)
		}
		if statement.why == "" {
			t.Fatalf("%s: refused without saying why", name)
		}
	}
}

// Two statements about the same thing are a disagreement for a person to
// settle, not a tie for this code to break.
func TestTwoRecordedWaitsDisagreeRatherThanOneWinning(t *testing.T) {
	s, _ := newTestSessionDB(t)
	seedStoredStatus(t, s, "two-ways", workStatusReview)
	mustWork(t, s, "task_get", map[string]any{"id": "two-ways"})
	seedTaskBook(t, s, "two-ways", map[string]any{
		workReviewWaitKey: map[string]any{"kind": workWaitTechnical, "reason": "r",
			"next_owner": "implementation", "release": "x"},
		workTechnicalWaitKey: map[string]any{"owner": "ci", "due": "내일", "retry": true},
	})

	wait := mustWork(t, s, "task_get", map[string]any{"id": "two-ways"})["task"].(map[string]any)["review_wait"].(map[string]any)
	if wait["kind"] != workWaitUnexplained {
		t.Fatalf("kind = %v; two statements that disagree go to a person", wait["kind"])
	}
	if wait["next_owner"] != workWaitOwnerPerson {
		t.Fatalf("next_owner = %v", wait["next_owner"])
	}
}

// An open review still wins: a question the person already holds is not
// replaced by a wait recorded beside it.
func TestAnOpenReviewOutranksARecordedWait(t *testing.T) {
	s, _ := newTestSessionDB(t)
	id := "asked"
	newWorkTask(t, s, id, "c1", map[string]any{"status": workStatusRunning})
	openOneReview(t, s, id, "one", map[string]any{
		"target": "repo", "scope": "이 PR 하나", "route": "공식 승인함",
		"question": "이대로 머지할까요?", "basis": "CI 가 통과했다",
		"choices": []any{map[string]any{"label": "머지", "request_text": "머지해 주세요."}},
	})

	wait := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)["review_wait"].(map[string]any)
	if wait["kind"] != workWaitDecision {
		t.Fatalf("kind = %v, want %s", wait["kind"], workWaitDecision)
	}
	if wait["basis"] != "details."+workReviewKey {
		t.Fatalf("basis = %v, want the open review", wait["basis"])
	}
	if wait["question"] != "이대로 머지할까요?" {
		t.Fatalf("question = %v", wait["question"])
	}
}

// The shipped allowlist is checked as data: the ten ids it is allowed to touch,
// and every record well-formed by the same reader the screen uses. A target
// whose record this image would answer as unexplained would trade a bare
// `review` for a bare `review` with a field on it.
func TestTheShippedAllowlistIsTenWellFormedTargets(t *testing.T) {
	want := []string{
		"notification-tab-navigation",
		"pocket-aide-chat-binary-attachments",
		"pocket-aide-chat-input-draft",
		"pocket-aide-chat-message-cursor-pagination",
		"pocket-aide-chat-preserve-detail-on-tab-switch",
		"pocket-aide-chat-session-archive-button",
		"pocket-aide-chat-task-pin",
		"pocket-aide-task-history-list-last-updated",
		"session-platform-memory-tiers-16-32",
		"session-platform-missing-pod-recovery",
	}
	if len(reviewWaitTargets) != len(want) {
		t.Fatalf("the allowlist holds %d targets, want %d", len(reviewWaitTargets), len(want))
	}
	seen := map[string]bool{}
	for index, target := range reviewWaitTargets {
		if target.id != want[index] {
			t.Fatalf("target %d is %q, want %q", index, target.id, want[index])
		}
		if seen[target.id] {
			t.Fatalf("%s is listed twice", target.id)
		}
		seen[target.id] = true
		if target.latestTurnID < 1 || target.taskVersion < 1 || target.turnVersion < 1 {
			t.Fatalf("%s pins no identity to be checked against", target.id)
		}
		statement := readReviewWaitRecord(map[string]any{workReviewWaitKey: target.wait})
		if !statement.stated {
			t.Fatalf("%s: the record would not explain the wait (%s)", target.id, statement.why)
		}
		if statement.wait.Kind == workWaitDecision && len(statement.wait.Choices) == 0 {
			t.Fatalf("%s: a decision with nothing to send", target.id)
		}
		if target.pr == nil {
			continue
		}
		if target.pr.Number < 1 || len(target.pr.Head) != 40 ||
			target.pr.CISuccess == "" || target.pr.Approval == "" || target.pr.Mergeable == "" {
			t.Fatalf("%s: incomplete pull request evidence %+v", target.id, *target.pr)
		}
		if target.pr.Approval == reviewWaitApprovalUnchecked {
			t.Fatalf("%s: rests on an approval nobody read", target.id)
		}
	}
	// The two the person has to decide, and the eight that are waiting on
	// something that is not a person. Kept as an assertion because it is the
	// split the whole reconciliation was reviewed on.
	decisions := 0
	for _, target := range reviewWaitTargets {
		if kind, _ := target.wait["kind"].(string); kind == workWaitDecision {
			decisions++
		}
	}
	if decisions != 2 {
		t.Fatalf("%d targets ask the person something, want 2", decisions)
	}
}
