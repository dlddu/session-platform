// The ten tasks the review-wait one-off may touch, and what is recorded on
// each. The engine that applies them is session_work_review_wait_reconcile.go;
// this file is only the list, so what the one-off can reach is one reviewable
// page with no logic on it.
//
// Two kinds of record appear here, and the difference is whether the person can
// do anything right now:
//
//   - A `decision` target carries a real question and the sentences the person
//     may send, so the detail screen has a card they can answer on the spot —
//     pick one, or write their own — and the submission is the ordinary request
//     route, which is the one way out of review. Nothing is written onto the
//     task's closed turn and no words are put in the person's mouth: a choice is
//     a sentence offered, and it becomes their request only when they send it.
//   - A `technical` target is waiting on something that is not a person, so it
//     records the reason, whose move is next, and what ends the wait. Offering a
//     question there would be inventing a decision nobody has to make.
//
// Every reason is what a read actually returned — a pull request's live head,
// that head's own check conclusion and time, whether that head carries the
// human approval status — or what the task's own request recorded. An approval
// that is missing, unconfirmed, on another SHA, or evidenced only by a past CI
// run is not evidence of approval and not evidence of rejection, and the
// reasons say so where it matters.
//
// The pull request facts are transient, so a target that rests on them also
// pins them: the engine refuses to apply one unless the caller passes the same
// head, check conclusion, approval state and mergeability it was written
// against, freshly read. Drift is a skip and a re-judgement, never a write.
package main

import "strconv"

// reviewWaitTarget is one allowlisted task: the identity it was reviewed
// against, the remote evidence it rests on, and the record to write.
type reviewWaitTarget struct {
	id string
	// latestTurnID, taskVersion and turnVersion are the identity. All three were
	// stable across two official reads about an hour apart; the bookkeeping
	// counter was the only thing that moved, which is why it is not here
	// (session_work_review_wait_reconcile.go explains the split).
	latestTurnID int64
	taskVersion  int64
	turnVersion  int64
	// turnEnded is whether that latest turn is over. Pinned because a closed
	// exchange is why a question cannot be written onto the turn, which is what
	// the card on the record exists for.
	turnEnded bool
	// pr is the pull request evidence this target rests on, nil when it rests on
	// none. When set, the caller must pass a freshly read match for it.
	pr *reviewWaitPREvidence
	// wait is the record to write, verbatim.
	wait map[string]any
}

// reviewWaitPREvidence is the transient remote state a target was written
// against. All four are compared, because each of them independently decides
// whether the recorded reason is still true.
type reviewWaitPREvidence struct {
	Number    int    `json:"number"`
	Head      string `json:"head"`
	CISuccess string `json:"ci_success"`
	Approval  string `json:"approval"`
	Mergeable string `json:"mergeable"`
}

// pocketAideRoute is the official approval contract for the Pocket Aide pull
// requests, read from that repository's own branch rules rather than
// remembered: `main` requires both of these status contexts, on the head being
// merged.
const pocketAideRoute = "dlddu/pocket-aide main 필수 상태: ci-success + review/manual-approval (같은 head)"

// prWait builds the record for a task whose next step is a pull request. The
// head and the conclusion are named in the reason because CI or an approval on
// another SHA is evidence about another commit — and resolving a conflict
// changes the head, which voids both.
func prWait(number int, head, ci, when, note string) map[string]any {
	ciLine := "필수 상태 ci-success 가 실패했다(" + when + ")"
	if ci == "success" {
		ciLine = "ci-success 는 성공했으나(" + when + ") 그 head 에 review/manual-approval 상태가 없고, " +
			"head 는 main 과 충돌 상태라 머지될 수 없다"
	}
	return map[string]any{
		"kind": workWaitTechnical,
		"reason": "PR #" + strconv.Itoa(number) + " 의 현재 head " + head + " 에서 " + ciLine + ". " + note +
			" 승인함의 접수·결정·만료는 이 작업에서 미확인이며, 미확인은 승인도 거절도 아니다. " +
			"PR 의 충돌 해소와 CI 재실행은 이 작업의 범위 밖이다.",
		"next_owner": "implementation",
		"release": "같은 PR 의 새 head 에서 ci-success 가 성공하고 그 head 에 review/manual-approval 이 " +
			"붙으면. 다른 SHA 의 CI·승인과 미확인 승인함 기록은 근거로 쓰지 않는다",
		"route": pocketAideRoute,
	}
}

