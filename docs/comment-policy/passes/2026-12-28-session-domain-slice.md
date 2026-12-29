# 세션 도메인 · CI 도구 슬라이스 (2026-12-28 재판정)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **382줄**을 가져왔다 —
`control-plane/internal/session/session.go` · `control-plane/internal/session/manager.go` (L 303줄) ·
`control-plane/internal/session/session.go` (E 6줄) ·
`control-plane/cmd/control-plane/memory_placement.go` (L 5줄) ·
`control-plane/internal/session/memory_test.go` (L 6줄) ·
`.github/workflows/test.yml` (L 62줄).

**382줄 판정 — 제거 6 · 유지 376.** (L 표면 376줄 · E 표면 4줄)

원장 표면은 L 과 E 두 장이다 — L 표의 `control-plane/internal/session/session.go` 행은
`control-plane/internal/session/manager.go` 와 **한 행**으로 묶여 있고(원장 범위 불변식: 판정 대상
파일은 정확히 한 행에 속한다), E 표에는 `session.go` 한 행만 있다. 이 묶음은 쪼갤 수 없다 —
두 파일을 함께 판정했다.

이 패스는 2026-12-10 패스(PR #339 앞선 시도)의 **재판정**이다. 그때는 main `e90a010` 기준
307줄이었고, 이번에는 main `46f4426` 기준 382줄이다 — main 이 진행하면서
`control-plane/internal/session/memory_test.go` 의 주석이 3줄에서 6줄로 늘었고, CI 워크플로
축 한 덩어리(`.github/workflows/test.yml`)를 새로 붙였다.

## 걷은 것 — 6줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `session.State.Valid` 의 doc (L) | 「Valid reports whether s is a known state.」 | **선언 재진술** — 시그니처가 말하는 것을 그대로 옮겨 적었을 뿐이다. 정책 「유지 대상」의 「그 1줄이 시그니처를 그대로 옮겨 적기만 하면 관례를 채우는 것이 아니라 선언을 되풀이하는 것이므로 제거 후보다」에 해당한다. 제거 |
| `session.Session.IdleFor` 의 doc (L) | 「IdleFor returns how long the session has been without a read/write as of now.」 | **선언 재진술** — 기준점(`now` 인자)과 기준값(`LastAccess` — 그 필드의 doc 이 「last read/write」 라고 이미 말한다)이 둘 다 시그니처에 있다. 제거 |
| `session.Checkpoint` 의 `SizeBytes` 필드 끝 주석 (E) | 「checkpoint image size」 | **선언 재진술** — 필드 이름과 json 태그(`sizeBytes`)가 같은 말을 한다. 제거 |
| `session.Checkpoint` 의 `CreatedAt` 필드 끝 주석 (E) | 「when the snapshot was taken」 | **선언 재진술** — 필드 이름과 json 태그(`createdAt`)가 같은 말을 한다. 제거 |
| `control-plane/internal/session/memory_test.go` 의 `TestLegacyDoubleMemoryManifestReadsAsTierTwo` doc (L, 2줄) | 「A manifest written while the tier was the boolean doubleMemory recovers at tier 2.」 | **선언 재진술** — 테스트 이름(`TestLegacyDoubleMemoryManifestReadsAsTierTwo`)이 같은 말을 그대로 한다. 필요성 시험의 답이 「아니오」다. 제거 |

남은 필드 끝 주석 둘은 **제거하지 않았다** — `Ref` 의 「opaque checkpoint identifier」는 「이 식별자는
파싱하지 마라」는 계약을, `Reclaimed` 의 「human-readable reclaimed resources, e.g. 2 vCPU · 4 GB」는
문자열의 형식을 말하므로 시그니처에 없는 정보다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장
### `control-plane/internal/session/session.go` · `control-plane/internal/session/manager.go`

- **패키지 doc** — 세션 도메인 모델의 층 경계와 실제 워크로드 오케스트레이션이 adapter 포트에 있다는 것.
  어느 책임이 어디 있는지 모르면 세션 계층에 k8s 로직이 들어간다.
- **`State` doc** — 상태 기계와 그 원자성 요구가 PRD(AC-B1/AC-B2/AC-C1)에 있다는 포인터. 상태 전이
  규칙은 코드에서 복원되지 않는다.
- **`StateActive`·`StateIdle`·`StateSnapshot` doc** — 각 상태의 의미와 대응 AC. 이름만으로는
  「파드를 아직 붙들고 있으나 유휴」와 「아카이브되어 파드가 회수됨」의 차이가 보이지 않는다.
- **`WorkloadType` doc** — 타입은 생성 시 고정되고 수명 동안 불변이며, 그것이 정하는 파드 집합은
  `Session.Pod` + `Session.AuxiliaryPods` 라는 것(AC-A1/AC-A2). 바꿀 수 있다고 가정하면 살아 있는
  세션의 파드 집합이 뒤집힌다.
- **`WorkloadTypeShell`·`WorkloadTypeClaudeCode` doc** — 타입별 제품 문서와 AC 의 포인터.
- **`PlatformDefaultModel` doc** — 플랫폼 기본 모델 별칭이 ConfigMap 설정에서 오고 없으면 CLI 설치
  기본값으로 내려가는 것(AC-E6).
- **`MaxClaudePromptBytes` doc** — 상한이 **디코딩된** UTF-8 에 걸린다는 사실. 바이트 수로 읽으면
  멀티바이트 입력에서 거부가 이유 없이 난다.
- **모델 식별자 doc** — 128자 제한과 OpenRouter 의 움직이는 `latest` 별칭을 앞 `~` 하나로 받는다는
  사실. 별칭을 걸러내면 latest 모델을 못 쓴다.
- **`WorkloadType.Valid` doc** — 빈 문자열은 「미지정」이고 `NormalizeWorkloadType` 이 기본값으로 접는다는
  것 — 그 자리에서 거부하면 「타입 없음」 요청이 400 이 된다.
- **`NormalizeWorkloadType` doc** — 「codex-chat」 을 「codex-manager」 로 접는 이유(2026-11-17 이름 교체
  전에 쓰인 호출자와 배포된 테넌트 집합이 그대로여서)와 더 옛 이름 「codex」 를 양쪽 경로에서 거부하는
  이유. 이름 축이 두 번 갈아탄 이력이라 코드 형태로는 왜 하나만 받는지 복원되지 않는다.
- **`NormalizeStoredWorkloadType` doc** — 옛 「codex」 기록이 codex-manager 로 읽혀야 하는 이유. 거부하면
  그 기록을 만난 `List` 가 전부 실패한다.
- **`NormalizeModel` doc** — 셸 세션은 모델을 거부하고 에이전트 타입은 생략을 기본 모델으로 접으며
  minimax-code 도 같은 계약(AC-G1 → AC-E6)을 공유한다는 것. 두 타입이 갈라지면 CLI 인자가 어긋난다.
- **`MaxSessionPlugins` doc** — 상한의 이유(플러그인은 매 부팅·복원마다 설치되므로 요청 하나가 시장 탐색을
  무한히 만든다) — AC-L1.
- **`pluginNamePattern` doc** — 마켓플레이스 플러그인 이름은 한 경로 조각이라는 사실. 디렉터리 이름으로
  쓸 수 있다는 것을 코드로는 알 수 없다.
- **`NormalizePlugins` doc** — nil=기본, 비어 있지 않은 목록=기본 대체, 타입마다 셸은 거부라는 계약.
  계약이 조용히 달라지면 플러그인을 아무도 로드하지 않는다.
- **`TakesPlugins` doc** — 어떤 타입이 플러그인을 받을 수 있는지(AC-L1).
- **`NormalizeReasoningEffort` doc** — 유효한 값이 카탈로그에 등재된 타입만이라는 것 — 카탈로그가
  선언의 유일한 자리라는 사실.
- **`MaxIdle` doc 와 `TODO(policy)`** — 유휴 한도의 집행자가 `service.IdleReaper` 라는 포인터(AC-B1)와,
  유예·세션별 override·긴 foreground 작업을 얼릴지 여부가 **아직 내리지 않은 제품 결정**이라는 사실.
  이 TODO 는 끝난 작업 흔적이 아니라 열려 있는 결정이라 남긴다.
- **`Checkpoint` doc** — 스냅샷이 모든 워크로드 타입이 동결하는 영속 파일시스템 아카이브의 메타데이터라는
  정의.
- **`Checkpoint.Writer` doc** — 나중에 같은 키를 덮어써도 작성자가 보이도록 객체에도 같은 이름을 둔다(AC-B5).
- **`Checkpoint.AbortToken` doc** — 인플레이트 아카이브 세대의 식별자이고 **일시적**이라 API·영속 세션
  메타데이터가 되면 안 된다는 계약.
- **`SnapshotPhase` doc** — Preparing 과 Committing 이 크래시 복구 가능한 아카이브 스냅샷의 내구성 결정점이라는
  뜻. Preparing 이면 source 파드를 살려 두고 어드미션 배리어만 되돌리면 된다.
- **`SnapshotTransaction` doc** — 재시작 뒤 복구에 필요한 만큼만 담고 공개 JSON 에서 숨긴다는 것 —
  ConfigMap StateStore 가 사설 봉투로만 지속시킨다.
- **`SnapshotTransaction.Owner` doc** — 현재 control-plane Lease 소지자의 fencing token 이고 복구가
  에이전트를 건드리기 **전에** Owner 를 바꾼다는 동시성 계약.
- **`Session` doc** — 세션이 워크로드 파드 1:1 과 세션을 섬기는 보조 파드들의 집합이라는 것(AC-A2),
  스냅샷 상태면 모든 파드가 회수되고 `Checkpoint` 가 찬다는 것.
- **`Session` 의 `WorkloadType`·`Model`·`Plugins`·`ReasoningEffort`·`MemoryMultiplier`·`Tenant` doc** —
  각 필드의 고정·스냅샷 계승·복원 시 변경 가능 여부와 대응 AC. 복원 가능성 규칙이 필드마다 달라서 코드만으로는
  복원되지 않는다.
- **`Session.Pod`·`Session.AuxiliaryPods` doc** — 보조 파드의 세션 배타성·워크로드 파드와의 수명 공유·함께
  회수됨(AC-A3), 그리고 approval gate 뒤의 타입만 정확히 하나를 갖는다는 사실.
- **`Session.SnapshotTransaction` doc** — API 에는 절대 나가지 않고 ConfigMap 어댑터가 지속표현에만 넣는다는
  사실.
- **`Session.Pods` doc** — 회수·복원·삭제가 `Pod` 가 아니라 이 집합을 다룬다는 것(AC-A3, AC-B1/AC-B2,
  AC-F4). 스냅샷된 세션은 파드가 없어서 비어 있다.
- **도메인 에러 묶음 doc** — 이 에러들을 HTTP 상태 코드로 바꾸는 곳이 `internal/api` 라는 포인터.
- **도메인 에러 각주 doc** — 각 에러가 언제 나는지와 재시도 가능 여부. 이름만으로는 「terminal 인가
  transient 인가」와 「무엇을 하면 되는가」가 드러나지 않는다.
- **`manager.CreateRequest` 필드 doc** — 타입·모델·플러그인·추론 수준·메모리 등급·테넌트의 기본값과 불변성
  (AC-E1/E6/L1/E8/K2). 「비어 있음」이 뜻하는 것이 필드마다 다르다.
- **`manager.WorkloadPodTarget` doc** — 워크로드 파드의 한 incarnation 을 가리킨다는 뜻. 파드 이름만으로는
  재시작 뒤 같은 타입의 다른 incarnation 과 구분되지 않는다.
- **`manager.RestoreOptions` doc** — nil 필드는 세션이 이미 가진 값을 유지한다는 규칙. 복원이 무엇을 보존하는지
  모르면 복원 후 상태를 잘못 가정한다.
- **`manager.RestoreOptions.MemoryMultiplier` doc** — 이미 파드를 가진 세션은 등급을 바꿀 수 없고
  (`ErrInvalidState`) 같은 등급을 요청하면 무동작이라는 계약.
- **`manager.ReadResult` doc 와 필드 doc** — 읽기가 어느 상태 분기였는지(경로 문자열)와 커서 규약(offset 0 은
  전체 재생) — 커서를 잃으면 출력이 중복되거나 빠진다(AC-C2, AC-D3/AC-E3).
- **`manager.WriteResult` doc** — 쓰기가 어느 상태 분기였는지(AC-C3).
- **턴 공개 이벤트 doc** — 밖으로 나가는 것이 무엇인지(AC-N16), 추론·도구 인자·실패 문장이 없고 그것은 파드의
  몫이라는 것, `EventsCollected` 가 false 인 것은 「기록되지 않은 턴」이라 빈 목록과 다르고 둘을 합치면 조용한
  턴으로 보고된다는 것.
- **`manager.TurnPublicEvent` doc** — 파드의 분류를 그대로 받아쓰고 data-plane 과 함께 두는 이유 — 여기를 넓히면
  이 층이 내리지 않는 결정을 넓히는 셈이다.
- **`manager.TurnPublicEvent` 필드 doc** — 종류 둘과 도구 상태 둘의 철자, 잘렸는지 여부, 도구 이름이 권한
  노출과 같은 이름이라는 사실.
- **이벤트 종류 상수 doc** — 철자가 읽는 쪽과 파드가 달라지지 않게 하는 이유.
- **`manager.GitHubCredentialsRequest` doc** — K3s MCP 의 `github_app_installation_token` 도구 인자를 그대로
  넘긴다는 것(AC-E10).
- **`manager.GitHubCredentials` doc** — 토큰이 아니라 발급 메타데이터와 기록된 파일만 담는다는 것 — 토큰이
  새면 안 된다는 계약.
- **`manager.GitHubCredentialsResult` doc** — 설치의 상태 분기 결과.
- **`manager.PluginChanges` doc** — refresh 결과의 상태 문자열과 목록이 관리 스킬 디렉터리라는 사실(AC-J7).
- **`manager.PluginChanges.Lanes` doc** — 레인별로 클론·설치 결과가 다를 수 있고 그 차이만 보이는 자리라는
  것(AC-N11).
- **`manager.PluginLaneChanges` doc** — 컨트롤 플레인이 해석하지 않고 그대로 통과시키며 「skipped」
  「failed」 도 정당한 결과라는 것 — 두 레인이 어긋났다는 유일한 신호가 사라진다.
- **`manager.PluginRefreshResult` doc** — 상태 분기 결과.
- **`manager.Manager` 포트 doc** — 세션 수명주기와 오케스트레이션의 주인이고 각 메서드의 AC 매핑. API 가
  기대하는 동작의 근거가 여기 있다.
- **`manager.Manager` 의 추가 포트 doc** — 레인·작업·질문·중간 전달·도구 승인 포트의 AC 와 「시작하지 않음」
  계약. 읽기 포트가 세션을 깨운다고 오해하면 라이브러리가 망가진다.

- **`manager.TurnKey` 필드 doc** — 키를 물어 쓴 에이전트가 키를 되읽었는지로 재전송 큐에 들어갔는지 알 수 있다는 것(키를 되읽지 못한 쓰기는 재전송을 다시 큐에 넣을 에이전트에게 갔다). 필드 이름만으로는 「되읽힘」과 「없음」의 차이를 알 수 없다.
- **`manager.TurnRef` doc** — 읽기가 가리키는 턴 하나를 쓰기가 돌려준 영수증 또는 쓰기가 실어온 키로 부르는 두 방법이 있고 영값은 「어느 턴도 아님」을 뜻한다는 것.
- **`manager.CheckTurnKey` doc** — 키를 거부하는 판단이 파드를 깨우기 전에 난다는 순서 계약(파드를 깨운 뒤에 거절하면 이미 비용이 지불된다).
- **`manager.CreateReviewAnswer` doc** — 한 사람의 요청을 태스크의 다음 턴으로 저장하지만 태스크 필드를 쓰지 않고 세션의 턴도 시작하지 않는다는 것(AC-N10) — 부모가 태스크의 열린 턴을 다음에 읽을 때 발견한다.

### 나머지 파일

- **`control-plane/cmd/control-plane/memory_placement.go`** — `SESSION_HIGH_MEMORY_NODE_SELECTOR` 와
  `SESSION_HIGH_MEMORY_TOLERANCES` 가 읽는 env 형식(쉼표 구분 `key=value`, kubectl 표기의 taint)과 빈 값이
  「무설정」이라는 뜻. 매니페스트과 코드 어디에도 형식이 적혀 있지 않다.
- **`control-plane/internal/session/memory_test.go`** — `TestValidMemoryMultiplier` 의 doc 은 이 등급
  목록이 **create·restore 경로 전체의 검증 기준**이라 「이 목록이 그대로 허용값 목록의 전부」라는
  사실(등급이 여섯 개 사이라면 그 사이도 밖도 거부된다)을 말하고, `TestSetMemoryTier` 의 doc 은
  **등급 1 이 저장 값 0(생략)으로 접힌다**는 계약을 말한다 — 테스트 이름만으로는 그 매핑이 보이지 않는다.

### `.github/workflows/test.yml` (L 62줄 — 전량 유지)

이 파일은 `.github/workflows/` 축의 한 덩어리다. 주석 16개 묶음에 **필요성 시험**을 걸었다 —
「이 주석을 지우면, 이 워크플로를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을
확인하는 데 상당한 비용을 치르는가?」. 답이 「예」인 묶음만 남겼다.

- **파일 머리말** — 이 워크플로가 **pr.yml 에서만 불린다**(트리거와 단일 필수 체크 `pr-gate` 가 pr.yml 에
  있다) · **kind e2e 를 e2e.yml 에 떼어 낸 이유**(그 경로를 충실도 스크립트가 스캔하므로 한 파일에
  합칠 수 없다) · **이 잡이 `image` 를 기다리지 않는 이유**(PR 이 열리자마자 돈다) · **`sha` 입력이 PR
  head SHA 여야 하는 이유**(기본 체크아웃은 `refs/pull/N/merge` 라 엉뚱한 커밋을 검사한다 — 이미지
  태그와 같은 커밋을 봐야 한다). 어느 하나도 워크플로 파일에서는 복원되지 않는다.
- **`static-gates` 잡 머리말** — 도구 없이 도는 게이트를 **한 잡에 모은 이유**(각각 수 초짜리라 잡
  넷을 띄우는 러너 기동 비용이 작업보다 비싸다)와 **한 게이트가 실패해도 나머지가 판정을 내도록
  뒤 스텝을 `!cancelled()` 로 두는 이유**.
- **e2e 충실도 허용목록 스텝** — 게이트가 보는 불변식(모든 seam 이 등재되거나 비-seam·미해소 위반으로
  회계된다)과 **상한이 줄어들 수만 있다는 방향**(승인되지 않은 web 네트워크 인터셉트는 늘지 않는다).
- **렌더 충실도 스텝** — 이 게이트가 e2e 충실도와 **다른 무엇을 보는지**(화면이 목업과 맞나)와
  디자인 시스템 원장이 **어디에 있는지**(`web/src/design/README.md` — 처분까지 같이 적는 자리).
- **원장 게이트 스텝** — 이 게이트가 없으면 **이미 판정된 범위에 더해진 주석이 영원히 미판정으로
  남는다**(그게 이 repo 의 원장 문제다).
- **시나리오 ↔ e2e 1:1 스텝** — **클러스터 없이 수 초**라서 이미지 없이 도는 이 잡에 둘 수 있다는 비용
  사실, 그리고 시나리오마다 선언 파일이 정확히 하나가 아니라 **등재된 예외·유예 행**도 있다는 규칙.
- **문서 허브 스텝** — **문서를 더한 PR 이 허브를 고치지 않아 포털에서 사라지는 일을 막는다**는 이유.
- **PRD 모양 스텝** — **PRD 가 덧붙이는 단락으로 다시 불어나는 것을 막는다**는 이유와 이 게이트가 보는
  모양(AC 는 설명·가치·구체화 대상만, AC 하나의 길이 상한, 완료 조건·검증 방법은 짝 테스트 문서에).
- **setup-go 의 `cache-dependency-path`** — 모듈이 레포 루트가 아니라 하위 디렉터리에 있어서 이 키가
  없으면 setup-go 가 go.sum 을 못 찾아 **모듈·빌드 캐시를 통째로 건너뛴다**(vet 이 매번 수십 초).
- **`go vet (e2e build tag)` 스텝** — e2e 스위트가 `e2e` 빌드 태그 뒤에 있어 위 vet 이 컴파일하지 못하고
  **클러스터 e2e 잡만 잡을 수 있는 오류**를 매 PR 에서 잡기 위한 것이다.
- **`integration` 잡 머리말** — 인프로세스 하네스가 API 핸들러를 **메모리 스텁 어댑터 위에 올린다**(외부
  인프라가 없다) · 배포된 kind-SUT 판본은 e2e.yml 에 있고 · **셸 아카이브 왕복은
  `SHELL_ARCHIVE_ENABLED=1` 과 도달 가능한 클러스터가 있어야 돈다**는 조건.
- **`envtest` 잡 머리말** — 실제 apiserver·etcd 충돌 스위트가 **격리된 중첩 모듈**에 있는 이유(그래서 메인
  모듈은 런타임 의존을 얻지 않는다)와 바이너리를 **setup-envtest 가 받는 방식**(`make test-envtest`).
- **`envtest-version` 스텝** — apiserver·etcd 바이너리 버전이 `ENVTEST_K8S_VERSION` 으로 고정되므로
  **그 값을 캐시 키로 삼는 이유**(히트하면 setup-envtest 가 다운로드 없이 경로만 돌려준다).
- **여정 프로토타입 잡 머리말** — 구조는 셀 수 있지만 **「버튼이 실제로 다음 단계로 데려가는가」는 DOM 을
  굴려야만 아는** 이유 · **판정 기준만 있고 집행이 없으면 그 기준은 조용히 썩는다**는 사실 · **공식
  Playwright 이미지를 쓰는 이유**(러너에서 `playwright install --with-deps` 하면 apt 미러가 느려 10분씩
  걸린다 — 태그는 pr.yml 의 changes 잡이 읽어 온 버전).
- **`tools/` 의존성 설치 스텝** — `tools/` 가 **제품 코드가 아니라 문서 게이트 전용 하네스**라서 `web/` 과
  의존성을 나눈다는 사실.
- **`node:test` 러너 스텝** — 실패하면 **어느 규칙의 어느 단계인지 메시지에 나온다**는 사실.

**`.github/workflows/test.yml` 의 파일 내용은 바꾸지 않았다.** 이 저장소 설치의 App 토큰에는
`workflows` 권한이 없어 워크플로 파일을 고치는 push 는 GitHub 가 거부한다(실측 — 토큰 요청이
`the request fits none of this caller's token scopes` 로 거절되고, 쓸 수 있는 스코프는
`contents=write, metadata=read, pull_requests=write` 뿐이다). 필요성 시험의 결과가 **16개 묶음
전부 유지**였기 때문에 워크플로 파일을 건드릴 필요가 없었고, 그래서 이 PR 은 그 파일을 **읽기만**
한다. 제거할 주석이 있었다면 이 행은 권한 선행 조건((라))이 되어 이번 시도의 범위 밖으로 넘어갔어야
했다 — 결과는 유지로 떨어졌으므로 그 조건이 성립하지 않는다.

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**임을 기계로 확인했다 — `git diff -U0` 의 변경 줄 중 주석이 아닌 것이 0건
(`gofmt` 가 `Checkpoint` 구조체 필드 끝 주석의 정렬 열을 다시 맞춘 공백 1줄만 예외). `gofmt -l` 출력
없음, `go build ./...` · `go vet ./...` 통과, `python3 scripts/check_comment_policy.py` rc=0 (R1~R6
위반 0).

## 남는 것

- 이 패스가 가져간 382줄은 원장에서 `완료` 로 올렸다. 판정 범위 전체(원장 L 미판정 417행 · D 6행 ·
  E 47행 중 미판정 잔여)는 여전히 미판정이다 — 정의 「판정 슬라이스」가 정한 400줄 예산이 한 task 의
  상한이라 다음 덩어리는 감지 단계가 새 task로 잇는다.
- 이 PR 은 `control-plane/internal/session/session.go` 를 고치므로 대상 레포 수동 승인 정책
  (`docs/review-policy.md`) MA4(세션 ConfigMap 저장) 대상 경로에 닿는다 — 머지 전에 사람이
  `review/manual-approval` status 를 붙여야 한다.
