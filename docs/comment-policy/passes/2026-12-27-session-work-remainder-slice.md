# 2026-12-27 주석 필요성 판정 패스 — 세션 작업 읽기·도구·시험 슬라이스

## 범위

원장 L 표면 6행 / 주석 395줄 (제거 5 · 유지 390).

정의 「판정 슬라이스」 의 400줄 예산 안이다. 미판정 풀 가운데 **열린 형제 task 의 계획 대조표가 그 행을
「닫음」 으로 잡지 않고, 그 행의 파일을 고치는 열린 PR 도 없고, 그 행을 `완료` 로 올리는 열린 PR 의
원장 패치도 없는** 몫만 가져왔다. 같은 축의 남은 행 `data-plane/cmd/agent/session_work_write_replies_test.go`
(10줄) 은 이 묶음에 더하면 405줄이 되어 예산을 넘기므로 다음 슬라이스 몫으로 남긴다.

| 원장 행 | 파일 | 주석 줄(판정 전) | 지문(판정 전) | 주석 줄(판정 후) | 지문(판정 후) |
| --- | --- | ---: | --- | ---: | --- |
| L | `data-plane/cmd/agent/session_work_views.go` | 174 | `cca81f57f71e` | 173 | `6078dc6a1636` |
| L | `data-plane/cmd/agent/session_work_tools.go` | 49 | `677854d25fff` | 49 | `677854d25fff` |
| L | `data-plane/cmd/agent/session_work_transition_test.go` | 66 | `179c30c39330` | 64 | `e8a37fef93c9` |
| L | `data-plane/cmd/agent/session_work_round_retire_test.go` | 63 | `13011b9c45fa` | 61 | `edd6557e0a0a` |
| L | `data-plane/cmd/agent/session_work_collect_test.go` | 30 | `621f34268a01` | 30 | `621f34268a01` |
| L | `data-plane/cmd/agent/session_work_terminal_contract_test.go` | 13 | `9b86b1652768` | 13 | `9b86b1652768` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `session_work_views.go` — 파일 머리 주석 | 앱 → 워크로드 에이전트 → 사이드카의 세 홉은 SQL도 도구 호출도 싣지 못하므로 사람이 볼 수 있는 것이 이 파일이 투영한 것뿐이다 — 어느 뷰를 어느 경로로 보여줄지의 결정은 코드만으로는 드러나지 않는다. |
| 2 | `session_work_views.go` — 파일 머리 주석(담는 것과 담지 않는 것) | 회차 수와 최신 턴은 사람마다 호출 하나씩 걸어야 알던 사실이고, 부모 기장(claim token·operation key·dispatch state)은 다른 시스템에 넘긴 것이지 사람이 읽는 것이 아니다 — 투영 범위 자체가 여기서 정해진다. |
| 3 | `session_work_views.go` — `reviewAnswerReviewStatus` · `reviewAnswerReceiptStatus` | 이 경로가 새 status를 만들지 않고 이미 둘 사이만 옮긴다는 사실(단계 정의는 `session_work.go` 의 `workStatuses`)이 상태 이름의 정체를 밝힌다. |
| 4 | `session_work_views.go` — `workOpenTurns` 구조체 | waiting은 아무도 안 든 요청이고 running은 부모가 집었지만 끝나지 않은 것인데, 턴이 없는 작업이 보통의 경우라 개수가 absent가 아니라 0으로 온다는 계약을 말한다. |
| 5 | `session_work_views.go` — `coalesce` | `sum()` 이 0행에서 NULL이고 NULL을 int로 스캔하면 실패해, 읽는 사람이 가장 볼 만한 작업에서만 페이지가 500이 된다는 사실 — 이 한 줄이 없으면 결함이 남는다. |
| 6 | `session_work_views.go` — `storeReviewAnswerAsTurn` 머리 주석 | 답이 다음 턴이 되는 경로, review 상태에서만 받는 이유, 끝난 작업은 `task_closed` 로 거절하는 이유, 같은 id·같은 말은 같은 턴·다른 말은 conflict 라는 멱등성 규칙 — 이 계약이 없어도 코드는 되지만 규칙의 경계가 사라진다. |
| 7 | `session_work_views.go` — `storeReviewAnswerAsTurn` 머리 주석(되풀이 답) | 되풀이 답은 이미 있는 턴에서 답해 거절 경로를 다시 타지 않는다 — 답이 도착하지 않았던 앱의 재시도가 그때까지 옮긴 작업 때문에 거절당하거나 부모가 다시 가져간 작업을 큐에 되돌릴 수 없다는 이유다. |
| 8 | `session_work_views.go` — `choiceTurn` 규칙 | 사람이 고른 것은 지금 열려 있는 리뷰가 내놓은 선택지여야 하고, 화면을 열어둔 사이에 작업이 넘어가면 그 고르기는 거부된다 — 이 규칙은 화면 어느 쪽의 규칙인지 코드만으로는 드러나지 않는다. |
| 9 | `session_work_views.go` — `turnOfOriginSource` 매핑 | 개명 전 라우트가 저장한 id도 그 저장소의 재요청이지 두 번째 답이 아니다 — 이 매핑이 없으면 옛 행이 새 답으로 두 번 세어진다. |
| 10 | `session_work_views.go` — `workStatusAsShown` 호출 앞(종료된 작업) | 끝난 작업은 요청을 받지 않는다(AC-N7) — 마지막 상태가 사람에게 말한 그대로라 여기서 아무것도 움직이지 않는 이유를 말한다. |
| 11 | `session_work_views.go` — 리뷰 상태 검사 앞 | 판단은 이 저장소의 턴이 생기기 전에 난다 — 넣는 insert가 최신 턴을 바꾸므로, 계획·실행 중인 작업에 대한 말은 채팅으로 가야 하고 monitor가 의미를 추측할 턴에 얹으면 안 된다. |
| 12 | `session_work_views.go` — `choiceTurn != nil` 분기 | 고른 것은 자신이 답한 리뷰를 이름으로 대고 선택지는 리뷰 중에만 제공되므로 여기서 오는 고르기는 지나간 화면의 것이다 — 이게 stale 분류로 가야 사람이 쓴 말을 지키고 다시 읽게 된다. |
| 13 | `session_work_views.go` — 수신 상태 이동 호출 앞 | 수신 상태를 턴 insert보다 먼저 옮겨야 하는 이유(SQLite 턴 fence에 요청 텍스트 예외가 없다), 실패하면 같은 트랜잭션에서 되돌아온다는 사실 — 순서 계약이라 코드 형태만으로는 알 수 없다. |
| 14 | `session_work_views.go` — `recordTurnOrigin` 앞 | 어디서 왔는지가 독립 기록이어야 재요청이 두 번째 턴이 되지 않고 사람이 이 대화를 앱을 통해 쓴 것으로 읽히는 이유가 분명해진다 — 고른 문장이 턴의 요청으로 실리는 이유까지 함께 담는다. |
| 15 | `session_work_views.go` — 결정 기록 앞 | pick에 선언된 action이 있을 때만 결정을 기록한다 — 자유 텍스트는 사람의 말이고 action 없는 선택지는 보낼 문장이지 결정이 아니다, 그래서 이 둘은 결정 행이 없고 terminal 호출이 거절한다. |
| 16 | `session_work_views.go` — `workGuards` 호출 앞 | 사람의 요청이라도 턴 집합이 바뀌었으니 턴 레인의 카운터도 움직인다 — 부모가 예전 값을 들고 있으면 이번 턴을 보지 않고 다음 턴을 쓰게 된다. |
| 17 | `session_work_views.go` — `receiveReviewAnswerOnReviewTask` 머리 주석 | 수신 상태 이동이 무엇을 하고 무엇을 건드리지 않는지(열린 질문·선택지·설명·완결 기준·부모 기장·다른 status)와 깨우지 않는 이유(모니터 레인 전달은 별도이며 이미 `planned` 인 status를 다시 볼 수 없다) — 경계가 코드로 다 드러나지 않는다. |
| 18 | `session_work_views.go` — `receiveReviewAnswerOnReviewTask` 머리 주석(CAS) | compare-and-swap이 화면에 보인 값이 아니라 저장된 단어와 읽은 버전에 걸리는 이유(디스크만이 다른 쓰기가 움직일 수 있는 자리다) — optimism을 버리는 근거다. |
| 19 | `session_work_views.go` — `receiveReviewAnswerOnReviewTask` 머리 주석(왜 여기인가) | 요청과 상태가 한 사실이므로 앱의 두 번째 호출이 요청만 저장하고 상태 이동을 실패시킬 수 없다 — 앱이 자기 사본을 먼저 바꾸면 다른 사람이 이미 가져간 작업을 되돌려 칠할 수 있다. |
| 20 | `session_work_views.go` — `receiveReviewAnswerOnReviewTask` 머리 주석(버전) | 버전이 상태와 함께 움직이는 이유(상태는 사건이 아니라 새로운 상태다)와 부모가 예전 값을 들고 있으면 다시 읽으라는 알림 — 이벤트와 상태의 구분이 여기서만 적힌다. |
| 21 | `session_work_views.go` — UPDATE 뒤의 주석 | 읽은 status가 WHERE에 들어가고 행 수를 확인한다 — 아무것도 안 맞은 이동을 경합 손실로 보고해야 조용히 통과하지 않는다. |
| 22 | `session_work_views.go` — `workStatusAsShown` 머리 주석 | 화면에 보이는 단어를 읽기 경로에 물어 재는 이유와 JSON으로 읽는 이유(어느 구조체가 status를 담는지는 status 도메인의 일) — 화면과 어긋날 수 없다는 계약이다. |
| 23 | `session_work_views.go` — `workStatusAsShown` 머리 주석(이미지) | status 단어의 접힌 판을 읽는 위치가 어디에 있든 그대로 읽어야 이 경로가 그 분류의 사본을 갖지 않게 된다 — 드리프트 방지 근거다. |
| 24 | `session_work_views.go` — `checkReviewAnswerChoiceTurn` 안의 선택지 대조 | 결정은 문장이 아니라 인덱스로 기록되는 이유(같은 문장 둘이 다를 수 있다) — 무엇이 선택지였는지 복원할 수 있게 하는 근거다. |
| 25 | `session_work_views.go` — `workTaskView` 구조체 | agreed 열과 회차 수·최신 턴 두 사실을 한 번에 주는 이유와 `Migrated` 가 원장 이력과 부모 기장의 존재를 말하는 이유 — 후자(created after the cutover)는 다르다. |
| 26 | `session_work_views.go` — `workTurnView` 구조체 | `Origin` 값의 계약(빈 값·`user_request`·`review_answer`·`app_request`)과 claim token·operation key·dispatch state를 담지 않는 이유 — 사람이 보는 것과 부모의 것의 경계다. |
| 27 | `session_work_views.go` — `workTasksView` | 이관이 진행 중이면 읽기를 거부한다 — 이동 중에 읽은 페이지가 턴이 아직 오지 않은 작업을 보여줄 수 있다. |
| 28 | `session_work_views.go` — `taskCameFromLedger` 앞 | `Migrated` 는 "기록이 있다"가 아니라 "원장 이력이 있다"다 — 새로 만든 작업에도 부모가 승인 범위를 기록하므로 이걸 뒤집으면 없는 원장 이력을 안내하게 된다. |
| 29 | `session_work_views.go` — `workTurnsView` | 작업이 있어야 한다 — 없는 작업의 빈 페이지는 "턴이 아직 없다"로 읽혀 호출자의 잘못된 id를 감춘다. |
| 30 | `session_work_views.go` — 턴 페이지의 작업 동봉 | 설명과 완결 기준을 함께 보여주는 이유와 두 번째 호출이 다른 버전을 볼 수 있다는 사실 — 읽는 화면의 일관성이 여기서만 보장된다. |
| 31 | `session_work_views.go` — `order` 전달 | 정렬 방향이 커서와 함께 가는 이유(오래된 순 페이지와 최신 순 페이지를 바꿔 읽지 않게) — 페이지의 방향이 사라지는 것을 막는다. |
| 32 | `session_work_views.go` — `workTurnOriginExported` | 롤백을 거쳐 다시 들어온 턴은 이 세션이 쓴 턴이다 — 내보낸 이름을 읽기 뷰에 넣으면 사람이 다른 곳에서 온 대화로 알게 된다. |
| 33 | `session_work_tools.go` — 파일 머리 주석 | 모든 변경이 작업의 버전을 가져오고, 턴 쓰기는 버전을 올리지 않지만 일치해야 하므로(턴은 사건이지 새 상태가 아니다) 두 부모가 같은 턴을 동시에 쓸 수 없다는 동시성 계약이 여기서만 적힌다. |
| 34 | `session_work_tools.go` — `workToolDefinitions` | `lane` 매개변수가 무엇인지(등록한 관리자 레인, 단일 레인 관리자는 빈 값 — 릴레이가 열거할 것이 없고 기록은 그 레인이 쓸 수 있다)(AC-N11) — 빈 값의 의미가 없다면 호출자가 오게 만든다. |
| 35 | `session_work_tools.go` — `workSurfaceTail` 머리 주석 | 도구 표면의 순서가 의도된 것(기록의 호출 뒤, 취소 일회성, 모니터에 넘기는 두 호출)이라는 사실과 전이에서 온 것은 다시 제시하지 않는다는 결정(오른쪽 파일과 `workRemovedTools`) — 순서가 계약이다. |
| 36 | `session_work_tools.go` — `workSurfaceTail` 머리 주석(일회성의 자리) | 취소 일회성은 실행의 일부가 아니라 읽고 한 번 도는 것이므로 기록의 호출 뒤에 온다 — 표면에서 무엇이 무엇인지는 이름으로 드러나지 않는다. |
| 37 | `session_work_tools.go` — 리뷰 세 호출의 배치 | 리뷰 호출은 기록의 호출 뒤·인계 앞에 온다(작업 하나의 상태에 대한 것이므로 읽는 순서가 전제를 만든다) — 리뷰에서 빼는 호출이 없고 사람의 제출 요청은 요청 경로로 온다는 결정도 함께 적혀 있다. |
| 38 | `session_work_tools.go` — 취소 일회성의 배치 | 취소는 살아 있는 작업에 대해 누가 하는 이동이 아니라 이미 있는 작업에 대한 이관이라 리뷰 뒤에 온다 — 순서의 이유다. |
| 39 | `session_work_tools.go` — 직접 들기·반내주기 호출의 배치 | 이 두 호출은 인계 옆에 있는 이유(같은 질문의 두 답 — 큐를 거치거나 이 레인이 실어 온다) — 표면의 구성이 의도를 드러낸다. |
| 40 | `session_work_tools.go` — 버전 없는 읽기 | 이름을 특정하지 않는 읽기에는 잡을 버전이 없다 — 호출자가 무엇을 붙들어야 하는지 모르면 이 규칙을 모른다. |
| 41 | `session_work_tools.go` — 수집 호출의 버전 예외 | 수집은 플랫폼이 읽은 것을 쓰는 것이지 호출자가 결정한 것이 아니라 다시 부르는 것은 두 번째 변경이 아니라 반복이다 — 그래도 턴 카운터는 움직인다. |
| 42 | `session_work_tools.go` — 기장 레인의 카운터 | 기장에는 자기 카운터가 있고 작업 버전을 받지 않는다 — 기장은 작업에 대한 메모이지 새로운 상태가 아니다. |
| 43 | `session_work_tools.go` — `validateWorkLegacyInput` | details JSON의 모양은 이 코드의 일이 아니지만 크기는 이 코드의 일이다 — 슬롯 저장 예산이 세션 아카이브와 공유되므로 기록이 출력 아카이브가 되어서는 안 된다. |
| 44 | `session_work_collect_test.go` — `workObservationDDLVersion7` | 이 이미지가 만들지 않는 관측 테이블 DDL을 슬롯을 세우는 데만 쓴다는 사실 — 시험이 옛 모양을 만들어 내는 이유다. |
| 45 | `session_work_collect_test.go` — `TestAVersionSevenSlotCarriesItsObservationsOver` 머리 | 옛 슬롯이 작업자 답을 관측 행에 두었고, 여는 것이 아직 사실인 것만 지금의 기록으로 옮기고 나머지를 버린다(수령증·작업자 종료는 디스패치 기록으로, 수락된 seq·최종은 열린 턴으로, 최근 판단은 완결 판정으로) — 옮기는 대상이 무엇인지 코드만으로는 알 수 없다. |
| 46 | `session_work_collect_test.go` — `TestAVersionSevenSlotCarriesItsObservationsOver` 머리(턴이 열린 채 남는 이유) | 옛 이미지가 챙긴 수령증은 그 pod와 함께 사라졌으므로 턴은 열린 채 남고 기록만으로 나중에 닫힌다 — 닫힘의 근거가 달라졌다. |
| 47 | `session_work_collect_test.go` — 슬롯을 옛 모양으로 되돌리는 주석 | 답은 관측 행에만 있고 턴에도 디스패치 기록에도 모인 것이 없다는 상태를 시험이 명시적으로 만든다 — 전제 조건이 코드에는 없다. |
| 48 | `session_work_collect_test.go` — 수집 뒤의 주석 | 읽던 레인은 다시 불리지 않는다 — 기록이 종료를 갖고 있으니 같은 일을 다시 시키지 않는다. |
| 49 | `session_work_collect_test.go` — `TestTypedResultsAreRefusedEverywhere` 머리 | 어떤 턴에서도 입력된 결과를 받지 않는다 — 새 턴에는 실릴 작업자가 없고 요청은 부모의 답을 수집할 때 닫힌다. |
| 50 | `session_work_collect_test.go` — 아무에게도 넘겨지지 않은 턴 | 이 턴은 아무에게도 handed되지 않았고 요청도 아니므로 수집할 것이 없다 — 거절이 기대값인 이유다. |
| 51 | `session_work_collect_test.go` — `TestACollectedReceiptCannotBeDeclaredNotAccepted` 머리 | 수집된 수령증은 디스패치가 도착했다는 증거이므로 "첫 것이 도착하지 않았다"는 탈출구가 닫힌다 — 규칙의 경계다. |
| 52 | `session_work_collect_test.go` — `TestACompletionVerdictQuotesTheTasksCriteriaAsTheyAreNow` 머리 | 모니터는 작업의 완결 기준을 지금 모습으로 인용한다 — 과거 기준의 사본이 없어, 결과가 왔을 때의 기준으로 인용한 판정은 작업이 다른 말을 하면 거절된다. |
| 53 | `session_work_collect_test.go` · `session_work_round_retire_test.go` · `session_work_terminal_contract_test.go` · `session_work_transition_test.go` — `unmigratedSlot` 앞 주석 | 아직 옛 기장을 가진 슬롯은 소유자가 바꿀 때까지 그것을 갖고 있고 현행 스키마는 더 이상 만들지 않는다 — 시험이 옛 모양을 일부러 만드는 이유가 네 시험 파일에 공통으로 있다. |
| 54 | `session_work_collect_test.go` — `TestAVersionEightSlotRenamesItsCompletionChecks` 머리 | 옛 슬롯이 판정어를 담던 이름과, 여는 것이 표를 행째 바꾸고 슬롯을 현행 버전으로 옮기는 것, 두 표를 같이 가진 슬롯은 아무것도 바꾸지 않고 거절 — 표 이름 변경과 멱등성이 코드만으로는 드러나지 않는다. |
| 55 | `session_work_round_retire_test.go` — `roundWalk` | 모니터가 지금 하는 한 회차의 절차(계획된 일과 실행 중인 일을 각각 cursor로 나눠 읽고 그 페이지의 모든 작업의 열린 턴을 같은 방식으로 읽는다)와, 열린 페이지가 빈 작업은 등록 사례로 턴 0으로 답한다는 규칙 — 절차 자체가 계약이다. |
| 56 | `session_work_round_retire_test.go` — `armRetiredRosterTripwire` | 은퇴한 표를 모두 실패하게 하면서 행은 보존하는 방법(표를 옆으로 옮기고 아무도 만들지 않는 뷰를 대신 놓는다) — 이 테스트 장치의 작동 방식이라 시험의 성립 조건이다. |
| 57 | `session_work_round_retire_test.go` — `armRetiredRosterTripwire`(순서 제약) | 모든 rename이 모든 뷰보다 먼저여야 한다 — `ALTER TABLE RENAME` 이 이미 있는 뷰를 다시 파싱해 먼저 armed 된 tripwire에 걸린다. |
| 58 | `session_work_round_retire_test.go` — `disarmRetiredRosterTripwire` | 행을 자기 이름으로 되돌려 arming이 사람이 가진 것을 바꾸지 않았음을 시험이 증명할 수 있게 한다 — 순서도 같은 이유다. |
| 59 | `session_work_round_retire_test.go` — `TestTheRosterTripwireActuallyTrips` | 양수 대조군이다 — 아무것도 못 잡는 tripwire는 아무 말 없이 통과로 보이므로, 명시적으로 명단을 건드려 읽기와 쓰기가 모두 실패하는지 확인한다. |
| 60 | `session_work_round_retire_test.go` — `TestARoundTouchesNothingOfTheRetiredRoster` | 한 회차 전체(회차·예약·감사·사람의 읽기·재시작)가 tripwire를 armed한 채 돌아가고 명단을 읽지도 쓰지도 않는다 — 닿으면 조용히 통과하지 않고 실패한다. |
| 61 | `session_work_round_retire_test.go` — 옛 이미지의 명단을 든 슬롯 | 슬롯이 옛 이미지의 명단을 행까지 갖고 있다는 사실 — 시험이 만드는 전제다. |
| 62 | `session_work_round_retire_test.go` — 회차·예약·감사·사람의 읽기·재시작 각 단계의 주석 | 각 단계가 명단을 건드리지 않는다는 기대를 단계별로 고정한다 — 한 문장짜리 기대는 시험이 실패할 때 어느 단계인지 알려 준다. |
| 63 | `session_work_round_retire_test.go` — 재시작 주석 | 재시작은 슬롯을 열면서 명단을 되살리지도 읽지도 않는다 — 드롭이 재시작 뒤에도 살아 있는지 확인하는 지점이다. |
| 64 | `session_work_round_retire_test.go` — `TestARoundRunsWithTheRetiredTablesGone` | 표가 완전히 없어진 상태에서도 회차가 돌고 재시작이 그 표를 다시 만들지 않는다 — 게이트 드롭이 슬롯을 남기는 상태가 이 이미지가 열 수 있어야 하는 상태다. |
| 65 | `session_work_round_retire_test.go` — 드롭 명령 앞 주석 | 이 이미지가 만든 DB는 그 표를 처음부터 갖고 있지 않았지만 시험이 사후 상태를 가정한 것이 아니라 명시적으로 드롭한다 — 시험이 주장하는 상태를 스스로 만든다. |
| 66 | `session_work_round_retire_test.go` — 재시작 뒤 확인 주석 | 재생성되려면 여는 시점이라 드롭 직후가 아니라 실제 재시작 뒤에 확인한다 — 검사의 시점이 성립 조건이다. |
| 67 | `session_work_round_retire_test.go` — `TestRetiredRosterCallsAreAnsweredWithTheWalk` | 은퇴한 두 호출이 모든 레인의 목록과 디스패치에서 사라지고, 옛 목록을 가진 모니터는 "unknown tool"이 아니라 이를 대체하는 두 회차를 안내받는다 — 저하가 아니라 대체다. |
| 68 | `session_work_round_retire_test.go` — 남은 호출 주석 | 남은 하나는 모니터 레인에 그대로 있다 — 무엇이 남는지의 계약이다. |
| 69 | `session_work_round_retire_test.go` — `TestWorkRoundBackupGatesTheDrop` 머리 | 백업이 드롭을 막는다(자기 완결 사본, 자체 무결성 검사 통과, 드롭 대상 행이 그 안에 있음 — 하나라도 안 맞으면 드롭은 거절하고 슬롯은 표를 유지한다) — 드롭의 전제 조건이다. |
| 70 | `session_work_round_retire_test.go` — 검증되지 않은 보고 / 다른 슬롯의 보고 | 검증되지 않은 보고는 아무것도 허가하지 않고, 다른 슬롯에 대한 보고는 이 슬롯에 물릴 수 없다 — 드롭 게이트가 지켜야 할 두 경계다. |
| 71 | `session_work_round_retire_test.go` — 복원된 사본 주석 | 사본은 독립적으로 복원된다(따로 열었을 때 자체 무결성 검사를 통과하고 은퇴 행과 agreed 기록을 그대로 갖고 있다) — 백업의 정의가 이 문장에 있다. |
| 72 | `session_work_round_retire_test.go` — 드롭 실행 주석 | 드롭은 명단과 그 명단만 쓰던 인덱스(이번 이미지가 만들지 않은 정산기의 것까지)를 가져가고 다른 것은 건드리지 않는다 — 삭제 범위의 경계다. |
| 73 | `session_work_round_retire_test.go` — 헤더 보존 주석 | 헤더(스키마·행·그 행의 값)는 보존된다 — 무엇이 남아 있어야 하는지의 계약이다. |
| 74 | `session_work_round_retire_test.go` — 재적용 주석 | 이미 드롭된 슬롯에 대한 재시도는 두 번째 드롭도 오류도 아닌 같은 답이다 — 드롭의 멱등성이 계약이다. |
| 75 | `session_work_transition_test.go` — 파일 머리 주석 | 공유 헬퍼가 DB를 직접 읽고 쓰는 이유(옛 이미지가 남긴 DB가 시험 대상이고 그 도구들은 이 이미지에 없어 raw SQL만이 그 상태를 만들 수 있다) — 시험 방식의 정당성 근거다. |
| 76 | `session_work_transition_test.go` — `workRows` | 여러 행을 주는 질의에 대한 `workRow` 버전 — 공용 헬퍼의 구분이다. |
| 77 | `session_work_transition_test.go` — `seedRetiredSlot` | 옛 이미지의 이관이 남긴 DB를 만든다(레코드, 옛 2열 모양의 meta 행, 이관의 단계 로그와 원본 사본) — 이 이미지의 일이 무엇을 버리는지 시험이 만들어 낸다. |
| 78 | `session_work_transition_test.go` — `TestOpeningAPastSlotEndsTheTransitionRecords` 머리(AC-N10) | 이동이 끝나니 관리하기 위해 있던 모든 것(단계 로그·원본 사본·전이 상태)이 사라진다 — 여는 시점에 단계가 실행되므로 부모가 부를 것이 없고 관리 도구도 남지 않는다. |
| 79 | `session_work_transition_test.go` — 보통 읽기가 단계를 실행한다는 주석 | 전이 도구가 없어 보통 읽기가 단계를 실행한다 — 도구가 더는 없다는 사실의 결과다. |
| 80 | `session_work_transition_test.go` — 은퇴 단계가 최종 모양에 닿는다는 주석 | 은퇴 단계는 최종 모양에 닿고 그 옆 펜스는 다음 open의 단계다(AC-N15) — 슬롯이 한 버전씩 올라가는 규칙이다. |
| 81 | `session_work_transition_test.go` — 이관이 실은 작업은 그대로라는 주석 | 이관이 실어온 작업은 그대로이고 이관의 기장만 사라진다 — 삭제 범위를 정하는 근거다. |
| 82 | `session_work_transition_test.go` — 단계 뒤에도 쓰기가 된다는 주석 | 단계 뒤에도 쓰기가 동작한다(재건된 meta 행에 대해) — 메타 행 재건이 무엇을 보장하는지 말한다. |
| 83 | `session_work_transition_test.go` — 다시 여는 것은 같은 답 | 단계는 멱등이고 두 번째 open이 움직이지 않은 버전을 움직이지 않는다 — 재시작 안전성의 계약이다. |
| 84 | `session_work_transition_test.go` — `TestANewSlotIsBornPastTheMove` 머리 | 새 슬롯은 이동을 지나친 상태로 태어난다(최종 버전, 전이 표 없음, 상태 컬럼 없음) — 새 슬롯의 시작 모양이 계약이다. |
| 85 | `session_work_transition_test.go` — `TestOpeningAFencedSlotDropsTheTransitionFence` 머리 | AC-N15 이미지가 남긴 전이 펜스(의도 표와 상태 변경을 abort하는 두 트리거)를 여는 시점에 먼저 내려야 한다 — 이 이미지는 의도 행을 쓰지 않으므로 그렇지 않으면 모든 상태 이동이 SQLite abort에 걸린다. |
| 86 | `session_work_transition_test.go` — 여는 뒤 첫 쓰기 | 여는 뒤 첫 쓰기는 의도 행 없는 상태 이동을 한다 — 옛 update 트리거가 abort했을 것을 시험이 보여 준다. |
| 87 | `session_work_transition_test.go` — `TestASlotStillHoldingTheLedgerIsRefusedRatherThanServedEmpty` 머리 | 이관이 닿지 않은 슬롯의 보호 — 이 이미지에 문이 없으므로 정직한 답은 업그레이드 경로를 이름 붙인 거절이지, 눈앞의 행들을 감춘 빈 페이지가 아니다. |
| 88 | `session_work_transition_test.go` — 거절이 업그레이드 경로를 실어야 한다는 주석 | 상태 보고가 더는 없어 경로를 들을 곳이 사라졌다 — 거절 문구가 무엇을 담아야 하는지의 근거다. |
| 89 | `session_work_transition_test.go` — 거절은 쓰기에도 거절 | 원장은 그것을 읽을 이미지를 위해 그대로 둔다 — 거절의 경계가 쓰기까지라는 사실이다. |
| 90 | `session_work_transition_test.go` — `TestASlotLeftMidMoveIsRefusedWithAnUpgradePath` 머리 | 버전 1에 원장 없이 남은 슬롯은 끝내지 못한 이동이다 — 이 이미지는 무엇을 이관했는지 복원할 수 없어 상태를 지어내지 않고 거절하며 그것을 읽을 이미지를 이름 붙인다. |
| 91 | `session_work_transition_test.go` — `TestAnUnknownSchemaVersionIsRefused` 머리 | 이 이미지가 모르는 버전은 이 이미지의 컬럼으로 읽지 않고 거절한다 — 반대 방향의 같은 문(오래 이미지가 새 DB를 거부한다)이 이것을 대칭으로 만든다. |
| 92 | `session_work_transition_test.go` — `TestNoTransitionToolSurvivesUnderAnyName` 머리 | 전이가 제공하던 모든 도구가 사라졌고 다른 이름으로 다시 제시되지도 않는다 — 제거의 범위가 이름의 변경까지 포함한다는 계약이다. |
| 93 | `session_work_transition_test.go` — 이름이 표면 전체라는 주석 | 이름 목록이 표면 전체라 바뀐 대체품이 여기서 보인다 — 검출 방법이 계약이다. |
| 94 | `session_work_transition_test.go` — 살아남은 도구가 길을 알려주지 않는다는 주석 | 제거된 호출로 가는 길이라고 알리지 않는다 — 새 이름으로 오는 대체품의 방법이 막힌다. |
| 95 | `session_work_transition_test.go` — `TestCallingARemovedToolIsAnsweredWithoutANewTool` 머리 | 제거된 이름은 Go 함수가 아니라 `tools/call` 로 온다 — 거절이 그 경로를 견뎌야 하고 일반 "unknown tool"이 아니어야 하며 죽은 이름을 가리키지도 않아야 한다. |
| 96 | `session_work_transition_test.go` — 인용 자체를 제외한다는 주석 | 죽은 이름 하나가 다른 이름의 접두사일 수 있어(접두사가 아니라) 거절이 인용한 이름을 통째로 뺀다 — 오탐 없는 대조 방식의 근거다. |
| 97 | `session_work_transition_test.go` — `TestOpeningASlotPastTheMoveClearsTransitionLeftovers` 머리 | 최종 단계를 지난 슬롯도 전이 표를 가질 수 있다(옛 이미지가 나중 버전을 써도 그 표를 안 지웠을 수 있다) — 여는 것이 표를 지워 아무도 읽어돌 필요가 없고 기록과 기장은 그대로 둔다. |
| 98 | `session_work_terminal_contract_test.go` — 취소는 완료만큼 최종 | 취소된 작업에도 사람의 요청이 거절된다 — ended 와 cancelled 의 동치가 계약이다. |
| 99 | `session_work_terminal_contract_test.go` — `TestTerminalCompletedResultIsNotReopened` 머리 | 완료된 결과에는 정정 수단이 없다 — 턴 쓰기로 질문·선택지를 붙일 수 없고 요청도 저장되지 않고 리뷰도 다시 열리지 않는다. |
| 100 | `session_work_terminal_contract_test.go` — 계획된 작업에 질문은 못 단다는 주석 | 지금 여기서 어떤 쓰기도 계획된 작업에 질문을 붙일 수 없다(옛 이미지는 가능했고 그 두 선택지가 한 문장을 나눠 가질 수 있었다) — 행은 그 이미지가 남긴 모양 그대로 쓰고 거기서 한 고르기는 여전히 거절된다. |
| 101 | `session_work_terminal_contract_test.go` — 자유 텍스트는 거절된 고르기의 재사용이 아니다 | 같은 id 아래 자유 텍스트는 거절된 고르기의 재사용이 아니다(아무것도 남지 않았다) — 그것은 자기 자리에서(계획 상태, 아무도 답을 기다리지 않음) 거절된다. |

