# 플랫폼 도구·부모 확인 축 주석 필요성 판정 (2026-12-31)

원장 L 표 6개 행(92줄)에 필요성 시험을 돌렸다. 결과는 **제거 0줄 · 유지 92줄**.

이번 패스의 범위는 **AC-J10 플랫폼 도구 축**과 **AC-N26 부모 확인 축**이다 — control plane 과 data plane 이
같은 계약을 양쪽에 두고 있는 축(플랫폼 도구: 매니저의 sidecar 가 control plane 과 PocketAide 에 부르는 것)과,
모니터가 부모 채팅에 직접 사실 확인을 묻는 축(부모 확인: 기록·전달·적용)이다. 두 축의 주석은 대체로
「이 계약이 언제 성립하고 무엇이 깨지면 조용히 틀어지는가」를 말하며, 그 말은 코드 형태만으로는 나오지 않는다.

범위(원장 행 6개가 담는 6개 파일):

- `control-plane/internal/adapter/k8s/platform_tools.go` (10줄)
- `data-plane/cmd/agent/platform_tools_mcp.go` (21줄)
- `data-plane/cmd/agent/platform_tools_mcp_test.go` (5줄)
- `data-plane/cmd/agent/session_work_parent_check.go` (22줄)
- `data-plane/cmd/agent/session_work_parent_check_notice.go` (16줄)
- `data-plane/cmd/agent/session_work_parent_check_test.go` (18줄)

## 걷은 것 — 없다

이번 92줄에서 **필요 사유를 댈 수 없는 주석은 0줄**이었다. 코드 재진술·작업 흔적·장식 구분선에 해당하는
줄이 이 덩어리에는 없다. 두 개의 「Keep in sync」 는 짝 파일을 **가리키기만** 하고 그 내용을 옮겨 적지
않으므로 포인터로 남겼다.

## 유지 — 필요 사유를 댄 자리

