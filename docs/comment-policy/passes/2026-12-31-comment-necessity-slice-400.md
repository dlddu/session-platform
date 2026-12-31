# 2026-12-31 주석 필요성 판정 패스 — 컨트롤 플레인 내부·e2e 시험군·data-plane 러너 축

- 판정일: 2026-12-31
- 범위: 원장 L 표 29행 + E 표 12행 (총 398줄 — L 377줄 · E 21줄) · 주석이 0줄이 된 3행(leftover_sweep_test.go L · e2e_architecture_2_1_auxiliary_pod_test.go E · state_archive.go E)은 원장에서 행을 뺀다
- 결과: **제거 25줄 · 유지 373줄** (유지 묶음 115개 · 판정 완료 41행)
- 기준: 이 모델의 필요성 시험 — "이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?"
- 구조: 이 파일은 제거 근거표·유지 목록만 담는다(정책 본문은 `docs/comment-policy/README.md`, 원장은 `docs/comment-policy/ledger.md`).

## 제거 근거표

| 파일 | 표면 | 제거 | 왜 필요 사유를 댈 수 없었나 |
| --- | --- | --- | --- |
| `control-plane/internal/observability/trace_test.go` | L | 1 | `turnsRoute` 가 무엇인지 다시 적은 선언 재진술 — 바로 아래 테스트 이름과 `http.ServeMux` 호출이 같은 말을 한다. |
| `control-plane/internal/service/leftover_sweep_test.go` | L | 1 | `leftover` 헬퍼의 동작을 다시 적은 선언 재진술 — 함수 이름과 본문이 말한다. |
| `control-plane/internal/service/reaper_stuck_test.go` | L | 1 | `countingSnapshotManager` 가 무엇을 세는지 다시 적은 선언 재진술 — 본문의 카운터가 말한다. |
| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | L | 3 | `docs/prd/architecture.md` AC-A2 를 다시 적은 저장소 문서 재진술 — 매핑은 `docs/test/e2e.md` 가 소유한다. |
| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | E | 1 | `pod name -> what claims it` 라벨 — 맵 이름과 키 이름이 같은 말을 한다. |
| `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` | L | 2 | `docs/test/e2e.md` 의 매핑 행이 이미 말하는 "무엇을 사고 무엇을 사지 않는지" 의 재진술. |
| `control-plane/test/e2e_drop_1_round_trip_test.go` | L | 3 | `docs/prd/drop-file-share.md` AC-I1~I3 의 재진술 — 검증 시나리오 표식과 `docs/test/e2e.md` 매핑 행이 소유한다. |
| `control-plane/test/e2e_f2_egress_boundary_test.go` | L | 8 | `docs/prd/approval-gate.md` AC-F2 의 재진술 — 같은 취지. |
| `control-plane/test/e2e_a2_dedicated_pod_test.go` | E | 1 | `pod name -> session id` 라벨 — 맵과 키 이름이 말한다. |
| `data-plane/cmd/agent/state_archive.go` | E | 1 | `scrollback` 라벨 — 변수 이름이 말한다. |

제거로 파일의 주석이 0줄이 된 범위(`leftover_sweep_test.go` L · `e2e_architecture_2_1_auxiliary_pod_test.go` E · `state_archive.go` E)는 원장에서 행을 뺀다 — 주석이 없는 파일은 등재 대상이 아니다(원장 형식 「범위 불변식」).

## 유지 목록

같은 사유를 공유하는 주석 묶음마다 필요 사유를 한 문장으로 적는다.

| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | L | 1 | 제거한 뒤 줄 끝에 남은 빈 주석 줄(`//`) — gofmt 이 정리하는 형태라 남기면 `gofmt -l` 이 이 파일을 찍는다. |
| `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` | L | 1 | 제거한 뒤 줄 끝에 남은 빈 주석 줄(`//`) — gofmt 이 정리하는 형태라 남기면 `gofmt -l` 이 이 파일을 찍는다. |
| `control-plane/test/e2e_drop_1_round_trip_test.go` | L | 1 | 제거한 뒤 줄 끝에 남은 빈 주석 줄(`//`) — gofmt 이 정리하는 형태라 남기면 `gofmt -l` 이 이 파일을 찍는다. |
| `control-plane/test/e2e_f2_egress_boundary_test.go` | L | 1 | 제거한 뒤 줄 끝에 남은 빈 주석 줄(`//`) — gofmt 이 정리하는 형태라 남기면 `gofmt -l` 이 이 파일을 찍는다. |

### `control-plane/internal/adapter/agent/auto_archive.go` (7줄 · 3묶음)

- `AutoArchiveTargetPath` — 자동 아카이브 URL 을 쓰는 경로가 컨트롤 플레인과 데이터 플레인 두 곳에 따로 있다는 사실은 두 구현이 어긋나면 자동 아카이브가 조용히 안 된다.
- `SetAutoArchiveTarget` — 서명이 덮는 헤더와 만료 시각이 그 URL 을 쓰는 주체만 알 수 있어, 호출부가 그 조건을 다시 맞추지 못하면 서명이 걸리지 않는다.
- `ClearAutoArchiveTarget` — 회수 뒤에도 URL 이 남으면 파드가 스냅샷 커밋 전에 자동 아카이브를 써서 "커밋된 스냅샷" 이라는 보장이 거짓이 된다.

### `control-plane/internal/adapter/agent/restore_state.go` (5줄 · 2묶음)

- `awaitingRestoreStatus` — 복구 대상 에이전트의 상태 문자열이 데이터 플레인과 따로 만들어져 있어, 한쪽만 고치면 복구 대상이 영원히 대기한다.
- `AwaitingRestore` — 알 수 없는 응답을 "아직 아니다" 로 접으면 복구가 영영 안 끝나고, 읽기 실패를 "아니다" 로 접으면 살아 있는 복구를 버린다 — 셋을 나눠 말해야 어느 쪽 손실인지 갈린다.

### `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` (4줄 · 2묶음)

- 캐시된 URL 만료 — 서명한 자격 증명보다 오래 살아 있으면, 서명이 무효가 된 URL 로 업로드가 성공해 아카이브가 조용히 깨진다.
- 실제 서명 만들기 — 경로 형식과 2시간 유효기간, 체크섬 없이는 S3 호환 끝점이 본 Accept 를 거절하므로 이 시험이 통과하려면 진짜 서명이 필요하다.

### `control-plane/internal/adapter/configmap/writes_only_here_test.go` (5줄 · 1묶음)

- 제약 C5 — 세션 기록이 이 패키지 밖에서 CAS·Lease 를 거치지 않고 쓰이면 되돌리기 규칙이 통째로 뚫린다; 시험이 envtest 안에서 그 불변식을 지킨다.

### `control-plane/internal/adapter/k8s/shell_security.go` (10줄 · 3묶음)

- `ShellUserID` — 컨테이너 안 사용자 이름이 숫자면 셸 프롬프트·git·`id` 가 서로 다른 사용자로 보여, 셸 세션의 권한이 헷갈린다.
- `shellSecurityContext` — 루트 파일 시스템을 쓰기 가능하게 둔 것은 의도다: 읽기 전용 루트에서는 일반 셸 사용이 `/tmp` 도 못 쓰고, 임의 명령을 돌리는 워크로드의 이미지가 바뀐다.
- `workloadPodSecurityContext` — fsGroup 이 없으면 state EmptyDir 와 그 안으로 복구되는 state 루트의 소유자가 셸 사용자와 달라, 복구가 권한 오류로 끝난다.

### `control-plane/internal/adapter/k8s/workload_pod_profile_test.go` (7줄 · 3묶음)