## 제거 목록

| # | 주석 | 이미 그 내용을 말하는 곳 |
| --- | --- | --- |
| 1 | `session_work_views.go` — `checkReviewAnswerChoiceTurn` 의 doc 주석 | 함수 이름과 `stale_choice` 오류 코드 — 지나간 화면의 고르기를 거절한다는 사실은 코드에 그대로 있다. |
| 2 | `session_work_transition_test.go` — `mustWorkView` 의 doc 주석 | 헬퍼 이름(`must` + `work` view)과 그 본문 — 세션 밖의 읽기 경로로 읽는다는 사실은 호출부가 이미 말한다. |
| 3 | `session_work_round_retire_test.go` — `disarmRetiredRosterTripwire` 호출 앞의 주석 | 바로 이어지는 `SELECT count(*)` 단언 — "사람이 가진 것이 그대로"라는 말은 단언이 그대로 말한다. |
| 4 | `session_work_round_retire_test.go` — 드롭 뒤 남은 기록을 세는 단언 앞의 주석 | 같은 단언의 `count(*)` 비교 — "중요한 것이 다 남아 있다"는 말은 어느 것이 남아 있어야 하는지를 단언이 정하지 않는다. |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 제거 5줄은 전부 주석이다 — 실행 코드·단언·시험 입력은 한 줄도 바뀌지 않았다(코드 동작과 시험 입력이 변하지 않는다).
- `gofmt -l` 은 건드린 세 파일에서 출력 없음.
