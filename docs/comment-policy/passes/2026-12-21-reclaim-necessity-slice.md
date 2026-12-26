# 회수(workload pod)·모니터 회수 테스트 축 주석 필요성 판정 (2026-12-21)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 4행 · **56줄**
(L 표면 4행 56줄)을 필요성 시험으로 닫았다 — **제거 3줄 · 유지 53줄**.

범위는 **workload pod 회수 축**이다 — `control-plane/internal/adapter/k8s/workload_pod.go` ·
`control-plane/internal/service/workload_pod.go` 와 그 회수 경로를 고정하는 데이터 평면 테스트
`data-plane/cmd/agent/monitor_reclaim_test.go` · `data-plane/cmd/agent/monitor_reclaim_receipt_test.go`.
같은 모델의 열린 형제 task 56건의 준비된 PR 과 대상 레포의 열린 PR 134건의 변경 파일 목록을 전수
대조해, 이 4행이 어느 형제·PR 과도 겹치지 않음을 확인했다(교집합 0).

이 패스는 `완료` 로 서 있었지만 `passes/` 링크가 없어 「유지는 기록으로 끝난다」가 성립하지 않던
세 행(`workload_pod.go` 두 행 · `monitor_reclaim_test.go`)을 실제로 판정해 사유를 이 파일에 적었다.
나머지 한 행(`monitor_reclaim_receipt_test.go`)은 이번에 처음 판정한 행이다.

## 제거 3줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `data-plane/cmd/agent/monitor_reclaim_test.go` `TestReclaimMonitorProof` 안의 단언 위 주석 1줄 | 「it must not take the monitor's recovery tool away」 — 단언이 보장하는 것을 되풀이한 문장 | ① 같은 블록의 단언과 실패 문구 `monitor denied on a raw SQL debug sidecar` — 그 문구가 「raw SQL 디버그 사이드카에서도 모니터가 회수 도구를 잃지 않는다」를 그대로 말한다. 남긴 앞절 「The raw SQL debug switch opens the parent's pair」은 `rawSQL` 이 부모 레인의 쌍을 여는 사실이라 코드에서 읽히지 않는다 |
| `data-plane/cmd/agent/monitor_reclaim_receipt_test.go` `receiptFixture` doc 주석 2줄 | 「receiptFixture builds the same finished task the receipt test uses, lets the caller bend the ledger, and returns what a reclaim of worker-1 answers」 — 함수 이름·`bend` 인자·반환값을 그대로 옮겨 적은 문장 | ① 함수 이름 `receiptFixture` 와 바로 아래의 `terminalFixture(t, s, workViewHandler(t, s), "task")` 호출 — 「끝난 태스크를 만든다」는 사실이 두 곳에 이미 있다. `bend` 인자와 반환값은 시그니처에 그대로 있다 |

## 유지 53줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다. 17개 묶음이다.

