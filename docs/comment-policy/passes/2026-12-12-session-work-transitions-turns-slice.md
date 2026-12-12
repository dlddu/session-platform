# 세션 작업 상태 전이·턴 축 주석 필요성 판정 (2026-12-12)

이번 패스는 정의 「판정 슬라이스」의 규칙대로, 원장 행 순서(범위의 첫 파일 경로 사전순)를 따라
**세션 작업의 상태 전이 축** 두 덩어리를 통째로 가져왔다 — 총 **374줄 / 2행**.

가져온 범위:

- `data-plane/cmd/agent/session_work_transitions.go` (271줄 -> 269줄)
- `data-plane/cmd/agent/session_work_turns.go` (103줄 -> 103줄)

**400줄 예산의 남은 26줄을 채우지 않은 사유** — 같은 축의 다음 덩어리
`session_work_round.go`(24줄)·`session_work_round_test.go`(4줄) 행은 **다른 열린 형제 task
rct_20261205-0001 의 `stateSummary.gap` 이 명시적으로 맡은 몫**이다(그 gap 이 「신규 주석 28줄
(`session_work_round.go` 24줄 · `session_work_round_test.go` 4줄)에 대한 필요성 판정·유지 사유 기록이
아직 없다」고 적는다). 덩어리는 쪼갤 수 없고 원장 행의 범위 불변식상 한 행을 두 task가 함께
고를 수도 없으므로, 남은 26줄은 그 형제에게 양보했다.

## 걷은 것 — 2줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `session_work_transitions.go` `workTransition` 타입 doc 2줄 | 「표의 한 행: 이벤트, 어디서 실행될 수 있는지, 어디로 내리는지, 누가 올릴 권리인지」 | **선언 재진술** — 그 아래 `event`·`from`·`to`·`actor` 네 필드가 같은 말을 한다. 제거 |

남긴 쪽에서 **문단 구분선**은 지우지 않았다 — 긴 헤더와 긴 doc에서 주제 단위를 갈라 놓는
구조다. 그리고 「무엇을 이룬 것인가」보다 「왜 이렇게였는가」를 담은 줄은 전부 남겼다:
감사 번호(358·360·367·368)와 #150 으로 지목된 결함, 트리거와 Go 검사가 같은 문장을 내야 하는
이유, 토큰·스크롤백·버전 CAS 처럼 코드 형태만으로는 복원되지 않는 계약이 그 안에 있다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

- `session_work_transitions.go` 헤더 — 상태 전이가 서버의 표로 옮겨진 이유(다섯 개의 쓰기 주체가
  같은 상태를 다섯 가지로 읽는 Auditor 실패 audit 358·360·367·368) — 이 다섯 개의 실패가 무엇이었는지는
  git 이력과 PR 에서 복원되지 않는다.
- `session_work_transitions.go` 헤더 — 같은 상태 갱신은 남기고 종료 상태에는 출구가 없는 것,
  `blocked` 가 별칭으로 남는 것, `unknown` 을 아무 이벤트도 쓰지 않는 것 — 세 가지 「의도적으로
  안 바꾼 것」의 근거는 제품 상태 도형에 있다.
- `session_work_transitions.go` `workEvent` doc — 이벤트를 목적지가 아니라 행위로 부르는 이유
  (`claim` 과 `resume` 이 같은 상태에 닿지만 사람 요청 뒤에 올 수 있는 것은 하나뿐) — 이벤트 이름이
  곧 허용 판단의 기준이라 필드 이름으로는 복원되지 않는다.
- `session_work_transitions.go` `workTransitions` doc — 표 전체가 「이벤트당 한 행」이고 어느 행도
  없는 상태 쌍은 거절되며, 행 순서가 읽는 사람의 lifecycle 순서인 것 — 상태 이동의 허용 집합이
  이 한 곳에만 있는 이유.
- `session_work_transitions.go` `workStatusCancelled` doc — 취소 상태의 단방향성(나가는 전이가
  없다는 사실) — 표만 보면 알 수 있지만 「종료 상태를 다시 여는 길이 없다」는 계약이다.
- `session_work_transitions.go` `workTransitionIntentDDL` doc — 의도 행과 삽입·갱신 트리거가 각자
  하는 일이 다르고, 왜 상태를 리터럴로 쓰는지(데이터베이스가 저장하는 문자열이 상수 이동으로
  뜻이 바뀌면 안 된다) — DB 수준 강제이므로 Go 검사와 같은 문장을 내야 하는 이유.
- `session_work_transitions.go` `workTransitionEvidence` doc — 증거가 「이 태스크·이 턴·이
  버전」의 것이어야 하고, 다른 태스크의 페이지에서 읽은 턴 id가 증거가 가장 자주 어긋나는
  자리라는 것 (audit 360) — 대조하지 않으면 거절 문장이 "invalid" 밖에 없다.
- `session_work_transitions.go` `errWorkTransitionUnknownStatus` doc — `unknown` 은 읽기 답이지
  어떤 이벤트도 쓰지 않는 값이라는 것 — 읽기 전용 상태를 쓰는 경로가 생기면 규칙이 무너진다.
