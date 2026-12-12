# 용어집

영문 용어를 먼저, 그다음 가나다순으로 적는다.

## claim 토큰 (Claim token)

- **정의**: 작업 기록의 턴 하나를 지금 누가 맡았는지 증명하는 무작위 토큰. `turn_patch`로 `started_at`을 쓰면 발급되고, 지우면 없어진다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#claim-토큰-claim-token)

## drop

- **정의**: 같은 운영자의 클러스터 안 파일 전달 서비스(`dlddu/drop`). 세션 MCP가 공유 볼륨의 파일을 내보내고 받아 오는 상대다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `drop_upload`, `drop_download` (`data-plane/cmd/agent/session_mcp_drop.go`), 설정 `DROP_URL`

## K3s MCP

- **정의**: 홈랩 클러스터를 다루는 MCP 서버. GitHub App 토큰 발급(`github_app_installation_token`) 같은 도구를 준다. 세션은 토큰을 직접 갖지 않고 사이드카를 거쳐 쓴다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k3s-mcp-proxy` 컨테이너 (`data-plane/cmd/agent/k3s_mcp_proxy.go`), `K3S_MCP_URL`, `K3S_MCP_TOKEN`
- **혼동 주의**: codex 매니저 파드에서는 같은 `k3s-mcp-proxy` 사이드카가 [매니저 작업 DB](data.md#매니저-작업-db-sqlite)와 [스케줄](#스케줄-schedule)도 함께 서빙한다. 컨테이너 이름만 보고 K3s MCP 일만 한다고 보면 안 된다.

## GitHub 토큰 설치 (GitHub credentials)

- **정의**: 사이드카의 K3s MCP로 단명 GitHub 토큰을 발급받아, 대화를 거치지 않고 파드 HOME의 git·gh 설정 파일에 바로 쓰는 일. 세션 안의 모델이 부르거나(AC-E9·M5), 다른 세션이 API로 지목해 부른다(AC-E10).
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `github` stdio MCP (`/agent github-credentials-mcp`, `data-plane/cmd/agent/github_credentials_mcp.go`), `POST /github-credentials` (`github_credentials_route.go`), `session.GitHubCredentials`, API `POST /api/v1/sessions/{id}/github-credentials`
- **혼동 주의**: 레포 접근의 `git_clone`도 레포 한정 GitHub 토큰을 받지만, 그것은 승인 게이트 타입(minimax-code)의 헬퍼 파드가 클론에만 쓰는 토큰이다. 이 기능은 claude-code·codex-task 파드 안의 git·gh가 쓴다.

## 검토 (Review)

- **정의**: 사람이 판단해야 할 것이 생겨 작업이 멈춘 상태(`review`)와, 그 상태를 여닫는 세 호출. 질문·대상·범위·승인 경로·근거와 보낼 수 있는 선택지를 함께 기록한다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#검토-review)

## 검토 답변 (Review answer)

- **정의**: 작업이 검토에서 멈춰 있을 때 사람이 그 검토에 답하는 일과, 그 답이 작업의 다음 턴으로 저장되고 작업이 `planned`로 돌아가고 모니터가 깨는 경로 전체. 2026-12-12 전 이름은 "사람 요청".
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#검토-답변-review-answer)

## 결과 관측 (Observed turn)

- **정의**: 작업자 세션이나 부모 레인이 낸 결과를 사이드카가 에이전트의 `/turn`에서 직접 가져와 턴 옆에 남긴 기록. 모델이 넘긴 인자가 아니라 관측한 접수 번호·seq·final·끝 시각이다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#결과-관측-observed-turn)

## 공유 볼륨 (Shared volume)

- **정의**: 승인 게이트를 쓰는 세션에서 워크로드 파드와 헬퍼 파드가 함께 마운트하는 ReadWriteMany 볼륨. 두 파드가 파일을 주고받는 자리다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `SESSION_SHARED_DIR`, 마운트 `/shared` (`control-plane/internal/adapter/k8s/shared_volume.go`)

## 기술적 대기 (Technical wait)

- **정의**: 이미 허락된 기계적 대기(CI 실행, 정책상 허용된 재시도). 아무에게도 묻는 것이 아니므로 작업은 `running`에 머문다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#기술적-대기-technical-wait)

## 깨우기 (Request wake)

- **정의**: 사람의 판단을 기다리던 작업에 요청이 저장되면, 같은 파드의 모니터 레인 큐에 "이 작업·이 턴을 보라"는 플랫폼 문장을 한 번 넣는 일. 사람의 말 자체는 넘기지 않는다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#깨우기-request-wake)

## 도구 승인 (Tool approval)

- **정의**: claude-code 턴이 사람에게 물어야 하는 도구 호출을 세션 소유자가 하나씩 허용·거부하는 일.
- **도메인**: 워크로드 실행
- **코드 이름**: `session.PendingToolApproval`, `ToolApprovalPage` (`control-plane/internal/session/tool_approvals.go`), `data-plane/cmd/agent/claude_approvals.go`, API `/api/v1/sessions/{id}/tool-approvals`
- **혼동 주의**: "승인"이 네 가지로 쓰인다 — ① 이것(세션 소유자가 SPA에서 결정), ② [승인 게이트](#승인-게이트-approval-gate)(minimax-code의 외부 도구를 PocketAide에서 사람이 승인), ③ 레포 [접근 요청](#접근-요청-access-request)의 승인(운영자), ④ CI의 `review/manual-approval`(`docs/review-policy.md`). 코드에서도 `approval`이라는 같은 단어를 쓴다.

## 레인 (Lane)

- **정의**: 한 매니저 파드 안의 대화 하나. 매니저 세션은 사람과 대화하는 부모(parent) 레인과 맡긴 일을 돌보는 모니터(monitor) 레인을 따로 돌린다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#레인-lane)

## 매니저 작업 DB (Manager work DB)

- **정의**: codex-manager 슬롯 PVC의 `db/` 아래 있는 SQLite 파일 `manager-work.db`. [작업 기록](#작업-기록-work-records)과 그 옆의 부기를 담는다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#매니저-작업-db-manager-work-db)

## 매니저 작업 체계 (Manager work system)

- **정의**: codex-manager 세션에서 사람이 맡긴 일을 [매니저 작업 DB](#매니저-작업-db-manager-work-db)에 작업(task)·턴(turn)으로 기록하고, 부모·모니터 두 [레인](#레인-lane)이 그 기록을 나눠 쓰며 진행시키는 체계 전체. 레인 인계, [모니터 회차](#모니터-회차-monitor-round), 잔류 파드 회수, [스케줄](#스케줄-schedule)까지 포함한다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#매니저-작업-체계-manager-work-system)

## 매니페스트 (Manifest)

- **정의**: 세션이 지워진 뒤에도 남는 세션 레코드. 최신 스냅샷 아카이브를 가리키며, 지운 세션을 되살릴(`recover`) 때 쓴다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.Manifest` (`control-plane/internal/session/manifest.go`), S3 키 `manifests/<id>.json`

