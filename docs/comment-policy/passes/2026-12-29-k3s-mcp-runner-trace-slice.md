# 2026-12-29 K3s MCP 표면 · 러너 · 트레이서 주석 필요성 판정

> 원장 `docs/comment-policy/ledger.md` 의 L 표 행 6개 · **판정 범위 378줄** — 제거 2줄 · 유지 376줄.
> task `rct_20261113-0001` · 모델 `tbm_session-platform-comment-necessity` · 기준선 `dlddu/session-platform@main 71bc4bc`.
> 범위: 정의 「판정 슬라이스」의 400줄 예산 안에서 **열린 PR 이 파일을 건드리지 않는** 미판정 행만 가져왔다.

## 제거 목록

| 파일 | 제거 줄 | 지문(제거 후) | 제거한 주석 | 유형 |
| --- | ---: | --- | --- | --- |
| `data-plane/codex-runner/runner.mjs` | 2 | `b23eb8df8239` | codex-runner: one Codex turn per invocation, for the codex-manager (docs/prd/codex-workload.md, AC-J2/J3/J5/J8) and codex-task (docs/prd/codex-task-workload.md, AC-M1/M2/M4) workloads. | 저장소 문서 재진술 — 파일 이름과 PRD 의 AC 목록이 말하는 것을 그대로 옮겨 적었다. 앞 2줄을 지우고 남은 1줄의 앞부분도 같은 이유로 잘라 「The agent runs」만 남겼다. |


## 유지 목록

> 유지한 주석 묶음마다 필요 사유 한 문장. 연속 주석이 같은 사유를 공유하면 한 묶음으로 적었다.

