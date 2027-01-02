# 데이터

저장 단위로 적는다. 이벤트·HTTP 페이로드는 [인터페이스 문서](interfaces/)에 있다.

## 세션 레코드 (ConfigMap·Lease)

`session-<id>` ConfigMap과 `session-lock-<id>` Lease.

- **저장소**: Kubernetes API (플랫폼 네임스페이스)
- **스키마 위치**: 값은 ConfigMap 키 `session`에 담긴 `control-plane/internal/session/session.go` `Session` JSON. 이름 규칙은 `control-plane/internal/adapter/configmap/store.go`(`namePrefix = "session-"`, `lockPrefix = "session-lock-"`, `dataKey = "session"`)
- **소유 도메인**: 세션 수명주기 (쓰기 — `configmap.Store`가 `store.StateStore` 포트를 구현)
- **읽는 도메인**: 진입점·테넌시와 승인 게이트(레포 접근)는 `session.Manager`를 거쳐서만 읽는다
- **담는 것**: [세션](glossary.md#세션-session) 한 건 — 워크로드 타입, 모델, 플러그인, 메모리 배수, 테넌트, [세션 상태](glossary.md#세션-상태-state), 파드 이름, `lastAccess`, 진행 중인 [스냅샷 트랜잭션](glossary.md#스냅샷-트랜잭션-snapshottransaction)
- **지켜야 할 조건**: 전체 집합 전이는 resourceVersion compare-and-swap, 점유는 갱신되는 `coordination.k8s.io` Lease(기본 15초, 긴 작업은 5초마다 갱신)로 원자적이다(AC-C1). 실제 apiserver 충돌 검증은 `adapter/configmap/envtest/`
- **보존·삭제**: 명시적 삭제(`Terminate`) 때 레코드도 지운다(README §Architecture)

## 세션 아카이브 (S3)

객체 키 `sessions/<id>/checkpoint.tar`.

- **저장소**: S3 호환 오브젝트 스토리지 (`CHECKPOINT_S3_BUCKET`, `CHECKPOINT_S3_PREFIX`, STS `CHECKPOINT_S3_ROLE_ARN`)
- **스키마 위치**: 키 `control-plane/internal/session/manifest.go` `ArchiveKey`, 형식 `data-plane/cmd/agent/state_archive.go` `writeStateArchive`(상태 디렉터리 + 공유 볼륨 + 출력 버퍼의 tar)
- **소유 도메인**: 세션 수명주기 (`adapter/checkpointstore/store.go` — 스냅샷 때 에이전트가 흘린 스트림을 올린다) — ⚠️ 워크로드 실행도 쓴다: 파드가 종료될 때 control plane이 서명해 준 URL로 같은 키에 직접 올린다(`data-plane/cmd/agent/auto_archive.go`, AC-B5)
- **읽는 도메인**: 세션 수명주기 (복원 때 `POST /restore`로 새 파드에 흘린다)
- **담는 것**: [아카이브](glossary.md#아카이브-archive) 한 벌 — 셸은 홈 디렉터리와 스크롤백만, 에이전트 타입은 워크스페이스·CLI 홈·대화·출력, 게이트 타입은 공유 볼륨까지(README)
- **지켜야 할 조건**: 세션마다 객체 하나를 스냅샷과 자동 아카이브가 덮어쓴다. 누가 썼는지는 객체 메타데이터의 writer로 확인한다(README §Monitor-scoped recovery)
- **보존·삭제**: 세션 DELETE가 지운다(`adapter/checkpointstore/delete.go` `DeleteSessionObjects`). 파드를 잃어 레코드만 정리된 세션의 객체는 남는다. 지우거나 덮어쓴 객체는 이전 버전으로 7일 남는다(infrastructure `stage1/s3.tf`의 수명 규칙)

## 세션 매니페스트 (S3)

객체 키 `manifests/<id>.json`.

- **저장소**: 위와 같은 버킷·접두어
- **스키마 위치**: `control-plane/internal/session/manifest.go` `Manifest`(`ManifestVersion`), 읽기·쓰기 `adapter/checkpointstore/manifest.go` `PutManifest`, `GetManifest`
- **소유 도메인**: 세션 수명주기 (`SessionManifests` 포트 뒤에서 쓰고 `Recover`가 읽는다)
- **보존·삭제**: 세션 DELETE가 아카이브보다 먼저 지운다
- **담는 것**: 세션 레코드를 잃어도 남는 레코드 사본과 최신 스냅샷 아카이브의 참조(AC-B4). `POST /api/v1/sessions/{id}/recover`가 이것으로 세션을 되살린다
- **지켜야 할 조건**: 최대 1 MiB(`maxManifestBytes`)

## 워크로드 상태 디렉터리

- **저장소**: 파드 EmptyDir (`client_orchestrator.go`의 `shellStateVolumeName`, `claudeCodeStateVolumeName`), 마운트 `SHELL_STATE_DIR`(기본 `/session/state`, 홈은 그 아래 `home`), `CLAUDE_CODE_STATE_DIR`
- **소유 도메인**: 워크로드 실행
- **담는 것**: 셸 홈, 에이전트의 워크스페이스·CLI 홈·대화 상태, 출력 버퍼 미러(`scrollback_mirror.go`)
- **보존·삭제**: 파드와 함께 사라진다. 남기려면 [아카이브](glossary.md#아카이브-archive)를 거쳐야 하고, 타입별 게이트(`SHELL_ARCHIVE_ENABLED`, `CLAUDE_CODE_ARCHIVE_ENABLED`, `MINIMAX_CODE_ARCHIVE_ENABLED`, `CODEX_ARCHIVE_ENABLED`, `CODEX_TASK_ARCHIVE_ENABLED`)가 꺼져 있으면 유휴 세션은 얼리지 않고 산 채로 둔다

## 공유 볼륨 (RWX PVC)

- **저장소**: ReadWriteMany PVC, 마운트 `SESSION_SHARED_DIR` (`control-plane/internal/adapter/k8s/shared_volume.go`, `SESSION_SHARED_VOLUME_STORAGE_CLASS`·`SESSION_SHARED_VOLUME_SIZE`)
- **소유 도메인**: 승인 게이트·세션 MCP — ⚠️ 워크로드 실행도 쓴다 (설계상 두 파드가 파일을 주고받는 자리, AC-F5)
- **담는 것**: 세션 MCP가 떨어뜨린 큰 승인 응답, drop으로 주고받는 파일, 에이전트가 내보낼 파일
- **지켜야 할 조건**: 두 컨테이너가 다른 파드에 있어 EmptyDir로는 안 된다. 게이트 타입(`minimax-code`)에만 만든다. 게이트 타입 아카이브에 함께 들어간다

## 인증 슬롯 (PVC·Lease)

- **저장소**: 풀 PVC와 슬롯별 Lease (`control-plane/internal/adapter/k8s/auth_pool.go` `AuthSlotClaimName`, `AuthSlotLeaseName`, 풀 `CODEX_TASK_AUTH_SLOTS`·`CODEX_TASK_AUTH_STORAGE_CLASS`)
- **소유 도메인**: 자격 증명·플러그인 사이드카 (control plane이 슬롯을 세션 하나에 빌려주고, 에이전트 `auth_slot.go`가 로그인 파일을 HOME과 복사로 맞춘다)
- **읽는 도메인**: 진입점·테넌시 (`api/monitor_reclaim.go`가 슬롯 PVC와 Lease 보유자를 직접 확인한다), 매니저 작업 체계 (같은 PVC의 DB 디렉터리)
- **담는 것**: [인증 슬롯](glossary.md#인증-슬롯-auth-slot)의 로그인 파일 하나, codex-manager 슬롯은 매니저 작업 DB 디렉터리(`ManagerWorkDBMountPath`, `codexChatSlotDBDir`)
- **지켜야 할 조건**: 한 번에 한 세션만 빌린다. 풀이 다 차면 `session.ErrAuthPoolExhausted`

## 매니저 작업 DB (SQLite)

codex-manager 슬롯 하나에 파일이 하나 있다. 아래 하위 항목이 테이블 묶음별 상세다.

- **저장소**: SQLite 파일 `manager-work.db`(`managerWorkDBFileName`). 사이드카의 `MANAGER_WORK_DB_DIR`(= `/var/run/session-platform/manager-work-db`)에 있고, 이 디렉터리는 codex-manager 인증 슬롯 PVC의 `db/` 하위 경로를 마운트한 것이다(`control-plane/internal/adapter/k8s/auth_pool.go` `attachManagerWorkDB`, `codexChatSlotDBDir`). `slot-init` 컨테이너가 `auth/`·`db/`를 만들고 `db/`의 소유를 사이드카 사용자에게 넘긴다(`slotInitContainer`). 운영에서는 NFS(EFS) 위에 있다
- **옛 파일 이름**: 2026-12-10 전 이미지는 같은 자리에 `session.db`로 썼다. 새 파일이 없고 옛 파일만 있으면 처음 열 때 저널(`-journal`)부터 새 이름으로 옮긴다(`adoptPreviousManagerWorkDBFile`). 옮긴 뒤 옛 이미지로 되돌리면 그 이미지는 빈 `session.db`를 새로 만든다
- **연결**: 드라이버 `modernc.org/sqlite`. `busy_timeout(5000)`, `journal_mode(DELETE)`(NFS에서는 WAL 공유 메모리를 쓸 수 없다), `foreign_keys(1)`, 연결 1개(`data-plane/cmd/agent/manager_work_db_mcp.go` `managerWorkDB.handle`). 처음 쓸 때 열고, 열기에 실패하면 다음 호출에서 다시 연다. 열기 실패가 사이드카 시작을 막지 않는다
- **스키마 위치**: `session_work.go` `workSchemaLive`. 기본 테이블에 다음 DDL을 더한 것이다 — `workRoundDDL`(`session_work_round.go`), `workCompletionVerdictDDL`(`session_work_completion.go`), `workReviewDecisionDDL`(`session_work_open_decision.go`), `workDirectDDL`(`session_work_direct.go`)
- **소유 도메인**: 매니저 작업 체계. 파일을 여는 것은 사이드카 프로세스뿐이고, 워크로드 컨테이너는 마운트하지 않는다
- **읽는 도메인**: 워크로드 실행은 [db MCP](interfaces/work.md#db-mcp)로만, 세션 수명주기·진입점은 [작업 기록 조회·요청 API](interfaces/work.md#작업-기록-조회요청-api)로만 닿는다
- **담는 것**: 채팅 슬롯의 [작업 기록](manager-work-system/glossary.md#작업-기록-work-records)(task·turn)과 그 옆의 부기 — 쓰기 응답(쓰기 멱등성), 파드 회수 기록, 턴 claim·발송 기록(수거한 작업자 접수 번호 포함), [부모 기장](manager-work-system/glossary.md#부모-기장-task-book), 완료 판정, [직접 진행](manager-work-system/glossary.md#직접-진행-direct-hold), [모니터 회차](manager-work-system/glossary.md#모니터-회차-monitor-round), [답변 통지](manager-work-system/glossary.md#검토-답변-통지-review-answer-notice) 행
- **지켜야 할 조건**:
  - DB는 세션이 아니라 **슬롯**의 것이다. 채팅 세션을 지우고 다시 만들어도 같은 슬롯에 앉으면 같은 DB를 이어 쓴다(AC-N6).
  - 밖으로 나가는 개체는 task와 turn 둘뿐이다(AC-N9).
  - 모든 접근은 [스키마 게이트](manager-work-system/glossary.md#스키마-게이트-schema-gate)를 먼저 지난다.
  - 다른 프로세스의 SQLite 쓰기는 지원하지 않는다. 상태 변경을 막는 트리거는 버전 6에서 걷혔다.
- **보존·삭제**:
  - DB는 세션 아카이브 밖에 있다. 재시작·복원·재생성 때는 스냅샷이 아니라 같은 PVC 경로를 다시 연다.
  - 세션을 명시적으로 삭제하면 슬롯은 풀리지만 `db/`는 다음 세션을 위해 남는다. 데이터를 지우는 것은 운영자의 일이다(`docs/manager-work-system-contract.md` §Storage).
  - PVC를 잃거나 다른 슬롯으로 옮기는 경우는 다루지 않는다.
  - 쓰기 응답과 은퇴 id에는 TTL이 없고, 지우는 코드도 없다.

### 스키마 버전

- **테이블**: `sp_work_meta (version)` — 행 하나
- **코드 위치**: `session_work.go` `migrateWork`, `endWorkTransitionRecords`, `workTransitionFenceDrops`, `workObservationDrops`, 상수 `workSchemaVersion*` · `session_work_collect.go` `upgradeToCollected`, `addWorkReceiptColumn`, `collapseWorkObservation`
- **판정**: 모든 도구 호출과 보기가 같은 트랜잭션 안에서 먼저 판정한다. 버전을 올리는 단계도 호출자의 트랜잭션에 실리므로, 중간에 죽으면 옛 모양이나 새 모양 중 하나만 남는다.

| 버전 | 뜻 | 이 이미지의 처리 |
|---|---|---|
| (`sp_ledger_*` 테이블이 하나라도 있음) | 옛 원장을 옮기지 않은 슬롯 | `schema_version`으로 거절하고 아무것도 바꾸지 않는다. `work_retire`가 있는 옛 이미지로 옮긴 뒤 배포하라고 안내한다 |
| (`sp_work_*` 없음) | 새 슬롯 | 전체 스키마를 만들고 14로 시작한다 |
| 1 (원장 없음) | 옛 이미지가 옮기다 멈춘 슬롯 | 거절 |
| 2 | 원장 은퇴 | 검토 답변 이름 바꾸기(아래 7)를 먼저 하고, 전환 기록 테이블(`sp_work_migration`, `sp_work_retirement`, `sp_work_task_legacy`, `sp_work_turn_legacy`)을 지우고 `sp_work_meta`를 다시 만들어 3으로. 버전 3 이상을 열 때도 그 네 테이블이 남아 있으면 지운다(`dropWorkTransitionLeftovers`, 버전은 그대로) |
| 3, 4, 5 | 전이 펜스 이전(3), 펜스가 있는 슬롯(4, 5 — AC-N15, 퇴역) | 검토 답변 이름으로 바꾸고(아래 7) 전이 펜스(트리거 `sp_work_tasks_insert_is_planned`·`sp_work_tasks_status_needs_an_event`, 테이블 `sp_work_transition_intent`)를 지운 뒤 수거로 옮겨(아래 8) 8로 |
| 6 | 전이 펜스 없음(2026-12-12) | 검토 답변 이름으로 바꾸고(아래 7) 수거로 옮겨(아래 8) 8로 |
| 7 | [검토 답변](manager-work-system/glossary.md#검토-답변-review-answer) 이름(2026-12-12) | 수거로 옮겨(아래 8) 8로. 7로 오르는 단계(`renameReviewAnswerRecords`)는 검토 트리거 둘을 지우고, `sp_work_request_decision`→`sp_work_review_answer_decision`, `sp_work_request_wake`→`sp_work_review_answer_wake`(지금은 곧장 `sp_work_review_answer_notice`)로 이름을 바꾼 뒤 트리거를 새 본문으로 다시 만든다. 턴 출처 `app_request`는 고쳐 쓰지 않는다 |
| 8 | [수거](manager-work-system/glossary.md#수거-collection)(2026-12-12, AC-N18) | `sp_work_completion_check`를 행째 `sp_work_completion_verdict`로 바꿔 11로(`upgradeToVerdict` — 2026-12-13 전에는 9로, 두 표가 함께 있으면 거절). 8로 오르던 단계(`upgradeToCollected`)는 발송 기록에 `ticket`·`worker_ended_at`을 더하고, 관측 행의 접수 번호·끝 시각을 발송 기록으로, 지금 배정에 대해 관측됐지만 턴에 옮겨지지 않은 seq·final을 턴으로(열린 턴은 연 채로), 작업마다 증거가 있는 마지막 판정을 완료 판정 표로 옮긴 뒤 관측 묶음 일곱 테이블과 트리거를 지운다(`collapseWorkObservation`). 지금은 7 이하 슬롯이 이 단계를 거쳐 곧장 11이 된다 |
| 9 | [완료 판정](manager-work-system/glossary.md#완료-판정-completion-verdict)(2026-12-12, AC-N19) | `sp_work_receipts`를 나눠 10으로(아래 10). 8까지만 아는 이미지는 9 이상인 슬롯을 거절한다 — 판정 없이 완료하지 못하게 |
| 10 | [매니저 작업 DB 쓰기 멱등성](manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency) 이름(2026-12-13) | `sp_work_review_answer_wake`를 `sp_work_review_answer_notice`로 바꿔 11로(아래 11). 2~9 슬롯은 어느 단계보다 먼저 `sp_work_receipts`의 `monitor-pod/<UID>` 행을 `sp_work_reclaim_claims`로(키는 UID만) 옮기고 나머지를 `sp_work_write_replies`로 이름을 바꾼다(`splitWorkReceipts`, 옛 표가 새 표 하나와 함께 있으면 거절). 8로 오르던 단계와 9로 오르던 단계는 지금 곧장 11이 된다. 9까지만 아는 이미지는 10인 슬롯을 거절한다 — 빈 `sp_work_receipts`를 새로 만들어 아무것도 재생하지 않게 되므로 |
| 11 | [검토 답변 통지](manager-work-system/glossary.md#검토-답변-통지-review-answer-notice) 이름(2026-12-13) | 열 때마다 `CREATE ... IF NOT EXISTS`로 새로 더해진 테이블만 보충. 같은 날 통지를 기록하지 않기로 해서, 2~11 슬롯을 열 때 `sp_work_request_wake`·`sp_work_review_answer_wake`·`sp_work_review_answer_notice`를 행째 지운다(`workAnswerNoticeDrops`, 버전은 그대로). 이름을 바꾸던 단계(`renameAnswerNotices`)는 없어졌다. 10까지만 아는 이미지는 11인 슬롯을 거절한다 — 빈 `sp_work_review_answer_wake`를 새로 만들어 모니터에 아무것도 알리지 않게 되므로 |
| 12, 13 | 검토 대상 보존과 모니터 행 퇴역 | 기존 기록을 보존하고 14로 올린다 |
| 14 | 항목별 완료 판정 | sp_work_delivery에서 최초 요구와 계획, 판정 및 버전을 확인한다 |
| 그 밖 | 모르는 버전 | 거절. 버전을 내리지 않는다 |

- **지켜야 할 조건**: 직접 진행 테이블(`sp_work_direct`)은 버전을 올리지 않고 덧붙였다. 답변 통지 행 테이블은 버전을 올리지 않고 걷었다(2026-12-13) — 11을 아는 이미지는 빈 테이블을 다시 만들어 그대로 돈다. 이 테이블을 모르는 이미지는 그냥 무시하고, 부모 레인에 쓰기 권한을 주지 않는 쪽으로 닫힌다.

### 작업과 턴

- **테이블**:
  - `sp_work_tasks (id, session_id, title, description, completion_criteria, status, version, created_at, updated_at)`
  - `sp_work_turns (id AUTOINCREMENT, task_id → sp_work_tasks, session_seq, request, instruction, response, explanation, question, choices JSON, artifacts JSON, requested_at, started_at, ended_at)`, 색인 `sp_work_turns_task (task_id, id)`
- **스키마 위치**: `session_work.go` `workSchemaLive`. Go 모양은 `workTask`·`workTurn`, control plane 모양은 `control-plane/internal/session/work.go` `WorkTask`·`WorkTurn`
- **소유 도메인**: 매니저 작업 체계. 쓰는 길은 셋이다.
  - 모니터 레인(또는 레인 하나인 매니저)의 도구
  - [직접 진행](manager-work-system/glossary.md#직접-진행-direct-hold) 중인 부모 레인
  - 검토 답변 경로 — 턴 추가와 `review → planned`
- **담는 것**: 합의된 두 개체만. 부모의 부기는 이 열들에 넣지 않는다
- **지켜야 할 조건**:
  - `status`는 `planned`·`running`·`review`·`completed`·`cancelled`·`unknown` 중 하나로 쓰인다. 옛 행에는 퇴역한 `blocked`처럼 이 이미지가 모르는 값이 남아 있을 수 있고, 읽을 때 `unknown`으로 투영한다. 표시된 상태를 그대로 다시 쓰는 갱신은 그 바이트를 지킨다.
  - `version`은 작업 상태가 바뀔 때만 오른다. 턴이 추가되면 `updated_at`만 움직인다(`touchWorkTask`).
  - 턴 id는 DB 전체에서 증가하므로, id 순서가 곧 일어난 순서다.
  - 끝난 턴의 원문 필드 넷(`request`·`instruction`·`response`·`explanation`)은 고치지 않는다.
  - `response`, 배정 턴의 `session_seq`·`ended_at`, 부모가 답한 요청을 닫는 `ended_at`은 [수거](manager-work-system/glossary.md#수거-collection)만 쓴다(AC-N18).
  - 상태는 쓰는 쪽이 version CAS 아래 쓴 값이다. 옮기는 순서는 모니터의 규약이고, 서버는 검토를 떠나는 길(사람의 요청)과 열린 검토 기록만 지킨다.
  - 검토 중인 작업에는 턴을 더할 수 없다(`sp_work_review_refuses_turn`). 열린 질문과 선택지는 사람이 제출하기 전까지 바꿀 수 없다(`sp_work_review_preserves_offer`).
- **보존·삭제**: `task_delete`(`session_work_tasks.go` `deleteWorkTask`)가 지우는 것과 남기는 것은 다음과 같다.
  - 지우는 것: 작업 행, 턴, 완료 판정, 턴 카운터. id는 `sp_work_retired`로 영구 은퇴시킨다.
  - 남기는 것: 기장, 턴 옆 부기(claim·발송·출처·결정), 직접 진행 이력, 쓰기 응답. 남은 부기는 지워진 턴 id를 가리키지만, 턴 id는 다시 쓰이지 않으므로 충돌하지 않는다.

### 전이 의도 (퇴역)

- **테이블**: 버전 4·5 슬롯에만 있던 `sp_work_transition_intent (task_id, from_status, to_status, to_version, event, evidence, recorded_at)`와 트리거 `sp_work_tasks_insert_is_planned`·`sp_work_tasks_status_needs_an_event`. AC-N15가 상태 이동마다 사건 이름과 증거 한 줄을 남기고, 의도 행이 없는 상태 변경을 트리거로 막던 장치다
- **지금**: 2026-12-12에 걷어냈다. 이 이미지는 쓰지 않고, 버전 4·5 슬롯을 처음 열 때 트리거 둘과 테이블을(행째) 지우고 버전 6으로 올린다(`session_work.go` `workTransitionFenceDrops`). 같은 트랜잭션이라 트리거만 남고 테이블이 없는 슬롯은 생기지 않는다

### 쓰기 응답과 은퇴 id

- **테이블**: `sp_work_write_replies (id, fingerprint, response)`, `sp_work_retired (id)`
- **스키마 위치**: `session_work.go` `replayWorkWrite`, `storeWorkWriteReply`
- **소유 도메인**: 매니저 작업 체계
- **담는 것**:
  - 쓰기 도구의 `request_id`별 첫 응답과 인자 지문 — [매니저 작업 DB 쓰기 멱등성](manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)이 다시 온 요청에 돌려주는 답
  - 지운 작업 id
- **지켜야 할 조건**: `request_id`는 DB 전체에서 유일하다. 같은 id·같은 인자로 다시 부르면, 그 뒤에 작업이 바뀌었거나 지워졌어도 처음 응답을 돌려준다.
- **보존·삭제**: TTL이 없다. 슬롯의 저장 예산을 함께 쓰므로 레코드를 작게 유지해야 한다(`docs/manager-work-system-contract.md`)
- **옛 이름**: 2026-12-13(버전 10) 전에는 `sp_work_receipts`(멱등 영수증)였고 파드 회수 기록도 같은 표에 있었다

### 파드 회수 기록

- **테이블**: `sp_work_reclaim_claims (uid, fingerprint, outcome)`
- **스키마 위치**: `monitor_reclaim.go` `workReclaimClaimDDL`, `managerWorkDB.reclaimStoredWorker`
- **소유 도메인**: 매니저 작업 체계
- **담는 것**: 모니터가 회수를 요청한 작업자 파드 UID마다 좌표 지문과 결과. 네트워크 호출 전에 `pending`으로 쓰고, 끝나면 결과로 바꾸고, 지우기 전에 거절되면 지운다
- **지켜야 할 조건**: 같은 UID를 다른 좌표로 부르면 거절한다. `pending`이 남은 UID는 보통 회차가 다시 부르지 않는다
- **옛 모양**: 버전 10 전에는 `sp_work_receipts`에 `monitor-pod/<UID>` 키로 있었다. 버전 2~9 슬롯은 열 때 키에서 접두를 떼어 이 표로 옮긴다

### 턴 부기

- **테이블**:
  - `sp_work_task_guard (task_id, turn_version, book_version)` — 턴·기장 쓰기의 CAS 카운터(`session_work_guard.go`)
  - `sp_work_turn_claim (turn_id, claim_token, claimed_at)` — 턴을 잡은 쪽의 토큰(`session_work_turns.go`)
  - `sp_work_turn_admin (turn_id, operation_key, operation_target, dispatch_state, dispatched_at, ticket, worker_ended_at, turn_key)`, 부분 유니크 색인 `sp_work_turn_admin_ticket (operation_target, ticket) WHERE ticket IS NOT NULL` — 발송 기록과 수거한 작업자 접수 번호·끝 시각(버전 8), `turn_send`가 작업자에게 쓴 키(버전을 올리지 않고 더한 열)
  - `sp_work_turn_origin (turn_id, origin, source_id, author)`, 유니크 `(origin, source_id)` — 턴의 출처. `review_answer`는 검토 답변, `app_request`는 2026-12-12(스키마 버전 7) 전 같은 경로가 저장한 턴(검토 답변이 아닌 말도 섞여 있어 고쳐 쓰지 않는다), `user_request`는 옛 원장 요청에서 온 턴이다. 출처 행이 없으면 세션이 쓴 턴이다
  - `sp_work_review_answer_decision (turn_id, choice_turn_id, choice_index, action, target, recorded_at)` — 사람이 고른 선택지가 뜻하는 결정. 스키마 버전 7 전 이름은 `sp_work_request_decision`
- **소유 도메인**: 매니저 작업 체계
- **지켜야 할 조건**:
  - 토큰·키·발송 상태는 어떤 읽기 보기에도 나가지 않는다.
  - 결정 행은 `action`이 선언된 선택지를 골랐을 때만 생긴다. 자유 입력이나 `action` 없는 선택지는 아무것도 결정하지 않는다.
  - 출처의 유니크 키 덕분에 검토 답변 경로의 재시도가 두 번째 턴이 되지 않는다.

### 부모 기장

- **테이블**: `sp_work_task_book (task_id, stage, owner, sessions JSON, details JSON)`, `sp_work_task_origin (task_id, origin)`, `sp_work_task_title_original (task_id, title, recorded_at)`
- **스키마 위치**: `session_work_parent.go` `readWorkLegacy`, `putWorkLegacy`. 키 상수는 `session_work_review.go`(`review`, `review_history`)와 `session_work_cancel.go`(`cancelled`, `cancellation`)
- **소유 도메인**: 매니저 작업 체계
- **담는 것**:
  - 합의된 작업에 없는 부모의 부기: 승인 범위, 보존 상태, 세션 관계(`workBookSession`: `id`, `ownership`, `purpose`, `nextOffset`, `seq`, `end_seq`, `cleanup`, `reason`, `next_action`).
  - `details`에서 코드가 읽는 키:
    - 열린 검토 `review`와 그 이력 `review_history`
    - 취소 진술 `cancelled`·`cancellation`
    - 완료 여부 `criteria_met`·`remaining`(완료 판정을 쓸 때 함께 요구된다)
    - 회차 비수락 증거 `round_nonacceptance`
    - 옛 슬롯의 `direct_execution`·`lifecycle.*`
  - `sp_work_task_origin`은 옛 원장에서 옮겨 온 작업을 `ledger`로 표시한다. 보기의 `migrated`가 이 값을 읽는다.
- **지켜야 할 조건**:
  - 기장은 64KiB, 세션 관계는 64개까지다.
  - JSON으로 읽을 수 없는 `details`는 그대로 두고, 그 위에 쓰는 것을 거절한다.
  - 기장 쓰기는 작업 `version`을 움직이지 않는다.
  - 녹취·자격 증명·로그인 코드를 넣지 않는다.

### 수거와 완료 판정

- **테이블**:
  - 돌아온 결과는 따로 두지 않는다 — 작업자의 final은 `sp_work_turns.response`, 수락 seq는 `session_seq`, 부모의 직접 답은 `explanation`, 끝 시각은 `ended_at`에 있다
  - `sp_work_turn_admin`의 `ticket`(수거한 작업자 [접수 번호](glossary.md#접수-번호-turn-ticket))·`worker_ended_at`(작업자의 끝 시각) — [턴 부기](#턴-부기)의 발송 기록에 붙는다
  - `sp_work_completion_verdict (task_id, result_turn_id, criteria, evidence)` — 모니터의 마지막 [완료 판정](manager-work-system/glossary.md#완료-판정-completion-verdict), 작업마다 한 행
- **스키마 위치**: `session_work.go` `workSchemaLive` · `session_work_completion.go` `workCompletionVerdictDDL`, `recordCompletionVerdict`, `requireCompletionVerdict` · `session_work_collect.go` `recordWorkerResult`·`recordParentReply`·`closeStoredResult`, 옮기기 `collapseWorkObservation`
- **소유 도메인**: 매니저 작업 체계. 결과는 사이드카가 같은 파드 에이전트의 `/turn`에서 읽어 `turn_collect`(모니터 레인 배정은 `lane_answer`)로 쓴다(`session_work_collect.go`). 모델은 이 칸을 쓰지 못한다
- **담는 것**: 턴의 결과가 그 배정의 작업자(또는 그 요청에 묶인 부모 답)에게서 왔다는 것, 그리고 그 결과에 대한 마지막 판정
- **지켜야 할 조건**:
  - 수거는 다른 접수 번호·seq·final·끝 시각을 덮어쓰지 않는다. 다른 키로 다시 발송하면 `ticket`·`worker_ended_at`·`turn_key`가 비워지고, 접수 번호가 있으면 `observed=not_accepted` 재발송은 거절된다.
  - `sp_work_delivery`의 유형별 요구와 항목별 출처, 작업·턴·기장 버전을 두 완료 경로에서 다시 확인한다.
  - 완료 판정의 기준은 쓸 때 작업의 `completion_criteria`와 같아야 한다. 기준을 복사해 두지 않으므로, 결과를 받은 뒤 기준을 고치면 고친 기준으로 판정한다.
  - `completed`로 들어가는 쓰기(`task_put`·`task_review_complete`)는 판정 행이 있고 그 기준이 쓰기 뒤 작업의 기준과 같아야 한다(AC-N19).
- **보존·삭제**: 완료 판정은 `task_delete`가 함께 지우고, 기장이 남은 일을 말하거나 판정한 결과 턴이 다시 열리거나 반납되면 지운다. 버전 7까지의 관측 묶음(`sp_work_observed_turn`·`sp_work_result_check`·`sp_work_check_source`·`sp_work_result_offer`·`sp_work_decided_result`·`sp_work_decided_basis`·`sp_work_completed_result`, 트리거 `sp_work_capture_result_criteria`)은 버전 8로 오를 때 옮기고 지운다

### 채팅에서 받은 검토 답변

- **테이블**: `sp_work_chat_answer (turn_id, task_id, review_turn_id, question, choice_index, choice_label, choice_text, decided, context, message_at, attachments)`, 기본 키 `turn_id`
- **스키마 위치**: `session_work_chat_answer.go` `workChatAnswerDDL`
- **소유 도메인**: 매니저 작업 체계. `task_review_answer`가 답변 턴과 같은 트랜잭션에서만 쓴다
- **담는 것**: 부모 채팅에서 온 답이 어느 질문의 답이고 어느 선택지를 가리켰는지, 부모가 덧붙인 맥락. 사람의 말은 여기 없고 턴의 `request`에 있다
- **지켜야 할 조건**: `decided`가 거짓이면 선택지는 참고일 뿐 결정이 아니다. 스키마 버전을 올리지 않고 덧붙인 테이블이다.
- **보존·삭제**: 지우는 코드가 없다

### 세션 정리

- **테이블**: `sp_work_session_cleanup (task_id, session_id, state, …)` — 끝난 작업과 그 세션의 쌍마다 정리 결정 하나
- **스키마 위치**: `session_work_session_cleanup.go` `workSessionCleanupDDL`
- **소유 도메인**: 매니저 작업 체계. 쓰는 것은 모니터 레인의 `session_cleanup_delete`·`session_cleanup_retain` 과, 요청한 삭제를 목록에서 확인하는 `session_cleanup_list`
- **담는 것**: 유지하는 이유와 다시 볼 때, 삭제의 보존 근거·실패 횟수·확인한 때
- **지켜야 할 조건**:
  - 행이 없는 것은 「대기」다. 대기는 끝난 작업과 세션 목록에서 읽어 낸다(`workSessionRelationsSQL`).
  - `done` 은 삭제를 요청했고 세션 목록에 없을 때만 쓴다. 목록은 부르는 테넌트의 세션만 보여 준다.

### 부모 확인 요청

- **테이블**: `sp_work_parent_check (id, task_id, turn_id, items, context, basis, state, results, conclusion, next_action, reason, requested_at, answered_at, closed_at, notify_lane, notify_attempt, notify_ignored, notify_receipt, notify_after)`, 기본 키 `id`, 부분 유니크 색인 `sp_work_parent_check_outstanding (task_id) WHERE state IN ('requested','answered')`
- **스키마 위치**: `session_work_parent_check.go` `workParentCheckDDL`
- **소유 도메인**: 매니저 작업 체계. 내용은 `parent_check_*` 도구가, `notify_*`는 전달 루프(`parentCheckCycle`)가 쓴다
- **담는 것**: 모니터가 부모 채팅에 물은 항목, 부모가 돌려준 근거와 한계, 모니터가 내린 판단과 다음 행동
- **지켜야 할 조건**: 사람의 답이 아니다 — 턴의 출처나 검토를 읽는 코드가 이 표를 보지 않는다. 스키마 버전을 올리지 않고 덧붙인 테이블이다.
- **보존·삭제**: 지우는 코드가 없다. 작업이 지워지면 끝나지 않은 행은 `withdrawn`이 된다

### 직접 진행

- **테이블**: `sp_work_direct (task_id, generation, selection_id, holder_lane, holder_incarnation, basis, version, state, opened_at, released_at, release_reason, release_next_action)`, 기본 키 `(task_id, generation)`, 부분 유니크 색인 `sp_work_direct_one_held (state) WHERE state='held'`
- **스키마 위치**: `session_work_direct.go` `workDirectDDL`
- **소유 도메인**: 매니저 작업 체계. 부모 레인의 `task_direct_claim`·`release`만 쓴다
- **담는 것**: 작업마다 누가 언제부터 언제까지 쥐었고 왜 놓았는지를 세대별로 담는다
- **지켜야 할 조건**: `held`는 슬롯 전체에서 하나뿐이다. 놓아도 행은 남고, 다음 claim은 세대를 올려 새 행을 덧붙인다.
- **보존·삭제**: 지우는 코드가 없다

### 모니터 회차

- **테이블**:
  - 없어짐: `sp_work_monitor`. 2026-12-17 스키마 버전 13부터 이 이미지는 모니터 자신에 대한 행을 두지 않는다. 버전 2~12 슬롯은 열릴 때 이 표를 지운다(`session_work.go` `workMonitorRowDrop`). 옮기는 값은 없다
  - 접근하지 않음: `sp_work_round_item`과 `sp_work_round`, 그리고 그 전용 색인. 2026-12-14부터 이 이미지는 **만들지도 읽지도 쓰지도 않는다.** 남아 있는 슬롯은 행째 보존한다
  - 물리 제거 대상은 **`sp_work_round_item`과 그 전용 색인뿐**이다(`sp_work_round_order`, 정산 시절의 `_pending`·`_waiting`·`_history`). 헤더 `sp_work_round`는 스키마·행·값을 보존한다. 제거는 그 슬롯의 검증된 일관 백업을 요구하는, 운영자가 손으로 부르는 별도 경로다(`session_work_round_retire.go`, `session_work_round_maintenance.go`)
  - `sp_work_round_effect (task, turn, action, target, operation_key)` — 옛 이미지의 회차가 예약한 바깥 행동. 이 이미지는 새로 쓰지 않는다. `task_get`·`task_book_get`의 `action_intents`로 보인다
  - `sp_work_round_permit` — 그 키를 발급할 때의 모니터·작업·기장 버전과, 실제로 묶인 턴(`linked_turn`)
  - `sp_work_round_retry (operation_key, proof_id, book_version)` — 비수락 증거를 한 번만 쓰게 하는 기록
  - `sp_work_round_scope (id=1, scope)` — 옛 이미지가 실행 키에 섞던 슬롯별 난수. 읽지도 쓰지도 않는다
- **스키마 위치**: `session_work_round.go` `workRoundDDL`
- **소유 도메인**: 매니저 작업 체계 (모니터 레인)
- **지켜야 할 조건**:
  - 회차는 자기 행을 남기지 않는다. 작업·턴·검토 선택지를 만들지 않고, 순회는 아무것도 쓰지 않는다.
  - 남는 것은 예약 원장뿐이다(`_effect`의 실행 키, `_permit`의 발급 당시 권한, `_retry`의 비수락 증거). 중단 지점을 남기는 체크포인트는 없다.
- **보존·삭제**: 예약 원장을 지우는 코드는 없다

### 현재 스키마 (스키마 버전 11)

이 이미지의 `migrateWork`로 빈 파일에 새 매니저 작업 DB를 만들고 `sqlite_master`에서 뽑은 것이다. `sp_work_` 접두의 테이블 21개, 인덱스 4개, 트리거 2개로, 아래 세 표의 행 수와 같다(2026-12-14 실측 — 같은 날 회차 명단 `sp_work_round_item`·`sp_work_round`과 전용 색인이 빠져 23/5에서 줄었다. 남은 슬롯은 그 표를 아직 들고 있지만 이 이미지는 닿지 않는다). 원문 DDL은 [스키마 위치](#매니저-작업-db-sqlite)의 상수들에 있다. 트리거 본문은 처음 만들어질 때의 텍스트로 DB에 남는다. 그 뒤 2026-12-17 버전 13에서 `sp_work_monitor`가 빠졌고 아래 표에서도 뺐다.

표기: 컬럼 타입은 모두 `TEXT` 또는 `INTEGER`다. `!`는 `NOT NULL`, `='[]'`는 기본값이다. JSON 필드(`choices`, `artifacts`, `sessions`, `details`, `evidence` 등)도 `TEXT`로 저장된다. 연결이 `foreign_keys(1)`이라 아래 외래 키는 실제로 검사된다.

#### 테이블

| 테이블 | 묶음 | 기본 키 | 컬럼 | 그 밖의 제약 |
|---|---|---|---|---|
| `sp_work_meta` | [스키마 버전](#스키마-버전) | — | `version INTEGER!` | — |
| `sp_work_tasks` | [작업과 턴](#작업과-턴) | id | `id TEXT`, `session_id TEXT`, `title TEXT!`, `description TEXT`, `completion_criteria TEXT`, `status TEXT!`, `version INTEGER!`, `created_at TEXT`, `updated_at TEXT` | — |
| `sp_work_turns` | [작업과 턴](#작업과-턴) | id (AUTOINCREMENT) | `id INTEGER`, `task_id TEXT!`, `session_seq INTEGER`, `request TEXT`, `instruction TEXT`, `response TEXT`, `explanation TEXT`, `question TEXT`, `choices TEXT! ='[]'`, `artifacts TEXT! ='[]'`, `requested_at TEXT!`, `started_at TEXT`, `ended_at TEXT` | task_id → sp_work_tasks.id |
| `sp_work_write_replies` | [쓰기 응답](#쓰기-응답과-은퇴-id) | id | `id TEXT`, `fingerprint TEXT!`, `response TEXT!` | — |
| `sp_work_reclaim_claims` | [파드 회수 기록](#파드-회수-기록) | uid | `uid TEXT`, `fingerprint TEXT!`, `outcome TEXT!` | — |
| `sp_work_retired` | [쓰기 응답](#쓰기-응답과-은퇴-id) | id | `id TEXT` | — |
| `sp_work_task_guard` | [턴 부기](#턴-부기) | task_id | `task_id TEXT`, `turn_version INTEGER!`, `book_version INTEGER!` | — |
| `sp_work_turn_claim` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `claim_token TEXT!`, `claimed_at TEXT!` | — |
| `sp_work_turn_admin` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `operation_key TEXT!`, `operation_target TEXT!`, `dispatch_state TEXT!`, `dispatched_at TEXT!`, `ticket TEXT`, `worker_ended_at TEXT`, `turn_key TEXT` | 부분 유니크 인덱스 `sp_work_turn_admin_ticket` |
| `sp_work_turn_origin` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `origin TEXT!`, `source_id TEXT!`, `author TEXT!` | 유니크 인덱스 `sp_work_turn_origin_source` |
| `sp_work_review_answer_decision` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `choice_turn_id INTEGER!`, `choice_index INTEGER!`, `action TEXT!`, `target TEXT`, `recorded_at TEXT!` | — |
| `sp_work_task_book` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `stage TEXT!`, `owner TEXT!`, `sessions TEXT!`, `details TEXT!` | — |
| `sp_work_task_origin` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `origin TEXT!` | — |
| `sp_work_task_title_original` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `title TEXT!`, `recorded_at TEXT!` | — |
| `sp_work_delivery` | [수거와 완료 판정](#수거와-완료-판정) | task_id | `task_id TEXT`, `plan TEXT!`, `original_request TEXT!`, `assessment TEXT`, `task_version INTEGER`, `turn_version INTEGER`, `book_version INTEGER` |
| `sp_work_completion_verdict` | [수거와 완료 판정](#수거와-완료-판정) | task_id | `task_id TEXT`, `result_turn_id INTEGER!`, `criteria TEXT!`, `evidence TEXT!` | — |
| `sp_work_chat_answer` | [채팅에서 받은 검토 답변](#채팅에서-받은-검토-답변) | turn_id | `turn_id INTEGER`, `task_id TEXT!`, `review_turn_id INTEGER!`, `question TEXT!`, `choice_index INTEGER`, `choice_label TEXT`, `choice_text TEXT`, `decided INTEGER!`, `context TEXT!`, `message_at TEXT!`, `attachments INTEGER!` | — |
| `sp_work_session_cleanup` | [세션 정리](#세션-정리) | task_id, session_id | `task_id TEXT!`, `session_id TEXT!`, `state TEXT!`, `reason TEXT!`, `recheck_when TEXT!`, `recheck_at TEXT`, `evidence TEXT!`, `failed_attempts INTEGER!`, `last_error TEXT!`, `delete_issued_at TEXT`, `deleted_at TEXT`, `updated_at TEXT!` | — |
| `sp_work_parent_check` | [부모 확인 요청](#부모-확인-요청) | id | `id INTEGER`, `task_id TEXT!`, `turn_id INTEGER!`, `items TEXT!`, `context TEXT!`, `basis TEXT!`, `state TEXT!`, `results TEXT!`, `conclusion TEXT!`, `next_action TEXT!`, `reason TEXT!`, `requested_at TEXT!`, `answered_at TEXT`, `closed_at TEXT`, `notify_lane TEXT!`, `notify_attempt INTEGER!`, `notify_ignored INTEGER!`, `notify_receipt TEXT!`, `notify_after INTEGER!` | — |
| `sp_work_direct` | [직접 진행](#직접-진행) | task_id, generation | `task_id TEXT!`, `generation INTEGER!`, `selection_id TEXT!`, `holder_lane TEXT!`, `holder_incarnation TEXT!`, `basis TEXT!`, `version INTEGER!`, `state TEXT!`, `opened_at TEXT!`, `released_at TEXT`, `release_reason TEXT`, `release_next_action TEXT` | — |
| `sp_work_round_effect` | [모니터 회차](#모니터-회차) | task, turn, action | `task TEXT!`, `turn INTEGER!`, `action TEXT!`, `target TEXT!`, `operation_key TEXT!` | — |
| `sp_work_round_permit` | [모니터 회차](#모니터-회차) | operation_key | `operation_key TEXT`, `monitor TEXT!`, `generation INTEGER!`, `run TEXT!`, `monitor_version INTEGER!`, `task_version INTEGER!`, `book_version INTEGER!`, `linked_turn INTEGER` | — |
| `sp_work_round_retry` | [모니터 회차](#모니터-회차) | operation_key, proof_id | `operation_key TEXT!`, `proof_id TEXT!`, `book_version INTEGER!` | — |
| `sp_work_round_scope` | [모니터 회차](#모니터-회차) | id | `id INTEGER`, `scope TEXT!` | CHECK(id=1) |

외래 키는 하나뿐이다(턴 → 작업). 나머지 부기 테이블은 `task_id`·`turn_id`를 값으로만 들고 있고, 함께 지우는 일은 코드(`deleteWorkTask`)가 맡는다.

#### 인덱스

| 인덱스 | 테이블 | 컬럼 | 종류 |
|---|---|---|---|
| `sp_work_turns_task` | `sp_work_turns` | task_id, id | 일반 |
| `sp_work_turn_origin_source` | `sp_work_turn_origin` | origin, source_id | 유니크 |
| `sp_work_direct_one_held` | `sp_work_direct` | state | 유니크, `WHERE state='held'` |
| `sp_work_parent_check_outstanding` | `sp_work_parent_check` | task_id | 유니크, `WHERE state IN ('requested','answered')` |
| `sp_work_turn_admin_ticket` | `sp_work_turn_admin` | operation_target, ticket | 유니크, `WHERE ticket IS NOT NULL` |

#### 트리거

| 트리거 | 시점 | 막는 조건 | ABORT 메시지 |
|---|---|---|---|
| `sp_work_review_refuses_turn` | BEFORE INSERT ON `sp_work_turns` | 작업이 `review`다. 2026-12-12 전 이미지가 만든 슬롯의 트리거는 `blocked` 행도 막는다(기장에 [기술적 대기](manager-work-system/retired-terms.md#기술적-대기-technical-wait)가 적힌 행은 빼 준다) | review requires official request submission |
| `sp_work_review_preserves_offer` | BEFORE UPDATE OF question, choices ON `sp_work_turns` | 검토 중(`review`)인 작업의 열린 질문 턴에서 질문이나 선택지를 바꾸려 한다. 그 선택지에 결정이 이미 있거나 뒤에 검토 답변 턴이 붙었으면 허용 | preserve the outstanding review question and choices |

## 레포 접근 DB (SQLite)

`allowlist`·`access_requests` 테이블.

- **저장소**: SQLite 파일 하나, 운영 환경에서는 네트워크 파일 시스템 위 (`control-plane/internal/repoaccess/store.go` `Open`)
- **스키마 위치**: `control-plane/internal/repoaccess/store.go`
- **소유 도메인**: 승인 게이트·세션 MCP
- **담는 것**: 비공개 레포 [허용 목록](glossary.md#허용-목록-allowlist)과 대기 중인 [접근 요청](glossary.md#접근-요청-access-request)
- **지켜야 할 조건**: control plane 레플리카 하나만 이 파일을 연다. AC-C1(여러 레플리카가 공유하는 상태)의 예외이며, 그래서 배포가 레플리카를 하나로 고정한다(AC-H1, `store.go` 주석). journal mode는 기본(rollback)으로 둔다

## 스케줄·레인 인계·승인 알림 (메모리)

- **저장소**: 프로세스 메모리
  - 스케줄: `data-plane/cmd/agent/scheduler.go`의 `schedules` 맵(사이드카)
  - 레인 인계 기억: `session_work_lane.go` `monitorLaneClient`의 `request_id` → 접수 번호 표(사이드카, 최대 256개)
  - 승인 알림: `session_mcp_notices.go`의 순번 피드
- **소유 도메인**: 스케줄과 레인 인계는 매니저 작업 체계, 승인 알림은 승인 게이트·세션 MCP
- **지켜야 할 조건**:
  - 알림이 메모리에만 있는 이유는 `docs/doc-tracker`의 AC-F3·F5 항목에 있다.
  - 인계 기억이 메모리에만 있는 이유는 접수 번호가 그것을 발급한 레인 실행 안에서만 뜻이 있기 때문이다(`laneAskIdempotencyKept` 주석).
- **보존·삭제**:
  - 스케줄은 사이드카가 재시작하거나 파드가 새로 뜨면(동결·복원·삭제) 사라진다. 레인만 재시작하면 남고, 그때 돌던 회차만 잃는다(`scheduler.go` 파일 주석, 도구 설명의 `schedulerVolatileNote`).
  - 인계 기억은 사이드카가 재시작하면 사라진다. 그 뒤 같은 `request_id`로 `lane_ask`를 부르면 새 턴이 열린다.

## 플랫폼 설정 (ConfigMap·Secret)

- **저장소**: Kubernetes ConfigMap·Secret — `claude-code-config`, `claude-code-credentials`, `codex-config`, `codex-credentials`, `codex-task-config`, `codex-task-credentials`, `minimax-code-config`, `minimax-code-credentials`, `session-platform-tenants`, 체크포인트 S3 설정, 그리고 운영자가 만드는 불변 `monitor-reclaim-<pod UID>`
- **스키마 위치**: `deploy/base/*.example.yaml`
- **소유 도메인**: 없음 — 운영자·배포(Flux)가 쓴다
- **읽는 도메인**: 세션 수명주기 (파드에 투영), 진입점·테넌시 (`SESSION_PLATFORM_TENANTS`, `monitor-reclaim-*`)
- **지켜야 할 조건**: 자격 증명 키는 사이드카 컨테이너에만 투영한다. 실제 허가 데이터는 레포에 두지 않는다(README)
