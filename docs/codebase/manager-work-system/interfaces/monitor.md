# 모니터 루프·회차·회수 — 하위 영역 인터페이스

모니터 레인이 자기 루프가 돌았는지 적는 행, 한 번 돌며 진행 중·예정 작업(planned·running)을 살아 있는 기록에서 순회하는 회차, 회차가 예약한 바깥 행동을 실제 발송 직전에 다시 허가하는 장치, 남아 있는 작업자 파드를 회수하는 도구가 여기 있다. 회차의 계약과 운영 전환 절차는 [`docs/monitor-task-round.md`](../../../monitor-task-round.md)에 있다.

코드 위치: `data-plane/cmd/agent/` `session_work_monitor.go`, `session_work_round.go`, `monitor_reclaim.go`.

## runMonitorTool

- **방식**: 함수 호출 (공유 데이터 `sp_work_monitor`)
- **코드 위치**: `session_work_monitor.go` `runMonitorTool`, `readMonitor`, `listMonitors`, `putMonitor`, `deleteMonitor`, `workMonitor`, `workMonitorInput`, `isMonitorState`, `monitorToolDefinitions`, `validateMonitorTool`
- **소비 하위 영역**: 저장소(도구 분배, 도구 목록)
- **지켜야 할 조건**:
    - 모니터 행은 사람의 작업이 아니다. 작업 보기에 나오지 않는다.
    - `sp_work_monitor` 테이블 정의는 저장소의 `workSchemaLive`에 있고, 쓰는 코드는 이 영역뿐이다.
    - 회차는 이 행의 `note`(`dispatch_mode`, `generation`, `run.id`)와 `version`으로 자기 실행을 확인한다.
    - `adoptMonitorRow`·`monitorAdoptionRefusals`는 호출처가 없다(원장 이관의 흔적).
