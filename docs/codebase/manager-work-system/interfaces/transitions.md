# 상태 전이·검토·종단 — 하위 영역 인터페이스

상태가 어떻게 움직일 수 있는지 정한다. 사건 표, 전이 의도, 저장된 행을 표시 상태로 해석하는 규칙, 검토의 여닫기, 완료 확인, 취소 백필이 여기 있다. 다른 영역은 상태를 쓰기 전에 이 영역에 묻고, 이 영역의 트리거가 묻지 않은 쓰기를 막는다.

코드 위치: `data-plane/cmd/agent/` `session_work_transitions.go`, `session_work_review.go`, `session_work_open_decision.go`, `session_work_review_turn_validation.go`, `session_work_completion.go`, `session_work_cancel.go`.

## recordWorkTransition

- **방식**: 함수 호출 (공유 데이터 `sp_work_transition_intent`)
- **코드 위치**: `session_work_transitions.go` `recordWorkTransition(ctx, tx, task, shown, event, to, toVersion, evidence, now) error`, 표 `workTransitions`, `workTransitionFor`, `workTransitionAdvice`, `translateWorkTransitionAbort`, `workTransitionEvidence`
- **소비 하위 영역**:
    - 작업·턴 기록: `putWorkTask`
    - 세션 밖 경로: 요청 저장의 `receive_request`(`session_work_views.go` `receiveRequestOnReviewTask`)
    - 이 영역: 검토 세 호출(`setWorkTaskStatus`), 취소 백필(`writeCancelledTask`)
- **입력**: 지금 행, 표시 상태(`shown`), 사건, 도착 상태, 도착 version, 증거
- **출력**: 오류만. 성공하면 같은 트랜잭션에 의도 행이 있다.
- **실패**: 표에 없는 사건 `invalid_argument`, 출발 상태가 맞지 않거나 증거가 빠짐 `conflict`(지금 열린 이동을 `workTransitionAdvice`로 안내), 도착이 `unknown`이면 거절
- **지켜야 할 조건**:
    - 상태를 바꾸는 쓰기는 모두 이 함수를 먼저 불러야 한다. 부르지 않으면 트리거가 SQLite `ABORT`로 막는다.
    - 그 메시지는 `translateWorkTransitionAbort`를 거친 것만 밖으로 나간다.
    - 같은 `(task_id, to_version)`의 둘째 의도는 기본 키 충돌로 경합을 드러낸다.
- **사건 표**: 11행이다. 일으키는 쪽은 표의 `actor` 문장이 정한다.
    - `create`·`amend`·`claim`·`hold`·`ask`·`resume`·`complete`·`accept_and_complete`·`cancel`: 모니터
    - `cancel`은 `planned`·`running`에서만 나간다. 끝난 작업(`completed`·`cancelled`)에서 나가는 사건은 백필 하나뿐이다(2026-12-11).
    - `receive_request`: 사람의 제출
    - `cancel_backfill`: 일회성 취소 백필
    - `amend`는 같은 상태 갱신이라 version을 든 누구나 쓴다.
    - `hold`(`running` → `running`, 기술적 대기)는 표에 있지만, 이 이미지에서 그 사건을 고르는 코드가 없다. `workEventForGenericWrite`는 같은 상태를 `amend`로 고른다. **확인 필요**