| 자리 | 필요 사유 한 문장 |
| --- | --- |
| `platform_tools.go` 파일 머리 | 이 파일이 다루는 대면(플랫폼 도구)이 **어느 두 상대와 어떤 자격으로** 말하는지(매니저의 sidecar 가 control plane 과 PocketAide 에 pod 의 ServiceAccount 로 부른다) — PRD AC-J10 은 축만 말할 뿐 호출 자격은 말하지 않는다 |
| `platform_tools.go` 의 `Keep in sync` | 환경변수·토큰 파일·audience 가 control plane 과 data plane 에 **한 쌍으로** 놓여 있어 한쪽만 고치면 조용히 어긋난다 — 짝 파일을 가리키는 포인터다 |
| `platform_tools.go` 의 `SessionAPITokenAudience` | 토큰 audience 가 control plane 의 테넌트 토큰 audience 와 **같아야** 통한다 — 다르면 사이드카르 호출이 인증 단계에서 조용히 실패한다 |
| `platform_tools.go` 의 `platformToolsVolumes` | 토큰을 sidecar 한곳에만 두고 workload 컨테이너에는 loopback 주소만 주는 배분 — 두 주소를 모두 노출하면 어떤 구성에서 어느 쪽이 쓰이는지 알 수 없다 |
| `platform_tools.go` 의 클러스터 내 주소 블록 | control plane 의 클러스터 내 주소가 **내부 저장소 접근 API 와 파드 회수가 쓰는 것과 동일**해야 한다 — 다른 주소면 sidecar 가 회수된 파드에 닿지 못한다 |
| `platform_tools_mcp.go` 패키지 머리 | 플랫폼 도구 MCP 가 **무엇을 누구에게 대신 물어주는지**(매니저가 control plane 과 PocketAide 에 묻는 것을 loopback k3s-mcp-proxy sidecar 가 대신한다)와 **자격이 어디를 지나지 않는지**(호출도 자격도 K3s MCP 나 에이전트 컨테이너를 지나지 않는다) — 이 둘이 깨지면 노출 면이 넓어진다 |
| `platform_tools_mcp.go` 의 `Keep in sync` | 짝 파일을 가리키는 포인터 — 양쪽의 환경변수·토큰 파일 이름이 한 계약이다 |
| `platform_tools_mcp.go` 의 `platformRequestTimeout` | control plane 이 gateway 뒤에서 **0으로 스케일다운될 수 있어** 첫 요청이 기다린다 — 제한 시간이 이 사실에서 나온다 |
| `platform_tools_mcp.go` 의 `platformInstallTimeout` | 설치가 유휴 세션을 깨우고 **그 파드 자신의 토큰**을 기다린다 — 다른 토큰을 기다리면 안 된다 |
| `platform_tools_mcp.go` 의 `platformAPI` | upstream 하나가 sidecar 가 **이 파드의 ServiceAccount 로** 부르는 상대 — 자격이 타입 형태에서 안 보인다 |
| `platform_tools_mcp.go` 의 `newPlatformAPI` | 주소를 이름 짓지 않은 배포는 **nil 이 되고 그 도구는 목록에 뜨지 않는다** — 조용히 빠지는 경로 |
| `platform_tools_mcp.go` 의 토큰 없는 요청 | 토큰 없는 요청을 control plane 이 **운영자(모든 테넌트의 세션을 보는 사람)** 로 취급한다 — 그래서 토큰 파일 없는 주소는 시작하면 안 된다 |
| `platform_tools_mcp.go` 의 `chatPresence` | `last_seen_at` 이 **부재(null)** 인 것과 **값이 있는 것**이 다른 뜻이다(보지 못함 vs 떠남) — 둘을 섞으면 화면 상태를 잘못 판단한다 |
| `platform_tools_mcp.go` 의 `chatDiagnosticEvent` | PocketAide 가 **나중에 추가한 필드**는 여기서 버린다 — 필드 목록 자체가 계약이다 |
| `platform_tools_mcp.go` 의 `platformToolsFromEnv` | 두 upstream 이 모두 없으면 nil — 도구가 조용히 사라지는 경로 |
| `platform_tools_mcp.go` 의 스냅샷 복원 블록 | 복원이 **이 호출 안에서** 일어나면 호출이 토큰 기록보다 오래 갈 수 있다 — 호출자는 결과를 모른다 |
| `platform_tools_mcp_test.go` 의 `platformUpstream` | 테스트 더블이 **무엇을 받아 무엇으로 답하는지**(보낸 것을 기록하고 "METHOD path" 로 답한다) — 이 더블이 그 계약을 대신한다 |
| `platform_tools_mcp_test.go` 의 `call` | 도구 결과의 텍스트와 에러 여부를 돌려주고 **JSON-RPC 에러는 "rpc: <message>" 로 온다** — 에러를 판정하는 데 필요한 형식 |
| `platform_tools_mcp_test.go` 의 토큰 없는 요청 테스트 | 토큰 없는 요청은 control plane 의 **운영자 몫**이라 토큰 파일 없는 주소는 시작하면 안 된다 — 거절 사유가 이 계약에 있다 |
| `session_work_parent_check.go` 패키지 머리 | 부모 확인이 **무엇을 담는지**(모니터가 필요로 하고 부모 채팅만 볼 수 있는 사실)와 **무엇을 담지 않는지**(작업·턴·검토는 못 쓰고 승인도 없으므로 어느 레인도 사람 대신 말할 수 없다) — 기록과 프롬프트의 경계가 여기 있다 |
| `session_work_parent_check.go` 의 DDL 블록 | 스키마 버전 없이 추가한 이유(옛 이미지는 모르는 테이블을 몰라도 남은 기록은 다 안다)와 **인덱스가 반복 요청을 새 행 대신 outstanding 인 행으로 연결**하는 이유 — 새 버전을 세면 옛 이미지가 못 읽는다 |
| `session_work_parent_check.go` 의 `parentCheckLanes` | **어느 레인이 어떤 호출을 해도 되는지**의 방향 — 맵 방향을 거꾸로 읽으면 허용된 호출을 막는다 |
| `session_work_parent_check.go` 의 `servesParentChecks` | **레인이 하나뿐인 매니저**는 스스로 볼 수 있어 부모 확인을 제공하지 않는다 — 조건이 함수 이름에서 안 보인다 |
| `session_work_parent_check.go` 의 거절 블록 | 거절과 **반드시 남겨야 하는 철회**가 함께 와서 거래 밖으로 나간다 — 롤백하면 철회가 사라진다 |
| `session_work_parent_check.go` 의 `parentCheckBasis` | 답은 **요청이 세워졌을 때의 근거**(문구·전달 계획·사람이 마지막으로 말한 것)에 대는 것이고 **작업 버전은 쓰지 않는다**(모니터의 상태 쓰기가 버전을 움직인다) — 근거가 바뀌면 답이 무효가 되는 규칙 |
| `session_work_parent_check.go` 의 `parentCheckStanding` | 확인이 낡았는지 아니면 기다려야 하는지를 **구분해** 알려준다 — 두 경우의 처리가 다르다 |
| `session_work_parent_check.go` 의 `settleParentCheck` | 확인 하나를 **답·적용·철회** 세 갈래로 끝낸다 — 이름에서 세 번째 갈래가 안 보인다 |
| `session_work_parent_check_notice.go` 패키지 머리 | 전달 대상(요청한 부모, 그리고 답했거나 답이 없음을 알려야 하는 모니터)과 **전달이 outstanding 인 상태의 정의**(확인이 움직일 때까지) — 큐 유실·레인 바쁨·매니저 재생성은 지연만 준다 |
| `session_work_parent_check_notice.go` 의 `parentCheckIgnoredMax` | 턴을 끝냈지만 행동하지 않은 레인을 **다시 알려주는 횟수**의 한계 — 재알림 사이 대기 시간이 짧은 모델 장애보다 길다 |
| `session_work_parent_check_notice.go` 의 `Lane` 필드 | 누구에게 말하는지, 그리고 **알리기를 그만두면 빈 값** — 빈 값의 의미가 계약이다 |
| `session_work_parent_check_notice.go` 의 데이터베이스 확인 | `directCycle` 과 같이 **감시만 하고 데이터베이스를 만들거나 이전하지 않는다** — 파일이 없으면 오류가 아니라 조용한 무동작 |
| `session_work_parent_check_notice.go` 의 `tellParentCheck` | 모든 쓰기가 **레인과 읽은 시도**를 함께 적어 네트워크 호출 도중 도착한 답이 이긴다 — 대합 조건 |
| `session_work_parent_check_notice.go` 의 영수증 키 | 키가 시도를 이름지어 **잃어버린 답이 같은 영수증으로 돌아오고** 새 시도는 새 프롬프트다 — 재전송 규칙 |
| `session_work_parent_check_notice.go` 의 큐 유실 분기 | 레인이 재시작해 큐를 잃어도 **무시된 것이 아니다** — 그래서 시도 번호만 올린다 |
| `session_work_parent_check_test.go` 의 `parentCheckPod` | 두 레인이 **실제 에이전트 경로**이고 슬롯 데이터베이스가 실제 파일인 매니저 파드 — 모형만 스크립트되므로 이 더블이 계약의 절반을 대신한다 |
| `session_work_parent_check_test.go` 의 `recreate` | 같은 슬롯의 새 파드 — **큐와 영수증만 비고** 데이터베이스 파일만 남는다 — 복구 경계 |
| `session_work_parent_check_test.go` 의 `quiet` | 정산이 끝난 뒤에도 **전달 루프를 더 돌린다** — 이 함수가 있어야 배달의 부재가 드러난다 |
| `session_work_parent_check_test.go` 의 회귀 테스트 머리 | 이 테스트가 존재하는 이유(모니터가 부모 채팅이 설치·로드한 것을 볼 수 없어 사람이 옮겨야 했던 사례)와 **실제 전달 루프가 여기서 돈다**는 것 — 스케줄러가 대신 물어주지 않는다 |
| `session_work_parent_check_test.go` 의 파드 선행 분기 | **부모가 듣기 전에 파드가 간다** — 순서 계약 |
| `session_work_parent_check_test.go` 의 답 선행 분기 | 답은 **있지만** 매니저가 모니터가 적용하기 전에 간다 — 적용 시점 계약 |
| `session_work_parent_check_test.go` 의 영수증 유실 분기 | 전달에 대한 답이 **잃어지면 같은 시도가 다시 나간다** — 중복 방지 규칙 |
| `session_work_parent_check_test.go` 의 미검증 부분 폐기 | **검증되지 않은 부분을 버릴지는 사람의 몫** — 모니터는 평범히 묻지만 이미 outstanding 인 확인은 검토를 끝낼 수 없다 |
| `session_work_parent_check_test.go` 의 사람 답 분기 | **사람의 답이 확인을 옮긴다** — 앞서 물은 것은 끝난다 |
| `session_work_parent_check_test.go` 의 늦은 답 | **늦어도 현재이므로 여전히 news 다** — news 판정의 경계 |
| `session_work_parent_check_test.go` 의 마지막 단언 | **부모가 가진 작업은 부모가 검증하고 쓴다** — 쓰기 주체의 계약 |

