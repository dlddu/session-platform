# 2026-12-13 — 검토 답변 통지 축의 세 파일 (판정 158줄)

검토 답변 통지 축(사람의 답이 저장되고 → 그 파드의 모니터 레인에 한 번 홉이 되고 → 놓치면 모니터의
정기 회차가 열린 턴으로 찾는 일)의 세 파일을 통째로 판정했다 —
`control-plane/internal/adapter/agent/answer_notice_test.go` 6줄 ·
`data-plane/cmd/agent/session_work_answer_notice.go` 38줄 ·
`data-plane/cmd/agent/session_work_answer_notice_test.go` 114줄. **158줄을 한 줄도 빠짐없이 읽었다.**

**왜 지금인가 — 그날의 결정이 이 축의 주석을 두 벌로 만들어 놓았다.** 같은 날 「검토 답변 통지는 한 번
보내고 끝」이라는 사용자 결정이 떨어졌다(통지 행·클레임·리스·접수 번호 보관·재전달·시도 횟수 걷기, 검토
답변 응답의 `notice` 걷기, 모니터 읽기의 `queue` 걷기, 옛 필드 호환 걷기, 스키마 버전 11). 그 결정은
**PRD AC-N14의 📌 보완 단락·`docs/test/manager-work-system.md` 시나리오 10의 📌 보완·코드베이스 문서
(glossary·interfaces/outside·complexity)·`docs/work-records-parent-handover.md`** 에 한꺼번에 쓰였고,
**코드 주석 세 파일은 그 사본을 그대로 들고 있었다.** 원장이 `—`인 동안에는 두 벌이 서로 어긋날 때 아무도
몰랐다 — 게이트는 줄 수와 지문만 재측정하지 않기 때문이다.

**제거 33줄 · 유지 125줄** — 파일별로 6→4줄 · 38→27줄 · 114→94줄.

