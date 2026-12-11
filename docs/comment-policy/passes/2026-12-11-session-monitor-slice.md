# 세션 모니터 슬라이스 — 세션 모듈 4파일 + 컨트롤플레인 테스트 3파일 (2026-12-11)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **400줄 한도 안에서 397줄**을 가져왔다.
원장 **L 표 18개 행**(단일 파일 17행 + 2파일 묶음 1행)이고, **제거 89줄 · 유지 308줄**이다.

가져온 범위:

- `control-plane/cmd/control-plane/memory_placement.go`
- `control-plane/internal/adapter/agent/auto_archive.go`
- `control-plane/internal/adapter/checkpointstore/auto_archive_test.go`
- `control-plane/internal/adapter/k8s/shell_security.go`
- `control-plane/internal/service/create_detached_test.go`
- `control-plane/internal/service/recover_test.go`
- `control-plane/internal/session/lane_test.go`
- `control-plane/internal/session/memory_test.go`
- `control-plane/internal/session/questions.go`
- `control-plane/internal/session/turn_public_event_test.go`
- `control-plane/internal/session/work_monitor.go`
- `control-plane/internal/session/workload_catalog.go`
- `control-plane/test/client_orchestrator_gone_test.go`
- `control-plane/test/drop_orchestrator_test.go`
- `control-plane/test/e2e_approval_gate_3_approval_path_test.go`
- `control-plane/test/e2e_auth_pool_2_exhausted_test.go`
- `control-plane/test/e2e_auth_pool_9_lane_pair_test.go`
- `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` · `control-plane/test/e2e_state_api_5_wire_validation_test.go`

## 걷은 것 — 89줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `memory_placement.go` 파일 헤더 2문단(5줄) | 메모리 배치 헬퍼의 이름·시그니처가 그대로 말하는 것 | **선언·시그니처 재진술** — 함수 이름과 인자 이름이 같은 일을 말한다. 제거 |
| `session/memory_test.go` 2개 doc(3줄) | 레거시 등급 메모리와 `SetMemoryTier` 가 무엇을 하는지 | **선언 재진술** — 테스트 이름과 호출이 말한다. 제거 |
| `session/questions.go` `QuestionOption`·`Question` doc(2줄) | 옵션과 질문 타입의 필드 이름 | **선언 재진술** — 필드 이름과 타입 정의가 말한다. 제거 |
| `session/work_monitor.go` `WorkMonitorOutcomeWaiting` doc 1줄 | outcome 한 값의 뜻 | **선언 재진술** — 열거형 이름과 다수 outcome doc 이 같은 일을 말한다. 제거 |
| `e2e_approval_gate_3_approval_path_test.go` `f3DocPath` 블록(4줄) | 승인 게이트 승인 경로의 기대 위치 | **문서 재진술** — 같은 사실이 `deploy/overlays/e2e/fetch-origin.yaml` 의 server.js 에 있다. 제거 |
| `e2e_auth_pool_9_lane_pair_test.go` 파일 헤더 + AC-N11 기대(13줄) | `docs/test/e2e.md` 의 테스트 매핑과 AC-N11 기대 | **문서·AC 재진술** — 매핑 문서가 본문 도큐먼트이고, AC-N11 기대는 대응 테스트 헤더가 이미 진술한다. 제거 |
| `e2e_auth_pool_9_lane_pair_test.go` 장식 구분선(`// ----`) 여러 줄 | 줄만 있는 구분선 | **장식** — 코드가 나누지 않는 위치를 나눈다. 제거 |
| `e2e_auth_pool_9_lane_pair_test.go` 헬퍼 doc(`lanePairPod`·`execOut`·`lanePage`·`probeField`, 도구 목록 기대) | 헬퍼가 무엇을 하는지, 도구 목록 기대 | **선언·AC 재진술** — 헬퍼 구현과 AC-N17 기대가 말한다. 제거 |
| `e2e_auth_pool_9_lane_pair_test.go` 테스트 함수 doc | 테스트 함수가 무엇을 확인하는지 | **선언 재진술** — 테스트 이름과 단언이 말한다. 제거 |

