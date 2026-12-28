# 2026-12-10 — 세션 스케줄러 축 · 웹 화면·e2e 축 주석 필요성 판정 (rct_20261109-0001)

`tbm_session-platform-comment-necessity` 의 판정 슬라이스다. 2026-11-09 트리거가 만든 **세션 스케줄러
축**(AC-P1~P4 · AC-N11)과 그 옆의 **codex-chat 슬롯 풀**·**승인 게이트 하네스**·**AppShell** 행,
그리고 예산을 다 채우기 위해 더한 **웹 화면·e2e 축** 5행(20줄)을,

모델 정의 「판정 슬라이스」의 예산(400줄) 안에서 **400줄**을 통째로 읽어 판정했다.

**판정 결과 — 400줄 판정, 제거 241 · 유지 159.**

이 패스가 건드린 **코드 줄은 하나뿐**이고 그것도 코드를 지운 것이 아니다 —
`data-plane/cmd/agent/scheduler_lane_test.go` 의 `fixture.sched.tick(ctx)` **줄 끝 주석**
(`// a loop's first round is due at once`)만 지웠다. 코드 본문은 그대로다.
앞선 시도는 줄 전체를 지워 `TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt` 를 20초 타임아웃으로
떨어뜨렸고 required status check `pr-gate` 가 실패했다 — 2026-12-28 재측정에서 **코드 줄을 되살렸다.**
그 밖의 비주석 변경은 `gofmt` 의 필드 정렬(공백뿐)이다.


해소 방향은 하나다 — **코드는 main 쪽, 주석은 이 패스의 필요성 판정 쪽**이다. main 이 이름을 바꿔도
(세션 DB → 매니저 작업 DB, `httpSchedulerAgent` → `schedulerAgent`, `session_db_mcp.go` →
`manager_work_db_mcp.go`) 판정 대상은 같은 자리다. 합친 트리 실측 기준으로 수치를 다시 셌다.

