# 2026-12-12 세션 작업 기동·요청·전이 회귀 표면 — 주석 필요성 판정 패스

- **패스 대상**: 원장 L 표면 3행 360줄(판정 전 실측) → 판정 후 350줄 — `data-plane/cmd/agent/session_work_relay_wake_test.go` 189줄 ·
  `data-plane/cmd/agent/session_work_request_receipt_test.go` 109줄 ·
  `data-plane/cmd/agent/session_work_transition_test.go` 52줄
- **판정 결과**: **360줄 판정 — 제거 10 · 유지 350**
- **기준**: 모델 정의 「판정 기준 (고정부)」의 필요성 시험 — "이 주석을 지우면, 이 코드를 고치러 온 사람이
  틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?" + 「사유를 한 문장으로
  댈 수 없으면 지운다」 + 「유지는 기록으로 끝난다」

## 제거 목록 (10줄)

| 파일 | 무언가 | 제거 이유 | 이미 말하는 곳 |
| --- | --- | --- | --- |
| `session_work_relay_wake_test.go` | `TestConcurrentRequestsOnOneTaskAreNeverLostAndNeverHandedOverTwice` 머리말의 "Both are correct, and an earlier version of this test asserted the second as though it were the only answer — which passed alone and failed the moment the two changes met." (2줄) | **변경 경위 재진술** — 옛 판정이 왜 바뀌었는지의 서술. git 이력과 PR 에 남는다 | 바로 위 "Where nothing moves the status, all of them are owed one." |
| `session_work_relay_wake_test.go` | `wakeAfterReceiptTaskRow` doc 의 "An earlier version of this file wrote this column after the storing transaction had already committed and called that a test of the receipt race; it was not, and it passed while the real combination lost every request. The real sequencing … belongs to the other change and is verified by integrating the two trees, not here." (5줄) | **변경 경위 재진술** — 옛 파일이 틀렸던 서술과 다른 변경 몫으로 넘긴 경위. 저장소 문서가 말할 일이 아니다 | 남긴 첫 두 문장("This is the *input state* of the unit under test below, not a reconstruction of a contract after the fact.") |
| `session_work_request_receipt_test.go` | `TestWorkRefusedRequestLeavesAReviewTaskInReview` 안의 "A pick from the screen the task has moved past." (1줄) | **선언 재진술** — 바로 위 주석이 이미 같은 상황을 설명한다 | 같은 테스트의 "An earlier turn, and then the review — so a pick naming the earlier turn is one a screen the task has moved past would still be holding." |
| `session_work_transition_test.go` | `TestANewSlotIsBornPastTheMove` 앞머리 "A new slot is born past the move: the final version, no transition tables, no state column." (2줄) | **선언 재진술** — 테스트 이름이 첫 부분을, 바로 아래 단언이 나머지를 Already 말한다 | 테스트 이름 `TestANewSlotIsBornPastTheMove` + 아래의 버전·전이표·state 컬럼 단언 |

## 유지 목록 (350줄 · 묶음 46개)

같은 사유를 공유하는 묶음마다 필요 사유를 한 문장으로 적는다.

### `data-plane/cmd/agent/session_work_relay_wake_test.go` (189줄)