**제거** — 각 항목의 「이미 말하는 곳」이 제거 근거다.

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `session_work_answer_notice.go` 파일 머리 주석의 「한 번 보내고 기록하지 않는다」 문단 (9 → 1) | 「홉이 실패하거나 레인이 재시작하거나 사이드카가 죽어도 전부 모니터의 정기 회차로 돌아간다」 · 「그것은 지연만 잃고 답은 잃지 않는다」 · 「통지 행·임대·재전달을 걷은 경위」 | ② `docs/prd/manager-work-system.md` **AC-N14** 📌 보완 단락이 **같은 문장을 축자로** 갖는다(「통지는 기록하지 않는다」·「실패는 정기 회차가 덮는다」·「잃는 것은 지연이다」) · ② `docs/codebase/complexity.md` §「검토 답변 저장과 답변 통지」 · ② `docs/work-records-parent-handover.md` §「답변 통지」. **경위 한 문장은 작업 흔적이므로** ③ PR·커밋 이력과 ② `docs/doc-tracker/2026-12.md`의 그 결정 기록으로 간다. 코드에는 **한 줄짜리 포인터**만 남겼다 |
| `session_work_answer_notice.go` 파일 머리 주석의 「검토 중인 작업」 문단 (5 → 4) | 「사람이 움직이기 전까지 모니터가 보기를 멈춘다」 · 「그래서 답이 회차까지 놓여 있었다」 | ② `docs/prd/manager-work-system.md` **AC-N14** §설명("사람의 판단을 기다리는 작업은 모니터가 **보기를 멈춘** 작업이다"·"아무도 모른 채 **모니터의 다음 정기 회차까지 놓여 있었다**"). 문서가 이미 말하므로 **한 줄짜리 포인터**로 줄였다 |
| `session_work_answer_notice.go` `answerNoticePrompt` doc (6 → 4) | 「모니터 레인에게 주는 것의 전부」 1줄과 그 구분 빈 줄 1줄 | ① `answerNoticePrompt` 의 반환 문자열(전달문 전체) · ② `docs/work-records-parent-handover.md` §「답변 통지」 |
| `answer_notice_test.go`(control plane) `noticePod` doc (2 → 0) | 「두 쓰기 경로에 고정 본문을 돌려준다」 · 「한 이미지든 다른 이미지든 파드가 그렇듯이」 | ① `noticePod` 본문의 두 `mux.HandleFunc` 등록 · ② 자매 `control-plane/internal/adapter/agent/review_answer_test.go` 의 `reviewAnswerPod` doc이 같은 꼴로 한 벌 더 갖고 있다 |
| `session_work_answer_notice_test.go` `stubLane` 앞의 `/queue`·`/turns` 핸들러 doc (2 → 0) | 「레인의 정기 회차 뒤의 두 읽기」 · 「가짜인 것은 대화가 아니라 계약이다」 | ① **같은 파일 `stubLane` doc이 같은 말을 한 벌 갖고 있다**(한 벌만 남긴다) · ① 두 핸들러가 쓰는 실제 경로 상수 |
| `session_work_answer_notice_test.go` `noticeTestTask` 안 `cursors` 클로저 앞 doc (1 → 0) | 「쓰는 쪽이 쥐어야 하는 커서들을 레인이 읽는 방식으로 읽는다」 | ① 그 클로저의 본문(`task_get` 호출을 레인 호출자로 하는 코드) |
| `session_work_answer_notice_test.go` `noticeTestTask` doc 첫 문단 (5 → 0) | 「`planned` 로 만들어진 뒤의 모든 이동은 그 사건의 증거가 필요하므로 (AC-N15, `session_work_transitions.go`)」 | ⚠️ **틀렸다.** **AC-N15(상태 전이 사건)는 2026-12-12 사용자 결정으로 퇴역**했고(② `docs/doc-tracker/2026-12.md`), `session_work_transitions.go` 는 `session_work_request_decisions.go` 로 **이름을 바꾸었다**(② `docs/codebase/manager-work-system/retired-terms.md` §「깨우기」). 지금의 계약은 ② PRD AC-N15 첫머리 퇴역 단락과 AC-N13 9번 보완에 있다. **사유가 사라졌으니 지웠다** |
| `session_work_answer_notice_test.go` `claim` 클로저 앞 hand-over 순서 서술 (6 → 1) | 「나간 지시 · 집을 때 주인이 민 소유권 · 나가기 전에 남기는 작업 키 · 맞교환의 상대편 자리 · 그리고 사실로 남는 인계」의 순서 낭독 | ① 그 클로저가 차례로 부는 도구들의 순서 · ② PRD **AC-N11**(기록은 모니터가 쓴다) · ② `docs/codebase/manager-work-system/interfaces/lanes.md` §레인·인계. **「각 단계는 writer 가 홀로 단언할 수 없는 것이다」는 한 문장은 남겼다** |
| `session_work_answer_notice_test.go` `newNoticeTestSlot` doc (4 → 3) | 「한 슬롯의 DB 를 진짜 사이드카 경로 뒤에 세우고 스텁 모니터 레인을 진짜 홉에 물린 것」 · 「돌려주는 서버가 그 사이드카다」 | ① `newNoticeTestSlot` 의 시그니처·반환값과 본문의 핸들러 등록 · ② `docs/codebase/interfaces/work.md` §「POST /work/review-answers」 |
| `session_work_answer_notice_test.go` `noticeCursors` doc (3 → 3) | 「레인 쓰기가 쥐어야 하는 커서들을 읽는다」 — **재진술인 첫 문장만 잘라서** 이유 문장(커서를 숫자로 박아 두면 안 되는 이유)을 남겼다 | ① 그 함수의 본문 |
| `session_work_answer_notice_test.go` `storeReviewAnswerOverHTTP` doc (1 → 0) | 「control plane 이 보내는 그대로 앱 요청 하나」 | ① 그 함수의 본문(`http.Post`·`managerWorkDBReviewAnswersPath`) · ② `docs/codebase/interfaces/work.md` §「POST /work/review-answers」 |
| `session_work_answer_notice_test.go` 「말은 전달문에 없다」 doc (2 → 0) | 「전달문에는 사람의 말이 없고 기록이 한 벌이라 두 번째 사본은 기록과 어긋날 수 있다」 | ① **같은 축의 `session_work_answer_notice.go` 파일 머리 주석이 같은 말을 한 벌 갖고 있다**(한 벌만 남긴다) · ② PRD **AC-N14** 3번 |
| `session_work_answer_notice_test.go` 「부모의 대화에는 아무것도 갔다」 doc (2 → 0) | 「이 테스트에서 어느 레인도 받은 프롬프트는 모니터가 받은 그 하나뿐이다」 | ① 그 아래 단언의 실패 문장이 같은 말을 한다("the lane pair was given %d prompts, want only the monitor's") · ② PRD **AC-N14** 2번 |
| `session_work_answer_notice_test.go` 「그리고 맞는 주소 하나」 doc (1 → 0) | 「맞는 주소는 그 하나다」 | ① 그 아래 단언 |

