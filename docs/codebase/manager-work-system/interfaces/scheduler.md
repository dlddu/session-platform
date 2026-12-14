# 스케줄러 — 하위 영역 인터페이스

레인이 등록한 "나중에·반복해서" 넣을 프롬프트를 사이드카 메모리에 들고, 그 레인이 한가할 때 넣는다. 매니저 작업 DB를 열지 않는 유일한 하위 영역이다. 레인에 닿을 때는 워크로드 실행의 [agentLoopbackClient](../../interfaces/workload.md#agentloopbackclient)를 `schedulerAgent` 인터페이스로 받아 쓴다. 2026-12-13 전에는 그 클라이언트가 이 파일의 `httpSchedulerAgent`였고 결과 수거가 빌려 썼다. 스케줄 도구의 계약은 레포 수준 [scheduler MCP](../../interfaces/work.md#scheduler-mcp)와 PRD [`session-scheduler.md`](../../../prd/session-scheduler.md)(AC-P)에 있다.

코드 위치: `data-plane/cmd/agent/` `scheduler.go`, `scheduler_agent.go`.

## scheduler

- **방식**: MCP (레인 → 사이드카) + 함수 호출
- **코드 위치**: `scheduler.go` `scheduler`, `newScheduler`, `scheduler.run`·`tick`·`settle`·`start`·`finishRunLocked`·`state`·`callTool`·`serveMCP`·`serveState`, `withScheduler`, `schedulerToolDefinitions`, 상수 `schedulerTick`(5초), `schedulerMinInterval`(1분), `schedulerMaxLifetime`(7일)
- **소비**: 워크로드 실행 `main.go`(사이드카 시작), `codex.go`(레인별 주소 `schedulerLaneMCPURL`), 세션 수명주기(`GET /scheduler` 개수로 유휴 회수를 미룬다)
- **부르는 다른 하위 영역**: 레인·인계(`laneCallerFromPath`, `laneMCPPath`, `isLaneRole`, `laneRoles`), 저장소(`managerWorkDBToolResult`, `workID`) · 워크로드 실행([agentLoopbackClient](../../interfaces/workload.md#agentloopbackclient) — 회차 쓰기·큐 상태·접수 번호 정산, `schedulerAgent` 인터페이스)
- **지켜야 할 조건**:
    - 예약은 등록한 레인의 큐에만 들어간다(`schedule.dest`).
    - 그 레인이 한가할 때만 시작하고, 레인마다 한 번에 하나의 회차만 돈다.
    - 예약은 사이드카 메모리에만 있어서 사이드카 재시작·동결·복원에서 사라진다.
    - 레인 하나인 세션은 레인 주소 대신 `/scheduler/mcp`를 쓴다.
- **사용 용어**: [스케줄](../glossary.md#스케줄-schedule)
