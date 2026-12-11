# deploy/overlays/e2e 매니페스트 축 주석 필요성 판정 (2026-12-11)

정의 「판정 슬라이스」가 정한 덩어리 하나를 통째로 가져갔다 — `deploy/overlays/e2e/` 의 L 표면
**13행 417줄**이다. 제거 **33줄** · 유지 **384줄**.

이 덩어리는 **하나의 덩어리가 예산(400줄)을 17줄 넘긴** 경우다 — 「덩어리 하나가 예산을 넘으면 그 덩어리만
가져간다」를 그대로 적용해, 다른 덩어리(`deploy/overlays/preview`·`prod` 2행 7줄)를 더하지 않았다.

이 축은 **kind e2e SUT 의 오버레이 매니페스트**다. MinIO·drop·PocketAide·Anthropic 대역·fetch 원본·
ReadWriteMany 프로비저너처럼 **클러스터 안에 세우는 것들**과, 그 세운 것을 **어떤 주소·이미지· 자격증명으로
연결하는지**를 정하는 자리다. 그래서 이 축의 주석은 대부분 「무엇을 어디서 읽고 누구에게 넘기는가」의 계약
— env 이름의 짝 · OIDC issuer 의 글자 일치 · 인덱스 패치의 좌표 · 개봉 시 동작 — 이라 필요성 시험의 결과가
「유지 + 사유 기록」으로 나온다. 이번 판정에서 걷힌 것은 **정보를 담지 않는 장식(빈 `#` 구분선) 33줄**뿐이다.

- 판정 기준: reconciler 모델 `tbm_session-platform-comment-necessity`의 「필요성 시험」 — 이 주석을 지우면
  이 매니페스트를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을
  치르는가?
- 범위: `deploy/overlays/e2e/` 아래 L 표면 13행(417줄). D·E 표면은 이 축에 없다(파이썬 docstring 없음 ·
  줄 끝 주석 없음 — 블록 스칼라 안의 `server.js` 주석은 YAML 주석이 아니라 표면 밖이다).
- 좌표: 줄 번호를 쓰지 않는다(R6) — 자리 이름은 파일 경로와 YAML 키·필드 이름으로 가리킨다.

## 걷은 것 — 33줄

| 자리 | 유형 | 판정 |
| --- | --- | --- |
| `deploy/overlays/e2e/checkpoint-s3.yaml` — 빈 `#` 구분선 1줄 | 장식·구분선 | 정보를 담지 않는다 — 앞뒤 문단이 이어지는 자리 구분은 읽는 사람이 파일의 구조로 알 수 있다. |
| `deploy/overlays/e2e/codex-config.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/e2e-anthropic-fake.yaml` — 빈 `#` 구분선 8줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/e2e-drop.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/e2e-pocket-aide.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/fetch-origin.yaml` — 빈 `#` 구분선 4줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/kind-config.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/kustomization.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/minimax-code.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/minio.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/overlays/e2e/shared-volume-provisioner.yaml` — 빈 `#` 구분선 4줄 | 장식·구분선 | 위와 같다. |

## 유지 — 384줄 (묶음마다 필요 사유 한 문장)

### `deploy/overlays/e2e/checkpoint-s3.yaml` (13줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e 전용 ConfigMap · 운영의 AWS 대신 클러스터 안 MinIO 를 본다 · 아카이브 왕복이 클라우드 계정 없이 실제 S3 코드 경로를 탄다 | 이 ConfigMap 이 어느 워크로드의 아카이브 저장소용인지와 「클라우드 계정 없이 S3 왕복을 검증한다」는 목적은 파일 이름만으로는 드러나지 않는다. |
| `role-arn` 이 일부러 빈 이유 — role 이 없으면 스토어가 환경 자격증명을 직접 쓰고 그것이 아래 Secret 의 정적 키다 · 운영은 실제 role ARN 을 둔다(external-secrets 가 렌더링 · 자격증명 Secret 없음 · 이 오버레이는 거기 쓰이지 않는다) | role 을 비운 채 두는 것이 **프로덕션과 다른 경로**를 만든다는 사실과, 운영이 그 자리를 대신 채우는 주체가 다른 레포에 있다는 사실이 없다면 그대로 운영용으로 읽힌다. |
| 아래 자격증명이 「버리는 값」이라는 이유 — 이 SUT 에 맡을 role 이 없기 때문에 존재한다 | 정적 키가 실 자격증명처럼 보일 때 무엇을 신뢰해야 하는지가 매니페스트 안에서 정해지지 않는다. |

### `deploy/overlays/e2e/claude-code.yaml` (27줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e 전용 · 운영과 같이 설정/자격증명을 둘로 나눈다 · `claude-code-config` ConfigMap 과 아래 `claude-code-credentials` Secret · 이 값들이 credential-proxy 의 base-url/auth-token 참조를 풀어 준다 | 키 이름과 credential-proxy 가 참조하는 env 이름의 짝이 이 파일 안에 있고, 둘을 같은 운영 방식으로 나눠야 하는 이유도 여기만 있다. |
| `k3s-mcp-token` 이 없다는 사실 — codex 와 마찬가지로 없고, 그래서 세션 파드의 k3s-mcp-proxy 사이드카는 **설정되지 않은 채** 뜨고 세션은 K3s MCP 도구·마켓플레이스 플러그인 없이 돈다 | 토큰이 없다는 사실이 **부재가 아니라 결과**(세션이 어떤 능력을 갖게 되는가)로 남아 있어야 e2e 가 무엇을 안 하는지 알 수 있다. |
| 도구를 돌리는 컨테이너는 공급자 자격증명을 받지 않고, hermetic 테스트는 어떤 자리표시자도 외부 API 로 보내지 않는다 | 「자격증명이 어디까지 들어가는가」의 경계가 매니페스트에 없으면 credential-proxy 계약이 검증되지 않는다(AC-E6). |
| 선택적 model 값이 플랫폼 기본 세션의 도구 컨테이너와 UI 표시용 control plane 양쪽에 투영될 수 있고, 선택적 models 카탈로그도 거기 노출된다 | 같은 키가 어디에 투영되는지(어느 컨테이너 · 어느 평면)가 manifest 값으로는 드러나지 않는다. |
| `base-url` — 클러스터 안의 대역(`e2e-anthropic-fake.yaml`) · 승인된 mock 예외 CLAUDE-PROVIDER | 대역이 실 provider 를 대신하는 자리라는 사실과 그것이 **허용목록에 등재된 치환**이라는 사실이 매니페스트에 없으면, 누군가 실 주소를 물어본다. |
| 옛 값(라우팅 불가능한 loopback)을 여기 반복하지 않는 이유 — 검사기의 R10 이 막힌 줄의 리터럴을 이 파일의 본문과 대조하므로, 주석에 역사를 남겨 두면 이미 옮겨 간 설정을 가리키는 줄이 통과할 수 있다 | 이 파일의 **값이 아니라 본문**이 검사 대상이라는 사실과, 주석에 옛 리터럴을 남기는 것이 검사를 통과시키는 지름길이 된다는 사실은 코드에 없다. |
| `ca-cert` — 대역 인증서의 발급자 · credential proxy 가 시스템 루트를 **대신하지 않고 더한다** · 프록시가 알지 못하는 https 끝점에 닿는다 · 운영은 이 키가 없어 시스템 풀 그대로다 | 프록시가 인증서를 처리하는 방식(추가인지 교체인지)이 여기서만 말해지고, 운영과 다른 동작이라는 사실이 매니페스트에 없다. |

