# 2026-12-12 주석 필요성 판정 — e2e 시험·러너·실험 스크립트 축

- reconciler task: `rct_20261119-0001` (모델 `tbm_session-platform-comment-necessity`)
- 범위: 원장 L 표 15행 398줄 + E 표 2행 2줄 = **400줄** (정의 「판정 슬라이스」의 400줄 예산을 정확히 채웠다)
- 결과: **제거 5줄 · 유지 395줄**
- 패스 성격: 필요성 시험을 마친 범위의 판정 상세. 「유지는 기록으로 끝난다」 — 남긴 주석(묶음마다)마다 필요 사유 한 문장을 아래에 적었다.

## 제거 목록 (5줄)

유형은 하나뿐 — **장식·구분선**(정책 「판정 규칙」의 「장식·구분선」 유형). 본문이 말하는 사실이 없고 지워도 무엇이 달라지지 않는다.

| 범위 | 제거 | 근거(좌표) |
|---|---|---|
| `scripts/experiments/pretooluse-probe/classifier-probe.mjs` | 1줄 | 머리 설명 블록의 구분선 — 「묻는 것」과 「무해성 설계」를 나누는 `#`뿐이다. 두 절의 구분은 제목이 한다. |
| `scripts/experiments/pretooluse-probe/classifier-probe-2.mjs` | 1줄 | 머리 설명 블록의 구분선 — 동일. |
| `deploy/base/minimax-code-config-configmap.example.yaml` | 3줄 | 키 설명과 실제 값 provisioning 안내를 나누는 `#` 구분선 3줄 — 키 목록과 kubectl 예제가 각각 제목과 내용으로 스스로 구분된다. |

## 유지 목록 (395줄)

