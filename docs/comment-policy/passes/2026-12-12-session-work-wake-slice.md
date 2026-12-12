# 2026-12-12 주석 필요성 판정 — 세션 작업 기동·모니터 대기 축

- reconciler task: `rct_20261119-0001` (모델 `tbm_session-platform-comment-necessity`)
- 범위: 원장 L 표 3행 400줄 — `session_work_relay_wake.go` 245줄 · `session_work_cancel_legacy_test.go` 104줄 · `session_work_monitor_view_test.go` 51줄 (정의 「판정 슬라이스」의 400줄 예산을 정확히 채웠다)
- 결과: **제거 9줄 · 유지 391줄** (판정 대상 400줄)
- 패스 성격: 필요성 시험을 마친 범위의 판정 상세. 「유지는 기록으로 끝난다」 — 남긴 주석(묶음마다)마다 필요 사유 한 문장을 아래에 적었다.

## 제거 목록 (9줄)

유형은 하나 — **선언 재진술**(정책 「판정 규칙」의 「코드 재진술」). 제거한 줄은 바로 아래 함수·타입의 이름과 시그니처가 이미 말하는 것을 한 번 더 진술한 doc 첫 줄이다. 그 뒤에 붙어 있던 **사유 문단은 남겼다** — 사유는 필요성 시험의 결과지 재진술이 아니다.

| 범위 | 제거 | 근거(좌표) |
|---|---|---|
| `data-plane/cmd/agent/session_work_relay_wake.go` | 7줄 | `wakesMonitorLane`·`claimWakeIntent`·`wakeDeliveryID`·`relayRequestWake` 네 심볼의 doc 첫 줄(함수 이름이 이미 하는 일을 한 문장으로 되풀이한 것) 4줄, `readWakeIntent` doc 전체(1줄) — 즉시 아래 코드가 같은 사실을 말한다. |
| `data-plane/cmd/agent/session_work_monitor_view_test.go` | 2줄 | `monitorOneQueueRow` doc 첫 줄과 그 뒤 빈 구분선 — 테스트 도우미의 이름과 본문이 이미 말하는 사실. |

제거한 줄은 전부 주석이다 — 코드·테스트 로직의 변경은 0줄이다.

## 유지 목록 (391줄)

| 범위 | 줄 수 | 필요 사유(묶음마다 한 문장) |
|---|---|---|
| `data-plane/cmd/agent/session_work_relay_wake.go` | 238 | 사람이 답한 순간을 모니터 레인에 알리는 이유와 「기다리는 사람의 답은 답을 기다리는任务」 라는 정책 판단, durable row 이 필요한 네 개의 seam(커밋과 hop 사이·hop 과 ack 사이·양쪽 재시작·같은 요청의 재전송) 각각이 언제 어떻게 복구되는지, 한 요청을 두 경로가 동시에 집지 않게 하는 규칙이 턴의 `started_at` 을 어디로 읽는지, 소유자 경로로 넘어가는 요약 prompt 의 계약 — 전부 이 파일 안에서만 복원되는 동시성·복구 계약이다. |
| `data-plane/cmd/agent/session_work_cancel_legacy_test.go` | 104 | 옛 이미지 바이트와 오늘의 쓰기 경로가 「blocked」 라는 같은 낱말로 가리키는 두 갈래를 한 파일이 구분해 시험하는 이유, 원시 fixture 가 `task_put` 을 우회해 만드는 이유, 회수 대기가 질문이 붙은 두 행에만 있는 이유 — 이 테스트 파일의 존재 이유 자체가 여기 적혀 있다. |
| `data-plane/cmd/agent/session_work_monitor_view_test.go` | 49 | 세션 밖 읽기 전용 화면이 무엇을 담고 무엇을 담지 않는지, 답하지 않는 레인과 쉬는 레인의 구분, 재시작 뒤 남는 것과 지나가는 것의 분리, 창(bound)이 전체처럼 읽히면 안 되는 이유 — 화면 계약의 경계가 코드에만 있다. |

## 이 패스가 다루지 않은 것

- 원장 L 표의 나머지 미판정 행 · D 표면 5행(179줄) · E 표면 47행(137줄) — 정의 「판정 슬라이스」의 400줄 예산이 이 패스로 가득 찼다. 다음 패스의 몫이다.
