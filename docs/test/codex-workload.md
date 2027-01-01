# 테스트 문서: 세션 워크로드 — Codex 매니저용 (codex-manager)

> 📌 **2026-11-07**: 타입 이름이 `codex`에서 `codex-chat`으로 바뀌었다(AC-J1). 아래 시나리오의 「`codex` 세션」은 `codex-chat` 세션이다. 작업용 `codex-task`는 `codex-task-workload.md`.

> 📌 **2026-11-17**: 타입 이름이 `codex-chat`에서 `codex-manager`로 바뀌었다(AC-J1). `codex-chat`은 생성 요청·테넌트 `workloadTypes`에서 계속 받아 `codex-manager`로 읽으므로, 시나리오의 기대 결과는 응답·화면이 늘 새 이름을 보인다는 것으로 읽는다. 슬롯 풀 이름 `codex-chat`과 `CODEX_CHAT_AUTH_SLOTS`는 바뀌지 않았다.

## 검증 대상 AC
- AC-J1: 워크로드 타입 `codex-manager` 선택 (별칭 `codex-chat`, 옛 이름 `codex`) (PRD: Codex 워크로드)
- AC-J2: write = Codex 턴 1회, read = 에이전트 메시지 텍스트 (PRD: Codex 워크로드)
- AC-J3: ChatGPT 로그인(device code), 로그인은 슬롯에 남는다 (PRD: Codex 워크로드)
- AC-J4: 파일시스템 아카이브, 전용 게이트 (PRD: Codex 워크로드)
- AC-J5: 도구 표면 — 대화, 플랫폼 플러그인 스킬, K3s MCP, 매니저 작업 DB, 스케줄러, 플랫폼 도구뿐 (PRD: Codex 워크로드)
- AC-J6: K3s MCP 토큰은 loopback 사이드카에만 (PRD: Codex 워크로드)
- AC-J7: 수동 플러그인 새로고침 — 대화를 유지한 채 스킬을 다시 받는다 (PRD: Codex 워크로드)
- AC-J8: 턴이 띄운 하위 에이전트는 답 뒤에도 마저 돌고, 결과는 같은 대화로 돌아온다 (PRD: Codex 워크로드)
- AC-J10: 플랫폼 도구 — 작업 세션의 승인·GitHub 토큰과 PocketAide 채팅 상태를 K3s MCP 없이 다룬다 (PRD: Codex 워크로드)

> ⚠️ **e2e 범위 주의**: kind SUT는 codex 세션 파드를 실물로 띄울 수 있지만(같은 로컬 빌드 data plane 이미지,
> 오버레이가 `DATA_PLANE_CODEX_IMAGE`를 그 이미지로 바꾼다) **ChatGPT 로그인은 할 수 없다** — device code 승인은
> 사람의 브라우저와 실 ChatGPT 계정이 필요하다. 그래서 로그인 뒤의 대화 왕복·복원 후 로그인 유지·하위 에이전트 왕복(시나리오 3·5·8)은
> `e2e.md`의 예외이고, 그 부분의 현재 검증은 data plane 단위 테스트(러너 투영·킬 스위치·하위 에이전트 대기·아카이브 대상 트리·슬롯 동기화)다.

## 검증 대상 제약

- C3: 플랫폼 자격 증명은 에이전트가 도는 컨테이너와 출력에 나타나지 않는다 ([제약 문서](../constraints.md))

## 테스트 시나리오

### 시나리오 1: `codex-manager` 타입을 골라 세션을 만들면 에이전트 작업 화면이 열린다
- **사전 조건**: `DATA_PLANE_CODEX_IMAGE`가 설정된 SUT를 운영자로 연 브라우저
- **실행 단계**: (a) 새 세션 화면을 연다 → (b) `Codex manager` 타입 카드를 골라 세션을 만든다 → (c) 만든 세션의 작업 화면을 본다
- **기대 결과**: (a) 타입 카드에 `Codex manager`이 있다. (b) 세션이 `active`로 만들어지고 목록 카드의 타입 태그가 `codex-manager`이다. (c) 셸 콘솔이 아니라 프롬프트 입력과 대화 기록이 있는 에이전트 작업 화면이고, 첫 프롬프트가 ChatGPT 로그인을 시작한다는 안내가 보인다
- **검증 AC**: AC-J1

### 시나리오 2: 파드 모양 — 사이드카 하나, 자격 증명은 사이드카에만
- **사전 조건**: SUT와 그 클러스터의 kube 접근
- **실행 단계**: `codex` 세션을 만들고 그 워크로드 파드를 조회한다
- **기대 결과**: 세션의 보조 파드가 없다. 파드에 컨테이너가 둘(주 컨테이너, `k3s-mcp-proxy`)이고 `automountServiceAccountToken`이 false다. 주 컨테이너의 `K3S_MCP_PROXY_URL`은 `http://127.0.0.1:8093`이고, Secret 참조는 같은 `codex-credentials`의 선택 `otel-token`(`CODEX_OTEL_TOKEN`, 2026-11-30 AC-J6 텔레메트리 예외)과 `claude-code-credentials`의 선택 `oauth-token`(`MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN`, 2026-12-17 AC-N11 13번) 둘뿐이다. `k3s-mcp-proxy`만 `codex-credentials`의 선택 `k3s-mcp-token`을 읽고, `K3S_MCP_TOOL_POLICY=allow-all`을 받는다(거부 목록 없음). *2026-11-09*: 파드의 PVC는 `codex-chat` 풀의 슬롯 하나이고, 주 컨테이너는 그 `auth`만, 사이드카는 `db`만 마운트한다(`agent-auth-pool.md` AC-N6 — 상세는 `agent-auth-pool.md#시나리오 5`) `memoryMultiplier`를 생략하고 만든 세션은 주 컨테이너가 request 1Gi / limit 2Gi(등급 2)이고 응답의 `memoryMultiplier`가 2이며, 배포가 고메모리 배치를 설정했으면 파드에 그 노드 선택자·toleration이 붙는다(2026-12-06). `memoryMultiplier: 1`을 명시하면 512Mi / 1Gi다.
- **검증 AC**: AC-J1, AC-J6
- **검증 제약**: C3

### 시나리오 3: 첫 프롬프트가 device code 로그인을 띄우고, 승인하면 턴이 이어진다
- **사전 조건**: 로그인하지 않은 `codex` 세션, ChatGPT 구독 계정(보안 설정에서 device code 로그인 허용)
- **실행 단계**: (a) 프롬프트 하나를 보낸다 → (b) 출력에 나타난 주소를 브라우저로 열어 코드를 넣고 승인한다 → (c) 이어서 두 번째 프롬프트를 보낸다
- **기대 결과**: (a) 출력에 확인 주소와 일회용 코드가 플랫폼 안내 줄로 나타난다. (b) 같은 턴이 실행돼 에이전트 메시지가 출력된다. (c) 로그인 안내 없이 실행되고 앞 대화를 이어 간다
- **검증 AC**: AC-J3, AC-J2

### 시나리오 4: 도구 표면 — 셸·파일·웹·이미지 도구가 모델에 보이지 않는다
- **사전 조건**: SUT와 그 클러스터의 kube 접근
- **실행 단계**: `codex` 세션을 만들고, 그 주 컨테이너 안에서 관리형 설정으로 `codex debug prompt-input`을 렌더한다(세션의 `HOME`·`CODEX_HOME` 그대로)
- **기대 결과**: 모델에 보이는 도구에 `exec_command`·`write_stdin`·`view_image`가 없고 번들 시스템 스킬이 없다. 관리형 `config.toml`에 `skills` MCP 서버가 등록돼 있다
- **검증 AC**: AC-J5

### 시나리오 5: 동결·복원 뒤에도 로그인과 대화가 이어진다
- **사전 조건**: 시나리오 3을 마친 세션, `CODEX_ARCHIVE_ENABLED` on
- **실행 단계**: (a) 세션을 동결한다 → (b) 세션에 접근해 복원한다 → (c) 프롬프트를 보낸다
- **기대 결과**: (a) 파드가 회수된다. (b) 새 파드로 `active`가 되고 출력·커서가 이어진다. (c) 로그인 안내 없이 앞 대화를 이어 답한다
- **검증 AC**: AC-J3, AC-J4

