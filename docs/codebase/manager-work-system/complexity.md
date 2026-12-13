# 매니저 작업 체계 — 복잡성

이 도메인 **안쪽**에서 이해하기 어렵거나 잘못 고치기 쉬운 지점을 적는다. 도메인 전체에 걸친 항목은 레포 수준 [복잡성](../complexity.md)에 이미 있으므로 다시 적지 않고 링크한다.

- [매니저 작업 체계](../complexity.md#매니저-작업-체계) — 테이블 30개 가까이, CAS 세 갈래, 같은 레코드를 쓰는 쪽 넷, 이관 흔적
- [검토 트리거와 옛 상태 해석](../complexity.md#검토-트리거와-옛-상태-해석) — Go와 트리거 두 겹, 트리거 본문은 DB에 저장된 텍스트
- [표시 상태와 저장 상태](../complexity.md#표시-상태와-저장-상태) — 모르는 값의 `unknown` 투영, 필터는 해석 뒤에 자른다
- [검토 답변 저장과 모니터 깨우기](../complexity.md#검토-답변-저장과-모니터-깨우기)

아래는 하위 영역 사이에서 생기는 것들이다. 영향이 큰 순서로 적었다.

## 저장소가 분배기이자 공용 핵심이다

- **위치**: `data-plane/cmd/agent/manager_work_db_mcp.go` `managerWorkDB.callTool` · `session_work.go` `managerWorkDB.work`·`callWork`·`workSchemaLive` · `session_work.go`·`session_work_records.go`의 공용 타입
- **왜 복잡한가**:
    - 저장소 영역은 두 방향으로 다른 영역에 걸려 있다.
        - 모든 영역이 저장소의 타입(`workArgs`, `workTask`, `workTurn`, `workError`)과 트랜잭션(`workTx`)을 쓴다.
        - 저장소는 모든 영역의 실행 함수·도구 정의·DDL 상수를 부른다.
    - 그래서 파일 묶음 사이에 순환이 있고, 저장소 → 다른 영역 참조가 103개, 다른 영역 → 저장소 참조가 134개다(2026-12-10 `go/types` 집계).
    - 도구 하나를 더하려면 최소 다섯 곳을 맞춰야 한다.
        1. 도구 정의(`*ToolDefinitions`)
        2. 인자 검증(`validateWork` 또는 영역별 `validate*`)
        3. `managerWorkDB.work`의 `switch`
        4. 쓰기라면 `isWorkLedgerWrite`·`isWorkMutation`
        5. 직접 진행으로 옮길 쓰기라면 `directUnlockedWrites`
    - 하나를 빠뜨리면 "unknown work tool"이나 레인 가드 거절로 드러나는 경우도 있지만, 쓰기 멱등성이나 직접 진행 경계가 조용히 빠지는 경우도 있다(**추정**).
    - 트랜잭션 밖에서 갈라지는 도구가 셋이다(`lane_*`, `reclaim_snapshot_workload_pod`, `task_direct_reply_context`). 이 셋은 쓰기 멱등성도 직접 진행 경계도 거치지 않는다.
- **종류**: 본질적 — 한 DB, 한 트랜잭션이라는 설계 / 우연적 — `package main` 하나라 경계가 파일 이름뿐이다
- **이해하려면**: [한 호출이 지나는 길](domain-map.md#한-호출이-지나는-길), [도구 분배](interfaces/store.md#도구-분배), [스키마 게이트와 DDL 조립](interfaces/store.md#스키마-게이트와-ddl-조립)
- **바꿀 때 주의**: 새 테이블은 영역 파일에 DDL 상수로 두고 `workSchemaLive`에 이어 붙인다. 지금 버전의 DB에서도 `workSchemaLive`는 호출마다 다시 실행되므로, 버전을 올리지 않는 덧붙임은 `CREATE ... IF NOT EXISTS`여야 하고 기존 테이블의 모양을 바꿀 수 없다.
- **신호**: 저장소 5개 파일 2,374줄, `managerWorkDB.work` 하나가 26개 도구를 나눈다

## 기록과 전이가 서로를 부른다

- **위치**: `session_work_tasks.go` `putWorkTask`·`listWorkTasks` · `session_work_turns.go` `patchWorkTurn` · `session_work_review.go` · `session_work_views.go` `workStatusAsShown`
- **왜 복잡한가**:
    - 작업·턴 기록 → 상태 전이 참조가 28개, 그 반대가 7개다.
        - 기록의 쓰기 함수는 전이 영역의 판정(`resolveWorkTaskAnswer`, 검토 기록 읽기)을 부른다. 사건 판정(`workEventForGenericWrite` 등)은 2026-12-12에 걷어냈다.
        - 전이 영역의 검토 함수는 기록의 행 읽기·턴 쓰기(`loadWorkTurn`, `encodeWorkChoices`, `requireWorkTaskVersion`)를 부른다.
    - 한 규칙이 세 파일 묶음에 걸친다. 예를 들어 "이 작업을 `planned`로 받을 수 있는가"는 세 곳을 함께 읽어야 한다.
        - 세션 밖 경로의 `workStatusAsShown`
        - 그 함수가 묻는 전이 영역의 `resolveWorkTaskAnswer`
        - 기록이 쓰는 후보 SQL `unknownWorkCandidates`(세션 밖 경로에 있다)
    - 상태 이름 상수는 전이 영역(`session_work_review.go`, `session_work_request_decisions.go`)에, 상태 목록 `workStatuses`는 저장소(`session_work.go`)에 있다.
- **종류**: 우연적 — 기록 모양(합의 레코드)과 상태 규칙(AC-N13·N15)이 다른 시기에 덧붙여졌다
- **이해하려면**: [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [task_put의 상태 쓰기](interfaces/transitions.md#task_put의-상태-쓰기), [표시 상태 해석](interfaces/transitions.md#표시-상태-해석), [workStatusAsShown](interfaces/outside.md#workstatusasshown)
- **바꿀 때 주의**:
    - 상태를 더하거나 빼면 바꿀 곳이 셋이다: `workStatuses`, 이름 상수, `workStatusCandidates`·`unknownWorkCandidates`의 SQL.
    - control plane의 `session.WorkStatuses`도 같이 바꾼다(`control-plane/internal/session/work.go`).
- **신호**: 상태 전이·검토·종단 6개 파일 3,085줄(가장 큰 영역), `session_work_review.go` 1,261줄

## 결과는 context로 트랜잭션에 들어간다

- **위치**: `session_work.go` `callWork`의 `turn_collect` 분기 · `session_work_collect.go` `managerWorkDB.readCollectEvidence`·`readWorkerReceipt`·`readParentReply`·`collectWorkTurn`
- **왜 복잡한가**:
    - 결과는 트랜잭션 **전에** 루프백 HTTP로 읽어 `context.WithValue`(`collectEvidenceKey`)로 싣는다. 트랜잭션 **안의** `collectWorkTurn`이 `ctx.Value`로 꺼낸다. 함수 시그니처만 읽어서는 `collectWorkTurn`이 네트워크 결과에 기댄다는 것이 보이지 않는다.
    - 읽을 때 본 배정과 트랜잭션 안에서 다시 읽는 배정 사이에 다른 쓰기가 끼어들 수 있다. 그래서 `recordWorkerResult`는 지시·claim·발송 키·대상을 다시 맞춰 보고, 바뀌었으면 쓰지 않는다.
    - 에이전트 쪽 답은 워크로드 실행의 `turn_ticket.go`와, 이 도메인 파일에 정의된 `workerReceiptIndex`(에이전트 프로세스에 산다)가 만든다. 색인은 메모리에만 있어서, 열린 결과 턴을 나중에 닫을 끝 시각은 발송 기록(`worker_ended_at`)에 따로 남긴다.
    - 2026-12-12 전(버전 7)에는 같은 결과를 모델이 `turn_patch`로 옮겨 적었고, 증거를 읽지 못하면 아무것도 싣지 않아 뒤에서 이유 없는 `conflict`로만 드러났다. 지금은 못 읽은 이유(`collectEvidence.reason`)를 실어 그 문장으로 거절한다.
- **종류**: 본질적 — 바깥 사실을 트랜잭션 안의 기록으로 쓰려면 어디선가 가져와야 한다 / 우연적 — 전달 수단이 `context`라 타입으로 드러나지 않는다
- **이해하려면**: [turn_collect](interfaces/results.md#turn_collect), [작업자 접수 색인](interfaces/results.md#작업자-접수-색인)
- **바꿀 때 주의**:
    - 매니저 MCP 응답에서 ticket·accepted_seq·turn이 빠지면 작업자 영수증을 읽지 못하는데, 컴파일로 드러나지 않는다.
    - 수거한 칸(`response`, 배정 턴의 `session_seq`·`ended_at`, 요청을 닫는 `ended_at`)을 쓰는 새 경로를 더하면 「쓰는 쪽은 플랫폼 하나」가 깨진다 — `refuseUncollectedFields`와 같은 자리에서 막아야 한다.
- **신호**: 결과를 싣는 키 1종, 못 읽은 이유를 담는 필드 1개

## 거절이 세 층에서 나온다

- **위치**: `manager_work_db_mcp.go` `callTool`(레인 가드) · `session_work.go` `callWork`(인자) · `session_work_direct.go` `checkDirectWrite` · `session_work_tasks.go` `refuseToLeaveReviewWithoutTheAnswer`
- **왜 복잡한가**: 같은 "부모가 이 작업을 못 쓴다"도 어느 층에서 거절됐는지에 따라 모양이 다르다.

| 층 | 언제 | 모양 |
|---|---|---|
| 레인 가드 | 인자를 읽기 전, 호출 이름만으로 | JSON-RPC 오류(`jsonRPCInvalidParams`) |
| 인자 검사 | 도구 스키마 | 도구 결과 `isError: true`, `invalid_argument` 한 문장("invalid work arguments") |
| 직접 진행 경계 | 트랜잭션 안, 작업을 읽은 뒤 | `workError{conflict}`, 다음 호출을 이름으로 안내 |
| 검토 울타리 | 트랜잭션 안, 표시 상태와 열린 검토를 읽은 뒤 | `workError{conflict}`, 검토를 닫는 호출을 이름으로 안내 |

인자 검사 층은 어느 필드가 틀렸는지 말하지 않는다. 다른 층은 문장으로 다음 행동을 가르친다.

- **종류**: 본질적 — 판정에 필요한 사실이 층마다 다르다(이름만 / 행까지)
- **이해하려면**: [한 호출이 지나는 길](domain-map.md#한-호출이-지나는-길), [checkDirectWrite](interfaces/parent.md#checkdirectwrite), [task_put의 상태 쓰기](interfaces/transitions.md#task_put의-상태-쓰기)
- **바꿀 때 주의**: 거절 문장은 레포 밖 매니저 스킬이 읽고 따른다([레포 밖 계약 상대](external-dependencies.md#레포-밖-계약-상대)). 문장을 바꾸는 것은 계약 변경이다.

## 회차 실행 허가가 발송 경로에 끼어 있다

- **위치**: `session_work_turns.go` `dispatchWorkTurn` → `session_work_round.go` `guardRoundDispatch`·`roundDirectOwner` · `session_work_parent.go` `readWorkLegacy`(`action_intents`)
- **왜 복잡한가**:
    - 작업·턴 기록의 발송 기록이 `intended`를 쓰기 직전에 모니터 회차 영역에 묻는다. 묻는 쪽은 회차를 모르고, 회차가 예약한 `assign` 행동이 없으면 그냥 통과한다.
    - 예약이 있으면 모니터 행의 상태·version·`note`(`dispatch_mode`·generation·run)와 작업·기장 version이 허가 때와 모두 같아야 한다.
    - 직접 진행 소유자는 두 곳 중 있는 곳에서 읽는다(`roundDirectOwner`).
        - 옛 기장 `details.direct_execution`
        - `sp_work_direct`
    - 운영에서 `dispatch_mode=platform`으로 전환됐는지는 DB의 모니터 행이 정한다. 코드만 보고는 어느 경로가 실제로 도는지 알 수 없다. **확인 필요**
- **종류**: 본질적 — 회차가 예약한 바깥 효과를, 실제 발송 순간의 권한과 다시 맞춰야 한다 / 우연적 — 옛 경로와 회차 경로가 함께 산다
- **이해하려면**: [guardRoundDispatch](interfaces/monitor.md#guardrounddispatch), [roundEffects](interfaces/monitor.md#roundeffects), [`docs/monitor-task-round.md`](../../monitor-task-round.md)
- **신호**: `session_work_round.go` 806줄, 테이블 6개(`sp_work_round*`)

## 에이전트에 닿는 루프백 클라이언트가 둘이다

- **위치**: 워크로드 실행 `agent_loopback.go` `agentLoopbackClient` · `manager_work_db_mcp.go` `managerWorkDB.parentAgent` · `session_work_lane.go` `monitorLaneClient` · `main.go` 사이드카 시작부
- **왜 복잡한가**:
    - 사이드카가 같은 파드의 레인에 닿는 길은 워크로드 실행의 `agentLoopbackClient`(스케줄러와 결과 수거)와 이 도메인의 `monitorLaneClient`(인계·모니터 보기) 둘이다. 둘 다 `/monitor` 접두어로 모니터 레인에 닿지만 주소를 따로 만든다.
    - `main.go`는 `agentLoopbackClient`를 스케줄러용과 `parentAgent`용으로 **따로** 만든다. `parentAgent`는 `monitor == false`이지만 `laneBase`는 그 플래그를 보지 않으므로, 모니터 레인 호출자에게도 `/monitor` 주소를 준다.
- **종류**: 우연적 — 스케줄러가 먼저 클라이언트를 만들었고(2026-12-13에 워크로드 실행으로 옮겼다), 인계는 자기 클라이언트를 따로 만들었다
- **이해하려면**: [agentLoopbackClient](../interfaces/workload.md#agentloopbackclient), [monitorLaneClient](interfaces/lanes.md#monitorlaneclient)
- **바꿀 때 주의**: `laneBase`나 `reaches`를 바꾸면 스케줄러의 회차 주소와 결과 수거의 증거 주소가 함께 바뀐다.

## 회수는 트랜잭션 안에서 네트워크를 부른다

- **위치**: `monitor_reclaim.go` `managerWorkDB.reclaimStoredWorker`·`submitMonitorReclaim`
- **왜 복잡한가**:
    - 회수의 두 번째 트랜잭션은 control plane 호출을 트랜잭션 **안에서** 한다. 결과를 같은 트랜잭션에서 회수 기록(`sp_work_reclaim_claims`)에 적기 위해서다(**추정**).
    - DB 연결은 하나뿐이다(`SetMaxOpenConns(1)`). 그래서 그 호출이 걸리는 동안(최대 10초, `callMonitorReclaim`의 `context.WithTimeout`) 같은 사이드카의 다른 도구 호출과 작업 보기는 기다린다.
- **종류**: 우연적
- **이해하려면**: [callMonitorReclaim](interfaces/monitor.md#callmonitorreclaim)
- **바꿀 때 주의**: 시간 한도를 늘리면 다른 호출의 대기도 함께 늘어난다. 다른 호출에는 `busy_timeout` 5초와 호출당 30초 한도가 걸려 있다.

## 표에는 있지만 쓰이지 않는 것

- **위치**: `session_work_guard.go` `workGuardConflict` · `session_work_monitor.go` `adoptMonitorRow` · `session_work.go` `recordWorkMigrationStep`
- **왜 복잡한가**:
    - `book_version` 충돌 문장(`workGuardConflict`)이 다시 읽으라고 안내하는 도구는 `work_legacy_get`이다. 이 이름은 `task_book_get`으로 바뀌었고, 옛 이름은 "후속 도구 안내"로만 답한다.
    - 그 밖의 이관 흔적은 레포 수준 [매니저 작업 체계](../complexity.md#매니저-작업-체계)의 "바꿀 때 주의"에 있다.
- **종류**: 우연적
- **이해하려면**: [CAS 카운터](interfaces/store.md#cas-카운터)
