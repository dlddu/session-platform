# 테스트 문서: kind 기반 풀스택 e2e

`make test-integration`이 핸들러를 **인프로세스**로 띄워 검증한다면, e2e 스위트는
`deploy/overlays/e2e/`로 **kind 클러스터에 배포된 control-plane(SUT)** 를 대상으로 API와 브라우저
양쪽에서 해피패스를 종단 검증한다.

## e2e 충실도 허용목록 (모킹 최소화 정책)

기본값은 **실환경**이다. PodOrchestrator와 StateStore 모두 실 구현이라 세션 생성 시 **진짜
Pod 오브젝트**가 1:1로 기동되고(client-go), 세션 상태는 **ConfigMap + Lease**에 저장된다
(클러스터에 배포된 SUT 기준). 세션 pod는 **실 data plane 에이전트 이미지**(`data-plane/`,
`session-platform/data-plane:dev`를 kind에 load)로 뜨므로 pod 안에서 PTY에 연결된 인터랙티브
쉘이 실제로 기동되고, create는 pod Ready에 더해 **쉘 도달(Reach, attach 스트림 open/close)**
까지 확인한 뒤에야 `active`를 반환한다(AC-D1). SUT는 **2 replica**로 배포되어 상태를
공유하므로 교차-replica 원자성(AC-C1)을 실제로 검증한다. Checkpointer(파일시스템 아카이브 —
2026-11-01 부터 모든 워크로드 타입 공통, CRIU 퇴역)는 오버레이(`deploy/overlays/e2e/`)에서 타입별 아카이브 게이트
ON(`SHELL_ARCHIVE_ENABLED`·`CLAUDE_CODE_ARCHIVE_ENABLED`·`MINIMAX_CODE_ARCHIVE_ENABLED`·
`APPROVAL_GATED_ARCHIVE_ENABLED` + MinIO 아카이브 저장소)으로 배포되고 **제품** snapshot
endpoint(`POST /api/v1/sessions/{id}/snapshot`)를 통해 **snapshot→pod 회수→접근 시 새 pod로
복원→보존 대상(쉘은 홈 디렉터리 파일 + scrollback) 왕복이 실 단언으로 검증**된다
(AC-B2/B3/D4 전용 파일 `web/e2e/lifecycle-2-snapshot-restore.spec.ts`·`e2e_b3_restore_integrity_test.go`·`e2e_d4_process_tree_test.go` — B2 만 2026-09-14 에 Playwright 로 이관됐고 셋 다 같은 e2e 잡에서 같은 SUT 를 친다). 운영 reaper는 마지막 read/write부터 60분에 도달한 세션을 스캔해
snapshot한다. 다만 배포 e2e에는 60분 시계를 가속하거나 `lastAccess`를 주입하는 제품 API가
없어 실제 시간 경계 시드는 skip이다.

검증 범위는 **생성/목록/조회/switch·read·write 해피패스 + 실 Pod 단언(AC-A1/A2) + PTY 쉘
런타임 단언(AC-D1) + 쉘 stdin/stdout 시맨틱(AC-D2/D3: write→쉘 stdin 주입, read→offset
커서 델타·offset=0 전체 재조회) + 교차-replica 일관성(AC-C1) + 아카이브 왕복(AC-B2/B3/D4)** 이다.
reaper 시간 경계(B1)와 중간 `idle` 상태의 read/write 분기(C2/C3)는 각각 제어 가능한 시계와
operational idle-state producer가 생기면 배포 e2e로 채운다.

충실도를 낮추는 치환은 **아래에 등재된 것만** 허용한다. 카테고리는 넷뿐이다:

- `GATE` — 프로덕션 기능 게이트가 off일 때 no-op으로 떨어지는 분기. off가 **프로덕션의 의도된
  동작**이고, 그 기능을 검증하는 e2e는 **오버레이에서 게이트를 on으로 올려** 실 경로를 탈 때만.
- `TRIG` — 실환경에서 결정적으로 유발할 수 없는 상태 전이를 위한 test 전용 트리거. **운영
  트리거가 별도로 실재**하고 그 대기 시간만 단축할 때. *(현재 0건 — 과거의 `SNAPSHOT-TRIG`는
  수동 아카이브 기능이 들어오면서 제품 endpoint로 승격돼 seam 자체가 사라졌다.)*
- `EXT` — 클러스터에 존재시킬 수 없는 외부 시스템 의존. kind에 실물로 배포 가능하면 그쪽이
  우선이라 쓸 수 없다(MinIO가 그 예 — 실 배포이므로 모킹이 아니다).
- `NET` — web e2e의 네트워크 인터셉트. 실 SUT가 요청 시점에 낼 수 없는 상태(서버 실패 응답·
  응답 지연 주입)로만 한정한다.

편의를 위한 치환 — 대기 시간 단축, 어서션 단순화, 플레이키 무마, **미구현 우회 stub**, 시드로
만들 수 있는 데이터의 고정 — 은 등재 대상이 아니라 **제거** 대상이다. 판정이 애매하면 제거
쪽으로 기운다. 예외는 늘지 않는 방향으로만 관리한다.

자격을 만족하지 못하는 치환이 이미 코드에 있으면 그것은 **승인 예외가 아니라 위반**이다.
숨기지도 승인하지도 않고 아래 「미해소 위반」에 상한과 함께 등재해, 줄어드는 방향으로만
움직이게 한다.

### 표기 규약

허용된 seam은 그 지점 **직전 줄**에 사유 주석을 단다. YAML·셸·Makefile은 `#` 주석을 쓰되
토큰은 동일하게 유지한다.

```
// mock-exception: <CODE> — <실환경으로 불가능한 이유 한 줄>
```

주석만 있고 미등재이거나, 등재만 있고 코드에 없으면 drift다. `scripts/check-fidelity-allowlist.py`가
아래 다섯 블록과 코드를 **양방향으로** 대조해 강제한다(등재 · 미해소 위반 · 차단 요인 · 회계 ·
집계) — `make check-fidelity`(= `make lint`에 포함), 그리고 모든 PR에서 도는 `test.yml`
`static-gates` 잡의 `e2e fidelity allowlist` 스텝.

### 등재된 seam