**유지 125줄** — 「지울까」를 검토했다가 남긴 것들이다. 이 축의 대부분은 **「무엇을 단언하나」는 문서가
갖지만 「왜 이 단언이 무언가를 증명하나」는 어디에도 없다**는 종류다 — 앞선 패스가 남긴 것과 같은 종류다.

- **`answer_notice_test.go`(control plane) `TestAnOlderPodsNoticeFieldsAreIgnored` doc 4줄** — 아직
  재시작하지 않은 파드가 옛 통지 필드(`notice`·`relay`)를 보낸다 → 새 control plane 는 그 필드를 **읽지도
  거부하지도 않는다** → 저장은 그대로 성공한다. 옛 필드를 새 이름으로 옮기던 호환은 2026-12-13 보완에서
  이미 걷혔으므로, 이 문장이 없으면 이 회귀를 「옛 필드 호환 시험」으로 오해해 `relay`→`notice` 매핑을
  되살릴 수 있다.
- **`session_work_answer_notice.go` 파일 머리 주석의 제목 2줄** — 이 파일의 식별자 어디에도 「검토 답변」이라는
  말이 없고(모두 `hasMonitorLane`·`sendAnswerNotice`·`answerNoticePrompt`·`answerNoticeID` 다), **AC-N14** 가
  이 파일의 계약을 가진 유일한 문서 포인터다.
- **같은 머리 주석의 「검토 중인 작업」 + 라우트·홉 문단 4줄** — 「답이 회차까지 놓여 있었다」는 ②가 말하지만
  **어느 라우트가 저장하고 어느 홉이 건네는지**(`session_work_http.go`·`session_work_lane.go`)는 이 파일의
  포인터다 — 부모 인계가 쓰는 그 홉을 그대로 탄다는 말은 코드에서 드러나지 않는다.
- **같은 머리 주석의 「The notice is sent once and not recorded (AC-N14).」 1줄** — 이 파일의 핵심 불변식
  (기록하지 않는다·한 번) 한 줄과 그 문서의 포인터.
- **같은 머리 주석의 「말은 프롬프트에 없다」 2줄** — 전달문이 사람의 말을 싣지 않는다는 것은 **기록이 한
  벌**이라는 사실에서 오는 것이고, 그게 깨지면 프롬프트가 사람 말과 어긋난 두 번째 사본이 된다.
- **`session_work_answer_notice.go` `hasMonitorLane` doc 5줄** — 「레인이 하나면 알릴 상대가 없고 그것은 저하
  상태가 아니다」와 **부모에게 대신 보내면 플랫폼의 말이 사람의 대화에 놓인다**는 함정은 본문이 한 줄이라
  보이지 않는다.