- **사용 용어**: [전이 이벤트](../glossary.md#전이-이벤트-work-event), [작업 상태](../glossary.md#작업-상태-work-status)

## task_put이 고르는 사건

- **방식**: 함수 호출
- **코드 위치**: `session_work_transitions.go` `workEventForGenericWrite(shown, target)`, `requireGenericWriteEvidence`, `taskLatestTurnWasActuallyTaken`, `taskCarriesACancellation`, `taskCarriesAnOutcome`, `taskHasAnInstruction`, `turnBelongsToTask`
- **소비 하위 영역**: 작업·턴 기록(`putWorkTask`)
- **고르는 사건**: 같은 상태 → `amend`. 그 밖의 출발 → 도착:

| 출발 | 도착 | 사건 |
|---|---|---|
| `planned` | `running` | `claim` |
| `running` | `completed` | `complete` |
| `planned`·`running` | `cancelled` | `cancel` |

나머지 쌍은 bare `task_put`으로 갈 수 없고, 검토 세 호출이나 요청 경로를 거쳐야 한다.

- **지켜야 할 조건**:
    - `claim`은 작업의 최신 턴이 다음을 모두 갖춰야 한다: 열린 지시, 살아 있는 claim, `dispatched` 발송, 관측된 접수 seq.
    - `complete`는 지금 결과 턴에 묶인 완료 확인([requireCompletionCheck](#완료-확인))을 요구한다.
    - `cancel`은 최신 `cancel` 결정과 기장의 구조화된 중단 진술을 요구한다.

## 표시 상태 해석

- **방식**: 함수 호출
- **코드 위치**: `session_work_review.go` `resolveWorkTaskAnswer`, `resolveWorkStatus`, `workTaskAnswer`, `workTaskInputStatus`, `readTechnicalWait`, `taskHasOpenQuestion`, `legacyBasisSuffix`
- **소비 하위 영역**: 작업·턴 기록(읽기·쓰기 전부), 세션 밖 경로(`workStatusAsShown`이 이 함수에 묻는다), 모니터 회차, 이 영역
- **출력**: `workTaskAnswer` — 합의 컬럼과 해석된 상태. 디스크 값을 해석해야 했을 때만 `stored_status`와 `status_basis`가 붙는다.
- **지켜야 할 조건**:
    - 옛 `blocked` 행은 다음 순서로 따져 `review` 또는 `running`이 된다.
        1. 열린 검토
        2. 닫히지 않은 질문
        3. `technical_wait`의 owner·due·retry 세 사실
        4. 아무 진술 없음
    - 이 이미지가 모르는 값은 `unknown`으로 투영한다.
    - 같은 규칙의 SQL 사본이 [트리거](#이-영역의-ddl)에 있다.
- **사용 용어**: [기술적 대기](../glossary.md#기술적-대기-technical-wait), [검토](../glossary.md#검토-review)

## 상태 상수와 필터

- **방식**: 함수 호출 (상수·함수)
- **코드 위치**: `session_work_transitions.go` 상수 `workStatusPlanned`·`Running`·`Review`·`Completed`·`Cancelled`·`BlockedLegacy`, 사건 상수 `workEvent*` · `session_work_review.go` `workStatusFilter`
- **소비 하위 영역**: 저장소(`workStatuses` 목록과 도구 정의), 작업·턴 기록, 세션 밖 경로
- **지켜야 할 조건**: 상태 **목록**(`workStatuses`)은 저장소의 `session_work.go`에 있고, 상태 **이름 상수**는 이 영역에 있다. 새 상태를 더하면 두 곳을 함께 고친다.

## 검토 기록 읽기

- **방식**: 함수 호출 (공유 데이터 `sp_work_task_book.details`)
- **코드 위치**: `session_work_review.go` `readReviewDetails`, `writeReviewDetails`, `openReviewOf`, `sameReviewSubject`, `reviewSubjectLine`, `appendReviewHistory` · `session_work_transitions.go` `openReviewTarget` · `session_work_open_decision.go` `workDecisionTail`, `preserveOpenDecision`
- **소비 하위 영역**:
    - 작업·턴 기록: `openReviewOf`, `readReviewDetails`, `reviewSubjectLine`
    - 세션 밖 경로: `openReviewTarget`, `workDecisionTail`
    - 부모 기장: `task_book_put`이 기장을 통째로 바꿀 때 `preserveOpenDecision`이 열린 검토를 지킨다
- **지켜야 할 조건**:
    - 열린 검토는 기장 `details.review`, 닫힌 검토는 `details.review_history`에 있다.
    - `writeReviewDetails`는 `details`만 바꾸고 stage·owner·sessions는 그대로 둔다.
    - 이력은 넘치면 앞에서부터 통째로 버린다.

## 요청 결정 읽기

- **방식**: 함수 호출 (공유 데이터 `sp_work_request_decision`, `sp_work_turn_origin`)
- **코드 위치**: `session_work_transitions.go` `latestRequestTurnOf`, `decisionOfTurn`, `workRequestDecision`, `storedRequestOfTurn`
- **소비 하위 영역**: 결과 수거(`terminalDecisionResult` 등), 이 영역(검토 닫기, `cancel`)
- **지켜야 할 조건**: 사람의 최신 요청은 모양이 아니라 **출처**(`app_request`)로 찾는다. 결정 행은 요청 경로가 쓰고, 이 영역은 읽기만 한다.

## 턴 질문·발송 검증

- **방식**: 함수 호출
- **코드 위치**: `session_work_review_turn_validation.go` `validateTurnQuestion`, `validateQuestionOffers`, `workTurnDispatchTarget`, `validateDispatchedTurnPatch`, `observedWorkAnswer`, `matchesObservedWorkAnswer`, `checkReviewAskSource`
- **소비 하위 영역**: 작업·턴 기록(`appendWorkTurn`, `patchWorkTurn`), 결과 수거(`observedWorkAnswer`, `matchesObservedWorkAnswer`)
- **지켜야 할 조건**:
    - 턴 하나는 질문 하나와 그 초안들을 가진다. 그 질문을 적는 것은 검토 열기뿐이고, 턴 쓰기에서 이 검증까지 오는 질문은 지우는 것이다(`refuseQuestionOutsideReview`가 먼저 막는다).
    - 발송된 턴의 `response`는 수거한 final과 같아야 한다.
    - `observedWorkAnswer`는 수거기가 작업자의 final/end나 부모의 답으로 채운다.

## 완료 확인

- **방식**: 함수 호출 (공유 데이터 `sp_work_result_check`, `sp_work_check_source`)
- **코드 위치**: `session_work_completion.go` `workCompletionCheck`, `recordCompletionCheck`, `requireCompletionCheck`, `noRemainingWork`
- **소비 하위 영역**: 부모 기장(`putWorkLegacy`가 `completion_check`를 받으면 `recordCompletionCheck`), 결과 수거(`requireCompletionCheck`), 이 영역(`complete`·`accept_and_complete`)
- **지켜야 할 조건**:
    - 완료 확인은 결과 턴·기준·근거를 모두 요구하고, 기장의 `criteria_met: true`와 빈 `remaining`이 함께 있어야 한다.
    - 기장이 남은 일을 말하면 이미 적힌 근거를 지운다(`evidence=NULL`).
- **사용 용어**: [완료 확인](../glossary.md#완료-확인-completion-check)

## runReviewTool

- **방식**: 함수 호출
- **코드 위치**: `session_work_review.go` `runReviewTool`, `openTaskReview`, `closeTaskReview`, `reviewAnsweredByARequest`, `requireCompletableTask`, `setWorkTaskStatus`, `reviewToolDefinitions`, `validateReviewTool`
- **소비 하위 영역**: 저장소(도구 분배, 도구 목록), 부모 기장·직접 진행(도구 이름 상수로 직접 진행에서 옮기지 않는 호출을 가린다)
- **입력**: `task_review_open`은 `workReviewInput`(target·scope·route·question·basis·choices 전부 필수), `resume`·`complete`는 `workReviewOutcome`
- **출력**: 작업과 검토 기록. 같은 target·scope·route가 이미 열려 있으면 오류가 아니라 `already_open: true`를 싣고 아무것도 쓰지 않는다.
- **실패**: 다른 사안이 열려 있음 `conflict`, 끝난 작업(`completed`·`cancelled`)에 열기 `conflict`, 표시상 `review`인데 닫기 `conflict`(사람의 제출이 먼저)
- **지켜야 할 조건**:
    - 질문과 상태는 한 트랜잭션에 함께 쓰인다.
    - 검토를 여는 사건은 언제나 `ask`이다. 끝난 작업은 다시 열지 않는다 — 정정은 새 작업이다(2026-12-11).
    - 닫기는 열린 검토 **뒤에** 저장된 사람 요청(`reviewAnsweredByARequest`)이 있어야 한다.

## backfillCancelledTasks

- **방식**: 함수 호출
- **코드 위치**: `session_work_cancel.go` `backfillCancelledTasks`, `readCancelCandidates`, `readCancelEvidence`, `cancelStatementOf`, `writeCancelledTask`, `cleanCancelTitle`, `originalTitleOf`, `taskCancelBackfillDefinition`
- **소비 하위 영역**: 저장소(도구 분배), 작업·턴 기록(`originalTitleOf`), 상태 전이(`taskCarriesACancellation`이 같은 읽기 함수를 쓴다)
- **입력**: `request_id`, `after_id`, `limit`(기본 20), `dry_run`
- **지켜야 할 조건**:
    - `completed`이면서 기장에 `cancelled: true`나 `cancellation` 객체가 있는 작업만 `cancel_backfill`로 옮긴다.
    - 제목의 `[취소]` 접두를 떼고, 원래 제목을 `sp_work_task_title_original`에 처음 한 번만 남긴다.

## 이 영역의 DDL

- **방식**: 공유 데이터 (트리거와 테이블 정의를 저장소가 모아 만든다)
- **코드 위치**:
    - `session_work_transitions.go` `workTransitionIntentDDL`: `sp_work_transition_intent`, 트리거 `sp_work_tasks_insert_is_planned`·`sp_work_tasks_status_needs_an_event`
    - `session_work_open_decision.go` `workReviewDecisionDDL`: 트리거 `sp_work_review_refuses_turn`·`sp_work_review_preserves_offer`
    - `session_work_completion.go` `workCompletionDDL`: `sp_work_result_check`·`sp_work_check_source`, 트리거 `sp_work_capture_result_criteria`(`sp_work_observed_turn`에 행이 생길 때 그 작업의 완료 기준을 복사)
- **소비 하위 영역**: 저장소(`workSchemaLive`)
- **지켜야 할 조건**:
    - 트리거 본문은 DB에 저장된 텍스트다. Go 상수를 바꿔도 이미 만들어진 슬롯에는 반영되지 않는다.
    - 검토 트리거 둘은 [표시 상태 해석](#표시-상태-해석)의 판정을 SQL로 다시 적은 것이다(`blockedTechnicalWaitSQL`, `legacyDecisionPredicate`).
    - 더 자세한 내용은 [작업 상태 전이 펜스](../../complexity.md#작업-상태-전이-펜스)에 있다.
