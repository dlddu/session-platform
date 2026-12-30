# 세션 작업 부모 장부·스케줄러 회차 중계·잔여 pod 판정 축 주석 필요성 판정 (2026-12-30)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 L 표 8행 · **289줄**
을 필요성 시험으로 닫았다 — **제거 14줄 · 유지 275줄**.

범위는 **세션 작업 부모 장부 · 스케줄러 회차 중계 · 잔여 pod 판정 · 스크롤백 미러 · 세션 MCP push 축**이다.

- `control-plane/internal/service/leftover_archive_test.go` (13줄)
- `control-plane/internal/service/stale_pod.go` (65줄)
- `data-plane/cmd/agent/manager_monitor_claude_stream.go` (20줄)
- `data-plane/cmd/agent/prompt_harness_guard_test.go` (13줄)
- `data-plane/cmd/agent/scheduler_round_relay.go` (28줄)
- `data-plane/cmd/agent/scrollback_mirror_test.go` (22줄)
- `data-plane/cmd/agent/session_mcp_git_push.go` (39줄)
- `data-plane/cmd/agent/session_work_parent.go` (75줄)

같은 모델의 열린 형제 task 들의 준비된 PR 과 대상 레포의 열린 PR 137건의 변경 파일 목록, 그리고 각
PR head 의 원장 행 판정 칸을 전수 대조했다 — 이 8행의 파일을 건드리는 열린 PR 은 없고, 이 8행을
`완료` 로 전이시키는 PR 도 없다(교집합 0). 원장 435행 가운데 미판정 L 행 전체가 17,755줄였고,
그중 어느 열린 PR 도 손대지 않는 몫은 이 289줄뿐이었다(나머지는 열린 PR 이 파일을 실제로 건드린다).

## 제거 14줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `control-plane/internal/service/leftover_archive_test.go` `TestQuarantineLeftoverPodProvesTheObject` 안의 단언 위 주석 1줄 | 「The session's own archive key must not be what the quarantine wrote」 — 단언이 보장하는 것을 되풀이한 문장 | ① 같은 블록의 단언과 실패 문구 `quarantine wrote the session's archive key %q — a stale pod would overwrite the session's archive` — 그 문구가 「격리가 세션의 아카이브 키에 쓰면 안 된다」를 그대로 말한다 |
| 같은 파일 `refuses when the object is absent` 서브테스트의 준비 위 주석 1줄 | 「Nothing seeded: the strategy reported a ref the store has no object for」 — 서브테스트 이름이 말하는 상황의 되풀이 | ① 서브테스트 이름 `refuses when the object is absent` 와 그 안의 단언 문구 `an unverified quarantine must not license a delete` — 「객체가 없는 경우를 거절한다」는 사실이 두 곳에 이미 있다 |
| `control-plane/internal/service/stale_pod.go` `KindCurrent` 앞 주석 1줄 | 「KindCurrent: a record names this pod. Nothing to do.」 — 분류 결과의 이름을 옮긴 선언 재진술 | ① 같은 파일 `classify` 의 스위치가 `recordNamesPod` 분기를 `KindCurrent` 로 돌려주는 코드 — 「기록이 이 파드를 가리키면 current」라는 대응은 조건식에서 읽힌다 |
| 같은 파일 `KindTerminating` 앞 주석 1줄 | 「KindTerminating: the apiserver already accepted a delete for this pod.」 — 같은 종류의 재진술 | ① 같은 파일의 분류 코드가 파드의 삭제 타임스탬프로 이 종류를 정하는 코드 — 「삭제를 이미 받은 파드」라는 대응은 조건식에서 읽힌다 |
| 같은 파일 `Leftover` 구조체의 필드 위 주석 2줄 | 「RecordState is the stored session's state, or empty when no record exists. RecordPods is what the record names as the session's pods.」 — 필드 이름과 타입을 옮긴 선언 재진술 | ① 같은 구조체의 필드 선언 `RecordState string` · `RecordPods []string` — 두 필드가 무엇을 담는지는 선언에 있다 |
| 같은 파일 `workloadPodLister` 앞 주석 1줄 | 「workloadPodLister is the slice of the orchestrator a sweep needs.」 — 인터페이스 이름과 쓰이는 곳을 옮긴 재진술 | ① 같은 파일의 스캐너가 이 인터페이스를 받는 필드와 `control-plane/internal/adapter/k8s` 구현체 — 무엇을 담는지는 타입 이름과 구현에 있다 |
| 같은 파일 `WithCensusMetrics` doc 의 둘째 문장 1줄 | 「It returns the scanner so a caller can wire it inline.」 — 시그니처가 말하는 반환값의 재진술 | ① 같은 함수 시그니처 `func (s *LeftoverPodScanner) WithCensusMetrics(...) *LeftoverPodScanner` — 스캐너를 돌려주라는 사실은 타입에 있다 |
| `data-plane/cmd/agent/session_mcp_git_push.go` `errPushRejected` 앞 주석 1줄 | 「errPushRejected marks a push the remote refused as not a fast-forward.」 — 오류 이름과 오류 문구가 말하는 사실의 재진술 | ① 이 오류를 만드는 지점의 메시지 `push rejected: not a fast-forward` — fast-forward 가 아니라는 사실이 문구에 있다 |
| `data-plane/cmd/agent/session_work_parent.go` `taskBook` 앞 주석 1줄 | 「taskBook is one task's bookkeeping as the storage holds it.」 — 타입 이름을 옮긴 선언 재진술 | ① 같은 타입의 필드 `stage, owner, sessions, details string` — 저장되는 네 가지가 무엇인지는 선언에 있다 |
| 같은 파일 `readTaskBook` 앞 주석 1줄 | 「readTaskBook answers one task's bookkeeping.」 — 함수 이름과 반환값을 옮긴 재진술 | ① 같은 함수의 본문 — `sp_work_task_book` 을 읽어 `taskBook` 을 채우는 코드가 그대로 말한다 |
| 같은 파일 `turnOfOriginSource` 앞 주석 1줄 | 「turnOfOriginSource finds the turn one outside id already became.」 — 함수 이름과 반환값을 옮긴 재진술 | ① 같은 함수의 본문 — 외부 id 로 턴을 찾는 SQL 이 그대로 말한다 |
| 같은 파일 `workTaskVersionOf` 앞 주석 2줄 | 「workTaskVersionOf reports a task's current version and whether the work records own it at all.」 — 함수 이름과 시그니처를 옮긴 재진술 | ① 같은 함수의 시그니처 `(int64, bool, error)` 와 본문의 조회 — 버전과 소유 여부를 돌려주는 사실은 타입에 있다 |

