# 작업 원장·레인 도메인 인터페이스

이 도메인의 서버 대부분은 codex 파드의 루프백 사이드카(`k3s-mcp-proxy` 컨테이너)에서 돈다 — 세션 DB는 매니저 파드, 스케줄러는 codex 파드. 원장 파일은 워크로드 컨테이너가 마운트하지 않는다(`session_db_mcp.go` 주석).

## db MCP

- **방식**: MCP over HTTP 루프백 (`SESSION_DB_MCP_URL`, 경로 `/session-db/mcp` — `sessionDBMCPPath`)
- **코드 위치**: `data-plane/cmd/agent/session_db_mcp.go`, 작업 기록 스키마·전이 `session_work.go`, `session_work_transitions.go`, `session_work_tools.go`, 모니터 회차 `session_work_round.go`
- **소비 도메인**: 워크로드 실행 (codex-manager의 두 레인이 관리 설정 `config.toml`에 `db` MCP로 등록해 쓴다 — `codex.go`)
- **입력·출력**: 작업·턴 기록 도구(기본 표면), 모니터 전용 `monitor_round_prepare`·`next`·`intent`·`settle`·`inspect`(`docs/monitor-task-round.md`). `raw_query`·`raw_exec`는 `SESSION_DB_RAW_SQL=debug`인 사이드카에서, 사람이 대화하는 레인(부모 또는 단일 레인)에만 열린다. 모니터 레인은 받지 않는다(`session_db_mcp.go` `rawSQLOffered`, AC-N6 개정).
- **지켜야 할 조건**: 이 DB는 채팅 슬롯의 장부이지 플랫폼 세션 목록이 아니다. 어떤 도구도 세션 생성·삭제, 푸시, 턴 시작, 예약을 하지 않는다(`docs/session-ledger.md`). codex-task·Claude 작업자는 이 DB를 받지 않는다.
- **사용 용어**: [작업 기록](../glossary.md#작업-기록-work-records), [레인](../glossary.md#레인-lane), [모니터 회차](../glossary.md#모니터-회차-monitor-round)

## 작업 기록 조회·요청 API

- **방식**: HTTP (control plane → 워크로드 에이전트 → 루프백 사이드카로 두 단계)
- **코드 위치**: 사이드카 쪽 `data-plane/cmd/agent/session_db_mcp.go` (`/session-db/work/tasks`, `/session-db/work/turns`, `/session-db/work/requests`, `/session-db/work/monitor`), 에이전트 쪽 중계 `session_work_http.go`·`session_work_agent.go`·`session_work_monitor_view.go` (`GET /work/tasks`, `GET /work/turns`, `POST /work/requests`, `GET /work/monitor`, mux는 `claude.go`), control plane 형태 `control-plane/internal/session/work.go`·`work_monitor.go`
- **소비 도메인**:
  - 세션 수명주기 (`adapter/agent/work.go` ← `service/manager.go` `WorkTasks`, `WorkTurns`, `CreateWorkRequest`, `WorkMonitor` ← `GET /api/v1/sessions/{id}/work/...`)
  - 워크로드 실행 (에이전트가 control plane 요청을 사이드카로 넘긴다)
- **출력**: `session.WorkTaskPage`, `WorkTurnPage`, `WorkRequestStored`, `WorkMonitorView`
- **지켜야 할 조건**: 작업 기록은 task 행과 turn 행 두 개체만 밖으로 나간다. 부모의 부기·모니터 루프·턴 claim 토큰은 별도 레코드에 둔다(`session_work.go` 주석, AC-N9·N10).
- **사용 용어**: [작업 기록](../glossary.md#작업-기록-work-records), [턴](../glossary.md#턴-turn)

## scheduler MCP

- **방식**: MCP over HTTP 루프백 (`SESSION_SCHEDULER_MCP_URL`, 경로 `/scheduler/mcp`, 레인별 주소는 `<접두어>/lane/<role>/<run>`)
- **코드 위치**: `data-plane/cmd/agent/scheduler.go`, 에이전트 주소 해석 `scheduler_agent.go`
- **소비 도메인**: 워크로드 실행 (codex 세션의 모델이 "나중에·반복해서" 돌 프롬프트를 등록한다 — `codex.go`가 관리 설정에 등록)
- **출력**: 예약 실행은 등록한 레인의 루프백 `POST /write`로 들어간다(AC-P2). control plane을 거치지 않는다.
- **지켜야 할 조건**: 예약은 사이드카 메모리의 `schedules` 맵에 있다. 실행이 갈 레인은 인자가 아니라 등록이 들어온 주소로 정해진다(AC-P4).
- **사용 용어**: [스케줄](../glossary.md#스케줄-schedule), [레인](../glossary.md#레인-lane)

## GET /scheduler

- **방식**: HTTP
- **코드 위치**: 에이전트 `claude.go` (`agentSchedulerPath`)가 사이드카 `scheduler.go` `serveState`(`/scheduler/state`)로 넘긴다
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `ActiveSchedules` ← `service/manager.go` `Service.holdingForSchedules`)
- **출력**: 살아 있는 예약 수
- **지켜야 할 조건**: 예약이 남아 있는 codex 세션은 유휴 회수기가 얼리지 않는다(AC-P3). 읽지 못하면 보통 유휴 규칙을 적용한다.
- **사용 용어**: [스케줄](../glossary.md#스케줄-schedule), [유휴 회수](../glossary.md#유휴-회수-idle-reaper)
