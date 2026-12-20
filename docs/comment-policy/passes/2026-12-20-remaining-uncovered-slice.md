# 남은 미담당 6행 주석 필요성 판정 (2026-12-20)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 **6행 · 77줄**(L 77줄)을
필요성 시험으로 닫았다 — **제거 20줄 · 유지 57줄**.

범위는 **열린 PR 이 하나도 손대지 않아 남은 미담당 행 전부**다 — `control-plane/internal/session/attachments.go` ·
`control-plane/test/auth_pool_orchestrator_test.go` · `data-plane/claude-runner/monitor.test.mjs` ·
`data-plane/cmd/agent/claude_subscription_test.go` · `data-plane/cmd/agent/codex_steer_test.go` ·
`data-plane/cmd/agent/manager_monitor_claude_test.go` 6파일.

미담당을 정할 때 두 기준을 함께 썼다. ① 열린 PR 의 head 원장에서 `완료` 행으로 덮이지 않는 미판정 행.
② definition 「판정 슬라이스」 「좁히는 사유가 아닌 것」 — **파일이 실제로 겹치는 열린 PR이 있을 때만** 그 덩어리를 뺀다.
두 기준을 모두 통과한 행이 위 6행이고, 그래서 400줄 예산보다 작게 끝난다 — 남은 미담당 L 40행·1,136줄과
E 13행·48줄은 **열린 PR이 손대는 파일** 위에 있어 이 패스가 덮으면 열린 PR과 같은 원장 행을 두 사람이 고치게 된다.
이유는 definition 「판정 슬라이스」 「예산보다 작게 끝내려면 그 사유(남은 대상이 없음, 파일이 겹치는 열린 PR 등)를 계획에 적는다」다.

