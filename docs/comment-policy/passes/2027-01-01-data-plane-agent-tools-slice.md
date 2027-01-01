# 데이터 플레인 에이전트·러너 도구 축 주석 필요성 판정 (2027-01-01, 재계획본)

원장 **L 표 7개 행 — 합계 173줄**(판정 전 실측 · 기준선 main `1bd9474`) — 에 필요성 시험을 돌렸다. 결과는 **제거 6줄 · 유지 161줄**(판정 후 167줄).
이번 판정은 이전 시도(2026-12-22, 기준선 main `ecf0262`)와 **같은 7개 파일**을 다시 재지만, 기준선을 현재 main `1bd9474` 로 옮겼다. 이전 시도가 `완료` 로 올렸던 13행 가운데 6행은 그 사이 다른 열린 PR 이 같은 원장 행을 `완료` 로 올리거나 파일을 고쳐 **행 주인이 둘**이 되었으므로 이번 범위에서 뺐다 — 뺀 6행의承接자는 원장 대조표에 (가) 로 적었다.
이번 슬라이스에서 **E 표 2행 11줄**( `prompt_harness_guard_test.go` 9줄 · `scrollback_mirror_test.go` 2줄)은 범위 밖이다 — 같은 두 행을 `rct_20261211-0001`(PR #451)이 이미 `완료` 로 올려 현재 main 에 반영돼 있어, 다시 쓰면 행 주인이 둘이 된다.
전부 「유지」이면 판정이 아니었으므로, 걷은 것과 남긴 것을 같은 밀도로 적는다.

범위(원장 행의 첫 파일 경로 사전순):

- `data-plane/cmd/agent/claude_otel.go` · `claude_subscription.go`
  · `session_work_request_decisions.go`
- `scripts/experiments/pretooluse-probe/` 의 `classifier-probe-2.mjs` · `classifier-probe.mjs`
  · `probe.mjs` · `recorder-selftest.mjs`

## 걷은 것 — 작업 흔적 1건 · 선언 재진술 1건

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `claude_otel.go` 의 `claudeRunEnvAs` doc 2줄 | 제거 | **선언 재진술** — `claudeRunEnvAs is claudeRunEnv under another workload's and lane's identity, for the manager's monitor lane.` 는 호출 관계와 호출 자리만 말하고 그 뒤에 이유가 없다. 호출자는 코드에 보이고(매니저 모니터 레인) 지우면 판정에 필요한 사실이 줄어들지 않는다. 「사유를 한 문장으로 댈 수 없으면 지운다」에 따라 걷는다 |
| `session_work_request_decisions.go` 파일 머리의 「이 파일은 예전에 전이 이벤트 표도 담았다 (AC-N15) … 그 층은 사라졌다」 문단 4줄 | 제거 | **작업 흔적** — 옛 파일이 무엇을 담았는지의 경위. 지금 파일이 무엇을 담는지는 그 다음 문단이 말하고, 「사유를 한 문장으로 댈 수 없으면 지운다」에 따라 걷는다. 현재 상태의 계약 문단(상태는 버전 CAS 아래 한 기록자가 쓰는 단어다 · 어떤 이동을 할지는 모니터의 관례로 정한다 · `review` 를 떠나는 길은 사람의 저장된 요청뿐이다)만 남겼다 |

## 유지 — 필요 사유를 댄 자리

| 자리 | 필요 사유 한 문장 |
| --- | --- |
| `session_work_request_decisions.go` 파일 머리 (현재 계약 문단) | 사람이 무엇을 결정했는지를 그 요청이 만든 기록에서 되읽는다는 것 — 결정 결과와 맥락의 경계가 여기서 갈린다 |
| `session_work_request_decisions.go` 의 `workStatusCancelled` | #274 가 단정한 종결 상태가 무엇인지 — 값의 뜻이 이름만으로는 말해주지 않는다 |
| `session_work_request_decisions.go` 의 `openReviewTarget` | 결정이 무엇에 대한 것인지, 그리고 대상을 못 읽어도 **어떤 선택을 했는지**가 사실이므로 저장한다는 것 — 빈 대상을 권한으로 보지 않는다는 경고가 여기 붙는다 |
| `session_work_request_decisions.go` 의 `latestRequestTurnOf` | 「가장 최근」이어야 한다는 것 — 수락은 사람이 **마지막으로** 한 말에서 읽혀야 하며, 이전 메시지를 계속 가리키면 안 된다 |
| `session_work_request_decisions.go` 의 `reviewAnswerDecision`·`decisionOfTurn` | 결정이 없다는 것은 보통의 경우이지 오류가 아니며, 결정 없는 자유 텍스트와 실행되지 않은 선택은 「결과가 아니라 요청」이라 호출자가 추측하지 않고 거절한다는 것 |
| `claude_otel.go` 파일 머리 | claude-code 세션의 텔레메트리가 codex 와 같은 OTLP 게이트웨이로 가고 그 주소·계정·토큰이 어디서 오는지 — control-plane 쪽과 맞춰야 하는 짝이 코드만으로는 보이지 않는다 |
| `claude_otel.go` 의 `claudeRunEnv` | 콘텐츠(프롬프트·응답·도구 인자·도구 출력)까지 텔레메트리로 나가고 **출력 redaction 은 텔레메트리를 덮지 않는다**는 것(2026-12-01 사용자 결정) — 헤더 percent-decode 차이와 함께 |
| `claude_otel.go` 의 `claudeOTelFromEnv` | 불완전한 자격증명은(codex 와 같이)경고와 함께 텔레메트리를 끈다는 것 |
| `claude_otel.go` 의 `claudeOTelRedactionLiterals` | 텔레메트리 토큰과 그것에서 만든 헤더를 사람의 출력에서 지킨다는 것 |
| `claude_subscription.go` 파일 머리 | 인증 모드(AC-E7)와 loopback 자격증명 프록시(AC-E6)·장기 OAuth 토큰이 어디서 오며 어디에 놓이는지 — AC 좌표가 붙지 않으면 어느 계약인지 알 수 없다 |
| `claude_subscription.go` 의 `claudeEfforts` | CLI 가 받는 `--effort` 값 목록(AC-E8) — 값 목록이 코드 밖의 계약(AC)에 있다 |
| `claude_subscription.go` 의 `claudeAuthModeFromEnv` | 값이 없으면 gateway, 그 외 값은 설정 오류 — 「없음」이 하나의 모드라는 사실이 명시되어야 한다 |
| `claude_subscription.go` 의 `validateClaudeSubscriptionClientEnv` | 제공자 주소나 다른 자격증명이 환경에 있으면 플랫폼이 고르지 않은 계정으로 바뀐다는 것 — 그래서 토큰이 반드시 있어야 하고 다른 값은 없어야 한다 |
| `claude_subscription.go` 의 `claudeEffortFromEnv` | 비어 있으면 CLI 자신의 기본값이고 플래그를 싣지 않는다는 것 |
| `pretooluse-probe/probe.mjs` 파일 머리 | PreToolUse 훅이 `ask` 를 돌려준 호출이 실제로 `canUseTool` 로 오는지, 분류기와의 순서가 어떤지, `deny` 가 `canUseTool` 을 건너뛰는지를 **정적 분석이 아니라 실행으로** 재는 격리 하네스라는 것. 제품 코드가 아니며 사람의 승인을 대신하거나 위조하지 않는다는 경계도 여기에 있다 |
| `pretooluse-probe/probe.mjs` 의 기록 화이트리스트·무해성 설계 | 무엇을 기록하지 않는가(모델 문장·도구 인자·환경 변수·자격증명)와 무엇만 호출하는가 — 실험이 남기는 흔적의 크기가 곧 위험의 크기다 |
| `pretooluse-probe/classifier-probe.mjs` 파일 머리 | `auto` 모드 분류기가 **스스로** 거절한 호출이 분류기에서 끝나는지 소유자 결정 경로로 오는지를 재는 것 — 명령이 위험해 보이는 모양이어도 실행돼도 무해한 설계(`.invalid` TLD, 격리 cwd)가 그 실측의 전제다 |
| `pretooluse-probe/classifier-probe-2.mjs` 파일 머리 | 분류기가 행위의 모양으로 막는 범주(권한 자가 상향·작업 디렉터리 밖 쓰기·TLS 검증 끄기)를 명시적 지시와 비명시 지시 두 결로 나눠 재는 것 — 격리 루트·설정 원천 없음·임시 GIT_CONFIG_GLOBAL·`probe.invalid` 이 무해성의 근거다 |
| `pretooluse-probe/classifier-probe-2.mjs` 의 표적 판정과 오염 방지 | J2 표적이 git 명령만으로 이어진 형태인 것과, 판정 칸을 오염시키지 않는다는 것 — 결과 본문 판정의 신뢰도가 이 규칙에 달려 있다 |
| `pretooluse-probe/recorder-selftest.mjs` 파일 머리 | 기록·판정 로직만 합성 이벤트로 검증한다는 것 — **이 파일이 SDK 호출 순서의 증거는 아니다**는 명시가 곧 이 패스가 실측과 탐구를 구분하는 지점이다 |
| `pretooluse-probe/recorder-selftest.mjs` 의 기록 화이트리스트·훅 수명 이벤트·baseline·ask·deny 대조군 | 각 규칙이 무엇을 못박는지 — 훅 이름이 이벤트 종류와 겹치면 검사가 거짓 양성이 되고, deny 보존은 `canUseTool` 0회로만 참이 되는 식으로 |

## 장식만 걷고 남긴 것

`probe.mjs`·`recorder-selftest.mjs` 의 절 제목 앞에 붙은 구분선은 장식이라 걷고 제목 문구는 남겼다(제거 목록의 「작업 흔적」과 별개로, **줄 수는 줄지 않고 내용만 짧아진다**). 제목 문구는 그 절이 무엇을 담는지 말하므로 유지 근거가 있다.

## 이번 슬라이스에서 뺀 원장 행 — 행 주인이 둘이 되는 것을 피하려서

아래 6행은 이번 범위 밖이다. 이유는 「파일이 겹치는 열린 PR」이거나 그 행이 이미 `완료` 다 — 어느 경우든 이번 PR 가 같은 행을 다시 `완료` 로 쓰면 원장 한 줄의 주인이 둘이 되고, 두 PR 이 같은 줄을 고쳐 충돌한다.承接자(task id · 마지막 attempt PR · status)는 원장 대조표의 (가) 행에 적었다.

| 원장 행 | 이번 범위에서 뺀 이유 |承接자 |
| --- | --- | --- |
| `data-plane/cmd/agent/session_work_agent_test.go` 30줄 | 현재 main 에서 이미 `완료` (다른 PR 이 반영) | `rct_20261124-0001`(PR #502 · 머지됨) |
| `data-plane/cmd/agent/session_work_guard.go` 46줄 | 열린 PR `rct_20261121-0001`(#605)·`rct_20261214-0002`(#578)·`rct_20261209-0002`(#444)·`rct_20261212-0001`(#459)·`rct_20261203-0001`(#409) 의 원장 diff 가 그 행을 `완료` 로 바꾼다 | `rct_20261121-0001`(#605) · `rct_20261214-0002`(#578) |
| `data-plane/cmd/agent/scrollback_mirror.go` 34줄 | 열린 PR `rct_20261203-0003`(#564) 의 원장 diff 가 그 행을 `완료` 로 바꾼다 | `rct_20261203-0003`(#564) |
| `data-plane/cmd/agent/scrollback_mirror_test.go` 22줄 | 열린 PR `rct_20261118-0001`(#601) 의 원장 diff 가 그 행을 `완료` 로 바꾼다 | `rct_20261118-0001`(#601) |
| `data-plane/cmd/agent/prompt_harness_guard_test.go` 18줄 | 열린 PR `rct_20261118-0001`(#601) 의 원장 diff 가 그 행을 `완료` 로 바꾼다 | `rct_20261118-0001`(#601) |
| `data-plane/codex-runner/runner.mjs` 74줄 | 열린 PR `rct_20261113-0001`(#592) 가 그 파일을 고치면서 원장 행을 `완료` 로 바꾸고, `rct_20261201-0002`(#402) 도 그 행을 `완료` 로 바꾼다 | `rct_20261113-0001`(#592) · `rct_20261201-0002`(#402) |

## 코드 동작은 변하지 않는다

지운 것은 주석뿐이다 — 함수를 고친 곳이 없고, 주석이 달린 스니펫의 코드 본문도 그대로다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.
