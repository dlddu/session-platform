# 세션 도메인 슬라이스 — 세션·관리자 계층과 그 주변 (2026-12-10)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **382줄**을 가져왔다 —
`control-plane/internal/session/session.go` · `control-plane/internal/session/manager.go` ·
`control-plane/cmd/control-plane/memory_placement.go` ·
`control-plane/internal/adapter/agent/auto_archive.go` ·
`control-plane/internal/adapter/checkpointstore/auto_archive_test.go` ·
`control-plane/internal/adapter/k8s/shell_security.go` ·
`control-plane/internal/service/create_detached_test.go` ·
`control-plane/internal/service/recover_test.go` ·
`control-plane/internal/session/lane_test.go` ·
`control-plane/internal/session/memory_test.go` ·
`control-plane/internal/session/questions.go` ·
`control-plane/internal/session/turn_public_event_test.go`.

**382줄 판정 — 제거 4 · 유지 378.**

원장 표면은 L 과 E 두 장이다 — L 표의 `control-plane/internal/session/session.go` 행은
`control-plane/internal/session/manager.go` 와 **한 행**으로 묶여 있고(원장 범위 불변식: 판정 대상
파일은 정확히 한 행에 속한다), E 표에는 `session.go` 한 행만 있다. 이 묶음은 쪼갤 수 없다 —
두 파일을 함께 판정했다.

## 걷은 것 — 4줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `session.State.Valid` 의 doc | 「Valid reports whether s is a known state.」 | **선언 재진술** — 시그니처가 말하는 것을 그대로 옮겨 적었을 뿐이다. 정책 「유지 대상」 2번의 「그 1줄이 시그니처를 그대로 옮겨 적기만 하면 관례를 채우는 것이 아니라 선언을 되풀이하는 것이므로 제거 후보다」에 해당한다. 제거 |
| `session.Session.IdleFor` 의 doc | 「IdleFor returns how long the session has been without a read/write as of now.」 | **선언 재진술** — 기준점(`now` 인자)과 기준값(`LastAccess` — 그 필드의 doc이 「last read/write」 라고 이미 말한다)이 둘 다 시그니처에 있다. 제거 |
| `session.Checkpoint` 의 `SizeBytes` 필드 끝 주석 | 「checkpoint image size」 | **선언 재진술** — 필드 이름과 json 태그(`sizeBytes`)가 같은 말을 한다. 제거 |
| `session.Checkpoint` 의 `CreatedAt` 필드 끝 주석 | 「when the snapshot was taken」 | **선언 재진술** — 필드 이름과 json 태그(`createdAt`)가 같은 말을 한다. 제거 |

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

### 나머지 파일

- **`control-plane/cmd/control-plane/memory_placement.go`** — `SESSION_HIGH_MEMORY_NODE_SELECTOR` 와
  `SESSION_HIGH_MEMORY_TOLERATIONS` 가 읽는 env 형식(쉼표 구분 `key=value`, kubectl 표기의 taint)과 빈 값이
  「무설정」이라는 뜻. 매니페스트와 코드 어디에도 형식이 적혀 있지 않다.
- **`control-plane/internal/adapter/agent/auto_archive.go`** — 자동 아카이브의 agent 라우트 경로가 data-plane 짝과
  일치해야 하는 이유(AC-B5), 서명된 헤더와 함께 URL을 주는 이유(만료 전까지 쓸 수 있는 권한), 그리고 커밋된
  스냅샷 뒤 파드가 회수될 때 URL을 걷어내는 이유(회수된 파드가 다시 아카이브를 올리지 않게).
- **`control-plane/internal/adapter/checkpointstore/auto_archive_test.go`** — 캐시가 저장하는 만료가 서명
  자격증명보다 `credentialsExpiryWindow` 만큼 빠르다는 불변식(URL이 자격증명보다 먼저 죽으면 업로드가 403 으로
  죽는다), 그리고 실제 서명(경로 형식 엔드포인트·2시간 유효·체크섬)이 없으면 아카이브 업로드가 맞지 않는다는
  사실.
- **`control-plane/internal/adapter/k8s/shell_security.go`** — 셸 컨테이너가 `session` 계정으로 돌아야
  `id`·prompt·git 이 이름을 쓴다는 것, 임의 명령을 실행하는 워크로드만 격리하되 루트 파일시스템은 쓰기
  가능하게 두는 이유(상태 EmptyDir 이 홈이고 일반 셸 사용이 `/tmp`·`/var/tmp` 에 쓴다), 그리고 상태 EmptyDir
  과 이를 이름 바꾸기로 옮기는 복구가 셸 사용자 그룹 소유여야 복원이 EACCES 로 실패하지 않는다는 것.