| 위치 | 왜 남나 |
| --- | --- |
| `control-plane/internal/adapter/k8s/workload_pod.go` `ReclaimWorkloadPod` 의 타입 라벨 검사 위 9줄 | 타입 라벨을 「무엇이어야 하는가」 대신 「무엇이면 안 되는가」로만 검사한다는 것은 코드에서 보면 결함처럼 읽힌다 — workload 종류를 특정 타입으로 고정하면 동일하게 얼어붙는 다른 타입을 전부 거절해 조용히 실패하기 때문이다(관측된 결과는 다섯 분의 여섯을 담지 못한 것이다). workload 종류를 물을 자리는 서비스 쪽이고 그 질문은 호출 전에 저장 기록과 영속 매니페스트로 이미 답해 둔 곳이다. codex-manager 를 빼는 것도 같은 이유로 — 타입을 말하지 않는 파드는 라벨 하나로 지울 대상이 아니다 |
| 같은 파일 `ReclaimWorkloadPod` 의 삭제 전파 선택 위 2줄 | `DeletePropagationOrphan` 이라는 상수 이름만으로는 「의존 자산을 남긴다」가 읽히지 않고, 이 레포에서 의존 자산에 공유 PVC 가 들어 있다. 두 번째 절은 `Preconditions` 의 `ResourceVersion` 이 GET 과 DELETE 사이 소유 증명이 바뀌는 것을 막는 이유다 — 코드에는 전제 조건이 있다는 것만 있고 왜 필요한지는 없다 |
| `control-plane/internal/service/workload_pod.go` `reclaimWorkloadPod` doc 주석 2줄 | 점유 Lease 를 restore 와 같은 것으로 잡는다는 사실이 함수 이름이나 본문에는 없다. 두 번째 절은 이 경로가 대기 중인 아카이브를 앞당기지 않고 저장된 세션도 바꾸지 않는다는 계약이다 — 둘 다 코드만 따라가서는 확인되지 않는다 |
| 같은 파일 `reclaimWorkloadPod` 의 Lease 기한 주석 1줄 | 공유 컨텍스트의 제한 시간이 Lease 기간보다 짧아야 하는 이유다 — `leaseRenewInterval` 이 갱신 간격이라는 것만 보여 주고 그 값을 요청 기한으로 쓰는 것이 왜 정합 조건인지는 코드에 없다. 같은 컨텍스트가 저장소 읽기와 apiserver 쓰기에 함께 쓰여 그 예산이 공유된다는 사실도 함께 담는다 |
| 같은 파일 `reclaimWorkloadPod` 의 상태 조건 위 13줄 | 타입을 codex-task 로 고정한 것이 동일하게 얼어붙는 다른 타입의 회수를 전부 거절해 남은 파드의 다섯 분의 여섯을 조용히 거부만 하던 이유다. 매니저 레인을 빼는 것도 아카이브가 다르기 때문이 아니라 그 레인이 다른 세션을 감독하므로 회수하면 감독자가 없어지기 때문이다 — 조건식만으로는 둘 다 이유가 없다 |
| `data-plane/cmd/agent/monitor_reclaim_test.go` `TestReclaimMonitorProof` 의 raw SQL 주석 1줄 | raw SQL 디버그 스위치가 부모 레인의 쌍을 여는 사실이 코드에는 없다 — 스위치 이름만 보고는 모니터 회수 도구와 어떤 관계인지 알 수 없다 |
| 같은 파일 `TestMonitorReclaimPreservesReceipts` 의 슬롯 주석 2줄 | 퇴역한 슬롯이 아직 옛 회계를 들고 있지만 live 스키마는 더 이상 그걸 만들지 않는다는, 오랫동안 쌓인 사실이다 — `unmigratedSlot` 헬퍼를 읽지 않으면 알 수 없다 |
| 같은 파일 `TestMonitorReclaimPreservesReceipts` 의 모드별 주석 3줄 | `open assignment` · `open preserved` 라는 모드 이름이 도메인 사실로 번역되지 않는다. 「작업자가 끝나지 않았다」와 「답은 있고 작업자 종료 시각도 남아 있으나 턴만 열려 있다」의 차이는 두 SQL 만으로는 보이지 않는다 — 어느 모드가 무엇을 비우는지가 곧 이 테스트의 구분 기준이다 |
| `data-plane/cmd/agent/monitor_reclaim_receipt_test.go` `receiptFixture` doc 주석 2줄 | `calls` 카운터가 무엇을 세는지 — 컨트롤 평면에 요청이 몇 번 갔는지 — 를 말하지 않으면 네트워크에 닿기 전에 막힌 거절과 서버가 준 거절을 이 테스트가 구별하지 못한다. 그 카운터를 없앤 판단 근거가 여기에 있다 |
| 같은 파일 `TestReclaimAcceptsLedgerRecordedResultWithoutReceipt` doc 4줄 | 영수증과 원장 기록이 같은 말을 한다고 보는 이유다 — 원장이 턴의 산출물을 들고 있으므로 영수증은 플랫폼이 발행했을 것일 뿐 이미 지나간 결과다. 영수증 이전의 턴은 영수증을 받을 수도 없고 앞으로도 받을 수 없으며, 끝난 태스크에 있던 그런 턴 하나가 파드를 제자리에 봉인하고 있었다 |
| 같은 파일 `TestReclaimAcceptsLedgerRecordedResultWithoutReceipt` 안의 주석 2줄 | `ticket` 이 영수증이라는 사실을 말하지 않으면 그 컬럼을 NULL 로 만든 갱신이 무엇을 흉내 내는지 읽을 수 없다. 답과 순번과 종료 시각은 모두 기록되어 있고 플랫폼이 발행했을 영수증만 없다는 것이 이 테스트가 세우는 상황이다 |
| 같은 파일 `TestReclaimSkipsTurnThatEndedEmpty` doc 4줄 | 같은 워커로 두 턴을 동시에 보낸 중 하나가 실행되지 않아 답도 영수증도 없이 끝난 턴이 남는 상황이 중복 dispatch 로 어떻게 만들어지는지 설명한다. 거기에 잃을 것이 없고 태스크가 끝났으니 재시도가 답을 채울 수도 없다 |
| 같은 파일 `TestReclaimSkipsTurnThatEndedEmpty` 안의 주석 3줄 | 검토 중인 태스크에는 턴을 추가할 수 없고(`sp_work_review_refuses_turn`) 실제로 있었던 태스크는 끝난 상태였기 때문에 어떤 재시도도 빈 턴을 채울 수 없다는 결론이 서고, 그 조건을 만들어 낸 SQL 갱신의 목적이 드러난다 |
| 같은 파일 `TestReclaimSkipsTurnThatEndedEmpty` 안의 주석 1줄 | 넣은 턴이 진짜 턴 옆에 붙은 쌍둥이이고 같은 워커에 배정되었다는 사실 — INSERT 한 줄만으로는 중복 dispatch 의 모양이 보이지 않는다 |
| 같은 파일 `TestReclaimStillRefusesWorkInFlight` doc 3줄 | 건너뛰기가 넘어서면 안 되는 경계가 무엇인지 — 답도 종료 시각도 없는 턴은 파드가 아직 하고 있을 일이다 — 를 말하고 이 가드가 존재하는 이유를 밝힌다 |
| 같은 파일 `TestReclaimStillRefusesWorkInFlight` 안의 주석 1줄 | 위와 같은 빈 턴에서 종료 시각만 뺀 차이 — 그 차이만이 「끝났다고 말하는 것이 없다」를 만든다 |