### `deploy/overlays/e2e/codex-config.yaml` (17줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind SUT 의 codex ConfigMap · 키는 매니저 쌍의 opt-in(AC-N11) 하나뿐 · 운영의 `codex-config` 도 base 에 없고(base 의 것은 example-only) 이 파일이 없으면 키가 그냥 없어서 모든 codex-manager 파드가 단일 레인으로 돈다 | 「이 키가 없으면 무엇이 달라지는가」가 manifest 값으로는 드러나지 않고, 그 결과로 `agent-auth-pool.md#시나리오 9` 가 실행할 SUT 가 사라졌다. |
| 일부러 그 키 하나만 둔 이유 — `model`·`models`·`reasoning-effort`·`k3s-mcp-url`·`plugin-marketplace-url`·`manager-work-db-raw-sql` 은 모두 `optional: true` 로 읽히므로 빠져 있으면 다른 codex e2e 가 이전과 정확히 같은 것을 본다 | **다른 e2e 가 보아온 것이 그대로여야 한다**는 것이 판단 기준이 되는 자리이며, 그 판단은 파일 어디에도 없다. |
| 사본만 남는 결과 — 모델은 플랜 자체의 기본값, 추론 수준 덮어쓰기 없음, 사이드카는 raw SQL 없이 레코드만 내놓는다 | 각 키를 뺀 결과가 여기 적혀 있지 않으면, 뺀 것이 무해한지 읽는 사람이 판단할 수 없다. |
| 쌍을 세션 단위가 아니라 SUT 전체로 켜는 이유 — 제품 쪽도 배포 결정이며(대화는 자기 둘째 레인을 요구할 수 없다) 세션 단위 스위치의 자리가 없다 | 「왜 세션 옵션이 없는가」에 대한 답이 매니페스트에 없다. |
| 쌍이 컨테이너·포트·Service·NetworkPolicy 를 늘리지 않고 부모 레인이 에이전트의 경로를 그대로 쓴다 | 쌍을 켰을 때 늘어나는 표면이 없다(그리고 정책 토폴로지가 그대로라는 사실)가 다른 코x 세션이 받는 영향을 결정한다. |

### `deploy/overlays/e2e/e2e-anthropic-fake.yaml` (50줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e 전용 · 클러스터 안 Anthropic 제공자 끝점 대역 | 이 Secret 이 무엇의 대역인지가 이름만으로는 드러나지 않는다. |
| `mock-exception: CLAUDE-PROVIDER` — 실 provider 는 클러스터 안에 실물을 세울 수 없다 · MinIO 를 EXT 에서 뺀 근거(배포 가능한 실물 구현)가 여기엔 해당하지 않는다 · 구현이 공개돼 있지 않고 모델 가중치가 그 서비스의 본체다 · 등재: `docs/test/e2e.md` | 치환이 **왜 필요한지**와 **허용목록 어디에 있는지**가 매니페스트에 없으면, 치환을 늘리는 판단의 근거가 사라진다. |
| 무엇을 대신하고 무엇을 대신하지 **않는지** — 대신하는 것은 **응답을 만드는 주체** 하나뿐 · 자격 증명 격리(AC-E6) 왕복은 전부 실물(헤더 허용목록 · 플랫폼 토큰 주입 · TLS 검증) · 대역이 bearer 를 틀리면 401 이므로 주입이 실제로 일어났는지가 대역 쪽에서 확인된다 | 이 대역이 **얼마나 믿을 수 있는지**의 경계가 매니페스트에 없으면, 통과한 e2e 가 무엇을 증명한 것으로 잘못 읽힌다. |
| 대신하지 **않는** 것 — 실 provider 의 오류·토큰 회계 계약과 응답의 **의미** · 기본 응답은 결정적 상수 · 실 Claude CLI 의 프롬프트 루프가 이 표면에서 만족되는지는 배선이 단언하지 않는다 | 이 대역이 검증하지 **못하는** 것이 명시돼야 다른 검증으로 메워야 할 빈틈이 보인다. |
| 응답 **형태**는 프롬프트가 고른다 — `e2e-reply:<label>:<runes>:<deltas>[:<delayMs>]` 지시자가 있으면 label 을 앞에 단 다중바이트 본문을 `deltas` 개의 델타로 나눠 내고, 없으면 `REPLY` 상수 경로 · 지시자를 쓰지 않는 호출자에게는 이 배선이 부모와 구별되지 않는다 | 응답 모양을 **호출 프롬프트가 정한다**는 계약이 매니페스트에 없으면, 테스트가 무엇을 기대해야 하는지 알 수 없다. |
| 상수 하나만 낼 수 있었을 때 등재 행이 잔여로 적어 둔 둘 중 「한 invocation 이 내는 델타가 1 개」인 쪽이 이것으로 풀린다(응답이 프롬프트의 의미를 반영하지 않는다는 쪽은 그대로 남는다) | 이 대역이 **무엇을 해결했는지와 무엇을 해결하지 못했는지**가 남지 않으면, 같은 문제를 두 번 다시 잡게 된다. |
| 지시자를 프롬프트로 나르는 이유 — 테스트에서 이 대역까지 닿는 유일한 채널이고 그래서 새 env 도 새 엔드포인트도 늘지 않는다 | 지시자 채널의 **선택 이유**와 부수 효과(새 설정 표면 없음)가 매니페스트에 없다. |
| 도구 호출도 같은 채널 — `e2e-tool:<도구명>:<JSON 입력>` 이 있으면 text 대신 `tool_use` content block 하나와 `stop_reason: tool_use` · 그 전까지 대역이 낼 수 있는 content 가 text 한 블록뿐이라 **모델이 도구를 부르는 갈래가 이 표면에서 시작되지 않았고**, 승인 왕복이 게이트웨이 대역과 제품 경로가 전 구간 실재하는데도 진입 자체가 불가능했다 | 이 채널이 **없으면 무엇이 못 도는지**가 코드에 없고, 지금은 왜 이 배선이 필요했는지를 알 수 없다. |
| 도구명과 입력을 **축자**로 나르기 때문에 대역은 세션이 어떤 MCP 도구를 등록했는지 몰라도 된다 — 그 목록은 `data-plane/cmd/agent/session_mcp_tools.go` 에 있고, 여기 이름 표를 두면 제품이 움직일 때마다 대역이 따라가야 한다 | 대역이 제품의 도구 목록에 묶여 있지 않아야 한다는 **설계 제약**이 매니페스트에 없으면, 나중에 이름 표가 추가된다. |
| 도구 결과를 되돌려 보내는 턴은 `content` 가 `tool_result` 뿐이라 `lastUserText()` 가 빈 문자열을 돌려줘서 지시자 없는 호출로 떨어지고, 상수 응답 + `end_turn` 으로 턴이 닫힌다 | 턴이 **어떻게 끝나는지**(루프를 끝내려고 새 상태를 들이지 않는다)가 매니페스트에 없다. |
| 넷째 칸 `delayMs` 는 **응답이 걸리는 시간**을 고르는 선택 · 크기로는 시간을 살 수 없다는 것이 측정으로 확인돼서 들였다(최대 응답 200000 룬 = 600013 바이트 · 64 델타 를 지시하고도 첫 invocation 이 둘째 write 의 왕복 안에서 이미 끝나 있는 것을 배포 SUT 에서 관측 · 버퍼 600148 바이트 = 두 응답 모두 완료) | 크기로는 살 수 없는 시간을 **어떻게 살 수 있는지**와, 그 판단을 내린 측정값이 없다면 이 필드가 왜 있는지 알 수 없다. |
| 그 시나리오의 전제가 「첫 실행이 끝나기 전에 둘째 write」이므로 겹칠 창을 만들 수단이 없으면 저작해도 그 전제를 살 수 없다 · 델타 사이에만 쉬므로 프레임의 모양은 바뀌지 않는다 | `delayMs` 가 **무엇의 전제를 살는지**가 매니페스트에 없다. |
| test-only 라는 말이 붙는 것은 이 대역 자체다 — `minio.yaml` 과 달리 프로덕션과 같은 코드 경로가 도는 실물이 아니다 | 이 축에서 **실물과 대역의 경계**가 어느 파일인지 매니페스트 단위로 드러나야 한다. |
| 왜 HTTPS 인가 — 선택이 아니다 · credential-proxy 는 upstream 스킴을 https 로 강제한다(`parseCredentialProxyUpstream`) · 그래서 대역은 사설 CA 로 서명한 인증서로 TLS 를 종단하고 그 CA 를 플랫폼 ConfigMap 의 optional `ca-cert` 키로 **프록시 컨테이너에만** 넘긴다 · 프로덕션 base 는 그 키가 없어 시스템 풀 그대로다 | 대역의 끝점 스킴이 **강제되는 것**과 그 사슬(프록시 → 사설 CA → 선택적 키)이 매니페스트에 없다면, TLS 를 끄면 되는가 의문이 남는다. |
| 아래 키 자료는 이 레포 전용 일회용이다 — 실 자격증명이 아니고 실 호스트를 위한 것도 아니며(SAN 은 인클러스터 이름과 loopback 뿐) 외부에서 신뢰되지 않는다 | 이 Secret 이 **무엇에 쓸 수 없는지**가 매니페스트에 없다. |