- `profileFile` — 워크로드 타입 이름을 적을 수 있는 파일이 이 패키지에 하나뿐이라는 규칙이 지켜져야 새 타입 추가가 분기 hunt 가 되지 않는다.
- 제약 C6 — 타입별 차이를 프로파일 한 곳에 모아 두는 규칙이 없으면 타입 하나를 늘릴 때마다 이름 비교를 한 군데씩 고쳐야 한다.
- 타입·프로파일 양방향 목록 일치 — 어느 한쪽에만 있는 항목이 생기면 파드가 프로필 없는 타입으로 나가거나, 카탈로그에 없는 타입을 프로필이 가리킨다.

### `control-plane/internal/api/monitor_reclaim.go` (29줄 · 5묶음)

- 거절 사유 목록 — 거절이 "어느 조건이 걸렸는지" 를 말하지 않으면 조사마다 이유를 다시 규명해야 하고, 세션·파드 식별자를 사유에 실으면 그 사유가 곧 비밀이다.
- grant 이 고정하는 것 — grant 는 "어느 파드를 허가했는지" 를 고정할 뿐 "누가 들고 갈 수 있는지" 를 고정하지 않는다; 그 판단은 아래 리스 확인이 한다.
- 리스가 곧 매니저 레인이라는 것 — 채팅 슬롯 리스를 쥔 것, 슬롯 claim 을 마운트한 코드x-manager 파드, 그 슬롯을 가리키는 리스, 이 셋이 함께 있어야 살아 있는 파드가 정확히 하나로 결정된다.
- 네 번째 사본(오너 세션 id) — 2026-12-03 에 쓰인 grant 하나가 12-21 에 이미 죽었고, grant 는 불변이어서 저장소 수정 없이 갱신할 방법이 없었다; 신원은 이름이 아니라 자리다.
- 거절 사유를 헤더로 — 거절이 서버 흔적을 남기지 않으면 모니터 라운드 로그의 "거절됨" 만 보고 열두 조건 중 무엇이 걸렸는지 밖에서 추측해야 한다; 본문이 아니라 헤더면 상태 코드만 읽는 클라이언트에도 닿는다.

### `control-plane/internal/api/monitor_reclaim_rotation_test.go` (22줄 · 5묶음)

- `rotationRecorder` — 통과한 매니저가 누구였는지를 그대로 기록해야 시험이 이름 하나를 고정하지 않고도 호출자의 신원이 서비스까지 왔음을 볼 수 있다.
- `rotationGate` — 회전은 "grant 가 옛 소유자를 기억하고 리스가 지금 소유자를 말하는" 상태로 보인다.
- 회전을 견딘 회수 — 슬롯 리스를 쥔 것이 매니저 레인이고, 회전 전에 쓰인 grant 가 그때 기록한 세션 id 때문에 만료되면 안 된다; 실제로 그런 grant 하나가 두 번 회전 뒤 죽어 20일 동안 파드가 앉아 있었다.
- 비소유자는 여전히 거절 — 회전 시험이 넘어가면 안 되는 경계: 슬롯 리스를 쥐지 않은 매니저 파드는 grant 가 무엇을 적든 매니저 레인이 아니다.
- 거절은 조건을 밝힌다 — 조건을 말하지 않은 거절은 매번 조사를 비용으로 만들고 실제로 15일간 그렇게 했다.

### `control-plane/internal/api/tool_approvals_test.go` (3줄 · 1묶음)

- AC-E2 — 도구 승인은 클로드 코드 세션 자신의 것이라 다른 세션 id 경로와 같은 규칙으로 묶여야 하고, 결정이 어느 호출에 대해 떼졌는지 없는지 거부해야 한다.

### `control-plane/internal/observability/metrics_test.go` (10줄 · 4묶음)

- 알 수 없는 라벨 접기 — 세션 id·파드 이름처럼 제한 없는 값을 라벨로 받으면 값 하나당 계열이 열려, 대시보드가 읽는 어휘를 오염시킨다.
- 알려진 라벨은 구분 유지 — 접기가 실제로 대시보드가 읽는 어휘까지 삼키면 조용히 잃는다.
- 0 값은 기록하지 않음 — 파드를 하나도 회수하지 않은 것은 사건이 아니라, 그런 관측이 없어야 노출이 "말 없는 관측" 을 남기지 않는다.
- nil 레지스트리도 쓸 수 있음 — 노출 여부를 정하지 않는 호출자가 그대로 쓸 수 있어야 하고, `main` 의 기본도 그것이다.