- `session_work_transitions.go` `recordWorkTransition` doc — 상태를 옮기는 길이 서버 한 곳뿐인
  이유와, 판단에 쓰는 것이 저장 바이트가 아니라 표시 상태인 이유(레거시 `blocked` 행을 실제로
  있는 그대로 판정하기 위함) — 다섯 개의 쓰기 주체 밖에 없는 경로다.
- `session_work_transitions.go` `workTransitionFromValue` doc — intent에 저장 바이트를 기록해야
  트리거가 `OLD.status` 와 비교할 수 있다는 것 — 두 값을 헷갈리면 트리거가 조용히 어긋난다.
- `session_work_transitions.go` `workTransitionAdvice` doc — 거절된 호출자에게 실제로 열려 있는
  이동을 알려주는 이유와, review 를 떠나는 이동은 도구 호출이 아니라는 것 — 호출자는 자기 다음
  질문을 알아야 멈추거나 고칠 수 있다.
- `session_work_transitions.go` `turnBelongsToTask` doc — 턴 id를 인자에서 믿지 않고 행으로
  확인하는 이유 — «같은 태스크» 는 인자가 아니라 물음으로 물어야 하는 사실이다.
- `session_work_transitions.go` `workTransitionHistory` doc — 읽기 전용이고 덧붙이기만 하며
  아무 결정도 이력에 기대지 않는다는 것 — 읽기 전용이라는 사실이 전제의 일부다.
- `session_work_transitions.go` `errWorkIntentMissing` doc — 데이터베이스 트리거의 abort를
  번역해 Go 검사와 같은 문장을 내는 이유 — 두 규칙이 서로 다른 문장을 내면 어느 쪽이 맞는지
  알 수 없다.
- `session_work_transitions.go` `workEventForGenericWrite` doc — 범용 `task_put` 이 어느 이벤트를
  올리는지 여기서 알아내고, 남의 권한인 이동을 "no event" 로 대답하는 이유 — 거절 문장이
  「어느 호출이 이 이동을 담는가」를 말해야 한다.
- `session_work_transitions.go` `requireGenericWriteEvidence` doc — 표가 허용한 이벤트에 실제
  사건이 있었는지 「이 태스크에 대해」 확인하는 이유 (audit 358) — 호출자가 스스로 주장한
  플래그는 바로 그 실패의 모양이다.
- `session_work_transitions.go` claim 근거 묶음 — 클레임은 태스크의 가장 최근 열린 턴에 있는
  지시문(assignment)에 묶여야 하고, 오래된 턴의 지시문을 오늘의 배정으로 읽으면 안 된다는
  것 (audit 360) — 감지 상태에서 재측정된 옛 턴이 신호가 된다.
