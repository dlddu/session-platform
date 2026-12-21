# 코드베이스 문서

코드베이스를 이해하기 위한 문서다. 사실의 원천은 코드이고, 모든 항목은 코드 위치를 가진다.
제품 가치·PRD·AC는 [`docs/values.md`](../values.md)와 [`docs/prd/`](../prd/)에 있고, 이 문서들은 그 경계를 코드 쪽에서 본다.

- [용어집](glossary.md) · [도메인 관계도](domain-map.md)
- 인터페이스: [진입점·테넌시](interfaces/entry.md) · [세션 수명주기](interfaces/lifecycle.md) · [워크로드 실행](interfaces/workload.md) · [자격 증명·플러그인 사이드카](interfaces/sidecars.md) · [승인 게이트·세션 MCP](interfaces/approval-gate.md) · [매니저 작업 체계](interfaces/work.md)
- [데이터](data.md) · [외부 의존성](external-dependencies.md) · [복잡성](complexity.md)
- 도메인 확대판: [매니저 작업 체계](manager-work-system/index.md) — 도메인 안쪽 하위 영역 9개의 용어·관계·인터페이스·데이터·복잡성. 이 도메인 용어는 레포 용어집에 두지 않고 그쪽 [용어집](manager-work-system/glossary.md)에만 둔다

## 마지막 점검