| 파일 | main 기준 줄 (L+E) | 제거 | 유지 | 판정 후 남은 줄 |
| --- | ---: | ---: | ---: | ---: |
| `data-plane/cmd/agent/scheduler.go` | 159 | 102 | 57 | 57 |
| `data-plane/cmd/agent/scheduler_agent.go` | 18 | 3 | 15 | 15 |
| `data-plane/cmd/agent/scheduler_test.go` | 75 | 59 | 16 | 16 |
| `data-plane/cmd/agent/scheduler_lane_test.go` | 51 | 36 | 15 | 15 |
| `control-plane/internal/service/schedule_idle_test.go` | 6 | 2 | 4 | 4 |
| `control-plane/test/harness_approval_gate_test.go` | 25 | 8 | 17 | 17 |
| `data-plane/cmd/agent/codex_test.go` | 44 | 27 | 17 | 17 |
| `web/src/app/AppShell.tsx` | 2 | 0 | 2 | 2 |
| `web/src/screens/RepoAccess.tsx` | 2 | 0 | 2 | 2 |
| `web/vite.config.ts` | 3 | 0 | 3 | 3 |
| `web/e2e/codex-workload-1-agent-type.spec.ts` | 3 | 1 | 2 | 2 |
| `web/e2e/codex-task-workload-1-agent-type.spec.ts` | 4 | 1 | 3 | 3 |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` | 8 | 2 | 6 | 6 |

제거 수치에는 **줄 끝 주석(E 표면)** 이 함께 세었다 — `scheduler_test.go` 9줄·`scheduler_lane_test.go` 1줄.
그 두 파일의 E 표면 행은 주석이 0줄이 되어 **원장에서 행 자체를 지웠다.**
합계는 **제거 241줄 · 유지 159줄 = 400줄 판정**이다(정의 「판정 슬라이스」 예산 400줄을 다 썼다).
`main 기준 줄` 열은 L·E 표면을 합친 값이다 — `scheduler_test.go` 75줄 = L 66 + E 9, `scheduler_lane_test.go` 51줄 = L 50 + E 1.

## 무엇을 제거했는가

지배 형태는 하나다 — **AC·문서의 사본**. 이 축의 주석 대부분은 `docs/prd/session-scheduler.md`
(AC-P1~P4, 80줄)와 `docs/prd/approval-gate.md`(AC-F2~F6)의 문장을 옮겨 적은 것이었다. 정책의
운영 규칙 「포인터는 남기고, 포인터가 가리키는 내용의 사본은 지운다」가 그대로 적용된다.

| 자리 | 제거한 이유 |
| --- | --- |
| `data-plane/cmd/agent/scheduler.go` · scheduleKind | AC-P1·AC-P2·AC-P4의 서술이 docs/prd/session-scheduler.md(80줄)에 축자로 있다 — 레인 주소가 목적을 정함(AC-P4 1번)·회차 소유가 접수 번호(AC-P4 3번)·예약은 프로세스 메모리에만 산다(AC-P1)의 세 단락이 문서와 문장 단위로 같다 |
| `data-plane/cmd/agent/scheduler.go` · schedule | 역할이 주소에 들어가는 이유가 AC-P4 1번(「주소�� 관리 설정에 있어 모델이 바꿀 수 없다」)의 사본 |
| `data-plane/cmd/agent/scheduler.go` · schedulerAgent | 재시작한 레인이 예약 id를 지킨다는 말이 AC-P4 5번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · scheduler | dest() 가 레인 role 을 돌려준다는 서술은 함수 이름·본문 그대로 — AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · scheduler | 회차가 접수 번호로 끝나는지, 레인이 접수 번호를 못 발급하면 큐 상태로 정리하는지가 AC-P4 3·6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · newScheduler | ticket 이 「전달은 정확히 한 번」의 뜻이라는 말이 AC-P4 3번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · newScheduler | owner 가 회차 시작 시점 예약 소유자라는 서술은 코드의 대입문 그대로 — AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · newScheduler | nextSet 이 무슨 플래그인지는 필드 이름이 말하고, why 는 AC-P2 의 사본 |
| `data-plane/cmd/agent/scheduler.go` · run | 거절하면 접수 번호가 없어 회차가 걸리지 않아 재시도가 중복이 되지 않는다는 논리가 AC-P4 3번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · tick | reaches 의 의미는 함수 이름이 말하고 「짝이 없는 파드에는 물어볼 수 없다」는 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · tick | 레인마다 따로 센다는 말이 AC-P4 2·7번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · settle | 레인별 처리의 서술이 AC-P2·AC-P4 의 사본 |
| `data-plane/cmd/agent/scheduler.go` · start | 접수 번호로 회차 종료 판단·거절 세 종류의 의미가 AC-P4 3·5번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · start | 큐 상태로 회차를 정리하는 규칙이 바로 아래 조건식과 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · earliestLocked | 라운드 선점·반환 규칙이 AC-P2(「한 번에 하나」)와 코드의 대입문 그대로 |
| `data-plane/cmd/agent/scheduler.go` · finishRunLocked | 거절 시 회차가 걸리지 않는다는 논리가 AC-N11 6번·AC-P4 3번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · scheduleView | expireLocked 이 무엇을 하는지는 이름과 코드가 그대로 말한다 |
| `data-plane/cmd/agent/scheduler.go` · runLocked | earliestLocked 의 의미는 이름과 코드가 그대로 말한다 |
| `data-plane/cmd/agent/scheduler.go` · viewLocked | 다음 회차 계산의 세 갈래가 AC-P2(「다음 회차」)의 사본 |
| `data-plane/cmd/agent/scheduler.go` · scheduleOnce | 구분선(장식) |
| `data-plane/cmd/agent/scheduler.go` · scheduleOnce | 레인당 회차 하나라는 규칙이 AC-P2 의 사본 |
| `data-plane/cmd/agent/scheduler.go` · add | 이름 있는 거절을 조용한 폴백보다 택하는 이유가 AC-P4 1번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · cancel | 한계가 레인이 아니라 세션의 것이라 두 대화가 함께 쓴다는 말이 AC-P1·AC-P4 7번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · parseLoopDelay | 소유가 역할로 따르고 재시작한 모니터도 자기 루프를 끝낼 수 있다는 말이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · parseISODuration | laneDescription 의 역할은 이름과 코드가 그대로 말한다 |
| `data-plane/cmd/agent/scheduler.go` · isoDuration | 죽은 회차가 살아 있는 루프의 주기를 옮길 수 없다는 논리가 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · formatScheduleTime | 자기 레인의 예약만 보이는 이유가 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · schedulerToolDefinitions | 자연어를 해석하지 않는다는 말이 AC-P1(「입력은 해석하지 않는다」)의 사본 |
| `data-plane/cmd/agent/scheduler.go` · serveMCP | callTool 이 도구 하나를 돌린다는 서술은 이름·본문 그대로 |
| `data-plane/cmd/agent/scheduler.go` · reaches | 목적지를 인자로 받지 않는다는 말이 AC-P4 1번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · turnState | 대화가 하나인 세션의 주소가 무엇인지가 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · turnState | schedulerAgent 가 이 파드의 레인들을 한다는 서술은 이름·본문 그대로 |
| `data-plane/cmd/agent/scheduler.go` · schedulerLaneMCPURL | 모니터가 없으면 사람의 채팅으로 조용히 도는 대신 거절한다는 말이 AC-P4 1·6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · schedulerLaneMCPURL | 부모 레인이 에이전트 경로를 그대로 두어 단일 대화 세션이 전에 닿던 것에 닿는다는 말이 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler.go` · schedulerLaneMCPURL | 접수 번호를 못 발급하는 레인 때문에 큐 상태로 정리한다는 말이 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerReporter | schedulerReporter 의 정체가 타입 이름과 필드 대입문 그대로 |
| `data-plane/cmd/agent/scheduler_agent.go` · serveAgentScheduler | 응답 형태와 「스케줄러가 없으면 0」이 함수 이름·본문 그대로 |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerStateURLFor | 회수가 읽는 예약 수가 레인이 아니라 파드의 것(AC-P3)과 그 이유가 AC-P4 7번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · fakeSchedulerLane | fakeSchedulerLane 의 정체가 필드 이름과 타입이 그대로 말한다 |
| `data-plane/cmd/agent/scheduler_test.go` · finishTurn | finishTurn 이 무엇을 하는지는 이름과 본문이 그대로 말한다 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerSelfPacedLoop | 두 분을 요청한 뒤 끝난다는 서술이 코드 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerSelfPacedLoop | 아무것도 부르지 않는 실행이므로 기본 간격이 적용된다는 서술이 코드 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerRunsThroughTheAgentQueue | 회차가 실제 큐를 거쳐 POST /write 로 들어가 접수 번호로 정리된다는 서술이 AC-P2·AC-P4 의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · newPairedTestScheduler | 접수 번호가 회차를 정리했고 두 가지가 함께 단언된다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestEachLanesSchedulesRunInThatLane | 등록 주소가 목적지를 정한다는 서술이 AC-P4 의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestEachLanesSchedulesRunInThatLane | 사람이 대화 중이라는 서술이 테스트 설정 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestEachLanesSchedulesRunInThatLane | 두 번 틱해도 회차가 두 번 가지 않는다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestALaneRefusingARoundDoesNotPauseTheOther | 사람의 턴이 끝나고 부모의 회차가 부모로 간다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestALaneRefusingARoundDoesNotPauseTheOther | 한 레인의 회차가 다른 레인을 막지 않는다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestALaneRefusingARoundDoesNotPauseTheOther | 한 레인의 거절이 다른 레인을 멈추지 않는다는 서술이 AC-P4 2번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestOnlyTheOwningLanePacesOrCancelsASchedule | 거절이 그 레인을 재시도 지연만큼만 붙든다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestOnlyTheOwningLanePacesOrCancelsASchedule | 소유한 레인만 조회·조율·취소할 수 있다는 서술이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestOnlyTheOwningLanePacesOrCancelsASchedule | 각 레인이 자기 예약만 본다는 서술이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestARoundIsPacedByTheRunThatOwnsIt | 비교·교환으로 회차의 다음 시각이 결정된다는 서술이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestARoundEndsWhenTheLaneItRanInRestarts | 거절이 다음 실행 시각을 바꾸지 않았다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestARoundEndsWhenTheLaneItRanInRestarts | 재시작한 모니터도 자기 모니터라는 서술이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestARoundIsSettledFromTheQueueWhenALaneIssuesNoReceipt | 레인이 재시작하면 회차가 정리되고 예약은 남는다는 서술이 AC-P4 5번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestAMonitorScheduleIsRefusedWithoutAMonitorLane | 접수 번호 없는 레인의 회차 정리가 큐 상태로 된다는 서술이 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLaneAddresses | 모니터가 없으면 사람의 채팅으로 떨어지지 않고 거절한다는 서술이 AC-P4 1번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLaneAddresses | 짝을 켜지 않은 매니저도 자기 예약을 받는다는 서술이 AC-P4 6번의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLaneAddresses | 이 테스트가 무엇을 보는지 나열한 부분이 테스트 이름과 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLaneAddresses | 주소를 경로 자르기로 얻지 않는다는 서술이 scheduler_agent.go 의 같은 설명(①)과 AC-P3 의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · schedulerPairFixture | 무모의(real) 구성과 「모니터의 감시가 사람 채팅에 닿지 않는다」는 목적이 AC-P4 검증 방법 문단의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · schedulerPairFixture | schedulerPairFixture 의 정체가 타입 이름과 같다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · newSchedulerPairFixture | monitorTurns 의 정체가 필드 이름과 같다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · newSchedulerPairFixture | parentTurns 의 정체와 기대가 필드 이름·단언문 그대로 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestAMonitorsScheduleRunsInTheMonitorAndNowhereElse | 모니터 주소로 등록한 예약이 모니터 대화에만 닿는다는 서술이 AC-P4 검증 방법의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestAMonitorsScheduleRunsInTheMonitorAndNowhereElse | 아무것도 due 하지 않을 때 틱이 아무것도 하지 않는다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestAMonitorsScheduleRunsInTheMonitorAndNowhereElse | 라운드가 하나만 모니터에 닿았다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 회차가 모니터 대화에만 있다는 서술이 AC-P4 의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 사람의 채팅에 아무것도 없다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 부모에게 넘기지 않았다는 서술이 단언문 그대로 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 자체 페이싱 루프의 다음 회차가 소유 런만 정한다는 서술이 AC-P2·AC-P4 의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 사라진 런이 살아 있는 루프를 움직이지 못한다는 서술이 AC-P4 4번의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · mcpCallRefusal | 라운드의 시각이 그대로 남고 기본 간격이 덮지 않는다는 서술이 AC-P2 의 사본 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · mcpCallRefusal | 부모는 모니터의 루프를 끝낼 수 없다는 서술이 AC-P4 4번의 사본 |
| `control-plane/internal/service/schedule_idle_test.go` · TestScheduleHoldIsReaperOnlyAndFailsOpen | 예외가 유휴 트리거에만 속하고 답을 못 읽으면 파드를 붙들 수 없다는 말이 AC-P3 의 사본 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | 게이트가 타입의 능력이지 타입 자체가 아니라는 설명과 minimax-code 가 오늘의 유일 타입이라는 사실이 docs/prd/approval-gate.md(AC-F1 폐기·AC-G6)의 사본 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | gatedWorkloadType 의 정체가 필드 이름·값과 같다 |
| `control-plane/test/harness_approval_gate_test.go` · gatedHelperContainers | gatedHelperPorts 의 정체가 이름과 리터럴이 그대로 말한다 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | gatedHelperContainers 의 정체가 이름과 리터럴이 그대로 말한다 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexArgvAndResume | 한 write 가 세션 워크스페이스의 러너 실행 하나라는 서술이 AC-J2 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexMonitorLaneStartsEveryTurnFresh | 모니터 레인은 매 턴 새 대화로 시작한다는 서술이 AC-N11 11번의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestRenderCodexConfig | 관리형 설정이 고정하는 항목들의 목록이 AC-J5 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestRenderCodexConfigRegistersManagerWorkDB | 매니저 작업 DB 를 db 서버로 등록한다는 서술이 AC-N6 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestNewCodexWorkloadFromEnvAcceptsPreviousName | 2026-11-17 개名前 이전의 control plane 이 남긴 이름을 읽어야 한다는 내용이 AC-J1 의 사본이고 날짜 이력이 남는 작업 흔적이다 |
| `data-plane/cmd/agent/codex_test.go` · TestNewCodexTaskWorkloadFromEnv | 옛 이름에서도 규칙이 느슨해지지 않는다는 서술이 AC-J1·AC-M4 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestNewCodexTaskWorkloadFromEnv | codex-task 의 시작 규칙이 AC-M2·AC-M4 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexEnsureHome | ensureHome 이 무엇을 설치·등록하고 어떻게 격하하는지가 AC-J5·AC-J6 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexStreamProjector | 투영이 무엇을 남기고 무엇을 버리는지가 AC-J2 의 사본 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexArchiveRestoreRoundTrip | 아카이브가 HOME·로그인·스레드를 싣고 복원된 파드가 설정을 다시 쓴다는 서술이 AC-J3·AC-J4 의 사본 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerOnceRunsWhenIdleAndOnlyOnce | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerOnceRunsWhenIdleAndOnlyOnce | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerFixedLoopSkipsOverrunSlots | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerFixedLoopSkipsOverrunSlots | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerRunEndsOnAgentRestartAndRetriesFailedWrite | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLoopExpires | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLoopExpires | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestARoundEndsWhenTheLaneItRanInRestarts | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_test.go` · TestAMonitorScheduleIsRefusedWithoutAMonitorLane | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt | 줄 끝 주석이 바로 앞 코드와 같은 말(코드 재진술) |

## 무엇을 남겼는가

일괄 제거로 기울지 않도록, **유지가 옳다고 재확인한 자리**를 같은 밀도로 적는다. 유지한 주석마다
필요 사유 한 문장을 남긴다 — 「유지는 기록으로 끝난다」.

| 자리 | 필요 사유 |
| --- | --- |
| `data-plane/cmd/agent/scheduler.go` · scheduleKind | 파일 머리 — 「이 파일이 무엇인가」와 원본(PRD) 포인터. 삭제하면 다음 사람이 PRD를 찾을 곳이 사라진다 |
| `data-plane/cmd/agent/scheduler.go` · scheduleKind | 대칭 모듈(control-plane/internal/adapter/k8s)의 상수 이름과 어긋나면 안 되는 제약 — 어느 문서에도 없고 코드만으로는 대칭 대상을 알 수 없다 |
| `data-plane/cmd/agent/scheduler.go` · schedule | 내보낸 식별자의 doc 첫 줄(Go 관례) + 매니저 작업 DB와 같은 주소 모양이라는 사실과 그 포인터(manager_work_db_mcp.go) |
| `data-plane/cmd/agent/scheduler.go` · schedulerAgent | owner 의 영값이 「대화가 하나인 세션」을 뜻한다는 사실 — 코드가 빈 owner 를 그대로 두는 이유를 말하지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · newScheduleID | 이 구조체가 어느 엔드포인트의 응답인지 가리키는 포인터(scheduler_agent.go) |
| `data-plane/cmd/agent/scheduler.go` · run | 인터페이스가 호출마다 레인을 받는 이유(암묵적 목적지는 회차마다 한 번 틀릴 수 있다) — 로컬 계약이고 문서에 없다 |
| `data-plane/cmd/agent/scheduler.go` · run | 상태 이름이 사는 파일(turn_ticket.go) 포인터 |
| `data-plane/cmd/agent/scheduler.go` · settle | 에이전트 호출이 락 밖에서 도는 이유(도구 호출이 레인을 기다리지 않는다) — 코드만으로는 이 설계 목적을 알 수 없다 |
| `data-plane/cmd/agent/scheduler.go` · start | 레인 처리 순서를 고정한 이유(같은 시각에 due 인 두 레인의 처리 순서가 예측 가능해야 한다) — 정렬만 하고 이유를 말하지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · scheduleIDArgs | 이 상태가 어느 엔드포인트 응답인지 가리키는 포인터(AC-P3) |
| `data-plane/cmd/agent/scheduler.go` · schedulerToolDefinitions | 이 함수가 받는 ISO 8601 기간 부분집합(PnDTnHnMnS·정수만)이 PRD 에 없는 로컬 규약 |
| `data-plane/cmd/agent/scheduler.go` · serveMCP | 도구가 거절한 인자와 깨진 호출을 다른 결과로 나뉘는 이유(모델이 사유를 읽어야 한다) — 분기만으로는 이 차이가 드러나지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · reaches | 이 서버가 매니저 작업 DB MCP 와 같은 JSON-RPC-over-POST 모양이라는 대조 포인터 |
| `data-plane/cmd/agent/scheduler.go` · turnState | 스케줄러 경로를 프록시보다 먼저 매칭하는 이유(오염된 경로가 K3s MCP 프록시로 새지 않는다) — 매칭 순서의 안전성은 코드에 드러나지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · turnState | 레인들이 한 리스너·경로 접두사로 나뉘어 포트가 하나뿐이라는 사실과 포인터(manager_lane.go) — 어디까지 열렸는지가 코드에 없다 |
| `data-plane/cmd/agent/scheduler.go` · schedulerLaneMCPURL | 회차의 출력은 레인의 대화 것이고 사이드카는 사본을 들지 않는다는 설계 — 코드로는 읽히지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · schedulerLaneMCPURL | 매니저 작업 DB 대응 유도(managerWorkDBLaneMCPURL)와의 대칭, 그리고 다른 경로에서 만든 주소를 거절한다는 규칙 — 왜 추측하지 않기로 했는지가 코드에 없다 |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerReporter | 이 파일의 두 loopback 엔드포인트(GET /queue·GET /scheduler)가 어느 AC 의 경로인지 가리키는 색인 — 엔드포인트 이름은 코드에 있어도 AC 매핑은 없다 |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerReporter | 에이전트 프로세스 재시작이 epoch 를 바꾸어 기다리던 회차가 끝난다는 사실 — 레인 재시작(AC-P4 5번)과 다른 경로라 문서에 없다 |
| `data-plane/cmd/agent/scheduler_agent.go` · queueState | idle 의 판정 기준(턴·큐·워커·수용 합)이 AC-P2(「도는 턴이 없고 큐가 비어 있을 때」)보다 좁다 — narrower 인 이유가 코드에 없다 |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerMCPURLFromEnv | 환경 변수 이름과 그 주소가 loopback 이어야 하는 이유(코드만으로는 어떤 주소가 유효한지 드러나지 않는다) |
| `data-plane/cmd/agent/scheduler_agent.go` · schedulerStateURLFor | 주소의 경로를 잘라 내지 않고 호스트에서 다시 만드는 이유 — 레인 주소가 MCP 경로 뒤에 레인·런을 얹기 때문에 끝이 아닌 접미사를 자르면 레인이 남는다 |
| `data-plane/cmd/agent/scheduler_test.go` · fakeSchedulerAgent | 가짜 에이전트가 레인 하나씩 대화·접수 번호를 흉내 낸다는 사실과 포인터(turn_ticket.go) — 픽스처가 진짜와 어디까지 같은지의 근거 |
| `data-plane/cmd/agent/scheduler_test.go` · fakeSchedulerLane | 거절이 레인별로 격리된다는 사실(한 대화의 거절이 다른 대화와 무관) — AC-P4 2번과 같은 말이지만 이 픽스처의 계약 |
| `data-plane/cmd/agent/scheduler_test.go` · fakeSchedulerLane | 접수 번호를 발급하지 못하는 레인이라는 픽스처 상태와 그것이 뜻하는 정리 방식 |
| `data-plane/cmd/agent/scheduler_test.go` · at | 레인 기록이 요청 때 만들어져 테스트가 쓰는 레인만 말한다는 사실 |
| `data-plane/cmd/agent/scheduler_test.go` · restart | 재시작한 레인이 새 epoch·빈 큐·예전 턴을 가리키지 않는 접수 번호를 갖는다는 픽스처 계약 |
| `data-plane/cmd/agent/scheduler_test.go` · TestEachLanesSchedulesRunInThatLane | 두 레인을 가진 파드 위의 스케줄러라는 픽스처 정체와 레인 주소가 지는 정체 |
| `data-plane/cmd/agent/scheduler_test.go` · TestSchedulerLaneAddresses | 틀린 레인 주소가 뒤쪽 프록시로 넘어가지 않고 이름으로 거절된다는 사실 — 경로 검증의 목적이 코드에 없다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · schedulerPairFixture | 두 레인이 도는 파드 위의 목적지 시험이라는 파일의 정체(AC-P4 포인터) |
| `data-plane/cmd/agent/scheduler_lane_test.go` · newSchedulerPairFixture | 두 레인의 주소가 플랫폼이 파는 방식 그대로 파생되었다는 사실 — 상수를 복사해 쓰는 이유 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · newSchedulerPairFixture | 부모 턴을 거절하지 않고 기록하는 설계(사람의 채팅에 떨어진 회차를 그대로 보이게 하려 함) — 왜 그렇게 했는지가 코드에 없다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · newSchedulerPairFixture | 사이드카가 매니저 작업 DB 앞에 있고 인계 경로가 준비돼 있다는 사실(인계가可用했는데 쓰이지 않았음을 단언) — 구성의 목적이 코드에 없다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestAMonitorsScheduleRunsInTheMonitorAndNowhereElse | 인계가 어떤 경로로 일어나는지 가리키는 포인터(session_work_lane.go) |
| `data-plane/cmd/agent/scheduler_lane_test.go` · TestAMonitorsScheduleRunsInTheMonitorAndNowhereElse | 접수 번호가 회차를 정리하는 시점이 레인의 카운터보다 앞서고 틱이 늘어도 하나뿐이라는 사실 — 단언문만으로는 이 순서를 알 수 없다 |
| `data-plane/cmd/agent/scheduler_lane_test.go` · mcpCallRefusal | 거절 응답이 모델이 읽을 사유를 담아 돌려주는지(도구가 멈추는 게 아니라 답하는지) — 단언문만으로는 드러나지 않는다 |
| `control-plane/internal/service/schedule_idle_test.go` · scheduleReportingAgent | 원본 포인터(docs/test/session-scheduler.md 시나리오 3)와 클러스터 없이 고정할 수 있는 범위라는 사실 |
| `control-plane/internal/service/schedule_idle_test.go` · newScheduleIdleService | AC-P3 포인터 — 예약이 남아 있는 동안의 보류와 그 해제 |
| `control-plane/internal/service/schedule_idle_test.go` · TestSchedulesHoldTheIdleCountAndReleaseIt | 다른 타입은 에이전트가 말해도 요구하지 않는다는 불변식 — 코드에 드러나지 않는다 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | 이 파일군이 함께 쓰는 것(어느 타입을 띄우고 헬퍼 파드를 어떻게 찾는가)을 한 줄로 — 다음 네 단락은 그 두 사실의 PRD 사본 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | AC-G3 포인터 + 헬퍼 파드 프로바이더 프록시가 읽는 두 리소스 + kind 오버레이 경로(deploy/overlays/e2e/minimax-code.yaml) |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | AC-G1 포인터 — 워크로드 컨테이너의 model 변수 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | 상수를 가져오지 않고 그대로 적는 이유(이 스위트가 배포된 진짜 상태를 단언하므로 이름이 바뀌면 깨져야 한다) — 문서에 없고 이 대여 선택의 이유만 코드에 있다 |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | 배포 파드 스펙의 이름을 그대로 쓴다는 사실과 그 이유(위와 동일), 그리고 두 게이트 포트와 타입 자신의 포트의 구분(AC-F4·AC-G5) |
| `control-plane/test/harness_approval_gate_test.go` · gatedHelperContainers | AC-G6 포인터 + 게이트의 두 포트 이름(helperProxyPort·sessionMCPPortText) |
| `control-plane/test/harness_approval_gate_test.go` · helperPodsFor | 세션 id 와 파드 역할을 함께 골라야 「이 헬퍼 파드가 이 세션 것」이 관측된다는 이유 — 헬퍼를 공유하면 양쪽에서 잡힐이라는 설명 |
| `data-plane/cmd/agent/codex_test.go` · tomlCheck | 이 도우미가 읽는 TOML 부분집합과 「그 밖은 실패시키는 것이 요점」이라는 이유 — 렌더러가 넘기는 모양이 코드에 없어 부분집합을 알 수 없다 |
| `data-plane/cmd/agent/codex_test.go` · tomlUnquote | 기본 문자열 해석이 거절하는 것(제어문자·TOML 이 정의하지 않은 이스케이프) — 규칙이 코드에 없다 |
| `data-plane/cmd/agent/codex_test.go` · TestRenderCodexConfigOTel | 수집기가 있으면 로그·트레이스 경로가 둘이고 지표는 꺼지며 없으면 [otel] 자체가 없다는 결과 규칙 — 설정 렌더링 규칙이 코드에 없다 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexOTelRunEnv | 레인마다 인스턴스가 따로이고 토큰이 헤더로만 가 archived 설정에 남지 않는다는 불변식 — 어디까지 폐기되는지가 코드에 없다 |
| `data-plane/cmd/agent/codex_test.go` · TestTOMLStringEscapes | 모든 값이 인코더를 지나므로 hostile 경로가 키를 늘리지 못한다는 보안 성질 |
| `data-plane/cmd/agent/codex_test.go` · TestNewCodexWorkloadFromEnv | AC-N6 포인터 |
| `data-plane/cmd/agent/codex_test.go` · TestNewCodexWorkloadFromEnv | AC-J1 포인터 |
| `data-plane/cmd/agent/codex_test.go` · TestCodexSkillsFromSeed | 설치되는 것이 스킬뿐이고 이름 규칙(<plugin>--<skill>)과 무엇이 제외되는지 — 이름 규칙은 코드에 없다 |
| `data-plane/cmd/agent/codex_test.go` · TestRunAgentSubcommandRendersConfig | 이미지 빌드 표면 검사가 이 렌더링을 대상으로 한다는 포인터 |
| `web/src/app/AppShell.tsx` · RepoAccessBadgeContext | 승인 게이트 뒤의 타입을 서버 카탈로그가 정한다는 사실과 그 포인터(workloadKind.ts), 그리고 실패 시 출하 시점 시드가 남는다는 폴백 결과 — 어느 쪽도 코드에 없다 |

## 남기는 포인터

지운 자리에 남은 것은 전부 **어디를 보면 되는지**만 말하고 내용을 옮기지 않는다.

- `scheduler.go` 파일 머리 · `scheduler.go` `schedulerRun` · `scheduler.go` `dest` → `docs/prd/session-scheduler.md`(AC-P1~P4)
- `scheduler.go` `ownedLocked` · `scheduler.go` `errLaneNotHere` → 같은 문서의 AC-P4 1·4번
- `scheduler_agent.go` 파일 머리 · `scheduler_agent.go` `serveAgentScheduler` → 같은 문서의 AC-P2·AC-P3
- `scheduler_test.go` · `scheduler_lane_test.go` 파일 머리 → 같은 문서의 AC-P2·AC-P4 검증 방법
- `schedule_idle_test.go` → `docs/test/session-scheduler.md` 시나리오 3
- `harness_approval_gate_test.go` 파일 머리 → `docs/prd/approval-gate.md` AC-F2~F6
- `codex_test.go` AC-* 주석 → 해당 PRD 의 AC 번호

## 다른 축과 겹치지 않는다
이 패스가 손댄 8개 파일 중 7개는 **열린 형제 PR**(#272·#279·#282·#283)이 건드리는 파일과 **0겹**이다.
같은 모델의 열린 형제 task `rct_20261105-0001`(PR #272)·`rct_20261106-0001`(PR #279)·
`rct_20261107-0001`(PR #282)·`rct_20261108-0001`(PR #283) 와도 파일이 겹치지 않는다 — 정의
「좁히는 사유가 아닌 것」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」를 근거로
이 축을 골랐다.

**`data-plane/cmd/agent/scheduler.go` 만 겹친다** — 2026-12-17T02:41Z 에 열린 **PR #505**
(AC-P5 모니터 정기 회차)가 이 파일에 새 주석을 더한다(`standing` 필드 doc·`expireLocked`·
`viewLocked`·`cancel`). 그 PR 은 주석을 **더한** PR 이므로 원장 규칙대로 자기 파일의 행을 갱신하고
판정 칸을 `—` 로 되돌린다(그 PR 의 원장 변경: 159줄 `7b6e7bb69e9b`·`—`) — **판정 자체는 이 패스가
맡는다.** 두 PR 이 같은 행을 만지므로 **나중에 머지는 쪽이 그때의 main 을 재측정해 줄 수·지문·
판정 칸을 갱신한다.** 이 패스의 실행 지침 2단계가 그 재측정을 명시한다.

## 2026-12-28 재측정 (main `c6c7942` 병합 · 400줄 예산 채움)

2026-12-26 리뷰가 이 패스를 거부했다. 거부 사유는 둘이었다.

1. **PR 이 주석이 아닌 기능 코드 한 줄을 지웠다** — `data-plane/cmd/agent/scheduler_lane_test.go` 의
   `fixture.sched.tick(ctx) // a loop's first round is due at once` 한 줄 전체가 사라져
   `TestTheMonitorsRoundSetsItsOwnNextRoundAndEndsIt` 가 20.02초 타임아웃으로 죽고,
   required status check `pr-gate` 가 실패했다. **2026-12-28 에 코드 줄을 되살렸다** —
   `fixture.sched.tick(ctx)` 는 남기고 줄 끝 주석만 지웠다. 이 패스 파일 머리에도 남아 있던
   「주석이 아닌 줄을 하나도 건드리지 않았다」 는 **거짓**이었다. 이제 위 머리 문단대로 고쳤다.
