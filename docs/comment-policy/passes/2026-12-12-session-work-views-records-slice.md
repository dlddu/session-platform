# 19차 판정 패스 — 세션 작업(work) 뷰·기록·HTTP 표면 (2026-12-14 재계획)

이 패스가 판정한 범위는 **11개 행 · 354줄**이다 — `data-plane/cmd/agent/`의 세션 작업(work) 기록이
**세션 밖 독자에게 보이는 면**(뷰·페이지·HTTP 표면)과 그 기록이 **쓰이는 데 쓰이는 기본형**(records)이다.
원장 L 표의 판정 칸이 `—`이었던 행들 가운데 **열린 PR 116건이 건드리지 않는 행**만 골랐다.

> **재계획 (2026-12-14).** 이 패스는 2026-12-12에 같은 12행(394줄)으로 계획되었다가 리뷰에서
> 「머지 가능한 상태가 아니다」로 거부되었다. 그 사이 대상 레포 `main`이 `6a5dad5`까지 앞서 갔고,
> 그 main 위에서 이 범위를 다시 재측정했다 — 12행의 합계가 401줄(400줄 예산 +1줄)이 되어, 원장 순서로
> 채우다가 **`session_work_views_test.go` 47줄이 예산을 넘기므로** 그 행은 이 패스에서 빠지고 다음 패스가
> 원장 순서대로 가져간다. 그 행의 판정 칸은 `—`로 그대로 남는다.

## 판정 절차

정책의 필요성 시험 그대로다 — 각 주석에 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을
하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」를 묻고, 예라면 그 결과를 한
문장으로 적어 이 패스의 유지 목록에 남겼다. **사유를 못 대면 지웠다.**

사전 제외는 한 가지뿐이었다 — 열린 PR이 같은 파일을 고치는 행. 파일이 실제로 겹치는 경우만 뺐고,
판단이 어려운 주석·원장 충돌은 좁히는 사유가 아니다. 뺀 행은 원장 판정 칸이 `—`로 그대로 남는다.

## 걷은 것 — 2건, 순 제거 3줄

| 자리 | 이미 말하는 곳 | 판정 |
| --- | --- | --- |
| `session_work_views.go` 의 `checkReviewAnswerChoiceTurn` doc 1줄 | 같은 파일의 선택지 블록 — 「a pick here is from a screen the task has moved past … the stale class so the app keeps what the person typed」 | 제거 — 같은 파일이 이미 그 규칙을 말한다(사본) |
| `session_work_choice_schema_test.go` 의 「A turn write carries the same shape only to clear it …」 2줄 | `session_work_choices.go` 의 `workChoicesSchemaDescribed` doc — 「Turn writes carry it only to clear; task_review_open is the writer」 | 제거 — 사본을 지우고 정본을 가리키는 포인터 1줄만 남김 |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