### `deploy/overlays/e2e/e2e-drop.yaml` (16줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e · 실물 drop(`dlddu/drop`) · 세션 MCP 의 `drop_upload`·`drop_download` 가 닿는 파일 전달 서비스 | 이 Deployment 가 **어느 기능 경로의 실물**인지가 이름만으로는 드러나지 않는다. |
| 대역이 아니다 — 서버는 운영과 같은 코드(DROP_SHA 커밋)이고 서비스 어카운트 교환도 실물이다(헬퍼 파드의 세션 MCP 가 projected 토큰(audience drop)을 보내면 drop 이 자기 SA 로 이 클러스터의 apiserver 에 TokenReview 를 걸어 확인하고 `SA_ALLOW` 에 있는 계정에만 단기 키를 내준다) | 「이것이 실물이다」는 사실이 매니페스트에 없으면, 치환 목록에 올릴지 말지(허용목록 정책) 판단할 수 없다. |
| 그래서 충실도 허용목록(`docs/test/e2e.md`)에 등재할 치환이 없다 — MinIO·fetch-origin 과 같은 자리다 | 허용목록에 **없다는 사실**과 그 근거가 매니페스트 안에서 확인되어야 한다. |
| 운영과 다른 것 셋은 모두 배포 지형의 차다 — 주소(운영은 ExternalName → Traefik → Sablier 를 지나 깨우기 대기가 필요하지만 여기는 Service 하나로 곧장 닿고, 깨우기 지연(307·블로킹)은 단위 테스트가 대신 본다) · 이미지(발행 이미지 `ghcr.io/dlddu/drop:<sha>` 는 arm64 하나뿐이라 amd64 머신(로컬)에서 돌지 않으므로 `scripts/e2e/up.sh` 가 같은 DROP_SHA 커밋을 소스에서 빌드해 `drop:e2e` 로 싣는다) · 저장소(PVC 대신 emptyDir — 보관 기간·용량 상한은 drop 자신의 e2e 몫) | 운영과 이 SUT 의 **차이가 왜 무해한지**가 코드에 없고, 이미지 아키텍처 문제는 읽는 사람이 이미지 태그만 보고는 알아낼 수 없다. |
| `SA_ALLOW` 는 이 SUT 의 네임스페이스(default)의 session-mcp 다 — 운영은 session-platform/session-mcp, 프리뷰 네임스페이스는 일부러 넣지 않는다(403 — 닫힌 쪽으로 실패) | **어느 계정에 키가 나가는지**가 manifest 값으로는 드러나지 않는다. |
| TokenReview 를 부를 권한은 클러스터 범위라 drop 의 base 에 없고 운영은 flux-cd-apps 가 붙인다 | 이 권한이 **다른 레포에서 온다**는 사실이 없으면, 여기서 빠진 권한을 이 레포의 문제로 오해한다. |
| 패커(`scripts/e2e/pocket-aide.Dockerfile`)에는 ENTRYPOINT 가 없다 | `command` 를 지정해야 하는 이유가 이미지 이름으로는 드러나지 않는다. |

