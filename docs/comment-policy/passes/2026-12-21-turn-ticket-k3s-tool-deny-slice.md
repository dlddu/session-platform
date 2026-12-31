# 2026-12-21 턴 티켓 축 · K3s MCP 도구 거부 축 주석 필요성 판정

- 대상 파일: data-plane/cmd/agent/turn_ticket.go · data-plane/cmd/agent/turn_ticket_test.go · data-plane/cmd/agent/k3s_mcp_tool_deny.go
- 표면: L(줄머리 주석) 3행 220줄 — D·E 표면은 이 세 파일에 없다
- 판정일: 2026-12-21 · task: rct_20261127-0001 · 모델: tbm_session-platform-comment-necessity
- 기준선: origin/main 72ba517 (#533) — 2026-12-12 판정 시도(#387 head 21da7b0)의 main 병합 후 재측정

## 제거 목록 — 선언 재진술·사본 주석 (5줄)

| 위치 | 부류 | 사유 |
| --- | --- | --- |
| turnTicketAnswer 타입 앞 doc | 선언 재진술 | 타입 이름과 필드 목록이 이미 「접수 번호가 무엇으로 resolve되는가」를 말한다 — 지울 때 잃는 사실이 없다. |
| turnTicketAnswer.Status 필드 doc | 사본 주석 | 같은 뜻의 문장이 turnTicket.status 필드 doc에 이미 있다(「status is the turn의 end status」). 같은 사실을 두 곳에 두면 한쪽만 고칠 때 다른 쪽이 거짓이 된다. |
| waitForIdleLane 헬퍼 doc | 선언 재진술 | 이름이 이미 「lane이 idle이 될 때까지 기다린다」를 말한다 — 잃는 사실이 없다. |
| k3sMCPCalledTool doc | 선언 재진술 | 「이름이 말하는 도구를 돌려준다」를 그대로 옮겨 적은 것이고, tools/call 이 아니면 빈 문자열을 돌려주는 사실은 바로 아래 코드가 말한다. |
| writeK3SMCPDenied doc | 선언 재진술 | 「거부된 호출을 쓴다」를 그대로 옮겨 적은 것이고, 정책으로 걸리는 호출에만 이 함수가 호출되는 사실은 호출 지점이 말한다. |

제거 5줄 · 유지 215줄.

## 유지 목록 — 필요 사유 (묶음마다 한 문장)

| 묶음 | 필요 사유 |
| --- | --- |
| 턴 티켓 파일 머리말(접수 번호가 다른 턴의 답으로 풀리는 네 갈래) | 접수 번호가 엉뚱한 턴의 답으로 풀리면 부모 레인이 잘못된 답을 기록한다 — 미발행·동시 요청·종료된 턴·재시작 각 갈래를 막는 장치와 그 이유가 코드 형태만으로는 보이지 않는다. |
| agentEpoch doc | 접수 번호의 앞 절반이 프로세스 재시작마다 바뀐다는 사실과, 재시작이 모든 레인의 큐와 접수부를 비운다는 사실이 코드만으로는 드러나지 않는다 — 스케줄러 사이드카가 같은 사실을 GET /queue 에서 읽는 이유까지 이어진다. |
| agentTurnPath·agentTurnsPath 경로 doc | 이 경로가 lane 경로이면서 loopback 전용인 이유(호출자는 옆 pod의 sidecar뿐)를 알아야 다른 곳에서 붙여 쓰려 하지 않는다. |
| turnTicketsReported·turnTicketsKept 상한 doc | 잘라낸 부분을 말없이 넘기면 「이게 전부다」가 거짓이 되고 표가 롤러 한두 번 안에 물어지므로 이 상한이 설계보다 훨씬 넓다는 사실이 근거다. |
| turnTicketState 상수 doc | absent·unknown_run·expired 가 서로 다른 답이고 호출자의 다음 행동이 다르므로 이름만으로는 구분이 안 된다. |
| turnTicket 구조체 필드 doc | seq·status·from/to·public 각 값이 스크롤백 마커·종료 상태·응답 경계와 어떻게 대응하는지가 코드만으로는 드러나지 않는다 — 특히 from/to 가 입력 마커 직후·종료 마커 직전이라 요청이 자기 답에 들어가지 않는다는 계약. |
| turnTicketBook doc | 접수 번호는 발급한 런에서만 의미가 있고 그 런의 스크롤백에 답이 산다 — 메모리 보관이 우연이 아니라 목적이라는 점. |
| issue·withdraw·lookup·formatTurnTicket·parseTurnTicket doc | 번호 발급이 큐 락과 함께 이뤄지고 답이 없는 경우와 다른 런의 번호가 구별돼야 하며 형식이 run-number 라 두 런이 눈에 구분된다는 사실. |
| turnFinalSource·answerTurnTicket·publicTurnEvents doc | 최종 답의 출처가 projector마다 다르고 답이 오염되면 안 된다는 계약, 다른 런의 접수 번호는 이 경로에서 수집되지 않는다는 사실. |
| laneTurnSummary·laneTurnPage·요약 필드 doc | 밖에서 보는 요약이 턴의 말이 아니라「무슨 일이 되었는가」만 담는다는 계약과, 그 판단 근거가 이미 있는 두 곳(레인 대화·작업 기록)이라 셋째 사본이 둘과 어긋날 수 있다는 이유. |
| attachTurnProgress doc | 이 읽기가 왜 여기에만 있는지를(사람 화면의 특정 턴 읽기라 화면용 경로에 독자가 없다) 알지 않으면 같은 정보를 다른 경로에 복제하게 된다. |
| 순서 계약 주석(epoch 먼저 확인·스크롤백 append·엔드 마커와 결과 동시 발행) | 순서를 바꾸면 낡은 접수 번호가 오늘의 첫 턴으로 풀리는 사고가 되므로, 왜 이 순서인지는 코드 형태에서 드러나지 않는다. |
| 커서·페이지 주석 | 새 것이 먼저 오는 순서와 「전부다」와 「윈도우」를 구분하는 이유가 호출자 읽기에서 결정된다. |
| 테스트 헤더·케이스별 doc | 각 테스트가 어떤 실패 모드를 막는지 이름만으로는 알 수 없다 — 거부 시 번호를 내지 않기·동시 요청이 합쳐지지 않기·재시작 뒤 옛 번호가 다른 턴으로 풀리지 않기·오래된 접수가 expired 라 답하는 것. |
| newHeldClaudeLane doc | 턴이 끝나지 않는 lane 이 있어야 큐에 대기한 프롬프트가 계속 대기한다는 전제 — 이 전제 없이는 테스트가 검사하는 상황이 성립하지 않는다. |
| TestAClaudeCodeReceiptCarriesItsTurnsFinalAnswer doc | Claude Code lane 에는 final_answer 가 없고 마지막 성공 result 레코드가 답이라는 계약(백그라운드 작업이 따라오면 한 턴에 result 가 여러 개) — 코드만으로는 답이 어느 레코드인지 알 수 없다. |
| k3sMCPDeniedTools doc | 금지 목록이 다른 저장소(dlddu/reconciler-local)의 Claude 설정과 글자 그대로 같아야 하고 끝의 `*` 가 접두사 규칙이라는 사실이 코드만으로는 드러나지 않는다 — 목록이 어긋나면 정책이 조용히 느슨해진다. |
| JSON-RPC 메서드 상수 doc | 이 프록시가 단순 전달이 아니라 읽어 처리하는 두 메서드가 무엇인지가 코드만으로는 드러나지 않는다 — 필터가 무엇을 봐야 하는지가 정해진다. |
| maxK3SMCPRequestBody doc | 버퍼 상한이 왜 4MiB 인지에 대한 근거(요청은 작은 JSON-RPC 봉투이고 가장 큰 것은 리소스 매니페스트)가 코드에 없다. |
| denyK3SMCPTools doc | mcode 는 `--permission full` 로 돌아 자체 거부 규칙이 없고 워크로드 pod 에는 토큰도 다른 K3s MCP 경로도 없으므로 이 프록시가 금지 목록이 걸릴 유일한 자리라는 이유(AC-G5·AC-G6), 그리고 파싱되지 않는 본문을 넘기지 않고 거절하는 이유. |
| k3sMCPCalledToolWithArguments doc | 인자를 함께 꺼내는 이유가 이 프록시 밖의 레인 좁히기(k3s_mcp_monitor_surface.go)에 있고, 서버의 두 읽기는 무엇을 요청했는지에 따라 사람에게 물으므로 달라진다는 사실. |
| writeK3SMCPDeniedReason doc | 프로토콜 오류가 아니라 도구 결과로 답해야 모델이 왜 실패했는지 읽고, 하지 못하는 호출자가 누구라면 되는지 알아야 그 문장을 다르게 쓸 수 있기 때문. |

## 이후의 증분 재판정

- 이 패스 이후 세 파일의 주석이 바뀌면 다음 패스에서 증분 재판정한다.
- 2026-12-21 재측정: 이전 판정 시도(2026-12-12, head 21da7b0)의 결과를 main 72ba517 위에 다시 얹어 줄 수·지문을 다시 쟀다 — turn_ticket.go 149줄 · turn_ticket_test.go 41줄 · k3s_mcp_tool_deny.go 25줄.
