# 복잡성

영향이 큰 순서. 신호의 변경 횟수와 줄 수는 최근 400개 커밋(2026-06-18 이후, `3aeb310`까지) 기준이다.

## 스냅샷 트랜잭션과 회수 경합

- **위치**: `control-plane/internal/service/manager.go` `Service.Snapshot`, `SnapshotIfIdle`, `finalizeSnapshotLocked`, `abortSnapshotGeneration`, `Restore`, `Recover` · `adapter/configmap/store.go` · 워크로드 쪽 `data-plane/cmd/agent/checkpoint.go`, `claude.go`의 `/checkpoint` 핸들러
- **왜 복잡한가**: 세션 하나를 얼리는 데 상태 CAS, Lease 갱신, 세대·소유자 fence, 에이전트의 쓰기 차단과 아카이브 스트림, S3 업로드, 파드 회수가 한 줄로 엮인다. 단계마다 실패하면 되돌리는 방향이 다르다 — 준비 단계 실패는 그 세대만 abort하고 파드를 살리지만, 커밋 단계 실패는 수락을 닫은 채 Stop·마무리를 다시 시도한다. 레플리카 여럿이 같은 세션을 동시에 건드릴 수 있고, 만료된 Lease 보유자가 깨어나도 CAS로 막힌다는 전제 위에 서 있다. 사용자가 요청한 동결도 호출자 연결이 끊긴 뒤까지 이어진다(AC-B1 개정, #315).
- **종류**: 본질적 — 분산 상태와 외부 저장소를 함께 원자적으로 다룬다 / 우연적 — 한 파일 1,800여 줄에 전이가 모여 있다
- **이해하려면**: [스냅샷 트랜잭션](glossary.md#스냅샷-트랜잭션-snapshottransaction), [세션 상태](glossary.md#세션-상태-state), [스냅샷·복원 엔드포인트](interfaces/workload.md#스냅샷복원-엔드포인트), [세션 레코드](data.md#세션-레코드-configmaplease), [세션 아카이브](data.md#세션-아카이브-s3)
- **바꿀 때 주의**: README가 알려진 틈 둘을 남겨 두었다 — ① 읽기·쓰기는 Lease를 잡지 않고 `Touch`가 best-effort라, 재확인과 체크포인트 사이에 끝난 접근은 놓칠 수 있다, ② `RestoreInto` 성공 뒤 마지막 CAS 전에 control plane이 죽으면 복원 대상 파드가 고아로 남는다. 이 둘을 막는다고 믿고 코드를 줄이면 안 된다. 실제 apiserver 충돌은 `make test-envtest`로만 검증된다.
- **신호**: `service/manager.go` 1,822줄, 변경 57회(control plane 파일 중 1위). `TODO(policy: ...)`가 유예 시간·바쁜 셸 처리 같은 미정 정책을 표시한다

## 매니저 작업 체계

- **위치**: `data-plane/cmd/agent/session_work*.go`(비테스트 26개 파일), `manager_work_db_mcp.go`, control plane `internal/session/work.go`, `internal/service/manager.go`의 `Work*`, `internal/adapter/agent/work.go`
- **왜 복잡한가**:
  - 밖으로 보이는 개체는 task·turn 둘인데, 그 뒤에 `sp_work_*` 테이블 30개 가까이와 트리거 세 개가 붙어 있다. claim 토큰, 발송 기록, 쓰기 응답, 부모 기장, 완료 판정, 직접 진행, 모니터 회차, 답변 통지 행이 모두 따로 있다([데이터](data.md#매니저-작업-db-sqlite)).
  - 한 작업에 대한 쓰기가 세 갈래 CAS(작업 `version`·`turn_version`·`book_version`)로 나뉜다. 어느 쓰기가 어느 카운터를 잡는지 알아야 경합을 이해할 수 있다.
  - 같은 레코드를 쓰는 쪽이 넷이다 — 모니터 레인의 도구, 직접 진행 중인 부모 레인, 검토 답변 경로, 디버그 원시 SQL.
  - 계약이 PR마다 덧붙여졌다(AC-N9~N17, #274·#284·#291·#294·#303·#306). 그래서 한 판단이 여러 파일에 흩어져 있다. 예를 들어 검토를 닫는 판단은 `session_work_review.go`, `session_work_tasks.go`(`refuseToLeaveReviewWithoutTheAnswer`), `session_work_views.go`(요청 접수)를 함께 읽어야 한다. 2026-12-12에 AC-N15(사건 표·증거 검사·전이 트리거)를 걷어내 그 판단 하나는 줄었다.
- **종류**: 본질적 — 사람의 요청과 여러 에이전트 턴 사이에서 "한 번만", "증거 위에서만"을 지킨다 / 우연적 — 계약 변경이 쌓이며 테이블·파일·주석이 늘었다
- **이해하려면**: [작업 기록](manager-work-system/glossary.md#작업-기록-work-records), [db MCP 공통 계약](interfaces/work.md#db-mcp-공통-계약), [상태 이동](interfaces/work.md#상태-이동), [매니저 작업 DB](data.md#매니저-작업-db-sqlite), `docs/manager-work-system-contract.md`, `docs/monitor-task-round.md`
- **바꿀 때 주의**:
  - 부모 세션이 쓰는 스킬(`plugin-marketplace`의 `task-session-lifecycle`·`task-monitoring-lifecycle` 계열)이 도구 이름·인자·거절 문장에 기댄다. 답변 통지 프롬프트는 그쪽 `review-answer-notice.md`가 인용한다(`answerNoticePrompt` 주석). 바꾸면 그쪽도 바꿔야 한다.
  - 원장 이동 시절의 흔적이 코드에 남아 있다. 호출처가 없는 함수 `recordWorkMigrationStep`·`adoptMonitorRow`·`monitorAdoptionRefusals`·`legacyLedgerTaskWrite`·`legacyLedgerOwnedWrite`가 있고, `workArgs`의 `Paths`·`AllEligible`은 없어진 백업 도구의 인자다. 없는 파일(`session_work_retire.go`, `session_work_adopt.go`, `session_work_state.go`, `session_work_backups.go`)을 가리키는 주석도 있다. 주석만 믿고 이 흔적이 살아 있다고 보면 안 된다.
- **신호**: 비테스트 11,622줄(도메인 전체 14,245줄), 최근 400개 커밋에서 변경 130회(파일 합계). 가장 긴 파일은 `session_work_review.go` 1,261줄, `session_work.go` 1,050줄

## 검토 트리거와 옛 상태 해석

- **위치**: `data-plane/cmd/agent/session_work_open_decision.go` `workReviewDecisionDDL`, `legacyDecisionPredicate` · `session_work_tasks.go` `refuseToLeaveReviewWithoutTheAnswer`
- **왜 복잡한가**:
  - 검토 중인 작업은 트리거 둘이 지킨다. 턴 추가를 막는 트리거와 질문·선택지 변경을 막는 트리거다. 질문·선택지 트리거는 옛 결정 판정을 SQL로 다시 옮겨 적었다(`legacyDecisionPredicate`).
  - 상태 이동 자체는 제약이 거의 없다(2026-12-12, AC-N15 퇴역). 그래서 검토에 걸린 규칙 — `review`를 떠나는 길은 사람의 요청뿐, 열린 검토 기록은 `task_put`으로 버려지지 않음 — 이 상태를 지키는 거의 유일한 서버 쪽 울타리다.
- **종류**: 본질적 — 사람의 판단을 기다리는 동안 기록을 지킨다 / 우연적 — 같은 판정이 Go와 SQL에 두 번 있다
- **이해하려면**: [상태 이동](interfaces/work.md#상태-이동), [검토](manager-work-system/glossary.md#검토-review), [스키마 버전](data.md#스키마-버전)
- **바꿀 때 주의**:
  - 트리거 본문은 DB에 저장된 텍스트라서, Go 상수를 바꿔도 이미 만들어진 슬롯의 트리거는 바뀌지 않는다. `CREATE TRIGGER IF NOT EXISTS`는 있는 것을 덮지 않는다. 트리거를 바꾸거나 없애려면 스키마 버전을 올리고, 그 단계에서 명시적으로 다시 만들거나 지워야 한다 — 전이 펜스를 걷은 버전 6 단계(`workTransitionFenceDrops`)가 그 예다.
  - 표시 상태 해석을 바꾸면 트리거가 `review`로 보는 행도 같이 맞춰야 한다. 둘이 어긋나면 화면이 보여 주는 상태와 트리거가 판정하는 상태가 달라진다. 2026-12-12 전 이미지가 만든 슬롯의 트리거에는 퇴역한 `blocked`·[기술적 대기](manager-work-system/retired-terms.md#기술적-대기-technical-wait) 판정이 남아 있지만, 그 판정이 다르게 답하는 `blocked` 행은 더 쓰이지 않는다.
- **신호**: 트리거 3개, #284·#291·#294가 세 번 연속 이 규칙을 바꿨고 2026-12-12에 #291의 울타리를 걷었다

## 표시 상태와 저장 상태

- **위치**: `data-plane/cmd/agent/session_work_review.go` `resolveWorkTaskAnswer`, `workStatusFilter` · `session_work_tasks.go` `listWorkTasks`, `workStatusCandidates`, `readWorkTaskBatch` · `session_work_views.go` `workStatusAsShown`, `projectUnknownWorkStatus`
- **왜 복잡한가**:
  - 디스크의 `status`와 사람이 보는 `status`가 다를 수 있다. 이 이미지가 모르는 값(옛 이미지가 쓴 `blocked` 포함)은 보기에서 `unknown`으로 투영하고, 저장된 값을 `stored_status`로 함께 싣는다.
  - 상태 필터는 SQL 한 줄로 쓸 수 없다. 그래서 해석될 수 있는 후보를 넓게 읽고, 해석한 **뒤에** 쪽을 자른다. 짧은 쪽에도 커서가 붙어 있을 수 있다.
  - 쓰기 경로도 표시 상태로 판정한다. 검토 답변을 `planned`로 받을지는 읽기 경로의 답(`readWorkTask`)을 그대로 물어서 정한다(`workStatusAsShown`). 반면 CAS는 디스크 값과 버전으로 한다.
- **종류**: 우연적 — 디스크를 다시 쓰지 않고 읽을 때 해석하기로 한 결정(AC-N13)의 대가
- **이해하려면**: [작업 상태](manager-work-system/glossary.md#작업-상태-work-status), [검토](manager-work-system/glossary.md#검토-review), [task_get·task_list](interfaces/work.md#task_gettask_list), [GET /work/tasks](interfaces/work.md#get-worktasks)
- **바꿀 때 주의**:
  - 상태를 해석하는 곳을 하나 더 만들지 말고, `resolveWorkTaskAnswer`를 거친다. 도구·사이드카 보기·control plane이 같은 답을 내야 한다.

## 검토 답변 저장과 답변 통지

- **위치**: `data-plane/cmd/agent/session_work_http.go` `managerWorkDB.storeReviewAnswer` · `session_work_views.go` `storeReviewAnswerAsTurn`, `receiveReviewAnswerOnReviewTask`, `checkReviewAnswerChoiceTurn` · `session_work_answer_notice.go` `reviewAnswerAwaitedPersonsJudgement`, `recordReviewAnswerNotice`, `sendReviewAnswerNotice`, `deliverNoticeRow`
- **왜 복잡한가**:
  - 답 한 번에 한 트랜잭션이 여러 일을 한다. 재시도인지 보고(새 출처 `review_answer`와 옛 `app_request` 둘 다), `review`가 아니면 거절하고, 턴을 덧붙이고, 출처와 결정을 기록하고, `review → planned`(작업 버전 상승)로 받고, 턴 카운터를 올리고, 답변 통지 행을 쓴다. 순서가 중요하다 — "사람을 기다리던 중이었나"는 저장이 상태를 바꾸기 **전에** 물어야 한다.
  - 답변 통지는 커밋 뒤에 네트워크로 간다. 커밋과 전송 사이, 전송과 확인 사이, 사이드카 재시작, 레인 재시작이라는 네 틈을 DB 행 상태(`pending`·`delivering` 임대·`delivered`), 시도 횟수, 레인 접수 번호의 실행 id(`unknown_run`)로 메운다.
  - "한 번만 처리"는 답변 통지가 아니라 턴의 `started_at`이 보장한다. 전달 직전에 그 턴을 다시 읽어, 이미 잡혔으면 행을 지운다. 정기 회차가 같은 턴을 먼저 집어도 두 번 일하지 않는다.
- **종류**: 본질적 — 사람의 입력과 다른 프로세스의 큐 사이의 내구성
- **이해하려면**: [검토 답변](manager-work-system/glossary.md#검토-답변-review-answer), [검토 답변 통지](manager-work-system/glossary.md#검토-답변-통지-review-answer-notice), [POST /work/review-answers](interfaces/work.md#post-workreview-answers), [답변 통지 행](data.md#답변-통지-행)
- **바꿀 때 주의**: 턴 출처 `app_request`를 `review_answer`로 고쳐 쓰지 말 것 — 옛 행에는 `planned`·`running` 작업에 덧붙인 말도 섞여 있다. 답변 통지 쪽에서 작업이 `review`인지 다시 검사하면 안 된다. 그 시점에는 이미 `planned`라서, 알리라고 한 바로 그 답을 버리게 된다(`receiveReviewAnswerOnReviewTask` 주석). 답변 통지 프롬프트 문장은 모니터 스킬이 알아보는 문장이다. 2026-12-12에 문장을 바꿨으므로, 스킬은 옛 이미지 파드가 보내는 옛 문장도 함께 알아본다.

## 직접 진행의 쓰기 권한 이전

- **위치**: `data-plane/cmd/agent/session_work_direct.go` `claimDirect`, `inheritDirectTurns`, `releaseDirect`, `checkDirectWrite` · `manager_work_db_mcp.go` `callTool`의 레인 거절 · `session_work.go` `isLaneOnlyLedgerWrite`
- **왜 복잡한가**:
  - 부모 레인이 쓸 수 있는가는 두 곳에서 갈린다. 직접 진행이 열 수 없는 도구는 인자를 읽기 전에 레인으로 거절한다. 여는 여섯 도구는 쓰기 트랜잭션 **안에서** 지목된 작업의 직접 진행 행을 읽고 판정한다. 그래서 부모의 도구 목록에는 실제로 거절될 수 있는 쓰기 도구가 보인다.
  - claim은 열린 턴의 claim 토큰을 다시 발급해 모니터의 토큰을 무효로 만든다. 그러나 `started_at`과 발송 기록은 그대로 두어, 이미 나간 배정을 다시 보내지 않게 한다.
  - 같은 `selection_id`로 다시 claim하면 부모 재시작으로 보고 세대를 유지한다. 다른 `selection_id`는 거절한다. 놓으면 행이 남고 다음 claim은 세대를 올린다.
  - 회차 쪽(`roundDirectOwner`)은 옛 슬롯의 기장 `details.direct_execution`과 새 `sp_work_direct`를 모두 읽는다.
- **종류**: 본질적 — 한 작업에 쓰는 쪽은 언제나 하나
- **이해하려면**: [직접 진행](manager-work-system/glossary.md#직접-진행-direct-hold), [claim 토큰](manager-work-system/glossary.md#claim-토큰-claim-token), [task_direct_claim·task_direct_release·task_direct_get](interfaces/work.md#task_direct_claimtask_direct_releasetask_direct_get), [직접 진행](data.md#직접-진행)
- **바꿀 때 주의**: `directUnlockedWrites`에 도구를 더하면 그 도구가 부모 목록에 나타나고 모니터 쪽 거절이 생긴다. 삭제·검토·모니터 행처럼 한 작업에 묶이지 않거나 사람의 판단을 기록하는 호출은 일부러 빠져 있다.

## 결과 수거

- **위치**: `data-plane/cmd/agent/session_work_collect.go` `readCollectEvidence`, `collectWorkTurn`, `recordWorkerResult`, `recordParentReply`, `refuseUncollectedFields` · `session_work_remote_receipt.go` `workerReceiptIndex` · `session_work_parent_reply.go` `managerWorkDB.directReplyContext` · `monitor_reclaim.go` `verifyTaskWorkerTurns`
- **왜 복잡한가**:
  - 작업자 결과는 사슬로 이어져야 한다 — 지시, claim 토큰, 발송 키·대상, 작업자의 접수 번호와 seq, 같은 seq의 성공한 `final_answer`, 끝 시각.
  - 이 값은 모델이 넘긴 인자에서 오지 않는다. `turn_collect`가 들어오면 사이드카가 같은 파드 에이전트의 `/turn`에 물어 가져와 턴에 직접 쓴다. 에이전트는 매니저 러너의 도구 이벤트(`session_write`·`session_read` 결과)를 `codex_stream.go`에서 분류해 메모리 색인에 남겨 둔다. 색인은 재시작하면 사라지므로 작업자 끝 시각은 발송 기록에 따로 남긴다.
  - 부모가 작업자 없이 직접 답한 경우는 `task_direct_reply_context` → 부모 발화의 final → `turn.explanation`이라는 다른 사슬이다. 모니터 레인에 넘긴 배정은 `lane_answer`가 같은 쓰기로 수거한다.
  - 같은 사슬을 잔류 파드 회수 전 확인(`verifyTaskWorkerTurns`)이 SQL 한 문장으로 다시 검사한다.
- **종류**: 본질적 — "작업자가 실제로 그렇게 답했다"를 모델의 말이 아니라 플랫폼이 읽은 값으로 세운다. 2026-12-12(AC-N18) 전에는 모델이 같은 값을 옮겨 적고 서버가 따로 남긴 관측 행과 대조하는 우연적 복잡성이 더 있었다
- **이해하려면**: [수거](manager-work-system/glossary.md#수거-collection), [완료 판정](manager-work-system/glossary.md#완료-판정-completion-verdict), [발송 기록](manager-work-system/glossary.md#발송-기록-dispatch), [수거와 완료 판정](data.md#수거와-완료-판정), [turn_collect](interfaces/work.md#turn_collect), [턴](glossary.md#턴-turn)
- **바꿀 때 주의**: 관리자 MCP 공급자(세션 MCP의 `session_write`·`session_read`)가 기본 응답에서 `ticket`·`accepted_seq`·`turn`을 빼면 작업자 영수증을 읽지 못해 수거가 거절된다. 이 의존은 컴파일로 드러나지 않는다(`docs/manager-work-system-contract.md` §Provider handoff). 수거한 칸을 쓰는 새 경로를 더하면 「쓰는 쪽은 플랫폼 하나」가 깨진다.

## 매니저 파드의 두 레인

- **위치**: `data-plane/cmd/agent/manager_lane.go`, `turn_ticket.go`, `session_work_lane.go`, `scheduler.go`(레인별 주소), control plane `session/lane.go`, `api/lane.go`
- **왜 복잡한가**: 한 파드가 서로 다른 대화 두 개를 돌리고, 각자 큐·워커·출력 버퍼·커서·관리 설정을 따로 갖는다. 어느 레인으로 갈지는 인자가 아니라 요청이 들어온 주소(`<접두어>/lane/<role>/<run>`)가 정한다. 그래서 같은 `/write`·`/read`라도 경로 접두어에 따라 다른 대화에 닿고, 예약 실행도 등록한 레인으로 돌아간다. 레인 짝이 하나라도 못 뜨면 파드 전체가 시작을 거부한다(AC-N11).
- **종류**: 본질적 — 사람에게 답하는 일과 맡긴 일을 돌보는 일의 시간축이 다르다
- **이해하려면**: [레인](manager-work-system/glossary.md#레인-lane), [턴](glossary.md#턴-turn), [스케줄](manager-work-system/glossary.md#스케줄-schedule), [scheduler MCP](interfaces/work.md#scheduler-mcp)
- **바꿀 때 주의**: 레인 주소를 만드는 규칙이 `MANAGER_WORK_DB_MCP_URL`의 경로에서 파생된다(`manager_lane.go` `errNotALaneDBURL`). DB MCP 경로를 바꾸면 레인 주소가 깨진다.

## 출력 커서·스트림·리댁션

- **위치**: `data-plane/cmd/agent/claude.go`, `claude_stream.go`, `output_stream.go`, `credential_proxy_stream.go`, `data-plane/claude-runner/`, control plane `api/api.go`의 SSE 핸들러, `web/src/screens/Workspace.tsx`
- **왜 복잡한가**: 출력은 바이트 커서로 이어 읽는데, Claude 출력에서는 모든 커서가 UTF-8 경계여야 하고, SSE는 base64로 정확한 바이트 구간을 싣는다. 그러면서 자격 증명이 출력에 새지 않도록 러너와 프록시가 각각 증분 리댁션을 하며, 프록시는 자격 증명 접미사일 수 있는 꼬리를 다음 읽기까지 붙잡는다. 앞서 나간 커서·재연결·`reset` 이벤트·JSON 읽기 대체 경로가 같은 커서 의미를 공유해야 한다. 스트림을 여는 것은 상태를 건드리지 않지만, `reset` 뒤의 읽기는 상태를 올린다.
- **종류**: 본질적 — 실시간 스트림과 정확한 재생·보안 리댁션을 함께 만족한다
- **이해하려면**: [출력 버퍼](glossary.md#출력-버퍼-scrollback), [에이전트 출력·쓰기 API](interfaces/workload.md#에이전트-출력쓰기-api), [credential proxy](interfaces/sidecars.md#credential-proxy)
- **바꿀 때 주의**: 출력 한도(호출당 16 MiB, Claude 누적 256 MiB)는 명시적 종료 표시와 함께 동작한다. 테스트는 한도를 줄인 결정적 값으로 같은 경계 로직을 검증하므로 한도 상수만 바꾸면 테스트가 그대로 통과할 수 있다.
- **신호**: `claude.go` 2,088줄, 변경 58회(레포 전체 1위)

## 두 모듈에 복제된 계약 상수

- **위치**: `control-plane/internal/adapter/k8s/client_orchestrator.go`·`codex.go`·`auth_pool.go` 등의 `*EnvVar`·포트 상수와 `data-plane/cmd/agent/main.go`·각 기능 파일의 같은 이름 상수
- **왜 복잡한가**: control plane과 data plane은 별도 Go 모듈이라 환경 변수 이름·포트(8090·8091·8092)·경로를 공유할 수 없어 양쪽에 따로 적고 "Keep in sync" 주석으로만 묶었다. 한쪽만 바꿔도 두 모듈 모두 컴파일과 단위 테스트를 통과하고, 실제 파드에서만 깨진다.
- **종류**: 우연적 — 모듈 분리의 부산물
- **이해하려면**: [워크로드 파드 구성](interfaces/lifecycle.md#워크로드-파드-구성)
- **바꿀 때 주의**: 이름 하나를 바꿀 때는 양쪽 주석을 함께 검색한다. 통합 검증은 kind e2e(`make e2e-up`)뿐이다.
- **신호**: "keep ... in sync" 주석 55개

## 레포 접근 DB의 단일 레플리카 예외

- **위치**: `control-plane/internal/repoaccess/store.go`, `deploy/base/deployment.yaml`
- **왜 복잡한가**: 다른 모든 상태는 여러 control plane 레플리카가 공유하도록 ConfigMap·Lease에 두는데(AC-C1), 레포 접근만 SQLite 파일 하나라서 레플리카를 하나로 고정해야 한다. 이 사실이 코드 밖(배포 설정)에서 지켜진다.
- **종류**: 우연적 — 의도된 예외(AC-H1)
- **이해하려면**: [레포 접근 DB](data.md#레포-접근-db-sqlite), [허용 목록](glossary.md#허용-목록-allowlist)
- **바꿀 때 주의**: control plane 레플리카를 늘리기 전에 이 저장소부터 옮겨야 한다. base는 `replicas: 1`이고, 레포 접근은 base·e2e에서 꺼져 있다가 운영에서만 `flux-cd-apps`가 `REPO_ACCESS_ENABLED`로 켠다(`deploy/base/rbac.yaml` 주석). 그래서 레플리카 2개로 도는 kind e2e는 레포 접근을 다루지 않는다.
