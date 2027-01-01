# 세션·저장 형식·배포 매니페스트 표면 주석 필요성 판정 (2026-12-13 · 2027-01-01 재작업)

원장 L 표 **11개 행** — 합계 **146줄** — 에 필요성 시험을 돌렸다. 결과는 **제거 8줄 · 유지 138줄**.

## 이 패스의 범위 (2027-01-01 재작업으로 확정)

2026-12-22 재작업이 **18행/296줄** 로 잡았던 슬라이스에서 **7행을 뺐다**. 그 7행은 그사이
**열린 형제 PR 이 그 원장 행을 `완료` 로 전이하고 있다** — 원장 행을 두 PR 이 동시에 `완료` 로 만들면 나중에
머지된 쪽이 다른 쪽의 판정 결과를 덮어써 게이트 R2 가 깨진다. 그래서 그 7행은 이 패스가 아니라 그 형제
PR 의 몫이다(형제 task id·PR 번호·근거는 reconciler task 기록의 대조표에 적었다).

- `control-plane/internal/api/monitor_reclaim.go` (29줄) · `control-plane/internal/api/monitor_reclaim_rotation_test.go` (22줄) — PR #602(rct_20261121-0002)가 `—` → `완료` 로 전이
- `control-plane/internal/repoaccess/stored_format_test.go` (7줄) — PR #602·#517·#449
- `control-plane/internal/session/stored_format_test.go` (10줄) — PR #449
- `data-plane/cmd/agent/github_credentials_mcp.go` (64줄) · `data-plane/cmd/agent/github_credentials_mcp_test.go` (15줄) — PR #395
- `web/vite.config.ts` (3줄) — PR #329

이번 슬라이스(146줄)는 정의의 400줄 예산 **안**에서 끝난다 — 예산 안에 통째로 담을 수 있는 남은 자유
덩어리는 `control-plane/cmd/control-plane/main_test.go` 묶음(9파일 265줄) 하나뿐인데 이를 더하면
146+265=411줄로 예산을 넘고, 그 뒤 5개(432·474·476·627·923줄)는 덩어리째로 예산을 넘긴다.
정의 「판정 슬라이스」의 덩어리 단위 규칙은 덩어리를 쪼개지 않으므로 예산 안에서 끝낸다 —
남은 6덩어리/3197줄은 감지 단계가 이어받는다.

범위(원장 행의 첫 파일 경로 사전순):

- `control-plane/internal/adapter/agent/` — `review_answer_test.go`
- `control-plane/internal/adapter/checkpointstore/` — `stored_format_test.go`
- `control-plane/internal/adapter/k8s/` — `workload_pod_profile.go`
- `data-plane/claude-runner/` — `runner.mjs`
- `data-plane/cmd/agent/` — `agent_cli.go` · `credential_proxy_failure_test.go` · `github_credentials_route.go` · `main_subcommand_test.go`
- `deploy/overlays/preview/` — `kustomization.yaml`
- `deploy/overlays/prod/` — `kustomization.yaml`
- `web/` — `playwright.config.ts`

## 걷은 것 — 다섯 자리, 순 제거 8줄