| 묶음 | 유지 사유 |
| --- | --- |
| `stubLane` doc | 이 스텁이 대화만 대체하고 HTTP 경로와 프로토콜은 진짜라는 사실이 스텁의 한계를 정의하므로 지우면 테스트가 무엇을 증명하는지 사라진다. |
| `stubLane.refusal` 필드 doc | 이 필드가 prompt 를 받기 전에 어떤 거절 상태로 돌려줄지를 정해 두어야 거절 경로의 단언이 성립한다. |
| `stubLane.ticketState` 필드 doc | `/turn` 이 영수증에 대해 말하는 값과 그 기본값(런이 아직 잡고 있음)·재시작 상태의 구분이 독자가 두 읽기를 나누는 기준이다. |
| `stubLane.ticketSeq` 필드 doc | 영수증이 시작된 턴 번호와 아직 시작되지 않은 영수증은 번호가 없다는 차이가 독자가 구별해야 할 두 상황이다. |
| `stubLane.standing` 필드 doc | 레인이 자기 상태를 말하는 절반이 다른 뷰에 있다는 사실을 알려 두지 않으면 독자는 이 필드가 온전한 상태라고 오독한다. |
| `newWakeTestSlot` doc | 모든 요청을 진짜 사이드카 경로로 보내는 것이 이 테스트의 근거이며 저장 경로를 직접 부르면 실제가 아닌 가짜를 검증하게 된다. |
| 레인 standing 읽기 주석 | 두 읽기가 진짜 경로·진짜 메서드라 스텁이 대체한 것은 대화뿐이라는 사실이 이 테스트의 신뢰도를 설명한다. |
| `wakeTestTask` doc | 실제 경로를 걸어서 만들어야 하는 이유와 모니터 레인으로 걸어야 하는 이유가 이 픽스처를 그냥 만드는 픽스처와 갈라놓는다. |
| 커서 읽기 주석 | writer 가 들고 있어야 하는 커서를 레인처럼 읽는 이유가 숫자를 직접 박아 두지 못하게 한다. |
| 인계 순서 주석 | 지시 → 소유권 claim → 운영 키 선기록 → 상대 위치 → 인계 사실 순서가 어긋나면 되돌릴 수 없다는 것이 단독 단언으로는 보이지 않는다. |
| 사람 문장을 쓰는 이유 주석 | 질문에 답이 없으면 질문이 아니므로 실제 문장이 필요하다는 사실이 픽스처의 형식을 정한다. |
| 완료 픽스처 주석 | 완료를 세는 근거가 무엇인지가 이 픽스처의 계약을 정한다. |
| 취소 픽스처 주석 | 취소가 사람 결정 경로를 지나는 것이 취소 픽스처가 남기는 상태를 정한다. |
| `wakeCursors` doc | 픽스처가 커서 숫자를 읽지 않고 레인처럼 읽는 이유는 픽스처가 실제 이벤트 이력을 통해 만든 상태를 그대로 쓰는 데 있다. |
| `storeRequestOverHTTP` doc | 컨트롤 플레인이 보내는 그대로의 요청을 써야 전송 계층의 계약이 검증된다. |
| `wakeIntentRow` doc | 인계 행을 슬롯에서 직접 읽는 것이 이 테스트가 내구성(replay)을 주장하는 근거다. |
| `wakeForceRow` doc | 정상 경로가 끝내지 못한 상태를 대신 쓰는 것이 각 테스트의 목적 자체다. |
| `wakeTakeTurn` doc | 기록되지 않은 요청은 테스트를 무의미하게 만들기 때문에 픽스처가 쓰기 결과를 단언해야 한다. |
| `TestARequestOnATaskWaitingForAPersonReachesTheMonitorLaneAtOnce` doc | 목 사이의 아무것도 모킹하지 않은 정상 경로라는 점이 이 테스트를 회귀의 근거로 만든다. |
| 모니터 소비측 주석 | 두 식별자를 읽고 턴을 가져가는 쪽이 인계의 소비이며 그게 식별자가 쓸모 있다는 증거다. |
| 전달 사본에 대한 주석 | 두 번째 사본이 원본과 달라질 수 있어 기록이 유일한 사본이라는 사실이 보존 결정을 지탱한다. |
| 사람 대화로 프롬프트가 가지 않는다는 주석 | 이 테스트가 요구하는 것이 사람 대화의 침묵임이므로 그 대조를 명시해야 한다. |
| `TestNothingIsHandedOverForARequestNobodyWasWaitingOn` doc | 그냥 도는 작업에 모니터를 깨우는 것이 정책이 막으려는 nagging 임이 이 테스트의 판정 기준이다. |
| 끝난 작업에 대한 주석 | 끝난 작업은 요청을 받지 않는다는 예외가 어떤 테스트가 대신 지키는지 알려 준다. |
| `TestNothingIsHandedOverByASingleLaneManager` doc | 단일 레인 매니저에게 인계할 부모 레인이 없다는 사실이 왜 대신 넘기지 않는지의 근거다. |
| `TestAStoreThatFailedHandsNothingOver` doc | 세 가지 거절이 프롬프트 0개를 요구한다는 것이 이 테스트가 지키는 계약이다. |
| 오래된 선택지 주석 | 지금 열린 선택지만 유효하다는 사실이 어떤 턴을 지목할 수 있는지를 정한다. |
| `TestAResentRequestIsHandedOverOnceRatherThanTwice` doc | 재전송이 두 번째 턴을 시작하지 말아야 하는 이유가 인계 행이 턴으로 키가 잡힌다는 데 있다. |
| `TestAHandoverTheLaneWouldNotTakeIsRecordedRatherThanLost` doc | 레인이 못 받는 인계도 보류로 남겨야 다음 요청이 그것을 싣는다는 것이 유실과 다름을 만든다. |
| 레인이 돌아오는 경우 주석 | 레인이 돌아왔을 때 기다리던 요청도 함께 실려야 하는 이유가 이 회귀의 핵심이다. |
| `TestAHandoverWhoseAcknowledgementWasLostIsCarriedAgain` doc | 홉과 기록 사이의 틈에서 claim 이 임대를 돌려주는 것이 이 재전달의 근거다. |
| 임대 만료로 남은 행 주석 | 크래시가 남기는 "아무도 들고 있지 않은 claim" 이 정확히 무엇인지 보여 준다. |
| `TestADeliveredHandoverIsNotRepeatedWhileTheLaneStillHasIt` doc | 나이만으로 재전달되면 같은 답에 대한 턴이 계속 쌓이므로 나이가 재전달을 막지 않는다는 규칙이 필요하다. |
| 오래전 전달 주석 | 오래전이라도 레인이 아직 영수증을 갖고 있으면 재전달이 아니라는 판정의 기준이다. |
| `TestAHandoverIsCarriedAgainWhenTheLaneThatTookItIsGone` doc | 레인의 대화는 재시작을 살아남지 않으므로 이전 런의 `unknown_run` 응답만이 재전달의 근거라는 사실이 행위의 기준이다. |
| `TestAHandoverLeavesOnceTheMonitorHasTheTurn` doc | 모니터의 순회가 턴을 먼저 가져갈 수 있어 중복을 막는 것은 턴 그 자체이며 인계 행은 버려진다는 것이 계약이다. |
| 순회가 먼저 도착한 경우 주석 | 두 경로가 같은 요청에 닿을 수 있다는 것이 이 테스트의 전제다. |
| `TestAReplayAfterTheMonitorTookTheTurnStartsNothing` doc | 앱의 재전송이 이미 집어 든 작업 뒤에 도착할 수 있어 아무것도 넘기지 않아야 한다. |
| `TestTheHandoverCanOnlyReachThisPodsOwnMonitorLane` doc | 다른 포드의 대화로 향하는 주소는 시작 전에 거절되어야 하므로 방어의 지점이 어디인지 정한다. |
| 유일한 주소 주석 | 예외로 통과하는 주소가 하나뿐임을 보여 준다. |
| `TestOnlyTheStatusesThatWaitOnAPersonAreHandedOver` doc | 상태 전체에 걸린 술어를 고정해야 나중에 늘어난 상태가 실수로 모니터를 깨우지 못한다. |
| `TestConcurrentRequestsOnOneTaskAreNeverLostAndNeverHandedOverTwice` doc | 두 탭이 동시에 도착하는 상황에서 무엇이 항상 성립해야 하는지와 인계 횟수를 단언하지 않는 이유가 이 테스트의 계약이다. |
| claim 조건부 갱신 주석 | 두 경로 중 하나만 행을 바꾸어 중복 인계가 성립하지 않는다는 것이 이 테스트의 판정 근거다. |
| goroutine 밖에서 직접 적는 이유 주석 | goroutine 안에서 실패하는 헬퍼는 허용되지 않으므로 기록과 단언이 메인 goroutine에서 이뤄져야 한다. |
| 인계 횟수 집계 주석 | 전달 id 로 세어야 재전달이 다른 요청의 전달로 통과하지 못한다. |
| 회수되지 않은 행 주석 | 회수되어야 하는 턴과 회수되지 않아야 하는 턴이 갈린다는 사실이 행의 존재 규칙이다. |
| `wakeAfterReceiptTaskRow` doc | 이 픽스처가 만드는 행은 저장된 영수증이 남기는 상태 그대로여야 하며 단위 테스트의 입력 상태이지 사후 재구성이 아니다. |
| `TestTheHandoverIsDecidedOnTheStatusTheRequestWasSentFrom` doc | 인계 판단이 저장 전에 확정되고 저장 중 옮겨진 상태에서 다시 물으면 안 되는 이유가 이 테스트가 잡는 회귀다. |
| 영수증 이후의 행 주석 | 같은 요청의 두 번째 요청도 자기 인계를 owed 하다는 사실이 재전송의 정의다. |
| `awaited=true` 주석 | 답변이 저장 전에 왔다는 사실이 인계 의도가 남는 이유고 이 주석이 그 회귀를 고정한다. |
| 자기 턴이 없는 요청 주석 | 자기 행이 없는 요청은 처음 저장된 요청이므로 소유권 주장이 아니다. |
| `awaited=false` + 행 없음 주석 | 아무도 기다리지 않던 계획된 작업은 계획되었다는 이유만으로 깨우지 않는다. |
| `awaited=false` + 행 있음 주석 | 재전송도 원래 owed 했던 인계를 함께 가져가야 한다. |
| `TestTheAwaitedJudgementIsReadFromTheReadPathNotTheStoredByte` doc | 답변이 어디서 오는지를 고정해야 읽기 경로의 접힘을 이 파일이 다시 적지 않아도 되어야 한다. |
| 없는 작업 주석 | 없는 작업을 조용히 "아무도 기다리지 않았다"로 바꾸지 않고 오류로 말해야 한다. |
| `workRequestReceiptStatusForTest` doc | 이 파일이 자체적으로 빌드되도록 상태 이름을 따로 적는 것이 두 변경의 결합을 독립적으로 검증하게 한다. |

