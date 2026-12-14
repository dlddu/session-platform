# 매니저 작업 체계 — 외부 의존성

이 도메인 코드가 직접 연결하는 바깥과, 코드를 바꿀 때 함께 봐야 하는 레포 밖 계약 상대를 적는다. 레포 전체 목록은 [외부 의존성](../external-dependencies.md)에 있다.

## 외부 시스템

### SQLite 파일 (인증 슬롯 PVC)

- **종류**: 인프라 (파일 저장소)
- **사용 하위 영역**: 저장소·도구 표면. 다른 영역은 저장소가 연 연결로만 닿는다.
- **연결 코드**: `data-plane/cmd/agent/manager_work_db_mcp.go` `managerWorkDB.handle`
- **설정**: `MANAGER_WORK_DB_DIR`(사이드카), `MANAGER_WORK_DB_MCP_URL`(워크로드), `MANAGER_WORK_DB_RAW_SQL`(디버그 opt-in)
- **실패 시 동작**:
    - 열기 실패는 그 호출의 도구 오류로 끝나고, 다음 호출에서 다시 연다.
    - 잠금 대기는 `busy_timeout` 5초까지다. 호출 하나는 30초까지다(`managerWorkDBCallTimeout`).
    - 그 밖의 저장 오류는 `storage_error`("커밋됐는지 모른다")가 된다.
- **버전·계약**: NFS 위라 `journal_mode(DELETE)`, 연결 1개. 다른 프로세스의 쓰기는 지원하지 않는다.

### 같은 파드의 워크로드 에이전트 (루프백 HTTP)

- **종류**: 같은 레포의 다른 프로세스 (같은 바이너리, 다른 역할)
- **사용 하위 영역**:
    - 결과 수거: `GET /turn`
    - 레인·인계: `POST /monitor/write`, `GET /monitor/turn`·`/monitor/queue`·`/monitor/turns`
    - 세션 밖 경로: 답변 통지와 모니터 보기
    - 스케줄러: `GET /queue`, `POST /write`, `GET /turn`
- **연결 코드**: 워크로드 실행 `agent_loopback.go` `agentLoopbackClient`([인터페이스](../interfaces/workload.md#agentloopbackclient)), `session_work_lane.go` `monitorLaneClient`
- **설정**: `SESSION_SCHEDULER_AGENT_URL`, `MANAGER_MONITOR_WRITE_URL`(루프백만 받는다)
- **실패 시 동작**:
    - 레인 호출은 10초(`laneCallTimeout`), 스케줄러 호출은 10초(`schedulerAgentCall`, 클라이언트 자체 상한 `agentLoopbackCall`도 10초)까지다.
    - 증거 수거의 실패는 오류를 내지 않고 증거 없이 넘어간다. 뒤의 쓰기가 증거 없음으로 거절한다.
    - 답변 통지 전달 실패는 행을 남겨 다음 sweep이 다시 들고 간다.
    - 레인이 답하지 않으면 모니터 보기는 `observed: false`이다.
- **버전·계약**: 접수 번호와 `/turn` 답의 모양은 워크로드 실행의 `turn_ticket.go`가 정한다.

### control plane 내부 API (모니터 파드 회수)

- **종류**: 같은 레포의 다른 서비스
- **사용 하위 영역**: 모니터 루프·회차·회수
- **연결 코드**: `monitor_reclaim.go` `managerWorkDB.submitMonitorReclaim`
- **설정**: `MONITOR_RECLAIM_URL`, `MONITOR_LANE_PROOF_FILE`
- **실패 시 동작**:
    - 호출 전체가 10초까지다.
    - 리다이렉트를 따르지 않는다.
    - 지우기 전 거절(`errReclaimRefused`)이면 회수 기록의 `pending` 행을 지운다.
- **버전·계약**: [모니터 파드 회수 내부 API](../interfaces/entry.md#모니터-파드-회수-내부-api)

## 레포 밖 계약 상대

런타임에 연결하지는 않지만, 이 도메인의 도구 이름·인자·거절 문장·전달문을 그대로 읽는 상대다. 이 도메인 코드를 바꾸면 함께 바꿔야 한다.

| 상대 | 기대는 것 | 근거 |
|---|---|---|
| `dlddu/plugin-marketplace`의 매니저 스킬(`task-session-lifecycle`·`task-monitoring-lifecycle` 계열) | 도구 이름과 인자, 거절 문장, 답변 통지 전달문(`answerNoticePrompt`)을 인용한 `review-answer-notice.md` | [복잡성 — 매니저 작업 체계](../complexity.md#매니저-작업-체계), `session_work_answer_notice.go` `answerNoticePrompt` 주석 |
| `dlddu/pocket-aide` 앱 | control plane을 거친 작업·턴·요청·모니터 보기의 JSON 모양 | `docs/prd/manager-work-system.md` AC-N7·N16 (**추정**: 앱이 이 모양을 직접 파싱한다 — 이 레포에서는 확인할 수 없다) |

## 핵심 라이브러리

| 라이브러리 | 역할 | 영향 범위 |
|---|---|---|
| `modernc.org/sqlite` 1.46 | cgo 없는 SQLite 드라이버 | 저장소. 트리거·부분 인덱스·`json_extract`·`ON CONFLICT … DO UPDATE` 같은 SQLite 문법을 상태 전이·결과 수거·회차가 직접 쓴다 |
| Go 표준 `database/sql` | 트랜잭션 | 호출 하나 = 트랜잭션 하나라는 구조 전체 |
