# 2026-12-12 data-plane 단일 파일 표면 — 주석 필요성 판정

- 판정일: 2026-12-12
- 범위: `data-plane/` 단일 파일 표면 14개 파일 — 원장 L 표 14행(`claude-runner/runner.mjs` · `claude-runner/runner.test.mjs` · `agent_cli.go` · `auth_slot_lane_test.go` · `claude_run_deadline_test.go` · `codex_plugin_refresh_lanes_test.go` · `credential_proxy_failure_test.go` · `github_credentials_mcp.go` · `github_credentials_mcp_test.go` · `github_credentials_route.go` · `k3s_mcp_tool_deny.go` · `k3s_mcp_tool_deny_test.go` · `main_subcommand_test.go` · `manager_lane_test.go`).
- 판정량: **384줄 판정 — 제거 8 · 유지 376.**
- 기준: `docs/comment-policy/README.md` 「판정 기준」 — 필요성 시험(「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」).

## 걷은 것 — 8줄

| 파일 | 걷은 주석 | 이미 말하는 곳 |
| --- | --- | --- |
| `data-plane/cmd/agent/agent_cli.go` | `workloadName` 인터페이스 메서드의 doc 1줄 — 「에이전트가 `/healthz` 에 보고하는 워크로드 이름」 | `/healthz` 응답을 채우는 코드가 워크로드 이름 필드를 그대로 보낸다 |
| `data-plane/cmd/agent/agent_cli.go` | `ensureHome` 인터페이스 메서드의 doc 2줄 — 「플랫폼이 관리하는 HOME 부분을 설치·정규화, 부팅 때와 복원 직후」 | `ensureHome` 호출 지점(부팅·복원 경로)이 언제 불리는지 말한다 |
| `data-plane/cmd/agent/agent_cli.go` | `asksQuestions` 메서드의 doc 1줄 — 「러너가 질식을 중계할 곳이 있으면 참」 | 메서드 본문이 `c.agentURL != ""` 를 그대로 검사한다 |
| `data-plane/cmd/agent/github_credentials_mcp.go` | `runGitHubCredentialsMCP` 의 doc 2줄 — 「`github-credentials-mcp --k3s-mcp-url <u> [--home <dir>]` 인자를 파싱하고 stdin 이 닫힐 때까지 서비스한다」 | 플래그 파싱 코드와 서비스 루프가 같은 것을 말한다 |
| `data-plane/cmd/agent/github_credentials_mcp.go` | `githubCredentialsResult` 타입의 doc 2줄 — 「이 도구가 돌려주는 것(발급된 토큰의 메타데이터와 이제 있는 위치)」 | 구조체 필드가 같은 것을 말한다 |

모두 **선언 재진술** — 남은 코드·구조체 필드가 이미 같은 내용을 말한다. 「더 나은 자리가 있으면 옮긴다」로 옮길 지식은 이 범위에 없었다(옮길 대상이 없으면 옮기지 않는다).

## 유지 목록 — 376줄

남긴 주석을 **같은 사유를 공유하는 묶음**으로 묶어, 묶음마다 필요 사유 한 문장.

### `data-plane/claude-runner/runner.mjs` — 34줄

- 「claude-runner: one Claude Agent SDK turn per invocation, for the claude-code workload …」 — 이 러너가 무엇을 하는지 — 호출 형태가 다른 워크로드와 섞이지 않게 하는 계약.
- 「claude-runner [--model <model|platform-default>] [--effort <effort>] …」 — CLI 인자 형태 — 실행 형태가 SDK 호출 하나라는 것을 인자로 알린다.
- 「in the session workspace with HOME set to the session HOME …」 — 어디서 어느 HOME에서 도는지 — 격리된 HOME이 없으면 토큰·자격 증명이 섞인다.
- 「Every SDK message is one line … the runner's own messages are {"type":"session_platform.notice","text":…} lines.」 — 출력 줄 규약 — 스트림 파서가 줄 형식으로 약속한다.
- 「The turn's input stays open while background tasks it started are running (TurnInput) …」 — 배경 작업 대기가 턴 안에서 끝나는 이유 — 턴이 닫히면 미완 작업이 끊긴다.
- 「With --questions-url, an AskUserQuestion waits inside the turn for a person's answer through the agent (askPerson) …」 — 질문 대기 경로 — 질문의 답이 턴 안에서 사람에게 오는 계약.
- 「With --approvals-url, every call the platform's policy would allow waits for the session owner's decision …」 — 승인 대기 경로 — 정책이 허용한 호출의 결정 주체가 사람이라는 사실.
- 「transcriptExists asks the SDK whether the recorded conversation is still on disk …」 — 조회가 실패해도 resume을 시도하는 이유 — SDK 조회 실패가 대답과 다르고, CLI가 정본을 말한다.
- 「checkCli is the image build's guard: the SDK drives the installed CLI over a private protocol …」 — CLI 버전 대조가 필요한 이유 — SDK와 CLI의 릴리스가 다르면 그 프로토콜이 어긋난다.
- 「A turn that asked for the owner's decision gets one hook, and that hook only ever says "ask" …」 — 훅이 "ask" 하나만 말하는 이유 — 훅이 스스로 허용·거부하면 정책 판단을 가로챈다.
- 「the settings' own deny rules are untouched: with a matching deny rule the call was refused before the hook ran at all (2026-11-16 실측, scripts/experiments/pretooluse-probe).」 — 거부 규칙이 훅보다 앞서는 이유 — 실측으로 확인된 순서라 코드만으로는 알 수 없다.
- 「Recorded as soon as the CLI reports it, so a turn that fails later still leaves the conversation it did create for the next resume.」 — 대화 기록 시점 — 늦게 기록하면 실패한 턴의 대화가 남지 않는다.