### `control-plane/internal/observability/trace_test.go` (65줄 · 12묶음)

- 파일 머리 — 이 시험이 패키지 안쪽에 있는 이유(span 의 부모·이름·속성 집합은 의도적으로 미노출이라 시험이 스팬을 되읽으려면 공개 면을 넓혀야 하고 그게 더 나은 절충이 아니다).
- W3C 예제 id — 실패가 여기서 새로 만든 값이 아니라 규격에 대해 읽히게 하려는 선택.
- `tracedPath` — 세션 id·작업 id·커서, 즉 스팬 이름에 쓰면 안 되는 세 가지를 실어 경로 자체를 시험 대상에서 빼는 이유.
- `recordingExporter` — 수집기 대역이며, 스팬이 닫힌 순서대로 도착하기 때문에 시험이 위치를 이름으로 가리킬 수 있다.
- `serveTraced` — `cmd/control-plane` 이 트레이서를 이렇게 배선한 그대로를 시험이 돌려야 배선 실수를 시험이 놓치지 않는다.
- 루트 미생성 — traceparent 없는 요청이 루트를 만들면 모든 헬스 프로브가 아무도 원하지 않은 트레이스를 내보내게 된다.
- 서버 스팬 하나 — 요청마다 하나, 경로가 아니라 라우트 이름으로, 그 안의 경계는 열린 자리 순서로 — 이 패키지가 깨부수는opaqt 한 스팬으로 되돌아가지 않게 하는 모양.
- 인코딩은 게이트의 형제 — 핸들러 자신의 컨텍스트에서, 게이트가 닫힌 뒤에 열린다.
- 속성은 스칼라만 — 턴 프롬프트나 헤더맵 같은 몸체 모양 값이 클러스터 밖에 스팬을 보관하는 수집기에 닿으면 안 된다.
- `ParseTraceparent` 거부 — 전부 0 인 id 를 받아들이면 아무도 해석할 수 없는 트레이스에 붙고, 미래 버전을 받아들이면 그 버전이 정하지 않은 필드를 읽는다.
- 하Hop 은 현 스팬을 부모로 — 나중에 데이터 플레인 에이전트를 계측할 때 같은 요청에 두 번째 트레이스를 시작하지 않게 하는 것.
- `tracestate` 는 그대로 — 벤더 상태는 이 프로세스가 해석할 것이 아니라, 게이트웨이가 기록한 샘플링 결정을 hop 에서 잃으면 안 된다.
- 샘플 안 된 트레이스 — 게이트웨이가 샘플하지 않기로 했으면 요청이 두 트레이스로 갈라지지 않아야 하고, 건너뛰는 것은 내보내기뿐이다.
- 상태 코드 — 기록기는 `WriteHeader` 와 `Write` 만 가로채므로, 상태 없이 본문만 쓰는 핸들러가 실제로 깨지는 경우다.
- 실패해도 End 는 한 번 — 오류 경로와 자체 defer 로 두 번 끝나면 트레이스 뷰에서 한 읽기가 두 개로 보인다.
- OTLP JSON 의 64비트 — 수집기가 거절하는 페이로드 계약이고, 끝난 스팬이 실패하지 않았다면 상태를 명시하지 않는다.
- 콜론 뒤 따옴표 — JSON 숫자는 여기서 소수점 아래 자릿수를 잃는다.
- 트레이스 경로 접합 — 환경변수의 기본 URL 에 `/v1/traces` 를 붙이는 관습이라, 운영자가 수집기 루트를 적었을 때 잘못된 경로로 보내지 않아야 한다.
- 내보내기는 버리고 막지 않는다 — 포화 규칙: 수집기가 멈췄을 때 API 는 스팬을 잃어야지 요청을 막지 않는다.
- 배치 한 번 내보내기 — 경로·콘텐츠 타입·본문까지 전체 경로를 대역 수집기로 시험한다.

