# 19차 판정 패스 — 세션 작업(work) 뷰·기록·HTTP 표면 (2026-12-12)

이 패스가 판정한 범위는 **12개 행 · 394줄**이다 — `data-plane/cmd/agent/`의 세션 작업(work) 기록이
**세션 밖 독자에게 보이는 면**(뷰·페이지·HTTP 표면)과 그 기록이 **쓰이는 데 쓰이는 기본형**(records)이다.
원장 L 표 327개 행 가운데 판정 칸이 `—`이었던 행들 중 **열린 PR 70건이 건드리지 않는 행**만 골랐다.

## 판정 절차

정책의 필요성 시험 그대로다 — 각 주석에 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을
하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」를 묻고, 예라면 그 결과를 한
문장으로 적어 이 패스의 유지 목록에 남겼다. **사유를 못 대면 지웠다.**

사전 제외는 한 가지뿐이었다 — 열린 PR이 같은 파일을 고치는 행. 파일이 실제로 겹치는 경우만 뺐고,
판단이 어려운 주석·원장 충돌은 좁히는 사유가 아니다. 뺀 행은 원장 판정 칸이 `—`로 그대로 남는다.

## 걷은 것 — 2건, 순 제거 3줄

| 자리 | 이미 말하는 곳 | 판정 |
| --- | --- | --- |
| `session_work_views.go` 의 `checkRequestChoiceTurn` doc 1줄 | 같은 파일의 `choiceTurn` doc 블록 — 「only the latest turn's choices are current — so a screen left open while the task moved on is refused rather than acted on」 | 제거 — 같은 파일이 이미 그 규칙을 말한다(사본) |
| `session_work_choice_schema_test.go` 의 「A turn write carries the same shape only to clear it …」 2줄 | `session_work_choices.go` 의 `workChoicesSchemaDescribed` doc — 「Turn writes carry it only to clear; task_review_open is the writer」 | 제거 — 사본을 지우고 정본을 가리키는 포인터 1줄만 남김 |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

