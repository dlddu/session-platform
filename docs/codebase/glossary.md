# 용어집

영문 용어를 먼저, 그다음 가나다순으로 적는다.

[매니저 작업 체계](domain-map.md#도메인) 도메인의 용어(작업 기록, 작업 상태, 검토, 레인, 인계, 수거, 완료 판정, 매니저 작업 DB, 스케줄 등)는 이 파일에 없다. 그 도메인의 [매니저 작업 체계 용어집](manager-work-system/glossary.md)에만 있고, 지금 쓰지 않는 옛 용어는 [퇴역 용어](manager-work-system/retired-terms.md)에 있다. 이 파일은 나머지 다섯 도메인(진입점·테넌시, 세션 수명주기, 워크로드 실행, 자격 증명·플러그인 사이드카, 승인 게이트·세션 MCP)의 용어를 모은다.

## drop

- **정의**: 같은 운영자의 클러스터 안 파일 전달 서비스(`dlddu/drop`). 세션 MCP가 공유 볼륨의 파일을 내보내고 받아 오는 상대다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `drop_upload`, `drop_download` (`data-plane/cmd/agent/session_mcp_drop.go`), 설정 `DROP_URL`

## GitHub 토큰 설치 (GitHub credentials)

- **정의**: 사이드카의 K3s MCP로 단명 GitHub 토큰을 발급받아, 대화를 거치지 않고 파드 HOME의 git·gh 설정 파일에 바로 쓰는 일. 세션 안의 모델이 부르거나(AC-E9·M5), 다른 세션이 API로 지목해 부른다(AC-E10).
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `github` stdio MCP (`/agent github-credentials-mcp`, `data-plane/cmd/agent/github_credentials_mcp.go`), `POST /github-credentials` (`github_credentials_route.go`), `session.GitHubCredentials`, API `POST /api/v1/sessions/{id}/github-credentials`
- **혼동 주의**: 레포 접근의 `git_clone`도 레포 한정 GitHub 토큰을 받지만, 그것은 승인 게이트 타입(minimax-code)의 헬퍼 파드가 클론에만 쓰는 토큰이다. 이 기능은 claude-code·codex-task 파드 안의 git·gh가 쓴다.

## K3s MCP

- **정의**: 홈랩 클러스터를 다루는 MCP 서버. GitHub App 토큰 발급(`github_app_installation_token`) 같은 도구를 준다. 세션은 토큰을 직접 갖지 않고 사이드카를 거쳐 쓴다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k3s-mcp-proxy` 컨테이너 (`data-plane/cmd/agent/k3s_mcp_proxy.go`), `K3S_MCP_URL`, `K3S_MCP_TOKEN`
- **혼동 주의**: codex 매니저 파드에서는 같은 `k3s-mcp-proxy` 사이드카가 [매니저 작업 DB](data.md#매니저-작업-db-sqlite)와 [스케줄](manager-work-system/glossary.md#스케줄-schedule)도 함께 서빙한다. 컨테이너 이름만 보고 K3s MCP 일만 한다고 보면 안 된다.

## 공유 볼륨 (Shared volume)

- **정의**: 승인 게이트를 쓰는 세션에서 워크로드 파드와 헬퍼 파드가 함께 마운트하는 ReadWriteMany 볼륨. 두 파드가 파일을 주고받는 자리다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `SESSION_SHARED_DIR`, 마운트 `/shared` (`control-plane/internal/adapter/k8s/shared_volume.go`)

## 도구 승인 (Tool approval)

- **정의**: claude-code 턴이 사람에게 물어야 하는 도구 호출을 세션 소유자가 하나씩 허용·거부하는 일.
- **도메인**: 워크로드 실행
- **코드 이름**: `session.PendingToolApproval`, `ToolApprovalPage` (`control-plane/internal/session/tool_approvals.go`), `data-plane/cmd/agent/claude_approvals.go`, API `/api/v1/sessions/{id}/tool-approvals`
- **혼동 주의**: "승인"이 네 가지로 쓰인다 — ① 이것(세션 소유자가 SPA에서 결정), ② [승인 게이트](#승인-게이트-approval-gate)(minimax-code의 외부 도구를 PocketAide에서 사람이 승인), ③ 레포 [접근 요청](#접근-요청-access-request)의 승인(운영자), ④ CI의 `review/manual-approval`(`docs/review-policy.md`). 코드에서도 `approval`이라는 같은 단어를 쓴다.

## 매니페스트 (Manifest)

- **정의**: 세션 레코드를 잃어도 남는 레코드 사본. 최신 스냅샷 아카이브를 가리키며, 레코드를 잃은 세션을 되살릴(`recover`) 때 쓴다. 사용자가 세션을 삭제하면 함께 지워진다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.Manifest` (`control-plane/internal/session/manifest.go`), S3 키 `manifests/<id>.json`

## 메모리 배수 (Memory multiplier)

- **정의**: 세션 워크로드 파드의 메모리 등급. 생성 때 고른다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.MemoryMultipliers = {1, 2, 4, 8}` (`control-plane/internal/session/memory.go`), 높은 등급의 노드 배치 `SESSION_HIGH_MEMORY_NODE_SELECTOR` (`adapter/k8s/memory_tier.go`)

## 사이드카 (Sidecar)

- **정의**: 워크로드 파드 안에서 워크로드 컨테이너 옆에 도는 루프백 컨테이너. 자격 증명과 외부 연결을 도구 실행 컨테이너 밖에 두기 위해 있다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `credential-proxy`(`DATA_PLANE_WORKLOAD=credential-proxy`), `k3s-mcp-proxy` 컨테이너
- **혼동 주의**: 승인 게이트를 쓰는 타입에서는 같은 프록시가 사이드카가 아니라 [헬퍼 파드](#헬퍼-파드-helper-pod)의 컨테이너로 옮겨 간다(`DATA_PLANE_PROXY_PLACEMENT`).

## 세션 (Session)

- **정의**: 사용자가 만드는 작업 단위 하나. 전용 워크로드 파드 하나에 1:1로 매핑되고, 워크로드 타입·모델·플러그인은 만들 때 정해져 바뀌지 않는다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.Session` (`control-plane/internal/session/session.go`), ConfigMap `session-<id>`, API `/api/v1/sessions`

## 세션 MCP (Session MCP)

- **정의**: 승인 게이트를 쓰는 세션의 헬퍼 파드에서 도는 MCP 서버. 외부로 나가는 도구(웹 가져오기, git, 레포 접근 요청, drop)를 제공하고, 대부분 승인 게이트를 먼저 지난다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `DATA_PLANE_WORKLOAD=mcp` (`data-plane/cmd/agent/session_mcp.go`), `SESSION_MCP_URL`, 포트 8092
- **혼동 주의**: codex 매니저의 `db` MCP·`scheduler` MCP는 세션 MCP가 아니다. 그것들은 [매니저 작업 체계](domain-map.md#도메인) 도메인의 루프백 MCP다.

## 세션 상태 (State)

- **정의**: 세션의 세 상태. `active`(파드가 살아 있고 쓰이는 중), `idle`(파드는 살아 있고 쓰이지 않음), `snapshot`(아카이브로 얼고 파드는 회수됨).
- **도메인**: 세션 수명주기
- **코드 이름**: `session.State` — `StateActive`, `StateIdle`, `StateSnapshot` (`control-plane/internal/session/session.go`)
- **혼동 주의**: `snapshot`은 상태 이름이자 동작(`Manager.Snapshot`, `POST .../snapshot`)이다. 동작의 결과로 상태가 `snapshot`이 된다.

## 스냅샷 트랜잭션 (SnapshotTransaction)

- **정의**: 세션을 얼리는 과정을 세대(generation)마다 `preparing → committing` 두 단계로 기록한 것. 세대와 소유자 fence가 먼저 저장된 뒤에야 아카이브를 받는다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.SnapshotTransaction`, `SnapshotPhasePreparing`, `SnapshotPhaseCommitting` (`session.go`), `service/manager.go` `finalizeSnapshotLocked`, `abortSnapshotGeneration`, 헤더 `X-Session-Checkpoint-ID`
- **혼동 주의**: 엔드포인트와 일부 타입 이름은 아직 "checkpoint"(`/checkpoint`, `archive.Checkpointer`, `checkpointstore`)이지만 지금 내용은 CRIU 체크포인트가 아니라 파일시스템 [아카이브](#아카이브-archive)다. CRIU 검증 기록은 `docs/criu-verification.md`에 은퇴한 기록으로 남아 있다.

## 스티어 (Steer)

- **정의**: 실행 중인 턴에 끼워 넣는 메시지. 특정 요청을 겨냥할 수 있다.
- **도메인**: 워크로드 실행
- **코드 이름**: `session.SteerRequest`, `Steered` (`control-plane/internal/session/codex.go`), `POST /steer` (`data-plane/cmd/agent/codex_steer.go`, `steer_target.go`)

## 승인 게이트 (Approval gate)

- **정의**: 워크로드 타입이 갖추는 보호 장치. 세션의 외부 도구 호출마다 사람(PocketAide 앱)의 승인을 받게 하고, egress를 헬퍼 파드로 좁힌다. 지금은 `minimax-code`만 갖는다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `WorkloadType.HasApprovalGate` (`control-plane/internal/session/minimax_code.go`), `approvalGateway` (`data-plane/cmd/agent/approval_gateway.go`), `APPROVAL_GATEWAY_URL`
- **혼동 주의**: [도구 승인](#도구-승인-tool-approval) 항목의 "승인" 네 가지 참고.

## 아카이브 (Archive)

- **정의**: 워크로드의 상태 디렉터리(+ 게이트 타입은 공유 볼륨)와 출력 버퍼를 묶은 tar. 모든 워크로드 타입이 같은 형식으로 얼고 되살아난다.
- **도메인**: 세션 수명주기 (형식과 생성은 워크로드 실행)
- **코드 이름**: `writeStateArchive` (`data-plane/cmd/agent/state_archive.go`), S3 키 `sessions/<id>/checkpoint.tar` (`session.ArchiveKey`), 타입별 게이트 `*_ARCHIVE_ENABLED`
- **혼동 주의**: 셸 아카이브는 홈 디렉터리와 스크롤백만 남긴다. 되살린 셸은 같은 홈에서 새로 시작한 셸이라 프로세스·환경 변수·cwd는 없다(AC-D4).

## 운영자 (Operator)

- **정의**: bearer 토큰 없이 들어오는 호출자 — Authelia 앞단 뒤의 SPA. 모든 세션을 보고, 테넌트 대신 세션을 만들고, 레포 접근을 관리한다.
- **도메인**: 진입점·테넌시
- **코드 이름**: `control-plane/internal/tenancy/resolver.go`(토큰 없음 = 운영자), `api/repo_access.go` `ra.admin`

## 워크로드 타입 (WorkloadType)

- **정의**: 세션 파드 안에서 무엇이 도는지. `shell`(기본, PTY 셸), `claude-code`, `minimax-code`, `codex-manager`(사람과 대화하는 codex 매니저), `codex-task`(매니저가 맡긴 일을 하는 codex 작업자).
- **도메인**: 워크로드 실행 (값은 세션 수명주기가 저장)
- **코드 이름**: `session.WorkloadType` (`session.go`, `codex.go`, `minimax_code.go`), 카탈로그 `workload_catalog.go`, data plane `DATA_PLANE_WORKLOAD`
- **혼동 주의**: 옛 이름 `codex-chat`은 읽을 때 `codex-manager`로 바뀐다(`legacyWorkloadTypeCodexChat`, `NormalizeWorkloadType`). `DATA_PLANE_WORKLOAD`에는 세션 타입이 아닌 역할 값(`mcp`, `credential-proxy`)도 들어간다.

## 워크로드 파드 (Workload pod)

- **정의**: 세션 워크로드를 실제로 실행하는 data plane 파드. 세션마다 정확히 하나다(AC-A2).
- **도메인**: 세션 수명주기
- **코드 이름**: 파드 역할 라벨 `k8s.PodRoleWorkload`, `session.Session.Pod`, `adapter/k8s/workload_pod.go`

## 유휴 회수 (Idle reaper)

- **정의**: 마지막 읽기·쓰기 뒤 60분이 지난 세션을 아카이브로 얼리고 파드를 회수하는 주기 작업.
- **도메인**: 세션 수명주기
- **코드 이름**: `service.IdleReaper` (`control-plane/internal/service/reaper.go`), `SnapshotIfIdle`, `IDLE_SCAN_INTERVAL`
- **혼동 주의**: 상태 `idle`과 "60분 유휴"는 다르다. 사람의 승인을 기다리는 게이트 세션과 예약이 남은 codex 세션은 회수기가 건너뛴다(`holdingForApproval`, `holdingForSchedules`).

## 인증 슬롯 (Auth slot)

- **정의**: control plane이 세션 하나에만 빌려주는 풀 PVC의 칸. 에이전트 CLI의 로그인 파일 하나를 담아, 파드가 바뀌어도 로그인을 잇는다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k8s.AuthPool` (`control-plane/internal/adapter/k8s/auth_pool.go`), `AGENT_AUTH_SLOT_DIR`, `authSlot` (`data-plane/cmd/agent/auth_slot.go`)

## 자동 아카이브 (Auto archive)

- **정의**: 파드가 종료될 때 에이전트가 스스로 아카이브를 만들어, control plane이 그 파드에만 서명해 준 URL로 S3에 바로 올리는 일. control plane이 내려가 있어도 동작한다.
- **도메인**: 세션 수명주기 (업로드는 워크로드 실행)
- **코드 이름**: `service.AutoArchives` (`control-plane/internal/service/auto_archive.go`), `data-plane/cmd/agent/auto_archive.go`, `AUTO_ARCHIVE_ENABLED` (AC-B5)

## 접근 요청 (Access request)

- **정의**: 세션이 허용 목록에 없는 비공개 레포에 접근하게 해 달라고 남긴 요청. 운영자가 승인하거나 거절한다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `request_repo_access`, 테이블 `access_requests` (`control-plane/internal/repoaccess/store.go`)

## 접수 번호 (Turn ticket)

- **정의**: 에이전트 워크로드가 프롬프트 하나를 큐에 받을 때 그 자리에서 돌려주는 번호. 형식은 `<실행>-<순번>`이고, 쓴 쪽은 턴을 기다리지 않고 나중에 이 번호로 그 [턴](#턴-turn)이 어떻게 됐는지(`queued`·`running`·`done`과 그 턴의 답만)를 묻는다. 다른 턴의 답으로는 절대 답하지 않고, 답할 수 없으면 이름 붙은 거절을 준다 — 발급한 적 없는 번호 `absent`, 앞 실행(재시작 전)의 번호 `unknown_run`, 오래돼 버린 번호 `expired`.
- **도메인**: 워크로드 실행
- **생긴 목적**: 매니저의 부모 레인이 모니터 레인에 요청을 넘기고 기다리지 않게 하려고 생겼다(`manager-work-system.md` AC-N11). 지금은 모든 에이전트 쓰기에 발급되는 범용 장치라 워크로드 실행에 둔다. 공개 API의 쓰기 응답, 레인·번호를 지목한 읽기(AC-N16), 번호로 겨누는 steer(`codex-workload.md` AC-J9), 스케줄 회차 소유(`session-scheduler.md`)가 함께 쓴다.
- **코드 이름**: `data-plane/cmd/agent/turn_ticket.go` `turnTicketBook`·`formatTurnTicket`·`turnTicketAnswer`, 발급 `claude.go` `enqueueWithReceipt`, `GET /turn`·`GET /turns`, 실행 id `agentEpoch`(같은 파일), control plane `session.TurnAcceptance`·`session.TicketTurn`, JSON 필드 `ticket`
- **혼동 주의**: 번호는 메모리에만 있고 발급한 실행 안에서만 뜻이 있다 — 에이전트가 재시작하면 큐의 요청은 사라지고 앞 번호는 `unknown_run`이다(매니저 파드는 레인마다 따로 번호를 매긴다). 다시 보낼지는 쓴 쪽이 정한다. 문서·주석·식별자에 "영수증"(receipt)이라고 적힌 곳이 많다(`enqueueWithReceipt`, `queuedTurnReceipt`). PRD 이름은 접수 번호다. [작업자 영수증](manager-work-system/glossary.md#작업자-영수증-worker-receipt)은 작업자의 접수 번호를 배정으로 색인한 매니저 쪽 기록이고, [매니저 작업 DB 쓰기 멱등성](manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)(옛 "멱등 영수증")은 DB 쓰기의 `request_id` 규칙이라 둘 다 이것과 다르다.

## 출력 버퍼 (Scrollback)

- **정의**: 워크로드가 내놓은 바이트를 덧붙이기만 하는 버퍼. 읽기·스트림은 서버가 준 바이트 커서로 이어 읽는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `output_stream.go`, `scrollback_mirror.go`, `session.ReadResult`, SSE 이벤트 `output`·`reset`
- **혼동 주의**: 커서는 바이트 오프셋이지 JavaScript 문자열 길이가 아니다. 앞서 나간 커서는 `reset` 이벤트로 되돌린다(README §Architecture).

## 턴 (Turn)

- **정의**: 에이전트 워크로드가 프롬프트 하나를 처리한 한 번의 실행. 출력 버퍼에 `input seq=N`과 `end seq=N <상태>` 표식이 그 경계를 남긴다. 쓰기는 기다리지 않고 [접수 번호](#접수-번호-turn-ticket)를 돌려주고, 나중에 그 번호로 결과를 묻는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `claude.go` `claudeWorkload`의 직렬 워커와 턴 표식(`claudeTurnMarkerLead`), `end` 상태 `ok`·`error`·`timeout`·`canceled`
- **혼동 주의**: [작업 기록의 턴](manager-work-system/glossary.md#작업-기록의-턴-work-turn)(`sp_work_turns`)은 작업을 나른 턴을 기록한 것이다. 같은 단어지만 하나는 실행, 하나는 기록이다.

## 테넌트 (Tenant)

- **정의**: ServiceAccount 토큰으로 자신을 증명하는 호출자 묶음. 자기 세션만 보고, 허용된 워크로드 타입만 만든다.
- **도메인**: 진입점·테넌시
- **코드 이름**: `control-plane/internal/tenancy/tenancy.go`, `resolver.go`, `session.Session.Tenant`, 설정 `SESSION_PLATFORM_TENANTS`, 토큰 audience `TENANT_TOKEN_AUDIENCE`(기본 `session-platform`)

## 플러그인 시드 (Plugin seed)

- **정의**: 세션이 고른 플러그인만 담아 사이드카가 에이전트에게 넘겨주는 마켓플레이스 사본. 에이전트가 로컬 `dlddu-plugins` 마켓플레이스로 설치한다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `PLUGIN_SEED_PLUGINS`, `/plugin-seed` (`data-plane/cmd/agent/minimax_marketplace.go`), `claude_plugins.go`, `codex_skills.go`

## 허용 목록 (Allowlist)

- **정의**: 세션이 `git_clone`할 수 있는 비공개 GitHub 레포 목록. 운영자가 관리한다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 테이블 `allowlist`, `repoaccess.NormalizeRepo`(소문자 비교)

## 헬퍼 파드 (Helper pod)

- **정의**: 승인 게이트를 쓰는 세션이 워크로드 파드 말고 하나 더 갖는 세션 전용 보조 파드. 세션 MCP·credential proxy 컨테이너를 담는다. 수명이 세션에 묶이고 세션 사이에 공유되지 않는다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 파드 역할 라벨 (`k8s.LabelPodRole`), `client_orchestrator.go`의 헬퍼 파드 스펙, PRD 용어 "보조 파드"(`docs/prd/architecture.md` AC-A2)
- **혼동 주의**: PRD는 "보조 파드", 코드는 "helper pod"라고 부른다. 사이드카는 같은 파드 안의 컨테이너라 보조 파드가 아니다.