- **사용 용어**: [모니터 루프](../glossary.md#모니터-루프-monitor-row)

## runRound

- **방식**: 함수 호출 (공유 데이터 `sp_work_round_*`)
- **코드 위치**: `session_work_round.go` `runRound`, `roundDefinitions`, `validateRound`, `isRoundTool`, `nextRoundBatch`, `roundInstruction`, `inspectRound`, `reserveRoundEffect`, `previewRound`, `consumeRoundRefusal`, `recordRoundPermit`, `roundCounts`, `workRoundDDL`
- **소비 하위 영역**: 저장소(도구 분배, 도구 목록, DDL)
- **입력**: `monitor_round_intent`·`inspect`. 호출자는 모니터 레인이어야 한다(`workCaller`). 없어진 `monitor_round_settle`·`prepare`·`next`는 `workRemovedTools`가 받고, `prepare`·`next`의 답은 그 둘을 대신하는 두 순회를 이름으로 말한다(`session_work.go` `roundWalkAnswer`).
- **부르는 다른 하위 영역**:
    - 작업·턴 기록: `loadWorkTask`, `loadWorkTurn`
    - 상태 전이: `resolveWorkTaskAnswer`
    - 부모 기장: `readWorkLegacy`, `workTableExists`(직접 진행 소유자를 옛 기장과 `sp_work_direct` 중 있는 곳에서 읽는다, `roundDirectOwner`)
    - 결과 수거: `receiptDigest`
- **지켜야 할 조건**:
    - 회차 행은 목록이다. 상태를 옮기지 않고, 작업·턴·선택지를 만들지 않으며, 회차 자신의 판단도 적지 않는다.
    - 상태 이동은 기존 `task_put`·검토 호출이 한다.
    - `next`는 목록을 소비하지 않는 페이지 읽기다. 커서는 직전 페이지 마지막 항목의 두 id이고 어디에도 저장하지 않는다 — 끊긴 순회는 첫 페이지부터 다시 읽는다.
    - `sp_work_round_item`·`sp_work_round`과 그 전용 색인은 이 이미지가 만들지도 읽지도 쓰지도 않는다. 남아 있는 슬롯은 행째 보존하고, 새로 만들거나 다시 연 DB에는 생기지 않는다.
    - 물리 제거는 **`sp_work_round_item`과 그 전용 색인만** 가져가고 헤더 `sp_work_round`는 보존한다(삭제 전후 단언). 운영자가 사이드카 루프백 경로로 손수 부르는 backup→verify→apply이며, 시작·배포 경로는 이것을 부르지 않는다(`session_work_round_retire.go`, `session_work_round_maintenance.go`, 스키마 버전은 11 그대로).
    - `intent`는 새 실행 키에 대해 한 번만 `may_attempt`를 돌려준다. 그때 실행 허가(`sp_work_round_permit`)에 모니터 행 version·generation·run과 작업·기장 version을 적는다.
- **사용 용어**: [모니터 회차](../glossary.md#모니터-회차-monitor-round)

## guardRoundDispatch

- **방식**: 함수 호출
- **코드 위치**: `session_work_round.go` `guardRoundDispatch(ctx, tx, a, turn) error`, `roundDirectOwner`
- **소비 하위 영역**: 작업·턴 기록(`dispatchWorkTurn`이 `intended`를 적기 전)
- **출력**: 오류만
- **실패**: `conflict`
    - 직접 진행 소유자가 있음
    - 허가가 낡음: 모니터 행이 `running`이 아님, 또는 모니터 version·작업 version·기장 version·`dispatch_mode`·generation·run 중 하나가 바뀜
- **지켜야 할 조건**:
    - 그 작업·턴에 회차가 예약한 `assign` 행동이 **없으면** 아무것도 하지 않는다. 그래서 회차를 쓰지 않는 옛 경로의 발송은 영향을 받지 않는다.
    - 예약이 있으면, 등록 근거로만 예약된 배정을 첫 실제 배정 턴에 묶는다.
- **사용 용어**: [회차 실행 허가](../glossary.md#회차-실행-허가-round-permit)

## roundEffects

- **방식**: 함수 호출 (공유 데이터 `sp_work_round_effect`)
- **코드 위치**: `session_work_round.go` `roundEffects(ctx, tx, task) ([]roundEffect, error)`, `roundEffect`
- **소비 하위 영역**: 작업·턴 기록, 부모 기장(`task_book_get`의 `action_intents`)
- **지켜야 할 조건**: 직접 진행 인계나 옛 경로가 예약 **뒤**, `turn_dispatch` **전**에 끼어들 수 있다. 그래서 같은 작업의 기장 읽기에 예약된 행동을 함께 싣는다. 대조는 작업자 영수증으로 한다.

## callMonitorReclaim

- **방식**: 함수 호출 (트랜잭션 밖) + control plane 내부 HTTP
- **코드 위치**: `monitor_reclaim.go` `managerWorkDB.callMonitorReclaim`, `canReclaim`, `reclaimStoredWorker`, `verifyWorkerResults`, `verifyTaskWorkerTurns`, `submitMonitorReclaim`, `monitorReclaimDefinition`, `newMonitorProof`, `monitorProofKey`, `monitorPodTarget`, 도구 이름 `reclaim_snapshot_workload_pod`
- **소비 하위 영역**: 저장소(도구 분배, 도구 목록)
- **이 도메인 밖의 소비**: 워크로드 실행 `codex.go`가 모니터 레인을 띄울 때 `newMonitorProof`로 증명 파일을 만든다(`MONITOR_LANE_PROOF_FILE`).
- **입력**: 회수할 작업자 파드(세션·이름·UID·노드)
- **지켜야 할 조건**:
    - 모니터 레인이 있어야 한다. 호출자가 모니터 레인이고 런 id가 있어야 하며, `MONITOR_RECLAIM_URL`이 설정돼 있어야 한다.
    - MCP 요청의 `Bearer` 값(64자)의 SHA-256이 증명 파일과 같아야 한다(`canReclaim`, 상수 시간 비교). raw SQL 디버그 스위치는 보지 않는다.
    - 트랜잭션 둘로 나뉜다(`reclaimStoredWorker`).
        1. 그 작업자 세션의 결과가 작업 기록에 수거돼 있는지 확인한다(`verifyWorkerResults`). 확인되면 회수 기록 `sp_work_reclaim_claims`에 그 UID의 `pending` 행을 넣는다. 같은 UID가 다른 좌표로 이미 있으면 거절한다.
        2. 다시 확인하고 control plane을 부른다(`submitMonitorReclaim`). 거절(`errReclaimRefused`)이면 `pending` 행을 지우고, 성공이면 결과로 바꾼다.
    - 2단계의 control plane 호출은 트랜잭션 **안에서** 한다. 그동안 연결 하나뿐인 DB를 쥔다([복잡성](../complexity.md#회수는-트랜잭션-안에서-네트워크를-부른다)).
    - control plane 쪽 계약은 [모니터 파드 회수 내부 API](../../interfaces/entry.md#모니터-파드-회수-내부-api)에 있다.
