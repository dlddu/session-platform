# 외부 의존성

## 외부 시스템

### Kubernetes API

- **종류**: 인프라 (k3s 클러스터)
- **사용 도메인**: 세션 수명주기(파드·ConfigMap·Lease·PVC·NetworkPolicy), 진입점·테넌시(TokenReview, `monitor_reclaim.go`의 파드·ConfigMap·Lease 직접 조회), 자격 증명·플러그인 사이드카(인증 슬롯 PVC·Lease)
- **연결 코드**: `control-plane/internal/adapter/k8s/client_orchestrator.go`, `adapter/configmap/store.go`, `adapter/k8s/auth_pool.go`, `internal/tenancy/resolver.go`, `internal/helperauth/helperauth.go` — 모두 `k8s.io/client-go`
- **설정**: 클러스터 안 ServiceAccount (`deploy/base/rbac.yaml`), data plane 파드는 `data-plane` ServiceAccount의 클러스터 전체 `view` 바인딩(Secret 제외, `deploy/base/data-plane-rbac.yaml`)
- **실패 시 동작**: 동시 전이 충돌은 `session.ErrConflict`. Lease는 긴 작업 중 5초마다 갱신하고, 갱신에 실패한 소유자는 owner fence에 막힌다(README)
- **버전·계약**: `k8s.io/client-go v0.30.3`. 실제 apiserver 충돌 동작은 `adapter/configmap/envtest/`가 검증한다

### S3 호환 오브젝트 스토리지 (+ STS)

- **종류**: 오브젝트 스토리지
- **사용 도메인**: 세션 수명주기(아카이브·매니페스트), 워크로드 실행(자동 아카이브를 서명된 URL로 직접 업로드)
- **연결 코드**: `control-plane/internal/adapter/checkpointstore/store.go`, `manifest.go`, `auto_archive.go` · `data-plane/cmd/agent/auto_archive.go`
- **설정**: `CHECKPOINT_S3_BUCKET`, `CHECKPOINT_S3_PREFIX`, `CHECKPOINT_S3_REGION`, `CHECKPOINT_S3_ENDPOINT`, `CHECKPOINT_S3_ROLE_ARN`, `CHECKPOINT_S3_SESSION_NAME`, `AWS_REGION`, `AUTO_ARCHIVE_ENABLED`
- **실패 시 동작**: 업로드 실패 같은 준비 단계 실패는 그 세대만 abort하고 파드를 산 채로 둔다. 커밋 단계 회복은 수락을 닫은 채 Stop·마무리를 다시 시도한다(README). 권한 없는 호출자에게 S3는 없는 키에도 403을 줄 수 있어 따로 처리한다(`manifest.go` `isMissingObject`)
- **버전·계약**: `aws-sdk-go-v2` (`service/s3`, `service/sts`). STS 역할 세션은 CloudTrail에 이름이 남는다

### 모델 API (Claude 호환 업스트림·MiniMax)

- **종류**: 외부 SaaS
- **사용 도메인**: 자격 증명·플러그인 사이드카 (credential proxy가 대신 부른다), 워크로드 실행 (CLI가 프록시를 부른다)
- **연결 코드**: `data-plane/cmd/agent/credential_proxy.go`, `credential_proxy_stream.go`
- **설정**: ConfigMap `base-url`(+ 선택 `ca-cert` → `ANTHROPIC_CA_CERT`), Secret `auth-token` / `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_AUTH_MODE`, MiniMax는 `minimax-code-config`·`minimax-code-credentials`(Token Plan 키 가능)
- **실패 시 동작**: 원시 SSE 64 MiB 상한, 그 밖의 재시도는 확인 필요
- **버전·계약**: 업스트림은 설정된 HTTPS 주소 하나. 어떤 제공자를 쓰는지는 배포 설정에 달렸다 — 모델 이름 규칙이 OpenRouter의 `~` 별칭을 받는다(`session.go` `modelNamePattern`) (추정: OpenRouter를 쓰는 배포가 있다)

### ChatGPT (Codex 로그인)

