# 주석 필요성 판정 — claude-code 데이터 플레인 · 자동 아카이브 슬라이스

- 대상: `dlddu/session-platform`@`main` (`d5a50c1`) — 원장 L 표 8행
- 범위: 판정 칸이 `완료`가 아닌 행을 파일 공유로 묶은 덩어리 단위로, definition 「판정 슬라이스」의 400줄 예산 안에서 가져간 분량
- 결과: **제거 13줄 · 유지 371줄** (판정 대상 주석 384줄)
- 기준: 필요성 시험 — 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」

## 제거 목록 (13줄)

### 선언 재진술 — 코드와 이름이 이미 말한다

- `data-plane/cmd/agent/auto_archive.go` · `withAutoArchive` — 「target·run 라우트를 워크로드 에이전트 라우트 앞에 세운다」 — 본문의 mux 등록 두 줄이 말한다.
- `data-plane/cmd/agent/claude_plugins.go` · `claudePlatform.install` 필드 — 「CLI 의 marketplace add 와 plugin install 을 실행한다」 — 설치 함수 본문이 말한다.

### 문서·AC 재진술 — PRD 가 이미 말한다

- `data-plane/cmd/agent/claude_approvals_test.go` · AC-E2 「턴 중 도구 승인」 요약 — `docs/prd/claude-code-workload.md` AC-E2 가 말하며, 시험의 단언이 무엇을 확인하는지도 말한다.
- `data-plane/cmd/agent/claude_questions_test.go` · AC-E2 「턴 중 질문」 요약 — 같은 이유로 제거한다.

### 시험 도우미 doc — 이름이 이미 말한다

- `data-plane/cmd/agent/claude_approvals_test.go` · `approvalTranscript` — 「사람이 읽는 세션 기록」은 함수 이름과 반환값이 말한다.
- `data-plane/cmd/agent/claude_approvals_test.go` · `listApprovals` — 「컨트롤 플레인이 읽는 epoch 와 대기 목록」은 함수 이름과 반환값이 말한다.

## 유지 목록 (371줄) — 필요 사유

### `data-plane/cmd/agent/auto_archive.go` (25줄)

- 파일 머리글 — AC-B5 계약: 파드 종료 시 에이전트가 스스로 세션을 아카이브해 이 파드 전용 서명 URL 로 직접 올린다 — 컨트롤 플레인이 떠 있어도 아카이브가 성립한다.
- `autoArchiveBudget` — 아카이브와 업로드가 파드의 110초 종료 유예 안에 끝나야 하는 이유.
- `autoArchiveQuietWait` — 헬퍼 파드의 hold 는 워크로드 파드가 업로드를 알린 뒤에야 놓아준다 — 조용히 놓으면 업로드가 유실된다.
- `autoArchiveSettleWait` — 멈추는 턴이 멈출 때까지 기다릴 수 있는 상한 — 기다림이 무한이면 아카이브가 아예 나가지 않는다.
- `autoArchiveTarget` — 컨트롤 플레인이 밀어준 URL 을 이 파드가 만들어질 때 받은 도착지와 대조하는 이유 — 엉뚱한 URL 로 업로드하면 자격증명이 다른 곳으로 간다.
- `metadataHeaders` — URL 서명이 덮는 객체 메타데이터만 통과시키는 이유 — 서명 밖의 헤더는 서명 검증 우회다.
- `autoArchiveProducer` — `skipped` 가 아카이브할 세션 상태가 없다는 뜻인 이유(복원 대상이 자기 복원 전인 경우).
- `relay` 필드 — 업로드를 대신하는 헬퍼 파드가 있는 워크로드와 없는 워크로드의 구분 — egress 가 헬퍼로만 닿는 차단형 타입이 있기 때문이다.
- `run` — 실패하면 아카이브 없이 종료만 letting — 실패한 아카이브를 다시 시도하면 종료가 지연된다.
- `autoArchiveRelay` — 차단형 세션의 헬퍼 측이 자기 종기를 업로드가 끝날 때까지 붙드는 이유.
- `hold` — 언제 놓아주는지(알린 업로드 완료·알림 없음·ctx 종료)의 세 갈래.
- `runAutoArchivePreStop` — preStop 훅이 항상 성공하는 이유 — 실패한 아카이브가 종료 지연을 늘리면 안 된다.

### `data-plane/cmd/agent/claude_approvals.go` (119줄)

