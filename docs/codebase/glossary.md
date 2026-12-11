# 용어집

영문 용어를 먼저, 그다음 가나다순으로 적는다.

## claim 토큰 (Claim token)

- **정의**: 작업 기록의 턴 하나를 지금 누가 맡았는지 증명하는 무작위 토큰. `turn_patch`로 `started_at`을 쓰면 발급되고, 지우면 없어진다. `turn_dispatch`는 이 토큰이 있어야 발송을 기록한다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `newClaimToken` (`data-plane/cmd/agent/session_work_records.go`), 테이블 `sp_work_turn_claim`, 인자 `claim_token`
- **혼동 주의**: 시각(`started_at`)은 신원이 아니라서 토큰을 따로 둔다. [직접 진행](#직접-진행-direct-hold)의 claim은 열린 턴의 토큰을 다시 발급해 모니터의 토큰을 무효로 만든다. 옛 원장의 `ledger_requests_claim`(요청을 잡는 도구)과는 다르다 — 그 도구는 없어졌다.

## drop

- **정의**: 같은 운영자의 클러스터 안 파일 전달 서비스(`dlddu/drop`). 세션 MCP가 공유 볼륨의 파일을 내보내고 받아 오는 상대다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `drop_upload`, `drop_download` (`data-plane/cmd/agent/session_mcp_drop.go`), 설정 `DROP_URL`

## K3s MCP

- **정의**: 홈랩 클러스터를 다루는 MCP 서버. GitHub App 토큰 발급(`github_app_installation_token`) 같은 도구를 준다. 세션은 토큰을 직접 갖지 않고 사이드카를 거쳐 쓴다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k3s-mcp-proxy` 컨테이너 (`data-plane/cmd/agent/k3s_mcp_proxy.go`), `K3S_MCP_URL`, `K3S_MCP_TOKEN`
- **혼동 주의**: codex 매니저 파드에서는 같은 `k3s-mcp-proxy` 사이드카가 [매니저 작업 DB](data.md#매니저-작업-db-sqlite)와 [스케줄](#스케줄-schedule)도 함께 서빙한다. 컨테이너 이름만 보고 K3s MCP 일만 한다고 보면 안 된다.

## GitHub 토큰 설치 (GitHub credentials)

- **정의**: 사이드카의 K3s MCP로 단명 GitHub 토큰을 발급받아, 대화를 거치지 않고 파드 HOME의 git·gh 설정 파일에 바로 쓰는 일. 세션 안의 모델이 부르거나(AC-E9·M5), 다른 세션이 API로 지목해 부른다(AC-E10).
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `github` stdio MCP (`/agent github-credentials-mcp`, `data-plane/cmd/agent/github_credentials_mcp.go`), `POST /github-credentials` (`github_credentials_route.go`), `session.GitHubCredentials`, API `POST /api/v1/sessions/{id}/github-credentials`
- **혼동 주의**: 레포 접근의 `git_clone`도 레포 한정 GitHub 토큰을 받지만, 그것은 승인 게이트 타입(minimax-code)의 헬퍼 파드가 클론에만 쓰는 토큰이다. 이 기능은 claude-code·codex-task 파드 안의 git·gh가 쓴다.

## 검토 (Review)

- **정의**: 사람이 판단해야 할 것이 생겨 작업이 멈춘 상태(`review`)와, 그 상태를 여닫는 세 호출. 질문·대상·범위·승인 경로·근거와 보낼 수 있는 선택지를 함께 기록한다. 검토를 끝내는 것은 도구가 아니라 사람이 낸 요청이다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `task_review_open`·`task_review_resume`·`task_review_complete` (`data-plane/cmd/agent/session_work_review.go`), `workReviewInput`, 기장 키 `details.review`·`details.review_history`
- **혼동 주의**: 옛 상태 `blocked`는 `review`로 합쳐졌다(AC-N13). 입력에서는 별칭으로 받고, 저장된 옛 행은 읽을 때 `review` 또는 `running`으로 해석한다. CI의 사람 승인(`review/manual-approval`, `docs/review-policy.md`)이나 코드 리뷰와는 관계없다.

## 공유 볼륨 (Shared volume)

- **정의**: 승인 게이트를 쓰는 세션에서 워크로드 파드와 헬퍼 파드가 함께 마운트하는 ReadWriteMany 볼륨. 두 파드가 파일을 주고받는 자리다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `SESSION_SHARED_DIR`, 마운트 `/shared` (`control-plane/internal/adapter/k8s/shared_volume.go`)

## 기술적 대기 (Technical wait)

- **정의**: 이미 허락된 기계적 대기(CI 실행, 정책상 허용된 재시도). 아무에게도 묻는 것이 아니므로 작업은 `running`에 머문다. 담당·기한·재시도 조건 세 가지를 모두 적어야 대기로 인정된다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 기장 키 `details.technical_wait {owner, due, retry}`, `readTechnicalWait` (`session_work_review.go`), SQL `blockedTechnicalWaitSQL` (`session_work_open_decision.go`)
- **혼동 주의**: 옛 `blocked` 행을 `running`으로 해석하는 유일한 근거다. 세 사실 중 하나라도 빠지면 `review`로 해석한다.

## 깨우기 (Request wake)

- **정의**: 사람의 판단을 기다리던 작업에 요청이 저장되면, 같은 파드의 모니터 레인 큐에 "이 작업·이 턴을 보라"는 플랫폼 문장을 한 번 넣는 일. 사람의 말 자체는 넘기지 않는다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `noteRequestWake`, `relayRequestWake`, `deliverWakeIntent` (`data-plane/cmd/agent/session_work_relay_wake.go`), 테이블 `sp_work_request_wake`, 응답 필드 `relay`
- **혼동 주의**: 정기 [모니터 회차](#모니터-회차-monitor-round)를 대신하지 않는다. 회차가 백스톱으로 남는다. 레인 하나인 매니저에는 알릴 레인이 없어 기록도 응답 필드도 없다.

## 도구 승인 (Tool approval)

- **정의**: claude-code 턴이 사람에게 물어야 하는 도구 호출을 세션 소유자가 하나씩 허용·거부하는 일.
- **도메인**: 워크로드 실행
- **코드 이름**: `session.PendingToolApproval`, `ToolApprovalPage` (`control-plane/internal/session/tool_approvals.go`), `data-plane/cmd/agent/claude_approvals.go`, API `/api/v1/sessions/{id}/tool-approvals`
- **혼동 주의**: "승인"이 네 가지로 쓰인다 — ① 이것(세션 소유자가 SPA에서 결정), ② [승인 게이트](#승인-게이트-approval-gate)(minimax-code의 외부 도구를 PocketAide에서 사람이 승인), ③ 레포 [접근 요청](#접근-요청-access-request)의 승인(운영자), ④ CI의 `review/manual-approval`(`docs/review-policy.md`). 코드에서도 `approval`이라는 같은 단어를 쓴다.

## 레인 (Lane)

- **정의**: 한 매니저 파드 안의 대화 하나. 매니저 세션은 사람과 대화하는 부모(parent) 레인과 맡긴 일을 돌보는 모니터(monitor) 레인을 따로 돌린다. 각 레인이 자기 대화 id·큐·직렬 워커·출력 버퍼·커서를 갖는다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `session.Lane` (`LaneParent = "parent"`, `LaneMonitor = "monitor"`, `control-plane/internal/session/lane.go`), `data-plane/cmd/agent/manager_lane.go` `managerLane`, API `/api/v1/sessions/{id}/lanes`
- **혼동 주의**: 레인은 세션이 아니다. 세션·파드는 하나이고 그 안에 대화가 둘이다. 모니터 레인은 회차마다 새 대화로 시작한다(AC-N11 개정). 레인이 없는 타입에는 `session.ErrLanesUnsupported`.

## 매니저 작업 DB (Manager work DB)

- **정의**: codex-manager 슬롯 PVC의 `db/` 아래 있는 SQLite 파일 `manager-work.db`. [작업 기록](#작업-기록-work-records)과 그 옆의 부기를 담는다. 세션이 아니라 슬롯에 속해, 채팅 세션을 지우고 다시 만들어도 같은 슬롯이면 이어 쓴다(AC-N6).
- **도메인**: 매니저 작업 체계
- **코드 이름**: `managerWorkDB` (`data-plane/cmd/agent/manager_work_db_mcp.go`), `MANAGER_WORK_DB_DIR`·`MANAGER_WORK_DB_MCP_URL`·`MANAGER_WORK_DB_RAW_SQL`, ConfigMap 키 `manager-work-db-raw-sql`, 사이드카 경로 `/manager-work-db/...`
- **혼동 주의**: 2026-12-10 전에는 "세션 DB"(`session.db`, `SESSION_DB_*`, `/session-db/...`)라고 불렀다. 옛 파일 `session.db`만 있는 슬롯은 처음 열 때 새 이름으로 옮긴다(`adoptPreviousManagerWorkDBFile`). [매니저 작업 체계](#매니저-작업-체계-manager-work-system)는 이 파일에 기록하고 진행시키는 체계 전체이고, [원장](#원장-ledger)은 퇴역한 옛 `ledger_*` 모양, [인증 슬롯](#인증-슬롯-auth-slot)은 이 파일이 놓인 PVC 칸, [db MCP](interfaces/work.md#db-mcp)는 이 파일에 닿는 도구다.

## 매니저 작업 체계 (Manager work system)

- **정의**: codex-manager 세션에서 사람이 맡긴 일을 [매니저 작업 DB](#매니저-작업-db-manager-work-db)에 작업(task)·턴(turn)으로 기록하고, 부모·모니터 두 [레인](#레인-lane)이 그 기록을 나눠 쓰며 [전이 이벤트](#전이-이벤트-work-event)로만 진행시키는 체계 전체. 레인 인계, [모니터 회차](#모니터-회차-monitor-round), 잔류 파드 회수, [스케줄](#스케줄-schedule)까지 포함한다. 이 코드베이스 문서의 도메인 이름이기도 하다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 하나로 묶는 식별자는 없다. data plane `session_work*.go`·`manager_work_db_mcp.go`·`manager_lane.go`·`monitor_reclaim.go`·`scheduler*.go`, control plane `session/work.go`·`work_monitor.go`·`lane.go`. 문서는 `docs/prd/manager-work-system.md`·`docs/test/manager-work-system.md`·`docs/design/manager-work-system.md`·`docs/manager-work-system-contract.md`(매니저 작업 체계 계약)
- **혼동 주의**: 2026-12-10 전에는 "작업 원장"(work ledger), 도메인은 "작업 원장·레인", 계약 문서는 "세션 원장 계약"이라고 불렀다. 문서 파일도 같은 날 `work-ledger.md`→`manager-work-system.md`, `session-ledger.md`→`manager-work-system-contract.md`로 바꿨다. [매니저 작업 DB](#매니저-작업-db-manager-work-db)는 이 체계가 기록을 두는 파일이고, [작업 기록](#작업-기록-work-records)은 이 체계 안에서 밖으로 보이는 task·turn 두 개체, [원장](#원장-ledger)은 퇴역한 옛 `ledger_*` 모양이다. "보여 준다"·"적혀 있다"처럼 기록을 말하는 자리에는 작업 기록을 쓴다.

## 매니페스트 (Manifest)

- **정의**: 세션이 지워진 뒤에도 남는 세션 레코드. 최신 스냅샷 아카이브를 가리키며, 지운 세션을 되살릴(`recover`) 때 쓴다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.Manifest` (`control-plane/internal/session/manifest.go`), S3 키 `manifests/<id>.json`

## 메모리 배수 (Memory multiplier)

- **정의**: 세션 워크로드 파드의 메모리 등급. 생성 때 고른다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.MemoryMultipliers = {1, 2, 4, 8}` (`control-plane/internal/session/memory.go`), 높은 등급의 노드 배치 `SESSION_HIGH_MEMORY_NODE_SELECTOR` (`adapter/k8s/memory_tier.go`)

## 멱등 영수증 (Receipt)

- **정의**: 작업 기록 쓰기 도구의 `request_id`별 첫 응답. 같은 id·같은 인자로 다시 부르면 이 응답을 그대로 돌려주고, 인자가 다르면 `conflict`다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 테이블 `sp_work_receipts`, `workReceipt`, `storeWorkReceipt` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: "영수증"이 셋이다 — ① 이것(DB에 남는 멱등 기록), ② 레인이 쓰기를 받을 때 발급하는 접수 번호(ticket, `turn_ticket.go` — [턴](#턴-turn)의 영수증, 메모리에만 있고 레인 실행 범위), ③ `turn_dispatch`의 `operation_key`(바깥 시스템용 멱등 키). 요청 경로의 `id`는 ①과 비슷하지만 [사람 요청](#사람-요청-work-request)의 출처 행(`sp_work_turn_origin`)으로 지킨다.

## 모니터 루프 (Monitor row)

- **정의**: 부모가 자기 감시 루프가 돌았는지, 마지막에 무엇을 봤는지 적어 두는 행. 사람의 작업이 아니다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 테이블 `sp_work_monitor`, 도구 `monitor_get`·`monitor_list`·`monitor_put`·`monitor_delete` (`data-plane/cmd/agent/session_work_monitor.go`)
- **혼동 주의**: 옛 원장에서는 `details.kind == "monitor"`인 작업 행이었다. 지금은 따로 된 레코드라 작업 보기에 나오지 않는다. [모니터 회차](#모니터-회차-monitor-round)는 이 행의 `note`·`version`으로 자기 실행을 확인한다.

## 모니터 회차 (Monitor round)

- **정의**: 모니터 레인이 한 번 깨어나 스냅샷 시점의 모든 작업과 미결 요청을 훑고 처리하는 단위. 준비·다음·의도·정산·조회 도구로 진행한다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `monitor_round_prepare`·`monitor_round_next`·`monitor_round_intent`·`monitor_round_settle`·`monitor_round_inspect` (`data-plane/cmd/agent/session_work_round.go`), 테이블 `sp_work_round*` (`docs/monitor-task-round.md`)
- **혼동 주의**: 한 회차는 `(모니터 행 id, generation, run_id)`로 식별하고, [모니터 루프](#모니터-루프-monitor-row) 행의 `note`가 `dispatch_mode: "platform"`과 같은 세대·실행을 가리켜야 열린다. 회차 행은 관측일 뿐 상태를 옮기지 않는다. 레인 짝의 모니터 레인은 회차마다 새 대화로 시작하므로(AC-N11 11번) 회차를 넘어 이어질 것은 대화가 아니라 기록에 적는다.

## 발송 기록 (Dispatch)

- **정의**: 부모(또는 모니터)가 턴을 위해 바깥에 할 행동을 **하기 전에** 적는 기록. `operation_key`(자기 멱등 키), `operation_target`(대상), `dispatch_state`(`intended` → `dispatched`)로 이뤄진다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 도구 `turn_dispatch` (`data-plane/cmd/agent/session_work_turns.go` `dispatchWorkTurn`), 테이블 `sp_work_turn_admin`
- **혼동 주의**: 플랫폼이 바깥 행동을 한 번만 일어나게 해 주지는 않는다. 키로 중복을 거르는 것은 받는 시스템의 몫이다. 턴 필드가 아니어서 작업 보기에 나오지 않는다.

## 부모 기장 (Task book)

- **정의**: 작업 하나 옆에 부모가 두는 부기. 승인 범위, 작업 세션과의 관계와 커서, 보존·취소 진술, 기술적 대기, 열린 검토와 그 이력, 완료 확인을 담는다. 합의된 작업·턴에는 이 열이 없다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 도구 `task_book_get`·`task_book_put` (`data-plane/cmd/agent/session_work_parent.go`), 테이블 `sp_work_task_book`, Go 타입 `workLegacyInput`·`workLegacyRecord`, 인자 이름 `record`
- **혼동 주의**: 코드에서는 아직 `legacy`라는 이름을 쓴다(`readWorkLegacy`, `putWorkLegacy`). 옛 원장에서 옮긴 부기를 담던 자리였기 때문이다. 도구 이름 `work_legacy_get`·`work_legacy_put`은 없어졌고 `task_book_*`로 안내된다.

## 사람 요청 (Work request)

- **정의**: 세션 밖의 사람이 작업 하나에 대해 남기는 말. 메시지로 보내지 않고, 그 작업의 다음 턴(`request`만 찬 턴)으로 저장한다. 검토 중인 작업이면 같은 트랜잭션에서 `planned`로 받는다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `POST /api/v1/sessions/{id}/work/tasks/{taskID}/requests`, `session.WorkRequestInput`·`WorkRequestStored` (`control-plane/internal/session/work.go`), 사이드카 `storeRequestAsTurn` (`data-plane/cmd/agent/session_work_views.go`), 턴 출처 `app_request`
- **혼동 주의**: 저장은 턴을 시작하지 않는다. 응답의 `relay`는 모니터에 알렸는지일 뿐이고, 일이 처리됐다는 뜻이 아니다. 옛 원장의 `sp_ledger_user_requests`(claim·ack 수명주기)와는 모양이 다르다.

## 사이드카 (Sidecar)

- **정의**: 워크로드 파드 안에서 워크로드 컨테이너 옆에 도는 루프백 컨테이너. 자격 증명과 외부 연결을 도구 실행 컨테이너 밖에 두기 위해 있다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `credential-proxy`(`DATA_PLANE_WORKLOAD=credential-proxy`), `k3s-mcp-proxy` 컨테이너
- **혼동 주의**: 승인 게이트를 쓰는 타입에서는 같은 프록시가 사이드카가 아니라 [헬퍼 파드](#헬퍼-파드-helper-pod)의 컨테이너로 옮겨 간다(`DATA_PLANE_PROXY_PLACEMENT`).

## 선택지 (Choice)

- **정의**: 검토를 열 때 질문 옆에 세션이 내놓는, 사람이 대신 보낼 수 있는 문장. 6개까지 둘 수 있고, 고르면 요청 칸이 채워질 뿐 권한을 주지 않는다. 선언된 `action`(`accept`·`reject`·`cancel`)이 있으면, 고른 것이 결정으로 기록된다. 질문과 선택지는 `task_review_open`만 적고, `review`가 아닌 작업은 선택지를 내놓지 않는다(2026-12-11).
- **도메인**: 매니저 작업 체계
- **코드 이름**: `workChoice {label, request_text, action}` (`data-plane/cmd/agent/session_work.go`), `session.WorkChoice`, 결정 테이블 `sp_work_request_decision`, 요청의 `choice_turn_id`
- **혼동 주의**: 지금 검토가 내놓은 턴의 문장과 정확히 맞지 않는 고르기는 `stale_choice`(409)로 거절된다. 자유 입력은 낡았다는 이유로 거절되지 않는다. 완료는 `accept` 결정 위에서만, 취소는 `cancel` 결정 위에서만 이뤄진다.

## 세션 (Session)

- **정의**: 사용자가 만드는 작업 단위 하나. 전용 워크로드 파드 하나에 1:1로 매핑되고, 워크로드 타입·모델·플러그인은 만들 때 정해져 바뀌지 않는다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.Session` (`control-plane/internal/session/session.go`), ConfigMap `session-<id>`, API `/api/v1/sessions`

## 세션 MCP (Session MCP)

- **정의**: 승인 게이트를 쓰는 세션의 헬퍼 파드에서 도는 MCP 서버. 외부로 나가는 도구(웹 가져오기, git, 레포 접근 요청, drop)를 제공하고, 대부분 승인 게이트를 먼저 지난다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `DATA_PLANE_WORKLOAD=mcp` (`data-plane/cmd/agent/session_mcp.go`), `SESSION_MCP_URL`, 포트 8092
- **혼동 주의**: codex 매니저의 `db` MCP·`scheduler` MCP는 세션 MCP가 아니다. 그것들은 [매니저 작업 체계](domain-map.md#도메인) 도메인의 루프백 MCP다.

## 세션 상태 (State)

- **정의**: 세션의 세 상태. `active`(파드가 살아 있고 쓰이는 중), `idle`(파드는 살아 있고 쓰이지 않음), `snapshot`(아카이브로 얼고 파드는 회수됨).
- **도메인**: 세션 수명주기
- **코드 이름**: `session.State` — `StateActive`, `StateIdle`, `StateSnapshot` (`control-plane/internal/session/session.go`)
- **혼동 주의**: `snapshot`은 상태 이름이자 동작(`Manager.Snapshot`, `POST .../snapshot`)이다. 동작의 결과로 상태가 `snapshot`이 된다.

## 스냅샷 트랜잭션 (SnapshotTransaction)

- **정의**: 세션을 얼리는 과정을 세대(generation)마다 `preparing → committing` 두 단계로 기록한 것. 세대와 소유자 fence가 먼저 저장된 뒤에야 아카이브를 받는다.
- **도메인**: 세션 수명주기
- **코드 이름**: `session.SnapshotTransaction`, `SnapshotPhasePreparing`, `SnapshotPhaseCommitting` (`session.go`), `service/manager.go` `finalizeSnapshotLocked`, `abortSnapshotGeneration`, 헤더 `X-Session-Checkpoint-ID`
- **혼동 주의**: 엔드포인트와 일부 타입 이름은 아직 "checkpoint"(`/checkpoint`, `archive.Checkpointer`, `checkpointstore`)이지만 지금 내용은 CRIU 체크포인트가 아니라 파일시스템 [아카이브](#아카이브-archive)다. CRIU 검증 기록은 `docs/criu-verification.md`에 은퇴한 기록으로 남아 있다.

## 스케줄 (Schedule)

- **정의**: codex 세션의 모델이 등록한 "나중에·반복해서" 도는 프롬프트. 실행은 등록한 레인의 큐에 프롬프트로 들어간다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `schedule` (`data-plane/cmd/agent/scheduler.go`), `scheduler` MCP, `SESSION_SCHEDULER_MCP_URL`
- **혼동 주의**: 매니저 작업 DB가 아니라 사이드카 메모리에 있어 사이드카 재시작·동결·복원·삭제에서 사라진다. 작업 기록의 [모니터 루프](#모니터-루프-monitor-row)는 루프가 돌았다는 기록일 뿐이고 실행 시계는 이 스케줄이다.

## 스키마 게이트 (Schema gate)

- **정의**: 매니저 작업 DB에 닿는 모든 호출이 먼저 지나는 판정. 이 이미지가 이 DB 모양을 서빙할 수 있는지 보고, 필요하면 한 번 올린다. 못 하면 `schema_version`으로 거절하며 이유와 갈 길을 적는다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `migrateWork`, `managerWorkDB.workTx` (`data-plane/cmd/agent/session_work.go`), 테이블 `sp_work_meta`
- **혼동 주의**: 이름에 `migrate`가 있지만 원장을 옮기는 일은 하지 않는다. 옛 원장 테이블이 남은 슬롯은 거절만 한다. 이동 상태 보고 도구(`work_state`)는 없어졌고, 호출이 받아들여지는 것 자체가 "서빙 가능"이라는 답이다.

## 스티어 (Steer)

- **정의**: 실행 중인 턴에 끼워 넣는 메시지. 특정 요청을 겨냥할 수 있다.
- **도메인**: 워크로드 실행
- **코드 이름**: `session.SteerRequest`, `Steered` (`control-plane/internal/session/codex.go`), `POST /steer` (`data-plane/cmd/agent/codex_steer.go`, `steer_target.go`)

## 승인 게이트 (Approval gate)

- **정의**: 워크로드 타입이 갖추는 보호 장치. 세션의 외부 도구 호출마다 사람(PocketAide 앱)의 승인을 받게 하고, egress를 헬퍼 파드로 좁힌다. 지금은 `minimax-code`만 갖는다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: `WorkloadType.HasApprovalGate` (`control-plane/internal/session/minimax_code.go`), `approvalGateway` (`data-plane/cmd/agent/approval_gateway.go`), `APPROVAL_GATEWAY_URL`
- **혼동 주의**: [도구 승인](#도구-승인-tool-approval) 항목의 "승인" 네 가지 참고.

## 아카이브 (Archive)

- **정의**: 워크로드의 상태 디렉터리(+ 게이트 타입은 공유 볼륨)와 출력 버퍼를 묶은 tar. 모든 워크로드 타입이 같은 형식으로 얼고 되살아난다.
- **도메인**: 세션 수명주기 (형식과 생성은 워크로드 실행)
- **코드 이름**: `writeStateArchive` (`data-plane/cmd/agent/state_archive.go`), S3 키 `sessions/<id>/checkpoint.tar` (`session.ArchiveKey`), 타입별 게이트 `*_ARCHIVE_ENABLED`
- **혼동 주의**: 셸 아카이브는 홈 디렉터리와 스크롤백만 남긴다. 되살린 셸은 같은 홈에서 새로 시작한 셸이라 프로세스·환경 변수·cwd는 없다(AC-D4).

## 완료 확인 (Completion check)

- **정의**: 검증자가 수거한 결과 하나를 원래 완료 기준에 비춰 본 판정. 기장 쓰기(`task_book_put`)에 `record.completion_check`로 남긴다. 완료 전이는 이것이 지금 결과 턴·지금 기준과 맞을 때만 받아들인다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `workCompletionCheck {result_turn_id, completion_criteria, evidence}`, `recordCompletionCheck`, `requireCompletionCheck` (`data-plane/cmd/agent/session_work_completion.go`), 테이블 `sp_work_result_check`, `sp_work_check_source`
- **혼동 주의**: 기준은 결과를 수거할 때 트리거가 복사해 고정한다. 나중에 작업의 완료 기준을 고치면 그 전의 판정은 새 기준의 판정이 아니다.

## 운영자 (Operator)

- **정의**: bearer 토큰 없이 들어오는 호출자 — Authelia 앞단 뒤의 SPA. 모든 세션을 보고, 테넌트 대신 세션을 만들고, 레포 접근을 관리한다.
- **도메인**: 진입점·테넌시
- **코드 이름**: `control-plane/internal/tenancy/resolver.go`(토큰 없음 = 운영자), `api/repo_access.go` `ra.admin`

## 워크로드 타입 (WorkloadType)

- **정의**: 세션 파드 안에서 무엇이 도는지. `shell`(기본, PTY 셸), `claude-code`, `minimax-code`, `codex-manager`(사람과 대화하는 codex 매니저), `codex-task`(매니저가 맡긴 일을 하는 codex 작업자).
- **도메인**: 워크로드 실행 (값은 세션 수명주기가 저장)
- **코드 이름**: `session.WorkloadType` (`session.go`, `codex.go`, `minimax_code.go`), 카탈로그 `workload_catalog.go`, data plane `DATA_PLANE_WORKLOAD`
- **혼동 주의**: 옛 이름 `codex-chat`은 읽을 때 `codex-manager`로 바뀐다(`legacyWorkloadTypeCodexChat`, `NormalizeWorkloadType`). `DATA_PLANE_WORKLOAD`에는 세션 타입이 아닌 역할 값(`mcp`, `credential-proxy`)도 들어간다.

## 워크로드 파드 (Workload pod)

- **정의**: 세션 워크로드를 실제로 실행하는 data plane 파드. 세션마다 정확히 하나다(AC-A2).
- **도메인**: 세션 수명주기
- **코드 이름**: 파드 역할 라벨 `k8s.PodRoleWorkload`, `session.Session.Pod`, `adapter/k8s/workload_pod.go`

## 원장 (Ledger)

- **정의**: 작업 기록 이전에 채팅 슬롯의 일을 담던 모양. 작업 문서 하나에 부모의 부기까지 넣었다(`sp_ledger_tasks` 등, 도구 `ledger_*`). 지금 이미지에는 없다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `workLedgerTables`, `workRemovedTools` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: [매니저 작업 체계](#매니저-작업-체계-manager-work-system)(옛 이름 "작업 원장")와 다르다. 코드 주석의 "the ledger"는 대개 이 옛 모양을 뜻한다. 옛 원장 테이블이 남은 슬롯은 서빙하지 않는다.

## 유휴 회수 (Idle reaper)

- **정의**: 마지막 읽기·쓰기 뒤 60분이 지난 세션을 아카이브로 얼리고 파드를 회수하는 주기 작업.
- **도메인**: 세션 수명주기
- **코드 이름**: `service.IdleReaper` (`control-plane/internal/service/reaper.go`), `SnapshotIfIdle`, `IDLE_SCAN_INTERVAL`
- **혼동 주의**: 상태 `idle`과 "60분 유휴"는 다르다. 사람의 승인을 기다리는 게이트 세션과 예약이 남은 codex 세션은 회수기가 건너뛴다(`holdingForApproval`, `holdingForSchedules`).

## 인계 (Handover)

- **정의**: 부모 레인이 사람의 요청을 그대로 모니터 레인 큐에 넣고, 기다리지 않고 영수증을 받는 일. 나중에 그 영수증으로 결과를 묻는다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 도구 `lane_ask`·`lane_answer` (`data-plane/cmd/agent/session_work_lane.go`), `monitorLaneClient`, `MANAGER_MONITOR_WRITE_URL`
- **혼동 주의**: 레인이 재시작하면 큐에 있던 요청은 사라지고 영수증은 `unknown_run`으로 답한다. 다시 보내는 것은 부모가 정한다. [직접 진행](#직접-진행-direct-hold) 중인 작업은 넘길 수 없다.

## 인증 슬롯 (Auth slot)

- **정의**: control plane이 세션 하나에만 빌려주는 풀 PVC의 칸. 에이전트 CLI의 로그인 파일 하나를 담아, 파드가 바뀌어도 로그인을 잇는다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `k8s.AuthPool` (`control-plane/internal/adapter/k8s/auth_pool.go`), `AGENT_AUTH_SLOT_DIR`, `authSlot` (`data-plane/cmd/agent/auth_slot.go`)

## 자동 아카이브 (Auto archive)

- **정의**: 파드가 종료될 때 에이전트가 스스로 아카이브를 만들어, control plane이 그 파드에만 서명해 준 URL로 S3에 바로 올리는 일. control plane이 내려가 있어도 동작한다.
- **도메인**: 세션 수명주기 (업로드는 워크로드 실행)
- **코드 이름**: `service.AutoArchives` (`control-plane/internal/service/auto_archive.go`), `data-plane/cmd/agent/auto_archive.go`, `AUTO_ARCHIVE_ENABLED` (AC-B5)

## 작업 기록 (Work records)

- **정의**: 매니저 세션의 채팅 슬롯이 맡은 일. 작업(task) 행과 그 작업을 나른 턴(turn) 행 두 개체만 밖으로 보인다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `session.WorkTask`, `WorkTurn` (`control-plane/internal/session/work.go`), 테이블 `sp_work_tasks`, `sp_work_turns` (`data-plane/cmd/agent/session_work.go`)
- **혼동 주의**: 문서와 코드에 "원장(ledger)"도 남아 있다. 작업 기록이 옛 [원장](#원장-ledger) 모양을 대체했고(`sp_ledger_tasks` → `sp_work_*`), `docs/manager-work-system-contract.md`는 지금 작업 기록 계약을 담는다. 작업 기록의 turn 행은 사람이 읽는 교환 기록이고, 그 턴을 잡은 증명([claim 토큰](#claim-토큰-claim-token))·바깥 행동([발송 기록](#발송-기록-dispatch))·부모의 부기([부모 기장](#부모-기장-task-book))는 옆 레코드에 따로 있다.

## 작업 상태 (Work status)

- **정의**: 작업이 어디에 있는가. `planned`(받았고 아직 아무도 안 잡음) · `running` · `review`(사람의 판단 대기) · `completed`(완료 기준 충족) · `cancelled`(그만둠). 읽을 때만 `unknown`이 나올 수 있다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: `workStatuses`, `workTerminalStatuses` (`data-plane/cmd/agent/session_work.go`), `session.WorkStatuses` (`control-plane/internal/session/work.go`), 전이 표 `workTransitions` (`session_work_transitions.go`)
- **혼동 주의**: [세션 상태](#세션-상태-state)와 다른 축이다. `completed`와 `cancelled`는 둘 다 끝이지만, 전달된 일을 셀 때는 `completed`만 센다. `blocked`는 저장하지 않는 입력 별칭이다. 응답의 `status`는 표시 상태이고, 해석된 옛 행은 `stored_status`·`status_basis`를 함께 싣는다.

## 전이 이벤트 (Work event)

- **정의**: 작업 상태를 움직이는 사건. 상태는 호출자가 고르는 값이 아니라 `create`·`claim`·`ask`·`receive_request`·`resume`·`complete` 같은 사건의 결과다. 사건마다 일으킬 수 있는 쪽과 필요한 증거가 정해져 있다(AC-N15).
- **도메인**: 매니저 작업 체계
- **코드 이름**: `workEvent`, `workTransitions`, `recordWorkTransition` (`data-plane/cmd/agent/session_work_transitions.go`), 테이블 `sp_work_transition_intent`와 트리거 둘
- **혼동 주의**: 세션 수명주기의 상태 전이(`Service.Snapshot` 등)와 다르다. `receive_request`는 요청 경로만 일으키고, 어떤 도구도 못 일으킨다.

## 접근 요청 (Access request)

- **정의**: 세션이 허용 목록에 없는 비공개 레포에 접근하게 해 달라고 남긴 요청. 운영자가 승인하거나 거절한다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 도구 `request_repo_access`, 테이블 `access_requests` (`control-plane/internal/repoaccess/store.go`)

## 직접 진행 (Direct hold)

- **정의**: 사람이 "끝까지 봐 줘"라고 지목한 작업 하나의 쓰기 권한을 모니터 레인에서 부모 레인으로 옮기는 일. 한 번에 하나만 잡을 수 있다.
- **도메인**: 매니저 작업 체계
- **코드 이름**: 도구 `task_direct_claim`·`task_direct_release`·`task_direct_get` (`data-plane/cmd/agent/session_work_direct.go`), 테이블 `sp_work_direct`, `directUnlockedWrites`
- **혼동 주의**: 옮겨 가는 것은 쓰기 다섯 가지(`task_put`, `turn_append`, `turn_patch`, `turn_dispatch`, `task_book_put`)뿐이다. 삭제·검토·모니터 행·취소 백필은 여전히 모니터의 몫이다. 이 DB 밖에서는 아무 권한도 주지 않는다. 옛 슬롯에는 같은 뜻이 기장의 `details.direct_execution`으로 남아 있을 수 있다.

## 출력 버퍼 (Scrollback)

- **정의**: 워크로드가 내놓은 바이트를 덧붙이기만 하는 버퍼. 읽기·스트림은 서버가 준 바이트 커서로 이어 읽는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `output_stream.go`, `scrollback_mirror.go`, `session.ReadResult`, SSE 이벤트 `output`·`reset`
- **혼동 주의**: 커서는 바이트 오프셋이지 JavaScript 문자열 길이가 아니다. 앞서 나간 커서는 `reset` 이벤트로 되돌린다(README §Architecture).

## 턴 (Turn)

- **정의**: 에이전트 워크로드가 프롬프트 하나를 처리한 한 번의 실행. 쓰기는 영수증을 돌려주고, 나중에 그 영수증으로 결과를 묻는다.
- **도메인**: 워크로드 실행
- **코드 이름**: `turn_ticket.go`, `GET /turn`, `GET /turns`, `session.TurnAcceptance`
- **혼동 주의**: 작업 기록의 turn 행(`sp_work_turns`)은 작업을 나른 턴을 기록한 것이다. 같은 단어지만 하나는 실행, 하나는 기록이다. 턴 영수증(ticket)은 그것을 발급한 레인 실행 안에서만 뜻이 있다 — 앞 실행의 번호는 `unknown_run`이다. DB의 [멱등 영수증](#멱등-영수증-receipt)과 다르다.

## 테넌트 (Tenant)

- **정의**: ServiceAccount 토큰으로 자신을 증명하는 호출자 묶음. 자기 세션만 보고, 허용된 워크로드 타입만 만든다.
- **도메인**: 진입점·테넌시
- **코드 이름**: `control-plane/internal/tenancy/tenancy.go`, `resolver.go`, `session.Session.Tenant`, 설정 `SESSION_PLATFORM_TENANTS`, 토큰 audience `TENANT_TOKEN_AUDIENCE`(기본 `session-platform`)

## 플러그인 시드 (Plugin seed)

- **정의**: 세션이 고른 플러그인만 담아 사이드카가 에이전트에게 넘겨주는 마켓플레이스 사본. 에이전트가 로컬 `dlddu-plugins` 마켓플레이스로 설치한다.
- **도메인**: 자격 증명·플러그인 사이드카
- **코드 이름**: `PLUGIN_SEED_PLUGINS`, `/plugin-seed` (`data-plane/cmd/agent/minimax_marketplace.go`), `claude_plugins.go`, `codex_skills.go`

## 허용 목록 (Allowlist)

- **정의**: 세션이 `git_clone`할 수 있는 비공개 GitHub 레포 목록. 운영자가 관리한다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 테이블 `allowlist`, `repoaccess.NormalizeRepo`(소문자 비교)

## 헬퍼 파드 (Helper pod)

- **정의**: 승인 게이트를 쓰는 세션이 워크로드 파드 말고 하나 더 갖는 세션 전용 보조 파드. 세션 MCP·credential proxy 컨테이너를 담는다. 수명이 세션에 묶이고 세션 사이에 공유되지 않는다.
- **도메인**: 승인 게이트·세션 MCP
- **코드 이름**: 파드 역할 라벨 (`k8s.LabelPodRole`), `client_orchestrator.go`의 헬퍼 파드 스펙, PRD 용어 "보조 파드"(`docs/prd/architecture.md` AC-A2)
- **혼동 주의**: PRD는 "보조 파드", 코드는 "helper pod"라고 부른다. 사이드카는 같은 파드 안의 컨테이너라 보조 파드가 아니다.