### `deploy/overlays/e2e/e2e-pocket-aide.yaml` (28줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e · 실 승인 게이트웨이 PocketAide(`dlddu/pocket-aide`)와 그 IdP | 이 오버레이가 **승인 게이트웨이 실물**이라는 사실이 이름만으로는 드러나지 않는다. |
| 승인 게이트 상대는 대역이 아니라 실물이다 — 헬퍼 파드의 MCP 컨테이너가 프로덕션 코드 그대로 서비스 어카운트 토큰으로 승인 요청을 만들고(POST `/api/external/approvals`) PocketAide 가 그 토큰을 TokenReview 로 검증해 등록된 호출자로 매핑한다 · 결정을 내리는 사람 자리도 앱이 쓰는 사용자 API(`/api/approvals/{id}/approve`) 그대로다 — e2e 하네스가 그 사용자로 로그인해 누른다 | 「게이트를 어느 주체가 통과시키는지」가 매니페스트에 없으면, 테스트가 실제로 누구의 결정을 거치는지 알 수 없다. |
| 이미지는 발행 이미지가 아니라 `scripts/e2e/up.sh` 가 POCKET_AIDE_SHA 커밋의 `backend/cmd/server` 와 `backend/cmd/oidcmock` 을 빌드한 `pocket-aide:e2e`·`oidc-mock:e2e` 다 — 발행 이미지에는 IdP 가 없어서 서버와 IdP 를 같은 커밋에서 맞추려면 둘 다 소스에서 빌드해야 한다 | **같은 커밋으로 맞춰야 한다**는 제약이 매니페스트에 없다면, 한쪽만 최신으로 올리는 변경이 통과한다. |
| 치환은 IdP 하나다 — oidc-mock 은 test-only IdP 다 · PocketAide 의 실 IdP 는 운영자의 외부 OIDC 공급자(실 계정·브라우저 동의)라 kind 안에서 로그인을 구동할 수 없다 | 치환의 **범위가 어디까지인지**가 매니페스트에 없으면, 치환이 늘어난 것을 unnoticed 하게 된다. |
| `SQS_QUEUE_URL` 을 두지 않으므로 PR 모니터와 APNs 발송은 꺼진 채 뜬다 — 승인 요청 생성 뒤의 푸시는 이 하네스가 보지 않는다 | **하네스가 무엇을 관측하지 않는지**가 매니페스트에 없다면, 푸시를 기대하는 검증이 조용히 통과한다. |
| issuer 는 PocketAide 의 `OIDC_ISSUER` 와 글자까지 같아야 한다 — PocketAide 는 기동할 때 discovery 문서의 issuer 를 대조하고 어긋나면 `log.Fatalf` 로 죽는다 · 서명 키는 프로세스 기동 때마다 새로 만들므로 테스트 도중에 이 Deployment 를 다시 굴리면 그 전 토큰이 모두 무효가 된다 | 두 값을 **글자까지 맞춰야 하는 이유**와 **재시작이 토큰을 무효화한다**는 사실이 매니페스트에 없다. |
| PocketAide 는 호출자 토큰을 TokenReview 로 검증한다 — 이 바인딩이 없으면 외부 호출 전부가 503(「검증 불가」)이고 헬퍼 파드 쪽에서는 거부가 아니라 게이트웨이 오류로 보인다 | 바인딩의 **부재가 어떤 오류로 보이는지**가 매니페스트에 없으면, 오류 표면을 오해한다. |
| `pocket-aide` 레포 `k8s/deployment.yaml` 의 kind 판본 — 복제 1 은 그 파일이 SQLite 단일 쓰기 불변식 때문에 고정해 둔 것이다 · 저장소는 emptyDir 라 SUT 를 올릴 때마다 빈 DB 에서 시작하고 파드가 재시작하면 호출자 등록도 사라진다(하네스가 매 실행 다시 등록한다) | 복제 수가 **데이터베이스 불변식에 묶여 있다**는 사실과 재시작이 무엇을 지우는지가 매니페스트에 없다. |
| 셋 다 위 oidc-mock 의 플래그와 같아야 한다(issuer · audience · client id) | 두 Deployment 의 값이 **짝**이라는 사실이 매니페스트에 없다. |
| audience 는 control plane 이 헬퍼 파드에 projected 토큰을 만들 때 쓰는 값(`client_orchestrator.go` ApprovalGatewayTokenAudience)과 같아야 한다 | 토큰 **audience 가 다른 쪽 코드에서 정해진다**는 사실이 매니페스트에 없다. |
| 프로덕션 주소(`http://pocket-aide.pocket-aide.svc.cluster.local:8080`)와 같은 이름·포트라 control plane 의 `APPROVAL_GATEWAY_URL` 은 base 값을 그대로 쓴다 | base 를 **패치하지 않아도 되는 이유**가 매니페스트에 없다. |

### `deploy/overlays/e2e/e2e-tenancy.yaml` (5줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — `docs/test/multitenancy.md` 의 SUT 설정 · 테넌시는 ServiceAccount 로 식별되므로(AC-K1) 테넌트 셋(그중 `e2e-gamma` 는 `"*"` — 타입 제한 없음)과 어느 테넌트도 주장하지 않는 계정 하나를 실물로 둔다 · e2e 스위트는 이 계정들로 audience `session-platform` 의 projected 토큰을 TokenRequest 로 직접 발급받는다 | 이 파일의 계정들이 **어떤 테스트 시나리오의 입구인지**와 `"*"` 가 무슨 뜻인지가 manifest 값으로는 드러나지 않는다. |
| 토큰 검증(TokenReview)을 부를 권한은 클러스터 범위라 base 에 없고(`deploy/base/rbac.yaml` 머리말) 운영은 flux-cd-apps 가 붙인다 | 이 권한이 **다른 레포에서 온다**는 사실이 없다면, 여기서 빠진 권한을 이 레포의 문제로 오해한다. |

### `deploy/overlays/e2e/fetch-origin.yaml` (22줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e · 승인된 `web_fetch_get` 이 실제로 가져가는 클러스터 안 원본 | 이 Deployment 가 **승인 뒤의 fetch 대상**이라는 사실이 이름만으로는 드러나지 않는다. |
| 이것은 승인된 모킹 예외가 **아니다** — 정의의 EXT 배제 조항이 그대로 걸린다(정적 문서를 내는 평문 http 원본은 클러스터에 실물로 세울 수 있고 세울 수 있으면 EXT 를 쓸 수 없다) · 같은 근거로 `minio.yaml`(S3 의 실물 구현)이 허용목록 밖에 있고 승인 게이트웨이 PocketAide 도 같은 이유로 실물이다 · 반대로 `e2e-anthropic-fake.yaml` 이 등재된 것은 그쪽에는 세울 실물이 아예 없기 때문이다(그 서비스의 본체가 모델이다) | 치환이 **아닌 것**과 그 판단 근거가 매니페스트에 없으면, 허용목록에 잘못 올리거나 빼게 된다. |
| 여기서 대신하는 것은 **아무것도 없다** — 도구는 프로덕션 코드 그대로 `http.DefaultClient` 로 GET 하고 이 원본은 그 GET 을 프로덕션 서버가 하는 일 그대로 받는다 | 「치환이 없다」는 사실이 매니페스트에 없으면, 이 원본이 무엇을 증명하는지 알 수 없다. |
| 왜 평문 http 인가 — MCP 컨테이너의 fetch 는 시스템 루트만 신뢰하는 기본 클라이언트이고 그 컨테이너에는 사설 발급자를 넣을 자리가 없다(credential-proxy 가 optional `ca-cert` 로 하는 일을 여기서는 할 수 없다 — helper pod spec 이 넣는 env 에 CA 자리가 없다) | **https 를 쓸 수 없는 이유**가 코드에 없고, tls 를 켜려는 시도가 이 매니페스트만 보고 나올 수 있다. |
| #129 로 `validateFetchTarget` 이 `http` 와 `https` 를 함께 받게 되면서 그 고리가 끊겼다 — 평문 http 원본에는 **검증할 인증서가 애초에 없다** · 같은 `session-mcp` 컨테이너가 이미 평문 http 인클러스터 주소로 나가고 있다(`$APPROVAL_GATEWAY_URL`) | 평문 http 가 **허용되는 규칙의 근거**와 같은 컨테이너의 기존 평문 http 사용 사례가 매니페스트에 없다. |
| 호출 관찰도 치환을 들이지 않는다 — **원본 자신의 액세스 로그**가 그 GET 을 센다 · `/access-log` 는 그 로그를 JSON 으로 읽는 창구일 뿐이고 자기 자신과 `/healthz` 는 기록하지 않는다 · 그래야 「결정 전 무도달」이 글자 그대로 0건이 된다 | 「무도달」을 **어떻게 세는지**가 매니페스트에 없다면, 그 수치를 어떻게 해석할지 알 수 없다. |
| data-plane 이미지가 Node 22 런타임을 싣고 kind 에 이미 로드돼 있어 추가 빌드·풀이 없다 | **추가 빌드가 없는 이유**(이미 로드된 이미지 재사용)가 매니페스트에 없다. |
| 복제 1 은 의도다 — 액세스 로그가 이 프로세스 안에 있으므로 복제가 늘면 로그가 갈라지고 「정확히 한 번」이 Service 가 어느 파드를 고른지에 달린다 | 로그가 **단일 프로세스에 묶여 있다**는 사실과 그 결과(정확히 한 번의 보장)가 매니페스트에 없다. |