- 파일 머리글 — 승인 데스크 계약: 러너는 loopback 으로 한 도구 호출을 올려 결정까지 폴링하고, 컨트롤 플레인이 소유자의 결정을 Pod IP 로 중계한다 — 결정은 id·인자 해시·epoch 세 가지에 묶여 다른 호출을 통과시키지 못한다.
- 파일 머리글 — 승인 게이트(approval-gate.md)와는 다른 메커니즘이라는 구분 — 두 게이트가 비슷한 이름의 개념이라 섞이면 어느 경로를 고칠지 틀린다.
- `toolApprovalAskPath` · `toolApprovalsPath` — 이름이 거의 같은 두 경로 중 어느 쪽이 러너의 loopback 이고 어느 쪽이 컨트롤 플레인의 것인지.
- `maxPendingToolApprovals` — 한 턴이 동시에 열어 둘 수 있는 수의 상한이며 질문 데스크의 상한보다 크다 — 한 턴이 여러 도구 호출을 동시에 올리기 때문이다.
- `maxToolInputBytes` — 러너는 어차피 전체 인자를 해시하므로 큰 본문은 일부만 보여주는 대신 거부된다 — 소유자가 일부만 보고 결정하면 안 된다.
- `toolApprovalTTL` — 러너 자신의 대기보다 길게 잡아 러너가 사라진 요청을 닫아 주는 창.
- `toolApprovalApprove` · `toolApprovalDeny` — 컨트롤 플레인이 중계할 수 있는 결정은 이 둘뿐이라는 사실.
- `toolApprovalRelay` — 결정을 중계할 수 있는 워크로드의 조건 — 중계할 수 없는 워크로드는 결정을 기다리지 않고 정책대로 도는 것이 맞다.
- `toolApprovalNeverRelayed` — 정책이 스스로 결정하는 도구 목록과, 러너가 물어도 데스크가 거절한다는 사실 — 언제나 거절되는 결정을 소유자에게 올리지 않기 위한 것이다.
- `toolArgsHashPattern` — 러너가 쓰는 해시의 모양이 claude-runner/lib.mjs 에 있다는 교차 참조 — 양쪽이 다른 모양이면 매칭이 조용히 깨진다.
- `pendingToolApproval` — 소유자에게 보이는 필드와 데스크 내부 기록의 구분.
- `Tool` · `Input` — 소유자가 결정할 때 실제로 읽는 것.
- `ArgsHash` — 결정이 지목하는 이 호출의 값 — 인자가 바뀌면 이 결정은 이 호출이 아니다.
- `ToolUseID` · `RequestID` — 재전송된 요청이 다시 붙는 키 — SDK 가 같은 id 로 다시 올린다.
- `Epoch` — 결정을 놓은 런과 현재 런의 구분 — 복원 시 회전하여 이전 런의 결정을 새 런에 앉히지 않는다.
- `DecidedBy` — 에이전트는 소유자를 스스로 인증할 수 없고 컨트롤 플레인이 소유권을 확인한다 — decide 라우트가 파드 밖에서만 온다.
- `open` — 지금도 결정을 받을 수 있는지와 그 기준.
- `toolApprovalDesk` — 자체 잠금과, 만료를 타이머가 아니라 호출 시점 시계로 읽는 이유 — 양쪽이 같은 만료를 보아야 한다.
- `epoch` 필드 — 복원 시 회전하는 이유 — 복원이 같은 파드 아래 다른 세션 상태를 놓는다.
- `currentEpoch` — 처음 쓸 때 생성되는 런 이름.
- `rotateEpoch` — 회전하며 이전 결정을 잊는 이유.
- `toolApprovalState` — 만료가 적용된 호출이 읽히는 모습.
- `add` — SDK 가 같은 id 로 재전송한 요청을 하나의 요청으로 다시 붙이는 이유 — 소유자에게 두 번 묻지 않는다.
- `expire` — 창이 지난 요청을 닫고 그 사실을 세션 기록에 남기는 것.
- `status` · `pending` — 러너 폴링이 읽는 것과, 소유자가 oldest first 로 결정하는 순서.
- `decide` — 결정을 호출에 묶는 세 가지와, 재전송된 결정이 먹지 않는 이유.
- `cancel` · `cancelAll` — 닫히는 대상과 러너 폴링이 읽는 결과.
- `dropTurn` — 끝난 턴의 호출을 잊는 이유 — 그 뒤로 결정이 떨어질 곳이 없다.
- `validateToolApprovalAsk` — 소유자에게 보이기 전에 러너가 올린 것을 검증하는 이유.
- `newRandomID` — 예측할 수 없는 id — crypto/rand.Read 가 버퍼를 다 채우거나 패닉 나므로 항상 쓸 수 있다.
- `askToolApproval` · `decideToolApproval` · `giveUpToolApproval` · `closeToolApprovalsForCheckpoint` · `expireToolApprovals` — 세션 기록에 무엇을 남기는지와, 러너 타임아웃·체크포인트 대기가 닫히는 경로.
- `registerToolApprovalRoutes` — 결정이 파드 밖에서만 온다는 계약 — 모델이 셸 명령으로 자기 호출을 승인하지 못한다.
- 인라인 주석 — 러너가 부른 도구와 해시를 그대로 되돌려 준다 — 러너가 물은 것과 다른 것을 되돌리면 러너가 받아들이지 않는다.