### `data-plane/claude-runner/runner.test.mjs` — 33줄

- 「The permission mode is the runner's own (always auto), not a flag.」 — 권한 모드가 플래그가 아닌 이유 — 플래그로 열면 정책 경로가 둘이 된다.
- 「The GitHub credentials server gets its tokens only through the sidecar.」 — 자격 증명이 사이드카 경유인 이유 — 토큰을 러너가 직접 잡지 않는다는 계약.
- 「An archive from before the SDK runner has no record: keep --continue's behaviour.」 — 옛 기록이 없는 아카이브의 처리 — 마이그레이션 경로의 분기 이유.
- 「Without the sidecar there is nothing to ask for a token.」 — 사이드카가 없을 때의 결과 — 토큰 경로가 통째로 사라지는 것을 시험한다.
- 「The platform's K3s MCP, when this turn registered it (AC-E6).」 — 등록한 K3s MCP만 심어지는 이유 — 세션이 고른 서버만 심는 계약.
- 「A server a cloned repository's .mcp.json brings is not the session's.」 — 복제 저장소의 서버가 제외되는 이유 — 신뢰 경계가 세션의 선택이다.
- 「A plugin the session did not choose is not the session's either.」 — 선택하지 않은 플러그인의 제외 — 같은 신뢰 경계 규칙.
- 「Without a sidecar token the turn registered no K3s MCP to allow.」 — 토큰이 없을 때 허용 목록이 비는 이유 — 심어진 서버가 없기 때문이다.
- 「AC-A5: a denial reports what happened; it does not steer the model.」 — 거절이 모델을 돌리지 않는 이유 — 거절의 역할이 보고다.
- 「A clock the test advances by hand, so TurnInput's waits run instantly.」 — 시험용 시계 — 대기를 실제로 기다리지 않고 검증하는 방법.
- 「askPerson's agent, in memory: POST /questions/ask opens, GET polls, DELETE gives up.」 — 질문 경로의 계약 — 어떤 호출이 무엇을 하는지 코드에 없다.
- 「Only the shape the agent takes goes over; previews stay with the model.」 — 미리보기가 넘어가지 않는 이유 — 미리보기는 모델이 만든 원본이다.
- 「A policy denial stays a denial even in a turn that can ask the owner.」 — 승인 가능 턴에서도 거절이 그대로인 이유 — 정책 거절과 사람 결정은 다른 층위다.
- 「What the policy allows is what the owner decides.」 — 결정 대상이 정책 허용분인 이유 — 승인 훅이 넘기는 범위를 정한다.
- 「A turn that did not ask for approvals behaves exactly as before.」 — 승인 미요청 턴의 불변 — 훅 부재가 기존 동작을 바꾸지 않아야 한다.
- 「A question is a question in either turn, and a denial without a desk.」 — 질문 경로가 턴 종류와 무관한 이유 — 질문과 거절이 같은 계약에 묶여 있다.
- 「Anything else about the call is another call.」 — 승인 도구 외 호출의 처리 — 승인 판단이 다른 호출에 새지 않는다.
- 「Nested keys are ordered too, and a missing input is not an error.」 — 중첩 키 정렬과 없는 입력 — 승인 조건 비교의 결정적 규칙.
- 「askApproval's agent, in memory: POST /approvals/ask opens (or joins, for a redelivered requestId) …」 — 승인 경로의 계약 — 재전송이 합류하는 규칙.
- 「The same control request joins the request already waiting.」 — 같은 요청이 합류하는 이유 — 승인 요청이 둘이 되지 않는다.
- 「Both asks are answered with the same request id, so one decision serves the redelivery too …」 — 재전송이 같은 결정을 받는 이유 — 멱등 승인 경로의 성질.
- 「AC-E2 「턴 중 도구 승인」의 훅: 이 훅이 말할 수 있는 것은 "ask" 하나뿐이다.」 — 훅이 낼 수 있는 답이 하나인 이유 — 승인 판단은 다른 층위에서 한다.
- 「정책이 허용하는 호출만 사람에게 간다.」 — 사람이 보는 호출의 범위 — 정책 필터 뒤에 오는 대상.
- 「정책이 거부하는 것과 정책이 스스로 정하는 것은 훅이 건드리지 않는다 …」 — 훅이 거부 경로를 건드리지 않는 이유 — 기존 거부 경로가 정본이다.
- 「승인을 고르지 않은 턴에서는 어떤 도구도 훅의 몫이 아니다.」 — 훅이 붙지 않는 턴 — 훅 부착 조건.
- 「이 훅이 "allow" 나 "deny" 를 내놓는 입력은 없다 …」 — 훅 입력에 허용·거부가 없다는 사실 — 설정의 deny 규칙과 decideTool 경로가 그 일을 한다.
- 「훅은 승인을 고른 턴에만 붙는다 — 다른 턴의 SDK 옵션은 이전과 한 자도 같다.」 — 훅 부착의 범위 — 다른 워크로드의 SDK 옵션을 바꾸지 않는다.

