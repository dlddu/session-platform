# 테스트 문서: 세션 워크로드 — Codex 작업용 (codex-task)

## 검증 대상 AC
- AC-M1: 워크로드 타입 `codex-task` — claude-code 수준의 도구 표면 (PRD: Codex 작업용 워크로드)
- AC-M2: 로그인은 슬롯의 `auth.json`, 빈 슬롯은 첫 프롬프트에서 device code (PRD: Codex 작업용 워크로드)
- AC-M3: 파일시스템 아카이브, 로그인 제외, 전용 게이트 (PRD: Codex 작업용 워크로드)
- AC-M4: 모델과 추론 수준을 세션마다 정한다 (PRD: Codex 작업용 워크로드)
- AC-M5: GitHub 단명 토큰 설치 도구 — claude-code의 AC-E9와 같은 서버 (PRD: Codex 작업용 워크로드)

> ⚠️ **e2e 범위 주의**: kind SUT는 `codex-task` 파드를 실물로 띄우지만(같은 로컬 빌드 이미지, 풀 크기 2) ChatGPT 로그인은
> 할 수 없다. 로그인 뒤의 턴(시나리오 3)은 `e2e.md`의 예외이고, 러너의 작업 모드 옵션·로그인 흐름은 data plane 단위 테스트가 맡는다.

## 테스트 시나리오

### 시나리오 1: `codex-task` 타입을 골라 세션을 만들면 에이전트 작업 화면이 열린다
- **사전 조건**: `DATA_PLANE_CODEX_TASK_IMAGE`와 풀이 설정된 SUT를 운영자로 연 브라우저
- **실행 단계**: (a) 새 세션 화면을 연다 → (b) `Codex task` 카드를 고르고 추론 수준을 하나 골라 세션을 만든다 → (c) 만든 세션의 작업 화면을 본다
- **기대 결과**: (a) 타입 카드에 `Codex task`가 있고, 고르면 추론 수준 선택지(기본 「CLI default」)가 보인다. (b) 세션이 `active`로 만들어지고 목록 카드의 타입 태그가 `codex-task`다. (c) 프롬프트 입력과 대화 기록이 있는 에이전트 작업 화면이다
- **검증 AC**: AC-M1, AC-M4

### 시나리오 2: 파드 모양 — 사이드카 하나, SA 토큰, 슬롯 PVC
- **사전 조건**: SUT와 그 클러스터의 kube 접근
- **실행 단계**: `codex-task` 세션을 만들고 그 워크로드 파드를 조회한다
- **기대 결과**: 보조 파드가 없다. 컨테이너가 둘(주 컨테이너, `k3s-mcp-proxy`)이고 `automountServiceAccountToken`이 true다. 주 컨테이너에 Secret 참조가 없고 `DATA_PLANE_WORKLOAD=codex-task`, `K3S_MCP_PROXY_URL=http://127.0.0.1:8093`, `AGENT_AUTH_SLOT_DIR`을 받는다. `k3s-mcp-proxy`만 `codex-task-credentials`의 선택 `k3s-mcp-token`을 읽고 `K3S_MCP_TOOL_POLICY=allow-all`을 받는다
- **검증 AC**: AC-M1

### 시나리오 3: 빈 슬롯을 받은 첫 프롬프트가 device code 로그인을 띄우고, 다음 세션은 로그인하지 않는다
- **사전 조건**: 빈 슬롯 하나뿐인 풀, ChatGPT 구독 계정
- **실행 단계**: (a) `codex-task` 세션을 만들어 프롬프트를 보낸다 → (b) 안내된 주소에서 코드를 넣고 승인한다 → (c) 세션을 지우고 새 `codex-task` 세션에 프롬프트를 보낸다
- **기대 결과**: (a) 출력에 확인 주소와 일회용 코드가 플랫폼 안내 줄로 나타난다. (b) 같은 턴이 실행된다. (c) 로그인 안내 없이 실행된다
- **검증 AC**: AC-M2