- **종류**: 외부 SaaS
- **사용 도메인**: 워크로드 실행 (codex-manager·codex-task)
- **연결 코드**: `data-plane/codex-runner/` (`@openai/codex` app server)
- **설정**: 제공자 Secret 없음 — 첫 프롬프트에서 기기 코드 URL을 출력하고 `~/.codex/auth.json`이 세션 상태(또는 인증 슬롯)에 남는다(README, AC-J3)
- **실패 시 동작**: 확인 필요
- **버전·계약**: `@openai/codex 0.166.0`

### K3s MCP (홈랩)

- **종류**: 같은 운영자의 다른 서비스
- **사용 도메인**: 자격 증명·플러그인 사이드카 (토큰 보유·중계, 세션 안 GitHub 토큰 설치), 승인 게이트·세션 MCP (레포 한정 GitHub 토큰)
- **연결 코드**: `data-plane/cmd/agent/k3s_mcp_proxy.go`, `minimax_marketplace.go` `githubTokenThroughProxy`, `github_credentials_mcp.go`
- **설정**: `K3S_MCP_URL`, `K3S_MCP_TOKEN`(Secret 키 `k3s-mcp-token`, 선택), `K3S_MCP_TOOL_POLICY`
- **실패 시 동작**: 토큰이 없으면 K3s MCP 도구도 플러그인도 없이 세션이 돈다(README)

### GitHub

- **종류**: 외부 SaaS
- **사용 도메인**: 자격 증명·플러그인 사이드카 (비공개 `dlddu/plugin-marketplace` 클론), 승인 게이트·세션 MCP (`git_clone`·`git_push`), 워크로드 실행 (설치된 단명 토큰으로 git·gh), 매니저 작업 체계 (PR·커밋 상태를 REST API로 읽기만 한다)
- **연결 코드**: `data-plane/cmd/agent/minimax_marketplace.go`, `claude_plugins.go`, `codex_skills.go`, `session_mcp_git.go`, `session_mcp_git_push.go`, `session_work_github.go`
- **설정**: `PLUGIN_SEED_MARKETPLACE_URL`. 토큰은 K3s MCP가 레포 하나 범위로 발급한다
- **실패 시 동작**: `git_clone`은 허용 목록에 없는 레포를 거절한다(AC-H5)

### PocketAide 승인 게이트웨이

- **종류**: 같은 운영자의 다른 서비스 (`dlddu/pocket-aide`)
- **사용 도메인**: 승인 게이트·세션 MCP, 자격 증명·플러그인 사이드카 (매니저의 채팅 상태·진단 읽기)
- **연결 코드**: `data-plane/cmd/agent/approval_gateway.go` (`POST /api/external/approvals`, `GET /api/external/approvals/{id}`), `platform_tools_mcp.go` (`GET /api/external/chat-presence`, `GET /api/external/chat-diagnostics` — 매니저 사이드카가 `data-plane` 서비스 어카운트로 부른다)
- **설정**: `APPROVAL_GATEWAY_URL`(운영 값은 클러스터 안 서비스 주소, `deploy/base/deployment.yaml`), `APPROVAL_GATEWAY_TOKEN_FILE`(projected ServiceAccount 토큰을 PocketAide가 TokenReview로 확인)
- **실패 시 동작**: 확인 필요

### 임의 웹 (web_fetch_get)

- **종류**: 인터넷의 임의 주소
- **사용 도메인**: 승인 게이트·세션 MCP
- **연결 코드**: `data-plane/cmd/agent/session_mcp_tools.go` (`web_fetch_get`)
- **실패 시 동작**: 호출마다 승인 게이트웨이를 먼저 지난다. egress는 헬퍼 파드의 네트워크 정책으로 좁힌다(`control-plane/internal/adapter/k8s/network_policy.go`, AC-F2)

### drop 파일 전달 서비스

- **종류**: 같은 운영자의 다른 서비스 (`dlddu/drop`)
- **사용 도메인**: 승인 게이트·세션 MCP
- **연결 코드**: `data-plane/cmd/agent/session_mcp_drop.go` (`/api/v1/sa/token`, `/api/v1/uploads`, `/get/`)
- **설정**: `DROP_URL`, `DROP_TOKEN_FILE`. `DROP_URL`이 없으면 drop 도구가 열리지 않는다