| 범위 | 줄 수 | 필요 사유(묶음마다 한 문장) |
|---|---|---|
| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | 13 | 보조 파드 절의 단언 주인과 대조군 경계(AC-F4 소유), `helperPodsFor` 가 이 자리에 못 쓰는 이유, 삭제 표시된 파드도 `Get` 에 답한다는 사실 — 배포 SUT 밖에서는 복원되지 않는다. |
| `control-plane/test/e2e_state_api_5_wire_validation_test.go` | 21 | wire validation 의 (a)~(e) 가 무엇을 단언하는지, DTO 가 표현하지 못하는 바이트를 직접 보내는 이유, settled 판정의 목적, 미선언 필드로 두 body 를 구분하는 방법, 스냅샷이 회수한 파드도 `List` 에 남는 사실 — wire 계약의 경계가 코드에는 없다. |
| `control-plane/test/e2e_claude_code_3_serial_queue_test.go` | 15 | 직렬 큐의 델타 간격 계약, 바이트 수를 서로 유도하지 않고 적는 이유, settle loop 가 필요했던 이유(종료 개행이 마지막 델타 뒤에 온다), position 비교가 상대 순서가 아니라 절대 위치를 보는 이유 — 동시성 계약의 정확한 모양은 코드만으론 드러나지 않는다. |
| `control-plane/test/e2e_claude_code_4_stream_reconnect_test.go` | 12 | 재연결 임계값을 복사해 적는 이유, chunk limit 변경이 이 파일에서 드러나야 하는 이유, settle loop 가 없으면 계약이 경합으로 읽히는 이유 — 스트림 계약의 수치는 문서와 코드가 따로 들고 있다. |
| `control-plane/test/e2e_codex_4_tool_surface_test.go` | 5 | codex 파드에 sidecar 가 있어 기본 컨테이너를 고를 수 없는 이유, 라이브 파드가 실제로 부팅한 HOME 으로 렌더링을 보는 이유 — 이미지 빌드 복사본을 보면 놓치는 것들이 여기서만 드러난다. |
| `control-plane/test/e2e_f2_egress_boundary_test.go` | 12 | kindnet 이 v0.24.0 부터 NetworkPolicy 를 집행한다는 사실, 거절이 「정책이 작동한 것」임을 증명하려면 비구속 파드 대조군이 먼저 연결돼야 하는 이유, `/dev/tcp` 가 프로토콜을 말하지 않고 연결만 판정하는 이유 — 네트워크 경계의 집행 증거는 이 설명 없이 재현되지 않는다. |
| `control-plane/test/e2e_state_api_6_stream_contract_test.go` | 23 | SSE 프레임 계약과 커서 계약의 겹침 경계, 공유 `client` 의 고정 타임아웃이 라이브 스트림을 끊는 이유, base64 프레임이 기본 64KiB 토큰 제한에 걸리는 문제, 비-UTF-8 바이트가 U+FFFD 로 바뀌어 바이트 비교가 불가능해지는 문제 — 인코딩 함정들은 전부 여기 적혀 있다. |
| `control-plane/test/harness_shared_test.go` | 23 | 패키지 doc(black box 하네스라는 성격), 호출 예산이 실제 파드 생성 기준인 이유, openapi 를 복사해 적은 이유, SUT 가 실행 간 상태를 유지해 테스트 이름이 충돌하는 이유, 출력이 비결정적이라 포함+eventually 로만 단언하는 이유, 관측 경로의 권한이 SUT ServiceAccount 이 아니라 러너 kubeconfig 인 이유 — 하네스 전체의 계약이 여기 있다. |
| `control-plane/test/drop_orchestrator_test.go` | 2 | drop 파일 전달이 켜졌을 때의 헬퍼 파드 모양(AC-I2), drop 은 헬퍼 파드가 나가는 곳이라 워크로드 파드 경계가 그대로라는 사실 — 헬퍼 파드 경계는 코드만으론 드러나지 않는다. |
| `control-plane/test/e2e_auth_pool_2_exhausted_test.go` | 2 | 거절된 create 가 아무것도 남기지 않았다는 것을 확인하는 방법(타입별 슬롯을 다 쓰는 세션 집합) — 남김 없음의 증거는 주장만으론 안 된다. |
| `data-plane/claude-runner/runner.mjs` | 34 | 러너의 CLI 계약(옵션과 출력 JSON 줄), 질문·승인 대기가 턴 안에서 열리고 대기 상한이 있는 이유, resume 은 조회 실패를 알리지 않으므로 실패를 그대로 흘려보내는 이유, SDK 와 설치 CLI 가 같은 릴리스여야 하는 이유, 승인 훅이 「ask」 만 말하고 정책 거부는 `canUseTool` 에 남는 이유 — 각 결정의 대가가 코드가 아니라 설명에만 있다. |
| `data-plane/claude-runner/runner.test.mjs` | 33 | 인메모리 대역(질문·승인)이 실제 프로토콜을 흉내 내는 방식, 정책 거부가 소유자 결정으로 바뀌지 않는 이유, 세션이 고르지 않은 플러그인·복제 저장소 MCP 가 세션 것이 아닌 이유 — 대역이 제품과 다르게 동작하면 테스트가 헛돌게 된다. |
| `data-plane/codex-runner/runner.mjs` | 65 | `codex app-server` 를 `codex exec` 대신 쓰는 이유(종료 시 서브에이전트까지 죽는다), 기기 코드 로그인 만료 시간과 대기 상한의 관계, app-server 프로토콜 규약, 턴 종료 알림이 응답을 앞지를 때의 대기와 스티어 수명, 서브에이전트 대기 상한과 종료 처리 — 이 러너의 계약 대부분은 주석에만 있다. |
| `scripts/experiments/pretooluse-probe/probe.mjs` | 41 | PreToolUse 훅의 `ask` 가 실제로 `canUseTool` 로 오는지·순서가 어떻게 되는지를 실행해 보는 이유(계약 문서로는 증명되지 않는다), 이 하네스가 제품 코드가 아니라는 사실, 기록하는 칸과 기록하지 않는 칸의 경계, 무해한 호출이 분류기 거절을 재현하지 못하면 선점 증명이 불가능하다는 사실 — 실험의 전제와 한계가 여기 적혀 있다. |
| `scripts/experiments/pretooluse-probe/classifier-probe.mjs` | 25 | 분류기가 스스로 거절한 호출이 `canUseTool` 로 오는지 재는 질문, 격리·무해성 설계의 각 조항, 훅이 대상 명령이 아니면 deny 하는 안전망, `canUseTool` 이 항상 거절한다는 사실, 결과 본문 판정 칸을 오염시키지 않기 위해 특정 단어를 쓰지 않는 이유 — 실험이 왜 안전한지와 무엇을 재는지 안에서 드러난다. |
| `scripts/experiments/pretooluse-probe/classifier-probe-2.mjs` | 23 | 다른 범주(행위의 모양으로 막는 권한 자가 상향·루트 밖 쓰기·TLS 검증 끄기)를 노리는 이유, 결로 나눈 두 지시(명시적 지시 · 행위 미지정 지시)의 차이, 격리 루트·설정 원천 없음·원격 `probe.invalid` 로 무해하게 만든 설계 — 두 번째 실험이 첫 실험과 다른 걸 재는 이유가 여기 있다. |
| `scripts/experiments/pretooluse-probe/recorder-selftest.mjs` | 12 | 이 파일이 기록·판정 로직만 검증하고 SDK 호출 순서의 증거는 아니라는 사실, 훅 수명 이벤트가 훅 이름만 남기는 이유, deny 대조군이 `canUseTool` 0회로만 참이 되는 이유 — 자기 테스트가 무엇을 증명하지 못하는지 적혀 있다. |
| `deploy/base/minimax-code-config-configmap.example.yaml` | 24 | 이 예제 ConfigMap 의 이름(MINIMAX_CODE_CONFIG_CONFIGMAP)과 claude-code ConfigMap 과 달라야 하는 이유(AC-G3), `base-url` 이 어느 origin 으로 가야 하는지와 키가 상호 배타적인 사실, `model` 이 기본값·세션 선택과 어떻게 충돌하는지, `ca-cert` 이 언제 필요한지, 이 파일이 kustomization 에 없애도 되는 이유(out-of-band 프로비저닝) — 값이 잘못 provisioning 되면 운영이 깨지는 자리다. |
| E 표면 · `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | 1 | 이 map 이 「파드 이름 → 무엇이 그 파드를 차지했는지」 를 담는다는 사실 — 타입만으로는 뜻이 드러나지 않는다. |
| E 표면 · `control-plane/test/e2e_state_api_5_wire_validation_test.go` | 1 | API 절반만 여기서 단언하고 파드 절반은 배포 클러스터가 필요해서 여기서 끝내는 이유. |

## 이 패스가 다루지 않은 것

- 원장 L 표의 나머지 미판정 행과 D 표면 전체 — 정의 「판정 슬라이스」의 400줄 예산이 이 패스로 가득 찼다. 다음 패스의 몫이다.
