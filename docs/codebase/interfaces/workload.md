# 워크로드 실행 도메인 인터페이스

워크로드 파드의 에이전트는 포트 `8090`(`data-plane/cmd/agent/main.go` `defaultAddr`, control plane `client_orchestrator.go`의 `agentPort`와 맞춘다)에서 HTTP를 연다.
control plane은 `control-plane/internal/adapter/agent/client.go` `HTTPClient`로 파드 IP를 찾아 이 서버를 부른다.
같은 이름의 경로를 셸(`main.go`의 mux)과 에이전트 워크로드(`claude.go`의 mux, minimax-code·codex도 같은 러너)가 각자 구현한다. 공통 계약은 아래 첫 항목, 셸만의 차이는 [셸 쓰기·attach](#셸-쓰기attach)에 있다.

## 에이전트 출력·쓰기 API

- **방식**: HTTP (파드 IP:8090, 매니저 파드의 레인은 경로 앞에 레인 접두어가 붙는다 — `manager_lane.go`)
- **코드 위치**: 에이전트 `data-plane/cmd/agent/claude.go`의 mux, 셸 `main.go` `main`의 mux (`POST /write`, `GET /read`, `GET /stream`, `GET /attach`, `GET /turn`, `GET /turns`, `GET /queue`, `GET /lanes`)
- **소비 도메인**:
  - 세션 수명주기 (`control-plane/internal/adapter/agent/client.go` `HTTPClient.Write`, `WriteQueued`, `Read`, `ReadPage`, `Stream`; `service/manager.go` `Service.Read`, `Write`, `WriteTurn`, `Stream`)
  - 매니저 작업 체계 — 모두 같은 파드의 루프백이다.
    - `scheduler.go`: `POST /write`로 예약 실행을 넣고, `GET /queue`로 레인이 쉬는지 본다.
    - `session_work_lane.go`·`session_work_answer_notice.go`: 사이드카가 `MANAGER_MONITOR_WRITE_URL`(`/monitor/write`)로 인계·답변 통지 프롬프트를 넣고, `GET /monitor/turn`으로 접수 번호를 푼다.
    - `session_work_monitor_view.go`: `GET /monitor/queue`·`/monitor/turns`를 읽는다.
    - `session_work_remote_receipt.go`·`session_work_parent_reply.go`: `GET /turn`에서 결과 수거 증거를 가져온다.
- **입력**: `POST /write` 본문 — 프롬프트 한 건(최대 1 MiB, `http.MaxBytesReader`). 쿼리로 도구 승인 방식을 고를 수 있다(`claudeToolApprovalsChosen`). 쿼리 `turnKey`로 턴에 호출자의 이름을 붙일 수 있고(`turn_key.go`, 상태 트리 `turn-keys/`에 보존), `GET /read`의 같은 쿼리는 그 턴을 답한다. `GET /read`·`GET /stream`은 바이트 오프셋을 받는다.
- **출력**: 에이전트 `POST /write`는 큐에 넣고 [접수 번호](../glossary.md#접수-번호-turn-ticket)(JSON, `turn_ticket.go`)를 돌려준다. `GET /turn`은 그 번호 하나를, `GET /turns`는 이 실행의 최근 프롬프트를 답한다(`/turns`는 모니터 레인 현황을 위해 생겼다 — AC-N16). `GET /read`는 출력 버퍼의 한 구간과 `nextOffset`, `GET /stream`은 같은 버퍼를 실시간으로 흘린다.
- **실패**: 프롬프트 초과 413, 큐 가득 참 429(`errClaudeQueueFull`), 출력 한도 초과 507(`errClaudeOutputFull`), 복원 대기·종료 중 503, 그 밖의 거절 409 — control plane은 이를 `session.ErrWorkloadQueueFull`, `ErrWorkloadOutputFull`, `ErrWorkloadBusy` 등으로 바꾼다.
- **지켜야 할 조건**: 출력 커서는 바이트 오프셋이고, Claude 출력에서는 모든 커서가 UTF-8 경계다(README §Architecture). 한 대화의 프롬프트는 직렬 워커 하나가 차례로 처리한다.
- **사용 용어**: [턴](../glossary.md#턴-turn), [접수 번호](../glossary.md#접수-번호-turn-ticket), [출력 버퍼](../glossary.md#출력-버퍼-scrollback), [레인](../manager-work-system/glossary.md#레인-lane)

## agentLoopbackClient

- **방식**: 함수 호출 (같은 파드 사이드카 → 에이전트 루프백 HTTP)
- **코드 위치**: `data-plane/cmd/agent/agent_loopback.go` `agentLoopbackClient{base, monitor, client}`, `newAgentLoopbackClient`, 메서드 `reaches`·`laneBase`·`queueState`·`write`·`turnState` · 에이전트 쪽 `agentQueuePath`(`/queue`), `serveAgentQueue`, `claudeWorkload.queueState`, 답 모양 `agentQueueState{Idle, Finished, Epoch}` · 주소는 환경 변수 `SESSION_SCHEDULER_AGENT_URL`(이름은 처음 쓴 스케줄러의 것이 남았다)
- **소비 도메인**: 매니저 작업 체계 — 모두 같은 파드의 사이드카다.
    - 스케줄러(`scheduler.go`): `schedulerAgent` 인터페이스로 받아 예약 회차를 쓰고, 큐 상태로 한가한지 보고, 접수 번호로 회차를 정산한다. `main.go`가 `newAgentLoopbackClient(raw, paired)`로 만든다.
    - 결과 수거(`session_work_collect.go` `readWorkerReceipt`·`readParentReply`): `managerWorkDB.parentAgent`로 들고 `laneBase`로 `GET /turn` 주소를 만든다. `main.go`가 같은 주소로 **따로** 하나를 만든다(`newAgentLoopbackClient(raw, false)`).
    - 레인·인계(`session_work_lane.go` `monitorLaneClient`)와 모니터 보기: 답 모양 `agentQueueState`를 쓴다.
- **출력**: 레인의 기본 주소(부모는 `base`, 모니터는 `base + managerLanePathPrefix`(`/monitor`)), 큐 상태, 쓰기가 받은 [접수 번호](../glossary.md#접수-번호-turn-ticket), `/turn`의 상태
- **실패**: 루프백이 아닌 주소는 만들 때 거절(`errAgentLoopbackURL`), 호출 하나는 10초(`agentLoopbackCall`), 2xx가 아니면 앞 512바이트를 붙인 오류. 접수 번호를 내지 않는 옛 레인의 쓰기는 빈 번호로 받는다.
- **지켜야 할 조건**:
    - `Idle`은 새 프롬프트가 곧바로 턴을 시작할 때만 참이다. 돌고 있는 턴, 큐에 든 것, 워커나 승인을 쥔 것이 하나도 없어야 한다. `Epoch`는 접수 번호와 같은 실행 id(`agentEpoch`)다.
    - 쌍이 아닌 파드(`monitor == false`)에서는 모니터 레인 앞으로 온 것을 사람의 채팅에서 조용히 돌리지 않고 거절한다(`reaches`).
    - `laneBase`는 그 플래그를 보지 않는다. `parentAgent`는 `monitor == false`로 만들어지지만 모니터 레인 호출자에게 `laneBase(laneMonitor)`를 부르면 `/monitor` 주소가 나온다.
    - `/queue`·`/turn`은 루프백 전용이다(`fromLoopback`).
- **생긴 목적**: 세션 스케줄러(`session-scheduler.md` AC-P2)가 처음 만들었고, 결과 수거(`manager-work-system.md` AC-N18)가 같은 길을 쓰게 되면서 어느 한 호출자의 것이 아니라 에이전트의 것으로 옮겼다.
- **사용 용어**: [접수 번호](../glossary.md#접수-번호-turn-ticket), [레인](../manager-work-system/glossary.md#레인-lane)

## 셸 쓰기·attach

- **방식**: HTTP·WebSocket (파드 IP:8090)
- **코드 위치**: `data-plane/cmd/agent/main.go` `main`의 mux (`GET /healthz`, `GET /attach`, `POST /write`, `GET /read`, `GET /stream`)
- **소비 도메인**: 세션 수명주기 — `/write`·`/read`·`/stream`은 `adapter/agent/client.go` `HTTPClient`, `/attach`는 파드 준비 확인으로 `adapter/k8s/client_orchestrator.go`의 `Reach`가 WebSocket을 열었다 닫는다(`agentAttachPath`). 에이전트 워크로드도 같은 용도의 `GET /attach`를 연다.
- **입력**: 셸의 `POST /write` 본문은 PTY stdin 바이트 그대로(AC-D2)
- **실패**: 셸이 끝났으면 `/write`·`/attach`가 503(`no live shell`), 스냅샷 진행 중의 `/write`는 409(`errShellAdmissionClosed`)
- **지켜야 할 조건**: 복원된 셸은 같은 홈에서 새로 시작하고, 미리 채운 스크롤백 덕분에 스냅샷 전에 받은 커서가 그대로 유효하다(AC-D3·D4).
- **사용 용어**: [출력 버퍼](../glossary.md#출력-버퍼-scrollback)

## 도구 승인·질문·steer API

- **방식**: HTTP
- **코드 위치**: `data-plane/cmd/agent/claude_approvals.go` (`GET /approvals`, `POST /approvals/{id}/decide`), `claude_questions.go` (`GET /questions`, `POST /questions/{id}/answer`), `claude.go` `POST /steer`
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `PendingToolApprovals`, `DecideToolApproval`, `PendingQuestions`, `AnswerQuestion`, `Steer`)
- **입력**: 결정(허용·거부), 질문별 답, 실행 중인 턴에 넣을 메시지(`session.SteerRequest`)
- **출력**: 대기 중인 도구 호출 목록과 실행 epoch(`session.ToolApprovalPage`), 대기 중인 질문(`session.PendingQuestion`)
- **실패**: 이미 끝났거나 없는 항목은 `session.ErrToolApprovalNotFound`·`ErrQuestionNotFound`, 다른 실행의 결정은 `ErrToolApprovalStale`, 지원하지 않는 타입은 `ErrToolApprovalsUnsupported`
- **지켜야 할 조건**: 묻는 쪽(`POST /approvals/ask`, `POST /questions/ask`)은 같은 파드의 `claude-runner`가 부른다(`data-plane/claude-runner/lib.mjs`). control plane은 대기 목록을 읽고 결정만 넣는다.
- **사용 용어**: [도구 승인](../glossary.md#도구-승인-tool-approval), [턴](../glossary.md#턴-turn)

## POST /plugins/refresh

- **방식**: HTTP
- **코드 위치**: `data-plane/cmd/agent/claude.go` (`pluginRefreshPath`, `pluginRefreshTurnPath`), codex 쪽 실제 갱신은 `codex_plugin_refresh.go`
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `RefreshPlugins` ← `service/manager.go` `Service.RefreshPlugins` ← `POST /api/v1/sessions/{id}/plugins/refresh`)
- **출력**: 바뀐 플러그인 목록(`session.PluginChanges`)
- **실패**: `session.ErrPluginRefreshFailed`
- **지켜야 할 조건**: 대화를 잃지 않고 플러그인만 바꾼다. 저절로 갱신되는 일은 없다(README, AC-J7).
- **사용 용어**: [플러그인 시드](../glossary.md#플러그인-시드-plugin-seed)

## 스냅샷·복원 엔드포인트

- **방식**: HTTP
- **코드 위치**: 셸 `data-plane/cmd/agent/checkpoint.go` (`handleCheckpoint`, `handleCheckpointAbort`, `handleRestore`), 에이전트 `claude.go` (`POST /checkpoint`, `/checkpoint/abort`, `/restore`), 공통 형식 `state_archive.go` `writeStateArchive`·`restoreStateArchive`, 자동 아카이브 `auto_archive.go` (`/auto-archive/target`, `/run`, `/hold`, `/announce`, `/relay`)
- **소비 도메인**: 세션 수명주기 (`adapter/archive/agent_checkpointer.go`가 `AgentCheckpointClient`로 부르고 `adapter/agent/client.go`가 구현한다; 자동 아카이브 URL은 `service/auto_archive.go`가 `adapter/agent/auto_archive.go` `SetAutoArchiveTarget`·`ClearAutoArchiveTarget`로 넘긴다)
- **입력**: `POST /checkpoint`에 헤더 `X-Session-Checkpoint-ID`(세대). `POST /restore` 본문은 아카이브 tar 스트림. `PUT /auto-archive/target`은 control plane이 이 파드에만 서명해 준 업로드 URL과 서명 헤더.
- **출력**: `POST /checkpoint`는 아카이브 tar 스트림과 같은 헤더의 세대 값
- **실패**: 200이 아니면 control plane이 앞 512바이트를 붙여 오류로 만든다. `/checkpoint/abort`는 멱등이다(`client.go` 주석).
- **지켜야 할 조건**: `/checkpoint`는 쓰기 수락을 닫고(셸은 프로세스 트리를 SIGSTOP, 에이전트는 워커를 비움) control plane이 커밋하거나 abort할 때까지 그대로 둔다. 자동 아카이브는 파드 종료 유예 110초 안에 끝나야 한다(`autoArchiveBudget`).
- **사용 용어**: [아카이브](../glossary.md#아카이브-archive), [스냅샷 트랜잭션](../glossary.md#스냅샷-트랜잭션-snapshottransaction), [자동 아카이브](../glossary.md#자동-아카이브-auto-archive)

## 에이전트 stdout 기록

- **방식**: stdout 로그 — JSON 레코드 한 줄이 한 건이다. 파드 로그가 곧 수집 대상이다.
- **코드 위치**: 대화 원문 `data-plane/cmd/agent/transcript.go`(`startTranscripts`·`logTranscript`), 도구 호출 `data-plane/cmd/agent/tool_log.go`(`toolLogTap`·`write`), 조각 자르기 `transcript.go` `logChunk`
- **소비 도메인**: 세션 수명주기 — control plane은 이 레코드를 읽지 않는다. 읽는 쪽은 파드 로그를 모으는 관측 인프라다.
- **입력·출력**:
  - `msg="session_transcript"` — 대화 원문(마스킹을 지난 텍스트). 필드: `workload` · `lane`(`parent`·`monitor`·`main`) · `run`(실행 id) · `offset`·`next_offset` · `payload`
  - `msg="session_tool"` — 도구 호출과 그 결과. 필드: `phase`(`call`·`result`) · `tool`(`server.tool`) · `call_id` · `turn` · `lane` · `run` · `agent`(서브에이전트) · `status`(`completed`·`failed` — 결과에만) · `payload` · `offset`·`next_offset` · `total_bytes`·`truncated`
- **실패**: 기록은 턴을 끝내지 않는다. 도구 호출 결과는 16 KiB(`toolLogResultBytes`)에서 잘리고 그 사실을 `total_bytes`·`truncated`가 밝힌다. 한 레코드가 컨테이너 런타임의 한 줄 상한을 넘으면 `logChunk`가 UTF-8 경계를 지켜 자른다.
- **지켜야 할 조건**:
  - 대화 원문은 세션 read API가 내주는 것과 같은 마스킹 뒤 텍스트다. 셸 PTY와 헬퍼 컨테이너는 대상이 아니다.
  - `payload` 조각은 바이트 `offset` 순서로 이어 붙여야 원문이다. 구분자를 넣지 않는다. `next_offset`과 다음 `offset` 사이가 빈 구간이면 그만큼 기록이 없다.
  - 대화 원문 레인은 초당 한 조각 이하로 낸다. 도구 호출 레코드는 페이싱하지 않는다 — 한 번에 많이 나가면 수집기에서 빠질 수 있다.
  - `call`·`result` 한 쌍이 `call_id`로 짝을 이룬다. `result`가 없는 `call`은 돌아오지 않은 호출이다.
  - 자격 증명은 알려진 형식(GitHub·Grafana·Anthropic·OpenAI·JWT)만 가린다. 다른 형식의 값은 도구가 돌려준 그대로 로그에 오른다.
  - 종료 시 2초 안에 비운다. 수집은 최선 노력이라 속도 제한이나 급한 종료로 레코드가 빠질 수 있다. 새 프로세스는 바이트 0에서 다시 시작하므로 복원된 이력이 새 `run` 아래에 다시 나올 수 있다.
  - 로그를 모으는 곳은 대화 개인정보를 다루는 자리다.
- **사용 용어**: [출력 버퍼](../glossary.md#출력-버퍼-scrollback), [레인](../manager-work-system/glossary.md#레인-lane)
