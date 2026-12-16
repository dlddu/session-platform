# 매니저 작업 체계 — 용어집

[매니저 작업 체계](#매니저-작업-체계-manager-work-system) 도메인의 용어를 모은 곳이다. 이 도메인 용어는 여기에만 있다. 레포 [용어집](../glossary.md)은 나머지 도메인의 용어(세션, 인증 슬롯, 사이드카, 턴 등)만 담고, 이 도메인 용어는 항목 없이 이 파일을 가리킨다. 다른 문서는 이 도메인 용어를 이 파일로 링크한다. 지금 쓰지 않는 옛 용어는 이 파일에 두지 않고 [퇴역 용어](retired-terms.md)에 모았다.

## 층

용어를 **누가 그 말을 쓰는가**로 세 층에 나눴다. 위층 용어의 정의는 아래층 용어 없이 읽히게 썼다. 아래층으로 갈수록 위층의 약속을 지키기 위해 생긴 말이다. 층 안에서는 앞의 용어가 뒤의 용어를 설명하는 순서로 놓았다.

| 층 | 누가 쓰는 말인가 | 답하는 질문 | 용어 |
|---|---|---|---|
| 1층 | 사람(앱 사용자)과 매니저가 함께 | 무슨 일이 어디까지 왔고, 내가 무엇을 할 수 있나 | [작업 기록](#작업-기록-work-records), [작업 기록의 턴](#작업-기록의-턴-work-turn), [작업 상태](#작업-상태-work-status), [검토](#검토-review), [검토 답변](#검토-답변-review-answer), [선택지](#선택지-choice) |
| 2층 | 매니저 세션(부모·모니터 레인)과 플랫폼 | 누가 기록을 쓰고, 상태는 어떻게 움직이고, 결과는 어떻게 믿나 | [레인](#레인-lane), [인계](#인계-handover), [직접 진행](#직접-진행-direct-hold), [수거](#수거-collection), [완료 판정](#완료-판정-completion-verdict), [검토 답변 통지](#검토-답변-통지-review-answer-notice), [모니터 회차](#모니터-회차-monitor-round), [매니저 작업 DB 쓰기 멱등성](#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency) |
| 3층 | 코드와 DB | 재시작·동시 쓰기·재시도에도 그 규칙이 어떻게 지켜지나 | [매니저 작업 DB](#매니저-작업-db-manager-work-db), [스키마 게이트](#스키마-게이트-schema-gate), [claim 토큰](#claim-토큰-claim-token), [발송 기록](#발송-기록-dispatch), [작업자 영수증](#작업자-영수증-worker-receipt), [부모 기장](#부모-기장-task-book), [회차 실행 허가](#회차-실행-허가-round-permit), [모니터 루프](#모니터-루프-monitor-row), [스케줄](#스케줄-schedule) |

[매니저 작업 체계](#매니저-작업-체계-manager-work-system)는 세 층 전체를 가리키는 이름이라 층에 넣지 않았다.

## 층을 잇는 사슬

1층의 말 하나가 어느 규칙으로 움직이고, 그 규칙을 어느 장치가 지키는지 위에서 아래로 이었다.

| 1층: 사람이 보는 것 | 2층: 그것을 움직이는 규칙 | 3층: 그 규칙을 지키는 장치 |
|---|---|---|
| [작업 상태](#작업-상태-work-status) | 쓰는 쪽이 version CAS 아래 쓴 값이다. 검토를 떠나는 길만 사람의 요청으로 정해져 있다 | [매니저 작업 DB](#매니저-작업-db-manager-work-db)의 version 비교, [스키마 게이트](#스키마-게이트-schema-gate)(옛 전이 펜스를 걷는 단계) |
| [검토](#검토-review) | `task_review_open`으로 열고, 검토 답변이 `planned`로 받은 뒤 `resume`·`complete`로 닫는다 | [부모 기장](#부모-기장-task-book)의 `details.review` |
| [검토 답변](#검토-답변-review-answer) | [답변 통지](#검토-답변-통지-review-answer-notice), 검토 접수(`review` → `planned`) | 답변 통지 행, [레인](#레인-lane)의 큐 |
| [선택지](#선택지-choice) | [수거](#수거-collection) — 결과를 끝내는 선택지는 수거된 결과가 있는 턴에만 낸다 | 결정 기록(`sp_work_review_answer_decision`) |
| [작업 기록의 턴](#작업-기록의-턴-work-turn) | [인계](#인계-handover), [수거](#수거-collection), [완료 판정](#완료-판정-completion-verdict) | [claim 토큰](#claim-토큰-claim-token), [발송 기록](#발송-기록-dispatch), [회차 실행 허가](#회차-실행-허가-round-permit) |
| [작업 기록](#작업-기록-work-records) | [레인](#레인-lane)(누가 쓰나), [직접 진행](#직접-진행-direct-hold)(쓰기 권리를 옮긴다), [매니저 작업 DB 쓰기 멱등성](#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)(같은 쓰기는 한 번) | [매니저 작업 DB](#매니저-작업-db-manager-work-db)의 `sp_work_write_replies`, [부모 기장](#부모-기장-task-book) |
| (모니터가 일을 돌본다는 사실) | [모니터 회차](#모니터-회차-monitor-round) | [모니터 루프](#모니터-루프-monitor-row), [스케줄](#스케줄-schedule), [회차 실행 허가](#회차-실행-허가-round-permit) |

작업 기록 이전의 모양인 [원장](retired-terms.md#원장-ledger)과, 수거 이전에 결과를 따로 적어 두던 [결과 관측](retired-terms.md#결과-관측-observed-turn)은 [퇴역 용어](retired-terms.md)에 있다.

## 전체

### 매니저 작업 체계 (Manager work system)

- **정의**: codex-manager 세션에서 사람이 맡긴 일을 [매니저 작업 DB](#매니저-작업-db-manager-work-db)에 작업(task)·턴(turn)으로 기록하고, 부모·모니터 두 [레인](#레인-lane)이 그 기록을 나눠 쓰며 진행시키는 체계 전체. 레인 인계, [모니터 회차](#모니터-회차-monitor-round), 잔류 파드 회수, [스케줄](#스케줄-schedule)까지 포함한다. 이 코드베이스 문서의 도메인 이름이기도 하다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: 전체 — [하위 영역 관계도](domain-map.md)
- **코드 이름**: 하나로 묶는 식별자는 없다. data plane `session_work*.go`·`manager_work_db_mcp.go`·`manager_lane.go`·`monitor_reclaim.go`·`scheduler*.go`, control plane `session/work.go`·`work_monitor.go`·`lane.go`. 문서는 `docs/prd/manager-work-system.md`·`docs/test/manager-work-system.md`·`docs/design/manager-work-system.md`·`docs/manager-work-system-contract.md`(매니저 작업 체계 계약)
- **혼동 주의**: 2026-12-10 전에는 "작업 원장"(work ledger), 도메인은 "작업 원장·레인", 계약 문서는 "세션 원장 계약"이라고 불렀다. 문서 파일도 같은 날 `work-ledger.md`→`manager-work-system.md`, `session-ledger.md`→`manager-work-system-contract.md`로 바꿨다. [매니저 작업 DB](#매니저-작업-db-manager-work-db)는 이 체계가 기록을 두는 파일이고, [작업 기록](#작업-기록-work-records)은 이 체계 안에서 밖으로 보이는 task·turn 두 개체, [원장](retired-terms.md#원장-ledger)은 퇴역한 옛 `ledger_*` 모양이다. "보여 준다"·"적혀 있다"처럼 기록을 말하는 자리에는 작업 기록을 쓴다.

## 1층: 사람이 보는 것

### 작업 기록 (Work records)

- **정의**: 매니저 세션의 채팅 슬롯이 맡은 일. 작업(task) 행과 그 작업을 나른 턴(turn) 행 두 개체만 밖으로 보인다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `session.WorkTask`, `WorkTurn` (`control-plane/internal/session/work.go`), 테이블 `sp_work_tasks`, `sp_work_turns` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: 문서와 코드에 "원장(ledger)"도 남아 있다. 작업 기록이 옛 [원장](retired-terms.md#원장-ledger) 모양을 대체했고(`sp_ledger_tasks` → `sp_work_*`), `docs/manager-work-system-contract.md`는 지금 작업 기록 계약을 담는다. 작업 기록의 turn 행은 사람이 읽는 교환 기록이고, 그 턴을 잡은 증명([claim 토큰](#claim-토큰-claim-token))·바깥 행동([발송 기록](#발송-기록-dispatch))·부모의 부기([부모 기장](#부모-기장-task-book))는 옆 레코드에 따로 있다.

### 작업 기록의 턴 (Work turn)

- **정의**: 작업 하나를 나른 한 차례를 적은 행. 지시(`instruction`)·사람의 말(`request` — 처음 맡긴 일이나 [검토 답변](#검토-답변-review-answer))·질문·선택지·응답·설명과 시작·끝 시각, 작업자 세션과 접수 seq를 담는다. 작업 기록에서 밖으로 보이는 두 개체 중 하나다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `workTurn` (`data-plane/cmd/agent/session_work.go`), 테이블 `sp_work_turns`, 도구 `turn_append`·`turn_patch`·`turn_list`·`turn_dispatch`·`turn_collect` (`session_work_turns.go`·`session_work_collect.go`), `session.WorkTurn`, 카운터 `turn_version`
- **혼동 주의**: 레포 용어집의 [턴](../glossary.md#턴-turn)은 에이전트가 프롬프트 하나를 처리한 **실행**이고, 이 턴은 작업을 나른 **기록**이다. 작업자에게 배정된 기록 턴 하나가 작업자 세션의 실행 턴 하나로 이어지고, 그 연결은 [수거](#수거-collection)가 남긴다 — 실행 턴의 접수 번호는 [발송 기록](#발송-기록-dispatch)에, 접수 seq와 final은 이 턴에.

### 작업 상태 (Work status)

- **정의**: 작업이 어디에 있는가. `planned`(받았고 아직 아무도 안 잡음) · `running` · `review`(사람의 판단 대기) · `completed`(완료 기준 충족) · `cancelled`(그만둠). 읽을 때만 `unknown`이 나올 수 있다.
- **도메인**: 매니저 작업 체계
- **쓰는 법**: 쓰는 쪽이 version CAS 아래 쓴 값 그대로다. 서버는 영역 안의 낱말인지만 보고, 막는 이동은 검토의 것뿐이다 — `review`를 떠나는 길은 검토 답변 저장이고, 열린 검토 기록은 `task_put`으로 버려지지 않는다([task_put의 상태 쓰기](interfaces/transitions.md#task_put의-상태-쓰기)).
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `workStatuses`, `workTerminalStatuses` (`data-plane/cmd/agent/session_work.go`), `session.WorkStatuses` (`control-plane/internal/session/work.go`), 이름 상수 `session_work_review.go`·`session_work_request_decisions.go`
- **혼동 주의**: [세션 상태](../glossary.md#세션-상태-state)와 다른 축이다. `completed`와 `cancelled`는 둘 다 끝이지만, 전달된 일을 셀 때는 `completed`만 센다. 끝난 작업은 다시 열리지 않고 요청도 받지 않는다(`task_closed`). 정정은 새 작업이다(2026-12-11). 퇴역한 `blocked`는 입력에서 거절하고, 그 낱말로 저장된 옛 행은 `unknown`으로 답한다([퇴역 용어](retired-terms.md#blocked-작업-상태)). 응답의 `status`는 표시 상태이고, 투영된 행은 `stored_status`·`status_basis`를 함께 싣는다.

### 검토 (Review)

- **정의**: 사람이 판단해야 할 것이 생겨 작업이 멈춘 상태(`review`)와, 그 상태를 여닫는 세 호출. 질문·대상·범위·승인 경로·근거와 보낼 수 있는 선택지를 함께 기록한다. 검토를 끝내는 것은 도구가 아니라 사람이 낸 요청이다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `task_review_open`·`task_review_resume`·`task_review_complete` (`data-plane/cmd/agent/session_work_review.go`), `workReviewInput`, 기장 키 `details.review`·`details.review_history`
- **혼동 주의**: 옛 상태 `blocked`는 `review`로 합쳐졌다가(AC-N13) 2026-12-12에 퇴역했다([퇴역 용어](retired-terms.md#blocked-작업-상태)). CI의 사람 승인(`review/manual-approval`, `docs/review-policy.md`)이나 코드 리뷰와는 관계없다.

### 검토 답변 (Review answer)

- **정의**: 작업이 [검토](#검토-review)에서 멈춰 있을 때 사람이 그 검토에 답하는 일과, 그 답이 처리되는 경로 전체. 답은 메시지로 보내지 않고 그 작업의 다음 턴(`request`만 찬 턴)으로 저장되며, 같은 트랜잭션에서 작업이 `planned`로 돌아가고, 커밋 뒤 모니터 레인에 [답변 통지](#검토-답변-통지-review-answer-notice)를 보낸다. 선택지로 고른 결정, 직접 쓴 결정, 결정이 아닌 답("근거를 더 보여 줘")을 모두 포함한다. 검토 중이 아닌 작업은 받지 않는다 — `planned`·`running`은 409 `not_in_review`, 끝난 작업은 409 `task_closed`(2026-12-12).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [세션 밖 경로·답변 통지](interfaces/outside.md)
- **코드 이름**: `POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers`, `session.ReviewAnswerInput`·`ReviewAnswerStored` (`control-plane/internal/session/work.go`), 사이드카 `storeReviewAnswerAsTurn` (`data-plane/cmd/agent/session_work_views.go`), 턴 출처 `review_answer`, 테이블 `sp_work_review_answer_decision`·`sp_work_review_answer_wake`, 거절 코드 `not_in_review`
- **혼동 주의**: 2026-12-12 전 이름은 "사람 요청"(work request)이고, 그때는 `planned`·`running` 작업에 덧붙이는 말도 같은 경로로 받았다. 옛 이름이 남은 자리: 이미 저장된 턴 출처 `app_request`(검토 답변이 아닌 말도 섞여 있어 고쳐 쓰지 않는다), 스키마 버전 7 전의 테이블 이름. 턴의 `request` 칸은 처음 맡긴 일도 담는 넓은 칸이라 이름을 바꾸지 않았고, 선택지의 `request_text`도 그대로다. 저장은 턴을 시작하지 않는다 — 모니터에 한 번 알릴 뿐이고, 응답은 일이 처리됐는지 말하지 않는다. [턴](#작업-기록의-턴-work-turn)의 `response`(응답)는 작업자가 돌려준 결과이고, 선택지의 [결정](#선택지-choice)은 검토 답변 가운데 `action`이 붙은 것만 남는 기록이다. 옛 원장의 `sp_ledger_user_requests`(claim·ack 수명주기)와는 모양이 다르다.

### 선택지 (Choice)

- **정의**: 검토를 열 때 질문 옆에 세션이 내놓는, 사람이 대신 보낼 수 있는 문장. 6개까지 둘 수 있고, 고르면 요청 칸이 채워질 뿐 권한을 주지 않는다. 선언된 `action`(`accept`·`reject`·`cancel`)이 있으면, 고른 것이 결정으로 기록된다. 질문과 선택지는 `task_review_open`만 적고, `review`가 아닌 작업은 선택지를 내놓지 않는다(2026-12-11).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `workChoice {label, request_text, action}` (`data-plane/cmd/agent/session_work.go`), `session.WorkChoice`, 결정 테이블 `sp_work_review_answer_decision`, 요청의 `choice_turn_id`
- **혼동 주의**: 지금 검토가 내놓은 턴의 문장과 정확히 맞지 않는 고르기는 `stale_choice`(409)로 거절된다. 자유 입력은 낡았다는 이유로 거절되지 않는다. 완료는 `accept` 결정 위에서만, 취소는 `cancel` 결정 위에서만 이뤄진다.

## 2층: 체계가 지키는 규칙

### 레인 (Lane)

- **정의**: 한 매니저 파드 안의 대화 하나. 매니저 세션은 사람과 대화하는 부모(parent) 레인과 맡긴 일을 돌보는 모니터(monitor) 레인을 따로 돌린다. 각 레인이 자기 대화 id·큐·직렬 워커·출력 버퍼·커서를 갖는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [레인·인계](interfaces/lanes.md)
- **코드 이름**: `session.Lane` (`LaneParent = "parent"`, `LaneMonitor = "monitor"`, `control-plane/internal/session/lane.go`), `data-plane/cmd/agent/manager_lane.go` `managerLane`, API `/api/v1/sessions/{id}/lanes`
- **혼동 주의**: 레인은 세션이 아니다. 세션·파드는 하나이고 그 안에 대화가 둘이다. 모니터 레인은 회차마다 새 대화로 시작한다(AC-N11 개정). 레인이 없는 타입에는 `session.ErrLanesUnsupported`.

### 인계 (Handover)

- **정의**: 부모 레인이 사람의 요청을 그대로 모니터 레인 큐에 넣고, 기다리지 않고 [접수 번호](../glossary.md#접수-번호-turn-ticket)를 받는 일. 나중에 그 번호로 결과를 묻는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [레인·인계](interfaces/lanes.md)
- **코드 이름**: 도구 `lane_ask`·`lane_answer` (`data-plane/cmd/agent/session_work_lane.go`), `monitorLaneClient`, `MANAGER_MONITOR_WRITE_URL`
- **혼동 주의**: 레인이 재시작하면 큐에 있던 요청은 사라지고 접수 번호는 `unknown_run`으로 답한다. 다시 보내는 것은 부모가 정한다. [직접 진행](#직접-진행-direct-hold) 중인 작업은 넘길 수 없다.

### 직접 진행 (Direct hold)

- **정의**: 사람이 "끝까지 봐 줘"라고 지목한 작업 하나의 쓰기 권한을 모니터 레인에서 부모 레인으로 옮기는 일. 한 번에 하나만 잡을 수 있다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [부모 기장·직접 진행](interfaces/parent.md)
- **코드 이름**: 도구 `task_direct_claim`·`task_direct_release`·`task_direct_get` (`data-plane/cmd/agent/session_work_direct.go`), 테이블 `sp_work_direct`, `directUnlockedWrites`
- **혼동 주의**: 옮겨 가는 것은 쓰기 여섯 가지(`task_put`, `turn_append`, `turn_patch`, `turn_dispatch`, `turn_collect`, `task_book_put`)뿐이다. 삭제·검토·모니터 행·취소 백필은 여전히 모니터의 몫이다. 이 DB 밖에서는 아무 권한도 주지 않는다. 옛 슬롯에는 같은 뜻이 기장의 `details.direct_execution`으로 남아 있을 수 있다.

### 수거 (Collection)

- **정의**: 턴에 돌아온 결과를 플랫폼이 직접 턴에 쓰는 일. 작업자에게 배정된 턴이면 작업자의 접수 번호·수락 seq·최종 답(final) 원문을, 부모가 직접 답한 요청이면 그 답 원문을 쓴다. 값은 사이드카가 에이전트에게서 읽은 것이고, 모델은 옮겨 적지 않는다. 턴을 닫는 것(`close`)은 따로 고르며, 닫을 때는 작업자 자신의 끝 시각을 쓴다(AC-N18, 2026-12-12).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [결과 수거](interfaces/results.md)
- **코드 이름**: 도구 `turn_collect` (`data-plane/cmd/agent/session_work_collect.go` `collectWorkTurn`·`recordWorkerResult`·`recordParentReply`·`closeStoredResult`), 읽기 `readCollectEvidence`·`readWorkerReceipt`·`readParentReply`, 모니터 레인 배정은 `lane_answer`가 같은 `recordWorkerResult`로 수거한다(`session_work_lane.go`). 읽는 것은 [작업자 영수증](#작업자-영수증-worker-receipt)이고, 남기는 접수 번호와 작업자 끝 시각은 `sp_work_turn_admin.ticket`·`worker_ended_at`
- **혼동 주의**: 수거는 결과를 **적는** 일이고, 그 결과가 기준을 만족하는지는 [완료 판정](#완료-판정-completion-verdict)이 따로 판정한다. 수거한 칸(`response`, 배정 턴의 `session_seq`·`ended_at`, 요청을 닫는 `ended_at`)은 `turn_patch`가 쓰지 못한다. 옛 이름 [결과 관측](retired-terms.md#결과-관측-observed-turn)은 결과를 턴 옆 별도 행에 적어 두고 모델이 옮겨 적은 값과 대조하던 방식이다.

### 완료 판정 (Completion verdict)

- **정의**: 모니터가 수거되어 닫힌 결과 턴 하나를 작업에 지금 적힌 완료 기준에 비춰 **만족한다고 판정하고**, 그 판정을 결과·기준·근거와 함께 **기록한 뒤**, 그 기록을 조건으로 작업을 **`completed`로 닫는 것**까지 묶은 개념. 전용 호출 `task_completion_verdict_put` 으로 남기고, `task_put`·`task_review_complete`로 `completed`에 들어가는 쓰기가 이것을 요구한다(AC-N19, 2026-12-12 · 2026-12-15 전용 호출로 옮김). 판정하는 쪽은 언제나 모니터 하나이고, 만족한다는 판정만 담는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `workCompletionVerdict {result_turn_id, completion_criteria, evidence}`, `requireCompletionVerdict`·`bookVerdict`·`recordCompletionVerdict` (`data-plane/cmd/agent/session_work_completion.go`), 전용 호출 `taskCompletionVerdictTool = "task_completion_verdict_put"`·`putCompletionVerdict`·`requireJudgeableResult` (`data-plane/cmd/agent/session_work_completion_record.go`), 테이블 `sp_work_completion_verdict`(작업마다 마지막 판정 하나)
- **혼동 주의**: [검토](#검토-review)에서 사람이 고른 「수락」·[결정](#선택지-choice)은 판정이 아니다 — 모니터가 읽고 판정의 근거로 삼을 뿐 플랫폼은 그 선택을 읽지 않는다. [수거](#수거-collection)는 결과를 적기만 하고, 판정은 그 결과에 대한 판단이다 — 옛 기장의 `criteria_met`은 근거 없는 충족 플래그였다. 작업 상태 `completed`는 이 판정을 거쳐 들어가는 상태 이름이고, `completion_criteria`(완료 기준)는 판정이 대 보는 잣대다. 기준은 복사해 두지 않으므로 결과를 받은 뒤 기준을 고치면 고친 기준으로 판정한다(AC-N18 8번). 옛 이름 「완료 확인」(`completion_check`, `sp_work_completion_check`)은 [퇴역 용어](retired-terms.md#완료-확인-completion-check)에 있고, 옛 필드 이름(`completion_check`)은 미전환 슬롯의 기장 쓰기에서 입력으로만 아직 받는다.

### 검토 답변 통지 (Review answer notice)

- **정의**: 사람의 판단을 기다리던(`review`) 작업에 [검토 답변](#검토-답변-review-answer)이 저장되면, 같은 파드의 모니터 레인 큐에 "이 작업의 이 턴을 읽어라"라는 고정 문장을 한 번 넣어, 다음 정기 회차를 기다리지 않고 바로 처리하게 하는 일. 커밋 뒤에 한 번 보내고 기록하지 않는다(2026-12-13 — 그 전에는 통지 행을 남기고 재전달했다). 사람의 답 자체는 싣지 않는다 — 넘어가는 것은 "답이 왔다"는 사실과 두 id뿐이다. 줄여서 답변 통지라고 부른다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [세션 밖 경로·답변 통지](interfaces/outside.md)
- **코드 이름**: `managerWorkDB.sendAnswerNotice`, `answerNoticePrompt`(전달 이름 `notice-<턴 id>`) (`data-plane/cmd/agent/session_work_answer_notice.go`). 2026-12-13에 함께 없어진 것: 테이블 `sp_work_review_answer_notice`, 검토 답변 저장 응답의 필드 `notice`, 모니터 보기의 `queue.notices`, control plane `session.ReviewAnswerNotice`·`WorkMonitorNotice`. 옛 이름(wake·relay·handovers)은 [퇴역 용어](retired-terms.md#깨우기-request-wake)에 있다.
- **혼동 주의**: 정기 [모니터 회차](#모니터-회차-monitor-round)를 대신하지 않는다. 회차가 백스톱으로 남는다. [인계](#인계-handover)와 다르다 — 인계는 부모가 사람의 요청 원문을 모니터 큐에 넣는 일이고, 답변 통지는 플랫폼이 답을 싣지 않고 넣는다. 레포의 다른 「알림」(완료 알림, 승인 알림, PocketAide push)은 사람이 받는 것이고, 답변 통지는 모니터 레인이 받는다. 놓친 답변 통지는 회차가 찾는다. 레인 하나인 매니저에는 알릴 레인이 없다.

### 모니터 회차 (Monitor round)

- **정의**: 모니터 레인이 한 번 돌며 진행 중이거나 예정된 작업(공식 상태 planned·running)과 그 작업의 미결 요청을 훑고 처리하는 단위. 자기 명단을 만들지 않고 `task_list`·`turn_list`로 살아 있는 기록을 순회하며, 끊기면 첫 페이지부터 다시 읽는다(2026-12-14). 준비·다음·의도·조회 도구로 진행한다. 마지막 페이지를 읽으면 끝이고, 항목마다 판단을 적지 않는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [모니터 루프·회차·회수](interfaces/monitor.md)
- **코드 이름**: `monitor_round_intent`·`monitor_round_inspect` (`data-plane/cmd/agent/session_work_round.go`), 순회는 `task_list`·`turn_list`, 테이블 `sp_work_round_scope`·`_effect`·`_permit`·`_retry` (`docs/monitor-task-round.md`). 2026-12-14에 없어진 것: 도구 `monitor_round_settle`·`monitor_round_prepare`·`monitor_round_next`, 작업 보기의 `monitor_observation`, 그리고 명단 자체 — `sp_work_round_item`·`sp_work_round`은 이 이미지가 만들지도 읽지도 쓰지도 않는다(남은 슬롯의 행은 보존). 물리 제거는 `sp_work_round_item`과 그 전용 색인만이고 헤더는 보존하며, 운영자가 사이드카 루프백으로 부르는 backup→verify→apply 경로다
- **혼동 주의**: 한 회차는 `(모니터 행 id, generation, run_id)`로 식별하고, [모니터 루프](#모니터-루프-monitor-row) 행의 `note`가 `dispatch_mode: "platform"`과 같은 세대·실행을 가리켜야 열린다. 회차는 자기 행을 남기지 않는다 — 남는 것은 예약 원장(`sp_work_round_effect`·`_permit`)뿐이고, 그것이 재시작이 대조하는 전부다. 레인 짝의 모니터 레인은 회차마다 새 대화로 시작하므로(AC-N11 11번) 회차를 넘어 이어질 것은 대화가 아니라 기록에 적는다.

### 매니저 작업 DB 쓰기 멱등성 (Manager work DB write idempotency)

- **정의**: 부모·모니터 레인이 매니저 작업 DB에 쓰기를 요청할 때 지키는 규칙. 같은 요청 번호(`request_id`)·같은 내용이면 다시 실행하지 않고 처음 커밋된 답을 돌려주고, 같은 번호·다른 내용이면 `conflict`로 거절한다. 요청 번호는 도구별이 아니라 DB 전체에서 하나이고(지문에 도구 이름이 들어간다), 처음 답은 쓰기와 같은 트랜잭션에 남으며, 다시 온 요청은 직접 진행 경계(`checkDirectWrite`)·version 검사보다 먼저 처음 답을 받는다 — 역할로 거르는 레인 가드는 그보다 앞이다. 줄여서 "쓰기 멱등성"이라고 부른다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: 적용 도구 `isWorkMutation`(쓰기 도구 13개), `replayWorkWrite`, `storeWorkWriteReply`, 처음 답을 남기는 테이블 `sp_work_write_replies` — 한 행이 쓰기 응답 하나다 (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: 2026-12-13 전 이름은 "멱등 영수증"([퇴역 용어](retired-terms.md#멱등-영수증-receipt)), 테이블은 `sp_work_receipts`였다. 이 규칙은 매니저 작업 DB의 쓰기 도구에만 걸린다 — 레인 사이의 [인계](#인계-handover) 재전송(`lane_ask`, 모양은 같지만 사이드카 메모리의 접수 번호), 앱의 [검토 답변](#검토-답변-review-answer) `id`(출처 행 `sp_work_turn_origin`), `request_id` 없이 같은 값이면 그대로 두는 [수거](#수거-collection)(`turn_collect`), 회차 도구는 이 규칙이 아니다. `turn_dispatch`의 `operation_key`(바깥 시스템용 멱등 키)와도 다르다. 문서에서 "영수증"이라는 말은 [작업자 영수증](#작업자-영수증-worker-receipt)에만 남는다. 레포 용어집의 [접수 번호](../glossary.md#접수-번호-turn-ticket)(ticket, `turn_ticket.go`)는 코드 식별자에 receipt가 남아 있지만 PRD와 문서의 이름은 접수 번호다. 모니터의 파드 회수 기록은 같은 날 `sp_work_reclaim_claims`로 갈라졌다.

## 3층: 규칙을 지키는 장치

### 매니저 작업 DB (Manager work DB)

- **정의**: codex-manager 슬롯 PVC의 `db/` 아래 있는 SQLite 파일 `manager-work.db`. [작업 기록](#작업-기록-work-records)과 그 옆의 부기를 담는다. 세션이 아니라 슬롯에 속해, 채팅 세션을 지우고 다시 만들어도 같은 슬롯이면 이어 쓴다(AC-N6).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: `managerWorkDB` (`data-plane/cmd/agent/manager_work_db_mcp.go`), `MANAGER_WORK_DB_DIR`·`MANAGER_WORK_DB_MCP_URL`·`MANAGER_WORK_DB_RAW_SQL`, ConfigMap 키 `manager-work-db-raw-sql`, 사이드카 경로 `/manager-work-db/...`
- **혼동 주의**: 2026-12-10 전에는 "세션 DB"(`session.db`, `SESSION_DB_*`, `/session-db/...`)라고 불렀다. 옛 파일 `session.db`만 있는 슬롯은 처음 열 때 새 이름으로 옮긴다(`adoptPreviousManagerWorkDBFile`). [매니저 작업 체계](#매니저-작업-체계-manager-work-system)는 이 파일에 기록하고 진행시키는 체계 전체이고, [원장](retired-terms.md#원장-ledger)은 퇴역한 옛 `ledger_*` 모양, [인증 슬롯](../glossary.md#인증-슬롯-auth-slot)은 이 파일이 놓인 PVC 칸, [db MCP](../interfaces/work.md#db-mcp)는 이 파일에 닿는 도구다.

### 스키마 게이트 (Schema gate)

- **정의**: 매니저 작업 DB에 닿는 모든 호출이 먼저 지나는 판정. 이 이미지가 이 DB 모양을 서빙할 수 있는지 보고, 필요하면 한 번 올린다. 못 하면 `schema_version`으로 거절하며 이유와 갈 길을 적는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: `migrateWork`, `managerWorkDB.workTx` (`data-plane/cmd/agent/session_work.go`), 테이블 `sp_work_meta`
- **혼동 주의**: 이름에 `migrate`가 있지만 원장을 옮기는 일은 하지 않는다. 옛 원장 테이블이 남은 슬롯은 거절만 한다. 이동 상태 보고 도구(`work_state`)는 없어졌고, 호출이 받아들여지는 것 자체가 "서빙 가능"이라는 답이다.

### claim 토큰 (Claim token)

- **정의**: 작업 기록의 턴 하나를 지금 누가 맡았는지 증명하는 무작위 토큰. `turn_patch`로 `started_at`을 쓰면 발급되고, 지우면 없어진다. `turn_dispatch`는 이 토큰이 있어야 발송을 기록한다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `newClaimToken` (`data-plane/cmd/agent/session_work_records.go`), 테이블 `sp_work_turn_claim`, 인자 `claim_token`
- **혼동 주의**: 시각(`started_at`)은 신원이 아니라서 토큰을 따로 둔다. [직접 진행](#직접-진행-direct-hold)의 claim은 열린 턴의 토큰을 다시 발급해 모니터의 토큰을 무효로 만든다. 옛 원장의 `ledger_requests_claim`(요청을 잡는 도구)과는 다르다 — 그 도구는 없어졌다.

### 발송 기록 (Dispatch)

- **정의**: 부모(또는 모니터)가 턴을 위해 바깥에 할 행동을 **하기 전에** 적는 기록. `operation_key`(자기 멱등 키), `operation_target`(대상), `dispatch_state`(`intended` → `dispatched`)로 이뤄진다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: 도구 `turn_dispatch` (`data-plane/cmd/agent/session_work_turns.go` `dispatchWorkTurn`), 테이블 `sp_work_turn_admin`(버전 8부터 [수거](#수거-collection)가 적는 `ticket`·`worker_ended_at`도 담는다)
- **혼동 주의**: 플랫폼이 바깥 행동을 한 번만 일어나게 해 주지는 않는다. 키로 중복을 거르는 것은 받는 시스템의 몫이다. 턴 필드가 아니어서 작업 보기에 나오지 않는다. 수거된 접수 번호가 있으면 그 발송은 나간 것이므로 `observed=not_accepted`로 다른 키를 세울 수 없다.

### 작업자 영수증 (Worker receipt)

- **정의**: 매니저 러너가 작업자 세션에 쓴(`session_write`) 응답에서 받은 작업자의 [접수 번호](../glossary.md#접수-번호-turn-ticket)와 수락 seq를, 그 쓰기를 실은 배정(작업·턴·claim 토큰·발송 키·대상·지시)으로 색인해 둔 것. 러너가 작업자의 턴을 `session_read`로 읽으면 그 턴의 답(final·끝 시각)이 붙는다. [수거](#수거-collection)가 이것을 읽어 턴과 [발송 기록](#발송-기록-dispatch)에 쓴다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [결과 수거](interfaces/results.md)
- **코드 이름**: `remoteReceipt`, `workerReceiptIndex` (`data-plane/cmd/agent/session_work_remote_receipt.go`), 색인을 채우는 `codexStreamProjector.workerToolEvent`, 읽기 `GET /turn?assignment=<키>` → `managerWorkDB.readWorkerReceipt` (`session_work_collect.go`)
- **혼동 주의**: 접수 번호 자체가 아니라 그 번호를 배정에 묶은 기록이다. 수거한 뒤 DB에 남는 것은 접수 번호(`sp_work_turn_admin.ticket`)와 작업자 끝 시각뿐이고, 이 색인은 러너 메모리에만 있어 러너가 재시작하면 사라진다. 이름의 "영수증"은 퇴역한 [멱등 영수증](retired-terms.md#멱등-영수증-receipt)과 관계없다.

### 부모 기장 (Task book)

- **정의**: 작업 하나 옆에 부모가 두는 부기. 승인 범위, 작업 세션과의 관계와 커서, 보존·취소 진술, 열린 검토와 그 이력, 완료 판정을 담는다. 합의된 작업·턴에는 이 열이 없다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [부모 기장·직접 진행](interfaces/parent.md)
- **코드 이름**: 도구 `task_book_get`·`task_book_put` (`data-plane/cmd/agent/session_work_parent.go`), 테이블 `sp_work_task_book`, Go 타입 `workLegacyInput`·`workLegacyRecord`, 인자 이름 `record`
- **혼동 주의**: 코드에서는 아직 `legacy`라는 이름을 쓴다(`readWorkLegacy`, `putWorkLegacy`). 옛 원장에서 옮긴 부기를 담던 자리였기 때문이다. 도구 이름 `work_legacy_get`·`work_legacy_put`은 없어졌고 `task_book_*`로 안내된다.

### 회차 실행 허가 (Round permit)

- **정의**: 모니터 회차가 바깥 행동(작업자 배정 등)을 예약할 때 그 순간의 모니터 행 version·generation·run과 작업·기장 version을 적어 둔 행. 실제 발송(`turn_dispatch`의 `intended`) 직전에 이 값들이 모두 그대로인지 다시 확인한다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [모니터 루프·회차·회수](interfaces/monitor.md)
- **코드 이름**: 테이블 `sp_work_round_permit`, `sp_work_round_effect` (`data-plane/cmd/agent/session_work_round.go` `recordRoundPermit`, `reserveRoundEffect`, `guardRoundDispatch`)
- **혼동 주의**: [모니터 회차](#모니터-회차-monitor-round)의 `monitor_round_intent`가 만든다. 회차가 예약하지 않은 발송에는 허가 검사가 없다. 부모 기장 읽기의 `action_intents`는 이 예약 행동이다.

### 모니터 루프 (Monitor row)

- **정의**: 부모가 자기 감시 루프가 돌았는지, 마지막에 무엇을 봤는지 적어 두는 행. 사람의 작업이 아니다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [모니터 루프·회차·회수](interfaces/monitor.md)
- **코드 이름**: 테이블 `sp_work_monitor`, 도구 `monitor_get`·`monitor_list`·`monitor_put`·`monitor_delete` (`data-plane/cmd/agent/session_work_monitor.go`)
- **혼동 주의**: 옛 원장에서는 `details.kind == "monitor"`인 작업 행이었다. 지금은 따로 된 레코드라 작업 보기에 나오지 않는다. [모니터 회차](#모니터-회차-monitor-round)는 이 행의 `note`·`version`으로 자기 실행을 확인한다.

### 스케줄 (Schedule)

- **정의**: codex 세션의 모델이 등록한 "나중에·반복해서" 도는 프롬프트. 실행은 등록한 레인의 큐에 프롬프트로 들어간다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [스케줄러](interfaces/scheduler.md)
- **코드 이름**: `schedule` (`data-plane/cmd/agent/scheduler.go`), `scheduler` MCP, `SESSION_SCHEDULER_MCP_URL`
- **혼동 주의**: 매니저 작업 DB가 아니라 사이드카 메모리에 있어 사이드카 재시작·동결·복원·삭제에서 사라진다. 작업 기록의 [모니터 루프](#모니터-루프-monitor-row)는 루프가 돌았다는 기록일 뿐이고 실행 시계는 이 스케줄이다.