## 메모리 배수 (Memory multiplier)

- **정의**: 세션 워크로드 파드의 메모리 등급. 생성 때 고른다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.MemoryMultipliers = {1, 2, 4, 8}` (`control-plane/internal/session/memory.go`), 높은 등급의 노드 배치 `SESSION_HIGH_MEMORY_NODE_SELECTOR` (`adapter/k8s/memory_tier.go`)

## 멱등 영수증 (Receipt)

- **정의**: 작업 기록 쓰기 도구의 `request_id`별 첫 응답. 같은 id·같은 인자로 다시 부르면 이 응답을 그대로 돌려주고, 인자가 다르면 `conflict`다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#멱등-영수증-receipt)

## 모니터 루프 (Monitor row)

- **정의**: 부모가 자기 감시 루프가 돌았는지, 마지막에 무엇을 봤는지 적어 두는 행. 사람의 작업이 아니다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#모니터-루프-monitor-row)

## 모니터 회차 (Monitor round)

- **정의**: 모니터 레인이 한 번 깨어나 스냅샷 시점의 모든 작업과 미결 요청을 훑고 처리하는 단위. 준비·다음·의도·정산·조회 도구로 진행한다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#모니터-회차-monitor-round)

## 발송 기록 (Dispatch)

- **정의**: 부모(또는 모니터)가 턴을 위해 바깥에 할 행동을 **하기 전에** 적는 기록. `operation_key`(자기 멱등 키), `operation_target`(대상), `dispatch_state`(`intended` → `dispatched`)로 이뤄진다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#발송-기록-dispatch)

## 부모 기장 (Task book)

- **정의**: 작업 하나 옆에 부모가 두는 부기. 승인 범위, 작업 세션과의 관계와 커서, 보존·취소 진술, 기술적 대기, 열린 검토와 그 이력, 완료 확인을 담는다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#부모-기장-task-book)

## 사이드카 (Sidecar)

- **정의**: 워크로드 파드 안에서 워크로드 컨테이너 옆에 도는 루프백 컨테이너. 자격 증명과 외부 연결을 도구 실행 컨테이너 밖에 두기 위해 있다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `credential-proxy`(`DATA_PLANE_WORKLOAD=credential-proxy`), `k3s-mcp-proxy` 컨테이너
- **혼동 주의**: 승인 게이트를 쓰는 타입에서는 같은 프록시가 사이드카가 아니라 [헬퍼 파드](#헬퍼-파드-helper-pod)의 컨테이너로 옮겨 간다(`DATA_PLANE_PROXY_PLACEMENT`).

## 선택지 (Choice)

- **정의**: 검토를 열 때 질문 옆에 세션이 내놓는, 사람이 대신 보낼 수 있는 문장. 6개까지 둘 수 있고, 고르면 요청 칸이 채워질 뿐 권한을 주지 않는다. 질문과 선택지는 `task_review_open`만 적는다(2026-12-11).
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#선택지-choice)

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

## 스케줄 (Schedule)

- **정의**: codex 세션의 모델이 등록한 "나중에·반복해서" 도는 프롬프트. 실행은 등록한 레인의 큐에 프롬프트로 들어간다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#스케줄-schedule)

## 스키마 게이트 (Schema gate)

- **정의**: 매니저 작업 DB에 닿는 모든 호출이 먼저 지나는 판정. 이 이미지가 이 DB 모양을 서빙할 수 있는지 보고, 필요하면 한 번 올린다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#스키마-게이트-schema-gate)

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

## 완료 확인 (Completion check)

- **정의**: 검증자가 수거한 결과 하나를 원래 완료 기준에 비춰 본 판정. 기장 쓰기(`task_book_put`)에 `record.completion_check`로 남긴다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#완료-확인-completion-check)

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

## 원장 (Ledger)

- **정의**: 작업 기록 이전에 채팅 슬롯의 일을 담던 모양. 작업 문서 하나에 부모의 부기까지 넣었다(`sp_ledger_tasks` 등, 도구 `ledger_*`). 지금 이미지에는 없다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#원장-ledger)

## 유휴 회수 (Idle reaper)

- **정의**: 마지막 읽기·쓰기 뒤 60분이 지난 세션을 아카이브로 얼리고 파드를 회수하는 주기 작업.
- **도메인**: 세션 수명주기
- **코드 이름**: `service.IdleReaper` (`control-plane/internal/service/reaper.go`), `SnapshotIfIdle`, `IDLE_SCAN_INTERVAL`
- **혼동 주의**: 상태 `idle`과 "60분 유휴"는 다르다. 사람의 승인을 기다리는 게이트 세션과 예약이 남은 codex 세션은 회수기가 건너뛴다(`holdingForApproval`, `holdingForSchedules`).

## 인계 (Handover)

- **정의**: 부모 레인이 사람의 요청을 그대로 모니터 레인 큐에 넣고, 기다리지 않고 영수증을 받는 일. 나중에 그 영수증으로 결과를 묻는다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#인계-handover)

## 인증 슬롯 (Auth slot)

- **정의**: control plane이 세션 하나에만 빌려주는 풀 PVC의 칸. 에이전트 CLI의 로그인 파일 하나를 담아, 파드가 바뀌어도 로그인을 잇는다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k8s.AuthPool` (`control-plane/internal/adapter/k8s/auth_pool.go`), `AGENT_AUTH_SLOT_DIR`, `authSlot` (`data-plane/cmd/agent/auth_slot.go`)