## 제거 20줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `control-plane/test/auth_pool_orchestrator_test.go` 파일 헤더 (3→1줄) | 「the pods a codex-task session and a claude-code session in either auth mode are submitted as」 — 이 파일이 무엇을 검증하는지 다시 적은 서술 | ① 이 파일의 테스트 이름(`TestCodexTask_…` · `TestClaudeCode_…`)이 workload 타입과 인증 모드를 이름으로 말한다. **AC 포인터(AC-M1/AC-M4·AC-E7/AC-E8·AC-N4/AC-N5)와 「실 client-go orchestrator 위」라는 범위만 남겼다** |
| 같은 파일 `assertSlotMount` doc (2→1줄) | 「the slot PVC is the pod's only claim and only the workload container mounts it」 — 헬퍼 본문이 그대로 하는 단언 | ① `assertSlotMount` 본문의 PVC claim 수집과 워크로드 컨테이너 mount 검사. **AC-N4/L5 포인터만 남겼다** |
| 같은 파일 `TestCodexTask_DefaultEffortFromConfigMap` doc (2→1줄) | 「a codex-task session that names no effort reads codex-task-config's default」 | ① 테스트 이름(`DefaultEffortFromConfigMap`)과 아래 단언. **AC-M4 포인터만 남겼다** |
| 같은 파일 `TestClaudeCode_SubscriptionPlatformDefaultReadsSubscriptionKey` doc (2→1줄) | 「A platform-default subscription session reads the subscription key」 — 테스트 이름이 옮겨 적은 서술 | ① 테스트 이름. **대신 「gateway 의 model id 를 구독 세션이 거부한다」는 이유와 AC-E7 포인터를 남겼다** |
| `data-plane/cmd/agent/codex_steer_test.go` `TestSteerDesk_AppliedRoundTrip` doc (2→1줄) | 「A steered message reaches the runner as one JSON line, and the runner's reply comes back through the projector as the request's outcome」 | ① 아래 본문의 한 줄 JSON 전송과 `projector.Write`. **AC-J9 포인터만 남겼다** |
| 같은 파일 `TestSteerDesk_AppliedRoundTrip` 인라인 (2→0줄) | 「The runner's reply goes through the stream projector, which must route it to the desk and keep it out of the session output」 | ① `newCodexStreamProjector(io.Discard).withSteerDesk(&desk)` — 어느 출력으로 어디로 가는지 코드에 있다. 「세션 출력에 쓰지 않는다」는 단언은 같은 파일 `TestCodexProjector_SteerReplyStaysOutOfTheOutput` 가 따로 한다 |
| 같은 파일 `TestSteerDesk_RejectedKeepsTheReason` doc (2→0줄) | 「codex refusing the steer (its expectedTurnId precondition) is reported as a rejection with the reason, not as a success」 | ① 테스트 이름과 아래 `strings.Contains(outcome.Reason, "expectedTurnId")` 단언 |
| 같은 파일 `TestSteerDesk_RefusesWithoutATurnOrWithBadText` doc (2→0줄) | 「With no turn running there is nothing to steer into, and an oversized or empty message never reaches the runner」 | ① 테스트 이름과 아래 `errSteerNoTurn` · `errSteerInvalid` 단언 |
| 같은 파일 `TestSteerDesk_CloseReleasesWaiters` doc (2→0줄) | 「The turn ending releases whoever waits: a reply that will never come is a rejection, not a hang」 | ① 테스트 이름과 아래 타임아웃 단언(`close must release a waiting steer`) |
| 같은 파일 `TestSteerDesk_RepliesAreRoutedPerMessage` doc (1→0줄) | 「Two messages in flight cannot be crossed: each reply goes to its own id」 | ① 테스트 이름과 아래 `id1 == id2` 단언 |
| 같은 파일 `TestCodexProjector_SteerReplyStaysOutOfTheOutput` doc (2→0줄) | 「The reply line is a protocol line: the projector must not write it into the session output a person reads」 | ① 테스트 이름과 아래 `out.String() != ""` 단언 |
| 같은 파일 `waitForLine` doc (2→0줄) | 「waitForLine returns the next whole line the desk wrote. A nil buffer just yields the scheduler」 | ① 헬퍼 이름과 본문의 `out == nil` 분기(짧게 잔 뒤 빈 문자열을 돌려준다) |
| `data-plane/cmd/agent/manager_monitor_claude_test.go` `TestClaudeMonitorLeavesTheWorkerReceipt` 인라인 (1→0줄) | 「A write the gateway refused leaves none」 | ① 바로 아래 단언(`a refused write left %+v`) |

## 유지 57줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다. 전부 「지우면 틀린 판단을 하거나 필요한 사실을
확인하는 데 비용이 든다」에 걸린 주석이다 — 코드가 보여 주지 못하는 계약·제약·관측 사실이 여기에 있다.

