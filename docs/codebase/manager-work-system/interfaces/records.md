# 작업·턴 기록 — 하위 영역 인터페이스

합의한 두 레코드 `sp_work_tasks`·`sp_work_turns`를 읽고 쓴다. 상태 이동의 판정은 하지 않고 [상태 전이·검토·종단](transitions.md)에 묻는다. 결과 증거의 판정은 [결과 수거](results.md)에 묻는다. 이 영역의 쓰기 함수는 그 둘을 불러 놓고 행을 쓰는 자리다.

코드 위치: `data-plane/cmd/agent/` `session_work_tasks.go`, `session_work_turns.go`, `session_work_choices.go`.

## 작업 읽기·쓰기

- **방식**: 함수 호출
- **코드 위치**: `session_work_tasks.go` `loadWorkTask`, `readWorkTask`, `listWorkTasks`, `putWorkTask`, `deleteWorkTask`, `touchWorkTask`, `workStatusCandidates`, `readWorkTaskBatch`, `workTasksRemain`
- **소비 하위 영역**:
    - 저장소: 도구 분배(`task_get`·`task_list`·`task_put`·`task_delete`)
    - 상태 전이·검토: `loadWorkTask`로 행을 읽는다
    - 세션 밖 경로: 작업 보기(`listWorkTasks`, `readWorkTask`), 요청 저장(`loadWorkTask`, `touchWorkTask`)
    - 부모 기장·직접 진행: `readWorkTask`, `touchWorkTask`
    - 모니터 회차: `loadWorkTask`
- **입력**: `workArgs`. 쓰기는 `request_id`와 `expected_version`을 받는다. 새 작업은 `expected_version: 0`이다.
- **출력**:
    - `readWorkTask`는 표시 상태로 해석한 작업과 `turns_total`·`latest_turn`을 준다.
    - `listWorkTasks`는 id 키셋 페이지와 `next_cursor`를 준다.
    - `putWorkTask`는 `workTaskPutAnswer`를 준다.
