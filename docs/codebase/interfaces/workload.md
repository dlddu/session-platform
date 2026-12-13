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
    - `session_work_lane.go`·`session_work_relay_wake.go`: 사이드카가 `MANAGER_MONITOR_WRITE_URL`(`/monitor/write`)로 인계·깨우기 프롬프트를 넣고, `GET /monitor/turn`으로 접수 번호를 푼다.
    - `session_work_monitor_view.go`: `GET /monitor/queue`·`/monitor/turns`를 읽는다.
    - `session_work_remote_receipt.go`·`session_work_parent_reply.go`: `GET /turn`에서 결과 수거 증거를 가져온다.
- **입력**: `POST /write` 본문 — 프롬프트 한 건(최대 1 MiB, `http.MaxBytesReader`). 쿼리로 도구 승인 방식을 고를 수 있다(`claudeToolApprovalsChosen`). `GET /read`·`GET /stream`은 바이트 오프셋을 받는다.
- **출력**: 에이전트 `POST /write`는 큐에 넣고 [접수 번호](../glossary.md#접수-번호-turn-ticket)(JSON, `turn_ticket.go`)를 돌려준다. `GET /turn`은 그 번호 하나를, `GET /turns`는 이 실행의 최근 프롬프트를 답한다(`/turns`는 모니터 레인 현황을 위해 생겼다 — AC-N16). `GET /read`는 출력 버퍼의 한 구간과 `nextOffset`, `GET /stream`은 같은 버퍼를 실시간으로 흘린다.
- **실패**: 프롬프트 초과 413, 큐 가득 참 429(`errClaudeQueueFull`), 출력 한도 초과 507(`errClaudeOutputFull`), 복원 대기·종료 중 503, 그 밖의 거절 409 — control plane은 이를 `session.ErrWorkloadQueueFull`, `ErrWorkloadOutputFull`, `ErrWorkloadBusy` 등으로 바꾼다.
- **지켜야 할 조건**: 출력 커서는 바이트 오프셋이고, Claude 출력에서는 모든 커서가 UTF-8 경계다(README §Architecture). 한 대화의 프롬프트는 직렬 워커 하나가 차례로 처리한다.
- **사용 용어**: [턴](../glossary.md#턴-turn), [접수 번호](../glossary.md#접수-번호-turn-ticket), [출력 버퍼](../glossary.md#출력-버퍼-scrollback), [레인](../manager-work-system/glossary.md#레인-lane)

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