| 자리 | 유형 | 이미 말하는 곳 (좌표) |
| --- | --- | --- |
| `control-plane/internal/adapter/agent/review_answer_test.go` · `TestCreateReviewAnswerUsesTheNewRoute` 머리의 「A pod on the current image takes the answer under its own name.」 (1줄) | PR·커밋 이력 재진술 + 코드와 어긋남 | `agent.HTTPClient.CreateReviewAnswer` 의 호출부 `c.baseURL(ip)+"/work/review-answers"` — 경로는 **파드 이름이 아니라 고정값**이고, 테스트의 단언 `(*hits)[0] != "/work/review-answers"` 가 같은 말을 한다. 「current image」은 #379·#383 의 이름 변경 이력을 가리키는 참조일 뿐이다 |
| `control-plane/internal/adapter/checkpointstore/stored_format_test.go` · `TestStoredObjectKeysAreStable` 안의 「A ref as a session record written on 2026-12-13 carries it.」 (1줄) | 코드(주석) 재진술 | **같은 파일의 머리 주석**(Constraint C2 블록)이 「체크포인트 ref 은 세션 레코드나 매니페스트에 전체 키로 저장된다」 고 이미 말한다. 이 테스트는 날짜를 쓰지 않는 인라인 문자열이라 「2026-12-13」 이 더하는 것도 없다 |
| `control-plane/internal/adapter/k8s/workload_pod_profile.go` · `workloadPodProfile.assemble` 필드 doc (2줄) | 코드 재진술 | `client_orchestrator.go` 의 호출부 `sidecars, volumes = profile.assemble(o, &container, podInputs{…})` — 반환값의 이름(사이드카)과 타입이 이미 말하고, `containers := append([]corev1.Container{container}, sidecars...)` 가 같은 파드 소속을 말한다 |
| `control-plane/internal/adapter/k8s/workload_pod_profile.go` · `workloadPodProfile.helperMarketplaceScratch` 필드 doc (2줄) | 저장소 내 재진술 | 같은 패키지의 `minimax_code.go` — `k3sMCPProxy` doc(「the scratch volume its marketplace clone needs」)·`helperProxyVolumes` doc(「the K3s MCP proxy's marketplace scratch space」), `codex.go` 의 seeder doc(「clones the marketplace for the plugin skills (AC-J5)」) — 이 셋이 이미 말한다 |
| `web/playwright.config.ts` · `retries`/`workers` 위의 「The α SUT is a single in-memory-stub replica; retry flakes on CI, serialize to keep the shared state predictable.」 (2줄) | 코드·문서와 어긋난 낡은 주석 | 같은 파일의 머리 주석(「Playwright drives the *deployed* SUT (kind, deploy/overlays/e2e/)」)과 `Makefile` 의 `e2e-up` 설명(2 replica kind 클러스터)이 이미 말하고, `web/` 안에는 in-memory stub 이 없다. **전제가 거짓이라 그 위의 사유(단일 공유 상태를 순차화)도 성립하지 않는다** |

## 유지 — 필요 사유를 댄 자리

줄 수는 그 자리(묶음)가 차지하던 주석 줄 수다. 합계 138줄.

### 2026-12-13 첫 패스에서 그대로 남은 자리 — 46줄

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `review_answer_test.go` · `reviewAnswerPod` doc | 2 | 이 도우미는 **주어진 경로에만** 응답하므로 옛 경로로 갔으면 잡히지 않고 404 로 떨어진다 — 그래서 아래 단언이 빈 통과가 되지 않는다. 이 제약을 모르면 도우미가 어디에나 응답한다고 착각해 단언을 빈 상태로 만든다 |
| `checkpointstore/stored_format_test.go` · `TestStoredObjectKeysAreStable` 머리 | 4 | 제약 C2 — S3 키 배치는 **옛 이미지가 쓴 키와 새 이미지가 읽는 키가 같은 자리**여야 하고, ref 은 전체 키로·매니페스트 조회는 세션 id 로만 가기 때문에 어느 한쪽도 옮길 수 없다 |
| `workload_pod_profile.go` · `podInputs` doc | 2 | assemble 구현자가 **읽을 수 있는 것이 무엇이고 무엇을 채우는지**(컨테이너를 통째로 갈아끼우지 않는다)를 선언해, 새 구현을 추가할 때 입력 계약을 임의로 넓히지 않게 한다 |
| `workload_pod_profile.go` · `workloadPodProfile` doc | 4 | 타입마다 다른 것은 **`workloadPodProfiles` 한 항목과 그 항목이 가리키는 함수들**뿐이며 이 패키지는 타입을 이름으로 비교하지 않는다 — 새 타입 추가 비용이 여기서 결정된다 |
| `workload_pod_profile.go` · `defaultImage` | 2 | 타입에 이미지가 없으면 **거절하지 않고** 오케스트레이터의 기본 이미지(DATA_PLANE_IMAGE)로 간다(AC-E1) — 코드에는 폴백과 거절이 같아 보이지 않는다 |
| `workload_pod_profile.go` · `hardened` | 3 | 워크로드 컨테이너는 **non-root 셸 유저**로, 권한 상승 없이, 캡빌리티 없이, 런타임 seccomp 프로파일로 뜨고 그 유저의 fsGroup 을 갖는다(제약 C4 (b)) — 보강이 무엇을 뜻하는지 코드로는 안 보인다 |
| `workload_pod_profile.go` · `hasShell` | 4 | 셸 워크로드 파드는 **세션의 쿠버네티스 신원**을 갖되 **텔레메트리 토큰을 환경변수에 받지 않는다**(토큰은 모델이 읽을 것이기 때문 — AC-J6·AC-M1). 그 비대칭 조합은 필드 이름에서 안 나온다 |
| `workload_pod_profile.go` · `authPool` | 2 | 값이 **빈 문자열이면 로그인 풀이 없다**는 뜻이다(AC-M2·AC-N6) — 제로값의 의미를 모르면 「풀이 있다」로 읽고 슬롯 대여 경로가 조용히 빠진다 |
| `workload_pod_profile.go` · `managerWorkDB` | 2 | 슬롯이 **매니저 작업 DB 를 싣고**(k3s-mcp-proxy 사이드카가 서빙) 남은 작업 파드를 회수할 수 있다(AC-N6) — DB 를 어디서 서빙하는지가 다른 파일의 책임이라 이 한 줄이 계약이다 |
| `workload_pod_profile.go` · `codexTaskConfig` | 2 | 이 타입은 **codex-task 자신의** Secret·ConfigMap 을 읽는다(codex-manager 것이 아니라 — AC-M1). 어느 Secret 인지는 다른 파일의 책임이라 여기서 못 박아야 한다 |
| `workload_pod_profile.go` · `helperProxies` | 2 | 헬퍼 파드의 제공자·K3s MCP 프록시이고 **헬퍼 파드가 없는 타입은 nil**(AC-G5·AC-G6) — nil 여부가 호출 경로를 갈라 놓는데 코드에서는 함수 타입일 뿐이다 |
| `workload_pod_profile.go` · `workloadPodProfiles` doc | 4 | 이 표는 **`init` 에서 채운다** — assemble 함수들이 프로필 자신을 읽어 순환이 생기기 때문에 패키지 수준 초기자로는 못 만든다. 이 이유를 모르면 `init` 를 없애고 사이클을 만든다 |
| `workload_pod_profile.go` · `podProfile` doc | 2 | **모르는 타입은 제로 프로필**을 받고, 제로 프로필은 아무것도 조립하지 않고 아무것도 허락하지 않는다 — 없는 타입이 조용히 통로가 되지 않게 하는 경계 |
| `deploy/overlays/preview/kustomization.yaml` · 파일 머리 | 3 | flux-cd-apps 의 ResourceSet 이 **PR 마다 이 경로를 적용**하고 PR head SHA 이미지·네임스페이스·ingress·env 차이는 **그쪽 patches 가 주입**한다. base 는 그대로 두고 **프리뷰 전용 차이는 여기에** 둔다 — 차이를 둘 자리를 정하는 것 |
| `deploy/overlays/prod/kustomization.yaml` · 파일 머리 | 2 | Flux 의 session-platform-app 가 `deploy` 브랜치에서 이 경로를 적용한다. **Namespace 오브젝트는 flux-cd-apps 쪽이 소유**하므로 여기에는 없다 |
| `deploy/overlays/prod/kustomization.yaml` · 운영 전용 차이 | 2 | 클러스터 사정에 묶인 운영 전용 차이(efs 공유 볼륨 클래스·레포 접근 허용목록 PVC·Sablier 라벨)는 **flux-cd-apps 의 Kustomization patches** 에 있다 — 이 레포는 그 클러스터를 모른다 |
| `web/playwright.config.ts` · 파일 머리 | 4 | Playwright 는 **배포된 SUT**(kind, `deploy/overlays/e2e/`)를 움직이거나 `E2E_BASE_URL` 로 닿는 control plane 을 쓴다(기본 `http://localhost:8080` — SPA 와 `/api/v1` 이 한 포트에 함께 있다). 스위트는 **SUT 가 이미 떠 있어야 하므로(`make e2e-up`) 관리형 webServer 가 없다** — 부재를 이유로 말한 줄 |

### 2027-01-01 재작업에서 새로 판정한 자리 — 92줄

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `claude-runner/runner.mjs` L1-23 (파일 머리) | 23 | 이 러너가 **한 번의 Claude Agent SDK 턴을 언제 끝내는지**(프로세스 밖의 백그라운드 작업이 턴 안에서 끝나야 하는 이유·질문 대기·승인 대기의 상한·monitor 모드의 차이)는 **CLI 인자 목록만으로는 알 수 없다** — 여기 적힌 내용이 그 계약의 유일한 설명이다 |
| `claude-runner/runner.mjs` L92-94 | 3 | 대화 기록이 디스크에 있는지 **조회가 실패해도 답을 알 수 없다**는 판단이라 그대로 resume 시도를 하고 CLI 에 결과를 말하게 한다 — 실패를 「없다」로 단정하지 않는 규칙 |
| `claude-runner/runner.mjs` L103-104 | 2 | SDK 가 설치된 CLI 를 **사IVATE 프로토콜로** 몰기 때문에 둘은 **같은 릴리스**여야 한다 — 이미지 빌드가 이걸 지키는 유일한 지점 |
| `claude-runner/runner.mjs` L203-210 | 8 | 소유자의 결정을 기다린 턴은 **딱 하나의 hook**을 받고 그 hook 은 **오직 「ask」 만** 한다 — 없으면 자동 분류기가 스스로 결정을 내려 소유자가 보지 못하고, 있으면 `canUseTool` 로 가서 `askApproval` 이 소유자에게 물으며, deny 규칙은 hook 이 실행되기 **전에** 이미 걸러진다 |
| `claude-runner/runner.mjs` L256-258 | 3 | `onSession` 은 **CLI 가 대화 id 를 말하는 즉시** 불리므로 나중에 턴이 실패해도 **그 턴이 만든 대화가 다음 resume 에 남는다** |
| `cmd/agent/agent_cli.go` L8-13 (파일 머리) | 6 | 이 CLI 가 **무엇을 다른다**는(호출 방식·stdout 이 사용자 텍스트가 되는 길·HOME 에 심는 것·보관 상태의 유효성)만 여기 있고 **공통 실행 모델**(순차 큐·프로세스 그룹·출력 제한·redaction·resume·아카이브)은 `claude.go` 에 있다 — 그 분할이 무엇을 공유하는지 여기서만 보인다 |
| `cmd/agent/agent_cli.go` L15 (`workloadName`) | 1 | 이 이름이 **/healthz 가 스스로를 워크로드로 밝히는 값**이다 — 필드 이름만으로는 그 쓰임이 없다 |
| `cmd/agent/agent_cli.go` L17-18 (`argv`) | 2 | `resume` 은 **첫 실행이 성공한 뒤에만** 참이다(AC-E4) — 실패한 첫 실행이 대화를 있었다고 주장하면 안 된다 |
| `cmd/agent/agent_cli.go` L20 (`newProjector`) | 1 | 이 래퍼의 stdout 을 **닫으면 부분 줄이 밀려 나간다** — 출력 경계의 계약 |
| `cmd/agent/agent_cli.go` L22-23 (`ensureHome`) | 2 | 플랫폼이 관리하는 HOME 부분을 **기동 직후와 복원 직후**에 심고 정규화한다 — 언제 심어야 하는지 |
| `cmd/agent/agent_cli.go` L25-26 (`validateState`) | 2 | 보관되거나 살아 있는 상태 트리를 **보관하거나 심기 전에** 검사한다(AC-E5 무결성) — 언제 검사해야 하는지 |
| `cmd/agent/agent_cli.go` L30-32 (`claudeCLI`) | 3 | claude-code 가 **무엇을 띄우는지**(`claude-runner` — Claude Agent SDK 로 고정된 Claude Code CLI 를 몰고 config 에 CLI 이름이 없으면 이게 기본) |
| `cmd/agent/agent_cli.go` L34 (`effort`) | 1 | **이 세션의 effort**다(AC-E8) — 비면 CLI 기본값을 그대로 쓴다 |
| `cmd/agent/agent_cli.go` L36-37 (`platform`) | 2 | **K3s MCP 프록시 사이드카의 제공분**이다(AC-E6) — nil 이면 K3s MCP 도 plugins 도 없이 돈다 |
| `cmd/agent/agent_cli.go` L39-42 (`agentURL`) | 4 | 이 에이전트는 **루프백에** 있어 러너가 **사람에게 질문을 중계**하고 도구 호출을 세션 소유자에게 넘긴다(AC-E2) — 비면 질문을 거부하고 정책이 알아서 정하게 둔다 |
| `cmd/agent/agent_cli.go` L44-45 (`agentBinary`) | 2 | 이 바이너리를 **러너가 GitHub 자격증명 MCP 로 등록**한다(K3s MCP 옆에, AC-E9) — 비면 등록하지 않는다 |
| `cmd/agent/agent_cli.go` L59-61 (`argvWithToolApprovals`) | 3 | 소유자의 결제를 기다린 쓰기에 대한 **호출 인자**를 만든다 — 승인 경로와 질문 경로가 **같은 루프백 에이전트**로 간다는 사실 |
| `cmd/agent/agent_cli.go` L68 (`asksQuestions`) | 1 | 러너에게 **중계할 질문 목적지가 있는지** |
| `cmd/agent/agent_cli.go` L71-72 (`relaysToolApprovals`) | 2 | 소유자에게 **도구 호출을 넘길 목적지가 있는지** — 질문과 같은 루프백 에이전트 |
| `cmd/agent/agent_cli.go` L79-80 (`ensureHome`) | 2 | 사이드카가 심은 것을 **파드당 한 번** 심고 **설치할 수 있는 plugins 를 켠다** — 언제·무엇을 하는지 |
| `cmd/agent/credential_proxy_failure_test.go` L15-18 | 4 | 중간 프록시가 조용한 요청을 타임아웃으로 끊으면 **HTTP 응답 없이 연결이 닫힌다** — 호출자는 이를 **닫힌 연결 + 걸린 시간**으로 읽어야지 자격증명이나 업스트림 장애로 읽으면 안 된다 |
| `cmd/agent/credential_proxy_failure_test.go` L58 | 1 | 업스트림에 **아무도 듣지 않으면** 연결 실패다 — 그 구분이 상태 코드를 가른다 |
| `cmd/agent/credential_proxy_failure_test.go` L83 | 1 | 전송 기한 만료는 **타임아웃**이다 — 504 다, 502 아니고 |
| `cmd/agent/github_credentials_route.go` L11-15 (파일 머리) | 5 | AC-E10 의 에이전트 쪽 — **다른 세션**(codex-manager 채팅이 K3s MCP 세션 도구와 control plane 을 통해)이 이 파드에 GitHub 토큰 설치를 요청하고, **토큰은 이 파드의 사이드카가 발급해 이 파드의 HOME 에** 쓰이며, **호출자는 토큰 대신 같은 메타데이터**를 받는다 |
| `cmd/agent/github_credentials_route.go` L21-24 (`githubCredentialsSource`) | 4 | **토큰을 설치한 세션을 갖는 CLI**의 목록이다 — supported false 는 **그런 셸이 없는 워크로드**(codex-manager·minimax-code), 빈 url 은 **그럴 수 있지만 사이드카에 토큰이 없는 경우** |
| `cmd/agent/main_subcommand_test.go` L8-11 | 4 | `TestMain` 이 테스트 바이너리에 **main 과 같은 도우미 모드**를 주어 `execCommandRunner` 를 **실제로** 태울 수 있게 한다 — 러너이 `os.Executable` 아래 CLI 를 실행하는데 그게 `go test` 에서는 이 바이너리이고 **reaper 모드가 이미지에서와 같게 답해야 하기** 때문 |

## 코드 동작은 변하지 않는다

지운 것은 주석뿐이다 — 함수를 고친 곳이 없고, 주석이 달린 스니펫의 코드 본문도 그대로다.
`git diff` 의 변경 줄 중 주석·문서 텍스트가 아닌 줄은 **2건**이고, 둘 다 `gofmt` 의 **필드 정렬 메백**이다
(`workload_pod_profile.go` 의 `assemble`·`helperProxies` 두 줄 — 필드 doc 을 지우니 gofmt 의 정렬 묶음이
합쳐져 공백을 채웠다). **토큰 열은 그대로**라 의미는 변하지 않는다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.

## 남는 것

- **이 11행은 L 표면의 판정이다.** 같은 파일이 D·E 표면에도 있으면 표면마다 따로 등재되므로,
  다른 표면의 같은 파일은 `—` 로 남는다. 이번 범위에 Python docstring(D) 줄은 없다.
- 줄 끝·줄 중간 주석 가운데 **문자열 리터럴 안에 있는 주석**은 모델 정의가 적은 사각지대이며
  이 패스도 그 밖을 보지 못한다.
- **`.github/workflows/test.yml` 1행(62줄)은 이 패스가 닫지 못했다** — 이 PR 에 쓰인 GitHub App
  설치 토큰에 `workflows: write` 권한이 없어, `.github/workflows/**` 를 건드리는 push 는 GitHub 에서
  거부된다. 선행으로 저장소 소유자(dlddu)가 App 설치 권한에 `workflows: write` 를 붙여야 그 행을
  다룰 수 있다. 같은 디렉터리의 `e2e.yml`(L 56줄·E 5줄)·`image.yml`(L 54줄)·`pr.yml`(L 33줄·E 1줄)은
  이미 다른 패스가 `완료` 로 전이했다.