## 유지 275줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다.

### `control-plane/internal/service/leftover_archive_test.go` (13줄)

| 위치 | 왜 남나 |
| --- | --- |
| `quarantineRef` 헬퍼 doc 2줄 | 스텁 전략이 보고한 격리 참조를 테스트가 객체 저장소 시점에 심어야 격리가 「객체가 있다」로 인정된다 — 헬퍼 이름만으로는 그 심는 자리가 왜 필요한지 안 보인다 |
| `seedQuarantine` doc 2줄 | 심는 방식이 실제 업로드와 같아야 저장소 확인이 통과한다 — 코드에는 「심는다」만 있고 그 모양이 계약이라는 사실은 없다 |
| `leftoverSession` doc 2줄 | 스냅샷을 찍어야 기록이 어떤 파드도 가리키지 않아 파드가 잔여로 남는다 — 이 테스트가 만드는 상황 자체가 코드만으로는 복원되지 않는다 |
| `TestQuarantineLeftoverPodProvesTheObject` doc 4줄 | 격리가 세션 키가 아니라 파드 키로 가야 나중 삭제가 손실 없이 된다는 불변식 — 코드에는 호출과 단언만 있고 무엇을 증명하는지가 없다 |

### `control-plane/internal/service/stale_pod.go` (65줄)

