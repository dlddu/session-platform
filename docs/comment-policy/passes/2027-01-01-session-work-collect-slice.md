# 세션 작업 수거 표면 주석 필요성 판정 (2027-01-01)

`rct_20261129-0001` · 모델 `tbm_session-platform-comment-necessity` · L 표면 1행 106줄
(`data-plane/cmd/agent/session_work_collect.go` 106줄).

**판정 결과: 제거 7줄 · 유지 99줄.** 정의 「판정 슬라이스」의 400줄 예산 안에서
「세션 작업 수거(`turn_collect`)」 표면 1행을 통째로 가져왔다. 이 행은 세션 작업 축에서
파일째로 겹치는 열린 PR 이 하나도 없는 유일한 미판정 행이라 나머지 다섯 행은 (가) 로
비워 두고 이 행만 가져왔다.

이 판정은 2026-12-12·2026-12-21의 앞선 두 시도(PR #393 · PR #542)가 같은 행을 다루었던
것을 **현재 main 위에서 다시 한 판정**이다 — 그때의 대상 주석이 main 이 다시 써서
달라졌고, 그때의 원장 값과 패스 파일은 지금 main 의 실측과 맞지 않는다. 지워진 주석의
이력은 git 에 남는다.

## 판정 절차

정책 본문(`docs/comment-policy/README.md`)의 필요성 시험만 적용했다 —
*「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을
확인하는 데 상당한 비용을 치르는가?」*. 예라면 그 결과를 적은 한 문장이 필요 사유다.

이 표면의 주석 대부분은 **무엇이 왜 이렇게 생겼는지**를 적은 설계 근거다(수거는 모델의
복사가 아니라 플랫폼의 읽기라는 것, 한 사실에 두 기록자가 있으면 매 쓰기마다 비교가
필요하다는 것, 마이그레이션이 관측 기록을 어디로 옮겼는지에 대한 계약). 그런 근거는 코드
형태만으로는 나오지 않고 저장소 문서에도 없으므로 유지다. 반대로 **식별자 이름이 이미
말하는 것을 다시 말한 줄**과 **지나간 배치의 서술**은 제거다.

## 걷은 것 — 7줄

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| 패키지 doc 4줄 — 「This replaced an arrangement in which the model copied those values into turn_patch and the sidecar compared them with a separate record of what it had read (the "observed turn"). Two writers for one fact needed that second record and a comparison on every write; one writer needs neither.」 | 제거 | 지나간 배치의 서술이다 — 오늘의 코드에는 관측 기록이 없고, 그 이동은 같은 파일의 `collapseWorkObservation` doc 이 이미 말한다. 「한 사실에 두 기록자가 있으면 매 쓰기마다 비교가 필요하다」는 계약은 아래 패키지 doc 이 살아 있는 부분이 계속 말하고, 과거 배치와 비교하는 문장은 오늘의 형식을 고치는 사람이 알아야 할 사실이 아니다 — 이력 재진술이다 |
| `collectWorkTurn` doc 1줄 — 「is turn_collect inside the transaction.」 | 제거 | 함수 이름(`collectWorkTurn`)과 호출부(`turn_collect` 가 이 함수를 트랜잭션 안에서 부른다)가 이미 말한다 — 선언 재진술이지 필요 사유가 아니다 |
| `closeStoredResult` doc 2줄 — 「answers a collection on a dispatched turn whose answer and worker end are already recorded, and with close ends the turn with that end.」 | 제거 | 함수 이름(`closeStoredResult`)과 `collectEvidence.stored` 필드 doc(「there is nothing left to read, only to close」)이 이미 말한다 — 코드 재진술이다 |

제거한 7줄은 전부 주석이다. 코드 동작은 한 줄도 변하지 않는다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

### `data-plane/cmd/agent/session_work_collect.go` (106줄 → 99줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 패키지 doc — 수거는 모델의 복사가 아니라 플랫폼의 읽기(워커의 답과 부모의 답을 모델이 옮겨 적지 않고, 그 답을 본 에이전트가 그대로 쓴다) | 모델이 값을 옮겨 적게 하면 그 값이 모델의 글이 되고 검증할 사람이 없어진다 — 「누가 이 값을 썼는가」의 계약이 이 대목에만 적혀 있다 |
| 패키지 doc — 턴 옆에 남는 것은 디스패치 기록의 워커 영수증(어느 티켓에서 답이 왔고 워커 턴이 언제 끝났는가) | 정답이 이미 들어왔지만 아직 열린 턴을 나중에 닫으려면 영수증과 종료 시각이 턴 옆에 남아 있어야 한다 — 닫을 때 레인을 다시 읽지 않아도 되는 계약이 여기만 적혀 있다 |
| `collectedAccepted`·`collectedAnswered`·`collectedClosed` 상수 묶음 doc — 세 값이 각각 무슨 상태인지(영수증만 있음 / 결과가 턴에 있음 / 결과와 함께 턴이 닫힘) | `answered` 와 `closed` 의 차이가 이 표면의 반환값을 읽는 사람의 판단을 좌우한다 — 이름만으로는 턴이 종료됐는지 알 수 없다 |
| `collectEvidence` doc — 트랜잭션 전에 읽은 것이 워커인가 부모인가, 아니면 둘 다 못 읽은 이유이며, 읽기는 네트워크 호출이라 슬롯의 유일한 연결을 잡는 트랜잭션 전에 일어난다 | 이 순서를 뒤집으면 슬롯의 유일한 연결을 잠근 채 네트워크를 기다리게 된다 — 순서 제약이 코드 형태로는 드러나지 않는다 |
| `collectEvidence.stored` 필드 doc — 답과 워커 종료가 이미 기록된 디스패치 턴이라 읽을 것이 없고 닫기만 하면 된다 | `stored` 라는 bool 이름만으로는 「읽기를 건너뛰어도 되는 상태」와 「그저 기록이 있다」를 구분할 수 없다 |
| `readCollectEvidence` doc — 어떤 종류의 턴인지 정해 결과를 어느 에이전트에서 읽으며, 모든 실패가 이유를 실어 거부된다 | 거부된 호출자는 이유 없이 막힌 줄 알면 무엇을 고쳐야 할지 알 수 없다 — 거부가 항상 이유를 실어 나가는 계약이 여기만 적혀 있다 |
| `readWorkerReceipt` doc — 워커의 쓰기 영수증을 워커가 아니라 그 작업을 디스패치한 레인에 물으며, 영수증은 배정으로 색인되므로 다른 배정의 영수증이 이 배정으로 돌아오지 않는다 | 같은 배정에 다른 워커의 영수증이 붙으면 어느 워커의 결과인지 판정할 수 없다 — 색인 규칙이 코드 형태로는 드러나지 않는다 |
| `readParentReply` doc — 부모가 이 요청에 묶은 답(`task_direct_reply_context`)을 부모 에이전트에 **작업의 현재 버전**으로 물는다 | 버전이 몇인지 틀리면 부모가 다른 시점의 답을 준다 — 읽어야 할 정확한 도구 이름을 적은 정보가 여기만 있다 |
| 「A saved acceptance survives claim-token rotation and lane handoff.」 | 클레임 토큰과 레인이 바뀌어도 이미 저장된 영수증은 유효해야 한다 — 이 보존 계약이 코드 형태로는 드러나지 않는다 |
| 「A worker can finish between admission and registration. Return that result now, retaining acceptance even if the read fails.」 | 워커가受理된 뒤 등록되기 전에 끝나는 구간이 실제로 있고, 거기서 읽기가 실패해도 영수증은 지켜야 한다 — 이 시간 창을 아는 사람이 아니면 이 분기를 지운다 |
| `workerFinal` doc — 워커 턴이 잘 끝났을 때의 최종 답과 종료 시각이며, 아직 돌고 있거나 실패했거나 비었으면 결과로 쓸 것이 아니다 | 「빈 답」과 「아직 답하지 않음」과 「실패」를 구분하지 않으면 없는 답을 턴에 써 버린다 — 판정 경계가 여기만 적혀 있다 |
| `workerFailed` doc — 답 없이 끝난 워커 턴의 종료(오류·취소·할 말 없음)이며, 종료는 사실로 남기고 턴을 닫되 쓸 응답은 없다 | 실패에도 종료 시각은 보존해야 하고 응답은 없어야 한다는 구분이 코드 형태로는 드러나지 않는다 |
| `recordWorkerResult` doc — 워커의 영수증·수락된 seq·(끝났다면) 최종 답을 배정 대상 턴에 쓰며, 배정은 트랜잭션 안에서 다시 읽어 바뀌었으면 거부한다 | 읽기 뒤 배정이 바뀐 경우를 다시 쓰면 다른 작업의 결과가 그 턴에 얹힌다 — 재확인 계약이 여기만 적혀 있다 |
| 「A worker's receipt is proof the work went out, so it settles the dispatch state as well: nothing can be accepted that was not sent.」 | 디스패치 상태를 여기서 함께 정해야 「보내지 않은 것을 받은 것으로」 보지 않는다 — 두 사실이 한 줄로 묶인 이유가 코드 형태로는 드러나지 않는다 |
| 「The worker's end is kept with its receipt, so the turn can be closed with it later without reading the lane again.」 | 나중에 턴을 닫을 때 레인을 다시 읽지 않아도 되려면 종료 시각이 영수증 옆에 있어야 한다 — 재사용 가능성의 전제가 여기만 적혀 있다 |
| `recordParentReply` doc — 부모의 답과 그 답의 종료로 요청을 그대로 닫고, 답에 대해 다른 것은 기록하지 않는다 | 답을 한 번 읽고 바로 닫는다는 계약(두 번째 읽기를 만들지 않는 이유)이 코드 형태로는 드러나지 않는다 |
| `finishCollection` doc — 턴이 바뀌었을 때 턴 레인의 카운터를 옮겨 이전 값을 든 리더가 그 변화를 보게 한다 | 카운터가 움직이지 않으면 이전 값을 가진 리더가 바뀐 턴을 못 본다 — 이 동시성 계약이 여기만 적혀 있다 |
| `refuseUncollectedFields` doc — `turn_collect` 이 소유한 필드를 평범한 턴 쓰기에서 막고 대신 그 일을 하는 도구 이름을 알려 준다 | 어느 필드를 `turn_patch` 로 못 쓰는지와 대신 무엇을 부르는지를 한 곳에 모아 두지 않으면 두 경로가 갈라진다 — 소유권 경계가 여기만 적혀 있다 |
| `requireCollectedResult` doc — 결과 턴이 무엇을 갖추어야 다른 판단이 그 위에 설 수 있는지(디스패치 턴은 영수증·수락 seq·최종 답, 부모가 직접 답한 요청은 그 답과 함께 닫힘) · `closed` 는 디스패치 턴의 종료까지 요구한다 | 판단이나 결정이 설 수 있는 최소 조건과 「결과에 대한 질문은 아직 그 턴에 물어볼 수 있다」의 구분이 코드 형태로는 드러나지 않는다 |
| `addWorkReceiptColumn` doc — 옛 슬롯의 디스패치 기록에 워커 영수증 열을 붙이는 이유(`CREATE TABLE IF NOT EXISTS` 는 옛 표를 그대로 둔다) | 열이 없으면 `workSchemaLive` 이 그 열을 읽는 인덱스를 만들 수 없다 — 마이그레이션 순서 제약이 여기만 적혀 있다 |
| `upgradeToCollected` doc — 관측된 형태의 다음 단계이며, 이 스키마가 쓰지 않은 형태가 섞여 있으면 관측된 쪽과 수집된 쪽 중 어느 쪽이 이기는지 추측하지 않고 거부한다 | 크래시해도 중간 형태가 남지 않아야 하는 단계 경계와, 어느 쪽도 이기지 않은 상태를 고치지 않고 멈추는 규칙이 코드 형태로는 드러나지 않는다 |
| `upgradeToVerdict` doc — 이름이 바뀌는 표를 새 이름보다 먼저 만들어야 빈 표가 옆에 남지 않으며, 두 이름이 함께 있으면 추측하지 않고 거부한다 | 마이그레이션의 순서와 양쪽 다 존재할 때의 거부 규칙이 코드 형태로는 드러나지 않는다 |
| `collapseWorkObservation` doc — 관측 기록이 담고 있던 사실 중 아직 사실인 것만 새 기록으로 옮기고 관측 표는 버린다(영수증은 디스패치 기록에, 종료는 영수증 옆에, 수락된 seq 와 최종 답은 턴에, 각 작업의 최신 판정은 완료 판정으로) | 옮기지 않은 사실과 옮긴 사실의 경계가 마이그레이션의 결과값을 결정한다 — 무엇을 버리는지가 코드 형태로는 드러나지 않는다 |
| 「The final goes on the turn; the turn stays open, as the monitor left it, and closes with the worker's end now kept on the dispatch record.」 | 답은 턴에 쓰되 턴을 닫지는 않고 나중에 워커의 종료로 닫는다 — 「답이 들어왔다」와 「턴이 끝났다」를 구분하는 규칙이 여기만 적혀 있다 |
| 「A reader holding a task's turn counter from before the step has to see that its turns moved.」 | 이전 카운터를 든 리더가 턴 이동을 놓치지 않게 하는 것이 이 단계의 목적이므로, 카운터를 옮기는 이유가 여기만 적혀 있다 |