### `data-plane/cmd/agent/session_work_request_receipt_test.go` (109줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 파일 머리말 | 이 파일이 무엇을 검증하는지(대기 중인 작업에 저장된 요청이 무엇을 하는지) 한 줄이 테스트 이름만으로 드러나지 않는 부분을 정한다. |
| `taskStatusAndVersion` doc | 저장된 행을 읽는 것이 아니라 뷰를 읽는 것은 무엇이 커밋되었는지를 검사하기 때문이라는 판단이 이 헬퍼의 존재 이유다. |
| `decodeWorkTasksPage` doc | 뷰가 200으로 답하지 않은 상태를 빈 페이지보다 앞에서 실패시키는 이유가 이 헬퍼의 계약이다. |
| `apiAnswerFor` doc | 정식 작업 페이지가 답하는 값이 화면이 받는 값이므로 이 헬퍼를 통해야 수신측과 어긋남이 드러난다. |
| `workRequestTaskDetail` doc | 서버가 답하는 구조체를 여기서 다시 정의하지 않는 것이 "서버의 필드가 옮겨 가면 이 테스트가 실패한다"를 가능하게 한다. |
| `apiTaskDetailFor` doc | 상세 화면과 같은 경로로 읽어야 계약이 깨질 때 드러난다. |
| `apiTurnsFor` doc | 상세 화면과 같은 경로로 읽어야 계약이 깨질 때 드러난다. |
| `TestWorkRequestOnAReviewTaskIsReceivedAsPlanned` doc | 턴과 새 상태가 한 커밋에 함께 남는다는 것이 이 테스트가 지키는 계약이다. |
| 버전 이동 주석 | 상태가 새 상태가 되므로 버전도 따라 움직여야 이전 읽기를 가진 모니터가 영수증을 덮어쓰지 않는다. |
| 턴 레인 이동 주석 | 이 경로가 부모의 자체 기록은 쓰지 않는다는 사실이 턴 레인만 움직인다는 단언을 지지한다. |
| 대기 턴이 열려 있다는 주석 | 받은 상태가 실행 중이 아니라는 사실이 모니터를 깨우는 근거다. |
| `TestWorkRequestLeavesEveryOtherStatusAlone` doc | 사람이 해결하라고 물었던 상태만 움직여야 요청이 작업을 되돌릴 수 없다는 것이 이 테스트의 판정이다. |
| 이 이미지가 쓰는 상태 목록 주석 | 기대가 저장된 단어가 아니라 API의 답에서 오는 이유가 옛 단어를 지우지 않고 그대로 둔 근거다. |
| 이미 끝난 작업이 없다는 주석 | 끝난 작업은 요청을 전혀 받지 않는다는 예외가 어느 테스트가 지키는지 알려 준다. |
| 턴이 새 상태가 아니라는 주석 | 턴은 작업 위의 사건이므로 상태가 안 움직이면 버전도 그대로여야 한다. |
| `seedOldImageBook` doc | 옛 이미지가 남긴 장부와 함께 이 테스트가 대체하지 않는 답을 기대하는 이유를 적는다. |
| `TestWorkRequestOnAnOldImagesRowFollowsWhatTheApiAnswers` doc | 저장된 단어가 아니라 API 의 답을 따른다는 것이 두 가지 참인 결과를 하나로 쓴 이유다. |
| 두 가지 참인 결과 주석 | 어느 트리에서든 참이어야 하므로 기대를 하나로 못 박는 것이 이 단언의 설계다. |
| `TestWorkRequestReplayDoesNotMoveATaskTheMonitorTook` doc | 앱이 보지 못한 답의 재시도가 같은 요청이지 새 요청이 아니라는 사실이 재전달의 정의다. |
| `TestWorkSecondRequestOnAReceivedTaskMovesNothing` doc | 받은 작업은 받은 채로 남는다는 것이 두 번째 요청의 계약이다. |
| `TestWorkRefusedRequestLeavesAReviewTaskInReview` doc | 거절된 저장이 전이를 전혀 만들지 않아야 하는 이유가 상태 이동이 저장 트랜잭션의 일부라는 데 있다. |
| 오래된 턴 주석 | 화면이 이미 지나간 턴을 지목하면 거절되어야 그게 현재 선택지만 받는다는 뜻이 된다. |
| 같은 id 다른 말 주석 | 충돌이 두 번째 턴이 아니라는 사실이 저장의 멱등성 정의다. |
| `TestWorkRequestReceiptRollsBackWithTheTransaction` doc | 상태 이동이 저장의 마지막 쓰기라 실패하면 함께 내려가야 한다는 것이 이 테스트가 증명하는 바닥이다. |
| 충돌 시 상태 이동 롤백 주석 | 충돌한 두 번째 저장이 첫 저장의 상태 이동까지 끌고 나가지 않아야 한다. |
| `TestWorkRequestReceiptIsScopedToItsOwnTask` doc | 요청이 이름 지은 작업만 바꾸고 같은 슬롯의 다른 작업은 건드리지 않아야 한다. |
| 없는 슬롯의 작업 주석 | 이 슬롯에 없는 작업을 찾는다고 새로 만들지 않아야 한다. |
| `TestWorkRequestReceiptKeepsWhatWasAsked` doc | 사람이 물은 내용이 영수증과 함께 남아야 하는 이유가 답변이 스스로는 아무것도 결정하지 못한다는 데 있다. |
| 선택지 누르는 동작 주석 | 화면이 최신 턴의 선택지를 눌러 보낸다는 사실이 이 단언의 전제다. |
| 구조체를 직접 부르지 않고 읽는 이유 주석 | 어떤 레코드를 답하는지는 상태 도메인의 일이고 이 테스트는 사람이 읽는 필드가 대상이라는 점이다. |
| 질문의 턴이 닫히지 않는다는 주석 | 답을 받은 사람이 턴을 닫는 것이 아니라 모니터의 몫이라는 사실이 이 단언을 정의한다. |
| `TestWorkRequestReceiptHappensOnceUnderARace` doc | 같은 요청의 두 저장이 경합해도 턴 하나와 이동 하나만 남아야 한다. |
| `TestWorkRequestReceiptOverTheSubmitRoute` doc | 진짜 경로로 들어와야 컨트롤 플레인의 본문이 슬롯 데이터베이스에 닿는다는 것이 이 테스트의 근거다. |
| 201을 못 본 호출자 주석 | 호출자가 본 답을 잃어 같은 요청을 다시 보내는 상황이 재전송 정의의 전제다. |
| 거절 후 상태 주석 | 같은 경로의 거절이 영수증이 놓은 상태를 그대로 둔다. |
| `TestWorkRequestReceiptIsVisibleToTheReaderOutside` doc | 세션 밖 독자가 같은 사이드카 경로로 받은 상태를 다음 읽기에 봐야 한다. |