- **`control-plane/internal/service/create_detached_test.go`** — 테스트 대역 `ctxHonouringOrchestrator` 가
  진짜 orchestrator 의 `waitReady` 처럼 취소된 context 에 실패하고 파드를 회수한다는 것, 그리고 호출자가
  생성·복원·온디맨드 스냅샷 도중 떠나도 프로비저닝·복원·스트림을 끊지 않고 세션이 store 에 남아 다음 호출이
  `List` 로 찾는다는 계약.
- **`control-plane/internal/service/recover_test.go`** — 메모리 등급이 지워지는 ConfigMap 레코드가 아니라
  manifest 에 산다는 것(그래야 복원 세션이 같은 등급으로 돌아온다), 그리고 복원이 스냅샷과 같으므로 등급을 바꿀
  수 있다는 것.
- **`control-plane/internal/session/lane_test.go`** — 레인 없는 요청은 사람의 채팅이고 레인처럼 보이지 않으면
  거부된다는 것(오타 난 레인이 조용히 채팅을 읽으면 「모니터를 보고 있다」는 착각이 된다 — AC-N11), 그리고
  `IsDefault` 가 빈 레인과 부모 레인의 일치를 요구하는 이유(어긋나면 이전과 다른 경로로 들어간다).
- **`control-plane/internal/session/memory_test.go`** — boolean `doubleMemory` 시대에 쓴 manifest 가 등급 2 로
  복원된다는 호환 사실, 그리고 등급 1 이 생략된 기본값으로 저장된다는 계약.
- **`control-plane/internal/session/questions.go`** — 질문은 data-plane 이 쥐고 컨트롤 플레인은 중계만 한다는
  것(AC-E2), `QuestionOption` 이 모델이 제시한 선택지라는 것(사람이 고른 답이 아니다), `Question` 이
  AskUserQuestion 호출의 질문 하나라는 것, 대기가 중인 호출은 통째로 답해지고 답이 질문 텍스트로 키링된다는 것,
  그리고 `ErrQuestionNotFound` 가 「묻지 않음·이미 답함·턴과 함께 닫힘」 세 상태를 합친다는 것.
- **`control-plane/internal/session/turn_public_event_test.go`** — 파드와 이 모듈 사이의 유일한 매개가 wire
  형태이므로(필드 하나가 다르면 에러가 아니라 0 값으로 도착한다), 아래 바이트가 이 모듈의 구조체가 아니라
  에이전트 자신의 응답이라는 점(그래야 이 모듈이 자기 자신과만 일치한다는 증명이 되지 않는다), 기록되지 않은
  턴과 빈 목록이 합쳐지면 안 된다는 점, 앱으로 나가는 필드 이름이 계약이고 파드가 의도적으로 숨기는 세 가지는
  여기에도 자리가 없어야 한다는 점, 그리고 인자·결과·실패 메시지 칸이 없고 그것을 인코딩된 형태에서 확인하는
  이유(앱이 읽는 것이 그 형태다).

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**임을 기계로 확인했다 — `git diff -U0` 의 변경 줄 중 주석이 아닌 것이 0건(`gofmt` 가
`Checkpoint` 구조체 필드 끝 주석의 정렬 열을 다시 맞춘 공백 1줄만 예외). `gofmt -l control-plane/` 출력
없음, `go build ./...` · `go vet ./...` 통과, `python3 scripts/check_comment_policy.py` rc=0 (R1~R6 위반 0).

## 남는 것

- 이 패스가 가져간 382줄은 원장에서 `완료` 로 올렸다. 판정 범위 전체(원장 318 L 행 + 5 D 행 + 47 E 행 중
  미판정 잔여)는 여전히 미판정이다 — 정의 「판정 슬라이스」가 정한 400줄 예산이 한 task 의 상한이라 다음 덩어리는
  감지 단계가 새 task로 잇는다.
- `.github/workflows/` 네 행은 이 GitHub App 설치 토큰에 `workflows` 권한이 없어 이번 PR 로 push 할 수 없다 —
  저장소 소유자(dlddu)가 권한을 부여해야 판정된다.
