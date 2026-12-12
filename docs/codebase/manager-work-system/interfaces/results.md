# 결과 수거 — 하위 영역 인터페이스

"이 결과는 실제로 이 배정에서 나왔고, 이 기준으로 판정됐다"는 사슬을 만든다. 증거는 모델이 넘긴 인자가 아니라 사이드카가 같은 파드의 에이전트에 루프백으로 물어 가져온다. 가져온 증거는 트랜잭션 **밖에서** `context`에 실리고, 트랜잭션 **안에서** 작업·턴 기록이 그것을 읽어 관측 행을 남긴다.

코드 위치: `data-plane/cmd/agent/` `session_work_terminal.go`, `session_work_remote_receipt.go`, `session_work_parent_reply.go`.

## 증거 수거

- **방식**: 함수 호출 (사이드카 → 에이전트 루프백 HTTP, 결과는 `context.WithValue`)
- **코드 위치**:
    - `session_work_remote_receipt.go` `managerWorkDB.remoteEvidence`, `collectedRemote`, `remoteEvidenceKey`, `remoteReceipt`, `assignmentKey`, `receiptDigest`
    - `session_work_parent_reply.go` `managerWorkDB.parentEvidence`, `directEvidenceKey`, `managerWorkDB.directReplyContext`, `parentReplyDefinition`, `parentReplyContext`
- **소비 하위 영역**:
    - 저장소: `callTool`이 `turn_patch` 앞에 두 함수를 부르고, `task_direct_reply_context` 도구를 `directReplyContext`로 보낸다.
    - 작업·턴 기록: `patchWorkTurn`이 `ctx.Value(directEvidenceKey{})`·`ctx.Value(remoteEvidenceKey{})`를 읽는다.
    - 모니터 회차: `receiptDigest`
- **입력**:
    - `remoteEvidence`는 `turn_patch` 인자에 `session_seq`·`ended_at`·`response` 중 하나가 있을 때만 움직인다. 그 턴의 배정(지시·claim·발송 키·대상)을 DB에서 읽고, 에이전트의 `GET /turn?assignment=<키>`에 묻는다. 에이전트 주소는 호출 레인의 것이다(`parentAgent.laneBase(caller.lane)`).
    - `parentEvidence`는 `ended_at`만 있고 `response`가 없는 패치에서 움직인다. `GET /turn?task_id&turn_id&task_version`으로 부모 레인의 답을 묻는다.
