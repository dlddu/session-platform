# 부모 기장·직접 진행 — 하위 영역 인터페이스

합의한 작업·턴에 없는 부모의 부기(기장)와, 턴·작업이 어디서 왔는지(출처)를 담는다. 사람이 지목한 한 작업의 쓰기 권리를 모니터에서 부모로 옮기는 직접 진행과, 그 권리를 쓰기마다 확인하는 경계도 여기 있다.

코드 위치: `data-plane/cmd/agent/` `session_work_parent.go`, `session_work_direct.go`.

## 부모 기장 읽기·쓰기

- **방식**: 함수 호출 (공유 데이터 `sp_work_task_book`)
- **코드 위치**: `session_work_parent.go` `readWorkLegacy`, `putWorkLegacy`, `readTaskBook`, `taskBook`, `workLegacyInput`, `workLegacyRecord`, `readPreservedTask`, `workTableExists`, `workTaskVersionOf`, `taskBookToolDefinitions` · 도구 이름 `taskBookGetTool = "task_book_get"`, `taskBookPutTool = "task_book_put"`, 옛 이름 `work_legacy_get`·`work_legacy_put`
- **소비 하위 영역**:
    - 저장소: 도구 분배, 도구 목록, `workTableExists`
    - 상태 전이: `readTaskBook`
    - 모니터 회차: `readWorkLegacy`, `workTableExists`
    - 작업·턴 기록: `taskBookPutTool` 이름
