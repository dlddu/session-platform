# 2026-12-12 턴 티켓 축 주석 필요성 판정

- 대상 파일: data-plane/cmd/agent/turn_ticket.go · data-plane/cmd/agent/turn_ticket_test.go
- 표면: L(줄머리 주석) 2행 185줄 — D·E 표면은 이 두 파일에 없다
- 판정일: 2026-12-12 · task: rct_20261127-0001 · 모델: tbm_session-platform-comment-necessity

## 제거 목록 — 선언 재진술·사본 주석 (3줄)

| 위치 | 부류 | 사유 |
| --- | --- | --- |
| turnTicketAnswer 타입 앞 doc | 선언 재진술 | 타입 이름과 필드 목록(Ticket·State·Epoch·Seq·Status·Response)이 이미 「접수 번호가 무엇으로 resolve되는가」를 말한다 — 지울 때 잃는 사실이 없다. |
| turnTicketAnswer.Status 필드 doc | 사본 주석 | 같은 뜻의 문장이 turnTicket.status 필드 doc에 이미 있다(「status is the turn의 end status」). 같은 사실을 두 곳에 두면 한쪽만 고칠 때 다른 쪽이 거짓이 된다. |
| waitForIdleLane 헬퍼 doc | 선언 재진술 | 이름이 이미 「lane이 idle이 될 때까지 기다린다」를 말한다 — 잃는 사실이 없다. |

제거 3줄 · 유지 182줄.

## 유지 목록 — 필요 사유 (묶음마다 한 문장)

| 묶음 | 필요 사유 |
| --- | --- |
| 파일 머리말(접수 번호가 다른 턴의 답으로 풀리는 네 갈래) | 접수 번호가 엉뚱한 턴의 답으로 풀리면 부모 레인이 잘못된 답을 기록한다 — 미발행·동시 요청·종료된 턴·재시작 각 갈래를 막는 장치와 그 이유가 코드 형태만으로는 보이지 않는다. |
| agentTurnPath·agentTurnsPath 경로 doc | 이 경로가 lane 경로이면서 loopback 전용인 이유(호출자는 옆 pod의 sidecar뿐)를 알려야 다른 곳에서 붙여 쓰려 하지 않는다. |
| turnTicketsReported·turnTicketsKept 상한 doc | 잘라낸 부분을 말없이 넘기면 「이게 전부다」가 거짓이 되고 표가 롤러 한두 번 안에 물어지므로 이 상한이 설계보다 훨씬 넓다는 사실이 근거다. |
| turnTicketState 상수 doc | absent·unknown_run·expired 가 서로 다른 답이고 호출자의 다음 행동이 다르므로 이름만으로는 구분이 안 된다. |
| turnTicket 구조체 필드 doc | seq·status·from/to·public 각 값이 스크롤백 마커·종료 상태·응답 경계와 어떻게 대응하는지가 코드만으로는 드러나지 않는다 — 특히 from/to 가 입력 마커 직후·종료 마커 직전이라 요청이 자기 답에 들어가지 않는다는 계약. |
| turnTicketBook doc | 접수 번호는 발급한 런에서만 의미가 있고 그 런의 스크롤백에 답이 산다 — 메모리 보관이 우연이 아니라 목적이라는 점. |
| issue·lookup·formatTurnTicket·parseTurnTicket doc | 번호 발급이 큐 락과 함께 이뤄지고 답이 없는 경우와 다른 런의 번호가 구별돼야 하며 형식이 run-number 라 두 런이 눈에 구분된다는 사실. |
| turnFinalSource·answerTurnTicket·publicTurnEvents doc | 최종 답의 출처가 projector마다 다르고 답이 오염되면 안 된다는 계약, 다른 런의 접수 번호는 이 경로에서 수집되지 않는다는 사실. |
| 테스트 헤더·케이스별 doc | 각 테스트가 어떤 실패 모드를 막는지 이름만으로는 알 수 없다 — 거부 시 번호를 내지 않기·동시 요청이 합쳐지지 않기·재시작 뒤 옛 번호가 다른 턴으로 풀리지 않기·오래된 접수가 expired 라 답하는 것. |
| newHeldClaudeLane doc | 턴이 끝나지 않는 lane 이 있어야 큐에 대기한 프롬프트가 계속 대기한다는 전제 — 이 전제 없이는 테스트가 검사하는 상황이 성립하지 않는다. |
| TestAClaudeCodeReceiptCarriesItsTurnsFinalAnswer doc | Claude Code lane 에는 final_answer 가 없고 마지막 성공 result 레코드가 답이라는 계약(백그라운드 작업이 따라오면 한 턴에 result 가 여러 개) — 코드만으로는 답이 어느 레코드인지 알 수 없다. |

## 이후의 증분 재판정

- 이 패스 이후 두 파일의 주석이 바뀌면 다음 패스에서 증분 재판정한다.