### `data-plane/cmd/agent/agent_cli.go` — 30줄

- 「agentCLI is everything that differs between the one-shot agent CLIs … The execution model around it … is shared and stays in claude.go (AC-E2~E5).」 — 인터페이스가 담는 범위와 경계 — 무엇을 여기 두고 무엇을 공유 파일에 두는지.
- 「A CLI only decides how it is invoked, how its stdout becomes user-facing text, what the platform installs into its HOME, and what a valid archived state looks like.」 — 워크로드별 차이의 목록 — 무엇을 바꿀 수 있는지의 경계.
- 「argv builds one invocation. resume follows AC-E4: true only after the first successful run, so a failed first run never claims a conversation.」 — resume 플래그의 조건 — 실패한 첫 실행이 대화를 주장하지 않게 한다.
- 「newProjector wraps the run's stdout. Closing it flushes any partial line.」 — 닫을 때 부분 줄을 내보내는 이유 — 마지막 줄이 유실되지 않게 한다.
- 「claudeCLI is what claude-code runs: claude-runner … It is the default when a config names no CLI.」 — 기본 CLI가 claude-runner인 이유 — 설정이 CLI를 가리키지 않을 때의 약속.
- 「effort is the session's effort (AC-E8); empty leaves the CLI default.」 — 추론 수준이 빈 값일 때의 동작 — 플랫폼이 임의 값을 넣지 않는다.
- 「platform is the K3s MCP proxy sidecar's offer (AC-E6); nil runs with neither the K3s MCP nor plugins.」 — 플랫폼 제공이 없을 때의 구성 — 심어지는 서버와 플러그인이 함께 사라진다.
- 「agentURL is this agent on loopback, where the runner relays an AskUserQuestion to a person and puts a tool call to the session owner (AC-E2); empty denies the question and leaves the policy to decide the call on its own.」 — 빈 agentURL의 의미 — 질문은 거절되고 정책 판단만 남는다.
- 「agentBinary is this binary, which the runner registers as the GitHub credentials MCP next to the K3s MCP (AC-E9); empty leaves it out.」 — 바이너리가 없을 때의 구성 — GitHub 자격 증명 서버가 심어지지 않는다.
- 「argvWithToolApprovals builds the invocation for a write that asked for the owner's decision. … the permission mode stays the runner's own auto.」 — 승인 요청 시에도 권한 모드가 그대로인 이유 — 권한 모드는 러너 소유다.
- 「relaysToolApprovals is true when the runner has somewhere to put a tool call to the session owner — the same loopback agent that takes its questions.」 — 질문과 승인이 같은 루백 에이전트를 쓰는 이유 — 중계 지점이 하나다.
- 「ensureHome installs what the sidecar seeded, once per pod, and enables the selected plugins it could install.」 — HOME 설치가 한 번뿐인 이유 — 부팅 시점에만 사이드카 씨앗을 심는다.

### `data-plane/cmd/agent/auth_slot_lane_test.go` — 32줄

- 「The slot a manager's two lanes share (AC-N11). The login is one file, and the lanes take turns at the same time …」 — 두 레인이 로그인 파일 하나를 공유하는 사실 — 공유의 원인이 곧 위험의 원인이다.
- 「TestAuthSlotKeepsTurnStatePerHome …」 — 한 `placed` 플래그를 두 HOME이 공유하면 무엇이 틀리는지 — 공유 플래그가 다른 레인의 로그아웃을 결정하는 반례.
- 「Only the parent lane pulls. The monitor lane has not looked yet, so its empty HOME is "has not started a turn", not "logged out".」 — 빈 HOME의 두 해석 — 「아직 안 돌았음」과 「로그아웃됨」이 갈리는 지점.
- 「Now the monitor lane pulls, then its CLI logs out. That one is a real logout, and the slot follows it.」 — 실제 로그아웃의 판정 — 실제 로그아웃만 슬롯을 비운다.
- 「TestAuthSlotRefusesTheSlowerLanesStaleCopy is the compare-and-swap between the lanes …」 — 두 레인 사이의 CAS — 느린 레인이 빠른 레인의 갱신을 되돌리는 것을 막는다.
- 「Both lanes start a turn from token-1.」 — 출발 상태 — 교체 전후를 비교하려면 출발 값이 있어야 한다.
- 「The monitor lane's CLI refreshes the login and its copy lands first.」 — 갱신이 먼저 도착하는 순서 — CAS가 막는 상황이 만들어진다.
- 「The parent lane's turn ends holding the login it started from. Copying it back would undo the refresh, so it is refused …」 — 되돌림이 거부되는 이유 — 갱신 이전 사본을 되쓰면 새 토큰이 사라진다.
- 「and refused as "the slot moved on", not as a failure to retry, because retrying is exactly what must not happen.」 — 거절의 종류를 나눈 이유 — 재시도가 오해를 부른다.
- 「Refused that way, it must not be queued for a retry either.」 — 재시도 큐에 넣지 않는 이유 — 재시도가 오해를 부른다.
- 「The lane that is behind adopts the newer file on its next pull, and from then on its own copies land again.」 — 뒤처진 레인의 회복 — 거절이 일시적이지 않다.
- 「TestAuthSlotUnchangedCopyIsNotAConflict … must stay silent rather than reading as the other lane having moved the slot.」 — 같은 내용을 되쓰는 것이 충돌이 아닌 이유 — 충돌로 읽히면 정상 경로가 막힌다.
- 「TestAuthSlotLanesShareOneObject is why the pair is one pod: both lanes go through one process's lock …」 — 두 레인이 한 프로세스 오브젝트를 쓰는 이유 — 네트워크 파일시스템에서 두 이름 변경 경합이 없게 한다.
- 「And the two lanes are two HOMEs on it, each with its own turn state.」 — 공유 오브젝트 위의 HOME 분리 — 공유와 분리가 동시에 성립하는 지점.