// reviewWaitTargets is the allowlist: the only tasks the one-off can touch.
var reviewWaitTargets = []reviewWaitTarget{
	{
		id: "notification-tab-navigation", latestTurnID: 315,
		taskVersion: 171, turnVersion: 10, turnEnded: true,
		wait: map[string]any{
			"kind": workWaitTechnical,
			"reason": "기존 seq4 의 종료·변경 보존 증거를 기다리는 중이다. seq3 의 종료는 seq4 의 " +
				"종료가 아니므로 근거로 쓰지 않는다.",
			"next_owner": "monitor",
			"release":    "seq4 의 종료 또는 변경 보존 증거가 공식 읽기로 관측되면",
		},
	},
	{
		// The design is settled and the implementation is deliberately held, so
		// the only open question is whether to start reviewing it — which is the
		// person's to answer and needs nothing read first. The card states the
		// settled design so the decision is made against it rather than from
		// memory.
		id: "pocket-aide-chat-binary-attachments", latestTurnID: 372,
		taskVersion: 25, turnVersion: 46, turnEnded: true,
		wait: map[string]any{
			"kind": workWaitDecision,
			"reason": "턴 372 에 보존된 확정 설계: JPEG·PNG·PDF, 파일당 10 MiB·메시지당 20 MiB, " +
				"전송 사본 최대 24시간, 양 플랫폼 검증 기준. 구현은 별도 요청 전까지 보류 상태다.",
			"question": "위 확정 설계대로 구현 검토를 지금 착수할까요?",
			"choices": []any{
				map[string]any{"label": "구현 검토 착수",
					"request_text": "확정된 첨부 설계(JPEG·PNG·PDF, 파일당 10 MiB·메시지당 20 MiB, " +
						"전송 사본 24시간, 양 플랫폼 검증)대로 구현 검토를 착수해 주세요."},
				map[string]any{"label": "설계만 보존하고 보류",
					"request_text": "첨부 기능은 확정 설계를 보존한 채 계속 보류해 주세요. 구현 검토는 착수하지 않습니다."},
				map[string]any{"label": "검증 기준부터 먼저",
					"request_text": "구현 전에 양 플랫폼 검증 기준부터 점검해 주세요. 구현 착수는 그 결과를 보고 결정합니다."},
			},
			"next_owner": workWaitOwnerPerson,
			"release":    "사용자가 이 질문에 답한 요청을 제출하면",
			"route":      "작업 상세 카드에서 선택 또는 직접 입력해 요청 제출",
		},
	},
	{
		id: "pocket-aide-chat-input-draft", latestTurnID: 352,
		taskVersion: 8, turnVersion: 19, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 442, Head: "533182d2e05a6644b2466deacb6effbbc59bf73b",
			CISuccess: "failure", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(442, "533182d2e05a6644b2466deacb6effbbc59bf73b", "failure",
			"2026-11-29T04:53:43Z", "실패한 작업은 Android instrumented test (emulator) 이고, "+
				"그 head 에 review/manual-approval 상태는 없으며 head 는 main 과 충돌 상태다."),
	},
	{
		id: "pocket-aide-chat-message-cursor-pagination", latestTurnID: 362,
		taskVersion: 12, turnVersion: 40, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 444, Head: "762a9cd38b7b65d919cb45d5131a312a4f03a1f3",
			CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(444, "762a9cd38b7b65d919cb45d5131a312a4f03a1f3", "success",
			"2026-11-30T06:26:42Z", ""),
	},
	{
		id: "pocket-aide-chat-preserve-detail-on-tab-switch", latestTurnID: 351,
		taskVersion: 7, turnVersion: 10, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 452, Head: "bd214741689b7cd9cf1fddb6f1edb7554e4aa4d7",
			CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(452, "bd214741689b7cd9cf1fddb6f1edb7554e4aa4d7", "success",
			"2026-11-29T13:33:36Z", ""),
	},
	{
		id: "pocket-aide-chat-session-archive-button", latestTurnID: 353,
		taskVersion: 12, turnVersion: 31, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 439, Head: "36411b3efbad03b044ab6e545c9c36ba624e8a38",
			CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(439, "36411b3efbad03b044ab6e545c9c36ba624e8a38", "success",
			"2026-11-30T04:32:41Z", ""),
	},
	{
		id: "pocket-aide-chat-task-pin", latestTurnID: 355,
		taskVersion: 13, turnVersion: 21, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 454, Head: "4f1b3f8ede3cd91b5e1ad1187e496b60e88d03a6",
			CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(454, "4f1b3f8ede3cd91b5e1ad1187e496b60e88d03a6", "success",
			"2026-11-30T04:47:25Z", ""),
	},
	{
		// The person already accepted this result, so it is not asked again. What
		// is left is getting it in, which is nobody's decision.
		id: "pocket-aide-task-history-list-last-updated", latestTurnID: 335,
		taskVersion: 5, turnVersion: 6, turnEnded: false,
		pr: &reviewWaitPREvidence{Number: 450, Head: "f03dd4e6fc9ff8316a8336039b8d410011576f25",
			CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"},
		wait: prWait(450, "f03dd4e6fc9ff8316a8336039b8d410011576f25", "success",
			"2026-11-29T05:54:20Z", "사용자는 이 결과를 이미 수락했으므로 같은 것을 다시 묻지 않는다; "+
				"남은 것은 반영뿐이다."),
	},
	{
		// The change is preserved and unverified, and which part of it to verify
		// is the person's call. The choices are the scopes that can actually be
		// run against what turn 337 preserved, so the decision is made against
		// the evidence rather than in the abstract.
		id: "session-platform-memory-tiers-16-32", latestTurnID: 337,
		taskVersion: 85, turnVersion: 11, turnEnded: true,
		wait: map[string]any{
			"kind": workWaitDecision,
			"reason": "턴 337 에 보존된 근거: 16·32배와 request=limit 변경이 기존 담당의 로컬 추적 " +
				"파일 9개와 미추적 테스트 1개에 남아 있고, 원래 확인에서는 테스트가 실행되지 않았다.",
			"question": "보존된 그 변경의 어느 범위를 별도 요청으로 검증할까요?",
			"choices": []any{
				map[string]any{"label": "전체 테스트 실행",
					"request_text": "보존된 16·32배·request=limit 변경 전체에 대해 테스트를 실행해 결과를 알려 주세요."},
				map[string]any{"label": "변경 파일만",
					"request_text": "보존된 변경 중 추적 파일 9개와 미추적 테스트 1개로 범위를 한정해 " +
						"테스트를 실행해 주세요."},
				map[string]any{"label": "미실행 테스트 1개만",
					"request_text": "원래 확인에서 실행되지 않은 미추적 테스트 1개만 먼저 실행해 주세요."},
				map[string]any{"label": "검증 없이 보존만",
					"request_text": "지금은 검증하지 않고 보존 상태만 유지해 주세요."},
			},
			"next_owner": workWaitOwnerPerson,
			"release":    "사용자가 이 질문에 답한 요청을 제출하면",
			"route":      "작업 상세 카드에서 선택 또는 직접 입력해 요청 제출",
		},
	},
	{
		id: "session-platform-missing-pod-recovery", latestTurnID: 338,
		taskVersion: 173, turnVersion: 10, turnEnded: true,
		wait: map[string]any{
			"kind": workWaitTechnical,
			"reason": "해당 잔여 수정 요청의 입력과 부분 출력, 로컬 보존 증거만 있고 final·종료는 " +
				"미확인이다(bookkeeping stage=result_recovery). 과거 seq1 등 다른 회차의 종료를 " +
				"이 요청의 종료로 전용하지 않는다.",
			"next_owner": "monitor",
			"release":    "이 요청의 final 또는 종료 증거가 공식 읽기로 관측되면",
		},
	},
}
