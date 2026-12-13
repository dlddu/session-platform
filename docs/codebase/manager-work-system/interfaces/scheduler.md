# 스케줄러 — 하위 영역 인터페이스

레인이 등록한 "나중에·반복해서" 넣을 프롬프트를 사이드카 메모리에 들고, 그 레인이 한가할 때 넣는다. 매니저 작업 DB를 열지 않는 유일한 하위 영역이다. 대신 사이드카가 같은 파드 에이전트의 레인에 닿는 **루프백 클라이언트**(`httpSchedulerAgent`)가 이 파일에 있고, 결과 수거가 그것을 빌려 쓴다. 스케줄 도구의 계약은 레포 수준 [scheduler MCP](../../interfaces/work.md#scheduler-mcp)와 PRD [`session-scheduler.md`](../../../prd/session-scheduler.md)(AC-P)에 있다.

코드 위치: `data-plane/cmd/agent/` `scheduler.go`, `scheduler_agent.go`.

## httpSchedulerAgent

- **방식**: 함수 호출 (사이드카 → 에이전트 루프백 HTTP)
- **코드 위치**: `scheduler.go` `httpSchedulerAgent{base, monitor, client}`, `newHTTPSchedulerAgent`, 메서드 `reaches`, `laneBase`, `queueState`, `write`, `turnState` · 환경 변수 `SESSION_SCHEDULER_AGENT_URL`
- **소비 하위 영역**:
    - 이 영역: 예약 실행
    - 저장소: `managerWorkDB.parentAgent` 필드의 타입이다. `main.go`가 같은 환경 변수(`SESSION_SCHEDULER_AGENT_URL`)로 스케줄러의 것과 **따로** 하나를 만든다(`newHTTPSchedulerAgent(raw, false)`).
    - 결과 수거: `laneBase(lane)`로 `GET /turn` 주소를 만든다
- **출력**: 레인의 기본 주소(부모는 `base`, 모니터는 `base + managerLanePathPrefix`(`/monitor`)), 큐 상태, `/turn` 답
- **지켜야 할 조건**:
    - 쌍이 아닌 파드(`monitor == false`)에서는 모니터 레인 앞으로 온 예약을 사람의 채팅에서 조용히 돌리지 않고 거절한다(`reaches`).
    - `laneBase`는 이 플래그를 보지 않는다. `parentAgent`는 `monitor == false`로 만들어지지만, 결과 수거가 모니터 레인 호출자에게 `laneBase(laneMonitor)`를 부르면 `/monitor` 주소가 나온다.

## agentQueueState

- **방식**: 타입과 경로 (에이전트 `GET /queue`)
- **코드 위치**: `scheduler.go` `agentQueueState{Idle, Finished, Epoch}` · `scheduler_agent.go` `agentQueuePath = "/queue"`, `serveAgentQueue`, `claudeWorkload.queueState`
- **소비 하위 영역**:
    - 레인·인계: `monitorLaneClient.standing`이 같은 타입으로 레인의 지금 런을 읽는다
    - 세션 밖 경로: 모니터 보기
    - 워크로드 실행 `claude.go`가 `serveAgentQueue`를 단다
- **지켜야 할 조건**:
    - `Idle`은 새 프롬프트가 곧바로 턴을 시작할 때만 참이다. 돌고 있는 턴, 큐에 든 것, 워커나 승인을 쥔 것이 하나도 없어야 한다.
    - `Epoch`는 에이전트 프로세스가 재시작하면 바뀐다(워크로드 실행 `turn_ticket.go`의 `agentEpoch` — 접수 번호와 같은 실행 id).

## scheduler

- **방식**: MCP (레인 → 사이드카) + 함수 호출
- **코드 위치**: `scheduler.go` `scheduler`, `newScheduler`, `scheduler.run`·`tick`·`settle`·`start`·`finishRunLocked`·`state`·`callTool`·`serveMCP`·`serveState`, `withScheduler`, `schedulerToolDefinitions`, 상수 `schedulerTick`(5초), `schedulerMinInterval`(1분), `schedulerMaxLifetime`(7일)
- **소비**: 워크로드 실행 `main.go`(사이드카 시작), `codex.go`(레인별 주소 `schedulerLaneMCPURL`), 세션 수명주기(`GET /scheduler` 개수로 유휴 회수를 미룬다)
- **부르는 다른 하위 영역**: 레인·인계(`laneCallerFromPath`, `laneMCPPath`, `isLaneRole`, `laneRoles`), 저장소(`managerWorkDBToolResult`, `workID`)
- **지켜야 할 조건**:
    - 예약은 등록한 레인의 큐에만 들어간다(`schedule.dest`).
    - 그 레인이 한가할 때만 시작하고, 레인마다 한 번에 하나의 회차만 돈다.
    - 예약은 사이드카 메모리에만 있어서 사이드카 재시작·동결·복원에서 사라진다.
    - 레인 하나인 세션은 레인 주소 대신 `/scheduler/mcp`를 쓴다.
- **사용 용어**: [스케줄](../glossary.md#스케줄-schedule)
