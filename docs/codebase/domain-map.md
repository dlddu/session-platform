# 도메인 관계도

session-platform을 6개 도메인으로 나눈다. 경계는 **코드를 유지보수하기 좋은 묶음**으로 정한다 — 함께 바뀌고 서로 많이 부르는 코드를 한 도메인에 둔다. `docs/prd/`의 PRD(AC 접두어)와 1:1로 맞추지 않고, 대신 도메인과 항목마다 그 코드가 **생긴 목적**(근거 PRD·AC)을 적어 거꾸로 따라갈 수 있게 한다. 그래서 한 PRD의 기능이 다른 도메인에 있을 수 있다. 예를 들어 매니저 작업 체계 PRD가 만든 [접수 번호](glossary.md#접수-번호-turn-ticket)(AC-N11)와 공개 이벤트(AC-N16)는 모든 에이전트 쓰기·읽기에 쓰이는 범용 장치라 워크로드 실행에 있다. 사람과 이야기할 때는 PRD의 이름과 AC로 말하고, 이 문서들은 그 말이 코드의 어디에 있는지를 잇는다.
data plane 에이전트는 Go 패키지 하나(`data-plane/cmd/agent`, `package main`)라서 도메인 경계가 패키지가 아니라 **파일 묶음**이다. 그래서 data plane 안의 관계는 import가 아니라 HTTP·MCP 경로와 함수 호출로 확인했다.

## 도메인

| 도메인 | 책임 | 코드 위치 | 근거 PRD | 핵심 용어 |
|---|---|---|---|---|
| 진입점·테넌시 | `/api/v1` REST·SSE와 SPA, 호출자 인증(테넌트 토큰·data plane 파드 토큰), data plane이 부르는 내부 API | `control-plane/internal/api/` (`repo_access.go` 제외), `internal/static/`, `internal/tenancy/`, `internal/helperauth/`, `control-plane/api/openapi.yaml`, `web/` | `multitenancy.md`(AC-K), `state-api.md`(AC-C) | [테넌트](glossary.md#테넌트-tenant), [운영자](glossary.md#운영자-operator) |
| 세션 수명주기 | 세션·상태 전이, 워크로드 파드 오케스트레이션, 유휴 회수, 스냅샷·복원·자동 아카이브·매니페스트 | `control-plane/internal/session/`, `service/`, `store/`, `adapter/configmap/`, `adapter/k8s/`(`auth_pool*.go`, `shared_volume.go`, `network_policy.go`, `repo_access.go` 제외), `adapter/archive/`, `adapter/checkpointstore/`, `adapter/agent/` | `architecture.md`(AC-A), `lifecycle.md`(AC-B), `state-api.md`(AC-C) | [세션](glossary.md#세션-session), [세션 상태](glossary.md#세션-상태-state), [스냅샷 트랜잭션](glossary.md#스냅샷-트랜잭션-snapshottransaction), [아카이브](glossary.md#아카이브-archive) |
| 워크로드 실행 | 워크로드 파드 안의 에이전트 HTTP 서버, 셸(PTY)과 에이전트 워크로드 4종 실행, 프롬프트 큐·출력 버퍼·턴, 도구 승인·질문·steer, 자기 상태를 아카이브로 내보내고 되살리는 쪽. `main.go`는 모든 data plane 역할의 분기점이기도 하다 | data plane `main.go`, `checkpoint.go`, `state_archive.go`, `auto_archive.go`, `archive_mtime.go`, `restored_marker.go`, `claude*.go`(`claude_plugins.go` 제외), `codex.go`, `codex_stream.go`, `codex_steer.go`, `codex_config.go`, `minimax_code.go`, `minimax_tools.go`, `output_stream.go`, `scrollback_mirror.go`, `agent_loopback.go`, `turn_ticket.go`, `turn_public_events.go`, `steer_target.go`, `process_memory.go`, `agent_cli.go`, `data-plane/claude-runner/`, `data-plane/codex-runner/` | `shell-workload.md`(AC-D), `claude-code-workload.md`(AC-E), `minimax-code-workload.md`(AC-G), `codex-workload.md`(AC-J), `codex-task-workload.md`(AC-M) · `manager-work-system.md`(AC-N11 접수 번호 `turn_ticket.go`, AC-N16 공개 이벤트 `turn_public_events.go`) | [워크로드 타입](glossary.md#워크로드-타입-workloadtype), [턴](glossary.md#턴-turn), [접수 번호](glossary.md#접수-번호-turn-ticket), [출력 버퍼](glossary.md#출력-버퍼-scrollback) |
| 자격 증명·플러그인 사이드카 | 모델 자격 증명을 도구 실행 컨테이너 밖에 두는 credential proxy, K3s MCP proxy, GitHub 단명 토큰 설치, 플러그인·스킬 공급, 인증 슬롯 | data plane `credential_proxy*.go`, `k3s_mcp_proxy.go`, `k3s_mcp_tool_deny.go`, `github_credentials_mcp.go`, `github_credentials_route.go`, `claude_plugins.go`, `codex_skills*.go`, `codex_plugin_refresh.go`, `minimax_marketplace.go`, `minimax_plugins.go`, `minimax_mcp_registration.go`, `auth_slot.go` · control plane `adapter/k8s/auth_pool*.go` | `claude-code-workload.md`(AC-E6·E9·E10), `codex-task-workload.md`(AC-M5), `session-plugins.md`(AC-L), `agent-auth-pool.md`(AC-N1~N8) | [사이드카](glossary.md#사이드카-sidecar), [플러그인 시드](glossary.md#플러그인-시드-plugin-seed), [인증 슬롯](glossary.md#인증-슬롯-auth-slot), [GitHub 토큰 설치](glossary.md#github-토큰-설치-github-credentials) |
| 승인 게이트·세션 MCP | 승인 게이트를 쓰는 타입의 헬퍼 파드, 세션 MCP 도구, 외부 승인 게이트웨이, 공유 볼륨, drop, 비공개 레포 허용 목록·접근 요청 | data plane `session_mcp*.go`, `approval_gateway.go`, `approval_wait.go` · control plane `repoaccess/`, `api/repo_access.go`, `adapter/k8s/shared_volume.go`, `network_policy.go`, `repo_access.go` | `approval-gate.md`(AC-F), `drop-file-share.md`(AC-I), `repo-access.md`(AC-H) | [승인 게이트](glossary.md#승인-게이트-approval-gate), [헬퍼 파드](glossary.md#헬퍼-파드-helper-pod), [세션 MCP](glossary.md#세션-mcp-session-mcp), [허용 목록](glossary.md#허용-목록-allowlist) |
| 매니저 작업 체계 | 매니저 세션의 작업(task)·턴 기록과 SQLite 매니저 작업 DB, 상태 전이·검토·직접 진행, 부모/모니터 두 레인과 인계·답변 통지, 모니터 회차·잔류 파드 회수, 세션 스케줄러(매니저가 아닌 `codex-task` 사이드카에서도 돈다 — 코드가 레인의 큐 상태와 에이전트 루프백 클라이언트를 레인·결과 수거와 함께 써서 이 도메인에 둔다) | data plane `session_work*.go`, `manager_work_db_mcp.go`, `manager_lane.go`, `monitor_reclaim.go`, `scheduler.go`, `scheduler_agent.go` · control plane `session/work.go`, `work_monitor.go`, `lane.go` | `agent-auth-pool.md`(AC-N6), `manager-work-system.md`(AC-N7~N17), `session-scheduler.md`(AC-P) · `docs/manager-work-system-contract.md`, `docs/monitor-task-round.md` | [작업 기록](manager-work-system/glossary.md#작업-기록-work-records), [작업 상태](manager-work-system/glossary.md#작업-상태-work-status), [검토](manager-work-system/glossary.md#검토-review), [직접 진행](manager-work-system/glossary.md#직접-진행-direct-hold), [레인](manager-work-system/glossary.md#레인-lane), [스케줄](manager-work-system/glossary.md#스케줄-schedule) |

공용: `control-plane/cmd/control-plane/`(모든 어댑터를 조립하는 main), `deploy/`(매니페스트·오버레이), `scripts/`, `tools/`(문서↔코드 게이트), `Makefile`, `.github/` — 도메인 관계 대상이 아니다.

## 관계도

워크로드 파드 구성(환경 변수·볼륨)을 받는 관계는 data plane 도메인 모두가 세션 수명주기에 기대는 것이라 그림에서는 뺐다. 아래 [관계](#관계) 표에는 있다.

```mermaid
graph LR
  entry[진입점·테넌시] -->|동기 호출| life[세션 수명주기]
  entry -->|HTTP| gate[승인 게이트·세션 MCP]
  life -->|HTTP| run[워크로드 실행]
  life -->|HTTP| gate
  life -->|HTTP| work[매니저 작업 체계]
  life -->|동기 호출·HTTP| side[자격 증명·플러그인 사이드카]
  run -->|HTTP·MCP 루프백| side
  run -->|MCP·HTTP| gate
  run -->|MCP·HTTP 루프백| work
  work -->|HTTP 루프백| run
  work -->|HTTP| entry
  gate -->|HTTP| side
  gate -->|동기 호출| entry
  gate -->|동기 호출| life
  life --> k8s[(Kubernetes API)]
  life --> s3[(S3 아카이브)]
  side --> model[(모델 API·K3s MCP)]
  gate --> ext[(PocketAide·drop·GitHub·웹)]
```

## 관계

| 소비 → 제공 | 방식 | 근거 인터페이스 |
|---|---|---|
| 진입점 → 세션 수명주기 | 동기 호출 | [session.Manager](interfaces/lifecycle.md#sessionmanager) |
| 진입점 → 승인 게이트 | HTTP | [repo-access 관리 API](interfaces/approval-gate.md#repo-access-관리-api) |
| 세션 수명주기 → 워크로드 | HTTP | [에이전트 출력·쓰기 API](interfaces/workload.md#에이전트-출력쓰기-api), [셸 쓰기·attach](interfaces/workload.md#셸-쓰기attach), [도구 승인·질문·steer API](interfaces/workload.md#도구-승인질문steer-api), [POST /plugins/refresh](interfaces/workload.md#post-pluginsrefresh), [스냅샷·복원 엔드포인트](interfaces/workload.md#스냅샷복원-엔드포인트) |
| 세션 수명주기 → 승인 게이트 | HTTP | [GET /approval](interfaces/approval-gate.md#get-approval) |
| 세션 수명주기 → 매니저 작업 체계 | HTTP | [작업 기록 조회·요청 API](interfaces/work.md#작업-기록-조회요청-api), [레인 경로와 GET /lanes](interfaces/work.md#레인-경로와-get-lanes), [GET /scheduler](interfaces/work.md#get-scheduler) |
| 세션 수명주기 → 사이드카 | 동기 호출·HTTP | [k8s.AuthPool](interfaces/sidecars.md#k8sauthpool), [GET /auth-slot](interfaces/sidecars.md#get-auth-slot), [POST /github-credentials](interfaces/sidecars.md#post-github-credentials) |
| 워크로드·사이드카·승인 게이트·매니저 작업 체계 → 세션 수명주기 | 파드 구성 | [워크로드 파드 구성](interfaces/lifecycle.md#워크로드-파드-구성) |
| 워크로드 → 사이드카 | HTTP·MCP 루프백 | [credential proxy](interfaces/sidecars.md#credential-proxy), [K3s MCP proxy](interfaces/sidecars.md#k3s-mcp-proxy), [github MCP](interfaces/sidecars.md#github-mcp), [플러그인 시드](interfaces/sidecars.md#플러그인-시드) |
| 워크로드 → 승인 게이트 | MCP·HTTP | [세션 MCP 도구](interfaces/approval-gate.md#세션-mcp-도구), [GET /notices](interfaces/approval-gate.md#get-notices) |
| 워크로드 → 매니저 작업 체계 | MCP·HTTP 루프백 | [db MCP](interfaces/work.md#db-mcp), [scheduler MCP](interfaces/work.md#scheduler-mcp), [작업 기록 조회·요청 API](interfaces/work.md#작업-기록-조회요청-api) |
| 워크로드 → 매니저 작업 체계 | 함수 호출 | [mountManagerWorkRoutes](interfaces/work.md#mountmanagerworkroutes) (에이전트 HTTP 서버에 이 도메인의 경로를 다는 한 접점) |
| 매니저 작업 체계 → 워크로드 | HTTP 루프백 | [에이전트 출력·쓰기 API](interfaces/workload.md#에이전트-출력쓰기-api) (스케줄 실행·인계·답변 통지의 `POST /write`, 접수 번호 풀이와 수거 증거의 `GET /turn`, `GET /queue`·`/turns`) |
| 매니저 작업 체계 → 워크로드 | 함수 호출 | [agentLoopbackClient](interfaces/workload.md#agentloopbackclient) (스케줄러·결과 수거가 같은 파드의 레인에 닿는 클라이언트와 큐 상태 모양) |
| 매니저 작업 체계 → 진입점 | HTTP | [모니터 파드 회수 내부 API](interfaces/entry.md#모니터-파드-회수-내부-api) |
| 승인 게이트 → 사이드카 | HTTP | [K3s MCP proxy](interfaces/sidecars.md#k3s-mcp-proxy) (레포 한정 GitHub 토큰) |
| 승인 게이트 → 진입점·테넌시 | 동기 호출 | [helperauth.Verifier](interfaces/entry.md#helperauthverifier) |
| 승인 게이트 → 세션 수명주기 | 동기 호출 | [session.Manager](interfaces/lifecycle.md#sessionmanager) (`api/repo_access.go` `NewRepoAccess`) |

외부 시스템과의 연결은 [외부 의존성](external-dependencies.md)에 있다.