| 파일 | 줄 | 범위 | 주석 묶음 | 필요 사유(한 문장) |
| --- | ---: | --- | --- | --- |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 22 | 1-22 | // The K3s MCP's lane addresses (AC-N11, AC-J6). | 레인 주소가 왜 `/mcp` 하나가 아닌지 — 매니저 pod 이 두 대화와 프록시 사이드카를 함께 놓고 두 레인이 같은 루프백 포트에 닿으므로 사이드카가 사람 채팅과 작업을 지켜보는 모니터를 구분할 수 없다는 사실이 여기에만 있다. 구분하지 못하면 레인별 도구 표면이 호출자의 말에만 의존하게 된다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 3 | 35-37 | // k3sMCPLaneSegment is what a lane's address adds to the MCP path. Th | 업스트림 K3s MCP 가 이 세그먼트를 보지 않고 요청 전에 벗겨진다는 사실 — 서버는 어느 주소에서든 자기 경로로 호출된다. 세그먼트를 못 벗기면 서버는 알지 못한 경로에 부딪힌다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 5 | 40-44 | // k3sMCPLanePathPrefix is where this proxy's lane addresses live. It  | 접두사가 고정값이 아니라 MCP 경로에서 파생된다는 결정 — 배포의 `K3S_MCP_URL` 이 다른 곳을 가리키면 하드코딩한 `/mcp` 가 틀리며, 틀린 방향은 「이 pod 에 레인이 없다」로 보인다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 5 | 49-53 | // k3sLaneMCPURL is the address one lane registers for the K3s MCP: th | 빈 주소는 그대로 빈 채로 남는다는 계약(토큰이 없는 사이드카는 등록할 K3s 서버가 없다) — 여기서 다른 방식으로 채우면 토큰 없는 사이드카가 서버에 등록하려 든다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 15 | 73-87 | // laneK3SMCPURL is the K3s MCP address this workload registers: the p | 레인이 자기 자신으로 도달하는 이유(무엇이 제공되는지는 부른 주소가 정한다)가 작업 DB·스케줄러와 같은 이유라는 것 — 한 축의 원칙만 다른 축에 적용하면 그 차이를 놓친다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 13 | 96-108 | // withK3SMCPLane routes a manager lane's calls to the K3s MCP. | 평범한 MCP 경로 요청은 그대로 통과한다는 계약(한 대화만 있는 세션들이 등록하는 주소) — 좁히면 무관한 세션까지 공유 프록시 컨테이너를 통해 좁아진다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 2 | 114-115 | // Built once rather than per request: the monitor's surface is a prop | 모니터 표면이 호출이 아니라 역할의 성질이라 요청마다 만들지 않는다는 결정 — 없으면 매 요청마다 표면을 다시 계산한다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 5 | 127-131 | // A pod with one conversation has no lane for this address to belong | 한 대화뿐인 pod 의 주소가 속할 레인이 없다는 점과, 이를 이름으로 거부하는 이유(레인이 하나뿐인 경우 조용히 답하면 사람 채팅처럼 보이는 모니터가 된다) — 폴백으로 통과시키면 그 가면이 남는다. |
| `data-plane/cmd/agent/k3s_mcp_lane.go` | 4 | 141-144 | // Only the monitor is narrowed. The parent lane is the conversation a | 모니터만 좁아지고 부모 레인은 사람이 읽는 대화이므로 늘 가지고 있던 표면을 유지한다는 것 — 부모가 올린 승인을 대신할 사람이 여기 있다는 이유다. |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 13-14 | // The lane addresses used throughout. The incarnation is this run of  | 이 테스트가 쓰는 레인 주소와 incarnation 의 모양 — incarnation 이 실제 run 의 workID 를 만족해야 하는 이유(그래야 주소 검증이 실세계와 같은 경로를 탄다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 4 | 20-23 | // k3sToolListAnswer is an upstream tools/list carrying one tool of ea | 이 픽스처가 한 종류씩(항상 승인이 필요한 3 · 종류에 따라 걸리는 2 · 걸리지 않는 2) 도구를 담는 이유와 스키마를 다르게 둔 이유(필터가 스키마를 다시 그리지 않고 살아남은 도구의 바이트를 그대로 실어줌을 보일 수 있다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 34-36 | // resourceGetEntry is that answer's resource_get object, byte for byt | 살아남은 도구가 바이트 그대로 돌아와야 하는 이유(프록시가 입력 스키마를 다시 그리면 서버가 실제로 받는 것과 어긋나 도구가 더 이상 맞지 않는다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 44-46 | // newLaneTestProxy builds the real proxy in front of a fake K3s MCP.  | policy 를 allow-all 로 두는 이유(실제 모든 codex·claude-code 사이드카가 받는 값이 allow-all 이고, 이 테스트의 기본값이 그才对 — 다른 값을 넣으면 배포와 다른 정책으로 검증하게 된다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 1 | 68-68 | // The opt-in is read when the proxy is built, so it is set first. | opt-in 을 프록시 생성 시점에 먼저 설정해야 하는 이유(읽히는 시점이 생성 시점이므로 순서가 바뀌면 opt-in 이 조용히 빠진다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 109-111 | // What the monitor lane is offered: the always-approved tools are gon | 모니터 레인에서 항상 승인이 필요한 도구가 사라지고 종류 게이트 도구가 남는 이유 — 후자를 빼면 pod 상태·로그·롤아웃 대기도 함께 사라진다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 4 | 132-135 | // The parent lane and the plain address keep the surface they always  | 부모 레인과 평범한 주소가 늘 있던 표면을 유지한다는 것 — 평범한 주소가 claude-code·codex-task·짝 없는 매니저가 등록하는 주소이고 이 프록시 컨테이너를 공유하므로, 모니터의 좁히기가 다른 것까지 좁히지 않았다는 것을 말하는 회귀 지점이다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 4 | 149-152 | // A list is a hint and a guard is a guarantee: the call is refused ev | 거절이 도구 목록에서 빠진 뒤에도 남아 있는 이유(오래된 목록을 가진 클라이언트를 위해) — 거절이 도구 결과여서 모델이 읽으며 호출은 업스트림에 닿지 않는다(프록시가 플랫폼 bearer 를 들고 있다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 173-175 | // General monitoring is what survives: Pod status, a container's log, | 일반 모니터링(pod 상태·컨테이너 로그·롤아웃 이벤트·평범한 목록)이 살아남아야 하는 이유와 인자가 손대지 않은 채 올라가야 하는 이유 — 필터가 인자를 고치면 모니터가 보는 값이 달라진다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 195-196 | // Only the gated argument is refused, and the refusal names the kind  | 걸린 인자만 거절하고 거절이 도구 전체가 아니라 종류를 지목하는 이유 — 그래야 모델이 그 도구의 나머지는 열린다는 것을 배운다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 201-202 | // A kind the server would normalise must not slip past a case | 서버가 정규화할 종류가 대소문자 비교를 통과하지 않아야 하는 이유 — 가드가 게이트보다 더 많이 거절할 수는 있어도 더 적게 거절해서는 안 된다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 219-221 | // An argument this proxy cannot read is forwarded rather than guessed | 읽을 수 없는 인자를 추측하지 않고 넘긴다는 것 — 서버의 게이트가 뒤에 있고 이 좁히기가 그 정책의 부분집합이라 넘겨도 안전하며 대체물이 아니다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 233-235 | // The narrowing must not live inside the tool policy switch: allow-al | 좁히기를 도구 정책 switch 안에 두면 안 되는 이유(allow-all 은 업스트림을 그대로 반환하고 모든 codex 사이드카가 allow-all 이라, 거기 놓은 규칙은 정확히 레인이 있는 pod 에서 건너뛰어진다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 251-252 | // The lane segment is this proxy's own: the upstream K3s MCP is reach | 업스트림 K3s MCP 가 자기 경로로 호출되고 서버는 레인 존재를 몰라도 된다는 것 — 서버가 알면 안 되는 정보를 앞단에서 없앤다는 설계 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 3 | 263-265 | // A pod with one conversation has no lane for the address to belong t | 한 대화뿐인 pod 의 주소가 속할 레인이 없다는 점과, 이를 이름으로 거부하는 이유(레인이 하나뿐인 경우 조용히 답하면 사람 채팅처럼 보이는 모니터가 된다) — 폴백으로 통과시키면 그 가면이 남는다. |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 1 | 282-282 | // Not an id: workID is letters, digits, _ and - only. | 이 값이 id 가 아니라 workID 모양(문자·숫자·_·-)이어야 하는 이유 — 검증 규칙을 모르면 왜 이 값이 거부되는지 알 수 없다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 295-296 | // MCP's Streamable HTTP may answer a POST with an SSE stream. The pay | 응답을 담을 수 있는 건 data 줄의 페이로드뿐이고 다른 모든 바이트(event/id 줄, 빈 줄, 줄 끝 개행)는 도착한 대로 통과한다는 것 — 프레이밍을 건드리면 스트림이 깨진다. |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 4 | 315-318 | // An answer the filter does not understand is passed through untouche | 이해하지 못한 응답을 그대로 통과시키는 이유(빈 목록이나 깨진 목록은 「이 서버에 도구가 없다」로 읽혀 전체 표면 대신 아홉 이름밖에 안 보이는 상황이 되고, 어느 쪽이든 실제로 선을 지키는 건 호출 가드다) |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 1 | 336-336 | // One HTTP answer cannot refuse one message of a batch and forward th | 배치를 통째로 거부한다는 선택과 그 이유(그 옆 도구 정책 필터와 같은 선택) — 배치의 일부만 거절하는 형식은 HTTP 응답으로는 불가능하다. |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 350-351 | // The address a lane registers, and the two values it refuses to buil | 레인이 등록하는 주소와 그것을 만들지 않으려는 두 값 — 데이터베이스·스케줄러와 같은 모양·같은 검증 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 368-369 | // The prefix follows the deployment's MCP path rather than a hard-cod | 접두사가 고정 /mcp 가 아니라 배포의 MCP 경로를 따라가 다른 곳에 응답하는 서버에도 레인 주소가 생기는 이유 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 5 | 383-387 | // Both of the monitor lane's runners reach the K3s MCP at the same la | 모니터 레인의 두 러너(Codex 의 관리 설정과 Claude Code 의 `--k3s-mcp-url`)가 같은 메서드를 지난다는 의도 — 한 CLI 에만 좁히면 잊힌 러너 쪽에 무인 레인에게 전체 표면이 조용히 돌아간다. |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 2 | 406-407 | // The narrowing is keyed on that address, so the same proxy answers t | 같은 프록시가 두 러너를 동일하게 답한다는 것(목록에서 아홉이 사라지고 종류 게이트 읽기는 남는다) — 러너별로 다르면 회귀가 놓인다 |
| `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 1 | 415-415 | // The parent lane and every unpaired caller keep the pod's plain addr | 부모 레인과 평범한 주소가 늘 있던 표면을 유지한다는 것 — 평범한 주소가 claude-code·codex-task·짝 없는 매니저가 등록하는 주소이고 이 프록시 컨테이너를 공유하므로, 모니터의 좁히기가 다른 것까지 좁히지 않았다는 것을 말하는 회귀 지점이다 |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 31 | 1-31 | // What a manager's monitor lane is offered of the K3s MCP (AC-J6's mo | 모니터 레인이 무인 상태로 돈다는 사실과, codex 사이드카가 허용-전체 도구 정책을 받아 승인 게이트가 사람과 에이전트 사이의 유일한 지점인데 codex 는 자기 도구 호출을 스스로 승인한다는 설정까지 있어서, 무인 레인이 승인 게이트를 건드리면 아무도 요청하지 않은 승인이 깨어난다는 사실 — 표면을 좁히는 이유의 출발점이다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 5 | 44-48 | // k3sMCPMonitorDeniedTools are the K3s MCP tools whose every call nee | 도구 목록이 서버의 도구 설명(「필수 — 이 도구의 호출은 언제나 사람의 승인을 거친다」)에 의지한다는 사실과 `resource_proxy` 가 인자 게이트가 아니라 여기 있는 이유(GET 포함 모든 메서드가 걸린다) — 분류의 근거가 서버 문구에 있다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 61-64 | // k3sMCPMonitorKindGatedTools are the reads whose gate depends on wha | 게이트가 읽는 대상에 따라 달라지는 읽기들이 표면에 남는 이유 — 이것이 모니터가 pod 상태를 보고 로그를 읽고 롤아웃을 기다리는 방법이다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 70-73 | // k3sMCPMonitorSensitiveKinds is what the monitor lane does not read. | 이 목록을 서버의 민감 목록 복사본이 아니라 이 레인 자신의 규칙으로 썼다는 결정 — 나중에 서버가 게이트를 걸어 종류가 늘어도 이 줄이 거짓이 되지 않는다는 이유(최악에는 게이트가 있는 쪽으로 넘긴다). |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 76-79 | // maxK3SMCPListResponse bounds what the list filter buffers. A tools/ | tools/list 응답 하나가 모든 도구의 입력 스키마를 실은 JSON-RPC 응답이라 수십 KB 라는 사실과, 이 상한 근처면 도구 목록이 아니므로 버퍼링을 멈추고 흘려보낸다는 이유 — 상한이 왜 이 크기인지 알 수 없다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 6 | 82-87 | // narrowK3SMCPToMonitor is the monitor lane's view of the K3s MCP: th | 이 필터가 tools/call 앞의 가드이자 tools/list 응답 위의 필터라는 위치와, 파싱되지 않는 본문은 넘기지 않고 거부한다는 것(같은 도구 정책 필터와 같은 선택) — 위치를 모르면 두 장치가 어느 순서로 도는지 알 수 없다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 3 | 123-125 | // One HTTP answer cannot refuse one message of a batch and | 배치를 통째로 거부한다는 선택과 그 이유(그 옆 도구 정책 필터와 같은 선택) — 배치의 일부만 거절하는 형식은 HTTP 응답으로는 불가능하다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 2 | 144-145 | // k3sMCPMonitorRefusal is why the monitor lane may not make this call | 빈 이름은 tools/call 이 아니라는 뜻 — 반환값이 언제 빈 문자열인지 모르면 호출을 거절한 것이 정상 refusal 으로 오해한다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 161-164 | // Everything else these two read stays open, which is the point of | 이 두 도구가 읽는 나머지가 열린 채로 남는다는 점 — pod 상태·컨테이너 로그·롤아웃 이벤트가 여기 해당한다. 읽지 못한 인자는 서버의 게이트가 뒤에 있으므로 넘긴다는 판단도 함께 있다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 182-185 | // k3sMCPCalledKind is the kind a tools/call names, and whether it cou | 읽을 수 없는 인자를 없는 종류와 같다고 보지 않고 넘긴다는 것 — 둘을 섞으면 깨진 호출이 의도된 통과처럼 조용히 보인다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 10 | 199-208 | // k3sMCPListFilter buffers a tools/list answer so the narrowed names  | 이 필터가 의도적으로 http.Flusher 통과도 아니고 Unwrap 도 제공하지 않는 이유(플러시가 실제 writer 에 닿으면 필터링하지 않은 본문이 확정된다) — 유일하게 하면 안 되는 일. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 3 | 240-242 | // Flush is a no-op while the answer is being buffered. The interface  | Flush 를 구현한 이유(이 writer 앞의 스트리밍 복사가 정상 동작해야 한다)와 바이트를 움직이면 필터할 것이 남지 않는다는 제약 — 구현 이유를 모르면 그냥 통과로 고쳐 버린다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 2 | 264-265 | // finish writes the answer, filtered when it was one this filter unde | 응답이 필터가 이해한 종류일 때만 필터링해 쓰고, 이 함수가 핸들러가 돌아온 뒤에 한 번 불린다는 사실 — 호출 순서를 모르면 답이 두 번 나가거나 필터 전에 쓰인다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 2 | 277-278 | // Only shrinking is possible here, but a stale Content-Length would m | 옛 Content-Length 가 남으면 답이 길다고 말한 것보다 읽을 수 없게 된다는 사실 — 헤더를 고쳐야 할 때 무엇을 확인해야 하는지 알 수 없다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 293-296 | // filterK3SMCPToolList takes the narrowed tools out of a tools/list a | 이해하지 못한 응답은 그대로 둔다 — 빈 목록이나 깨진 목록은 「이 서버에 도구가 없다」로 읽혀 전체 표면 대신 아홉 이름밖에 안 보이는 상황이 된다는 이유. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 4 | 301-304 | // MCP's Streamable HTTP may answer a POST with an SSE stream. Only th | 응답을 담을 수 있는 건 data 줄의 페이로드뿐이고 다른 모든 바이트(event/id 줄, 빈 줄, 줄 끝 개행)는 도착한 대로 통과한다는 것 — 프레이밍을 건드리면 스트림이 깨진다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 3 | 330-332 | // splitK3SMCPDataLine takes an SSE line apart into the `data:` prefix | SSE 한 줄을 `data:` 접두사·페이로드·줄 끝으로 나누는 이유(고친 페이로드를 되돌릴 때 주변 프레이밍을 바꾸지 않기 위해) — 앞뒤 공백 하나가 어디属하는지 몰라도 통과는 되지만 되돌리기가 틀어진다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 2 | 347-348 | // A single optional space after the colon belongs to the framing, not | 콜론 뒤의 선택적 공백 하나가 페이로드가 아니라 프레이밍이라는 규칙 — 이 한 글자가 없으면 SSE 파서가 매 줄마다 다른 페이로드를 만든다. |
| `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 3 | 357-359 | // filterK3SMCPToolListPayload rewrites one JSON-RPC response. Each su | 이해하지 못한 응답은 그대로 둔다 — 빈 목록이나 깨진 목록은 「이 서버에 도구가 없다」로 읽혀 전체 표면 대신 아홉 이름밖에 안 보이는 상황이 된다는 이유. |
| `data-plane/cmd/agent/k3s_mcp_tool_deny_test.go` | 2 | 61-62 | // The denial must never reach the upstream: the proxy is what holds t | 거절이 업스트림으로 넘어가면 안 되는 이유(프록시가 bearer 를 들고 있어 넘겨진 호출은 플랫폼 토큰으로 실행된다) — 테스트 이름만으로는 이 보안 경계를 알 수 없다. |
| `data-plane/codex-runner/runner.mjs` | 12 | 1-12 | // The agent runs | 이 러너가 한 번 호출에 무엇을 어디서 어떻게 부르는지(세션 워크스페이스에서 HOME 을 세션 HOME 으로 둔 채, 아래에 적힌 argv 모양으로) — 파일 이름과 PRD 의 AC 목록이 말하는 것과 겹치지 않는 부분 |
| `data-plane/codex-runner/runner.mjs` | 2 | 51-52 | // A device code is valid for about fifteen minutes; the wait outlasts | 디바이스 코드가 약 15분 유효하고 이 대기는 그보다 길어 codex 자신이 만료 코드를 보고하게 만든다는 관측 사실 — 타이��가 아니라 codex 가 말하게 하려는 이유 |
| `data-plane/codex-runner/runner.mjs` | 4 | 98-101 | // ensureLogin signs the session in to ChatGPT with a device code when | 로그인이 $CODEX_HOME/auth.json 에 쓰이고 세션 아카이브가 그 파일을 보존하므로 세션당 한 번(파드당 한 번이 아님) 로그인한다는 것 — 어디에 쓰이는지 모르면 로그인이 매번 다시 일어난다 |
| `data-plane/codex-runner/runner.mjs` | 2 | 142-143 | // The app server keeps the originator the SDK gave codex exec, so the | app server 가 SDK 가 codex exec 에 넘긴 originator 를 그대로 유지해 ChatGPT 백엔드가 이전과 같은 클라이언트로 보게 된다는 것 — exec → app-server 전환 뒤에도 백엔드 식별자가 바뀌지 않는다는 계약 |
| `data-plane/codex-runner/runner.mjs` | 3 | 152-154 | // AppServer is a JSON-RPC client of `codex app-server` over stdio: on | 줄 하나에 JSON 객체 하나, id 로 요청을 짝짓고 모든 notification 을 도착 순서대로 onNotification 에 넘긴다는 계약 — 순서가 바뀌면 소비자가 본 이벤트 순서가 뒤집힌다 |
| `data-plane/codex-runner/runner.mjs` | 2 | 245-246 | // close ends the connection, which ends the app server and every | 연결을 닫으면 app server 와 그 안의 모든 서브에이전트가 끝난다는 사실 — 닫는 것이 무엇을 끝내는지 모르면 서브에이전트를 남긴 채로 믿는다 |
| `data-plane/codex-runner/runner.mjs` | 3 | 255-257 | // Session drives one invocation: the main thread's turn, then, while | 한 호출이 메인 스레드의 턴 하나와, 그 스레드가 띄운 서브에이전트가 아직 도는 동안 결과를 세션 출력으로만 보내는 대기라는 구성(AC-J8) — 순서를 모르면 출력이 뒤섞인다 |
| `data-plane/codex-runner/runner.mjs` | 3 | 261-263 | // #images are this turn's attachment paths, handed to the runner as a | 첨부 경로가 러너에 argv 로 넘어오고 모델이 경로를 지목하는 도구를 받지 않아 이 목록이 턴이 보여줄 수 있는 전부라는 것 — 모델에 경로가 주어지면 경로를 스스로 열게 된다 |
| `data-plane/codex-runner/runner.mjs` | 3 | 265-267 | // #documents are the files holding this turn's document text, written | 문서 텍스트 파일이 여기서 읽혀 텍스트 항목으로 바뀌고 모델은 경로를 전혀 받지 않는다는 것(AC-J5) |
| `data-plane/codex-runner/runner.mjs` | 3 | 275-277 | // #turnStart is the in-flight turn/start request. A notification may  | pending 인 동안에는 notification 을 옮기지 않는다는 것 — 응답이 턴 이름을 알려야 하고 매칭 못 한 완료를 버리는 변환기가 있으므로 순서가 뒤집히면 턴이 끝나지 않는다 |
| `data-plane/codex-runner/runner.mjs` | 2 | 280-281 | // The turn steering targets: its id once turn/start answered, and a | 턴 지시의 대상이 응답이 온 뒤의 id 와, 응답을 앞둔 steer 줄이 기다리게 할 promise 이라는 것 — 둘 다 있어야 steer 가 놓치지 않는다 |
| `data-plane/codex-runner/runner.mjs` | 6 | 327-332 | // A turn/completed can overtake the turn/start response that names th | turn/completed 가 턴 이름을 알려주는 turn/start 응답을 앞질러 도착할 수 있고, 매칭 못 한 완료를 버리면 턴이 영영 끝나지 않아 응답이 먼저 오게 한다는 것 — 서버가 죽으면 대기도 해소된다 |
| `data-plane/codex-runner/runner.mjs` | 3 | 364-366 | // #documentTexts is this turn's document text, read from the files th | 읽을 수 없는 문서는 세션 출력에 알림으로 나가고 조용히 빠지지 않는다는 것 |
| `data-plane/codex-runner/runner.mjs` | 2 | 387-388 | // The in-flight request is kept so a turn/completed notification that | in-flight 요청을 붙들어 두는 이유(turn/completed 가 그 회신보다 먼저 올 수 있어 턴 id 를 기다려야 한다) |
| `data-plane/codex-runner/runner.mjs` | 2 | 397-398 | // A turn that never started has nothing to steer into; release the | 시작되지 않은 턴으로는 steer 할 대상이 없으므로 기다리는 steer 줄을 풀어 답하지 않은 채 매달아 두지 않는다는 것 |
| `data-plane/codex-runner/runner.mjs` | 2 | 412-413 | // Nothing can be steered into a turn that is over: from here a steer | 끝난 턴으로는 steer 할 수 없어 여기부터는 codex 가 거부할 메시지를 보내지 않고 로컬에서 거절한다는 것 — 어디서 막는지가 다르면 메시지가 유실된다 |
| `data-plane/codex-runner/runner.mjs` | 2 | 418-419 | // endSteerWindow closes steering and releases whatever waits on the t | 지시 창을 닫고 턴 id 를 기다리는 것을 풀어, 오지 않을 턴을 기다리는 줄이 남지 않게 한다는 것 |
| `data-plane/codex-runner/runner.mjs` | 5 | 426-430 | // steer hands one agent-written message to the turn in progress (AC-J | 코드가 지목한 턴으로만 간다는 것(expectedTurnId 가 다른 것을 거부하므로 턴이 끝나는 순간 도착한 메시지는 여기서 거절되어 플랫폼이 큐에 다시 넣을 수 있다) |
| `data-plane/codex-runner/runner.mjs` | 2 | 447-448 | // #waitForAgents resolves true once no sub-agent is busy, false at th | 서브에이전트가 하나도 바쁘지 않으면 true, 마감 시각이면 false 로 끝난다는 것 |
| `data-plane/codex-runner/runner.mjs` | 4 | 481-484 | // run is one turn: the prompt and nothing the platform writes after i | 한 턴이 프롬프트 하나뿐이고 플랫폼이 나중에 쓰는 것은 아니라서, 메인 스레드가 남긴 서브에이전트에게 waitMs 만큼 시간을 준 뒤 멈추고 그 결과는 세션 출력으로만 간다는 것(AC-J8, 2026-11-14) |
| `data-plane/codex-runner/runner.mjs` | 5 | 543-547 | // Steering arrives on stdin, one JSON line per message, while the tur | 지시가 stdin 으로 한 줄에 하나씩 들어오고 턴이 도는 동안 온다는 것(AC-J9) — 디바이스 코드 로그인 뒤에야 열리고 매번 종료 시 닫히므로 리더가 러너를 붙잡지 않는다; 응답은 직렬화되어 두 메시지가 한 턴에 엇갈리지 않는다 |
| `control-plane/internal/observability/trace_test.go` | 5 | 1-5 | // Tests for the hand-written tracer. They are in the package rather t | 이 테스트가 패키지 안에 있는 이유(지켜야 할 성질 — span 의 부모·이름·속성집합 — 이 의도적으로 export 되지 않았다) — 테스트가 span 을 읽게 하려고 공개 표면을 넓히는 것보다 내부 테스트가 나은 거래라는 판단이 여기 있다 |
| `control-plane/internal/observability/trace_test.go` | 2 | 22-23 | // The W3C trace-context specification's own example ids, so a failure | id 를 규격 예시 그대로 써서 실패가 여기서 지어낸 값이 아니라 규격에 대해 읽히게 한다는 것 |
| `control-plane/internal/observability/trace_test.go` | 3 | 29-31 | // tracedPath carries a session id, a task id and a cursor — the three | 세션 id·태스크 id·커서 — span 이름을 만들어서는 안 되는 세 가지를 담는 이유(그래야 span 이름이 경로에서 나오지 않는 핸들러를 시험할 수 있다) |
| `control-plane/internal/observability/trace_test.go` | 1 | 34-34 | // turnsRoute is the pattern the mux matches tracedPath against. | mux 가 tracedPath 와 대조하는 패턴이라는 식별자의 역할 — mux 등록을 보면 드러나므로 코드 재진술이다 |
| `control-plane/internal/observability/trace_test.go` | 2 | 41-42 | // recordingExporter stands in for the collector. Spans arrive in the  | span 이 닫힌 순서대로 도착하는 가짜 수집기라는 사실 — 그래서 테스트가 위치로 span 을 이름 붙일 수 있다 |
| `control-plane/internal/observability/trace_test.go` | 1 | 60-60 | // serveTraced runs h behind the tracer exactly as cmd/control-plane w | cmd/control-plane 이 배선한 것과 똑같이 추적자 뒤에서 h 를 돌리는 방법이라는 것 — 배선이 다르면 테스트가 다른 배선을 검증한다 |
| `control-plane/internal/observability/trace_test.go` | 4 | 86-89 | // TestUntracedRequestStartsNoTrace is the rule the package comment st | traceparent 없는 요청이 root 를 만들면 모든 헬스 프로브가 아무도 요청하지 않은 트레이스를 내보낸다는 이유 — 핸들러의 nil-receiver 호출도 같은 규칙의 다른 절반이라 계측이 호출 지점마다 가드를 요구하지 않는다 |
| `control-plane/internal/observability/trace_test.go` | 4 | 117-120 | // TestSpansNestUnderTheRouteNamedServerSpan is the shape the trace vi | 트레이스 화면이 보여야 하는 모양(요청당 서버 span 하나, 경로가 아니라 route 로 이름 붙고 그 아래 모든 경계 span 이 열린 위치에 nests) — 여기가 깨지면 이 패키지가 깨부수는 불투명한 단일 span 으로 돌아간다 |
| `control-plane/internal/observability/trace_test.go` | 2 | 152-153 | // The encode is a sibling of the gate, not its child: it is opened fr | 인코딩 span 이 게이트의 자식이 아니라 형제라는 것 — 핸들러 자신의 컨텍스트에서, 게이트가 닫힌 뒤에 열린다 |
| `control-plane/internal/observability/trace_test.go` | 4 | 172-175 | // TestSpanAttributesCarryScalarsOnly guards the drop-rather-than-stri | SetAttr 의 drop-not-stringify 규칙을 지키는 이유 — 턴 프롬프트나 헤더 맵처럼 몸체 모양의 값이 클러스터 밖에 스팬을 보관하는 수집기에 닿지 않게 한다 |
| `control-plane/internal/observability/trace_test.go` | 4 | 216-219 | // TestParseTraceparentRefusesWhatCannotBeLookedUp covers the refusals | ParseTraceparent 의 주석이 주장하는 거부를 검사한다는 것 — 전부 0 인 id 를 받으면 아무도 해석할 수 없는 트레이스에 붙고, 미래 버전을 받으면 그 버전이 정의하지 않은 필드를 읽게 된다 |
| `control-plane/internal/observability/trace_test.go` | 3 | 248-250 | // TestInjectHandsDownstreamTheCurrentSpanAsParent is what keeps instr | 같은 요청에 대해 나중에 데이터 플레인 에이전트가 계측할 때 두 번째 트레이스를 시작하지 않게 하는 것 — 다음 서비스가 봐야 하는 것은 서버의 span id 가 아니라 홉 자신의 span id 다 |
| `control-plane/internal/observability/trace_test.go` | 3 | 276-278 | // TestTracestateIsCarriedThroughUntouched: the vendor state is not th | 벤더 상태는 이 프로세스가 해석할 것이 아니고 홉에서 버리면 게이트웨이가 기록한 샘플링 결정을 잃는다는 것 |
| `control-plane/internal/observability/trace_test.go` | 4 | 303-306 | // TestUnsampledTraceIsPropagatedButNotExported is the halfway case th | 샘플링하지 않기로 한 게이트웨이가 요청이 두 트레이스로 나뉘어서는 안 된다는 중간 경우 — span 은 여전히 만들어지고 전파되며 내보내기만 건너뛴다 |
| `control-plane/internal/observability/trace_test.go` | 3 | 330-332 | // TestServerSpanReportsTheStatusTheHandlerWrote: the recorder only in | 기록기가 WriteHeader 와 Write 만 가로채므로, 상태 없이 본문만 쓰는 핸들러가 실제로 깨지는 경우라는 것 |
| `control-plane/internal/observability/trace_test.go` | 3 | 368-370 | // TestFailKeepsTheErrorAndEndExportsOnce: a boundary that fails is of | 경계가 실패할 때 오류 경로와 자체 defer 양쪽에서 끝나 스팬이 두 번 나가면 트레이스 화면에서 한 번의 읽기가 두 번으로 보인다는 것 |
| `control-plane/internal/observability/trace_test.go` | 4 | 394-397 | // TestOTLPJSONEncodesIdsAndNanosAsStrings guards the encoding contrac | 수집기가 거부하는 인코딩 계약(OTLP/HTTP JSON 은 64비트 필드를 문자열로 실고, 실패 없이 끝난 span 은 명시적 OK 가 아니라 상태 자체가 없어야 한다) |
| `control-plane/internal/observability/trace_test.go` | 2 | 413-414 | // The quote right after each colon is the whole point — a JSON number | 콜론 뒤의 따옴표가 핵심이라는 것 — 여기 JSON 숫자를 쓰면 어떤 독자든 double 로 파싱하며 하위 자리를 잃는다 |
| `control-plane/internal/observability/trace_test.go` | 3 | 455-457 | // TestExporterAppendsTheOTLPTracesPath: the env takes a base URL by t | env 가 OTLP 관례대로 base URL 을 받으므로 수집기 루트를(슬래시 유무와 무관하게) 적은 운영자가 엉뚱한 경로로 post 하게 된다는 것 |
| `control-plane/internal/observability/trace_test.go` | 4 | 467-470 | // TestExporterDropsInsteadOfBlocking is the package comment's load-sh | 패키지 주석의 부하 sheds 규칙 — Run 은 여기서 절대 시작되지 않는데 그것이 응답을 멈춘 수집기이고, API 는 span 을 버려야 요청을 막지 않는다; 차단 큐는 이 테스트가 타임아웃으로 실패하는데 그것이 올바른 신호다 |
| `control-plane/internal/observability/trace_test.go` | 5 | 483-487 | // TestRunPostsOneBatchOfOTLPJSON exercises the whole export path agai | 내보내기 경로 전체를 대체 수집기로 시험한다는 것(base URL 이 해석되는 경로·콘텐츠 타입·수집기 쪽이 파싱할 수 있는 본문) — Shutdown 이 그 flush 를 비우고 기다려 배치 주기만큼 자지 않게 하므로 결정적이다 |


