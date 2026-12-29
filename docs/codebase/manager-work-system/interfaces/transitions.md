# 상태 전이·검토·종단 — 하위 영역 인터페이스

상태가 어떻게 움직일 수 있는지 정한다. 저장된 행을 표시 상태로 해석하는 규칙, 검토의 여닫기, 완료 판정, 취소 백필이 여기 있다. 2026-12-12에 AC-N15의 사건 표·사건별 증거 검사·전이 의도 테이블·트리거를 걷어냈으므로, 상태는 쓰는 쪽이 version CAS 아래 쓴 값이고 이 영역이 지키는 것은 검토의 울타리다.

코드 위치: `data-plane/cmd/agent/` `session_work_request_decisions.go`, `session_work_review.go`, `session_work_open_decision.go`, `session_work_review_turn_validation.go`, `session_work_completion.go`, `session_work_cancel.go`.

## setWorkTaskStatus

- **방식**: 함수 호출
- **코드 위치**: `session_work_review.go` `setWorkTaskStatus(ctx, tx, task, status, now) (workTask, error)`
- **소비 하위 영역**: 이 영역(검토 세 호출). 작업·턴 기록의 `putWorkTask`, 세션 밖 경로의 `receiveReviewAnswerOnReviewTask`, 취소 백필의 `writeCancelledTask`는 같은 모양의 UPDATE를 각자 쓴다
- **입력**: 지금 행, 도착 상태
- **출력**: 옮겨진 작업(version +1)
- **실패**: 0행 영향이면 `conflict`(version이 그 사이 움직였다)
- **지켜야 할 조건**: 상태 쓰기는 모두 version을 WHERE에 넣는 한 문장이다. 의도 행이나 사건 이름은 없다(스키마 버전 6). 버전 4·5 슬롯에 남은 전이 트리거는 열 때 지운다(`session_work.go` `workTransitionFenceDrops`).
- **사용 용어**: [작업 상태](../glossary.md#작업-상태-work-status)

## task_put의 상태 쓰기

- **방식**: 함수 호출
- **코드 위치**: `session_work_tasks.go` `putWorkTask`, `refuseToEnterReviewWithoutTheQuestion`, `refuseToLeaveReviewWithoutTheAnswer`, `workStatusKeepsAQuestionOpen`
- **소비 하위 영역**: 작업·턴 기록(`putWorkTask`)
- **지켜야 할 조건**:
    - 새 작업은 `review` 말고는 어느 상태로든 만들 수 있다. 이미 있는 작업은 version이 맞으면 아래 제약 말고는 어느 상태로든 옮길 수 있다 — 끝난 작업도 `task_put`으로는 다시 움직인다.
    - `review`로는 옮길 수 없다(`conflict`). 질문을 함께 적는 `task_review_open`만 옮긴다. 이미 `review`로 보이는 작업을 고치는 쓰기는 받는다.
    - 표시상 `review`인 작업은 `review` 말고는 쓸 수 없다. 떠나는 길은 사람의 요청 저장뿐이다.
    - 열린 검토 기록이 있는 작업은 `running`·`completed`로 옮길 수 없다(`planned`·`unknown`은 질문을 열어 둔 채라 받는다). 검토 호출이 닫는다.
    - 표시된 상태를 그대로 다시 쓰면 디스크의 옛 바이트(이 이미지가 모르는 값)를 지킨다. 이때 답은 표시 상태로 한다(`resolveWorkTaskAnswer`).

## 표시 상태 해석

- **방식**: 함수 호출
- **코드 위치**: `session_work_review.go` `resolveWorkTaskAnswer`, `workTaskAnswer` · `session_work_views.go` `projectUnknownWorkStatus`
- **소비 하위 영역**: 작업·턴 기록(읽기·쓰기 전부), 세션 밖 경로(`workStatusAsShown`이 이 함수에 묻는다), 모니터 회차, 이 영역
- **출력**: `workTaskAnswer` — 합의 컬럼과 해석된 상태. 디스크 값을 해석해야 했을 때만 `stored_status`와 `status_basis`가 붙는다.
- **지켜야 할 조건**:
    - 이 이미지가 모르는 값으로 저장된 행은 `unknown`이다. 옛 이미지가 쓴 `blocked`도 여기에 든다([blocked](../retired-terms.md#blocked-작업-상태), 2026-12-12 퇴역).
    - 기장의 `technical_wait`는 읽지 않는다([기술적 대기](../retired-terms.md#기술적-대기-technical-wait), 2026-12-12 퇴역).
    - 이 이미지가 모르는 값은 `unknown`으로 투영한다.
    - 같은 규칙의 SQL 사본이 [트리거](#이-영역의-ddl)에 있다.
- **사용 용어**: [검토](../glossary.md#검토-review)

## 상태 상수와 필터

- **방식**: 함수 호출 (상수·함수)
- **코드 위치**: `session_work_review.go` 상수 `workStatusPlanned`·`Running`·`Review`·`Completed`·`BlockedLegacy`, `workStatusFilter` · `session_work_request_decisions.go` `workStatusCancelled`
- **소비 하위 영역**: 저장소(`workStatuses` 목록과 도구 정의), 작업·턴 기록, 세션 밖 경로
- **지켜야 할 조건**: 상태 **목록**(`workStatuses`)은 저장소의 `session_work.go`에 있고, 상태 **이름 상수**는 이 영역에 있다. 새 상태를 더하면 두 곳을 함께 고친다.

## 검토 기록 읽기

- **방식**: 함수 호출 (공유 데이터 `sp_work_task_book.details`)
- **코드 위치**: `session_work_review.go` `readReviewDetails`, `writeReviewDetails`, `openReviewOf`, `sameReviewSubject`, `reviewSubjectLine`, `appendReviewHistory` · `session_work_request_decisions.go` `openReviewTarget` · `session_work_open_decision.go` `workDecisionTail`, `preserveOpenDecision`
- **소비 하위 영역**:
    - 작업·턴 기록: `openReviewOf`, `readReviewDetails`, `reviewSubjectLine`
    - 세션 밖 경로: `openReviewTarget`, `workDecisionTail`
    - 부모 기장: `task_book_put`이 기장을 통째로 바꿀 때 `preserveOpenDecision`이 열린 검토를 지킨다
- **지켜야 할 조건**:
    - 열린 검토는 기장 `details.review`, 닫힌 검토는 `details.review_history`에 있다.
    - `writeReviewDetails`는 `details`만 바꾸고 stage·owner·sessions는 그대로 둔다.
    - 이력은 넘치면 앞에서부터 통째로 버린다.

## 요청 결정 읽기

- **방식**: 함수 호출 (공유 데이터 `sp_work_review_answer_decision`, `sp_work_turn_origin`)
- **코드 위치**: `session_work_request_decisions.go` `latestRequestTurnOf`, `decisionOfTurn`, `reviewAnswerDecision`
- **소비 하위 영역**: 결과 수거(`terminalDecisionResult` 등)
- **지켜야 할 조건**: 사람의 최신 답은 모양이 아니라 **출처**로 찾는다 — `review_answer`, 옛 행의 `app_request`·`user_request`를 모두 센다(`workPersonOriginsSQL`). 결정 행은 검토 답변 경로가 쓰고, 이 영역은 읽기만 한다.

## 턴 질문·발송 검증

- **방식**: 함수 호출
- **코드 위치**: `session_work_review_turn_validation.go` `validateTurnQuestion`, `validateQuestionOffers`
- **소비 하위 영역**: 작업·턴 기록(`appendWorkTurn`, `patchWorkTurn`)
- **지켜야 할 조건**:
    - 턴 하나는 질문 하나와 그 초안들을 가진다. 그 질문을 적는 것은 검토 열기뿐이고, 턴 쓰기에서 이 검증까지 오는 질문은 지우는 것이다(`refuseQuestionOutsideReview`가 먼저 막는다).
    - 발송된 턴의 `session_seq`·`response`는 이 영역이 검증하지 않는다 — 턴 쓰기가 아예 쓰지 못하고, [수거](results.md#turn_collect)가 쓴다(2026-12-12).

## 완료 판정

- **방식**: 함수 호출 (공유 데이터 `sp_work_completion_verdict`)
- **코드 위치**: `session_work_completion.go` `workCompletionVerdictDDL`, `workCompletionVerdict`, `bookVerdict`, `recordCompletionVerdict`, `requireCompletionVerdict`, `noRemainingWork`
- **소비 하위 영역**: 부모 기장(`putWorkLegacy`가 `completion_verdict`(또는 옛 `completion_check`)를 받으면 `recordCompletionVerdict`, `readWorkLegacy`가 마지막 판정을 기장 답에 싣는다), 작업·턴 기록(`putWorkTask`가 `completed`로 들어갈 때 `requireCompletionVerdict`), 이 영역(`closeTaskReview`의 완료), 결과 수거(`requireCollectedResult`·`currentResultTurn`·`terminalDecisionResult`)
- **지켜야 할 조건**:
    - 완료 판정은 결과 턴·기준·근거를 모두 요구하고, 기장의 `criteria_met: true`와 빈 `remaining`이 함께 있어야 한다.
    - 결과 턴은 이 작업의 수거되고 닫힌 것이어야 하고, 마지막 결과보다 나중에 온 사람의 요청이 답해지지 않은 채 남아 있으면 거절된다.
    - 기준은 작업에 **지금** 적힌 완료 기준과 글자 그대로 같아야 한다. 수거 시점의 기준을 복사해 두지 않는다(버전 8).
    - 작업마다 한 행이고 새 판정이 덮어쓴다. 기장이 남은 일을 말하면 지운다.
    - 판정할 결과는 이 작업의 수거되고 닫힌 결과 턴이면 된다. 사람의 `accept` 결정이 가리키는 결과로 좁히지 않는다(AC-N19).
    - 완료로 들어가는 쓰기는 판정 행이 있고 그 기준이 쓰기 뒤 작업에 남을 기준과 같아야 한다(`requireCompletionVerdict`). 이미 `completed`인 작업의 갱신은 묻지 않는다.
- **사용 용어**: [완료 판정](../glossary.md#완료-판정-completion-verdict)

## runReviewTool

- **방식**: 함수 호출
- **코드 위치**: `session_work_review.go` `runReviewTool`, `openTaskReview`, `closeTaskReview`, `reviewAnsweredByAReviewAnswer`, `requireCompletableTask`, `setWorkTaskStatus`, `reviewToolDefinitions`, `validateReviewTool`, `session_work_review_return.go` `returnTaskReview`
- **소비 하위 영역**: 저장소(도구 분배, 도구 목록), 부모 기장·직접 진행(도구 이름 상수로 직접 진행에서 옮기지 않는 호출을 가린다)
- **입력**: `task_review_open`은 `workReviewInput`(target·scope·route·question·basis·choices 전부 필수), `task_review_return`은 `inquiry_turn_id`·`undecided`와 선택 `explanation_turn_id`, `resume`·`complete`는 `workReviewOutcome`
- **출력**: 작업과 검토 기록. 같은 target·scope·route가 이미 열려 있으면 오류가 아니라 `already_open: true`를 싣고 아무것도 쓰지 않는다.
- **실패**: 다른 사안이 열려 있음 `conflict`, 끝난 작업(`completed`·`cancelled`)에 열기 `conflict`, 끝난 턴이나 마지막이 아닌 턴에 열기 `conflict`, 표시상 `review`인데 닫기 `conflict`(검토 답변이 먼저)
- **지켜야 할 조건**:
    - 질문과 상태는 한 트랜잭션에 함께 쓰인다.
    - 끝난 작업은 다시 열지 않는다 — 정정은 새 작업이다(2026-12-11). 열린 검토가 있으면 같은 사안은 `already_open`, 다른 사안은 `conflict`다.
    - 되묻기만 한 답 뒤에는 `task_review_return`이 열린 검토를 다시 보인다. 그 문의까지의 답은 `offerStands`가 답으로 세지 않는다(`reviewReturnedThrough`).
    - 닫기는 열린 검토 **뒤에** 저장된 검토 답변(`reviewAnsweredByAReviewAnswer`)이 있어야 한다. 예외는 하나 — 이미 재개된 `running` 작업의 `complete`는 열린 검토 없이 받는다.
    - `complete`는 원래 기준의 그대로 인용, 빈 `remaining`, 열린 요청 턴 없음(`requireCompletableTask`), 모니터의 완료 판정(`requireCompletionVerdict`)을 본다. `evidence`는 사람의 답에서 모니터가 읽은 것이고, `accepted`·`accepted_turn_id`·`accepted_request`는 선택이며 닫힌 검토 이력에 적힐 뿐이다(`accepted: false`만 거절). 사람이 고른 선택이 `accept`인지는 읽지 않는다(AC-N19).

## backfillCancelledTasks

- **방식**: 함수 호출
- **코드 위치**: `session_work_cancel.go` `backfillCancelledTasks`, `readCancelCandidates`, `readCancelEvidence`, `cancelStatementOf`, `writeCancelledTask`, `cleanCancelTitle`, `originalTitleOf`, `taskCancelBackfillDefinition`
- **소비 하위 영역**: 저장소(도구 분배), 작업·턴 기록(`originalTitleOf`)
- **입력**: `request_id`, `after_id`, `limit`(기본 20), `dry_run`
- **지켜야 할 조건**:
    - `completed`이면서 기장에 `cancelled: true`나 `cancellation` 객체가 있는 작업만 `cancelled`로 옮긴다.
    - 제목의 `[취소]` 접두를 떼고, 원래 제목을 `sp_work_task_title_original`에 처음 한 번만 남긴다.

## 이 영역의 DDL

- **방식**: 공유 데이터 (트리거와 테이블 정의를 저장소가 모아 만든다)
- **코드 위치**:
    - `session_work_open_decision.go` `workReviewDecisionDDL`: 트리거 `sp_work_review_refuses_turn`·`sp_work_review_preserves_offer`
    - `session_work_review_return.go` `workReviewReturnDDL`: `sp_work_review_return`, 트리거 `sp_work_review_preserves_returned_offer`
    - `session_work_completion.go` `workCompletionVerdictDDL`: `sp_work_completion_verdict`(버전 9에서 `sp_work_completion_check`의 이름을 바꿨다. 버전 7까지 있던 `sp_work_result_check`·`sp_work_check_source`와 기준 복사 트리거 `sp_work_capture_result_criteria`는 지웠다)
- **소비 하위 영역**: 저장소(`workSchemaLive`)
- **지켜야 할 조건**:
    - 트리거 본문은 DB에 저장된 텍스트다. Go 상수를 바꿔도 이미 만들어진 슬롯에는 반영되지 않는다.
    - 검토 트리거 둘은 `review` 작업을 막는다. 질문·선택지 트리거는 옛 결정 판정을 SQL로 다시 적었다(`legacyDecisionPredicate`).
    - 더 자세한 내용은 [검토 트리거와 옛 상태 해석](../../complexity.md#검토-트리거와-옛-상태-해석)에 있다.