### `deploy/overlays/e2e/kind-config.yaml` (16줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 로컬/CI 통합의 happy path 용 kind 클러스터 · `kind create cluster --config deploy/overlays/e2e/kind-config.yaml` | 이 파일이 **kind CLI 설정**이고 클러스터를 만드는 명령이 무엇인지가 파일 내용으로 알 수 없다. |
| SUT 도달성 — `deploy/overlays/e2e/` 오버레이가 control-plane Service 를 NodePort 30080 으로 패치하고(아래 `deploy/overlays/e2e/kustomization.yaml`) extraPortMapping 이 호스트 :8080 → 노드 :30080 으로 넘겨서 e2e 스위트가 백그라운드 포트포워드 없이 `http://localhost:8080` 으로 SUT 에 닿는다 · NodePort 는 오버레이에만 있고 프로덕션 base(`deploy/base/`)는 ClusterIP Service 를 유지한다 | **SUT 에 닿는 주소가 어떻게 만들어지는지**(오버레이 패치 + 포트 매핑의 짝)가 매니페스트에 없고, 호스트 포트만 보면 어디로 갈지 알 수 없다. |
| NOTE(AC-F5) — 두 노드가 **같은** 호스트 디렉터리를 `/var/session-shared` 에 bind-mount 한다 · `deploy/overlays/e2e/shared-volume-provisioner.yaml` 가 그 디렉터리 위에서 sharedFileSystemPath 모드 로컬 경로 프로비저너를 돌리는데, 이 클러스터가 ReadWriteMany 를 내주는 방식이 바로 그것이다(이 모드가 ReadWriteOnce 전용 검사를 건너뛰고 노드 어피니티 없는 PersistentVolume 을 발급하며, 모든 노드에 같은 마운트가 있다는 전제가 곧 그 근거다) · 기본 `standard` 클래스는 그 자리에 설 수 없다(노드 로컬이라 ReadWriteMany 클레임을 아예 거절하고, 클레임이 Pending 이며 게이트된 세션이 프로비저닝을 끝내지 못한다) | 이 클러스터가 **무엇을 제공하는지**와 기본 클래스가 왜 그 자리에 설 수 없는지가 매니페스트에 없다. |