- `session_work_transitions.go` claim 근거 묶음 — 「누군가 실제로 가져갔다」의 증거는 문장이 아니라
  플랫폼이 발급하는 클레임 토큰이고, 그 토큰을 스스로 주장할 수 없다는 것 (#150) — `started_at`
  만으로는 작성자가 지어낼 수 있다.
- `session_work_transitions.go` claim 근거 묶음 — 「work가 실제로 어딘가로 나갔다」의 증거는
  대상에 건네는 시점에 플랫폼이 쓰는 디스패치 기록이며, 의도 기록과 상태는 다르다는 것 (#150) —
  「보내진 상태」와 「보냈다는 기록」을 같은 것으로 보면 안 된다.
- `session_work_transitions.go` completion 근거 묶음 — 완료는 기준을 되읽는 것이 아니라 결과를
  말하는 것이고, 결과는 `response` 또는 `explanation` 둘 중 하나이며 침묵에서 추정하지 않는다는
  것 (audit 368) — 둘 다 NULL인 턴을 끝난 교환으로 읽으면 실행되지 않은 work가 완료를 삼킨다.
- `session_work_transitions.go` cancellation 근거 묶음 — 취소를 누군가의 진술로 다루고, 그 진술이
  부모의 장부 한 모양에 들어가는 이유 — 상태 이름을 친다고 문장이 만들어지지 않는다.
- `session_work_transitions.go` `taskHasAnInstruction` · `taskCarriesACancellation` ·
  `taskLatestTurnCarriesAnAssignment` · `taskCarriesAnOutcome` doc — 각 질문이 무엇의 증거가
  되는지와, 거절 사유를 「턴이 없다/턴이 닫혔다/턴에 지시문이 없다」로 나누는 이유 — 하나씩
  다르고 호출자가 각각 다르게 대응한다.
- `session_work_transitions.go` `coalesce` 주석 — `sum()` 이 0행에서 NULL 이 되어 정수 스캔이
  터지고, 그래서 「턴이 없다」는 거절이 닿지 않았던 것 — 이 버그의 결과가 거절 메시지였다.
- `session_work_transitions.go` `openReviewTarget` · `storedRequestOfTurn` ·
  `latestRequestTurnOf` · `workRequestDecision` · `decisionOfTurn` doc — 결정이 대상(무엇에 대한
  결정인가)과 최근 요청(사람이 마지막으로 말한 것) 기준으로 묶이는 이유, 그리고 부재가 보통
  경우여서 거부가 필요하다는 것 — 「마지막」이 아니면 사람이 바꾼 뒤에도 옛 답에 매단다.
- `session_work_turns.go` 헤더 — 턴 id가 데이터베이스 전역에서 올라가므로 id 순서가 곧 발생
  순서라 순번 컬럼·이전 턴 링크·턴별 상태가 없고, "아직 부모가 필요한가" 도 저장되지 않는
  이유 — 열을 뺀 설계의 근거가 데이터베이스 스키마에 없다.
- `session_work_turns.go` 헤더 — 선택지가 제시된 턴에 남는 이유 — 화면이 지금의 결정과 과거의
  기록을 같은 자리에서 보게 되는 방식.
- `session_work_turns.go` `workTurnTail` doc — 마지막 턴과 함께 총 개수를 주는 이유 — 개수는
  이름에 드러나지 않는다.
- `session_work_turns.go` `requireWorkTaskVersion` doc — `expected_version` 은 상태를 움직이지
  않지만(화면이 보여 주는 선택지를 무효화하지 않는다) `expected_turn_version` 이 실제 잠금이라는
 区别 — 두 값이 다른 일을 하는 이유가 코드 형태로는 드러나지 않는다.
- `session_work_turns.go` `patchWorkTurn` doc — 명시적 null 은 한 필드를 지우고, 없는 필드는
  그대로 두어 같은 턴의 질문을 지우지 않는다는 것 — 응답을 채울 때 질문이 지워지는 사고를
  막는 규칙이다.
- `session_work_turns.go` 턴 점유·반납 근거 묶음 — `started_at` 을 쓰는 것이 점유이고, 반납은
  `started_at` 을 지우는 것, 그리고 클레임 토큰이 점유·반납에 함께 묶여 있어 카운터만으로는
  잡히지 않는다는 것 — 두 번째 부모가 이미 하던 일을 다시 가져갈 수 있다.
- `session_work_turns.go` 종료된 턴의 필드를 재작성하지 않는다는 근거 — 사람이 이미 본
  응답과 답변이 원본 기록이며, 종료된 턴을 다시 여는 것은 `ended_at` 을 지우는 것뿐이고, 지울 수 없는 것은 방금 사람이 본 응답과 답변이며 나머지 정리만 가능하다는 것 —
  「무엇을 언제 고쳤는가」의 기록은 그 답변이 남아 있는 한 사라지지 않는다.
- `session_work_turns.go` `listWorkTurns` doc — 두 방향의 상한·커서 규칙이 왜 다른지, 그리고
  어떤 화면이 어느 방향을 요구하는지 — 같은 표를 두 가지로 읽는 계약이다.
- `session_work_turns.go` 페이징 근거 묶음 — limit+1 행이 「더 있다」의 신호일 뿐이고 커서는
  페이지 안의 마지막 행, 0 상한이 「가장 최근 페이지」이며, 턴 레인의 카운터가 페이지와
  함께 오는 이유 — 두 번째 호출로 읽으면 그 사이에 다른 부모가 움직인다.
- `session_work_turns.go` `dispatchWorkTurn` doc — 외부 시스템으로 건넨 키와 의도를 턴 필드가
  아닌 부모의 장부에 두는 이유(턴에는 사람이 말한 것과 들은 것만 남는다), 그리고 다른 키로의
  재전송을 거절하는 이유 — 먼저 나갔을 수 있는 외부 동작을 두 번 하지 않기 위해.
- `session_work_turns.go` 디스패치 근거 묶음 — 종료된 턴에 대한 의도는 권한이 아니고, 턴을
  든 부모만 그 턴에的行为할 수 있으며, 키는 외부 시스템이 중복 제거하는 기준이라 이름이
  움직이면 안 된다는 것 — 세 가지가 각각 「누가, 언제, 무엇을」을 막는다.
- `session_work_turns.go` `refuseQuestionOutsideReview` doc — 사람에게 묻는 길이 `task_review_open`
  하나뿐이고, 그 외의 경로로 쓰면 대기 중인 사람이 없는 태스크에 결정이 놓인다는 것 —
  옛 질문을 지우는 것은 아무것도 묻지 않으므로 허용된다.

## 남기는 형태 — 포인터

- `session_work_turns.go` 헤더와 `requireWorkTaskVersion` -> `session_work_guard.go`
  (클레임 토큰과 compare-and-swap 은 그쪽이 들고 있다)
- `session_work_transitions.go` 헤더 -> `docs/prd/` 의 제품 상태 도형과 감사 기록

## 원장 반영

- 두 행의 판정 칸이 `완료` 로 바뀌고, 줄 수와 지문이 머지된 main 의 실측과 같다.
  (`session_work_transitions.go` 269줄 `6e7c10f20247` · `session_work_turns.go` 103줄 `daea969eb14e`)
- 다른 원장 행은 건드리지 않았다 — 남은 몫은 원장에 `—` 로 남아 감지 단계가 다음 슬라이스로 잇는다.

