# 주석 필요성 판정 슬라이스 — L 표 10행 398줄 (2026-12-11, 2026-12-19 재계획, 2026-12-29 재계획)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **400줄 한도 안에서 398줄**을 가져왔다.
원장 **L 표 10개 행**(단일 파일 7행 + 2파일 묶음 3행)이고, **제거 19줄 · 유지 379줄**이다.

가져온 범위:

- `control-plane/test/e2e_f2_egress_boundary_test.go`
- `control-plane/test/e2e_f6_credential_split_test.go` · `control-plane/test/approval_gate_orchestrator_test.go`
- `control-plane/test/harness_pocket_aide_test.go`
- `data-plane/claude-runner/lib.mjs`
- `data-plane/cmd/agent/archive_mtime.go`
- `data-plane/cmd/agent/auto_archive_test.go`
- `data-plane/cmd/agent/claude_process_linux_test.go`
- `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` · `control-plane/test/e2e_state_api_5_wire_validation_test.go`
- `control-plane/test/e2e_claude_code_3_serial_queue_test.go` · `control-plane/test/e2e_claude_code_4_stream_reconnect_test.go`
- `control-plane/internal/adapter/configmap/stored_format_test.go`

## 2026-12-19 재계획 — 범위가 11행에서 7행으로 줄었다

직전 시도(2026-12-11, base `d5a50c1`)는 11행 400줄을 가져왔고 2026-12-18 에 리뷰가 거부했다.
거부 사유 4·5항목(400줄 예산이 머지 트리에서 깨짐 · 열린 형제 PR과 같은 원장 행을 이중 소유)을 반영해,
현재 main(`3988d02`) 위에 main 을 `merge --no-ff` 로 얹고 다음 네 행을 **빼고** 다시 준비했다.

| 뺀 행 | 사유 | 실제 주체 |
| --- | --- | --- |
| `control-plane/internal/adapter/agent/work_error_test.go` (4줄) | 파일을 열린 PR #517 이 건드리고, 원장 행은 PR #495 가 `완료` 로 올린다 | rct_20261216-0002 (PR #495) · rct_20261110-0001 (PR #517) |
| `control-plane/test/e2e_claude_code_3_serial_queue_test.go` · `..._4_stream_reconnect_test.go` (33줄) | 원장 행을 PR #399 가 `완료` 로 올린다 | rct_20261201-0001 (PR #399) |
| `control-plane/test/e2e_state_api_6_stream_contract_test.go` · `control-plane/test/harness_shared_test.go` (48줄) | `harness_shared_test.go` 를 PR #414 가 건드리고, 원장 행을 PR #414·#399 가 `완료` 로 올린다 | rct_20261203-0003 (PR #414) · rct_20261201-0001 (PR #399) |
| `data-plane/cmd/agent/claude_otel_test.go` (1줄) | 원장 행을 PR #412 가 `완료` 로 올린다 | rct_20261203-0002 (PR #412) |

따라서 이 패스는 **7행 323줄**(제거 전 실측)이고, 정의 「판정 슬라이스」의 400줄 예산 안이다.
남은 77줄 뒤의 자유 덩어리(`data-plane/cmd/agent/codex_plugin_refresh.go` 73줄 등)는 새 축이므로 옆으로 넓히지 않았다.