### `deploy/overlays/e2e/kustomization.yaml` (108줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind 기반 e2e SUT 오버레이 · 프로덕션 base(`../../base`) 를 재사용하고 kind 만의 차이만 적용한다 | 이 오버레이가 **base 위의 차이만** 얹는다는 사실이 없으면, 이 파일을 전체 배포로 오해한다. |
| 차이 셋 — 로컬에서 빌드한 control-plane 이미지(`kind load` 로 싣고 레지스트리에서 당기지 않는다) · e2e 스위트가 호스트 :8080 으로 SUT 에 닿게 하는 NodePort Service(kind extraPortMapping 경유) · control-plane 복제 2 — e2e 스위트가 ConfigMap/Lease 스토어를 통한 **복제 간 상태 공유**를 검증한다(AC-C1) · 프로덕션 base 는 복제 1 을 유지하며 프로덕션 확장은 별도의 운영 결정이다 | 이 오버레이가 **무엇을 바꾸는지**가 매니페스트에 없고, 특히 복제 2 가 테스트 목적인데 운영 결정을 따라가는 것으로 읽힌다. |
| `kind-config.yaml` 는 kind CLI 설정(쿠버네티스 리소스가 아님)이라 이 kustomization 에 일부러 넣지 않는다 | 이 파일이 리소스로 배포되지 않는다는 사실이 매니페스트에 없다. |
| `checkpoint-s3` ConfigMap — control plane 이 요구하는 그것을 아래 클러스터 안 MinIO 로 향하게 하고 MinIO 루트 자격증명 Secret 도 함께 둔다(프로덕션은 base + external-secrets 를 쓰고 자격증명이 없다) | 이 오버레이가 **운영과 다른 자격증명 경로**를 쓴다는 사실이 매니페스트에 없다. |
| 버릴 claude-code 설정(ConfigMap)과 자격증명(Secret) — 로컬 e2e 에서 claude-code 파드를 만들기 위한 것 | 이 리소스의 존재 이유가 파일 이름으로는 드러나지 않는다. |
| minimax-code 도 같다 — 승인 게이트의 e2e 가 돌아가는 타입이고 그 제공자 프록시가 같은 클러스터 안 대역에 닿는다 | 두 타입의 관계(같은 대역 공유)가 매니페스트에 없다. |
| codex 전용 ConfigMap — 매니저 쌍의 opt-in 만 담고 그 덕분에 SUT 가 실제로 쌍이 된 매니저 파드를 세운다(AC-N11) · 다른 키가 없는 이유는 그 파일 머리말 참고 | 이 ConfigMap 이 **왜 그렇게 얇은지**를 매니페스트가 대신 말해 준다. |
| 워크로드 아카이브용 S3 호환 백엔드 — 왕복이 클라우드 계정 없이 실제 S3 코드 경로를 탄다 | 아카이브 왕복이 **실 경로**를 타는지 매니페스트에 없다. |
| claude-code 세션이 뜬 **뒤에** 닿는 제공자 끝점 — 없으면 세션 파드는 서지만 모든 프롬프트가 라우팅 불가능한 base-url 에서 죽고, 그래서 AC-E2~E6 에 e2e 가 아예 없었다 · 승인된 mock 예외(CLAUDE-PROVIDER, EXT) — MinIO 와 달리 배포할 실 구현이 없다(그 서비스가 곧 모델이다) | 이 자리의 **부재가 무엇을 막는지**가 매니페스트에 없다. |
| 게이트된 세션의 헬퍼 파드가 모든 외부 도구 호출 전에 묻는 승인 게이트웨이(`docs/prd/approval-gate.md` AC-F3) — 실 PocketAide 서버를 `scripts/e2e/up.sh` 가 소스에서 빌드하고 프로덕션과 같은 클러스터 안 주소에 두어 base 의 `APPROVAL_GATEWAY_URL` 을 패치하지 않아도 되게 한다 · stand-in 인 것은 IdP 뿐(POCKET-AIDE-IDP, EXT) | **주소를 같게 두는 이유**와 stand-in 의 범위가 매니페스트에 없다. |
| 승인된 `web_fetch_get` 이 실제로 가져가는 원본 — mock 예외가 아니다(정적 문서를 평문 HTTP 로 실물로 세울 수 있으면 정의의 EXT 조항상 EXT 를 쓸 수 없다 — MinIO 와 마켓플레이스 원격이 허용목록 밖에 있는 것과 같은 이유) · 없으면 승인 경로는 게이트까지만 관측될 수 있었다(대상 URL 이 이 클러스터에 없는 호스트를 가리켰으므로) | 이 리소스의 **존재 이유가 승인 경로의 관측 한계**라는 사실이 매니페스트에 없다. |
| 세션 MCP 의 `drop_upload`/`drop_download` 가 닿는 파일 공유 서비스 — 실 drop 서버를 소스에서 빌드하고 실제 ServiceAccount 교환(TokenReview)도 그대로 · 안에서 치환된 것이 없어 MinIO 처럼 허용목록 밖에 있다 | 「치환이 없다」는 사실과 그 근거가 매니페스트에 없다. |
| `docs/test/multitenancy.md` 의 테넌트 — 테넌트 ServiceAccount 둘, 어느 테넌트도 주장하지 않는 ServiceAccount 하나, base 가 `SESSION_PLATFORM_TENANTS` 로 투영하는 테넌트 ConfigMap, 그리고 프로덕션이 flux-cd-apps 에 두는 TokenReview 권한 · 치환된 것은 없으며 e2e 스위트가 이 계정들로 진짜 projected 토큰을 발급한다 | 이 리소스들이 **어떤 테스트를 위한 것인지**가 매니페스트에 없다. |
| AC-F5 의 세션 공유 볼륨이 프로비저닝될 ReadWriteMany 클래스 — kind 의 기본 클래스는 노드 로컬이라 ReadWriteMany 클레임을 거절하므로 이것이 없으면 볼륨이 아예 서지 못한다 | 이 클래스가 **왜 필요한지**가 매니페스트에 없다. |
| 프로덕션 ClusterRoleBinding 은 session-platform 네임스페이스를 가리키지만 이 오버레이는 같은 data-plane ServiceAccount 를 `default` 에 배포한다 | 네임스페이스가 **다른 이유**가 매니페스트에 없다. |
| 이미지는 kind 에 로드돼 있으므로 레지스트리에 손대지 않는다 · 복제 2 로 e2e 스위트가 공유 ConfigMap/Lease 스토어에 대한 복제 간 원자성(AC-C1)을 몰고 · `DATA_PLANE_IMAGE` 은 `scripts/e2e/up.sh` 가 kind 에 싣는 로컬 빌드 에이전트 이미지를 가리킨다(base 는 ghr 에 발행된 태그를 참조한다) | 이미지를 **어디서 오는지**가 매니페스트에 없다. |
| env 인덱스 지도 — env/1 은 `DATA_PLANE_IMAGE`, env/2 는 `SHELL_ARCHIVE_ENABLED`, env/3 은 `DATA_PLANE_CLAUDE_CODE_IMAGE`, env/12 는 `DATA_PLANE_MINIMAX_CODE_IMAGE`, env/14 는 `MINIMAX_CODE_ARCHIVE_ENABLED`, env/16 은 `DROP_URL`, env/17 은 `DATA_PLANE_CODEX_IMAGE`, env/22 는 `DATA_PLANE_CODEX_TASK_IMAGE`, env/26 은 `CODEX_TASK_AUTH_SLOTS`, env/27 은 `CLAUDE_CODE_AUTH_MODE`, env/28 은 `CODEX_TASK_AUTH_STORAGE_CLASS`, env/31 은 `CODEX_CHAT_AUTH_SLOTS`, env/32 는 `CODEX_CHAT_AUTH_STORAGE_CLASS` · env/3 이후의 각 replace 앞에는 항목 이름의 `test` 가 붙으므로 base 가 순서를 바꿔도 빌드가 실패하고 다른 변수를 조용히 뒤집지 않는다 | 이 **인덱스 패치가 깨지는 방식**(이름이 아니라 순서로 묶여 있다는 사실)이 매니페스트에 없다. |
| 셸·minimax-code 아카이브 게이트를 여기서 ON 으로 고정한다(base 도 켜 두지만 고정하면 base 가 뒤집혀도 e2e 가 실 경로에 머문다) — 그래서 AC-D4 셸 왕복이 자동 단언으로 돌고( `e2e_d4_process_tree_test.go`) 게이트된(minimax-code) 세션이 프로덕션과 같은 에이전트 아카이브 경로로 동결된다 · 제품 스냅샷 트리거가 HTTP 로 닿아야 하고 두 복제가 공유하는 아카이브 저장소가 필요하다(`CHECKPOINT_S3_ENDPOINT` → 클러스터 안 MinIO, 여기 role 이 없으므로 `checkpoint-s3-credentials` Secret 의 정적 키로 인증) | 게이트를 **ON 으로 두는 이유**와 그것이 매니페스트 바깥(아카이브 저장소·트리거)에 도달한다는 사실이 매니페스트에 없다. |
| minimax-code 도 같은 로컬 빌드 에이전트 이미지다(base 와 같은 관계 유지 — 프로덕션도 claude-code 와 동일 이미지를 가리킨다) · kind 에는 ghcr 태그가 로드돼 있지 않으므로 이 replace 가 없으면 이 타입의 세션만 ImagePullBackOff 로 갈린다 · 승인 게이트 e2e(`docs/prd/approval-gate.md` AC-F2~F6)가 이 타입으로 돈다 | 이 **replace 하나**가 타입 하나만 깨뜨린다는 사실이 매니페스트에 없다. |
| AC-F5 의 파일 교환 볼륨은 클래스 이름으로 켜진다 — ReadWriteMany 를 내주는 클래스가 대상 클러스터의 성질이라 프로덕션 base 는 알 수 없다 · 이 오버레이가 배포하는 클래스를 지정하는 것이 게이트된 세션이 여기서 실제로 클레임을 프로비저닝해 두 파드에 마운트되게 하는 길이다(e2e 스위트가 단언하는 경로) | 볼륨이 **_opt-in 인 이유**와 이 지정이 무엇을 가능하게 하는지가 매니페스트에 없다. |
| 이 SUT 에는 role 이 없어서 스토어가 아래 환경 자격증명을 직접 쓴다(이것은 MinIO 의 루트 사용자이기도 하다) | 자격증명이 **어떤 자격증명인지**가 매니페스트에 없다. |
| drop 의 클러스터 안 주소(`deploy/overlays/e2e/e2e-drop.yaml`) · env/16 이 `DROP_URL` 이고 프로덕션은 ExternalName 과 Traefik 을 지나는데 kind 에는 둘 다 없다 | `DROP_URL` 이 **어떤 값을 가리켜야 하는지**가 매니페스트에 없다. |
| codex 도 같은 로컬 빌드 에이전트 이미지다 · env/17 이 `DATA_PLANE_CODEX_IMAGE` |同上 — 이 replace 가 없으면 codex 세션만 ImagePullBackOff 로 갈린다. |
| codex-task 도 같은 이미지다(AC-M1) · env/22 가 `DATA_PLANE_CODEX_TASK_IMAGE` · 풀 크기는 base 의 2 그대로 — 슬롯 PVC 는 kind 기본 StorageClass(local-path)로 묶인다(AC-N1) | 슬롯 풀의 **크기와 스토리지 클래스**가 프로덕션과 다른 이유가 매니페스트에 없다. |
| codex-task 풀 크기는 운영(base)과 따로 2로 고정한다(AC-N1) — 풀 고갈 시나리오가 슬롯 수만큼 세션 파드를 띄우므로 kind 를 가볍게 둔다 · env/26 이 `CODEX_TASK_AUTH_SLOTS` | 이 값이 **시나리오의 비용 구조**와 묶여 있다는 사실이 매니페스트에 없다. |
| claude-code 는 이 SUT 에서 게이트웨이 모드다(AC-E7) — 기존 claude-code e2e 는 공급자 대역(`deploy/overlays/e2e/e2e-anthropic-fake.yaml`)을 credential-proxy 로 부른다 · 실 구독 로그인은 e2e 밖이다 · env/27 이 `CLAUDE_CODE_AUTH_MODE` | 이 SUT 가 **어떤 인증 모드인지**가 매니페스트에 없다. |
| base 는 운영 클러스터의 efs 를 슬롯 클래스로 고정한다 · kind 에는 efs 가 없으므로 비워 기본 StorageClass(local-path)로 묶는다(AC-N1) · env/28 이 `CODEX_TASK_AUTH_STORAGE_CLASS` | 클래스를 **빈칸으로 두는 이유**가 매니페스트에 없다. |
| codex-manager 슬롯 풀(AC-N6)도 같은 이유로 클래스를 비우고, codex 시나리오가 세션을 차례로 만들고 지우는 동안 반납이 늦어도 막히지 않게 2 슬롯을 둔다 · env/31 이 `CODEX_CHAT_AUTH_SLOTS`, env/32 가 `CODEX_CHAT_AUTH_STORAGE_CLASS` | 슬롯 수와 반납 지연의 **관계**가 매니페스트에 없다. |
| base 의 정적 NetworkPolicy 둘(`deploy/base/network-policy.yaml`)은 프로덕션 경계라 이 SUT 에 맞지 않는다 — 스위트가 traefik 없이 호스트에서 NodePort 로 control plane 에 닿고 셸 세션은 CRIU 체크포인트에 클러스터 안 MinIO 를 쓴다 · kind 의 kindnet 은 NetworkPolicy 를 실제로 강제하므로 남겨 두면 NodePort 헬스 체크가 떨어진다 | 이 NetworkPolicy 를 **지우는 이유**가 매니페스트에 없다. |