2. **400줄 예산을 다 채우지 않았다** — 앞선 시도는 364줄만 가져가고 36줄을 남겼다. 사유로 든
   「열린 PR 이 겹친다」 중 `deploy/overlays/e2e/minimax-code.yaml`(17줄)만 실측과 어긋났다 —
   그 행은 2026-12-11 에 이미 `완료` 로 판정되어 **이번 슬라이스의 대상이 아니다**.
   남은 자리를 **웹 화면·e2e 축** 5행(20줄)로 채웠다(아래 「예산」 절).

이번 재측정은 main `c6c7942`(2026-12-28 기준) 위에 `merge --no-ff` 로 얹어 만들었다. 충돌은
`data-plane/cmd/agent/scheduler.go`(main 이 AC-P5 `expireLocked` 설명을 되살렸던 자리)와
`docs/comment-policy/ledger.md`(다른 PR 의 행이 함께 들어온 자리) 2개였다. 해소 방향은 하나다 —
**코드는 main 쪽, 주석 판정은 이 패스 쪽**이다. main 이 되살린 AC-P5 주석(17줄)은 이번에
**처음으로 필요성 시험에 들어갔다** — 전부 유지다(아래 유지 목록).

### 이번에 새로 판정한 자리 (유지)

| 자리 | 필요 사유 |
| --- | --- |
| `data-plane/cmd/agent/scheduler.go` · schedule.standing | `standing` 이 바꾸는 세 가지(만료 없음·모델이 취소 불가·회차 경로가 읽고 쓰는 예약) 와 한 파드가 하나만 갖는다는 사실 — 필드 이름만으로는 이 계약이 드러나지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · expireLocked | 상시 회차에는 만료가 없다는 것과 수명 상한을 두면 「 켜짐」이 조용히 「꺼짐」이 된다는 함정 — 코드만으로는 왜 예외인지 보이지 않는다 |
| `data-plane/cmd/agent/scheduler.go` · viewLocked | 영 시각을 만료로 형식화하면 1년이 되어 「만료 없음」이 사라진다는 포맷 함정 |
| `data-plane/cmd/agent/scheduler.go` · cancel | 상시 회차는 모델이 끝낼 수 있는 것이 아니며 화면의 스위치가 「켜짐」인데 아무것도 없는 상태를 남긴다는 결과 — 거절 사유가 코드에 없다 |
| `data-plane/cmd/agent/scheduler.go` · serveMCP | 상시 회차 경로는 MCP 경로 밖이고 모델이 닿지 않는다는 사실 — 경로 배치가 왜 이런지 코드에 없다 |
| `web/src/app/AppShell.tsx` · RepoAccessBadgeContext | 승인 게이트 뒤의 타입을 서버 카탈로그가 정한다는 사실과 그 포인터(workloadKind.ts), 실패 시 출하 시점 시드가 남는다는 폴백 결과 — 어느 쪽도 코드에 없다 |
| `web/src/screens/RepoAccess.tsx` · 파일 머리 | 이 화면이 자체 로그인 입구를 두지 않는 이유(배포의 ingress forward-auth 가 문 앞이다) — 화면 안에서 로그인을 찾거나 새로 넣게 되는 것을 막는다 |
| `web/vite.config.ts` · dev 프록시 | dev 프록시와 prod `dist/` 임베드가 같은 상대 경로 API 호출을 가능하게 한다는 사실 — 어느 쪽을 고쳐야 두 환경이 같게 유지되는지 코드만으로는 드러나지 않는다 |
| `web/e2e/codex-workload-1-agent-type.spec.ts` · 파일 머리 | 타입 이름 별칭(`codex-manager` · 옛 `codex-chat`·`codex`)과 프롬프트를 보내지 않는 이유(첫 프롬프트가 ChatGPT 기기 로그인을 연다), 그리고 이 시나리오가 어디까지를 보는지 — 코드만으로는 이 경계가 없다 |
| `web/e2e/codex-task-workload-1-agent-type.spec.ts` · 파일 머리 | 프롬프트를 보내지 않는 이유(빈 슬롯의 첫 프롬프트가 기기 로그인을 연다)와 시나리오가 사는 범위(고를 수 있고 추론 수준을 골라 만들어져야 한다) |
| `web/e2e/codex-task-workload-1-agent-type.spec.ts` · 세션 정리 | 이 세션이 풀 슬롯 하나를 쥐어 finally 에서 지워야 다른 스위트에 슬롯이 돌아간다는 사실 — 테스트가 격리되는 근거가 코드에 없다 |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` · 파일 머리 | 테넌트 범위·롤백 분기를 단위 테스트에 맡긴 이유(시나리오 5 의 「단위 수준 보조 검증」) — 이 테스트가 어디까지를 보는지 코드에 없다 |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` · 파일 머리 | 배포 SUT 의 아카이브 저장소가 MinIO(실물 S3)라 매니페스트 쓰기·읽기와 없는 키의 404 가 운영과 같은 SDK 경로를 탄다는 사실 — 왜 e2e 에서 그 경로를 지키는지 코드에 없다 |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` · 단언 | 터미널 에코에 명령 줄 자체도 남으므로 산술 확장을 거친 결과만 찾아야 「명령이 실제로 돌았다」를 단언할 수 있다는 함정 |

### 이번에 새로 판정한 자리 (제거)

| 자리 | 제거한 이유 |
| --- | --- |
| `web/e2e/codex-workload-1-agent-type.spec.ts` · 파일 머리 | 단독 `//` 구분선(장식) |
| `web/e2e/codex-task-workload-1-agent-type.spec.ts` · 파일 머리 | 단독 `//` 구분선(장식) |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` · 파일 머리 | 단독 `//` 구분선(장식) 2줄 |