- **`session_work_answer_notice.go` `sendAnswerNotice` doc 4줄** — 홉은 **저장 트랜잭션이 커밋된 뒤**에
  돌아야 하고, 그 이유는 코드가 말하지 않는다: 홉은 네트워크 호출이니 슬롯의 **유일한 DB 연결**을 왕복 동안
  잡고 있으면 그 데이터베이스의 모든 다른 읽기가 그만큼 멈춘다.
- **`session_work_answer_notice.go` `answerNoticePrompt` doc 4줄** — 전달문은 플러그인 마켓 스킬이 그대로
  인용하는 **두 번째 사본**이라, 한쪽만 고치면 스킬이 그 전달을 못 알아보고 사람이 말한 것처럼 읽힌다.
- **`session_work_answer_notice.go` `answerNoticeID` doc 2줄** — 이름이 턴으로 물린다는 사실과, 그래서
  **전달과 모니터의 자기 회차가 같은 답에 닿은 것을 구별한다**는 이유 — 이름만 봐서는 알 수 없다.
- **`session_work_answer_notice_test.go` `stubLane` doc 3줄** — 이 픽스처가 **대화만** 가두고 홉의 HTTP
  계약(경로·JSON)은 진짜라는 사실이 이 파일의 단언이 무엇을 증명하는지를 정한다.
- **같은 구조체의 `refusal` 필드 doc 2줄** — `refusal` 이 **HTTP 상태 코드**이고 값이 있으면 그 상태로
  답하고 프롬프트를 받지 않는다는 말은 필드 이름만으로는 드러나지 않는다.
- **같은 구조체의 `ticketState` 필드 doc 2줄** — `/turn` 이 영수증에 대해 말하는 값이라는 사실과, 기본값이
  이 런이 아직 쥔 상태라는 것·`turnTicketUnknownRun` 이 레인의 재시작을 뜻한다는 것.
- **같은 구조체의 `ticketSeq` 필드 doc 3줄** — 시작되지 않은 영수증에는 턴 번호가 없다는 사실과, 그 두
  읽기(큐에 남아 있는 것과 시작된 것)를 읽는 사람이 구별해야 한다는 것 — 코드는 `seq` 가 선택 사항이라는
  것만 보인다.
- **같은 구조체의 lane 자기 설명 필드 묶음 doc 3줄** — 이 필드들이 **레인이 자기 자신에 대해 말하는 값**이고
  `session_work_monitor_view.go` 가 그 실물이라는 포인터.
- **`session_work_answer_notice_test.go` `newNoticeTestSlot` doc 3줄** — 이 테스트들이 **저장 경로가 아니라
  라우트**를 밟는 이유: control plane 이 실제로 말하는 길이 그 라우트다.
- **같은 파일 `noticeTestTask` doc 의 둘째 문단 4줄** — 이 슬롯은 짝 레인 매니저여서 기록은 **모니터의 것**이고,
  모니터 레인 쪽을 돌아 가지 않은 픽스처는 그 레인이 만들 수 없던 상태를 세팅한다.
- **같은 파일 `claim` 앞 「Each step is something a writer could not have asserted by itself (AC-N15).」 1줄** —
  인계의 각 단계를 writer 가 홀로 단언할 수 없다는 사실 — 단계 이름이 아니라 **그 단계가 증명하는 것**이
  여기의 요점이다.
- **같은 파일 「A real sentence to send …」 3줄** — 검토를 떠나는 길은 **사람이 제출한 문장** 하나뿐이고, 보낼
  문장이 없는 질문은 질문이 아니라는 사실 — 테스트가 빈 문자열을 넣어 보는 이유가 여기에 있다.
- **같은 파일 「A completion stands on …」 2줄** — 완료는 **무엇을 만들어 냈는지**와 **그 턴이 닫혔는지** 둘
  위에 서니까, 픽스처가 둘 다 **모니터가 하는 manner로** 써야 한다.