## 코드는 한 줄도 바꾸지 않는다

지운 것은 주석뿐이다 — 이 패스에서는 지운 것이 0줄이므로 함수를 고친 곳이 없고 코드가 그대로다.
`git diff` 의 변경은 원장 행 6줄과 이 패스 파일뿐이다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.

## 판단이 갈린 것

- `platform_tools.go` · `platform_tools_mcp.go` 의 「Keep in sync」 두 줄은 **선언 재진술로 보일 수 있다.**
  짝 파일을 가리키기만 하고 그 내용을 옮겨 적지 않으므로 README 「포인터는 남기고 사본은 지운다」에 따라
  남겼다. 판단이 갈렸다는 사실은 여기 적고 원장 결과 칸에도 남긴다.
- `parentCheckLanes` · `parentCheckStanding` · `settleParentCheck` · `platformToolsFromEnv` 의 한 줄짜리
  설명은 함수 이름과 겹치는 면이 있다. 각자 **이름에서 나오지 않는 한 가지**(맵의 방향·두 값의 구분·세 번째
  갈래·nil 이 되는 조건)가 있어서 필요 사유를 댄다.

## 남는 것

- **D 표면과 E 표면에는 이번 범위에 파일이 없다** — 이번 슬라이스는 L 표면 6행(92줄)만 다룬다.
  원장 D·E 표면의 미판정 행은 이번 범위가 아니다.
- **제거 0줄** 이므로 주석 줄 수가 바뀌지 않는다 — 원장 행의 줄 수와 지문은 머지 후에도 같은 값이다.