- 2026-12-13 에이전트 접점 정리(`3805c84` 위) — 남은 두 경계를 코드로 정리했다. ① 에이전트 HTTP 서버가 매니저 작업 체계의 경로 처리 함수를 하나씩 달던 것을 그 도메인의 한 접점 [mountManagerWorkRoutes](interfaces/work.md#mountmanagerworkroutes)로 모아, 문서화된 관계(워크로드 → 매니저 작업 체계, 함수 호출)가 됐다. ② 스케줄러 파일에 있던 에이전트 루프백 클라이언트를 워크로드 실행의 [agentLoopbackClient](interfaces/workload.md#agentloopbackclient)(`agent_loopback.go`)로 옮겨, 결과 수거가 스케줄러에 기대던 것을 없앴다. 문서화되지 않은 의존 6 → 5.
- 2026-12-13 경계 기준 정리(`d19cf78` 위) — 도메인 경계를 PRD(AC 접두어)가 아니라 유지보수하기 좋은 코드 묶음으로 정하고, 항목마다 생긴 목적(AC)을 적는다고 [도메인 관계도](domain-map.md) 머리에 밝혔다. 워크로드 실행 ↔ 매니저 작업 체계 경계를 전수로 다시 봤다: 레포 용어집에 [접수 번호](glossary.md#접수-번호-turn-ticket)를 세우고(PRD 이름, 생긴 목적 AC-N11), 같은 뜻으로 쓰던 "영수증"을 접수 번호로 바꿨다. 매니저 쪽 기록은 [작업자 영수증](manager-work-system/glossary.md#작업자-영수증-worker-receipt)으로 이름을 남겼다. 스케줄러가 `codex-task`에서도 도는 것을 적었다. 접수 번호의 실행 id `agentEpoch`가 매니저 작업 체계의 `scheduler_agent.go`에 정의돼 있던 것은 코드를 워크로드 실행의 `turn_ticket.go`로 옮겨 없앴고, `claude.go`가 매니저 경로 처리 함수를 직접 다는 의존 1건을 열었다(아래). 레포 용어집 29개.
- 2026-12-13 용어집 분리 — 레포 [용어집](glossary.md)에서 매니저 작업 체계 용어 22개의 중복 항목을 지우고, 그 항목을 가리키던 링크를 [매니저 작업 체계 용어집](manager-work-system/glossary.md)으로 돌렸다. 레포 용어집은 다섯 도메인 용어 28개만 담는다. 링크·앵커를 문서 전체에서 다시 대조했다(깨진 링크 0).
- 커밋: 2026-12-13 답변 통지 용어 브랜치 — 용어 「깨우기」→「검토 답변 통지」, 퇴역 용어 「깨우기」, 하위 영역 「세션 밖 경로·답변 통지」, 데이터 「답변 통지 행」·스키마 버전 11, 검토 답변 저장의 `notice`·모니터 보기의 `notices` 필드를 다시 봤다.
- 그 전: 2026-12-13 쓰기 멱등성 용어 브랜치 — 바뀐 파일이 가리키는 매니저 작업 체계 항목만 다시 봤다(용어 「멱등 영수증」→「매니저 작업 DB 쓰기 멱등성」, 퇴역 용어 「멱등 영수증」, 데이터 「쓰기 응답과 은퇴 id」·「파드 회수 기록」, 스키마 버전 10, 작업 기록 db MCP·회수 인터페이스).
- 그 전: 2026-12-12 완료 판정(AC-N19) 브랜치 — 바뀐 파일이 가리키는 매니저 작업 체계 항목만 다시 봤다(용어 「완료 확인」→「완료 판정」, 퇴역 용어 「완료 확인」, 데이터 「수거와 완료 판정」, 스키마 버전 9, `task_book_put`·`task_put`·검토 완료 인터페이스).
- 그 전: 2026-12-12 결과 수거(AC-N18) 브랜치 — 용어 `수거` 신설·`결과 관측` 퇴역, 데이터 「수거와 완료 확인」, 스키마 버전 8, `turn_collect` 인터페이스, 복잡성 「결과 수거」.
- 그 전: 2026-12-12 전이 이벤트(AC-N15) 제거 브랜치 — 상태 이동, 스키마 버전 6, 전이 의도 퇴역, 용어 `전이 이벤트` 퇴역, 복잡성 항목 교체.
- 이전 전수 점검: `88d9d1a` (2026-12-10) — 매니저 작업 체계 도메인만 전수 점검했다. 다른 도메인은 `02a6b26` 이후 코드 변경이 없어 그대로 둔다
- 위험: 코드와 어긋난 항목 0 · 문서화되지 않은 의존 5 · 문서화되지 않은 외부 의존 0 · 근거 없는 관계 0 · 소유가 불분명한 데이터 0 (수용 3) · 용어 충돌 0 · 미정의 용어 0 · 소속 없는 코드 0

### 열린 위험

- 문서화되지 않은 의존 — 진입점 `control-plane/internal/api/monitor_reclaim.go`가 `session.Manager`를 거치지 않고 client-go로 파드·ConfigMap·Lease를 직접 읽고, 수명주기·사이드카의 `adapter/k8s` 라벨·이름 규칙(`LabelSessionID`, `AuthSlotClaimName`, `AuthSlotLeaseName`)에 기댄다.
- 문서화되지 않은 의존 (2건) — `control-plane/internal/adapter/k8s/`는 Go 패키지 하나인데 세 도메인에 걸쳐 있다. 수명주기의 파드 스펙 코드(`client_orchestrator.go`)가 같은 패키지 안의 다른 도메인 함수를 직접 불러 파드를 조립한다: 사이드카(`auth_pool.go`의 슬롯 볼륨), 승인 게이트(`shared_volume.go`, `network_policy.go`, `repo_access.go`). 인터페이스 문서는 데이터 흐름(환경 변수)만 적었다.
- 문서화되지 않은 의존 — 워크로드 실행의 `data-plane/cmd/agent/main.go`가 data plane의 모든 역할(credential proxy, 세션 MCP, K3s MCP proxy, 매니저 작업 DB·스케줄러 사이드카)을 `DATA_PLANE_WORKLOAD`로 골라 시작한다. 워크로드 → 각 도메인의 시작 함수 호출이 관계도에 없다.
- 문서화되지 않은 의존 — 워크로드 실행의 `codex_stream.go`가 매니저 작업 체계 파일에 정의된 투영기 메서드 `workerToolEvent`(`session_work_remote_receipt.go`)·`readParentContext`(`session_work_parent_reply.go`)를 직접 부르고, `codex.go`가 `newMonitorProof`(`monitor_reclaim.go`)를 부른다. 결과 수거 증거와 모니터 증명이 이 함수 호출로 만들어지는데, 관계도의 워크로드 → 매니저 작업 체계는 MCP·HTTP 루프백뿐이다.

### 수용된 위험

- 소유가 불분명한 데이터 — [세션 아카이브](data.md#세션-아카이브-s3): 수명주기(스냅샷)와 워크로드(자동 아카이브)가 같은 키에 쓴다 — control plane 없이도 파드 종료 때 아카이브를 남기려는 설계(AC-B5) — 2026-12-10
- 소유가 불분명한 데이터 — [공유 볼륨](data.md#공유-볼륨-rwx-pvc): 승인 게이트(세션 MCP)와 워크로드가 함께 쓴다 — 두 파드가 파일을 주고받는 자리라는 설계(AC-F5) — 2026-12-10
- 소유가 불분명한 데이터 — [인증 슬롯 PVC](data.md#인증-슬롯-pvclease): 사이드카(로그인 파일)와 매니저 작업 체계(매니저 작업 DB 디렉터리)가 같은 PVC에 쓴다 — 로그인과 작업 기록을 파드 교체 뒤에도 함께 잇는 설계(AC-N4·N9) — 2026-12-10
