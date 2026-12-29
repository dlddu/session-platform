# 세션 수명주기 도메인 인터페이스

## session.Manager

- **방식**: 동기 호출 (Go 인터페이스)
- **코드 위치**: 포트 `control-plane/internal/session/manager.go` `Manager`, 구현 `control-plane/internal/service/manager.go` `Service` (`service.New`)
- **소비 도메인**:
  - 진입점·테넌시 (`control-plane/internal/api/api.go`의 핸들러 전부, `api/work.go`, `api/lane.go`, `api/monitor_reclaim.go`)
  - 승인 게이트·세션 MCP (`control-plane/internal/api/repo_access.go` `NewRepoAccess` — 접근 요청을 남긴 세션을 확인한다)
  - 같은 도메인의 유휴 회수기 `service/reaper.go` `NewIdleReaper`도 같은 포트를 쓴다
- **입력·출력**: 세션 생성·조회·목록(`Create`, `Get`, `List`), 출력·쓰기(`Read`, `Stream`, `ReadLane`, `StreamLane`, `Write`, `WriteTurn`), 전이(`Switch`, `Snapshot`, `Restore`, `Recover`, `Terminate`), 워크로드 기능(`RefreshPlugins`, `Questions`, `AnswerQuestion`, `Steer`, `ToolApprovals`, `DecideToolApproval`), 작업 기록(`WorkTasks`, `WorkTurns`, `CreateReviewAnswer`, `WorkMonitor`, `SessionLanes`), 모니터 회수(`ReclaimMonitorWorkloadPod`)
- **실패**: `control-plane/internal/session/session.go`의 오류 값 — `ErrNotFound`, `ErrInvalidState`, `ErrConflict`(동시 전이), `ErrAlreadyExists`, `ErrInvalidInput`, `ErrRequestBodyTooLarge`, `ErrWorkloadPromptTooLarge`, `ErrWorkloadQueueFull`, `ErrWorkloadOutputFull`, `ErrCheckpointDisabled`(아카이브 게이트 꺼짐), `ErrWorkloadBusy`, `ErrPluginRefreshFailed`, `ErrAuthPoolExhausted`, `ErrUnauthenticated`, `ErrForbidden`. HTTP 상태로의 대응은 `api/api.go`가 한다.
- **지켜야 할 조건**:
  - Read·Write·Switch는 상태에 따라 갈린다(AC-C2~C4). snapshot 상태 세션은 Switch·Restore로 새 파드에 되살린다.
  - 모든 전이는 `store.StateStore`의 compare-and-swap과 Lease로 원자적이다(AC-C1). 여러 control plane 레플리카가 같은 세션을 동시에 건드려도 하나만 이긴다.
  - 생성과 복원은 호출자 연결보다 오래 산다(AC-A4).
  - SSE 스트림(`Stream`)을 여는 것만으로는 상태를 올리거나 `lastAccess`를 건드리지 않는다(README §Architecture).
- **사용 용어**: [세션](../glossary.md#세션-session), [세션 상태](../glossary.md#세션-상태-state), [유휴 회수](../glossary.md#유휴-회수-idle-reaper), [레인](../manager-work-system/glossary.md#레인-lane)

## 워크로드 파드 구성

- **방식**: 파드 구성 (환경 변수·볼륨·라벨). control plane이 파드를 만들 때 넣고, 각 컨테이너가 시작할 때 읽는다.
- **코드 위치**: `control-plane/internal/adapter/k8s/client_orchestrator.go`(`*EnvVar` 상수와 파드 스펙), 타입별 추가는 같은 폴더의 `codex.go`, `minimax_code.go`, `auth_pool.go`, `drop.go`, `repo_access.go`, `shared_volume.go`, `auto_archive.go`, `memory_tier.go`
- **소비 도메인**:
  - 워크로드 실행 — `DATA_PLANE_WORKLOAD`, `DATA_PLANE_AGENT_ADDR`, `DATA_PLANE_RESTORE_MODE`, `SHELL_STATE_DIR`, `CLAUDE_CODE_STATE_DIR`, `CLAUDE_CODE_MODEL`, `CLAUDE_CODE_EFFORT`, `CODEX_MODEL`, `CODEX_REASONING_EFFORT`, `MINIMAX_CODE_MODEL`, `SESSION_ID`, `AUTO_ARCHIVE_URL_BASE` (`data-plane/cmd/agent/main.go` `main`)
  - 자격 증명·플러그인 사이드카 — `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_CA_CERT`, `DATA_PLANE_PROXY_PLACEMENT`, `K3S_MCP_URL`, `K3S_MCP_TOKEN`, `K3S_MCP_TOOL_POLICY`, `K3S_MCP_PROXY_URL`, `PLUGIN_SEED_PLUGINS`, `PLUGIN_SEED_MARKETPLACE_URL`, `PLUGIN_SEED_MARKETPLACE_DIR`, `CLAUDE_CODE_PLUGINS`, `AGENT_AUTH_SLOT_DIR`
  - 승인 게이트·세션 MCP — `SESSION_MCP_URL`, `APPROVAL_GATEWAY_URL`, `APPROVAL_GATEWAY_TOKEN_FILE`, `SESSION_SHARED_DIR`, `DROP_URL`, `DROP_TOKEN_FILE`, `REPO_ACCESS_URL`, `REPO_ACCESS_TOKEN_FILE`
  - 매니저 작업 체계 — `MANAGER_WORK_DB_DIR`, `MANAGER_WORK_DB_MCP_URL`, `MANAGER_WORK_DB_RAW_SQL`, `MANAGER_MONITOR_LANE`, `MANAGER_MONITOR_RUNNER`, `MANAGER_MONITOR_CODEX_MODEL`, `MANAGER_MONITOR_CODEX_EFFORT`, `MANAGER_MONITOR_CLAUDE_MODEL`, `MANAGER_MONITOR_CLAUDE_EFFORT`, `MANAGER_MONITOR_STATE_DIR`, `MANAGER_MONITOR_WRITE_URL`, `MONITOR_RECLAIM_URL`, `SESSION_SCHEDULER_AGENT_URL`, `SESSION_SCHEDULER_MCP_URL`
- **지켜야 할 조건**:
  - 이름과 포트는 양쪽 코드에 따로 적혀 있고, 서로 "Keep in sync" 주석으로만 묶여 있다(예: `main.go`의 `helperProxyPort = 8091`, `sessionMCPPort = 8092`, `defaultAddr = ":8090"`). 한쪽만 바꾸면 컴파일은 되고 파드가 실패한다.
  - 자격 증명(`*_TOKEN`, `auth-token`)은 사이드카 컨테이너에만 들어가고, 도구를 실행하는 컨테이너에는 자리표시자만 간다(AC-E6, README) — 단 claude-code 의 구독 모드(`oauth-token`, AC-E7)만 예외로, 주 컨테이너가 그 토큰을 받는다.
  - 라벨 `session-id`, `app.kubernetes.io/managed-by=control-plane`과 파드 역할 라벨은 회수·인증 판단에 쓰인다(`k8s.LabelSessionID`, `LabelPodRole`, `LabelWorkloadType`).
- **사용 용어**: [워크로드 파드](../glossary.md#워크로드-파드-workload-pod), [헬퍼 파드](../glossary.md#헬퍼-파드-helper-pod), [사이드카](../glossary.md#사이드카-sidecar)