| 위치 | 왜 남나 |
| --- | --- |
| `control-plane/internal/session/attachments.go` `Attachment` doc | 첨부가 **메타데이터만**이라 바이트가 세션 파드로 간 뒤 돌아오지 않는 이유 — API 응답과 클라이언트 로그를 타고 돌아다니면 안 되는 것이라 구조체 필드만으로는 안 보인다 |
| 같은 파일 `Digest` 필드 doc | 다이제스트가 곧 세션 안의 파일 이름이라 **호출자가 보낼 수 있는 값이 경로를 고르지 않는다**는 계약 |
| 같은 파일 `Kind` 필드 doc | 포맷을 **바이트에서** 읽는 이유 — 선언된 content type 은 송신자가 틀릴 수 있다 |
| 같은 파일 `Stored` 필드 doc | 같은 바이트를 다시 붙여도 두 번째 첨부가 되지 않는다는 재시도 계약 |
| 같은 파일 `AttachmentResult` doc | 결과가 어느 분기에서 처리되었는지를 숨기지 않는다는 이유(다른 세션 단위 결과와 같은 모양인 이유) |
| 같은 파일 `ErrAttachmentsUnsupported` doc | 첨부를 받지 않는 것이 어떤 상태인지 — 오류 문자열이 아니라 조건을 말하는 |
| 같은 파일 `TakesAttachments` doc | 「takes」가 업로드를 받는다는 뜻이 아니라 **모델이 본다**는 뜻이라는 구분과, 다른 타입이 업로드 단계에서 거절하는 이유(모델이 못 볼 첨부를 「빈 성공」으로 두지 않기 위해) · AC-J5 포인터 |
| `control-plane/test/auth_pool_orchestrator_test.go` 파일 헤더 | 이 파일이 검증하는 AC 목록(AC-M1/AC-M4·AC-E7/AC-E8·AC-N4/AC-N5)과 「실 client-go orchestrator 위」라는 범위 — 테스트 이름만으로는 어느 AC 를 어디서 검증하는지 보이지 않는다 |
| 같은 파일 `assertSlotMount` doc | AC-N4/L5 포인터 |
| 같은 파일 `TestCodexTask_DefaultEffortFromConfigMap` doc | AC-M4 포인터 |
| 같은 파일 텔레메트리 env 인라인 | 텔레메트리가 세 곳(ConfigMap 의 endpoint·username / Secret 의 token / session id)에서 온다는 사실 — 아래 루프는 ConfigMap 쪽 둘만 담고 있어 나머지 두 곳이 어디서 오는지 파일 안에서 보이지 않는다 |
| 같은 파일 `TestClaudeCode_SubscriptionPlatformDefaultReadsSubscriptionKey` doc | 구독 키와 gateway 의 model id 를 가른 이유 — 구독은 gateway 의 model id 를 거부한다 · AC-E7 포인터 |
| `data-plane/claude-runner/monitor.test.mjs` 증명·토큰 인라인 | 증명과 토큰을 환경변수에 남기는 이유 — SDK 가 이 설정을 CLI 명령줄에 놓으므로 리터럴로 두면 프로세스 목록에 새어 나온다 |
| 같은 파일 결과 이벤트 인라인 | 모델이 이미 쓰던 중에도 결과 이벤트가 올 수 있고 그것은 턴을 닫지 않는다는 순서 계약 — 지우면 「결과가 오면 닫는다」로 오독한다 |
| `data-plane/cmd/agent/claude_subscription_test.go` `TestClaudeAuthFromEnv` doc | AC-E7/E8 의 시작 규칙을 가리키는 포인터 |
| `data-plane/cmd/agent/codex_steer_test.go` `TestSteerDesk_AppliedRoundTrip` doc | AC-J9 포인터 |
| 같은 파일 `TestSteerDesk_RepliesAreRoutedPerMessage` 인라인 | **두 번째 답을 먼저 쓴다** — 순서를 뒤집지 않으면 라우팅이 도착 순서가 아니라 id 기준임을 증명하지 못한다 |
| `data-plane/cmd/agent/manager_monitor_claude_test.go` `TestClaudeMonitorTurnIsTheLanesOwn` doc | AC-N11 포인터와 「모니터 레인이 Codex 모니터와 같은 서버·같은 레인 주소를 쓴다」는 계약 — argv 의 URL 만으로는 레인 주소 규칙이 잘리지 않는다 |
| 같은 파일 K3s MCP 주소 인라인 | 레인 고유 K3s MCP 주소가 db·scheduler 와 같은 규칙인 이유와 승인 대상 도구가 이 레인 표면에서 빠지는 이유 — `k3s_mcp_lane.go` 와 AC-J6 포인터 |
| 같은 파일 스킬 설치 인라인 | 스킬 이름이 Codex 레인 이름을 그대로 쓰는 이유(Claude Code 가 그 이름으로 찾는다)와 이 레인에 Codex 설정을 쓰지 않는 이유 |
| 같은 파일 사이드카 인라인 | 토큰 없는 사이드카에서 K3s MCP 와 갱신이 함께 빠지는 이유와 Codex 레인과 결과가 같은 이유 |
| 같은 파일 `TestManagerMonitorTokenReachesOnlyTheMonitorsRunner` doc | C3 예외가 **모니터 레인의 프로세스 하나**에만 걸리는 이유 — 토큰이 다른 러너에게 상속되지 않고 마스킹된다 |
| 같은 파일 restore 모드 인라인 | restore 모드로 뜨는 이유 — 부재한 프록시를 기다리다 기동이 멈추기 때문 |
| 같은 파일 `claudeToolUse` doc | Claude Code 2.1.345 가 Agent SDK 로 찍는 줄의 모양 — 세션 페이지가 라벨 붙은 텍스트 파트로 오고 `tool_use_result` 가 전체를 들고 있는 것. 픽스처를 고치려면 이 형식이 필요하다 |
| 같은 파일 `TestClaudeMonitorLeavesTheWorkerReceipt` doc | AC-N18 포인터와 「플랫폼은 워커의 결과를 모니터 자신의 쓰기가 남긴 영수증으로 모은다」는 계약 |
| 같은 파일 `TestClaudeMonitorPublishesWordsAndToolNamesOnly` doc | AC-N16 포인터와 「호출의 인자·결과·실패 문자열은 싣지 않는다」는 제외 계약 |
| 같은 파일 `TestPluginRefreshReachesAClaudeMonitor` doc | AC-J7 포인터와 「한 번의 clone 이 두 레인에 각자 읽는 디렉터리로 간다」는 계약 |