### `data-plane/cmd/agent/session_work_transition_test.go` (52줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 파일 머리말 | 이 축의 테스트가 원시 SQL을 쓰는 이유(옛 이미지가 남긴 데이터베이스가 대상이고 그 도구들은 이 이미지에 없다)가 픽스처 방식을 정한다. |
| `mustWorkView` doc | 세션 밖 독자와 같은 경로로 읽어야 뷰의 계약이 검증된다. |
| `seedRetiredSlot` doc | 옛 이미지의 퇴역이 남긴 데이터베이스 모양(기록·옛 메타 행·옛 단계 로그)이 무엇인지 모르면 픽스처가 무엇을 재현하는지 알 수 없다. |
| `TestOpeningAPastSlotEndsTheTransitionRecords` doc | 이동이 끝났으므로 관리하기 위해 존재하던 것(단계 로그·원문 사본·전이 상태)이 모두 간다는 것이 이 테스트의 계약이다. |
| 일반 읽기도 단계를 밟는다는 주석 | 전이 도구 없이 여는 것도 단계를 밟는다는 사실이 단계를 여는 시점의 의미를 정한다. |
| 퇴역 단계와 울타리 주석 | 이 버전보다 오래된 슬롯이 체인을 한 버전씩 밟는다는 사실이 다음 열림의 단계가 무엇인지 알려 준다. |
| 이관이 옮긴 작업은 그대로라는 주석 | 이동이 가져간 작업과 이동에 대한 기록만 사라졌다는 것이 이 테스트가 지키는 경계다. |
| 단계를 밟은 뒤에도 쓰기가 된다는 주석 | 재구성된 메타 행 위에서 쓰기가 계속되어야 한다. |
| 여는 것이 같은 답이라는 주석 | 단계가 멱등해야 두 번째 열림이 밟지 않은 버전을 움직이지 않는다는 것이 이 단언의 근거다. |
| `TestASlotStillHoldingTheLedgerIsRefusedRatherThanServedEmpty` doc | 이 이미지에 문이 없으므로 정직한 답은 거절이고 업그레이드 경로를 알려 주는 것이 빈 페이지를 내보내는 것보다 낫다는 판단이 이 테스트의 근거다. |
| 거절이 업그레이드 경로를 싣는다는 주석 | 상태 보고가 더는 없으므로 거절이 유일하게 경로를 알리는 수단이다. |
| 거절이 쓰기에도 적용된다는 주석 | 읽을 수 있는 이미지를 위해 장부가 그대로 남아야 한다. |
| `TestASlotLeftMidMoveIsRefusedWithAnUpgradePath` doc | 이 이미지는 채택된 것을 복원할 수 없어 상태를 지어내지 않고 거절하며 그 이미지를 밝힌다. |
| `TestAnUnknownSchemaVersionIsRefused` doc | 모르는 버전은 이 이미지의 컬럼으로 읽지 않고 반대 방향의 같은 관문이 막는다. |
| `TestNoTransitionToolSurvivesUnderAnyName` doc | 제거된 도구가 다른 이름으로 다시 제공되지 않는다는 것이 남은 표면의 계약이다. |
| 이름이 표면 전체라는 주석 | 이름을 다시 쓰면 여기에서 드러난다. |
| 살아남은 도구가 자신을 내세우지 않는다는 주석 | 대체 도구가 새 이름으로 도착하는 경로를 이 테스트가 어떻게 막는지 보여 준다. |
| `TestCallingARemovedToolIsAnsweredWithoutANewTool` doc | 제거된 이름의 호출은 도구 호출 경로로 들어오므로 거절이 일반적인 "알 수 없는 도구"와 달라야 하고 관리 호출을 가리키지도 않아야 한다. |
| 다른 죽은 이름을 가리키지 않는다는 주석 | 거절이 호출된 이름을 그대로 인용해야 접두사인 다른 죽은 이름과 구분된다. |
