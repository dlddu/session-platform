# 2026-12-26 주석 필요성 판정 패스 — k3s MCP 레인 표면 슬라이스

## 범위

원장 L 표면 4행 / 주석 280줄 (제거 0 · 유지 280).

정의 「판정 슬라이스」 의 400줄 예산 안이지만, 이 넉어리의 **행마다 파일을 고치는 열린 PR 이 없다** —
같은 k3s MCP 표면의 형제 행(`k3s_mcp_proxy_test.go` · `k3s_mcp_tool_deny.go`)은 열린 PR 이 그
파일을 고치므로 이 슬라이스에서 뺀다.

| 원장 행 | 파일 | 주석 줄 | 지문 |
| --- | --- | ---: | --- |
| L | `data-plane/cmd/agent/k3s_mcp_lane.go` | 74 | `895e5f4797d7` |
| L | `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 62 | `32da5527ad4c` |
| L | `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 100 | `b3c63817a591` |
| L | `data-plane/cmd/agent/k3s_mcp_proxy.go` | 44 | `830e34714d94` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `k3s_mcp_lane.go` — 파일 머리 블록(레인 주소가 `/mcp/lane/<role>/<incarnation>` 인 이유) | 레인이 프록시에 같은 loopback 포트로 닿으면 사이드카는 사람의 채팅과 작업을 지켜보는 모니터를 구별할 수 없어, 표면이 「어느 레인인가」 를 호출자의 말에 의존하게 된다 — 레인 주소는 호출자가 말하는 것이 아니라 주소가 정하는 것으로 만들어야 한다. |
| 2 | `k3s_mcp_lane.go` — `k3sMCPLaneSegment` · `k3sMCPLanePathPrefix` · `k3sLaneMCPURL` · `laneK3SMCPURL` | 레인 주소의 조각·접두사·등록 주소가 어디서 오고 어디로 잘리는지를 정한다 — 세그먼트를 떼어 내지 않으면 업스트림 서버가 레인을 알아야 하고, 접두사를 하드코딩하면 배포의 MCP 경로가 다른 환경을 「레인 없는 팟」 으로 오독한다. |
| 3 | `k3s_mcp_lane.go` — `withK3SMCPLane` 와 그 안의 monitor 예외 | plain 경로는 그대로 통과하고 lane 경로만 좁히며, 잘못된 주소는 이름으로 거부한다 — 이 세 갈래가 각각 무엇을 막기 위한 것인지 코드만으로는 드러나지 않는다. |
| 4 | `k3s_mcp_lane.go` — 부모 레인은 좁히지 않는다는 메모 | 좁힘은 부모 레인(사람이 읽는 대화)에 적용되지 않는다 — 사람에게 답할 승인 요청이 있는 쪽과 없는 쪽을 같은 규칙으로 좁히면 사람이 지켜보는 대화가 아니라 사람이 없는 쪽의 안전장치가 사라진다. |
| 5 | `k3s_mcp_proxy.go` — 파일 머리 블록(토큰을 워크로드 팟과 아카이브 밖에 두는 이유) | mcode 는 플러그인 MCP 헤더의 환경 변수를 확장하지 않아 CLI 가 쓸 수 있는 토큰은 HOME 에 써야 하고 HOME 은 아카이브된다 — 프록시가 그 토큰을 워크로드 팟 밖과 모든 아카이브 밖에 두어야 하는 이유를 이 제약이 설명한다. |
| 6 | `k3s_mcp_proxy.go` — `k3sMCPProxyPort` 의 동기화 메모 · `k3sMCPSessionIDHeader` · `k3sMCPProxyRequestHeaderAllowed` | 포트 상수의 반대쪽 위치, 세션 ID 헤더의 쓰임(승인 화면 표시에만), 호출자가 실어 온 Authorization 이 버려진다는 사실을 적는다 — 어느 것이 대화에 오르고 무엇이 통과하는지는 헤더 이름만으로는 알 수 없다. |
| 7 | `k3s_mcp_proxy.go` — `newK3SMCPProxy` · `k3sMCPFixedHeaders` · `k3sMCPProxy` · `k3sMCPPath` · `k3sMCPOrigin` | 빈 토큰이 시작 실패가 아니라는 점(배포마다 선택), 프록시가 직접 붙이는 헤더, marketplace 부트스트랩이 같은 핸들러에 사는 이유, 경로를 떼어 보내야 URL 이 중복되지 않는 이유를 설명한다 — 이 다섯이 어긋나면 토큰이 새거나 호출이 두 번 되거나 경로가 깨진다. |
| 8 | `k3s_mcp_proxy.go` — deny filter 와 lane routing 의 배치 메모, HTTP(S)_PROXY 금지 메모, manager pair 판정 메모 | 좁힘 규칙이 정책 스위치 안이면 allow-all 을 받는 배포에서 건너뛰어지고, 환경 프록시가 토큰을 돌릴 수 있으며, manager 짝 여부가 오타를 시작 실패로 드러내야 하는 이유를 적는다 — 셋 다 규칙이 놓이면 조용히 잘못 동작한다. |
| 9 | `k3s_mcp_monitor_surface.go` — 파일 머리 블록(monitor lane 에서 항상 승인이 필요한 도구를 떼는 전체 논리) | 무인 레인은 스스로 멈추지 않고 owner 를 깨우는데 아무도 요청하지 않은 승인을 받게 된다 — monitor 예외가 왜 도구 목록과 호출 양쪽에서 다르게 적용되는지를 이 블록이 설명한다. |
| 10 | `k3s_mcp_monitor_surface.go` — `k3sMCPMonitorDeniedTools` · `k3sMCPMonitorKindGatedTools` · `k3sMCPMonitorSensitiveKinds` | 항상 승인이 필요한 도구와 인자에 따라 승인이 필요한 도구를 나누는 기준과, 서버의 민감 목록을 복사하지 않고 이 레인 고유 규칙으로 쓰는 이유를 적는다 — 서버가 나중에 더 게이트하면 이 줄이 거짓말하지 않게 하는 장치가 이것이다. |
| 11 | `k3s_mcp_monitor_surface.go` — `maxK3SMCPListResponse` · `narrowK3SMCPToMonitor` · `k3sMCPListFilter` · `Flush` · `finish` | 목록 답은 모든 도구의 입력 스키마를 싣는 응답이라 상한 근처면 목록이 아니며, 파싱되지 않는 본문은 전달하지 않고, flush 가 원본 writer 에 닿으면 걸러낼 것이 사라지고, 필터는 한 번만 끝나야 한다 — 이 네 가지가 깨지면 좁힘이 우회된다. |
| 12 | `k3s_mcp_monitor_surface.go` — `k3sMCPMonitorRefusal` · `k3sMCPCalledKind` · `filterK3SMCPToolList` · `filterK3SMCPToolListPayload` · `splitK3SMCPDataLine` | 거부가 이름으로 말되는 이유, 읽을 수 없는 인자와 없는 종류를 구분하는 이유, 목록을 감추면 전체 표면이 숨겨지는 이유, 살아남은 도구를 바이트 그대로 옮기는 이유, SSE framing 을 보존하는 이유를 적는다 — 도구 목록과 호출의 신뢰 경계가 여기에 있다. |
| 13 | `k3s_mcp_lane_test.go` — `k3sToolListAnswer` · `resourceGetEntry` · `newLaneTestProxy` | 시험이 각 도구 분류를 하나씩 싣는 이유, 살아남은 항목이 바이트 그대로 돌아와야 하는 이유(proxy 가 입력 스키마를 다시 그리면 서버가 받는 것과 어긋난다), allow-all 이 정직한 기본값인 이유를 적는다 — 이 시험이 무엇을 고정하는지 이름만으로는 알 수 없다. |
| 14 | `k3s_mcp_lane_test.go` — monitor 표면·parent lane 회귀·list 는 힌트 guard 는 보장·일반 모니터링 생존·gated 인자만 거부 | monitor 에게 무엇이 보이고 무엇이 안 보이는지, parent lane 과 plain 주소가 좁아지지 않았는지, 목록은 힌트이고 거부가 보장인지, 어떤 도구가 살아남는지 를 고정한다 — 좁힘의 경계가 여기에 새겨져 있다. |
| 15 | `k3s_mcp_lane_test.go` — 정규화 비교·읽을 수 없는 인자 전달·좁힘 배치·lane 세그먼트·잘못된 주소 거부·workID 형식 | 정규화될 값을 비교가 그대로 통과시키지 않는 이유, 읽을 수 없는 인자를 추측하지 않고 넘기는 이유, 좁힘이 정책 스위치 안이면 allow-all 배포에서 건너뛰어지는 이유, 세그먼트를 떼는 이유, 잘못된 주소가 plain 경로로 떨어지지 않는 이유, workID 형식이 제한되는 이유를 적는다. |
| 16 | `k3s_mcp_lane_test.go` — SSE POST 응답·목록을 이해하지 못하면 그대로 통과·batch 전체 거부·레인 주소 등록과 거부 값·접두사가 배포 경로를 따라감·두 러너의 주소 | 스트리밍 답의 framing 만 바꾸는 이유, 목록을 못 읽으면 전체 표면이 숨겨지는 이유, batch 는 한 메시지만 거절할 수 없는 이유, 등록 주소와 거부 값의 모양이 데이터베이스·스케줄러와 같은 이유, 접두사를 고정하지 않는 이유, 러너가 어느 쪽이든 같은 주소로 닿는 이유를 적는다. |

## 제거 목록

없음 — 제거 0줄. 이 넉어리의 주석은 각자 필요 사유를 한 문장으로 댈 수 있어서 남겼다.

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 코드 파일의 주석은 한 줄도 지우지 않았다(제거 0) — 코드 동작과 시험 입력이 변하지 않는다.
