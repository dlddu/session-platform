# 2026-12-13 — claude-code 데이터 플레인 에이전트 축

## 이 패스가 맡은 범위

2026-12-13 · rct_20261203-0002 · 모델 `tbm_session-platform-comment-necessity` · 판정 슬라이스(400줄 예산).

L 표면 4행 255줄 = **255줄 판정 — 제거 5 · 유지 250**.

가져온 범위: `data-plane/cmd/agent/` 의 claude-code 계열 4파일 — 승인 데스크(`claude_approvals.go`)·질문 데스크(`claude_questions.go`)·클래드 리퍼(`claude_reaper_linux.go`)·레인 격리 회귀 시험(`claude_lane_isolation_linux_test.go`). 이 4행은 2026-12-13 attempt 의 범위였고, 그 사이 같은 모델의 열린 형제 task 들(`rct_20261130-0001`#396·`rct_20261202-0001`#404·`rct_20261211-0001`#451·`rct_20261115-0002`#522)이 나머지 9행을 자기 계획 대조표의 「닫음」으로 실제 맡았다 — 그 9행은 이 패스에서 빼고 「이번 패스에서 다른 주체에게 넘긴 범위」 절에 인계 근거를 적는다.

예산(400줄)을 255줄로 다 못 채운 사유: 남은 후보 행은 전부 위 형제들이 「닫음」으로 맡은 행이라 이 슬라이스가 가져갈 수 있는 덩어리가 255줄뿐이다(정의 「판정 슬라이스」의 크기 규칙).

## 제거 목록

선언 재진술 — 이름과 시그니처가 이미 말하는 것을 다시 말해, 지워도 판단 비용이 늘지 않는 주석 5줄.

- `data-plane/cmd/agent/claude_approvals.go` — 구조체 필드 `Turn` 의 뜻만 되풀이한 주석(필드 이름이 이미 말한다).
- `data-plane/cmd/agent/claude_approvals.go` — `status` 메서드가 무엇을 돌려주는지만 말하는 주석(호출자는 같은 파일의 핸들러에서 바로 보인다).
- `data-plane/cmd/agent/claude_approvals.go` — `cancel` 메서드의 이름과 bool 반환값을 되풀이한 주석.
- `data-plane/cmd/agent/claude_questions.go` — `status` 메서드가 무엇을 돌려주는지만 말하는 주석.
- `data-plane/cmd/agent/claude_questions.go` — `cancel` 메서드의 이름과 bool 반환값을 되풀이한 주석.

## 유지 목록

남긴 주석은 묶음마다 필요 사유 한 문장을 적는다. 같은 사유를 공유하는 주석은 한 묶음으로 묶었다.

### `data-plane/cmd/agent/claude_approvals.go` (119줄 중 116줄 유지)

- 파일 머리말의 설계 서술 — **필요 사유**: 이 파일이 승인 게이트(`approval_wait.go`)와 어떻게 다른지, 그리고 결정이 어느 세 값(요청 id·인자 해시·에포크)에 묶이는지를 말하지 않으면 코드만 읽고는 결정을 어느 호출에 묶을 수 있는지 알 수 없다.
- 경로·상수·임계값의 계약 — **필요 사유**: 러너가 넘긴 인자를 어디까지 저장해 보여 줄지, 거부가 어떤 조건에서 나는지, 유지 기간이 러너보다 짧은 이유가 무엇인지(러너가 사라진 뒤 남는 요청을 닫는 역할)는 값만으로는 알 수 없다.
- 대시크 상태·에포크·만료의 결정 — **필요 사유**: 복원 뒤 예전 결정을 재사용하지 못하게 하려는 장치이며, 만료 시각을 타이머가 아니라 호출한 쪽의 시계로 읽는 이유가 있다 — 코드만으로는 읽히지 않는다.
- 재전달 재결합·체크포인트 대기 해제·기한 종료 처리 — **필요 사유**: SDK 가 같은 권한 요청을 다시 보낼 때 결정을 한 번만 물어야 하는 이유와, 체크포인트가 워크로드의 대기 시간 전체를 붙잡지 않게 하는 목적이 코드에는 드러나지 않는다.

### `data-plane/cmd/agent/claude_questions.go` (42줄 중 40줄 유지)

- 파일 머리말의 설계 서술 — **필요 사유**: 질문이 턴과 함께 사라지고 답변이 같은 대화 턴에 닿는다는 점, 그리고 질문 desk 가 승인 desk 와는 다른 경로라는 점이 코드만으로는 드러나지 않는다.
- 라우트·상수·검증의 계약 — **필요 러너의 질문 모양을 플랫폼이 직접 지킨 이유(러너를 믿지 않는다)와, 옵션 개수·질문 개수의 경계를 어디서 정하는지가 코드만으로는 읽히지 않는다.
- 대기·취소·포기 수명주기 — **필요 사유**: 질문이 턴의 끝, 체크포인트, 러너의 포기에 의해 닫히는 경로와, 그 경로에서 세션 기록에 무엇이 남는지가 코드만으로는 읽히지 않는다.
- 자체 출처 판정과 경로 등록 — **필요 사유**: 모델이 셸 명령으로 자기 질문에 답하지 못하게 하는 경계(팟에서 오는 요청을 거부하는 이유)가 코드만으로는 드러나지 않는다.

### `data-plane/cmd/agent/claude_reaper_linux.go` (44줄 전량 유지)

- **필요 사유**: 호출 단위 소유권을 만들기 위해 왜 헬퍼 프로세스가 필요한지(한 실행기가 두 레인을 함께 돌릴 때 정리 경로가 섞이면 안 되는 이유), 시그널이 정리로 이어지는 방식, 프로세스 그룹 종료 순서가 코드만으로는 드러나지 않는다.

### `data-plane/cmd/agent/claude_lane_isolation_linux_test.go` (50줄 전량 유지)

- **필요 사유**: 두 레인을 동시에 굴리는 픽스처의 구조와, 형제 레인의 정리가 이 레인에 닿지 않아야 한다는 회귀의 기준(종료 코드·답변·데 detache 도구 상태)이 무엇인지가 코드만으로는 드러나지 않는다.


## 이번 패스에서 다른 주체에게 넘긴 범위

2026-12-13 attempt 의 13행 중 9행은 그 사이 열린 형제 task 가 자기 계획 대조표의 「닫음」으로 실제 맡았다 — 그래서 이 패스에서 빼고(같은 원장 행을 두 사람이 고치지 않는다), 각 형제에게 인계한다.

| 행 | 범위 | 인계 주체 | 근거 |
|---|---|---|---|
| L | `data-plane/cmd/agent/claude_otel.go` 21줄 | `rct_20261130-0001` (planned · PR #396) | 형제 계획 대조표의 「닫음」 행 — 그 PR head 원장이 이 행을 `완료` 로 갖고 있다 |
| L | `data-plane/cmd/agent/claude_subscription.go` 18줄 | `rct_20261130-0001` (planned · PR #396) | 같은 근거 |
| L | `data-plane/cmd/agent/prompt_harness_guard_test.go` 13줄 | `rct_20261130-0001` (planned · PR #396) | 같은 근거 |
| L | `data-plane/cmd/agent/scrollback_mirror.go` 34줄 | `rct_20261130-0001` (planned · PR #396) | 같은 근거 |
| L | `data-plane/cmd/agent/scrollback_mirror_test.go` 22줄 | `rct_20261130-0001` (planned · PR #396) | 같은 근거 |
| L | `data-plane/cmd/agent/claude_run_deadline_test.go` 27줄 | `rct_20261202-0001` (planned · PR #404) | 형제 계획의 「범위」에 이 행이 든다 — 그 PR head 원장이 이 행을 `완료` 로 갖고 있다 |
| L | `data-plane/cmd/agent/claude_otel_test.go` 1줄 | `rct_20261202-0001` (planned · PR #404) | 같은 근거 |
| E | `data-plane/cmd/agent/prompt_harness_guard_test.go` 9줄 | `rct_20261211-0001` (planned · PR #451) | 형제 계획의 「범위 — 원장 E 표면 4행 / 14줄」에 이 행이 든다 |
| E | `data-plane/cmd/agent/scrollback_mirror_test.go` 2줄 | `rct_20261211-0001` (planned · PR #451) | 같은 근거 |

`claude_otel.go` 는 main 진행(#544)이 붙인 2줄 때문에 main 이 이미 그 행을 21줄 `c9ee725fbb9d` · `—` 로 되돌린 상태였고, 열린 PR #396 이 그 파일을 실제로 고치므로 덩어리 규칙대로 이 패스에서 뺀다.