### `data-plane/cmd/agent/claude_run_deadline_test.go` — 27줄

- 「runDeadline is what one turn's context says about when the platform will cut the turn off. …」 — 마감 시각을 읽는 이유 — 시간 제한이 걸린 턴과 걸리지 않은 턴을 구분한다.
- 「without waiting out either span」 — 기다리지 않고 구분하는 방법 — 시험이 실제로 오래 걸리지 않는다.
- 「deadlineRecordingRunner reports each turn's deadline and then blocks until the test releases it or the turn's context is cancelled.」 — 기록 러너의 계약 — 시험이 통제할 수 있어야 한다.
- 「AC-E2: a turn the pod did not put a deadline on carries none. …」 — 마감 없는 턴의 표현 — 무한 대기가 아니라 부재로 표현된다.
- 「a context with no deadline has no such hour to reach, whatever the clock says.」 — 마감 부재의 결과 — 시계 값과 무관하게 동작한다.
- 「The turn still ends the moment its own work does, and it ends as a success — a deadline-free turn is not an unfinishable one.」 — 마감 없는 턴의 종료 — 무한 등회가 아니다.
- 「AC-E2: the shared reader every turn-running workload … uses for the optional deadline.」 — 공용 읽기의 위치 — 모든 워크로드가 같은 규칙을 쓴다.
- 「Unset means none; a set value is honoured as given; a value that is not a positive duration fails the boot rather than quietly installing a cap.」 — 잘못된 값의 처리 — 조용히 상한을 설치하지 않는다.
- 「AC-E2: a deadline the pod did configure is still a deadline, and the turn it cuts off is still reported as a timeout.」 — 설정된 마감을 지키는 이유 — 종료 상태가 정책의 결과다.
- 「This is the policy the default used to carry, so a run under it is what a turn would have met at the old cap.」 — 옛 기본값과의 대응 — 과거 정책과의 연속성.
- 「AC-E2/AC-E3: shutdown is what ends a deadline-free turn that is still working — at once, with the turn closed as cancelled rather than left open.」 — 종료가 마감 없는 턴을 끝내는 방법 — 열린 채 남지 않는다.
- 「Without a deadline there is no backstop behind this path, so it is the one that has to hold.」 — 종료 경로가 버텨야 하는 이유 — 뒤에 다른 안전망이 없다.
- 「Read the recorded transcript rather than /read: a shut-down workload refuses reads (503) …」 — 기록을 읽는 이유 — 종료 중에는 읽기가 거절된다.

### `data-plane/cmd/agent/codex_plugin_refresh_lanes_test.go` — 61줄