## 자동 아카이브 (Auto archive)

- **정의**: 파드가 종료될 때 에이전트가 스스로 아카이브를 만들어, control plane이 그 파드에만 서명해 준 URL로 S3에 바로 올리는 일. control plane이 내려가 있어도 동작한다.
- **도메인**: 세션 수명주기 (업로드는 워크로드 실행)
- **코드 이름**: `service.AutoArchives` (`control-plane/internal/service/auto_archive.go`), `data-plane/cmd/agent/auto_archive.go`, `AUTO_ARCHIVE_ENABLED` (AC-B5)

## 작업 기록 (Work records)

- **정의**: 매니저 세션의 채팅 슬롯이 맡은 일. 작업(task) 행과 그 작업을 나른 턴(turn) 행 두 개체만 밖으로 보인다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#작업-기록-work-records)

## 작업 상태 (Work status)

- **정의**: 작업이 어디에 있는가. `planned`(받았고 아직 아무도 안 잡음) · `running` · `review`(사람의 판단 대기) · `completed`(완료 기준 충족) · `cancelled`(그만둠). 읽을 때만 `unknown`이 나올 수 있다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#작업-상태-work-status)

## 전이 이벤트 (Work event, 퇴역)

- **정의**: 2026-12-12에 걷어낸 개념. 작업 상태를 `create`·`claim`·`receive_request` 같은 사건의 결과로만 바꾸던 AC-N15의 장치다. 지금 상태는 쓰는 쪽이 version CAS 아래 쓴 값이다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 없다. 옛 이름과 걷어내는 마이그레이션은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#전이-이벤트-work-event-퇴역)에 있다.