| 위치 | 왜 남나 |
| --- | --- |
| `LeftoverKind` doc 6줄 | 판단이 기록에 이미 적힌 것만 읽는 기계적 판정이라는 사실이 곧 안전장치다 — 소유를 추측하는 쓸기는 살아 있는 세션의 파드를 지우게 된다 |
| `KindSuperseded` 앞 3줄 | 복원이 새 파드를 띄우고 이전 파드를 남긴 상황이 여기 분류된다 — 이름에서 그 상황이 드러나지 않는다 |
| `KindReclaimable` 앞 3줄 | 세션은 스냅샷됐는데 기록이 파드를 하나도 못 가리키는 상태가 「꺼졌다고 본다」의 기준이다 — 코드에는 조건식만 있다 |
| `KindUnrecorded` 앞 4줄 | 기록이 아예 없어 보관할 것도 없고 무엇을 하던 건지 알 수도 없다는 사실이라 심지어 스스로 지워지지 않는다 |
| `KindProtected` 앞 2줄 | 관리자 레인처럼 판정에서 빼야 하는 파드가 있다는 사실 — 예외가 무엇인지 코드 한 줄로는 드러나지 않는다 |
| `KindSettling` 앞 3줄 | 새 파드와 방치된 파드는 나이 말고는 구별되지 않으므로 시간이 유일한 구분자다 |
| `Leftover` doc 2줄 | 판정 근거 레코드를 함께 담아야 보고가 두 번째 조회 없이 「왜」를 말할 수 있다 |
| `Swept` doc 5줄 | 기계적 쓸어가 손댈 수 있는 종류가 두 가지뿐이고 `KindUnrecorded` 는 기록이 아무것도 말하지 않으므로 남긴다는 안전 규칙 |
| `LeftoverPodScanner` doc 5줄 | 분류는 읽기만 하고 행동은 `WithSweep` 이 켜야 한다는 분리 — 이 켜짐이 없으면 쓸기가 아예 돌지 않는다 |
| `NewLeftoverPodScanner` doc 3줄 | `grace` 가 뜻하는 것(기록과 클러스터가 얼마나 다르면 잔여인가)과 `now`·`log` 의 nil 기본값이 코드에 없다 |
| `Run` doc 1줄 | exported 메서드의 Go 관례 doc |
| `ScanOnce` doc 6줄 | 읽기가 실패하면 빈 결과로 보지 않고 스캔을 중단한다 — 빈 결과로 보면 모든 파드가 미기록으로 보이고, 모든 잔여가 이미 사라진 것으로 보인다 |
| 로그로만 보내는 식별자 2줄 | 식별자를 지표 라벨에 넣으면 라벨이 무한히 늘어난다 — observability 패키지가 그 이유를 설명한다 |
| `classify` doc 2줄 | 검사 순서가 안전 순서다 — 남겨 둘 이유를 판단할 이유보다 먼저 settle한다 |
| 관리자 레인·미상 workload type 3줄 | 관리자 레인은 다른 세션의 감독자라 회수하면 감독자가 사라지고, 종류를 말하지 못하는 파드는 무엇을 붙들고 있는지 쓸기가 알 수 없다 |
| create 는 파드가 답한 뒤에야 기록을 쓴다 1줄 | 기록이 아직 없는 create 중의 파드는 미기록으로 보인다 — 그래서 이 분기가 존재한다 |
| 스냅샷 진행 중 트랜잭션 10줄 | 그 트랜잭션은 아카이브 대상 파드에 대해서만 말하고 옆 파드에 대해 아무것도 말하지 않는다 — 「트랜잭션 있음」을 정착으로 읽으면 그 세션의 다른 파드가 영원히 가려진다 |
| 나이가 유일한 구분자 3줄 | 프로비저닝 직후의 파드는 방치된 것과 구별되지 않는다 — young 한 불일치는 아직 판정이 아니다 |

### `data-plane/cmd/agent/manager_monitor_claude_stream.go` (20줄)

| 위치 | 왜 남나 |
| --- | --- |
| `claudeMonitorProjector` doc 5줄 | Codex 프로젝터가 하는 것과 다른 일(도구 호출 표시·이벤트 기록·워커 영수증)이 여기만 한다 — 영수증이 없으면 모니터는 일을 넘겨 놓고 결과를 받지 못한다 |
| `calls` 필드 위 1줄 | 이 턴의 아직 결과를 기다리는 도구 호출만 모인다는 사실이 필드 이름만으로는 안 보인다 |
| `claudeMessageRecord` doc 3줄 | `ToolUseResult` 는 CLI 가 모델용으로 줄이기 전의 도구 결과여야 영수증을 읽을 수 있다 |
| 프로토콜 줄 1줄 | 대화 줄이 아니라 플랫폼 줄이라는 구분이 코드에 없다 |
| 이미 스트림으로 나간 텍스트 1줄 | 그 텍스트는 이미 대화로 흘러나갔으므로 다시 넣지 않는다 |
| 이름과 상태만 2줄 | 오류의 본문이 호출을 인용할 수 있어 본문을 실으면 호출이 그대로 노출된다 |
| `item` doc 1줄 | 워커 영수증을 읽는 모양으로 만들어야 한다 — 모양이 맞지 않으면 영수증을 읽을 수 없다 |
| `claudeToolResult` doc 6줄 | CLI 는 임베드 자원을 텍스트로 펴고 라벨을 붙인다 — 그 라벨을 떼어내야 K3s MCP 세션 페이지가 자원으로 다시 읽힌다 |