### `data-plane/cmd/agent/claude_approvals_test.go` (45줄)

- `approvalHash` — 러너가 쓰는 해시 모양을 고정값으로 만드는 이유 — 데스크는 모양만 본다.
- `newApprovalWorkload` — 질문 데스크와 같은 하네스를 쓴다는 사실 — 두 데스크가 같은 에이전트 라우트를 탄다.
- `startApprovalTurn` — 턴이 시작될 때까지 기다리는 이유 — 턴이 없으면 올릴 호출도 없다.
- `askApprovalID` — 러너처럼 loopback 에서 한 호출을 올린다 — 러너와 경로가 다르면 시험이 거짓말을 한다.
- 각 시험의 인라인 주석 — 각 단언이 지키는 규약(자기 승인 차단·재전송 무효·거부도 결정·시간 초과 후 닫힘·id·해시·런 바인딩·재결합·동시 대기·정책 밖 도구·턴 없음·러너만 올림·중계 불가·플래그·승인 없는 턴·체크포인트 중 닫힘·턴 종료 뒤 무효).

### `data-plane/cmd/agent/claude_lane_isolation_linux_test.go` (50줄)

- 파일 머리글 — 매니저 파드가 부모·모니터 호출을 한 execCommandRunner 위에서 동시에 돌리는 사실과, 그 결과로 두 레인이 자기 프로세스만 만져야 한다는 계약.
- `TestClaudeLaneFixture` — 한 레인의 대역 CLI — 환경변수로 고르는 방식과 대기가 필요한 이유.
- 인라인 주석 — 분리된 도구가 자기 호출의 세션 밖에 있는 이유 — 그것을 찾는 것은 서브리퍼뿐이다.
- `TestExecCommandRunnerConcurrentLanesOwnOnlyTheirOwnProcesses` — 호출 단위 소유권이 없으면 먼저 끝난 레인이 남은 레인의 CLI 를 죽이고 상태를 가져가던 회귀.
- `TestExecCommandRunnerCancelReachesOnlyItsOwnLane` — 취소 경로에서도 같은 분리가 필요한 이유 — 신호된 종료와 일반 비영 종료가 다르게 읽혀야 한다.
- `claudeLane` · `startClaudeLanes` · `requireOwnExit` · `requireFullAnswer` · `requireToolGone` · `claudeProcessState` · `claudeLaneOutput` — 각 도우미가 단언의 기준을 만드는 이유(자기 상태·남은 답·도구가 남지 않음·좀비와 회수된 프로세스 구분·다른 고루틴에서 읽는 바이트).

### `data-plane/cmd/agent/claude_plugins.go` (37줄)

- 파일 머리글 — claude-code 가 K3s MCP 에 닿는 길(루프백 사이드카·마켓플레이스 복제)과 이 컨테이너에 토큰이 없다는 사실 — 그래서 로컬 마켓플레이스로 펼친다.
- `claudeBinEnv` — 러너가 몰고 CLI 를 쓰는 이유 — 설치는 같은 것을 쓴다.
- `claudePluginWorkRoot` — 작업 루트가 상태 트리 밖에 있는 이유 — 그 안의 것은 아카이브되지 않고, 복원이 다른 파드의 플러그인을 되살리지 않는다.
- `claudePlatform` — 사이드카가 준 값이 프로세스당 하나인 이유 — 부팅과 복구가 같은 사이드카를 쓴다.
- `probe` 필드 — 필드인 이유 — 시험이 서버를 세우지 않아도 된다.
- `setenv` — 플러그인 캐시를 이 에이전트가 시작하는 턴에 내보내는 이유.
- `claudePlatformFromEnv` — AC-E6 의 배치 규칙 — 프록시는 이 파드의 루프백 사이드카이고 이 컨테이너는 주입되는 토큰을 갖지 않는다.
- `prepare` — 사이드카가 못 주는 것을 실패가 아니라 제외로 두는 이유 — 토큰이 없으면 K3s MCP 도 플러그인도 없는 세션이다.
- `mcpURL` — 빈 문자열이 토큰 없음이라는 뜻인 이유.
- `enabled` — 실제로 설치된 플러그인만 관리 설정을 켜는 이유 — CLI 가 못 찾는 플러그인을 켜면 턴이 깨진다.
- `stageClaudeMarketplace` — 로컬 마켓플레이스로 펼치는 이유 — 플러그인 id 가 어느 호스트가 복제했든 그대로여야 한다.
- `dropK3SPluginServers` — 플러그인의 K3s MCP 서버를 걷어내는 이유 — 플랫폼이 그 서버를 직접 등록하고, 플러그인 사본은 이 컨테이너에 없는 값의 토큰 헤더를 든다.
- `installClaudePlugins` — 설치에 따로 HOME 을 주는 이유 — 세션 HOME 이 건드려지지 않고 턴은 캐시로 플러그인을 찾는다.