### `deploy/overlays/e2e/minimax-code.yaml` (15줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e 전용 minimax-code 설정 · 운영과 같이 나눈다(`deploy/base/minimax-code-*.example.yaml`) — 비자격증명 키는 `minimax-code-config` ConfigMap 에, 자격증명은 `minimax-code-credentials` Secret 에 · minimax-code 는 승인 게이트의 e2e 파일들이 프로비저닝하는 타입이라 그 헬퍼 파드의 제공자 프록시가 이 클러스터 안 제공자에 닿아야 한다 | 키와 env 이름의 짝이 파일 안에 있고, **이 타입의 e2e 가 왜 이 클러스터 안 제공자를 필요로 하는지**가 매니페스트에 없다. |
| 그 제공자는 claude-code 대역(`e2e-anthropic-fake.yaml`, CLAUDE-PROVIDER) — mcode 도 같은 Anthropic Messages API 를 같은 credential proxy 로 말한다 · 그래서 base-url 과 issuer 가 같고 auth-token 은 claude-code 의 것과 같다 — 대역은 그 하나의 Secret 키로 bearer 를 검사한다 | **같은 대역·같은 토큰**을 써야 하는 이유와 대역이 키 하나만 검사한다는 사실이 매니페스트에 없다. |
| k3s-mcp-token 없음 — 없으면 헬퍼 파드의 K3s MCP 프록시가 설정되지 않은 채 뜨고 세션은 K3s MCP 도구 없이 돈다(AC-G5) · 게이트의 e2e 에는 그것이 필요 없다 · 있으면 프록시가 github.com 에서 마켓플레이스를 부트스트랩하는데 이 클러스터는 그곳에 닿지 못한다 | 토큰이 없는 **결과**와 넣었을 때의 **실패 방식**이 매니페스트에 없다. |

### `deploy/overlays/e2e/minio.yaml` (29줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind e2e 전용 · 워크로드 스냅샷 아카이브용 S3 호환 백엔드 | 이 백엔드가 **무엇을 보관하는지**가 이름만으로는 드러나지 않는다. |
| 에이전트 구동 체커포인트는 아카이브를 세션 파드에서 빼내 곧바로 회수하고 복원 파드로 되돌린다 — 그래서 세션 파드보다 오래 사는 저장소이면서 **두 control-plane 복제가 공유**해야 한다(Service 가 스냅샷을 한 복제에, 복원 접근을 다른 복제에 보낼 수 있다) · MinIO 는 그것을 주면서 프로덕션과 **같은** S3 코드 경로(`internal/adapter/checkpointstore`)를 쓰게 한다 | 저장소가 **둘 다 만족해야 하는 조건**(파드보다 오래 산다 · 두 복제가 공유한다)이 매니페스트에 없다. |
| control plane 은 `CHECKPOINT_S3_ENDPOINT` 를 이 Service 로 향하게 하고 실제 S3 로 말한다 | 이 백엔드가 **실 경로**라는 사실이 매니페스트에 없다. |
| 버리는 단일 노드 인스턴스 — emptyDir 저장소(아카이브는 테스트 동안만 살아 있으면 된다)와 오버레이의 `checkpoint-s3-credentials` Secret 에서 온 루트 자격증명 · 프로덕션은 assume-role 과 함께 실제 S3 를 쓴다 | 이 인스턴스가 **운영과 다른 것**이 매니페스트에 없다. |
| 아래 MinIO 이미지는 uid/gid 65532 로 돕고 셸도 coreutils 도 없다 · 파드 전체를 그 신원으로 돌리면 init 컨테이너(mkdir 는 있다)가 서버가 쓸 수 있는 버킷 디렉터리를 만들게 된다 | 이미지의 **신원과 셸 부재**가 그림되지 않으면 init 컨테이너를 둔 이유를 알 수 없다. |
| MinIO 는 필요할 때 버킷을 만들지 않고 데이터 디렉터리 최상위 디렉터리가 곧 버킷이라 서버 전에 만들어 둔다 — 첫 스냅샷과 별도 버킷 생성 Job 을 경합시키지 않게 한다 | 버킷을 **언제** 만들어야 하는지가 매니페스트에 없다. |
| mkdir 가 있는 어떤 이미지로도 되고 data plane 이미지는 `scripts/e2e/up.sh` 가 kind 에 이미 싣고 있어 이것은 아무것도 당기지 않는다 | 이 init 컨테이너가 **풀을 하지 않는 이유**가 매니페스트에 없다. |
| MinIO 는 2025년 10월 커뮤니티 이미지 발행 중단 — `quay.io/minio/minio` 와 `docker.io/minio/minio` 아래 모든 태그가 익명 풀을 거절해 이 Deployment 가 ImagePullBackOff 에 남았다 · Chainguard 가 같은 업스트림 MinIO 서버를 소스에서 다시 빌드한다(같은 CLI · `MINIO_ROOT_*` env · `/minio/health/ready` · 디렉터리가 곧 버킷인 레이아웃) · 멀티 아키텍처이고 익명 풀 속도 제한도 없다 · 무료 티어는 `latest` 만 게시하는데 이 곳도 이전부터 그것을 썼다 | 이 **이미지 선택의 근거**(발행 중단과 그 대체 경로)가 매니페스트에 없으면, 같은 문제를 다시 겪는다. |

