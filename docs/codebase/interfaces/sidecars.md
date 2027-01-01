# 자격 증명·플러그인 사이드카 도메인 인터페이스

사이드카는 워크로드 파드 안의 루프백 컨테이너이거나, 승인 게이트를 쓰는 타입(`minimax-code`)에서는 헬퍼 파드의 컨테이너다(`DATA_PLANE_PROXY_PLACEMENT`, `credentialProxyPlacementFromEnv`).
같은 바이너리가 `DATA_PLANE_WORKLOAD=credential-proxy` 등으로 역할을 고른다(`data-plane/cmd/agent/main.go` `main`).

## credential proxy

- **방식**: HTTP 루프백 (`http://127.0.0.1:8091`, `main.go` `claudeProxyBaseURL`) 또는 헬퍼 파드 포트 8091
- **코드 위치**: `data-plane/cmd/agent/credential_proxy.go`, 스트리밍 리댁션 `credential_proxy_stream.go`
- **소비 도메인**: 워크로드 실행 (Claude Code CLI·MiniMax Code CLI가 모델 API를 이 주소로 부른다. 도구 실행 컨테이너에는 자리표시자 토큰 `session-platform-proxy`만 있다 — `claudeProxyPlaceholderToken`)
- **입력**: 모델 API 요청. 프록시가 실제 `auth-token`을 붙여 설정된 HTTPS 업스트림 하나(`base-url`)로만 보낸다.
- **출력**: 업스트림 응답. SSE 조각은 업스트림 완료 전에 흘려보내되 자격 증명 접미사가 될 수 있는 꼬리는 다음 읽기까지 붙잡아 리댁션한다.
- **실패**: 원시 SSE 64 MiB 상한(README). 1xx 정보 응답은 리댁션을 우회하지 않도록 모두 막는다(`credentialProxyResponseWriter`).
- **지켜야 할 조건**: 업스트림은 하나만 허용한다. 토큰은 사이드카 밖으로 나가지 않는다.
- **사용 용어**: [사이드카](../glossary.md#사이드카-sidecar)

## K3s MCP proxy

- **방식**: HTTP 루프백 (`K3S_MCP_PROXY_URL`)
- **코드 위치**: `data-plane/cmd/agent/k3s_mcp_proxy.go`, 도구 차단 `k3s_mcp_tool_deny.go`(`K3S_MCP_TOOL_POLICY`), GitHub App 토큰 발급 `minimax_marketplace.go` `githubTokenThroughProxy`(`github_app_installation_token` 도구)
- **소비 도메인**:
  - 워크로드 실행 — 에이전트가 K3s MCP를 이 사이드카 주소로 등록해 쓴다 (`claude_plugins.go`, `codex.go`가 `K3S_MCP_PROXY_URL`을 읽는다)
  - 매니저 작업 체계 — `github_pull_request_get`·`github_commit_get`이 레포 하나·읽기 전용 토큰을 이 프록시로 받아 GitHub API를 읽는다 (`session_work_github.go`, AC-N25)
  - 승인 게이트·세션 MCP — `git_clone`이 레포 하나로 한정된 토큰을 이 프록시로 받는다 (`main.go`의 세션 MCP 분기, `session_mcp_repo_access.go`)
- **지켜야 할 조건**: `K3S_MCP_TOKEN`은 이 사이드카만 갖는다. 승인 게이트를 거치지 않는다 — K3s MCP가 자기 쓰기를 스스로 막으므로 두 번 묻지 않기 위해서다(`k3s_mcp_proxy.go` 주석). 토큰이 없으면 세션은 K3s MCP 도구도 플러그인도 없이 돈다(README).
- **사용 용어**: [K3s MCP](../glossary.md#k3s-mcp)

## platform tools MCP

- **방식**: HTTP 루프백 (`http://127.0.0.1:8093/platform-tools/mcp`, `PLATFORM_TOOLS_MCP_URL`)
- **코드 위치**: `data-plane/cmd/agent/platform_tools_mcp.go`, 파드 조립 `control-plane/internal/adapter/k8s/platform_tools.go`
- **소비 도메인**: 워크로드 실행 (codex-manager 의 두 레인이 `platform` 서버로 등록한다 — `codex_config.go`, `claude-runner/monitor.mjs`)
- **입력·출력**: 도구 다섯. `session_*` 셋은 control plane 의 `/api/v1/sessions/{id}/tool-approvals`·`…/decide`·`/github-credentials` 를, `pocket_aide_*` 둘은 PocketAide 의 `/api/external/chat-presence`·`/chat-diagnostics` 를 부른다.
- **실패**: 상대가 준 상태를 not found·conflict·invalid argument·신원 거부로 갈라 도구 오류로 답한다. 주소가 없는 쪽의 도구는 목록에 없다.
- **지켜야 할 조건**: 토큰 둘은 이 사이드카만 갖는다. control plane 에 토큰 없이 부르지 않는다 — 토큰 없는 요청은 운영자다. 파드의 ServiceAccount(`data-plane`)가 작업 세션의 테넌트에 속하고 PocketAide 에 호출자로 등록돼 있어야 한다(AC-J10).

## github MCP

- **방식**: MCP over stdio (워크로드 컨테이너 안에서 에이전트 바이너리를 `/agent github-credentials-mcp`로 띄운다)
- **코드 위치**: `data-plane/cmd/agent/github_credentials_mcp.go`, 등록 `data-plane/claude-runner/lib.mjs` `GITHUB_MCP_COMMAND`(claude-code), `codex.go`(codex-task)
- **소비 도메인**: 워크로드 실행 (claude-code·codex-task의 모델이 git·gh로 GitHub에 닿아야 할 때 부른다)
- **입력**: K3s MCP `github_app_installation_token` 도구의 인자를 그대로 — 레포 목록과 권한
- **출력**: 발급된 토큰의 만료·레포 범위·권한과 쓴 파일 목록. 토큰 자체는 돌려주지 않는다.
- **지켜야 할 조건**: 토큰은 루프백 K3s MCP proxy로 받아 HOME의 git·gh 설정 파일에 바로 쓴다. 대화·세션 출력·텔레메트리에 토큰이 남지 않게 하려는 장치다(AC-E9, AC-M5). 사이드카에 K3s MCP 토큰이 없는 파드에서는 등록하지 않는다.
- **사용 용어**: [GitHub 토큰 설치](../glossary.md#github-토큰-설치-github-credentials), [K3s MCP](../glossary.md#k3s-mcp)

## POST /github-credentials

- **방식**: HTTP (파드 IP:8090)
- **코드 위치**: `data-plane/cmd/agent/github_credentials_route.go` (`githubCredentialsPath`), mux 등록은 `claude.go`
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `InstallGitHubCredentials` ← `service/manager.go` `Service.InstallGitHubCredentials` ← 진입점의 `POST /api/v1/sessions/{id}/github-credentials`)
- **입력**: `session.GitHubCredentialsRequest` — `repositories`, `permissions` (최대 64 KiB)
- **출력**: `session.GitHubCredentials` — `expiresAt`, `repositorySelection`, `permissions`, `files`. 토큰은 대상 파드 밖으로 나가지 않는다.
- **실패**: 이 기능이 없는 타입(codex-manager·minimax-code)이나 K3s MCP 토큰 없는 파드는 `session.ErrGitHubCredentialsUnavailable`, K3s MCP가 발급하지 않으면 `ErrGitHubCredentialsFailed`. control plane 쪽 대기 한도는 16분(`githubCredentialsTimeout`).
- **지켜야 할 조건**: 다른 세션(예: codex-manager가 [platform tools MCP](#platform-tools-mcp)로)이 지목해도, 토큰은 대상 파드 자기 사이드카가 발급해 자기 HOME에 쓴다(AC-E10).
- **사용 용어**: [GitHub 토큰 설치](../glossary.md#github-토큰-설치-github-credentials)

## 플러그인 시드

- **방식**: HTTP 루프백 (`/plugin-seed`, `/plugin-seed/refresh` — `minimax_marketplace.go` `miniMaxPluginSeedPath`) 및 파일 시드
- **코드 위치**: `data-plane/cmd/agent/claude_plugins.go`, `codex_skills.go`, `codex_skills_mcp.go`, `codex_plugin_refresh.go`, `minimax_marketplace.go`, `minimax_plugins.go`, `minimax_mcp_registration.go`
- **소비 도메인**: 워크로드 실행 (에이전트가 시드를 로컬 `dlddu-plugins` 마켓플레이스로 설치한다. codex는 셸이 없어 stdio `skills` MCP로 스킬을 받는다 — README)
- **입력**: `PLUGIN_SEED_PLUGINS`(세션이 고른 플러그인 이름 목록), `PLUGIN_SEED_MARKETPLACE_URL`
- **출력**: 비공개 `dlddu/plugin-marketplace`를 레포 한정·읽기 전용 GitHub App 토큰으로 클론해 고른 플러그인만 담은 시드
- **지켜야 할 조건**: 세션의 플러그인 목록은 생성 때 정해져 수명 내내(스냅샷·복원 포함) 바뀌지 않는다(AC-L1). 기본 플러그인은 없다(AC-A5).
- **사용 용어**: [플러그인 시드](../glossary.md#플러그인-시드-plugin-seed)

## GET /auth-slot

- **방식**: HTTP
- **코드 위치**: `data-plane/cmd/agent/auth_slot.go` (`authSlotPath`), mux 등록은 `claude.go`
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `AuthSlotSignedIn` ← `service/manager.go`)
- **출력**: 이 세션에 빌려준 인증 슬롯에 로그인 파일이 있는지
- **지켜야 할 조건**: 인증 슬롯은 control plane이 세션 하나에만 빌려주는 풀 PVC다(`adapter/k8s/auth_pool.go`, AC-N4). 에이전트는 로그인 파일을 HOME과 슬롯 사이에 심볼릭 링크가 아니라 복사로 맞춘다.
- **사용 용어**: [인증 슬롯](../glossary.md#인증-슬롯-auth-slot)

## k8s.AuthPool

- **방식**: 동기 호출 (Go 인터페이스)
- **코드 위치**: 포트·구현 `control-plane/internal/adapter/k8s/auth_pool.go` `AuthPool` (`Acquire`, `Release`)
- **소비 도메인**: 세션 수명주기 (`service/manager.go` `WithAuthPool` — 세션을 만들거나 되살릴 때 슬롯을 빌리고, 지울 때 돌려준다)
- **입력·출력**: `Acquire(sessionID, stale)` → 슬롯 번호, `Release(sessionID, signedIn)`
- **실패**: 풀이 다 차면 `session.ErrAuthPoolExhausted`. 슬롯이 없는 세션의 `Release`는 오류가 아니다.
- **지켜야 할 조건**: 슬롯은 Lease로 세션 하나에만 빌려준다. `Release`에 넘기는 로그인 여부는 [GET /auth-slot](#get-auth-slot)으로 읽는다.
- **사용 용어**: [인증 슬롯](../glossary.md#인증-슬롯-auth-slot)