## 접근 요청 (Access request)

- **정의**: 세션이 허용 목록에 없는 비공개 레포에 접근하게 해 달라고 남긴 요청. 운영자가 승인하거나 거절한다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `request_repo_access`, 테이블 `access_requests` (`control-plane/internal/repoaccess/store.go`)

## 직접 진행 (Direct hold)

- **정의**: 사람이 "끝까지 봐 줘"라고 지목한 작업 하나의 쓰기 권한을 모니터 레인에서 부모 레인으로 옮기는 일. 한 번에 하나만 잡을 수 있다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#직접-진행-direct-hold)

## 출력 버퍼 (Scrollback)

- **정의**: 워크로드가 내놓은 바이트를 덧붙이기만 하는 버퍼. 읽기·스트림은 서버가 준 바이트 커서로 이어 읽는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `output_stream.go`, `scrollback_mirror.go`, `session.ReadResult`, SSE 이벤트 `output`·`reset`
- **혼동 주의**: 커서는 바이트 오프셋이지 JavaScript 문자열 길이가 아니다. 앞서 나간 커서는 `reset` 이벤트로 되돌린다(README §Architecture).

## 턴 (Turn)

- **정의**: 에이전트 워크로드가 프롬프트 하나를 처리한 한 번의 실행. 쓰기는 영수증을 돌려주고, 나중에 그 영수증으로 결과를 묻는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `turn_ticket.go`, `GET /turn`, `GET /turns`, `session.TurnAcceptance`
- **혼동 주의**: 작업 기록의 turn 행(`sp_work_turns`)은 작업을 나른 턴을 기록한 것이다. 같은 단어지만 하나는 실행, 하나는 기록이다. 턴 영수증(ticket)은 그것을 발급한 레인 실행 안에서만 뜻이 있다 — 앞 실행의 번호는 `unknown_run`이다. DB의 [멱등 영수증](#멱등-영수증-receipt)과 다르다.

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

## 회차 실행 허가 (Round permit)

- **정의**: 모니터 회차가 바깥 행동(작업자 배정 등)을 예약할 때 그 순간의 모니터 행 version·generation·run과 작업·기장 version을 적어 둔 행. 실제 발송(`turn_dispatch`의 `intended`) 직전에 이 값들이 모두 그대로인지 다시 확인한다.
- **도메인**: 매니저 작업 체계 — 전체 항목은 [매니저 작업 체계 용어집](manager-work-system/glossary.md#회차-실행-허가-round-permit)
