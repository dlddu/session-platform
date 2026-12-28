# 판정 패스 — minimax-code 파일군 (2026-12-17)

범위(L 표면, **18파일 · 394줄 판정, 제거 150 · 유지 244**): minimax-code 워크로드의 컨트롤 플레인 쪽
7파일과 데이터 플레인 `minimax_*` 10파일, 그리고 그 기능의 테스트 파일. 모델 정의의 「판정 슬라이스」
(예산 400줄)를 한 덩어리로 가져간 것이다 — 덩어리의 실측이 394줄로 예산 안에 든다.

이 패스는 **2026-11-04 패스를 대체한다**. 그 패스(head `f7d9553`, PR #201)는 머지되지 않았고, 리뷰가
main 과의 충돌(5파일)을 이유로 거부했다. 이번 회차는 main `b7a2f68` 을 병합한 뒤 **현재 문구로 다시
판정**하고, 원장 행의 줄 수·지문·판정 칸을 이 트리의 실측값으로 다시 맞췄다.

리뷰가 같은 사유(main 과의 충돌)로 한 차례 더 거부했다. 준비 단계에서 main 을 한 번 더 병합하고
재측정했다 — 그 결과는 「2026-12-27 증분 재판정」 절에 적었다.

판정은 필요성 시험으로 한다 — 각 주석에 「지우면 이 코드를 고치러 온 사람이 틀린 판단을 하거나 확인에 큰
비용을 치르는가」를 묻는다. 코드의 동작은 바꾸지 않았다(주석 삭제와 doc 주석 문장 축소, gofmt 정렬뿐).

## 제거 — 150줄

좌표는 「이 내용을 이미 말하는 곳」이다. AC 번호는 `docs/prd/minimax-code-workload.md` 의 AC-G1~G6,
그 밖의 AC는 해당 PRD.

| 파일 | 제거 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `control-plane/cmd/control-plane/minimax_code.go` | `miniMaxConfig` doc 의 「claude-code 필드와 분리」 | 3 | 필드가 `miniMaxConfig` 별도 타입이라는 사실 자체, AC-G3 |
| `control-plane/cmd/control-plane/minimax_code_test.go` | 테스트 머리 AC-G3·AC-G4 재진술 2건 | 4 | 테스트 이름·단언, AC-G3·AC-G4 |
| `control-plane/internal/api/minimax_code_test.go` | AC-G1 머리 | 2 | 테스트 이름·단언, AC-G1·AC-E6 |
| `control-plane/internal/service/minimax_code_test.go` | `newMiniMaxService` 재진술, 테스트 머리 4건 | 9 | `TestMiniMaxCode*` 이름·단언, AC-G1·AC-G2·AC-G4 |
| `control-plane/internal/session/minimax_code.go` | 타입 doc 의 「claude-code 실행 모델 위에서…」, `HasApprovalGate` doc 의 괄호 AC 나열·휴면 대기 서술 | 4 | `HasApprovalGate`·`QueuesPrompts` 의 본문과 PRD 포인터(남김) |
| `control-plane/internal/session/minimax_code_test.go` | 테스트 머리 2건 | 3 | 테스트 이름·단언, AC-G1·AC-E6 |
| `control-plane/test/minimax_code_orchestrator_test.go` | 파일 머리 4줄, 테스트 머리 12건 | 32 | 각 `Test*` 이름·단언, AC-G1·AC-G3~G6, 같은 헬퍼의 `workload_type_orchestrator_test.go` |
| `data-plane/cmd/agent/k3s_mcp_proxy_test.go` | 테스트 머리 2건 | 5 | 테스트 이름·단언, AC-G5 |
| `data-plane/cmd/agent/minimax_code.go` | 필드 doc 2건, `resolveMiniMaxModel`, `marketplacePlugins`, `openItem`, `openMessage` | 10 | 필드·함수 이름과 본문(`k3sProxyURL`·`fetchSeed`·`resolveMiniMaxModel` …), AC-G1·AC-E6 |
| `data-plane/cmd/agent/minimax_code_test.go` | 테스트 머리 전부 | 24 | 테스트 이름·단언. `--effort`·16384 토큰 관측은 `miniMaxModelLimits` doc이 말한다(유지) |
| `data-plane/cmd/agent/minimax_marketplace.go` | `Revision` 필드 doc, `miniMaxMarketplaceSeeder` 타입 doc, `githubToken`·`clone`·`revision` 필드 doc, `bufferedResponse`·`gitCloneRevision`·`pathList` doc, `writeMiniMaxSeedPlugin` doc | 11 | 이름·시그니처가 말하는 것. `writeMiniMaxSeedPlugin` 의 「디렉터리 밖으로 나가는 경로를 거절」은 본문의 `insideTree` 검사와 오류 문구가 말한다 |
| `data-plane/cmd/agent/minimax_marketplace_test.go` | 옛 테스트 머리 3건(6줄) + main 이 새로 쓴 AC-J7·AC-L1 머리 5건(8줄) | 14 | 테스트 이름·단언, AC-J7·AC-L1 |
| `data-plane/cmd/agent/minimax_mcp_registration.go` | `ensureMiniMaxMCPRegistration` doc | 2 | 파일 머리의 「이름으로 병합·태그」 설명 |
| `data-plane/cmd/agent/minimax_mcp_registration_test.go` | 테스트 머리 2건 | 5 | 테스트 이름·단언, 파일 머리 설명 |
| `data-plane/cmd/agent/minimax_plugins.go` | `ensureHome` 위에 붙은 설명 | 5 | **틀린 주석**: `ensureHome` 은 이 파일에 없고 `minimax_code.go` 의 `ensureHome` doc이 같은 말을 한다. 마커 설명은 남김 |
| `data-plane/cmd/agent/minimax_plugins_test.go` | 테스트 머리 5건, 헬퍼 doc | 13 | 테스트 이름·단언, AC-G5·AC-G6 |
| `data-plane/cmd/agent/minimax_tools.go` | `miniMaxEndpoints` doc, `validateMiniMaxClientEnv` doc | 4 | 타입·함수 본문, AC-G3·AC-G6 |

## 유지 — 244줄 (사유)

| 대상 | 줄 | 필요 사유 |
| --- | ---: | --- |
| `Keep in sync with control-plane/internal/adapter/k8s (…)` 4건 (`minimax_code.go`·`minimax_marketplace.go`·`minimax_tools.go`·`minimax_mcp_proxy.go`) | 8 | 두 모듈이 같은 env 이름·포트를 따로 선언하므로 한쪽만 바꾸면 파드가 조용히 어긋난다 |
| `minimax_mcp_registration.go` 머리의 2026-10-24 관측(mcode 0.6.12) | 17 | 플러그인 MCP 서버 탐색이 턴과 경합해 도구가 하나도 안 실리는 현상 — 코드 형태로는 왜 `mcp.json`에 쓰는지 알 수 없다 |
| `miniMaxModelLimits`·`miniMaxModelDefinition`·`miniMaxPermission`·`miniMaxEffort` 등 mcode 의 기본값·거동을 말하는 주석 | 다수 | mcode 문서화되지 않은 동작(200k 문맥·16384 토큰 상한, `--effort` 거부, 자동 업데이트)이라 코드에서 복원 불가 |
| `miniMaxCredentialEnv`·`validateMiniMaxSecret`·`gitCloneMarketplace`·`insideTree`·`k3sMCPProxyRequestHeaderAllowed` 등 보안 불변식 주석 | 다수 | 지우면 토큰이 HOME·아카이브·워크로드 파드로 새는 방향의 수정을 막는 근거가 사라진다 |
| `minimax_marketplace.go`·`minimax_tools.go` 머리의 배치 근거(헬퍼 파드 프록시, 승인 게이트 밖, 120 s 기본값) | 다수 | 왜 그 컨테이너에서 도는지·왜 게이트 밖인지는 코드만으로는 틀린 이동을 부른다 |
| `minimax_marketplace.go` 의 새로 생긴 계약 doc(새로고침 경로 AC-J7, `refreshing` 이 «이미 걸려 있으면 거절»인 이유, `revision` 을 못 읽어도 조회만 경고인 이유, `serveUnconfigured*` 가 «장애가 아니라 상태»인 이유) | 다수 | 실패 모드와 동시성 계약이 코드 형태만으로는 드러나지 않는다 |
| `minimax_stream_contract_test.go` 전부 | 11 | 실측 캡처(mcode 0.6.12, 2026-10-22)의 출처와 각 픽스처가 담은 형태 — 스트림 모양이 바뀌면 여기서 드러나게 하는 근거 |
| `minimax_plugins_test.go` 픽스처·마이그레이션 설명 4건 | 9 | 실제 마켓플레이스 모양(OAuth client id·`${VAR}` 헤더), 서버 이중 로드 방지 사유 |
| `minimax_marketplace_test.go` 헬퍼 파드 픽스처 설명 | 2 | 픽스처가 왜 토큰만 있고 마켓플레이스가 없는지 |
| `test/minimax_code_orchestrator_test.go` 쓰기 가능 scratch 인라인 | 2 | 읽기 전용 루트에서 마켓플레이스 clone이 쓸 emptyDir이 필요한 이유 |
| `session/minimax_code.go` `HasApprovalGate` 의 «게이트는 타입이 아니라 능력» 문장 | 3 | `approval-gated` 타입이 없어진 뒤에도 게이트는 능력으로 남아 있다는 불변식 — 새 타입을 추가할 때의 잘못된 이동을 막는다 |
| `session/minimax_code.go` `QueuesPrompts` doc | 4 | 과대 프롬프트가 스냅샷을 복원만 시키고 거부되는 것을 막는 사전 검사의 이유 |

## 판단이 갈린 것

- 컨트롤 플레인 테스트 파일의 머리 주석은 거의 다 지웠다(제거 150줄 중 약 3분의 1이 테스트 머리).
  AC 번호만 남기는 한 줄은 `docs/prd`·`docs/test`가 이미 말하는 내용의 사본이어서다. 테스트-AC 매핑은
  `// 검증 AC:`·`// 검증 시나리오:` 지시자가 맡는다.
- **main 이 문구를 바꾼 자리**(승인 게이트를 `approval-gated` 타입이 아니라 「the approval gate」로
  다듬은 4파일)는 현재 문구로 다시 판정했다. 지워진 것은 같은 말의 옛 표현이고, 남긴 것에는 새로 붙은
  계약(예: 게이트가 능력이자 타입이 아니라는 불변식)이 들어 있다.
- 이 패스로 주석이 전부 사라진 파일 7개의 원장 행은 지웠다(빈 범위는 등재가 아니다 — R1):
  `control-plane/cmd/control-plane/minimax_code_test.go` · `control-plane/internal/api/minimax_code_test.go` ·
  `control-plane/internal/session/minimax_code_test.go` · `data-plane/cmd/agent/k3s_mcp_proxy_test.go` ·
  `data-plane/cmd/agent/minimax_code_test.go` · `data-plane/cmd/agent/minimax_marketplace_test.go` ·
  `data-plane/cmd/agent/minimax_mcp_registration_test.go`.
- `control-plane/internal/service/minimax_idle_test.go` 는 main 에서 파일째 삭제됐다. 되살리지 않고
  범위와 원장에서 뺀다.

## 2026-12-27 증분 재판정 (main `c6c7942` 병합)

리뷰가 main 과의 충돌을 이유로 이 패스를 다시 거부했다. 준비 단계에서 main `c6c7942`(b7a2f68 대비 50커밋
전진)를 merge 커밋으로 얹고 원장 충돌을 풀었다. **이 파일군 18파일의 주석은 그 사이 main 에서 바뀌지
않았다** — b7a2f68 에서 c6c7942 까지의 diff 가 이 18파일에 대해 비어 있어, 2026-12-17 에 판정한 줄 수·
지문·제거 좌표가 그대로 유효하다. 게이트 R2 로 원장 11행의 실측값(18·3·10·2·77·54·20·9·9·11·31줄)과
지문이 2026-12-17 기록과 같음을 다시 확인했다. 판정 내용 자체는 바뀌지 않았다 — 새 파일도, 새 제거도,
새 유지도 없다.

## 범위 밖

- `control-plane/internal/adapter/k8s/minimax_code.go` (61줄 `c5239f2d69b8`) — 열린 PR #192 가 이 파일을
  고친다(2026-12-27 기준 여전히 open). 같은 원장 행은 열린 형제 task `rct_20261222-0001`(PR #554)가
  맡았다.
- `data-plane/cmd/agent/k3s_mcp_proxy.go` (44줄 `830e34714d94`) — 옛 근거였던 PR #411 은 merged·closed 다.
  이 행은 열린 형제 task `rct_20261213-0001`(PR #576)가 맡았다.
  정의 「좁히는 사유가 아닌 것」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」와
  「주석 400줄까지」에 따라 이번 덩어리에서 뺀다. 이 두 행을 더하면 394+61+44 = 499줄이 되어 400줄 예산을
  넘긴다.
- 나머지 L 미판정 행, D·E 표면 전부.