- **같은 파일 「Cancelling asks the person in review …」 3줄** — 취소는 검토 중인 사람에게 하는 다른 결정과
  같고, 공유 픽스처는 그 길을 걸어서 **작업을 실행 중인 채 취소만 기록한 상태**를 남긴다 — 코드가 보기에는
  모순이다.
- **같은 파일 `noticeCursors` doc 3줄** — 커서를 숫자로 박아 두면 그 숫자가 「실제로 걸어 본 경로」의
  결과라는 보장이 사라진다.
- **같은 파일 `TestARequestOnATaskWaitingForAPersonReachesTheMonitorLaneAtOnce` doc 9줄** — 아무것도 가짜로
  놓지 않은 정상 경로라는 사실과, **모니터가 두 id 만으로 사람의 말을 읽고 턴을 가져갈 수 있다**는 계약.
- **같은 파일 「What the monitor does with it …」 3줄** — 이 소비 쪽이 **두 id 가 쓸모 있다는 증거**이며, 없으면
  전달문은 그냥 문자열이다.
- **같은 파일 `TestNoNoticeIsSentForARequestNobodyWasWaitingOn` doc 5줄** — 기다리던 사람이 없는 작업에 답을
  보내면 **거절이고 저장도 안 된다**·저장된 것이 없으니 넘길 것도 없다·그리고 모니터의 정책이 피하려는 것은
  **재촉**이다.
- **같은 파일 「A finished task is not here …」 2줄** — 끝난 작업은 **`task_closed` 로 거절**되고 그 자리를
  **어느 테스트가 덮는지**(포인터) — 표에 없는 이유가 여기 있다.
- **같은 파일 `TestNoNoticeIsSentByASingleLaneManager` doc 4줄** — 레인이 하나면 **알릴 상대가 없다**는 것과,
  그래도 **부모에게 대신 보내지 않는다**는 것(부모 레인은 사람의 대화다).
- **같은 파일 `TestAStoreThatFailedSendsNoNotice` doc 4줄** — 저장이 실패하는 **세 가지**가 **프롬프트 0건**
  으로 끝나야 하고, 거절은 **원장을 그대로** 둔다.
- **같은 파일 「An earlier turn …」 2줄** — 예전 턴을 골라 보내면 **작업이 이미 지나간 선택지**가 되고, 지금
  유효한 선택지는 **열린 검토가 내놓은 그것 하나**뿐이다.
- **같은 파일 `TestAResentRequestSendsOneNoticeRatherThanTwo` doc 3줄** — 앱이 **못 본 답을 재시도**해도
  모니터에 둘째 턴이 생기면 안 되고, 저장만 재생될 뿐이다.
- **같은 파일 `TestANoticeTheLaneWouldNotTakeIsNotRetried` doc 4줄** — 레인이 **받아주지 않아도 답은 저장**되고
  통지에 관한 기록은 **남지 않아** 다시 실려 나가지 않는다 · **정기 회차가 열린 턴을 찾는다** · 다음 답의
  통지는 **자기 턴만** 이름 쓴다.
- **같은 파일 `TestAReplayAfterTheMonitorTookTheTurnStartsNothing` doc 3줄** — 앱의 재전송이 **작업이 이미
  집힌 뒤**에 닿아도, **존재하는 그 턴에 답하고 넘기는 것은 없다** — 모니터는 이미 그 턴에 있다.
- **같은 파일 `TestTheNoticeCanOnlyReachThisPodsOwnMonitorLane` doc 5줄** — 이 도구들은 **이 사이드카 옆의
  대화**를 향한 것이고, 다른 파드를 가리키는 주소는 **기동에서 거절**된다 — 그런 사이드카는 **남의 세션에서
  턴을 시작**하는 사이드카다.
- **같은 파일 `TestConcurrentRequestsOnOneTaskAreNeverLostAndNeverNoticedTwice` doc 8줄** — 사람이 **실제로
  만든 겹침**(같이 눌린 두 탭·store 가飞行 중의 재시도)이고, 지켜야 할 것은 **답 하나가 착지하고 모니터가
  한 번 깨어나**는 것 — 뒤따르는 것들은 거절되어 저장되지 않는다.
