# 매니저 작업 체계 — 하위 영역 관계도

[매니저 작업 체계](glossary.md#매니저-작업-체계-manager-work-system) 도메인 안을 9개 하위 영역으로 나눈다. 레포 전체에서 이 도메인이 다른 도메인과 맺는 관계는 [도메인 관계도](../domain-map.md)와 [매니저 작업 체계 도메인 인터페이스](../interfaces/work.md)에 있고, 이 문서는 그 도메인의 **안쪽**을 본다.

data plane 코드는 Go 패키지 하나(`data-plane/cmd/agent`, `package main`)이다. 그래서 하위 영역의 경계는 패키지가 아니라 **파일 묶음**이고, 하위 영역 사이의 관계는 같은 패키지 안의 함수 호출·타입 사용·같은 테이블 접근이다. 아래 관계는 비테스트 파일을 `go/types`로 타입 검사해 파일 사이의 식별자 참조를 모은 결과에서 골랐다(2026-12-10, `9477433`).

## 하위 영역

| 하위 영역 | 책임 | 코드 위치 (`data-plane/cmd/agent/`) | 핵심 용어 |
|---|---|---|---|
| [저장소·도구 표면](interfaces/store.md) | DB 열기, 스키마 게이트, 도구 목록과 호출 분배, 호출 하나 = 트랜잭션 하나, 멱등 영수증, CAS 카운터, 모든 영역이 쓰는 공용 타입·오류 | `manager_work_db_mcp.go`, `session_work.go`, `session_work_guard.go`, `session_work_records.go`, `session_work_tools.go` | [매니저 작업 DB](glossary.md#매니저-작업-db-manager-work-db), [스키마 게이트](glossary.md#스키마-게이트-schema-gate), [멱등 영수증](glossary.md#멱등-영수증-receipt) |
| [작업·턴 기록](interfaces/records.md) | `sp_work_tasks`·`sp_work_turns`의 읽기·쓰기, 페이지, 턴 점유와 발송 기록, 선택지 모양 | `session_work_tasks.go`, `session_work_turns.go`, `session_work_choices.go` | [작업 기록](glossary.md#작업-기록-work-records), [턴](glossary.md#작업-기록의-턴-work-turn), [claim 토큰](glossary.md#claim-토큰-claim-token), [발송 기록](glossary.md#발송-기록-dispatch), [선택지](glossary.md#선택지-choice) |
| [상태 전이·검토·종단](interfaces/transitions.md) | 사건 표와 전이 의도, 표시 상태 해석, 검토 세 호출, 완료 확인, 취소 백필, 이 영역의 트리거 | `session_work_transitions.go`, `session_work_review.go`, `session_work_open_decision.go`, `session_work_review_turn_validation.go`, `session_work_completion.go`, `session_work_cancel.go` | [전이 이벤트](glossary.md#전이-이벤트-work-event), [작업 상태](glossary.md#작업-상태-work-status), [검토](glossary.md#검토-review), [완료 확인](glossary.md#완료-확인-completion-check), [기술적 대기](glossary.md#기술적-대기-technical-wait) |
| [결과 수거](interfaces/results.md) | 작업자 접수·final 관측, 배정 증거를 에이전트에서 가져와 트랜잭션에 싣기, 결과에 내놓은 선택지·결정·완료 결과 기록 | `session_work_terminal.go`, `session_work_remote_receipt.go`, `session_work_parent_reply.go` | [결과 관측](glossary.md#결과-관측-observed-turn), [턴](glossary.md#작업-기록의-턴-work-turn) |
| [부모 기장·직접 진행](interfaces/parent.md) | 작업 옆 부모 부기, 턴·작업의 출처, 직접 진행 지목·반납과 쓰기 경계 | `session_work_parent.go`, `session_work_direct.go` | [부모 기장](glossary.md#부모-기장-task-book), [직접 진행](glossary.md#직접-진행-direct-hold) |
| [레인·인계](interfaces/lanes.md) | 레인 역할과 주소, 부모 → 모니터 인계(`lane_ask`·`lane_answer`), 사이드카가 보는 모니터 레인 | `manager_lane.go`, `session_work_lane.go` | [레인](glossary.md#레인-lane), [인계](glossary.md#인계-handover) |
| [세션 밖 경로·깨우기](interfaces/outside.md) | 앱이 읽고 쓰는 HTTP 보기(작업·턴·요청·모니터), 에이전트 중계, 요청 저장, 모니터 깨우기, 표시 상태 판정의 읽기 쪽 | `session_work_http.go`, `session_work_views.go`, `session_work_relay_wake.go`, `session_work_monitor_view.go`, `session_work_agent.go` · control plane `internal/session/work.go`, `work_monitor.go`, `lane.go` | [사람 요청](glossary.md#사람-요청-work-request), [깨우기](glossary.md#깨우기-request-wake) |
| [모니터 루프·회차·회수](interfaces/monitor.md) | 모니터 루프 행, 회차 준비·다음·의도·정산·조회, 회차 실행 허가로 발송 막기, 잔류 작업자 파드 회수 | `session_work_monitor.go`, `session_work_round.go`, `monitor_reclaim.go` | [모니터 루프](glossary.md#모니터-루프-monitor-row), [모니터 회차](glossary.md#모니터-회차-monitor-round), [회차 실행 허가](glossary.md#회차-실행-허가-round-permit) |
| [스케줄러](interfaces/scheduler.md) | 레인별 예약(메모리), 레인이 한가할 때 프롬프트 넣기, 사이드카가 에이전트 레인에 닿는 루프백 클라이언트 | `scheduler.go`, `scheduler_agent.go` | [스케줄](glossary.md#스케줄-schedule) |

- 이 도메인 밖에 두지만 이 도메인이 기대는 파일: 워크로드 실행의 `turn_ticket.go`(레인 큐의 접수 번호와 `/turn` 답), `codex_stream.go`(작업자 도구 이벤트로 접수 색인을 채운다), `claude.go`(에이전트 HTTP 서버가 이 도메인의 경로를 단다), `main.go`(사이드카·레인·스케줄러를 시작한다), `session_mcp.go`(JSON-RPC 공용 타입). 그 관계는 [아래](#도메인-밖과의-경계)에 적는다.
- 처음 나눔에서 `session_work_agent.go`는 저장소 쪽에 두었으나, 코드가 하는 일이 에이전트가 control plane 요청을 사이드카 보기로 넘기는 중계뿐이라 세션 밖 경로로 옮겼다.

## 한 호출이 지나는 길

db MCP 호출 하나는 모든 하위 영역을 같은 순서로 지난다. 관계도의 화살표 대부분이 이 길에서 생긴다.

1. **레인 판정** — 사이드카 경로 `/manager-work-db/mcp/lane/<role>/<incarnation>`에서 호출자 레인을 읽는다(`managerWorkDBLaneCaller` → `laneCallerFromPath`, 레인·인계).
2. **레인 가드** — `managerWorkDB.callTool`(`manager_work_db_mcp.go`)이 인자를 보기 **전에** 거절한다. 부모 레인의 `isLaneOnlyLedgerWrite`, 레인 하나인 매니저의 직접 진행 호출, 모니터의 `task_direct_claim`·`release`가 여기서 끝난다.
3. **트랜잭션 밖 호출** — 인계(`callLaneHandover`), 파드 회수(`callMonitorReclaim`), 부모 답 맥락(`directReplyContext`)은 여기서 갈라진다.
4. **증거 수거** — `turn_patch`이면 `parentEvidence`·`remoteEvidence`(결과 수거)가 에이전트의 `/turn`에 루프백 GET을 보내고, 받은 증거를 `context.WithValue`로 싣는다. 실패하면 아무것도 싣지 않고 넘어간다.
5. **인자 검사** — `callWork`(`session_work.go`)가 도구 정의의 스키마로 모르는 필드·`null`·빠진 필수 필드를 거절한다.
6. **트랜잭션** — `managerWorkDB.work`가 트랜잭션을 열고 차례로 한다.
    1. 스키마 게이트(`migrateWork`)
    2. 영수증 재생(`workReceipt`)
    3. 직접 진행 경계(`checkDirectWrite`, 부모 기장·직접 진행)
    4. 도구별 실행 함수(아래 표의 "도구 분배")
    5. 영수증 저장과 커밋
7. **오류 번역** — `workError`가 아닌 실패는 모두 `storage_error`("커밋됐는지 모른다")가 된다.

## 관계도

```mermaid
graph LR
  store[저장소·도구 표면]
  records[작업·턴 기록]
  trans[상태 전이·검토·종단]
  results[결과 수거]
  parent[부모 기장·직접 진행]
  lanes[레인·인계]
  outside[세션 밖 경로·깨우기]
  monitor[모니터 루프·회차·회수]
  sched[스케줄러]

  store -->|도구 분배| records
  store -->|도구 분배| trans
  store -->|도구 분배| parent
  store -->|도구 분배| monitor
  store -->|도구 분배| lanes
  store -->|도구 분배| results
  store -->|경로 장착| outside
  records -->|전이 기록| trans
  trans -->|행 읽기| records
  records -->|증거 확인| results
  trans -->|결과 확인| results
  records -->|발송 허가| monitor
  records -->|표시 상태| outside
  trans -->|표시 상태| outside
  outside -->|요청 저장| records
  outside -->|접수 전이| trans
  outside -->|출처 기록| parent
  outside -->|레인 읽기| lanes
  parent -->|검토 보존| trans
  lanes -->|인계 거절| parent
  lanes -->|배정 관측| results
  results -->|에이전트 클라이언트| sched
  lanes -->|큐 상태| sched
  sched -->|레인 주소| lanes
  monitor -->|기장 읽기| parent
  trans -->|기장·출처 읽기| parent
```

공용 핵심(타입·오류·트랜잭션·카운터)을 쓰는 화살표 "모든 영역 → 저장소"는 그림에서 뺐다. 아래 표에는 있다.

## 관계

같은 패키지 안이라 방식은 모두 함수 호출(타입·상수 사용 포함)이고, 테이블을 함께 쓰는 관계는 "공유 데이터"로 따로 적었다. 근거 인터페이스는 제공하는 쪽 문서에 있다.

| 소비 → 제공 | 방식 | 근거 인터페이스 |
|---|---|---|
| 모든 영역 → 저장소 | 함수 호출 | [공용 타입과 오류](interfaces/store.md#공용-타입과-오류), [managerWorkDB.workTx](interfaces/store.md#managerworkdbworktx), [CAS 카운터](interfaces/store.md#cas-카운터) |
| 저장소 → 작업·턴 기록 | 함수 호출 (도구 분배) | [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [턴 읽기·쓰기](interfaces/records.md#턴-읽기쓰기), [선택지 모양](interfaces/records.md#선택지-모양) |
| 저장소 → 상태 전이·검토·종단 | 함수 호출 (도구 분배, DDL) | [runReviewTool](interfaces/transitions.md#runreviewtool), [backfillCancelledTasks](interfaces/transitions.md#backfillcancelledtasks), [상태 상수와 필터](interfaces/transitions.md#상태-상수와-필터), [이 영역의 DDL](interfaces/transitions.md#이-영역의-ddl) |
| 저장소 → 부모 기장·직접 진행 | 함수 호출 (도구 분배, DDL) | [부모 기장 읽기·쓰기](interfaces/parent.md#부모-기장-읽기쓰기), [checkDirectWrite](interfaces/parent.md#checkdirectwrite), [runDirectTool](interfaces/parent.md#rundirecttool) |
| 저장소 → 모니터 루프·회차·회수 | 함수 호출 (도구 분배, DDL) | [runMonitorTool](interfaces/monitor.md#runmonitortool), [runRound](interfaces/monitor.md#runround), [callMonitorReclaim](interfaces/monitor.md#callmonitorreclaim) |
| 저장소 → 레인·인계 | 함수 호출 | [workCaller와 레인 주소](interfaces/lanes.md#workcaller와-레인-주소), [callLaneHandover](interfaces/lanes.md#calllanehandover) |
| 저장소 → 결과 수거 | 함수 호출 (증거 수거, DDL) | [증거 수거](interfaces/results.md#증거-수거), [checkObservedPatch](interfaces/results.md#checkobservedpatch) |
| 저장소 → 세션 밖 경로 | 함수 호출 (HTTP 경로 장착) | [사이드카 작업 보기](interfaces/outside.md#사이드카-작업-보기) |
| 저장소 → 스케줄러 | 함수 호출 | [httpSchedulerAgent](interfaces/scheduler.md#httpscheduleragent) (`managerWorkDB.parentAgent` 필드 타입) |
| 작업·턴 기록 → 상태 전이 | 함수 호출 | [recordWorkTransition](interfaces/transitions.md#recordworktransition), [task_put이 고르는 사건](interfaces/transitions.md#task_put이-고르는-사건), [표시 상태 해석](interfaces/transitions.md#표시-상태-해석), [검토 기록 읽기](interfaces/transitions.md#검토-기록-읽기), [턴 질문·발송 검증](interfaces/transitions.md#턴-질문발송-검증) |
| 상태 전이 → 작업·턴 기록 | 함수 호출 | [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [턴 읽기·쓰기](interfaces/records.md#턴-읽기쓰기), [선택지 모양](interfaces/records.md#선택지-모양) |
| 작업·턴 기록 → 결과 수거 | 함수 호출 | [관측 기록](interfaces/results.md#관측-기록), [증거 수거](interfaces/results.md#증거-수거) |
| 상태 전이 → 결과 수거 | 함수 호출 | [결과 턴과 결정](interfaces/results.md#결과-턴과-결정), [관측 기록](interfaces/results.md#관측-기록) |
| 결과 수거 → 상태 전이 | 함수 호출 | [요청 결정 읽기](interfaces/transitions.md#요청-결정-읽기), [완료 확인](interfaces/transitions.md#완료-확인), [observedWorkAnswer](interfaces/transitions.md#턴-질문발송-검증) |
| 작업·턴 기록 → 모니터 회차 | 함수 호출 | [guardRoundDispatch](interfaces/monitor.md#guardrounddispatch), [roundEffects](interfaces/monitor.md#roundeffects) |
| 작업·턴 기록·상태 전이 → 세션 밖 경로 | 함수 호출 | [workStatusAsShown](interfaces/outside.md#workstatusasshown) |
| 세션 밖 경로 → 작업·턴 기록 | 함수 호출 | [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [턴 읽기·쓰기](interfaces/records.md#턴-읽기쓰기) |
| 세션 밖 경로 → 상태 전이 | 함수 호출 | [recordWorkTransition](interfaces/transitions.md#recordworktransition), [표시 상태 해석](interfaces/transitions.md#표시-상태-해석), [검토 기록 읽기](interfaces/transitions.md#검토-기록-읽기) |
| 세션 밖 경로 → 부모 기장 | 함수 호출 | [턴 출처](interfaces/parent.md#턴-출처) |
| 세션 밖 경로 → 결과 수거 | 함수 호출 | [결과 턴과 결정](interfaces/results.md#결과-턴과-결정) (`bindSubmittedResult`) |
| 세션 밖 경로 → 레인·인계 | 함수 호출 (루프백 HTTP 클라이언트) | [monitorLaneClient](interfaces/lanes.md#monitorlaneclient) |
| 세션 밖 경로 → 모니터 회차 | 함수 호출 | [회차 관측 읽기](interfaces/monitor.md#회차-관측-읽기) |
| 작업·턴 기록·상태 전이 → 부모 기장 | 함수 호출 | [부모 기장 읽기·쓰기](interfaces/parent.md#부모-기장-읽기쓰기) (`readTaskBook`, 도구 이름 `taskBookPutTool`), [턴 출처](interfaces/parent.md#턴-출처) (출처 상수) |
| 부모 기장·직접 진행 → 상태 전이 | 함수 호출 | [검토 기록 읽기](interfaces/transitions.md#검토-기록-읽기) (`preserveOpenDecision`), [완료 확인](interfaces/transitions.md#완료-확인) |
| 부모 기장·직접 진행 → 작업·턴 기록 | 함수 호출 | [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기) |
| 부모 기장·직접 진행 → 모니터 회차 | 함수 호출 | [roundEffects](interfaces/monitor.md#roundeffects) |
| 부모 기장·직접 진행 → 레인·인계 | 함수 호출 | [workCaller와 레인 주소](interfaces/lanes.md#workcaller와-레인-주소) |
| 레인·인계 → 부모 기장·직접 진행 | 함수 호출 | [directRefusesHandover](interfaces/parent.md#directrefuseshandover) |
| 레인·인계 → 결과 수거 | 함수 호출 | [관측 기록](interfaces/results.md#관측-기록) (`captureLaneAssignment`, `observeWorkIntake`) |
| 레인·인계 → 스케줄러 | 함수 호출 (타입·경로) | [agentQueueState](interfaces/scheduler.md#agentqueuestate) |
| 결과 수거 → 스케줄러 | 함수 호출 (루프백 HTTP 클라이언트) | [httpSchedulerAgent](interfaces/scheduler.md#httpscheduleragent) |
| 결과 수거 → 작업·턴 기록 | 함수 호출 | [턴 읽기·쓰기](interfaces/records.md#턴-읽기쓰기) (`loadWorkTurn`) |
| 결과 수거 → 레인·인계 | 함수 호출 | [workCaller와 레인 주소](interfaces/lanes.md#workcaller와-레인-주소) |
| 스케줄러 → 레인·인계 | 함수 호출 | [workCaller와 레인 주소](interfaces/lanes.md#workcaller와-레인-주소) |
| 모니터 회차 → 부모 기장 | 함수 호출 | [부모 기장 읽기·쓰기](interfaces/parent.md#부모-기장-읽기쓰기) (`readWorkLegacy`, `workTableExists`) |
| 모니터 회차 → 작업·턴 기록·상태 전이·결과 수거·레인 | 함수 호출 | [작업 읽기·쓰기](interfaces/records.md#작업-읽기쓰기), [표시 상태 해석](interfaces/transitions.md#표시-상태-해석), [관측 기록](interfaces/results.md#관측-기록) (`receiptDigest`), [workCaller와 레인 주소](interfaces/lanes.md#workcaller와-레인-주소) |
| 여러 영역 ↔ 매니저 작업 DB 테이블 | 공유 데이터 | [데이터](data.md) — 테이블마다 정의한 영역과 쓰는 영역 |

## 도메인 밖과의 경계

레포 수준의 관계는 [도메인 관계도](../domain-map.md#관계)에 있다. 여기는 그 관계가 이 도메인의 어느 하위 영역에 닿는지만 적는다.

| 바깥 → 하위 영역 | 닿는 곳 | 근거 |
|---|---|---|
| 워크로드 실행 `main.go` → 저장소·레인·스케줄러 | 사이드카에서 `newManagerWorkDB`·`withManagerWorkDBMCP`·`newScheduler`·`withScheduler`, 워크로드에서 `pairManagerLanes`·`withManagerMonitorLane`·`newMonitorLaneClient` | [../interfaces/work.md#db-mcp](../interfaces/work.md#db-mcp), [레인 경로와 GET /lanes](../interfaces/work.md#레인-경로와-get-lanes) |
| 워크로드 실행 `claude.go` → 세션 밖 경로·레인·스케줄러 | 에이전트 HTTP 서버가 `serveAgentWork*`, `serveManagerLanes`, `serveAgentQueue`, `serveAgentScheduler`를 단다 | [작업 기록 조회·요청 API](../interfaces/work.md#작업-기록-조회요청-api), [GET /scheduler](../interfaces/work.md#get-scheduler) |
| 워크로드 실행 `codex_stream.go`·`turn_ticket.go` → 결과 수거 | 작업자 도구 이벤트를 `workerReceiptIndex`에 적고(`workerToolEvent`), 부모 답 맥락을 읽는다(`readParentContext`). `/turn`이 그 색인으로 답한다 | [작업자 접수 색인](interfaces/results.md#작업자-접수-색인) — 레포 수준에서는 [열린 위험](../index.md#열린-위험)으로 적혀 있다 |
| 워크로드 실행 `codex.go` → 모니터 회차·레인·스케줄러·저장소 | 모니터 레인 증명(`newMonitorProof`), 레인 MCP 주소(`managerWorkDBLaneMCPURL`, `schedulerLaneMCPURL`) | [callMonitorReclaim](interfaces/monitor.md#callmonitorreclaim) |
| 레인·결과 수거·스케줄러·세션 밖 경로 → 워크로드 실행 `turn_ticket.go` | 접수 번호 형식(`formatTurnTicket`), `/turn` 답 모양(`turnTicketAnswer`), 경로 상수(`agentTurnPath`, `agentTurnsPath`) | [../interfaces/workload.md](../interfaces/workload.md#에이전트-출력쓰기-api) |
| 워크로드 실행 `codex_config.go`·`claude_stream.go`·`steer_target.go` → 저장소·결과 수거·스케줄러 | `managerWorkDBCallTimeout`(codex의 db MCP 도구 한도는 이 값 + 15초), `workTurnTextMax`, `parentReplyContext`, `agentEpoch` | 상수·타입 공유 |
| 레인·인계 → 자격 증명·플러그인 사이드카, 워크로드 실행 | `managerLane.slot`이 레인마다 `authSlot`(`auth_slot.go`)을 든다. 모니터 레인 경로 목록에 `pluginRefreshTurnPath`(`codex_plugin_refresh.go`)가 있다 | [../interfaces/sidecars.md](../interfaces/sidecars.md), [../interfaces/workload.md](../interfaces/workload.md) |
| 저장소·스케줄러·레인·회수 → 워크로드 실행 `session_mcp.go` | JSON-RPC 요청·오류 타입과 쓰기 함수 | 공용 코드로 본다 |
| 모니터 회차(회수) → 진입점 | `POST /api/v1/internal/monitor/sessions/{id}/reclaim-workload-pod` | [모니터 파드 회수 내부 API](../interfaces/entry.md#모니터-파드-회수-내부-api) |
| 세션 수명주기 → 세션 밖 경로 | control plane `adapter/agent/work.go`·`lane.go`가 에이전트의 작업 보기와 `/lanes`를 부르고, `internal/session/work.go`·`work_monitor.go`·`lane.go`의 타입으로 받는다 | [작업 기록 조회·요청 API](../interfaces/work.md#작업-기록-조회요청-api) |
