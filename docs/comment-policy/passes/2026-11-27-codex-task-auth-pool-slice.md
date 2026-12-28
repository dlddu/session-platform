# 판정 패스 — codex-task·에이전트 인증 풀 슬라이스 (2026-11-27)

범위(19행 · **386줄 판정, 제거 110 · 유지 276**): 이번 트리거(#207·#208·#209·#210·#211 머지)가 원장에 새로
든 2026-11-07 행들 가운데 **L 표면 17행 382줄**과, 같은 파일의 **E 표면 2행 4줄**이다.
`control-plane/internal/tenancy/tenancy_test.go`(4줄)는 열린 PR #272(형제 task `rct_20261105-0001`)가
손대는 파일이라, `data-plane/cmd/agent/codex_task_test.go`(2줄)는 열린 PR #213(`codex-task-web-search`)과
형제 task `rct_20261106-0001` 의 PR #279 가 손대는 파일이라 빠졌다. 남은 L 미판정 405행 18,988줄과
D 6행 190줄·E 45행 122줄은 누적분이라 정의 「판정 슬라이스」의 다음 덩어리로 감지 단계가 잇는다.

모델 정의의 「판정 슬라이스」 예산(400줄) 안에서 가져간다 — L 382줄에 같은 파일의 E 4줄을 더해 386줄이다.
덩어리는 원장 행 순서(범위의 첫 파일 경로 사전순)를 따라 채웠고, 예산을 넘기 직전에서 잘랐다 — 다음 덩어리
`data-plane/cmd/agent/claude_subscription.go`(18줄)를 더하면 404줄이 되어 예산을 넘는다.

**2026-12-28 재작업(main 반영 · 3번째 시도)** — 앞선 두 시도가 PR #282 로 main 과 충돌한 채 거부되어, 이
패스를 다시 쓴다. main `bb0c951`(48커밋 진행)을 `merge --no-ff` 로 얹고(`docs/comment-policy/ledger.md`
충돌 1건 해소) 원장 행의 줄 수·지문과 아래 유지 표를 새 트리의 실측값으로 다시 쟀다. main 이 모니터 레인에
Codex 모델·추론 수준 키(`ManagerMonitorCodexModelEnvVar`·`ManagerMonitorCodexEffortEnvVar`)를 더하고
`ManagerMonitorRunnerEnvVar` 주석 문구를 고쳤지만, `control-plane/internal/adapter/k8s/auth_pool.go` 의
L 행 줄 수는 150줄 그대로이고 지문만 `af421242c07f` → `1643aa8e4669` 로 바뀌었다(줄 수는 같고 지문만
다르다). 그래서 그 파일의 유지 주석도 새 문구에 맞춰 아래 표를 고쳤다. 사람 승인이 필요한
`control-plane/test/auth_pool_orchestrator_test.go`(11줄)는 열린 PR #531 이 손대는 파일이라 이번 판정에서
제외했다(원장 행은 `—` 로 남는다). `data-plane/cmd/agent/claude_subscription.go`(18줄)·
`data-plane/cmd/agent/claude_subscription_test.go`(1줄)는 예산이 400줄을 넘어 뒤로 밀렸다 — 둘 다 원장 행이
`—` 로 남는다.

합친 트리 실측(2026-12-28) — 판정 대상 주석 20144줄 / 543파일 · L 판정 완료 1156줄(5.7%) / 26행 ·
L 미판정 18988줄 / 405행 · 등재 파일 L 543 / 543 · D 6 / 6 · E 51 / 51 · R6 스캔 25파일 2675줄 ·
미분류 7파일 · 모델 진단 `lines=20144 files=543 unclassified=7 / docstring=190/6 eol=140/51 unparsed=0` ·
전체 지문 `fc68ecba21b3e8523827e263b96f0b58cd43e7e30202370b57363a9d839f49e1` · 게이트 rc=0(R1~R6 위반 없음).

판정은 필요성 시험으로 한다 — 각 주석에 「지우면 이 코드를 고치러 온 사람이 틀린 판단을 하거나 확인에 큰 비용을
치르는가」를 묻는다. 코드는 바꾸지 않았다(주석 삭제와 gofmt 정렬만).

## 제거 — 110줄

좌표는 「이 내용을 이미 말하는 곳」이다. AC-N1~N6·AC-M1~M4·AC-E7·AC-E8·AC-J1·AC-J6·AC-L1의 정본은
`docs/prd/agent-auth-pool.md`·`docs/prd/codex-task-workload.md`·`docs/prd/claude-code-workload.md`다.

| 파일 | 제거 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `control-plane/cmd/control-plane/codex_task.go` | `authPoolEnv`·`slots` doc, `pool` doc, `archiveEnabled` doc, `offered` doc, `objects` doc, `claudeAuthConfig` doc, `claudeCodeModelConfig` doc | 9 | 타입·필드·함수 이름과 바로 아래 코드, `docs/prd/agent-auth-pool.md` AC-N1 |
| `control-plane/internal/adapter/k8s/auth_pool.go` | `AuthSlotLeaseName`·`AuthPoolConfig`·`NewLeaseAuthPool`·`leases`·`ClaudeCodeAuthMode`·`WithClaudeCodeAuthMode`·`CodexManagerMonitorLaneConfigKey`·`CodexManagerWorkDBRawSQLConfigKey`·`CodexChatManagerWorkDBMCPURL` doc, 구분선 3줄 | 12 | 심볼 이름과 바로 아래 코드, `docs/prd/agent-auth-pool.md` AC-N1~N6 |
| `control-plane/internal/adapter/k8s/auth_pool_memory.go` | `NewMemoryAuthPool`·`Holder`·`HeldBy` doc | 3 | 심볼 이름과 바로 아래 코드 |
| `control-plane/test/harness_auth_pool_test.go` | `heldSlotOf` doc | 1 | 심볼 이름과 바로 아래 코드 |
| `data-plane/cmd/agent/auth_slot.go` | `authSlot`·`dir`·`file`·`homeRel`·`poll`·`homes`·`authSlotHome`·`signedIn`·`homeLocked` doc, 구분선 1줄 | 10 | 구조체·필드 이름과 바로 아래 코드, `docs/prd/agent-auth-pool.md` AC-N4 |
| `data-plane/cmd/agent/claude_plugins_test.go` | `testClaudePlugin` doc, `t.Setenv` doc, 시나리오 표제 4건 | 12 | 각 `Test*` 이름과 단언, `docs/prd/claude-code-workload.md` AC-L1 |
| `control-plane/internal/adapter/k8s/auth_pool_test.go` | 시나리오 표제 8건 | 11 | 각 `Test*` 이름과 단언, `control-plane/internal/adapter/k8s/auth_pool.go` 의 유지 주석 |
| `control-plane/internal/api/plugins_test.go` | 시나리오 표제 3건 | 6 | 각 `Test*` 이름과 단언, `docs/prd/codex-task-workload.md` AC-L1 |
| `control-plane/internal/api/reasoning_effort_test.go` | 시나리오 표제 3건 | 5 | 각 `Test*` 이름과 단언, `docs/prd/codex-task-workload.md` AC-E8·AC-J1 |
| `control-plane/internal/service/auth_pool_test.go` | 시나리오 표제 8건 | 8 | 각 `Test*` 이름과 단언, `docs/prd/agent-auth-pool.md` AC-N2·AC-N3 |
| `control-plane/internal/session/plugins_test.go` | 시나리오 표제 1건 | 3 | `Test*` 이름과 단언, `docs/prd/codex-task-workload.md` AC-L1 |
| `control-plane/internal/session/workload_catalog_test.go` | 시나리오 표제 4건 | 7 | 각 `Test*` 이름과 단언, `docs/prd/codex-task-workload.md` AC-J1 |
| `control-plane/test/e2e_codex_task_4_effort_test.go` | `configEfforts`·`assertNoSessionNamed` doc | 2 | 헬퍼 이름과 바로 아래 코드 |
| `control-plane/test/plugins_orchestrator_test.go` | 파일 머리 블록 | 3 | 각 `Test*` 이름과 단언, `docs/prd/codex-task-workload.md` AC-L1 |
| `control-plane/cmd/control-plane/codex_task_test.go` | 시나리오 표제 2건 | 3 | 각 `Test*` 이름과 단언 |
| `data-plane/cmd/agent/auth_slot_test.go` | 시나리오 표제 8건 | 15 | 각 `Test*` 이름과 단언, `docs/prd/agent-auth-pool.md` AC-N4 |

제거 표 16행 합계 110줄 — 합친 트리 실측과 같다.

주석이 모두 사라진 9개 파일은 원장 행이 삭제되었다: `codex_task_test.go` · `auth_pool_test.go`(L 표) ·
`api/plugins_test.go` · `api/reasoning_effort_test.go` · `service/auth_pool_test.go` ·
`session/plugins_test.go` · `session/workload_catalog_test.go` ·
`test/e2e_codex_task_4_effort_test.go` · `data-plane/cmd/agent/auth_slot_test.go`.

`control-plane/test/auth_pool_orchestrator_test.go`·`data-plane/cmd/agent/claude_subscription.go`·
`data-plane/cmd/agent/claude_subscription_test.go` 는 이번 판정 범위 밖이라 원장 행이 `—` 로 남는다.

## 유지 — 276줄 (사유)

L 표면 272줄(8개 파일) + E 표면 4줄(2개 파일) = 276줄. 파일별 줄은 합친 트리의 실제 남은 주석 줄 수다.

| 대상 | 줄 | 필요 사유 |
| --- | ---: | --- |
| `loadAuthPoolEnv` 의 잘못된 크기·개수가 부팅을 실패시키는 이유 (`control-plane/cmd/control-plane/codex_task.go`) | 4 | 조용히 0으로 줄어든 풀은 오타를 「미제안 타입」으로 보이게 한다 — 코드만으로는 왜 부팅을 죽이는지 드러나지 않는다 |
| codex-task 설정이 codex-manager와 분리된 이유 (`control-plane/cmd/control-plane/codex_task.go`) | 3 | 두 타입이 Secret·ConfigMap·게이트·풀을 공유하지 않아야 하는 이유가 이름에 없다 — 다른 타입과 겹쳐도 컴파일은 된다 |
| `validateCodexTaskConfig` 이 codex-manager의 이유로 키를 막는 이유 (`control-plane/cmd/control-plane/codex_task.go`) | 2 | 키 이름이 같다는 사실이 겹침의 원인이어서, 이유를 알지 못하면 검증이 과해 보인다 |
| 구독 모드의 모델 id 가 게이트·OpenRouter·구독을 가르는 이유 (`control-plane/cmd/control-plane/codex_task.go`) | 4 | 게이트의 모델 id(OpenRouter)는 Claude 구독에서 의미가 없다 — 외부 시스템의 뜻이 코드에 없어 읽는 사람이 같은 설정을 두 갈래로 고칠 수 있다 |
| claude-code 가 풀을 빌리지 않는 이유 (`control-plane/cmd/control-plane/codex_task.go`) | 2 | 구독은 플랫폼 OAuth 토큰으로 로그인한다 — 타입 목록만 보면 왜 예외인지 알 수 없다 |
| 풀의 이름·Lease·PVC 규칙과 슬롯을 지우지 않는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 18 | Lease·PVC 이름이 곧 배포된 로그인 슬롯과 관리자 작업 DB 의 이름이라 이름을 바꾸면 ChatGPT 로그인과 작업 DB 가 stranded 된다 — 클라우드 밖에서 확인된 동적 프로비저너 사실(claim 이름만으로 볼륨을 구분)과 슬롯을 지우지 않는 계약이 코드에 없다 |
| 슬롯 크기 상수·회수 유예·재사용 갱신의 근거 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 10 | 숫자 상수의 크기가 왜 그 값인지(로그인 파일 하나·작업 DB 포함·생성 1회보다 긴 유예)와, 재사용 슬롯을 갱신하지 않으면 회수 대상처럼 보인다는 사실이 코드에 없다 |
| `StaleHolder`·`AuthPool`·`Acquire`·`Release` 계약 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 8 | 풀은 세션 하나에 슬롯 하나를 독점하라는 계약과 ErrAuthPoolExhausted·슬롯 없음은 오류가 아니라는 규칙이 인터페이스 이름에 없다 |
| `LeaseAuthPool` 의 낙관적 동시성 계약 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 3 | 모든 Lease 변경이 읽은 resourceVersion 을 실어야 두 control plane 경로가 같은 슬롯을 동시에 얻지 못한다 — 동시성 계약이 코드 형태에 드러나지 않는다 |
| Lease 갱신이 CAS로 되는 이유와 재시도 상한 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 6 | 읽은 resourceVersion 을 실어야 다른 경로와 같은 슬롯을 두 번 얻지 않고, 그 사이에 리소스 버전이 바뀌면 재시도해야 한다 — 재시도 상한의 이유가 코드에 없다 |
| `free` 의 회수 조건(빈 홀더·유예 경과·홀더의 파드 없음) (`control-plane/internal/adapter/k8s/auth_pool.go`) | 3 | 언제 슬롯이 비었다고 보는지는 임계 조건(유예 시간·홀더의 파드 생존)이라 코드만으로는 드러나지 않는다 |
| 판단·점유할 수 없는 슬롯을 건너뛰는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 3 | Lease 하나가 나빠도 그 세션만 다른 슬롯을 못 쓰게 하면 안 된다 — 오류를 언제 표면화하는지가 코드로 드러나지 않는다 |
| `foreignLease` 가 라벨 없는 Lease를 보고하는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 4 | 라벨이 없는 Lease는 목록에 안 보여 모든 생성이 그에게 지고 슬롯이 조용히 안 쓰인다 — 조용히 넘어가면 원인을 찾을 수 없다 |
| 풀 크기가 줄었을 때 세션이 슬롯을 놓는 경로와 빈 슬롯의 순서 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 3 | 슬롯 수가 줄었어도 그 세션은 슬롯을 놓아야 하고, 빈 슬롯을 고르는 순서(로그인됨·미확인·로그아웃)가 재시도 결과를 바꾼다 — 정렬 기준이 코드에 없다 |
| claude-code 인증 모드(gateway·구독) (`control-plane/internal/adapter/k8s/auth_pool.go`) | 6 | 구독은 플랫폼 OAuth 토큰으로 로그인하고 게이트는 자격증명 프록시 사이드카를 쓴다 — 두 방식의 차이와 기본값이 코드에 없다 |
| `AuthPoolFor` 와 claude-code 가 풀을 빌리지 않는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 4 | 타입마다 풀을 빌리는지 안 빌리는지(구독은 OAuth 로그인)와 codex-manager 풀이 예전 이름("codex-chat")을 쓰는 이유가 코드에 없다 |
| codex-manager 슬롯의 로그인·작업 DB 분리 배치 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 11 | 슬롯이 로그인 디렉터리와 데이터베이스 디렉터리로 나뉘어 각 컨테이너가 자기 것만 subPath 로 mounts 되므로, 데이터베이스를 건네는 사이드카는 로그인을 보지 않는다 — 분리 규칙이 코드에 없다 |
| 작업 DB 경로·MCP 주소·로그인 subPath 규칙 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 6 | 데이터 평면과 나누어 쓰는 경로·주소·로그인이 있는 위치가 코드에 없다 — 값이 달라지면 사이드카가 데이터베이스를 못 찾는다 |
| 모니터 레인 키가 배포 ConfigMap 에서 오는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 12 | 모니터 레인(AC-N11)은 관리자 파드라는 사실을 바꾸는 값이라 세션이 아니라 배포 ConfigMap 에서 온다 — 채팅 세션이 자기 둘째 레인을 요청할 수 없고, raw SQL 옵트인도 같은 이유다 |
| 모니터 레인의 러너 선택과 구독 토큰 전달 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 14 | Codex 는 부모의 미설정 옵션을 물려받고 Claude 는 자기 옵션과 구독 토큰을 쓴다, 그리고 그 토큰은 모니터 러너만 갖고 어떤 도구도 읽지 않는다 — 토큰 전달 규칙이 코드에 없다 |
| 모니터 레인의 상태 디렉터리가 아카이브 트리 밖에 있는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 6 | 체크포인트가 잡히는 동안 두 번째 대화를 쓰면 그 세션의 아카이브(사람과의 대화)가 일관되지 않게 된다 — 아카이브 밖이어야 하는 이유가 코드에 없다 |
| 모니터 레인의 쓰기 주소와 레인 판별·옵트인 전달 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 22 | 주소가 무조건인 이유(파드 모양이라는 사실)와, 도착한 주소로 레인을 판별하고 같은 옵트인을 workload 에도 주는 이유, 그리고 포트가 하나뿐이라 경로 접두사로 나뉘는 이유가 코드에 없다 |
| `slotInitContainer` 의 두 디렉터리 준비와 chown 실패를 무시하는 이유 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 6 | subPath 는 kubelet 이 root 0750 으로 만들어 비 root 사이드카가 못 쓰고, EFS 접근점처럼 모든 클라이언트가 한 소유자로 매핑되는 볼륨은 chown 이 실패해도 이미 쓸 수 있다 — 클러스터 관측 사실이 코드에 없다 |
| 세션 pod 의 슬롯 마운트와 슬롯 없는 pod 거부 (`control-plane/internal/adapter/k8s/auth_pool.go`) | 5 | 슬롯을 가진 타입인데 슬롯 없이 만들어진 pod 는 풀에 없는 곳에 로그인하게 되므로 거절해야 한다 — 규칙이 코드에 없다 |
| `MemoryAuthPool` 의 시계 없음 (`control-plane/internal/adapter/k8s/auth_pool_memory.go`) | 3 | 실제 풀과 달리 오래된 홀더를 즉시 회수할 수 있어 테스트가 시간 경과를 흉내 내지 않는다 — 차이는 이름에 없다 |
| 세션 슬롯의 존재 이유와 copy-not-symlink (`data-plane/cmd/agent/auth_slot.go`) | 6 | CLI 가 파일을 임시 파일로 바꿔 rename 하면 심볼릭 링크가 끊기고 갱신된 토큰이 HOME 에만 남는다 — 외부 CLI 동작이 코드에 없다 |
| 클러스터 측 슬롯 규칙과의 동기화·로그인 파일 크기·동시 복사 직렬화 (`data-plane/cmd/agent/auth_slot.go`) | 5 | 양쪽 구현이 따로 놀지 않아야 하고 로그인 파일이 몇 KiB 를 넘으면 로그인이 아니며, 턴 중 폴링과 턴 종료 복사는 같은 파일을 함께 건드릴 수 있다 — 크기 기준과 직렬화 이유가 코드에 없다 |
| 두 레인(HOME)을 가진 관리자와 `placed`·`unpushed`·`baseline`·`hasBaseline` (`data-plane/cmd/agent/auth_slot.go`) | 19 | 두 레인이 같은 로그인을 번갈아 쓰므로 `placed` 한 개로는 한 레인의 pull 이 다른 레인의 로그아웃을 결정해 버린다 — 각 상태의 의미가 코드에 없다 |
| 슬롯 주소를 환경에서 읽는 방식과 로그인 파일의 아카이브 제외 경로 (`data-plane/cmd/agent/auth_slot.go`) | 5 | 이 파드가 mounts 한 슬롯은 환경변수로 오고 로그인 파일은 아카이브 트리에서 제외되어야 한다 — 제외 경로가 코드에 없다 |
| pull·push·pushIfPresent 의 계약 (`data-plane/cmd/agent/auth_slot.go`) | 12 | 슬롯이 시작점이고 로그아웃과 재작성을 구별해야 한다 — 없으면 로그아웃으로 읽은 파일이 슬롯의 로그인을 지운다 |
| `errLoginNotJSON`·`errLoginOverwritten`·compare-and-swap·`rebaseLocked` (`data-plane/cmd/agent/auth_slot.go`) | 14 | 다른 레인이 새 로그인을 갱신한 뒤에는 느린 레인이 그 것을 덮어쓰면 안 되고, 재작성 중인 파일과 로그인 파일을 구별해야 한다 — 실패를 재시도할지 말지가 여기서 갈린다 |
| `watch` 와 `writeLoginFile` (`data-plane/cmd/agent/auth_slot.go`) | 5 | 턴 중에 파드가 죽어도 슬롯에 제공자가 기대하는 토큰이 남아야 하고 rename 은 지속되어야 한다 — 파일 교체 방식이 계약이다 |
| 반쯤 쓰인 파일과 다른 레인의 갱신 — 실패를 알리는 방식 (`data-plane/cmd/agent/auth_slot.go`) | 5 | CLI 가 파일을 쓰는 중이거나 다른 레인이 먼저 갱신한 경우를 구분하지 않으면 조용히 로그인이 사라진 것처럼 보인다 — 구분의 이유가 코드에 없다 |
| `serveAuthSlot` 이 리스를 돌려주기 전에 답하는 이유 (`data-plane/cmd/agent/auth_slot.go`) | 2 | 풀이 로그인된 슬롯을 먼저 내주려면 control plane 의 질문이 먼저 도착해야 한다 — 순서가 계약이다 |
| 세션 플러그인 선택의 불변식과 marketplace 규칙 (`data-plane/cmd/agent/claude_plugins_test.go`) | 3 | 복원 시 선택하지 않은 플러그인이 되살아나지 않아야 하고 다른 marketplace 의 플러그인은 플랫폼 것이 아니다 — 외부 marketplace 규칙이 코드에 없다 |
| minimax-code 의 K3s 서버 선언 충돌 처리 (`data-plane/cmd/agent/claude_plugins_test.go`) | 4 | 플러그인마다 같은 서버를 선언하면 첫 등록이 이기고 다른 것은 경고로 밀린다 — 세션이 에이전트를 잃지 않는 조건이다 |
| staged marketplace 이름과 토큰 없는 컨테이너 (`data-plane/cmd/agent/claude_plugins_test.go`) | 6 | 플러그인 id 가 `<name>@dlddu-plugins` 로 남는 조건과 사이드카 복제본이 토큰을 못 받는다는 사실이 코드에 없다 |
| e2e harness 의 이름·레이블과 슬롯 해제 대기 (`control-plane/test/harness_auth_pool_test.go`) | 7 | 이 스위트는 도메인 타입이 아니라 와이어와 클러스터만 알고 있어 상수를 여기 적어야 하고, 다음 테스트로 슬롯이 돌아가는 경로(리스 홀더 해제 대기)도 코드에 없다 |
| `fillCodexTaskPool` 이 빈 슬롯 수를 가정하지 않는 이유 (`control-plane/test/harness_auth_pool_test.go`) | 4 | 다른 스위트의 세션이 이미 슬롯을 쥘 수 있어 자유 슬롯 수를 가정할 수 없다 — 테스트가 격리되지 않는 사실이 코드에 없다 |
| 플러그인 선택이 타입별로 전달되는 경로 (`control-plane/test/plugins_orchestrator_test.go`) | 5 | K3s MCP 사이드카가 같은 선택을 심고, 기본 플러그인이 없는 타입은 선택이 없으면 그대로 비어 있어야 한다 — 전달 경로가 테스트 이름에 없다 |
| 만료된 생성이 남긴 것이 없다는 전제 (`control-plane/test/e2e_auth_pool_2_exhausted_test.go`) | 2 | 존재하는 세션이 모두 슬롯을 쥐어야 한다는 전제 없이는 503 뒤의 검사가 아무것도 확인하지 않는다 |
| 슬롯·리스의 nil·경합 뜻 (E 표면, `control-plane/internal/adapter/k8s/auth_pool.go`) | 3 | 「목록과 쓰기 사이에 다른 경로가 가져갔다」·「nil 은 슬롯이 한 번도 임대되지 않았다」·「해석은 우리 몫이 아니다」처럼 오류의 정체를 코드 형태만으로는 알 수 없는 세 갈래를 구분해 준다 |
| 회수 시도가 로그인 상태를 모르는 상태로 두는 사실 (E 표면, `control-plane/internal/adapter/k8s/auth_pool_test.go`) | 1 | 슬롯 0 이 한 번 임대된 뒤 상태를 모른 채 회수했다는 사실이 코드 형태만으로는 드러나지 않는다 |

## 판단이 갈린 것

- `auth_pool.go` 의 `AuthSlotClaimName` doc 첫 줄은 제거하고 그 뒤의 환경 사실만 남겼다. claim 이름이 슬롯
  i 의 이름이라는 사실은 함수 이름이 말하고, 홈랩 EFS 클래스가 claim 이름만으로 볼륨을 구분한다는 사실은
  코드에 없다 — 앞부분만 걷었다.
- `codex_task.go` 의 `authPoolEnv`·`slots` doc은 걷었다. 슬롯이 0 이면 풀이 없다는 사실은 `pool` 과
  `offered` 가 이미 말하고, 필요한 뜻은 「그 타입이 미제안」이라는 한 줄뿐이었다 — 남길 이유가 서지
  않았다.
- 테스트 시나리오 표제 가운데 계약이 서 있는 것은 남겼다 — 「플러그인이 없는 워크로드」나 「사이드카에
  토큰이 없는 세션」처럼 단언만으로는 복원되지 않는 계약이다. 나머지 표제는 테스트 이름과 단언이 이미
  말하는 내용이라 걷었다.
- E 표면 4줄은 모두 남겼다 — 세 줄은 슬롯·리스의 nil·경합 뜻이고, 한 줄은 회수 시도가 로그인 상태를
  모르는 상태로 두는 사실이라 코드 형태만으로는 드러나지 않는다.
- `auth_pool.go` 의 유지 주석은 main 이 문구를 바꾼 만큼 표의 줄 수와 사유 문구를 새 트리에 맞춰 고쳤다 —
  150줄은 그대로지만 줄 배치가 달라졌고(모니터 레인에 Codex 모델·추론 수준 키 추가), `ManagerMonitorRunnerEnvVar`
  의 사유는 「Codex 는 부모의 미설정 옵션을 물려받고 Claude 는 자기 옵션과 구독 토큰을 쓴다」로 갈아썼다.