## 판단이 갈린 것

- **`monitor_reclaim_test.go` 의 raw SQL 주석을 2줄에서 1줄로 줄였다.** 앞절은 `rawSQL` 이 부모
  레인의 쌍을 여는 사실이라 남겼다. 뒷절은 단언이 보장하는 것을 되풀이했으므로 지웠다 — 남긴
  이유와 지운 이유가 같은 주석에 나란히 있으면 다음 패스가 무엇을 어디까지 지웠는지 읽을 수 없다.
- **`receiptFixture` doc 주석의 첫 문장을 지웠다.** 「the same finished task the receipt test
  uses」는 `terminalFixture` 호출과 함수 이름이 이미 말하는 사실이고, `bend` 인자와 반환값은
  시그니처가 말한다. `calls` 카운터의 이유만 남겼다 — 이 테스트가 「거절이 네트워크에 닿기 전에
  났는지」를 구별하는 근거가 그 카운터 하나뿐이라서다.

## 코드 동작은 변하지 않았다

비-주석·비-공백 줄이 판정 전후 **바이트 동일**이다. 제거한 것은 주석 줄뿐이고 실행 경로에 손대지
않았다. `monitor_reclaim_test.go` 와 `monitor_reclaim_receipt_test.go` 는 주석만 줄었고 테스트
본문과 단언은 그대로다.

## 남는 것

**이 슬라이스 밖이다.** 원장 L 표면의 미판정 잔여(나머지 행)와 D 표면 6행·E 표면 51행은 같은
모델의 다음 판정 슬라이스가 definition 「판정 슬라이스」의 크기 규칙(400줄)을 그대로 이어받는다.