### `data-plane/cmd/agent/claude_questions.go` (42줄)

- 파일 머리글 — 질문 데스크 계약: 러너는 loopback 으로 질문을 올려 답까지 폴링하고, 컨트롤 플레인이 Pod IP 로 답을 올린다 — 답은 같은 턴의 같은 대화 안에 놓인다.
- `questionAskPath` · `questionsPath` — 이름이 비슷한 두 경로 중 어느 쪽이 러너의 loopback 이고 어느 쪽이 컨트롤 플레인의 것인지.
- SDK 의 질문 모양(문항 수와 선택지 수)을 플랫폼이 강제하는 이유 — 러너를 믿지 않는다.
- `maxPendingAsks` — 한 턴이 동시에 열어 둘 수 있는 수의 상한.
- `questionAsker` — 질문을 올릴 수 있는 워크로드의 조건.
- `questionDesk` — 자체 잠금과 만료 판정의 이유.
- `status` · `cancel` · `cancelAll` · `dropTurn` — 러너 폴링이 읽는 것과 닫힘·망각의 결과.
- `validateAnswers` — 문항마다 비어 있지 않은 답 하나를 요구하고, 선택지 밖의 답을 사람의 말로 받아들이는 이유 — 도구의 답 모양과 맞는다.
- `askQuestions` · `giveUpQuestion` · `closeQuestionsForCheckpoint` — 세션 기록에 무엇을 남기는지와, 러너 타임아웃·체크포인트 대기가 닫히는 경로.
- `questionLine` — 모델과 사람의 말을 한 줄로 옮기는 이유.
- `fromThisPod` — 이 파드에서 온 요청인지 판별하는 이유 — 모델이 셸 명령으로 자기 질문에 답하지 못한다.
- 인라인 주석 — 판별이 안 되면 거절한다는 사실 — 모르는 요청을 통과시키지 않는다.
- `localInterfaceAddrs` — 시험용 이음새인 이유.
- `registerQuestionRoutes` — 답이 파드 밖에서만 온다는 계약.

### `data-plane/cmd/agent/claude_questions_test.go` (9줄)

- `questionClient` — 에이전트 라우트를 프로세스 안에서 부르는 이유 — 러너는 loopback 으로, 컨트롤 플레인은 Pod IP 로 부른다.
- 인라인 주석 — 컨트롤 플레인의 주소가 이 머신의 주소가 아니라는 사실.
- 각 시험의 인라인 주석 — 각 단언이 지키는 규약(실행 중인 턴만·파드 내부에서만·SDK 모양·중계 불가·러너 타임아웃·체크포인트 닫힘).

### `data-plane/cmd/agent/claude_reaper_linux.go` (44줄)

- 파일 머리글 — 에이전트 바이너리가 호출 단위 서브리퍼를 겸하는 이유 — 정리하는 쪽이 호출을 구분할 수 없으면 먼저 끝난 레인이 남은 레인의 CLI 를 죽이고 상태를 가져간다.
- `claudeReaperArgvSeparator` — 서브커맨드로 읽힐 인자를 막는 이유.
- 재퍼의 자체 실패 코드 — CLI 가 쓰는 범위 밖이고 stderr 에도 나가서, 실패한 턴이 CLI 종료처럼 보이지 않는다.
- `claudeReaperArgv` — 에이전트가 CLI 대신 실행하는 명령.
- `runClaudeReaper` — 자식의 종료 상태를 그대로 돌려주고 남은 자손을 모두 죽이는 이유.
- 표준입출력·표준오류 — 그대로 통과시키는 이유 — CLI 의 바이트와 그 섞임이 그대로 남는다.
- 인라인 주석 — 분리된 도구가 재부모가 되는 곳 — 이 헬퍼를 쓴 이유 그 자체다.
- SIGTERM 처리 — 정리로 이어야 하고, 헬퍼가 죽으면 도구가 에이전트로 다시 붙는다.
- 프로세스 그룹 — 취소 경로가 CLI 와 도구를 한 신호로 함께 죽이면서 헬퍼는 남긴다.
- 인라인 주석 — 그룹을 다시 죽이는 이유 — 아직 그룹 안에 남은 도구를 잡는다.
- `claudeReaperExit` — 신호로 죽은 CLI 를 같은 신호로 다시 Raise 하는 이유 — 없으면 취소·시간 초과 경로가 일반 비영 종료로 읽힌다.
- 인라인 주석 — 도구 정리를 못했는데 CLI 가 성공하면 턴도 실패해야 하는 이유 — 새 프로세스를 남긴 실행은 성공한 실행이 아니다.
