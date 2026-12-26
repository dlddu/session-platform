# 2026-12-24 주석 필요성 판정 패스 — 미점유 7행 슬라이스

## 범위

원장 L 표 7행 / 주석 115줄 (제거 19 · 유지 96).

정의 「판정 슬라이스」 의 400줄 예산 안이다. 미판정 풀 가운데 **열린 형제 task 의 PR 이 원장 행을 `완료` 로 올리지 않고, 그 행의 파일의 주석 줄을 실제로 고치는 열린 PR 도 없는** 몫만 가져왔다.

| 원장 행 | 파일 | 주석 줄(판정 전) | 지문(판정 전) |
| --- | --- | ---: | --- |
| L | `control-plane/internal/adapter/agent/restore_state.go` | 5 | `9dff9b7c3370` |
| L | `control-plane/internal/service/leftover_sweep.go` | 28 | `32a5673c6048` |
| L | `control-plane/internal/service/leftover_sweep_test.go` | 1 | `a4515463ff9c` |
| L | `control-plane/internal/service/shutdown.go` | 9 | `cd97a0c333a7` |
| L | `control-plane/internal/service/shutdown_test.go` | 1 | `a70b6debfdc4` |
| L | `web/src/app/QuestionCard.tsx` | 4 | `d93de329ed37` |
| L | `web/src/app/SessionCard.tsx` · `web/src/app/shell.css` · `web/src/screens/NewSession.tsx` · `web/src/screens/Workspace.tsx` | 67 | `88afba540bc5` |