### `control-plane/internal/repoaccess/stored_format_test.go` (7줄 · 1묶음)

- 제약 C2 — 되살아 있는 저장소 목록을 읽지 못하면 승인된 저장소가 조용히 사라진다; fixture 는 이름의 날짜에 그날 쓴 DB 파일 그대로여야 하며 새로 만들거나 지우지 않는다.

### `control-plane/internal/service/create_detached_test.go` (11줄 · 4묶음)

- `ctxHonouringOrchestrator` — 이미 끝난 컨텍스트의 `Start` 를 실패시키고 파드까지 회수해야, 실제 오케스트레이터의 `waitReady` 와 같은 일이 재현된다.
- 생성 중 호출자 이탈 — 프록시가 타임아웃으로 요청을 끊어도 프로비저닝을 중단하면 안 된다; 세션은 저장소에 남고 `List` 로 발견된다.
- 복구 중 호출자 이탈 — 이미지나 노드를 기다리는 복구 파드를 회수하면 안 된다; 세션은 살아나고 다음 호출이 찾는다.
- 온디맨드 스냅샷 — 턴을 비우고 큰 아카이브를 스트리밍하는 중 호출자가 떠나도 스트림을 끊으면 안 된다; 세션은 스냅샷된다.

### `control-plane/internal/service/lost_pod_recover_test.go` (48줄 · 10묶음)

- `unreadablePodOrchestrator` — RBAC 거부·API 서버 불가·타임아웃을 `Gone` 과 구분해야 " 확실히 사라졌다" 와 " 아무도 말할 수 없다" 를 갈 수 있다.
- `strandedFixture` — 커밋된 스냅샷을 들고 있지만 워크로드 파드가 사라진 세션 — 노드가 회수된 뒤 남는 상태.
- 노드 회수 — 파드는 사라졌고 컨트롤 플레인은 통보받지 못해, 기록은 그 파드를 살아 있는 것으로 남긴다.
- AC-C5/AC-B4 — 유랑 세션은 자기 id 로 되돌아온다; 기록이 메타데이터의 유일한 사본이라 복구가 삭제를 요구하지 않고 제자리에서 복원한다.
- 살아 있는 세션은 유랑이 아니다 — 복구하면 살아 있는 세션을 부수므로 이미 존재로 거절한다.
- 읽을 수 없는 파드는 사라진 파드가 아니다 — 거부나 타임아웃은 증거가 아니므로 id 를 거절하고 기록을 그대로 둔다.
- 다른 테넌트의 기록 위 복구 금지 — 되살린 id 가 다른 테넌트의 살아 있는 세션을 넘겨줄 수 없다.
- 동시 복구 — 같은 유랑 id 를 두 클라이언트가 복구하면 세션 락이 직렬화해 하나만 이기고 나머지는 거절한다.
- `newWedgedPreparingSession` — 원본 파드가 사라져 준비 트랜잭션이 영영 못 풀리는 상태.
- AC-C5 준비 중단 — 준비가 닫은 장벽이 사라진 파드에 함께 갔으므로, 파드가 사라짐을 확인한 뒤에는 트랜잭션을 지운다.
- 살아 있는 파드에 대한 같은 실패는 진짜 실패 — 트랜잭션을 남겨 도달 가능한 파드를 조용히 버려 둔 트랜잭션 뒤에 가두지 않는다.
- 읽을 수 없는 파드 상태는 준비를 풀지 않는다 — 거부나 타임아웃은 파드가 사라졌다는 증거가 아니므로 트랜잭션과 오류가 모두 남는다.
- `newLostPodRecoverService` — 에이전트 호출이 늘 실패하는 서비스여야 읽기가 유랑 파드 처리로 도달한다.
- AC-C5/AC-B5/AC-B4 — 자동 아카이브가 없으면 유랑 기록도 정리된다: 그 아래 아무것도 서비스되지 않고 메타데이터도 유일한 사본이 아니다.
- 복구할 것이 없으면 남은 것을 소모하지 않는다 — 커밋되지 않은 아카이브의 id 는 not found 로 보고하고 기록은 그대로 둔다.
- 거절된 승인은 실패한 복구 — 유랑 기록이 그대로여서 거절된 시도가 세션에 아무것도Costs 않는다.