남긴 쪽에서 **문단 구분선**은 지우지 않았다 — 긴 헤더에서 주제 단위를 갈라 놓는 구조고,
지우면 다른 주제의 문장이 한 덩어리로 읽힌다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

- **`adapter/agent/auto_archive.go`** — 자동 아카이브 대상 경로와 업로드 URL의 수명 계약.
  서명·만료가 서술되지 않으면 URL이 자격증명보다 오래 사는 자리를 막지 못한다.
- **`checkpointstore/auto_archive_test.go`** — 서명 URL이 자격증명보다 오래 살면 안 된다는
  캐시·체크섬 제약의 근거.
- **`adapter/k8s/shell_security.go`** — 셸 컨테이너의 UID·GID·fsGroup·루트 파일시스템 권한 경계.
  보안 계약이라 코드 형태만으로는 복원되지 않는다. **(수동 승인 대상 — MA5)**
- **`service/create_detached_test.go`** — 호출자가 끊겨도 세션·스냅샷·파드가 남아야 한다는
  분리 동작 계약.
- **`service/recover_test.go`** — 복구가 메모리 등급을 매니페스트에 적힌 값으로 되돌린다는 점.
- **`session/lane_test.go`** — 레인 미지정 요청이 사람 채팅으로 간다는 AC-N11 규칙과,
  오타난 레인이 조용히 채팅을 읽지 않는다는 경계.
- **`session/questions.go`** — 질문의 소유권이 데이터플레인이고 컨트롤플레인은 중계만 한다는
  계약과 AC-E2 위치.
- **`session/turn_public_event_test.go`** — 앱에 보이는 턴 공개 이벤트의 와이어 모양과
  이 모듈이 감춰내는 세 가지 정보의 경계.
- **`session/work_monitor.go`** — 모니터의 상태와 outcome 구분(관측 없음 · 잃어버림 · 대기)과
  핸드오버 규칙. 이 계약은 데이터플레인 모듈과 대조해야만 복원된다.
- **`session/workload_catalog.go`** — 카탈로그 항목이 담는 계약과 그 항목이 요구하는 조건.
- **`control-plane/test`의 오케스트레이터 소실·인증풀 소진 테스트 3파일** — 소실·소진 뒤의 기대 동작.

## 남기는 형태 — 포인터

걷은 자리에 남은 것은 **어디를 보면 되는지**만 말하고 내용을 옮기지 않는다.
운영 규칙 「포인터는 남기고, 포인터가 가리키는 내용의 사본은 지운다」의 형태 그대로다.

- `e2e_auth_pool_9_lane_pair_test.go` 헤더 → `docs/test/e2e.md` 의 테스트 매핑
- `e2e_approval_gate_3_approval_path_test.go` 기대 → `deploy/overlays/e2e/fetch-origin.yaml`

## 원장 반영

- 주석이 0줄이 된 두 파일(`memory_placement.go` · `session/memory_test.go`)은 **행을 삭제**했다.
  R4 전수 규칙상 등재된 범위가 실측과 어긋나면 안 된다.
- 같은 파일이 **E 표면**에도 올라와 있으나(`e2e_architecture_2_1_auxiliary_pod_test.go` ·
  `e2e_state_api_5_wire_validation_test.go` 각 1줄) 이번에 손댄 줄은 전부 L 표면의 줄머리
  주석이라 E 행의 줄 수와 지문은 그대로 두고 **판정 칸도 `—` 로 남겼다**. E 표면 잔여는
  다른 슬라이스의 몫이다.

## 코드 동작은 변하지 않는다

제거한 주석은 전부 주석이었다. 빌드·테스트 결과는 이 패스의 변경 전과 동일하다.