### `data-plane/cmd/agent/prompt_harness_guard_test.go` (13줄)

| 위치 | 왜 남나 |
| --- | --- |
| 파일 목적 7줄 | AC-A5(플랫폼은 모델 입력에 아무것도 쓰지 않는다)를 지키는 마지막 관문이며, 여기서 걸리면 AC 를 먼저 고쳐야 할 변경이라는 사실이 있다 |
| claude-code 시스템 프롬프트 1줄 | 그 프롬프트는 CLI 자체의 프리셋이지 플랫폼이 넣은 것이 아니다 — 빼야 할 대상이 아니라는 사실 |
| 도구 정의의 경계 5줄 | 도구 설명이 언제 쓰라 쓰지 말라까지 말하면 지시문이 된다 — 금지된 문형 목록이 그 경계다 |

### `data-plane/cmd/agent/scheduler_round_relay.go` (28줄)

| 위치 | 왜 남나 |
| --- | --- |
| 파일 머리말 10줄 | 사이드카는 루프백만 열고 에이전트만 파드 네트워크에 있어 우회 경로가 필요하고, work 읽기와 달리 이 경로는 스케줄을 켜고 끄는 능동 경로다 — 회차 첫 pass 는 스케줄러의 tick 이 큐에 넣는다 |
| `agentWorkMonitorRoundPath` doc 5줄 | 경로가 모니터 경로 밑에 있는 이유와, 같은 대상을 말하는 짝(컨트롤 평면 `WorkMonitorRound`·`SetWorkMonitorRound`)이 동기화 대상이라는 사실 |
| `schedulerRoundURLFor` doc 4줄 | 레인 주소가 MCP 경로 뒤에 레인 이름을 갖기 때문에 접미사를 잘라서는 안 되고 경로를 치환해야 한다 |
| `serveAgentMonitorRound` doc 5줄 | 스케줄러가 한 번도 없었던 워크로드와 멈춘 회차는 다른 답이다 — 501 과 「off」 를 같게 보면 아무것도 하지 못하는 스위치를 건네게 된다 |
| 400·409 통과 3줄 | 호출자가 다르게 대처하는 두 답이므로 한 실패로 합치지 않는다 |

### `data-plane/cmd/agent/scrollback_mirror_test.go` (22줄)

| 위치 | 왜 남나 |
| --- | --- |
| `newMirroredClaudeServer` doc 4줄 | 같은 상태 디렉터리에 두 번 호출하는 것은 한 파드의 두 컨테이너다 — 이 테스트가 재시작을 재현하는 방식 |
| OOM 재시작 사고 6줄 | 2026-12-04 관측 — 새 프로세스가 빈 스크롤백으로 시작하고 턴 번호를 1부터 다시 매겨, 커서를 가진 읽는 쪽이 다음 턴을 보지 못했다 |
| 복구 뒤 재시작 3줄 | 복구가 미러를 다시 쓰고 재시작이 그 이어받은다 — 사고의 실제 순서 |
| 턴 도중 죽은 컨테이너 4줄 | 아무도 다시 실행하지 않는 열린 턴을 재시작이 취소로 닫고 다음 턴 번호를 이어간다 |
| 신뢰할 수 없는 미러 2줄 | 미러를 못 믿으면 미러가 없던 때처럼 빈 상태로 시작한다 |
| 기록 못 한 쓰기 3줄 | 미러를 잃으면 읽은 바이트가 없는 사본을 이어갈 수 없다 — 스크롤백 자체는 계속 간다 |

### `data-plane/cmd/agent/session_mcp_git_push.go` (39줄)

