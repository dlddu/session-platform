# 매니저 작업 체계 — 복잡성

이 도메인 **안쪽**에서 이해하기 어렵거나 잘못 고치기 쉬운 지점을 적는다. 도메인 전체에 걸친 항목은 레포 수준 [복잡성](../complexity.md)에 이미 있으므로 다시 적지 않고 링크한다.

- [매니저 작업 체계](../complexity.md#매니저-작업-체계) — 테이블 30개 가까이, CAS 세 갈래, 같은 레코드를 쓰는 쪽 넷, 이관 흔적
- [작업 상태 전이 펜스](../complexity.md#작업-상태-전이-펜스) — Go와 트리거 두 겹, 트리거 본문은 DB에 저장된 텍스트
- [표시 상태와 저장 상태](../complexity.md#표시-상태와-저장-상태) — 옛 `blocked` 해석, 필터는 해석 뒤에 자른다
- [사람 요청 저장과 모니터 깨우기](../complexity.md#사람-요청-저장과-모니터-깨우기)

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
    - 하나를 빠뜨리면 "unknown work tool"이나 레인 가드 거절로 드러나는 경우도 있지만, 영수증 재생이나 직접 진행 경계가 조용히 빠지는 경우도 있다(**추정**).
    - 트랜잭션 밖에서 갈라지는 도구가 셋이다(`lane_*`, `reclaim_snapshot_workload_pod`, `task_direct_reply_context`). 이 셋은 영수증도 직접 진행 경계도 거치지 않는다.
- **종류**: 본질적 — 한 DB, 한 트랜잭션이라는 설계 / 우연적 — `package main` 하나라 경계가 파일 이름뿐이다
- **이해하려면**: [한 호출이 지나는 길](domain-map.md#한-호출이-지나는-길), [도구 분배](interfaces/store.md#도구-분배), [스키마 게이트와 DDL 조립](interfaces/store.md#스키마-게이트와-ddl-조립)
- **바꿀 때 주의**: 새 테이블은 영역 파일에 DDL 상수로 두고 `workSchemaLive`에 이어 붙인다. 지금 버전의 DB에서도 `workSchemaLive`는 호출마다 다시 실행되므로, 버전을 올리지 않는 덧붙임은 `CREATE ... IF NOT EXISTS`여야 하고 기존 테이블의 모양을 바꿀 수 없다.
- **신호**: 저장소 5개 파일 2,374줄, `managerWorkDB.work` 하나가 26개 도구를 나눈다

## 기록과 전이가 서로를 부른다

- **위치**: `session_work_tasks.go` `putWorkTask`·`listWorkTasks` · `session_work_turns.go` `patchWorkTurn` · `session_work_transitions.go` · `session_work_review.go` · `session_work_views.go` `workStatusAsShown`
- **왜 복잡한가**:
    - 작업·턴 기록 → 상태 전이 참조가 28개, 그 반대가 7개다.
        - 기록의 쓰기 함수는 전이 영역의 판정(`workEventForGenericWrite`, `requireGenericWriteEvidence`, `resolveWorkTaskAnswer`)을 부른다.
        - 전이 영역의 검토 함수는 기록의 행 읽기·턴 쓰기(`loadWorkTurn`, `encodeWorkChoices`, `requireWorkTaskVersion`)를 부른다.
    - 한 규칙이 세 파일 묶음에 걸친다. 예를 들어 "이 작업을 `planned`로 받을 수 있는가"는 세 곳을 함께 읽어야 한다.
        - 세션 밖 경로의 `workStatusAsShown`
        - 그 함수가 묻는 전이 영역의 `resolveWorkTaskAnswer`
        - 기록이 쓰는 후보 SQL `unknownWorkCandidates`(세션 밖 경로에 있다)
    - 상태 이름 상수는 전이 영역(`session_work_transitions.go`)에, 상태 목록 `workStatuses`는 저장소(`session_work.go`)에 있다.
- **종류**: 우연적 — 기록 모양(합의 레코드)과 상태 규칙(AC-N13·N15)이 다른 시기에 덧붙여졌다
- **이해하려면**: [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [task_put이 고르는 사건](interfaces/transitions.md#task_put이-고르는-사건), [표시 상태 해석](interfaces/transitions.md#표시-상태-해석), [workStatusAsShown](interfaces/outside.md#workstatusasshown)
- **바꿀 때 주의**:
    - 상태를 더하거나 빼면 바꿀 곳이 넷이다: `workStatuses`, 이름 상수, `workTransitions` 표, `workStatusCandidates`·`unknownWorkCandidates`의 SQL.
    - control plane의 `session.WorkStatuses`도 같이 바꾼다(`control-plane/internal/session/work.go`).
- **신호**: 상태 전이·검토·종단 6개 파일 3,085줄(가장 큰 영역), `session_work_review.go` 1,261줄

## 증거는 context로 트랜잭션에 들어간다

- **위치**: `manager_work_db_mcp.go` `callTool`의 `turn_patch` 분기 · `session_work_remote_receipt.go` `managerWorkDB.remoteEvidence` · `session_work_parent_reply.go` `managerWorkDB.parentEvidence` · `session_work_turns.go` `patchWorkTurn`
- **왜 복잡한가**:
    - 결과 증거는 트랜잭션 **전에** 루프백 HTTP로 가져와 `context.WithValue`(`remoteEvidenceKey`, `directEvidenceKey`)로 싣는다. 트랜잭션 **안의** `patchWorkTurn`이 `ctx.Value`로 꺼낸다. 함수 시그니처만 읽어서는 `patchWorkTurn`이 네트워크 결과에 기댄다는 것이 보이지 않는다.
    - 수거 함수는 실패를 돌려주지 않는다. 다음 중 무엇이든 "증거 없음"과 같아진다.
        - 에이전트에 닿지 못함
        - 답이 200이 아님
        - 대상이 다름
        - 조건에 맞지 않는 패치
    - 그래서 거절은 뒤에서 `conflict`("collect the current parent reply …")로 나오고, 왜 못 가져왔는지는 어디에도 남지 않는다.
    - 증거를 가져올 때 읽은 배정과 트랜잭션 안에서 다시 읽는 배정 사이에 다른 쓰기가 끼어들 수 있다. 그래서 관측 행은 지시·claim·발송 키·대상·seq를 모두 다시 맞춰 본다(`currentWorkObservation`).
    - 에이전트 쪽 답은 워크로드 실행의 `turn_ticket.go`와, 이 도메인 파일에 정의된 `workerReceiptIndex`(에이전트 프로세스에 산다)가 만든다.
- **종류**: 본질적 — 바깥 사실을 트랜잭션 안의 판정에 쓰려면 어디선가 가져와야 한다 / 우연적 — 전달 수단이 `context`라 타입으로 드러나지 않는다
- **이해하려면**: [증거 수거](interfaces/results.md#증거-수거), [관측 기록](interfaces/results.md#관측-기록), [작업자 접수 색인](interfaces/results.md#작업자-접수-색인)
- **바꿀 때 주의**:
    - `turn_patch` 인자 이름(`session_seq`, `ended_at`, `response`)을 바꾸면 수거 함수가 조용히 아무것도 하지 않게 된다. `remoteEvidence`·`parentEvidence`는 인자를 따로 다시 파싱한다.
    - 매니저 MCP 응답에서 ticket·accepted_seq·turn이 빠지면 사슬이 끊기는데, 컴파일로 드러나지 않는다.
- **신호**: 증거를 싣는 키 2종, 이 경로의 실패 반환 0개

## 거절이 세 층에서 나온다

- **위치**: `manager_work_db_mcp.go` `callTool`(레인 가드) · `session_work.go` `callWork`(인자) · `session_work_direct.go` `checkDirectWrite` · `session_work_transitions.go` `recordWorkTransition` · 트리거(`translateWorkTransitionAbort`)
- **왜 복잡한가**: 같은 "부모가 이 작업을 못 쓴다"도 어느 층에서 거절됐는지에 따라 모양이 다르다.

| 층 | 언제 | 모양 |
|---|---|---|
| 레인 가드 | 인자를 읽기 전, 호출 이름만으로 | JSON-RPC 오류(`jsonRPCInvalidParams`) |
| 인자 검사 | 도구 스키마 | 도구 결과 `isError: true`, `invalid_argument` 한 문장("invalid work arguments") |
| 직접 진행 경계 | 트랜잭션 안, 작업을 읽은 뒤 | `workError{conflict}`, 다음 호출을 이름으로 안내 |
| 전이 펜스 | 트랜잭션 안, 사건과 증거 | `workError{conflict}`, `workTransitionAdvice`가 열린 이동을 안내 |
| 트리거 | Go를 거치지 않은 상태 변경 | SQLite `ABORT`를 `translateWorkTransitionAbort`가 번역 |

인자 검사 층은 어느 필드가 틀렸는지 말하지 않는다. 다른 층은 문장으로 다음 행동을 가르친다.

- **종류**: 본질적 — 판정에 필요한 사실이 층마다 다르다(이름만 / 행까지)
- **이해하려면**: [한 호출이 지나는 길](domain-map.md#한-호출이-지나는-길), [checkDirectWrite](interfaces/parent.md#checkdirectwrite), [recordWorkTransition](interfaces/transitions.md#recordworktransition)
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

## 에이전트 클라이언트가 스케줄러 파일에 있다

- **위치**: `scheduler.go` `httpSchedulerAgent` · `manager_work_db_mcp.go` `managerWorkDB.parentAgent` · `main.go` 사이드카 시작부
- **왜 복잡한가**:
    - 사이드카가 같은 파드의 레인에 닿는 클라이언트는 스케줄러의 것이다. 결과 수거가 그것을 빌려 `GET /turn` 주소를 만든다(`laneBase`).
    - `main.go`는 이 클라이언트를 스케줄러용과 `parentAgent`용으로 **따로** 만든다. `parentAgent`는 `monitor == false`이지만 `laneBase`는 그 플래그를 보지 않으므로, 모니터 레인 호출자에게도 `/monitor` 주소를 준다.
    - 모니터 레인에 닿는 클라이언트가 하나 더 있다(`monitorLaneClient`, 레인·인계). 같은 에이전트에 닿는 길이 세 갈래이다.
- **종류**: 우연적 — 스케줄러가 먼저 생겼고 다른 영역이 그 클라이언트를 재사용했다
- **이해하려면**: [httpSchedulerAgent](interfaces/scheduler.md#httpscheduleragent), [monitorLaneClient](interfaces/lanes.md#monitorlaneclient)
- **바꿀 때 주의**: 스케줄러를 고치다 `laneBase`나 `reaches`를 바꾸면 결과 수거의 증거 주소가 함께 바뀐다.

## 회수는 트랜잭션 안에서 네트워크를 부른다

- **위치**: `monitor_reclaim.go` `managerWorkDB.reclaimStoredWorker`·`submitMonitorReclaim`
- **왜 복잡한가**:
    - 회수의 두 번째 트랜잭션은 control plane 호출을 트랜잭션 **안에서** 한다. 결과를 같은 트랜잭션에서 영수증에 적기 위해서다(**추정**).
    - DB 연결은 하나뿐이다(`SetMaxOpenConns(1)`). 그래서 그 호출이 걸리는 동안(최대 10초, `callMonitorReclaim`의 `context.WithTimeout`) 같은 사이드카의 다른 도구 호출과 작업 보기는 기다린다.
- **종류**: 우연적
- **이해하려면**: [callMonitorReclaim](interfaces/monitor.md#callmonitorreclaim)
- **바꿀 때 주의**: 시간 한도를 늘리면 다른 호출의 대기도 함께 늘어난다. 다른 호출에는 `busy_timeout` 5초와 호출당 30초 한도가 걸려 있다.

## 표에는 있지만 쓰이지 않는 것

- **위치**: `session_work_transitions.go` `workTransitions`의 `hold` 행 · `session_work_guard.go` `workGuardConflict` · `session_work_monitor.go` `adoptMonitorRow` · `session_work.go` `recordWorkMigrationStep`
- **왜 복잡한가**:
    - 사건 표에 `hold`(`running` → `running`, 기술적 대기)가 있지만 고르는 코드가 없다. `workEventForGenericWrite`는 같은 상태를 `amend`로 고른다. 기술적 대기는 지금 기장 `details.technical_wait`로만 남는 것으로 보인다. **확인 필요**
    - `book_version` 충돌 문장(`workGuardConflict`)이 다시 읽으라고 안내하는 도구는 `work_legacy_get`이다. 이 이름은 `task_book_get`으로 바뀌었고, 옛 이름은 "후속 도구 안내"로만 답한다.
    - 그 밖의 이관 흔적은 레포 수준 [매니저 작업 체계](../complexity.md#매니저-작업-체계)의 "바꿀 때 주의"에 있다.
- **종류**: 우연적
- **이해하려면**: [recordWorkTransition](interfaces/transitions.md#recordworktransition), [CAS 카운터](interfaces/store.md#cas-카운터)
