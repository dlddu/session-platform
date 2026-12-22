# 2026-12-22 · control-plane-test-web-slice

> `dlddu/session-platform`@main `ecf0262`(#419) 기준 **L 표면 11개 파일 197줄**의 주석 필요성 판정 기록이다.
> 판정 대상 197줄 → **제거 2줄 · 유지 195줄**. 제거 사유는 「작업 흔적」 하나뿐이고, 나머지는 필요 사유를 한 문장으로 댈 수 있어 유지했다.
> 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

원장 L 표의 세 행이 두 행씩 나뉜다 — 열린 PR 136건이 손대지 않는 파일만 떼어 이번 슬라이스로 가져갔고, 열린 PR 이 손대는 파일은 미판정 행으로 남는다.
원장 행은 경계가 아니라 파일 집합으로 나눠도 「행 사이 파일 집합은 서로소, 합집합 = 실측 파일 집합」 불변식은 그대로다.

| 원장 행 (이전) | 이번 슬라이스 (가져감) | 남는 미판정 행 |
|---|---|---|
| `control-plane/test/` 24개 파일 432줄 `9464c857e4bd` | 8개 파일 114줄 `67179689ec2e` | 16개 파일 316줄 `69555abb86ad` |
| `web/src/` 4개 파일 67줄 `88afba540bc5` | 2개 파일 30줄 `88163f828b31` | 2개 파일 37줄 `c189490b5742` |
| `control-plane/internal/service/` 6개 파일 616줄 `e73b8ad9ceb0` | 1개 파일 53줄 `e658b7953116` | 5개 파일 563줄 `d58056e1560d` |

## 제거 목록 (2줄)

| 범위 | 제거한 것 | 이유 |
|---|---|---|
| `control-plane/test/integration_test.go` | 「TODO(kind): replace the stubs below with adapters pointed at the kind」 + 「cluster brought up for the integration job. The ConfigMap state store」 2줄 | **작업 흔적** — 무엇을 언제 kind 로 갈아꿀지라는 미완료 작업 서술이다. 남은 문장(「already runs against a fake clientset here, so its contract is exercised in-process; only the pod orchestrator and the archive checkpointer remain stubs.」)이 지금 무엇이 진짜 구현이고 무엇이 stub 인지 말하므로, 지워도 정보가 줄지 않는다. |

## 유지 목록 (195줄)

| 범위 | 필요 사유 한 문장 |
|---|---|
| `e2e_a2_dedicated_pod_test.go` 의 「docs/prd/architecture.md, docs/test/architecture.md scenarios 1·2.」 | 이 시험이 어느 명세의 시나리오를 통제하는지 가리키는 포인터 — 명세 문서를 고칠 사람이 여기서 출발한다 |
| `e2e_a3_pod_reclaim_test.go` 의 「Poll past the pod's termination grace (k8s default 30s) before giving up.」 + 명세 포인터 | k8s 종료 유예(기본 30초)가 지나기 전에 폴 삭제를 재시도하면 되돌아오므로 유예를 넘긴 뒤에야 판정해야 하는 사실 — 이 조건을 모르면 타임아웃을 증명 실패로 오해한다 |
| `e2e_c1_atomic_state_test.go` 의 hermetic single-winner 증명 설명·Service 부하 분산·`callSession` 의 오류 반환 | 단일 승자가 성립하는 이유가 hermetic envtest 가 아니라 Service 가 두 복제본에 부하를 흘린다는 구조에 있고, `callSession` 이 실패 대신 오류를 돌려주기 때문에 goroutine 에서 호출해도 안전한 이유 — 이 두 가지를 모르면 단언을 고칠 때 증명이 깨진다고 잘못 판단한다 |
| `e2e_c2_read_branches_test.go` 의 프롬프트 스케줄링·idle 분기 미검증 등록·명세 포인터 | 새 bash 의 프롬프트 출력이 고정 주기가 아니므로 첫 read 를 기다려야 하고, idle 분기는 지금 미검증으로 등록되어 있다는 사실 — 둘 다 단언을 지우거나 기다림을 줄일 때 필요한 전제다 |
| `e2e_d5_idle_definition_test.go` 의 샘플링 뒤 사전 확인 순서·GET 은 접근이 아니라는 사실·명세 포인터 | `lastAccess` 를 읽는 GET 이 자체로 접근이라 접근 시각을 갱신하므로 사전 확인이 샘플링 뒤에 와야 측정값이 흔들리지 않는다는 사실 — 순서를 바꾸면 idle 정의 자체를 잘못 측정한다 |
| `e2e_e1_workload_type_test.go` 의 approval-gated 타입 폐기 배경·Create 의 Ready 대기·pod 수를 배포 사실의 지표로 쓰는 이유·credential-proxy 사이드카·kind SUT 의 토큰 부재·명세 포인터 | 미지의 workloadType 을 거절하는 계약이 어디서 왔는지(승인 게이트가 타입이 아니라 capability 로 바뀐 일), 파드 수와 사이드카 Ready 가 곧 배포 성공의 증거인 이유, kind SUT 가 claude-code 에 K3s MCP 토큰을 주지 않는다는 사실 — 각 단언이 무엇을 증명하는지 알 수 있는 전제들이며, 이들을 모르면 통과한 단언을 실패로 오독한다 |
| `e2e_e6_credential_placement_test.go` 의 자격증명 배치·사이드카 격리·K3s MCP 토큰·플러그인 시드·루프백 주소·선택적 CA·positional 인자 전달·SubjectAccessReview·Secret 실측·RBAC view 역할·클러스터 없는 SUT의 절반 생략·명세 포인터 | 자격증명은 세션 파드의 지정 컨테이너 하나에만 놓이고 credential-proxy 사이드카만 K3s MCP 토큰과 플러그인 시드를 갖는다는 배치 계약, 비밀값을 커맨드라인에 새지 않게 positional 인자로 넘기는 이유, 권한의 최종 답이 SubjectAccessReview 라는 사실, Secret 을 직접 읽는 대신 클러스터 Secret 과 대조하는 이유 — 배치·권한·노출 셋의 계약을 실험이 통째로 고정한다 |
| `integration_test.go` 의 opt-in 하네스 안내·ConfigMap 저장소만 실제 구현·PTY 에코 비결정성·스냅샷은 Service 직접 호출 | 이 패키지가 `make test-integration` 로만 도는 opt-in 해피패스 하네스이고 무엇만 진짜 구현인지, PTY 에코가 런타임에 찍혀 단언이 containment·eventually 여야 하는 이유, 스냅샷 경로가 제품 경로가 아니라 Service 직접 호출인 사실 — 이 세 가지를 모르면 테스트가 왜 느리고 왜 느슨한 단언인지 설명할 수 없다 |
| `web/src/app/SessionCard.tsx` 의 MaxIdle 사본·레이아웃만 맞춘 사실·동결 어휘의 공통성·testid/data-* 계약·정적 플레이스홀더 | `MaxIdle` 가 제어면 상수의 사본이며 어느 게이트도 둘을 대조하지 않는다는 사실, 이 컴포넌트가 구조를 건드리지 않고 레이아웃만 맞춘다는 사실, 동결 어휘가 모든 타입에 공통이라는 사실, `testid`/`data-*` 가 e2e spec 이 쓰는 키라는 사실, 지표가 아직 없는 자리에는 정적 플레이스홀더가 놓인다는 사실 — 화면을 고치는 사람이 무엇을 바꿔야 하고 무엇을 건드리지 말아야 하는지를 정한다 |
| `web/src/screens/Workspace.tsx` 의 커서 UTF-8 경계 전제(AC-E3)·AskUserQuestion 대기(AC-E2)·보조 파드(AC-F4/F2)·에이전트 줄(AC-J7)·SSE/JSON read 추월 시 generation guard·byte cursor·read 요청의 shell loop·catch-up 유지·질문 대기 폴링·lane 스킬 파일 미수신 신호·소스 close 순서·AC-N11 한 파드 두 레인·폴링 주기·workloadType 별 상호작용 모델 | 화면이 어떤 계약에 묶여 있는지 — 커서 경계 전제, 질문 대기 프로토콜, 보조 파드 표면, 에이전트 줄 규약, SSE 가 JSON read 를 추월했을 때의 generation guard·byte cursor 규약, read 요청이 shell loop 과 catch-up 에 남는 이유, 폴링이 재시도하는 방식, 레인 스킬 파일 미수신이 유일한 신호라는 사실, 소스를 reset 이전에 닫아야 하는 이유, 한 파드가 레인 둘을 돌릴 때의 제약, workloadType 별로 상호작용 모델이 갈리는 사실 — 중 하나라도 빠지면 고치는 사람이 화면 분기를 잘못 만든다 |
| `control-plane/internal/service/manager_test.go` 의 AC 매핑과 시험 이름, stub 이 모델링한 실패 모드(`commitThenErrorStore`·`deleteBeforeRestoreCASStore`·`failingAgent`·`reachTrackingOrchestrator`·`newServiceWithStore`), Lease 수명 규칙, 삭제 순서와 재시도 안전성 | 각 시험이 어떤 AC 를 지키는지와 어떤 실패 모드를 stub 이 대신 흉내 내는지(결과가 모호한 업데이트·메타데이터 소실·에이전트 I/O 실패·셸 도달 실패)를 알아야 이 stub 이 왜 필요하고 무엇을 증명하는지 판단할 수 있고, Lease 을 잃으면 진행 중 Stop 이 취소되고 메타데이터가 보존되므로 새 소유자가 이어받을 수 있다는 규칙을 모르면 삭제 순서를 잘못 고친다 |