### `control-plane/internal/service/reaper_stuck_test.go` (11줄 · 5묶음)

- `failingSnapshotManager` — 같은 원인으로 매번 실패하는 스냅샷은 oversized 아카이브나 에이전트 마감처럼, 재시도가 바뀌는 것이 없다.
- 멈춘 스냅샷 — 원인을 바꿀 수 없는 스냅샷은 다른 WARN 으로 묻히지 말고 보이는 신호가 되어야 한다; 남은 파드가 실패가 이어지는 동안 노드를 붙든다.
- 임계값 아래는 불운이지 멈춤이 아니다 — 두 경우를 같은 신호로 보면 알람이 조용히 울린다.
- 재시도 성공 — 원인이 고쳐지면 게이지가 저절로 내려가야 알람이 켜진 채 남지 않는다.
- 떠난 세션은 잊는다 — 올라가기만 하는 게이지가 신호가 아니므로, gone 이 된 세션은 세지 않는다.
- 누군가 세션을 쓴다 — 다음 유휴 구간은 즉시 시도된다.

### `control-plane/internal/service/shutdown.go` (9줄 · 3묶음)

- `provisioningRounds` — 생성·복구 라운드는 호출자와 분리되어 있어, 프로세스가 끝나도 라운드를 끝내는 다른 주체가 없다; 기록을 못 쓴 라운드의 파드는 아무도 회수하지 않는다.
- `detach` — 컨텍스트는 호출자보다 길고 서비스보다는 짧아야 한다; 반환 함수는 라운드가 넘기는 것을 회수한 뒤에 실행되어야 한다.
- `Shutdown` — 진행 중 라운드를 취소하고 새 라운드를 거절하고, 취소된 라운드가 파드를 회수하거나 컨텍스트가 끝날 때까지 기다린다.

### `control-plane/internal/service/shutdown_test.go` (1줄 · 1묶음)

- 종료 후 파드 부재 — `Shutdown` 이 돌아온 뒤 프로세스가 나갈 수 있는 건 파드가 이미 회수됐다는 뜻이다.

### `control-plane/internal/service/stale_pod_census_test.go` (7줄 · 3묶음)

- census 는 알림이 읽는 수치다 — 스윕이 한 번도 보지 못한 종류도 0을 말해야 한다; 계열이 사라지면 "데이터 없음" 이 되어 멈춘 스윕과 구분되지 않는다.
- 0 을 담는다 — 본문만 남는 종류는 없어야 한다.
- 메트릭 없는 census — 스캐너는 단독으로 쓸모가 있고 nil 레지스트리가 답을 바꾸지 않는다.

### `control-plane/internal/session/lane_test.go` (6줄 · 2묶음)

- AC-N11 — 레인을 언급하지 않은 요청은 사람의 채팅에 관한 것이고, 레인이 아닌 것은 기본값 처리하지 않고 거절한다 — 레인 이름을 잘못 쓰면 채팅을 지켜보는 줄 아는 클라이언트가 된다.
- `IsDefault` — 호출이 페어 생기기 전의 경로를 탈지 결정하므로 빈 레인과 부모 레인이 일치해야 한다.

### `control-plane/internal/session/stored_format_test.go` (10줄 · 4묶음)