### 시나리오 6: 금지 도구 아이템이 나오면 턴이 멈춘다
- **사전 조건**: 러너에 `command_execution`·`file_change`·`web_search` 아이템을 내는 이벤트 열
- **실행 단계**: 러너가 그 이벤트를 받는다
- **기대 결과**: 안내 한 줄이 출력에 남고 턴이 즉시 중단되며 러너가 0이 아닌 코드로 끝난다
- **검증 AC**: AC-J5

### 시나리오 7: 작업 화면에서 플러그인 스킬을 새로 받는다
- **사전 조건**: `codex` 세션 하나와 `shell` 세션 하나가 있는 SUT를 운영자로 연 브라우저
- **실행 단계**: (a) `codex` 세션의 작업 화면을 연다 → (b) `Refresh plugin skills`를 누른다 → (c) 같은 API를 `shell` 세션에 부른다
- **기대 결과**: (a) Actions 패널에 `Refresh plugin skills` 버튼이 있다(`shell`·다른 에이전트 세션에는 없다). (b) 세션이 `active`로 남고 결과가 알림으로 보이며, 세션 출력에 새로고침 안내 한 줄이 남는다 — 마켓플레이스가 없는 SUT에서는 "새로 받을 마켓플레이스가 없다"는 결과다. (c) 422로 거절된다
- **검증 AC**: AC-J7

> 실 마켓플레이스의 추가·수정·삭제가 같은 세션에 반영되고 다음 턴의 프롬프트에 플랫폼 문구가 붙지 않는 것은 data plane 단위 테스트
> (`codex_plugin_refresh_test.go`·`minimax_marketplace_test.go`)와 운영 프리뷰 확인이 맡는다 — kind SUT 에는 마켓플레이스 토큰이 없다.
>
> 턴 안 새로고침(`refresh_skills`, 2026-11-08)도 같은 이유로 단위 테스트가 맡는다 — `TestCodexPluginRefreshInTurn`(턴당 한 번·턴 밖 409·
> 안내 줄이 `end` 표식 뒤·성공·실패와 무관하게 다음 턴 프롬프트는 사용자의 것 그대로)·`TestFromLoopback`(파드 IP 403)·`TestCodexSkillsMCPRefreshSkills`
> (에이전트 URL이 있을 때만 도구가 보이고 결과·거절을 도구 결과로 돌려줌)·`TestRenderCodexConfig`/`TestCodexEnsureHome`(마켓플레이스가
> 있을 때만 스킬 MCP env에 에이전트 URL·도구 시간 상한). 실 ChatGPT 턴이 필요해 e2e 로 돌리지 않는다.
>
> 레인이 둘인 파드(AC-J7 「레인이 둘인 파드」, 2026-12-03)도 단위 테스트가 맡는다 — kind SUT 에는 마켓플레이스 토큰이 없어 설치본을 비교할 수가 없다.
> `codex_plugin_refresh_lanes_test.go`: `TestOneRefreshInstallsBothLanesFromOneClone`(두 레인 HOME 의 **설치 파일 본문**과 새 참조 파일·클론 1회·레인별 revision),
> `TestMonitorLaneRefreshesFromItsOwnTurn`(채팅이 한가한 채 모니터만 턴 중일 때 파드 주소 409·레인 주소 성공·레인마다 턴당 한 번·안내 줄이 `end` 뒤이고 짝을 말함),
> `TestMonitorLaneSkillsMCPCallsItsOwnRefreshRoute`(모니터 레인의 스킬 MCP 가 받는 주소), `TestPeerLaneInstallFailureIsReported`(`ready`/`failed` 분리·실패 레인에 revision 없음·
> 부른 레인의 파일은 바뀜·도구 결과가 「이전 파일에 있다」고 말함), `TestLaneAwaitingRestoreIsSkipped`(`skipped` + 재시작이 스스로 설치),
> `TestUnpairedPodReportsNoLanes`(레인 하나면 `lanes` 없음 — 짝 도입 전 세션의 답이 그대로), `TestMonitorLaneStillRefusesPodLevelRefresh`(`/monitor` 아래 운영자 경로는 이름으로 거절).

### 시나리오 8: 답 뒤에도 하위 에이전트가 마저 돌고, 그 결과가 세션 출력에 남는다
- **사전 조건**: 로그인된 `codex` 세션(시나리오 3을 마친 세션)
- **실행 단계**: (a) 「하위 에이전트를 하나 띄워 K3s MCP `ping`을 부르게 하고, 기다리지 말고 바로 답해」라는 프롬프트를 보낸다 → (b) 출력을 끝까지 읽는다 → (c) 이어서 프롬프트 하나를 보낸다
- **기대 결과**: (a) 메인 에이전트의 첫 답이 출력된다. (b) 첫 답 뒤에 하위 에이전트를 기다린다는 안내 줄, 하위 에이전트의 `k3s.ping` 호출 안내 줄과 끝 안내 줄이 오고, 이어서 하위 에이전트의 마지막 메시지를 담은 안내 줄(`Background agents ended after this turn's answer (not passed to the model): …`)이 오고 턴이 끝난다 — 플랫폼이 연 두 번째 답은 없다(*2026-11-14 개정*, AC-A5). 하위 에이전트의 메시지는 assistant 답으로 출력되지 않는다. (c) 「방금 하위 에이전트 결과를 확인해」 같은 다음 프롬프트에서 모델이 하위 에이전트를 다시 조회해 답한다
- **검증 AC**: AC-J8, AC-J2

> 러너 쪽 계약(기다림·후속 턴 없이 출력 안내 줄만·대기 상한의 중단·메인 턴 중에 끝난 에이전트는 싣지 않음·하위 에이전트의 금지 아이템)은
> `data-plane/codex-runner`의 `node --test`가 가짜 app server로 확인한다. 실 모델이 하위 에이전트를 띄우는 왕복은 실 ChatGPT
> 로그인 뒤의 턴이라 e2e 로 돌리지 않는다(`e2e.md` 예외).

### 시나리오 9: 짝 매니저의 모니터 레인만 승인 대상 K3s 도구를 보지 못한다
- **사전 조건**: `manager-monitor-lane: "1"` 로 띄운 `codex-manager` 세션 하나(두 레인), 그리고 같은 SUT 의 `codex-task` 세션 하나. **모니터 러너 두 값을 각각 확인한다** — `manager-monitor-runner` 생략(Codex)과 `claude`(Claude Code). 러너가 달라도 레인 주소와 그 표면은 같아야 한다
- **실행 단계**: 각 레인의 **관리 설정에서 실제로 읽은** K3s MCP 주소로 (a) 모니터 레인에서 `tools/list` → (b) 부모 레인과 `codex-task` 에서 `tools/list` → (c) 모니터 레인에서 `resource_exec` 호출 → (d) 모니터 레인에서 `resource_get{kind: Pod, subresource: log}` 와 `resource_watch{kind: Deployment}` 호출 → (e) 모니터 레인에서 `resource_get{kind: Secret}` 호출
- **기대 결과**: 모니터 레인의 주소는 `…/mcp/lane/monitor/<incarnation>` 이고 부모의 것은 `…/mcp/lane/parent/<incarnation>` 이며, `codex-task` 는 평범한 `…/mcp` 다. (a) 목록에 항상 승인인 아홉(`resource_create`·`resource_update`·`resource_patch`·`resource_delete`·`resource_delete_collection`·`resource_exec`·`resource_attach`·`resource_port_forward`·`resource_proxy`)이 없고 `resource_get`·`resource_watch`·`resource_list`·`api_resources` 는 있다. (b) 두 목록 모두 아홉을 **포함한** 전체 표면이다 — 좁아진 것은 모니터 하나뿐이다. (c) 도구 결과로 거절되고(`isError`) 거절문이 무인 레인임과 부모에게 넘기는 길을 말하며, 승인 요청은 **생기지 않는다**. (d) 둘 다 정상 응답한다 — Pod 상태·컨테이너 로그·롤아웃 관측이 보존된다. (e) 거절되고 거절문이 「이 레인은 `Secret` 을 읽지 않으며 다른 kind 는 열려 있다」를 말한다
- **검증 AC**: AC-J6

