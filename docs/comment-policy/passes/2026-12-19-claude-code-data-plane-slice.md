# 주석 필요성 판정 — claude-code 데이터 플레인 슬라이스 (재작업)

- 대상: `dlddu/session-platform`@`main` (`3988d02`) — 원장 L 표 4행
- 범위: definition 「판정 슬라이스」의 400줄 예산 안에서 가져간 분량. 직전 시도(PR #351)의 8행 중 **열린 형제 task 의 PR 이 파일을 겹쳐 맡은 4행**(claude_approvals.go · claude_questions.go · claude_reaper_linux.go · claude_lane_isolation_linux_test.go)을 뺀 나머지 4행.
- 결과: **제거 13줄 · 유지 116줄** (판정 대상 주석 129줄)
- 기준: 필요성 시험 — 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」

## 제거 목록 (13줄)

### 선언 재진술 — 코드와 이름이 이미 말한다

- `data-plane/cmd/agent/auto_archive.go` · `withAutoArchive` — 「target·run 라우트를 워크로드 에이전트 라우트 앞에 세운다」 — 본문의 mux 등록 두 줄이 말한다.
- `data-plane/cmd/agent/claude_plugins.go` · `claudePlatform.install` 필드 — 「CLI 의 marketplace add 와 plugin install 을 실행한다」 — 설치 함수 본문과 필드 이름이 말한다.

### 문서·AC 재진술 — PRD 가 이미 말한다

- `data-plane/cmd/agent/claude_approvals_test.go` · AC-E2 「턴 중 도구 승인」 요약 4줄 — `docs/prd/claude-code-workload.md` AC-E2 가 말하며, 시험의 단언이 무엇을 확인하는지도 말한다.
- `data-plane/cmd/agent/claude_questions_test.go` · AC-E2 「턴 중 질문」 요약 3줄 — 같은 이유로 제거한다.

### 시험 도우미 doc — 이름이 이미 말한다

- `data-plane/cmd/agent/claude_approvals_test.go` · `approvalTranscript` — 「사람이 읽는 세션 기록」은 함수 이름과 반환값이 말한다.
- `data-plane/cmd/agent/claude_approvals_test.go` · `listApprovals` — 「컨트롤 플레인이 읽는 epoch 와 대기 목록」은 함수 이름과 반환값이 말한다.

## 유지 목록 (116줄) — 필요 사유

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

### `data-plane/cmd/agent/claude_approvals_test.go` (45줄)

- 파일 머리글 — 승인 데스크 계약: 러너는 loopback 으로 한 도구 호출을 올려 결정까지 폴링하고, 컨트롤 플레인이 소유자의 결정을 Pod IP 로 중계한다 — 결정은 id·인자 해시·epoch 세 가지에 묶여 다른 호출을 통과시키지 못한다.
- `approvalHash` — 러너가 쓰는 해시의 모양이 `claude-runner/lib.mjs toolArgsHash` 에 있다는 교차 참조 — 양쪽이 다른 모양이면 매칭이 조용히 깨진다.
- `newApprovalWorkload` — 질문 데스크와 같은 하네스를 쓴다는 사실 — 두 시험이 같은 에이전트 경로를 탄다.
- `startApprovalTurn` — 소유자의 결정을 기다리는 쓰기가 턴 시작 전에 걸리는 이유 — 호출을 그 안에 올릴 수 있어야 한다.
- `askApprovalID` — 러너처럼 loopback 으로 한 호출만 올리는 방법.
- 각 시험의 동작 주석 — 결정이 어떤 키(id·인자 해시·epoch)에 묶여 있는지, 만료·재전송·거부·동결이 각각 어느 경로를 막는지를 말하지 않으면 단언 이름만 보고는 무엇이 잠기는지 알 수 없다.
- 「모델이 자기 호출을 승인할 수 없다」·「이미 결정된 호출은 두 번 결정되지 않는다」 — 소유권 검증과 멱등성이 각각 어느 계층의 책임인지 가른다.
- 「시간이 지나 닫힌 요청」 — 만료가 닫는 대상과 늦게 온 결정이 어디로 가는지를 구분한다.

### `data-plane/cmd/agent/claude_plugins.go` (37줄)

- 파일 머리글 — claude-code 가 K3s MCP 에 닿는 방식(AC-E6): loopback k3s-mcp-proxy 사이드카가 토큰을 독점하고 마켓플레이스를 복제한다 — 이 컨테이너는 토큰도 GitHub 자격증명도 없어 사이드카의 seed bundle 을 로컬 마켓플레이스로 깔고, pin 된 CLI 가 그곳에서 설치한다.
- `claudeBinEnv` — 러너가 쓰는 CLI 와 설치가 쓰는 CLI 가 같다는 사실.
- `claudePluginWorkRoot` — 스테이징 마켓플레이스·설치 HOME·플러그인 캐시가 상태 트리 밖인 이유 — 복원이 다른 파드의 플러그인을 되살리지 못한다.
- `claudePlatform` — 사이드카가 준 것이라 프로세스마다 한 번 준비되고 부팅과 복원이 같은 사이드카를 쓴다.
- `probe` 필드 — 필드여서 시험이 서버 없이도 돌아가는 이유.
- `setenv` 필드 — 플러그인 캐시를 이 에이전트가 시작하는 턴들에 내보내는 이유.
- `claudePlatformFromEnv` — AC-E6 의 배치 규칙: 프록시가 이 파드의 사이드카이고 이 컨테이너는 토큰을 갖고 있지 않다.
- `prepare` — 사이드카가 못 주는 것은 실패시키지 않고 빠뜨리는 이유(코드축과 같은 방식).
- `mcpURL` — 사이드카가 토큰을 가졌을 때만 채워지는 이유.
- `enabled` — 이 파드가 실제로 설치한 플러그인만 관리 설정에 켜는 이유 — CLI 가 못 찾는 플러그인을 켜면 턴이 실패한다.
- `stageClaudeMarketplace` — 플러그인 id 가 어느 호스트가 복제했든 `<name>@dlddu-plugins` 로 유지되는 이유.
- `dropK3SPluginServers` — 플랫폼이 그 서버를 직접 등록하므로 플러그인 사본의 토큰 헤더가 무효인 이유.
- `installClaudePlugins` — 설치가 자기 HOME 을 받아 세션 HOME 을 건드리지 않고, 턴이 캐시로 플러그인을 찾는 이유.

### `data-plane/cmd/agent/claude_questions_test.go` (9줄)

- `questionClient` — 러너(loopback)나 컨트롤 플레인(pod IP)이 부르는 경로가 둘이라는 사실.
- 「컨트롤 플레인의 주소는 이 머신의 것이 아니다」 — 프록시가 붙는 위치가 여기서 갈라진다.
- 「돌아가고 있는 턴만, 폰 안에서만, AskUserQuestion 모양으로만」 — 질문이 올라갈 수 있는 유일한 경로.
- 「중계할 곳이 없는 워크로드에는 질문 라우트가 없다」 — 질문이 조용히 사라지지 않는 이유.
- 「러너의 타임아웃이 질문을 회수하고 체크포인트가 남은 질문을 닫는다」 — 닫히는 주체 두 개를 구분한다.