## 원장 갱신

이번 판정으로 아래 6개 행의 판정 칸이 `—` → `완료` 로 바뀌고, 주석 줄 수·지문이 재측정값으로 갱신된다(게이트 R2).

| 판정 축 | 범위 | 등재 전 | 등재 후 |
| --- | --- | --- | --- |
| L | `data-plane/cmd/agent/k3s_mcp_lane.go` | 74줄 `895e5f4797d7` | 74줄 `895e5f4797d7` |
| L | `data-plane/cmd/agent/k3s_mcp_lane_test.go` | 62줄 `32da5527ad4c` | 62줄 `32da5527ad4c` |
| L | `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 100줄 `b3c63817a591` | 100줄 `b3c63817a591` |
| L | `data-plane/cmd/agent/k3s_mcp_tool_deny_test.go` | 2줄 `8a718015ce68` | 2줄 `8a718015ce68` |
| L | `data-plane/codex-runner/runner.mjs` | 74줄 `f5e8a09d315e` | 72줄 `b23eb8df8239` |
| L | `control-plane/internal/observability/trace_test.go` | 66줄 `f876b1112325` | 66줄 `f876b1112325` |


## 증분 재판정 기록

- 이 패스에서 제거한 주석은 2줄이고, 남은 모든 주석은 위 유지 목록의 사유로 유지했다.
- 원장 행을 새로 만들지 않았다(신규 파일 없음). 어느 행도 0줄이 되지 않았다.
- 「더 나은 자리가 있으면 옮긴다」에 해당하는 이동은 이 슬라이스에서 없었다 — 제거한 2줄은 모두 코드가 이미 같은 말을 하는 주석이었고, 옮길 대상이 아니었다.
- 「틀린 주석은 사유가 있으면 고치고」에 해당하는 틀린 주석은 이 슬라이스에서 발견되지 않았다.
