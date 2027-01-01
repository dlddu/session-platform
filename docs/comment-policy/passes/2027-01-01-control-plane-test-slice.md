# 2027-01-01 주석 필요성 판정 — control-plane 시험 축 슬라이스 (167줄: 제거 2 · 유지 165)

reconciler task `rct_20261221-0001` · ToBeModel `tbm_session-platform-comment-necessity`
definition 「판정 슬라이스」의 400줄 예산 안에서 **L 표면 2행 · 167줄**(판정 167 = 유지 165 + 제거 2)을 가져왔다.

## 범위

| 표면 | 행 | 범위 | 줄 | 제거 | 유지 |
| --- | --- | --- | ---: | ---: | ---: |
| L | `control-plane/test/e2e_a3_pod_reclaim_test.go` · `e2e_c1_atomic_state_test.go` · `e2e_c2_read_branches_test.go` · `e2e_d5_idle_definition_test.go` · `e2e_e1_workload_type_test.go` · `e2e_e6_credential_placement_test.go` · `integration_test.go` | 114 | 2 | 112 |
| L | `control-plane/internal/service/manager_test.go` | 53 | 0 | 53 |

이 8개 파일은 대상 레포의 열린 PR 136건이 고치는 파일과 겹치지 않는다 (교집합 0) —
`control-plane/test/e2e_a2_dedicated_pod_test.go` 만 열린 PR #606 (형제 task `rct_20261121-0002`) 이 손대므로
이번 슬라이스에서 뺐고, `web/src/` 2개 파일은 열린 PR #561 (형제 task `rct_20261222-0002`) 의 원장 행에
이미 `완료` 로 닫혀 있어 이번 슬라이스 밖이다.

## 제거 목록 (2건)

| 표면 | 위치 | 지운 주석 | 유형 | 사유 |
| --- | --- | --- | --- | --- |
| L | `control-plane/test/integration_test.go` | `// TODO(kind): replace the stubs below with adapters pointed at the kind` | ④ 작업 흔적 | 「무엇을 언제 kind 로 갈아꿀지」 라는 미완료 작업 서술이다 — 남은 문장이 지금 무엇이 진짜 구현이고 무엇이 stub 인지 말하므로, 지워도 독자가 잃는 판단 근거가 없다. |
| L | `control-plane/test/integration_test.go` | `// cluster brought up for the integration job. The ConfigMap state store` | ④ 작업 흔적 | 같은 작업 서술의 둘째 줄이다 — 첫 줄과 한 덩어리라 함께 걷는다. |

## 유지 목록 (165줄)

같은 사유를 공유하는 주석 묶음마다 필요 사유 한 문장을 적는다.

### `control-plane/test/e2e_a3_pod_reclaim_test.go` (L 3줄)

- **회수 대기 시각과 시나리오 근거 3줄** — pod 종료 유예 30초를 넘긴 뒤에야 회수를 포기한다는 판단과 그것이 어느 시나리오의 요구인지는 코드에 없다 — 지우면 독자가 왜 30초를 기다리는지, 어느 문서가 이 회수를 요구하는지 알 수 없다.

### `control-plane/test/e2e_c1_atomic_state_test.go` (L 8줄)

- **단일 승자 증명 경로 8줄** — 버스트가 탐지기로 작동하는 이유(서비스가 두 복제본에 퍼뜨리고, 복제본별 메모리 저장소였으면 절반이 404로 보인다)와 `callSession` 이 실패 대신 에러를 돌려주는 이유(여러 goroutine 에서 호출되므로 `t.Fatal` 은 시험 goroutine 에 남아야 한다)는 코드 형태만으로는 드러나지 않는다.

### `control-plane/test/e2e_c2_read_branches_test.go` (L 5줄)

- **셸 첫 읽기 대기 기준 5줄** — 새로 뜬 bash 는 프롬프트를 고정된 시각에 내지 않으므로 첫 읽기 결과를 단언하면 안 되고 셸이 말할 때까지 기다려야 한다는 판단, 그리고 idle 분기가 도달 불가라서 등록만 되어 있다는 사실은 저장소 문서 밖에서 확인되지 않는다.

### `control-plane/test/e2e_d5_idle_definition_test.go` (L 7줄)

- **`lastAccess` 측정 방식 7줄** — 이 읽기 자체가 클라이언트 I/O 라서 위에서 단언한 시각을 앞당긴다는 사실, 그래서 `GET` 으로 `lastAccess` 를 샘플링해도 측정 대상이 흔들리지 않는다는 근거는 코드가 아니라 이 주석에만 있다.

### `control-plane/test/e2e_e1_workload_type_test.go` (L 19줄)

- **종류 계약과 승인 게이트 폐기 19줄** — `approval-gated` 가 타입이었다가 승인 게이트 역량으로 바뀐 뒤 미지의 값을 거절해야 하는 이유, `Create` 가 pod 의 Ready 보고 뒤에야 돌아오고 그 준비가 에이전트·자격 증명 프록시 사이드카를 필요로 하며, kind SUT 가 K3s MCP 토큰을 주지 않아 `exec` 이 어느 컨테이너를 겨냥할지 정해야 하는 이유는 코드만으로는 알 수 없다.

### `control-plane/test/e2e_e6_credential_placement_test.go` (L 57줄)

- **자격 증명 배치·권한 계약 57줄** — 제공자 주소와 토큰을 메인 컨테이너가 아니라 세션 파드의 자격 증명 프록시 사이드카가 담고 그 토큰이 환경변수가 아니라 인자로 전달되어 명령줄과 `/proc` 에 남지 않는다는 계약, Secret 조회가 내장 `view` 롤로 막혀 그래서 읽는 대신 `SubjectAccessReview` 에 물어야 하는 이유, 클러스터 접근 없는 실행은 이 분기를 건너뛰어야 한다는 실행 규칙은 코드의 분기만으로는 알 수 없다.

### `control-plane/test/integration_test.go` (L 13줄)

- **통합 하네스 계약 13줄** — 셸 마커를 런타임에 만들기 때문에 PTY 에코가 typed 입력과 같아질 수 없다는 사실, 아카이브 왕복이 이 프로세스 안의 메모리 저장소로 이어져 S3 이 필요 없는 이유, 그리고 스냅샷이 제품 전이이고 유휴 회수자가 그 전이를 밟는다는 구분은 코드가 아니라 이 주석에만 있다.

### `control-plane/internal/service/manager_test.go` (L 53줄)

- **세션 상태 전이·정리 계약 53줄** — 읽기가 유휴 세션을 곧장 재개하고 쓰기가 그 대칭을 따르며, 정지·삭제·스냅샷이 lifecycle Lease 를 공유해 경쟁자가 넘겨받을 수 없다는 사실, 그리고 실패하는 셸·복원·저장소 경로가 롤백을 요구한다는 계약은 코드의 분기만으로는 알 수 없다.

## 이 패스가 닫지 않은 것

- 원장 L 표의 미판정 잔여(행 기준) — 열린 형제 판정 PR 이 `완료` 로 올리는 행과, 파일이 겹치는 열린 PR 이 손대는 행.
- D·E 표면 미판정 잔여 — 표면별 원장 행 단위.
- `control-plane/test/e2e_a2_dedicated_pod_test.go` — 열린 PR #606 이 손대는 파일이라 이번 슬라이스 밖.
- `web/src/app/SessionCard.tsx` · `web/src/screens/Workspace.tsx` — 열린 PR #561 의 원장 행이 이미 `완료` 로 닫혀 있다.