판정 뒤 두 행의 줄 수·지문이 바뀌었다 — `leftover_sweep.go` 28→27줄(`fdbf328e75a1`), 웹 4파일 행 67→49줄(`fd2a0a6b5bfc`). 원장도 같은 PR 에서 갱신했다.

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `restore_state.go` — `awaitingRestoreStatus` 상수 | 이 값이 data-plane 에이전트의 `/healthz` 가 돌려주는 문자열과 **글자 단위로 같아야** 복원이 끝난 파드를 복구 대기 파드로 잘못 보지 않는다 — 한쪽만 고치면 두 계층이 조용히 갈라져 어느 쪽도 빌드를 막지 않는다. |
| 2 | `restore_state.go` — `AwaitingRestore` doc | 「이 빌드가 모르는 응답」과 「읽을 수 없는 응답」이 **다른 결과**(아니오·오류)라서, 응답 문자열을 그대로 비교하면 모르는 값이 조용히 「아니오」가 된다 — 그 경계를 모르면 복구 대기 판정이 조용히 틀린다. |
| 3 | `leftover_sweep.go` — `BackupNotNeeded` 분기 주석 | 에이전트가 복구 대기 중이면 **보유한 세션 상태가 없고 체크포인트 요청도 거절한다** — 그래서 체크포인트를 요구하면 파드가 영원히 남는다. 이 사실은 에이전트 프로토콜에 흩어져 있어 코드만으로는 알 수 없다. |
| 4 | `leftover_sweep.go` — `BackupQuarantine` 분기 주석 | 상태를 **자기 키로 먼저 격리**해야 세션이 이미 옮겨 간 뒤의 파드가 그 상태를 덮어쓰지 않는다 — 격리와 삭제를 같은 자리로 합치면 살아 있는 세션의 아카이브가 지워진다. |
| 5 | `leftover_sweep.go` — `LeftoverReclaim.Ref` · `.Outcome` doc | 격리 객체가 **언제** 존재하고 삭제 결과가 **드라이런에서 비는지**가 결과 칸의 뜻이다 — 비어 있음과 실패를 구분하지 않으면 사용자가 아무 일도 일어나지 않은 삭제와 실패한 삭제를 같은 것으로 본다. |
| 6 | `leftover_sweep.go` — `ReclaimLeftoverPod` doc 의 Lease 절 | 세션의 Lease을 쥔 채로 삭제하므로 **기록이 이름짓지 않은 파드가 복원이 아직 입계할 파드일 수 없다** — 이 순서 계약을 빼면 복원 중인 세션의 파드를 쓸어버릴 수 있다. |
| 7 | `leftover_sweep.go` — 삭제 전 preStop 아카이브 절 | preStop 아카이브를 **세션의 키로** 보내야 세션이 이미 옮겨 간 뒤의 파드가 그 상태를 덮어쓰지 않는다 — URL을 못 돌려주는 파드는 URL이 오기 전까지 지우지 않는다. |
| 8 | `leftover_sweep.go` — `judgeLeftover` doc | 기록이 없는 파드는 **아무것도 들고 있지 않을 때만** 통과한다 — 상태가 들어 있으면 그것이 누구 것인지 알 수 없고 그건 사람이 정할 일이다. 자동으로 통과시키면 남의 세션 상태를 지운다. |
| 9 | `leftover_sweep.go` — `WithSweep` doc | 스캔 하나가 **분류한 파드에만** 동작하고 끄면 하지 않았을 일을 로그만 남긴다 — 닫힘 여부를 못 읽으면 실제 삭제가 일어나지 않은 실행과 일어난 실행을 구분하지 못한다. |
| 10 | `leftover_sweep.go` — `sweep` doc | 스캔이 파드를 **하나만** 지우므로 틀린 판정의 비용이 파드 하나로 막히고, 지울 수 없는 파드가 **그 회차를 소모하지 않아야** 다른 파드가 가려지지 않는다 — 이 두 제약이 함께 있어야 쓸기가 멈추지 않는다. |
| 11 | `leftover_sweep_test.go` — `leftover` 헬퍼 doc | 헬퍼가 **기록이 이름짓지 않는 오래된 파드**를 돌려줘야 쓸기 판정의 전제(기록에 없는 파드)가 성립한다 — 그 전제 없이 테스트를 읽으면 무슨 상황인지 알 수 없다. |
| 12 | `shutdown.go` — `provisioningRounds` doc | 생성·복구 회차는 호출자와 **분리**되어 있어서 프로세스가 끝나도 자동으로 끝나지 않는다 — 기록을 못 쓴 회차의 파드는 어떤 기록에도 이름이 없고 아무도 회수하지 않는다(누수). |
| 13 | `shutdown.go` — `detach` doc | 돌려주는 컨텍스트는 **호출자보다 길고 서비스보다 짧다** — 호출자가 끝났다고 회차가 같이 끝나면 회수할 파드를 남긴다. 반환 함수를 실행하는 순서도 회수 뒤여야 한다. |
| 14 | `shutdown.go` — `Shutdown` doc | 종료는 진행 중 회차를 **취소시키고 기다리되** 새 회차는 거부한다 — 복구가 잘려도 그 세션은 스냅샷으로 남아 다시 복구할 수 있다. 「취소한다」만으로는 그 보장이 말되지 않는다. |
| 15 | `shutdown_test.go` — 종료 후 파드 부재 단언의 주석 | 단언이 요구하는 것은 **Shutdown 이 돌아온 뒤** 파드가 사라져 있다는 것이다 — 순서를 뒤집으면 종료 전에 세워진 파드가 남아도 통과한다. |
| 16 | `web/src/app/QuestionCard.tsx` — 카드 머리 주석 | 카드는 호출 하나에 **질문을 한꺼번에** 내고 답은 질문 문구로 묶인다 — 다중 선택 답이 **선택한 라벨을 `, ` 로 이은 문자열**이고 「Other」에 쓴 글이 그대로 답이 되는 형식은 화면 밖의 계약이다. 그 형식을 모르면 답이 깨진다. |
| 17 | `web/src/app/SessionCard.tsx` — 동결 어휘 주석 | 「동결」의 뜻은 **모든 타입이 아카이브**라는 뜻이고 타입별로 달라지는 것은 복원 뒤 무엇이 이어지는가다 — 타입마다 동결이 다른 뜻으로 읽히면 복원 경로를 잘못 안내한다. |
| 18 | `web/src/app/SessionCard.tsx` — `MaxIdle` 사본 주석 | 화면의 값은 `control-plane/internal/session.MaxIdle` 의 **사본**이고 어느 게이트도 둘을 대조하지 않는다 — 제어면이 바꾸면 화면만 옛 값으로 남고 서로 어긋남이 드러나지 않는다. |
| 19 | `web/src/app/SessionCard.tsx` — 정적 플레이스홀더 주석 | CPU·메모리 값이 **아직 제어면에서 나오지 않는다**는 사실과, 값이 생길 때 **구조를 바꾸지 않고** 끼울 자리를 지금 잡아 둔다는 설계가 코드에서 드러나지 않는다 — 자리를 지금 다듬으면 구조를 건드린다. |
| 20 | `web/src/app/SessionCard.tsx` — testid·data-* 주석 | 이 이름들은 **e2e spec 이 키로 쓴다** — 이름을 바꾸면 e2e 가 조용히 깨진다. 코드 안에서는 그렇게 쓰인다는 사실이 보이지 않는다. |
| 21 | `web/src/app/shell.css` — `badges keyed by state` | 배지는 **상태 값을 키로** 붙는다 — 상태 이름이 바뀌면 배지 매핑이 조용히 비어 보인다. |
| 22 | `web/src/app/shell.css` — AC-E2 블록 주석 | 이 블록이 **턴 중 질문 카드(AC-E2)** 의 자리라는 표시 — 이 블록을 다른 용도로 재배치하면 질문 카드가 화면에서 사라진다. |
| 23 | `web/src/app/shell.css` — 게이트 카드 2열 배치 주석 | 게이트 카드는 **두 열을 가로질러** 놓아야 한 줄 소개가 들어간다 — 열 폭을 좁히면 소개가 잘려 설명이 사라진다. |
| 24 | `web/src/screens/NewSession.tsx` — 3단계 시각 어포던스 주석 | 3단계는 **시각적 어포던스일 뿐**이고 생성 호출은 백엔드에서 **원자적**이라 그 단계에 대응하는 서버 상태가 없다 — 서버 상태가 있다고 읽으면 원자적 생성의 오류 처리와 정합하지 않는다. |
| 25 | `web/src/screens/NewSession.tsx` — 카드 순서 주석 | 카드 순서는 **제어면의 카탈로그(`session.WorkloadTypes`) 순서**를 따른다 — 카탈로그가 바뀌면 화면 순서도 따라야 하는데 그 계약은 코드에서 드러나지 않는다. |
| 26 | `web/src/screens/NewSession.tsx` — claude-code 카탈로그 주석 | claude-code 카탈로그만 **예전 제어면이 보고**하고 다른 타입은 자유 입력으로 떨어진다 — 예전 제어면에서 다른 타입을 고르면 목록이 비어 보인다. |
| 27 | `web/src/screens/NewSession.tsx` — `/config` 값 주석 | 허용 값은 **`/config` 에서 오고** 예전 제어면은 하나도 목록에 안 올린다 — 목록이 비면 값을 추측하지 않고 **선택지를 숨기며**, 거절될 값을 미리 넣지 않는다. |
| 28 | `web/src/screens/NewSession.tsx` — 단계 인덱스 주석 | 완료 표시된 단계 수(0..3) 중 **그 인덱스의 단계가 「진행 중」**이다 — 인덱스와 단계의 대응이 어긋나면 진행 표시가 엉뚱한 단계에 붙는다. |
| 29 | `web/src/screens/NewSession.tsx` — 타이머 안의 `session` 사본 주석 | 타이머 클로저 안에서 **`session` 을 그대로 읽기 위해** 미러를 둔다 — 응답이 도착하는 순간 타이머가 바로 완료로 넘어가야 한다. |
| 30 | `web/src/screens/NewSession.tsx` — 예전 제어면 자유 입력 주석 | 예전·불가 제어면은 **자유 입력 모델**을 그대로 둔다 — 목록이 비었을 때 입력을 막으면 예전 제어면에서 모델 지정 자체가 불가능해진다. |
| 31 | `web/src/screens/NewSession.tsx` — 보존된 선택 주석 | 대기 중인 선택은 **카탈로그에 아직 있는 동안** 살아 있고 나머지는 플랫폼 기본값으로 떨어진다 — 카탈로그가 바뀌면 사용자가 고른 선택이 조용히 다른 값이 된다. |
| 32 | `web/src/screens/NewSession.tsx` — 목록에 없는 선택 주석 | 새로 고른 타입이 **나열하지 않은** 값은 CLI 기본값으로 떨어진다 — 없는 값을 그대로 보내면 생성이 거부된다. |
| 33 | `web/src/screens/NewSession.tsx` — reduced motion 주석 | 동작 감소 설정이 켜졌거나 **응답이 이미 도착했으면** 곧장 완료로 건너뛴다 — 완료 콜아웃을延迟하면 이미 끝난 생성의 답이 늦게 보인다. |
| 34 | `web/src/screens/NewSession.tsx` — 완료 콜아웃 지연 주석 | 완료 콜아웃이 **눈에 보일 만큼만** 늦춘 뒤 워크스페이스로 넘긴다 — 지연 이유(안내를 사람이 읽을 시간)가 코드에 없으면 다음 사람이 지연을 그냥 없앤다. |
| 35 | `web/src/screens/Workspace.tsx` — AC-E2 폴링 주석 | 워크스페이스는 **사람을 기다리는 턴이 있는지**를 몇 초 간격으로 묻는다 — 질문이 분 단위로 걸리므로 몇 초면 충분하다. 간격이 왜 그렇게 짧은지는 코드에서 알 수 없다. |
| 36 | `web/src/screens/Workspace.tsx` — 레인 둘을 돌리는 파드 주석 | 한 파드가 **레인 둘**을 돌리면 새로고침 하나가 두 설치본을 건드린다 — 받지 못한 레인은 이전 스킬 파일에 그대로 있으므로, 세션 전체를 성공으로만 알리면 **낡은 규칙을 읽고 있다는 유일한 신호가 사라진다**. |
| 37 | `web/src/screens/Workspace.tsx` — workloadType 별 상호작용 모델 주석 | workloadType 은 상호작용 모델을 갈라 쓴다 — shell 은 커서 read 루프, 에이전트 계열은 SSE 다. 커서 규약은 손대지 않고 **실행 방식만** 갈라지므로 어느 쪽에 규약을 둘지 이 주석이 정한다. |
| 38 | `web/src/screens/Workspace.tsx` — POST /read 유지 사유 주석 | `POST /read` 는 shell 루프와 명시적 catch-up용으로 **남겨 둔다** — 생성 가드가 늦은 A→B→A 응답을 새 워크스페이스에 못 보내고, 바이트 커서 관문이 SSE 경합을 중복 제거한다. |
| 39 | `web/src/screens/Workspace.tsx` — SSE·JSON 경합 주석 | SSE 이벤트가 이 JSON 읽기 중에 앞으로 왔다면 **바이트로 안전하게 자를 수 없다** — 그래서 라이브 스트림이 기준이다. 어느 쪽을 믿을지 이 주석이 정한다. |
| 40 | `web/src/screens/Workspace.tsx` — 이벤트 소스 닫는 시점 주석 | 이 소스는 reset 이후 이벤트가 오기 **전에** 닫아야 한다 — 닫지 않으면 교체된 이력 위에 뒤이은 이벤트가 얹힌다. |
| 41 | `web/src/screens/Workspace.tsx` — fatal decode 주석 | **한 번만** 치명적으로 디코드하면 위반이 바이트 커서가 전진하기 전에 드러나고, 동시에 도는 JSON read catch-up 에게 남는 디코더 상태가 없다 — 커서가 UTF-8 경계라는 전제와 짝을 이룬다. |
| 42 | `web/src/screens/Workspace.tsx` — AC-E2 질문 대기 주석 | claude-code 턴의 AskUserQuestion 은 **답을 기다린 채** 여기서 멈춘다 — 질문 대기 상태를 다른 데서 보면 화면이 멈춘 이유를 알 수 없다. |
| 43 | `web/src/screens/Workspace.tsx` — 재시도 주석 | 다음 폴링이 다시 시도하고 대화 기록에는 질문이 그대로 남는다 — 실패를 조용히 삼키면 질문이 사라진 것처럼 보인다. |
| 44 | `web/src/screens/Workspace.tsx` — 접수 직렬화 주석 | 접수 요청을 서버 쪽 실행과 **같이** 직렬화해야 빠르게 연속으로 낸 프롬프트가 **사용자 보이는 순서와 다르게 도착하지 않는다**. |
| 45 | `web/src/screens/Workspace.tsx` — AC-J7 결과 주석 | 에이전트는 대화 기록에 자기 줄을 남기고 이 곳은 **버튼을 누른 자리에서 결과를 알린다** — 둘을 이어야 사용자가 자기 입력의 결과를 본다. |
| 46 | `web/src/screens/Workspace.tsx` — auxiliaryPods 첫 항목 주석 | `auxiliaryPods` 의 첫 항목이 그 세션의 **헬퍼 파드**다 — 보조 파드 목록의 첫 항목이 무엇인지 모르면 헬퍼 파드 회수를 잘못 판단한다. |

