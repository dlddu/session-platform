# 레인·인계 — 하위 영역 인터페이스

한 매니저 파드의 두 대화(부모·모니터)가 누구인지, 어디서 부르는지, 서로에게 일을 어떻게 넘기는지를 정한다. 호출자의 레인은 인자가 아니라 MCP **주소**에서 읽으므로, 다른 영역은 이 영역이 만든 `workCaller`를 받아 권한을 판정한다.

코드 위치: `data-plane/cmd/agent/` `manager_lane.go`, `session_work_lane.go`.

## workCaller와 레인 주소

- **방식**: 함수 호출 (타입·상수·함수)
- **코드 위치**: `manager_lane.go` `workCaller{lane, incarnation}`, `laneParent`, `laneMonitor`, `isLaneRole`, `laneRoles`, `otherLane`, `laneMCPPath(prefix, role, incarnation)`, `laneCallerFromPath`, `managerLanePathPrefix`, `newLaneIncarnation`, `managerWorkDBLaneMCPURL`
- **소비 하위 영역**:
    - 저장소: `managerWorkDBLaneCaller`, 레인 가드, 도구 목록
    - 스케줄러: 같은 주소 규칙으로 `/scheduler/mcp/lane/<role>/<incarnation>`을 읽는다
    - 부모 기장·직접 진행: `checkDirectWrite`, `claimDirect`
    - 결과 수거: 에이전트 레인 주소 고르기
    - 모니터 회차
- **입력**: 사이드카가 받은 요청 경로
- **출력**: `workCaller`. 레인 하나인 매니저는 `lane == ""`이다.
- **실패**: 접두 아래의 잘못된 주소는 거절한다. 접두 밖의 경로는 옆 경로에 맡긴다.
- **지켜야 할 조건**:
    - 주소는 플랫폼이 부팅마다 쓰는 관리 설정에 들어 있어 모델이 바꿀 수 없다. 권한은 이 주소로 강제된다.
    - `incarnation`은 레인 런마다 새로 만든다(`newLaneIncarnation`).
    - 상대 레인은 항상 `otherLane`으로 유도한다. 호출자가 대상을 고를 길이 없다.
- **사용 용어**: [레인](../glossary.md#레인-lane)

## 레인 쌍 구성

- **방식**: 함수 호출 (이 도메인이 워크로드 실행에 내주는 것)
- **코드 위치**: `manager_lane.go` `managerLane`, `managerPairEnabled`, `managerPairOptIn`, `managerMonitorStateDir`, `withManagerMonitorLane`, `pairManagerLanes`, `serveManagerLanes`, `laneView`, `laneInventory` · 환경 변수 `MANAGER_MONITOR_LANE`, `MANAGER_MONITOR_STATE_DIR`
- **소비**: 워크로드 실행의 `main.go`(쌍 시작), `claude.go`(`/lanes` 경로), `codex.go`(레인별 MCP 주소), `process_memory.go`(레인 이름)
- **지켜야 할 조건**: 모니터 레인은 같은 에이전트 포트의 `/monitor` 접두에서 돈다. 모니터 상태 트리는 따로 둔다.

## monitorLaneClient

- **방식**: 함수 호출 (사이드카 → 같은 파드 모니터 레인 루프백 HTTP)
- **코드 위치**: `session_work_lane.go` `monitorLaneClient`, `newMonitorLaneClient`, `monitorWriteURLFromEnv`(`MANAGER_MONITOR_WRITE_URL`), 메서드 `ask`, `askQueued`, `answer`, `standing`, `recentTurns`, `readLane`, `replay`, `remember`, `rememberAssignment`, `assignmentFor`, 상수 `laneCallTimeout`(10초)
- **소비 하위 영역**:
    - 저장소: `managerWorkDB.monitorLane` 필드
    - 세션 밖 경로: 답변 통지 전달은 `ask`, 재전달 판정은 `answer`, 모니터 보기는 `standing`·`recentTurns`
    - 회수: 레인이 있는지만 본다
- **출력**: 접수 번호(런 + 순번), `/turn` 답, 레인의 큐 상태(`agentQueueState`, [워크로드 실행](../../interfaces/workload.md#agentloopbackclient))
- **지켜야 할 조건**:
    - 쓰기 주소는 루프백만 받는다.
    - `request_id`별 첫 접수 번호를 메모리에 최대 256개(`laneAskIdempotencyKept`) 기억해 재전송을 재생한다. 사이드카가 재시작하면 잊는다.

## callLaneHandover

- **방식**: 함수 호출 (트랜잭션 밖)
- **코드 위치**: `session_work_lane.go` `managerWorkDB.callLaneHandover`, `laneHandoverToolDefinitions`, `isLaneHandoverTool`, 상수 `laneAskTool`, `laneAnswerTool`, `laneAskRequestMax`(16384)
- **소비 하위 영역**: 저장소(`callTool`), 부모 기장·직접 진행(거절 문장이 도구 이름을 안내한다)
- **입력**:
    - `lane_ask`: `request`(원문), `request_id`, 선택 `task_id`·`turn_id`
    - `lane_answer`: `ticket`만
- **출력**: `ticket`, `accepted_seq`, `state`(`queued`·`running`·`done` 등), 재생이면 `replayed: true`
- **실패**: 부모 레인이 아니면 JSON-RPC 오류. 길이 초과, 같은 `request_id`인데 다른 원문이나 다른 작업도 거절한다.
- **지켜야 할 조건**:
    - `task_id`를 대면 두 가지를 먼저 본다.
        - [directRefusesHandover](parent.md#directrefuseshandover): 부모가 쥔 작업이면 거절한다.
        - [captureLaneAssignment](results.md#결과-턴과-결정): 그 턴이 모니터 레인을 대상으로 한 `intended` 배정이어야 한다.
    - 받아들여진 배정은 `lane_answer`가 답하면서 그 턴에 수거한다(`recordWorkerResult`) — 모니터가 받으면 접수 번호와 seq를, 끝나면 final을 쓰고 답에 `collected`를 싣는다. 턴을 닫는 것은 `turn_collect`의 `close`다([turn_collect](results.md#turn_collect)).
- **사용 용어**: [인계](../glossary.md#인계-handover)