## 남는 것 / 다음에 열릴 자리
- L 표면의 나머지 미판정 행과 D·E 표면의 나머지는 이 패스의 몫이 아니다 — 정의 「판정 슬라이스」가
  한 task의 상한을 정한다.
- `docs/comment-policy/passes/` 의 유지 목록은 이 파일 하나로 이번 슬라이스의 유지를 모두 담는다.
- **예산 400줄을 다 썼다**(제거 241 · 유지 159). 2026-12-28 재측정에서 36줄이 남던 자리를 **웹 화면·e2e 축**
  5행(20줄 — `web/src/screens/RepoAccess.tsx` 2줄·`web/vite.config.ts` 3줄·
  `web/e2e/codex-workload-1-agent-type.spec.ts` 3줄·`web/e2e/codex-task-workload-1-agent-type.spec.ts` 4줄·
  `web/e2e/lifecycle-5-recover-deleted.spec.ts` 8줄)로 채웠다. 이 5행은 전부 원장 판정 칸이 `—` 이고
  **열린 PR 140개의 변경 파일 목록에 한 곳도 걸리지 않는다**(실측).
  앞선 시도가 남긴 36줄의 사유(「열린 PR 이 겹친다」)가 실측과 어긋났던 건 `deploy/overlays/e2e/minimax-code.yaml`
  하나였다 — 그 행은 2026-12-11 에 이미 `완료` 로 판정되어(패스 `2026-12-11-kind-e2e-sut-slice.md`)
  **이번 슬라이스의 대상이 아니다**. 작은 덩어리 중 실제로 겹치는 것은
  `deploy/overlays/e2e/codex-config.yaml`(19줄 → #357)·`deploy/base/rbac.yaml`(36줄 → #409)·
  `web/src/app/QuestionCard.tsx`(4줄 → #347)·`web/playwright.config.ts`(6줄 → #402)·
  `web/e2e/codex-workload-7-plugin-refresh.spec.ts`(4줄 → #279)이고, 이 다섯 개는 **열린 PR 과 겹치므로**
  제외했다. 덩어리 하나가 예산을 넘으면 그 덩어리만 가져간다는 규칙과 「파일이 실제로 겹치는 열린 PR이
  있을 때만 그 덩어리를 뺀다」를 함께 적용한 결과다 — 남은 몫은 **감지 단계**가 새 task로 잇는다.