| 위치 | 왜 남나 |
| --- | --- |
| 파일 머리말 15줄 | 워크로드 파드는 egress 가 없어 공유 볼륨의 클론은 이 도구로만 나갈 수 있고, 클론은 에이전트 소유라 그 설정 그대로 push 하면 실행된다 — 스크래치 bare 저장소를 거쳐야 하는 이유가 여기 있다 |
| `pushTimeout` doc 2줄 | 복제와 push 를 함께 5분으로 묶는 이유(클론과 같은 예산)가 코드에 없다 |
| `clonePathBase` doc 1줄 | 클론 경로에는 요청 id 만 들어간다 — 다른 것이 들어갈 여지를 남기지 않는 규칙 |
| `pushBranchPattern` doc 2줄 | git 의 ref-name 규칙의 보수적 부분집합을 여기서 막아 잘못된 이름이 허용 목록이나 토큰 발급에 닿지 않게 한다 |
| `pushRequest` doc 2줄 | `env` 에는 범위가 좁힌 인증 헤더만 담고 그 밖에 비밀은 없다 |
| 익명 fallback 없음 1줄 | 익명 push 는 성공할 수 없다 — 클론과 달리 여기의 fallback 이 없는 이유 |
| `resolveClonePath` doc 4줄 | 이 컨테이너가 만든 디렉터리(심볼릭 링크가 아니고 진짜 `.git` 가 있는 것)만 받아야 한다 — 에이전트가 심볼릭 링크로 다른 곳을 가리킬 수 있다 |
| `readCloneOrigin` doc 3줄 | `--file` 은 include 를 따라가지 않아서 에이전트가 config 에 써 넣은 것이 실행되지 않는다 |
| `pushGitEnv` doc 2줄 | 명령줄과 스크래치 저장소 외의 설정 출처를 모두 막고 모든 프롬프트를 끈다 |
| `pushRepository` doc 2줄 | 테스트가 갈아끼우는 seam 과 스크래치 저장소를 거치는 이유가 파일 머리말에 있다 |
| EFS uid 50000 4줄 | 클론은 다른 uid 의 소유라 `upload-pack` 에 `safe.directory` 가 필요하고, git 가 로컬 전송에서 `-c` 를 버리니 `--upload-pack` 으로 실어야 한다 — 2026-10-25 환경 관측과 수용한 위험 |
| refspec 에 `+` 없음 1줄 | fast-forward 가 아니면 거절하고 강제하지 않는다 |

### `data-plane/cmd/agent/session_work_parent.go` (75줄)

