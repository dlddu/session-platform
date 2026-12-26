# 결과 수거 — 하위 영역 인터페이스

턴에 돌아온 결과를 **플랫폼이 직접 턴에 쓴다**. 작업자에게 배정된 턴이면 작업자의 접수 번호·수락 seq·최종 답(final) 원문을, 부모가 직접 답한 요청이면 그 답 원문을 쓴다. 값은 모델이 넘긴 인자가 아니라 사이드카가 같은 파드의 에이전트에 루프백으로 물어 가져온 것이다. 읽기(HTTP)는 트랜잭션 **밖에서** 하고 결과를 `context`에 실으며, 트랜잭션 **안에서** 배정이 그대로인지 다시 확인한 뒤 턴과 발송 기록에 쓴다. 2026-12-12(AC-N18, 스키마 버전 8) 전에는 모델이 같은 값을 `turn_patch`로 옮겨 적고 서버가 따로 남긴 관측 행과 대조했다 — [퇴역 용어](../retired-terms.md#결과-관측-observed-turn).

코드 위치: `data-plane/cmd/agent/` `session_work_collect.go`, `session_work_terminal.go`, `session_work_remote_receipt.go`, `session_work_parent_reply.go`, `session_work_reply_record.go`.

## turn_collect

- **방식**: MCP 도구 `turn_collect({task_id, turn_id, close?, reply_ticket? | carried_by_turn_id?})` (값을 받지 않는다)
- **코드 위치**: `session_work_collect.go` `turnCollectDefinition`, `managerWorkDB.readCollectEvidence`, `collectWorkTurn`, `recordWorkerResult`, `recordParentReply`, `closeStoredResult`, `finishCollection`
- **소비 하위 영역**:
    - 저장소: `callWork`가 이 도구일 때 트랜잭션 앞에서 `readCollectEvidence`를 부르고, `work`가 `collectWorkTurn`으로 보낸다. 쓰기 레인 검사(`checkDirectWrite`)를 받고, 직접 진행이 옮기는 여섯 호출 중 하나다.
    - 레인·인계: `lane_answer`가 모니터 레인 배정을 같은 `recordWorkerResult`로 수거한다.
- **입력**: 턴의 종류에 따라 읽는 곳이 다르다(`readCollectEvidence`).
    - 발송 기록에 접수 번호·작업자 끝 시각이 있고 턴에 `response`가 있으면 아무것도 읽지 않는다(`stored`) — 닫기만 남았다.
    - 모니터 레인에 넘긴 턴: 발송 기록의 접수 번호로 `monitorLane.answer`를 읽는다.
    - `turn_send`로 나간 턴: 발송 기록의 `turn_key`로 작업자 세션에 묻는다(`sentEvidence` — K3s MCP `session_read`).
    - `session_write`로 나간 턴: 배정(작업·턴·claim·발송 키·대상·지시)으로 색인된 [작업자 영수증](../glossary.md#작업자-영수증-worker-receipt)을 `GET /turn?assignment=<키>`로 읽는다(`readWorkerReceipt`). 주소는 호출 레인의 것이다(`parentAgent.laneBase(caller.lane)`). 대상이 작업의 세션이어야 한다.
    - 배정 없는 요청 턴: 부모 레인의 답을 `GET /turn?task_id&turn_id&task_version`(작업의 지금 version)으로 읽는다(`readParentReply`). 묶인 답이 없으면 `GET /turn?replies_for=<작업>`으로 남은 부모 답을 읽어 거절 문장에 후보로 싣고(`offerParentReplies`), `reply_ticket`이 오면 그 답을 쓴다(`namedReplyEvidence`).
    - `carried_by_turn_id`: 에이전트에 묻지 않고 트랜잭션 안에서 이어받은 턴의 기록을 읽는다(`closeCarriedRequest`).
- **출력**: `{turn, turn_version, collected, ticket}`. `collected`는 `accepted`(접수 번호·seq만), `answered`(결과가 턴에 있음), `closed`(끝 시각까지), `failed`(작업자의 턴이 답 없이 끝남), `lost`(접수됐던 턴의 기록이 작업자에게 없음), `undelivered`(접수가 없고 작업자도 받은 적이 없음 — `closeUndeliveredTurn`, 요청이 적힌 턴이면 `explanation`이 먼저 있어야 한다), `handed_over`(뒤 턴이 이어받은 요청)
- **실패**: 읽기가 실패하면 그 이유를 실은 `collectEvidence.reason`이 트랜잭션에서 `conflict` 문장이 된다 — 작업자 영수증이 아직 없음(작업자가 받지 않았거나 배정한 레인이 재시작함), 레인에 닿지 않음, 대상이 작업의 세션이 아님, 이 version에 묶인 부모 답이 없음. 트랜잭션 안에서는 배정이 바뀌었으면, 이미 다른 접수 번호·seq·final·끝 시각이 적혀 있으면, 작업자가 끝나지 않았는데 `close`면 `conflict`다.
- **지켜야 할 조건**:
    - 버전을 받지 않는다. 턴을 바꿨을 때만 `turn_version`을 올리고 작업 `updated_at`을 갱신한다.
    - 같은 값이면 아무것도 바꾸지 않는다. 다시 불러도 안전하다.
    - 접수 번호를 적을 때 발송 상태를 `dispatched`로 정한다.
    - 작업자 결과: `response`에 final 원문을 쓰고 끝 시각은 발송 기록의 `worker_ended_at`에 둔다. 턴의 `ended_at`은 `close`일 때만 쓴다 — 그래야 결과 턴에 검토 질문을 물을 수 있다.
    - 부모 답: `explanation`에 원문을 쓰고 그 끝 시각으로 요청을 닫는다(`close`와 상관없다).
- **사용 용어**: [수거](../glossary.md#수거-collection), [턴](../glossary.md#작업-기록의-턴-work-turn), [발송 기록](../glossary.md#발송-기록-dispatch)

## 수거한 칸의 거절

- **방식**: 함수 호출
- **코드 위치**: `session_work_collect.go` `refuseUncollectedFields`(`patchWorkTurn` 안), `session_work_turns.go` `appendWorkTurn`
- **소비 하위 영역**: 작업·턴 기록
- **지켜야 할 조건**:
    - `turn_patch`는 어느 턴에도 `response`를 쓰지 않는다(비우기는 배정 없는 턴에서만 된다).
    - 배정 턴(발송 기록이 있는 턴)의 `session_seq`·`ended_at`은 쓰지도 비우지도 않는다.
    - 배정 없는 요청 턴의 `ended_at`은 쓰지 않는다. 비우는 것(요청을 다시 여는 것)은 된다.
    - `turn_append`는 `response`를 받지 않는다.
    - 거절은 `invalid_argument`이고 `turn_collect`를 이름으로 댄다.
    - 결과 턴이 다시 열리거나(`ended_at` 비우기) 반납되면(`started_at` 비우기) 그 턴을 가리키던 [완료 판정](../glossary.md#완료-판정-completion-verdict)이 지워진다.

## 결과 턴과 결정

- **방식**: 함수 호출
- **코드 위치**: `session_work_collect.go` `requireCollectedResult` · `session_work_terminal.go` `workAssignment`, `workResultTarget`, `captureLaneAssignment`, `currentResultTurn`, `terminalDecisionResult`
- **소비 하위 영역**:
    - 상태 전이: 검토 열기(결과를 끝내는 선택지의 대상 턴에 수거된 결과가 있어야 한다 — 닫히지 않아도 된다), 완료 판정 기록(수거되고 닫힌 결과 턴, 마지막 결과 뒤에 답하지 않은 요청이 없음)
    - 레인·인계: `captureLaneAssignment`는 부모 레인이 작업·턴을 대고 `lane_ask`를 부를 때 모니터 레인을 작업자로 보는 배정을 읽는다. 발송 대상이 모니터 레인의 쓰기 주소이고 `dispatch_state='intended'`인 최신 열린 턴만 받는다.
- **지켜야 할 조건**:
    - 결과 턴은 배정 턴(접수 번호·seq·`response`가 있음)이거나, 부모 답으로 닫힌 요청 턴(`explanation`·`ended_at`이 있고 seq·`response`가 없음)이다. 판정·결정에 쓸 때는 닫혀 있어야 한다. `carried_by_turn_id`로 닫힌 요청은 모양이 뒤쪽과 같지만 결과가 아니다 — `carrierOf`가 가려 거절한다.
    - 사람이 고른 결정은 `sp_work_review_answer_decision`(`choice_turn_id`·`action`·`target`)이 남긴다. 그 결과의 접수 번호와 기준을 따로 복사하던 기록은 없다.

## 부모 답 기록

- **방식**: 상태 디렉터리의 파일(`parent-replies/<접수 번호>.json`)과 `GET /turn?replies_for=<작업>`(루프백 전용)
- **코드 위치**: `session_work_reply_record.go` `parentReplyRecord`, `claudeWorkload.keepParentReply`, `codexStreamProjector.nameTask`, `serveParentReplies`
- **소비**: `turn_collect`
- **지켜야 할 조건**:
    - 성공으로 끝났고, final이 있고, 작업 기록 호출이 작업 하나 이상의 이름을 댄 부모 발화만 남긴다. 모니터 레인은 남기지 않는다.
    - 최근 256개만 둔다. 세션 상태에 있으므로 재시작과 아카이브 복원 뒤에도 남는다.
    - 기록은 후보일 뿐이다. 어느 요청의 답인지는 `reply_ticket`을 대는 쪽이 정한다.

## 작업자 접수 색인

- **방식**: 함수 호출 (이 도메인이 워크로드 실행에 내주는 것)
- **코드 위치**: `session_work_remote_receipt.go` `workerReceiptIndex`(`intend`·`takeIntent`·`accept`·`collect`·`lookup`), `remoteReceipt`, `collectedRemote`, `assignmentKey`, `receiptDigest`, `codexStreamProjector.workerToolEvent`, `writeInFlight`, `decodeToolResult` · `session_work_parent_reply.go` `managerWorkDB.directReplyContext`, `parentReplyDefinition`, `parentReplyContext`, `codexStreamProjector.readParentContext`, `turnTicketBook.parentTicket`, `directTicketQuery`
- **소비**: 워크로드 실행의 `codex_stream.go`(매니저 러너의 도구 이벤트를 받을 때), `claude.go`(에이전트가 색인을 든다), `turn_ticket.go`(`/turn` 답이 색인과 부모 답 맥락을 찾는다), 모니터 회차(`receiptDigest`)
- **지켜야 할 조건**:
    - 색인은 매니저 러너가 자기 메인 스레드의 도구 이벤트로만 쓴다. 크기에 상한이 있고, 메모리에만 있어 러너가 재시작하면 사라진다 — 그래서 수거는 작업자 끝 시각을 발송 기록에 남겨, 열린 결과 턴을 나중에 레인 없이 닫는다.
    - 작업자 영수증의 final은 매니저 러너가 작업자의 턴을 `session_read`로 읽어야 채워진다. 그 전의 수거는 `accepted`다.
    - 이 메서드들은 워크로드 실행의 타입(`codexStreamProjector`, `turnTicketBook`)에 붙어 있지만 이 도메인 파일에 정의돼 있다. 레포 수준 점검에서 "문서화되지 않은 의존"으로 열려 있다([열린 위험](../../index.md#열린-위험)).
