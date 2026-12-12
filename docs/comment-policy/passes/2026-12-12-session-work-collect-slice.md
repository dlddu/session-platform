# 2026-12-12 세션 작업 수거·완료·종료 축 판정 패스 — 세션 작업 수거·완료·종료 축 주석 필요성 판정 (2026-12-12)

범위는 원장 L 표의 6행 170줄이다 — `data-plane/cmd/agent/session_work_collect.go` 100줄 ·
`session_work_collect_test.go` 25줄 · `session_work_completion.go` 20줄 ·
`session_work_completion_test.go` 7줄 · `session_work_terminal.go` 9줄 ·
`session_work_terminal_contract_test.go` 9줄. 같은 축(결과 수집 → 완료 판정 → 종료 기록)의 구현과
그 계약을 세우는 테스트다. 원장 표에서 이 축에 남은 미판정 행은 이 6행이 전부이고, 400줄 예산보다
작게 끝난 사유는 이 축에 남은 대상이 없음이다.

판정 결과: **제거 3줄(2건) · 유지 167줄(11묶음)**.

## 걷은 것 — 두 대목, 순 제거 3줄

| 자리 | 판정 | 실측 |
| --- | --- | --- |
| `collectWorkTurn` 앞 doc (1줄) | 선언 재진술. 「collectWorkTurn is turn_collect inside the transaction」 은 함수 이름과 호출하는 SQL 연산 이름만 옮겨 적었다. 같은 자리가 부르는 `turn_collect` 가 정본이므로 이 문장은 그 정본의 사본이다 | 제거 |
| `closeStoredResult` 앞 doc (2줄) | 코드 재진술. 「answers a collection on a dispatched turn whose answer and worker end are already recorded, and with close ends the turn with that end」 는 바로 아래 SQL 의 조건(`a.ticket IS NOT NULL AND a.worker_ended_at IS NOT NULL AND t.response IS NOT NULL`)과 `close` 인자의 쓰임을 그대로 옮겨 적은 것이지, 왜 이런 분기가 필요한지에 대한 사유가 없다 | 제거 |

## 유지 — 11묶음, 묶음마다 필요 사유 한 문장

| 묶음 | 필요 사유 |
| --- | --- |
| `session_work_collect.go` 파일 머리말(19줄) | 수거 결과를 **플랫폼이** 모델의 요약이 아니라 원문 그대로 턴에 쓰는 이유(요약할 대상이 모델의 것이 아니다)·관측 레코드를 두지 않는 이유(기록이 둘이면 쓰기마다 비교가 붙는다)·레시프트를 디스패치 기록에 두는 이유(레인을 재시작한 뒤에도 답이 들어온 열린 턴을 그 종료 시각으로 닫아야 한다) |
| `collectEvidence` · `readCollectEvidence` | 읽기가 네트워크 호출이어서 슬롯의 유일한 연결을 잡은 트랜잭션 **밖**에 일어나야 하는 이유, 실패마다 이유를 싣는 이유(거부된 호출자가 나중에 이유 없는 충돌을 만나지 않게) |
| `readWorkerReceipt` · `readParentReply` | 레시프트가 배정(클레임·키·타깃·지시) 단위로 색인되어 **다른 배정의 레시프트를 돌려주지 않는** 이유, 부모의 답이 묶인 자리(`task_direct_reply_context`)와 그 대조 기준 |
| `recordWorkerResult` · `recordParentReply` · `finishCollection` | 트랜잭션 안에서 배정을 다시 읽는 이유(읽은 뒤 배정이 바뀌었으면 다른 작업에 쓰지 않는다)·턴 카운터를 옮기는 이유(옛 값을 든 독자가 그 변화를 봐야 한다)·답이 없으면 끝내지 않는 이유 |
| `addWorkReceiptColumn` · `upgradeToCollected` · `upgradeToVerdict` · `collapseWorkObservation` | 스키마 이동이 왜 이 순서인지(크래시 때 절반 상태가 남지 않는다 · 두 테이블이 함께 있는 슬롯은 추측이 아니라 거부 · 열이 생기기 전에 인덱스를 세운다)·옛 관측 행에서 **사본**은 옮기지 않는 이유(아무도 읽지 않는다) |
| `requireCollectedResult` · `refuseUncollectedFields` · `stored` · `workerFinal` | 어떤 턴이 결과로 설 수 있는지(디스패치·레시프트·종료 시각이 모두 있을 것)·평범한 턴 쓰기가 이 필드를 못 쓰는 이유(수거가 그 자리를 소유한다)·아직 돌지 않거나 실패한 것은 결과로 쓰지 않는 이유 |
| `session_work_completion.go` 3건 | 완료 판정은 **모니터의 판단**이고 사람이 고른 것으로 좁히지 않는다는 이유(2026-12-12)·완료로 가는 모든 길의 공통 선행 조건·옛 판정 이름(`completion_check`)을 받는 이유(옛 이미지의 모니터가 그 이름을 보낸다) |
| `session_work_terminal.go` 3건 | 레시프트가 배정 단위로 색인되어 **배정되지 않은 작업의 레시프트를 읽지 않는** 이유·결과 턴이 모이는 기준(수거된 것만 센다)·사람의 결정을 읽는 자리(그 사람이 고를 때 기록된 결정) |
| `session_work_collect_test.go` 머리말 3건 | 옛 이미지가 남긴 관측 테이블을 **테스트가 만드는** 이유(이 이미지는 만들지 않는다 · 버전 7 슬롯을 세우기 위해서)·옛 슬롯을 열 때 사실이 어디로 옮겨지는지(레시프트와 종료 시각은 디스패치 기록으로, 수락 시퀀스와 최종 답은 열린 턴으로, 판단은 완료 판정으로) |
| `session_work_collect_test.go` 단언 주석 6건 | 레인을 다시 묻지 않는 이유(레코드에 종료 시각이 있다)·아무도 넘겨받지 않은 턴은 수집할 것이 없다는 것·레시프트가 있으면 「첫 전송이 닿지 않았다」 도피구가 닫힌다는 것·기준을 **그대로** 인용한다는 것·옛 판정 이름을 쓴 모니터의 처리·두 테이블이 함께 있는 슬롯은 거부한다는 것 |
| `session_work_completion_test.go` · `session_work_terminal_contract_test.go` 9건 | 완료 판정이 쓰이는 자리와 완료의 선행 조건(AC-N19)·옛 판정 이름을 보낸 모니터의 처리·취소가 완료만큼 확고한 이유·끝난 결과에 정정이 붙지 않는 이유(질문·선택지·요청·재검토 모두 못 붙는다)·옛 이미지가 남긴 질문이 여전히 거부되는 이유 |

## 남기는 형태

남긴 167줄은 모두 사유가 코드·문서 안에서 복원되지 않는 자리다 — 클러스터의 유효성 계약
(수거는 플랫폼이 한다), 트랜잭션 경계의 이유, 스키마 이동의 크래시 안전성, 그리고 각 테스트
단언이 막는 것. 지운 3줄은 같은 정보의 사본이었다.
