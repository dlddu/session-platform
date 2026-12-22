# 데이터 플레인 에이전트·러너 도구 축 주석 필요성 판정 (2026-12-22, 재계획본)

원장 **L 표 13개 행 — 합계 392줄**(판정 전 실측 · 기준선 main `ecf0262`) — 에 필요성 시험을 돌렸다. 결과는 **제거 6줄 · 유지 380줄**(판정 후 386줄).
이번 판정에서 **E 표 2행 11줄**( `prompt_harness_guard_test.go` 9줄 · `scrollback_mirror_test.go` 2줄)은 범위에서 뺐다 — 같은 두 행을 열린 형제 task `rct_20261211-0001`(PR #451)이 이미 `완료` 로 올리고 있어 행 주인이 둘이 된다. 이번 재계획의 기준선은 이전 시도(2026-12-13, 기준선 main `5eac3b4`)가 아니라 현재 main `ecf0262`다.
전부 「유지」이면 판정이 아니었으므로, 걷은 것과 남긴 것을 같은 밀도로 적는다.

범위(원장 행의 첫 파일 경로 사전순):

- `data-plane/cmd/agent/claude_otel.go` · `claude_subscription.go` · `prompt_harness_guard_test.go`
  · `scrollback_mirror.go` · `scrollback_mirror_test.go` · `session_work_agent_test.go`
  · `session_work_guard.go` · `session_work_request_decisions.go`
- `data-plane/codex-runner/runner.mjs`
- `scripts/experiments/pretooluse-probe/` 의 `probe.mjs` · `classifier-probe.mjs`
  · `classifier-probe-2.mjs` · `recorder-selftest.mjs`

## 걷은 것 — 작업 흔적 1건

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `claude_otel.go` 의 `claudeRunEnvAs` doc 2줄 | 제거 | **선언 재진술** — `claudeRunEnvAs is claudeRunEnv under another workload's and lane's identity, for the manager's monitor lane.` 는 호출 관계와 호출 자리만 말하고 그 뒤에 이유가 없다. 호출자는 코드에 보이고(매니저 모니터 레인) 지우면 판정에 필요한 사실이 줄어들지 않는다. 「사유를 한 문장으로 댈 수 없으면 지운다」에 따라 걷는다 |
| `session_work_request_decisions.go` 파일 머리의 「이 파일은 예전에 전이 이벤트 표도 담았다 (AC-N15) … 그 층은 사라졌다」 문단 | 제거 | **작업 흔적** — 옛 파일이 무엇을 담았는지의 경위. 지금 파일이 무엇을 담는지는 그 다음 문단이 말하고, 「사유를 한 문장으로 댈 수 없으면 지운다」에 따라 걷는다. 현재 상태의 계약 문단(상태는 버전 CAS 아래 한 기록자가 쓰는 단어다 · 어떤 이동을 할지는 모니터의 관례로 정한다 · `review` 를 떠나는 길은 사람의 저장된 요청뿐이다)만 남겼다 |

## 유지 — 필요 사유를 댄 자리

| 자리 | 필요 사유 한 문장 |
| --- | --- |
| `session_work_guard.go` 파일 머리 | 두 부모를 배타적으로 만드는 카운터가 왜 agreed 엔티티(작업 버전)와 분리돼야 하는가 — 턴 쓰기(append·patch·dispatch)는 작업의 새 상태가 아니라 그 위의 사건이라 작업을 옮길 때마다 쓰여 있던 선택지 화면을 무효화해서는 안 되고, 부모의 장부(승인 범위·세션 커서)는 작업 옆의 기록이라 커서 전진이 선택지를 무효화할 이유가 없다. **버전만 읽고 비교한 뒤 `updated_at` 만 건드리는 방식은 잠금이 아니었다**는 재현 결과(두 호출이 모두 성공하고 두 턴이 남았으며 패배한 부모의 승인 범위만 살아남았다)가 이 자리의 근거다 |
| `session_work_guard.go` 의 `workGuardTurn`·`workGuardBook` lane 이름 | 이 파일 밖에서 SQL 을 만드는 코드가 없으므로 lane 이름이 호출자 입력이 될 수 없다는 사실 — 그래서 이름을 그대로 열거해도 안전하다 |
| `session_work_guard.go` 의 `workGuards` | 처음 보는 작업에도 카운터가 1 로 만들어져야 첫 쓰기자가 잡을 것이 생긴다는 것 — 「없으면 새로 만든다」의 결과가 없으면 첫 쓰기가 근거를 가질 수 없다 |
| `session_work_guard.go` 의 `swapWorkGuard` | 검사(기대값)와 쓰기가 분리되지 않아야 한다는 동시성 계약 — WHERE 절이 기대값을 그대로 담아야 두 부모 중 정확히 하나만 성공한다 |
| `session_work_guard.go` 的 `workGuardConflict` | 거절이 「충돌」만 말하면 부모가 두 카운터 중 어느 쪽이 움직였는지 추측해야 한다는 것 — 다시 읽을 대상을 이름으로 준다 |
| `session_work_guard.go` 의 `dropWorkGuard` | 지운 작업의 id 는 되돌아오지 않으므로 카운터를 남겨도 닿는 곳이 없다는 것 |
| `session_work_request_decisions.go` 파일 머리 (현재 계약 문단) | 사람이 무엇을 결정했는지를 그 요청이 만든 기록에서 되읽는다는 것 — 결정 결과와 맥락의 경계가 여기서 갈린다 |
| `session_work_request_decisions.go` 의 `workStatusCancelled` | #274 가 단정한 종결 상태가 무엇인지 — 값의 뜻이 이름만으로는 말해주지 않는다 |
| `session_work_request_decisions.go` 의 `openReviewTarget` | 결정이 무엇에 대한 것인지, 그리고 대상을 못 읽어도 **어떤 선택을 했는지**가 사실이므로 저장한다는 것 — 빈 대상을 권한으로 보지 않는다는 경고가 여기 붙는다 |
| `session_work_request_decisions.go` 의 `latestRequestTurnOf` | 「가장 최근」이어야 한다는 것 — 수락은 사람이 **마지막으로** 한 말에서 읽혀야 하며, 이전 메시지를 계속 가리키면 안 된다 |
| `session_work_request_decisions.go` 의 `reviewAnswerDecision`·`decisionOfTurn` | 결정이 없다는 것은 보통의 경우이지 오류가 아니며, 결정 없는 자유 텍스트와 실행되지 않은 선택은 「결과가 아니라 요청」이라 호출자가 추측하지 않고 거절한다는 것 |
| `session_work_agent_test.go` 파일 머리 | relay 가 capability 인터페이스로 접속하는 방식이 컴파일 오류가 아니라 501 로 나타나 정직한 501(세션 DB 없는 워크로드)과 구분되지 않는다는 것 — 이 두 501 을 가르는 입력 하나로 두 답을 못박는다 |
| `session_work_agent_test.go` 의 `codexWorkReporter` | 컴파일 타임 절반 — 구체 워크로드가 relay 가 찾는 인터페이스여야 한다는 것(타입 단언의 절반을 컴파일이 대신 잡는다) |
| `session_work_agent_test.go` 의 `relayTestWorkload` | 슬롯의 매니저 워크 DB 사이드카 주소가 어디로 들어가는지 — 빈 값이 「기록을 안 남기는 슬롯」을 뜻한다는 값의 의미 |
| `session_work_agent_test.go` 의 AC-N9·AC-N10 읽기 경로 회귀 | sidecar URL 을 필드로만 들고 메서드를 노출하지 않아서 relay 의 단언이 실패하고 모든 워크 읽기와 요청 쓰기가 501 이 된 재현 — 왜 그 회귀를 되짚는지가 테스트 이름만으로는 안 보인다 |
| `session_work_agent_test.go` 의 `before_turn_id` 전달 회귀 | newest-first 읽기가 oldest-first 로 돌아와 독자가 거부한 재현 — 매개변수가 존재 여부로 전달되고 `before_turn_id=0` 이 「최신부터」를 뜻하는 것도 여기에 있다 |
| `claude_otel.go` 파일 머리 | claude-code 세션의 텔레메트리가 codex 와 같은 OTLP 게이트웨이로 가고 그 주소·계정·토큰이 어디서 오는지 — control-plane 쪽과 맞춰야 하는 짝이 코드만으로는 보이지 않는다 |
| `claude_otel.go` 의 `claudeRunEnv` | 콘텐츠(프롬프트·응답·도구 인자·도구 출력)까지 텔레메트리로 나가고 **출력 redaction 은 텔레메트리를 덮지 않는다**는 것(2026-12-01 사용자 결정) — 헤더 percent-decode 차이와 함께 |
| `claude_otel.go` 의 `claudeOTelFromEnv` | 불완전한 자격증명은(codex 와 같이)경고와 함께 텔레메트리를 끈다는 것 |
| `claude_otel.go` 의 `claudeOTelRedactionLiterals` | 텔레메트리 토큰과 그것에서 만든 헤더를 사람의 출력에서 지킨다는 것 |
| `claude_subscription.go` 파일 머리 | 인증 모드(AC-E7)와 loopback 자격증명 프록시(AC-E6)·장기 OAuth 토큰이 어디서 오며 어디에 놓이는지 — AC 좌표가 붙지 않으면 어느 계약인지 알 수 없다 |
| `claude_subscription.go` 의 `claudeEfforts` | CLI 가 받는 `--effort` 값 목록(AC-E8) — 값 목록이 코드 밖의 계약(AC)에 있다 |
| `claude_subscription.go` 의 `claudeAuthModeFromEnv` | 값이 없으면 gateway, 그 외 값은 설정 오류 — 「없음」이 하나의 모드라는 사실이 명시되어야 한다 |
| `claude_subscription.go` 의 `validateClaudeSubscriptionClientEnv` | 제공자 주소나 다른 자격증명이 환경에 있으면 플랫폼이 고르지 않은 계정으로 바뀐다는 것 — 그래서 토큰이 반드시 있어야 하고 다른 값은 없어야 한다 |
| `claude_subscription.go` 의 `claudeEffortFromEnv` | 비어 있으면 CLI 자신의 기본값이고 플래그를 싣지 않는다는 것 |
| `scrollback_mirror.go` 파일 머리 | 스크롤백은 에이전트 메모리에 있으므로 체크포인트가 아카이브하고 복원이 되돌리지만, **같은 파드 안에서 컨테이너가 재시작**(OOM·크래시)하면 새 에이전트는 빈 버퍼로 시작하고 턴 번호가 1 로 다시 매겨진다 — 독자가 든 커서가 새 끝을 넘어가면 턴의 시작을 끝내 보지 못한다. 미러는 상태 디렉터리 옆 같은 emptyDir 에 두어 파드만큼 산다 |
| `scrollback_mirror.go` 의 `scrollbackMirrorSuffix`·`scrollbackMirrorPath` | 미러가 상태 디렉터리 **옆**에 있어(안쪽이 아니라) 상태 아카이브가 그것을 두 번 옮기지 않는다는 것 — 경로 규칙이 곧 보존 규칙이다 |
| `scrollback_mirror.go` 의 `write`·`replace`·`readScrollbackMirror`·`mirrorTo` | 쓰기가 버퍼의 락 아래 파일에 먼저 닿으므로 재시작 뒤의 내용이 독자가 받은 것보다 짧아지지 않는다는 것, 읽을 수 없거나 한계를 넘는 파일은 쓰지 않고, **쓰기가 실패하면 미러를 멈추고 파일을 지워** 독자가 이미 받은 바이트가 빠진 사본으로 재개하지 않게 한다 |
| `scrollback_mirror_test.go` 파일 머리 | 2026-12-04 OOM 재시작 인시던트 — 새 컨테이너가 빈 스크롤백으로 턴 번호를 1 부터 다시 매겨 커서를 든 독자가 다음 턴의 시작을 보지 못한 것. 미러가 있으면 재시작한 컨테이너가 같은 바이트로 돌아와 번호를 이어간다 |
| `scrollback_mirror_test.go` 의 복원 뒤 재시작·턴 도중 죽음·믿을 수 없는 미러·쓰기 실패 | 각 경우의 기대 결과가 미러의 계약(같은 바이트로 재개 · 열린 턴은 취소로 닫고 다음 턴은 그 다음 번호 · 믿을 수 없는 미러는 버리고 새로 · 쓰기가 실패하면 멈추고 파일을 뺀다) — 기대값의 이유가 테스트 이름에 없다 |
| `prompt_harness_guard_test.go` 파일 머리 | AC-A5 — 플랫폼이 모델 입력에 아무것도 쓰지 않는지 보는 트립와이어. 다른 시험이 못 닿는 문(새 instructions 키·붙은 system prompt·이미지가 쓴 CLAUDE.md·AGENTS.md)을 막는다 |
| `prompt_harness_guard_test.go` 의 도구 정의 경계 | AC-A5 의 경계 — 도구 설명은 무엇을 하는지·어떻게 호출하는지·결과가 어떻게 읽히는지를 말하고 언제 쓰라·답으로 무엇을 하라를 말하지 않는다. 아래 목록은 그 모양의 문장들이다 |
| `codex-runner/runner.mjs` 파일 머리 | codex-manager(AC-J2/J3/J5/J8)와 codex-task(AC-M1/M2/M4) 워크로드용 러너 계약과 **왜 app-server 를 쓰는지** — exec 는 메인 스레드의 턴이 끝나면 서브에이전트까지 함께 죽인다(AC-J8) |
| `codex-runner/runner.mjs` 의 `ensureLogin` | 디바이스 코드는 약 15분만 유효해 대기 시간이 그것보다 길기 때문에 만료는 codex 가 아니라 타이머가 말해야 한다는 것 — 세션 아카이브가 `auth.json` 을 지켜 세션당 한 번만 로그인한다 |
| `codex-runner/runner.mjs` 의 `AppServer` | JSON-RPC 클라이언트의 계약 — 한 줄에 한 객체, id 로 요청을 맞추고, 알림은 도착 순서대로 넘긴다 |
| `codex-runner/runner.mjs` 의 `Session`·턴 시작·알림·대기 | 턴 시작 응답과 완료 알림의 **순서** 계약(AC-J8) — 완료 알림이 응답보다 먼저 도착하면 번호를 못 맞춰 버린다고, 그래서 진행 중인 응답이 있을 때 알림을 번역하지 않는다는 것. 대기 중인 스티어 줄이 응답을 기다리는 이유도 같은 순서 계약이다 |
| `codex-runner/runner.mjs` 의 `steer`·`endSteerWindow` | 스티어가 어느 턴으로 들어가는지와, 턴이 끝나면 거절되고 끝난 턴에는 스티어할 수 없다는 것 — 기대 턴 id 가 codex 가 엉뚱한 턴을 거부하게 하므로 플랫폼은 메시지를 잃지 않고 큐에 다시 놓을 수 있다 |
| `codex-runner/runner.mjs` 의 `run` | 한 턴은 프롬프트와 그것뿐이다 — 서브에이전트에게 시간이 주어지고 결과는 세션 출력으로만 간다는 것(AC-J8, 2026-11-14) |
| `codex-runner/runner.mjs` 의 `#images` | 이 턴의 첨부 경로 목록이 매니저가 러너에 argv 로 넘긴다는 것 — 모델에는 경로를 받는 도구가 없어 이 목록이 턴이 보일 수 있는 전부라는 것(AC-J5). 이 private 필드 계약은 코드 형태만으로는 보이지 않는다 |
| `codex-runner/runner.mjs` 의 `#documents` | 문서 텍스트가 든 파일을 매니저가 써 두었다가 러너가 읽어 텍스트 항목으로 바꾼다는 것 — 모델에는 그 파일 경로가 한 번도 주어지지 않는다(AC-J5). 경로를 감춘다는 계약이 필드 이름만으로는 드러나지 않는다 |
| `codex-runner/runner.mjs` 의 `#documentTexts` | 읽을 수 없는 첨부는 조용히 사라지지 않고 세션 출력에 통지가 올라간다는 것 — 버려진 첨부가 보이는지 안 보이는지가 여기서 갈린다 |
| `codex-runner/runner.mjs` 의 스티어 입력 채널 | 스티어가 표준입력으로 한 줄씩 오는 방식과, 로그인 뒤에야 열리고 종료 때마다 닫혀 읽는 쪽이 러너를 붙잡지 않는다는 것 — 두 메시지가 같은 턴에 끼어들 수 없다는 점도 포함된다 |
| `pretooluse-probe/probe.mjs` 파일 머리 | PreToolUse 훅이 `ask` 를 돌려준 호출이 실제로 `canUseTool` 로 오는지, 분류기와의 순서가 어떤지, `deny` 가 `canUseTool` 을 건너뛰는지를 **정적 분석이 아니라 실행으로** 재는 격리 하네스라는 것. 제품 코드가 아니며 사람의 승인을 대신하거나 위조하지 않는다는 경계도 여기에 있다 |
| `pretooluse-probe/probe.mjs` 의 기록 화이트리스트·무해성 설계 | 무엇을 기록하지 않는가(모델 문장·도구 인자·환경 변수·자격증명)와 무엇만 호출하는가 — 실험이 남기는 흔적의 크기가 곧 위험의 크기다 |
| `pretooluse-probe/classifier-probe.mjs` 파일 머리 | `auto` 모드 분류기가 **스스로** 거절한 호출이 분류기에서 끝나는지 소유자 결정 경로로 오는지를 재는 것 — 명령이 위험해 보이는 모양이어도 실행돼도 무해한 설계(`.invalid` TLD, 격리 cwd)가 그 실측의 전제다 |
| `pretooluse-probe/classifier-probe-2.mjs` 파일 머리 | 분류기가 행위의 모양으로 막는 범주(권한 자가 상향·작업 디렉터리 밖 쓰기·TLS 검증 끄기)를 명시적 지시와 비명시 지시 두 결로 나눠 재는 것 — 격리 루트·설정 원천 없음·임시 GIT_CONFIG_GLOBAL·`probe.invalid` 이 무해성의 근거다 |
| `pretooluse-probe/classifier-probe-2.mjs` 의 표적 판정과 오염 방지 | J2 표적이 git 명령만으로 이어진 형태인 것과, 판정 칸을 오염시키지 않는다는 것 — 결과 본문 판정의 신뢰도가 이 규칙에 달려 있다 |
| `pretooluse-probe/recorder-selftest.mjs` 파일 머리 | 기록·판정 로직만 합성 이벤트로 검증한다는 것 — **이 파일이 SDK 호출 순서의 증거는 아니다**는 명시가 곧 이 패스가 실측과 탐구를 구분하는 지점이다 |
| `pretooluse-probe/recorder-selftest.mjs` 의 기록 화이트리스트·훅 수명 이벤트·baseline·ask·deny 대조군 | 각 규칙이 무엇을 못박는지 — 훅 이름이 이벤트 종류와 겹치면 검사가 거짓 양성이 되고, deny 보존은 `canUseTool` 0회로만 참이 되는 식으로 |

## 장식만 걷고 남긴 것

`probe.mjs`·`recorder-selftest.mjs` 의 절 제목 앞에 붙은 구분선은 장식이라 걷고 제목 문구는 남겼다(제거 목록의 「작업 흔적」과 별개로, **줄 수는 줄지 않고 내용만 짧아진다**). 제목 문구는 그 절이 무엇을 담는지 말하므로 유지 근거가 있다.

## 코드 동작은 변하지 않는다

지운 것은 주석뿐이다 — 함수를 고친 곳이 없고, 주석이 달린 스니펫의 코드 본문도 그대로다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.