- 「The shape this file is about, taken from the field: plugin-marketplace #169 merged as 9e03db50da8c …」 — 문제가 필드에서 온 사실 — 재현 기준이 되는 실제 사례.
- 「A refresh that reports a revision the pod does not wholly hold is the defect; these tests read each lane's own installed files to tell.」 — 판정 기준 — 보고된 리비전과 실제로 들고 있는 파일이 달라야 한다.
- 「monitoringSeed is the monitoring skill at one revision: the rule body, and the reference file that only exists from #169 onwards.」 — 씨앗의 구성 — 리비전별 차이를 만든다.
- 「laneRefreshPair is a manager pod running both lanes, each with its own HOME and its own codex CLI onto one sidecar — the shape a refresh has to cross.」 — 시험의 배치 — 갱신이 건너야 하는 모양.
- 「seedBothLanes installs a revision the way a boot does, so a later refresh has something to change rather than everything to add.」 — 부팅처럼 씨앗을 심는 이유 — 갱신이 추가가 아니라 변경이 되게 한다.
- 「installed reads one lane's own installed file, which is the only evidence that lane holds a revision. The reported names are the claim; this is the fact.」 — 설치 파일을 읽는 이유 — 보고 이름이 아니라 사실이 증거다.
- 「One refresh leaves the parent and its running monitor on the same revision — the same clone, installed into each lane's own HOME.」 — 한 번의 갱신이 만들어야 할 상태 — 두 레인의 리비전이 같아야 한다.
- 「This is the test that fails on the behaviour #169 ran into: the monitor kept the old rule body and never received workload-pods.md.」 — 어떤 실패를 잡는 시험인지 — 실제 사례의 재현.
- 「Both lanes start where the boot left them: the old body, no new file.」 — 출발 상태 — 갱신 전 상태를 고정한다.
- 「The marketplace moves, as #169 did.」 — 마켓플레이스 변화 — 갱신의 트리거를 흉내 낸다.
- 「The fact first: each lane's own installed files. This is what #169 found to be wrong while the answer looked right, so it is asserted before anything the refresh says about itself.」 — 사실을 먼저 단언하는 이유 — 자기 보고가 그럴듯해질 때를 대비한다.
- 「Then the claim, which has to name both lanes and the one revision.」 — 보고의 형태 — 두 레인과 하나의 리비전을 함께 이름한다.
- 「One clone, not one per lane: two clones could straddle a marketplace push and leave the lanes at two revisions that each looked successful.」 — 클론을 하나만 쓰는 이유 — 마켓플레이스 전이 중간에서 갈라지는 것을 막는다.
- 「The monitor lane refreshes from its own running turn. Addressed at the pod, its refresh_skills asks the parent's gate — refused whenever the person's chat is idle, which is most of the time a monitor round runs.」 — 모니터 레인의 갱신 경로 — 부모 게이트가 사람 채팅이 비면 막는다.
- 「A turn on the monitor only; the person's chat is idle.」 — 시험 상태 — 막힘이 재현되는 조건.
- 「The pod's address is the parent's gate, and the parent has no turn.」 — 부모에 턴이 없는 상태 — 게이트가 막는 이유.
- 「The lane that asked is named first, and it is the monitor.」 — 어느 레인이 요청했는지 — 두 레인 구분이 응답 순서로 드러난다.
- 「Its one refresh per turn is its own, and it does not spend the parent's.」 — 턴당 한 번의 갱신 — 다른 레인의 몫을 쓰지 않는다.
- 「The line about the monitor's files waits for the monitor's turn to end, because a platform line inside a turn's output reads as the model's own.」 — 통지가 턴 끝에 오는 이유 — 턴 출력 안의 줄은 모델의 말로 읽힌다.
- 「The person's chat is told too, and told about its own files: the parent's installed skills changed under a conversation that may have read them already …」 — 사람에게 알려야 하는 이유 — 이미 읽었을 수 있는 대화 아래에서 파일이 바뀌었다.
- 「What it is not told is anything about the monitor's round.」 — 알려주지 않는 것 — 모니터 라운드의 내부까지 노출하지 않는다.
- 「The monitor lane's skills MCP has to be pointed at the lane's own route, or the fix above is unreachable from the thing that actually calls it.」 — skills MCP 주소 — 실제로 호출하는 쪽에서 닿아야 한다.
- 「Restore mode: a boot would wait out codexSidecarWait for the absent proxy.」 — 복원 모드의 기다림 — 부팅이 프록시 부재를 기다리는 경로.
- 「A peer lane that cannot take the seed is reported as that, not folded into a success. The asking lane's own refresh still stands: its files did change.」 — 실패를 성공에 섞지 않는 이유 — 자기 레인의 갱신 결과는 따로 본다.
- 「The monitor's skills directory is replaced by a file, so its sync fails where the parent's succeeds.」 — 실패 재현의 방법 — 한쪽만 실패하는 조건을 만든다.
- 「The parent's own files did change, so the top-level answer is not a lie either way round — which is exactly why the lanes have to be separate.」 — 상위 응답이 거짓말이 아닌 이유 — 레인 분리가 요구되는 근거.
- 「What the model is told names the lane and says not to trust it as current.」 — 모델에게 알려 주는 문장의 조건 — 어느 레인의 무엇인지 말해야 한다.
- 「A lane awaiting its restore is skipped rather than failed: its restore installs the marketplace itself, so it is a lane that will catch up.」 — 복원 대기 레인을 건너뛰는 이유 — 스스로 따라잡는 레인이다.
- 「A restart is how it catches up: the lane boots and seeds its own HOME from the marketplace as it is then (ensureHome), with no refresh involved.」 — 따라잡는 방법 — 재시작 경로.
- 「A pod with one conversation answers exactly as it did before lanes existed: no lane list, and the top-level fields are the whole of it.」 — 레인이 없을 때의 응답 — 이전과 같은 답을 준다.
- 「Its one notice says nothing about a lane it does not have.」 — 없는 레인을 언급하지 않는 이유 — 없는 것을 알려주지 않는다.
- 「The monitor lane's own routes stay what they were otherwise: a pod-level path under /monitor is still refused by name rather than answered from the monitor's conversation.」 — 모니터 전용 경로의 거절 — 이름으로 거절한다.

### `data-plane/cmd/agent/credential_proxy_failure_test.go` — 6줄

- 「An intermediate proxy that times a silent request out closes the connection without an HTTP response. … not as a generic "unavailable" that looks like a credential or upstream outage.」 — 닫힌 연결과 5xx의 구분 — 원인이 다른 오류를 같은 코드로 내면 원인 파악이 불가능해진다.
- 「Nothing listening at the upstream is a connect failure, and says so.」 — 접속 실패의 구분 — 연결 단계의 실패는 다른 원이다.
- 「A transport deadline is a timeout: 504, not 502.」 — 전송 마감과 게이트웨이 오류의 구분 — 504와 502는 원인이 다르다.