## 걷은 것 — 19줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `approval_gate_orchestrator_test.go` 파일 헤더 3문장(3줄) | 승인 게이트의 파드 모양(AC-F2~F6)과 타입별 절반의 귀속 | **문서·AC 재진술** — F 계열의 분할은 `docs/test/e2e.md` 매핑 행이 갖고, 타입별 절반의 귀속은 대응 테스트 헤더가 진술한다. 제거 |
| `harness_pocket_aide_test.go` 헬퍼 doc 4개(4줄) | `pocketAideApprover`·`pocketAideRequest`·`pending`·`approve` 가 무엇인지 | **선언 재진술** — 타입 이름과 시그니처, 그리고 테스트가 무엇을 하는지가 말한다. 제거 |
| `claude-runner/lib.mjs` `parseArgs` 사용법 블록(3줄) | 러너 argv 의 플래그 목록 | **선언·문서 재진술** — 플래그 정의와 코드가 말한다. 제거 |
| `claude-runner/lib.mjs` `questionWaitFromEnv` doc(2줄) | 읽는 환경변수와 기본값 | **선언 재진술** — 함수 이름과 본문이 말한다. 제거 |
| `claude-runner/lib.mjs` `approvalWaitFromEnv` doc(2줄) | 읽는 환경변수와 기본값 | **선언 재진술** — 함수 이름과 본문이 말한다. 제거 |
| `auto_archive_test.go` `uploadSink` doc(1줄) | 객체 스토어 대역이 무엇을 하는지 | **선언 재진술** — 타입과 필드가 말한다. 제거 |
| `auto_archive_test.go` `AC-B5:` 1줄 | 파드가 URL을 받는 조건 | **AC 재진술** — 테스트 이름과 단언이 같은 사실을 진술한다. 제거 |
| `auto_archive_test.go` `A pod without a URL` 2줄 | URL이 없는 파드와 복원 대상의 스킵 조건 | **선언 재진술** — 테스트 이름과 조건문이 말한다. 제거 |
| `auto_archive_test.go` `A gated workload pod uploads` 1줄 | 게이트 워크로드 파드가 헬퍼를 통해 스토어에 올리는 것 | **문장 중복** — 같은 자리에 남긴 AC-B5 주석이 같은 사실에 종료 보류 조건을 더해 말한다. 제거 |

남긴 쪽에서 **문단 구분선**과 **포인터**(경로·AC 번호)는 지우지 않았다 — 지시어가 가리키는 곳을
잃으면 안 되고, 구분선은 주제 단위를 갈라 놓는 구조이기 때문이다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

- `control-plane/test/e2e_f2_egress_boundary_test.go` — AC-F2 네트워크 경계가 배포된 SUT에서 실제로 막는지, 그리고 거절이 의미를 가지려면 통제 연결이 먼저 열려야 한다는 것.
- `control-plane/test/e2e_f6_credential_split_test.go` · `approval_gate_orchestrator_test.go` — AC-F6 자격증명 분할. 비밀값은 클러스터에서 읽고 이 파일에는 쓰지 않으며, 두 Secret 이 두 컨테이너에 따로 놓이는 이유와 변수의 이름이 아니라 **키**를 보는 이유. 게이트 쪽에는 F 계열이 이 파일과 배포 SUT에 각각 속하는 분할, 게이트의 계약이 어느 타입에도 성립한다는 말, 헬퍼 파드의 신원이 워크로드 파드의 view 롤이 아닌 이유.
- `control-plane/test/harness_pocket_aide_test.go` — 승인자 쪽을 실제 PocketAide 사용자 API로만 두는 이유(앱과 같은 API만 건드리고 저장소를 직접 보지 않는다), 헬퍼 ServiceAccount 등록과 OIDC 토큰 발급 경로.
- `data-plane/claude-runner/lib.mjs` — 러너의 계약. 권한 모드가 매 턴 `auto` 로 고정된 이유(플래그가 아니라 러너의 것이라 프롬프트로도 바꿀 수 없다), 사람 대기를 요하는 도구의 거부 문장, GitHub 자격증명이 K3s MCP 사이드카로만 오는 이유, SDK와 CLI 버전이 드리프트하면 빌드를 거부하는 이유. `--mode monitor` 의 플래그가 `monitor.mjs` 에 있다는 포인터는 남겼다.
- `data-plane/cmd/agent/archive_mtime.go` — 복원이 아카이브 시점의 mtime·atime을 보존하는 이유, 심볼릭 링크는 대상을 스탬프하게 되므로 건드리지 않는 이유, 디렉터리는 내용물이 다 만들어진 뒤 스탬프해야 하는 순서.
- `data-plane/cmd/agent/auto_archive_test.go` — AC-B5 자동 아키이브. `preStop` 이 셸을 아카이브·업로드하고 죽어가는 셸은 입력을 받지 않는다는 계약, 에이전트 워크로드의 아카이브는 진행 중 턴을 기다리지 않는다는 계약, 게이트 헬퍼는 워크로드 목적지로만 전달하고 업로드 통보 전에는 종료하지 않는다는 계약.
- `data-plane/cmd/agent/claude_process_linux_test.go` — 워커가 러너의 종료 뒤에 조향 파이프를 닫으므로 `Run` 은 파이프가 열려 있는 동안 러너의 종료로 돌아와야 한다.
- `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` · `control-plane/test/e2e_state_api_5_wire_validation_test.go` — AC-A2 보조 파드 절과 AC-C2~C4 wire validation 절이 배포된 SUT에서 무엇을 단언하고 어느 대조군과 맞는지(그 경계는 `docs/test/e2e.md` 매핑 행이 갖고 이 파일은 그 안의 단언만 담는다), 그리고 DTO 가 표현 못 하는 바이트를 보내야 하는 이유·두 번 연속 같은 읽기가 나야 조용한 셸과 비교가 되는 이유·DTO 가 선언하지 않는 필드를 골라 길이만 달라야 두 응답이 갈리는 이유. 34줄 전부 유지.
- `control-plane/test/e2e_claude_code_3_serial_queue_test.go` · `control-plane/test/e2e_claude_code_4_stream_reconnect_test.go` — 시나리오 3·4 의 겹침 창을 크기가 아니라 델타 간격으로 만드는 계약, 바이트 수를 서로推导하지 않고 각각 적어 한쪽이 바뀌면 이 파일이 먼저 실패해야 하는 이유, 그리고 종료 개행이 마지막 델타 뒤에 와 정지 대기가 되살아 있는 버퍼를 건네줄 수 있는 이유. 33줄 전부 유지.
- `control-plane/internal/adapter/configmap/stored_format_test.go` — 제약 C2: 옛 이미지가 쓴 세션 레코드를 이 이미지가 읽는지, 픽스처가 그날 실제로 쓴 바이트여서 필드 이름·타입을 바꾸면 write-then-read 왕복이 못 잡는 대목에서 잡히는 이유, 그리고 픽스처를 재생성·삭제하지 말 것. 8줄 전부 유지.

