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
- **읽는 도메인**: 진입점·테넌시 (`api/monitor_reclaim.go`가 슬롯 PVC와 Lease 보유자를 직접 확인한다), 작업 원장·레인 (같은 PVC의 DB 디렉터리)
- **담는 것**: [인증 슬롯](glossary.md#인증-슬롯-auth-slot)의 로그인 파일 하나, codex-manager 슬롯은 세션 DB 디렉터리(`SessionDBMountPath`, `codexChatSlotDBDir`)
- **지켜야 할 조건**: 한 번에 한 세션만 빌린다. 풀이 다 차면 `session.ErrAuthPoolExhausted`

## 세션 DB (SQLite)

`sp_work_*` 테이블들.

- **저장소**: SQLite 파일, 위치 `SESSION_DB_DIR`(codex-manager 인증 슬롯 PVC의 DB 디렉터리), 드라이버 `modernc.org/sqlite`
- **스키마 위치**: `data-plane/cmd/agent/session_work.go`(기본 `sp_work_tasks`, `sp_work_turns`와 `sp_work_meta`, `sp_work_task_*`, `sp_work_turn_*`, `sp_work_receipts`, `sp_work_retired`), `session_work_round.go`(`sp_work_round*`, `sp_work_monitor`), `session_work_transitions.go`, `session_work_completion.go`, `session_work_direct.go`, `session_work_terminal.go`. 옛 원장 `sp_ledger_tasks`에서 옮겨 온 흔적(`sp_work_migration`, `sp_work_task_legacy`)이 같은 곳에 있다
- **소유 도메인**: 작업 원장·레인 (루프백 사이드카만 연다)
- **읽는 도메인**: 세션 수명주기·진입점은 [작업 기록 조회·요청 API](interfaces/work.md#작업-기록-조회요청-api)로만 읽는다
- **담는 것**: 채팅 슬롯의 [작업 기록](glossary.md#작업-기록-work-records)(task·turn)과 그 옆의 부기 레코드, [모니터 회차](glossary.md#모니터-회차-monitor-round)
- **지켜야 할 조건**: 밖으로 나가는 개체는 task와 turn 둘뿐이다(AC-N9). 상태 전이는 서버의 전이 API와 영수증 경로만 한다(`docs/monitor-task-round.md`)
- **보존·삭제**: 확인 필요

## 레포 접근 DB (SQLite)

`allowlist`·`access_requests` 테이블.

- **저장소**: SQLite 파일 하나, 운영 환경에서는 네트워크 파일 시스템 위 (`control-plane/internal/repoaccess/store.go` `Open`)
- **스키마 위치**: `control-plane/internal/repoaccess/store.go`
- **소유 도메인**: 승인 게이트·세션 MCP
- **담는 것**: 비공개 레포 [허용 목록](glossary.md#허용-목록-allowlist)과 대기 중인 [접근 요청](glossary.md#접근-요청-access-request)
- **지켜야 할 조건**: control plane 레플리카 하나만 이 파일을 연다. AC-C1(여러 레플리카가 공유하는 상태)의 예외이며, 그래서 배포가 레플리카를 하나로 고정한다(AC-H1, `store.go` 주석). journal mode는 기본(rollback)으로 둔다

## 스케줄 · 승인 알림 (메모리)

- **저장소**: 프로세스 메모리 — 스케줄은 `data-plane/cmd/agent/scheduler.go`의 `schedules` 맵, 승인 알림은 `session_mcp_notices.go`의 순번 피드
- **소유 도메인**: 스케줄은 작업 원장·레인, 승인 알림은 승인 게이트·세션 MCP
- **지켜야 할 조건**: 알림이 메모리뿐인 이유는 `docs/doc-tracker`의 AC-F3·F5 항목에 있다
- **보존·삭제**: 스케줄이 사이드카 재시작이나 스냅샷·복원 뒤에 남는지는 확인 필요

## 플랫폼 설정 (ConfigMap · Secret)

- **저장소**: Kubernetes ConfigMap·Secret — `claude-code-config`, `claude-code-credentials`, `codex-config`, `codex-credentials`, `codex-task-config`, `codex-task-credentials`, `minimax-code-config`, `minimax-code-credentials`, `session-platform-tenants`, 체크포인트 S3 설정, 그리고 운영자가 만드는 불변 `monitor-reclaim-<pod UID>`
- **스키마 위치**: `deploy/base/*.example.yaml`
- **소유 도메인**: 없음 — 운영자·배포(Flux)가 쓴다
- **읽는 도메인**: 세션 수명주기 (파드에 투영), 진입점·테넌시 (`SESSION_PLATFORM_TENANTS`, `monitor-reclaim-*`)
- **지켜야 할 조건**: 자격 증명 키는 사이드카 컨테이너에만 투영한다. 실제 허가 데이터는 레포에 두지 않는다(README)