- **입력**: `task_book_put`은 `expected_book_version`과 기장 전체(stage·owner·sessions·details, 선택 `completion_verdict`)를 받는다. 부분 갱신은 없다.
- **출력**: `workLegacyRecord` — 기장, `book_version`, 그 작업에 걸린 회차 실행 의도(`action_intents`, [roundEffects](monitor.md#roundeffects))
- **지켜야 할 조건**:
    - 기장 쓰기는 `book_version`만 올리고 작업 `version`은 그대로 둔다.
    - 기장을 통째로 바꿔도 열린 검토는 지켜진다([preserveOpenDecision](transitions.md#검토-기록-읽기)).
    - `completion_verdict`가 있으면 같은 트랜잭션에서 [완료 판정](transitions.md#완료-판정)을 기록한다.
    - `readTaskBook`은 기장 테이블(`sp_work_task_book`)만 읽는다. 작업을 지워도 기장은 남고, 그 기장은 읽히지만 더 쓰이지 않는다(`task_book_put`은 conflict).
- **사용 용어**: [부모 기장](../glossary.md#부모-기장-task-book)

## 턴 출처

- **방식**: 함수 호출 (공유 데이터 `sp_work_turn_origin`, `sp_work_task_origin`)
- **코드 위치**: `session_work_parent.go` `turnOrigin`, `recordTurnOrigin`, `turnOriginOf`, `turnOfOriginSource`, `turnSourceTaken`, `taskCameFromLedger`, `adminAuthor`, 상수 `workTurnOriginReviewAnswer`·`workTurnOriginUserRequest`·`workTurnOriginExported`
- **소비 하위 영역**:
    - 세션 밖 경로: 검토 답변 저장이 `recordTurnOrigin(review_answer, id, author)`을 쓰고, 재시도를 `turnOfOriginSource`로 찾는다(옛 `app_request` 출처도 찾는다). 작업 보기의 `migrated`는 `taskCameFromLedger`에서 온다.
    - 상태 전이: 최신 검토 답변을 출처로 찾는다([요청 결정 읽기](transitions.md#요청-결정-읽기)).
- **지켜야 할 조건**: `(origin, source_id)`가 유니크라서 같은 요청 id의 재시도는 둘째 턴이 되지 않는다. 행이 없는 턴은 세션이 쓴 턴이다. `author`는 기장일 뿐 권한을 주지 않는다.
- **사용 용어**: [검토 답변](../glossary.md#검토-답변-review-answer)

## checkDirectWrite

- **방식**: 함수 호출 (공유 데이터 `sp_work_direct`)
- **코드 위치**: `session_work_direct.go` `checkDirectWrite(ctx, tx, caller, name, a)`, `workNamedTask`, `registersWorkTask`, `isDirectUnlockedWrite`, `directUnlockedWrites`
- **소비 하위 영역**: 저장소(`managerWorkDB.work`가 `isWorkLedgerWrite`인 호출마다 트랜잭션 안에서 부른다)
- **입력**: 호출자 레인, 도구 이름, 호출의 인자(대는 작업 id와 `expected_version`을 읽는다)
- **실패**: `conflict`. 부모가 새 작업을 `planned`가 아닌 상태로 만들면 `invalid_argument`
    - 부모가 쥐지 않은 작업을 씀: `task_direct_claim`·`lane_ask`를 이름으로 안내
    - 부모가 쥔 작업에 옮겨지지 않는 쓰기: `task_direct_release`를 안내
    - 모니터가 부모가 쥔 작업을 씀
- **지켜야 할 조건**:
    - 옮겨 가는 쓰기는 열한 가지다: `task_put`, `turn_append`, `turn_patch`, `turn_dispatch`, `turn_send`, `turn_collect`, `task_book_put`, `task_completion_verdict_put`, `task_review_open`, `task_review_resume`, `task_review_complete`. 기장이 퇴역한 슬롯에서는 `task_book_put` 을 뺀 열 가지다. 옮기지 않는 것은 삭제(`task_delete`)와 취소 백필뿐이다 — 인자 앞의 레인 가드가 거절한다.
    - 부모는 쥔 작업이 없어도 `task_put`(`expected_version: 0`, `planned`)으로 새 작업을 만든다. 0은 있는 작업의 버전과 맞을 수 없어 이 길로 있는 작업을 바꿀 수 없다.
    - 판정은 쓰기 자신의 트랜잭션 안에서 한다. 직접 진행 행이 읽기와 쓰기 사이에 바뀔 수 있어서다.
    - 레인 하나인 매니저(`caller.lane == ""`)와 작업을 대지 않는 호출은 검사하지 않는다.
- **사용 용어**: [직접 진행](../glossary.md#직접-진행-direct-hold)

## runDirectTool

- **방식**: 함수 호출
- **코드 위치**: `session_work_direct.go` `runDirectTool`, `claimDirect`, `inheritDirectTurns`, `openDirectTurns`, `releaseDirect`, `readDirect`, `heldDirect`, `directOf`, `directHistory`, `directAnswer`, `validateDirect`, `directToolDefinitions`, `isDirectTool`, `directMutates`, `workDirectDDL`
- **소비 하위 영역**: 저장소(도구 분배, 레인 가드, 도구 목록, DDL)
- **입력**:
    - `task_direct_claim`: `task_id`, `selection_id`, `expected_version`, `basis`
    - `task_direct_release`: `expected_direct_version`, `reason`, `next_action`
- **출력**: 직접 진행 행, 첫 쓰기에 쥘 카운터, 열린 턴 목록(접수 seq, 점유 여부, 발송 기록, 새 토큰)
- **지켜야 할 조건**:
    - 슬롯 전체에서 `held`는 많아야 하나다. 부분 유니크 인덱스 `sp_work_direct_one_held`가 보장한다.
    - 지목하면 열린 턴마다 `claim_token`을 다시 발급해 모니터의 옛 토큰을 무효로 만든다. `started_at`과 발송 기록은 그대로 둔다.
    - 같은 `selection_id`로 다시 지목하면(부모 재시작) generation을 올리지 않는다.
    - 반납은 직접 진행 자신의 version에 대한 CAS이고, 행은 지우지 않는다.
    - `sp_work_direct`는 스키마 버전을 올리지 않고 덧붙인 테이블이다. 이 테이블을 모르는 옛 이미지는 부모 레인에 쓰기를 아예 주지 않는 쪽으로 닫힌다.

## directRefusesHandover

- **방식**: 함수 호출
- **코드 위치**: `session_work_direct.go` `managerWorkDB.directRefusesHandover(ctx, taskID) (string, error)`
- **소비 하위 영역**: 레인·인계(`lane_ask`가 작업을 댈 때)
- **출력**: 거절 사유. 넘겨도 되면 빈 문자열
- **지켜야 할 조건**: 부모가 쥔 작업은 모니터에게 다시 넘기지 않는다. 지목과 인계를 함께 하면 일이 두 번 된다.