### 시나리오 4: 추론 수준은 생성 시 정해지고 파드까지 간다
- **사전 조건**: SUT와 그 클러스터의 kube 접근
- **실행 단계**: (a) `GET /config`를 읽는다 → (b) `reasoningEffort=high`로 `codex-task` 세션을 만든다 → (c) `reasoningEffort=max`로, 그리고 `""`로 만든다
- **기대 결과**: (a) `codex-task` 항목의 `reasoningEfforts`가 `minimal`·`low`·`medium`·`high`·`xhigh`다. (b) 조회 응답의 `reasoningEffort`가 `high`이고 주 컨테이너가 `CODEX_REASONING_EFFORT=high`를 받는다. 고르지 않은 세션의 주 컨테이너는 그 변수를 `codex-task-config`의 선택 키 `reasoning-effort`에서 받는다(*2026-11-21*, 통합 테스트 `TestCodexTask_DefaultEffortFromConfigMap`). (c) 둘 다 400이고 파드가 없다
- **검증 AC**: AC-M4

### 시나리오 5: 동결·복원 뒤에도 대화와 출력이 이어지고 로그인 파일은 아카이브에 없다
- **사전 조건**: `CODEX_TASK_ARCHIVE_ENABLED` on, 로그인된 슬롯
- **실행 단계**: (a) 프롬프트를 보낸 세션을 동결한다 → (b) 세션에 접근해 복원한다 → (c) 프롬프트를 보낸다
- **기대 결과**: (a) 파드가 회수되고 슬롯이 반납되며 아카이브에 `home/.codex/auth.json`이 없다. (b) 새로 임대한 슬롯으로 `active`가 되고 출력·커서가 이어진다. (c) 로그인 안내 없이 앞 대화를 이어 답한다
- **검증 AC**: AC-M3

### 시나리오 6: 셸이 있는 codex-task에만 GitHub 토큰 설치 서버가 붙는다
- **사전 조건**: K3s MCP 사이드카가 configured인 `codex-task` 세션 1개(주 컨테이너에 셸이 있다). 같은 클러스터의 `codex-manager` 세션 1개. K3s MCP 를 대신할 가짜(루프백) 서버를 세울 수 있다
- **실행 단계**: (a) `codex-task` 파드의 주 컨테이너가 받는 관리형 설정(`config.toml`)의 `mcp_servers` 표를 읽는다 → (b) 그 세션의 모델이 부를 수 있는 도구 목록을 본다 → (c) 가짜 K3s MCP 로 `github_credentials_install` 도구를 `{"repositories":["repo"],"permissions":{"contents":"write"}}`로 부른다 → (d) 그 세션 HOME 의 `~/.git-credentials`·`~/.gitconfig`·`~/.config/gh/hosts.yml`을 읽는다 → (e) `codex-manager` 세션의 같은 표를 읽는다
- **기대 결과**: (a) `codex-task` 의 `config.toml` 에 `mcp_servers.github` 이 `github-credentials-mcp --k3s-mcp-url <사이드카 주소> --home <HOME>` 으로 등록돼 있고 그 서버의 도구 승인은 `approve` 다. (b) 그 서버의 도구 하나(`github_credentials_install`)가 그 세션의 도구 목록에 든다. (c) 도구 인자가 K3s MCP `github_app_installation_token` 의 인자로 **그대로** 전달된다 — 무엇을 발급할지는 K3s MCP 의 판단이다. (d) `~/.git-credentials` 의 `github.com` 줄·`~/.gitconfig` 의 helper·`~/.config/gh/hosts.yml`의 `github.com` 블록이 claude-code 와 같고, 도구 결과에는 토큰이 없다. (e) `codex-manager` 의 `config.toml` 에 `mcp_servers.github` 이 없다 — 셸이 꺼져 있어 git·gh 를 실행할 수 없기 때문이다(AC-J5)
- **📌 검증 경계 (2026-12-25)**: 이 시나리오의 기대 결과는 `codex-task` 파드의 관리형 설정에 등록된 서버와 그 서버가 쓴 **실 토큰 파일**이다 — kind SUT 에는 GitHub App 설치가 실물로 없어 발급할 대상 앱이 없고, 발급 자체가 `EXT` 성격이라 전용 e2e spec 을 세울 수 없다. 지금의 검증은 매칭 공간 밖의 단위 테스트다 — 설정 렌더는 `data-plane/cmd/agent` 의 `go test`(`github_credentials_mcp_test.go` — `TestRenderCodexConfigGitHubCredentials`), 서버가 쓰는 파일과 도구 결과의 토큰 부재는 같은 파일(`TestGitHubCredentialsInstallWritesFilesNotResult`), 서버 자체의 동작은 AC-E9 의 검증과 같다
- **검증 AC**: AC-M5