### `data-plane/cmd/agent/github_credentials_mcp.go` — 60줄

- 「The GitHub credentials MCP (docs/prd/claude-code-workload.md AC-E9, docs/prd/codex-task-workload.md AC-M5) …」 — 이 서버가 존재하는 이유 — 토큰이 대화·출력·텔레메트리에 남던 문제.
- 「The token then sat in the conversation, the session output and the telemetry.」 — 토큰이 새던 자리 — 그 세 곳을 피하는 것이 설계 목표다.
- 「The tool result carries what was issued — expiry, repositories, permissions — and the files written, never the token.」 — 결과가 담는 것과 담지 않는 것 — 토큰은 파일로만 나간다.
- 「The arguments are the K3s MCP's, passed through unchanged (2026-12-09 user decision) …」 — 인자를 그대로 넘기는 이유 — 사람의 결정으로 정해진 계약이다.
- 「githubCredentialsServerName is the name both CLIs register the server under, so the tool is mcp__github__github_credentials_install in either.」 — 서버 이름을 하나로 두는 이유 — 어느 CLI에서든 같은 도구 이름이 된다.
- 「githubCredentialsCallTimeout matches the K3s MCP tool timeout codex gives the K3s server itself: the K3s MCP may hold a call for its own approval.」 — 시간 제한을 맞추는 이유 — K3s MCP가 자체 승인 대기 중에 잡고 있을 수 있다.
- 「githubTokenPattern covers every GitHub token prefix (ghp_, gho_, ghu_, ghs_, ghr_, github_pat_).」 — 토큰 접두사 목록 — 새 접두사도 걸린다.
- 「Anything from upstream that reaches the tool result is scrubbed with it, so an error text that echoed a token cannot carry it out.」 — 업스트림 응답을 닦는 이유 — 오류 문구가 토큰을 그대로 새지 않게 한다.
- 「git runs `git config`; a field so tests can stand in for it.」 — git 실행을 필드로 둔 이유 — 시험이 대신 설 수 있다.
- 「The sidecar is on loopback; no ambient proxy may carry the call away.」 — 루백 고정 — 환경 프록시가 호출을 가로챌 수 없다.
- 「validateLoopbackMCPURL accepts the sidecar's MCP endpoint only: plain http to a loopback IP on the K3s MCP proxy port, any path.」 — 주소 검증의 조건 — 허용되는 엔드포인트가 정해져 있다.
- 「errGitHubCredentialsUnavailable: no K3s MCP to ask — the sidecar holds no token or cannot be reached.」 — 「없음」이 뜻하는 두 경우 — 토큰 부재와 접근 실패가 같은 분류다.
- 「errGitHubCredentialsIssue: the K3s MCP was reached and did not issue.」 — 발급 실패의 구분 — 도달했으나 발급이 안 됐다.
- 「installGitHubCredentials is the whole install … Both the in-session stdio server (AC-E9) and the agent route another session calls through the control plane (AC-E10) run it, so the token is issued and written in the pod that uses it and never leaves that pod.」 — 설치가 pod 안에서 끝나는 이유 — 토큰이 그 pod를 벗어나지 않는다.
- 「issueGitHubToken calls github_app_installation_token on the sidecar. The sidecar adds the K3s MCP bearer; this process never holds it.」 — 베어러를 이 프로세스가 갖지 않는 이유 — 권한 토큰의 보관 위치.
- 「The sidecar's own answer when it holds no token (k3s_mcp_proxy.go).」 — 사이드카가 토큰이 없을 때의 답 — 그 답을 그대로 쓴다.
- 「lastSSEData is the last data payload of an event stream: a Streamable HTTP server may answer a single call as a one-event stream.」 — SSE 한 이벤트 해석 — 단일 호출이 한 이벤트 스트림으로 올 수 있다.
- 「The token goes into a URL userinfo and a YAML scalar: anything outside the token alphabet would change what those files mean.」 — 토큰 알파벳 검사 — 파일 형식이 깨지는 것을 막는다.
- 「installGitHubToken writes the token into git's and gh's files under home and returns the paths it wrote, relative to home with a leading ~/..」 — 반환 경로 형태 — 상대 경로로 알려준다.
- 「Scoped to github.com so a helper the person set for other hosts keeps working, and replace-all so repeated calls leave one entry.」 — github.com 한정과 교체 — 사람이 만든 다른 호스트 설정을 지우지 않는다.
- 「Without config.yml's version gh migrates hosts.yml to its multi-account layout on first run, and that migration looks the user up — which an installation token cannot do, so every gh command would fail.」 — version 키가 필요한 이유 — 없으면 gh가 사용자 조회를 시도한다.
- 「replaceFileAtomic replaces path with data. The rename replaces a symlink at path instead of writing through it.」 — 원자 교체 — 심볼릭 링크를 따라 쓰지 않는다.
- 「mergeGitCredentials keeps every line for another host and puts this token's line in place of any github.com line.」 — 병합 규칙 — 다른 호스트 줄을 지우지 않는다.
- 「mergeGHHosts replaces the github.com block of gh's hosts.yml and keeps every other top-level host block as it was.」 — gh 호스트 블록 병합 — 상위 블록을 건드리지 않는다.
- 「markGHConfigMigrated adds a top-level `version: "1"` to gh's config.yml when it has none. A version that is already there is left alone.」 — version 추가 규칙 — 이미 있으면 건드리지 않는다.