## 남기는 형태 — 포인터

걷은 자리에 남은 것은 **어디를 보면 되는지**만 말하고 내용을 옮기지 않는다.
운영 규칙 「포인터는 남기고, 포인터가 가리키는 내용의 사본은 지운다」의 형태 그대로다.

- `approval_gate_orchestrator_test.go` 헤더 → `docs/test/e2e.md` 의 F 계열 매핑
- `e2e_f6_credential_split_test.go` 헤더 → `docs/test/e2e.md` 의 매핑 행과 남은 미검증 분기
- `harness_pocket_aide_test.go` 헤더 → `deploy/overlays/e2e/e2e-pocket-aide.yaml`
- `claude-runner/lib.mjs` `parseArgs` → `monitor.mjs` 의 `--mode monitor` 플래그 포인터

## 원장 반영

- 이 슬라이스의 **7개 행**의 판정 칸을 `완료` 로 올렸다. 줄 수와 지문은 **현재 main 합병 트리**의 실측값이다 —
  `e2e_f2_egress_boundary_test.go` 12줄 `970464cc033d` · `e2e_f6_credential_split_test.go` 묶음 84줄 `6da146c3e3a5` ·
  `harness_pocket_aide_test.go` 25줄 `a3b068f63648` · `claude-runner/lib.mjs` 161줄 `3f72adb37a5d` ·
  `archive_mtime.go` 13줄 `f6ecd9fa7ec6` · `auto_archive_test.go` 7줄 `8e5b076107af` ·
  `claude_process_linux_test.go` 2줄 `e8797bfec762`.
- 주석을 걷은 네 행은 줄 수·지문이 함께 바뀌어 **R2 갱신 대상**이었다 — 같은 PR 안에서 등재 값도 현재 값으로 고쳤다.
- 주석이 0줄이 된 파일은 없다 — **행을 삭제하지 않았다.**
- `control-plane/test/e2e_f6_credential_split_test.go` 는 **E 표면**에도 1줄로 올라가 있으나 이번에
  손댄 줄은 전부 L 표면의 줄머리 주석이라 E 행의 줄 수·지문은 그대로 두고 판정 칸도 `—` 로
  남겼다. E 표면 잔여는 다른 슬라이스의 몫이다.

## 코드 동작은 변하지 않는다

제거한 주석은 전부 주석이었다. 빌드·테스트 결과는 이 패스의 변경 전과 동일하다.