## 판단이 갈린 것

- **`codex_steer_test.go` 의 AC 포인터만 남긴 doc 2건**(`TestSteerDesk_AppliedRoundTrip` · `assertSlotMount` 는 아니고 auth_pool 쪽도 같은 꼴이다)을
  줄이지 않고 지우지 않았다. 「AC 를 가리키는 포인터」는 그 테스트가 어느 AC 를 증명하는지를 말해 주므로 값이 있지만,
  나머지 문장은 테스트 이름과 본문 단언이 이미 말하는 것이었다. 이전 패스(`api_test.go` · `workload_type_test.go`)가
  같은 형태에서 포인터만 남긴 것과 같은 기준이다.
- **`monitor.test.mjs` 의 「결과 이벤트」 주석을 남겼다.** 테스트의 마지막 두 단언(`input.closed` 가 false 인지)은
  그 주석이 없으면 「result 가 오면 턴이 닫힌다」로 읽힌다 — 지우면 오독을 부르는 주석이라 남겼다.
- **`manager_monitor_claude_test.go` 의 `TestClaudeMonitorTurnIsTheLanesOwn` doc 의 「never resumes」를 지우지 않았다.**
  이 테스트는 resume 플래그와 프롬프트 자리에 둘 다 `"--resume"` 를 넣어 모니터 레인이 그 플래그를 무시하는지 확인한다.
  주석이 없으면 기대 argv 의 `"--resume"` 가 모순으로 보인다 — 이 판단은 `argv` 가 resume 인자를 버리는
  `manager_monitor_claude.go` 의 코드에 대조해 확인했다.

## 코드 동작은 변하지 않았다

비-주석·비-공백 줄이 판정 전후 **바이트 동일**이다. 제거한 것은 주석 줄뿐이고 실행 경로에 손대지 않았다.
테스트 함수 이름·본문·단언 메시지는 그대로다.

## 남는 것

**이 슬라이스 밖이다.** 미담당 L 40행·1,136줄과 E 13행·48줄은 열린 PR이 손대는 파일 위에 있어 definition
「판정 슬라이스」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 이 패스에서 뺐다.
열린 PR 이 머지되거나 닫히면 그 행들은 다시 미담당이 되고 다음 판정 슬라이스가 가져간다.
D 표면 6행·190줄은 열린 PR head 원장에서 `완료` 행으로 올라가 있어 열린 형제 task 가 맡고 있다.