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
- **보존·삭제**: 체크포인트 저장소의 보존 정책을 따른다. 세션 DELETE는 지금 객체를 물리적으로 지우지 않는다(README)

## 세션 매니페스트 (S3)

객체 키 `manifests/<id>.json`.

- **저장소**: 위와 같은 버킷·접두어
- **스키마 위치**: `control-plane/internal/session/manifest.go` `Manifest`(`ManifestVersion`), 읽기·쓰기 `adapter/checkpointstore/manifest.go` `PutManifest`, `GetManifest`
- **소유 도메인**: 세션 수명주기 (`SessionManifests` 포트 뒤에서 쓰고 `Recover`가 읽는다)
- **담는 것**: 세션이 사라진 뒤에도 남는 세션 레코드와 최신 스냅샷 아카이브의 참조(AC-B4). `POST /api/v1/sessions/{id}/recover`가 이것으로 세션을 되살린다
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
- **스키마 위치**: `session_work.go` `workSchemaLive`. 기본 테이블에 다음 DDL을 더한 것이다 — `workRoundDDL`(`session_work_round.go`), `workTransitionIntentDDL`(`session_work_transitions.go`), `workObservationDDL`(`session_work_terminal.go`), `workCompletionDDL`(`session_work_completion.go`), `workReviewDecisionDDL`(`session_work_open_decision.go`), `workDirectDDL`(`session_work_direct.go`)
- **소유 도메인**: 매니저 작업 체계. 파일을 여는 것은 사이드카 프로세스뿐이고, 워크로드 컨테이너는 마운트하지 않는다
- **읽는 도메인**: 워크로드 실행은 [db MCP](interfaces/work.md#db-mcp)로만, 세션 수명주기·진입점은 [작업 기록 조회·요청 API](interfaces/work.md#작업-기록-조회요청-api)로만 닿는다
- **담는 것**: 채팅 슬롯의 [작업 기록](glossary.md#작업-기록-work-records)(task·turn)과 그 옆의 부기 — 전이 의도, 멱등 영수증, 턴 claim·발송 기록, [부모 기장](glossary.md#부모-기장-task-book), 결과 관측, [직접 진행](glossary.md#직접-진행-direct-hold), [모니터 루프](glossary.md#모니터-루프-monitor-row), [모니터 회차](glossary.md#모니터-회차-monitor-round), [깨우기](glossary.md#깨우기-request-wake) 의도
- **지켜야 할 조건**:
  - DB는 세션이 아니라 **슬롯**의 것이다. 채팅 세션을 지우고 다시 만들어도 같은 슬롯에 앉으면 같은 DB를 이어 쓴다(AC-N6).
  - 밖으로 나가는 개체는 task와 turn 둘뿐이다(AC-N9).
  - 모든 접근은 [스키마 게이트](glossary.md#스키마-게이트-schema-gate)를 먼저 지난다.
  - 다른 프로세스의 SQLite 쓰기는 지원하지 않는다. 원시 SQL로 쓰더라도 상태 변경은 트리거가 막는다.
- **보존·삭제**:
  - DB는 세션 아카이브 밖에 있다. 재시작·복원·재생성 때는 스냅샷이 아니라 같은 PVC 경로를 다시 연다.
  - 세션을 명시적으로 삭제하면 슬롯은 풀리지만 `db/`는 다음 세션을 위해 남는다. 데이터를 지우는 것은 운영자의 일이다(`docs/manager-work-system-contract.md` §Storage).
  - PVC를 잃거나 다른 슬롯으로 옮기는 경우는 다루지 않는다.
  - 멱등 영수증과 은퇴 id에는 TTL이 없고, 지우는 코드도 없다.

### 스키마 버전

- **테이블**: `sp_work_meta (version)` — 행 하나
- **코드 위치**: `session_work.go` `migrateWork`, `endWorkTransitionRecords`, 상수 `workSchemaVersion*`
- **판정**: 모든 도구 호출과 보기가 같은 트랜잭션 안에서 먼저 판정한다. 버전을 올리는 단계도 호출자의 트랜잭션에 실리므로, 중간에 죽으면 옛 모양이나 새 모양 중 하나만 남는다.

| 버전 | 뜻 | 이 이미지의 처리 |
|---|---|---|
| (`sp_ledger_*` 테이블이 하나라도 있음) | 옛 원장을 옮기지 않은 슬롯 | `schema_version`으로 거절하고 아무것도 바꾸지 않는다. `work_retire`가 있는 옛 이미지로 옮긴 뒤 배포하라고 안내한다 |
| (`sp_work_*` 없음) | 새 슬롯 | 전체 스키마를 만들고 5로 시작한다 |
| 1 (원장 없음) | 옛 이미지가 옮기다 멈춘 슬롯 | 거절 |
| 2 | 원장 은퇴 | 전환 기록 테이블(`sp_work_migration`, `sp_work_retirement`, `sp_work_task_legacy`, `sp_work_turn_legacy`)을 지우고 `sp_work_meta`를 다시 만들어 3으로 |
| 3, 4 | 전이 펜스 이전, 펜스만 있음(#291) | 빠진 테이블·트리거를 만들고 5로 |
| 5 | 현재 — 검토 보존 트리거 포함(#294) | 열 때마다 `CREATE ... IF NOT EXISTS`로 새로 더해진 테이블만 보충 |
| 그 밖 | 모르는 버전 | 거절. 버전을 내리지 않는다 |

- **지켜야 할 조건**: 직접 진행 테이블(`sp_work_direct`)은 버전을 올리지 않고 덧붙였다. 이 테이블을 모르는 이미지는 그냥 무시하고, 부모 레인에 쓰기 권한을 주지 않는 쪽으로 닫힌다.

### 작업과 턴

- **테이블**:
  - `sp_work_tasks (id, session_id, title, description, completion_criteria, status, version, created_at, updated_at)`
  - `sp_work_turns (id AUTOINCREMENT, task_id → sp_work_tasks, session_seq, request, instruction, response, explanation, question, choices JSON, artifacts JSON, requested_at, started_at, ended_at)`, 색인 `sp_work_turns_task (task_id, id)`
- **스키마 위치**: `session_work.go` `workSchemaLive`. Go 모양은 `workTask`·`workTurn`, control plane 모양은 `control-plane/internal/session/work.go` `WorkTask`·`WorkTurn`
- **소유 도메인**: 매니저 작업 체계. 쓰는 길은 셋이다.
  - 모니터 레인(또는 레인 하나인 매니저)의 도구
  - [직접 진행](glossary.md#직접-진행-direct-hold) 중인 부모 레인
  - 사람 요청 경로 — 턴 추가와 `review → planned`
- **담는 것**: 합의된 두 개체만. 부모의 부기는 이 열들에 넣지 않는다
- **지켜야 할 조건**:
  - `status`는 `planned`·`running`·`review`·`completed`·`cancelled` 중 하나다. 옛 행에는 `blocked`가 남아 있을 수 있고, 읽을 때 해석한다.
  - `version`은 작업 상태가 바뀔 때만 오른다. 턴이 추가되면 `updated_at`만 움직인다(`touchWorkTask`).
  - 턴 id는 DB 전체에서 증가하므로, id 순서가 곧 일어난 순서다.
  - 끝난 턴의 원문 필드 넷(`request`·`instruction`·`response`·`explanation`)은 고치지 않는다.
  - 상태는 [전이 의도](#전이-의도) 없이 바뀌지 않는다.
  - 검토 중인 작업에는 턴을 더할 수 없다(`sp_work_review_refuses_turn`). 열린 질문과 선택지는 사람이 제출하기 전까지 바꿀 수 없다(`sp_work_review_preserves_offer`).
- **보존·삭제**: `task_delete`(`session_work_tasks.go` `deleteWorkTask`)가 지우는 것과 남기는 것은 다음과 같다.
  - 지우는 것: 작업 행, 턴, 결과 관측 묶음, 턴 카운터. id는 `sp_work_retired`로 영구 은퇴시킨다.
  - 남기는 것: 기장, 전이 의도, 턴 옆 부기(claim·발송·출처·결정·깨우기), 직접 진행 이력, 영수증. 남은 부기는 지워진 턴 id를 가리키지만, 턴 id는 다시 쓰이지 않으므로 충돌하지 않는다.

### 전이 의도

- **테이블**: `sp_work_transition_intent (task_id, from_status, to_status, to_version, event, evidence, recorded_at)`, 기본 키 `(task_id, to_version)`. 트리거 `sp_work_tasks_insert_is_planned`, `sp_work_tasks_status_needs_an_event`
- **스키마 위치**: `session_work_transitions.go` `workTransitionIntentDDL`, 쓰기 `recordWorkTransition`
- **소유 도메인**: 매니저 작업 체계. 상태를 바꾸는 쪽이 같은 트랜잭션 안에서 쓴다
- **담는 것**: 상태 이동 하나마다 사건 이름과 증거 한 줄
- **지켜야 할 조건**:
  - 삽입은 `planned`이고 맞는 의도 행이 있어야 한다.
  - 상태 `UPDATE`는 (작업, 새 버전, 옛 상태 → 새 상태)에 맞는 의도 행이 있어야 한다. 없으면 트리거가 `ABORT`한다.
  - 같은 버전에 의도가 둘 들어오면 기본 키 충돌로 경합이 드러난다.
  - 이 행은 주장된 사건의 기록이지, 사실의 증명이 아니다.
- **보존·삭제**: 버전 4로 올릴 때 빈 채로 시작했고 백필하지 않았다. 그래서 그 전의 이동은 기록이 없다. 지우는 코드가 없고, 이 표를 밖에서 읽는 도구도 없다(`workTransitionHistory`는 호출처가 없다)

### 멱등 영수증과 은퇴 id

- **테이블**: `sp_work_receipts (id, fingerprint, response)`, `sp_work_retired (id)`
- **스키마 위치**: `session_work.go` `workReceipt`, `storeWorkReceipt`
- **소유 도메인**: 매니저 작업 체계
- **담는 것**:
  - 쓰기 도구의 `request_id`별 첫 응답과 인자 지문
  - 모니터의 파드 회수 요청 `monitor-pod/<uid>` — 네트워크 호출 전에 `pending`으로 쓰고, 끝나면 결과로 바꾸고, 거절되면 지운다(`monitor_reclaim.go`)
  - 지운 작업 id
- **지켜야 할 조건**: `request_id`는 DB 전체에서 유일하다. 같은 id·같은 인자로 다시 부르면, 그 뒤에 작업이 바뀌었거나 지워졌어도 처음 응답을 돌려준다.
- **보존·삭제**: TTL이 없다. 슬롯의 저장 예산을 함께 쓰므로 레코드를 작게 유지해야 한다(`docs/manager-work-system-contract.md`)

### 턴 부기

- **테이블**:
  - `sp_work_task_guard (task_id, turn_version, book_version)` — 턴·기장 쓰기의 CAS 카운터(`session_work_guard.go`)
  - `sp_work_turn_claim (turn_id, claim_token, claimed_at)` — 턴을 잡은 쪽의 토큰(`session_work_turns.go`)
  - `sp_work_turn_admin (turn_id, operation_key, operation_target, dispatch_state, dispatched_at)` — 발송 기록
  - `sp_work_turn_origin (turn_id, origin, source_id, author)`, 유니크 `(origin, source_id)` — 턴의 출처. `app_request`는 요청 경로, `user_request`는 옛 원장 요청에서 온 턴이다. 출처 행이 없으면 세션이 쓴 턴이다
  - `sp_work_request_decision (turn_id, choice_turn_id, choice_index, action, target, recorded_at)` — 사람이 고른 선택지가 뜻하는 결정
- **소유 도메인**: 매니저 작업 체계
- **지켜야 할 조건**:
  - 토큰·키·발송 상태는 어떤 읽기 보기에도 나가지 않는다.
  - 결정 행은 `action`이 선언된 선택지를 골랐을 때만 생긴다. 자유 입력이나 `action` 없는 선택지는 아무것도 결정하지 않는다.
  - 출처의 유니크 키 덕분에 요청 경로의 재시도가 두 번째 턴이 되지 않는다.

### 부모 기장

- **테이블**: `sp_work_task_book (task_id, stage, owner, sessions JSON, details JSON)`, `sp_work_task_origin (task_id, origin)`, `sp_work_task_title_original (task_id, title, recorded_at)`
- **스키마 위치**: `session_work_parent.go` `readWorkLegacy`, `putWorkLegacy`. 키 상수는 `session_work_review.go`(`review`, `review_history`, `technical_wait`)와 `session_work_cancel.go`(`cancelled`, `cancellation`)
- **소유 도메인**: 매니저 작업 체계
- **담는 것**:
  - 합의된 작업에 없는 부모의 부기: 승인 범위, 보존 상태, 세션 관계(`workBookSession`: `id`, `ownership`, `purpose`, `nextOffset`, `seq`, `end_seq`, `cleanup`, `reason`, `next_action`).
  - `details`에서 코드가 읽는 키:
    - 열린 검토 `review`와 그 이력 `review_history`
    - 기술적 대기 `technical_wait {owner, due, retry}`
    - 취소 진술 `cancelled`·`cancellation`
    - 완료 판정 `criteria_met`·`remaining`
    - 회차 비수락 증거 `round_nonacceptance`
    - 옛 슬롯의 `direct_execution`·`lifecycle.*`
  - `sp_work_task_origin`은 옛 원장에서 옮겨 온 작업을 `ledger`로 표시한다. 보기의 `migrated`가 이 값을 읽는다.
- **지켜야 할 조건**:
  - 기장은 64KiB, 세션 관계는 64개까지다.
  - JSON으로 읽을 수 없는 `details`는 그대로 두고, 그 위에 쓰는 것을 거절한다.
  - 기장 쓰기는 작업 `version`을 움직이지 않는다.
  - 녹취·자격 증명·로그인 코드를 넣지 않는다.

### 결과 관측과 완료 확인

- **테이블**:
  - `sp_work_observed_turn` — 수거한 작업자 결과: 턴, 세션, 지시, claim 토큰, 발송 키·대상, 영수증(ticket), 접수 seq, 최종 답 원문, 끝 시각. 유니크 `(operation_target, ticket)`이고, 대상이 없는 직접 답은 `ticket`만으로 유니크
  - `sp_work_completed_result` — 완료 때의 결과 턴과 작업 버전
  - `sp_work_decided_result`·`sp_work_decided_basis` — 사람이 결정한 결과와 그때의 요청 문장·기준
  - `sp_work_result_offer` — 결과 턴에 내놓은 선택지와 기준
  - `sp_work_result_check`·`sp_work_check_source` — 검증자의 완료 확인과 그 근거 턴
  - 트리거 `sp_work_capture_result_criteria` — 관측 행이 생길 때 그 시점의 `completion_criteria`를 복사한다
- **스키마 위치**: `session_work_terminal.go` `workObservationDDL`, `observeWorkIntake`, `observeDirectWorkAnswer`, `bindSubmittedResult`, `rememberResultOffer`, `rememberCompletedResult` · `session_work_completion.go` `workCompletionDDL`, `recordCompletionCheck`
- **소유 도메인**: 매니저 작업 체계. 관측 증거는 사이드카가 같은 파드 에이전트의 `/turn`에서 가져온다(`session_work_remote_receipt.go`, `session_work_parent_reply.go`). 모델이 적은 값을 그대로 믿지 않는다
- **담는 것**: "이 결과는 실제로 이 배정에서 나왔고, 이 기준으로 판정됐다"는 사슬
- **지켜야 할 조건**: 기준은 결과를 수거한 시점의 것으로 고정된다. 나중에 작업 설명을 고쳐도 그 결과가 답하던 질문은 바뀌지 않는다.
- **보존·삭제**: `task_delete`가 함께 지운다. `result_check`·`check_source`는 관측 행이 지워지면 연쇄로 지워진다

### 직접 진행

- **테이블**: `sp_work_direct (task_id, generation, selection_id, holder_lane, holder_incarnation, basis, version, state, opened_at, released_at, release_reason, release_next_action)`, 기본 키 `(task_id, generation)`, 부분 유니크 색인 `sp_work_direct_one_held (state) WHERE state='held'`
- **스키마 위치**: `session_work_direct.go` `workDirectDDL`
- **소유 도메인**: 매니저 작업 체계. 부모 레인의 `task_direct_claim`·`release`만 쓴다
- **담는 것**: 작업마다 누가 언제부터 언제까지 쥐었고 왜 놓았는지를 세대별로 담는다
- **지켜야 할 조건**: `held`는 슬롯 전체에서 하나뿐이다. 놓아도 행은 남고, 다음 claim은 세대를 올려 새 행을 덧붙인다.
- **보존·삭제**: 지우는 코드가 없다

### 모니터 루프와 회차

- **테이블**:
  - `sp_work_monitor (id, title, state, note, version, updated_at)` — 부모의 감시 루프(`session_work_monitor.go`)
  - `sp_work_round (monitor, generation, run, version, prepared)`
  - `sp_work_round_item (monitor, generation, run, task, turn, position, priority, settlement, settled)`, 부분 색인 `sp_work_round_pending`·`sp_work_round_waiting`·`sp_work_round_history`
  - `sp_work_round_effect (task, turn, action, target, operation_key)` — 예약된 바깥 행동. `task_get`·`task_book_get`의 `action_intents`로 보인다
  - `sp_work_round_permit` — 키를 발급할 때의 모니터·작업·기장 버전
  - `sp_work_round_retry (operation_key, proof_id, book_version)` — 비수락 증거를 한 번만 쓰게 하는 기록
  - `sp_work_round_scope (id=1, scope)` — 실행 키에 섞는 슬롯별 난수(`hex(randomblob(16))`)
- **스키마 위치**: `session_work_round.go` `workRoundDDL`
- **소유 도메인**: 매니저 작업 체계 (모니터 레인)
- **지켜야 할 조건**:
  - 회차 행은 내부 관측이다. 작업·턴·검토 선택지를 만들지 않는다.
  - 같은 `(monitor, generation, run)`은 한 번만 색인한다.
  - 정산은 처음 값과 같을 때만 다시 쓸 수 있고, 최초 정산 시각을 유지한다.
- **보존·삭제**: 루프 행은 끝나면 `monitor_delete`로 지운다. 회차 행은 지우는 코드가 없다

### 깨우기 의도

- **테이블**: `sp_work_request_wake (turn_id, task_id, source_id, state, attempts, ticket, recorded_at, claimed_at)`
- **스키마 위치**: `session_work_relay_wake.go`
- **소유 도메인**: 매니저 작업 체계. 요청 경로가 쓰고, 사이드카의 전달 단계가 갱신한다
- **담는 것**: 사람의 판단을 기다리던 작업에 요청이 왔다는 것을 모니터 레인에 알릴 일.
  - `state`: `pending` → `delivering`(전달 중, 20초 임대 — `2 × laneCallTimeout`) → `delivered`
  - `ticket`: 그 프롬프트를 받은 레인 실행의 영수증
- **지켜야 할 조건**:
  - 요청 턴과 같은 트랜잭션에서 쓴다.
  - 전달 직전에 그 턴이 이미 잡혔는지 다시 읽고, 잡혔으면 보내지 않고 행을 지운다.
  - 이미 받은 행은 그 레인 실행이 사라졌다는 증거(`unknown_run`)가 있을 때만 다시 보낸다.
  - 한 번에 16행까지만 쓸어 담는다(`workWakeSweepMax`).
- **보존·삭제**: 턴이 시작되면 지운다. 끝난 행을 남겨 두지 않는다

### 현재 스키마 (v5)

커밋 `88d9d1a`의 `migrateWork`로 빈 파일에 새 매니저 작업 DB를 만들고 `sqlite_master`에서 뽑은 그대로다. 테이블 30개, 인덱스 8개, 트리거 5개다. 원문 DDL은 [스키마 위치](#매니저-작업-db-sqlite)의 상수들에 있다. 트리거 본문은 처음 만들어질 때의 텍스트로 DB에 남는다([작업 상태 전이 펜스](complexity.md#작업-상태-전이-펜스)).

표기: 컬럼 타입은 모두 `TEXT` 또는 `INTEGER`다. `!`는 `NOT NULL`, `='[]'`는 기본값이다. JSON 필드(`choices`, `artifacts`, `sessions`, `details`, `evidence` 등)도 `TEXT`로 저장된다. 연결이 `foreign_keys(1)`이라 아래 외래 키는 실제로 검사된다.

#### 테이블

| 테이블 | 묶음 | 기본 키 | 컬럼 | 그 밖의 제약 |
|---|---|---|---|---|
| `sp_work_meta` | [스키마 버전](#스키마-버전) | — | `version INTEGER!` | — |
| `sp_work_tasks` | [작업과 턴](#작업과-턴) | id | `id TEXT`, `session_id TEXT`, `title TEXT!`, `description TEXT`, `completion_criteria TEXT`, `status TEXT!`, `version INTEGER!`, `created_at TEXT`, `updated_at TEXT` | — |
| `sp_work_turns` | [작업과 턴](#작업과-턴) | id (AUTOINCREMENT) | `id INTEGER`, `task_id TEXT!`, `session_seq INTEGER`, `request TEXT`, `instruction TEXT`, `response TEXT`, `explanation TEXT`, `question TEXT`, `choices TEXT! ='[]'`, `artifacts TEXT! ='[]'`, `requested_at TEXT!`, `started_at TEXT`, `ended_at TEXT` | task_id → sp_work_tasks.id |
| `sp_work_transition_intent` | [전이 의도](#전이-의도) | task_id, to_version | `task_id TEXT!`, `from_status TEXT`, `to_status TEXT!`, `to_version INTEGER!`, `event TEXT!`, `evidence TEXT`, `recorded_at TEXT!` | — |
| `sp_work_receipts` | [멱등 영수증](#멱등-영수증과-은퇴-id) | id | `id TEXT`, `fingerprint TEXT!`, `response TEXT!` | — |
| `sp_work_retired` | [멱등 영수증](#멱등-영수증과-은퇴-id) | id | `id TEXT` | — |
| `sp_work_task_guard` | [턴 부기](#턴-부기) | task_id | `task_id TEXT`, `turn_version INTEGER!`, `book_version INTEGER!` | — |
| `sp_work_turn_claim` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `claim_token TEXT!`, `claimed_at TEXT!` | — |
| `sp_work_turn_admin` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `operation_key TEXT!`, `operation_target TEXT!`, `dispatch_state TEXT!`, `dispatched_at TEXT!` | — |
| `sp_work_turn_origin` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `origin TEXT!`, `source_id TEXT!`, `author TEXT!` | 유니크 인덱스 `sp_work_turn_origin_source` |
| `sp_work_request_decision` | [턴 부기](#턴-부기) | turn_id | `turn_id INTEGER`, `choice_turn_id INTEGER!`, `choice_index INTEGER!`, `action TEXT!`, `target TEXT`, `recorded_at TEXT!` | — |
| `sp_work_task_book` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `stage TEXT!`, `owner TEXT!`, `sessions TEXT!`, `details TEXT!` | — |
| `sp_work_task_origin` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `origin TEXT!` | — |
| `sp_work_task_title_original` | [부모 기장](#부모-기장) | task_id | `task_id TEXT`, `title TEXT!`, `recorded_at TEXT!` | — |
| `sp_work_observed_turn` | [결과 관측](#결과-관측과-완료-확인) | turn_id | `turn_id INTEGER`, `task_id TEXT!`, `session_id TEXT`, `instruction TEXT`, `claim_token TEXT`, `operation_key TEXT`, `operation_target TEXT`, `ticket TEXT!`, `session_seq INTEGER`, `final_text TEXT`, `ended_at TEXT` | UNIQUE(operation_target, ticket) |
| `sp_work_completed_result` | [결과 관측](#결과-관측과-완료-확인) | task_id | `task_id TEXT`, `result_turn_id INTEGER!`, `task_version INTEGER!` | — |
| `sp_work_decided_result` | [결과 관측](#결과-관측과-완료-확인) | receipt_id | `receipt_id INTEGER`, `task_id TEXT!`, `result_turn_id INTEGER!`, `result_ticket TEXT!` | — |
| `sp_work_decided_basis` | [결과 관측](#결과-관측과-완료-확인) | receipt_id | `receipt_id INTEGER`, `request_text TEXT!`, `criteria TEXT` | — |
| `sp_work_result_offer` | [결과 관측](#결과-관측과-완료-확인) | result_turn_id | `result_turn_id INTEGER`, `task_id TEXT!`, `result_ticket TEXT!`, `choices TEXT!`, `criteria TEXT` | — |
| `sp_work_result_check` | [결과 관측](#결과-관측과-완료-확인) | turn_id | `turn_id INTEGER`, `task_id TEXT!`, `ticket TEXT!`, `criteria TEXT`, `evidence TEXT` | turn_id → sp_work_observed_turn.turn_id (CASCADE) |
| `sp_work_check_source` | [결과 관측](#결과-관측과-완료-확인) | result_turn_id | `result_turn_id INTEGER`, `source_turn_id INTEGER!`, `source_ticket TEXT!` | result_turn_id → sp_work_result_check.turn_id (CASCADE) |
| `sp_work_direct` | [직접 진행](#직접-진행) | task_id, generation | `task_id TEXT!`, `generation INTEGER!`, `selection_id TEXT!`, `holder_lane TEXT!`, `holder_incarnation TEXT!`, `basis TEXT!`, `version INTEGER!`, `state TEXT!`, `opened_at TEXT!`, `released_at TEXT`, `release_reason TEXT`, `release_next_action TEXT` | — |
| `sp_work_monitor` | [모니터 회차](#모니터-루프와-회차) | id | `id TEXT`, `title TEXT!`, `state TEXT!`, `note TEXT!`, `version INTEGER!`, `updated_at TEXT!` | — |
| `sp_work_round` | [모니터 회차](#모니터-루프와-회차) | monitor, generation, run | `monitor TEXT!`, `generation INTEGER!`, `run TEXT!`, `version INTEGER!`, `prepared TEXT!` | — |
| `sp_work_round_item` | [모니터 회차](#모니터-루프와-회차) | monitor, generation, run, task, turn | `monitor TEXT!`, `generation INTEGER!`, `run TEXT!`, `task TEXT!`, `turn INTEGER!`, `position INTEGER!`, `priority INTEGER!`, `settlement TEXT`, `settled TEXT` | — |
| `sp_work_round_effect` | [모니터 회차](#모니터-루프와-회차) | task, turn, action | `task TEXT!`, `turn INTEGER!`, `action TEXT!`, `target TEXT!`, `operation_key TEXT!` | — |
| `sp_work_round_permit` | [모니터 회차](#모니터-루프와-회차) | operation_key | `operation_key TEXT`, `monitor TEXT!`, `generation INTEGER!`, `run TEXT!`, `monitor_version INTEGER!`, `task_version INTEGER!`, `book_version INTEGER!`, `linked_turn INTEGER` | — |
| `sp_work_round_retry` | [모니터 회차](#모니터-루프와-회차) | operation_key, proof_id | `operation_key TEXT!`, `proof_id TEXT!`, `book_version INTEGER!` | — |
| `sp_work_round_scope` | [모니터 회차](#모니터-루프와-회차) | id | `id INTEGER`, `scope TEXT!` | CHECK(id=1) |
| `sp_work_request_wake` | [깨우기 의도](#깨우기-의도) | turn_id | `turn_id INTEGER`, `task_id TEXT!`, `source_id TEXT!`, `state TEXT!`, `attempts INTEGER!`, `ticket TEXT!`, `recorded_at TEXT!`, `claimed_at TEXT!` | — |

외래 키는 셋뿐이다. 나머지 부기 테이블은 `task_id`·`turn_id`를 값으로만 들고 있고, 함께 지우는 일은 코드(`deleteWorkTask`)가 맡는다.

#### 인덱스

| 인덱스 | 테이블 | 컬럼 | 종류 |
|---|---|---|---|
| `sp_work_turns_task` | `sp_work_turns` | task_id, id | 일반 |
| `sp_work_turn_origin_source` | `sp_work_turn_origin` | origin, source_id | 유니크 |
| `sp_work_direct_one_held` | `sp_work_direct` | state | 유니크, `WHERE state='held'` |
| `sp_work_direct_receipt` | `sp_work_observed_turn` | ticket | 유니크, `WHERE operation_target IS NULL` |
| `sp_work_result_check_task` | `sp_work_result_check` | task_id, turn_id | 일반 |
| `sp_work_round_pending` | `sp_work_round_item` | monitor, generation, run, position, priority, task | 부분, `WHERE settled IS NULL` |
| `sp_work_round_waiting` | `sp_work_round_item` | monitor, task, turn | 부분, `WHERE settled IS NULL` |
| `sp_work_round_history` | `sp_work_round_item` | task, settled DESC | 부분, `WHERE settled IS NOT NULL` |

#### 트리거

| 트리거 | 시점 | 막는 조건 | ABORT 메시지 |
|---|---|---|---|
| `sp_work_tasks_insert_is_planned` | BEFORE INSERT ON `sp_work_tasks` | 상태가 `planned`가 아니거나, (id, version, `planned`, from 없음)인 전이 의도 행이 없다 | a task is created at planned by an event, not by an insert |
| `sp_work_tasks_status_needs_an_event` | BEFORE UPDATE OF status ON `sp_work_tasks` | 상태가 바뀌는데 (id, 새 version, 옛 상태 → 새 상태)인 전이 의도 행이 없다 | a status moves on a recorded event, not on a bare update |
| `sp_work_review_refuses_turn` | BEFORE INSERT ON `sp_work_turns` | 작업이 `review`이거나, `blocked`인데 기장이 [기술적 대기](glossary.md#기술적-대기-technical-wait)(`technical_wait`의 owner·due·retry가 모두 채워짐)로 읽히지 않는다 | review requires official request submission |
| `sp_work_review_preserves_offer` | BEFORE UPDATE OF question, choices ON `sp_work_turns` | 검토 중(`review`·`blocked`)인 작업의 열린 질문 턴에서 질문이나 선택지를 바꾸려 한다. 그 선택지에 결정이 이미 있거나 뒤에 사람 요청 턴이 붙었으면 허용 | preserve the outstanding review question and choices |
| `sp_work_capture_result_criteria` | AFTER INSERT ON `sp_work_observed_turn` | 막지 않는다. 그 작업의 지금 `completion_criteria`를 `sp_work_result_check`에 복사한다 | — |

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
  - 레인 인계 기억: `session_work_lane.go` `monitorLaneClient`의 `request_id` → 영수증 표(사이드카, 최대 256개)
  - 승인 알림: `session_mcp_notices.go`의 순번 피드
- **소유 도메인**: 스케줄과 레인 인계는 매니저 작업 체계, 승인 알림은 승인 게이트·세션 MCP
- **지켜야 할 조건**:
  - 알림이 메모리에만 있는 이유는 `docs/doc-tracker`의 AC-F3·F5 항목에 있다.
  - 인계 기억이 메모리에만 있는 이유는 영수증이 그것을 발급한 레인 실행 안에서만 뜻이 있기 때문이다(`laneAskIdempotencyKept` 주석).
- **보존·삭제**:
  - 스케줄은 사이드카가 재시작하거나 파드가 새로 뜨면(동결·복원·삭제) 사라진다. 레인만 재시작하면 남고, 그때 돌던 회차만 잃는다(`scheduler.go` 파일 주석, 도구 설명의 `schedulerVolatileNote`).
  - 인계 기억은 사이드카가 재시작하면 사라진다. 그 뒤 같은 `request_id`로 `lane_ask`를 부르면 새 턴이 열린다.

## 플랫폼 설정 (ConfigMap·Secret)

- **저장소**: Kubernetes ConfigMap·Secret — `claude-code-config`, `claude-code-credentials`, `codex-config`, `codex-credentials`, `codex-task-config`, `codex-task-credentials`, `minimax-code-config`, `minimax-code-credentials`, `session-platform-tenants`, 체크포인트 S3 설정, 그리고 운영자가 만드는 불변 `monitor-reclaim-<pod UID>`
- **스키마 위치**: `deploy/base/*.example.yaml`
- **소유 도메인**: 없음 — 운영자·배포(Flux)가 쓴다
- **읽는 도메인**: 세션 수명주기 (파드에 투영), 진입점·테넌시 (`SESSION_PLATFORM_TENANTS`, `monitor-reclaim-*`)
- **지켜야 할 조건**: 자격 증명 키는 사이드카 컨테이너에만 투영한다. 실제 허가 데이터는 레포에 두지 않는다(README)