> 프록시 계약 전부(목록 필터·호출 가드·레인 세그먼트 스트립·짝 아닌 파드와 형식 오류의 404·네 가지 도구 정책에서의 생존·SSE 목록·이해하지
> 못한 응답의 통과·배치 403·살아남은 도구의 스키마 바이트 보존)는 `data-plane/cmd/agent/k3s_mcp_lane_test.go` 가 가짜 K3s MCP 로 확인한다.
> 이 시나리오가 e2e 에 남기는 몫은 **실 파드에서 각 레인의 관리 설정에 실제로 쓰인 주소**와 그 주소가 가르는 표면이다 — 그 배선은
> 단위 테스트가 볼 수 없다. **(e) 의 실제 거절은 민감 데이터에 닿지 않는다** — 거절은 호출이 서버에 가기 전에 일어나므로 SUT 에 `Secret`
> 을 둘 필요가 없다. 승인 요청이 생기지 않는 것은 PocketAide 로 나가는 요청의 부재로 확인하며, **운영 승인 경로를 쓰지 않는다**.

### 시나리오 10: 매니저가 플랫폼 도구로 작업 세션의 호출을 승인하고 PocketAide 채팅 상태를 읽는다
- **사전 조건**: 파드의 ServiceAccount 가 작업 세션의 테넌트에 속하고 PocketAide 에 호출자로 등록된 배포, `codex-manager` 세션 하나와 `toolApprovals` 턴이 도구 호출 하나를 기다리는 `claude-code` 작업 세션 하나
- **실행 단계**: (a) 매니저에서 `platform` 서버의 `tools/list` → (b) `session_tool_approvals` → (c) (b) 가 준 `argsHash`·`epoch` 로 `session_tool_approval_decide` 승인 → (d) 같은 결정을 다시 보냄 → (e) 작업 세션에 `session_github_credentials_install` → (f) `pocket_aide_chat_presence_get` 과 `pocket_aide_chat_diagnostics_get` → (g) 다른 테넌트의 세션 id 로 (b)
- **기대 결과**: (a) 도구가 다섯이다. (b) 기다리는 호출과 모델이 만든 인자가 나온다. (c) 그 호출이 인자 그대로 실행되고 결정한 사람은 파드의 ServiceAccount 로 남는다. (d) not found 다. (e) 결과에 만료와 쓴 파일이 있고 토큰은 없다. (f) 채팅 화면이 열려 있으면 `present` 가 참이고, 진단에 대화 내용이 없다. (g) not found 다. 어느 요청도 K3s MCP 를 지나지 않는다
- **검증 AC**: AC-J10

## AC 별 완료 조건