| 위치 | 왜 남나 |
| --- | --- |
| 파일 머리말 9줄 | 승인 범위·세션 관계와 커서·보존 상태·취소 기록 같은 부모 장부는 작업과 턴에 실리지 않고 `sp_work_task_book` 에 따로 사는 이유가 있다 — 작업을 지워도 장부는 남고 읽히되 더 이상 쓰이지 않는다 |
| `workLegacyInput` doc 3줄 | 필드를 일부만 바꾸는 갱신은 두 부모가 서로의 일을 잃는 길이라 전체를 갈아끼운다 |
| `workLegacyRecord` doc 3줄 | 읽는 쪽은 입력에 「누구의 것인가·아직 작업인가」 사실을 얹어 받는다 |
| `TaskVersion` 필드 doc 4줄 | 0 은 이 행을 소유한 작업이 없어져 장부만 남았다는 뜻이다 — 읽는 부모가 알아야 하는 사실 |
| `BookVersion` 필드 doc 5줄 | 이 레인의 CAS 값이라 두 부모가 같은 기록을 동시에 갈아끼울 수 없고, 커서만 전진해도 선택지가 무효화되지 않는다 |
| `taskBookGetTool`·`taskBookPutTool` doc 6줄 | 장부는 잔여물이 아니라 원장도 못 본 작업에도 쓰는 기록이라 이관을 넘어 살아 있고, 퇴역된 이름으로 부르면 이 이름이 답한다 |
| `workLegacyGetTool`·`workLegacyPutTool` doc 3줄 | 퇴역된 이름은 아직 그 이름을 부르는 부모에게 어느 호출이 대신하는지 알려 주기 위해 남는다 |
| `readWorkLegacy` doc 5줄 | 장부가 없는 새 작업을 `not_found` 로 말하면 부모가 버그를 찾으러 헤맨다 |
| `putWorkLegacy` doc 2줄 | 작업 버전 아래에서 장부 전체를 갈아끼운다 |
| `not_found` 구분 2줄 | 「그런 작업이 없다」와 「삭제돼서 장부만 남았다」를 구분하는 편이 더 쓸모롭다 |
| 전체 교체 2줄 | 이 쓰기는 기록 전체를 갈아끼우므로 진 쪽은 `task_get` 의 카운터만이 아니라 기록을 다시 읽어야 한다 |
| 장부는 별개 기록 3줄 | 「장부가 있다」와 「원장에서 왔다」는 다른 사실이라 여기서 만들어진 작업에도 부모가 승인 범위를 기록한다 |
| `updated_at` 과 `version` 2줄 | 장부가 옮겨졌으니 작업의 `updated_at` 은 움직이고 `version` 은 의도적으로 움직이지 않는다 |
| `workTableExists` doc 3줄 | 스키마 단계가 먼저 물어보고 바꾸기 때문에 이미 그 단계를 지난 데이터베이스에서도 돌게 한다 |
| `taskCameFromLedger` doc 4줄 | 「장부가 있다」와 일부러 다르다 — 여기서 만들어진 작업에도 부모가 장부를 쓴다 |
| `workOriginLedger` doc 2줄 | 여기서 쓰인 것 말고 가능한 출처는 이 슬롯의 원장 하나뿐이다 |
| `turnOrigin` doc 6줄 | `origin`·`source_id`·`author` 의 역할이 갈린다 — 재시도 시 멱등성 키와 사람이 보는 표시가 다르다 |
| `workTurnOrigin` 상수들 doc 8줄 | 검토 답변 경로가 쓰던 옛 앱 요청 행을 검토 답변으로 부르면 무슨 일이 있었는지가 다시 쓰여진다 |
| `workTurnOriginExported` doc 3줄 | 롤백 내보내기가 만든 복구 경로이지 출처가 아니므로 사람이 보는 출처로 표시하지 않는다 |
| `workPersonOriginsSQL` doc 4줄 | 이름 바꾸기 전에 저장된 행까지 세어야 업그레이드 전에 한 답도 누락으로 읽히지 않고, 답한 검토를 닫지 않는다 |

## 판단이 갈린 것

- **`stale_pod.go` 의 종류 표에서 두 줄만 걷었다.** `KindCurrent` 과 `KindTerminating` 은 이름이
  옮긴 문장이라 지웠고, 나머지 다섯 종류의 설명은 이름에서 드러나지 않는 판정 기준(어떤 기록 상태가
  어떤 종류인지, 왜 그 종류가 안전한지)을 담고 있어 남겼다. 이름만 보고 어느 조건인지 알아낼 수 없는
  것은 종류 쪽이고, 조건은 코드가 말한다는 판단이다.
- **`session_work_parent.go` 의 함수 doc 여섯 줄을 걷었다.** `taskBook` · `readTaskBook` ·
  `turnOfOriginSource` · `workTaskVersionOf` 는 이름과 시그니처가 이미 말하는 사실만 옮겨 적은
  것이었다. 반면 `workLegacyRecord` 는 「읽는 쪽이 무엇을 받나」를 말하므로 남겼다.
- **`git_push.go` 의 `errPushRejected` 앞 주석을 걷었다.** 같은 사실(거절이 fast-forward 가
  아니라는 것)을 오류 문구가 이미 말하고 있었다.

## 코드 동작은 변하지 않았다

비-주석·비-공백 줄이 판정 전후 **바이트 동일**이다. 제거한 것은 주석 줄 14줄뿐이고 실행 경로에
손대지 않았다. 네 개의 코드 파일에서 주석만 줄었고 테스트 본문과 단언은 그대로다.

## 남는 것

**이 슬라이스 밖이다.** 원장 L 표면의 미판정 잔여(나머지 행)과 D 표면 2행·E 표면 40행은 같은
모델의 다음 판정 슬라이스가 definition 「판정 슬라이스」의 크기 규칙(400줄)을 그대로 이어받는다.
여기서 289줄을 가져긴 뒤 남은 미점유 몫이 289줄뿐이었던 이유는, 미판정 L 행 가운데 어느 열린 PR 도
파일을 건드리지 않는 행이 이것들뿐이었기 때문이다 — 남은 행은 열린 형제 task 의 PR 이 이미 원장에서
`완료` 로 전이시키거나 같은 파일을 고치고 있다.