- 제약 C2 — 이전 이미지가 쓴 매니페스트를 지금도 읽어야 동결된 세션을 복구할 수 있다; fixture 는 언제나 새 포맷 옆에 추가한다.
- 작성 주체 — 인코딩을 쓴 코드가 바뀌면 fixture 를 다시 만들지 말라고 못 읽게 되는 이유.
- `doubleMemory` — 메모리 배수를 쓰기 전과 같은 매니페스트가 어떻게 읽히는지를 보여 준다.
- 아카이브 키 — 동결된 세션이 같은 키 아래에서 다시 찾아져야 한다.

### `control-plane/test/drop_orchestrator_test.go` (2줄 · 2묶음)

- 파일 머리 — drop 파일 전달이 켜졌을 때의 헬퍼 파드 모양이 어느 요구(AC-I2)에서 왔는지.
- 경계 — drop 은 헬퍼 파드가 나가는 곳이라 워크로드 파드의 경계가 그대로여야 한다.

### `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` (31줄 · 5묶음7줄 · 5묶음)

- `PodRoleWorkload` — 배포된 파드 스펙이 쓰는 표기이며, 가져오지 않는 이유는 다른 셋과 같다.
- `helperPodsFor` 는 못 쓴다 — 항상 헬퍼 역할로 좁아지고, 이 파일이 비교하는 것은 같은 라벨 쿼리를 두 폭으로 보는 것이다.
- 대조군 — 삭제가 정말 무엇을 회수했는지.

### `control-plane/test/e2e_auth_pool_2_exhausted_test.go` (2줄 · 2묶음)

- 파일 머리 — 슬롯이 고갈된 상태의 요구(시나리오 2).
- 거절된 생성이 남긴 것 — 이 종류의 모든 세션이 이 시험이나 다른 스위트가 만든 것이고 각자 슬롯을 쥔다.

### `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` (11줄 · 4묶음11줄 · 4묶음)

- 파일 머리 — 상태 루트와 그 안의 워크스페이스, 볼륨은 상태 루트의 부모에 붙는다.
- exec 로 넣는다 — 대역 제공자는 도구를 실행할 수 없어 이 파일의 검사 경계가 그 벽이다.
- 읽기로 복구 — 복구와 다음 실행을 별도 사건으로 두어야 argv 탐침이 프롬프트 전 파드에 붙는다.
- 버퍼 — 답이 도착하면 버퍼가 가라앉고 아래 두 읽기가 같은 커서를 본다.
- `waitPodReclaimed` — 기본 30초 종료 유예를 넘어 파드가 없어질 때까지 기다린다.

### `control-plane/test/e2e_codex_4_tool_surface_test.go` (5줄 · 3묶음)

- 파일 머리 — 코드엑스 워크로드의 도구 표면 요구(시나리오 4).
- `execInAgent` — 코드엑스 파드는 사이드카가 있어 API 서버가 기본값을 고르지 않는다.
- 살아 있는 HOME — 빌드가 돌린 사본이 아니라 파드가 부팅한 HOME 를 보지 않으면, 시작 때 파드가 다시 쓴 관리 설정을 놓친다.

### `control-plane/test/e2e_drop_1_round_trip_test.go` (5줄 · 3묶음5줄 · 3묶음)

- 파일 머리 — 드롭 파일 공유 요구.
- 첫 호출 — 승인 대기가 없어 f3 보다 짧아도 되지만 첫 CLI 기동은 러너마다 길다.
- 파일 위치 — 도구 인자에는 이 경로만 실린다.
- 보관함 — 받는 사람이 쓰는 것과 같은 받기 API 로, 세션 MCP 를 거치지 않는다.
- AC-I3 — 승인을 기다린 적이 없고 두 호출 모두 대기 마커 없이 끝났다.

### `control-plane/test/e2e_f2_egress_boundary_test.go` (4줄 · 3묶음4줄 · 3묶음)