<!-- fidelity:registry -->
| CODE | 카테고리 | e2e에서 실제로 구동되는 구간 | 치환으로 검증되지 않는 잔여 |
| --- | --- | --- | --- |
| `DELETE-CONFLICT-ERR` | `NET` | `web/e2e/journeys/session-deletion.spec.ts`의 스냅샷 삭제 테스트는 **실 SUT 위에서** 돈다 — 세션을 `POST /api/v1/sessions`로 실제로 만들고 제품 `POST /api/v1/sessions/{id}/snapshot`으로 진짜 `snapshot` 상태(pod 회수 포함)까지 얼린 뒤, `/restore/{id}` 렌더·세션 목록·단건 조회·**재시도 DELETE(204)** 가 모두 배포된 control-plane의 실 응답이다. 인터셉트가 만드는 것은 **첫 DELETE 한 번의 409 응답뿐**이고, 나머지 요청은 같은 핸들러에서 `route.continue()`로 그대로 흘려보낸다. | 409를 낳는 **진짜 경합** — 다른 라이프사이클 연산이 세션 Lease를 쥔 상태에서 들어온 DELETE(`service.Terminate`의 `store.Lock` → `session.ErrConflict`) — 자체는 브라우저 e2e에서 검증되지 않는다. 주입은 UI의 실패 표시·재시도 경로만 확인하고, 서버가 그 상태에서 실제로 409를 내는지는 control-plane 단위 테스트와 envtest의 CAS/Lease 충돌 케이스가 담당한다. |
| `CLAUDE-PROVIDER` | `EXT` | claude-code 세션의 프롬프트 왕복에서 **응답을 만드는 주체 하나만** 인클러스터 대역(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`)으로 바꾸고 나머지는 전부 실물이다. 요청은 주 컨테이너가 오케스트레이터가 주입한 loopback `ANTHROPIC_BASE_URL`로 보내고, credential-proxy 사이드카가 **프로덕션 코드 그대로** 헤더 허용목록을 적용하고 호출자가 붙인 `Authorization`을 버린 뒤 자기 Secret 환경의 플랫폼 토큰을 주입하며, 대역의 인증서를 **실제로 검증한다** — 사설 발급자를 신뢰하는 근거는 플랫폼 ConfigMap의 optional `ca-cert` 키 하나뿐이고 시스템 루트는 대체되지 않는다. 대역은 bearer가 틀리면 401을 내므로 주입이 실제로 일어났는지가 대역 쪽에서도 확인된다. `control-plane/test/e2e_provider_reachability_test.go`가 배포 SUT의 세션 pod 안에서 이 왕복을 **버퍼드·SSE 두 형태**로 단언하고, 위조 `Authorization`이 대체되는 것까지 확인한다. **2026-09-04부터 실 CLI의 프롬프트 루프 자체가 이 표면 위에서 구동된다** — `control-plane/test/e2e_e2_prompt_invocation_test.go`가 배포 SUT의 세션 pod에서 write 한 번당 `claude` 프로세스를 실제로 기동시켜, 플랫폼이 만든 exact argv·원샷 수명·직렬 큐를 프로세스 테이블에서 관측하고 그 응답이 세션의 append-only 출력에 투영되는 것까지 단언한다(AC-E2). **2026-09-11 부터 도구 호출 갈래도 이 표면 위에서 관측된다** — `e2e_provider_reachability_test.go` 의 `TestProviderEmitsAToolUseBlockWhenThePromptAsksForOne` 이 배포 SUT 의 세션 pod 에서 프록시를 거쳐 `tool_use` 블록과 `stop_reason: "tool_use"` 를, 스트리밍에서는 `input_json_delta` 를 단언한다. | **실 provider의 계약은 여전히 미검증**이다 — 오류 응답·토큰 회계·모델 라우팅은 대역이 결정적 상수로 답하므로 드러나지 않는다. 프롬프트 루프가 이 표면으로 **성립한다는 것**은 위 구간이 확인했다. 여기 적혀 있던 잔여 둘 중 ⑵ **한 invocation이 내는 `content_block_delta`가 1개다** 는 **2026-09-10 에 해소됐다** — 대역이 프롬프트의 `e2e-reply:` 지시자에 따라 본문을 여러 델타로 나눠 내고, `claude-code-workload.md#시나리오 4` 의 파일이 그 출력이 64 KiB 청크 한계에서 **문자 경계로 잘려** 두 개의 output 이벤트로 나오는 것까지 단언한다. ⑴ 은 **좁아졌지만 남는다**: 응답은 이제 프롬프트의 **라벨과 크기**를 반영하지만 여전히 그 **의미**는 반영하지 않으므로, AC-E4(대화 연속성)와 AC-E5 의 「동결 전 대화를 참조하는 프롬프트」는 이 대역으로 단언할 수 없다(그래서 `claude-code-workload.md#시나리오 5` 는 예외 목록에 그대로 있다). 여기 적혀 있던 셋째 공백 — 대역이 `tool_use` 블록을 내지 못해 **모델이 도구를 부르는 갈래**가 이 표면에서 시작되지 않던 것 — 은 **2026-09-11 에 닫혔다**. 대역이 프롬프트의 `e2e-tool:<도구명>:<JSON 입력>` 지시자에 따라 `tool_use` 블록을 버퍼드·SSE 두 형태로 내고 `stop_reason` 도 `tool_use` 로 답하므로 `approval-gate.md#시나리오 3` 의 승인 왕복이 **진입 가능해졌다**(그래서 「차단 요인」에서 그 행이 나갔다). **그 자리에 남는 잔여는 다른 것이다**: 대역은 도구를 **지시받아서** 부르지 판단해서 부르지 않는다. *언제* 부르는가, 도구 결과를 받아 *무엇을 이어서 하는가*(결과 턴은 지시자를 담지 않아 상수 응답으로 닫힌다), 그리고 text 와 tool_use 가 **한 메시지에 섞이는** 실제 형태 — 셋 다 이 표면으로는 단언되지 않는다. 대역이 내는 도구 이름이 세션 MCP 가 실제로 등재한 것과 같은지도 여기서는 확인되지 않는다(지시자가 이름을 축자로 나른다) — 그 대조는 승인 왕복을 끝까지 도는 시나리오 파일의 몫이고, 저작은 `tbm_session-platform-scenario-e2e` 소관이다. *2026-11-05: 승인 게이트의 e2e 가 `approval-gated` 세션(실 `claude` CLI)에서 `minimax-code` 세션(실 `mcode`)으로 옮겨 가면서 그 타입의 헬퍼 파드 credential-proxy 도 같은 대역에 붙는다 — `deploy/overlays/e2e/minimax-code.yaml` 이 같은 `base-url`·`ca-cert`·bearer 를 그 타입의 Secret·ConfigMap 으로 준다. 대역이 바꿔 치는 것은 여전히 응답을 만드는 주체 하나뿐이다. 고정 `mcode`(0.6.12)가 이 대역으로 텍스트·다중 델타·`e2e-tool:` 지시자의 세션 MCP 도구 호출을 도는 것은 같은 날 로컬 실행으로 확인했고(도구 이름 규칙 `mcp__<서버>__<도구>` 가 `claude` 와 같다), 배포 SUT 위의 확인은 이 변경의 e2e 실행이 맡는다.* |
| `POCKET-AIDE-IDP` | `EXT` | 게이트를 쓰는 타입(`minimax-code`, `../prd/approval-gate.md` 「적용 타입」) 세션의 승인 왕복에서 **승인 게이트웨이는 실물**이다 — `scripts/e2e/fixtures.sh` 가 고정 커밋(`POCKET_AIDE_SHA`)의 PocketAide 서버를 소스에서 빌드해 `deploy/overlays/e2e/e2e-pocket-aide.yaml` 로 프로덕션과 같은 클러스터 주소에 세운다. 헬퍼 파드의 MCP 컨테이너가 **프로덕션 코드 그대로** `session-mcp` 서비스 어카운트의 projected 토큰(audience `pocket-aide`)으로 승인 요청을 만들고(`POST /api/external/approvals`, 외부 식별자 `{세션ID}:{요청ID}`), PocketAide 가 그 토큰을 **실 TokenReview** 로 검증해 등록된 호출자로 매핑하며, 3초 간격 폴링 뒤 `APPROVED` 일 때만 실제 외부 GET 을 한다. 결정도 앱이 쓰는 **사용자 API 그대로**(`/api/approvals/{id}/approve`) 내린다 — 하네스(`control-plane/test/harness_pocket_aide_test.go`)가 승인자로 로그인해 호출자를 등록하고 누른다. 치환은 그 **로그인을 발급하는 IdP 하나**(같은 커밋의 `cmd/oidcmock`)뿐이다. | 실 IdP 로그인(운영자의 외부 OIDC 공급자·브라우저 동의)과 **APNs 푸시 전달**은 미검증이다 — 하네스는 PKCE 흐름을 `login_hint` 로 대신 돌고, `SQS_QUEUE_URL` 이 없어 푸시는 꺼진 채 뜬다. 사람이 폰에서 무엇을 보고 눌렀는지는 여기서 드러나지 않는다. **TIMEOUT 갈래도 열리지 않는다**: `defaultApprovalTimeout`(10분)·폴링 간격(3초)이 `approval_gateway.go` 에 하드코딩이라 결정되지 않는 요청을 내면 e2e 가 10분을 태워야 한다. 운영의 호출자 등록(`session-platform/session-mcp`)은 사람이 앱에서 하는 일이라 e2e 가 대신할 수 없다 — 하네스가 등록하는 것은 kind 의 `default/session-mcp` 다. |
| `MODEL-CONFIG-STATE` | `NET` | `web/e2e/journeys/j6-model-selection.spec.ts` 의 여정 절반은 **인터셉트 없이** 실 SUT 위에서 돈다 — 배포 오버레이가 심은 실제 카탈로그(`deploy/overlays/e2e/claude-code.yaml` 의 ConfigMap `model`·`models` → `deploy/base/deployment.yaml` 의 두 env → `GET /api/v1/config`)를 그대로 받아 콤보박스 옵션과 구체 기본값 중복 제거를 확인하고, 고른 모델로 **진짜 claude-code 세션을 만들어** 배포된 control-plane 에 모델을 다시 물어 확인한다. 주입은 `GET /api/v1/config` **한 엔드포인트**에만 걸리고, 그 밖의 요청(SPA · 세션 생성 · 목록 · 단건 조회)은 핸들러를 아예 지나지 않는다. 자유 입력 갈래도 제출만은 실 SUT 로 보내 세션이 실제로 서는 것까지 본다. | 주입이 만드는 네 가지 config 응답 — **빈 카탈로그** · **구체 기본값 없음** · **503** · **응답 보류** — 자체는 배포된 SUT 에서 검증되지 않는다. 이 SUT 는 오버레이가 심은 카탈로그 하나만 낼 수 있고 그 셋을 동시에 가질 수 없다. 즉 *그 응답이 왔을 때 SPA 가 무엇을 그리는가*는 확인되지만, *제어면이 그 응답을 실제로 내는가*는 여기가 아니라 `control-plane/internal/api/config_test.go`(카탈로그 직렬화·빈 배열 보존)와 `main.go` 의 `parseClaudeCodeModels` 단위 테스트가 담당한다. |
| `STREAM-RESET-REPLAY` | `NET` | `web/e2e/journeys/j6-stream-recovery.spec.ts` 의 세션은 제품 API 로 배포 SUT 에 **진짜로** 만들어지고, 세션 목록·단건 조회는 실 응답이다. 가로채는 것은 그 **한 세션의 출력 표면 두 곳**(`/stream` · `/read`)뿐이고, 라우트 패턴이 그 세션 id 로 좁혀져 있어 다른 세션·다른 엔드포인트에는 닿지 않는다. | 이 파일 안에서 세션의 **출력 내용은 전부 위조**된다 — 실 에이전트 출력이 브라우저까지 어떻게 도달하는지는 여기가 아니라 `j6-agent-prompt-loop.spec.ts` 가 인터셉트 없이 단언한다(인클러스터 대역만이 낼 수 있는 마커가 콘솔에 뜨는 것으로). 여기서 확인되는 것은 **브라우저의 복구 대수**뿐이다: 같은 바이트 범위가 재전송돼도 한 번만 그리고, past-end `reset` 이 오면 보관 이력을 `offset=0` 재조회로 교체한 뒤 그 커서에서 재연결한다. 서버가 그 사건을 언제 내는지는 `data-plane/cmd/agent/output_stream.go` 의 단위 테스트와 AC-B3 e2e 가 담당한다. |
| `CODEX-MONITOR-RESULT` | `EXT` | kind의 시나리오 9·13에서 지정한 모니터 HOME의 모델 응답만 시험 러너가 만든다. 파드의 agent가 발급한 ticket·인수 seq·종료 시각, 역할별 MCP, 요청 API와 원장은 실제 경로를 지난다. | 외부 Codex 로그인과 모델의 판단은 검증 범위 밖이다. |
<!-- /fidelity:registry -->

*2026-11-13 나간 등재*: `PLUGIN-CRED`(EXT)는 등재를 걷었다. claude-code 의 K3s MCP 토큰이 codex 처럼
세션 파드의 loopback `k3s-mcp-proxy` 사이드카로 옮겨 가면서(`../prd/claude-code-workload.md` AC-E6),
pod 시작 전 entrypoint 부트스트랩이 사라졌고, 그 사이드카는 https 상류만 받는다. kind SUT 는 codex 와
같이 claude-code 에도 토큰을 주지 않아 사이드카가 unconfigured 로 서고, 그래서 K3s MCP 대역
(`e2e-k3s-mcp-fake.yaml`)과 인클러스터 마켓플레이스 원격(`plugin-marketplace-git.yaml`)도 오버레이에서
뺐다. **잃은 것**: 마켓플레이스 클론 → 시드 → 에이전트 설치 경로는 이제 어떤 e2e 도 밟지 않는다 —
단위 테스트(`data-plane/cmd/agent/claude_plugins_test.go`, `minimax_marketplace_test.go`)만 그 경로를 지킨다.

**새 파일이 이미 승인된 인터셉트를 재사용할 때 — 선행 task 가 아니라 같은 hunk 다.** 최상위
시나리오 파일을 새로 저작하면서 이미 등재된 `NET` 기법(예: `STREAM-RESET-REPLAY` 의 `/stream`·
`/read` 좁힌 인터셉트)을 그대로 쓰는 경우, 필요한 것은 **그 CODE 의 회계 행을 새 파일로 늘리고
`mock-exception:` 마커를 그 파일에 다는 것**이고 그것은 **저작 PR 자신의 hunk 에서 끝난다**. R5·R7
이 회계 행을 요구하므로 그 한 hunk 를 빼먹으면 CI 가 막지만, 그것은 저작을 막는 *선행*이 아니라
저작에 **딸린 절차**다. 새 CODE 를 만들 필요도 없다 — 같은 기법·같은 자격이면 같은 CODE 에
귀속시키는 쪽이 「예외는 늘지 않는 방향으로만」에 맞는다. 그러므로 `claude-code-workload.md#시나리오 9`·
`lifecycle.md#시나리오 4` 의 저작은 **이 절의 별도 작업을 기다리지 않는다**(그 두 행이 「모킹 허용목록
등재가 선행」이라 적고 이 절을 소관으로 지목하고 있으나, 여기서 미리 내주는 답이 그것이다).
아래 「차단 요인」에 행을 두지 않는 이유도 같다 — 인터셉트 기법이 이미 실재해 e2e 가 그 경로를
**밟고 있으므로** 차단 요인의 정의에 해당하지 않고, 따라서 해소 시 사라질 리터럴도 없다.

### 미해소 위반 (승인된 예외가 아니다)

여기 있는 치환은 **정책 위반이며 제거 대상**이다. 등재의 목적은 정당화가 아니라 회계다 —
개수에 상한이 걸려 있어(`상한` 집계) 새 위반이 들어오면 CI가 막고, 줄어들 때만 상한을 함께
내린다.

**표는 2026-09-05에 비었다.** 상한도 함께 **2 → 0** 으로 내려갔다 — 래칫은 위반을 **실제로 지운
그 커밋에서만** 움직인다(6 → 4 → 2 → 0). 비어 있다는 것이 "이제 인터셉트가 없다"는 뜻은 아니다:
web e2e 인터셉트는 7건이고 **전부 `NET` 승인 등재에 귀속**돼 있다. 여기가 세는 것은 *등재되지
않은* 치환이다.

⚠️ **래칫의 기계 의미를 오해하지 말 것 — R9는 양방향 미러다.** `scripts/check-fidelity-allowlist.py`
(`상한(ratchet)` 절)은 `len(violations) > budget` 과 `budget > len(violations)` 를 **둘 다** 실패로
잡는다. 즉 "상한 == 실제 위반"은 게이트가 초록일 때 항상 참이고, 상한이 "아직 여유가 있다/만석이다"
같은 상태를 표현하지는 않는다. 기계가 막는 것은 **상한을 그대로 둔 채 위반을 늘리는 것**과
**위반을 줄이고 상한을 안 내리는 것** 둘뿐이다. "예외는 늘지 않는 방향으로만"은 그 위에 얹힌
**정책 산문**이지 게이트가 아니다 — 그래서 새 `NET` 등재의 정당화는 사람이 아래처럼 적어야 한다.

**등재 seam 이 4 → 6 으로 늘어난 것을 이 정책은 후퇴로 보지 않는다.** 판정 기준은 개수가 아니라
**인터셉트가 실 SUT 가 낼 수 있는 것을 위조하는가**다. 직전까지 j6 한 파일이 `**/api/v1/**` 를
통째로 삼켜 세션 목록·상태·pod 처럼 **배포된 control-plane 이 얼마든지 낼 수 있는** 데이터까지
지어냈고, 그래서 행 단위 승인이 불가능했다. 이번 슬라이스가 그 통짜 인터셉트를 걷어내고 남긴 두
`NET` 은 각각 **한 엔드포인트**(`GET /api/v1/config`)와 **한 세션의 두 엔드포인트**
(`/stream`·`/read`)로 좁혀져 있으며, 둘 다 이 배포가 요청 시점에 **원리적으로** 만들 수 없는
상태만 낸다. 승인 3 → 7 은 그 좁힘의 산술적 결과이지 새로운 관용이 아니다.

**설계 논점이었던 「파일 분할」의 답은 계획 단계의 실측 하나로 나왔다: 배포 SUT 는 이미 실 모델
카탈로그를 낸다.** `deploy/overlays/e2e/claude-code.yaml` 이 `model: claude-opus-5-6` 과
2개짜리 `models` 를 심고 `deploy/base/deployment.yaml` 이 그것을 제어면 env 로 투영한다. CLI가 모르는 모델 ID는 응답 앞에 경고를 붙여 바이트 단위 검증을 깨뜨리므로 기본 ID는 CLI가 인식하는 값을 쓴다. 요청은 클러스터 안의 테스트 서버로만 보낸다. 그래서 "테스트마다
다른 카탈로그"라던 세 상태 중 **하나는 SUT 가 진짜로 내고 있었다** — 그 형태에 걸리는 여정은 주입
없이 실 SUT 로 옮겨졌고, 남은 것(빈 카탈로그 · 구체 기본값 없음 · 503 · 보류)만 `config` 한
엔드포인트에 남아 비로소 `NET` 자격이 깨끗해졌다. 분할의 축은 결국 AC 도 화면도 아니고
**"배포된 SUT 가 이 상태를 낼 수 있는가"** 였다.

*해소된 것*: ① `web/e2e/journeys/session-deletion.spec.ts`는 여기서 빠졌다. 세션 생성과 동결을 제품 API로
돌려 실 SUT 위에서 돌게 만들고, 남은 인터셉트를 첫 DELETE의 409 응답 하나로 좁혀
`DELETE-CONFLICT-ERR`(`NET`)로 **승인 등재**했다. 그만큼 상한도 6에서 4로 내려갔다.
③ `web/e2e/journeys/j6-agent-prompt-loop.spec.ts` 는 2026-09-05에 빠졌다 — 654줄 한 파일을
**세 파일로 나누고** 통짜 인터셉트를 걷어냈다. `j6-agent-prompt-loop.spec.ts` 는 **인터셉트 0** 으로
다시 쓰여, 제품 API 로 만든 실 claude-code 세션에 브라우저가 프롬프트를 보내고 인클러스터
provider 대역만이 낼 수 있는 마커가 콘솔에 뜨는 것 · 커서 read 의 비파괴성 · 아카이브된 세션의
Restore 왕복(수동적 관찰이 아카이브를 되살리지 않는 것 포함)을 배포 SUT 위에서 단언한다.
`j6-model-selection.spec.ts` 와 `j6-stream-recovery.spec.ts` 는 위 두 `NET` 로 승인 등재됐다.
상한은 2에서 0으로 내려갔다.

② `web/e2e/journeys/manual-archive.spec.ts`는 2026-09-04에 빠졌다 — 이쪽은 **좁히지 않고 전량
제거**했다. claude-code 세션을 제품 API로 실제로 만들고(대상을 shell로 바꾸지 않았다),
`ws-archive-session` 클릭이 제품 아카이브 경로(`CLAUDE_CODE_ARCHIVE_ENABLED`는 base에서 이미 on,
`NewAgentCheckpointer` — 2026-11-01 이전 이름 `NewAgentArchiveCheckpointer`)를 타게 한 뒤, 얼어붙은 상태와 회수된 pod를 배포 SUT에 **다시 물어**
확인한다. 중간 `Archiving…` 상태도 지연 주입 없이 관측된다 — 실 아카이브가 워크스페이스를 MinIO로
올리고 pod를 회수한 **뒤에야** 응답하기 때문이다. 예고돼 있던 `NET`(LAT) 등재는 **쓰지 않았다**:
정책이 "예외는 늘지 않는 방향으로만"이라 등재 seam을 늘리지 않고 닫는 쪽이 낫다. 상한은 4에서 2로
내려갔다.

<!-- fidelity:violations -->
| 파일 | 토큰 | 무엇을 위조하는가 | 제거 경로 (선결조건) |
| --- | --- | --- | --- |
<!-- /fidelity:violations -->

### 차단 요인 (seam이 아니다 — e2e가 그 경로를 밟지 못하는 원인)

위 「미해소 위반」이 *치환이 있어서* 생긴 drift라면, 여기 있는 것은 e2e가 그 경로를 **아예 밟지
못하는** 이유다. 형태는 둘이고 **둘 다 이 표에 온다**:

1. **치환조차 없는 공백** — 세울 대역도 실물도 아직 없어서 경로가 시작되지 않는다.
2. **등재된 치환의 표현력 부족** — 치환은 있고 등재돼 있는데 그것이 내지 못하는 것이 있어
   경로에 **진입조차 못 한다**. 치환이 있다는 이유로 이것을 표 밖에 두면, 등재↔코드가 1:1인
   동안 아무 게이트도 그 공백을 세지 않는다(그것이 2026-09-11에 이 표가 한 행 늘어난 이유다).

claude-code 워크로드 AC(AC-E1~E6)가 「AC 검증 범위」에서
통째로 공백이던 근거가 이 표였다 — 세 행이 차례로 나가면서 AC-E1이 먼저 공백을 벗었고, 그 뒤로
전용 파일이 하나씩 붙고 있다(2026-09-08 축 교체 뒤로 **무엇이 공백인지는 「집계」의
`scenario-summary` 블록이 정본**이고 단위는 AC가 아니라 시나리오다 — 여기에 옮겨 적지 않는다). seam이 아니므로 코드에
`mock-exception:` 마커도, 스캔 토큰도 남지
않는다 — R5는 이것들에 대해 영원히 침묵한다. 그래서 리터럴 단위로 대조하는 R10을 따로 둔다:
원인이 고쳐지면 선언한 리터럴이 사라져 게이트가 빨개지고, 그때 '해소 시' 칸이 예고한 등재 또는
실배포를 반드시 함께 반영해야 한다.

**원장은 종착지가 아니라 경유지다.** 판정 기준은 정의의 `EXT` 배제 조항 하나다: *"kind에
실물로 배포 가능하면 EXT를 쓸 수 없다"*(MinIO 선례). 그래서 같은 부트스트랩 안에서도 **자격
발급**과 **호스팅**의 판정이 갈리고, 판정에 따라 나가는 문이 다르다 — `EXT`면 대역을 세워
**등재 표로**, `없음`이면 실물을 배포해 **등재 없이** 나간다. 어느 쪽이든 여기 남아 있는 동안은
아직 seam이 아니다.

*나간 행*: ①**K3s MCP 자격 발급**은 대역을 세워 `PLUGIN-CRED`(EXT)로 **등재**했고,
②**마켓플레이스 호스팅**은 인클러스터 git 원격(`deploy/overlays/e2e/plugin-marketplace-git.yaml`)을 실물로
배포해 **등재 없이** 해소했다. 둘이 함께 풀리며 claude-code 세션 pod가 처음으로 Ready에 이르고,
AC-E1이 공백에서 전용 파일을 갖게 됐다. ③**제공자 도달**은 2026-09-04에 인클러스터 대역
(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`)을 세워 `CLAUDE-PROVIDER`(EXT)로 **등재**하며 나갔다 — 판정이
예고한 그대로다. 그 해소에는 딸린 조건이 하나 있었다: 프록시가 upstream 스킴을 **https로
강제**하므로(`parseCredentialProxyUpstream`) 대역을 세우는 것만으로는 부족했고, 사설 발급자를
신뢰할 길이 필요했다. 그 길은 플랫폼 설정의 **optional `ca-cert` 키**(2026-11-02부터 Secret 이 아니라 ConfigMap)로 냈다 — `k3s-mcp-url`과
같은 형태의 주소류 optional 키이고, 키가 없으면 프록시는 시스템 풀 그대로라 `deploy/base/` base는 한 줄도
바뀌지 않는다. **https 요구를 낮추는 길은 택하지 않았다**: 프로덕션 보안 게이트를 테스트 편의로
내리는 것이라 해소가 아니라 새 위반이 됐을 것이다.
④**승인 후 아웃바운드 호출의 upstream**은 2026-09-13에 정적 문서를 내는 평문 http 원본
(`deploy/overlays/e2e/fetch-origin.yaml`)을 실물로 배포해 **등재 없이** 해소했다 — ②와 같은 문으로 나갔고,
판정이 예고한 그대로다. 여기서도 딸린 조건이 하나 있었는데 그것은 스킴이었다: 인클러스터 원본이
https 여야 한다면 MCP 컨테이너가 그 인증서를 검증할 길이 없다(그 컨테이너엔 사설 발급자를 넣을
자리가 없다 — credential-proxy 가 optional `ca-cert` 로 하는 일을 여기서는 할 수 없다). #129 로
`validateFetchTarget` 이 `http` 를 함께 받게 되면서 그 고리가 끊겼다 — **평문 http 원본에는 검증할
인증서가 애초에 없다.** 관측도 치환을 들이지 않는다: 원본 자신의 액세스 로그가 그 GET 을 센다.

**표는 2026-09-13에 다시 비었다.** 2026-09-06에 들어왔던 한 행(approval-gated 세션의 **결재 이후**
구간)이 위 ④로 나가면서다. 그 행이 오래 서 있던 이유와 나간 경위는 ④에 적혀 있고, 여기 남길 것은
그 행이 **예고한 대로 나갔다**는 사실 하나다 — `해소 시` 칸이 못박은 것은 「실물 배포로 닫고 등재
없이 이 행을 지운다」였고, 착지한 것이 정확히 그것이다(새 등재 0건, 등재 seam 7 불변). 비어 있는
것이 이 표의 정상 상태는 아니다: 예고한 그대로, 새로 발견되는 원인은 여기에 다시 쌓인다.

**개수는 gap이 아니다 — 재는 것은 해소 계획의 존재다.** 차단 요인은 대부분 즉시 해소할 수 없어서
개수를 그대로 빨간불로 쓰면 영구 red가 되고 신호가 죽는다. 그래서 행마다 **소관 · 선행 · 재검토
시점** 세 칸을 두고, 그것을 **산문이 아니라 칸으로** 요구한다 — 소관·선행이 '해소 시' 산문에
섞여 있으면 사람은 읽어도 게이트와 정합성 감지는 못 읽어 인계가 조용히 유실된다(실제로
2026-09-10까지 그랬다). 형태는 `scripts/check-fidelity-allowlist.py`의 R11이 강제한다:

- **소관** — 그 방향을 실행할 **받는 쪽**. 값은 정합성 모델 id(`tbm_…`) 또는 `이 모델`. 「제품
  변경이라 이 표의 소관이 아니다」처럼 **부정문만 있는 것은 소관이 아니다** — 넘기려면 받는 쪽을
  지목해야 한다.
- **선행** — 먼저 풀려야 하는 것. 없으면 `없음`이라 적고, 그러면 그 행은 **착수 가능**이다
  (`선행: 없음` + `소관: 이 모델`인 행이 있으면 그 모델의 다음 감지가 작업을 연다).
- **재검토 시점** — ISO 날짜(`YYYY-MM-DD`) 또는 관측 가능한 사건(task id `rct_…` · PR 번호 `#NN` ·
  백틱 코드 리터럴). 「언젠가 제품이 바뀌면」처럼 관측 불가능한 것은 재검토 시점이 아니다.
  날짜로 적으면 등재일로부터 **최장 90일**을 넘기지 않는다.

⚠️ **게이트는 형태만 본다 — 날짜가 지났는지는 보지 않는다.** 경과 판정은 정합성 감지
(`tbm_session-platform-e2e-mock-policy`)의 몫이고, 거기서 작업을 여는 것이 제자리다. CI를 시계로
빨갛게 만들면 그 빨강은 이 PR과 무관한 사람에게 떨어진다. 90일 상한도 같은 이유로 게이트가 세지
않는다(등재일이 표에 없어 기계적으로 잴 수 없다는 것도 함께 사실이다).

<!-- fidelity:blockers -->
| 무엇이 막는가 | 코드 위치 | 리터럴 | 판정 | 소관 | 선행 | 재검토 시점 | 해소 시 |
| --- | --- | --- | --- | --- | --- | --- | --- |
<!-- /fidelity:blockers -->

#### 해소된 후속 인계: 승인된 fetch의 대용량 입력

원본에 도달할 수 있다는 것과 파일 결과를 만들 입력이 있다는 것은 별개다.
`tbm_session-platform-scenario-e2e/rct_20260912-0005`의 현재 시도가 넘긴 후속 원인은
기본 문서가 226바이트라 `maxInlineBodyBytes`(100,000바이트)를 넘지 못한다는 것이다.
이 인계는 `tbm_session-platform-e2e-mock-policy/rct_20260915-0001`이 위 원장에 먼저
받고, 같은 변경에서 실 원본의 대용량 경로를 제공하며 닫는다.

| 해소 방향 | 소관 | 선행 | 재검토 시점 / 해소 근거 |
| --- | --- | --- | --- |
| `deploy/overlays/e2e/fetch-origin.yaml`의 실 HTTP 원본에 고정 128 KiB 입력을 제공한다. 새 모킹 등재는 없다. | `tbm_session-platform-e2e-mock-policy` | `없음` | `/large-doc` 구현과 실 HTTP 응답 검증. 본문은 131,072바이트이고 현재 inline 상한보다 크다. |

호출 주소는 `http://fetch-origin:8080/large-doc/<session-key>`다. 키 없는 `/large-doc`도
같은 131,072바이트를 반환하며, `Content-Length`는 실제 바이트 수와 같다. 기본 `/doc`와
`/doc/<key>`는 종전 문서와 `DOCUMENT` 설정을 계속 사용한다. 두 종류 모두 원본 자신의
`/access-log`에 요청 URL을 그대로 남기므로 시나리오는 자기 세션 키로 호출 횟수를 구분한다.
`/healthz`와 로그 조회는 기록되지 않는다.

**후속 소관은 `tbm_session-platform-scenario-e2e`다.** `approval-gate.md` 시나리오
6(a)는 이 주소를 승인된 `web_fetch_get`의 입력으로 선택하고 실제 `bodyPath`와 파일 바이트를
단언해야 한다. 원본의 HTTP 검증만으로 승인 왕복·공유 볼륨·동결 복원이 검증된 것은 아니다.
시나리오 6의 스냅샷/아카이브 선행(PR #127, `tbm_session-platform-docs-impl/rct_20260912-0007`),
파킹된 PR #130, 현재 lifecycle 이관 PR #142의 범위와 승인 상태는 각 작업에서 판단한다.
따라서 이 입력 해소는 아래 시나리오 매핑·유예 수를 바꾸지 않는다.

### seam 지문 회계

seam 스캔이 잡는 `(파일, 토큰)` 쌍마다 한 행이다. 등재 seam에 귀속되거나, `위반`으로
회계되거나, 등재 대상이 아닌 이유를 밝히거나 — **셋 중 하나여야** 한다. 회계에 없는 쌍이
코드에 생기면 그것이 미등재 seam이고 CI가 막는다(체커 R5).

<!-- fidelity:ledger -->
| 파일 | 토큰 | CODE | 역할 / 등재하지 않는 이유 |
| --- | --- | --- | --- |
| `control-plane/cmd/control-plane/main.go` | `NewStubCheckpointer` | `—` | 쉘 아카이브 게이트(`SHELL_ARCHIVE_ENABLED`) off일 때 주입되는, 동결을 거부하는 스텁 체크포인터. *2026-11-01 비-seam으로 전환*: 운영 base(`deploy/base/`)와 e2e 오버레이가 모두 게이트를 켜 e2e와 운영이 같은 실 아카이브 경로를 타므로 충실도를 낮추는 치환이 아니다 — 다른 세 타입 게이트의 off 분기와 같은 지위다. 그에 따라 `SHELL-ARCHIVE-GATE` 등재와 마커를 내렸다. |
| `web/e2e/journeys/j6-model-selection.spec.ts` | `.route(` | `MODEL-CONFIG-STATE` | `GET /api/v1/config` **한 엔드포인트에만** 거는 핸들러. 이 배포가 동시에 가질 수 없는 카탈로그 구성과 요청 시점 실패·보류를 주입한다. |
| `web/e2e/journeys/j6-model-selection.spec.ts` | `route.fulfill(` | `MODEL-CONFIG-STATE` | 주입되는 응답 본문 — 빈 카탈로그 · 구체 기본값 없는 카탈로그 · 503 넷뿐이다. 세션 생성·조회는 이 핸들러를 지나지 않는다. |
| `web/e2e/journeys/j6-stream-recovery.spec.ts` | `.route(` | `STREAM-RESET-REPLAY` | 그 **한 세션의** `/stream`·`/read` 에만 거는 두 핸들러(라우트 패턴이 세션 id 로 좁혀져 있다). |
| `web/e2e/journeys/j6-stream-recovery.spec.ts` | `route.fulfill(` | `STREAM-RESET-REPLAY` | 주입되는 SSE·JSON 본문 — 같은 범위의 재전송과 past-end `reset`, 그리고 그 복구가 요구하는 `offset=0` 전체 재조회 응답. |
| `web/e2e/journeys/session-deletion.spec.ts` | `.route(` | `DELETE-CONFLICT-ERR` | 스냅샷 삭제 테스트가 첫 DELETE만 가로채려고 그 세션 URL에 거는 핸들러. |
| `web/e2e/journeys/session-deletion.spec.ts` | `route.fulfill(` | `DELETE-CONFLICT-ERR` | 주입되는 단 하나의 응답 — 409 `session state changed concurrently`(실서버 메시지와 동일). |
| `web/e2e/journeys/session-deletion.spec.ts` | `route.continue(` | `DELETE-CONFLICT-ERR` | 같은 핸들러의 통과 분기. 단건 GET도, **재시도 DELETE도** 실 control-plane이 응답하게 한다 — 이 줄이 없으면 승인 범위가 409 하나를 넘어선다. |
| `deploy/overlays/e2e/e2e-anthropic-fake.yaml` | `test-only` | `CLAUDE-PROVIDER` | 인클러스터 provider 대역. MinIO가 S3의 **실물 구현**이라 EXT를 못 쓰는 것과 반대로, 여기에는 세울 실물이 없다 — 그 서비스의 본체가 모델 자체다. 그래서 승인된 모킹 예외로 등재한다. TLS는 진짜다(사설 CA 서명): 프록시가 https를 강제하므로 대역도 인증서를 내야 하고, 그 덕분에 검증 경로가 실물로 남는다. |
| `deploy/overlays/e2e/e2e-pocket-aide.yaml` | `test-only` | `POCKET-AIDE-IDP` | 실물 PocketAide 와 그 로그인용 IdP. 치환은 **IdP(oidc-mock) 하나**이고 근거는 EXT 다 — 실 IdP 는 운영자의 외부 OIDC 공급자라 kind 안에서 로그인을 구동할 수 없다. 승인 게이트웨이 자체는 MinIO 와 같은 이유로 실물이다: 서버가 배포 가능하므로 EXT 를 쓸 수 없고, 그래서 이전의 게이트웨이 대역(`APPROVAL-GATEWAY`)을 걷었다. |
| `control-plane/test/harness_shared_test.go` | `E2E_SESSION_NAMESPACE` | `—` | 어서션용 kube 클라이언트가 볼 namespace 지정(기본 `default`). `E2E_BASE_URL`과 같은 성격의 배선이라 SUT 충실도를 낮추지 않는다. 지문에서 아예 빼는 편이 맞지만 그것은 정합성 모델 definition 개정 사안이라, 여기서는 비-seam으로 회계만 맞춘다. |
| `deploy/overlays/e2e/minio.yaml` | `test-only` | `—` | MinIO가 test 전용 저장소가 **아님**을 밝히는 서술이다 — 프로덕션과 같은 S3 코드 경로를 타는 실 배포라 `EXT` 대상이 아니다. |
| `web/e2e/journeys/deferred.spec.ts` | `test-only` | `—` | deferred skip 사유 산문. 인터셉트가 아니다. |
| `scripts/e2e/lane-runner/runner.sh` | `test-only` | `CODEX-MONITOR-RESULT` | 구독 로그인이 없는 kind에서 모델의 final 이벤트를 제공한다. |
<!-- /fidelity:ledger -->

### 집계

<!-- fidelity:summary -->
- 등재 seam **6**개 — GATE **0** · TRIG **0** · EXT **3** · NET **3**
- 코드 마커 지점 **6** / 마커 파일 **6**
- 지문 회계 행 **14** — 등재 귀속 10 · 미해소 위반 **0** · 비-seam **4**
- web e2e 인터셉트 **7**건 (승인 7 · 위반 0, 상한 **0**)
- 차단 요인 **0**건 (seam이 아니다 — 원본 도달은 2026-09-13에, 대용량 입력 후속 인계는 위 해소 기록대로 실 원본 경로로 닫았다)
- 착수 가능 **0**건 — `선행: 없음` + `소관: 이 모델` 인 행. 원장이 비었으므로 0 이다
<!-- /fidelity:summary -->

이 숫자들도 체커가 실제와 대조한다(R8) — 표만 고치고 집계를 잊으면 실패한다. 상한을 넘는
인터셉트가 들어오면 R9가 막는다.

> **시나리오 검증 범위**: 바로 위 「집계」는 **모킹 충실도**의 것이고, 시나리오 ↔ e2e 1:1
> 커버리지는 별개다. 그쪽 정본은 아래 「시나리오 ↔ e2e 파일 매핑」·「시나리오 예외 목록」·
> 「유예」와, 그 뒤 「집계」의 `scenario-summary` 블록(총계 · 예외 · 유예 ·
> 시나리오 매칭 파일 · 공백 목록)이다.
>
> **그 숫자를 여기로 옮겨 적지 말 것.** `scripts/e2e/check-scenario-mapping.sh`는 `scenario-summary`
> 마커 블록만 파싱하므로, 블록 **밖**에 복사된 집계는 얼마나 틀려도 CI가 잡지 못한다 —
> 규칙 6이 요구하는 일치는 그 사본에는 미치지 않는다. 실제로 #23이 여기 남긴 `AC 21개`
> 사본은 #46이 AC를 21 → 27로 늘린 뒤에도 게이트 초록 아래에서 낡은 채로 남아 있었다.
>
> 남은 미검증 분기는 `idle` 상태에 도달할 방법이 없어서 생긴 것뿐이며(read/write/switch의
> idle 경로), AC-B1의 트리거 정책과 함께 풀린다 — §「남은 미검증 분기」 참고.

## 빠른 실행 (로컬)

전제: Docker, [kind](https://kind.sigs.k8s.io), `kubectl`, Go 1.24+, Node 22+.

```bash
make check-scenario-mapping          # 시나리오 ↔ e2e 1:1 정합성 (정적 — 클러스터 불필요)
make e2e-up                          # kind 생성 + 이미지 빌드/load + deploy/overlays/e2e/ 적용 + 헬스 대기
cd control-plane && go test -tags=e2e ./test/...   # API e2e (시나리오별 전용 파일 + 스모크)
cd web && npx playwright test        # 브라우저 e2e (smoke + journeys/) — 최초 1회 `npx playwright install chromium`
make e2e-down                        # kind 클러스터 제거
```

`make e2e-api` / `make e2e-web` / `make e2e`(둘 다)도 같은 일을 한다. 두 스위트 모두
`E2E_BASE_URL`(기본 `http://localhost:8080`)로 SUT를 찾으므로, 다른 곳에 떠 있는
control-plane을 대상으로도 그대로 돌릴 수 있다. 매핑 체크는 SUT 없이 언제든 돌아간다.

## 매니페스트 구조 (kustomize base/overlay)

프로덕션 `deploy/base/`가 **base**(kustomization.yaml: rbac·deployment·service)이고,
`deploy/overlays/e2e/`는 그 위에 kind 전용 차이만 얹는 **overlay**다:

- `images` 변환으로 control-plane 이미지를 `ghcr.io/...:latest` → 로컬 빌드
  `session-platform/control-plane:dev`(+ `imagePullPolicy: IfNotPresent`)로 교체한다.
- control-plane Service를 **NodePort**(`nodePort: 30080`)로 patch한다(base는 ClusterIP).
- control-plane Deployment를 **2 replica**로 patch해 교차-replica 상태 공유(AC-C1)를 e2e에서
  검증한다(base는 `replicas: 1`; 프로덕션 스케일은 별개 운영 결정).

`kubectl apply -k deploy/overlays/e2e/`(= `scripts/e2e/up.sh`) 한 줄로 base + patch가 적용된다.
Flux는 `deploy/overlays/prod/`(= base + namespace)를 적용한다.

## SUT 도달 방식

- overlay가 control-plane Service를 **NodePort**(`nodePort: 30080`)로 patch한다.
- `deploy/overlays/e2e/kind-config.yaml`의 `extraPortMappings`가 host `:8080` → node `:30080`을 연결한다.
- 따라서 백그라운드 port-forward 없이 `http://localhost:8080`으로 SUT에 직결된다.
- NodePort는 **overlay에 한정**된다. 프로덕션 base(`deploy/base/`)의 Service는 ClusterIP 그대로다.

`scripts/e2e/up.sh`는 멱등하다 — 클러스터가 이미 있으면(CI 잡이 먼저 만든
경우) 생성 단계를 건너뛰고 build/load/deploy/대기만 수행한다.

## CI

PR 진입점은 `.github/workflows/pr.yml` 하나다(필수 체크는 그 안의 `pr-gate`). e2e는 그 안의 `e2e`
잡이 재사용 워크플로 `.github/workflows/e2e.yml`을 호출하는 형태로, `image` 잡(`image.yml`)이 PR head
SHA로 발행하는 이미지 둘을 쓴다 — `needs`로 발행을 기다리지 않고 `image`와 **나란히** 시작해, 이미지가
필요 없는 kind 생성·fixture 빌드를 발행과 겹치고 태그는 잡 안에서 기다린다(`image` 잡이 실패하면 대기도
실패로 끝난다). `changes` 잡이 `control-plane/**`·`data-plane/**`·`web/**`·
`deploy/**`·`scripts/e2e/**`·`Makefile`·워크플로(`e2e.yml`·`image.yml`·`pr.yml`) 변경을 감지한 PR에서만
돈다(무관 PR에서는 skipped — `pr-gate`가 통과로 친다). e2e.yml은 매트릭스 잡 하나로, **항목마다 자기
러너·자기 kind SUT**를 띄운다 — API 샤드 6개(`go test -list`로 얻은 최상위 테스트를
`scripts/e2e/api_shard.py`가 `scripts/e2e/api-test-durations.tsv`의 실측 소요시간으로 긴 것부터
가장 가벼운 샤드에 배정, 표에 없는 새 테스트는 기본값 15초로 배정)와 브라우저 스위트 1개. 같은 SUT를
동시에 쓰지 않으므로 테스트 간 공유 상태가 생기지 않는다. 각 항목의 흐름: 체크아웃 직후 kind 생성을
백그라운드로 시작하고(`helm/kind-action`은 설치만), 그 사이에 발행된 arm64 이미지 둘을 (발행되는 대로)
pull해 로컬 태그(`session-platform/control-plane:dev` 등)로 붙이고 fixture 이미지(`scripts/e2e/fixtures.sh`
— PocketAide·oidc-mock·drop)를 빌드 → 셋을 수거 → `SKIP_IMAGE_BUILD=1 SKIP_FIXTURE_BUILD=1 make e2e-up`(빌드
없이 모든 이미지를 `kind load` 한 번으로 워커 노드에만 싣고 배포) → 자기 몫의
`go test -tags=e2e -run …` 또는 Playwright. 그래서 e2e가 검증하는 바이트는 프리뷰·운영이 쓰는 그
이미지다. 브라우저 항목은 Playwright 브라우저·시스템 의존성 설치를 체크아웃 직후 백그라운드로 시작해
SUT 기동과 겹친다. 실패 시 Playwright 리포트/trace를 아티팩트로 올린다. 이미지가 필요 없는
lint/unit/build/integration 잡과 실 kube-apiserver로 CAS/Lease 단일-승자(AC-C1)를 검증하는
**envtest 잡**은 `test.yml`에서 모든 PR에 `image`를 기다리지 않고 돈다.

test.yml에는 e2e 파일을 클러스터 없이 지키는 게이트 둘이 더 있다(둘 다 모든 PR에서 실행):

- **`시나리오 ↔ e2e 1:1 mapping` 스텝**(`static-gates` 잡) — `scripts/e2e/check-scenario-mapping.sh`. 아래 매핑 표·예외
  목록·유예 표·집계가 실제 파일 헤더 선언 및 `docs/test/*.md`의 시나리오 집합과 일치하는지
  검사한다. 파일이나 시나리오를 추가·이동·삭제했는데 등재를 갱신하지 않으면 여기서 막힌다.
- **`go vet (e2e build tag)`** — e2e 스위트는 빌드 태그 뒤에 있어 기본 vet이 컴파일하지
  않는다. 이 스텝이 없으면 e2e 파일의 타입 오류를 kind 잡에 가서야 알게 된다.


## 시나리오 ↔ e2e 매핑 규칙 (1:1)

이 문서는 **테스트 시나리오 ↔ e2e 파일 매핑의 등재 SSOT**다. 시나리오 자체의 SSOT는 이 문서를
제외한 `docs/test/*.md`의 `### 시나리오 N: …` 헤딩이고, 매핑의 SSOT는 각 매칭 단위 파일 헤더의
`// 검증 시나리오:` 선언이다. 이 절의 표들은 그 둘을 잇는 등재이며,
`scripts/e2e/check-scenario-mapping.sh`가 셋의 일치를 기계적으로 강제한다
(`make check-scenario-mapping`, test.yml에서 모든 PR에 실행 — 클러스터 불필요).

**시나리오 식별자**는 `<문서 파일명>#시나리오 <N>`이고 `<N>`은 **헤딩이 스스로 단 번호 토큰**이다 —
`approval-gate.md#시나리오 2-1`처럼 하위 번호가 실재하므로 헤딩에서 그대로 베껴 온다.
서수를 다시 매기지 않는다. 문서 중간에 시나리오가 삽입돼 번호가 밀리면 **식별자가 바뀐 것**이므로
헤더 선언과 아래 표를 함께 갱신한다.

**매칭 단위**는 Playwright 단일 스위트다:

- `web/e2e/*.spec.ts` — Playwright (**최상위만**)

`control-plane/test/`의 Go 테스트는 **매칭 단위가 아니다.** 다만 유예 행의 **현행 대체 검증**으로서
자신이 검증하는 시나리오를 계속 선언할 수 있다 — 테스트를 읽는 사람에게 그 한 줄이 필요하다. 대신
그 선언과 유예 표의 `현행 대체 검증` 칸이 **정확히 같은 쌍**이어야 하고, 게이트가 둘을 diff로
대조한다(규칙 6). 선언이 낡아도, 표가 낡아도 빨개진다.

규칙:

1. **시나리오 → 파일 유일**: 예외 표·유예 표 **어느 쪽에도 없는** 시나리오는 자신을 선언한 매칭 단위
   파일을 정확히 1개 갖는다. 0개면 공백, 2개 이상이면 중복 — 둘 다 위반이다.
2. **파일 → 시나리오 유일**: 매칭 단위 파일은 **실재하는 시나리오** 정확히 1개만 선언한다. 셋업으로
   다른 시나리오의 경로를 경유하는 것은 검증으로 세지 않는다 — 선언한 것만 센다. 뒤집어서, **매칭
   단위가 아닌 파일은 선언을 갖지 않는다.**
3. **비-시나리오 파일**: 스모크/인프라 검증만 하는 매칭 단위 파일은 `// 검증 시나리오: 없음 (스모크·인프라)`로
   선언하고 아래 「비-시나리오 파일 등재」에 올린다. 어디에도 없는 파일은 고아(위반).
4. **예외 표(영구 면제)**: e2e 자동 검증이 **원리적으로** 곤란한 시나리오는 사유·대체 검증 수단과 함께
   「시나리오 예외 목록」에 올린다. 등재된 시나리오는 파일이 없어도 위반이 아니다. **"지금은 둘 수
   없다"는 예외 사유가 아니다** — 그것은 규칙 7의 유예다.
5. **참조 무결성**: 존재하지 않는 시나리오를 선언하거나 두 표 중 어디에든 등재하면 위반. 한 시나리오를
   두 표에 동시에 올리는 것도 위반이다 — 둘은 서로 다른 질문에 답하고(영구 면제 / 지금은 둘 수 없다)
   한 시나리오의 판정은 하나다.
6. **매칭 단위 밖 선언은 대체 검증이다**: `control-plane/test/**`와 `web/e2e/*/`(하위 디렉터리)의
   파일이 `// 검증 시나리오:` 헤더를 가지면, 그것은 매핑이 아니라 **그 시나리오의 현행 대체 검증**을
   뜻한다. 유예 표가 같은 쌍을 `현행 대체 검증` 칸에 갖고 있어야 하며, 게이트가 양쪽을 대조한다.
   대체 검증이 없는 유예 행의 그 칸은 `없음`이고, 그런 행에는 대응하는 선언이 없어야 한다.
7. **유예 표(임시 보류)**: 예외 사유는 없는데 **지금 매칭 파일을 둘 수 없는** 시나리오는 「유예」 표에
   **사유 · 현행 대체 검증 · 소관 · 해제 조건**과 함께 올린다. 사유는 무엇이든 될 수 있다 — 기능
   미구현, 다른 스위트가 아직 그 검증을 들고 있음, 하네스 선행에 막힘. 행이 사라지는 방법은 그
   시나리오를 선언하는 매칭 단위 파일이 생기는 것 하나뿐이고, 해제 조건은 반드시 **누가 무엇을 하면
   풀리는지**로 적는다. 해소가 이 원장 밖이면 `소관` 칸이 그 소유자를 지목한다.
8. **집계 일치와 미분류 공백 금지**: 아래 「집계」가 1~7의 실제 상태와 일치해야 한다. 불변식은
   **(시나리오 − 예외 − 유예) = (매칭 파일 + 공백)** 이고, **공백이 1 이상이면 게이트가 실패한다.**
   공백은 「아직 판정하지 않았다」는 뜻이고 그것이 초록 아래 쌓이는 것을 막는 것이 이 규칙이다. 새
   시나리오를 추가해 붉어졌다면 고치는 법은 한 줄이다 — 두 표 중 맞는 곳에 행을 더하거나, 파일을
   쓰거나. 유예가 0이 되는 날 완전 1:1이다.

> **2026-09-12 매칭 공간 축소.** 매칭 단위가 `control-plane/test/e2e_*_test.go` + `web/e2e/*.spec.ts`
> 합집합에서 **Playwright 최상위 단독**으로 좁혀졌다. 그때까지 Go 파일이 들고 있던 27개 시나리오는
> 검증이 사라진 것이 아니라 **매칭 공간 밖으로 나간 것**이라, 전부 유예 표에 `현행 대체 검증 = 그 Go
> 파일`로 등재했다. 같은 개정에서 「구현 대기」와 「저작 대기」 두 표가 **유예 표 하나로 합쳐졌다** —
> 둘은 사유가 다를 뿐 답하는 질문("지금 파일을 둘 수 없다")이 같아서, 사유를 표의 칸으로 내리면 표가
> 하나로 족하다. Go 파일의 `// 검증 시나리오:` 헤더는 **그대로 둔다** — 이제 매핑이 아니라 대체 검증
> 선언이고(규칙 6), 게이트가 유예 표와 대조한다. 그 파일이 삭제될 때 선언도 함께 사라진다.

> **2026-09-08 축 교체.** 이 문서는 2026-09-08까지 **AC ↔ e2e** 1:1을 등재했다. 판정 축이 AC에서
> **테스트 시나리오**로 바뀌면서 헤더 선언(`검증 AC:` → `검증 시나리오:`)·등재 표·게이트를 함께
> 옮겼다. 옛 AC 키는 아래 표의 「기존 AC 키(참고)」 칸에 남겨 두었지만 **게이트가 읽지 않는
> 참고값**이다 — 시나리오와 AC의 연결에 대한 정본은 각 `docs/test/*.md` 시나리오의 `**검증 AC**`
> 줄이고, 둘이 갈리면 그쪽이 옳다.

## 시나리오 ↔ e2e 파일 매핑

파일 단위 표다(테스트 함수 단위가 아니다). 한 시나리오의 전용 파일은 두 스위트 중 **한쪽에만**
있다. **축 교체 이전에 있던 파일의 이름은 아직 옛 AC 키를 따른다**(`e2e_b3_restore_integrity_test.go`)
— 파일명 규약은 모델이 강제하지 않고, 개명은 주석 판정 원장(`docs/comment-policy/ledger.md`)의 등재 경로를
깨므로 별도 슬라이스다. **축 교체 이후에 새로 저작하는 파일은 시나리오 키를 따른다**
(`e2e_<문서 키>_<N>_<슬러그>_test.go`, 예: `e2e_state_api_5_wire_validation_test.go`) — 지킬 옛 AC 키가
없는 파일에 없는 키를 지어 붙이지 않기 위해서다(`state-api.md#시나리오 5`처럼 AC 셋에 걸친 시나리오는
단일 AC 키 자체가 거짓이 된다). 개명 슬라이스가 오면 나머지도 이 모양으로 모인다.

**이관으로 새로 서는 매칭 단위(Playwright)도 같은 모양을 확장자만 바꿔 쓴다** —
`<문서 키>-<N>-<슬러그>.spec.ts`(예: `web/e2e/lifecycle-2-snapshot-restore.spec.ts`). 이관은 옛 AC
키를 이어받을 이유가 없다(옮겨 가는 것은 파일이 아니라 단언이고, 새 파일은 축 교체 이후에 태어난다).

<!-- scenario-mapping:begin -->
| 시나리오 | 파일 | 스위트 | 무엇을 단언하나 |
| --- | --- | --- | --- |
| `lifecycle.md#시나리오 2` | `web/e2e/lifecycle-2-snapshot-restore.spec.ts` | playwright | 제품 `POST /snapshot` 으로 동결한 세션에 **명시적 접근**(`POST /switch`)을 하면 `active` 로 전이하고 **동결 전과 다른 pod** 위에 복원된다는 것, 그리고 그 전이가 뒤이은 조회에도 같은 pod 로 남아 있다는 것. |
| `codex-workload.md#시나리오 1` | `web/e2e/codex-workload-1-agent-type.spec.ts` | playwright | 새 세션 화면에 `Codex` 카드와 그 고정 안내가 있고, 그 타입으로 만든 세션이 `active` 의 `codex` 세션이며 에이전트 작업 화면(프롬프트 입력·ChatGPT 로그인 안내)으로 열리고, 목록 카드가 `◇ codex` 태그를 단다는 것. 프롬프트는 보내지 않는다 — 로그인은 시나리오 3(예외)의 몫이다. |
| `codex-workload.md#시나리오 7` | `web/e2e/codex-workload-7-plugin-refresh.spec.ts` | playwright | `codex` 세션 작업 화면의 Actions 패널에만 `Refresh plugin skills` 가 있고, 누르면 세션이 `active` 로 남은 채 결과 알림(kind SUT 는 마켓플레이스 토큰이 없어 「새로 받을 마켓플레이스가 없다」)과 출력 안내 줄이 나타나며, `shell` 세션에 같은 API 를 부르면 422 라는 것. |
| `multitenancy.md#시나리오 4` | `web/e2e/multitenancy-4-operator-ui.spec.ts` | playwright | 테넌트가 설정된 SUT 에서 운영자의 새 세션 화면에 테넌트 선택(기본 무소속)이 있고, `e2e-alpha` 를 고르면 타입 카드가 `shell`·`codex` 로 좁혀지며, 그렇게 만든 세션이 `tenant: e2e-alpha` 로 저장되고 목록에서 태그·필터(새로고침 뒤 포함)로 갈린다는 것. |
| `codex-task-workload.md#시나리오 1` | `web/e2e/codex-task-workload-1-agent-type.spec.ts` | playwright | 새 세션 화면에 `Codex task` 카드와 추론 수준 선택지(`CLI default`·`minimal`~`xhigh`)가 있고, `high` 를 골라 만든 세션이 `active` 의 `codex-task` 세션이며 작업 화면의 Workload 패널과 조회 응답에 `reasoningEffort=high` 가 있다. 끝에 세션을 지워 풀 슬롯을 돌려준다. |
| `lifecycle.md#시나리오 5` | `web/e2e/lifecycle-5-recover-deleted.spec.ts` | playwright | 동결 → 삭제해 조회가 404 인 `shell` 세션이 `POST /recover` 로 **같은 id·이름**의 `active` 세션이 되어 **동결 전과 다른 pod** 위에 서고, offset 0 read 가 동결 전 마커 줄을 돌려준다는 것. 살아 있는 id 의 recover 는 409, 동결된 적 없는 id 는 404. 끝에 세션을 지운다. |
<!-- scenario-mapping:end -->

## 시나리오 예외 목록

e2e 자동 검증이 곤란해 전용 파일을 두지 않는 시나리오. 등재된 시나리오는 파일이 없어도 위반이 아니다.

<!-- scenario-exceptions:begin -->
| 시나리오 | 사유 | 대체 검증 수단 |
| --- | --- | --- |
| `lifecycle.md#시나리오 1` | 운영 트리거가 **60분 실시간 유휴 대기**라 e2e에서 그대로 재현할 수 없고, 트리거 정책(grace/override, 바쁜 쉘 처리) 자체가 아직 미확정이다 — `control-plane/internal/service/session.go`·`reaper.go`의 `TODO(policy)`. 상태 전이·pod 회수라는 **관측 계약**은 제품 `POST /sessions/{id}/snapshot`으로 이미 `architecture.md#시나리오 3`·`lifecycle.md#시나리오 2`·`lifecycle.md#시나리오 3`·`shell-workload.md#시나리오 4`의 파일이 검증하고 있어, 남은 미검증분은 **타이밍 정책** 하나다. | `internal/service/reaper_test.go`(유휴 경계 60분 전/후 동작을 가짜 시계로 단위 검증) + 위 네 시나리오의 e2e(동결→회수→복원 계약). 트리거 정책이 확정되면 예외를 걷고 전용 파일을 신설한다. |
| `approval-gate.md#시나리오 5` | 기대 결과의 후반이 **유휴 한계 도달 시 동결**이라 `lifecycle.md#시나리오 1`과 같은 60분 실시간 대기에 걸린다. 시계를 앞당길 경로가 없다 — 한계는 컴파일 상수 `session.MaxIdle`이고 `control-plane/cmd/control-plane/main.go`가 그것을 그대로 리퍼에 넘긴다(env로 조절되는 것은 `IDLE_SCAN_INTERVAL` **스캔 주기**뿐이라 한계 자체는 움직이지 않는다). 앞부분(승인 대기 중 `lastAccess` 갱신)만 떼어 e2e로 사면 시나리오가 기술한 대조(결정 후 갱신이 멈추고 정상 동결)를 잃어 **반쪽이 초록으로 위장**한다. 미구현이 사유가 아니다 — 승인 중 갱신은 실재한다. | `control-plane/internal/service/approval_idle_test.go`(가짜 시계로 승인 대기 중 갱신 / 결정 후 정지를 둘 다 단위 검증 — 파일 헤더가 스스로 이 시나리오를 지목한다) + `reaper_test.go`(60분 경계) + `shell-workload.md#시나리오 5`의 e2e(클라이언트 I/O 기준 유휴 판정). `session.MaxIdle`이 주입 가능해지면(트리거 정책 확정과 같은 선행) 예외를 걷고 전용 파일을 신설한다. |
| `claude-code-workload.md#시나리오 5` | 기대 결과가 **실 모델의 의미 응답**이다 — 두 번째 답에 「다르마」가 들어 있고, 세 번째 답이 `marker.txt`를 언급해야 한다. SUT의 공급자는 상수 응답 대역이라(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`이 스스로 「여기 응답은 결정적 상수」라 적는다) 그 문장들을 만들 수 없고, 실 공급자를 붙이면 외부 자격 증명·과금과 비결정적 산출물에 판정을 맡기게 된다. 문서 자신의 비고도 같은 결론을 적는다 — 「실제 응답 의미(“다르마” 포함)는 provider opt-in smoke 대상」. | `data-plane/cmd/agent/claude_test.go`(첫 성공 실행 뒤에만 `--resume`이 붙고 실패 뒤에는 붙지 않음, 세션 고정 HOME·workdir argv) + `data-plane/claude-runner/runner.test.mjs`(기록한 SDK 세션 ID로 재개하는 계획) + `claude_archive_test.go`(아카이브 왕복 뒤에도 같은 대화 상태로 재개) + `architecture.md#시나리오 2`의 e2e(세션 간 격리를 파드 1:1로) + provider opt-in smoke. 배선이 아니라 **의미**만 남은 잔여이므로, opt-in smoke가 상설 잡이 되면 예외를 걷는다. |
| `codex-workload.md#시나리오 3` | 기대 결과가 **사람의 브라우저 승인과 실 ChatGPT 구독 계정**에 걸린다 — device code 는 사람이 계정으로 로그인한 브라우저에서 입력해야 승인되고, 그 계정의 보안 설정이 device code 로그인을 허용해야 한다. 승인 끝점은 OpenAI 의 것이라 kind 에 실물로 둘 수 없고, 대역을 세우면 로그인 뒤의 대화가 실 모델이 아니게 된다(`EXT` 대역이 서도 이 시나리오의 「같은 턴이 이어서 실행된다」는 관측되지 않는다). | data plane 단위 테스트 — 러너 안내 줄의 투영(`data-plane/cmd/agent` 의 codex 투영 테스트)과 러너의 로그인 분기(`data-plane/codex-runner` 테스트). 실계정 왕복은 운영 확인. |
| `codex-workload.md#시나리오 5` | 시나리오 3 위에 서 있다 — 로그인된 세션이 있어야 동결·복원 뒤 「로그인 안내 없이 이어서 답한다」를 관측할 수 있다. 아카이브 왕복 자체는 다른 에이전트 타입과 같은 경로라 그쪽 시나리오(`claude-code-workload.md#시나리오 6`)가 SUT 에서 돈다. | 아카이브 대상 트리에 `~/.codex/auth.json` 과 스레드 파일이 들어가고 관리형 `config.toml` 이 복원 때 다시 쓰인다는 data plane 단위 테스트, 그리고 같은 아카이브 경로의 `claude-code-workload.md#시나리오 6` 대체 검증. |
| `codex-workload.md#시나리오 6` | 금지 아이템(`command_execution`·`file_change`·`web_search`)은 **실 모델이 그 도구를 부를 때만** 생긴다. 셸·웹 도구는 설정이 꺼 두었으므로 SUT 에서 그 이벤트를 결정적으로 일으킬 경로가 원리적으로 없다 — 일으킬 수 있다면 그것이 곧 AC-J5 위반이다. | `data-plane/codex-runner` 의 `node --test` — 금지 아이템 이벤트 열을 받은 러너가 안내를 남기고 비영 코드로 끝나는지. |
| `codex-workload.md#시나리오 8` | 기대 결과가 **실 모델이 하위 에이전트를 띄우는 턴**이다 — 하위 에이전트 도구는 모델만 부르고, 그 턴은 실 ChatGPT 로그인 뒤에만 돈다(`codex-workload.md#시나리오 3` 과 같은 사유). app server 를 대역으로 바꾸면 남는 것은 러너의 계약뿐이라 단위 테스트와 같은 것을 재는 셈이다. | `data-plane/codex-runner` 의 `node --test` — 가짜 app server 로 메인 턴 뒤 도는 하위 에이전트를 기다린 뒤 그 마지막 메시지를 세션 출력 안내 줄에 남기고 턴을 더 열지 않는지(*2026-11-14 개정*), 하위 에이전트 메시지가 메인 답으로 나가지 않는지, 대기 상한을 넘은 에이전트를 `turn/interrupt` 로 중단해 「중단」으로 넘기는지, 메인 턴 중에 끝난 에이전트는 안내 줄에 싣지 않는지, 하위 에이전트의 금지 아이템이 턴을 멈추는지. 실 codex 0.166.0 app server 와의 핸드셰이크·스레드 시작·재개는 수동 스모크로 확인했다. |
| `agent-auth-pool.md#시나리오 4` | 동기화는 **턴 앞뒤와 턴 중**에 돈다. SUT 에서 `codex-task` 턴을 돌리려면 실 ChatGPT 로그인이 필요하고(`codex-task-workload.md#시나리오 3` 과 같은 사유), `claude-code` 는 풀을 쓰지 않는다(AC-E7). 슬롯에 가짜 파일을 넣어도 CLI 가 그것으로 공급자에 붙지 못해 턴이 로그인 단계에서 끝난다. | `data-plane/cmd/agent` 의 `go test` — `auth_slot_test.go`(턴 전·중·후 동기화, 반쯤 쓰인 파일을 로그아웃으로 읽지 않음, 원자적 쓰기, `GET /auth-slot`)와 아카이브에서 로그인 파일이 빠지는지. |
| `agent-auth-pool.md#시나리오 5` | 매니저 작업 DB MCP 는 사이드카가 **파드 loopback**(`127.0.0.1:8093/manager-work-db/mcp`)에만 연다 — control-plane HTTP API 에도 브라우저에도 그 경로가 없고, 모델이 부르는 길은 실 ChatGPT 로그인 뒤의 턴이다(`codex-workload.md#시나리오 3` 과 같은 사유). 파드 모양 (a) 는 kube 관측이라 `codex-workload.md#시나리오 2` 의 파일과 같은 처지다. | `control-plane/test/codex_orchestrator_test.go` 의 `go test -tags=integration`(`TestCodexChat_SlotSplitsLoginAndDatabase` — PVC 하나·subPath `auth`/`db`·`slot-init` 만 슬롯 전체·주 컨테이너 env, `TestCodexChat_RefusesWithoutSlot`) + `data-plane/cmd/agent/manager_work_db_mcp_test.go`(옵트인 없는 사이드카는 원장 넷뿐이고 raw 호출이 거절되는 것·`MANAGER_WORK_DB_RAW_SQL` 값 판정·**옵트인된 사이드카의 모니터 레인에는 raw 가 목록에 없고 불러도 부모 레인이라는 오류로 거절되며 부모 레인·레인 하나인 매니저에는 서는 것**(`TestManagerWorkDBMCP_RawSQLIsParentLaneOnly`)·디버그 사이드카의 `raw_exec`→`raw_query` 왕복·SQLite 오류가 `isError`·행 상한·늦게 생긴 디렉터리·`/manager-work-db/mcp` 밖은 프록시로)와 `control-plane/internal/adapter/k8s/manager_work_db_test.go`(그 스위치는 사이드카에만, optional ConfigMap 키로) + `e2e_codex_2_pod_shape_test.go` 가 SUT 파드의 슬롯 마운트를 함께 단언한다. (e) 의 「다음 세션이 이어받는다」는 같은 PVC 를 다시 마운트하는 것이라 저장 계층의 보장이다. |
| `codex-task-workload.md#시나리오 3` | `codex-workload.md#시나리오 3` 과 같다 — device code 승인은 사람의 브라우저와 실 ChatGPT 구독 계정이 필요하다. 그 뒤의 「다음 세션은 로그인하지 않는다」도 그 로그인 위에 서 있다. | `data-plane/cmd/agent` 의 `go test`(`codex_task_test.go` — 슬롯 파일이 있으면 턴 전에 HOME 으로 오고 턴 뒤 갱신이 슬롯으로 간다)와 `data-plane/codex-runner` 의 `node --test`(작업 모드 스레드 옵션). |
| `codex-task-workload.md#시나리오 5` | 기대 결과 (c) 가 **로그인된 슬롯 위의 실 모델 응답**이다. 아카이브 왕복 자체는 다른 에이전트 타입과 같은 경로라 `claude-code-workload.md#시나리오 6` 이 SUT 에서 돈다. | `data-plane/cmd/agent` 의 `go test` — 아카이브에 `home/.codex/auth.json` 이 없음, 그리고 control plane 단위 테스트(`internal/service/auth_pool_test.go`)의 동결 커밋 뒤 반납·복원 전 재임대. |
| `claude-code-workload.md#시나리오 10` | e2e 의 `claude-code` 는 공급자 대역(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`)에 붙는 `gateway` 모드다(AC-E7) — 구독 모드는 실 Claude 구독 계정의 OAuth 토큰(`claude setup-token`)과 실 공급자가 필요하다. 가짜 토큰으로 구독 모드 파드를 띄우면 CLI 가 공급자에 붙지 못해 첫 턴이 실패한다. | control plane `go test -tags=integration`(`test/auth_pool_orchestrator_test.go` — 구독 모드 pod spec 에 credential-proxy·`ANTHROPIC_*`·슬롯 PVC 가 없고 `CLAUDE_CODE_AUTH_MODE` 와 `oauth-token` secretKeyRef 가 있음, 게이트웨이 모드는 그대로이고 토큰 없음)와 data plane `go test`(`claude_subscription_test.go` — 토큰 없음·공백·`ANTHROPIC_*` 거부, 거부 메시지에 토큰 없음, 토큰 redaction). |
| `architecture.md#시나리오 4` | 기대 결과가 **모델이 받은 입력**이다 — 그것은 공급자 쪽(실 모델 호출의 요청 본문, Codex rollout)에만 있고 control-plane HTTP API 에도 브라우저에도 나오지 않는다. e2e 의 공급자 대역으로 요청 본문을 잡아도 그것이 재는 것은 러너·에이전트가 SDK·app server 에 넘긴 입력, 곧 아래 단위 테스트가 이미 재는 것이고, 에이전트 CLI·SDK 자체가 붙이는 입력과 구별하려면 실 공급자 턴이 필요하다. | `data-plane/cmd/agent/prompt_harness_guard_test.go`(플랫폼 소스에 지시 키·시스템 프롬프트 덧붙이기·`CLAUDE.md`·`AGENTS.md`·MCP `instructions` 없음, claude-code 시스템 프롬프트는 `claude_code` 프리셋 그대로) + `data-plane/claude-runner` `node --test`(턴 입력이 프롬프트 뒤에 아무것도 내지 않음, 거부 메시지에 지시 없음) + `data-plane/codex-runner` `node --test`(플랫폼이 턴을 열지 않음) + `codex_test.go`·`codex_task_test.go`(관리형 설정에 `developer_instructions` 없음) + `scheduler_test.go`(예약 회차가 등록한 프롬프트 그대로) + `codex_plugin_refresh_test.go`(새로고침 뒤 다음 턴 프롬프트가 사용자의 것 그대로). 실 모델 대화 기록 확인은 PR 프리뷰 수동 검증(2026-11-14, #238 — Codex rollout에 플랫폼 문장 없음). |
<!-- scenario-exceptions:end -->

## 유예

예외 사유는 없는데 **지금 매칭 파일을 둘 수 없는** 시나리오(규칙 7). 예외(영구 면제)와 달리 **임시
등재**이며, 해제 조건이 충족되면 1:1 판정 대상으로 복귀한다. 사유는 한 가지가 아니다 — 기능 미구현,
다른 스위트가 아직 그 검증을 들고 있음, 하네스 선행에 막힘이 모두 여기 온다.

읽는 법: **`해제 조건`이 「지금 바로 할 수 있는 일」인 행부터 집는다.** 그 밖의 행은 `소관`이 가리키는
쪽이 움직여야 열린다. 「현행 대체 검증」이 있는 행은 **커버리지 구멍이 아니다** — 검증은 돌고 있고
매칭 공간 밖에 있을 뿐이라, 그 행의 해제는 새 검증을 발명하는 일이 아니라 옮겨 적는 일이다.

<!-- scenario-deferred:begin -->
| 시나리오 | 사유 | 현행 대체 검증 | 소관 | 해제 조건 | 근거 |
| --- | --- | --- | --- | --- | --- |
| `approval-gate.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_approval_gate_3_approval_path_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_approval_gate_3_approval_path_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `approval-gate.md#시나리오 7` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_f4_helper_pod_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_f4_helper_pod_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_f4_helper_pod_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `approval-gate.md#시나리오 8` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_f6_credential_split_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_f6_credential_split_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_f6_credential_split_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `architecture.md#시나리오 1` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_a1_plane_separation_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_a1_plane_separation_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `architecture.md#시나리오 2` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_a2_dedicated_pod_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_a2_dedicated_pod_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `architecture.md#시나리오 2-1` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `architecture.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_a3_pod_reclaim_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_a3_pod_reclaim_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. 승격 재료가 이미 있다 — `web/e2e/journeys/session-deletion.spec.ts` 가 이 시나리오의 화면을 훑는다(규칙 2 를 맞춰 시나리오 단위로 쪼개 최상위로 올린다). |
| `claude-code-workload.md#시나리오 1` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_e1_workload_type_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_e1_workload_type_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_e1_workload_type_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `claude-code-workload.md#시나리오 2` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_e2_prompt_invocation_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `claude-code-workload.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_claude_code_3_serial_queue_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_claude_code_3_serial_queue_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `claude-code-workload.md#시나리오 4` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_claude_code_4_stream_reconnect_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_claude_code_4_stream_reconnect_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. 승격 재료가 이미 있다 — `web/e2e/journeys/j6-stream-recovery.spec.ts` 가 이 시나리오의 화면을 훑는다(규칙 2 를 맞춰 시나리오 단위로 쪼개 최상위로 올린다). |
| `claude-code-workload.md#시나리오 6` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_claude_code_6_archive_freeze_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `claude-code-workload.md#시나리오 7` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오는 한 단위라서, 기대 결과 중 (b)의 마켓플레이스 분기(클론 → 시드 서빙 → 로컬 마켓플레이스 설치 → managed settings 활성화)가 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않으면 전용 spec 을 세울 수 없다. 2026-11-13(#235·#236)이 그 분기를 밟던 e2e(부트스트랩 테스트)와 두 인클러스터 픽스처를 걷어 이 분기는 지금 e2e 0건이다. **이 행을 집는 슬라이스(2026-12-11)의 판정: 유예 유지** — (a)·(c)·(d)·(g)·(i) 갈래는 HTTP 로 관측되므로 규칙 4의 **예외 전환 후보**(영구 면제)로 일괄 전환하면 사실과 어긋난다. | `control-plane/test/e2e_e6_credential_placement_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환 — 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 전용 spec 을 세우려면 (b)의 마켓플레이스 분기가 관측 가능해야 하므로 kind SUT 가 claude-code 세션에 K3s MCP 토큰을 주고 인클러스터 마켓플레이스 원격을 다시 서야 한다(2026-11-13 결정 — 저장소 소유자 소관). 예외로 전환한다면 대체 검증 수단은 `control-plane/test/e2e_e6_credential_placement_test.go` **와** `data-plane/cmd/agent/claude_plugins_test.go`·`minimax_marketplace_test.go` 단위 테스트를 함께 적는다 — e6 하나는 이 시나리오를 다 덮지 않는다. | `control-plane/test/e2e_e6_credential_placement_test.go` 가 지금 단언하는 것은 (a)의 생성 요청 credential 필드 400 거부·(b)의 자격 증명 배치와 `data-plane` identity·(f)의 model 기본값 우선순위·토큰이 공개 API 에 새지 않는 것까지다 — 이 시나리오 전체가 아니라 일부만 검증한다. (b)의 마켓플레이스 분기를 밟는 e2e 는 지금 0건이고 그 경로는 `data-plane/cmd/agent/claude_plugins_test.go`·`minimax_marketplace_test.go` 단위 테스트가 지킨다(레포의 「2026-11-13 나간 등재」 노트와 같다). 자격 증명 배치 단언은 전용 spec 이관 때 옮겨 적을 재료고, 마켓플레이스 분기의 단언 재료는 단위 테스트 쪽에 있다. |
| `lifecycle.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_b3_restore_integrity_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_b3_restore_integrity_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `repo-access.md#시나리오 1` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `control-plane/internal/repoaccess`(정규화·재오픈 영속), `cmd/control-plane`(opt-in·볼륨 없이 켜면 기동 실패). 통합: `control-plane/test/repo_access_orchestrator_test.go`(꺼짐 = 헬퍼 파드 모양 불변). 운영 배포에서 재시작 영속을 확인한다. |
| `repo-access.md#시나리오 2` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `control-plane/internal/api`(관리 경로에 앱 자체 로그인 없음·항목에 추가한 사람 없음). 인그레스 forward-auth 는 배포 레포(flux-cd-apps)가 소유하고 운영 배포에서 확인한다. |
| `repo-access.md#시나리오 3` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `control-plane/internal/helperauth`(audience·서비스 어카운트·파드 UID·역할 라벨), `control-plane/internal/api`(내부 경로 401·운영자 호출로 요청 불가). |
| `repo-access.md#시나리오 4` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `control-plane/internal/api`(요청 중복 합치기·허락·거절·이미 허용됨), `data-plane/cmd/agent`(접근 요청 도구). |
| `repo-access.md#시나리오 5` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `data-plane/cmd/agent`(허용 목록 조회 순서·토큰 범위·URL 범위 헤더·오류 구분). 통합: `control-plane/test/repo_access_orchestrator_test.go`(헬퍼 파드 모양·경계 포트). |
| `repo-access.md#시나리오 6` | **기능이 kind e2e 에서 꺼져 있다.** AC-H1 의 SQLite 저장소는 replica 1개 배포에서만 켜고 SUT 의 control plane 은 replica 2개다. GitHub App 토큰 발급 대역도 SUT 에 없다. | 없음 | 이 모델 | SUT 에 이 기능을 켠 배포 변형(control plane replica 1개·`Recreate` + K3s MCP 토큰 발급 대역)이 서고 `web/e2e/` 최상위 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. | 단위: `data-plane/cmd/agent`(클론 경로·브랜치 검증, origin·허용 목록 순서, 쓰기 토큰 범위, 거부 구분), 실제 git 대 로컬 smart-HTTP 원격(임시 bare 저장소 경유 푸시·심은 훅 미실행·non-fast-forward 거부). |
| `drop-file-share.md#시나리오 1` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 대역 없는 왕복(실물 drop · 실 TokenReview · 실 CLI 의 MCP 호출)은 배포 SUT 에서 돈다. 다만 파일을 두고 읽는 쪽이 `remotecommand` exec 이라 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_drop_1_round_trip_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_drop_1_round_trip_test.go`). | 실물 drop 은 `deploy/overlays/e2e/e2e-drop.yaml`(소스 빌드 `DROP_SHA`, `system:auth-delegator`, `SA_ALLOW=default/session-mcp`)이라 충실도 허용목록 등재가 없다. 단위: `data-plane/cmd/agent/session_mcp_drop_test.go`. |
| `drop-file-share.md#시나리오 2` | **경계·실패 사유의 조합을 실물 drop 으로 만들 수 없다.** 409 이어 올리기·307·429·악의적인 파일 이름은 실물 drop 이 일부러 내게 할 수단이 없고, 공유 볼륨 밖을 가리키는 링크 같은 경로 경계는 한 세션에 하나씩 심는 것이 e2e 비용 대비 얻는 것이 없다. | 없음 | 이 모델 | 실물 drop 에 그 상태들을 낼 수단이 생기면(drop 쪽 테스트 훅) 이 행을 다시 판정한다. 그 전에는 규칙 4 예외 전환 후보다. | 단위: `data-plane/cmd/agent/session_mcp_drop_test.go`(계약 그대로의 가짜 drop — 교환·조각·409 이어 올리기·307·받기·상태 코드, 경로 경계·이름 정리·덮어쓰기). 통합: `control-plane/test/drop_orchestrator_test.go`(목록 조건은 단위). |
| `drop-file-share.md#시나리오 3` | **운영 지형 의존.** 깨우기 경로(ExternalName → Traefik → Sablier)와 공개 주소·프리뷰 네임스페이스의 403 은 kind SUT 에 없다 — SUT 는 drop 에 Service 로 곧장 닿고 `SA_ALLOW` 에 자기 네임스페이스를 넣는다. | 없음 | 이 모델 | 운영 배포에서 확인한다. kind 에 Traefik·Sablier 를 세우는 SUT 변형이 생기면 다시 판정한다. | 단위: `data-plane/cmd/agent/session_mcp_drop_test.go`(403 사유 문장·307 재전송). 운영 배포 확인. |
| `shell-workload.md#시나리오 1` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 pod 파일시스템·프로세스 트리·`remotecommand` exec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. | `control-plane/test/e2e_d1_pty_shell_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_d1_pty_shell_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_d1_pty_shell_test.go` 가 지금 이 시나리오를 온전히 검증한다 — 이관·예외 어느 판정이 나도 그 단언 내용은 옮겨 적을 재료다. |
| `shell-workload.md#시나리오 2` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_d2_shell_write_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_d2_shell_write_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. 승격 재료가 이미 있다 — `web/e2e/journeys/j5-shell-interaction.spec.ts` 가 이 시나리오의 화면을 훑는다(규칙 2 를 맞춰 시나리오 단위로 쪼개 최상위로 올린다). |
| `shell-workload.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_d3_read_cursor_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_d3_read_cursor_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. 승격 재료가 이미 있다 — `web/e2e/journeys/j5-shell-interaction.spec.ts` 가 이 시나리오의 화면을 훑는다(규칙 2 를 맞춰 시나리오 단위로 쪼개 최상위로 올린다). |
| `shell-workload.md#시나리오 4` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_d4_process_tree_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_d4_process_tree_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `shell-workload.md#시나리오 5` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_d5_idle_definition_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_d5_idle_definition_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 1` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_c1_atomic_state_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_c1_atomic_state_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 2` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_c2_read_branches_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_c2_read_branches_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 3` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_c3_write_branches_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_c3_write_branches_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 4` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_c4_session_switch_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_c4_session_switch_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. 승격 재료가 이미 있다 — `web/e2e/journeys/j3-multi-session-switch.spec.ts` 가 이 시나리오의 화면을 훑는다(규칙 2 를 맞춰 시나리오 단위로 쪼개 최상위로 올린다). |
| `state-api.md#시나리오 5` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_state_api_5_wire_validation_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_state_api_5_wire_validation_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 6` | **Playwright 이관 미완료.** 매칭 공간 축소로 Go 파일이 매칭 단위에서 빠졌다. 검증 자체는 그 파일에 그대로 있다. | `control-plane/test/e2e_state_api_6_stream_contract_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_state_api_6_stream_contract_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. | control-plane HTTP API 만 쓰므로 Playwright `request` 픽스처로 이관 가능하다. |
| `state-api.md#시나리오 4-1` | **전용 spec 미저작.** 기능은 2026-11-11 착지했고 예외 사유도 없는데 전용 파일이 아직 없다. | 없음 | 이 모델 | `web/e2e/` 최상위 전용 spec 착지. 배포 SUT 에서 세션 pod 를 control-plane 밖에서 지운 뒤 read/write 가 404 를 내고 목록에서 세션이 사라지는 것을 Playwright `request` 픽스처로 단언한다 — pod 삭제는 하네스의 kube 접근이 필요하다. | 판정 로직은 Go 단위 `control-plane/internal/service/lost_pod_test.go` 와 통합 `control-plane/test/client_orchestrator_gone_test.go` 가 검증한다(매칭 단위 아님 — e2e 헤더 선언이 없다). |
| `approval-gate.md#시나리오 2` | **Playwright 이관 미완료 — kube 관측 의존.** 이 시나리오의 기대 결과는 워크로드 파드 **안에서** 건 연결의 성패라 `remotecommand` exec 로만 관측되고, 브라우저로도 control-plane HTTP API 로도 보이지 않는다. 규칙 4의 **예외 전환 후보**이며, 어느 쪽인지는 이 행을 집는 슬라이스가 판정한다. *2026-11-01: 옛 선행 「정책 집행 CNI」는 거짓 전제였다 — kind v0.24.0 의 kindnet 이 NetworkPolicy 를 집행한다(§「남은 미검증 분기」 (3) 정정) — 그래서 집행을 Go 대체 검증으로 바로 샀다.* | `control-plane/test/e2e_f2_egress_boundary_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_f2_egress_boundary_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 관측 경로를 최소 테스트 계측으로 내야 하고, 그것이 제품 동작을 바꾸면 경계를 넘은 것이라 예외로 간다. | `control-plane/test/e2e_f2_egress_boundary_test.go` 가 지금 이 시나리오의 (a)~(h) 를 전부 산다 — (a)(b)(c) 성공, (d)(e)(f)(g) 차단(차단마다 **제한받지 않는 헬퍼 파드에서 같은 목적지로 붙는 대조군**을 먼저 통과시킨다 — 없으면 거부는 「그 주소가 이 클러스터에서 죽어 있다」 이상을 말하지 않는다), (h) 세션 삭제 시 정책 쌍 동반 소멸. 셀렉터·소유권·타입별 유무·복원 라운드는 여전히 `control-plane/test/approval_gate_network_policy_test.go`(태그 `integration`)의 몫이다. 공개 IP 갈래는 러너에 공개 egress 가 없으면(대조군 실패) 그 하위 테스트만 건너뛴다. |
| `approval-gate.md#시나리오 2-1` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `go` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | 하네스(정책 집행 CNI) | 시나리오 2와 **같은 CNI 선행** — (c) 우회 차단 갈래에만 걸린다. (a)(b)는 지금도 관측 가능하므로 두 시나리오를 한 슬라이스로 묶는 편이 싸다. | 프록시 단일 통로는 실물이다 — `data-plane/cmd/agent/credential_proxy.go`와 대역 `deploy/overlays/e2e/e2e-anthropic-fake.yaml`(bearer를 검사해 틀리면 401). `control-plane/test/e2e_provider_reachability_test.go`(비-시나리오 등재)가 이미 「헬퍼를 거쳐 도달하고 호출자가 붙인 Authorization이 플랫폼 토큰으로 대체된다」를 산다. 이 파일이 더할 것: **출발 파드의 배타성**(upstream에 닿은 연결이 전부 헬퍼 출발)과 (b) 프록시 중단 시 실행만 실패하고 승인 경로는 계속 도는 것. |
| `approval-gate.md#시나리오 4` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `go` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | data-plane 구현(타임아웃 주입 훅) | **폴링 타임아웃 주입** — (c) 갈래만. `data-plane/cmd/agent/approval_gateway.go`의 `defaultApprovalTimeout`이 10분 상수이고 `newApprovalGateway`가 `timeout` 필드를 env로 받지 않아, 지금 (c)를 사려면 CI가 10분을 기다려야 한다. 축소값 주입은 사용자 가시 동작을 바꾸지 않는 테스트 훅이다 — data-plane 소관. (a) 거절은 실물 PocketAide 의 사용자 API(`/api/approvals/{id}/reject`)로 **선행 없이** 관측 가능하다. (b) 만료는 2026-10-24 부터 (c)와 **같은 선행**이다 — 게이트웨이가 대역에서 실물 PocketAide 로 바뀌어 결정을 임의로 `EXPIRED` 로 놓을 운영자 라우트가 없고, 클라이언트는 `timeoutSeconds` 를 자기 대기(10분)와 맞춰 보내므로 PocketAide 의 만료도 10분 뒤다. 같은 타임아웃 훅이 두 갈래를 함께 연다. | 세 갈래의 처리 코드는 실재한다 — 같은 파일이 APPROVED/REJECTED/EXPIRED를 정착 결정으로 가르고 자체 `TIMEOUT`을 별도로 발급하며(비-2xx는 결정이 아니라 실패로 구분한다), in-band 통지는 `session_mcp_notices.go`가 만든다. 이 파일이 살 것: 세 경우 모두 **외부 호출 0** · 실패가 in-band 마커로 남음 · 세션이 `active` 유지 · 큐 미폐색 · (d) 후속 write 정상 처리. |
| `approval-gate.md#시나리오 6` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `go` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | 이 모델 | **없음** (2026-09-12 에 풀렸다). 선행이던 「시나리오 3 의 승인 경로 파일」은 `control-plane/test/e2e_approval_gate_3_approval_path_test.go` 가 세웠고, 공유 볼륨에 파일을 만드는 수단도 실재한다 — `session_mcp_tools.go` 의 `spillBody` 가 `maxInlineBodyBytes`(100 000) 초과 응답을 `bodyPath`/`bodyBytes` 로 볼륨에 떨군다(AC-F5 전반, #101). ~~⚠️ **(c) 복원 갈래만은 아직 못 산다**~~ — *2026-11-01 해소*: 이 타입에 AC-F5 아카이브 전략이 등록됐다(공유 볼륨 내용을 담는 파일시스템 아카이브, 게이트 `APPROVAL_GATED_ARCHIVE_ENABLED` — kind 오버레이에서 on). 이전까지는 `POST /snapshot` 이 503 `checkpoint strategy is disabled`(`ErrCheckpointDisabled`)라 동결 자체가 없었다. 이제 (c) 갈래도 선행 없이 저작할 수 있다 — 동결은 두 파드를 회수하고 복원은 새 헬퍼 파드와 그 라운드의 새 공유 볼륨을 세운 뒤 아카이브의 공유 루트를 그 볼륨에 전개하며, 그 배선은 `e2e_f4_helper_pod_test.go` 의 `TestApprovalGateHelperPod_FreezeReclaimsBothPodsAndRestoreRewiresAFreshPair` 가 이미 단언한다(파일 내용의 왕복은 아직 이 시나리오 전용 spec 의 몫). | RWX 볼륨은 #98·#100으로 착지했다 — `control-plane/internal/adapter/k8s/shared_volume.go`의 `ReadWriteMany` 클레임, `deploy/overlays/e2e/shared-volume-provisioner.yaml`(local-path `sharedFileSystemPath`), `deploy/overlays/e2e/kind-config.yaml`의 전 노드 동일 마운트, `control-plane/test/shared_volume_test.go`·`approval_gated_shared_volume_test.go`. **「RWX가 미구현이라 막혔다」는 더 이상 참이 아니다.** 이 파일이 살 것: (a) 워크로드와 MCP 컨테이너가 같은 파일을 보고 프록시에는 마운트되지 않음 (b) **동결을 건너뛴** 다음 실행도 그 파일을 봄 (c) 복원 후 잔존 (d) `cursorBefore` 델타와 `offset=0` 전체 (e) 다른 세션은 마운트 불가. |
| `claude-code-workload.md#시나리오 8` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `go` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | data-plane 구현(상한 주입 훅) | **상한 주입 훅.** `claudeConfig`에 `RunOutputLimit`·`ScrollbackLimit` 필드는 있는데 `data-plane/cmd/agent/main.go`가 그 둘을 env로 읽지 않아 배포 pod는 항상 16 MiB/256 MiB다 — e2e가 그만큼을 만들어 낼 수 없다. `control-plane/test/e2e_e2_prompt_invocation_test.go` 헤더가 같은 벽을 이미 적는다(「the stand-in cannot be made to emit that much」). 축소값 env 배선은 사용자 가시 동작을 바꾸지 않는 테스트 훅 — data-plane 소관. | 상한 로직 자체는 실재한다 — `data-plane/cmd/agent/claude.go`의 invocation/누적 두 마커, `claude_stream.go`의 truncation·session-full 전이, `control-plane/internal/api/api.go`의 413/507 매핑. (a) 1 MiB 초과 프롬프트 413은 **선행 없이도** 지금 관측 가능하고 이미 시나리오 2의 파일이 산다 — 이 파일은 (b)~(e), 즉 truncation 마커의 live append · 기존 bytes 불변 · cumulative terminal marker · 신규 write 507 · checkpoint/restore 뒤 buffer·마커·`nextOffset`·resume state 동일을 산다. |
| `claude-code-workload.md#시나리오 9` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `playwright` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | `tbm_session-platform-e2e-mock-policy` | **모킹 허용목록 등재.** SPA의 오류 복구는 실 스트림이 원리적으로 내지 않는 사건이라 route 가로채기가 필요하다. 그 방식은 지금 여정 spec `web/e2e/journeys/j6-stream-recovery.spec.ts`에만 있고, 최상위 매칭 단위로 올리려면 e2e 충실도 허용목록(`STREAM-RESET-REPLAY` 계열) 등재가 선행이다 — 「e2e 충실도 허용목록」 절 소관. | 서버 쪽 상태 계약은 실재한다(`control-plane/internal/api/api.go`의 stream 핸들러, snapshot의 invalid-state 거부). 이 파일이 살 것: EventSource 즉시 close · GET session 후 **active/idle만** 마지막 커서로 backoff 재연결 · snapshot은 read fallback 없이 Restore 화면. `state-api.md#시나리오 6`과의 경계: 6은 **API 커서·상태 계약**(go), 9는 **브라우저 복구 동작**(playwright). |
| `lifecycle.md#시나리오 4` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없는데 전용 파일이 아직 없다(개정 전 「저작 대기」). 개정 전 예정 스위트는 `playwright` 였으나 매칭 공간이 Playwright 단독이 되어 **최상위 spec 으로 저작한다**. | 없음 | `tbm_session-platform-e2e-mock-policy` | 시나리오 9와 **같은 모킹 허용목록 선행**(같은 가로채기를 쓴다). 동결 자체는 `POST /snapshot`으로 만들 수 있어 60분 대기는 필요 없다. | SPA의 단절 처리 경로는 실재한다(`web/src`의 EventSource 핸들링, `j6-stream-recovery.spec.ts`가 여정으로 이미 훑는다). 이 파일이 배타적으로 살 것: 단절 뒤 **자동 stream/read 재시도가 없다**는 음성 단언과 「사용자가 명시적으로 복원하기 전에는 새 pod가 생기지 않는다」(파드 수가 그라운드-트루스). 시나리오 9와의 경계: 9는 상태별 재연결 정책 전반, 4는 **자동 복원 금지** 한 조항. 둘을 한 파일에 담으면 규칙 1의 중복이 된다. |
| `codex-workload.md#시나리오 2` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 pod spec·컨테이너 안 실행처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_codex_2_pod_shape_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_codex_2_pod_shape_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `codex-workload.md#시나리오 4` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 pod spec·컨테이너 안 실행처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_codex_4_tool_surface_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_codex_4_tool_surface_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 세션 파드 안에서 관리형 설정으로 모델 도구 목록을 실측한다. 같은 검사가 이미지 빌드에서도 돈다. |
| `codex-workload.md#시나리오 9` | **전용 spec 미착지 — kube 관측 의존.** 기대 결과의 핵심이 **각 레인의 관리 설정에 실제로 쓰인 K3s MCP 주소**와 그 주소가 가르는 도구 표면이라, 브라우저로도 control-plane HTTP API 로도 관측되지 않는다(레인의 `config.toml` 은 세션 파드 안에 있다). 규칙 4의 **예외 전환 후보**다. | 없음 | 이 모델 | `control-plane/test/` 의 짝 파드 spec 에 레인별 K3s MCP 주소 단언을 더하거나(`e2e_auth_pool_9_lane_pair_test.go` 가 이미 레인별 관리 설정을 읽는다) 규칙 4 예외로 전환(대체 검증 수단 = 아래 근거의 data plane 단위 테스트). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 가짜 K3s MCP 로 프록시 계약 전부를 단언한다 — 목록 필터·호출 가드·공용 조회(`kind=Pod`·`subresource=log`·롤아웃 watch) 보존·부모와 평범한 주소의 표면 불변·네 가지 도구 정책에서의 생존·레인 세그먼트 스트립·짝 아닌 파드와 형식 오류의 404·SSE 목록·이해하지 못한 응답의 통과·배치 403. **실 파드에서 관리 설정에 쓰인 주소만 그 단위 테스트가 볼 수 없다.** |
| `multitenancy.md#시나리오 1` | **Playwright 이관 미완료 — 토큰 발급 의존.** 테넌트 호출자는 kind 안 ServiceAccount 의 projected 토큰을 내야 하고, 그 토큰은 TokenRequest(kube API)로만 발급된다. 호출 자체는 control-plane HTTP API 뿐이다. | `control-plane/test/e2e_multitenancy_1_tenant_scope_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_multitenancy_1_tenant_scope_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. 토큰은 `kubectl create token` 을 셸로 부르거나 global setup 이 발급해 넘길 수 있다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다(실물 TokenRequest·TokenReview, 대역 없음). |
| `multitenancy.md#시나리오 2` | **Playwright 이관 미완료 — 토큰 발급 의존.** 테넌트 호출자는 kind 안 ServiceAccount 의 projected 토큰을 내야 하고, 그 토큰은 TokenRequest(kube API)로만 발급된다. 호출 자체는 control-plane HTTP API 뿐이다. | `control-plane/test/e2e_multitenancy_2_hidden_sessions_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_multitenancy_2_hidden_sessions_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. 토큰은 `kubectl create token` 을 셸로 부르거나 global setup 이 발급해 넘길 수 있다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다(실물 TokenRequest·TokenReview, 대역 없음). |
| `multitenancy.md#시나리오 3` | **Playwright 이관 미완료 — 토큰 발급 의존.** 테넌트 호출자는 kind 안 ServiceAccount 의 projected 토큰을 내야 하고, 그 토큰은 TokenRequest(kube API)로만 발급된다. 호출 자체는 control-plane HTTP API 뿐이다. | `control-plane/test/e2e_multitenancy_3_workload_grant_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_multitenancy_3_workload_grant_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. 토큰은 `kubectl create token` 을 셸로 부르거나 global setup 이 발급해 넘길 수 있다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다(실물 TokenRequest·TokenReview, 대역 없음). |
| `multitenancy.md#시나리오 5` | **Playwright 이관 미완료 — 토큰 발급 의존.** 테넌트 호출자는 kind 안 ServiceAccount 의 projected 토큰을 내야 하고, 그 토큰은 TokenRequest(kube API)로만 발급된다. 호출 자체는 control-plane HTTP API 뿐이다. | `control-plane/test/e2e_multitenancy_5_refusals_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 + **같은 PR 에서 `control-plane/test/e2e_multitenancy_5_refusals_test.go` 제거**. 두 스위트가 같은 시나리오를 동시에 들고 있는 창을 남기지 않는다. 토큰은 `kubectl create token` 을 셸로 부르거나 global setup 이 발급해 넘길 수 있다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다(실물 TokenRequest·TokenReview, 대역 없음). |
| `multitenancy.md#시나리오 6` | **SUT 재기동 의존.** 기대 결과가 control plane **기동** 실패·다른 설정으로의 재기동이라, 한 벌로 떠 있는 SUT 를 대상으로 하는 스위트가 밟을 수 없다. | 없음 | 이 모델 | 설정을 바꿔 control plane 을 다시 띄우는 하네스(별도 Deployment 또는 재기동 단계)가 서면 전용 spec 을 둔다. | 현재 검증은 단위 테스트(`internal/tenancy` 의 설정 파싱, `cmd/control-plane` 의 기동 설정)뿐이다 — 이 표의 대체 검증 칸은 매칭 공간 밖 선언만 적으므로 `없음`. |
| `session-plugins.md#시나리오 1` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과의 절반(설치 지점 컨테이너의 환경 변수, 관리형 설정이 켠 플러그인)이 pod spec·세션 HOME 이라 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 응답·복원·`GET /config` 절반만으로는 시나리오를 온전히 덮지 못한다. | 없음 | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환. 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 현재 검증은 매칭 공간 밖의 integration·단위 테스트다 — pod spec 은 `control-plane/test/plugins_orchestrator_test.go`(integration 태그, 시나리오 선언 없음), 응답·복원·config 는 `control-plane/internal/api/plugins_test.go`, 관리형 설정·진입점은 `data-plane/cmd/agent/claude_plugins_test.go`·`entrypoint_test.go`. 이 표의 대체 검증 칸은 시나리오를 선언한 Go 파일만 적으므로 `없음`. |
| `session-plugins.md#시나리오 2` | **전용 spec 미저작.** 기능은 착지했고 예외 사유도 없으며 control-plane HTTP API 만으로 관측된다 — 파일이 아직 없을 뿐이다. | 없음 | 이 모델 | `web/e2e/session-plugins-2-refusals.spec.ts` 저작(지금 바로 할 수 있는 일). | 현재 검증은 단위 테스트 `control-plane/internal/api/plugins_test.go` 의 거부 표(pod 수 불변 포함)와 `internal/session/plugins_test.go` 다. |
| `agent-auth-pool.md#시나리오 1` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 Lease·PVC·pod spec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_auth_pool_1_lease_mount_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_auth_pool_1_lease_mount_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `agent-auth-pool.md#시나리오 2` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 Lease·PVC·pod spec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_auth_pool_2_exhausted_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_auth_pool_2_exhausted_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `agent-auth-pool.md#시나리오 3` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 Lease·PVC·pod spec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_auth_pool_3_release_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_auth_pool_3_release_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `manager-work-system.md#시나리오 6` | **SUT 에 이 왕복을 도는 spec 이 없다.** 이 시나리오는 살아 있는 `codex-manager` 파드와, 모니터가 `task_review_open` 으로 검토에 둔 작업을 전제한다 — e2e 하네스가 아직 검토 중인 작업을 세우지 않는다. | 없음 | 이 모델 | SUT 가 검토 중인 작업이 있는 `codex-manager` 세션을 세울 수 있게 되면 `web/e2e/` 최상위 전용 spec 이 착지하고 이 행을 같은 PR 에서 제거한다. | 2026-12-13 시나리오를 AC-N7 의 지금의 계약으로 다시 썼다 — 옛 본문의 원장 요청·claim·dispatch·재대조와 그 단위 테스트 (`session_ledger_user_requests_test.go`, `control-plane/internal/api/ledger_test.go`)는 스키마 버전 3에서 함께 지워졌다. 지금의 검증은 단위: `data-plane/cmd/agent/session_work_request_receipt_test.go`(접수·재전송·거절·롤백·보존·경합·제출 라우트), `session_work_review_test.go` `TestWorkNoWriterLeavesReviewWithoutTheRequest`(7번), `session_work_answer_notice_test.go`(검토 답변 통지가 모니터 레인에 닿음·한 번만·재전송 없음), `control-plane/internal/api/work_request_test.go`(경로의 201/200·409 분류·404·501·옛 라우트 부재). |
| `manager-work-system.md#시나리오 7` | **기능이 막 착지했고 SUT 에 이 왕복을 도는 spec 이 없다.** 선택지의 기준 version 소멸과 이력 순서는 살아 있는 `codex-chat` 파드와 작업·요청 수명주기를 모두 전제한다 — e2e 하네스가 아직 그 상태를 세우지 않는다. | 없음 | 이 모델 | SUT 가 작업·요청이 있는 `codex-chat` 세션을 세우면 `web/e2e/` 최상위 전용 spec 이 착지하고 이 행을 같은 PR 에서 제거한다. | 단위: **없음** — 이 시나리오의 본문(옛 원장 도구 계약 `ledger_choices_put`·`ledger_get`·`ledger_put`·`GET /api/v1/sessions/{id}/ledger/tasks/{taskID}/events`)과 그 검증 파일은 2026-12-12 원장 퇴역(#260)으로 함께 없어졌다. 지금의 계약(AC-N10 · 작업·턴 기록)은 열린 PR #368(rct_20261121-0001 · 제안 PR)가 이 시나리오를 다시 쓴다. |
| `manager-work-system.md#시나리오 8` | **기능이 막 착지했고 SUT 에 이 왕복을 도는 spec 이 없다.** 이관·커토버·롤백은 살아 있는 `codex-chat` 파드와 **옮길 거리가 있는 원장**(선택지·접수된 요청·모니터 행)을 전제하고, 기대 결과 (h) 는 **옛 이미지로의 복원**까지 요구한다 — e2e 하네스가 아직 그 상태도, 이미지 되돌리기도 세우지 않는다. | 없음 | 이 모델 | SUT 가 옮길 거리가 있는 `codex-chat` 원장과 이미지 되돌리기를 세우면 `web/e2e/` 최상위 전용 spec 이 착지하고 이 행을 같은 PR 에서 제거한다. 그때까지 스냅샷 복원 리허설은 배포 뒤 검증(매니저 작업 체계 계약 §「Verification and rollout boundary」)이 소유한다. | 단위: `data-plane/cmd/agent/session_work_test.go`(합의한 컬럼·version CAS·턴 수명주기·단일 승자) — 옛 이관 도구(`work_migrate`·`work_migration_report`)와 그 검증 파일은 2026-12-12 원장 퇴역(#260)으로 없어졌고, 이 시나리오의 본문도 열린 PR #368(rct_20261121-0001 · 제안 PR)가 다시 쓴다. |
| `manager-work-system.md#시나리오 9` | **Playwright 이관 미완료 — 파드 안 관측 의존.** SUT 는 짝을 켠 매니저 파드를 세운다(`deploy/overlays/e2e/codex-config.yaml` 가 `manager-monitor-lane: "1"` 하나만 담는다) — 정상 생성 경로의 왕복은 아래 Go 파일이 산다. 남은 것은 관측 경로와 세 갈래다: 기대 결과의 파드 env·레인 MCP 주소·두 레인의 큐 상태는 **`remotecommand` exec 로만** 보이고(브라우저도 control-plane HTTP API 도 닿지 않는다), **(h) 의 `done` 갈래**(접수 번호가 모델의 실제 답을 담는 것)와 **(k) 재시작 뒤의 `unknown_run`** 은 로그인 없는 CLI 가 멈춰 서서 턴이 끝나지 않고 하네스에 컨테이너 단위 재시작 수단이 없어 못 사며, **(l) 오타 값으로 파드 시작 실패**는 다른 값을 가진 **두 번째 배포 변형**을 요구한다. | `control-plane/test/e2e_auth_pool_9_lane_pair_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_auth_pool_9_lane_pair_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 이관을 택하면 (h)(k)(l) 의 선행 — 끝나는 턴(실 로그인 또는 축소 런타임 훅)·컨테이너 단위 재시작·오타 ConfigMap 변형 — 을 하네스에 먼저 세워야 한다. | 그 Go 파일이 **정상 manager 생성 경로가 만든 한 파드**에서 (a)(e)(f)(g)(h 일부) 를 산다 — 두 컨테이너·짝 env 가 워크로드와 사이드카에 각각 가고 상태 디렉터리는 사이드카에 **안** 가는 것(사이드카가 받는 것은 `MANAGER_MONITOR_WRITE_URL` 과 옵트인뿐), 파드 자신이 답하는 `/lanes` 의 `paired`·두 레인·**같은 파드**, 각 레인의 **관리 설정에서 읽은** 실제 레인 MCP 주소(역할이 인자가 아니라 주소에 있음), 그 주소의 `tools/list` 가 실제로 올린 역할별 표면(부모에 기록 쓰기 없음·모니터에 `lane_ask`/`lane_answer` 없음)과 **부모 `lane_ask` 설명의 역할 지침**, **`lane_ask` 가 턴을 기다리지 않고 접수 번호를 돌려주는 것**, 같은 `request_id` 재전송의 `replayed: true`, **모니터 레인의 버퍼에 요청 원문이 그대로 나타나는 것**(아무도 그 레인에 write 하지 않았다), **두 레인이 같은 시점에 모두 턴 중인 것**, 앞 런 번호의 `unknown_run` 과 미발급 번호의 `absent`, 부모 `task_put` 의 가드 거절(`lane_ask`·`lane_answer` 를 이름으로), 모니터가 쓴 원장을 부모가 `task_get`·`turn_list` 로 읽는 것, 레인별 버퍼 분리와 오타 레인 400. 두 레인의 **모델 판단만** 스크립트다. 단위: `data-plane/cmd/agent/turn_ticket_test.go`(접수 번호의 네 갈래 섞임 방지 — 미발급·동시·끝난 턴·재시작, 그리고 **세 턴을 실제로 돌려 번호마다 자기 턴의 답만** 돌아오는 것·`/turn` 루프백 전용), `session_work_lane_test.go`(역할별 표면과 가드·모니터와 레인 하나짜리의 거절·재전송 replay 와 conflict·레인이 받지 않으면 번호 미발급·인자 검증, 그리고 **부모가 턴을 놓지 않은 채 모니터가 돌고 원장을 쓰고 부모가 그 번호로 그 턴의 답을 읽는** 통합), `manager_lane_test.go`(두 run 동시 활성·대화와 커서 분리·접두 서빙·옵트인 오타와 타입 거절·모니터 상태 디렉터리가 아카이브 밖·레인 MCP 주소 유도와 파싱), `auth_slot_lane_test.go`(HOME 별 턴 상태·느린 레인의 CAS 거절). control plane: `internal/api/lane_test.go`(정상 진입점의 `/lanes`·수동성·레인별 write 와 커서·오타 400·레인+도구승인 400·레인 하나짜리 타입 501), `internal/service/lane_test.go`, `internal/adapter/agent/lane_test.go`. |
| `manager-work-system.md#시나리오 11` | **기능이 막 착지했고 SUT 에 이 왕복을 도는 spec 이 없다.** 이 시나리오의 핵심은 **옛 이미지가 `blocked` 로 적어 둔 행**과 그 옆의 기장(`details.review`·`details.technical_wait`)이고, 그것은 매니저 작업 DB 에 직접 세워야 한다 — 이 이미지의 어떤 도구도 그 낱말로 쓰지 않으므로 e2e 하네스가 세울 길이 없다(`manager-work-system.md#시나리오 8` 과 같은 사유). | 없음 | 이 모델 | SUT 가 옛 낱말을 든 `codex-chat` 작업과 그 기장을 세울 수 있게 되면 `web/e2e/` 최상위 전용 spec 이 착지하고 이 행을 같은 PR 에서 제거한다. | 단위: `data-plane/cmd/agent/session_work_review_test.go`(도메인 통합·퇴역한 `blocked` 의 입력 거절·도메인 밖 거절·레거시 일곱 갈래의 `unknown` 투영·디스크 불변·세 홉의 같은 판정·상태의 분할과 리필 페이지·승인 개설의 축자 질문과 동일 승인 `already_open`·제출이 상태를 옮기지 않는 것·증거 없는 resume 거절과 review 유지·완료의 다섯 검사·CI 대기의 running 유지·기승인 경로·경합의 단일 승자와 재시도 무중복·재오픈 멱등·읽을 수 없는 기장), `manager_work_db_mcp_test.go`(도구 표면). control plane: `internal/api/work_test.go`(정상 진입점의 별칭 200·도메인 밖 400·`stored_status`·`status_basis` 도달). |
| `manager-work-system.md#시나리오 10` | **기능이 막 착지했고 하네스 선행이 둘 비어 있다.** 기대 결과의 핵심은 **모니터 레인의 버퍼에 무엇이 나타났는가**와 **무엇이 나타나지 않았는가(0건)**인데, 그 레인의 read 는 레인 매개변수를 받는 control-plane 경로로 보이지만 (h) 의 **워크로드 컨테이너 단위 재시작**(앞 런 접수 번호를 `unknown_run` 으로 만드는 유일한 수단)과 (i) 의 **`manager-monitor-lane` 없는 두 번째 배포 변형**이 하네스에 없다 — 시나리오 9 가 같은 두 선행에 막혀 있는 것과 같은 공백이다. 전달 자체는 파드 안 루프백 홉이라 브라우저도 control-plane API 도 그 홉을 직접 보지 못한다. | 없음 | 이 모델 | 하네스에 **컨테이너 단위 재시작**과 **옵트인 없는 매니저 배포 변형**이 서고 `web/e2e/` 최상위에 이 시나리오를 선언하는 전용 spec 이 착지하면 이 행을 같은 PR 에서 제거한다. 시나리오 9 의 해제와 같은 선행을 공유하므로 함께 풀 수 있다. | **현행 대체 검증은 아니다** — 아래는 같은 왕복을 e2e 밖에서 사는 단위 테스트의 소재이고, 규칙 6 이 요구하는 `control-plane/test/` 선언 쌍이 아니다. `data-plane/cmd/agent/session_work_relay_wake_test.go` 가 **실제 레인 짝·실제 매니저 작업 DB·실제 사이드카 요청 경로**로 (b)(c)(d)(e)(f)(g) 와 회신 유실·레인 재시작의 재전달·주소 거절을 산다. |
| `manager-work-system.md#시나리오 12` | **기능이 막 착지했고 SUT 에 이 왕복을 도는 spec 이 없다.** 이 시나리오는 살아 있는 `codex-chat` 파드와, 상태가 없던 시절의 기장을 든 작업 다섯 개를 전제한다 — `details.cancelled`·`details.cancellation`·제목 접두까지 **슬롯 기장을 직접 세워야** 하고, e2e 하네스에는 그것을 세울 길이 없다(`manager-work-system.md#시나리오 8` 과 같은 사유). | 없음 | 이 모델 | SUT 가 기장이 있는 `codex-chat` 작업을 세울 수 있게 되면 `web/e2e/` 최상위 전용 spec 이 착지하고 이 행을 같은 PR 에서 제거한다. | 단위: `data-plane/cmd/agent/session_work_cancel_test.go`(영역 가산과 `completed`/`cancelled` 분리·영역 밖 거절문, 구조화된 두 근거만 쓰는 백필과 명시 `false`·산문·제목 접두 배제, 어긋남·잘못된 모양의 `refused`, `[취소]` 접두 정리와 `original_title` 원문 보존·접두만인 제목의 `title_kept`, `counted_as_delivered`, 열린 턴과 dispatch 기장 불변, `dry_run` 무변경·페이지 커서·재실행 무증가·같은 `request_id` 다른 인자 conflict), `manager_work_db_mcp_test.go`(일회성 도구가 표면 마지막에 등재되는 것). |
| `manager-work-system.md#시나리오 13` | Playwright 전용 spec 유예: 레인 MCP는 파드 loopback이고 구 버전 슬롯(스키마 5)을 브라우저 하네스에서 세울 SUT가 없다. | 없음 | 이 모델 | 레인 호출·구버전 슬롯을 브라우저 하네스에서 구성할 수 있을 때 전용 spec을 둔다. | 2026-12-12 AC-N15 퇴역으로 시나리오를 다시 썼고, 사건·증거 거절을 시험하던 `control-plane/test/e2e_auth_pool_13_transitions_test.go` 는 지웠다(레인 짝 왕복의 결과 수거 도우미는 `e2e_lane_result_helpers_test.go` 로 옮겼다). **지금의 검증은 전부 매칭 공간 밖의 데이터 플레인 단위 테스트다** — 실파드 e2e 파일이 없고 이 시나리오를 선언한 파일도 없다. 실행 단계 (a)~(g) 는 `data-plane/cmd/agent/session_work_transition_test.go`(`TestOpeningAFencedSlotDropsTheTransitionFence`·`TestANewSlotIsBornPastTheMove`)·`session_work_completion_test.go`(`TestCompletionNeedsTheMonitorsVerdict`)·`session_work_review_test.go`(`TestWorkStatusWriteWillNotOrphanAnOpenReview`)·`session_work_terminal_contract_test.go`(`TestTerminalCompletedResultIsNotReopened`·`TestTerminalCancelAndMetadataAmend`) 가 확인한다. 2026-12-11 보완의 (가)~(마) 는 `session_work_review_turn_contract_test.go`(`TestReviewTurnQuestions`)·`session_work_views_test.go`(`TestWorkViewsCarryTheAgreedModelOutOfTheSession`)·`session_work_review_test.go`(`TestWorkCompletedTaskIsNotReopened`)·`session_work_terminal_contract_test.go`(`TestTerminalCompletedResultIsNotReopened`·`TestTerminalCancelAndMetadataAmend`) 가 확인하고, 2026-12-12 보완의 (마)~(사) 는 `session_work_completion_test.go`(`TestACompletionCheckIsReadAsTheVerdict`)·`session_work_review_test.go`(`TestWorkReviewCompletesOnTheMonitorsVerdictWhateverTheAnswer`·`TestWorkReviewCompletionNeedsTheVerdict`)·`session_work_collect_test.go`(`TestAVersionEightSlotRenamesItsCompletionChecks`) 가 확인한다. **이 단위 테스트들은 `검증 시나리오:` 선언이 없어 현행 대체 검증이 아니다** — 규칙 2 역조항이 대조하는 `control-plane/test/` 선언 쌍이 아니며, 실파드 e2e 는 이 경계를 밟지 않는다. |
| `manager-work-system.md#시나리오 14` | **전용 spec 미저작 — 레인 관측 의존.** 기능은 착지했고 예외 사유도 없다. 다만 기대 결과의 절반이 **모니터 레인을 그 상태로 세우는 것**이다 — 레인이 자기 상태를 답하지 못하게 두기, 앞 런의 접수 번호를 남기기, 그 레인이 프롬프트를 실제로 돌고 있는 순간을 잡기. 세 상태 모두 파드 loopback 안의 레인 짝으로만 만들어지고 브라우저로도 control-plane HTTP API 로도 세울 수 없다(시나리오 9·13 과 같은 선행). 관측 자체는 `GET /api/v1/sessions/{id}/work/monitor` 하나이므로, 선행이 풀리는 날 옮겨 적는 일만 남는다. | 없음 | 이 모델 | 레인 짝을 하네스에서 그 세 상태로 세울 수 있을 때 `web/e2e/` 최상위 전용 spec 으로 이관한다 — 시나리오 9·13 의 해제와 같은 선행이라 그 행들과 함께 열린다. | 현재 검증은 매칭 공간 밖의 단위 테스트다 — 네 구별(쌍 아님·관측 없음·레인 재시작으로 유실·재시작을 넘는 것과 넘지 못하는 것)과 두 상한, 그리고 이 읽기가 프롬프트를 하나도 큐에 넣지 않는 것은 `data-plane/cmd/agent/session_work_monitor_view_test.go`, 그 넷이 공개 API 를 거쳐 독자에게 그대로 도달하는 것과 레인 목록과 `paired` 가 같은 것은 `control-plane/internal/api/work_monitor_test.go` 다. **실모델 턴은 주장하지 않는다** — 그 한 조각이 이 행을 유예로 두는 이유다. |
| `codex-task-workload.md#시나리오 2` | **Playwright 이관 미완료 — kube 관측 의존.** 기대 결과가 Lease·PVC·pod spec 처럼 브라우저로도 control-plane HTTP API 로도 관측되지 않는다. 규칙 4의 **예외 전환 후보**다. | `control-plane/test/e2e_codex_task_2_pod_shape_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지 **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_codex_task_2_pod_shape_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `codex-task-workload.md#시나리오 4` | **Playwright 이관 미완료 — kube 관측 의존(일부).** `/config`·생성·조회는 HTTP API 로 보이지만 「파드까지 간다」는 주 컨테이너 env 로만 관측된다. 2026-11-21(#263) 이 기대 결과 (b) 에 「고르지 않은 세션의 주 컨테이너는 그 변수를 `codex-task-config` 의 선택 키 `reasoning-effort` 에서 받는다」는 갈래를 더했다 — 그 갈래도 파드 주 컨테이너 env 의 ConfigMap 키 참조로만 보인다. **이 행을 집는 슬라이스(2026-12-12)의 판정: 유예 유지** — (a)·(c) 갈래는 HTTP 로 관측되므로 규칙 4 의 영구 면제로 일괄 전환하면 사실과 어긋난다. | `control-plane/test/e2e_codex_task_4_effort_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지(파드 env 단언은 규칙 4 예외로 분리) **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_codex_task_4_effort_test.go` **와** `control-plane/test/auth_pool_orchestrator_test.go` 의 `TestCodexTask_DefaultEffortFromConfigMap` — e2e Go 파일 하나는 이 시나리오를 다 덮지 않는다). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. 전용 spec 을 세우려면 kind SUT 에 `codex-task-config` ConfigMap 이 `reasoning-effort` 키를 들고 서야 관측된다 — 지금 `deploy/overlays/e2e/` 에는 그 ConfigMap 이 없다(`deploy/base/codex-task-config-configmap.example.yaml` 는 예시 파일이다). | `control-plane/test/e2e_codex_task_4_effort_test.go` 가 지금 단언하는 것은 (a) `/config` 이 codex-task 에서 내는 `reasoningEfforts` = minimal·low·medium·high·xhigh, (b) **고른** 값 `reasoningEffort=high` 가 생성 시점에 고정되어 조회 응답 `reasoningEffort=high` 와 파드 주 컨테이너 env `CODEX_REASONING_EFFORT=high` 로 나가는 것, (c) `max`·`""` 생성이 400 이고 세션·파드가 남지 않는 것까지다 — **이 시나리오 전체가 아니라 일부만 검증한다.** 2026-11-21(#263) 이 붙인 갈래(고르지 않은 세션의 그 변수가 ConfigMap 키에서 오는 것)는 이 파일이 검증하지 않는다 — `valueFrom`·`configMapKeyRef`·`codex-task-config` 언급이 0건이다. 그 갈래를 단언하는 것은 `control-plane/test/auth_pool_orchestrator_test.go` 의 `TestCodexTask_DefaultEffortFromConfigMap`(통합 테스트 — `//go:build integration`)다 — `CODEX_REASONING_EFFORT` 가 ConfigMap 의 선택 키 `reasoning-effort` 에서 오고 그 참조가 `optional: true` 임을 단언한다. 제품 정본은 `control-plane/internal/adapter/k8s/codex.go` 다 — 기본 ConfigMap `codex-task-config`(`defaultCodexTaskConfigConfigMap`)의 **선택** 키 `reasoning-effort`(`CodexReasoningEffortConfigKey`)가 ConfigMap 참조로 내려가고, 고른 값이 있을 때만 그 값으로 대체된다. |
| `claude-code-workload.md#시나리오 11` | **Playwright 이관 미완료 — kube 관측 의존(일부).** `/config`·생성·조회는 HTTP API 로 보이지만 「파드까지 간다」는 주 컨테이너 env 로만 관측된다. | `control-plane/test/e2e_claude_code_11_effort_test.go` | 이 모델 | `web/e2e/` 최상위 전용 spec 착지(파드 env 단언은 규칙 4 예외로 분리) **또는** 규칙 4 예외로 전환(대체 검증 수단 = `control-plane/test/e2e_claude_code_11_effort_test.go`). 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 그 Go 파일이 지금 이 시나리오를 온전히 검증한다. |
| `session-scheduler.md#시나리오 1` | **전용 spec 미저작 — 세션 파드 loopback 관측.** 스케줄러 MCP는 세션 파드의 loopback 사이드카에만 열려 있어 브라우저로도 control-plane HTTP API 로도 닿지 않는다. 규칙 4의 **예외 전환 후보**다. | 없음 | 이 모델 | 세션 파드 안에서 JSON-RPC 를 보내는 단계(예: `codex-task` 세션 셸 경유)를 하네스에 두고 전용 spec 착지 **또는** 규칙 4 예외로 전환. 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | 현재 검증은 매칭 공간 밖의 단위 테스트다 — 도구·한계는 `data-plane/cmd/agent/scheduler_test.go`, 관리형 설정 등록은 같은 파일의 `TestRenderCodexConfigRegistersScheduler`, 파드 env 는 `control-plane/test/codex_orchestrator_test.go`(integration 태그, 시나리오 선언 없음). |
| `session-scheduler.md#시나리오 2` | **차단 — codex 러너 대역 없음.** 회차가 턴으로 도는 것을 보려면 codex 러너가 실제로 돌아야 하고, 그 러너는 세션의 ChatGPT 로그인을 요구한다. kind SUT 에는 codex 공급자 대역이 없다. | 없음 | 이 모델 | codex 공급자 대역(`CLAUDE-PROVIDER` 와 같은 EXT 등재)이 서면 전용 spec 을 둔다. | 현재 검증은 단위 테스트 `data-plane/cmd/agent/scheduler_test.go` — 실제 `claudeWorkload` 큐를 지나는 `TestSchedulerRunsThroughTheAgentQueue` 와 한가할 때만 시작·밀린 칸 건너뛰기·자체 페이싱 규칙의 표 테스트. |
| `session-scheduler.md#시나리오 3` | **SUT 설정 의존 — 짧은 유휴 기준.** 기대 결과가 유휴 회수 스캔이라 운영 기준(60분)으로는 스위트 시간 안에 밟을 수 없고, 사이드카 정지는 kube 관측(exec)이 필요하다. | 없음 | 이 모델 | 유휴 기준을 줄인 SUT 와 세션 파드 exec 단계가 하네스에 서면 전용 spec 을 둔다. | 현재 검증은 단위 테스트 `control-plane/internal/service/schedule_idle_test.go`(회수 경로의 보류·해제, 다른 타입 미질의, 사용자 동결, 읽기 실패 시 일반 규칙)와 `internal/adapter/agent/client_test.go` 의 `TestHTTPClientActiveSchedules`. |
| `session-scheduler.md#시나리오 4` | **차단 — 세션 파드 loopback·레인 짝 관측 + codex 러너 대역 없음.** 레인마다 다른 스케줄러 주소는 세션 파드의 loopback 사이드카에만 열려 있어 브라우저로도 control-plane HTTP API 로도 닿지 않고(시나리오 1 과 같은 선행), 「회차가 모니터의 대화에서 턴이 된다」를 보려면 codex 러너가 두 레인에서 실제로 돌아야 하는데 kind SUT 에는 그 대역이 없다(시나리오 2 와 같은 차단). 기대 결과의 「사람 채팅 0·`lane_ask` 0」은 두 대화를 **동시에** 관측해야 하므로 반쪽만 떼어 사면 대조를 잃는다. | 없음 | 이 모델 | codex 공급자 대역(`CLAUDE-PROVIDER` 와 같은 EXT 등재)과 세션 파드 안에서 두 레인에 JSON-RPC 를 보내는 단계가 하네스에 서면 전용 spec 을 둔다 — 시나리오 1·2 의 해제와 같은 선행이라 그 행들과 함께 열린다. | 현재 검증은 매칭 공간 밖의 단위 테스트다 — 레인별 목적지·레인별 한가함·레인별 한 번에 하나·거절의 레인 격리·접수 번호 소유·자기 레인만 보이는 목록·다른 레인과 앞선 런의 거절·레인 재시작·레인 주소 유도는 `data-plane/cmd/agent/scheduler_test.go`, 아무것도 모의하지 않은 레인 쌍 왕복(실제 레인 둘·실제 사이드카·실제 레인 주소로 예약이 실제로 fire 하고, 회차당 모니터 수신 1·사람 채팅 입력·턴 0·부모 `lane_ask` 0)은 `data-plane/cmd/agent/scheduler_lane_test.go`. 둘 다 **실모델 턴은 주장하지 않는다**(AC-N11 과 같은 이유) — 그 한 조각이 이 행을 유예로 두는 이유다. |
| `lifecycle.md#시나리오 6` | **전용 spec 미저작.** 기능은 2026-11-15 착지했고 예외 사유도 없다. 배포 SUT 에서 세션 파드를 control plane 밖에서 지우고(스팟 회수와 같은 경로) 그 파드의 preStop 이 MinIO 의 세션 아카이브 키(`sessions/<id>/checkpoint.tar`)에 덮어쓴 자동 아카이브로 세션이 되살아나는지 단언하려면 하네스의 kube 접근이 필요하다 — `state-api.md#시나리오 4-1` 과 같은 선행에 막혀 있다. | 판정·URL·채택 로직은 Go 단위 `control-plane/internal/service/auto_archive_test.go`·`control-plane/internal/adapter/checkpointstore/auto_archive_test.go`·`data-plane/cmd/agent/auto_archive_test.go`, 파드 형태는 통합 `control-plane/test/auto_archive_orchestrator_test.go`(매칭 단위 아님 — e2e 헤더 선언이 없다). 실 S3 서명 URL 업로드·존재 확인·왕복, 세션 키 덮어쓰기와 `writer` 메타데이터(서명 헤더 없는 업로드는 403)는 2026-11-15 수동으로 확인했고, 운영 스모크(파드 삭제 → read 복원 → 삭제 → recover)도 같은 날 통과했다. | 이 모델 | `web/e2e/` 최상위 전용 spec 착지. Playwright `request` 픽스처로 세션을 만들고 하네스의 kube 접근으로 파드를 지운 뒤, read 가 200 으로 새 파드 위의 `active` 를 돌려주고 offset 0 read 에 지우기 전 마커가 있음을 단언한다. | AC-B5 (2026-11-15 신설) |
| `claude-code-workload.md#시나리오 12` | **전용 spec 미저작 — 두 번째 행위자가 필요하다.** 기대 결과가 「턴이 올린 호출을 **소유자가** 결정한다」라서, 턴이 호출을 올려 둔 동안 다른 신원으로 control plane 을 부르는 단계가 하네스에 있어야 한다. 모델이 자기 호출을 승인하지 못하는 것이 이 기능의 요점이므로 한 행위자만으로는 밟을 수 없다. | 없음 | 이 모델 | 하네스에 「턴을 띄운 채 다른 토큰으로 결정한다」 단계가 서면 `web/e2e/` 최상위 전용 spec 을 둔다. 그때 이 행을 같은 PR 에서 제거한다. | AC-E2 (2026-11-16 신설). 현재 검증은 매칭 공간 밖의 단위 테스트다 — 데스크·경로·출력은 `data-plane/cmd/agent/claude_approvals_test.go` 의 `TestClaudeToolApprovalRoundTrip`·`TestClaudeToolApprovalDenial`, control plane 경로는 `control-plane/internal/service/tool_approvals_test.go`·`control-plane/internal/api/tool_approvals_test.go`. |
| `claude-code-workload.md#시나리오 13` | **전용 spec 미저작 — 시나리오 12 와 같은 선행.** 결정의 결속(인자·실행)을 밟으려면 먼저 소유자 결정 단계가 하네스에 서야 하고, 창 만료는 운영 기준(30분)으로 스위트 시간 안에 밟을 수 없다. | 없음 | 이 모델 | 시나리오 12 의 단계와 창을 줄인 SUT 가 서면 전용 spec 을 둔다. | AC-E2 (2026-11-16 신설). 현재 검증은 단위 테스트 `data-plane/cmd/agent/claude_approvals_test.go` 의 `TestClaudeToolApprovalBindsToTheArguments`·`TestClaudeToolApprovalBindsToTheRun`·`TestClaudeToolApprovalExpires` 와 `control-plane/internal/service/tool_approvals_test.go` 의 `TestToolApprovalDecisionIsBound`. |
| `claude-code-workload.md#시나리오 14` | **전용 spec 미저작 — 파드 안 관측 의존.** 「모델이 자기 호출을 승인하지 못한다」는 세션 파드 안에서 loopback·파드 IP 로 결정 경로를 부르는 단계(exec)가 필요해 브라우저로도 control-plane HTTP API 로도 닿지 않는다. 규칙 4 의 **예외 전환 후보**다. | 없음 | 이 모델 | 세션 파드 exec 단계가 하네스에 서면 전용 spec 착지 **또는** 규칙 4 예외로 전환. 어느 쪽이든 이 행을 같은 PR 에서 제거한다. | AC-E2 (2026-11-16 신설). 현재 검증은 단위 테스트 `data-plane/cmd/agent/claude_approvals_test.go` 의 `TestClaudeToolApprovalPermissionBoundary` 와 `TestClaudeTurnWithoutApprovalsHasNoRelay`. |
| `minimax-code-workload.md#시나리오 1` | **전용 spec 미저작 — MiniMax 공급자 대역 부재.** 이 타입은 세션 파드 안에서 `mcode`가 돌아야 하며, kind SUT 에는 MiniMax 공급자 대역도 워크로드 파드 안으로 들어가는 단계도 없다. | 없음 | 이 모델 | MiniMax 공급자 대역이 서면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위·통합: `control-plane/test/minimax_code_orchestrator_test.go`(`TestMiniMaxCode_ProvisionsWorkloadAndHelperPod`·`TestMiniMaxCode_ModelEnv`·`TestMiniMaxCode_UnconfiguredImageIsRefused`·`TestDefaultSecretAndConfigMapNames`), `control-plane/internal/service/minimax_code_test.go`(`TestMiniMaxCodeCreateAppliesTypeAndModel`). |
| `minimax-code-workload.md#시나리오 2` | **전용 spec 미저작 — MiniMax 공급자 대역 부재.** argv 의 고정 플래그(`--permission full`·`--effort xhigh`)와 스트림 투영은 관측 가능하지만, 턴 자체가 돌아야 하므로 대역이 필요하다. | 없음 | 이 모델 | MiniMax 공급자 대역이 서면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위: `data-plane/cmd/agent/minimax_code_test.go`(`TestMiniMaxArgvAndResume`·`TestMiniMaxPlatformDefaultModel`·`TestMiniMaxManagedConfig`·`TestMiniMaxManagedModelDefinition`·`TestMiniMaxStreamProjector`·`TestMiniMaxStreamProjectorTerminatesPartialMessage`·`TestMiniMaxStreamProjectorDropsUnexpectedRecords`), `data-plane/cmd/agent/minimax_stream_contract_test.go`(`TestMiniMaxStreamContract`). |
| `minimax-code-workload.md#시나리오 3` | **전용 spec 미저작 — MiniMax 공급자 대역 부재.** 자격 증명 배치는 파드 spec 관측이라 가능하지만, 세션 생성이 타입 전용 Secret·ConfigMap을 요구해 대역 배포가 선행돼야 한다. | 없음 | 이 모델 | 이 타입 전용 Secret·ConfigMap을 세운 MiniMax 공급자 대역 배포가 서면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위·통합: `control-plane/test/minimax_code_orchestrator_test.go`(`TestMiniMaxCode_MainContainerHoldsNoCredential`·`TestMiniMaxCode_ProviderProxyReadsItsOwnSecret`), `data-plane/cmd/agent/minimax_code_test.go`(`TestValidateMiniMaxClientEnv`), `control-plane/cmd/control-plane/minimax_code_test.go`(Secret·ConfigMap 이름이 `claude-code` 쪽과 같으면 기동 거부). |
| `minimax-code-workload.md#시나리오 4` | **전용 spec 미저작 — 아카이브 게이트와 MiniMax 공급자 대역 부재.** 게이트 off 경로와 파일시스템 아카이브 왕복은 배포 변형(게이트 on/off)이 선행돼야 한다. | 없음 | 이 모델 | `MINIMAX_CODE_ARCHIVE_ENABLED` on·off 배포 변형이 서면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위·통합: `control-plane/internal/service/minimax_code_test.go`(`TestMiniMaxCodeSurvivesSnapshotRestore`·`TestMiniMaxCodeSnapshotIsRefusedWithoutItsGate`), `control-plane/test/minimax_code_orchestrator_test.go`(`TestMiniMaxCode_RestoreTargetUsesArchiveAnnotation`), `data-plane/cmd/agent/minimax_code_test.go`(`TestMiniMaxArchiveRestoreRoundTrip`). |
| `minimax-code-workload.md#시나리오 5` | **전용 spec 미저작 — MiniMax 공급자 대역 부재.** 토큰 배치는 파드 spec 관측이라 가능하지만, K3s MCP 상류를 대신할 기록용 서버가 필요하다. | 없음 | 이 모델 | K3s MCP 상류 기록용 서버와 MiniMax 공급자 대역이 서면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위·통합: `control-plane/test/minimax_code_orchestrator_test.go`(`TestMiniMaxCode_K3SMCPProxyHoldsTheToken`·`TestMiniMaxCode_K3SMCPProxyKnowsItsSession`), `data-plane/cmd/agent/minimax_mcp_registration_test.go`(`TestMiniMaxMCPRegistrationMergesByTag`·`TestMiniMaxMCPRegistrationLeavesAnUnchangedFileAlone`·`TestMiniMaxMCPRegistrationRefusesAnUnreadableFile`). |
| `minimax-code-workload.md#시나리오 6` | **전용 spec 미저작 — 실클러스터 egress 관측 의존.** 기대 결과에 실클러스터 정책(워크로드 egress·헬퍼 ingress)과 게이트웨이 배치 관측이 들어가며, MiniMax 공급자 대역도 필요하다. | 없음 | 이 모델 | MiniMax 공급자 대역이 서고 하네스가 파드·정책을 관측할 수 있으면 `web/e2e/` 최상위 전용 spec 을 두고 이 행을 같은 PR 에서 제거한다. | 단위·통합: `control-plane/test/minimax_code_orchestrator_test.go`(`TestMiniMaxCode_SessionMCPHoldsTheGateway`·`TestMiniMaxCode_BoundaryAdmitsTheHelperPortsOnly`·`TestMiniMaxCode_SharedVolumeIsMountedByWorkloadAndMCP`). |
<!-- scenario-deferred:end -->

> **이 표가 비는 날 완전 1:1이다.** 현재 잔여는 두 갈래다 — 이관 26(매칭 공간 축소가 만든 부채, 검증은
> 이미 있다)과 미저작 7(개정 전부터의 잔여, 검증이 아직 없다). 둘을 한 표에 두는 것은 해제 방법이
> 다르기 때문이 아니라 **집계에 세는 방법이 같기** 때문이다. 어느 쪽인지는 `현행 대체 검증` 칸이
> 말한다 — 채워져 있으면 이관, `없음`이면 미저작이다.
>
> **2026-09-14: 이관 27 → 26.** 첫 이관이 착지했다 — `lifecycle.md#시나리오 2` 가 유예 표를 떠나
> 매핑 표로 갔고(`web/e2e/lifecycle-2-snapshot-restore.spec.ts`), 같은 PR 이 대체 검증이던
> `control-plane/test/e2e_b2_snapshot_restore_test.go` 를 지웠다. 축 개정 #132 이후 **매칭 파일이
> 0 이 아니게 된 첫 순간**이고, 남은 26 행의 해제도 같은 모양이다(spec 신설 + 같은 PR 에서 Go 파일
> 제거 + 이 표·매핑 표·집계 동시 이동 + 지워진 파일명을 인용하던 산문 수선).

## 비-시나리오 파일 등재

시나리오 대신 스모크/인프라를 검증하는 매칭 단위 파일(규칙 3).

<!-- scenario-nonscenario:begin -->
| 파일 | 스위트 | 무엇을 검증하나 |
| --- | --- | --- |
| `web/e2e/smoke.spec.ts` | playwright | SPA 부팅·baseURL 배선(Sessions 콘솔 헤딩 + New session 진입점) |
<!-- scenario-nonscenario:end -->

## 매칭 단위 밖

아래는 e2e로 돌지만 **시나리오 매칭 공간 밖**이므로 1:1 계산에 들어가지 않는다.

| 대상 | 왜 밖인가 |
| --- | --- |
| `control-plane/test/e2e_*_test.go` (2026-12-14 기준 43파일) | **2026-09-12 매칭 공간 축소로 나갔다.** Go API e2e 는 계속 실행되고 헤더 선언도 그대로 갖지만, 그 선언은 이제 매핑이 아니라 **대체 검증 표시**다(규칙 6) — 유예 표의 `현행 대체 검증` 칸이 같은 쌍을 갖고 게이트가 대조한다. 각 파일의 내용은 대응하는 유예 행이 해제될 때 최상위 spec 으로 옮겨지고, 그 PR 에서 파일이 제거된다. |
| `control-plane/test/harness_shared_test.go` | 공용 하네스(HTTP DTO·헬퍼·kube 클라이언트)만 담는다. |
| `web/e2e/journeys/**.spec.ts` (j1·j3·j5·j6-agent-prompt-loop·j6-model-selection·j6-stream-recovery·deferred·session-deletion·manual-archive) | 여정 spec 은 **여정 하나를 통째로** 훑어 여러 시나리오의 화면을 경유하므로 「파일 1개 = 시나리오 1개」(규칙 2)에 맞지 않는다. 최상위가 아니라 매칭 단위가 아니고 **브라우저 회귀 커버리지로 계속 실행된다**(playwright `testDir: ./e2e` 가 재귀 탐색). <br>**2026-09-12**: 개정 전 이들을 밖에 둔 사유는 「주검증을 더 날카로운 Go 파일이 소유한다」였고 그 사유는 매칭 공간 축소로 소멸했다. 이제 이들은 **승격 재료**다 — 유예 행을 집을 때 규칙 2 에 맞춰 **시나리오 단위로 쪼개** 최상위 spec 으로 올리고, 내용이 다 빠져나가면 그 파일을 제거한다. 어느 행이 어느 여정 spec 을 재료로 삼는지는 유예 표의 `근거` 칸이 지목한다. |
| `control-plane/test/integration_test.go`·`client_orchestrator_test.go` | 빌드 태그 `integration` — 인프로세스 통합. |
| `control-plane/internal/**/*_test.go`, envtest 잡 | 단위·envtest. 예외 목록의 "대체 검증 수단"으로만 인용된다. |
| `scripts/e2e/*.sh`, `deploy/overlays/e2e/`, `web/playwright.config.ts`, `Makefile`, `.github/workflows/e2e.yml` | 실행 하네스. |

## 집계

<!-- scenario-summary:begin -->
- 시나리오 총계: 100
- 예외: 13
- 유예: 81
- 시나리오 매칭 파일: 6
- 공백: 0
<!-- scenario-summary:end -->

**공백**은 전용 파일도 예외·유예 등재도 아직 없는 시나리오다. **어느 시나리오가 공백인지는
바로 위 `scenario-summary` 블록이 정본**이며, 그 목록을 여기에 다시 적지 않는다 — §「시나리오 검증
범위」가 경고한 그대로 블록 밖 사본은 `scripts/e2e/check-scenario-mapping.sh`가 파싱하지 않아,
얼마나 틀려도 CI가 잡지 못한다. 실제로 개정 전 축에서 이 문단의 사본은 #75가 AC-E2를 공백에서 뺀
뒤에도 게이트 초록 아래에서 계속 AC-E2를 공백으로 세고 있었다.

**2026-09-08 축 교체 직후의 공백은 "새로 생긴 결손"이 아니라 매칭 공간이 넓어진 결과다.** AC 27개를
재던 공간이 시나리오 37개로 넓어졌고(한 AC를 여러 시나리오가 나눠 기술한다), 이 슬라이스는 기존
20개 파일을 **각자 주검증하는 시나리오 하나**에 다시 이었을 뿐 새 파일을 저작하지 않았다. 공백을
줄이는 것은 다음 슬라이스들의 몫이고, 그 첫 걸음은 각 공백이 **예외**인지 **유예**인지를
시나리오별 근거로 가르는 일이다.

> ## 축 교체 전(AC 기준) 판정 이력 — **동결**
>
> 아래 문단들은 **2026-09-08 축 교체 이전** AC 축에서 「왜 이 AC가 공백인가」를 판정한 기록이다.
> 그 판정의 근거(선행이 무엇이었고 언제 어떻게 풀렸는지)는 코드·문서만으로는 복원되지 않으므로
> 그대로 남긴다. 다만 **판정 정본이 아니다** — 지금 무엇이 공백인지는 언제나 위
> `scenario-summary` 블록이고, 아래 AC 키는 각 시나리오 문서의 `**검증 AC**` 줄을 통해서만
> 시나리오와 이어진다. **새 판정을 이 절에 덧붙이지 말 것.** 새 근거는 위 예외 목록·유예
> 표의 칸에 적는다 — 그쪽만 게이트가 읽는다.

> **AC-E1은 2026-09-04에 공백에서 나왔다.** 이 AC를 막고 있던 것은 구현이 아니라 **SUT에서
> claude-code 세션이 서지 않는다**는 사실이었다 — pod가 agent를 띄우기 전에 조직 K3s MCP와
> 비공개 마켓플레이스에 도달해야 했고 kind 안에서는 둘 다 닿지 않아 컨테이너가 죽었다.
> 오버레이가 그 둘을 인클러스터로 세우면서(하나는 `PLUGIN-CRED`로 등재한 대역, 하나는 실물
> git 원격) 세션이 서고, AC-E1의 검증 방법 네 갈래가 모두 배포 SUT 위에서 단언 가능해졌다.
> **나머지 E 계열의 선행도 같은 날 풀렸다.** 필요한 것은 **프롬프트에 대한 응답**이었고,
> 인클러스터 provider 대역을 세워 `CLAUDE-PROVIDER`(EXT)로 등재하면서 「차단 요인」 표가 비었다.
> 그래서 아직 공백으로 남은 E 계열의 이유는 이제 **원인이 아니라 순서**다 — 전용 파일을 저작하는
> 일이 남아 있다. 그 슬라이스가 먼저 확인해야 했던 것(실 Claude CLI가 그 대역으로 프롬프트 루프를
> 도는가)은 2026-09-04에 AC-E2 전용 파일이 배포 SUT 위에서 측정으로 확정했고, j6의 인터셉트도
> 2026-09-05에 「미해소 위반」에서 빠졌다(`manual-archive`는 2026-09-04).

> **왜 이번에도 E 계열을 범위 밖에 두는가** *(2026-08-30 재판정)*. 원래 근거였던 "구현 전무"는
> #24 *Implement Claude Code workload end to end* 로 **더 이상 성립하지 않는다**. 그럼에도 범위
> 밖으로 두는 이유는 둘이다. ① j6 여정 spec(2026-09-05에 `j6-agent-prompt-loop`·
> `j6-model-selection`·`j6-stream-recovery` 세 파일로 나뉘었다)이 **파일마다 여러 AC의 화면을
> 걸쳐** 훑어, 규칙 2(파일당 AC 1개)를 만족시키려면 AC별 분할이라는 별도 슬라이스가 필요하다.
> ② *(2026-09-05 갱신 — 이 근거는 해소됐다)* 원래는 j6와 `manual-archive`가 위 「미해소 위반」
> 원장에 올라 있는 **승인되지 않은 네트워크 인터셉트**를 써서, AC 전용 파일로 승격하면 "모킹으로
> 검증된 AC"를 1:1 정본에 박아 넣게 되는 것이 문제였다. `manual-archive`(#42)와 j6(세 파일 분할)의
> 실 SUT 전환이 끝나 **「미해소 위반」 표는 비었고**, 남은 인터셉트는 전부 좁혀진 `NET` 승인
> 등재다. 그래서 지금 E 계열을 범위 밖에 두는 근거는 ① **하나뿐**이다 — 여정 spec 은 여러 AC의
> 화면을 한 번에 훑으므로 규칙 2(파일당 AC 1개)를 만족하지 않는다. E 계열 전용 파일은
> `e2e_e2_prompt_invocation_test.go` 처럼 Go 스위트에 신설하거나, 외부 LLM 자격증명·비결정
> 산출물처럼 곤란한 것은 예외로 등재해 이 표를 0으로 만든다.

> **왜 남은 F 계열은 「예외」가 아니라 「공백」인가** *(2026-09-03 판정 · 2026-09-04 선행 재판정 ·
> **2026-09-06 AC-F1 착지**)*.
> #46이 `approval-gated` 워크로드 타입을 문서로 신설하며 AC가 **21 → 27**로 늘었다(AC-F1~F6).
> 여섯 건 전부를 공백에 놓았고, **그 중 AC-F1은 2026-09-06에 전용 파일로 나왔다**(아래 승격 조건 ①
> 참고). 남은 다섯 건에 대해 두 갈래를 다 검토했고 **(판정 시점 기준) 어느 쪽도 성립하지 않았다** —
> 어느 AC가 공백인지의 정본이던 `ac-summary` 블록은 2026-09-08 축 교체로 사라졌다. 지금 무엇이
> 공백인지는 위 `scenario-summary` 블록(단위: 시나리오)이고, 이 문단은 어느 목록의 사본도 두지 않는다.
>
> - **전용 파일 신설 불가 — e2e SUT에서 이 타입의 세션이 아직 서지 않는다.** 최초 판정의 근거는
>   "구현이 0줄"이었고 그것은 **더 이상 사실이 아니다**: #48이 pod 참조를 집합으로 바꿨고, 이어진
>   슬라이스가 타입 축(AC-F1의 제어 평면 절반)과 **헬퍼 파드 쌍 프로비저닝·컨테이너별 자격 증명
>   분리**(AC-F4/F6의 pod 스펙 절반)를 착지시켰다.
>
>   **✅ 2026-09-03 판정이 「유일한 선행」으로 지목했던 「헬퍼 파드의 세션 MCP 워크로드가 data plane
>   에이전트에 아직 없다」는 해소됐다** — `data-plane/cmd/agent/main.go`에
>   `workloadSessionMCP = "mcp"` 상수가 있고 `main`의 `case workloadSessionMCP:`가 그 워크로드를
>   실제로 서브한다(#60이 헬퍼 파드
>   쌍을 기동시키고, #64가 그 MCP 컨테이너에 도구 표면과 승인 게이트웨이 왕복을 넣었다).
>   **그 문장을 근거로 남겨 두면 이 원장은 「선행이 풀렸으니 지금 저작해도 된다」고 읽힌다** — 그러나
>   세션은 여전히 서지 않는다. 실제로 남아 있는 선행은 아래 둘이고, 둘 다 **SUT 오버레이 쪽**이다.
>
>   **✅ 선행 ⓐ — `DATA_PLANE_APPROVAL_GATED_IMAGE` 미설정 — 은 2026-09-05에 해소됐다.**
>   #81이 base `deploy/base/deployment.yaml`에 이 env를 선언해 값을 채우고(CI `pin` job의 관리 대상으로
>   함께 등재), e2e 오버레이 `deploy/overlays/e2e/kustomization.yaml`의 control-plane patch가 그 자리를
>   로컬 빌드 에이전트 이미지로 replace한다. 그래서 `workloadType=approval-gated` 생성 요청은
>   더 이상 `imageFor`의 미설정 에러로 500이 되지 않는다.
>
>   ✅ **ⓐ·ⓑ가 둘 다 풀려, 이 타입의 세션은 이제 e2e SUT에서 실제로 선다** — 아래 ⓑ 문단과
>   AC-F1 전용 파일(`control-plane/test/e2e_f1_workload_type_test.go`)이 그 사실을 각각 기록하고
>   기계로 단언한다.
>
>   ⚠️ **그렇다고 F 계열 전체의 선행이 풀린 것은 아니다.** 이 두 선행은 「세션이 서느냐」만 풀었고,
>   **AC-F2(정책을 집행하는 CNI)와 AC-F5(동결·복원을 건너는 보존)는 각자의 선행에 그대로 막혀 있다**
>   (아래 ⚠️ 두 개). 한 문장으로 「선행이 다 풀렸다」고 읽으면 그 둘까지 착수 가능으로 오독하게 된다 —
>   두 사실을 두 문장으로 나눠 두는 이유가 그것이다.
>
>   📌 **이 자리에 이미지 env 이름의 유무를 다시 서술하지 말 것.** 그 사실의 정본은 매니페스트
>   자신(`deploy/base/deployment.yaml`의 env 목록과 `deploy/overlays/e2e/kustomization.yaml`의 patch)이고, 여기에
>   사본을 두면 매니페스트가 움직여도 CI가 잡지 못한다 — 이 문단은 실제로 그렇게 낡았다
>   (2026-09-03 판정이 「선언 자체가 없다」로 적은 뒤 #81이 그것을 뒤집었는데, 이 렌즈의 지문은
>   `deploy/overlays/e2e/`·`deploy/base/`를 보지 않아 재감지가 걸리지 않았다). 같은 함정의 앞선 사례는 위
>   「AC 검증 범위」의 `AC 21개` 사본이다.
>
>   **✅ 선행 ⓑ — SUT에 게이트웨이 Secret이 없다 — 는 2026-09-06에 해소됐다.** e2e 오버레이가
>   승인 게이트웨이 대역과 그 Secret을 세우고 `deploy/overlays/e2e/kustomization.yaml`의 `resources:`가 그것을
>   렌더에 편입한다. 헬퍼 파드의 MCP 컨테이너는 이 Secret을 **optional이 아니게** 참조하므로
>   (`client_orchestrator.go`의 `helperPodSpec`이 `optionalSecretEnv`가 아니라 `secretEnv`를 쓴다)
>   그것이 없던 동안에는 kubelet이 컨테이너 구성 단계에서 실패해 헬퍼 파드가 Ready에 이르지
>   못했고, 그래서 세션 자체가 서지 않았다. 지금은 선다.
>   *(2026-10-24: 게이트웨이가 실물 PocketAide 로 바뀌며 그 Secret 자체가 사라졌다 — 헬퍼 파드는
>   Secret 대신 `session-mcp` 서비스 어카운트의 projected 토큰을 받고, 게이트웨이 주소는 control plane
>   의 평문 env 다. 대역도 `deploy/overlays/e2e/e2e-pocket-aide.yaml` 의 실물로 대체됐다.)*
>
>   📌 **여기에 Secret 이름·키·주소나 매니페스트 파일의 좌표를 옮겨 적지 말 것.** 그 사실의 정본은
>   `deploy/overlays/e2e/`의 오버레이와 그것을 여는 `deploy/overlays/e2e/kustomization.yaml`, 그리고 그 Secret을 참조하는
>   `helperPodSpec`이다. 이 자리는 바로 위 📌가 이미 경고한 것과 **같은 함정**이며, 이 절은 실제로
>   그렇게 세 번 낡았다(`AC 21개` 사본 · `E2~E6` · 「선언 자체가 없다」). 값이 아니라 **어디서
>   확인하는가**만 남긴다.
>
>   그리고 이 해소가 실제로 산 것은 「이 타입의 세션이 SUT에서 선다」 하나다. 그 문장을 산문으로
>   두지 않기 위해, AC-F1 전용 파일이 배포된 클러스터에서 **워크로드 파드와 세션 전속 헬퍼 파드가
>   함께 Ready로 서는 것**을 직접 단언한다 — 이 문단이 주장하는 사실과 그 파일이 재는 사실이 같다.
>
>   📌 같은 낡음이 `control-plane/cmd/control-plane/main.go:79-82`의 Go 주석에도 있다("its data
>   plane runtime — the helper pod's session MCP — is not implemented yet"). **코드 주석은 이 렌즈의
>   산출물이 아니라 손대지 않았다** — 지목만 남긴다(소관: `tbm_session-platform-docs-impl` ·
>   `tbm_session-platform-comment-necessity`).
>
>   현재 F 계열의 절반을 지키는 것은 `control-plane/test/approval_gate_orchestrator_test.go`
>   (fake clientset · pod 스펙 단언)와 `internal/api/workload_type_test.go`(타입 허용값·400 거부)다
>   — e2e가 아니므로 이 표의 매칭 파일로는 세지 않는다.
> - **규칙 4 예외 등재도 부적격 — 예외로 올릴 이유가 아니라 순서를 기다리는 것이다.** 예외는 사유와
>   함께 **대체 검증 수단**을 요구하는데(AC-B1이 `reaper_test.go`를 갖는 것처럼), F 계열의 대체
>   수단은 아직 고르지 않다 — *2026-09-04 갱신*: 승인 게이트는 `data-plane/cmd/agent/`의
>   `approval_gateway_test.go`·`session_mcp_gate_test.go`·`session_mcp_test.go`·
>   `approval_gate_test.go`가, egress 정책 **오브젝트**(존재·셀렉터·동반 회수)는
>   `control-plane/test/approval_gate_network_policy_test.go`가 덮게 됐다(#60·#64). 그러나
>   **AC-F5의 공유 볼륨은 그 뒤 착지해 `control-plane/test/shared_volume_test.go`가 배포 SUT에서
>   덮게 됐고**(남은 후반은 아래 ⚠️), 정책의 **실집행**은 여전히
>   어느 테스트도 보지 않는다. `approval-gate.md`가 AC-F2·F4를 "코드 단언이
>   아니라 **실클러스터 확인**"으로 적은 것은 사실이지만, 그 문장이 가리키는 것은 참조 구현
>   (`dlddu/pure-agent`)이 **클러스터에 배선된 적 없다는 미검증 전제**이지 "자동화가 원리적으로
>   곤란하다"가 아니다. 지금 예외로 올리면 구현이 착지한 뒤에도 1:1 원장에서 **영구 면제**되는 거짓
>   예외가 박힌다. 공백은 원장에 보이고 집계가 세지만, 예외는 보이지 않는다.
>
> **승격 조건(다음 감지가 이 논점을 다시 열지 않도록 못박는다)** *(2026-09-04 재작성 — 해제 조건을
> 위 선행 ⓐ·ⓑ 기준으로 옮긴다. 이전 판은 「data plane MCP 워크로드」 하나를 걸었고 그것은 이미
> 발화했다)*.
> ① **전용 파일 신설** → **해제 조건 ⓐ·ⓑ가 둘 다 발화했다** *(2026-09-06 — ⓐ는 #81, ⓑ는 오버레이가
> 승인 게이트웨이 대역을 세우면서)*. 이 조건이 걸어 두었던 것은 「헬퍼 파드가 Ready에 이르러 이 타입의
> 세션이 SUT에서 선다」 하나였고, 그것이 성립했다.
> - **AC-F1은 그 발화로 착지했다** — `control-plane/test/e2e_f1_workload_type_test.go`. AC-E1과 같은
>   모양의 Go 스위트이고, 검증 방법 네 갈래(파드 쌍 기동 · 타입 축 판별 · pod 생성 전 400 · 생성 후 불변)를
>   전부 단언한다.
> - **AC-F3·F4·F6은 이제 착수 가능하다** — 각각 승인 왕복 · 동반 회수 · 자격 배치라 서로 다른 축이므로
>   전용 파일도 따로 선다. **다만 F3에는 아직 닫히지 않은 갈래가 있다**: 승인 **뒤의 실제 외부 GET**은
>   MCP 컨테이너의 fetch가 시스템 루트만 신뢰하는 데서 막혀 있어, F3 슬라이스는 대기 마커·`lastAccess`
>   갱신·거절/만료 갈래까지로 끊고 성공 왕복은 그 다음으로 넘긴다.
> - **AC-F5는 여기에 들어가지 않는다** — 아래 ⚠️가 적는 대로 이 타입에 아카이브 전략이 등록돼
>   있지 않은 것이 선행이다. *(2026-11-01 갱신: 그 선행은 풀렸다 — 아카이브 전략이 등록됐다. 이 줄은
>   당시 판정의 기록으로 둔다.)*
>   이전 판이 열거를 `F1·F3·F5·F6`으로 적어 F5를 착수 가능처럼 보이게 했고, F4를 빠뜨렸다(F4는 위 ②가
>   「예외가 아니라 전용 파일이 기본값」이라 스스로 적는다). 이 열거가 그 교정이다.
>
> **이 해제 자체는 e2e 하네스(오버레이) 작업이라 이 렌즈의 산출물이 아니었다** — 이 루프가 내는 것은
> e2e 파일과 등재 문서뿐이고, 오버레이는 자매 렌즈가 세웠다.
>
> ✅ **AC-F1은 「400 거부 갈래만」으로 끊지 않았다** *(2026-09-06)*. 타입 검증은 pod 생성 전에 끝나므로
> 그 갈래만은 이미지도 Secret도 없이 관측됐고, 그래서 이 자리는 오래 "F1만은 지금 되지 않나"라는 물음을
> 거절해 왔다 — AC-F1의 검증 방법(`../prd/approval-gate.md`)은 **첫 갈래가 「세션을
> 생성하면 워크로드 파드와 세션 전용 헬퍼 파드(컨테이너 둘)가 함께 기동되고 세션 조회 응답의 타입이
> `approval-gated`임을 확인한다」**이고 그것이 ⓐ·ⓑ에 막혀 있었기 때문이다. 착지한 파일은 그 갈래를
> 포함해 넷을 전부 단언한다. **규범은 그대로 남는다**: 반쪽만 단언하는 파일은 규칙 1이 요구하는
> **그 AC의 주검증**이 아니다. 선례가 같은 말을 한다 —
> `control-plane/test/e2e_e1_workload_type_test.go`는 헤더에 "네 갈래를 **전부** 단언한다"고 적고
> 실제로 파드 기동 갈래를 갖는데, 그 갈래는 부트스트랩 두 대역이 선 뒤에야(#62) 도달 가능해졌다.
>
> ✅ **그 규범이 AC-F4에 걸리는지 따로 판정했다 — 걸리지 않는다** *(2026-09-07)*. AC-F4 전용 파일은
> 검증 방법 넷 중 **동결 시 동반 회수와 복원 갈래를 갖지 않는다.** 그러나 규범이 금지하는 것은
> **관측 가능한 갈래를 임의로 빼는 것**이고(AC-F1을 "400 거부 갈래만"으로 끊으려던 것이 그 예다),
> 여기서 빠지는 갈래는 제품이 **의도적으로 거부해 관측할 대상 자체가 없다** — `approval-gated`에는
> 아카이브 전략이 등록돼 있지 않고, 그 거부는 위 「남은 미검증 분기」가 적는 대로 계약이다. 그리고
> 그 파일은 **거부 자체를 단언한다.** 따라서 **배포 SUT에서 관측 가능한 AC-F4의 갈래 중 단언되지 않은
> 것은 없다** — 이것이 "반쪽만 단언하는 파일"과 갈리는 지점이다. 이 판정을 실측이 뒤집는 경우는 하나,
> 아카이브 전략이 등록되는 때이고 그때는 파일이 스스로 빨개진다.
> *(2026-11-01: 그 때가 왔다 — `approval-gated` 에 아카이브 전략이 등록됐고, 같은 슬라이스가 거부 단언을
> `TestApprovalGateHelperPod_FreezeReclaimsBothPodsAndRestoreRewiresAFreshPair` 로 바꿨다. 이제 AC-F4 전용
> 파일은 동결·복원 갈래까지 **전부** 단언한다 — 위 판정의 전제(「관측할 대상 자체가 없다」)는 사라졌고,
> 결론(「반쪽 파일이 아니다」)은 더 강한 근거로 유지된다.)*
>
> ✅ **같은 규범을 AC-F6에도 판정했다 — 걸리지 않는다** *(2026-09-07, 첫 CI 실행 뒤 개정)*.
> AC-F6 전용 파일은 검증 방법이 열거하는 것 중 다섯 갈래를 갖지 않는다: **차단 둘**(워크로드
> 파드 → 게이트웨이·공급자 origin 직접 연결, 다른 세션 → 이 헬퍼 파드 ingress), **승인 컨텍스트**,
> 그리고 「토큰이 어디에도 없다」의 반쪽 둘 — **`read`의 scrollback**과 **control-plane의 요청
> 단위 로그**다. 차단 둘은 SUT의 kindnet이 NetworkPolicy를 **집행하지 않아** 거부가 일어나지
> 않으므로 — 성공한 연결은 제품 결함이 아니고 실패는 경계를 산 것이 아니다 — 관측 대상 자체가
> 없고, 승인 컨텍스트는 승인 왕복(AC-F3)이 선행이라 진입 자체가 없으며, 뒤의 둘은 **이 SUT에서
> 그 표면이 비어 있다** — one-shot 타입이라 프롬프트 전엔 scrollback이 없고, 요청 로거가 `Debug`인데
> 핸들러가 기본 `Info`라 세션 수명 동안 로그가 한 줄도 나오지 않는다.
> *(2026-11-01 정정 — 이 전제는 거짓이었다: kind v0.24.0 부터 kindnet 이 kube-network-policies 로 NetworkPolicy 를 **집행한다**. CI 실측: #176 의 정적 정책 `control-plane-ingress` 가 호스트 → NodePort 헬스체크를 떨어뜨려 deploy SUT 가 멈췄고, `deploy/overlays/e2e/` 오버레이에서 그 정책을 지우자 통과했다.)* 차단 둘의 「관측 대상 자체가 없다」는 그래서 더 이상 성립하지 않는다. 그 둘은 같은 날 `approval-gate.md#시나리오 2` 의 대체 검증 `e2e_f2_egress_boundary_test.go` 가 (e)(f)(g) 로 샀다 — 시나리오 2 가 소유하는 갈래라 f6 에 다시 담으면 규칙 1 의 중복이다.
>
> 뒤의 둘은 **추측이 아니라 CI가 알려 준 것**이다 — 이 파일의 첫 실행에서 「로그가 비어 있으면
> 침묵은 아무것도 증명하지 않는다」는 **자기 대조군이 발화해 빨개졌다**. 규범이 금지하는 것은
> *관측 가능한* 갈래를 임의로 빼는 것이고, 빈 표면에 대고 「없다」를 적는 쪽이야말로 규범이 막으려는
> 것이다. 그래서 그 둘은 **버린 것이 아니라 반쪽으로 좁혀 샀다**: `read`는 **응답 엔벨로프**를,
> 로그는 **프로세스 시작부터의 전체 로그**를 사고, 각각 대조군(자기 세션 id · 시작 줄 + 그 줄이
> 실제로 echo하는 Secret 해소값)을 먼저 통과시킨다. 나머지 — 컨테이너별 배치, **실제로 해소된
> 환경**, 실제 podIP와 대조한 주소, 생성 요청 400, model 계약 — 은 전부 단언한다.
> 따라서 **배포 SUT에서 관측 가능한 AC-F6의 갈래 중 단언되지 않은 것은 없다.** 다섯 갈래는 아래
> §「남은 미검증 분기」에 등재했고, **AC-F4 쪽과 달리 CI가 집행하는 기한이 없다**는 것도 거기
> 적었다 — 이 다섯을 다시 여는 것은 **다음 감지**다.
>
> ⚠️ **AC-F5에는 선행이 하나 더 있다.** 공유 RWX 볼륨 **자체는 착지했다** —
> `control-plane/internal/adapter/k8s/shared_volume.go`의 ReadWriteMany 클레임, 워크로드 컨테이너와
> 헬퍼 파드 `session-mcp` 컨테이너의 같은 경로 마운트, 그리고 배포 SUT에서 그것을 단언하는
> `control-plane/test/shared_volume_test.go`가 있다. 남은 선행은 **후반**이고, 그 상태는 여기에
> 베끼지 않는다 — 정본은 아래 §「남은 미검증 분기」의 두 행과 `../doc-tracker/`의 AC-F5 항목이며,
> 세 자리가 같은 말을 하면 하나만 움직여도 나머지 둘이 거짓이 된다. ⓐ·ⓑ가 풀려도 F5 전용 파일은
> 그 후반이 착지한 뒤이고, 구현은 `tbm_session-platform-docs-impl`의 몫이다. 그때까지 F5는
> 규칙 7의 성격(순서를 기다리는 공백)을 그대로 갖는다.
> ② **AC-F2·F4** → 그때 비로소 규칙 4 예외의 근거가 선다. F2(egress 차단)는 **현재 e2e 하네스에서
> 검증할 수 없다** — `deploy/overlays/e2e/kind-config.yaml`이 `disableDefaultCNI`를 켜지 않아 클러스터가 기본
> kindnet으로 뜨고, kindnet은 **NetworkPolicy를 집행하지 않는다**. 따라서 정책 오브젝트의 존재·셀렉터·
> 동반 삭제까지는 Go e2e로 단언할 수 있어도 "실제로 막히는가"는 정책 집행 CNI가 있는 오버레이나 실
> 클러스터가 선결이다(`approval-gate.md` 시나리오 2의 사전 조건이 같은 말을 한다).
> *(2026-11-01 정정 — 이 전제는 거짓이었다: kind v0.24.0 부터 kindnet 이 kube-network-policies 로 NetworkPolicy 를 **집행한다**. CI 실측: #176 의 정적 정책 `control-plane-ingress` 가 호스트 → NodePort 헬스체크를 떨어뜨려 deploy SUT 가 멈췄고, `deploy/overlays/e2e/` 오버레이에서 그 정책을 지우자 통과했다.)* 따라서 F2 의 「실제로 막히는가」는 이 SUT 에서 관측 가능하고, 같은 날 `control-plane/test/e2e_f2_egress_boundary_test.go` 가 그 단언을 샀다(유예 표의 시나리오 2 행). F4는
> 두 파드의 동반 회수라 `e2e_a3_pod_reclaim_test.go`와 같은 모양으로 자동화 가능하므로, **예외가 아니라
> 전용 파일**이 기본값이고 실클러스터 항목(PID 네임스페이스 분리 등)만 남으면 그때 갈라 등재한다.

> **AC-A2/A3 개정이 기존 전용 파일을 무효화하지 않는다** *(2026-09-03 판정)*. #46은 AC-A2의 제목을
> "세션당 전용 Pod" → "세션당 전용 **워크로드** Pod"로 좁히고 **보조 파드** 조항을 신설했으며, AC-A3의
> 검증 방법을 "해당 세션의 data plane pod(워크로드 파드와, **있다면 보조 파드**)"로 넓혔다. 게이트는 AC
> 식별자만 대조하므로 이 종류의 어긋남을 잡아 주지 않는다 — 그래서 여기에 판정을 남긴다.
>
> **결론: 두 파일은 개정된 문구 기준으로도 그대로 유효하며, 이번에 코드는 한 줄도 고치지 않았다.**
> 근거는 두 파일이 pod를 **라벨로 목록 조회하지 않는다**는 점이다. `e2e_a2_dedicated_pod_test.go`는 생성
> 응답이 돌려준 `s.Pod` **이름 하나**를 확인하고 고유성도 `s.Pod` 집합으로 세며, `e2e_a3_pod_reclaim_test.go`도
> `s.Pod` 하나의 삭제만 단언한다. 즉 둘 다 처음부터 "그 세션의 **워크로드** 파드"만 보고 있었고, 이는 개정된
> A2가 1:1을 요구하는 바로 그 대상이다. 두 파일이 만드는 세션은 `shell`이고 그 타입은 보조 파드를
> 만들지 않으므로, A3의 "있다면" 절은 이 두 파일에서 여전히 공허참이다.
>
> **갱신 (구현 착지 후)**: 보조 파드를 만드는 타입은 이제 코드에 **있다** — `approval-gated`가 세션마다
> 헬퍼 파드를 함께 띄운다(AC-F4의 프로비저닝 절반). 다만 그 타입의 세션은 배포된 SUT에서 아직 서지
> 않으므로(위 F 계열 판정 참고) 두 파일이 지금 보는 것은 변함없이 `shell` 세션 하나뿐이다. 착지한 코드는
> **역할 라벨**(`session-platform.dev/pod-role: workload|helper`)을 모든 세션 파드에 붙여, 이후 라벨 기반
> 조회를 쓰는 e2e가 보조 파드를 워크로드 파드로 세지 않도록 셀렉터를 좁힐 수단을 미리 마련해 두었다.
>
> **재검토 트리거**: `approval-gated` 세션이 SUT에서 실제로 서는 순간 둘 다 손대야 한다 —
> A3는 **두 파드의 동반 회수**를 단언해야 하고(그 단언의 소유자는 AC-F4 전용 파일이 될 수도 있다), A2는
> 라벨 기반 조회를 쓰게 되면 위 역할 라벨로 셀렉터를 좁혀야 한다. 그때까지는 개정 전 형태 그대로가 옳다.

## 남은 미검증 분기 (공백은 아님)

전용 파일은 있으나 그 안에서 아직 단언하지 못하는 경로. **공백(전용 파일이 없는 AC)과 다르다** —
파일은 이미 그 AC의 주검증이고, 막힌 것은 그 안의 갈래 하나다. 이유는 여섯 갈래다: (1) `idle`
상태에 도달할 방법이 없다(AC-B1의 트리거 정책과 함께 풀린다), (2) `approval-gated` 타입에
스냅샷 전략이 등록돼 있지 않다(AC-F5의 아카이브 전략과 함께 풀린다 — *2026-11-01 풀려 해당 두 행은 표에서 나갔다*), (3) SUT의 CNI가
NetworkPolicy를 **집행하지 않아** 차단 갈래에 관측 대상 자체가 없다(kindnet — `deploy/overlays/e2e/`에
`disableDefaultCNI` 0파일), *(2026-11-01 정정 — 이 전제는 거짓이었다: kind v0.24.0 부터 kindnet 이 kube-network-policies 로 NetworkPolicy 를 **집행한다**. CI 실측: #176 의 정적 정책 `control-plane-ingress` 가 호스트 → NodePort 헬스체크를 떨어뜨려 deploy SUT 가 멈췄고, `deploy/overlays/e2e/` 오버레이에서 그 정책을 지우자 통과했다.)* (3) 에 걸렸던 두 행(워크로드 → 게이트웨이·공급자 직접 연결 차단, 다른 세션 → 헬퍼 ingress 차단)은 `e2e_f2_egress_boundary_test.go` 가 사게 되어 같은 날 표에서 나갔다 — 지금 (3) 에 걸린 행은 없다, (4) **표면이 이 SUT에서 비어 있다** — 찾을 텍스트가 없으므로 음성
단언이 vacuous하다. (4)는 실측으로만 알 수 있고 실제로 CI가 먼저 알려 줬다: AC-F6 파일의 첫
실행이 자기 대조군에 걸려 빨개졌다. (5) **대역이 그 산출물을 만들 수 없다** — 공급자 대역의 응답은
프롬프트와 무관한 상수 한 줄이라 「이어진 대화」를 가리키는 문장도, 다중바이트 경계도 나오지 않는다
(`claude-code-workload.md#시나리오 5` 예외와 같은 벽). (6) **밖에서 재면 경쟁이다** — 한 API 호출의
in-flight 위상은 전이와 경주해야 보이고, 운으로 이긴 관측은 단언이 아니라 flake다.

| 경로 | 소유 파일 | 막힌 이유 |
| --- | --- | --- |
| read `idle->active->read` | `e2e_c2_read_branches_test.go` | idle 진입 트리거 없음(AC-B1 정책 미확정) |
| write `idle->active->write` | `e2e_c3_write_branches_test.go` | 〃 |
| switch의 idle 대상 승격 | `e2e_c4_session_switch_test.go` | 〃 |
| stream의 `idle` 갈래(「active/idle은 기존 pod에서만 stream한다」의 idle 절반) | `e2e_state_api_6_stream_contract_test.go` | 〃 — 위 세 행과 같은 선행이다. active 절반은 소유 파일이 사고, 「상태 승격이 없다」도 active 세션에서 산다(왕복 전후로 상태·pod·`lastAccess`가 불변). idle에서만 갈리는 것은 「승격시키지 않는다」의 대상이 idle이라는 것 하나이고, 그 진입 트리거가 없다 |
| 승인 컨텍스트에 자격 증명·게이트웨이 키가 실리지 않음 | 〃 | **선행은 2026-09-12 에 풀렸다** — 「승인 왕복 자체가 아직 없다」가 이 행의 막힌 이유였는데, `e2e_approval_gate_3_approval_path_test.go` 가 그 왕복을 세워 게이트웨이에 실제 요청 레코드가 생기고, 2026-10-24 부터는 그 레코드의 `context` 를 실물 PocketAide 의 사용자 API(`/api/approvals`)로 승인자가 보는 그대로 읽을 수 있다(하네스 `harness_pocket_aide_test.go`). 남은 것은 **저작**이며 소유 파일은 그대로 f6 이다(승인 컨텍스트는 자격 증명 배치의 조항이지 승인 경로의 조항이 아니다 — 두 파일에 담으면 규칙 1 의 중복이 된다). 토큰이 **조회 응답·목록 응답·`read` 응답·control-plane 로그**에 나타나지 않는 것은 소유 파일이 이미 산다 |
| `read`·SSE **출력 본문(scrollback)** 에 토큰 부재 | 〃 | 게이트 타입(`minimax-code`)은 `claude-code`와 같은 one-shot 실행 모델이라 상주 셸이 없다 — 프롬프트를 한 번 돌리기 전까지 scrollback이 **비어 있어** 「토큰이 출력에 없다」가 vacuous하다. 소유 파일이 사는 것은 read **응답(엔벨로프)** 이고, 그 응답이 자기 세션 id를 담는다는 대조군을 먼저 통과시킨다. 선행은 이 타입의 프롬프트 왕복(공급자 대역 + 세션 MCP)을 e2e가 구동하는 것이고 그 구동 기구는 **AC-E2·E3**의 것이다. ⚠️ 같은 반쪽이 `e2e_e6_credential_placement_test.go`의 `NeitherTokenIsEchoedByThePublicAPI`에도 있다(`claude-code`도 one-shot이라 그 `session output` 표면이 빈 문자열이다) — 그쪽은 대조군이 없어 조용히 통과하므로, 다음 감지가 함께 볼 것 |
| control-plane **요청 단위 로그**에 토큰 부재 | 〃 | 요청 로거(`withLogging`)가 `Debug`로 적고 핸들러가 기본 `Info`라 **세션 수명 동안 한 줄도 나오지 않는다**(CI 실측 — 이 파일의 첫 실행이 그 대조군에 걸렸다). 소유 파일이 사는 것은 **프로세스 시작부터의 전체 로그**이고, 그 로그가 Secret에서 해소한 값(optional `model`)을 실제로 echo한다는 것을 두 번째 대조군으로 둔다. 요청 단위 로그를 켜는 것은 **제품 결정**(로그 수준 또는 `Info` 요청 로그)이라 이 원장의 산출물(e2e 파일 + 등재 문서) 밖이다 |
| 가져온 응답이 세션 버퍼의 **같은 바이트열에 이어 붙음** | `e2e_approval_gate_3_approval_path_test.go` | **공급자 대역이 그 산출물을 만들 수 없다** — 위 (5) 이고 `claude-code-workload.md#시나리오 5`·동결 후 정상 응답 행과 **같은 벽**이다. 도구 결과를 되돌려 보내는 턴은 `content` 가 `tool_result` 뿐이라 대역의 `lastUserText` 가 빈 문자열을 내고, 지시어를 찾지 못한 대역은 **프롬프트와 무관한 상수 한 줄**로 답한다(`deploy/overlays/e2e/e2e-anthropic-fake.yaml` 의 `replyShape`) — 가져온 본문은 모델 응답으로 되돌아오지 않는다. 본문이 버퍼에 닿을 나머지 한 길은 CLI 가 도구 결과를 스크롤백에 렌더링하는 것인데 그것은 이 SUT 가 정하지 않는다. ⚠️ **이 행의 나머지 절반은 2026-09-13 에 소유 파일로 돌아왔다** — 「승인 후 GET 이 정확히 1회」와 「결정 전 무도달」은 `deploy/overlays/e2e/fetch-origin.yaml` 이 서면서 단언이 됐고(원본 자신의 액세스 로그가 방문을 센다), 차단 요인 `FETCH-ORIGIN` 은 그 실물 배포로 나갔다. 여기 남은 것은 **본문의 도달**뿐이고, 그 선행은 upstream 부재가 아니라 **대역의 표현력**이라 원장이 아니라 이 표에 산다. 소유 파일이 사는 것은 호출이 일어났다는 것까지이고, 그 바이트가 어디로 갔는지는 도구 결과 안이다 |
| 동결 전 대화를 참조하는 프롬프트의 **정상 응답**(의미) | `e2e_claude_code_6_archive_freeze_test.go` | 대역이 프롬프트와 무관한 상수 한 줄을 돌려주므로(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`) 「대화가 이어졌다」를 가리키는 문장 자체가 만들어지지 않는다 — `claude-code-workload.md#시나리오 5` 예외와 **같은 벽·같은 해제 조건**(provider opt-in smoke)이다. 소유 파일이 사는 것은 그 의미가 타고 갈 **배선**이고 그쪽은 전부 산다: 워크스페이스 파일 · 출력 scrollback · `--continue` 가 아카이브를 건넜다는 것 |
| 스냅샷 트랜잭션의 durable `preparing` → `committing` 순서 | 〃 | 한 API 호출의 in-flight 위상 둘이라 밖에서 관측하려면 전이와 경쟁해야 한다. `control-plane/internal/service/manager_test.go` 가 저장소와 시계를 주입해 그 순서를 소유한다(`TestSnapshotPersistsPrepareAndCommitBeforeSideEffects` · `TestPreparingSnapshotRecoversAfterControlPlaneRestart` · `TestPreparingRecoveryOwnerClaimFencesExpiredHolderCommit`). 제품 표면이 위상을 노출하게 되면 이 행이 소유 파일로 돌아온다 |
| 서버 body read의 **30초 제한** | `e2e_state_api_5_wire_validation_test.go` | 시나리오 5 기대 결과의 마지막 문장. 관측하려면 본문을 30초에 걸쳐 **느리게** 흘려보내야 하는데, 그것은 요청 하나를 30초 이상 붙잡고 있는 테스트가 되어 이 스위트의 시간 예산(`go test -timeout=30m`에 파드 프로비저닝이 이미 들어 있다)과 맞지 않는다. 소유 파일이 사는 것은 **크기** 축(8 MiB wire·1 MiB prompt)이고, 시간 축은 여기 남는다. 선행은 「느린 업로드를 흉내 내는 하네스」이며 그 자체는 제품 변경이 아니다 — 다음 슬라이스가 이 스위트에 붙이면 그때 소유 파일이 같은 자리에서 산다 |

**동결·복원 두 행은 2026-11-01 에 나갔다.** 이 자리에 있던 두 행(「동결 시 워크로드·헬퍼 파드 동반 회수」·
「복원 시 새 쌍 기동 + 헬퍼 주소 재배선」)은 `approval-gated` 에 아카이브 전략이 없어 `POST /snapshot` 이
503 으로 거부되던 동안의 기록이었다. 이 문단은 그 두 행이 「잊히지 않는다」고 예고했었다 — 소유 파일의
거부 단언이 아카이브 전략 등록과 함께 빨개질 것이라고. 그대로 됐다: AC-F5 아카이브(공유 볼륨 포함,
게이트 `APPROVAL_GATED_ARCHIVE_ENABLED`)가 등록되면서 그 케이스는
`TestApprovalGateHelperPod_FreezeReclaimsBothPodsAndRestoreRewiresAFreshPair` 로 바뀌어 **동결이 두 파드를
모두 회수하고 · 복원이 새 쌍을 세우며 · 워크로드 파드의 `SESSION_MCP_URL` 이 새 헬퍼 IP 를 가리키는 것**을
단언한다. 게이트 off 의 거부 계약은 단위 테스트가 계속 산다 — *2026-11-05 부터 게이트 타입 `minimax-code` 의 `TestMiniMaxCodeSnapshotIsRefusedWithoutItsGate`(`approval-gated` 의 `TestSnapshotIsRefusedForApprovalGated` 는 타입과 함께 제거).*
`idle` 세 행은 여전히 AC-B1 정책이 확정될 때까지 붉힐 것이 없다.

**AC-F6의 다섯 행에는 그런 기한이 없다** — `idle` 쪽과 같은 성격이다. 차단 두 행은 CNI가 바뀌는
순간 관측 가능해지지만 그때 붉어질 단언이 없고(집행되지 않는 정책에 대해 소유 파일이 아무것도
단언하지 않는다), 승인 컨텍스트 행은 AC-F3 슬라이스가 서면 그 파일이 같은 자리에서 산다.
scrollback 행과 요청 로그 행도 마찬가지다 — **비어 있는 표면은 CI를 붉히지 않는다.** 다만 이
둘은 소유 파일이 **대조군으로 붙잡아 두었다**: 표면이 채워지기 시작하면(프롬프트 왕복이 e2e에
들어오거나 로그 수준이 올라가면) 대조군은 그대로 통과하고 **찾는 쪽이 실제 검사로 바뀐다.**
따라서 이 다섯을 다시 여는 것은 CI가 아니라 **다음 감지**다: AC-F2·AC-F3이 공백에서 빠지는 순간,
그리고 이 타입의 프롬프트 왕복이나 control-plane 로그 수준이 움직이는 순간 이 표를 함께 손봐야 한다.