### `data-plane/cmd/agent/github_credentials_mcp_test.go` — 15줄

- 「fakeK3sGitHubMCP answers github_app_installation_token the way the K3s MCP does, and records the arguments it was sent.」 — 가짜 서버의 계약 — 인자가 그대로 전달됐는지 확인하기 위함.
- 「AC-E9/AC-M5: the token reaches git's and gh's files, the arguments reach the K3s MCP unchanged, and the tool result names the files but not the token.」 — 검사하는 세 가지 — 파일·인자·결과에서 토큰이 빠진다.
- 「A repeat keeps other hosts' entries and leaves one github.com entry.」 — 재실행 결과 — 중복 항목이 남지 않는다.
- 「gh's own settings survive; a version already there is not touched.」 — gh 설정 보존 — 사용자 설정을 덮지 않는다.
- 「A refusal comes back as a tool error, scrubbed of anything token-shaped, and nothing is written.」 — 거절의 형태 — 오류로 돌아오고 아무것도 쓰지 않는다.
- 「The real git writes the scoped helper into the given HOME's .gitconfig, and a repeat leaves one entry.」 — 실제 git을 쓰는 이유 — 설정 파일의 실제 형태를 확인한다.
- 「AC-E9: the runner gets the agent binary only next to the K3s MCP.」 — 바이너리 제공 조건 — K3s MCP가 있을 때만 심어진다.
- 「AC-M5: codex-task registers the server with this HOME; codex-manager, and a pod whose sidecar holds no token, do not.」 — 등록되는 워크로드의 범위 — 심지 않는 경우도 계약이다.
- 「AC-E10: the agent route issues through this pod's sidecar, writes this pod's HOME, and answers with the metadata alone.」 — 경유 라우트의 계약 — 메타데이터만 돌려준다.

### `data-plane/cmd/agent/github_credentials_route.go` — 9줄

- 「The agent side of AC-E10: another session — a codex-manager chat, through the K3s MCP's session tool and the control plane — asks this pod to install a GitHub token for its git and gh.」 — 이 경로가 존재하는 이유 — 다른 세션이 자기의 pod에 토큰을 요청한다.
- 「The token is issued by this pod's own K3s MCP sidecar and written into this pod's HOME, exactly as the in-session tool does (AC-E9); the caller gets the same metadata and never the token.」 — 발급·기록 위치 — 요청한 쪽 pod 안에서 끝난다.
- 「githubCredentialsSource is a CLI whose sessions take an installed GitHub token: the ones that have a shell to run git and gh in.」 — 자격 증명을 받는 워크로드의 조건 — 셸이 있어야 git·gh를 쓴다.
- 「supported false is a workload that never does (codex-manager, minimax-code); an empty url is one that does but whose sidecar holds no K3s MCP token.」 — 두 필드의 구분 — 지원하지 않는 것과 지금 못 받는 것은 다르다.

### `data-plane/cmd/agent/k3s_mcp_tool_deny.go` — 18줄

- 「k3sMCPDeniedTools are the K3s MCP tools a minimax-code session may not call: the list dlddu/reconciler-local denies in its Claude settings, kept identical on purpose.」 — 금지 목록의 출처 — 두 곳의 목록을 같게 유지하는 이유.
- 「A trailing `*` matches a prefix, as it does in a Claude permission rule.」 — 접두사 매칭 규칙 — 규칙 문법이 그대로 적용된다.
- 「Every other K3s MCP tool — the reads, token mints and the AWS config fetch — stays callable.」 — 금지되지 않는 도구 — 목록 밖은 모두 열린다.
- 「maxK3SMCPRequestBody bounds what the deny filter buffers. MCP requests are small JSON-RPC envelopes; the largest the agent sends is a resource manifest.」 — 본문 크기 상한 — 버퍼가 무한히 커지지 않게 한다.
- 「denyK3SMCPTools refuses tools/call for a denied tool before the proxy adds its bearer.」 — 거절이 베어러 추가보다 앞서는 이유 — 플랫폼 토큰으로 실행되지 않게 한다.
- 「mcode runs with --permission full and has no deny rules of its own, so for minimax-code this proxy is the one place the list can hold: the workload pod has no token and no other route to the K3s MCP (AC-G5, AC-G6).」 — 금지 목록을 프록시에 두는 이유 — workload pod에는 토큰도 다른 경로도 없다.
- 「A body that does not parse is refused rather than forwarded, since what the upstream would make of it is exactly what this filter cannot see.」 — 파싱 실패를 거절하는 이유 — 필터가 볼 수 없는 것을 통과시키지 않는다.
- 「k3sMCPCalledTool is the tool a tools/call names, or "" for any other method.」 — 다른 메서드의 빈 값 — 호출 이름이 없는 메서드는 금지 대상이 아니다.
- 「writeK3SMCPDenied answers with a tool result rather than a protocol error, so the model reads why the call failed instead of the CLI reporting a broken server.」 — 도구 결과로 거절하는 이유 — 모델이 사유를 읽는다.