| 자리 | 왜 유지인가 |
| --- | --- |
| `session_work_views.go` 파일 머리말 | 독자가 보는 표면의 경계를 정한다 — 부모가 다른 시스템에 넘긴 claim token·operation key·dispatch state는 사람이 읽는 대상이 아니다 |
| `session_work_views.go` `reviewAnswerReviewStatus`·`reviewAnswerReceiptStatus` | 이 경로가 새 상태를 만들지 않고 이미 있는 둘 사이에서만 옮긴다는 불변식을 말한다 |
| `session_work_views.go` `workOpenTurns` | 대기가 「아직 아무도 집지 않은 요청」이고 running이 「부모가 집었지만 끝내지 않은 것」이라 두 결과가 다르고, 턴이 없는 것이 보통이라 개수가 없는 것이 아니라 0으로 오는 이유를 말한다 |
| `session_work_views.go` `storeReviewAnswerAsTurn` 블록 | 사람의 답변이 채팅 메시지가 아니라 **작업의 다음 턴**이 되고 아무것도 깨우지 않는다는 것을 정한다 |
| `session_work_views.go` 답 수락 상태 블록 | 검토로 **보여진** 상태와 저장된 상태가 다를 수 있어 자격 판단을 저장 전에 해야 하는 이유를 말한다 |
| `session_work_views.go` 멱등 블록 | 같은 id·같은 말은 이미 붙은 턴으로, 같은 id·다른 말은 두 번째 턴이 아니라 충돌로 다루는 규칙이 코드에 없다 |
| `session_work_views.go` `choiceTurn` 블록 | 선택지는 최신 턴의 것만 현재이고 화면이 뒤처졌으면 거부한다는 규칙이 함수 이름에 없다 |
| `session_work_views.go` 옛 이름 재시도 블록 | 개명 전에 저장한 id도 그 저장소의 재시도이지 두 번째 답이 아니라는 것을 말한다 |
| `session_work_views.go` 종결된 작업 블록 | 끝난 작업에는 더 이상 답이 붙지 않고 그 마지막 상태가 사람에게 말해진 것이 남는다는 것을 말한다 |
| `session_work_views.go` 자격 판단 블록 | 판단이 이 저장소 자신의 턴이 생기기 전에 이뤄야 하는 이유 — 검토 중이 아닌 작업에 대한 문장은 채팅으로 가야 한다는 점을 말한다 |
| `session_work_views.go` CAS 블록 | CAS 대상이 **저장된 단어**와 읽은 버전인 이유 — 디스크만이 다른 쓰기자가 이미 옮겼을 수 있는 자리다 |
| `session_work_views.go` `receiveReviewAnswerOnReviewTask` 블록 | 수령 사실과 상태 이동을 한 트랜잭션에 두고 무엇을 건드리지 않는지 말하며, 계약 문서를 가리킨다 |
| `session_work_views.go` 「앱이 아니라 여기서」 블록 | 답 저장과 상태 이동이 한 사실이므로 앱이 옮기면 추측이 된다는 이유를 말한다 |
| `session_work_views.go` 「다른 무엇도 건드리지 않는다」 블록 | 이 쓰기가 정하는 범위(설명·선택지·다른 상태)와 사람이 문장을 보냈다고 결정이 끝나지 않는다는 것을 말한다 |
| `session_work_views.go` 「아무것도 깨우지 않는다」 블록 | 인계는 별도 관심사이고 저장된 턴을 기준으로 해야 재검사가 빠지지 않는다는 이유를 말한다 |
| `session_work_views.go` 버전 블록 | 버전이 상태와 함께 움직이는 이유 — 상태는 이벤트가 아니라 새 상태이기 때문이다 |
| `session_work_views.go` `workStatusAsShown`·`readWorkTask` | 읽는 경로 하나를 재사용해야 화면과 드리프트하지 않고, 이 이미지가 쓰지 않는 상태의 접힘도 그 자리에서 읽힌다는 것을 말한다 |
| `session_work_views.go` JSON 블록 | 답을 내는 JSON 구조를 이름으로 고정하지 않는 이유 — 어떤 구조가 상태를 싣는지는 상태 도메인의 일이다 |
| `session_work_views.go` `workTaskView`·`workTurnView`·`workTasksView`·`workTurnsView` | 뷰가 **보여주는 것과 보여주지 않는 것**(마이그레이션 이력의 출처, 부모의 장부 표식 제외)을 정하고, 이관이 끝나기 전에는 답을 거부한다는 이유를 말한다 |
| `session_work_views.go` 원본 기록 블록 | 턴이 어디서 왔는지는 재시도한 저장을 두 번째 턴으로 만들지 않게 하는 기록이고, 사람이 고른 문장이 턴의 요청으로 실린다는 것을 말한다 |
| `session_work_views.go` 결정 기록 블록 | 자유 문장은 사람의 말일 뿐 결정이 아니고 선택지에 행동이 없으면 보낼 문장일 뿐이라 결정 행이 남지 않는다는 것을 말한다 |
| `session_work_views.go` 턴 카운터 블록 | 턴 집합이 바뀌었으니 카운터도 움직이고, 읽기 전 값을 가진 부모는 다시 읽어야 한다는 것을 말한다 |
| `session_work_http.go` 파일 머리말 | 이 표면이 남아 있는 것과 없어진 것(원장 모양의 뷰·사건 투영)을 밝히고, 과거 관리 사건을 턴으로 꾸며내면 사람의 입에 넣는 말이 된다는 이유를 말한다 |
| `session_work_http.go` `managerWorkDBReviewAnswersPath`·`reviewAnswerBody` | 답의 작성자는 인증 경계가 만든 값이지 앱이 정한 이름이 아니며, 이 값으로는 도구·승인·머지가 열리지 않는다는 것을 말한다 |
| `session_work_http.go` `serveReviewAnswers` 블록 | 답이 다음 턴으로 저장되고 사람의 대화의 턴을 복원하지 않으며, 모니터 레인에 한 번만 알린다는 것을 말한다 |
| `session_work_http.go` `storeReviewAnswer` 블록 | 검증과 저장이 한 트랜잭션이고, 재시도는 알림을 다시 보내지 않는다는 것을 말한다 |
| `session_work_http.go` `serveWorkTasks`·`serveWorkTurns` | 세션 안과 밖이 같은 목록 구현을 보게 하여 독자가 세션과 다른 태스크를 볼 수 없게 하는 이유를 말한다 |
| `session_work_http.go` `workViewPreamble`·`writeWorkView` | 사이드카가 loopback만 묶는 배포 전제와, 넓은 바인드가 기록을 pod 네트워크에 노출하지 않게 하는 이유 · 오류 분류가 한 곳에 모이는 이유를 말한다 |
| `session_work_records.go` 파일 머리말 · `workID` · `workError` | 기록의 기본형은 이 데이터베이스의 사실이지 장부의 유산이 아니며, id는 호출자가 만들어 모호한 첫 답을 같은 id로 재시도하게 하고 오류는 코드로 구분한다는 것을 말한다 |
| `session_work_records.go` `workBookSession` · `workClock` | 부모가 어디까지 읽었는지(이어하기 위한 정보)와 테스트에서 저장 시각을 고정하는 이유를 말한다 |
| `session_work_records.go` `requestSafeInt`·`dispatchIntended`·`dispatchDispatched` | 큰 정수는 조용히 잘리지 않고 거절되는 이유와, 넘긴 사실을 지우면 나중에 아무것도 나가지 않았다는 잘못된 읽음이 생기는 이유를 말한다 |
| `session_work_records.go` `staleChoiceMessage`·`newClaimToken` | 뒤처진 화면의 선택지가 자기 코드(stale_choice)로 말해 사람에게 입력값을 남겨 주는 이유와, 소유권이 시각이 아니라 제시해야 하는 토큰인 이유를 말한다 |
| `session_work_records.go` `workViewCall`·`maxWorkViewBytes`·`workReporter`·`workViewLimit`·`workViewStatus` | 한 홉의 상한과 넘긴 페이지의 상한이 다른 자리라야 되는 이유, 관리자 작업 DB가 없는 워크로드가 무엇을 답하는지, 한도가 범위를 벗어나면 잘라내지 않고 거절하는 이유, 거절 분류가 한 곳에 모이는 이유를 말한다 |
| `session_work_open_decision.go` 4블록 | 제안 식별이 최신 턴에서만 되고 검토 밖에서는 아무것도 걸리지 않으며, 옛 이미지가 만든 트리거 본문이 `blocked` 행도 검토로 보는 이유를 말한다 |
| `session_work_open_decision_test.go` · `session_work_choices.go` | 승격 전 스키마를 다시 만들어야 하는 전제와, 입력 와이어에서 생략과 null·빈 문자열이 다른 의미라는 점, 이 배열을 붙일 수 있는 주체가 하나뿐이라는 점을 말한다 |
| `session_work_completion.go` 5블록 | 모니터의 완료 판정이 무엇을 근거로 내렸는지(모은 결과·기준·읽은 것)와, 어떤 수집 결과가 기준에 맞는지 판단은 모니터의 몫이며 플랫폼은 사람이 고른 것으로 좁히지 않는다는 점을 말한다 |
| `session_work_parent_reply.go` · `session_work_remote_receipt.go` · `session_work_remote_receipt_test.go` | 최종 응답과 요청의 결속이 러너의 완료된 플랫폼 DB 호출로만 일어나며 한 발화의 두 맥락이 모호하다는 점, 이 인덱스를 쓰는 주체가 러너의 메인 스레드 도구 이벤트뿐이라는 점, 외부 K3s 게이트웨이가 두 JSON-RPC 호출로 표현되고 되돌아온 것을 쓰는 쪽이 아무것도 쓰지 않는다는 점을 말한다 |
| `session_work_choice_schema_test.go` 포인터 1줄 | 사본을 지우고 정본(`workChoicesSchemaDescribed`)을 가리키는 포인터만 남긴다 — 운영 규칙 「포인터는 남기고 포인터가 가리키는 내용의 사본은 지운다」의 형태 |

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**임을 기계로 확인했다 — `git diff -U0`의 변경 줄 중 주석이 아닌 줄이 0건이다.
빌드·게이트는 이 패스가 건드린 파일에서 모두 통과한다(전체 결과는 PR 본문).

## 남는 것 / 다음에 열 자리

- **D·E 표면은 이번 패스에서 닫지 않았다.** D 5행 179줄 · E 47행 137줄이 그대로 `—`로 남는다 —
  이 패스의 예산 400줄을 L 표면의 한 덩어리가 다 썼고, 원장 순서대로 다음 패스가 가져간다.
- **L 표면의 미판정도 그대로 남는다.** `session_work_views_test.go` 47줄은 이 패스의 예산(400줄)을
  넘겨 원장 순서대로 다음 패스가 가져간다 — 원장 판정 칸은 `—`로 남았다.
- **열린 PR이 겹치는 행**은 이 패스에서 뺐다. 그 행들은 열린 PR이 `완료`로 올리고, 그 PR이
  머지된 뒤에야 다음 패스가 그 행을 본다.