- 파일 머리 — 승인 게이트의 네트워크 경계가 배포된 SUT 에서 실제로 지켜지는지.
- `/dev/tcp` — 프로토콜을 말하지 않고 연결만 보므로 판정은 연결 그 자체다.
- 대조군 먼저 — 제한되지 않은 파드에서 먼저 연결돼야 제한된 파드의 거절이 무언가를 증명한다.

### `data-plane/claude-runner/monitor.test.mjs` (4줄 · 2묶음)

- 증명·토큰 — SDK 가 이 설정을 CLI 명령줄에 올리므로 환경에 남는다.
- 늦은 진행 줄 — 턴은 답을 기다리므로 늦은 진행 줄은 아무것도 바꾸지 않는다.


### `data-plane/claude-runner/runner.mjs` (39줄 · 5묶음)

- 파일 머리(1~23) — 러너의 CLI 계약(플래그·환경변수 상한·`--` 구분자·HOME·`-mode monitor` 분기)이라 PRD 만으로는 복원되지 않는다; 어떤 호출이 세션 MCP 를 거치지 않고 사람 결정을 기다리는지가 여기서만 읽힌다.
- `transcriptExists` — 조회가 실패하면 " 아직 없다" 와 " 알 수 없다" 를 갈 수 없으므로 그대로 재개 시도시키고 CLI 가 보고하게 한다.
- `checkCli` — SDK 가 설치된 CLI 를 사설 프로토콜로 몰기 때문에 둘은 같은 릴리스여야 한다.
- 소유자 결정 훅 — 훅은 "물어라" 만 말하고 허락·거부하지 않는다; 정책 거부는 `canUseTool` 에서 그대로 남고 settings 의 deny 규칙도 손대지 않는다(2026-11-16 실측).
- `runTurn` — 대화가 시작되면 회차 id 를 즉시 받아 두어야 뒤에서 실패해도 다음 재개가 그 대화를 다시 찾는다.

### E 표면

- `control-plane/internal/service/manager_test.go` — 스냅샷은 이미 원래 파드를 멈췄다.
- `control-plane/test/e2e_a2_dedicated_pod_test.go` — 배선 계약만 단언하고 클러스터 절반은 배포된 클러스터가 필요하다.
- `control-plane/test/e2e_a3_pod_reclaim_test.go` — 파드는 동결 전에 존재한다.
- `control-plane/test/e2e_a3_pod_reclaim_test.go` — 완전히 지워졌다: 자원이 회수됐다.
- `control-plane/test/e2e_a3_pod_reclaim_test.go` — 삭제가 접수됐다(종료 중): 회수가 진행 중이다.
- `control-plane/test/e2e_c1_atomic_state_test.go` — 기본 경로: 읽기·쓰기가 세션을 감싼다.
- `control-plane/test/e2e_c2_read_branches_test.go` — 셸이 말했다(최소한 프롬프트는).
- `control-plane/test/e2e_d5_idle_definition_test.go` — 읽기만, 쓰기 없음.
- `control-plane/test/e2e_e1_workload_type_test.go` — 배선 계약만 단언하고 클러스터 절반은 배포된 클러스터가 필요하다.
- `control-plane/test/e2e_e6_credential_placement_test.go` — 배선 계약은 create 가 단언하고 나머지는 클러스터가 필요하다.
- `control-plane/test/e2e_state_api_5_wire_validation_test.go` — API 절반은 단언했고 파드 절반은 배포된 클러스터가 필요하다.
- `data-plane/cmd/agent/checkpoint.go` — 입구가 닫혔고 트리가 멈췄다.
- `data-plane/cmd/agent/checkpoint.go` — 아카이브는 다 스트림됐고 중단·회수만 남았다.
- `data-plane/cmd/agent/checkpoint.go` — 컨트롤 플레인의 세대.
- `data-plane/cmd/agent/checkpoint.go` — 워크를 위해 멈춘 pid, 중단 시 재개한다.
- `data-plane/cmd/agent/codex_attachments_test.go` — 파일마다 다른 다이제스트.
- `data-plane/cmd/agent/main_test.go` — 여전히 200 을 답해야 한다.