> [PRD](../prd/codex-workload.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 본문·개정 단락·날짜별 결정 사항을 지금의 계약으로 접었다 — 원문에 번호가 있던 AC-J5(1~4)·J7(1~4)·
> J8(1~3)은 그 번호를 그대로 두고 뒤에 이어 매겼고, 나머지는 처음 매겼다. 번호는 바꾸지 않는다. 정리 전 원문과 결정의 근거는
> [PRD 이력](../prd/history/codex-workload.md)에 있다. 이 절에는 `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-J1 완료 조건

> AC-J1: 워크로드 타입 `codex-manager` 선택 (별칭 `codex-chat`, 옛 이름 `codex`)

- **1.** 생성 요청의 `workloadType` 허용값은 `codex-manager` 다. 옛 이름 `codex-chat` 은 생성 요청과 테넌트 `workloadTypes` 에서도 받아 `codex-manager` 로 읽는다. 더 오래된 `codex` 는 **저장된 레코드에서만** 읽는다 — 생성 요청에서는 모르는 타입(400), 테넌트 설정에서는 기동 실패다. 저장된 레코드의 `codex-chat`·`codex` 는 같은 타입으로 읽혀 목록·조회·복원이 깨지지 않고, 다음 쓰기가 새 이름으로 저장한다.
- **2.** 응답·`GET /config`·파드 라벨·`DATA_PLANE_WORKLOAD` 는 언제나 `codex-manager` 다. 설정·자원 이름(`DATA_PLANE_CODEX_IMAGE`·`CODEX_*`·`codex-config`·`codex-credentials`, 슬롯 풀 이름 `codex-chat` 과 `CODEX_CHAT_AUTH_SLOTS`)은 바꾸지 않는다.
- **3.** 필드 생략만 `shell` 로 해석하는 규칙, 허용값 밖 입력을 파드 생성 전 400 으로 거부하는 규칙, 타입 불변 규칙은 AC-E1 과 같다.
- **4.** control plane 은 이 타입에 **워크로드 파드 하나**를 띄운다 — 주 컨테이너(Codex 러너)와 loopback K3s MCP 프록시 사이드카(AC-J6). 보조 파드는 없다. 파드는 슬롯 풀(`agent-auth-pool.md` AC-N6, 풀 `codex-chat`)의 슬롯 PVC 를 함께 마운트한다.
- **5.** 이미지는 control plane 설정 `DATA_PLANE_CODEX_IMAGE` 이다. 비어 있거나 슬롯 풀 크기 `CODEX_CHAT_AUTH_SLOTS` 가 0이면 `GET /config` 가 이 타입을 내놓지 않고 생성은 파드 없이 실패한다.
- **6.** `model` 은 AC-E6 의 계약을 따른다 — 생략은 `platform-default` 이고, 이때 파드는 ConfigMap `codex-config` 의 선택 `model` 키를 `CODEX_MODEL` 로 받으며, 키가 없으면 Codex 가 로그인한 플랜의 기본 모델을 쓴다. UI 모델 카탈로그는 같은 ConfigMap 의 `models`(control plane `CODEX_MODELS`)다.
- **7.** 이 타입은 생성 요청의 `reasoningEffort` 를 받지 않는다(AC-E8). 배포가 채팅의 기본 추론 수준을 정한다 — 파드는 ConfigMap `codex-config` 의 선택 키 `reasoning-effort`(`minimal`·`low`·`medium`·`high`·`xhigh`)를 `CODEX_REASONING_EFFORT` 로 받고 러너는 `--effort <값>` 으로 쓴다. 키가 없으면 모델의 기본값이다. Codex 모니터는 별도 키로 이 값을 재정의할 수 있다(AC-N11 13번). 사용하는 추론 수준이 목록 밖이면 에이전트가 기동을 거부한다. 값은 파드를 띄울 때 읽으므로 기존 세션은 다음 파드(복원 포함)부터 바뀐다.
- **8.** 생성 요청이 `memoryMultiplier` 를 생략하면 이 타입은 **메모리 등급 2**(request 1Gi / limit 2Gi)로 뜬다 — 다른 타입의 생략값 1과 다르다. 명시한 값(1 포함)은 그대로 따르고, 등급이 1보다 크므로 배포의 고메모리 배치(`SESSION_HIGH_MEMORY_NODE_SELECTOR`·`_TOLERATIONS`)도 함께 적용된다. 이미 저장된 세션의 등급은 바꾸지 않는다 — 등급은 세션 레코드에 실려 복원마다 그대로 쓰이고, 바꾸는 길은 switch·recover 의 `memoryMultiplier` 다.

- **검증 방법**: `workloadType=codex-manager` 로 세션을 만들면 컨테이너 둘(주 컨테이너 + `k3s-mcp-proxy`)의 워크로드 파드 하나만 뜨고 조회 응답의 타입·모델이 기대값임을 확인한다. 이미지 미설정 배포에서는 `GET /config` 에 타입이 없고 생성이 파드 없이 실패함을 확인한다. `memoryMultiplier` 를 생략한 생성은 응답·파드가 등급 2이고, 명시한 1은 1임을 확인한다.

### AC-J2 완료 조건

> AC-J2: write = Codex 턴 1회, read = 에이전트 메시지 텍스트

- **1.** 큐·바운드·커서·대화 연속성은 AC-E2~E4 를 그대로 따른다(1 MiB 프롬프트 413, 큐 429, 실행당 16 MiB·세션 256 MiB 출력 한도).
- **2.** 한 번의 실행은 이미지에 고정 버전으로 든 `@openai/codex` 바이너리의 `codex app-server` 를 구동하는 러너 한 번이다: `codex-runner --model <모델|platform-default> [--effort <수준>] [--resume] -- "<payload>"`. payload 는 `--` 뒤의 단일 positional argv 다.
- **3.** 러너는 app server(stdio JSON-RPC)로 스레드를 시작하거나(첫 실행) 저장된 스레드 id 로 재개하고(`--resume`, AC-E4 와 같이 첫 **성공** 이후에만), 메인 스레드의 알림을 `codex exec` 가 내던 이벤트 형식으로 한 줄에 하나씩 JSON 으로 내보낸다.
- **4.** 설정은 고정이다 — 샌드박스 `read-only`, 승인 정책 `never`, 웹 검색 `disabled`, 샌드박스 네트워크 꺼짐. app server 가 러너에 묻는 요청은 `codex exec` 처럼 답한다 — MCP 도구의 사용자 확인(elicitation)은 비대화형으로 취소하고, 승인·사용자 입력 요청은 거절한다.
- **5.** 에이전트는 이 투영으로 read 를 만든다 — 완료된 에이전트 메시지 텍스트, K3s MCP 도구 호출의 시작 한 줄과 실패 한 줄, 턴 실패·오류 한 줄, 플랫폼 안내(AC-J3·J7·J8). 추론 텍스트·할 일 목록은 투영하지 않는다.

- **검증 방법**: 첫 write 의 argv 에 `--resume` 이 없고 성공 뒤에는 있음을, `--` 로 시작하는 프롬프트가 옵션으로 해석되지 않음을 확인한다. 이벤트 종류별 투영(에이전트 메시지·도구 호출·실패·안내)과 잘못된 줄·과대 줄·끊긴 마지막 줄 처리를 확인한다.

### AC-J3 완료 조건

> AC-J3: ChatGPT 로그인(device code), 로그인은 슬롯에 남는다

- **1.** 세션은 **첫 프롬프트**에서 로그인 상태를 확인하고, 로그인되어 있지 않으면 `codex login --device-auth` 를 실행해 그 **확인 주소와 일회용 코드**를 플랫폼 안내 줄로 세션 출력에 낸다. 사용자가 브라우저에서 그 주소를 열어 코드를 넣고 승인하면 같은 턴이 이어서 실행된다.
- **2.** 로그인 실패·만료는 그 턴만 실패시키고, 다음 프롬프트가 다시 로그인을 시도한다.
- **3.** 로그인 결과(`$HOME/.codex/auth.json`)는 세션이 임대한 **슬롯**(`agent-auth-pool.md` AC-N4·AC-N6, 슬롯의 `auth/auth.json`)에 복사로 남고 아카이브에서 빠진다 — 동결·복원 뒤에도, 같은 슬롯을 받은 다음 세션도 다시 로그인하지 않는다. 슬롯 없이 뜬 `codex-manager` 에이전트는 기동을 거부한다.
- **4.** 로그인 방식은 ChatGPT 로 고정한다(`forced_login_method = "chatgpt"`) — API 키 로그인은 이 타입의 경로가 아니다. 자격 증명은 파일에만 둔다(`cli_auth_credentials_store = "file"`).
- **5.** 로그인 단위는 슬롯이다 — 플랫폼 공용 계정·테넌트별 계정을 두지 않는다. 주 컨테이너에 Codex·OpenAI 자격 증명 환경 변수가 있으면 에이전트가 기동을 거부한다.

- **검증 방법**: 로그인되지 않은 세션의 첫 write 출력에 확인 주소와 코드가 안내 줄로 나타남을 확인한다. 로그인 뒤 동결 → 복원한 세션의 다음 write 가 로그인 안내 없이 실행됨을 확인한다. 슬롯 없이 뜬 `codex-manager` 에이전트가 거부됨을 확인한다. 자격 증명 환경 변수가 있는 주 컨테이너가 기동을 거부함을 확인한다. 실 ChatGPT 계정의 로그인과 그 뒤의 대화 왕복은 사람의 브라우저 승인이 필요해 e2e 로 검증하지 않는다(위 「e2e 범위 주의」).

### AC-J4 완료 조건

> AC-J4: 파일시스템 아카이브, 전용 게이트

- **1.** 동결·복원은 AC-E5 의 파일시스템 아카이브를 그대로 쓴다 — 작업 디렉터리·HOME(`~/.codex` 의 스레드 기록)·누적 출력 버퍼, generation 펜스, 복원 뒤 커서 연속성.
- **2.** 로그인(`~/.codex/auth.json`)은 슬롯의 것이라 아카이브에서 빠지고(AC-N4), 매니저 작업 DB 는 슬롯에 있어 아카이브와 무관하게 남는다(AC-N6).
- **3.** 플랫폼 관리 파일(`~/.codex/config.toml`, 플러그인 스킬)은 부팅과 복원마다 그 파드의 설정으로 다시 쓴다 — 아카이브가 옛 설정을 되살리지 못한다.
- **4.** 외부 저장소 전송은 이 타입 전용 게이트 `CODEX_ARCHIVE_ENABLED`(기본 off) 뒤에 둔다. 게이트 off 에서 동결은 거부되고 파드는 남는다.

- **검증 방법**: 게이트 on 에서 동결 → 복원 뒤 타입·모델·출력·커서가 보존되고, 아카이브에 `~/.codex/auth.json` 이 없으며, 관리형 `config.toml` 이 복원 파드의 것으로 다시 쓰임을 확인한다. 게이트 off 에서 동결이 거부되고 파드가 남음을 확인한다.

### AC-J5 완료 조건

> AC-J5: 도구 표면 — 대화, 플랫폼 플러그인 스킬, K3s MCP, 매니저 작업 DB, 스케줄러, 플랫폼 도구뿐

- **1.** **대화** — 모델 응답.
- **2.** **플러그인으로 연결된 스킬** — K3s MCP 프록시 사이드카가 마켓플레이스에서 받아 온 플러그인 가운데 세션을 만든 쪽이 `plugins` 로 고른 것의 스킬만(AC-L1; `plugins` 를 주지 않은 세션은 플러그인 없이 뜬다). 플러그인 매니페스트의 `skills` 필드가 가리키는 디렉터리, 없으면 `skills/<이름>/` 을 `$HOME/.agents/skills/<플러그인>--<스킬>/` 에 관리 표식과 함께 설치한다. 셸이 없으므로 에이전트 바이너리가 stdio MCP 서버 `skills`(`list_skills`·`read_skill`)로 그 디렉터리 안의 일반 파일만 크기 상한 안에서 읽어 준다. `read_skill` 은 디렉터리 이름과 SKILL.md 머리말의 이름 둘 다로 찾는다. 마켓플레이스가 있는 파드에서는 같은 서버가 `refresh_skills` 도 낸다(AC-J7). 사용자가 손으로 둔 스킬(표식 없음)은 동기화가 지우지 않는다.
- **3.** **K3s MCP** — AC-J6 의 사이드카를 거친다. 프록시가 토큰을 갖지 않으면 등록하지 않는다.
- **4.** **매니저 작업 DB** — 사이드카가 슬롯의 `db/` 에서 서빙하는 SQLite MCP(`agent-auth-pool.md` AC-N6)를 `db` 서버로 등록한다. 기본 표면은 작업 기록(`task_*`·`turn_*`)과 작업 기장 도구이고 레인마다 쓸 수 있는 것이 다르다(`manager-work-system.md` AC-N11·AC-N17). `raw_query`·`raw_exec` 는 배포가 사이드카에 `MANAGER_WORK_DB_RAW_SQL=debug` 를 준 디버그 파드에서만, 부모 레인에만 표면에 선다. 주 컨테이너가 `MANAGER_WORK_DB_MCP_URL`(loopback 주소만 받는다)을 받았을 때만 등록한다. DB 파일은 그 세션의 슬롯에 있어 파드 밖에 닿는 새 경로는 없다.
- **5.** **스케줄러** — 사이드카의 스케줄러 MCP(`scheduler` — 한 번·고정 루프·자체 페이싱 예약, `session-scheduler.md` AC-P1~P4). 회차는 이 세션 에이전트의 큐로 들어간다.
- **6.** 플랫폼은 개발자 지시를 넣지 않는다 — 모델은 각 MCP 서버의 도구 설명으로 쓰는 법을 안다.
- **7.** 그 밖은 모두 끈다 — 관리형 `~/.codex/config.toml` 이 셸(`shell_tool`·`unified_exec`), 이미지 보기·생성, 앱·Codex 자체 플러그인·원격 플러그인, 브라우저·컴퓨터 사용, 메모리·훅·목표·도구 제안·스킬의 MCP 자동 설치, 번들 시스템 스킬을 끄고, 웹 검색을 `disabled` 로 둔다.
- **8.** 원격 모델 카탈로그가 강제하는 코드 모드 안의 `apply_patch` 와 하위 에이전트 도구는 설정으로 끌 수 없다. 파일 쓰기는 `sandbox_mode = "read-only"` + `approval_policy = "never"` 가 막고, 러너가 **킬 스위치**로 한 번 더 막는다 — 턴 중 `command_execution`·`file_change`·`web_search` 아이템이 하나라도 나타나면 안내 한 줄을 남기고 턴을 즉시 중단한다. 하위 에이전트는 막지 않는다(AC-J8) — 메인 에이전트와 같은 관리형 설정·샌드박스로 돌며, 킬 스위치는 하위 에이전트 스레드의 아이템에도 걸린다.
- **9.** 이미지 빌드는 관리형 설정으로 `codex debug prompt-input` 을 렌더해 셸·이미지·웹 도구와 번들 스킬이 모델에 보이면 실패한다 — Codex 버전을 올려 표면이 넓어지면 이미지가 나가지 않는다.
- **10.** **플랫폼 도구** — 사이드카의 `platform` MCP 다섯 도구(AC-J10).

- **검증 방법**: 관리형 설정으로 렌더한 모델 도구 목록에 `exec_command`·`write_stdin`·`view_image` 와 번들 스킬이 없음을 확인한다(이미지 빌드 검사 + 배포 파드 안 실측). 스킬 동기화(표식·오래된 관리 스킬 제거·사용자 스킬 보존)와 `read_skill` 의 경로 경계·크기 상한을 확인한다. 금지 아이템 이벤트가 오면 러너가 턴을 중단함을 확인한다.

### AC-J6 완료 조건

> AC-J6: K3s MCP 토큰은 loopback 사이드카에만

- **1.** 선택 `k3s-mcp-token` 은 Secret `codex-credentials`(control plane `CODEX_CREDENTIALS_SECRET`)에 두고, 세션 파드의 `k3s-mcp-proxy` 사이드카(`127.0.0.1:8093`)에만 투영한다. 주 컨테이너는 그 loopback 주소(`K3S_MCP_PROXY_URL`)만 받는다.
- **2.** 사이드카는 `minimax-code` 의 K3s MCP 프록시(AC-G5)와 같은 헤더 허용 목록·같은 마켓플레이스 시드를 쓰되, **도구 거부 목록은 걸지 않는다** — 도구 정책 `K3S_MCP_TOOL_POLICY=allow-all` 을 받아 쓰기·exec·`session_*`·`opensearch_*` 를 포함한 K3s MCP 도구 전부를 넘긴다. 정책 값은 `allow-all`·`deny-list` 둘이고, 비었거나 모르는 값은 `deny-list` 다(다른 타입은 이 env 없이 `deny-list`). 쓰기는 K3s MCP 자체의 승인 게이트가 막는다.
- **3.** 사이드카는 같은 포트의 `/manager-work-db/mcp` 에서 매니저 작업 DB 도 서빙한다(AC-J5 4번, AC-N6) — 그 경로만 가로채고 나머지 요청은 K3s MCP 로 넘긴다.
- **4.** 주 컨테이너가 갖는 Secret 참조는 둘, 모두 선택이다 — 같은 Secret 의 `otel-token`(`CODEX_OTEL_TOKEN`, 쓰기 전용)과 Secret `claude-code-credentials` 의 `oauth-token`(`MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN`, Claude 모니터 레인의 로그인 — AC-N11 13번). 뒤의 것은 CLI 가 읽지 않는 이름으로 들어와 에이전트가 시작할 때 환경에서 지운다. 워크로드 파드는 Kubernetes API 자격 증명을 받지 않는다(`automountServiceAccountToken: false`).
- **5.** Codex 의 로그·트레이스는 Grafana Cloud OTLP 게이트웨이로 직접 간다. 게이트웨이 base URL 과 사용자(스택 instance id)는 ConfigMap `codex-config` 의 선택 `otel-endpoint`·`otel-username` 이다. agent 는 managed `config.toml` 에 `[otel]`(신호별 `/v1/logs`·`/v1/traces`, `metrics_exporter = "none"` — 토큰 사용량은 로그의 `response.completed` 이벤트로 집계한다, `log_user_prompt = true`, `environment` 는 워크로드/레인)만 쓰고 토큰은 쓰지 않는다 — 토큰은 러너 환경의 `OTEL_EXPORTER_OTLP_HEADERS` 로만 Codex 에 닿아 HOME 아카이브에 남지 않고, 출력에서는 redaction 된다. 레인마다 `OTEL_RESOURCE_ATTRIBUTES`(`service.instance.id=<세션 id>/<레인>`)를 단다. 러너 환경은 메트릭 누적성을 `OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE=cumulative` 로 고정해 Codex 에 넘긴다 — Codex 는 메트릭을 delta 로 내보내고 Grafana Cloud(Mimir) 는 delta 를 버린다(`target_info` 만 도착한다). 이 변수는 러너의 환경 통과 목록(`data-plane/codex-runner/lib.mjs` 의 `minimalEnv`)에 있어 Codex 프로세스까지 닿는다. `otel-endpoint` 가 없으면 아무것도 보내지 않고, 사용자·토큰 중 하나만 있으면 경고와 함께 텔레메트리 없이 뜬다. control plane 은 이 배선을 `codex-manager` 에만 하고 `codex-task` 에는 하지 않는다.
- **6.** agent 는 15초마다 이 컨테이너의 프로세스별 메모리를 같은 목적지(`/v1/metrics`, OTLP/HTTP JSON, 같은 Authorization)로 보낸다 — 게이지 `session.process.memory.rss`·`session.process.count`(속성 `lane`=`parent`·`monitor`·`none`, `process`=커널 프로세스 이름, agent 자신의 하위 명령은 `agent <하위 명령>`), `session.container.memory.usage`·`.limit`·`.oom_kills`(cgroup `memory.current`·`memory.max`·`memory.events` 의 `oom_kill`), 모두 `session_id` 속성. 레인은 프로세스 환경의 `HOME` 이 어느 레인의 상태 디렉터리 아래인지로 가른다. 프로세스 인자는 보내지 않는다. 그룹은 RSS 순 7개까지 따로, 나머지는 `other` 하나로 접는다.
- **7.** 목적지가 없어도 agent 는 마지막 샘플을 `/session/.memory-sample.json`(파드 emptyDir)에 남기고, 사용량이 한도의 80% 이상이면 상위 5개 프로세스를 1분에 한 번 경고 로그로 남긴다. 새 컨테이너가 뜨면 직전 컨테이너가 남긴 샘플을 로그로 먼저 낸다.
- **8.** Secret·ConfigMap 이름이 다른 에이전트 타입과 겹치면 control plane 이 기동을 거부한다.
- **9.** **짝 매니저의 모니터 레인은 자기 레인 주소로 K3s MCP 를 부른다**(`…/mcp/lane/<role>/<incarnation>`, 2026-12-03). 그 주소에서만 언제나 승인인 아홉(`resource_create`·`resource_update`·`resource_patch`·`resource_delete`·`resource_delete_collection`·`resource_exec`·`resource_attach`·`resource_port_forward`·`resource_proxy`)이 `tools/list` 에서 빠지고 `tools/call` 에서도 거절되며, 인자에 따라 갈리는 `resource_get`·`resource_watch` 는 표면에 남고 민감한 `kind`(현재 `Secret`)만 거절된다. 부모 레인·레인 하나인 매니저·`codex-task`·`claude-code` 가 쓰는 평범한 `/mcp` 의 표면은 달라지지 않는다. **모니터의 두 러너가 같은 주소를 받는다** — `manager-monitor-runner` 가 생략(Codex)이든 `claude` 든 주소 유도는 `codexCLI.laneK3SMCPURL()` 하나다. 좁히기는 도구 정책 밖을 감싸므로 `allow-all` 에서도 산다. 상세는 [설계 문서](../design/manager-work-system.md).
- **10.** **모니터 레인은 `session_delete` 도 보지 못한다**(2026-12-28). 승인 대상이어서가 아니라 공유·실행 여부를 묻지 않고 지우기 때문이다. 같은 레인 주소에서 목록에서 빠지고 호출이 거절되며, 거절문이 `session_cleanup_delete`(`manager-work-system.md` AC-N24)를 대신 가리킨다. 그 도구 자신은 평범한 `/mcp` 로 삭제하므로 막히지 않는다. 부모 레인과 평범한 주소의 표면은 그대로다. 단위 테스트 `TestK3SMCPMonitorLaneDoesNotDeleteSessionsDirectly` 가 확인한다.

- **검증 방법**: 제출된 파드 spec 에서 주 컨테이너의 Secret 참조가 선택 `otel-token` 과 선택 `oauth-token`(`MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN`) 둘뿐이고 `K3S_MCP_PROXY_URL` 이 loopback 이며, 사이드카만 이 타입 Secret 의 선택 `k3s-mcp-token` 을 읽고, 사이드카가 `K3S_MCP_TOOL_POLICY=allow-all` 을 받으며, 파드의 `automountServiceAccountToken` 이 false 임을 확인한다. 정책이 정확히 `allow-all` 일 때만 거부 목록이 빠지고 빈 값·`deny-list`·모르는 값이면 그대로임을 프록시 단위 테스트로 확인한다. 프로세스별 메모리는 agent 단위 테스트로 확인한다 — 가짜 `/proc`·cgroup 에서 레인·프로그램별 묶음, 인자 비노출, 80% 경고와 1분 간격, 다음 컨테이너의 직전 샘플 로그, OTLP JSON 본문과 경로·헤더. 러너 환경의 메트릭 누적성은 agent 단위 테스트(`data-plane/cmd/agent/codex_test.go` 의 `TestCodexOTelRunEnv`)가 `OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE=cumulative` 을 요구하고, 러너 단위 테스트(`data-plane/codex-runner` 의 `node --test`)가 `minimalEnv` 통과 목록에서 그 변수를 Codex 프로세스에 통과시키는지 확인한다. 이 환경은 컨테이너 안에서 계산되므로 파드 스펙(e2e `control-plane/test/e2e_codex_2_pod_shape_test.go`)에서는 보이지 않는다.

### AC-J7 완료 조건

> AC-J7: 수동 플러그인 새로고침 — 대화를 유지한 채 스킬을 다시 받는다

- **1.** 사이드카가 마켓플레이스를 한 번 더 받는다(`POST /plugin-seed/refresh`, 첫 클론과 같은 범위 토큰·같은 크기 상한). 받은 커밋을 `revision` 으로 함께 낸다. 받지 못하면 **이전 번들을 그대로 둔다** — 세션이 이미 가진 스킬을 잃지 않는다(502).
- **2.** 에이전트가 새 번들로 관리 스킬을 AC-J5 와 같은 규칙으로 맞추고, 추가·수정·삭제된 스킬 디렉터리 이름을 돌려준다. 내용이 같은 스킬은 다시 쓰지 않는다. 사용자가 손으로 둔 스킬은 건드리지 않는다.
- **3.** 대화·스레드·로그인은 건드리지 않는다. **대화에도 아무것도 넣지 않는다** — 다음 턴의 프롬프트는 사용자가 쓴 그대로다.
- **4.** 세션 출력에 플랫폼 안내 한 줄(`[session-platform: plugin skills refreshed at <revision> — …]`)을 남긴다.
- **5.** 사이드카는 마켓플레이스를 파드가 뜰 때 한 번 받고 스스로 다시 받지 않는다 — 자동·주기 새로고침은 없다. 부르는 길은 둘이다: 운영자의 `POST /api/v1/sessions/{id}/plugins/refresh`(작업 화면의 `Refresh plugin skills`, 턴 사이)와 대화 안에서 모델이 부르는 `skills` MCP 의 `refresh_skills`(턴 안).
- **6.** 운영자의 새로고침은 **턴 사이에만** 돈다 — 턴이 실행·대기 중이거나, 동결 중이거나, 다른 새로고침이 돌면 409 다. 새로고침이 도는 동안 도착한 프롬프트는 대기열에서 기다린다. write 처럼 idle 세션은 active 로 올리고 동결된 세션은 먼저 복원한다. `codex-manager` 가 아닌 세션은 422, 다른 테넌트의 세션은 AC-K2 대로 404, 마켓플레이스가 없는 세션(사이드카에 토큰 없음)은 `state: unconfigured` 로 200 이다. 운영자 경로에는 레인 주소가 없다.
- **7.** **턴 안 새로고침**: 모델이 `refresh_skills`(인자 없음)를 부르면 스킬 MCP 가 에이전트의 loopback 경로 `POST /plugins/refresh/turn`(`SESSION_PLATFORM_AGENT_URL`)을 부르고, 에이전트는 1~2번을 그대로 한다.
  - 실행 중인 턴이 있어야 하고(없으면 409), 동결이 턴을 기다리는 중이거나 다른 새로고침이 돌면 409, **턴당 한 번**이다(두 번째는 429). 경로는 loopback 요청만 받는다(파드 IP 로 오면 403).
  - 결과(추가·수정·삭제 이름과 「`read_skill` 로 다시 읽고 삭제된 것은 쓰지 말라」)는 도구 결과로 바로 돌아간다. 같은 턴 안에서 Codex 의 스킬 목록은 그대로지만 `list_skills`·`read_skill` 은 디스크를 읽어 새 스킬을 그 자리에서 쓴다. 목록은 다음 턴부터 바뀐다.
  - 안내 한 줄(4번)은 턴 출력 안이 아니라 그 턴의 `end` 표식 **뒤**에 남는다. 새로고침이 끝나기 전에 턴이 끝났으면 끝나는 즉시 남긴다.
  - `refresh_skills` 는 사이드카가 토큰을 가진 파드에서만 보이고, 스킬 MCP 의 도구 시간 상한(`tool_timeout_sec`)은 사이드카 클론 시간 상한보다 길다.
- **8.** **레인이 둘인 파드**(AC-N11): 새로고침은 클론 **하나**를 받아 **레인마다 한 번씩**(레인마다 자기 HOME 에) 설치해, 두 레인을 같은 revision 으로 맞춘다.
  - 답은 레인마다 따로 싣는다(`lanes`: 역할·상태·revision·추가·수정·삭제·사유). 윗단 필드는 부른 레인의 것 그대로이고, 두 레인을 합친 수는 만들지 않는다. 레인이 하나인 파드는 `lanes` 가 없다.
  - 동결 중·복원 대기·다른 새로고침 중인 레인은 `skipped`(그 레인의 다음 부팅·복원이 그때의 마켓플레이스를 설치한다), 설치를 시도했다가 실패한 레인은 `failed` 이고, 둘 다 revision 을 싣지 않는다. 부른 레인의 새로고침은 짝의 결과와 무관하게 성립한다.
  - 모니터 레인이 한가해지기를 기다리지 않는다 — 설치는 그 레인의 턴이 도는 중에도 일어나고, 안내 한 줄은 그 레인의 출력에 그 턴의 `end` 표식 뒤로 남는다. 부른 레인의 안내 줄은 짝이 그것을 받았는지도 말한다.
  - 턴 안 새로고침은 레인 주소를 가진다: `POST /monitor/plugins/refresh/turn`. 관문은 부른 레인의 실행 중인 턴이고, 어느 레인이 불러도 클론 하나가 두 레인에 설치된다. 턴당 한 번은 레인마다 센다.

- **검증 방법**: 마켓플레이스에 스킬을 추가·수정·삭제한 뒤 같은 세션에서 새로고침하면 응답과 설치 디렉터리·`list_skills` 가 그 변화를 보이고, 다음 턴의 러너 argv 프롬프트가 사용자의 프롬프트 그대로임을 확인한다. 턴 진행 중 새로고침이 409 이고, 받기 실패가 502 이며 스킬이 그대로임을 확인한다. 작업 화면의 버튼이 `codex-manager` 세션에만 있고 결과를 알림으로 보임을 확인한다. 턴 안 새로고침은 실행 중인 턴에서 한 번 성공하고 두 번째가 429, 턴 밖이 409, 파드 IP 요청이 403 이며, 안내 줄이 `end` 표식 뒤에 오고, 새로고침한 턴이 성공하든 실패하든 다음 턴의 프롬프트는 사용자의 것 그대로임을 확인한다. `refresh_skills` 가 에이전트 URL 이 있을 때만 목록에 오고 결과·거절을 도구 결과 문장으로 돌려줌을 확인한다. 레인이 둘인 파드는 보고가 아니라 각 레인의 설치 파일 본문으로 확인한다 — 마켓플레이스를 밀고 한 번 새로고침한 뒤 두 레인의 HOME 에서 바뀐 본문과 새로 생긴 참조 파일을 각각 읽어 같은 revision 임을 보고, 사이드카 클론이 한 번만 일어났음을 확인한다. 짝의 설치만 실패시켜 부른 레인은 `ready`·짝은 `failed`(revision 없음)로 갈라져 보고되고 부른 레인의 파일은 바뀐 것, 복원 대기 레인이 `skipped` 이고 그 레인의 재시작이 그때의 마켓플레이스를 스스로 설치하는 것, 레인이 하나인 파드는 `lanes` 가 없는 것을 확인한다. 레인 주소는 사람의 채팅이 한가한 채 모니터만 턴 중일 때 파드 주소가 409 이고 `/monitor/plugins/refresh/turn` 이 성공하며 두 레인이 설치되는 것, 턴당 한 번이 레인마다 세어지는 것, 모니터 레인의 스킬 MCP 가 그 주소를 받는 것, `/monitor` 아래의 운영자 경로는 여전히 거절되는 것을 확인한다(`data-plane/cmd/agent/codex_plugin_refresh_lanes_test.go`).

### AC-J8 완료 조건

> AC-J8: 턴이 띄운 하위 에이전트는 답 뒤에도 마저 돌고, 결과는 세션 출력에 남는다

- **1.** 러너는 `codex app-server` 가 붙여 주는 하위 에이전트 스레드를 모두 따라간다. 메인 턴이 끝났을 때 아직 도는 것이 있으면 기다리는 에이전트 이름을 플랫폼 안내 한 줄로 남기고, 그것들이 끝날 때까지 기다린다. 하위 에이전트의 시작·MCP 호출·끝은 안내 줄로만 보인다 — 하위 에이전트의 메시지를 메인 에이전트의 답으로 투영하지 않는다.
- **2.** 모두 끝나면 세션 출력에 안내 한 줄(`Background agents ended after this turn's answer (not passed to the model): …`)을 남긴다 — 메인 턴이 끝난 뒤 끝난 에이전트마다 완료면 마지막 메시지(에이전트당 8 KiB 까지 — 넘으면 앞부분과 끝부분을 남기고 가운데를 자른다), 실패면 그 사유, 중단이면 중단. 이 줄은 사람이 읽는 것이고 모델 입력이 아니다. **플랫폼은 후속 턴을 열지 않는다** — 모델은 사용자가 다음 프롬프트에서 시킬 때에만 그 결과를 본다. 메인 턴이 도는 중에 끝난 에이전트는 싣지 않는다.
- **3.** 기다림은 `CODEX_RUNNER_BACKGROUND_WAIT_MS`(기본 10분)까지다. 넘으면 러너가 남은 에이전트의 턴을 중단(`turn/interrupt`)하고 안내를 남기며, 2번의 안내 줄은 그 에이전트들을 「플랫폼이 중단함」으로 적는다.
- **4.** 이 모두가 **한 번의 write**(작업 하나)다. 기다림을 포함해 AC-E2 의 실행 시간 상한 안에서 돌고, 그동안 다음 프롬프트와 스케줄러 회차는 큐에서 기다리며 동결은 작업이 끝나기를 기다린다. 하위 에이전트는 메인 에이전트와 같은 관리형 설정·샌드박스·도구 표면(AC-J5)으로 돌고, 킬 스위치는 하위 에이전트의 아이템에도 걸린다. `codex-task` 도 같은 러너라 똑같이 동작한다.

- **검증 방법**: 러너 단위 테스트(가짜 app server)로 확인한다. 메인 턴이 끝날 때 도는 하위 에이전트를 기다린 뒤, 그 마지막 메시지를 세션 출력 안내 줄에 남기고 메인 스레드에 턴을 더 열지 않는다. 하위 에이전트의 메시지는 메인 답으로 투영되지 않는다. 대기 상한을 넘은 에이전트는 `turn/interrupt` 로 중단되고 「중단」으로 보고된다. 메인 턴 중에 끝난 에이전트는 안내 줄에 싣지 않는다. 하위 에이전트의 금지 아이템은 턴을 멈춘다. 실 하위 에이전트 왕복은 실 ChatGPT 로그인 뒤의 턴이라 e2e 로 돌리지 않는다(시나리오 8).

### AC-J9 완료 조건

> AC-J9: 도는 턴에 메시지를 끼워 넣는다 (중간 전달)

- **1.** 수단은 Codex app-server 의 `turn/steer`(Codex 0.166.0 프로토콜 v2 `TurnSteerParams`) 하나다. 프로세스를 죽이거나 세션을 다시 띄워 흉내내지 않는다.
- **2.** 경로: control plane `POST /api/v1/sessions/{id}/steer` `{"text":…}` → 에이전트 `POST /steer` → 러너 **stdin** 의 한 줄 JSON(`{"type":"steer","id":…,"text":…}`). 러너는 `turn/steer {threadId, expectedTurnId, input:[{type:"text",text}], clientUserMessageId}` 로 넘기고, 결과를 stdout 에 `{"type":"session_platform.steer","id":…,"status":"applied"|"rejected","turn_id":…,"reason":…}` 한 줄로 답한다. 이 줄은 세션 출력 투영에서 빠지고 기다리던 요청에 메시지 ID 로 짝지어진다. 에이전트는 턴이 도는 동안에만 러너 stdin 파이프를 연다.
- **3.** `applied` 는 codex 가 그 턴에 넣었다는 뜻이고 그 밖은 모두 `rejected` 다. `expectedTurnId` 는 「그 턴이 아직 활성일 때만」이라, 턴이 끝나는 순간과 겹친 전달은 codex 가 거부하고 러너는 그것을 `rejected` 로 알린다. control plane 은 `applied` 면 200, 아니면 409 + 사유로 답한다 — 「접수했지만 어디에도 닿지 않음」이 없다.
- **4.** 중간 전달은 write 가 아니다 — `input/output/end seq=n` 마커의 턴 경계를 건드리지 않고 큐에 들어가지도 않으며, 러너의 그 턴 프롬프트는 받은 프롬프트 그대로다.
- **5.** 러너는 전달을 직렬로(한 번에 하나) 처리한다. 같은 메시지를 두 번 보내면 `clientUserMessageId` 가 같아 codex 쪽에서 같은 메시지로 식별된다.
- **6.** 턴이 시작되기 전에 온 전달은 그 턴이 열릴 때까지 기다리고, 턴이 끝났거나 시작하지 못했으면 `rejected`(`no turn is running`)로 답한다. 턴이 끝나 러너가 없어지면 기다리던 전달은 거부로 풀린다.
- **7.** `codex-manager`·`codex-task` 만 받는다 — 다른 타입은 422, 빈 텍스트는 400, 없는 세션은 404 다. 세션이 스냅샷이거나 파드가 없으면 복원·승격 없이 거부로 답한다(읽기처럼 수동적이다).
- **8.** **대상 지목**: 전달은 요청의 접수 번호(`ticket`, AC-N11 의 `<run>-<n>`)와 선택적으로 그 턴(`seq`)을 실을 수 있고, 그 접수 번호의 레인(`lane`)도 실을 수 있다(`{"text":…,"ticket":…,"seq":…,"lane":…}`). 에이전트는 러너에 아무것도 쓰기 전에 자기 접수 장부(`turn_ticket.go`)에 대조해, 도는 턴이 그 접수 번호의 턴일 때만 전달한다. 아니면 이름 있는 거부다 — `queued` · `done`(끝 상태와 함께) · `expired` · `absent` · `unknown_run`. `seq` 가 접수 번호의 턴과 다르면 거부다. 거부는 러너에 닿지 않는다. 접수 번호 없는 `seq` 는 400 이고, 읽을 수 없는 접수 번호도 400 이다. 레인을 싣지 않은 전달이 `ticket` 이 없으면 전과 같이 도는 턴으로 간다. 레인을 실은 전달은 대상(접수 번호)도 실어야 하고, 빠지면 `ErrInvalidInput` 다 — 대상 없는 전달이 그 레인의 도는 턴에 닿으면 이름만으로 그 레인에 일반 입력을 열어 버리기 때문이다.
- **9.** 대조와 쓰기 사이를 벌리지 않는다 — 데스크는 자기가 열린 턴의 접수 번호를 들고, 대상이 넘어간 전달을 쓰기와 같은 락 안에서 거부한다. 턴이 넘어가면 앞 턴의 전달 기록을 물려주지 않는다.
- **10.** 답의 `status` 는 전달이 어떻게 됐는가이고, `target`(`ticket`·`epoch`·`seq`·`state`·`end_status`)은 그 요청이 어디에 있는가다 — 끝났는지는 `target.state`·`target.end_status` 만 말한다. 같은 전달을 다시 보내면 첫 결과를 `replayed` 로 되돌려 주고 턴에 두 번 닿지 않는다. 다른 문구는 다른 메시지다.
- **11.** 스냅샷·파드 없는 세션에 대상을 지목한 전달은 중계 없이 `unknown_run` 이다. 접수 번호는 세션 이름을 담지 않으므로 다른 세션의 번호는 그 파드의 `epoch`(프로세스마다 다른 `agentEpoch`)와 어긋나 `unknown_run` 이 된다. 한 파드의 두 레인은 한 프로세스라 `agentEpoch` 는 같지만, 접수 번호 공간은 레인마다 따로다 — 두 레인이 1부터 같은 번호를 동시에 쓴다.
- **12.** **레인 지목**: 접수 장부는 레인의 것이라 같은 접수 번호 문자열이 양쪽 레인의 턴을 가리킬 수 있다. 전달은 읽기와 같은 어휘·같은 기본값으로 `lane`(`parent`|`monitor`, 생략은 부모)을 실을 수 있고, control plane 은 그 레인의 `/steer` 로 보낸다. 레인을 실은 전달은 대상(접수 번호)도 실어야 한다(8번). 레인을 싣지 않은 전달은 본문도 경로도 전과 같다. 철자가 틀린 레인은 기본값으로 떨어지지 않고 `ErrInvalidInput`, 대화가 하나뿐인 세션에 모니터 레인을 지목하면 `ErrLanesUnsupported` 다. 레인은 그 세션 안의 이름일 뿐 새 엔드포인트·새 권한·다른 세션을 겨눌 인자는 없다.
- **13.** 턴 취소·세션 kill·광범위 취소·대기 중인 요청의 자동 삭제는 없다. 고르지 않은 요청과 큐에서 기다리는 요청은 손대지 않는다 — 협조적 전달 하나이고, 멈출지는 그 턴이 정한다.

- **검증 방법**: 러너 단위 테스트(가짜 app server)로 ① 도는 턴에 `turn/steer` 가 `expectedTurnId`·프롬프트 ID 와 함께 가고 답이 `applied` 이며 `turn/start` 는 여전히 한 번뿐인지, ② codex 가 거부하면 그 사유가 `rejected` 로 그대로 오는지, ③ 턴이 시작하지 못하면 `no turn is running` 으로 거부되고 `turn/steer` 를 부르지 않는지. 에이전트 단위 테스트로 ④ 전달이 러너 stdin 에 한 줄로 나가고 러너의 응답이 요청의 결과로 돌아오는지, ⑤ 거부 사유가 보존되는지, ⑥ 턴이 없거나 빈·과대 텍스트면 러너에 닿지 않는지, ⑦ 턴이 끝나면 기다리던 전달이 거부로 풀리는지, ⑧ 두 메시지의 응답이 ID 로 각자에게 가는지, ⑨ 응답 줄이 세션 출력에 쓰이지 않는지. control plane API 테스트로 ⑩ 적용이 200 이고 파드에 그 문구가 그대로 닿는지, ⑪ 거부가 409 + 사유인지, ⑫ 다른 타입이 422 · 빈 텍스트가 400 · 없는 세션이 404 인지. 대상 지목은 에이전트 단위 테스트로 ⑬ 같은 FIFO 끝에 넣은 일반 요청이 도는 턴이 끝날 때까지 `queued` 에 머무는 반면 같은 문구를 접수 번호로 지목한 전달은 도는 턴에 그 자리에서 닿고 기다리던 요청은 제 차례에 도는지, ⑭ 두 대상이 각자 요청을 돌릴 때 지목한 쪽만 전달받는지, ⑮ 끝난 턴 · 큐에 있는 요청 · 낸 적 없는 번호 · 다른 런의 번호 · 어긋난 `seq` 가 각자 이름으로 거부되고 러너에 닿지 않는지, ⑯ 읽을 수 없는 접수 번호는 400 인지, ⑰ 같은 전달을 다시 보내면 `replayed` 로 돌아오고 턴에 한 번만 닿으며 어떤 전달도 큐에 요청을 만들지 않는지, ⑱ 데스크가 자기 턴의 접수 번호에 묶여 턴이 넘어가면 거부하고 앞 턴의 전달 기록을 물려주지 않는지, ⑲ 에이전트 `/steer` 가 200 에 `target`(=`running`, 끝 상태 없음) · 409 에 그 요청의 상태를 싣는지. control plane API 테스트로 ⑳ 접수 번호·`seq` 가 파드까지 그대로 가고 답이 그 요청을 이름으로 되돌려 주는지, ㉑ 도는 턴이 아닌 대상이 409 + 상태인지, ㉒ 스냅샷·파드 없는 세션이 중계 없이 `unknown_run` 인지, ㉓ 접수 번호 없는 `seq` 가 400 인지. 실 모델 왕복은 실 ChatGPT 로그인이 필요해 e2e 로 돌리지 않는다.

### AC-J10 완료 조건

> AC-J10: 플랫폼 도구 — 작업 세션의 승인·GitHub 토큰과 PocketAide 채팅 상태를 K3s MCP 없이 다룬다

- **1.** 도구는 다섯이다 — `session_tool_approvals`·`session_tool_approval_decide`·`session_github_credentials_install`·`pocket_aide_chat_presence_get`·`pocket_aide_chat_diagnostics_get`. 두 레인과 모니터의 두 러너가 같은 `platform` 서버로 부른다.
- **2.** 사이드카가 `/platform-tools/mcp` 에서 서빙하고, 주 컨테이너는 그 loopback 주소(`PLATFORM_TOOLS_MCP_URL`)만 받는다. `codex-manager` 만 받는다.
- **3.** 토큰은 사이드카에만 마운트되는 projected ServiceAccount 토큰 둘이다 — control plane 용(audience `session-platform`)과 PocketAide 용(audience `pocket-aide`). 요청마다 파일에서 다시 읽는다.
- **4.** control plane 주소가 없으면 `session_*` 셋이, PocketAide 주소가 없으면 `pocket_aide_*` 둘이 목록에 없고 부를 수도 없다. 주소는 있는데 토큰 파일이 없으면 사이드카가 기동을 거부하고, 토큰을 읽지 못하면 요청을 보내지 않는다 — 토큰 없는 요청은 control plane 에서 운영자다.
- **5.** 결정은 `approvalId`·`argsHash`·`epoch` 셋을 모두 요구하고, 하나라도 없으면 보내지 않는다.
- **6.** 설치는 동결된(`snapshot`) 세션을 되살리지 않고 거부한다. 결과에 토큰이 없다.
- **7.** 없는 대상(404)·어긋난 결정(409)·잘못된 인자(400·422)·거부된 신원(401·403)·그 밖의 실패가 서로 다르게 읽힌다.
- **8.** `last_seen_at: null`(PocketAide 가 화면을 본 적 없음)은 `null` 그대로 나온다. 진단은 정해진 필드만 넘기고 모르는 필드는 버린다. 두 도구는 인자를 받지 않는다.

- **검증 방법**: `data-plane/cmd/agent/platform_tools_mcp_test.go` 가 가짜 control plane·PocketAide 로 1·4~8번을, `control-plane/test/codex_orchestrator_test.go` 의 `TestCodexManager_PlatformToolsTokensStayInSidecar` 가 2·3번의 파드 모양을 확인한다. 모니터 러너의 등록은 `data-plane/claude-runner/monitor.test.mjs` 가 확인한다.