### `data-plane/cmd/agent/k3s_mcp_tool_deny_test.go` — 2줄

- 「The denial must never reach the upstream: the proxy is what holds the bearer, so a forwarded call would run with the platform's token.」 — 거절이 상류에 닿지 않아야 하는 이유 — 플랫폼 토큰으로 실행될 수 있다.

### `data-plane/cmd/agent/main_subcommand_test.go` — 4줄

- 「TestMain gives the test binary the same helper modes main has, so a test can exercise execCommandRunner for real: the runner runs the CLI under os.Executable, which under `go test` is this binary, and the reaper mode has to answer there as it does in the image.」 — TestMain 이 만드는 환경 — 러너가 자신을 실행하는 형태를 그대로 시험한다.

### `data-plane/cmd/agent/manager_lane_test.go` — 45줄

- 「newLanePairTestServer is a manager pod running both lanes behind one agent port, which is the shape the control plane addresses (AC-N11).」 — 시험 배치 — 제어 평면이 말하는 모양.
- 「Both lanes share one runner so a test can see what the two of them do at the same time.」 — 러너를 공유하는 이유 — 동시에 도는 두 레인을 관찰한다.
- 「TestManagerLanesRunAtTheSameTime is the property the pair exists for: the parent writing a long answer must not hold the monitor's turn.」 — 이 쌍이 존재하는 이유 — 부모의 긴 답이 모니터를 막지 않는다.
- 「The runner blocks every run until the test releases it, so both lanes are inside a run at once only if they really are two workers. maxActive is the measurement — a single serial worker could never reach 2.」 — 동시성 측정 방법 — 직렬 워커로는 2에 닿지 못한다.
- 「Both runs must have started before either is released.」 — 검사 순서 — 먼저 시작된 뒤에 해제되어야 한다.
- 「TestManagerLanesKeepSeparateConversations is the other half of separation: two workers would still be one context if they shared an output buffer.」 — 분리의 다른 절반 — 출력 버퍼를 공유하면 한 컨텍스트가 된다.
- 「Each lane's cursor has to mean only its own conversation.」 — 커서의 범위 — 커서가 자기 대화만 뜻해야 한다.
- 「Separate buffers mean separate cursors. Reading one lane at the other's nextOffset must not be treated as "nothing new".」 — 다른 레인의 커서 위치를 읽는 방법 — 새 것이 없음으로 오해하지 않는다.
- 「TestManagerLanePathsServeOnlyTheConversation pins the prefix down. Anything under it that is not the lane's own conversation is refused by name …」 — 경로 prefix 고정 — 부모의 대화로 답하면 안 된다.
- 「The pod's own paths stay exactly where they were, which is what keeps every client that predates the pair correct.」 — 기존 경로가 그대로인 이유 — 이전 클라이언트가 계속 맞는다.
- 「TestAgentLanesInventoryComesFromThePod checks the one answer that says the pair is in one pod …」 — 인벤토리 답변이 말하는 것 — 쌍이 한 pod에 있다는 사실.
- 「A manager with one lane answers the route rather than 404ing it: a reader has to be able to tell "one conversation" from "this pod is too old to ask", and only the first has an answer here.」 — 404가 아니라 답을 주는 이유 — 「대화 하나」와 「묻을 수 없는 pod」을 구분해야 한다.
- 「TestManagerPairEnabledRefusesAnythingButOnOrOff: a deployment that meant to turn the pair on and misspelled it must not run a single-lane manager that looks exactly like one that was never paired.」 — 값 검증의 이유 — 오타가 켜지지 않은 쌍처럼 보이게 하지 않는다.
- 「The pair is a manager's. Asking for it anywhere else is a configuration mistake, not a quiet single lane.」 — 관리자 전용이라는 사실 — 조용히 단일 레인으로 떨어지지 않는다.
- 「TestManagerMonitorStateDirSitsOutsideTheArchive: the monitor's conversation must not be inside the tree a checkpoint copies, or the person's archive would carry it and a checkpoint taken mid-turn would be inconsistent.」 — 상태 디렉터리 위치 — 체크포인트 트리에 들면 보관과 중간의 체크포인트가 어긋난다.
- 「TestManagerWorkDBLaneMCPURLCarriesTheRole is what makes a lane unable to call as the other one: the role is in the address, and the address is in the lane's managed config rather than in any argument the model can write.」 — 역할이 주소에 든 이유 — 모델이 쓸 수 있는 인자가 아니라 관리 설정이다.
- 「An unconfigured database is not an error: a slot without one has no lane address to derive and the workload still starts.」 — 설정되지 않은 DB의 처리 — 워크로드는 그대로 기동한다.
- 「TestManagerWorkDBLaneCallerComesFromTheAddress: the lane and the run are read from the path, so nothing in the request body can change who is calling.」 — 호출자를 경로에서 읽는 이유 — 본문으로 호출자를 바꿀 수 없다.
- 「TestNewLaneIncarnationIsDistinctPerRun: the database only has to tell two runs of a lane apart, and that is what makes a claim a dead run left behind recoverable exactly once.」 — 실행 인스턴스를 나누는 이유 — 죽은 실행의 주장을 한 번만 회수할 수 있다.
