# 2026-12-18 — 세션·레인·작업 요청 축 주석 필요성 판정 (rct_20261111-0001 · 재판정)

`tbm_session-platform-comment-necessity` 의 판정 슬라이스다. 2026-11-11 트리거(#227)가 만든 원장
신규 2행(`control-plane/internal/service/lost_pod_test.go` · `control-plane/test/client_orchestrator_gone_test.go`)과,
그 옆의 **세션 레인(lane)·레인 재고·도구 승인·메모리 등급·매니페스트·작업 요청** 축에서, 모델 정의
「판정 슬라이스」의 규칙대로 **파일이 실제로 겹치는 열린 PR이 손대는 덩어리만 뺀** 뒤 남은 **15개 행**을
**283줄** 읽어 판정했다.

**판정 결과 — 283줄 판정, 제거 31 · 유지 252.**

이 패스는 **주석이 아닌 줄의 내용을 하나도 바꾸지 않았다** — 제거는 전부 주석 줄에서만 일어났고,
코드 변경은 없다(`gofmt -l control-plane/` 출력 없음).

`control-plane/test/auto_archive_orchestrator_test.go` 는 주석이 0줄이 되어 **원장 행 자체를 제거**했다
(등재된 범위에 주석이 없는 파일은 R1·R4 전수 대조에서 빠진다 — 원장 행을 0줄로 두는 대신 행을 없앤다).

## 앞선 판정(2026-12-10) 대비 무엇이 바뀌었는가

2026-12-10 패스는 같은 행을 20개·400줄로 판정했다. 그 뒤 대상 `main` 이 73커밋을 진행하며
`work_request_test.go` 가 `postWorkRequest` 에서 `postReviewAnswer` 로 개명·재작성되었고,
`service/lane.go` 에 `ReadLaneTurn` doc 이 늘었다. 그래서 **제거 대상을 새 문장으로 다시 잡았다** —
개명된 `postReviewAnswer` doc(`postWorkRequest` doc 의 대체본)도 선언 재진술이라 지웠다.
또한 그 시점에 열린 PR 이 손대지 않았던 파일이라도 **지금** 열린 PR 이 손대면 그 덩어리는 뺀다
(정의 「좁히는 사유가 아닌 것」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」).

## 무엇을 제거했는가

지배 형태는 셋이다 — **선언·코드 재진술**(doc 의 첫 문장이 함수·필드 이름이 말하는 그대로),
**단언 재진술**(주석이 바로 아래 단언문이 그대로 말하는 것), **AC·문서의 사본**(AC-B5 축자를 인용한 서술).

| 자리 | 제거한 이유 |
| --- | --- |
| `control-plane/internal/adapter/k8s/manager_work_db_test.go` · 「두 번째 레인이 없는 타입」 | 조건문 분기가 그대로 말한다 — 선언 재진술 |
| `control-plane/internal/api/work_request_test.go` · `workServer`·`workRow` doc | 가짜·픽스처의 정체가 이름과 본문 그대로 말한다 |
| `control-plane/internal/api/work_request_test.go` · `postReviewAnswer` doc | `postWorkRequest` doc 의 개명된 대체본 — 서명이 말하는 그대로 말하는 선언 재진술 |
| `control-plane/internal/api/work_request_test.go` · 「가장 최근 턴」·「본문이 URL 의 다른 작업을 노릴 수 없다」·「턴 하나만 늘었다」·「턴 2 가 최신」·「저장소가 더 새 턴을 만들었다」·「`open=true` 축소」 | 여섯 곳 모두 바로 아래 단언문이 그대로 말하는 곳이다 — `open=true` 의 의미는 정본(`control-plane/internal/api/work.go` 의 `listWorkTurns` doc)이 이미 말하고 있다 |
| `control-plane/internal/service/lane.go` · `ReadLane`·`ReadLaneTurn`·`laneIO` doc | 서명이 말하는 그대로 — 선언 재진술 |
| `control-plane/internal/service/lane_test.go` · 두 단언 위 주석 | 단언문이 그대로 말한다 |
| `control-plane/internal/service/lost_pod_test.go` · 「파드가 사라진다」 | `orch.Stop` 호출이 그대로 말하는 그대로 |
| `control-plane/internal/service/tool_approvals_test.go` · 「평범한 쓰기는 그대로」 | 단언문이 그대로 말한다 |
| `control-plane/internal/session/lane.go` · `Lanes`·`LanePage` doc | 타입이 말하는 그대로 — 선언 재진술 |
| `control-plane/internal/session/manifest.go` · `ManifestFor`·`SnapshotWriter`·`PodWriter` doc | 서명이 말하는 그대로 — 선언 재진술 |
| `control-plane/test/auto_archive_orchestrator_test.go` · AC-B5 시나리오 세 곳 | AC-B5 축자와 테스트 이름이 말하는 그대로 — 정본은 서비스 쪽 `auto_archive.go` 의 doc 이다 |
| `control-plane/test/repo_access_orchestrator_test.go` · `repoAccessTokenVolume` doc | 서명이 말하는 그대로 — 선언 재진술 |

## 무엇을 유지했는가

유지는 **같은 사유를 공유하는 묶음**으로 적었다 — 파일·심볼 단위로 묶고 각 묶음에 필요 사유 한
문장을 댔다. 제거와 같은 밀도로 다시 확인했다 — 「유지를 일괄 처리하지 않는다」는 비대칭 비용
규칙을 지키기 위해서다.

| 묶음 | 유지 이유 |
| --- | --- |
| `control-plane/internal/adapter/k8s/manager_work_db_test.go` · AC-N6·AC-N11 축자 두 묶음 | **원시 SQL 스위치가 어디서 오는가**(배포 ConfigMap 의 선택 키이며 세션·워크로드 컨테이너로는 오지 않는다)와 **사이드카가 왜 자기 레인 주소로만 깨어나야 하는가**(레인이 경로 접두사라 옆 대화를 깨울 수 있는 범위가 한정된다)는 배포·격리 사실 — 코드에 없다 |
| `control-plane/internal/adapter/k8s/manager_work_db_test.go` · 「모니터의 대화는 워크로드 컨테이너의 일이다」 | **사이드카가 그 위치를 알면 나무를 직접 쓸 수 있다**(격리 경계) — 테스트 이름만으로는 이 경계가 보이지 않는다 |
| `control-plane/internal/api/work_request_test.go` · 쓰기 경로 서문 묶음 | **왜 이 경로가 끝단 대조로 있는지**(워크 라우트 이전에는 장부를 걸쳤고 양 끝이 같은지 아무도 검사하지 않았다 — 그 공백이 컨트롤 플레인이 데이터 플레인이 더 이상 serve 하지 않는 라우트를 부르는 일이 됐다) — 과거 결함의 원인이 코드에 없다 |
| `control-plane/internal/api/work_request_test.go` · 회신 출처·페이지 꼬리·멱등성 묶음 | **사람이 쓴 턴과 세션이 쓴 턴을 어떻게 가르는가**(출처 필드), **패널이 두 번째 호출을 하지 않아도 되는 이유**(태일이 함께 움직인다), **같은 아이디 재시도가 왜 200·409로 갈리는가**(같은 말이면 같은 턴, 다른 말이면 충돌) — 클라이언트가 분기하는 규칙이 코드 형태로는 복원되지 않는다 |
| `control-plane/internal/api/work_request_test.go` · 픽·거절·스냅샷·테넌트 묶음 | **빈 슬롯과 스냅샷 세션과 501·409의 구분**(빈 페이지는 「작업이 없다」는 거짓말을 한다), **오래된 픽만 거절되고 자유 입력은 언제나 가는 이유**, **스냅샷 세션 경로가 세션을 깨우면 안 되는 이유**, **다른 테넌트의 세션이 없는 세션과 똑같이 답하는 이유** — 테넌트 경계가 코드에 없다 |
| `control-plane/internal/api/work_request_test.go` · 페이지·이력·잔여 라우트 묶음 | **빈 커서와 잘린 목록을 어떻게 가르는가**(페이지가 스냅샷이 아니다), **잘못된 페이지 크기를 왜 클램프하지 않고 거절하는가**(요청한 것과 다른 페이지를 조용히 주지 않는다), **이전 이름의 라우스가 왜 조용히 별칭이 아니라 없는 것인가**(호환 셸이 있으면 하나의 진실에 두 모양이 남는다) — 라우트 계약이 코드에 없다 |
| `control-plane/internal/service/lane.go` · 패키지 서문과 `laneAgent`·`StreamLane`·`SessionLanes`·`laneWriter`·`errLaneWithToolApprovals` doc | **레인이 세션의 것이 아니라 파드 안의 대화라는 것**(그래서 읽기가 유휴를 깨우고 스냅샷을 복구한다), **목록 조회만 수동적이라는 것**(조회가 얼어붙은 세션을 되살리면 안 된다), **레인 없는 쓰기가 왜 예전 경로를 그대로 타는가**, **도구 승인과 레인 지정이 동시에 오면 왜 거절하는가**(사람의 채팅과 승인 결정을 한 턴에 둘 다 담을 수 없다) — 세션 분기 규칙이 코드에 없다 |
| `control-plane/internal/service/lane_test.go` · 시나리오 주석 | **레인 읽기가 세션 읽기와 똑같이 수명주기를 써야 하는 이유**(모니터가 봐야 할 세션을 못 보게 된다)와 **목록만 수동적이라는 것** — 테스트 이름만으로는 이 계약이 보이지 않는다 |
| `control-plane/internal/service/lost_pod_test.go` · AC-C5 시나리오 두 곳 | **파드가 사라진 것과 에이전트가 실패한 것은 다르다**(후자는 세션을 남긴다) — 클라이언트가 새 세션을 열 수 있는지 판단하는 기준 |
| `control-plane/internal/service/tool_approvals_test.go` · 시나리오 주석 | **승인 대기를 결정으로 돌리는 주체**(에이전트를 통해야 한다)와 **동결된 세션에는 대기 중인 턴이 없다**(목록 조회가 턴을 깨우지 않는다) — AC-E2 계약의 코드에 없는 부분 |
| `control-plane/internal/session/lane.go` · 패키지 서문과 `Lane`·`NormalizeLane`·`IsDefault`·`ErrLanesUnsupported`·`LaneView`·`LaneInventory` doc | **빈 레인이 기본이라는 것**(레인을 모르는 클라이언트를 지킨다)과 **오타 난 레인을 거절하는 이유**(조용히 사람 채팅을 읽으면 모니터 보고 있다고 착각하는 클라이언트가 된다), **레인 하나만 있는 워크로드가 「레인 없음」이 아니라 「두 번째 대화가 없다」는 답을 받는 이유** — 기본값 계약이 코드에 없다 |
| `control-plane/internal/session/lane_test.go` · 두 묶음 | **빈 레인과 부모 레인이 일치해야 하는 이유**(레인 이전 경로를 지킨다) — 테스트 이름만으로는 이 등치가 보이지 않는다 |
| `control-plane/internal/session/manifest.go` · `Manifest`·`AutoArchive`·`ValidSessionID`·`DecodeManifest`·`ArchiveKey` doc | **매니페스트가 아카이브 옆에 쓰이는 이유**(ConfigMap 기록은 세션과 함께 사라진다)와 **세션 id 가 곧 오브젝트 키라는 것**(잘못된 id 는 오브젝트 스토어에 닿으면 안 된다) — 저장소 규약이 코드에 없다 |
| `control-plane/internal/session/workload_catalog.go` · `InputMode`·`WorkloadTypeInfo`·`TakesModel`·`TakesPlugins`·`ReasoningEfforts`·`ApprovalGate`·`workloadTypeCatalog`·`WorkloadTypes` doc | **게이트 여부가 타입 이름이 아니라 플래그로 오는 이유**(클라이언트가 게이트 화면을 타입 이름에서 그리지 않는다)와 **카탈로그가 한 곳이어야 하는 이유**(유효성 검사가 이 목록과 대조한다) — 클라이언트 계약이 코드에 없다 |
| `control-plane/internal/session/turn_public_event_test.go` · 시나리오 주석 | **이 모듈과 파드 사이에는 공유 코드가 없고 연결은 와이어 모양뿐이다**(여기서 다르게 쓴 필드는 조용히 영값으로 도착한다), **발신자가 의도적으로 숨긴 셋은 여기에도 자리가 없다**(자리가 생기면 유출의 첫 절반이 된다) — 와이어 계약이 코드에 없다 |
| `control-plane/test/client_orchestrator_gone_test.go` · AC-C5 한 묶음 | **`Gone` 이 살아 있는 파드와 사라진 파드를 가르는 기준**(없거나 쫓겨나 다시는 뜨지 않는 것) — 오케스트레이터 API 계약 |
| `control-plane/test/drop_orchestrator_test.go` · 두 묶음 | **헬퍼 파드 모양과 워크로드 파드 경계가 그대로인 이유** — 배포 모양이 코드에 없다 |
| `control-plane/test/repo_access_orchestrator_test.go` · AC-H3·AC-H6 두 묶음 | **헬퍼 파드 모양**과 **git_push 가 스크래치 저장소를 세션 MCP 임시 디렉터리에 만드는 이유**(읽기 전용 루트 파일시스템이면 거절된다) — 코드에 없는 배포·파일시스템 사실 |

## 남은 몫

정의 「판정 슬라이스」의 예산(400줄) 안에서 **283줄**을 가져갔다. 나머지 L 미판정 잔여와 D·E 표면은
**다음 판정 슬라이스**가 가져간다. 이 패스에서 빠진 다섯 행은 **파일이 실제로 겹치는 열린 PR**이
손대고 있어서 뺀 것이고(정의 「좁히는 사유가 아닌 것」), 그 PR들이 머지된 뒤의 다음 판정 슬라이스가
다시 판정한다.
