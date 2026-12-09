# 복잡성

영향이 큰 순서. 신호의 변경 횟수와 줄 수는 최근 400개 커밋(2026-06-18 이후, `3aeb310`까지) 기준이다.

## 스냅샷 트랜잭션과 회수 경합

- **위치**: `control-plane/internal/service/manager.go` `Service.Snapshot`, `SnapshotIfIdle`, `finalizeSnapshotLocked`, `abortSnapshotGeneration`, `Restore`, `Recover` · `adapter/configmap/store.go` · 워크로드 쪽 `data-plane/cmd/agent/checkpoint.go`, `claude.go`의 `/checkpoint` 핸들러
- **왜 복잡한가**: 세션 하나를 얼리는 데 상태 CAS, Lease 갱신, 세대·소유자 fence, 에이전트의 쓰기 차단과 아카이브 스트림, S3 업로드, 파드 회수가 한 줄로 엮인다. 단계마다 실패하면 되돌리는 방향이 다르다 — 준비 단계 실패는 그 세대만 abort하고 파드를 살리지만, 커밋 단계 실패는 수락을 닫은 채 Stop·마무리를 다시 시도한다. 레플리카 여럿이 같은 세션을 동시에 건드릴 수 있고, 만료된 Lease 보유자가 깨어나도 CAS로 막힌다는 전제 위에 서 있다. 사용자가 요청한 동결도 호출자 연결이 끊긴 뒤까지 이어진다(AC-B1 개정, #315).
- **종류**: 본질적 — 분산 상태와 외부 저장소를 함께 원자적으로 다룬다 / 우연적 — 한 파일 1,800여 줄에 전이가 모여 있다
- **이해하려면**: [스냅샷 트랜잭션](glossary.md#스냅샷-트랜잭션-snapshottransaction), [세션 상태](glossary.md#세션-상태-state), [스냅샷·복원 엔드포인트](interfaces/workload.md#스냅샷복원-엔드포인트), [세션 레코드](data.md#세션-레코드-configmaplease), [세션 아카이브](data.md#세션-아카이브-s3)
- **바꿀 때 주의**: README가 알려진 틈 둘을 남겨 두었다 — ① 읽기·쓰기는 Lease를 잡지 않고 `Touch`가 best-effort라, 재확인과 체크포인트 사이에 끝난 접근은 놓칠 수 있다, ② `RestoreInto` 성공 뒤 마지막 CAS 전에 control plane이 죽으면 복원 대상 파드가 고아로 남는다. 이 둘을 막는다고 믿고 코드를 줄이면 안 된다. 실제 apiserver 충돌은 `make test-envtest`로만 검증된다.
- **신호**: `service/manager.go` 1,822줄, 변경 57회(control plane 파일 중 1위). `TODO(policy: ...)`가 유예 시간·바쁜 셸 처리 같은 미정 정책을 표시한다

## 작업 원장

- **위치**: `data-plane/cmd/agent/session_work*.go`(비테스트 26개 파일), `session_db_mcp.go`, `session_work_round.go`, `session_work_transitions.go`
- **왜 복잡한가**: 밖으로 보이는 개체는 task·turn 둘인데, 그 뒤에 claim 토큰·영수증·전이 의도·모니터 회차·직접 진행 담당·은퇴 기록 같은 부기 테이블이 30개 가까이 붙어 있다(`sp_work_*`). 모니터 회차는 스냅샷 시점의 모든 작업을 한 트랜잭션으로 색인하고, 같은 실행 키에 한 번만 `may_attempt`를 준다. 옛 원장(`sp_ledger_tasks`)에서 옮긴 흔적과 커토버 규칙(`docs/work-records-parent-handover.md`)도 같은 코드에 남아 있다.
- **종류**: 본질적 — 사람의 요청과 여러 에이전트 턴 사이의 "정확히 한 번"을 지킨다 / 우연적 — 계약 변경이 누적되며 테이블과 파일이 늘었다
- **이해하려면**: [작업 기록](glossary.md#작업-기록-work-records), [모니터 회차](glossary.md#모니터-회차-monitor-round), [레인](glossary.md#레인-lane), [db MCP](interfaces/work.md#db-mcp), [세션 DB](data.md#세션-db-sqlite), `docs/session-ledger.md`, `docs/monitor-task-round.md`
- **바꿀 때 주의**: 상태 전이는 서버의 전이 API와 영수증 경로만 해야 한다. 원장에 행을 직접 넣는 지름길(`raw_exec`)은 배포가 `SESSION_DB_RAW_SQL=debug`로 연 경우, 그것도 부모 레인에만 열리는 디버그 도구다(모니터는 받지 않는다). 부모 세션이 쓰는 스킬(`plugin-marketplace`의 `task-session-lifecycle` 계열)이 이 도구 표면에 기대므로 도구 이름·인자를 바꾸면 그쪽도 바꿔야 한다.
- **신호**: 비테스트 11,622줄, 변경 110회(파일 합계)

## 매니저 파드의 두 레인

- **위치**: `data-plane/cmd/agent/manager_lane.go`, `turn_ticket.go`, `session_work_lane.go`, `scheduler.go`(레인별 주소), control plane `session/lane.go`, `api/lane.go`
- **왜 복잡한가**: 한 파드가 서로 다른 대화 두 개를 돌리고, 각자 큐·워커·출력 버퍼·커서·관리 설정을 따로 갖는다. 어느 레인으로 갈지는 인자가 아니라 요청이 들어온 주소(`<접두어>/lane/<role>/<run>`)가 정한다. 그래서 같은 `/write`·`/read`라도 경로 접두어에 따라 다른 대화에 닿고, 예약 실행도 등록한 레인으로 돌아간다. 레인 짝이 하나라도 못 뜨면 파드 전체가 시작을 거부한다(AC-N11).
- **종류**: 본질적 — 사람에게 답하는 일과 맡긴 일을 돌보는 일의 시간축이 다르다
- **이해하려면**: [레인](glossary.md#레인-lane), [턴](glossary.md#턴-turn), [스케줄](glossary.md#스케줄-schedule), [scheduler MCP](interfaces/work.md#scheduler-mcp)
- **바꿀 때 주의**: 레인 주소를 만드는 규칙이 `SESSION_DB_MCP_URL`의 경로에서 파생된다(`manager_lane.go` `errNotALaneDBURL`). DB MCP 경로를 바꾸면 레인 주소가 깨진다.

## 출력 커서·스트림·리댁션

- **위치**: `data-plane/cmd/agent/claude.go`, `claude_stream.go`, `output_stream.go`, `credential_proxy_stream.go`, `data-plane/claude-runner/`, control plane `api/api.go`의 SSE 핸들러, `web/src/screens/Workspace.tsx`
- **왜 복잡한가**: 출력은 바이트 커서로 이어 읽는데, Claude 출력에서는 모든 커서가 UTF-8 경계여야 하고, SSE는 base64로 정확한 바이트 구간을 싣는다. 그러면서 자격 증명이 출력에 새지 않도록 러너와 프록시가 각각 증분 리댁션을 하며, 프록시는 자격 증명 접미사일 수 있는 꼬리를 다음 읽기까지 붙잡는다. 앞서 나간 커서·재연결·`reset` 이벤트·JSON 읽기 대체 경로가 같은 커서 의미를 공유해야 한다. 스트림을 여는 것은 상태를 건드리지 않지만, `reset` 뒤의 읽기는 상태를 올린다.
- **종류**: 본질적 — 실시간 스트림과 정확한 재생·보안 리댁션을 함께 만족한다
- **이해하려면**: [출력 버퍼](glossary.md#출력-버퍼-scrollback), [에이전트 출력·쓰기 API](interfaces/workload.md#에이전트-출력쓰기-api), [credential proxy](interfaces/sidecars.md#credential-proxy)
- **바꿀 때 주의**: 출력 한도(호출당 16 MiB, Claude 누적 256 MiB)는 명시적 종료 표시와 함께 동작한다. 테스트는 한도를 줄인 결정적 값으로 같은 경계 로직을 검증하므로 한도 상수만 바꾸면 테스트가 그대로 통과할 수 있다.
- **신호**: `claude.go` 2,088줄, 변경 58회(레포 전체 1위)

## 두 모듈에 복제된 계약 상수

- **위치**: `control-plane/internal/adapter/k8s/client_orchestrator.go`·`codex.go`·`auth_pool.go` 등의 `*EnvVar`·포트 상수와 `data-plane/cmd/agent/main.go`·각 기능 파일의 같은 이름 상수
- **왜 복잡한가**: control plane과 data plane은 별도 Go 모듈이라 환경 변수 이름·포트(8090·8091·8092)·경로를 공유할 수 없어 양쪽에 따로 적고 "Keep in sync" 주석으로만 묶었다. 한쪽만 바꿔도 두 모듈 모두 컴파일과 단위 테스트를 통과하고, 실제 파드에서만 깨진다.
- **종류**: 우연적 — 모듈 분리의 부산물
- **이해하려면**: [워크로드 파드 구성](interfaces/lifecycle.md#워크로드-파드-구성)
- **바꿀 때 주의**: 이름 하나를 바꿀 때는 양쪽 주석을 함께 검색한다. 통합 검증은 kind e2e(`make e2e-up`)뿐이다.
- **신호**: "keep ... in sync" 주석 55개

## 레포 접근 DB의 단일 레플리카 예외

- **위치**: `control-plane/internal/repoaccess/store.go`, `deploy/base/deployment.yaml`
- **왜 복잡한가**: 다른 모든 상태는 여러 control plane 레플리카가 공유하도록 ConfigMap·Lease에 두는데(AC-C1), 레포 접근만 SQLite 파일 하나라서 레플리카를 하나로 고정해야 한다. 이 사실이 코드 밖(배포 설정)에서 지켜진다.
- **종류**: 우연적 — 의도된 예외(AC-H1)
- **이해하려면**: [레포 접근 DB](data.md#레포-접근-db-sqlite), [허용 목록](glossary.md#허용-목록-allowlist)
- **바꿀 때 주의**: control plane 레플리카를 늘리기 전에 이 저장소부터 옮겨야 한다. base는 `replicas: 1`이고, 레포 접근은 base·e2e에서 꺼져 있다가 운영에서만 `flux-cd-apps`가 `REPO_ACCESS_ENABLED`로 켠다(`deploy/base/rbac.yaml` 주석). 그래서 레플리카 2개로 도는 kind e2e는 레포 접근을 다루지 않는다.