### `deploy/overlays/e2e/shared-volume-provisioner.yaml` (38줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — kind SUT 용 ReadWriteMany StorageClass — 그래서 AC-F5 의 세션 공유 볼륨을 가짜 클라이언트에 단언만 하는 것이 아니라 여기서 실제로 쓴다 | 이 StorageClass 가 **어떤 테스트를 위한 것인지**가 매니페스트에 없다. |
| 왜 아예 있는가 — kind 의 내장 `standard` 클래스는 rancher local-path 의 nodePathMap 모드라 무엇을 프로비저닝하기 전에 ReadWriteOnce 가 아닌 접근 모드를 모두 거절한다 · 게이트된 세션의 클레임이 묶이지 않고 파드 쌍이 Pending 에서 나오지 않으며 세션 생성이 끝나지 않는다 — AC-F5 의 첫 시도가 이 잡을 빨갛게 만든 것이 정확히 그것이다 · 클래스를 이름 붙이는 것으로는 부족하고 클러스터가 ReadWriteMany 를 내주는 하나를 갖고 있어야 한다 | 이 프로비저너의 **존재 이유가 관측된 실패**에 묶여 있다는 사실이 매니페스트에 없다. |
| 왜 NFS 스택이 아니라 두 번째 local-path 프로비저너인가 — local-path 의 sharedFileSystemPath 모드는 ReadWriteOnce 전용 검사를 건너뛰고 노드 어피니티 없는 PersistentVolume 을 발급하며, 모든 노드가 그 경로에서 같은 파일시스템을 본다는 전제 위에 선다 · `deploy/overlays/e2e/kind-config.yaml` 가 그 전제를 참으로 만든다(두 노드에 같은 호스트 디렉터리를 bind-mount) · 아래 두 이미지는 이미 kind 노드 이미지에 구워져 있어 아무것도 당기지 않고 특권 NFS 데몬도 필요 없으며 실패 표면을 다섯 개가 아니라 하나(설정)만 늘린다 · MinIO 처럼 대역이 아니라 실제 배포다 | **이 방식이 선택된 이유**(모드 하나 차이와 실패 표면 수)가 매니페스트에 없다. |
| 프로덕션은 건드리지 않는다 — `deploy/base/` 는 클래스를 이름 붙이지 않고 이 파일은 kind 오버레이에만 산다 · ReadWriteMany 를 내주는 클래스는 대상 클러스터의 성질이라 control plane 이 설정으로 받는 이유가 이것이다 | 이 프로비저너가 **운영에 영향이 없는 이유**가 매니페스트에 없다. |
| ConfigMap 과 ServiceAccount 은 일부러 kind 의 자체 프로비저너가 쓰는 이름을 다시 쓴다 — 다른 네임스페이스라 충돌하지 않고, 이름을 재사용하면 아래 배포가 `--configmap-name`·`--service-account-name` 오버라이드가 필요 없다 · ClusterRole 과 그 바인딩은 **이름이 바뀐다** — 클러스터 범위라 충돌할 수 있기 때문이다 | 이름 재사용이 **무엇을 없애는지**와 클러스터 범위 것만 이름을 바꿔야 하는 이유가 매니페스트에 없다. |
| `sharedFileSystemPath` 와 `nodePathMap` 은 서로 배타적이며, **이 키의 존재만으로** 프로비저너가 ReadWriteMany 를 내줄 수 있는 모드에 들어간다 · 그 경로가 두 노드가 함께 갖는 bind-mount 다 | 이 설정 키가 **어떤 모드를 켜는지**가 매니페스트에 없다. |
| 아래 스크립트의 `#!/bin/sh` 두 줄 | 기계가 읽는 주석 — 셸 인터프리터를 지정하는 지시자라 시험 면제다(지우면 스크립트가 실행되지 않는다). |
| kind 노드 이미지에 구워져 있다(kind v0.24.0) — 그래서 `IfNotPresent` 이고 풀하지 않는다 · 두 태그를 `.github/workflows/e2e.yml` 에 고정된 kind 버전과 맞춰라 | 이미지가 **어디서 오는지**와 **버전을 맞춰야 하는 이유**가 매니페스트에 없다. |
| 이름을 다르게 한 것은 이 인스턴스와 kind 자체의 것이 서로의 StorageClass 에 답하지 않게 하려는 것이다 | 이름이 **겹치지 않아야 하는 이유**가 매니페스트에 없다. |
| 기본 클래스로 일부러 두지 않는다 — 이 SUT 의 다른 것은 모두 kind 의 노드 로컬 `standard` 로 충분하고, `SESSION_SHARED_VOLUME_STORAGE_CLASS` 로 이 이름을 요구하는 클레임만 여기로 와야 한다 | 기본 클래스 여부가 **어떤 클레임을 어디로 보내는지**를 결정하는 사실이 매니페스트에 없다. |

## 이 패스가 남기는 것

- 원장 L 표의 이 13행은 판정 칸이 `완료` 가 되고, 각 행의 주석 줄 수와 지문이 이번 판정 뒤의 실측값으로
  갱신된다 — 제거한 줄은 이 패스에서만 세었고, 원장에는 남은 값이 적힌다.
- 이 축의 남은 몫은 없다 — `deploy/overlays/e2e/` 의 L 행 13개가 이 슬라이스로 모두 판정되었다.
  `deploy/overlays/preview`·`prod` 2행(7줄)과 나머지 축은 이 슬라이스의 범위 밖이며, 정의
  「판정 슬라이스」가 정한 400줄 예산이 이 덩어리 하나를 다 썼으므로(417줄) 다음 덩어리는 감지 단계가 잇는다.