- **실패**: `not_found`, `conflict`(version 불일치, 은퇴한 id로 만들기), `invalid_argument`. 상태 이동을 막는 거절은 검토 울타리([task_put의 상태 쓰기](transitions.md#task_put의-상태-쓰기))의 문장 그대로다.
- **지켜야 할 조건**:
    - `putWorkTask`의 상태 쓰기는 다음 순서를 거친다. 하나라도 거절하면 트랜잭션 전체가 되돌아간다.
        1. `workTaskInputStatus` — 입력 상태(옛 `blocked` 별칭)를 푼다.
        2. `workStatusAsShown` — 지금 표시 상태를 읽는다.
        3. `refuseToLeaveReviewWithoutTheAnswer` — 검토 답변 없이 검토를 떠나는 쓰기와 열린 검토 기록을 버리는 쓰기를 막는다.
        4. 요청한 상태가 표시 상태와 같으면 디스크의 옛 바이트를 지킨다.
        5. version을 WHERE에 넣은 UPDATE 한 문장.
    - `listWorkTasks`의 상태 필터는 SQL로 자르지 않는다. 그 상태로 해석될 **수 있는** 행을 넓게 읽고(`workStatusCandidates`), 해석한 뒤 자른다. 그래서 짧은 페이지에도 커서가 붙을 수 있다.
    - `deleteWorkTask`가 지우는 것: 턴, 완료 확인(`sp_work_completion_check`), 작업 행, 턴·기장 카운터. 작업 id는 `sp_work_retired`에 넣는다. 부모 기장·턴 부기·직접 진행 이력은 남는다.
    - `touchWorkTask`는 `updated_at`만 바꾸고 `version`은 그대로 둔다.
- **사용 용어**: [작업 기록](../glossary.md#작업-기록-work-records), [작업 상태](../glossary.md#작업-상태-work-status)

## 턴 읽기·쓰기

- **방식**: 함수 호출
- **코드 위치**: `session_work_turns.go` `loadWorkTurn`, `insertWorkTurn`, `appendWorkTurn`, `patchWorkTurn`, `listWorkTurns`, `dispatchWorkTurn`, `workTurnTail`, `requireWorkTaskVersion`, `encodeWorkChoices`, `encodeWorkArtifacts`
- **소비 하위 영역**:
    - 저장소: 도구 분배(`turn_*`)
    - 상태 전이·검토: `loadWorkTurn`, `workTurnTail`, `encodeWorkChoices`, `requireWorkTaskVersion` — 검토를 열 때 질문·선택지를 턴에 쓴다
    - 세션 밖 경로: `insertWorkTurn`(요청을 턴으로), `listWorkTurns`, `loadWorkTurn`
    - 결과 수거: `loadWorkTurn`
    - 모니터 회차: `loadWorkTurn`
- **입력**: 쓰기 셋은 `expected_version`(작업 version, 오르지 않는다)과 `expected_turn_version`을 **둘 다** 요구한다(`requireWorkTaskVersion`). `turn_patch`는 바꿀 필드만 이름을 댄다.
- **출력**: 턴과 새 `turn_version`. `turn_patch`가 `started_at`을 처음 쓰면 `claim_token`을 한 번 돌려준다.
- **실패**: `conflict`(작업 version 또는 turn_version 불일치), `invalid_argument`(끝난 턴의 원문 수정, 질문이나 비어 있지 않은 선택지를 적으려 함)
- **지켜야 할 조건**:
    - 작업 version은 "작업이 움직였는데 모르고 쓰는 것"을 막는 울타리이고, `turn_version`은 턴 쓰기끼리의 CAS이다.
    - 턴 쓰기는 사람에게 묻지 않는다. `appendWorkTurn`·`patchWorkTurn`은 먼저 `refuseQuestionOutsideReview`를 불러, `question`이나 비어 있지 않은 `choices`가 있으면 `invalid_argument`로 거절한다. 둘을 지우는 것(`null`·`[]`)만 된다. 묻는 것은 [runReviewTool](transitions.md#runreviewtool)의 `task_review_open`뿐이다(2026-12-11).
    - 턴을 쓰면 `touchWorkTask`로 `updated_at`이 움직인다.
    - `patchWorkTurn`이 부르는 다른 영역:
        - 상태 전이: `validateTurnQuestion`
        - 결과 수거: `refuseUncollectedFields` — 돌아온 결과의 칸(`response`, 배정 턴의 `session_seq`·`ended_at`, 요청을 닫는 `ended_at`)은 `turn_patch`로 쓰지 못한다. `turn_collect`가 쓴다([수거한 칸의 거절](results.md#수거한-칸의-거절)). `appendWorkTurn`도 `response`를 받지 않는다.
    - 결과 턴을 다시 열거나(`ended_at` 비우기) 반납하면(`started_at` 비우기) 그 턴을 가리키던 완료 확인을 지운다.
    - `dispatchWorkTurn`은 `claim_token`이 맞아야 하고, `intended` → `dispatched`로만 간다. 바깥 행동 **전에** 모니터 회차의 실행 허가를 다시 본다([guardRoundDispatch](monitor.md#guardrounddispatch)). 다른 키로 다시 발송하면 수거한 영수증·작업자 끝 시각을 비우고, 수거한 영수증이 있으면 `observed=not_accepted`를 거절한다. 끝난 턴이라도 같은 키·대상의 `dispatched`를 다시 말하는 것은 기록 그대로 답한다(수거가 이미 `dispatched`로 정했을 수 있다).
    - 검토 중인 작업에 턴을 더하는 것은 트리거 `sp_work_review_refuses_turn`이 막는다([이 영역의 DDL](transitions.md#이-영역의-ddl)).
- **사용 용어**: [턴](../glossary.md#작업-기록의-턴-work-turn), [claim 토큰](../glossary.md#claim-토큰-claim-token), [발송 기록](../glossary.md#발송-기록-dispatch)

## 선택지 모양

- **방식**: 함수 호출
- **코드 위치**: `session_work_choices.go` `workChoicesSchema`, `workChoicesSchemaDescribed`, `validateChoiceActions` · `session_work.go` `workDecisions`
- **소비 하위 영역**:
    - 저장소: `callWork`가 `review`·`turn` 인자에 `validateChoiceActions`를 돌리고, 도구 정의가 `workChoicesSchema`를 싣는다. 턴 도구의 `choices`는 `workChoicesSchemaDescribed`로 "지우기만 된다"는 설명을 단다.
    - 상태 전이: `workChoicesSchema`(검토 열기의 `review.choices`)
- **지켜야 할 조건**:
    - `action`은 `accept`·`reject`·`cancel` 중 하나다(`workDecisions`). 빼면 옛 초안으로 받는다. `null`이나 빈 문자열은 거절한다.
    - 선택지가 실제로 쓰이는 곳은 검토 열기뿐이다. 턴 쓰기의 선택지는 지우기만 된다([턴 읽기·쓰기](#턴-읽기쓰기)).
- **사용 용어**: [선택지](../glossary.md#선택지-choice)
