# 미점유 풀 주석 필요성 판정 (2026-12-22)

원장 **L 표 5개 행** — 합계 **110줄** — 에 필요성 시험을 돌렸다.
결과는 **제거 0줄 · 유지 110줄**.

이 슬라이스는 **남아 있던 미점유 풀 전체**다. 현재 main(`3a038a3`) 기준으로 미판정 466행/19,555줄 중
① 같은 모델의 **열린 형제 task 56건**이 자기 원장 행을 `완료` 로 잡고 있는 행 373행/13,793줄,
② 그 밖의 행 중 **열린 PR 이 실제로 건드리는 파일**이라 definition 「판정 슬라이스」의
「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 뺀 행 88행/5,652줄 — 이 둘을
제외하면 **남는 것이 이 5행/110줄뿐**이다. 그래서 400줄 예산보다 **아래**에서 끝난다
(사유: 남은 대상이 없음 + 파일이 겹치는 열린 PR).

이 다섯 표면의 주석은 대체로 **코드가 말하지 못하는 사실**을 말한다 — 필드에서 확인된 결함의
형태(#169), 테스트 대조의 순서와 그 순서의 이유, 클러스터 밖에 있는 호출자 등록의 선행 조건.
제거 대상은 없었다.

## 범위(원장 행의 첫 파일 경로 사전순)

- `data-plane/cmd/agent/` — `claude_otel_test.go` · `claude_run_deadline_test.go` · `codex_plugin_refresh_lanes_test.go`
- `deploy/base/` — `service.yaml` · `session-mcp-serviceaccount.yaml`

## 유지 — 필요 사유를 댄 자리

줄 수는 그 자리(묶음)가 차지하던 주석 줄 수다. 합계 110줄.

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `codex_plugin_refresh_lanes_test.go` · 머리 첫 단락 | 7 | 이 파일이 **필드에서 확인된 결함(#169)**의 형태를 재현한다는 사실 — 부모 갱신이 새 리비전을 알렸지만 그 규칙을 쓰는 모니터 레인은 옛 본문을 읽고 `workload-pods.md` 를 받지 못한 — 을 코드에서 알 수 없다 |
| `codex_plugin_refresh_lanes_test.go` · `monitoringSeed` 위 | 2 | 이 픽스처가 **어느 리비전의 모니터링 스킬**인지(규칙 본문 + #169 부터만 있는 참조 파일) — 이름과 필드만으로는 무엇을 설치한 건지 알 수 없다 |
| `codex_plugin_refresh_lanes_test.go` · `laneRefreshPair` 위 | 2 | 이 픽스처가 **갱신이 가로지를 실제 형태**(HOME 이 따로이고 codex CLI 가 따로인 두 레인을 한 매니저 파드가 함께 돌리는 것)인 이유 — 테스트가 무엇을 세우는지 알 수 없다 |
| `codex_plugin_refresh_lanes_test.go` · 레인 역할/실행 구분 단락 | 5 | 레인이 **역할과 그 역할의 실행을 함께 이름**하는 이유(관리 설정이 렌더하는 주소에 둘 다 들어 있고 실행 없는 역할은 파드가 만들 수 없다)·역할마다 하나씩 따로 만드는 이유(짝을 이룬 파드가 그렇게 minted 하고 사이드카가 둘을 구분한다) — 필드만 보면 왜 둘이 한 쌍인지 모른다 |
| `codex_plugin_refresh_lanes_test.go` · `seedBothLanes` 위 | 2 | 이 픽스처가 **부팅과 같은 방식**으로 리비전을 설치하는 이유 — 그래야 뒤의 갱신이 「추가」가 아니라 「변경」을 본다 |
| `codex_plugin_refresh_lanes_test.go` · `installed` 위 | 3 | 이 함수가 **레인 자신이 설치한 파일**을 읽는다는 사실 — 즉 보고된 이름은 주장이고 파일이 사실이다 — 를 고정하는 이유 |
| `codex_plugin_refresh_lanes_test.go` · 단일 갱신 단락 | 4 | 갱신 하나가 **부모와 돌아가는 모니터를 같은 리비전에** 두어야 하는 이유(같은 클론을 각 레인의 HOME 에 설치한다)·이 테스트가 #169 가 겪은 행동(모니터가 옛 본문을 유지하고 `workload-pods.md` 를 받지 못함)에서 실패하는 이유 |
| `codex_plugin_refresh_lanes_test.go` · 시작 상태 단락 | 2 | 두 레인이 **부팅이 남긴 상태(옛 본문·신규 파일 없음)**에서 시작한다는 전제 — 이 전제가 깨지면 아래 단정이 vacuous 해진다 |
| `codex_plugin_refresh_lanes_test.go` · 마켓플레이스 이동 단락 | 1 | **마켓플레이스가 #169 때처럼 이동한다**는 전제 — 갱신이 무엇을 보고해야 하는지 |
| `codex_plugin_refresh_lanes_test.go` · 사실 먼저 단락 | 3 | **각 레인이 실제로 설치한 파일**을 먼저 단정하는 이유 — #169 가 틀린 답을 그 답이 옳아 보이는 동안 찾아냈으므로 갱신이 스스로 말하기 전에 단정한다 |
| `codex_plugin_refresh_lanes_test.go` · 주장 단락 | 1 | 다음 단정이 **두 레인과 한 리비전을 모두 이름해야 한다**는 요구 — 갱신의 대답이 무엇을 담아야 하는지 |
| `codex_plugin_refresh_lanes_test.go` · 클론 하나 단락 | 2 | **클론은 레인당 하나가 아니라 하나**인 이유(레인마다 클론하면 마켓플레이스 push 를 사이에 두고 두 레인이 각자 성공처럼 보이는 리비전으로 갈라질 수 있다) |
| `codex_plugin_refresh_lanes_test.go` · 모니터 갱신 단락 | 5 | 모니터 레인이 **자기 진행 중인 턴에서** 갱신한다는 사실과 그 갱신이 **부모의 게이트에 물어보면 사람의 채팅이 한가할 때(모니터 라운드가 도는 대다수 시간) 거부된다**는 점 — 그래서 왜 「거절」이 정상 경로인지 알 수 없다 |
| `codex_plugin_refresh_lanes_test.go` · 이름 순서 단락 | 2 | **물어본 레인이 먼저, 그다음 모니터**라는 순서 규칙과 **턴당 한 번의 갱신은 자신의 것이라 부모의 것을 쓰지 않는다**는 규칙 — 응답의 필드 순서가 왜 이 모양인지 |
| `codex_plugin_refresh_lanes_test.go` · 전송 시점 단락 | 2 | 모니터 파일에 대한 플랫폼 줄이 **모니터의 턴이 끝날 때까지 기다리는** 이유 — 턴 출력 안의 플랫폼 줄은 모델의 말처럼 보인다 |
| `codex_plugin_refresh_lanes_test.go` · 사람 채팅 통지 단락 | 4 | **사람의 채팅에도 자신의 파일 변경만** 알려주는 이유(부모의 설치 스킬이 이미 읽었을 대화 밑에서 바뀌었다 · AC-J7 의 전사 줄이 정확히 그 용도)·반대로 모니터의 라운드에 대해서는 **아무것도 말하지 않는** 이유 |
| `codex_plugin_refresh_lanes_test.go` · 모니터 MCP 경로 단락 | 2 | 모니터 레인의 스킬 MCP 가 **자기 경로**를 향해야 위의 수정이 실제로 호출하는 쪽에 닿는다는 사실 |
| `codex_plugin_refresh_lanes_test.go` · 복원 모드 단락 | 1 | **복원 모드**에서는 부팅이 없는 프록시를 기다리는 timeout(codexSidecarWait)을 다 소모한다는 점 — 테스트가 기다리는 대상이 왜 다른지 |
| `codex_plugin_refresh_lanes_test.go` · 실패 보고 단락 | 2 | 시드를 받지 못한 **짝 레인은 성공으로 접지 않고 그 실패로 보고된다**는 이유·그래도 **물어본 레인의 갱신은 그대로 성립한다**는 이유(자기 파일은 실제로 바뀌었다) |
| `codex_plugin_refresh_lanes_test.go` · 동기화 실패 단락 | 5 | 모니터의 스킬 디렉터리가 **파일로 대체되면** 동기화가 실패하고 부모는 성공하는 이유(디렉터리와 파일은 다른 디렉터리로의 동기화를 못 한다)·그래서 **부모의 파일은 실제로 바뀌었으니** 최상위 답이 거짓말은 아니라는 점·그래서 레인을 따로 세어야 한다는 결론 |
| `codex_plugin_refresh_lanes_test.go` · 모델 통지 단락 | 1 | 모델에게 주는 문장이 **레인을 이름하고 현재로 믿지 말라**고 말한다는 사실 — 무엇을 단정했는지 |
| `codex_plugin_refresh_lanes_test.go` · 복구 단락 | 4 | 복원을 기다리는 레인은 **실패가 아니라 건너뛴다**는 이유(그 복원이 마켓플레이스를 직접 설치하니 따라잡는다)·따라잡는 방법이 **재시작**이라는 사실(부팅이 그 시점의 마켓플레이스로 자기 HOME 을 시드한다) |
| `codex_plugin_refresh_lanes_test.go` · 단일 대화 단락 | 3 | 대화 하나뿐인 파드가 **레인 이전과 똑같이 답한다**(레인 목록이 없고 최상위 필드가 전부다)·그 통지가 **갖지 않은 레인에 대해 아무것도 말하지 않는다**는 사실 |
| `codex_plugin_refresh_lanes_test.go` · `/monitor` 경로 단락 | 3 | 모니터 레인의 자체 경로가 **여전히 이름만으로 거부**되고 모니터의 대화로 답해지지 않는다는 사실 — 경로 거부 규칙의 예외가 아니다 |

| `claude_run_deadline_test.go` · `runDeadline` 위 | 5 | 이 타입이 **한 턴의 컨텍스트가 언제 끊을지 말하는 것**이고 벽시계 deadline 이 고정 호출 상한과 같은 것이라서 읽어야 「한 시간짜리 턴」과 「일 끝날 때까지 도는 턴」을 **기다리지 않고** 구분한다는 이유 |
| `claude_run_deadline_test.go` · `deadlineRecordingRunner` 위 | 2 | 이 러너가 **턴의 deadline 을 보고한 뒤** 테스트가 놓아줄 때까지 또는 컨텍스트 취소까지 **막는** 이유 — 어디까지 기다려야 하는지 |
| `claude_run_deadline_test.go` · AC-E2 기본 단락 | 6 | **파드가 deadline 을 걸지 않은 턴은 deadline 을 갖지 않는다**는 AC-E2 의 결정적 형태(플랫폼이 예전에 30분 뒤에 자르던 그 건너감)·그리고 deadline 없는 턴이 **자기 일이 끝나면 그때 끝나고 성공으로 끝난다**(기한 없는 턴은 끝나지 않는 턴이 아니다) |
| `claude_run_deadline_test.go` · AC-E2 읽기 단락 | 4 | 이 deadline 을 읽는 것은 **모든 턴을 도는 워크로드**(claude-code·codex 계열·두 매니저 레인·minimax-code)가 **공유**하는 읽기이고·미설정은 없음·설정값은 그대로 쓰이며·양수 duration 이 아니면 **조용히 상한을 심지 않고 부팅을 실패시킨다**는 규칙 |
| `claude_run_deadline_test.go` · 설정된 deadline 단락 | 3 | **설정된 deadline 은 여전히 deadline 이고** 그것이 자른 턴은 여전히 **timeout 으로 보고된다**는 사실 — 옛 기본값이 담고 있던 정책이 여기 그대로 있다 |
| `claude_run_deadline_test.go` · AC-E2/AC-E3 종료 단락 | 4 | **종료(shutdown)가 아직 일하는 deadline 없는 턴을 끝내는 수단**이며 **즉시** 끝내고 cancelled 로 닫지 열어 두지 않는다는 점·이 경로 뒤에는 **안전망이 없으니** 이 하나가 지켜져야 한다는 이유 |
| `claude_run_deadline_test.go` · 기록 읽기 단락 | 3 | `/read` 대신 **기록된 전사**를 읽는 이유 — 종료된 워크로드는 읽기를 거부한다(503)이고 이 테스트가 보는 것은 종료 전에 기록된 것이다 |

| `session-mcp-serviceaccount.yaml` · 머리 단락 | 13 | 게이트된 세션 헬퍼 파드의 **정체**(AC-F4)와 이 토큰이 **PocketAide 승인 API 가 이 플랫폼을 호출자로 알아보는 방식**(audience `pocket-aide`·AC-F3)·여기에 **RoleBinding 이 하나도 없어서** 헬퍼 파드는 apiserver 를 부르지 않고 **자동 마운트를 꺼서** apiserver 토큰이 어느 컨테이너에도 생기지 않는 이유·그리고 **PocketAide 앱의 「승인 게이트 설정」에 호출자로 등록해야** 게이트가 통과하며 **등록이 없으면 401 로 거부되고 fail-closed** 가 된다는 사실 — PR 프리뷰 네임스페이스는 등록하지 않아 게이트 대상 도구가 전부 거부된다는 점까지 |
| `service.yaml` · 머리 단락 | 3 | 이 Service 가 **클러스터 안에서 control plane(API + SPA)을 80번으로 노출하는** 일과 **외부 트래픽을 이 Service 로 보내는 Traefik IngressRoute 가 flux-cd-apps 저장소의 다른 파일(`apps/session-platform/ingress-route.yaml`)에 있다**는 사실 — 매니페스트만으로는 라우팅이 어디서 오는지 알 수 없다 |
| `claude_otel_test.go` · `TestClaudeOTelFromEnv` 위 | 1 | **절반만 도착한 자격 증명은 텔레메트리 꺼짐이지 실패한 파드가 아니다**는 규칙 — 이 테스트가 지키는 경계 |