- **같은 파일 「Posted by hand rather than through the helper …」 3줄** — 저장 헬퍼는 실패를 `t.Fatalf` 로
  알리는이라 **goroutine 안에서 부르면 안 되고**, 그래서 이 부분만 손으로 posting 한다.
- **같은 파일 「Exactly one answer lands …」 3줄** — **먼저 커밋한 하나**가 `review` 를 떠받고, 뒤의 것들은
  **아무도 기다리지 않는 작업**을 만나 **통째로 거절**된다 — 반쯤 저장된 것이 남지 않는다.
- **같은 파일 `TestTheNoticeRecordIsDroppedOnOpen` doc 4줄** — 옛 이름으로 남은 통지 행은 **열 때 행째로**
  지워지고, **버전은 그대로**라서 11 을 아는 이미지는 빈 표를 다시 만들고 계속 돈다.

**남기는 형태 — 포인터 다섯**

지운 자리에서 남긴 것은 전부 **어디를 보면 되는지**만 말하고 내용을 옮기지 않는다. 운영 규칙 「포인터는
남기고, 포인터가 가리키는 내용의 사본은 지운다」의 형태 그대로다.

- `session_work_answer_notice.go` 파일 머리 → **AC-N14** (그 첫머리 📌 보완 단락이 이 파일의 계약을 모두 갖는다)
- `session_work_answer_notice.go` 파일 머리 → `session_work_http.go`·`session_work_lane.go` (저장하는 라우트와
  건네는 홉)
- `session_work_answer_notice.go` `answerNoticePrompt` → 플러그인 마켓 스킬의 소비 계약
  (`skillset/task-lifecycle/references/review-answer-notice.md`)
- `session_work_answer_notice_test.go` `stubLane` → `data-plane/cmd/agent/session_work_monitor_view.go`
- `session_work_answer_notice_test.go` 「A finished task is not here …」 → `TestTerminalCompletedResultIsNotReopened`

**코드 동작은 변하지 않는다**

바뀐 줄이 **전부 주석**임을 기계로 확인했다 — `git diff -U0` 의 변경 줄 중 `//` 로 시작하지 않는 것이
0건. `gofmt -l` 빈 출력. `go build`·`go vet`·`go test` 통과(data plane·control plane 양쪽).

**남는 것 / 다음에 열릴 자리**

- **AC-N15 포인터는 이 축에 남았다.** AC-N15(상태 전이 사건)는 2026-12-12 사용자 결정으로 **퇴역**했는데
  `noticeTestTask`·`claim`·검토를 여는 지점의 세 주석이 **여전히 그 번호를 인용한다**. 근거 문장("각 단계는
  writer 가 홀로 단언할 수 없다")은 지금도 사실이므로 사유는 남겼다. 옛 파일 이름(`session_work_transitions.go`)
  을 인용하던 같은 꼴의 포인터가 `data-plane/cmd/agent/session_work_direct_test.go`·
  `session_work_test.go`·`session_work_direct.go`·`session_work_lane_test.go`에도 있다 — **이번 범위 밖**이라
  손대지 않았다.
- **`skillset/task-lifecycle/references/review-answer-notice.md` 경로는 이 레포에서 확인할 수 없다.** 플러그인
  마켓플레이스는 다른 저장소이고, 이 레포의 문서들은 그 파일을 `review-answer-notice.md` 라고만 부른다
  (`docs/codebase/complexity.md`·`docs/codebase/manager-work-system/external-dependencies.md`). 경로가 옳은지는
  여기서 증명할 수 없어 **손대지 않고** 남겼다.
- **「말은 전달문에 없다」는 이 축에 한 벌만 남았다** — `session_work_answer_notice.go` 파일 머리 쪽. 테스트
  쪽 사본은 지웠다.