- **출력**: 증거를 실은 `context`. 조건에 맞지 않거나 HTTP가 실패하면 **아무것도 싣지 않은** 원래 `context`
- **실패**: 이 함수들은 실패를 돌려주지 않는다. 증거가 없으면 뒤의 `patchWorkTurn`·`checkObservedPatch`가 `conflict`로 거절한다("collect the current parent reply …" 등). 그래서 거절 문장에는 HTTP가 왜 실패했는지가 없다. 자세한 내용은 [복잡성](../complexity.md#증거는-context로-트랜잭션에-들어간다)에 있다.
- **지켜야 할 조건**: 에이전트 클라이언트는 [스케줄러](scheduler.md#httpscheduleragent)의 `httpSchedulerAgent`이다(`managerWorkDB.parentAgent`). 사이드카에 부모 에이전트가 없으면(`parentAgent == nil`) 두 함수는 아무것도 하지 않는다.
- **사용 용어**: [결과 관측](../glossary.md#결과-관측-observed-turn), [턴](../glossary.md#작업-기록의-턴-work-turn)

## 관측 기록

- **방식**: 함수 호출 (공유 데이터 `sp_work_observed_turn`)
- **코드 위치**: `session_work_terminal.go` `workAssignment`, `observeWorkIntake`, `observeDirectWorkAnswer`, `managerWorkDB.captureLaneAssignment`, `requireObservedEnd`, `currentWorkObservation` · `session_work_remote_receipt.go` `collectedRemote.record`
- **소비 하위 영역**:
    - 작업·턴 기록: `observeDirectWorkAnswer`, `collectedRemote.record`, `requireObservedEnd`
    - 레인·인계: `captureLaneAssignment`, `observeWorkIntake`
    - 상태 전이: `currentWorkObservation`(`completion.go` `recordCompletionCheck`·`currentResultTurn` 경유)
- **지켜야 할 조건**:
    - 관측 행은 두 종류다.
        - 작업자 배정의 결과: `operation_target`이 있고, `(operation_target, ticket)`이 유니크다.
        - 부모 레인이 직접 낸 답: `operation_target`이 비어 있고, `ticket`만으로 유니크다(인덱스 `sp_work_direct_receipt`).
    - "지금 관측"(`currentWorkObservation`)은 관측 행이 지금 턴의 지시·claim·발송 키·대상·seq와 모두 맞을 때만 성립한다. 턴이 다시 배정되면 옛 관측은 지금 관측이 아니다.
    - 관측 행이 생기면 트리거 `sp_work_capture_result_criteria`(상태 전이 영역)가 그 시점의 완료 기준을 복사한다.
    - `captureLaneAssignment`는 부모 레인이 작업·턴을 대고 `lane_ask`를 부를 때 쓴다. 모니터 레인을 작업자로 보는 배정이다. 발송 대상(`operation_target`)이 모니터 레인의 쓰기 주소이고 `dispatch_state='intended'`인 최신 열린 턴만 받는다.

## checkObservedPatch

- **방식**: 함수 호출
- **코드 위치**: `session_work_terminal.go` `checkObservedPatch`
- **소비 하위 영역**: 저장소(`turn_patch` 분배 직후)
- **지켜야 할 조건**:
    - 패치가 `ended_at`이나 `started_at`을 비우면, 그 턴에 기대던 완료 확인 근거를 지우고(`evidence=NULL`), 그 턴을 영수증이나 결과로 삼은 결정 기록(`sp_work_decided_result`·`decided_basis`)도 지운다.
    - 패치가 `session_seq`·`response`·`ended_at`을 쓰면 그 턴의 관측 행과 값이 맞아야 한다.

## 결과 턴과 결정

- **방식**: 함수 호출 (공유 데이터 `sp_work_result_offer`, `sp_work_decided_result`, `sp_work_decided_basis`, `sp_work_completed_result`)
- **코드 위치**: `session_work_terminal.go` `workResultTarget`, `rememberResultOffer`, `currentResultTurn`, `bindSubmittedResult`, `terminalDecisionResult`
- **소비 하위 영역**:
    - 상태 전이: 검토 열기(결과 선택지의 `rememberResultOffer`), 완료 확인 기록(`recordCompletionCheck`의 수락 결과 대조)
    - 세션 밖 경로: 요청 저장이 결과 턴의 선택지를 고른 요청을 `bindSubmittedResult`로 묶는다
- **지켜야 할 조건**:
    - 결과에 선택지를 내놓을 때 그 결과의 접수 번호와 기준을 함께 남긴다.
    - 사람이 그 선택지로 요청을 내면, 요청 턴(영수증 id)과 결과 턴, 그때의 문장·기준이 함께 남는다.
    - 완료 때의 결과 턴과 작업 version을 남기던 `sp_work_completed_result`는 AC-N15 퇴역 뒤로 쓰이지 않는다.

## 작업자 접수 색인

- **방식**: 함수 호출 (이 도메인이 워크로드 실행에 내주는 것)
- **코드 위치**: `session_work_remote_receipt.go` `workerReceiptIndex`(`intend`·`takeIntent`·`accept`·`collect`·`lookup`), `codexStreamProjector.workerToolEvent`, `writeInFlight`, `decodeToolResult` · `session_work_parent_reply.go` `codexStreamProjector.readParentContext`, `turnTicketBook.parentTicket`, `directTicketQuery`
- **소비**: 워크로드 실행의 `codex_stream.go`(매니저 러너의 도구 이벤트를 받을 때), `claude.go`(에이전트가 색인을 든다), `turn_ticket.go`(`/turn` 답이 색인과 부모 답 맥락을 찾는다)
- **지켜야 할 조건**:
    - 색인은 매니저 러너가 자기 메인 스레드의 도구 이벤트로만 쓴다. 크기에 상한이 있다.
    - 이 메서드들은 워크로드 실행의 타입(`codexStreamProjector`, `turnTicketBook`)에 붙어 있지만 이 도메인 파일에 정의돼 있다. 레포 수준 점검에서 "문서화되지 않은 의존"으로 열려 있다([열린 위험](../../index.md#열린-위험)).