## 제거 목록

| # | 주석 | 제거 사유 (무엇이 이미 말하는가) |
| --- | --- | --- |
| 1 | `control-plane/internal/service/leftover_sweep.go` — `leftoverReclaimer` 타입 doc | 선언 이름과 타입(`leftoverReclaimer` 구조체)이 이미 말한다. 「스위프가 작용하는 대상」이라는 설명은 구조체 필드와 호출부가 그대로 보여 주는 사실의 재진술이고, 지우면 잃는 사실이 없다. |
| 2 | `web/src/app/shell.css` — `/* ---------- rail ---------- */` | 장식·구분선. 다음 스타일 규칙의 시작을 알리는 표식일 뿐이며 필요한 사유가 없다. |
| 3 | `web/src/app/shell.css` — `/* ---------- viewport ---------- */` | 장식·구분선. |
| 4 | `web/src/app/shell.css` — `/* ---------- summary chips ---------- */` | 장식·구분선. |
| 5 | `web/src/app/shell.css` — `/* ---------- session grid ---------- */` | 장식·구분선. |
| 6 | `web/src/app/shell.css` — `/* ---------- tenant filter (AC-K2) ---------- */` | 장식·구분선. AC-K2 번호만 남긴 표식은 어느 규칙이 그 요구를 담는지 가리키지 않는다. |
| 7 | `web/src/app/shell.css` — `/* ---------- summary reclaim chip ---------- */` | 장식·구분선. |
| 8 | `web/src/app/shell.css` — `/* ---------- vitals (active) ---------- */` | 장식·구분선. |
| 9 | `web/src/app/shell.css` — `/* ---------- active card glow ---------- */` | 장식·구분선. |
| 10 | `web/src/app/shell.css` — `/* ---------- idle freeze ring ---------- */` | 장식·구분선. |
| 11 | `web/src/app/shell.css` — `/* ---------- snapshot / frozen treatment ---------- */` | 장식·구분선. |
| 12 | `web/src/app/shell.css` — `/* ---------- toast ---------- */` | 장식·구분선. |
| 13 | `web/src/app/shell.css` — `/* ---------- card animations ---------- */` | 장식·구분선. |
| 14 | `web/src/app/shell.css` — `/* ---------- generic panels / workspace ---------- */` | 장식·구분선. |
| 15 | `web/src/app/shell.css` — `/* ---------- egress panel (gated types only, AC-F2) ---------- */` | 장식·구분선. AC-F2 번호만 남은 표식이다. |
| 16 | `web/src/app/shell.css` — `/* ---------- modal (new session) ---------- */` | 장식·구분선. |
| 17 | `web/src/app/shell.css` — `/* ---------- delete session ---------- */` | 장식·구분선. |
| 18 | `web/src/app/shell.css` — `/* ---------- new-session provisioning (ported from new-session.html) ---------- */` | 장식·구분선. 「옮겨 왔다는 이력」은 커밋 이력에 남는 사실이지 코드를 고치러 온 사람에게 필요한 사유가 아니다. |
| 19 | `web/src/app/shell.css` — `/* ---------- workload-aware restore ---------- */` | 장식·구분선. |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 코드 파일의 변경은 **주석 제거뿐**이다(제거 19줄) — 코드 로직·시험 입력은 변하지 않는다.
- 원장 L 표 7행의 판정 칸이 `완료` 이고, 줄 수·지문은 판정 뒤 실측값(5·`9dff9b7c3370` / 27·`fdbf328e75a1` / 1·`a4515463ff9c` / 9·`cd97a0c333a7` / 1·`a70b6debfdc4` / 4·`d93de329ed37` / 49·`fd2a0a6b5bfc`)이다.