| 자리 | 왜 유지인가 |
| --- | --- |
| `session_work_views.go` 파일 머리말 | 독자가 보는 표면의 경계를 정한다 — 부모가 다른 시스템에 넘긴 claim token·operation key·dispatch state는 사람이 읽는 대상이 아니다 |
| `session_work_views.go` `workOpenTurns` | 대기가 「아직 아무도 집지 않은 요청」이고 running이 「부모가 집었지만 끝내지 않은 것」이라 두 결과가 다르고, 턴이 없는 것이 보통이라 개수가 없는 것이 아니라 0으로 오는 이유를 말한다 |
| `session_work_views.go` `storeRequestAsTurn` | 사람의 요청이 채팅 메시지가 아니라 **작업의 다음 턴**이 되고 아무것도 깨우지 않는다는 것을 정한다 |
| `session_work_views.go` review → planned 전이 블록 | 보여준 상태와 저장된 상태가 다를 수 있어(옛 이미지가 쓴 행) 자격 판단을 저장 전에 해야 하는 이유를 말한다 |
| `session_work_views.go` 멱등 블록 | 같은 id·같은 말은 이미 붙은 턴으로, 같은 id·다른 말은 두 번째 턴이 아니라 충돌로 다루는 규칙이 코드에 없다 |
| `session_work_views.go` `choiceTurn` | 선택지는 최신 턴의 것만 현재이고 화면이 뒤처졌으면 거부한다는 규칙이 함수 이름에 없다 |
| `session_work_views.go` `receiveRequestOnReviewTask` | 수령 사실과 상태 이동을 한 트랜잭션에 두고 무엇을 건드리지 않는지 말하며, 계약 문서를 가리킨다 |
| `session_work_views.go` CAS 블록 | CAS 대상이 **저장된 단어**와 읽은 버전인 이유 — 디스크만이 다른 쓰기자가 이미 옮겼을 수 있는 자리다 |
| `session_work_views.go` 「앱이 아니라 여기서」 블록 | 요청 저장과 상태 이동이 한 사실이므로 앱이 옮기면 추측이 된다는 이유를 말한다 |
| `session_work_views.go` 「다른 무엇도 건드리지 않는다」 블록 | 이 쓰기가 정하는 범위(설명·선택지·다른 상태)와 사람이 문장을 보냈다고 결정이 끝나지 않는다는 것을 말한다 |
| `session_work_views.go` 「아무것도 깨우지 않는다」 블록 | 인계는 별도 관심사이고 저장된 턴을 기준으로 해야 재검사가 빠지지 않는다는 이유를 말한다 |
| `session_work_views.go` 버전 블록 | 버전이 상태와 함께 움직이는 이유 — 상태는 이벤트가 아니라 새 상태이기 때문이다 |
| `session_work_views.go` `requestReceivesTheTask` | 자격 판단의 기준이 화면에 **보여준** 상태인 이유를 말한다(디스크의 바이트가 아니다) |
| `session_work_views.go` `workStatusAsShown` · `readWorkTask` | 읽는 경로 하나를 재사용해야 화면과 드리프트하지 않고, 이 이미지가 쓰지 않는 상태의 접힘도 그 자리에서 읽힌다는 것을 말한다 |
| `session_work_views.go` JSON 블록 | 답을 내는 JSON 구조를 이름으로 고정하지 않는 이유 — 어떤 구조가 상태를 싣는지는 상태 도메인의 일이다 |
| `session_work_views.go` `workTaskView` · `workTurnView` · blocked 한 줄 · `workTasksView` · `workTurnsView` | 뷰가 **보여주는 것과 보여주지 않는 것**(마이그레이션 이력의 출처, 부모의 장부 표식 제외)을 정하고, 이관이 끝나기 전에는 답을 거부한다는 이유를 말한다 |
| `session_work_http.go` 파일 머리말 · `workRequestBody` | 요청의 작성자는 인증 경계가 만든 값이지 앱이 정한 이름이 아니며, 이 값으로는 도구·승인·머지가 열리지 않는다는 것을 말한다 |
| `session_work_http.go` `serveWorkRequests` · 멱등 · `storeWorkRequest` | 요청이 다음 턴으로 저장되고 검증과 저장이 한 트랜잭션이며, 같은 id 재요청은 이미 한 인계를 다시 하지 않는다는 것을 말한다 |
| `session_work_http.go` 인계 블록 | 모니터 레인으로 넘기는 유일한 경우(사람의 판단을 기다리던 태스크)와 나머지는 다음 조회 때 발견된다는 것을 말한다 |
| `session_work_http.go` `serveWorkTasks` · `serveWorkTurns` | 세션 안과 밖이 같은 목록 구현을 보게 하여 독자가 세션과 다른 태스크를 볼 수 없게 하는 이유를 말한다 |
| `session_work_http.go` `workViewPreamble` · `writeWorkView` | 사이드카가 loopback만 묶는 배포 전제와, 넓은 바인드가 기록을 pod 네트워크에 노출하지 않게 하는 이유 · 오류 분류가 한 곳에 모이는 이유를 말한다 |
| `session_work_records.go` 파일 머리말 · `workID` · `workError` | 기록의 기본형은 이 데이터베이스의 사실이지 장부의 유산이 아니며, id는 호출자가 만들어 모호한 첫 답을 같은 id로 재시도하게 하고 오류는 코드로 구분한다는 것을 말한다 |
| `session_work_records.go` `workBookSession` · `workClock` | 부모가 어디까지 읽었는지(이어하기 위한 정보)와 테스트에서 저장 시각을 고정하는 이유를 말한다 |
| `session_work_records.go` `newClaimToken` · `workReporter` · `workViewLimit` · `workViewStatus` | 소유권은 시각이 아니라 제시해야 하는 토큰인 이유, 관리자 작업 DB가 없는 워크로드가 무엇을 답하는지, 한도가 범위를 벗어나면 잘라내지 않고 거절하는 이유, 거절 분류가 한 곳에 모이는 이유를 말한다 |
| `session_work_views_test.go` 6블록 | 페이지 모양을 서버 구조체가 아니라 테스트가 선언하는 이유, 이전 장부 이력이 origin 기록으로 남는 이유, 커서가 뒤로 걷는 이유를 말한다 |
| `session_work_open_decision.go` 8블록 | 미결 제안이 최신 턴에서만 식별되고, 대기 판정이 말하는 조건(명시된 주체·기한·재시도, 열린 검토·미해결 질문이 없을 것)이 코드에 없어, 공백 집합의 정본이 있는 자리도 밝힌다 |
| `session_work_open_decision_test.go` · `session_work_choices.go` · `session_work_completion.go` | 승격 전 스키마를 다시 만들어야 하는 전제, 입력 와이어에서 생략과 null·빈 문자열이 다른 의미라는 점, 판정 기준이 배정에 묶여 뒤의 편집이 이미 수집된 질문을 바꾸지 못하는 이유를 말한다 |
| `session_work_parent_reply.go` · `session_work_remote_receipt.go` · `session_work_remote_receipt_test.go` | 최종 응답과 요청의 결속이 러너의 완료된 플랫폼 DB 호출로만 일어나는다는 점과 한 발화의 두 맥락이 모호하다는 점, 이 인덱스를 쓰는 주체가 러너의 메인 스레드 도구 이벤트뿐이라는 점, 외부 K3s 게이트웨이가 두 JSON-RPC 호출로 표현된다는 점을 말한다 |
| `session_work_choice_schema_test.go` 포인터 1줄 | 사본을 지우고 정본(`workChoicesSchemaDescribed`)을 가리키는 포인터만 남긴다 — 운영 규칙 「포인터는 남기고 사본은 지운다」의 형태 |

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**임을 기계로 확인했다 — `git diff -U0`의 변경 줄 중 주석이 아닌 줄이 0건이다.
빌드·테스트·게이트는 이 패스가 건드린 파일에서 모두 통과한다(전체 결과는 PR 본문).

## 남는 것 / 다음에 열릴 자리

- **D·E 표면은 이번 패스에서 닫지 않았다.** D 5행 179줄 · E 47행 137줄이 그대로 `—`로 남는다 —
  이 패스의 예산 400줄을 L 표면의 한 덩어리가 다 썼고, 원장 순서대로 다음 패스가 가져간다.
- **L 표면의 미판정도 그대로 남는다.** 이번 패스가 판정한 12행은 판정 칸이 `완료`가 되었고,
  나머지 행은 `—`로 남았다 — 미판정 잔여의 행 단위 수치는 게이트가 실측해 출력한다.
- **열린 PR이 겹치는 행**은 이 패스에서 뺐다. 그 행들은 열린 PR이 `완료`로 올리고, 그 PR이
  머지된 뒤에야 다음 패스가 그 행을 본다.
