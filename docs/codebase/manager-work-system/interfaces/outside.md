# 세션 밖 경로·답변 통지 — 하위 영역 인터페이스

세션 밖의 사람(앱)이 control plane을 거쳐 작업 기록을 읽고, 작업 하나에 요청을 남기는 길이다. 요청이 판단을 기다리던 작업에 닿으면 같은 파드의 모니터 레인에 답변 통지를 보낸다. 이 영역의 HTTP 계약(경로·응답 코드)은 레포 수준 문서 [작업 기록 조회·요청 API](../../interfaces/work.md#작업-기록-조회요청-api)에 있고, 여기는 다른 하위 영역과 맞닿는 곳만 적는다.

코드 위치:

- data plane `data-plane/cmd/agent/`: `session_work_http.go`, `session_work_views.go`, `session_work_answer_notice.go`, `session_work_monitor_view.go`, `session_work_agent.go`
- control plane: `control-plane/internal/session/work.go`, `work_monitor.go`, `lane.go` (답의 Go 타입)

## 사이드카 작업 보기

- **방식**: HTTP (사이드카 루프백) — 저장소가 경로를 단다
- **코드 위치**:
    - `session_work_http.go` `managerWorkDB.serveWorkTasks`, `serveWorkTurns`, `serveReviewAnswers`, `storeReviewAnswer`, `workViewPreamble`, `writeWorkView`, 경로 `managerWorkDBWorkTasksPath`·`TurnsPath`·`RequestsPath`
    - `session_work_views.go` `managerWorkDB.workTasksView`, `workTurnsView`, `workTaskView`, `workTurnView`
    - `session_work_monitor_view.go` `managerWorkDB.serveWorkMonitor`, `workMonitorView`, `managerWorkDBWorkMonitorPath`
- **소비**:
    - 저장소의 `withManagerWorkDBMCP`가 경로를 단다.
    - 에이전트 중계(`session_work_agent.go` `serveAgentWork*`, `relayWorkView`)가 부른다.
    - 그 중계는 워크로드 실행의 `claude.go`가 에이전트 HTTP 서버에 단다.
- **부르는 다른 하위 영역**:
    - 작업·턴 기록: `listWorkTasks`, `readWorkTask`, `listWorkTurns`, `loadWorkTask`, `insertWorkTurn`
    - 부모 기장: 작업 보기의 `migrated`(`taskCameFromLedger`), 턴의 `origin`(`turnOriginOf`)
    - 모니터 회차: 작업 보기의 `monitor_observation`(`latestRoundObservation`, `roundTaskView`)
- **지켜야 할 조건**:
    - 루프백과 메서드만 받는다(`workViewPreamble`).
    - 읽기는 db MCP 도구와 **같은** 함수를 부른다. 세션 안과 밖이 다른 답을 내지 않기 위해서다.
    - claim 토큰·operation key·발송 상태·부모 기장은 보기에 싣지 않는다.

## 검토 답변 저장

- **방식**: 함수 호출 (한 트랜잭션)
- **코드 위치**: `session_work_http.go` `managerWorkDB.storeReviewAnswer`, `reviewAnswerBody` · `session_work_views.go` `storeReviewAnswerAsTurn`, `receiveReviewAnswerOnReviewTask`, `checkReviewAnswerChoiceTurn`
- **부르는 다른 하위 영역** (모두 `workTx` 하나 안에서):
    - 상태 전이: `reviewAnswerAwaitedPersonsJudgement`가 표시 상태를 저장 **전에** 읽는다. `receiveReviewAnswerOnReviewTask`는 표시 상태를 WHERE에 넣은 UPDATE로 `planned`를 쓴다. `openReviewTarget`도 쓴다.
    - 선택지 확인: `checkReviewAnswerChoiceTurn` — 고른 선택지가 지금 검토의 것인지 본다.
    - 작업·턴 기록: `insertWorkTurn`, `touchWorkTask`
    - 저장소: `turn_version`을 직접 올린다(`UPDATE sp_work_task_guard`)
    - 부모 기장: `recordTurnOrigin(review_answer, id, author)`, 재시도 찾기 `turnOfOriginSource`(옛 `app_request`도)
    - 이 영역: 통지할 일이면 `recordReviewAnswerNotice`
- **출력**: 저장된 턴, `replayed`, 답변 통지 결과(`notice`)
- **실패**: 끝난 작업(`completed`·`cancelled`) `task_closed`(409), 검토 중이 아닌 작업 `not_in_review`(409), 지금 검토가 내놓지 않은 선택 `stale_choice`(409 — 검토 중이 아닌 작업에 보낸 선택도). 모두 턴을 남기지 않는다(`workViewStatus`). 컨트롤 플레인은 앞의 둘을 `session.ErrConflict`, 마지막을 `ErrWorkChoiceStale`로 옮긴다.
- **지켜야 할 조건**:
    - 같은 id의 재시도 찾기를 먼저 하고(출처 `review_answer`, 없으면 옛 `app_request`), 그다음 작업을 읽어 끝난 작업이면 `task_closed`(2026-12-11), `review`가 아니면 `not_in_review`(2026-12-12)로 거절한다. 이미 저장된 답의 재시도는 작업이 그 뒤에 움직였어도 같은 턴을 돌려준다.
    - 결정 행(`sp_work_review_answer_decision`)은 이 경로만 쓴다. `action`이 선언된 선택지를 골랐을 때만 생긴다.
    - 답변 통지의 전달은 커밋 **뒤에** 한다(`sendReviewAnswerNotice`).
- **사용 용어**: [검토 답변](../glossary.md#검토-답변-review-answer), [선택지](../glossary.md#선택지-choice)

## workStatusAsShown

- **방식**: 함수 호출
- **코드 위치**: `session_work_views.go` `workStatusAsShown`, `projectUnknownWorkStatus`, `unknownWorkCandidates`
- **소비 하위 영역**: 작업·턴 기록(`putWorkTask`, `listWorkTasks`의 후보 SQL), 상태 전이(`workStatusAsShown`, `projectUnknownWorkStatus`)
- **출력**: 이 작업이 지금 보이는 상태. [표시 상태 해석](transitions.md#표시-상태-해석)을 그대로 묻는다.
- **지켜야 할 조건**:
    - 쓰기 경로도 이 읽기 답으로 판정한다. 바이트를 읽거나 규칙을 다시 적지 않는다.
    - 읽기 쪽 파일에 있지만 쓰기 영역이 기댄다. 자세한 내용은 [표시 상태와 저장 상태](../../complexity.md#표시-상태와-저장-상태)에 있다.

## 답변 통지

- **방식**: 함수 호출 + 루프백 HTTP (모니터 레인)
- **코드 위치**: `session_work_answer_notice.go` `workNoticeRow`, `reviewAnswerNotice`, `recordReviewAnswerNotice`, `managerWorkDB.sendReviewAnswerNotice`, `deliverNoticeRow`, `openNoticeRows`, `claimNoticeRow`, `claimNoticeRowForRedelivery`, `markNoticeDelivered`, `releaseNoticeRow`, `dropNoticeRow`, `readNoticeRow`, `noticeLaneIsGone`, `answerNoticePrompt`, `answerNoticeID`, 상수 `workNoticeSweepMax`(16), `workNoticeClaimLease`(`2 × laneCallTimeout` = 20초)
- **부르는 다른 하위 영역**: 레인·인계 `monitorLaneClient.ask`(전달)·`answer`(재전달 판정), 저장소 `workTx`
- **지켜야 할 조건**:
    - 답변 통지 행은 요청 턴과 같은 커밋에 있다.
    - 전달은 다음 순서다.
        1. 행 claim(조건부 `UPDATE`, 임대)
        2. 그 턴을 좁게 다시 읽기
        3. 이미 시작된 턴이면 보내지 않고 행을 지운다
        4. 아니면 홉을 보내고 `delivered`와 접수 번호를 적는다
    - 한 번의 sweep은 16행까지 본다.
    - 레인이 `unknown_run`으로 답할 때만 다시 보낸다. 나이만으로는 다시 보내지 않는다.
    - 전달문(`answerNoticePrompt`)은 플러그인 마켓 스킬이 인용한다. 스킬은 옛 파드가 보내는 `delivery=wake-<턴 id>`도 함께 알아본다. 바꾸면 그쪽도 바꿔야 한다([검토 답변 저장과 답변 통지](../../complexity.md#검토-답변-저장과-답변-통지)).
- **사용 용어**: [검토 답변 통지](../glossary.md#검토-답변-통지-review-answer-notice)

## 모니터 보기

- **방식**: 함수 호출 + 루프백 HTTP
- **코드 위치**: `session_work_monitor_view.go` `monitorLaneView`, `monitorLaneStanding`, `monitorQueueView`, `monitorNoticeView`, `monitorActivityView`, `monitorNoticeRows`, `ticketBelongsToRun`, 상수 `monitorQueueReported`(50)
- **부르는 다른 하위 영역**: 레인·인계 `monitorLaneClient.standing`·`recentTurns`, 워크로드 실행의 `turn_ticket.go` 상태 상수
- **지켜야 할 조건**:
    - 레인에 닿지 못하면 `observed: false`와 이유를 싣는다.
    - 앞 런의 접수 번호는 레인에게 묻지 않고, 런 비교만으로 `lost_with_lane_restart`이다.
    - 이 읽기는 아무것도 시작하지 않는다.

## control plane 타입

- **방식**: Go 타입 (control plane 패키지 `session`)
- **코드 위치**: `control-plane/internal/session/work.go` `WorkTask`, `WorkTurn`, `WorkChoice`, `WorkTaskPage`, `WorkTurnPage`, `ReviewAnswerInput`, `ReviewAnswerStored`, `ReviewAnswerNotice`, `WorkMonitorObservation`, `IsWorkStatus` · `work_monitor.go` `WorkMonitorView` 외 · `lane.go` `Lane`, `LaneView`, `LaneInventory`
- **소비**: 세션 수명주기(`internal/service/manager.go` `WorkTasks`·`WorkTurns`·`WorkMonitor`·`CreateReviewAnswer`, `internal/adapter/agent/work.go`), 진입점(`internal/api/work.go`, `lane.go`)
- **지켜야 할 조건**: data plane의 `workTaskView`·`workTurnView`·`monitorLaneView`와 JSON 모양이 같아야 한다. 두 쪽을 묶는 공유 코드는 없다(**추정**: 레포의 e2e 테스트가 모양을 대조한다 — 확인 필요).
