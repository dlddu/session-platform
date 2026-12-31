# 매니저 작업 체계 도메인 인터페이스

이 도메인이 다른 도메인에 내주는 것을 적는다. 계약의 배경과 이유는 `docs/manager-work-system-contract.md`(영문 설계 계약)와 `docs/monitor-task-round.md`에 있고, 여기는 코드에서 확인한 모양만 옮긴다.

도메인 안쪽(하위 영역 9개가 서로 무엇을 주고받는지)은 [매니저 작업 체계 확대판](../manager-work-system/index.md)에 있다.

서버가 도는 곳은 두 군데다.

- **루프백 사이드카**: codex-manager 파드의 `k3s-mcp-proxy` 컨테이너. `withManagerWorkDBMCP`(`data-plane/cmd/agent/manager_work_db_mcp.go`)가 K3s MCP proxy 앞에 매니저 작업 DB MCP와 작업 보기 경로를 끼우고, `withScheduler`(`scheduler.go`)가 스케줄러를 끼운다. 매니저 작업 DB 파일은 이 컨테이너만 마운트한다(`control-plane/internal/adapter/k8s/auth_pool.go` `attachManagerWorkDB`).
- **워크로드 에이전트**: 파드 네트워크에 열린 유일한 컨테이너. 사이드카의 작업 보기를 control plane에 중계하고(`session_work_agent.go`), 매니저의 두 레인을 경로 접두어로 나눈다(`manager_lane.go`).

## 흐름으로 보기

작업 하나가 처음부터 끝까지 어느 인터페이스를 지나는지 순서대로 적는다. 각 단계의 계약은 링크한 절에 있다.