## AC 별 완료 조건

> [PRD](../prd/codex-task-workload.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 머리의 개정 단락과 본문·「결정 사항」을 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지
> 않는다. 정리 전 원문과 결정의 근거는 [PRD 이력](../prd/history/codex-task-workload.md)에 있다. 이 절에는 `검증 AC` 줄이 없어 커버
> 집계에 들어가지 않는다.

### AC-M1 완료 조건

> AC-M1: 워크로드 타입 `codex-task` — claude-code 수준의 도구 표면

- **1.** `workloadType` 허용값에 `codex-task` 가 있다(생략·허용값 밖·불변 규칙은 AC-E1). 이미지는 `codex-manager` 과 같은 data plane 이미지이고 설정은 `DATA_PLANE_CODEX_TASK_IMAGE` 다. 이미지가 비었거나 풀 크기(AC-N1, `CODEX_TASK_AUTH_SLOTS`)가 0이면 `GET /config` 에 나오지 않고 생성은 pod 없이 실패한다.
- **2.** 파드는 `codex-manager` 과 같은 모양(주 컨테이너 + loopback `k3s-mcp-proxy` 사이드카, 도구 정책 `allow-all`)에 슬롯 PVC 를 더한다. 워크로드 파드는 `claude-code` 처럼 data plane SA(`view`)의 토큰을 받는다(`automountServiceAccountToken: true`).
- **3.** 설정은 ConfigMap `codex-task-config`(`CODEX_TASK_CONFIG_CONFIGMAP`: `model`·`models`·`k3s-mcp-url`·`plugin-marketplace-url`·`reasoning-effort`, 모두 선택)와 Secret `codex-task-credentials`(`CODEX_TASK_CREDENTIALS_SECRET`: 선택 `k3s-mcp-token`)이며, 다른 에이전트 타입과 이름이 겹치면 control plane 이 기동을 거부한다.
- **4.** 플러그인은 세션이 생성 시 고른 `plugins` 만 시드되고, 고르지 않으면 플러그인 없이 뜬다(타입 기본값 없음, AC-L1).
- **5.** 도구 표면은 `claude-code` 에 맞춘다 — 스레드 설정 샌드박스 `danger-full-access`, 승인 정책 `never`, 샌드박스 네트워크 켜짐, 웹 검색 `disabled`. 관리형 `config.toml` 은 셸(`shell_tool`·`unified_exec`)과 파일 편집을 켜고, 앱·Codex 자체 플러그인·원격 플러그인·브라우저·컴퓨터 사용·이미지 생성·메모리·훅·도구 제안·스킬 MCP 자동 설치·번들 시스템 스킬은 `codex-manager` 과 같이 끈다.
- **6.** 러너의 킬 스위치(AC-J5)는 이 타입에서 돌지 않는다. 셸이 있으므로 플러그인 스킬은 Codex 가 `$HOME/.agents/skills` 에서 직접 읽는다(스킬 MCP 도 그대로 등록한다).
- **7.** 도구 표면에는 사이드카의 스케줄러 MCP(`scheduler`, AC-P1~P4)가 있다. 회차는 이 세션 에이전트의 큐로 들어가고, 예약이 남은 동안은 유휴 회수가 미뤄진다.
- **8.** 러너를 `codex-manager` 와 같이 쓰므로 턴이 띄운 하위 에이전트도 답 뒤에 마저 돌고 그 결과가 세션 출력에 남으며, 플랫폼은 후속 턴을 열지 않는다(AC-J8). 중간 전달(AC-J9)도 받는다.
- **9.** 세션 MCP(파일·`git_push`·drop)는 이 타입에 없다 — git 은 셸로 쓰고, push 자격 증명은 AC-M5 의 도구로 받는다(repo-access 허용 목록을 거치지 않는다 — 범위는 K3s MCP 발급 도구의 판단).

- **검증 방법**: `workloadType=codex-task` 로 생성하면 컨테이너 둘의 파드 하나가 슬롯 PVC 를 마운트한 채 뜨고, 주 컨테이너에 Secret 참조가 없으며 SA 토큰이 마운트됨을 확인한다. 관리형 설정으로 렌더한 모델 도구 목록에 셸 도구가 있고 번들 스킬이 없음을 확인한다(이미지 빌드 검사). 러너가 이 모드에서 `command_execution` 아이템으로 턴을 끊지 않음을 확인한다.

### AC-M2 완료 조건

> AC-M2: 로그인은 슬롯의 `auth.json`, 빈 슬롯은 첫 프롬프트에서 device code

- **1.** 이 타입은 풀 `codex-task`(AC-N1~N5)를 쓴다. 슬롯 파일은 `auth.json` 이고 HOME 쪽 자리는 `$HOME/.codex/auth.json` 이다(AC-N4 가 동기화). 슬롯 파일은 세션 컨테이너가 읽을 수 있다(AC-N5).
- **2.** 로그인 설정은 AC-J3 과 같다 — `forced_login_method = "chatgpt"`, `cli_auth_credentials_store = "file"`, 주 컨테이너의 Codex·OpenAI 자격 증명 환경 변수는 기동 거부.
- **3.** 슬롯이 비어 있으면 첫 프롬프트에서 러너가 AC-J3 의 device code 로그인을 돌리고 같은 턴을 이어서 실행한다. 턴 끝의 동기화가 그 로그인을 슬롯에 남기므로, 같은 슬롯을 받는 다음 세션은 로그인하지 않는다.

- **검증 방법**: 빈 슬롯을 받은 세션의 첫 write 출력에 확인 주소와 코드가 안내 줄로 나타남을 확인한다. 슬롯에 `auth.json` 이 있으면 첫 write 가 로그인 안내 없이 실행됨을 확인한다(에이전트 단위 테스트 — 실 로그인은 e2e 밖).

### AC-M3 완료 조건

> AC-M3: 파일시스템 아카이브, 로그인 제외, 전용 게이트

- **1.** 동결·복원은 AC-J4 와 같은 파일시스템 아카이브다 — 작업 디렉터리·HOME(스레드 기록)·누적 출력.
- **2.** `$HOME/.codex/auth.json` 은 아카이브에 넣지 않는다(AC-N4).
- **3.** 외부 스토리지 전송 게이트는 `CODEX_TASK_ARCHIVE_ENABLED`(기본 off)다 — 셸이 만든 작업 디렉터리 파일이 들어가므로 `claude-code` 와 같이 따로 켠다. 게이트 off 에서 동결은 거부되고 파드·슬롯이 남는다.
- **4.** 동결이 커밋되면 슬롯을 반납하고(AC-N3), 복원은 새로 임대한 슬롯으로 뜬다.

- **검증 방법**: 게이트 on 에서 동결→복원 후 대화·출력·커서가 보존되고 아카이브에 `auth.json` 이 없음을 확인한다. 게이트 off 에서 동결이 거부되고 파드·슬롯이 남음을 확인한다.

### AC-M4 완료 조건

> AC-M4: 모델과 추론 수준을 세션마다 정한다

- **1.** 생성 요청의 `model` 은 AC-E6 의 계약을 따른다 — 생략은 `platform-default` → ConfigMap `codex-task-config` 의 선택 `model` → 플랜 기본.
- **2.** 생성 요청의 선택 필드 `reasoningEffort` 는 `minimal`·`low`·`medium`·`high`·`xhigh` 중 하나다. 허용값 밖·빈 문자열·비문자열은 pod 생성 전 400 이다.
- **3.** 생략하면 세션에 저장되지 않고, 파드는 ConfigMap `codex-task-config` 의 선택 키 `reasoning-effort`(같은 다섯 값)를 받으며, 그 키도 없으면 모델의 기본값을 쓴다. 세션이 고른 값이 배포 기본값을 이긴다.
- **4.** 값은 모델처럼 생성 시 고정이고 동결·복원을 건너 유지된다. 파드는 `CODEX_REASONING_EFFORT` 로 받고 러너는 `--effort <값>` 으로 스레드 옵션 `modelReasoningEffort` 를 준다(재개 턴도 같은 값).
- **5.** `GET /config` 의 타입 항목은 `reasoningEfforts`(허용값 배열, 이 타입은 위 다섯)를 내놓는다. 계약의 공통 부분(필드 이름·저장·불변·`/config` 모양·다른 타입의 거부)은 AC-E8 이다.

- **검증 방법**: `reasoningEffort=high` 로 생성한 세션의 조회 응답과 파드 env 에 그 값이 있고 러너 argv 에 `--effort high` 가 있음을 확인한다. `max`·`""` 는 400 이고 파드가 없음을 확인한다. `GET /config` 의 `codex-task` 항목이 다섯 값을 내놓음을 확인한다.

### AC-M5 완료 조건

> AC-M5: GitHub 단명 토큰 설치 도구 — claude-code의 AC-E9와 같은 서버

- **1.** K3s MCP 사이드카가 토큰을 가진 파드에서 관리형 `config.toml` 은 MCP 서버 `github` 를 등록한다 — `command` 는 에이전트 바이너리, `args` 는 `github-credentials-mcp --k3s-mcp-url <사이드카 MCP 주소> --home <이 설정을 렌더한 HOME>` 이고, 다른 서버처럼 `default_tools_approval_mode = "approve"`, 시간 상한은 K3s MCP 서버와 같다.
- **2.** 도구·인자·쓰는 파일·결과는 AC-E9 그대로다 — 인자는 K3s MCP `github_app_installation_token` 에 그대로 전달하고, 토큰은 `~/.git-credentials`·`~/.config/gh/hosts.yml` 에만 쓰며(`~/.gitconfig` helper·gh `config.yml` 의 `version` 도 맞춘다), 결과에는 없다.
- **3.** `--home` 을 args 로 주므로 레인마다 HOME 이 다른 파드에서도 그 레인의 HOME 에 쓴다. args 에는 비밀이 없으므로 HOME 과 함께 아카이브되어도 된다.
- **4.** `codex-manager` 에는 등록하지 않는다 — 셸이 꺼져 있어 git·gh 를 실행할 수 없다(AC-J5). 사이드카가 unconfigured 인 파드에도 없다.
- **5.** `codex-task` 세션은 다른 세션이 지목하는 설치(`POST /sessions/{id}/github-credentials`, AC-E10)의 대상이다 — 이 세션 파드가 자기 사이드카로 발급해 자기 HOME 에 쓴다. `codex-manager` 는 대상이 아니다(422).

- **검증 방법**: 사이드카가 configured 인 `codex-task` 설정에 `[mcp_servers.github]` 가 위 command·args 로 있고, `codex-manager` 설정과 사이드카 unconfigured 설정에는 없음을 확인한다(에이전트 단위 테스트). 서버 자체의 동작은 AC-E9 의 검증과 같다.
