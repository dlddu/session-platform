# 저장소·도구 표면 — 하위 영역 인터페이스

DB를 열고, 호출 하나를 트랜잭션 하나로 감싸고, 도구 이름에 따라 다른 하위 영역의 실행 함수로 나눠 보낸다. 모든 하위 영역이 이 영역의 공용 타입과 오류를 쓴다. 그래서 이 영역은 **공용 핵심**(다른 영역이 소비)이면서 **분배기**(다른 영역을 소비)다. 둘이 같은 파일에 섞인 이유는 [복잡성](../complexity.md#저장소가-분배기이자-공용-핵심이다)에 있다.

코드 위치: `data-plane/cmd/agent/` `manager_work_db_mcp.go`, `session_work.go`, `session_work_guard.go`, `session_work_records.go`, `session_work_tools.go`.

## managerWorkDB

- **방식**: 함수 호출 (구조체와 메서드)
- **코드 위치**: `manager_work_db_mcp.go` `managerWorkDB`, `newManagerWorkDB`, `managerWorkDB.handle`, `managerWorkDB.Close`
- **소비 하위 영역**: 모든 영역. 트랜잭션 밖에서 DB에 닿는 함수는 `handle`로 연결을 받는다. 레인·인계 `callLaneHandover`, 결과 수거 `readCollectEvidence`·`captureLaneAssignment`, 직접 진행 `directRefusesHandover`, 회수 `callMonitorReclaim`, 세션 밖 경로의 보기·답변 통지가 그렇다.
- **필드로 묶인 다른 영역**: `parentAgent *agentLoopbackClient`([워크로드 실행](../../interfaces/workload.md#agentloopbackclient)), `monitorLane *monitorLaneClient`([레인·인계](lanes.md#monitorlaneclient)), `reclaimURL`([회수](monitor.md#callmonitorreclaim)). `main.go`가 사이드카를 시작할 때 채운다.
- **지켜야 할 조건**:
    - 연결은 열 때 한 번 만든다. 디렉터리가 아직 준비되지 않아 열기에 실패하면 다음 호출에서 다시 연다. 실패는 그 호출의 도구 오류로만 끝나고, 같은 사이드카의 K3s MCP proxy를 죽이지 않는다.
    - DSN은 `busy_timeout(5000)`, `journal_mode(DELETE)`, `foreign_keys(1)`이다. 연결은 하나뿐이다(`SetMaxOpenConns(1)`).
    - 옛 파일 `session.db`만 있으면 처음 열 때 `manager-work.db`로 이름을 바꾼다(`adoptPreviousManagerWorkDBFile`).
- **사용 용어**: [매니저 작업 DB](../glossary.md#매니저-작업-db-manager-work-db)

## managerWorkDB.workTx

- **방식**: 함수 호출
- **코드 위치**: `session_work.go` `managerWorkDB.workTx(ctx, db, body func(*sql.Tx) error) error`
- **소비 하위 영역**: 도구 분배(`managerWorkDB.work`)를 거치지 않는 쓰기·읽기 전부.
    - 세션 밖 경로: `storeReviewAnswer`, `workTasksView`, `workTurnsView`
    - 레인·인계: `lane_answer`의 `recordWorkerResult`
    - 결과 수거: `readCollectEvidence`, `captureLaneAssignment`, `directReplyContext`
    - 직접 진행: `directRefusesHandover`
    - 회수: `callMonitorReclaim` 두 단계
- **입력**: 열린 `*sql.DB`와 트랜잭션 안에서 할 일
- **출력**: `body`의 오류 또는 커밋 오류
- **지켜야 할 조건**: 스키마 게이트(`migrateWork`)를 `body`보다 **먼저** 같은 트랜잭션에서 돈다. 그래서 이 이미지가 서비스하지 않는 DB의 행에는 어느 경로로도 닿지 않는다. 쓰기 멱등성은 다루지 않는다 — 그것이 필요한 쓰기는 `managerWorkDB.work`를 거친다.
- **사용 용어**: [스키마 게이트](../glossary.md#스키마-게이트-schema-gate)

## 도구 분배

- **방식**: 함수 호출 (이 영역이 다른 영역을 부른다)
- **코드 위치**: `manager_work_db_mcp.go` `managerWorkDB.callTool`, `session_work.go` `managerWorkDB.callWork`·`managerWorkDB.work`
- **순서**: [한 호출이 지나는 길](../domain-map.md#한-호출이-지나는-길)에 적었다.
- **부르는 실행 함수**:

| 도구 | 실행 함수 | 하위 영역 |
|---|---|---|
| `task_get`·`task_list`·`task_put`·`task_delete` | `readWorkTask`·`listWorkTasks`·`putWorkTask`·`deleteWorkTask` | [작업·턴 기록](records.md#작업-읽기쓰기) |
| `turn_append`·`turn_patch`·`turn_list`·`turn_dispatch` | `appendWorkTurn`·`patchWorkTurn`·`listWorkTurns`·`dispatchWorkTurn` | [작업·턴 기록](records.md#턴-읽기쓰기), [결과 수거](results.md#수거한-칸의-거절) |
| `turn_collect` | `collectWorkTurn` (읽기는 트랜잭션 앞 `readCollectEvidence`) | [결과 수거](results.md#turn_collect) |
| `task_book_get`·`task_book_put` | `readWorkLegacy`·`putWorkLegacy` | [부모 기장](parent.md#부모-기장-읽기쓰기) |
| `task_review_open`·`resume`·`complete` | `runReviewTool` | [상태 전이·검토](transitions.md#runreviewtool) |
| `task_cancel_backfill` | `backfillCancelledTasks` | [상태 전이·검토](transitions.md#backfillcancelledtasks) |
| `task_direct_claim`·`release`·`get` | `runDirectTool` | [직접 진행](parent.md#rundirecttool) |
| `monitor_round_inspect` | `runRound` | [모니터 회차](monitor.md#runround) |
| `lane_ask`·`lane_answer` | `managerWorkDB.callLaneHandover` (트랜잭션 밖) | [레인·인계](lanes.md#calllanehandover) |
| `reclaim_snapshot_workload_pod` | `managerWorkDB.callMonitorReclaim` (트랜잭션 밖) | [회수](monitor.md#callmonitorreclaim) |
| `task_direct_reply_context` | `managerWorkDB.directReplyContext` (트랜잭션 밖) | [결과 수거](results.md#작업자-접수-색인) |
| `task_review_answer` | `managerWorkDB.callChatAnswer` (저장은 `storeReviewAnswerFrom`의 트랜잭션) | [task_review_answer](../../interfaces/work.md#task_review_answer) |
| `parent_check_*` | `managerWorkDB.callParentCheck` (자기 트랜잭션) | [부모 확인 요청](../../interfaces/work.md#parent_check_requestanswerapplywithdrawlist) |
| `raw_query`·`raw_exec` | `managerWorkDB.query`·`exec` | 이 영역 |

- **실패**: 레인 가드 거절은 JSON-RPC 오류(`jsonRPCInvalidParams`)이다. 인자·저장 오류는 도구 결과의 `isError: true`와 `workError` 본문이다. 모르는 오류는 모두 `storage_error`가 된다.
- **지켜야 할 조건**:
    - 레인 가드는 인자를 읽기 전에 거절한다. 부모 레인에서 `isLaneOnlyLedgerWrite`인 호출이 그 대상이다.
    - 직접 진행으로 옮겨 갈 수 있는 여섯 쓰기(`isDirectUnlockedWrite`)는 인자를 읽은 뒤, 쓰기 자신의 트랜잭션 안에서 [`checkDirectWrite`](parent.md#checkdirectwrite)가 판정한다.
    - 도구 정의가 이름의 목록과 인자 스키마를 함께 정한다. `checkWorkFields`가 호출 레인에 보이는 정의(`workToolDefinitions(lane)`)로 검사하므로, 보이지 않는 도구는 "unknown work tool"이다.
- **사용 용어**: [레인](../glossary.md#레인-lane), [직접 진행](../glossary.md#직접-진행-direct-hold)

## 도구 목록

- **방식**: 함수 호출
- **코드 위치**: `manager_work_db_mcp.go` `managerWorkDBToolDefinitions`, `laneToolDefinitions`, `rawSQLOffered` · `session_work_tools.go` `workToolDefinitions`, `workSurfaceTail`
- **소비 하위 영역**: 이 영역(`tools/list`와 `checkWorkFields`)
- **부르는 정의 함수**: `taskBookToolDefinitions`·`directToolDefinitions`(부모 기장·직접 진행), `reviewToolDefinitions`·`taskCancelBackfillDefinition`(상태 전이), `monitorToolDefinitions`·`roundDefinitions`·`monitorReclaimDefinition`(모니터), `laneHandoverToolDefinitions`(레인), `parentReplyDefinition`(결과 수거), `workChoicesSchema`(작업·턴 기록)
- **지켜야 할 조건**: 레인마다 보이는 목록이 다르다. 레인 하나인 매니저와 모니터는 쓰기 전부를 보고, 부모는 읽기·인계·직접 진행을 본다. raw SQL 짝은 디버그 사이드카의 부모(또는 레인 하나)에게만 보인다. 슬롯에 읽을 것이 남지 않은 도구는 뺀다(`managerWorkDB.toolDefinitions`) — 기장이 퇴역했으면 `task_book_get`·`task_book_put`·`task_cancel_backfill`, 예약 원장이 비었으면 `monitor_round_inspect`. 슬롯을 읽지 못하면 빼지 않는다.

## 공용 타입과 오류

- **방식**: 함수 호출 (타입·상수·함수)
- **코드 위치**:
    - `session_work.go`: `workTask`, `workTurn`, `workChoice`, `workTaskInput`, `workTurnInput`(`named`·`cleared`), `workArgs`, `isWorkStatus`, `isTerminalWorkStatus`, `workNow`, 한도 상수(`workTitleMax` 512, `workTurnTextMax` 65536, `workChoiceMax` 6, `workListLimitDefault` 20, `workListLimitMax` 100 등)
    - `session_work_records.go`: `workID`, `workError`, `workFail`, `newClaimToken`, `workBookSession`, `workViewLimit`, `workViewStatus`, `writeWorkViewError`
- **소비 하위 영역**: 스케줄러를 뺀 모든 영역. 스케줄러는 `workID`와 `managerWorkDBToolResult`만 쓴다.
- **출력**: `workError{Code, ErrorText}`. 코드는 `invalid_argument`·`not_found`·`conflict`·`schema_version`·`stale_choice`·`storage_error`이다.
- **지켜야 할 조건**:
    - `storage_error`는 SQL이나 페이로드를 싣지 않는다.
    - `workTurnInput`은 호출자가 **이름을 댄** 필드(`named`)와 `null`로 **비우라고 한** 필드(`cleared`)를 따로 기억한다. 패치에서 "건드리지 않음"과 "비움"을 가르는 유일한 근거다(`readWorkTurnFields`).
    - `workID`는 `^[A-Za-z0-9_-]{1,128}$`이다. 호출자가 만든 id라서 애매한 첫 응답을 같은 id로 재시도할 수 있다.

## CAS 카운터

- **방식**: 함수 호출 (공유 데이터 `sp_work_task_guard`)
- **코드 위치**: `session_work_guard.go` `workGuards`, `swapWorkGuard(ctx, tx, taskID, lane, expected)`, `workGuardConflict`, `dropWorkGuard` · 상수 `workGuardTurn = "turn_version"`, `workGuardBook = "book_version"`
- **소비 하위 영역**:
    - 작업·턴 기록: 턴 쓰기 셋은 `turn_version`을 잡고, `deleteWorkTask`가 카운터를 지운다.
    - 부모 기장·직접 진행: `putWorkLegacy`가 `book_version`을 잡는다.
    - 상태 전이·검토: 검토 기록이 `book_version`을 잡는다.
    - 세션 밖 경로: 요청 저장이 `turn_version`을 직접 `UPDATE`한다(`session_work_views.go` `storeReviewAnswerAsTurn`).
    - 모니터 회차: 값을 읽는다.
- **입력**: 작업 id, 카운터 이름, 호출자가 들고 있는 값
- **출력**: 새 값. 맞지 않으면 어느 카운터를 다시 읽어야 하는지 말하는 `conflict`
- **지켜야 할 조건**: 비교와 쓰기는 조건부 `UPDATE` 한 번이다. 처음 보는 작업이면 두 카운터를 1로 만든다. 작업 `version`은 이 테이블이 아니라 `sp_work_tasks.version`이다.
- **사용 용어**: [작업 기록](../glossary.md#작업-기록-work-records)

## 스키마 게이트와 DDL 조립

- **방식**: 함수 호출 (다른 영역의 DDL 상수를 모은다)
- **코드 위치**: `session_work.go` `migrateWork`, `workSchemaLive`, `workLedgerTables`, `endWorkTransitionRecords`, 버전 상수 `workSchemaVersion*`
- **모으는 DDL**: `workRoundDDL`(모니터 회차), `workCompletionVerdictDDL`·`workReviewDecisionDDL`(상태 전이), `workDirectDDL`(직접 진행). 7 이하에서 오르는 단계(`upgradeToCollected`)와 8에서 9로 오르는 단계(`upgradeToVerdict`)는 결과 수거 파일(`session_work_collect.go`)에 있다. 나머지 테이블은 이 파일이 직접 정의한다.
- **지켜야 할 조건**:
    - 옛 원장 테이블(`sp_ledger_*`)이 하나라도 있으면 `schema_version`으로 거절하고 아무것도 바꾸지 않는다.
    - 빈 DB에는 `workSchemaLive` 전체를 만들고 지금 버전(`workSchemaVersionVerdict`, 9)을 적는다.
    - 지금 버전의 DB에도 **호출마다** `workSchemaLive`를 다시 실행한다. `CREATE ... IF NOT EXISTS`라서 있는 것은 그대로 두고, 버전을 올리지 않고 덧붙인 테이블(`sp_work_direct`)이 여기서 생긴다.
    - 모르는 버전은 거절하고 버전을 내리지 않는다.
- **사용 용어**: [스키마 게이트](../glossary.md#스키마-게이트-schema-gate), [원장](../retired-terms.md#원장-ledger)

## 쓰기 멱등성

- **방식**: 함수 호출 (공유 데이터 `sp_work_write_replies`)
- **코드 위치**: `session_work.go` `replayWorkWrite`, `storeWorkWriteReply`, `isWorkMutation`
- **소비 하위 영역**: 이 영역(`managerWorkDB.work`)만. 회수는 2026-12-13(버전 10)부터 자기 표 `sp_work_reclaim_claims`를 쓴다(`monitor_reclaim.go`, [데이터](../data.md#상태-사건과-카운터)).
- **지켜야 할 조건**: 같은 `request_id`에 같은 지문(도구 이름 + 인자)이면 처음 커밋된 응답을 돌려주고 커밋한다. 지문이 다르면 `conflict`이다. 쓰기 응답은 결과와 같은 트랜잭션에서 저장된다.
- **사용 용어**: [매니저 작업 DB 쓰기 멱등성](../glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)
