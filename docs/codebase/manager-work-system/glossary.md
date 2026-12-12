# 매니저 작업 체계 — 용어집

[매니저 작업 체계](#매니저-작업-체계-manager-work-system) 도메인의 용어를 모은 곳이다. 이 도메인 용어의 전체 항목은 여기에만 있고, 레포 [용어집](../glossary.md)에는 같은 제목으로 한 줄 정의와 이 파일로 가는 링크만 남겼다. 다른 도메인의 용어(세션, 슬롯, 사이드카, 턴 등)는 레포 용어집에 있다.

## 층

용어를 **누가 그 말을 쓰는가**로 세 층에 나눴다. 위층 용어의 정의는 아래층 용어 없이 읽히게 썼다. 아래층으로 갈수록 위층의 약속을 지키기 위해 생긴 말이다. 층 안에서는 앞의 용어가 뒤의 용어를 설명하는 순서로 놓았다.

| 층 | 누가 쓰는 말인가 | 답하는 질문 | 용어 |
|---|---|---|---|
| 1층 | 사람(앱 사용자)과 매니저가 함께 | 무슨 일이 어디까지 왔고, 내가 무엇을 할 수 있나 | [작업 기록](#작업-기록-work-records), [작업 기록의 턴](#작업-기록의-턴-work-turn), [작업 상태](#작업-상태-work-status), [검토](#검토-review), [검토 답변](#검토-답변-review-answer), [선택지](#선택지-choice) |
| 2층 | 매니저 세션(부모·모니터 레인)과 플랫폼 | 누가 기록을 쓰고, 상태는 어떻게 움직이고, 결과는 어떻게 믿나 | [레인](#레인-lane), [인계](#인계-handover), [직접 진행](#직접-진행-direct-hold), [기술적 대기](#기술적-대기-technical-wait), [결과 관측](#결과-관측-observed-turn), [완료 확인](#완료-확인-completion-check), [깨우기](#깨우기-request-wake), [모니터 회차](#모니터-회차-monitor-round) |
| 3층 | 코드와 DB | 재시작·동시 쓰기·재시도에도 그 규칙이 어떻게 지켜지나 | [매니저 작업 DB](#매니저-작업-db-manager-work-db), [스키마 게이트](#스키마-게이트-schema-gate), [멱등 영수증](#멱등-영수증-receipt), [claim 토큰](#claim-토큰-claim-token), [발송 기록](#발송-기록-dispatch), [부모 기장](#부모-기장-task-book), [회차 실행 허가](#회차-실행-허가-round-permit), [모니터 루프](#모니터-루프-monitor-row), [스케줄](#스케줄-schedule), [원장](#원장-ledger) |

[매니저 작업 체계](#매니저-작업-체계-manager-work-system)는 세 층 전체를 가리키는 이름이라 층에 넣지 않았다.

## 층을 잇는 사슬

1층의 말 하나가 어느 규칙으로 움직이고, 그 규칙을 어느 장치가 지키는지 위에서 아래로 이었다.

| 1층: 사람이 보는 것 | 2층: 그것을 움직이는 규칙 | 3층: 그 규칙을 지키는 장치 |
|---|---|---|
| [작업 상태](#작업-상태-work-status) | 쓰는 쪽이 version CAS 아래 쓴 값이다. 검토를 떠나는 길만 사람의 요청으로 정해져 있다 | [매니저 작업 DB](#매니저-작업-db-manager-work-db)의 version 비교, [스키마 게이트](#스키마-게이트-schema-gate)(옛 전이 펜스를 걷는 단계) |
| [검토](#검토-review) | `task_review_open`으로 열고, 검토 답변이 `planned`로 받은 뒤 `resume`·`complete`로 닫는다 | [부모 기장](#부모-기장-task-book)의 `details.review` |
| [검토 답변](#검토-답변-review-answer) | [깨우기](#깨우기-request-wake), 검토 접수(`review` → `planned`) | 깨우기 의도 행, [레인](#레인-lane)의 큐 |
| [선택지](#선택지-choice) | [결과 관측](#결과-관측-observed-turn) — 결과에 낸 선택지는 그 결과의 접수 번호와 묶인다 | 결정 기록(`sp_work_review_answer_decision`) |
| [작업 기록의 턴](#작업-기록의-턴-work-turn) | [인계](#인계-handover), [결과 관측](#결과-관측-observed-turn), [완료 확인](#완료-확인-completion-check) | [claim 토큰](#claim-토큰-claim-token), [발송 기록](#발송-기록-dispatch), [회차 실행 허가](#회차-실행-허가-round-permit) |
| [작업 기록](#작업-기록-work-records) | [레인](#레인-lane)(누가 쓰나), [직접 진행](#직접-진행-direct-hold)(쓰기 권리를 옮긴다), [기술적 대기](#기술적-대기-technical-wait) | [매니저 작업 DB](#매니저-작업-db-manager-work-db), [멱등 영수증](#멱등-영수증-receipt), [부모 기장](#부모-기장-task-book) |
| (모니터가 일을 돌본다는 사실) | [모니터 회차](#모니터-회차-monitor-round) | [모니터 루프](#모니터-루프-monitor-row), [스케줄](#스케줄-schedule), [회차 실행 허가](#회차-실행-허가-round-permit) |

[원장](#원장-ledger)은 작업 기록 이전의 모양이라 사슬에 없다.

## 전체

### 매니저 작업 체계 (Manager work system)

- **정의**: codex-manager 세션에서 사람이 맡긴 일을 [매니저 작업 DB](#매니저-작업-db-manager-work-db)에 작업(task)·턴(turn)으로 기록하고, 부모·모니터 두 [레인](#레인-lane)이 그 기록을 나눠 쓰며 진행시키는 체계 전체. 레인 인계, [모니터 회차](#모니터-회차-monitor-round), 잔류 파드 회수, [스케줄](#스케줄-schedule)까지 포함한다. 이 코드베이스 문서의 도메인 이름이기도 하다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: 전체 — [하위 영역 관계도](domain-map.md)
- **코드 이름**: 하나로 묶는 식별자는 없다. data plane `session_work*.go`·`manager_work_db_mcp.go`·`manager_lane.go`·`monitor_reclaim.go`·`scheduler*.go`, control plane `session/work.go`·`work_monitor.go`·`lane.go`. 문서는 `docs/prd/manager-work-system.md`·`docs/test/manager-work-system.md`·`docs/design/manager-work-system.md`·`docs/manager-work-system-contract.md`(매니저 작업 체계 계약)
- **혼동 주의**: 2026-12-10 전에는 "작업 원장"(work ledger), 도메인은 "작업 원장·레인", 계약 문서는 "세션 원장 계약"이라고 불렀다. 문서 파일도 같은 날 `work-ledger.md`→`manager-work-system.md`, `session-ledger.md`→`manager-work-system-contract.md`로 바꿨다. [매니저 작업 DB](#매니저-작업-db-manager-work-db)는 이 체계가 기록을 두는 파일이고, [작업 기록](#작업-기록-work-records)은 이 체계 안에서 밖으로 보이는 task·turn 두 개체, [원장](#원장-ledger)은 퇴역한 옛 `ledger_*` 모양이다. "보여 준다"·"적혀 있다"처럼 기록을 말하는 자리에는 작업 기록을 쓴다.

## 1층: 사람이 보는 것

### 작업 기록 (Work records)

- **정의**: 매니저 세션의 채팅 슬롯이 맡은 일. 작업(task) 행과 그 작업을 나른 턴(turn) 행 두 개체만 밖으로 보인다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `session.WorkTask`, `WorkTurn` (`control-plane/internal/session/work.go`), 테이블 `sp_work_tasks`, `sp_work_turns` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: 문서와 코드에 "원장(ledger)"도 남아 있다. 작업 기록이 옛 [원장](#원장-ledger) 모양을 대체했고(`sp_ledger_tasks` → `sp_work_*`), `docs/manager-work-system-contract.md`는 지금 작업 기록 계약을 담는다. 작업 기록의 turn 행은 사람이 읽는 교환 기록이고, 그 턴을 잡은 증명([claim 토큰](#claim-토큰-claim-token))·바깥 행동([발송 기록](#발송-기록-dispatch))·부모의 부기([부모 기장](#부모-기장-task-book))는 옆 레코드에 따로 있다.

### 작업 기록의 턴 (Work turn)

- **정의**: 작업 하나를 나른 한 차례를 적은 행. 지시(`instruction`)·사람의 말(`request` — 처음 맡긴 일이나 [검토 답변](#검토-답변-review-answer))·질문·선택지·응답·설명과 시작·끝 시각, 작업자 세션과 접수 seq를 담는다. 작업 기록에서 밖으로 보이는 두 개체 중 하나다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [작업·턴 기록](interfaces/records.md)
- **코드 이름**: `workTurn` (`data-plane/cmd/agent/session_work.go`), 테이블 `sp_work_turns`, 도구 `turn_append`·`turn_patch`·`turn_list`·`turn_dispatch` (`session_work_turns.go`), `session.WorkTurn`, 카운터 `turn_version`
- **혼동 주의**: 레포 용어집의 [턴](../glossary.md#턴-turn)은 에이전트가 프롬프트 하나를 처리한 **실행**이고, 이 턴은 작업을 나른 **기록**이다. 작업자에게 배정된 기록 턴 하나가 작업자 세션의 실행 턴 하나로 이어지고, 그 연결은 [결과 관측](#결과-관측-observed-turn)이 남긴다.

### 작업 상태 (Work status)

- **정의**: 작업이 어디에 있는가. `planned`(받았고 아직 아무도 안 잡음) · `running` · `review`(사람의 판단 대기) · `completed`(완료 기준 충족) · `cancelled`(그만둠). 읽을 때만 `unknown`이 나올 수 있다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `workStatuses`, `workTerminalStatuses` (`data-plane/cmd/agent/session_work.go`), `session.WorkStatuses` (`control-plane/internal/session/work.go`), 이름 상수 `session_work_review.go`·`session_work_request_decisions.go`
- **혼동 주의**: [세션 상태](../glossary.md#세션-상태-state)와 다른 축이다. `completed`와 `cancelled`는 둘 다 끝이지만, 전달된 일을 셀 때는 `completed`만 센다. 끝난 작업은 다시 열리지 않고 요청도 받지 않는다(`task_closed`). 정정은 새 작업이다(2026-12-11). `blocked`는 저장하지 않는 입력 별칭이다. 응답의 `status`는 표시 상태이고, 해석된 옛 행은 `stored_status`·`status_basis`를 함께 싣는다.

### 검토 (Review)

- **정의**: 사람이 판단해야 할 것이 생겨 작업이 멈춘 상태(`review`)와, 그 상태를 여닫는 세 호출. 질문·대상·범위·승인 경로·근거와 보낼 수 있는 선택지를 함께 기록한다. 검토를 끝내는 것은 도구가 아니라 사람이 낸 요청이다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `task_review_open`·`task_review_resume`·`task_review_complete` (`data-plane/cmd/agent/session_work_review.go`), `workReviewInput`, 기장 키 `details.review`·`details.review_history`
- **혼동 주의**: 옛 상태 `blocked`는 `review`로 합쳐졌다(AC-N13). 입력에서는 별칭으로 받고, 저장된 옛 행은 읽을 때 `review` 또는 `running`으로 해석한다. CI의 사람 승인(`review/manual-approval`, `docs/review-policy.md`)이나 코드 리뷰와는 관계없다.

### 검토 답변 (Review answer)

- **정의**: 작업이 [검토](#검토-review)에서 멈춰 있을 때 사람이 그 검토에 답하는 일과, 그 답이 처리되는 경로 전체. 답은 메시지로 보내지 않고 그 작업의 다음 턴(`request`만 찬 턴)으로 저장되며, 같은 트랜잭션에서 작업이 `planned`로 돌아가고, 커밋 뒤 모니터를 [깨운다](#깨우기-request-wake). 선택지로 고른 결정, 직접 쓴 결정, 결정이 아닌 답("근거를 더 보여 줘")을 모두 포함한다. 검토 중이 아닌 작업은 받지 않는다 — `planned`·`running`은 409 `not_in_review`, 끝난 작업은 409 `task_closed`(2026-12-12).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [세션 밖 경로·깨우기](interfaces/outside.md)
- **코드 이름**: `POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers`, `session.ReviewAnswerInput`·`ReviewAnswerStored` (`control-plane/internal/session/work.go`), 사이드카 `storeReviewAnswerAsTurn` (`data-plane/cmd/agent/session_work_views.go`), 턴 출처 `review_answer`, 테이블 `sp_work_review_answer_decision`·`sp_work_review_answer_wake`, 거절 코드 `not_in_review`
- **혼동 주의**: 2026-12-12 전 이름은 "사람 요청"(work request)이고, 그때는 `planned`·`running` 작업에 덧붙이는 말도 같은 경로로 받았다. 옛 이름이 남은 자리: control plane과 에이전트의 `.../requests` 경로(옛 앱·옛 파드 호환용), 이미 저장된 턴 출처 `app_request`(검토 답변이 아닌 말도 섞여 있어 고쳐 쓰지 않는다), 스키마 버전 7 전의 테이블 이름. 턴의 `request` 칸은 처음 맡긴 일도 담는 넓은 칸이라 이름을 바꾸지 않았고, 선택지의 `request_text`도 그대로다. 저장은 턴을 시작하지 않는다 — 응답의 `relay`는 모니터에 알렸는지일 뿐 일이 처리됐다는 뜻이 아니다. [턴](#작업-기록의-턴-work-turn)의 `response`(응답)는 작업자가 돌려준 결과이고, 선택지의 [결정](#선택지-choice)은 검토 답변 가운데 `action`이 붙은 것만 남는 기록이다. 옛 원장의 `sp_ledger_user_requests`(claim·ack 수명주기)와는 모양이 다르다.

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

- **정의**: 부모 레인이 사람의 요청을 그대로 모니터 레인 큐에 넣고, 기다리지 않고 영수증을 받는 일. 나중에 그 영수증으로 결과를 묻는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [레인·인계](interfaces/lanes.md)
- **코드 이름**: 도구 `lane_ask`·`lane_answer` (`data-plane/cmd/agent/session_work_lane.go`), `monitorLaneClient`, `MANAGER_MONITOR_WRITE_URL`
- **혼동 주의**: 레인이 재시작하면 큐에 있던 요청은 사라지고 영수증은 `unknown_run`으로 답한다. 다시 보내는 것은 부모가 정한다. [직접 진행](#직접-진행-direct-hold) 중인 작업은 넘길 수 없다.

### 직접 진행 (Direct hold)

- **정의**: 사람이 "끝까지 봐 줘"라고 지목한 작업 하나의 쓰기 권한을 모니터 레인에서 부모 레인으로 옮기는 일. 한 번에 하나만 잡을 수 있다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [부모 기장·직접 진행](interfaces/parent.md)
- **코드 이름**: 도구 `task_direct_claim`·`task_direct_release`·`task_direct_get` (`data-plane/cmd/agent/session_work_direct.go`), 테이블 `sp_work_direct`, `directUnlockedWrites`
- **혼동 주의**: 옮겨 가는 것은 쓰기 다섯 가지(`task_put`, `turn_append`, `turn_patch`, `turn_dispatch`, `task_book_put`)뿐이다. 삭제·검토·모니터 행·취소 백필은 여전히 모니터의 몫이다. 이 DB 밖에서는 아무 권한도 주지 않는다. 옛 슬롯에는 같은 뜻이 기장의 `details.direct_execution`으로 남아 있을 수 있다.

### 전이 이벤트 (Work event, 퇴역)

- **정의**: 2026-12-12에 걷어낸 개념. AC-N15는 상태 이동마다 `create`·`claim`·`ask`·`receive_request`·`resume`·`complete` 같은 사건 이름을 붙이고, 사건마다 일으킬 수 있는 쪽과 필요한 증거를 정하고, 의도 행 없는 상태 변경을 트리거로 막았다. 지금 상태는 쓰는 쪽이 version CAS 아래 쓴 값이다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 없다. 옛 코드는 `session_work_transitions.go`(지금 `session_work_request_decisions.go`로 이름을 바꾸고 요청 결정 읽기만 남겼다)의 `workEvent`·`workTransitions`·`recordWorkTransition`, 테이블 `sp_work_transition_intent`와 트리거 둘이었다. 버전 4·5 슬롯은 열릴 때 그 테이블과 트리거를 지운다(`session_work.go` `workTransitionFenceDrops`)
- **혼동 주의**: 옛 문서·테스트 이름·커밋에 `receive_request`·`accept_and_complete` 같은 사건 이름이 남아 있다. 지금 코드에는 없다.

### 기술적 대기 (Technical wait)

- **정의**: 이미 허락된 기계적 대기(CI 실행, 정책상 허용된 재시도). 아무에게도 묻는 것이 아니므로 작업은 `running`에 머문다. 담당·기한·재시도 조건 세 가지를 모두 적어야 대기로 인정된다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: 기장 키 `details.technical_wait {owner, due, retry}`, `readTechnicalWait` (`session_work_review.go`), SQL `blockedTechnicalWaitSQL` (`session_work_open_decision.go`)
- **혼동 주의**: 옛 `blocked` 행을 `running`으로 해석하는 유일한 근거다. 세 사실 중 하나라도 빠지면 `review`로 해석한다.

### 결과 관측 (Observed turn)

- **정의**: 작업자 세션이나 부모 레인이 낸 결과를 사이드카가 에이전트의 `/turn`에서 직접 가져와 턴 옆에 남긴 기록. 모델이 넘긴 인자가 아니라 관측한 접수 번호·seq·final·끝 시각이다. 완료·검토·결정은 이 관측이 지금 배정과 맞을 때만 그 결과를 쓴다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [결과 수거](interfaces/results.md)
- **코드 이름**: 테이블 `sp_work_observed_turn`(`data-plane/cmd/agent/session_work_terminal.go` `workObservationDDL`), `observeWorkIntake`, `observeDirectWorkAnswer`, `collectedRemote.record`, 증거 수거 `remoteEvidence`·`parentEvidence`
- **혼동 주의**: [완료 확인](#완료-확인-completion-check)은 관측된 결과 하나를 검증자가 기준에 비춰 본 판정이고, 결과 관측은 그 앞의 사실 기록이다. 관측 행이 생길 때 트리거가 그 시점의 완료 기준을 복사한다.

### 완료 확인 (Completion check)

- **정의**: 검증자가 수거한 결과 하나를 원래 완료 기준에 비춰 본 판정. 기장 쓰기(`task_book_put`)에 `record.completion_check`로 남긴다. 쓸 때 관측된 결과·그때의 기준과 맞는지 검증되지만, 완료 전이가 이것을 요구하지는 않는다(AC-N15 퇴역, 2026-12-12).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [상태 전이·검토·종단](interfaces/transitions.md)
- **코드 이름**: `workCompletionCheck {result_turn_id, completion_criteria, evidence}`, `recordCompletionCheck` (`data-plane/cmd/agent/session_work_completion.go`), 테이블 `sp_work_result_check`, `sp_work_check_source`
- **혼동 주의**: 기준은 결과를 수거할 때 트리거가 복사해 고정한다. 나중에 작업의 완료 기준을 고치면 그 전의 판정은 새 기준의 판정이 아니다.

### 깨우기 (Request wake)

- **정의**: 사람의 판단을 기다리던 작업에 요청이 저장되면, 같은 파드의 모니터 레인 큐에 "이 작업·이 턴을 보라"는 플랫폼 문장을 한 번 넣는 일. 사람의 말 자체는 넘기지 않는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [세션 밖 경로·깨우기](interfaces/outside.md)
- **코드 이름**: `noteReviewAnswerWake`, `relayReviewAnswerWake`, `deliverWakeIntent` (`data-plane/cmd/agent/session_work_relay_wake.go`), 테이블 `sp_work_review_answer_wake`, 응답 필드 `relay`
- **혼동 주의**: 정기 [모니터 회차](#모니터-회차-monitor-round)를 대신하지 않는다. 회차가 백스톱으로 남는다. 레인 하나인 매니저에는 알릴 레인이 없어 기록도 응답 필드도 없다.

### 모니터 회차 (Monitor round)

- **정의**: 모니터 레인이 한 번 깨어나 스냅샷 시점의 모든 작업과 미결 요청을 훑고 처리하는 단위. 준비·다음·의도·정산·조회 도구로 진행한다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [모니터 루프·회차·회수](interfaces/monitor.md)
- **코드 이름**: `monitor_round_prepare`·`monitor_round_next`·`monitor_round_intent`·`monitor_round_settle`·`monitor_round_inspect` (`data-plane/cmd/agent/session_work_round.go`), 테이블 `sp_work_round*` (`docs/monitor-task-round.md`)
- **혼동 주의**: 한 회차는 `(모니터 행 id, generation, run_id)`로 식별하고, [모니터 루프](#모니터-루프-monitor-row) 행의 `note`가 `dispatch_mode: "platform"`과 같은 세대·실행을 가리켜야 열린다. 회차 행은 관측일 뿐 상태를 옮기지 않는다. 레인 짝의 모니터 레인은 회차마다 새 대화로 시작하므로(AC-N11 11번) 회차를 넘어 이어질 것은 대화가 아니라 기록에 적는다.

## 3층: 규칙을 지키는 장치

### 매니저 작업 DB (Manager work DB)

- **정의**: codex-manager 슬롯 PVC의 `db/` 아래 있는 SQLite 파일 `manager-work.db`. [작업 기록](#작업-기록-work-records)과 그 옆의 부기를 담는다. 세션이 아니라 슬롯에 속해, 채팅 세션을 지우고 다시 만들어도 같은 슬롯이면 이어 쓴다(AC-N6).
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: `managerWorkDB` (`data-plane/cmd/agent/manager_work_db_mcp.go`), `MANAGER_WORK_DB_DIR`·`MANAGER_WORK_DB_MCP_URL`·`MANAGER_WORK_DB_RAW_SQL`, ConfigMap 키 `manager-work-db-raw-sql`, 사이드카 경로 `/manager-work-db/...`
- **혼동 주의**: 2026-12-10 전에는 "세션 DB"(`session.db`, `SESSION_DB_*`, `/session-db/...`)라고 불렀다. 옛 파일 `session.db`만 있는 슬롯은 처음 열 때 새 이름으로 옮긴다(`adoptPreviousManagerWorkDBFile`). [매니저 작업 체계](#매니저-작업-체계-manager-work-system)는 이 파일에 기록하고 진행시키는 체계 전체이고, [원장](#원장-ledger)은 퇴역한 옛 `ledger_*` 모양, [인증 슬롯](../glossary.md#인증-슬롯-auth-slot)은 이 파일이 놓인 PVC 칸, [db MCP](../interfaces/work.md#db-mcp)는 이 파일에 닿는 도구다.

### 스키마 게이트 (Schema gate)

- **정의**: 매니저 작업 DB에 닿는 모든 호출이 먼저 지나는 판정. 이 이미지가 이 DB 모양을 서빙할 수 있는지 보고, 필요하면 한 번 올린다. 못 하면 `schema_version`으로 거절하며 이유와 갈 길을 적는다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: `migrateWork`, `managerWorkDB.workTx` (`data-plane/cmd/agent/session_work.go`), 테이블 `sp_work_meta`
- **혼동 주의**: 이름에 `migrate`가 있지만 원장을 옮기는 일은 하지 않는다. 옛 원장 테이블이 남은 슬롯은 거절만 한다. 이동 상태 보고 도구(`work_state`)는 없어졌고, 호출이 받아들여지는 것 자체가 "서빙 가능"이라는 답이다.

### 멱등 영수증 (Receipt)

- **정의**: 작업 기록 쓰기 도구의 `request_id`별 첫 응답. 같은 id·같은 인자로 다시 부르면 이 응답을 그대로 돌려주고, 인자가 다르면 `conflict`다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: 테이블 `sp_work_receipts`, `workReceipt`, `storeWorkReceipt` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: "영수증"이 셋이다 — ① 이것(DB에 남는 멱등 기록), ② 레인이 쓰기를 받을 때 발급하는 접수 번호(ticket, `turn_ticket.go` — [턴](../glossary.md#턴-turn)의 영수증, 메모리에만 있고 레인 실행 범위), ③ `turn_dispatch`의 `operation_key`(바깥 시스템용 멱등 키). 요청 경로의 `id`는 ①과 비슷하지만 [검토 답변](#검토-답변-review-answer)의 출처 행(`sp_work_turn_origin`)으로 지킨다.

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
- **코드 이름**: 도구 `turn_dispatch` (`data-plane/cmd/agent/session_work_turns.go` `dispatchWorkTurn`), 테이블 `sp_work_turn_admin`
- **혼동 주의**: 플랫폼이 바깥 행동을 한 번만 일어나게 해 주지는 않는다. 키로 중복을 거르는 것은 받는 시스템의 몫이다. 턴 필드가 아니어서 작업 보기에 나오지 않는다.

### 부모 기장 (Task book)

- **정의**: 작업 하나 옆에 부모가 두는 부기. 승인 범위, 작업 세션과의 관계와 커서, 보존·취소 진술, 기술적 대기, 열린 검토와 그 이력, 완료 확인을 담는다. 합의된 작업·턴에는 이 열이 없다.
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

### 원장 (Ledger)

- **정의**: 작업 기록 이전에 채팅 슬롯의 일을 담던 모양. 작업 문서 하나에 부모의 부기까지 넣었다(`sp_ledger_tasks` 등, 도구 `ledger_*`). 지금 이미지에는 없다.
- **도메인**: 매니저 작업 체계
- **하위 영역**: [저장소·도구 표면](interfaces/store.md)
- **코드 이름**: `workLedgerTables`, `workRemovedTools` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: [매니저 작업 체계](#매니저-작업-체계-manager-work-system)(옛 이름 "작업 원장")와 다르다. 코드 주석의 "the ledger"는 대개 이 옛 모양을 뜻한다. 옛 원장 테이블이 남은 슬롯은 서빙하지 않는다.