### OpenTelemetry 수집기

- **종류**: 관측 인프라
- **사용 도메인**: 워크로드 실행 · control plane 요청 경로 계측
- **연결 코드**: `data-plane/cmd/agent/claude_otel.go`, codex 쪽 `CODEX_OTEL_*` · control plane 은 `control-plane/internal/observability/trace.go`·`trace_export.go`(`cmd/control-plane/main.go` 가 배선)
- **설정**: `CLAUDE_CODE_OTEL_ENDPOINT`, `CLAUDE_CODE_OTEL_USERNAME`, `CLAUDE_CODE_OTEL_TOKEN`, `CODEX_OTEL_ENDPOINT`, `CODEX_OTEL_USERNAME`, `CODEX_OTEL_TOKEN`. 토큰 값은 출력 리댁션 목록에 들어간다(`claudeOTelRedactionLiterals`). control plane 은 `OTEL_EXPORTER_OTLP_ENDPOINT`(base 주소 — `/v1/traces` 는 코드가 붙인다)·`OTEL_SERVICE_NAME`(스팬이 보고되는 service 이름 · 기본 `control-plane`)을 읽는다. 이 레포의 배포 매니페스트(`deploy/base/deployment.yaml`)는 이 둘을 두지 않는다 — 계측은 주소를 정한 배포에서만 켜진다
- **실패 시 동작**: data plane 쪽은 확인 필요. control plane 은 완성된 스팬을 OTLP/HTTP JSON 으로 `/v1/traces` 에 배치 내보내고, 큐(2048개)가 차면 스팬을 버린다(버린 개수를 센다). 수집기가 답하지 않으면 그 배치만 버리고 재시도하지 않는다 — 요청을 막지 않는다. 수집기에 자격 증명을 싣지 않는다

### Authelia (SPA 앞단)

- **종류**: 인증 프록시 (레포 밖)
- **사용 도메인**: 진입점·테넌시 — bearer 토큰이 없는 요청을 운영자로 본다는 전제가 이 앞단에 기댄다(README §Tenancy)
- **연결 코드**: 없음 (배포 경계)

## 핵심 라이브러리

| 라이브러리 | 역할 | 영향 범위 |
|---|---|---|
| `k8s.io/client-go` 0.30.3 | Kubernetes 클라이언트 | control plane 상태 저장·오케스트레이션 전체. controller-runtime은 `envtest` 모듈에만 둔다 |
| `aws-sdk-go-v2` (s3, sts) | 아카이브 저장 | `adapter/checkpointstore/` |
| `modernc.org/sqlite` 1.46 | cgo 없는 SQLite | control plane 레포 접근 DB, data plane 매니저 작업 DB |
| `creack/pty` 1.1, `gorilla/websocket` 1.5 | PTY와 준비 확인용 attach | 워크로드 실행(`main.go`의 셸, 에이전트의 `/attach`) |
| `@anthropic-ai/claude-agent-sdk` 0.3.354 | Claude Code 턴 실행 | `data-plane/claude-runner/` — 턴·도구 승인(`canUseTool`)·질문의 모양이 이 SDK를 따른다. Claude 모니터 레인은 `data-plane/claude-monitor-runner/` 에 따로 고정한 0.3.354(CLI 2.1.354)로 돈다. 두 러너 모두 Opus 5.6을 지원한다. 이 레인은 도구 호출과 결과를 SDK 메시지에서 읽으므로(`manager_monitor_claude_stream.go`) 판을 올릴 때 그 모양을 다시 확인한다 |
| `@openai/codex` 0.166.0 | Codex app server | `data-plane/codex-runner/` — 스킬을 stdio MCP로 받는 구조가 여기서 나온다 |
| React 18 · react-router 6 · Vite 5 | SPA | `web/`. 빌드 결과를 control plane 바이너리에 넣는다(`internal/static/`) |