1. **등록** — 부모 레인이 [task_put](#task_puttask_delete)(`expected_version: 0`)으로 사람이 맡긴 일을 `planned` 작업으로 만든다. 모니터는 다음 회차의 `planned` 순회에서 찾는다. 모니터도 같은 호출로 작업을 만들 수 있다.
2. **인계** — 새 작업이 아닌 요청은 부모 레인이 [lane_ask](#lane_asklane_answer)로 모니터 레인 큐에 넣고 [접수 번호](../glossary.md#접수-번호-turn-ticket)를 받는다. 나중에 `lane_answer`로 그 턴의 답을 묻는다.
3. **배정** — 모니터가 다음을 차례로 한다.
    1. `turn_patch`로 `instruction`과 `started_at`을 쓴다. 이때 `claim_token`이 발급된다.
    2. [turn_dispatch](#turn_dispatch)로 `intended`를 기록한다.
    3. [turn_send](#turn_send)를 부른다. 사이드카가 턴의 지시를 작업자 세션에 보내고 접수 번호·수락 seq·`dispatched`를 쓴다.
    4. `task_put {status: "running"}`을 부른다. 서버는 version만 본다.
4. **수거** — 작업자가 끝나면 사이드카가 final 원문을 `response`에 쓴다. [turn_collect](#turn_collect)에 `close: true`를 주면 작업자의 끝 시각으로 턴을 닫는다. 모델은 이 값을 넘기지 않는다(AC-N18).
5. **완료 또는 검토**:
    - 사람의 판단이 필요 없으면 [task_book_put](#task_book_gettask_book_put)에 완료 판정을 쓰고 `task_put {status: "completed"}`(`complete`)를 부른다. 판정이 없으면 완료 쓰기는 `conflict`다.
    - 사람이 판단해야 하면 [task_review_open](#task_review_opentask_review_resumetask_review_complete)으로 `review`에 넣고, 질문과 선택지를 내놓는다(`ask`).
6. **[검토 답변](../manager-work-system/glossary.md#검토-답변-review-answer)** — 앱이 [POST /work/review-answers](#post-workreview-answers)로, 부모가 채팅에서 받은 답이면 [task_review_answer](#task_review_answer)로 사람의 답을 저장한다. `review`인 작업만 받는다. 한 트랜잭션에서 다음이 일어난다.
    - 새 턴이 생긴다.
    - 작업이 `review`에서 `planned`로 접수된다(`receiveReviewAnswerOnReviewTask`).
    - 고른 선택지에 `action`이 있으면 결정이 기록된다.

    커밋한 뒤 사이드카가 모니터 레인에 답변 통지를 한 번 보낸다(기록하지 않는다 — 놓치면 정기 회차가 찾는다).
7. **재개와 완료** — 모니터가 제출된 턴을 처리하고 [task_review_resume](#task_review_opentask_review_resumetask_review_complete)으로 `running`에 되돌린다. 수락이 제출되면 `task_review_complete`(`accept_and_complete`)로 끝낸다.
8. **백스톱** — 예약된 반복 프롬프트([scheduler MCP](#scheduler-mcp))가 모니터를 깨우면 `task_list`(status=planned, 이어서 status=running)와 각 작업의 `turn_list`(open=true)로 진행 중·예정 작업과 그 미결 요청을 훑는다. 회차 전용 명단 도구는 없다.

갈래는 둘이다. 끝난 작업(`completed`·`cancelled`)은 다시 열리지 않는다 — 정정은 새 작업이다(2026-12-11).

- 취소(`cancel`)
- 부모가 한 작업을 직접 쓰는 [직접 진행](#task_direct_claimtask_direct_releasetask_direct_get)

상태 이동 전체는 [상태 이동](#상태-이동)에 있다.

## db MCP

- **방식**: MCP(JSON-RPC 2.0 over HTTP POST) 루프백. 서버 이름 `session-platform-manager-work-db`(`managerWorkDBMCPServerName`)
- **주소**: 워크로드 컨테이너가 받는 `MANAGER_WORK_DB_MCP_URL`(= `http://127.0.0.1:<proxy>/manager-work-db/mcp`, `k8s.CodexChatManagerWorkDBMCPURL`). 레인 짝이 켜진 파드는 레인마다 `/manager-work-db/mcp/lane/<role>/<incarnation>`을 따로 등록한다(`manager_lane.go` `managerWorkDBLaneMCPURL`, `codex.go`). 루프백이 아닌 URL은 에이전트가 거부한다(`managerWorkDBMCPURLFromEnv`)
- **코드 위치**: 서버 `manager_work_db_mcp.go` `managerWorkDB.serveMCP`·`callTool`, 도구 목록 `session_work_tools.go` `workToolDefinitions`·`workSurfaceTail`, 실행 `session_work.go` `managerWorkDB.work`
- **소비 도메인**: 워크로드 실행 — codex-manager 레인의 모델이 관리 설정(`config.toml`)에 `db` MCP로 등록된 주소로 부른다(`codex.go`)
- **호출자 신원**: 어느 레인이 부르는지는 인자가 아니라 **요청이 들어온 경로**가 정한다(`managerWorkDBLaneCaller` → `workCaller{lane, incarnation}`). 경로는 플랫폼이 부팅 때마다 다시 쓰는 관리 설정 안에 있어 모델이 바꿀 수 없다. 접두어 아래의 잘못된 경로는 K3s MCP로 흘러가지 않고 404로 거절된다
- **레인별 표면** (`managerWorkDBToolDefinitions`, `laneToolDefinitions`, `managerWorkDB.toolDefinitions`):

| 주소 | 호출자 | 받는 도구 |
|---|---|---|
| `/manager-work-db/mcp` | 레인 하나인 매니저 (`lane=""`) | 작업 기록 도구 전부 — 읽기·쓰기·기장·검토 3종·취소 백필. 회차·직접 진행·인계 도구는 없다. 부모 에이전트 주소가 있으면 `task_direct_reply_context`·`task_review_answer`, 디버그 사이드카면 `raw_query`·`raw_exec` |
| `/manager-work-db/mcp/lane/parent/<run>` | 부모 레인 | 읽기, 직접 진행 3종, 직접 진행이 여는 쓰기(목록에는 보이지만 직접 진행 중인 작업에만 통과. `task_put`은 새 `planned` 작업을 만들 때도 통과), `lane_ask`·`lane_answer`, 기장 읽기, `parent_check_answer`·`parent_check_list`. 부모 에이전트 주소가 있으면 `task_direct_reply_context`·`task_review_answer`. 디버그 사이드카면 `raw_query`·`raw_exec` |
| `/manager-work-db/mcp/lane/monitor/<run>` | 모니터 레인 | 작업 기록 도구 전부, 회차 5종, `task_direct_get`, `parent_check_answer`를 뺀 `parent_check_*`. 인증된 모니터에만 `reclaim_snapshot_workload_pod` |

- **지켜야 할 조건**:
  - 이 DB는 채팅 **슬롯**의 장부이지 플랫폼 세션 목록이 아니다.
  - 어떤 도구도 세션 생성·삭제, 푸시, 턴 시작을 하지 않는다. 턴을 여는 것은 `lane_ask`와 답변 통지 경로뿐이고, 둘 다 같은 파드 안 레인의 큐에 프롬프트를 넣는다.
  - codex-task·Claude 작업자는 이 DB를 받지 않는다.
  - 쓰기의 기본 주인은 모니터 레인이다. 부모 레인은 새 `planned` 작업을 만들고, 있는 작업은 직접 진행으로 하나만 넘겨받는다(AC-N11·N17).
- **사용 용어**: [작업 기록](../manager-work-system/glossary.md#작업-기록-work-records), [레인](../manager-work-system/glossary.md#레인-lane), [직접 진행](../manager-work-system/glossary.md#직접-진행-direct-hold), [모니터 회차](../manager-work-system/glossary.md#모니터-회차-monitor-round)

## db MCP 공통 계약

아래 도구 모두에 적용된다.

- **트랜잭션**: 도구 호출 하나가 SQLite 트랜잭션 하나다(`managerWorkDB.work`). 순서는 인자 검증(`validateWork`) → 스키마 게이트(`migrateWork`) → 쓰기 멱등성 조회(`replayWorkWrite`) → 직접 진행 검사(`checkDirectWrite`) → 본 작업 → 쓰기 응답 저장 → 커밋. 호출마다 30초 한도(`managerWorkDBCallTimeout`)
- **인자**: 모르는 필드와 `null` 값은 실행 전에 거절한다(`callWork`, `checkWorkFields`). 턴 필드는 "이름을 댔는가"와 "`null`로 지웠는가"를 따로 기록해 patch가 언급하지 않은 필드를 건드리지 않는다(`readWorkTurnFields`)
- **id 모양**: 작업 id·`request_id`·선택 id 모두 1~128자 `[A-Za-z0-9_-]`(`session_work_records.go` `workID`). 버전·턴 id·seq는 `9007199254740991`(`requestSafeInt`) 이하
- **멱등**: [매니저 작업 DB 쓰기 멱등성](../manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency). 쓰기 도구(`isWorkMutation`)는 `request_id`를 받는다. 같은 id·같은 인자면 처음 커밋된 응답을 그대로 돌려주고, 같은 id·다른 인자면 `conflict`다. 지문은 `sha256(도구 이름 + 인자 JSON)`(`replayWorkWrite`)이라 같은 id를 다른 도구에 쓰면 `conflict`다. 처음 응답은 `sp_work_write_replies`에 남는다. 실패한 호출은 id를 예약하지 않는다. 읽기 도구에는 이 규칙이 없다
- **세 갈래 compare-and-swap** (`session_work_guard.go`): 한 작업에 대한 쓰기는 무엇을 바꾸느냐에 따라 다른 카운터를 잡는다. 각 교환은 조건부 `UPDATE` 한 번이고, 영향받은 행 수로 승자를 가린다.

| 쓰기 | 잡는 값 | 움직이는 값 |
|---|---|---|
| `task_put`, `task_delete`, 검토 3종 | `expected_version` | 작업 `version` |
| `turn_append`, `turn_patch`, `turn_dispatch` | `expected_version`(움직이지 않고 비교만) + `expected_turn_version` | `turn_version` |
| `task_book_put` | `expected_book_version` | `book_version` |

턴 쓰기와 기장 쓰기가 작업 `version`을 올리지 않는 데는 이유가 있다. 앱이 보여 주는 선택지가 작업 버전에 묶여 있어서, 일상적인 부기가 화면을 무효로 만들면 안 되기 때문이다.

- **오류**: 도구 오류는 `isError: true`인 결과로 `{code, error}`를 싣는다. 코드는 `invalid_argument`, `not_found`, `conflict`, `schema_version`, `storage_error`다. `storage_error`는 커밋됐는지 모른다는 뜻이므로, 같은 인자로 재시도해 확인한다. 호출 형식이 틀렸거나, 레인이 부를 수 없는 도구이거나, 없어진 도구 이름이면 JSON-RPC 오류다
- **한도** (`session_work.go` 상수): 제목 512바이트, 설명·완료 기준 8,192바이트, 턴 텍스트 65,536바이트, 선택지 6개(라벨 80·문장 1,000), 산출물 20개(각 1,024), 목록 한 쪽 1~100(기본 20), 기장 64KiB·세션 관계 64개, 검토 필드 4,096, 검토 이력 32개
- **사용 용어**: [매니저 작업 DB 쓰기 멱등성](../manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency), [스키마 게이트](../manager-work-system/glossary.md#스키마-게이트-schema-gate)

## task_get·task_list

- **방식**: MCP 도구 (읽기)
- **코드 위치**: `data-plane/cmd/agent/session_work_tasks.go` `readWorkTask`, `listWorkTasks`, 상태 해석 `session_work_review.go` `resolveWorkTaskAnswer`
- **소비**: 모든 레인
- **입력**: `task_get {id}` · `task_list {status?, session_id?, after_id?, limit?}`. `session_id: "none"`은 배정되지 않은 작업이다. 영역 밖 상태(퇴역한 `blocked` 포함)는 `invalid_argument`로 거절한다
- **출력**: `task_get` → `{task, turns_total, turn_version, book_version, latest_turn?, action_intents?, original_title?}` · `task_list` → `{tasks, next_cursor}`
- **지켜야 할 조건**:
  - `task.status`는 **표시 상태**다. 이 이미지가 모르는 값으로 저장된 행(옛 `blocked` 포함)은 `unknown`으로 답하고, 그때만 `stored_status`·`status_basis`가 붙는다.
  - 상태 필터는 해석한 **뒤에** 자른다. 그래서 짧은 쪽에도 커서가 올 수 있으니, 빈 커서가 나올 때까지 읽는다. 쪽은 스냅샷이 아니므로 id로 중복을 걸러 낸다.
  - `latest_turn`은 검토 중이면 열린 검토가 가리키는 턴이다(`workDecisionTail`). 시간 순서상 마지막 턴과 다를 수 있다 — 옛 이미지가 옛 턴에 연 검토가 그렇다. 그 검토가 이미 답을 받았거나 열린 검토 기록이 없으면 마지막 턴을 쓴다. 답을 받았는지는 검토를 연 시각 뒤에 온 검토 답변으로 본다.
  - `turn_version`·`book_version`은 쓰기 전에 잡아야 하는 카운터라서 읽기 응답에 함께 실린다.
- **사용 용어**: [작업 상태](../manager-work-system/glossary.md#작업-상태-work-status)

## task_put·task_delete

- **방식**: MCP 도구 (쓰기)
- **코드 위치**: `session_work_tasks.go` `putWorkTask`, `deleteWorkTask`, 검토 진입 가드 `refuseToEnterReviewWithoutTheQuestion`, 검토 이탈 가드 `refuseToLeaveReviewWithoutTheAnswer`
- **소비**: 모니터 레인과 레인 하나인 매니저. 부모 레인은 새 작업을 `planned`로 만들 때(`registersWorkTask`)와 직접 진행 중인 작업에 `task_put`을 쓴다. `task_delete`는 부모 레인이 부를 수 없다
- **입력**: `task_put {id, request_id, expected_version, task{session_id, title, description, completion_criteria, status}}` — 전체 교체라서 다섯 필드가 모두 필수이고, `expected_version: 0`이 생성이다. `task_delete {id, request_id, expected_version}`
- **출력**: `task_put` → `{task}` · `task_delete` → `{id, version, deleted: true}`
- **실패**:
  - 버전이 맞지 않으면 `conflict`다.
  - 지운 id로 다시 만들면 `conflict`다(`sp_work_retired`).
  - `review`로 만들거나 옮기는 쓰기는 `conflict`다. 검토는 `task_review_open`으로 연다(`refuseToEnterReviewWithoutTheQuestion`).
  - 표시상 `review`인 작업을 떠나는 쓰기는 모두 거절된다. `planned`·`unknown`으로 가는 쓰기도 마찬가지다(`refuseToLeaveReviewWithoutTheAnswer`).
  - `task_put`에 기장(`record`)을 함께 실으면 거절된다.
- **지켜야 할 조건**:
  - 상태는 version CAS 아래 쓴 값 그대로다. 서버는 영역 안의 낱말(`workStatuses`)인지와 `review`의 출입, 있는 작업을 `completed`로 옮길 때의 완료 판정만 본다. 새 작업도 `review` 말고는 어느 상태로든 만들 수 있다. 다만 부모 레인이 지목 없이 만드는 작업은 `planned`여야 한다(`invalid_argument`).
  - 열린 검토 기록이 있는 작업은 `running`·`completed`로 옮길 수 없다. 검토 호출이 닫는다.
  - 표시된 상태를 그대로 다시 쓰면 디스크의 옛 바이트(이 이미지가 모르는 값)를 지키고, 답은 표시 상태로 한다.
  - `task_delete`는 턴과 완료 판정을 지우고 id를 은퇴시킨다. 기장·턴 옆 부기·쓰기 응답은 지우지 않는다([데이터](../data.md#작업과-턴)).
- **사용 용어**: [작업 상태](../manager-work-system/glossary.md#작업-상태-work-status), [검토](../manager-work-system/glossary.md#검토-review)

## 상태 이동

상태는 쓰는 쪽이 쓴 값이다. 2026-12-12에 AC-N15의 사건 표·사건별 증거 검사·전이 의도 테이블·트리거를 모두 걷어냈고, 스키마 버전 6이 그 울타리를 지운 모양이다([데이터](../data.md#매니저-작업-db-sqlite)). 남은 제약은 사건이 아니라 검토의 것이다.

| 이동 | 경로 | 남은 제약 |
|---|---|---|
| 아무 상태 → 아무 상태 | `task_put` | version CAS. `review`로 가는 이동은 거절, 표시상 `review`이면 거절, 열린 검토 기록이 있으면 `running`·`completed` 거절 |
| → `review` | `task_review_open` | 작업의 마지막 턴이면서 열린 턴, 끝난 작업(`completed`·`cancelled`)은 거절 |
| `review` → `planned` | 검토 답변 저장(`POST /work/review-answers`·`task_review_answer`)만 | 사람이 검토 답변을 보낸 트랜잭션에서 접수된다(`receiveReviewAnswerOnReviewTask`) |
| → `running` | `task_review_resume` | 열린 검토 뒤에 저장된 요청 |
| → `completed` | `task_review_complete` | 열린 검토가 있거나 이미 재개된 `running`, 원래 기준 인용, 열린 요청 없음 |
| `completed` → `cancelled` | `task_cancel_backfill` | 기장의 구조화된 취소 진술 |

## turn_append·turn_patch·turn_list

- **방식**: MCP 도구
- **코드 위치**: `session_work_turns.go` `appendWorkTurn`, `patchWorkTurn`, `listWorkTurns`, 수거한 칸 거절 `session_work_collect.go` `refuseUncollectedFields`, 질문 검사 `session_work_review_turn_validation.go`
- **소비**: 쓰기는 모니터 레인과 레인 하나인 매니저, 직접 진행 중이면 부모 레인도 쓴다. `turn_list`는 모든 레인
- **입력**:
  - `turn_append {task_id, request_id, expected_version, expected_turn_version, turn}`
  - `turn_patch {task_id, turn_id, request_id, expected_version, expected_turn_version, turn}`
  - `turn_list {task_id, open?, after_turn_id?, limit?}`
  - `turn`에 담을 수 있는 필드는 `session_seq`, `request`, `instruction`, `response`, `explanation`, `question`, `choices`, `artifacts`, `requested_at`, `started_at`, `ended_at`이다.
- **출력**: 턴 하나 — `turn_patch`가 `started_at`을 처음 쓰면 `claim_token`이 함께 온다 · `turn_list` → `{turns, next_cursor}`
- **실패**:
  - 검토 중인 작업에 `turn_append`는 거절된다. DB 트리거 `sp_work_review_refuses_turn`도 막는다. 사람의 새 요청은 요청 경로로만 들어온다.
  - 이미 잡힌 턴에 `started_at`을 쓰면 `conflict`다.
  - 끝난 턴(`ended_at` 있음)의 `request`·`instruction`·`response`·`explanation`은 고칠 수 없다. 다시 열려면 `ended_at`을 지운다.
  - `question`·`choices`는 비우는 것(`null`·`[]`)만 받는다. 적으려 하면 `invalid_argument`다 — 사람에게 묻는 길은 [task_review_open](#task_review_opentask_review_resumetask_review_complete) 하나다(`session_work_turns.go` `refuseQuestionOutsideReview`, 2026-12-11).
  - `review`가 아닌 작업의 최신 턴은 질문·선택지 없이 투영된다(`workDecisionTail`). 옛 이미지가 남긴 것은 `turn_list`에 이력으로 남는다.
  - 검토 중인 질문과 선택지는 제출 전까지 바꿀 수 없다. 트리거 `sp_work_review_preserves_offer`도 막는다.
  - 돌아온 결과의 칸은 쓰지 못한다 — 어느 턴에도 `response`를 쓰지 않고, 배정 턴의 `session_seq`·`ended_at`과 요청을 닫는 `ended_at`도 쓰지 않는다(요청을 다시 여는 비우기는 된다). `turn_append`도 `response`를 받지 않는다. 모두 `invalid_argument`이고 [turn_collect](#turn_collect)를 이름으로 댄다(AC-N18).
- **지켜야 할 조건**:
  - 턴 id는 DB 전체에서 증가하므로(`AUTOINCREMENT`) 일어난 순서와 같다.
  - `turn_list {open: true}`는 요청이 있고 `ended_at`이 없는 턴, 곧 처리할 큐다. 읽는다고 소비되지 않는다. 턴은 결과가 수거되고 닫혀야 소비된다.
  - `response`는 작업 세션의 최종 답 원문이다. 부모의 요약은 `explanation`에 쓴다.
  - `response`·`session_seq`·끝 시각은 [turn_collect](#turn_collect)가 에이전트에게서 읽어 쓴다. 모델이 넘긴 값은 받지 않는다.
- **사용 용어**: [claim 토큰](../manager-work-system/glossary.md#claim-토큰-claim-token), [선택지](../manager-work-system/glossary.md#선택지-choice)

## turn_collect

- **방식**: MCP 도구
- **코드 위치**: `session_work_collect.go` `turnCollectDefinition`, `managerWorkDB.readCollectEvidence`, `collectWorkTurn`, `recordWorkerResult`, `recordParentReply`, `closeStoredResult`, `session_work_reply_record.go` `recordNamedReply`, `closeCarriedRequest` · 모니터 레인 배정은 `session_work_lane.go` `lane_answer`가 같은 `recordWorkerResult`로 수거한다
- **소비**: 모니터 레인과 레인 하나인 매니저, 직접 진행 중이면 부모 레인도 쓴다
- **입력**: `{task_id, turn_id, close?, reply_ticket? | carried_by_turn_id?}` — 결과 값은 받지 않는다. 뒤의 둘은 배정 없는 요청을 사후에 닫는 근거이고 함께 줄 수 없다. 버전도 받지 않는다
- **출력**: `{turn, turn_version, collected: accepted|answered|closed|failed|lost|undelivered|handed_over, ticket}`. `handed_over`는 `carried_by_turn_id`를 함께 준다. `failed`(작업자의 턴이 답 없이 끝남)는 `worker_status`·`worker_ended_at`을 함께 준다. `lost`는 접수됐던 턴의 기록이 작업자에게 없다. `undelivered`는 접수가 없고 작업자도 받은 적이 없다
- **실패**: `conflict` — 읽을 작업자 영수증이 없음(작업자가 받지 않았거나 배정한 레인이 재시작함), 배정이 읽은 뒤 바뀜, 이미 다른 접수 번호·seq·final·끝 시각이 적힘, 작업자가 끝나지 않았는데 `close`, 이 version에 묶인 부모 답 없음, 배정도 요청도 아닌 턴
- **지켜야 할 조건**:
  - 작업자 배정 턴: 접수 번호를 발송 기록에, 수락 seq를 `session_seq`에, 작업자가 끝났으면 final 원문을 `response`에 쓰고 작업자 끝 시각을 발송 기록(`worker_ended_at`)에 남긴다. `close`면 그 끝 시각으로 턴을 닫는다. 닫지 않으면 결과 턴에 검토 질문을 물을 수 있다.
  - `turn_send`로 나간 턴은 작업자 영수증 대신 턴의 키로 작업자에게 묻는다(`sentEvidence`). 어느 레인이 부르든, 매니저나 작업자가 재시작했든 같다.
  - `failed`·`lost`인 턴은 `close`가 `response`를 비운 채 닫는다.
  - `undelivered`인 턴도 `close`가 그렇게 닫는다(`unconfirmedEvidence`, `closeUndeliveredTurn`). 요청이 적힌 턴이면 `explanation`이 있어야 한다. 작업자에게 물을 수 없거나 작업자가 그 턴을 갖고 있으면 `conflict`다.
  - 부모가 답한 요청: final 원문을 `explanation`에 쓰고 그 끝 시각으로 닫는다.
  - 묶이지 않은 부모 답: 거절이 후보의 접수 번호를 대고, `reply_ticket`으로 다시 부르면 같은 방식으로 닫는다. 다른 `explanation`이 이미 있으면 `conflict`다.
  - `carried_by_turn_id`: 뒤 턴의 지시가 이 요청의 번호를 대고 결과가 수거·닫혀 있으면 그 끝 시각으로 닫는다. `explanation`이 있어야 하고 바뀌지 않는다. 이렇게 닫힌 요청은 완료 판정의 근거가 되지 못한다(`carrierOf`).
  - 같은 값이면 아무것도 바꾸지 않는다. 턴을 바꾸면 `turn_version`을 올린다.
  - 접수 번호를 적으면 발송 상태를 `dispatched`로 정하고, 그 뒤로 `observed=not_accepted` 재발송은 거절된다.
- **사용 용어**: [수거](../manager-work-system/glossary.md#수거-collection), [발송 기록](../manager-work-system/glossary.md#발송-기록-dispatch)

## turn_send

- **방식**: MCP 도구
- **코드 위치**: `session_work_send.go` `turnSendDefinition`, `managerWorkDB.sendTurn`(트랜잭션 전의 쓰기), `recordSentTurn` · 결과 기록 `runTurnResults`, `recordTurnResults`(끝난 턴은 [모니터에 알린다](../manager-work-system/interfaces/outside.md#턴-종료-통지))
- **소비**: `turn_collect`와 같다
- **입력**: `{task_id, turn_id, claim_token, tool_approvals?}`. `tool_approvals`는 `session_write`의 `toolApprovals`다. 버전과 `request_id`는 받지 않는다 — 다시 불러도 같은 턴이다
- **출력**: `turn_collect`의 `accepted`와 같은 모양에 `turn_key`·`replayed`
- **실패**: `conflict` — `turn_dispatch(intended)`가 없음, 토큰이 다름, 지시가 없음, 대상이 작업의 세션이 아님, 이미 `session_write`로 나감, 보낸 뒤 지시가 바뀜, 작업자가 받지 않음(보관된 세션 포함). 다시 불러도 되는지는 문장이 말한다
- **지켜야 할 조건**:
  - 키는 배정(작업·턴·발송 키·대상·지시)으로 만들고, 쓰기 전에 발송 기록에 적는다.
  - 응답을 잃으면 작업자에게 그 키를 물어본 뒤 답한다.
  - 키를 모르는 옛 작업자 이미지가 받은 턴은 `turn_key`를 비워 둔다. 그 턴은 `session_write`로 나간 턴처럼 수거한다.
- **사용 용어**: [발송 기록](../manager-work-system/glossary.md#발송-기록-dispatch), [수거](../manager-work-system/glossary.md#수거-collection)

## turn_dispatch

- **방식**: MCP 도구
- **코드 위치**: `session_work_turns.go` `dispatchWorkTurn`, 회차 연계 `session_work_round.go` `guardRoundDispatch`
- **소비**: `turn_patch`와 같다
- **입력**: `{task_id, turn_id, request_id, expected_version, expected_turn_version, claim_token, operation_key, dispatch_state, operation_target?, observed?, proof_id?, expected_book_version?}`. `dispatch_state`는 `intended`(하기로 정함) 또는 `dispatched`(넘김)다
- **지켜야 할 조건**:
  - 바깥 행동을 **하기 전에** 기록한다. 턴을 잡은 쪽의 `claim_token`이 있어야 하고, 끝난 턴에는 기록할 수 없다.
  - `dispatched`를 `intended`로 되돌릴 수 없고, 같은 `operation_key`의 `operation_target`을 바꿀 수 없다.
  - 다른 키로 다시 보내려면 `observed: "not_accepted"`로 앞의 발송이 닿지 않았음을 밝혀야 한다. 회차가 예약한 키라면 `proof_id`와 기장의 `details.round_nonacceptance` 증거도 필요하다.
  - 이 기록이 바깥 시스템에서 "정확히 한 번"을 보장하지는 않는다. 키로 중복을 거르는 것은 받는 쪽의 몫이다. 작업자 세션은 [turn_send](#turn_send)가 붙인 키로 거른다(AC-C3 4~7번). `session_write`로 직접 다시 보내면 턴이 하나 더 생긴다.
- **사용 용어**: [발송 기록](../manager-work-system/glossary.md#발송-기록-dispatch)

## task_book_get·task_book_put

- **방식**: MCP 도구
- **코드 위치**: `session_work_parent.go` `readWorkLegacy`, `putWorkLegacy`, 완료 판정 `session_work_completion.go` `recordCompletionVerdict`·`bookVerdict`
- **소비**: 읽기는 모든 레인. 쓰기는 모니터 레인과 레인 하나인 매니저, 직접 진행 중이면 부모 레인도 쓴다. 기장이 퇴역한 슬롯(`sp_work_task_book` 표가 없다)에서는 두 도구가 `tools/list`에 없고, 부르면 퇴역 거절이 답한다
- **입력**: `task_book_get {task_id}` · `task_book_put {task_id, request_id, expected_book_version, record{stage, owner, sessions[], details{}, completion_verdict?}}` — 옛 필드 이름 `completion_check`도 받는다
- **출력**: `{task_id, stage, owner, sessions, details, task_version, book_version, completion_verdict?, action_intents?}` — 이관이 남긴 사본에서 오던 `kind`·`legacy_status`는 2026-12-13 에 뺐다
- **지켜야 할 조건**:
  - 기장은 합의된 작업·턴에 없는 부모의 부기를 담는다 — 승인 범위, 세션 관계와 커서(`nextOffset`·`seq`·`end_seq`), 보존 상태, 취소 진술, 열린 검토와 그 이력.
  - 쓰기는 전체 교체다. 다만 열린 검토(`details.review`)와 그 이력은 쓰기에서 빠져도 보존된다(`preserveOpenDecision`).
  - JSON으로 읽을 수 없는 기장은 그대로 두고, 그 위에 쓰는 것을 거절한다.
  - `completion_verdict {result_turn_id, completion_criteria, evidence}`는 모니터의 완료 판정이다. `details.criteria_met=true`와 `details.remaining=[]`를 함께 써야 받아들여지고, 완료로 들어가는 쓰기가 이것을 요구한다. 두 이름이 함께 와서 다르면 `invalid_argument`다.
  - 녹취·자격 증명·로그인 코드는 넣지 않는다(`docs/manager-work-system-contract.md`).
- **사용 용어**: [부모 기장](../manager-work-system/glossary.md#부모-기장-task-book), [완료 판정](../manager-work-system/glossary.md#완료-판정-completion-verdict)

## task_review_open·task_review_resume·task_review_complete

- **방식**: MCP 도구
- **코드 위치**: `session_work_review.go` `openTaskReview`, `closeTaskReview`, `requireCompletableTask`, `reviewAnsweredByAReviewAnswer`
- **소비**: 모니터 레인과 레인 하나인 매니저. 부모 레인은 직접 진행 중에도 부를 수 없다
- **입력**:
  - `task_review_open {task_id, request_id, turn_id, expected_version, expected_turn_version, expected_book_version, review{target, scope, route, question, basis, choices}}`
  - `resume`·`complete`: `{task_id, request_id, expected_version, expected_book_version, outcome}` — `outcome`은 `evidence`, `remaining`, `completion_criteria`. `accepted`·`accepted_turn_id`·`accepted_request`는 선택이고 닫힌 검토 이력에 적힐 뿐 대조하지 않는다(`accepted: false`만 거절)
- **전이**:
  - `open`: `→ review`. 열린 검토가 있으면 같은 주제는 `already_open`, 다른 주제는 `conflict`다. `completed`·`cancelled`는 `conflict`로 거절한다. 사람에게 질문·선택지를 내놓는 길은 이 호출 하나다.
  - `resume`: `planned → running`. 열린 검토 뒤에 저장된 요청이 있어야 한다.
  - `complete`: `→ completed`. 열린 검토가 있거나 이미 재개된 `running` 작업이어야 하고, 원래 기준을 그대로 인용하며 열린 요청 턴이 없고, 모니터의 완료 판정이 있어야 한다(AC-N19). 사람이 고른 선택이 `accept`인지는 읽지 않는다.
- **실패**:
  - 같은 대상·범위·경로를 다시 열면 `already_open`이고, 다른 질문이 겹치면 `conflict`다.
  - `turn_id`가 작업의 마지막 턴이 아니면 `conflict`다. 결과를 `close` 없이 수거해 열린 그 턴에 묻거나, 마지막 턴이 끝났으면 새 턴을 더해 거기에 묻는다.
  - 선택지에는 보낼 수 있는 문장이 하나 이상 있어야 한다. "직접 입력" 자리표시만 있으면 거절된다(`isFreeInputPlaceholder`).
  - 표시상 `review`인 작업에 `resume`·`complete`를 부르면 `conflict`다. 검토 답변이 먼저 작업을 `planned`로 받아야 한다.
  - `complete`는 다음이 모두 맞아야 통과한다.
    - `accepted_turn_id`가 **최신** 요청 턴이고, 그 턴에 `accept` 결정이 기록돼 있다.
    - `accepted_request`가 그 요청 원문과, `completion_criteria`가 작업의 원래 기준과 글자 그대로 같다.
    - 남은 일·미결 요청·열린 질문·미수거 배정이 없다.
  - 거절된 전이는 작업·턴·기장 변경을 모두 되돌리고 쓰기 응답도 남기지 않는다.
- **지켜야 할 조건**: 검토를 **떠나는** 도구는 없다. 검토를 끝내는 것은 사람이 검토 답변 경로로 낸 제출이다. 이전 검토는 덮어쓰지 않고 `details.review_history`로 옮긴다.
- **사용 용어**: [검토](../manager-work-system/glossary.md#검토-review), [선택지](../manager-work-system/glossary.md#선택지-choice)

## task_cancel_backfill

- **방식**: MCP 도구 (일회성)
- **코드 위치**: `session_work_cancel.go` `backfillCancelledTasks`
- **소비**: 모니터 레인과 레인 하나인 매니저. 기장이 퇴역한 슬롯의 목록에는 없다 — 읽을 진술이 남아 있지 않다
- **입력**: `{request_id, after_id?, limit?, dry_run?}` — 작업을 지목하지 않고 버전도 잡지 않는다
- **출력**: `scanned`, 쓴 작업(출발 상태와 근거 필드), `already_cancelled`, `refused`(사유), `counted_as_delivered`, 그리고 제목을 지울 수 없어 남긴 `title_kept`
- **지켜야 할 조건**:
  - `completed`인 작업만 쓴다. 살아 있는 작업은 상태를 이름으로 대며 거절한다.
  - 근거는 기장의 `details.cancelled: true`(JSON 불리언)나 `details.cancellation`(객체)뿐이다. 산문이나 `[취소]` 제목 접두어는 근거가 아니다.
  - 쓴 작업의 제목에서 접두어를 떼고, 원래 제목은 `sp_work_task_title_original`에 남긴다. `task_get`은 그것을 `original_title`로 답한다.
  - 다시 돌려도 새로 쓰는 것이 없다.
- **사용 용어**: [작업 상태](../manager-work-system/glossary.md#작업-상태-work-status)

## task_direct_claim·task_direct_release·task_direct_get

- **방식**: MCP 도구
- **코드 위치**: `session_work_direct.go` `claimDirect`, `releaseDirect`, `readDirect`, 쓰기 판정 `checkDirectWrite`, 인계 거절 `managerWorkDB.directRefusesHandover`
- **소비**: `claim`·`release`는 부모 레인만, `get`은 부모·모니터 레인이 부른다. 레인 하나인 매니저는 셋 다 받지 못한다
- **입력**: `claim {task_id, request_id, selection_id, expected_version, basis}` · `release {task_id, request_id, expected_direct_version, reason, next_action}` · `get {task_id?}`
- **출력**:
  - `claim`: 직접 진행 행과, 이미 진행 중인 열린 턴들. 턴마다 접수 seq, 잡혀 있었는지, 발송 기록, 새로 발급한 `claim_token`이 붙는다.
  - `release`: 아직 끝나지 않은 턴(`open_turns`)을 인수인계 메모로 돌려준다.
  - `get`: 지금 잡힌 것. `task_id`를 주면 그 작업의 세대별 이력을 준다.
- **지켜야 할 조건**:
  - 직접 진행은 한 번에 하나다. 부분 유니크 인덱스 `sp_work_direct_one_held`가 보장한다.
  - 잡혀 있는 동안 쓰기 5종(`task_put`, `turn_append`, `turn_patch`, `turn_dispatch`, `task_book_put`)은 그 작업에 한해 부모만 쓸 수 있고, 모니터는 거절된다. 다른 작업은 그대로다.
  - `claim`은 열린 턴의 claim 토큰을 다시 발급해 모니터의 토큰을 무효로 만든다. `started_at`과 발송 기록은 그대로 둔다.
  - 같은 `selection_id`로 다시 claim하면 부모 재시작으로 보고 세대를 그대로 둔다. 다른 `selection_id`는 거절한다.
  - `release`는 행을 지우지 않는다. 다음 claim은 세대를 올려 새 행을 덧붙인다.
  - 잡힌 작업을 `lane_ask`로 넘기면 보내기 전에 거절된다.
  - 이 DB 밖에서는 아무 권한도 주지 않는다.
- **사용 용어**: [직접 진행](../manager-work-system/glossary.md#직접-진행-direct-hold)

## parent_check_request·answer·apply·withdraw·list

- **방식**: MCP 도구. 사이드카에 모니터 레인과 부모 에이전트 주소가 모두 있을 때만 목록에 오른다
- **코드 위치**: `session_work_parent_check.go` `managerWorkDB.callParentCheck`, 전달 `session_work_parent_check_notice.go` `parentCheckCycle`(직접 진행 이벤트 루프 `runDirectEvents` 안)
- **소비**: `request`·`apply`·`withdraw`는 모니터 레인, `answer`는 부모 레인, `list`는 둘 다
- **입력**: `request {task_id, turn_id, items[{check, evidence_needed}], context?}` · `answer {check_id, results[{item, outcome, evidence?, limit?, resume_when?}]}` · `apply {check_id, conclusion, next_action}` · `withdraw {check_id, reason}` · `list {task_id?, after_id?}`
- **출력**: 쓰기는 `{check, replayed}`, `list`는 `{checks, next_cursor?}`
- **지켜야 할 조건**:
  - `request_id`가 없다. 끝나지 않은 요청은 작업마다 하나이고 같은 내용이면 그것을 답한다. 답·반영은 `check_id`와 내용으로 재호출을 가린다.
  - 거절하면서도 바뀐 요청을 거두는 쓰기는 남아야 하므로, 거절은 트랜잭션을 되돌리지 않고 밖으로 나른다(`runParentCheck`).
  - 전달 문구는 `parentCheckPrompt`가 원본이고 플러그인 마켓플레이스의 `task-lifecycle/references/parent-verification.md`가 인용한다.
- **실패**: 바뀌었거나 거둔 요청, 다른 답·다른 반영, 검토 중이거나 부모가 쥔 작업은 `conflict`. 다른 레인의 호출은 JSON-RPC 오류

## task_direct_reply_context

- **방식**: MCP 도구
- **코드 위치**: `session_work_parent_reply.go` `managerWorkDB.directReplyContext`, `codexStreamProjector.readParentContext`, 수거 `session_work_collect.go` `readParentReply`·`recordParentReply`
- **소비**: 부모 레인 또는 레인 하나인 매니저. 사이드카에 부모 에이전트 주소(`SESSION_SCHEDULER_AGENT_URL`)가 있을 때만 목록에 오른다
- **입력·출력**: `{task_id, turn_id}` → `{task_id, turn_id, task_version}`
- **지켜야 할 조건**:
  - 대상은 작업의 마지막 턴이 아니어도 된다. 그 턴은 요청이 있고, 아직 끝나지 않았고, 작업자 배정(`session_seq`·발송 기록)이 없어야 한다.
  - 부모가 작업자 없이 직접 답할 때 쓴다. 부모 발화가 끝난 뒤 [turn_collect](#turn_collect)가 그 final을 에이전트의 `/turn`에서 읽어 `turn.explanation`에 원문 그대로 쓰고 그 끝 시각으로 요청을 닫는다.
  - 한 발화에 서로 다른 맥락이 둘이면 모호하므로 연결하지 않는다.

## task_review_answer

- **방식**: MCP 도구
- **코드 위치**: `session_work_chat_answer.go` `managerWorkDB.callChatAnswer`, 저장 `session_work_http.go` `storeReviewAnswerFrom`, 받은 메시지 `person_messages.go`
- **소비**: 부모 레인 또는 레인 하나인 매니저. 사이드카에 부모 에이전트 주소가 있을 때만 목록에 오른다
- **입력·출력**: `{task_id, review_turn_id, question, message, choice?, context?}` → `{turn, status, replayed, handoff, answer}`
- **지켜야 할 조건**:
  - 저장은 앱의 [POST /work/review-answers](#post-workreview-answers)와 같은 함수다. 직접 진행 경계는 거치지 않는다 — 부모가 쥐지 않은 작업에도 쓴다.
  - 본문은 에이전트가 받은 메시지의 원문이다. 에이전트 `GET /person-messages`(루프백 전용)가 메모리에서 답한다.
  - control plane이 `X-Session-Person-Message`를 붙여 보낸 메시지만 사람의 말로 센다. 붙이는 조건은 `api.speaksForPerson`(`PERSON_CHAT_SERVICE_ACCOUNTS`)이고, 파드 안에서 온 요청의 헤더는 무시한다(`saidByPerson`).
  - 멱등 키는 작업·검토 턴·메시지에서 만든다. 부르는 쪽이 넘기지 않는다.
- **실패**: `message_not_found`(최근 메시지를 함께 답한다), `sender_not_proven`(다른 세션·예약·출처 불명 — 앱에서 답하게 한다), `messages_unavailable`, `stale_review`, `no_open_question`, 그 밖에는 검토 답변 저장의 거절 그대로

## 모니터 회차 도구

`monitor_round_inspect` 하나다. 2026-12-17에 `monitor_round_intent`가 모니터 행(`monitor_get`·`list`·`put`·`delete`)과 함께 퇴역했다 — 예약의 조건이 그 행이었고, 같은 배정이 두 번 나가지 않게 하는 일은 턴 claim과 `turn_dispatch`·`turn_send`가 이미 한다. 2026-12-14에 `monitor_round_prepare`·`monitor_round_next`가 퇴역했다 — 회차는 명단을 만들지 않고 `task_list`·`turn_list`로 살아 있는 기록을 순회한다.

- **방식**: MCP 도구
- **코드 위치**: `session_work_round.go` `runRound`, `inspectRound`, `guardRoundDispatch` · 표 퇴역의 백업·게이트 드롭은 `session_work_round_retire.go`(호출처 없음, 2단계 전용)
- **소비**: 모니터 레인만. 다른 호출자는 `conflict "requires the monitor lane"`을 받고, 레인 하나인 매니저의 목록에도 없다. 모니터 레인의 목록에도 예약이 남은 슬롯에서만 나온다(`roundLedgerEmpty`)
- **입력**: `limit`, `after_id`, `after_turn_id`. 응답은 `reserved`·`uncollected`와 `reservations` 배열(항목마다 `task_id`·`turn_id`·`action_intents`)이다. 옛 이미지가 남긴 예약 원장을 읽으며 세대로 거르지 않는다
- **지켜야 할 조건**:
  - 회차는 색인하지 않는다. 모니터가 `task_list status=planned`·`task_list status=running`을 각자의 `next_cursor`로 끝까지 읽고, 그 작업마다 `turn_list open=true`를 그 턴 커서로 끝까지 읽는다. 열린 턴이 없는 작업이 등록 경우(턴 0)다. `review`·`completed`·`cancelled`·`unknown` 작업은 `task_list`의 상태 필터에서 이미 빠진다. 대상이 없으면 빈 페이지가 오고, 그것이 빈 회차다. 끊기면 첫 페이지부터 다시 읽는다 — 저장된 커서가 없다.
  - 순회가 돌려주는 것에는 발송 권한이 없다. 「시작하지 않은 검토 답변 턴 먼저」는 명단의 우선순위 칸이었고 함께 퇴역했다(`turn_list`는 턴 출처를 싣지 않는다) — 검토 답변의 빠른 길은 답변 통지이고 회차는 백스톱이므로, 백스톱 안의 순서는 작업 id·턴 id 순이다.
  - 옛 예약이 남은 작업은 `turn_dispatch`가 그냥 지나가지 않는다. 받는 쪽이 거절했다는 증거(`observed=not_accepted`·`proof_id`)가 있어야 예약된 키가 한 번 다시 나간다.
  - 회차는 항목마다 처리 여부·판단을 적지 않는다. 그 칸도, 중단 지점을 남기는 체크포인트도 없다 — 2026-12-14에 `monitor_round_settle`과 함께 걷었다. 어디까지 왔는지는 Task·Turn의 공식 기록과 작업자 영수증이 답한다.
  - 회차 도구는 상태 전이를 하지 않는다. 전이는 위의 전이 도구와 검토 답변 경로의 몫이다.
- **사용 용어**: [모니터 회차](../manager-work-system/glossary.md#모니터-회차-monitor-round)

## lane_ask·lane_answer

- **방식**: MCP 도구. 사이드카가 루프백 HTTP로 모니터 레인 큐에 쓴다(`MANAGER_MONITOR_WRITE_URL` = `http://127.0.0.1:<agent>/monitor/write`)
- **코드 위치**: `data-plane/cmd/agent/session_work_lane.go` `monitorLaneClient.askQueued`, `answer`, `managerWorkDB.callLaneHandover`
- **소비**: 부모 레인만. 모니터와 레인 하나인 매니저에게는 목록에도 없고, 불러도 거절된다
- **입력**:
  - `lane_ask {request(1~16,384자), request_id, task_id?, turn_id?}` — `task_id`·`turn_id`를 주면 `request_id`가 그 턴의 `operation_key`여야 한다. 그 배정은 이후 접수 관측에 쓰인다(`captureLaneAssignment`).
  - `lane_answer {ticket}`
- **출력**:
  - `lane_ask`: 레인이 발급한 접수 번호(ticket). 턴을 기다리지 않는다.
  - `lane_answer`: 그 턴의 상태(`queued`·`running`·`done`)와 답. 거절도 답이다 — `unknown_run`(레인이 재시작해서 사라짐), `absent`(발급한 적 없음), `expired`(너무 오래됨).
- **지켜야 할 조건**:
  - 같은 `request_id`에 같은 요청이면 처음 접수 번호를 돌려주고, 다른 요청이면 `conflict`다.
  - 이 기억은 사이드카 메모리에만 있다(최대 256, `laneAskIdempotencyKept`). 사이드카가 재시작하면 같은 `request_id`가 새 턴을 연다.
  - 레인이 받지 않으면 접수 번호도 기억도 남기지 않는다.
  - 사라진 요청을 다시 보내지 않는다. 다시 물을지는 사람과 대화하는 부모가 정한다.
- **사용 용어**: [인계](../manager-work-system/glossary.md#인계-handover), [레인](../manager-work-system/glossary.md#레인-lane), [턴](../glossary.md#턴-turn)

## reclaim_snapshot_workload_pod

- **방식**: MCP 도구 → control plane 내부 HTTP `POST /api/v1/internal/monitor/sessions/{id}/reclaim-workload-pod`
- **코드 위치**: `data-plane/cmd/agent/monitor_reclaim.go` `managerWorkDB.callMonitorReclaim`, `reclaimStoredWorker`, `verifyWorkerResults`, `submitMonitorReclaim`
- **소비**: 모니터 레인만. 넷이 모두 맞아야 목록에 오른다(`canReclaim`).
  - 레인 짝이 켜져 있다.
  - incarnation이 있는 모니터 레인이다.
  - `MONITOR_RECLAIM_URL`이 설정돼 있다.
  - 요청의 `Authorization: Bearer <증명>`이 `MONITOR_LANE_PROOF_FILE`의 SHA-256과 맞는다. 증명은 모니터 레인 워크로드가 시작할 때 만들고, 메모리 EmptyDir에는 다이제스트만 남긴다(`newMonitorProof`, `codex.go`).
- **입력**: `{session_id, name, uid, node}` — 스냅샷된 작업자 세션의 잔류 파드 좌표
- **지켜야 할 조건**:
  - 보내기 전에 이 슬롯의 기록으로 그 작업자의 결과가 모두 수거됐는지 확인한다(`verifyWorkerResults`). 관련 작업이 모두 `completed`·`review`이고, 작업자 턴마다 발송 기록·claim·관측 final·끝 시각이 맞아야 한다.
  - 네트워크를 부르기 전에 회수 기록(`sp_work_reclaim_claims`, 키는 UID)을 `pending`으로 먼저 커밋한다. 같은 UID를 다른 좌표로 부르면 거절된다.
  - control plane 쪽의 [모니터 파드 회수 내부 API](entry.md#모니터-파드-회수-내부-api)가 다시 확인한다 — 파드 토큰, 불변 grant ConfigMap, 슬롯 PVC 마운트, Lease 보유자.
  - 파드가 실제로 사라졌는지는 따로 확인해야 한다.

## raw_query·raw_exec

- **방식**: MCP 도구 (디버그)
- **코드 위치**: `manager_work_db_mcp.go` `managerWorkDB.query`, `exec`, `rawSQLOffered`
- **소비**: 부모 레인 또는 레인 하나인 매니저. 사이드카가 `MANAGER_WORK_DB_RAW_SQL=debug`(codex ConfigMap 키 `manager-work-db-raw-sql`)로 열려 있을 때만 받는다. 다른 값을 주면 시작 오류이고, 모니터 레인은 받지 않는다
- **지켜야 할 조건**:
  - 결과는 1,000행·1MiB에서 자른다.
  - 호출이 끝나면 열린 트랜잭션을 되돌린다. 트랜잭션은 `raw_exec` 한 번 안에서 열고 닫는다.
  - `rowsAffected`·`lastInsertId`는 연결 카운터이지 커밋된 합계가 아니다.
  - 원시 SQL이라도 상태 변경은 전이 트리거가 막는다.

## 제거된 도구 이름

`ledger_*`(11종), `work_legacy_get`·`work_legacy_put`, `work_migrate`, `work_migration_report`, `work_rollback_export`, `work_retire`, `work_state`, `work_backups`, `work_backups_prune`.

- **코드 위치**: `session_work.go` `workRemovedTools`
- **지켜야 할 조건**:
  - 목록에는 없지만, 부르면 "unknown tool"이 아니라 대신 쓸 도구를 JSON-RPC 오류로 알려 준다(예: `ledger_requests_list` → `turn_list with open=true`). 대신할 도구가 없으면 "옮길 것이 없다"고 답한다.
  - 옛 `tools/list`를 쥔 부모가 첫 호출에서 바뀐 것을 알게 하려는 것이다.
  - 이 이름들은 다른 용도로 다시 쓰지 않는다.

## mountManagerWorkRoutes

- **방식**: 함수 호출 (워크로드 실행 → 매니저 작업 체계)
- **코드 위치**: `data-plane/cmd/agent/session_work_agent.go` `mountManagerWorkRoutes(mux, c, monitor)`, 부르는 곳은 `claude.go` `claudeRoutes` 한 곳
- **소비 도메인**: 워크로드 실행 — 에이전트 HTTP 서버가 자기 mux를 넘긴다
- **다는 경로**: `GET /lanes`([레인 경로와 GET /lanes](#레인-경로와-get-lanes)), `GET /scheduler`([GET /scheduler](#get-scheduler)), `GET /work/tasks`·`/work/turns`·`/work/monitor`, `POST /work/review-answers`([작업 기록 조회·요청 API](#작업-기록-조회요청-api))
- **지켜야 할 조건**:
  - 워크로드는 이 함수 하나만 부르고 이 도메인의 경로 처리 함수 이름을 모른다. 이 도메인이 경로를 더하거나 걷으면 이 함수만 바뀐다.
  - `monitor`는 매니저 파드의 둘째 레인이고, 다른 모든 워크로드와 모니터 레인 자기 경로에서는 nil이다(`claudeRoutes`와 같다).
  - 에이전트 자신의 경로(`/queue`·`/turn`·`/turns`·`/write` 등)는 워크로드 실행이 단다. `/queue`는 [agentLoopbackClient](workload.md#agentloopbackclient)의 에이전트 쪽이다.
- **사용 용어**: [레인](../manager-work-system/glossary.md#레인-lane), [작업 기록](../manager-work-system/glossary.md#작업-기록-work-records)

## 작업 기록 조회·요청 API

세션 밖에서 작업 기록에 닿는 유일한 길이다. 세 홉이 같은 모양을 나른다.

| 홉 | 코드 위치 |
|---|---|
| control plane `/api/v1/sessions/{id}/work/...` | `control-plane/internal/api/work.go` → `service/manager.go` `WorkTasks`·`WorkTurns`·`CreateReviewAnswer`·`WorkMonitor` → `adapter/agent/work.go` |
| 에이전트 `/work/tasks`·`/work/turns`·`/work/review-answers`·`/work/monitor` | `data-plane/cmd/agent/session_work_agent.go` `relayWorkView`, `serveAgentReviewAnswers` (장착은 [mountManagerWorkRoutes](#mountmanagerworkroutes)) |
| 사이드카 `/manager-work-db/work/tasks`·`turns`·`requests`·`monitor` (루프백 전용) | `session_work_http.go`, `session_work_monitor_view.go` |

- **소비 도메인**: 세션 수명주기(`adapter/agent/work.go`)와 그 위의 진입점·테넌시. 실제로 부르는 쪽은 레포 밖 채팅 앱의 작업 패널이다(이 레포의 `web/`은 이 경로를 부르지 않는다)
- **공통 조건**:
  - **수동적**이다. 읽기도 요청 저장도 접근으로 치지 않고, 스냅샷을 복원하지 않고, 턴을 시작하지 않는다.
  - codex-manager가 아니면 501이다. 파드가 없거나 스냅샷 상태면 409인데, "작업 없음"이 아니라 "지금 읽을 길이 없음"이라는 뜻이다(`Service.workReadable`).
  - 다른 테넌트의 세션은 없는 세션과 똑같이 답한다.
  - 사이드카는 `{code, error}`로 거절한다(`workViewStatus`). `not_found`는 404, `conflict`·`schema_version`·`stale_choice`·`task_closed`는 409, 나머지는 400이다. SQLite 메시지는 밖으로 내보내지 않는다.
- **노출하지 않는 것**: claim 토큰, operation key, 발송 상태, 부모 기장. 부모가 다른 시스템에 넘긴 것은 사람이 읽는 기록이 아니다.
- **계약 문서**: `control-plane/api/openapi.yaml`에는 아래 네 경로가 아직 없다. 모양의 정본은 `control-plane/internal/session/work.go`·`work_monitor.go`의 타입이다.
- **사용 용어**: [작업 기록](../manager-work-system/glossary.md#작업-기록-work-records), [검토 답변](../manager-work-system/glossary.md#검토-답변-review-answer)

### GET /work/tasks

- **control plane**: `GET /api/v1/sessions/{id}/work/tasks?limit&after_id&status&session_id`
- **출력**: `session.WorkTaskPage {tasks[], next_cursor}`. 레코드(`session.WorkTaskRecord`)마다 다음이 담긴다.
  - 합의된 작업 열
  - `turns_total`, `latest_turn`
  - `migrated` — 옛 원장에서 온 작업
  - 해석된 상태라면 `stored_status`·`status_basis`
- **지켜야 할 조건**:
  - `limit`이 1~100 밖이면 깎지 않고 400이다.
  - `status`는 도메인 값만 받는다. 퇴역한 `blocked`는 400이다.

### GET /work/turns

- **control plane**: `GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns?limit&after_turn_id&before_turn_id&open`
- **출력**: `session.WorkTurnPage {task, turns[], next_cursor, order?}`. 턴마다 합의된 필드 전부와 `origin`이 담긴다. `origin`은 세션이 쓴 턴이면 비어 있고, 검토 답변이면 `review_answer`, 2026-12-12 전 같은 경로가 저장한 턴이면 `app_request`, 옛 원장 요청에서 옮긴 턴이면 `user_request`다.
- **지켜야 할 조건**:
  - 기본은 오래된 것부터다.
  - `before_turn_id`가 **있으면**(값이 0이거나 비어도) 최신부터 주고 `order: "desc"`가 붙는다. 이 매개변수를 모르는 배포는 그냥 무시하므로, `order` 표시가 없는 쪽을 뒤집어 읽으면 안 된다.
  - 두 경계를 함께 주면 400이다.
  - 없는 작업은 빈 쪽이 아니라 404다.

### POST /work/review-answers

- **control plane**: `POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers` `{id, text, author, choice_turn_id?}`. 작업 id는 경로에만 있어서, 본문으로 다른 작업을 가리킬 수 없다. 옛 이름 `.../requests`(control plane)와 `/work/requests`(에이전트)는 2026-12-12에 지웠다 — 부르면 없는 경로로 답한다
- **코드 위치**: 사이드카 `session_work_http.go` `managerWorkDB.storeReviewAnswer` → `session_work_views.go` `storeReviewAnswerAsTurn`, 답변 통지 `session_work_answer_notice.go` `managerWorkDB.sendAnswerNotice`
- **출력**: 처음 저장이면 201, 같은 id·같은 문장의 재시도면 200이다. 본문은 `{turn, replayed}`다. 답변 통지 결과는 싣지 않는다(2026-12-13 `notice`·옛 `relay` 제거)
- **실패**:
  - 400: id·author 모양이 틀렸거나, 문장이 1~8,192바이트 밖이다(control plane `session.ReviewAnswerTextMax`, 사이드카 자체 한도는 65,536)
  - 404: 없는 작업
  - 409: 같은 id에 다른 문장, 지운 작업, 끝난 작업(`completed`·`cancelled` — `task_closed` → `session.ErrConflict`, 턴을 남기지 않는다), 검토 중이 아닌 작업(`planned`·`running`·`unknown` — `not_in_review` → `session.ErrConflict`, 턴을 남기지 않는다), 낡은 선택(`stale_choice` → `session.ErrWorkChoiceStale` — 검토 중이 아닌 작업에 보낸 선택도 여기다), 저장 중 작업이 움직임, 파드 없음
  - 501: 레인이 없는 타입
- **한 트랜잭션에서 일어나는 일**:
  1. 같은 id의 재시도면(출처 `review_answer`, 옛 `app_request` 둘 다 찾는다) 이미 있는 턴으로 답하고 끝낸다.
  2. 표시상 `review`가 아니면 거절한다(끝난 작업 `task_closed`, 선택이면 `stale_choice`, 그 밖은 `not_in_review`).
  3. 고른 선택지라면 지금 검토가 내놓은 턴의 문장과 정확히 맞는지 본다.
  4. 작업을 `planned`로 받는다(작업 버전 상승).
  5. 답 문장으로 새 턴을 덧붙이고 출처(`review_answer`, 호출자 id, author)를 기록한다.
  6. 선택지에 `action`이 있으면 결정(`sp_work_review_answer_decision`)을 기록한다.
  7. 턴 카운터를 올린다.

  커밋한 **뒤에**, 레인 짝이고 재시도가 아니면 모니터 레인에 루프백으로 한 번 알린다. 실패해도 응답은 201이고 다시 보내지 않는다.
- **지켜야 할 조건**:
  - 자유 입력은 `choice_turn_id`를 빼고 보내며, 낡았다는 이유로 거절되지 않는다.
  - author는 호출자가 인증 경계에서 얻은 값이다. 부기일 뿐 아무 권한도 주지 않는다.
  - 재시도는 상태를 다시 움직이지 않는다.

### GET /work/monitor

- **control plane**: `GET /api/v1/sessions/{id}/work/monitor` — 매개변수 없음
- **코드 위치**: 사이드카 `session_work_monitor_view.go` `managerWorkDB.workMonitorView`, control plane 형태 `control-plane/internal/session/work_monitor.go` `WorkMonitorView`
- **출력**:
  - `paired` — 레인 하나인 매니저는 `false`이고 레인·활동이 없다.
  - `lane` — 모니터 레인 자신의 `/queue` 답. 답하지 않으면 `observed: false`와 그 이유가 온다.
  - `activity` — 이번 레인 실행의 최근 턴(`scope: "this_lane_run"`). 레인이 재시작하면 비어서 시작한다.
- **지켜야 할 조건**: 모든 홉이 GET이고, 시작·취소·재전송을 하지 않는다. 턴의 말이나 최종 답은 싣지 않는다 — 원본은 레인 대화와 작업 기록에 있다.

## 레인 경로와 GET /lanes

- **방식**: HTTP (control plane → 워크로드 에이전트)
- **코드 위치**: `data-plane/cmd/agent/manager_lane.go` `withManagerMonitorLane`, `serveManagerLanes`(`/lanes`, 장착은 [mountManagerWorkRoutes](#mountmanagerworkroutes)), `managerLanePaths` · control plane `adapter/agent/lane.go` `HTTPClient.Lanes`, `lanePathPrefix`, 형태 `control-plane/internal/session/lane.go`
- **소비 도메인**: 세션 수명주기 — `GET /api/v1/sessions/{id}/lanes`, 그리고 `lane` 매개변수가 붙은 read·write·stream·steer
- **입력·출력**:
  - `/lanes`는 이 파드가 실제로 띄운 레인 목록(`laneInventory`)을 돌려준다.
  - 모니터 레인의 대화는 `/monitor` 접두어 아래 경로로 닿는다: `/healthz`·`/read`·`/write`·`/stream`·`/queue`·`/steer`·`/turn`·`/turns`·`/plugins/refresh/turn`. 이 중 `/queue`·`/turn`·`/turns`는 루프백 전용이다.
  - 부모 레인은 에이전트의 원래 경로를 그대로 쓴다.
- **지켜야 할 조건**:
  - 레인 경로가 받는 것은 그 대화에 속한 것뿐이다. 체크포인트·복원·인증 슬롯·작업 보기처럼 파드나 슬롯 단위인 것은 레인 주소가 없다.
  - 짝은 codex-manager에만 있다(`MANAGER_MONITOR_LANE=1`, codex ConfigMap 키 `manager-monitor-lane`). 다른 타입에서 켜면 시작 오류다. `0`·`1`·빈 값이 아닌 값은 오타로 보고 거절한다.
  - 모니터 레인의 CLI는 `MANAGER_MONITOR_RUNNER`(ConfigMap 키 `manager-monitor-runner`)가 고른다 — 없거나 `codex`면 Codex, `claude`면 Claude Code(`manager_monitor_claude.go`). 부모 레인은 항상 Codex다. 두 러너의 스트림 투사기는 `turnRecorder`를 구현해 접수 기록과 공개 이벤트를 같은 모양으로 남긴다 — 새 러너가 이것을 빠뜨리면 모니터가 일을 맡기고도 결과를 수거하지 못한다.
  - 레인이 없는 타입에는 `session.ErrLanesUnsupported`(501)를 돌려준다.
- **사용 용어**: [레인](../manager-work-system/glossary.md#레인-lane)

## scheduler MCP

- **방식**: MCP over HTTP 루프백 (`SESSION_SCHEDULER_MCP_URL`, 경로 `/scheduler/mcp`, 레인별 주소는 `/scheduler/mcp/lane/<role>/<run>`)
- **코드 위치**: `data-plane/cmd/agent/scheduler.go` `scheduler.callTool`, 에이전트 주소 해석 `scheduler_agent.go`
- **소비 도메인**: 워크로드 실행 — codex 세션의 모델이 "나중에·반복해서" 돌 프롬프트를 등록한다(`codex.go`가 관리 설정에 등록)
- **도구**: `schedule_once`, `loop_create`, `loop_next`, `schedule_list`, `schedule_cancel`
- **출력**: 예약 실행은 등록한 레인의 루프백 `POST /write`로 들어간다(AC-P2). control plane을 거치지 않는다
- **지켜야 할 조건**:
  - 실행이 갈 레인은 인자가 아니라 등록이 들어온 주소로 정해진다(AC-P4). 유휴 판정, 한 번에 하나, 거절 뒤 재시도가 레인마다 따로다.
  - 한도(`scheduler.go` 상수): 예약 20개, 프롬프트 16KiB, 반복 간격 1분~24시간, 한 번 실행 지연 최대 7일, 수명 7일. 5초마다 확인하고, 거절되면 30초 뒤 다시 한다.
  - 예약은 사이드카 메모리의 `schedules` 맵에만 있다. 사이드카가 재시작하거나 파드가 새로 뜨면(동결·복원·삭제) 사라진다. 레인만 재시작하면 남고, 그때 돌던 회차만 잃는다.
- **사용 용어**: [스케줄](../manager-work-system/glossary.md#스케줄-schedule), [레인](../manager-work-system/glossary.md#레인-lane)

## GET /scheduler

- **방식**: HTTP
- **코드 위치**: 에이전트 `scheduler_agent.go` `serveAgentScheduler`(`agentSchedulerPath`, 장착은 [mountManagerWorkRoutes](#mountmanagerworkroutes))가 사이드카 `scheduler.go` `serveState`(`/scheduler/state`)로 넘긴다
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `ActiveSchedules` ← `service/manager.go` `Service.holdingForSchedules`)
- **출력**: 살아 있는 예약 수
- **지켜야 할 조건**: 예약이 남아 있는 codex 세션은 유휴 회수기가 얼리지 않는다(AC-P3). 읽지 못하면 보통 유휴 규칙을 적용한다.
- **사용 용어**: [스케줄](../manager-work-system/glossary.md#스케줄-schedule), [유휴 회수](../glossary.md#유휴-회수-idle-reaper)
