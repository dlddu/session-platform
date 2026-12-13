# 세션·저장 형식·배포 매니페스트 표면 주석 필요성 판정 (2026-12-13)

원장 L 표 **22개 행** — 합계 **270줄** — 에 필요성 시험을 돌렸다. 결과는 **제거 8줄 · 유지 262줄**.

이 슬라이스는 **남아 있던 미점유 풀 전체**다. 같은 모델의 열린 형제 task 35건이 이미 자기 축을 들고
있고(PR #201·272·279·282·283·329·333·335·339·342·344·348·349·350·351·353·355·356·357·358·360·362·365·367·369·371·373·374·376·378·380·387·393·395·396·399),
남은 행은 이 22개가 전부였다 — 그래서 이 패스는 정의의 400줄 슬라이스 예산보다 **아래**에서 끝난다.

이 범위의 주석은 대체로 **운영 계약**을 말한다 — 저장 형식이 왜 움직이면 안 되는지(제약 C2),
배포 매니페스트의 한 줄이 무엇을 허용하고 무엇을 막는지(RBAC·NetworkPolicy), 예시 파일의 키가
어떤 키를 뜻하는지. 그래서 유지가 압도적으로 많았다.

범위(원장 행의 첫 파일 경로 사전순):

- `control-plane/internal/adapter/agent/` — `review_answer_test.go`
- `control-plane/internal/adapter/checkpointstore/` — `stored_format_test.go`
- `control-plane/internal/adapter/configmap/` — `stored_format_test.go` · `writes_only_here_test.go`
- `control-plane/internal/adapter/k8s/` — `workload_pod_profile.go` · `workload_pod_profile_test.go`
- `control-plane/internal/api/` — `session_routes_tenancy_test.go`
- `control-plane/internal/repoaccess/` — `stored_format_test.go`
- `control-plane/internal/session/` — `stored_format_test.go`
- `data-plane/cmd/agent/` — `stored_format_test.go`
- `deploy/base/` — `minimax-code-config-configmap.example.yaml` · `minimax-code-credentials-secret.example.yaml` ·
  `network-policy.yaml` · `rbac.yaml` · `service.yaml` · `session-mcp-serviceaccount.yaml` ·
  `session-platform-tenants-configmap.example.yaml`
- `deploy/overlays/preview/` — `kustomization.yaml`
- `deploy/overlays/prod/` — `kustomization.yaml`
- `web/` — `playwright.config.ts` · `src/screens/RepoAccess.tsx` · `vite.config.ts`

## 걷은 것 — 다섯 자리, 순 제거 8줄

| 자리 | 유형 | 이미 말하는 곳 (좌표) |
| --- | --- | --- |
| `control-plane/internal/adapter/agent/review_answer_test.go` · `TestCreateReviewAnswerUsesTheNewRoute` 머리의 「A pod on the current image takes the answer under its own name.」 (1줄) | PR·커밋 이력 재진술 + 코드와 어긋남 | `agent.HTTPClient.CreateReviewAnswer` 의 호출부 `c.baseURL(ip)+"/work/review-answers"` — 경로는 **파드 이름이 아니라 고정값**이고, 테스트의 단언 `(*hits)[0] != "/work/review-answers"` 가 같은 말을 한다. 「current image」은 #379·#383 의 이름 변경 이력을 가리키는 참조일 뿐이다 |
| `control-plane/internal/adapter/checkpointstore/stored_format_test.go` · `TestStoredObjectKeysAreStable` 안의 「A ref as a session record written on 2026-12-13 carries it.」 (1줄) | 코드(주석) 재진술 | **같은 파일의 머리 주석**(Constraint C2 블록)이 「체크포인트 ref 은 세션 레코드나 매니페스트에 전체 키로 저장된다」 고 이미 말한다. 이 테스트는 날짜를 쓰지 않는 인라인 문자열이라 「2026-12-13」 이 더하는 것도 없다 |
| `control-plane/internal/adapter/k8s/workload_pod_profile.go` · `workloadPodProfile.assemble` 필드 doc (2줄) | 코드 재진술 | `client_orchestrator.go` 의 호출부 `sidecars, volumes = profile.assemble(o, &container, podInputs{…})` — 반환값의 이름(사이드카)과 타입이 이미 말하고, `containers := append([]corev1.Container{container}, sidecars...)` 가 같은 파드 소속을 말한다 |
| `control-plane/internal/adapter/k8s/workload_pod_profile.go` · `workloadPodProfile.helperMarketplaceScratch` 필드 doc (2줄) | 저장소 내 재진술 | 같은 패키지의 `minimax_code.go` — `k3sMCPProxy` doc(「the scratch volume its marketplace clone needs」)·`helperProxyVolumes` doc(「the K3s MCP proxy's marketplace scratch space」), `codex.go` 의 seeder doc(「clones the marketplace for the plugin skills (AC-J5)」) — 이 셋이 이미 말한다 |
| `web/playwright.config.ts` · `retries`/`workers` 위의 「The α SUT is a single in-memory-stub replica; retry flakes on CI, serialize to keep the shared state predictable.」 (2줄) | 코드·문서와 어긋난 낡은 주석 | 같은 파일의 머리 주석(「Playwright drives the *deployed* SUT (kind, deploy/overlays/e2e/)」)과 `Makefile` 의 `e2e-up` 설명(2 replica kind 클러스터)이 이미 말하고, `web/` 안에는 in-memory stub 이 없다. **전제가 거짓이라 그 위의 사유(단일 공유 상태를 순차화)도 성립하지 않는다** |

## 유지 — 필요 사유를 댄 자리

줄 수는 그 자리(묶음)가 차지하던 주석 줄 수다. YAML 파일의 **빈 줄 구분(`#`)은 그 묶음의 뒤쪽 단락에
끼워 세었다** — 구분 줄은 지운 단락의 구조이지 따로 남길 주석이 아니기 때문이다. 합계 262줄.

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `review_answer_test.go` · `reviewAnswerPod` doc | 2 | 이 도우미는 **주어진 경로에만** 응답하므로 옛 경로로 갔으면 잡히지 않고 404 로 떨어진다 — 그래서 아래 단언이 빈 통과가 되지 않는다. 이 제약을 모르면 도우미가 어디에나 응답한다고 착각해 단언을 빈 상태로 만든다 |
| `checkpointstore/stored_format_test.go` · `TestStoredObjectKeysAreStable` 머리 | 4 | 제약 C2 — S3 키 배치는 **옛 이미지가 쓴 키와 새 이미지가 읽는 키가 같은 자리**여야 하고, ref 은 전체 키로·매니페스트 조회는 세션 id 로만 가기 때문에 어느 한쪽도 옮길 수 없다 |
| `configmap/stored_format_test.go` · `TestStoredSessionRecordsStillDecode` 머리 | 5 | 제약 C2 — 저장된 세션 레코드를 **한 번 쓴 뒤 되읽는 왕복으로는 못 잡는다**(옛 형식과의 호환은 왕복 밖이기 때문)라서 fixture 를 두고 검사한다. 「fixture 는 절대 재생성·삭제하지 말 것」 도 이 자리의 계약이다 |
| `configmap/stored_format_test.go` · fixture `session-2026-12-13.json` 옆 「Written by main 83268d2's encodeInto.」 | 1 | 이 fixture 의 바이트를 **어느 인코더가 썼는지** — `encodeInto` 가 바뀌면 fixture 와 현재 인코더가 갈라지므로, 바이트를 다시 만들지 말라는 규칙에 「누가 썼는가」만 더해 둔 것이다 |
| `configmap/stored_format_test.go` · fixture `session-legacy-double-memory.json` 옆 「The same record as an image before MemoryMultiplier wrote it: doubleMemory: true meant tier 2.」 | 2 | 옛 이미지가 `doubleMemory: true` 를 **2등급**으로 읽었다는 것 — 필드 이름만 보면 현재의 배수 의미와 헷갈려, 옛 레코드를 새 등급 규칙으로 읽으면 조용히 값이 달라진다 |
| `configmap/writes_only_here_test.go` · `TestConfigMapWritesStayInStore` 머리 | 5 | 제약 C5 — 세션 레코드는 **이 패키지의 Store 만** 쓴다(CAS·Lease 를 모두 지나야 한다). envtest 는 store 안의 CAS 만 잡으므로 「store 밖에서는 아무것도 안 쓴다」는 다른 축의 검사이고, 그 축을 여는 것이 이 테스트의 몫이다 |
| `workload_pod_profile.go` · `podInputs` doc | 2 | assemble 구현자가 **읽을 수 있는 것이 무엇이고 무엇을 채우는지**(컨테이너를 통째로 갈아끼우지 않는다)를 선언해, 새 구현을 추가할 때 입력 계약을 임의로 넓히지 않게 한다 |
| `workload_pod_profile.go` · `workloadPodProfile` doc | 4 | 타입마다 다른 것은 **`workloadPodProfiles` 한 항목과 그 항목이 가리키는 함수들**뿐이며 이 패키지는 타입을 이름으로 비교하지 않는다 — 새 타입 추가 비용이 여기서 결정된다 |
| `workload_pod_profile.go` · `defaultImage` | 2 | 타입에 이미지가 없으면 **거절하지 않고** 오케스트레이터의 기본 이미지(DATA_PLANE_IMAGE)로 간다(AC-E1) — 코드에는 폴백과 거절이 같아 보이지 않는다 |
| `workload_pod_profile.go` · `hardened` | 3 | 워크로드 컨테이너는 **non-root 셸 유저**로, 권한 상승 없이, 캡빌리티 없이, 런타임 seccomp 프로파일로 뜨고 그 유저의 fsGroup 을 갖는다(제약 C4 (b)) — 보강이 무엇을 뜻하는지 코드로는 안 보인다 |
| `workload_pod_profile.go` · `hasShell` | 4 | 셸 워크로드 파드는 **세션의 쿠버네티스 신원**을 갖되 **텔레메트리 토큰을 환경변수에 받지 않는다**(토큰은 모델이 읽을 것이기 때문 — AC-J6·AC-M1). 그 비대칭 조합은 필드 이름에서 안 나온다 |
| `workload_pod_profile.go` · `authPool` | 2 | 값이 **빈 문자열이면 로그인 풀이 없다**는 뜻이다(AC-M2·AC-N6) — 제로값의 의미를 모르면 「풀이 있다」로 읽고 슬롯 대여 경로가 조용히 빠진다 |
| `workload_pod_profile.go` · `managerWorkDB` | 2 | 슬롯이 **매니저 작업 DB 를 싣고**(k3s-mcp-proxy 사이드카가 서빙) 남은 작업 파드를 회수할 수 있다(AC-N6) — DB 를 어디서 서빙하는지가 다른 파일의 책임이라 이 한 줄이 계약이다 |
| `workload_pod_profile.go` · `codexTaskConfig` | 2 | 이 타입은 **codex-task 자신의** Secret·ConfigMap 을 읽는다(codex-manager 것이 아니라 — AC-M1). 어느 Secret 인지는 다른 파일의 책임이라 여기서 못 박아야 한다 |
| `workload_pod_profile.go` · `helperProxies` | 2 | 헬퍼 파드의 제공자·K3s MCP 프록시이고 **헬퍼 파드가 없는 타입은 nil**(AC-G5·AC-G6) — nil 여부가 호출 경로를 갈라 놓는데 코드에서는 함수 타입일 뿐이다 |
| `workload_pod_profile.go` · `workloadPodProfiles` doc | 4 | 이 표는 **`init` 에서 채운다** — assemble 함수들이 프로필 자신을 읽어 순환이 생기기 때문에 패키지 수준 초기자로는 못 만든다. 이 이유를 모르면 `init` 를 없애고 사이클을 만든다 |
| `workload_pod_profile.go` · `podProfile` doc | 2 | **모르는 타입은 제로 프로필**을 받고, 제로 프로필은 아무것도 조립하지 않고 아무것도 허락하지 않는다 — 없는 타입이 조용히 통로가 되지 않게 하는 경계 |
| `workload_pod_profile_test.go` · `profileFile` | 1 | 이 패키지에서 **워크로드 타입 이름을 쓸 수 있는 파일은 이 하나뿐**이라는 규약 — 테스트가 이 규약을 지킨다. 규약의 예외가 어디인지 모르면 새 파일에서 타입 이름을 쓰게 된다 |
| `workload_pod_profile_test.go` · `TestPodAssemblyDoesNotCompareWorkloadTypes` 머리 | 4 | 제약 C6 — 타입별 차이는 **`workloadPodProfiles` 한 곳에만** 선언되고 나머지는 프로필 필드를 읽는다. 새 타입은 분기 사냥이 아니라 항목 하나다 |
| `workload_pod_profile_test.go` · `TestEveryWorkloadTypeHasAPodProfile` 머리 | 2 | 카탈로그가 아는 모든 타입에 프로필이 있고 **카탈로그가 모르는 타입을 프로필이 지목하지 않는다** — 두 목록이 갈라질 수 없다는 것이 여기서 보장된다 |
| `session_routes_tenancy_test.go` · `sessionRoutePrefix` | 1 | 이 접두사는 **한 세션을 지목하는 라우트의 모양**이라는 뜻이라, 소스 스캔이 어느 라우트를 세션 라우트로 볼지 정한다 |
| `session_routes_tenancy_test.go` · `unguardedSessionRoutes` doc | 2 | `sessionRoute` 밖에서 등록된 세션 라우트는 **각자 가시성을 스스로 확인하는 이유**를 함께 적는다 — 새 라우트를 이 표에 넣을 때 **왜**를 쓰게 한다 |
| `session_routes_tenancy_test.go` · `registeredSessionRoutes` doc | 2 | 이 도우미는 **`sessionRoute` 와 `mux.HandleFunc` 에 넘긴 패턴**을 둘 다 읽는다 — 어느 쪽을 스캔하느냐가 이 테스트의 판정력이다 |
| `session_routes_tenancy_test.go` · `TestSessionRoutesAreRegisteredBehindTheTenantCheck` 머리 | 2 | 제약 C7·AC-K2 — 세션을 지목하는 모든 라우트는 **테넌트 검사 뒤에** 등록되어야 하고, 그래서 새 라우트가 검사를 잊지 못한다 |
| `session_routes_tenancy_test.go` · `TestEverySessionRouteHidesOtherTenantsSessions` 머리 | 4 | 다른 테넌트의 세션은 **없는 세션과 똑같이**(같은 상태 코드·같은 본문) 대답해야 하고, 그것이 요청의 다른 무엇보다 먼저여야 한다(AC-K2). **본문까지 비교해야** 검사를 건너뛴 라우트가 자기 사유의 404 로 정답을 만들 가능성을 잡는다 |
| `repoaccess/stored_format_test.go` · `TestStoredAllowListStillReads` 머리 | 7 | 제약 C2 — 저장된 허용목록은 **마이그레이션 없이 읽혀야 한다**(CREATE TABLE IF NOT EXISTS 라 열을 rename 하면 승인된 저장소가 조용히 사라진다). fixture 는 절대 재생성·삭제하지 말 것 |
| `session/stored_format_test.go` · `TestStoredManifestsStillDecode` 머리 | 5 | 제약 C2 — **옛 이미지가 쓴 매니페스트가 새 이미지에서도 읽혀야** 동결된 세션이 복구된다. fixture 는 절대 재생성·삭제하지 말 것 |
| `session/stored_format_test.go` · fixture `manifest-2026-12-13.json` 옆 「Written by main 83268d2's ManifestFor and PutManifest encoding.」 | 1 | 이 fixture 의 바이트를 **어느 인코딩 경로가 썼는지** — `ManifestFor`·`PutManifest` 가 바뀌면 fixture 와 현재 인코딩이 갈라진다 |
| `session/stored_format_test.go` · fixture `manifest-legacy-double-memory.json` 옆 「The same manifest as an image before MemoryMultiplier wrote it: doubleMemory: true meant tier 2.」 | 2 | 옛 이미지가 `doubleMemory: true` 를 **2등급**으로 읽었다 — 필드 이름만 보면 현재의 배수 의미와 헷갈린다 |
| `session/stored_format_test.go` · `TestArchiveKeyLayoutIsStable` 머리 | 2 | 아카이브 키는 **모든 저장된 체크포인트 ref 와 매니페스트의 일부**라서, 그 키로 동결된 세션은 그 키로 다시 찾아야 한다(제약 C2) — 키가 다른 시스템(세션 레코드와 매니페스트)이 공유한다 |
| `data-plane/cmd/agent/stored_format_test.go` · `TestStoredStateArchivesStillRestore` 머리 | 5 | 제약 C2 — **옛 이미지가 쓴 아카이브가 새 이미지에서도 복구되어야** 동결된 세션이 파일을 그대로 되찾는다. fixture 는 절대 재생성·삭제하지 말 것 |
| `data-plane/cmd/agent/stored_format_test.go` · shell 아카이브 설명 | 2 | 이 fixture 가 **공유 볼륨 없는 셸 상태**(개인 파일·빈 디렉터리·트리 안의 심볼릭 링크)라는 사실 — 복구 검증이 무엇을 담고 있는지 |
| `data-plane/cmd/agent/stored_format_test.go` · 공유 마운트 하위 아카이브 설명 | 2 | **공유 루트가 없던 시절에 쓰인 아카이브도 유효하다**(AC-F5) — 지금의 공유 볼륨 경로가 옛 아카이브를 깨지 않는다는 계약 |
| `data-plane/cmd/agent/stored_format_test.go` · agent 아카이브 설명 | 2 | 이 fixture 가 **작업공간·홈·런타임 상태 파일·세션의 공유 볼륨**을 담는다는 사실 — 복구 검증이 무엇을 담고 있는지 |
| `minimax-code-config-configmap.example.yaml` · 파일 머리 | 7 | 이 ConfigMap 은 **자격증명이 아닌 설정만** 담고 control plane 은 이름을 `MINIMAX_CODE_CONFIG_CONFIGMAP` 으로 정한다 — claude-code 의 ConfigMap 과 **이름이 달라야 한다**(AC-G3). 키 이름은 claude-code-config 와 같다 |
| `minimax-code-config-configmap.example.yaml` · `base-url` 설명 | 4 | `base-url` 은 **헬퍼 파드의 credential-proxy 컨테이너에만** 주입되는 필수 키이고, **계정 발급 지역(origin)마다 키가 호환되지 않는다** — 글로벌 키를 중국 본토 키와 바꿔 넣으면 조용히 거부된다 |
| `minimax-code-config-configmap.example.yaml` · `model` 설명 | 4 | `model` 은 **플랫폼 기본 모델**이고 도구 실행 컨테이너의 `MINIMAX_CODE_MODEL` 로 들어간다 — 비워 두면 데이터 플레인 내장 기본값(MiniMax-M3.1-Flash) 이고, 세션에서 고른 모델이 이긴다 |
| `minimax-code-config-configmap.example.yaml` · `ca-cert` 설명 | 2 | `ca-cert` 는 **사설 게이트웨이에서만** 필요하고 의미는 claude-code 예시와 동일하다 |
| `minimax-code-config-configmap.example.yaml` · EXAMPLE-ONLY·프로비저닝 안내 | 6 | 이 파일은 **예시일 뿐 `kustomization.yaml` 에 없다** — 실제 값은 **밴드에서 프로비저닝한다**(운영은 external-secrets 가 SSM 에서, 그 밖은 직접 생성) |
| `minimax-code-config-configmap.example.yaml` · `kubectl` 예시 | 4 | 그 프로비저닝을 **실제로 어떻게 치는가**의 예시 — 값이 아니라 형태가 필요하므로 여기에 적는다 |
| `minimax-code-credentials-secret.example.yaml` · 파일 머리 | 5 | 이 파일은 **예시이며 실제 자격증명을 커밋하지 않는다**. claude-code-credentials 의 대응물(AC-G3)이고 **자격증명 키만** 담으며 나머지는 `minimax-code-config` ConfigMap 에 있다 |
| `minimax-code-credentials-secret.example.yaml` · `auth-token` 설명 | 3 | `auth-token` 은 **MiniMax Token Plan 구독 키(sk-cp-…) 또는 종량제 API 키**이고 credential proxy 가 `Authorization: Bearer` 로 보낸다 — MiniMax 는 둘 다 받는다 |
| `minimax-code-credentials-secret.example.yaml` · `k3s-mcp-token` 설명 | 4 | `k3s-mcp-token` 은 **헬퍼 파드의 k3s-mcp-proxy 컨테이너만** 읽는다(AC-G5). 이것이 있어야 세션이 K3s MCP 도구를 그 프록시로 쓰고, 없으면 도구 없이 돈다 |
| `minimax-code-credentials-secret.example.yaml` · 토큰 도달 범위 | 5 | `auth-token` 은 **credential-proxy 컨테이너에만**, `k3s-mcp-token` 은 **k3s-mcp-proxy 컨테이너에만** 닿는다(AC-G6). 도구 실행 컨테이너는 헬퍼 파드 URL 과 **비밀 아닌 자리표시자만** 보고 키는 절대 보지 않는다 |
| `minimax-code-credentials-secret.example.yaml` · 프로비저닝·`kubectl` 예시 | 4 | 실제 값은 **밴드에서 프로비저닝한다** — 예시 파일에 값을 넣으면 안 되는 이유와, 그 프로비저닝을 **실제로 어떻게 치는가**의 예시 |
| `minimax-code-credentials-secret.example.yaml` · kustomization 부재 | 4 | 이 파일은 **`deploy/base/kustomization.yaml` 에 의도적으로 없다** — 예시일 뿐 실제 배포에 들어가지 않는다 |
| `network-policy.yaml` · 파일 머리 | 3 | 이 두 개는 **네임스페이스 정적 NetworkPolicy** 이고 세션마다 control plane 이 만드는 AC-F2 정책과 별개로, **세션 수명과 무관하게 항상 서 있는 경계**다 |
| `network-policy.yaml` · `control-plane-ingress` | 5 | control plane API 에는 **인증이 없다**(외부 경계는 인그레스의 Authelia forward-auth) 그래서 클러스터 안에서 Service 로 직접 닿는 호출을 traefik 과 헬퍼 파드로만 좁힌다. 운영의 내부 호출자는 모두 게이트웨이를 거치고 헬퍼 직결은 `REPO_ACCESS_INTERNAL_URL` 미설정 시의 기본 경로다 |
| `network-policy.yaml` · `shell-workload-egress` | 6 | shell 세션은 **사용자 코드를 root 로 돌리는 파드**라 클러스터 내부와 클라우드 메타데이터에 닿지 못하게 한다 — 허용은 kube-dns·API 서버(6443)·사설·링크로컬을 뺀 인터넷뿐이고, traefik 게이트웨이도 파드/노드 IP 로만 닿으므로 **shell → 게이트웨이 → control plane 우회로**도 함께 막는다 |
| `network-policy.yaml` · 집행과 e2e 오버레이 | 5 | 집행은 **CNI 의 몫**이고 운영 k3s 는 내장 kube-router 가 집행한다(노드 자신의 kubelet 프로브는 허용). e2e 오버레이는 둘 다 지운다 — kind 의 kindnet 도 집행하는데 그 SUT 는 호스트에서 NodePort 로 닿고 shell 이 클러스터 안 MinIO 를 쓰지 않는다 |
| `rbac.yaml` · 파일 머리 | 3 | control plane 이 **자기 네임스페이스의 데이터 플레인 파드와 세션 상태를 함께** 관리한다(AC-A1/A2/A3·AC-C1) — 세션마다 파드 하나를 만들고 Ready 까지 get 하고 종료·스냅샷 때 지운다 |
| `rbac.yaml` · 세션 상태 스토어와 Role 범위 | 4 | 세션마다 **ConfigMap 하나(세션 메타데이터)** 와 **Lease 하나(재실 점유 락)** 가 필요하므로 Role 이 configmaps 와 coordination.k8s.io/leases 를 준다. 그리고 **네임스페이스 Role 이지 ClusterRole 이 아니다** — 파드·ConfigMap·Lease 가 모두 control plane 의 네임스페이스에 산다 |
| `rbac.yaml` · Flux 적용 | 4 | 이 파일은 **Flux 가 deployment.yaml 과 함께** 세션 플랫폼 네임스페이스에 적용한다. 네임스페이스는 **의도적으로 비워 둔다** — 대상 네임스페이스가 kustomization 에서 온다 |
| `rbac.yaml` · 스냅샷·복원 RBAC | 3 | 워크로드 스냅샷·복원은 **별도 RBAC 이 필요 없다** — 파드 안에서 에이전트 주도이고 control plane 은 파드의 에이전트와 HTTP로 떠서 파일시스템 아카이브를 체크포인트 저장소로 흘려보낸다 |
| `rbac.yaml` · 파드 규칙 | 1 | 이 규칙은 **세션당 전용 파드 하나**를 위한 것이다(AC-A1/A2/A3) — 어느 리소스 라우트가 이 세션에 붙는지 |
| `rbac.yaml` · ConfigMap 규칙 | 2 | `CompareAndSwapState` 가 이 ConfigMap 을 **낙관적 동시성 아래로** 읽고 갱신한다(AC-C1) — 그래서 update·patch 가 필요하다 |
| `rbac.yaml` · Lease 규칙 | 2 | 세션당 점유 락은 **Lease 하나**이고 스냅샷·복원을 감싸고 **풀려난다**(AC-C1) |
| `rbac.yaml` · NetworkPolicy 규칙 | 6 | 게이트 세션만(AC-F2) 워크로드 파드의 egress 허용목록과 헬퍼 파드의 ingress 제한을 만든다. **update/patch 가 없는 이유**는 세션의 경계가 파드와 함께 **한 번 쓰고 다시 고쳐지지 않으며**, delete 도 없는 이유는 정책이 그 세션의 헬퍼 파드를 **소유 참조로** 물고 있어 파드가 지워지면 Kubernetes 가 회수하기 때문이다 |
| `rbac.yaml` · PVC 규칙 | 4 | 게이트 세션만 **ReadWriteMany 클레임**을 워크로드 파드와 헬퍼 파드의 MCP 컨테이너가 공유한다(AC-F5). create 만 있는 이유는 정책과 같다 — 클레임이 그 세션의 헬퍼 파드를 소유 참조로 물고 있어 파드와 함께 회수된다 |
| `rbac.yaml` · TokenReview 제외 | 7 | 레포 접근(AC-H3)은 TokenReview 가 더 필요해 **클러스터 범위** 권한이다. 이 base 에 **의도적으로 없다** — 바인딩 이름이 클러스터 전역이라서 이 base 의 모든 소비자(운영과 각 PR 프리뷰)가 하나의 오브젝트를 두고 다툴 것이고, `REPO_ACCESS_ENABLED` 로 켜는 배포가 자기 것을 붙인다 |
| `service.yaml` · 파일 머리 | 3 | 이 Service 은 **클러스터 안에서 control plane(API + SPA)을 80번 포트로** 노출하고 외부 트래픽은 flux-cd-apps 의 **Traefik IngressRoute** 가 이 Service 로 보낸다 — 외부 경로가 이 레포 밖에 있는 포인터 |
| `session-mcp-serviceaccount.yaml` · 파일 머리 | 5 | 이것은 **게이트 세션의 헬퍼 파드 신원**(AC-F4)이고 control plane 이 파드에 이 이름을 붙이고 **`pocket-aide` audience 토큰**을 세션 MCP 컨테이너에만 넣는다 — 그 토큰이 PocketAide 의 승인 API(PRD-12)가 이 플랫폼을 호출자로 알아보는 방법이다(AC-F3) |
| `session-mcp-serviceaccount.yaml` · RoleBinding 없음 | 3 | 이 어카운트에는 **RoleBinding 이 하나도 없다** — 헬퍼 파드는 apiserver 를 부르지 않는다. 파드 단위 자동 마운트도 꺼서(automountServiceAccountToken: false) apiserver 용 토큰은 어느 컨테이너에도 생기지 않는다 |
| `session-mcp-serviceaccount.yaml` · PocketAide 등록 | 5 | 게이트가 통과하려면 PocketAide 앱 「승인 게이트 설정」에 **이 서비스 어카운트를 호출자로 등록해야 한다**. 등록이 없으면 승인 요청이 401 로 거부되고 그 도구 호출은 **fail-closed** 로 끝나며, PR 프리뷰 네임스페이스는 등록하지 않으므로 프리뷰의 게이트 대상 도구는 전부 거부된다 |
| `session-platform-tenants-configmap.example.yaml` · 파일 머리 | 3 | 이 예시는 **control plane 이 `SESSION_PLATFORM_TENANTS` 로 받는 테넌트 세트**(AC-K1~K5)이고 키는 `tenants.json` 다 — 형식이 어디에서 오는지 |
| `session-platform-tenants-configmap.example.yaml` · 테넌트 의미 | 7 | 테넌트는 **그 테넌트를 대신 말하는 ServiceAccount 들**과 **그 세션들이 돌 수 있는 워크로드 타입**으로 이루어진다. `["*"]` 만은 이후에 추가되는 타입까지 포함한 **모든 타입**을 뜻하고, 옛 이름 `codex-chat` 도 `codex-manager` 로 읽혀(AC-J1) 이름 변경 전에 쓴 테넌트 세트가 그대로 동작하며, 더 옛 `codex` 는 여기서 거부되고 저장된 세션 레코드에서만 읽힌다 |
| `session-platform-tenants-configmap.example.yaml` · 인증 모델 | 3 | `Authorization: Bearer` 를 실은 요청은 **자기 테넌트의 세션만** 보고 만들고, **헤더가 없는 요청은 운영자**(Authelia 앞의 SPA)라 모든 세션을 본다. 모르는 계정은 403, 증명되지 않은 토큰은 401 |
| `session-platform-tenants-configmap.example.yaml` · TokenReview | 5 | control plane 은 **TokenReview 로 토큰을 증명**하므로 그 ServiceAccount 에 **클러스터 범위**(system:auth-delegator) 바인딩이 필요하다 — 이 base 밖(rbac.yaml 참조)에 있다 |
| `session-platform-tenants-configmap.example.yaml` · 토큰 마운트 예시 | 7 | 테넌트 파드가 **`session-platform` audience 의 서비스 어카운트 토큰**을 마운트하는 정확한 형태 — audience 와 만료(3600초)가 틀리면 증명이 조용히 실패한다 |
| `session-platform-tenants-configmap.example.yaml` · EXAMPLE-ONLY | 4 | 이 파일은 **예시일 뿐 `kustomization.yaml` 에 없다**(운영은 flux-cd-apps 가 갖는다) |
| `deploy/overlays/preview/kustomization.yaml` · 파일 머리 | 3 | flux-cd-apps 의 ResourceSet 이 **PR 마다 이 경로를 적용**하고 PR head SHA 이미지·네임스페이스·ingress·env 차이는 **그쪽 patches 가 주입**한다. base 는 그대로 두고 **프리뷰 전용 차이는 여기에** 둔다 — 차이를 둘 자리를 정하는 것 |
| `deploy/overlays/prod/kustomization.yaml` · 파일 머리 | 2 | Flux 의 session-platform-app 가 `deploy` 브랜치에서 이 경로를 적용한다. **Namespace 오브젝트는 flux-cd-apps 쪽이 소유**하므로 여기에는 없다 |
| `deploy/overlays/prod/kustomization.yaml` · 운영 전용 차이 | 2 | 클러스터 사정에 묶인 운영 전용 차이(efs 공유 볼륨 클래스·레포 접근 허용목록 PVC·Sablier 라벨)는 **flux-cd-apps 의 Kustomization patches** 에 있다 — 이 레포는 그 클러스터를 모른다 |
| `web/playwright.config.ts` · 파일 머리 | 4 | Playwright 는 **배포된 SUT**(kind, `deploy/overlays/e2e/`)를 움직이거나 `E2E_BASE_URL` 로 닿는 control plane 을 쓴다(기본 `http://localhost:8080` — SPA 와 `/api/v1` 이 한 포트에 함께 있다). 스위트는 **SUT 가 이미 떠 있어야 하므로(`make e2e-up`) 관리형 webServer 가 없다** — 부재를 이유로 말한 줄 |
| `web/src/screens/RepoAccess.tsx` · `Phase` 앞 주석 | 2 | 이 화면은 **자기 로그인이 없다** — deployment 의 인그레스가(Authelia forward-auth) 가 이 화면의 문이고 다른 모든 화면과 같다(AC-H2). 로그인 UI 를 넣을 자리가 어디인지 모르면 화면마다 문이 생긴다 |
| `web/vite.config.ts` · 파일 머리 | 3 | 개발에서는 SPA 가 Vite 서버에서 돌고 **`/api` 를 control plane 으로 프록시**해 같은 상대 API 호출이 개발과 임베디드 빌드에서 함께 동작한다. 운영 빌드는 `dist/` 로 나오고 **control plane 이 이를 임베디해 서빙한다** — 배포 산출물의 위치 |

## 코드 동작은 변하지 않는다

지운 것은 주석뿐이다 — 함수를 고친 곳이 없고, 주석이 달린 스니펫의 코드 본문도 그대로다.
`git diff` 의 변경 줄 중 주석·문서 텍스트가 아닌 줄은 **2건**이고, 둘 다 `gofmt` 의 **필드 정렬 메백**이다
(`workload_pod_profile.go` 의 `assemble`·`helperProxies` 두 줄 — 필드 doc 을 지우니 gofmt 의 정렬 묶음이
합쳐져 공백을 채웠다). **토큰 열은 그대로**라 의미는 변하지 않는다. 같은 형태의 정렬 메백은 자매 PR
#333·#329 가 같이 ship 했다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.

## 남는 것

- **이 22행은 L 표면의 판정이다.** 같은 파일이 D·E 표면에도 있으면 표면별로 따로 등재되므로,
  다른 표면의 같은 파일은 `—` 로 남는다. 이번 범위에 Python docstring(D) 줄은 없다.
- 줄 끝·줄 중간 주석 가운데 **문자열 리터럴 안에 있는 주석**은 모델 정의가 적은 사각지대이며
  이 패스도 그 밖을 보지 못한다.
- **`.github/workflows/` 4개 파일(원장 L 4행 + E 2행 = 208줄)은 이 패스가 닫지 못했다** —
  이 PR 에 쓰인 GitHub App 설치 토큰에 `workflows: write` 권한이 없어, `.github/workflows/**` 를
  건드리는 push 는 GitHub 에서 거부된다. 선행으로 저장소 소유자(dlddu)가 App 설치 권한에
  `workflows: write` 를 붙여야 그 6행을 다룰 수 있다.
