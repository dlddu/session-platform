# Session Pod Platform 제약 문서

> 제약은 제품이 **넘으면 안 되는 경계**다. 가치(`values.md`)가 「무엇을 왜 만드는가」를 정한다면, 제약은
> 「어디까지 허용되는가」를 정한다. 가치는 계속 모든 문서의 최상위 판단 기준이고, 제약은 그 안에서 해법의
> 범위를 좁힌다. AC 와 달리 제약은 우선순위를 조정해 미룰 수 없고, 한 번 통과로 끝나지 않고 계속 지켜져야 한다.
>
> 📌 **신설 (2026-12-08, 2026-12-12 보강)**: AC·수동 승인 정책·코드 주석에 흩어져 있던 경계 넷(C1~C4)에
> 더해, 코드를 리팩토링하듯 읽어 찾은 후보 가운데 셋(C5~C7)을 저장소 소유자가 골라 제약으로 올렸다. 각 제약의 **세부 경계는 그 출처 문서가 그대로 정한다** — 여기에 옮겨 적지 않는다
> (사본을 두면 낡는다). 이 문서가 정하는 것은 그 경계가 **제품 전체에 걸친다**는 사실과, 누가 완화를
> 결정하는지, 무엇이 그것을 지키는지다.
>
> 이 문서는 가치를 참조하지 않는다. 미정렬 문서 진단에서 제외한다.

## 읽는 법

- **경계**: 지켰는지 판정할 수 있는 문장.
- **근거**: 왜 바꿀 수 없는가.
- **소유자**: 완화를 결정할 수 있는 사람. 완화는 이 문서의 경계와 `변경 기록`을 함께 고치는 것으로만 한다.
- **적용 범위**: `전체`는 지금 있는 모든 워크로드 타입과 앞으로 생길 타입이다. PRD 는 `전체` 제약을
  `적용 제약`에 다시 적지 않아도 충돌 검사 대상이 된다.
- **검증 방식**: 테스트 문서의 시나리오(`검증 제약` 줄)와 CI·수동 승인 같은 상시 검사.
- **강제 지점**: 이 경계를 실제로 지키는 코드·설정 위치. 흩어져 있으면 모두 적고, 빠진 경로도 함께 적는다.
- **리팩토링 제안**: 강제 지점을 한 곳으로 모으거나 빠진 경로를 메우는 변경. 해소되면 지운다.
  제안은 문서 작업의 몫이 아니다 — 코드 변경은 따로 요청해 별도 PR 로 한다.

현재 상태(검증·충돌)는 이 문서가 아니라 [상태 추적](./doc-tracker/index.md)의 가장 최근 월 파일에 있다.

## 제약

### C1: 플랫폼은 모델 입력에 자기 문장을 넣지 않는다
- **종류**: 기술
- **경계**: 에이전트 워크로드에서 모델이 받는 입력에 플랫폼(control plane·에이전트 바이너리·러너·사이드카·헬퍼 파드)이
  쓴 문장이 하나도 없다 — 시스템·개발자 지시, 사용자 프롬프트 손대기, 턴 안에 끼워 넣기, 플랫폼이 여는 턴.
  무엇이 하네스이고 무엇이 아닌지(CLI·SDK 가 스스로 넣는 입력, 도구 정의·결과, 사람이 고른 플러그인)의
  세부 경계는 AC-A5([prd/architecture.md](./prd/architecture.md))가 정한다.
- **근거**: 2026-11-14 사용자 결정(AC-A5). 사용자가 고른 작업 환경(V8)이 플랫폼이 몰래 덧씌운 지시 없이
  그 CLI·SDK 그대로 동작해야 한다. 플랫폼 보장은 도구 표면·권한 판정·설정·턴 경계로 지킨다.
- **소유자**: dlddu
- **적용 범위**: 전체 (모델이 있는 워크로드 — 지금은 `claude-code`·`minimax-code`·`codex-manager`·`codex-task`)
- **검증 방식**: 상시 검사 — CI 단위 테스트 `data-plane/cmd/agent/prompt_harness_guard_test.go`
  (`TestNoPromptHarnessInPlatformSources`, `TestToolDescriptionsStateFunctionOnly`) 외 AC-A5 「자동화」 목록.
  시나리오 — [test/architecture.md](./test/architecture.md) 시나리오 4.
- **강제 지점**: 한 곳 — 플랫폼 소스 전체를 훑는 가드 테스트. 어디에 문장을 넣든 CI 가 막는다.
- **리팩토링 제안**: 없음. 다른 제약이 닮아야 할 본보기다(경계 하나 = 자동 검사 하나).

### C2: 이미 쓰인 데이터는 새 이미지가 읽는다
- **종류**: 기술
- **경계**: 배포된 이전 이미지가 쓴 데이터 — 세션 ConfigMap 의 JSON, 파일시스템 아카이브의 tar 레이아웃,
  S3 키 접두사, 레포 접근 허용목록 SQLite, 인증 풀 슬롯의 세션 DB — 를 새 이미지가 읽어 조회·복원할 수 있다.
  형식을 바꾸는 변경은 옛 형식을 읽는 경로(필요하면 버전 울타리)를 **같은 변경에** 넣는다.
- **근거**: [수동 승인 정책](./review-policy.md) MA4(2026-11-04 저장소 소유자 결정).
  허용목록 SQLite 는 마이그레이션 장치 없이 만들어지고, 형식이 깨지면 기존 세션과 아카이브를 복원할 수
  없게 된다(V3). 단위 테스트는 「새로 쓰고 새로 읽는」 왕복만 보므로 이 경계를 잡지 못한다.
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — 형식마다 **옛 이미지가 쓴 픽스처**를 `testdata/formats/` 에 고정해 두고 새 코드가 그것을
  읽는지 단언하는 CI 단위 테스트(`stored_format_test.go`, 2026-12-13 신설):
  - 세션 ConfigMap JSON — `control-plane/internal/adapter/configmap/`(오늘 형식과 `MemoryMultiplier` 이전의 `doubleMemory` 레코드)
  - S3 매니페스트 JSON — `control-plane/internal/session/`(같은 두 가지), 아카이브 키·writer 이름
  - S3 키 구조와 ref 해석 — `control-plane/internal/adapter/checkpointstore/`
  - 레포 접근 허용목록 SQLite 파일 — `control-plane/internal/repoaccess/`
  - 상태 아카이브 tar — `data-plane/cmd/agent/`(shell, `shared` 이전 아카이브를 `shared` 마운트로 복원, 에이전트+`shared`)
  - 인증 풀 슬롯의 매니저 작업 DB(SQLite, 스키마 버전 9) 파일 — `data-plane/cmd/agent/`(2026-12-13 추가). 스키마 버전 10(같은 날, 쓰기 멱등성 표 이름)은 이 파일을 열어 옛 `sp_work_receipts` 의 쓰기 응답이 `sp_work_write_replies` 로 넘어와 그대로 재생되는 것으로 단언한다. 그리고 main db86df3 이 쓴 버전 10 파일(`manager-work-2026-12-13-v10.db` — 계획·검토 작업, 쓰기 응답, 파드 회수 기록)을 옆에 고정해 그대로 서빙되는지 단언한다. 스키마 버전 11(같은 날, 답변 통지 표 이름)은 그 버전 10 파일을 열어 11로 올라가는 것으로 단언하고, 버전 10 슬롯의 답변 통지 행이 행째 새 표로 넘어오는 것은 단위 테스트가 본다. 그리고 main 926433a 가 쓴 버전 11 파일(`manager-work-2026-12-13-v11.db` — 계획 작업, 검토 답변이 접수된 작업과 그 답의 턴, 그때 아직 남기던 답변 통지 행)을 옆에 고정해, 지금 이미지가 통지 행을 지우고 지금 버전으로 올리면서 작업과 답의 턴은 그대로 서빙하는지 단언한다
  변경을 사람 눈에 올리는 `review/manual-approval`(MA4)은 그대로 둔다.
- **강제 지점**: 형식마다 읽는 쪽 한 곳 — `configmap.decode`, `session.DecodeManifest`, 체크포인트 저장소의 키 함수와
  `parseRef`, `repoaccess.Open`·조회, `restoreStateArchive`, 작업 DB 의 `migrateWork`(모르는 버전은 거절). 픽스처 테스트가 이 읽기 경로를 옛 바이트로 부른다.
  픽스처는 만든 날짜를 이름에 넣고, 만든 코드(생성기)는 레포에 두지 않는다 — 새 코드로 다시 만들면 검사가 무의미해진다.
- **리팩토링 제안**: 없음 — 2026-12-13 #398 과 작업 DB 픽스처로 해소. 형식을 바꾸는 PR 은 새 픽스처를 더하고 옛 픽스처를 지우지 않는다.

### C3: 플랫폼 자격 증명은 에이전트가 도는 컨테이너와 출력에 나타나지 않는다
- **종류**: 규제·보안
- **경계**: 플랫폼이 Secret 으로 가진 자격 증명 — 공급자 토큰(`auth-token`·`oauth-token`), `k3s-mcp-token`,
  승인 게이트웨이 호출자 토큰 — 은 (a) 에이전트·사용자 명령이 도는 컨테이너의 환경·파일에 들어가지 않고,
  (b) 세션 조회 응답·read·SSE·로그·승인 컨텍스트에 나타나지 않는다. 그 값을 쓰는 것은 프록시 사이드카와
  헬퍼 파드의 컨테이너뿐이다. 세부 배치는 AC-E6·AC-F6·AC-G5·AC-J6 이 타입별로 정한다.
  **범위 밖**:
  - 사용자가 세션 안에서 직접 한 로그인(`codex` device code 로 만든 `auth.json`) — 플랫폼이 가진 자격 증명이 아니다.
  - `claude-code` `subscription` 모드의 `oauth-token`(AC-E7)과 인증 풀 슬롯의 로그인 파일(AC-N5) — 2026-11-07 결정대로
    주 컨테이너가 받고 CLI 와 그 도구가 읽을 수 있다(「프록시로 숨기지 않는다」). 2026-12-12 소유자가 이 둘을 범위 밖으로 뺐다.
  - `codex-manager` 의 같은 `oauth-token`(AC-N11, Claude 모니터 레인) — 주 컨테이너가 받는 것까지만 범위 밖이다. 에이전트는
    시작할 때 이 값을 자기 환경에서 지우고 모니터 레인의 러너에만 넘기며, 그 턴에는 환경이나 임의의 파일을 읽는 도구가 없다.
    부모 레인과 모델에 나타나지 않는다는 경계는 그대로다(2026-12-17 소유자 결정).
- **근거**: 한 세션의 에이전트가 플랫폼 토큰을 읽으면 그 토큰으로 다른 세션의 자원과 클러스터에 닿는다(V1).
  타입마다 같은 결정이 되풀이되어 왔고(AC-E6·AC-F6·AC-G5·AC-J6), 그 코드는 수동 승인 정책 MA5
  (2026-11-04 저장소 소유자 결정)가 사람 눈에 올린다.
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — CI 단위 테스트 `data-plane/cmd/agent/credential_proxy_test.go`(응답의 토큰 제거·헤더
  허용 목록), 주 컨테이너가 자격 증명 변수를 보면 기동을 거부하는 검사, `review/manual-approval`(MA5).
  시나리오 — [test/claude-code-workload.md](./test/claude-code-workload.md) 시나리오 7,
  [test/approval-gate.md](./test/approval-gate.md) 시나리오 2-1·8,
  [test/codex-workload.md](./test/codex-workload.md) 시나리오 2.
- **강제 지점**: 타입마다 따로 — 파드 조립(`control-plane/internal/adapter/k8s/client_orchestrator.go` 의
  타입별 `switch`, `codex.go`, `minimax_code.go`)이 어느 컨테이너에 어떤 Secret 을 넣을지 각자 정하고,
  에이전트의 기동 거부 검사(`claudePlatformFromEnv`)가 주 컨테이너 쪽을 한 번 더 막는다.
- **리팩토링 제안**: 「Secret 을 받을 수 있는 컨테이너」를 파드 조립의 한 함수(또는 타입 카탈로그의 필드)로 모으고,
  모든 타입·모드의 파드 스펙을 만들어 주 컨테이너에 플랫폼 Secret 참조가 없음을 단언하는 테스트 하나를 둔다
  (`subscription` 의 `oauth-token` 은 그 단언의 명시적 예외). 「받을 수 있는 컨테이너」는 `workloadPodProfiles` 의 필드로 둘 수 있다.

### C4: 워크로드는 플랫폼과 클러스터를 건드리지 못한다
- **종류**: 규제·보안
- **경계**:
  (a) 워크로드 파드는 인증이 없는 control plane API 에 닿지 못한다 — control plane Service 로의 ingress 는
  traefik 과 헬퍼 파드만 받는다(`deploy/base/network-policy.yaml` `control-plane-ingress`).
  (b) `shell` 워크로드 컨테이너는 non-root(uid 1000)·권한 상승 불가·capability 전부 제거·
  seccomp `RuntimeDefault` 로 돈다(`control-plane/internal/adapter/k8s/shell_security.go`).
  에이전트 타입(`claude-code`·`codex-*`·`minimax-code`)의 주 컨테이너는 (b) 의 범위 밖이다(2026-12-12 완화).
- **근거**: 수동 승인 정책 MA3·MA5(2026-11-04 저장소 소유자 결정) — ingress NetworkPolicy 가 인증 없는
  control plane API 를 지키는 유일한 선이고, 파드 보안 설정이 사용자 코드를 클러스터에서 떼어 놓는다.
  셸 컨테이너의 non-root 전환은 2026-11-01 보안 점검의 결정이다(#180).
- **소유자**: dlddu
- **적용 범위**: (a) 전체, (b) `shell`
- **검증 방식**: 상시 검사 — `review/manual-approval`(MA3·MA5), CI 단위 테스트
  `control-plane/test/client_orchestrator_test.go`(셸 컨테이너의 보안 설정 단언).
  시나리오 — [test/approval-gate.md](./test/approval-gate.md) 시나리오 2(게이트 타입 워크로드 파드의 egress 차단 실측).
  정적 `control-plane-ingress` 정책의 집행은 자동 검사가 없다(2026-11-01 운영 실측 1회).
- **강제 지점**: (a) control plane Service **직결**은 `deploy/base/network-policy.yaml` `control-plane-ingress` 한 곳이 막는다.
  **빠진 경로 — 내부 게이트웨이**: 배포 레포 `dlddu/flux-cd-apps` 의 `apps/session-platform/internal-gateway.yaml` 이
  `control-plane-gateway`(ExternalName → traefik `web`)로 control plane 에 닿는 두 번째 길을 연다. 그 IngressRoute 는
  forward-auth 없이 `allow-cluster-pods`(파드 대역 `10.42.0.0/16` 전체, `apps/session-platform/sablier.yaml`)만 거치고,
  토큰 없는 호출은 운영자다(`apps/session-platform/tenants.yaml`). 이 길을 막는 것은 `shell`(egress 정책
  `shell-workload-egress`)과 게이트 타입(AC-F2 egress 허용 목록)뿐이고, `claude-code`·`codex-manager`·`codex-task`
  파드에는 egress 정책이 없다 — 이 파드 안의 에이전트가 운영자로 control plane API 를 부를 수 있다
  (2026-12-12 설정으로 판정, 실측은 안 함). 2026-12-12 소유자가 이 길을 **수용된 위험**으로 두기로 했다 —
  사유와 다시 꺼낼 때의 출발점은 상태 추적 2026-12 판 「수용된 위험」.
  (b) `workloadPodProfiles` 의 `hardened` 필드(지금은 `shell` 만 켜짐) — 켜진 타입의 주 컨테이너에 `shell_security.go` 의
  보안 설정을, 파드에 fsGroup 을 준다(#390).
- **리팩토링 제안**: (a) 둘 중 하나 — ① 모든 워크로드 파드에 traefik·control plane 으로 가는 egress 를 막는 정책을
  건다(`shell-workload-egress` 를 타입 공통으로, C6 의 카탈로그 필드로 선언). ② 내부 게이트웨이에서 토큰 없는 호출을
  운영자로 받지 않는다(테넌트 토큰을 요구하고, 운영자는 외부 forward-auth 길로만). 어느 쪽이든 「워크로드 파드에서
  게이트웨이로 가는 연결이 실패한다」를 단언하는 e2e 를 둔다. (b) 없음 — #390 으로 `hardened` 필드가 됐다.

### C5: 세션 레코드는 CAS 저장소로만 쓴다
- **종류**: 기술
- **경계**: 세션 상태 레코드(세션 ConfigMap)와 그 잠금(Lease)을 만들고·고치고·지우는 코드는
  `control-plane/internal/adapter/configmap/store.go` 의 저장소 메서드뿐이다. 다른 패키지는 Kubernetes 클라이언트로
  세션 ConfigMap 을 직접 쓰지 않는다.
- **근거**: V5(세션 상태 일관성) — 레코드 쓰기가 한 곳의 비교 후 교체(CAS)와 Lease 를 거쳐야 동시 요청이 서로의
  전이를 덮어쓰지 않는다. 지금 코드는 이 규칙을 지키고 있지만 어디에도 적혀 있지 않다.
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — CI 단위 테스트 `control-plane/internal/adapter/configmap/writes_only_here_test.go`
  (#388): control-plane 소스 전체에서 `configmap` 패키지 밖의 `ConfigMaps(...)` 호출은 `Get`·`List`·`Watch` 로 바로
  이어질 때만 허용한다. 저장소 안의 CAS 동작은 `test / envtest (real-apiserver CAS/Lease)` 가 본다.
- **강제 지점**: 한 곳 — `configmap/store.go`(Create·Update·Delete 와 Lease). 2026-12-12 기준 다른 패키지의
  `ConfigMaps(...)` 호출은 `api/monitor_reclaim.go` 의 다른 객체 읽기(Get) 하나뿐이다.
- **리팩토링 제안**: 없음 — 2026-12-12 #388 로 해소.

### C6: 워크로드 타입의 속성은 타입 카탈로그 한 곳에서 선언한다
- **종류**: 기술
- **경계**: 워크로드 타입마다 다른 동작은 `control-plane/internal/session/workload_catalog.go` 의
  `workloadTypeCatalog` 에 필드로 선언하고, 다른 코드는 타입 이름이 아니라 그 필드를 읽는다.
  새 타입을 더하는 변경은 카탈로그 항목 하나와 그 필드가 가리키는 구현만으로 끝난다.
- **근거**: V8(작업 환경 선택) — 타입이 늘어날수록 타입 이름을 비교하는 분기가 흩어지면, 새 타입이 보안 설정·자격 증명
  배치 같은 공통 보장(C3·C4)을 빠뜨린다. 카탈로그 주석이 이미 「타입 추가는 여기에 더하는 것」이라고 적고,
  공개 속성(모델·플러그인·입력 방식·추론 수준·승인 게이트)은 그렇게 되어 있다.
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — CI 단위 테스트 `control-plane/internal/session/workload_catalog_test.go`
  (`TestWorkloadTypeCatalogMatchesValidation` 등 — 카탈로그와 검증 함수가 어긋나지 않음)와
  `control-plane/internal/adapter/k8s/workload_pod_profile_test.go`(#390 — 프로필 표 밖에서 타입 이름을 `==`·`!=`·`case` 로
  비교하면 실패, 카탈로그와 프로필 표가 어긋나면 실패).
- **강제 지점**: 두 곳, 짝으로 묶임 — 공개 속성(모델·플러그인·입력 방식·추론 수준·승인 게이트)은 카탈로그
  `workloadTypeCatalog`, 파드 구성(기본 이미지·주 컨테이너 조립·보안 강화·셸 유무·인증 풀·매니저 작업 DB·codex-task
  설정·헬퍼 프록시)은 k8s 어댑터의 `workloadPodProfiles`(`control-plane/internal/adapter/k8s/workload_pod_profile.go`).
  두 표가 같은 타입 목록을 갖는지 테스트가 본다.
- **리팩토링 제안**: 없음 — 2026-12-13 #390 로 해소.

### C7: 테넌트는 다른 테넌트의 세션에 닿지 못한다
- **종류**: 규제·보안
- **경계**: 세션 id 를 받는 모든 공개 API 경로(`/api/v1/sessions/{id}…`)는 호출자가 그 세션을 볼 수 있을 때만
  답하고, 다른 테넌트·무소속 세션은 없는 세션과 똑같이(404) 답한다. 세부 규칙은
  AC-K2([prd/multitenancy.md](./prd/multitenancy.md))가 정한다.
- **근거**: AC-K2(멀티테넌시). 한 경로라도 빠지면 다른 테넌트가 세션 id 존재를 알거나 그 세션을 조작한다.
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — CI 단위 테스트 `control-plane/internal/api/session_routes_tenancy_test.go`(#389): 소스에서
  세션 id 경로를 모아 `sessionRoute` 밖에 등록된 것이 있으면 실패하고(예외 `recover`, 사유 포함), 래퍼로 등록된 경로
  전부(2026-12-12 기준 19개)를 다른 테넌트로 불러 없는 세션과 상태·본문이 같음을, 모르는 호출자는 403 임을 단언한다.
  경로 목록을 소스에서 뽑으므로 새 경로도 자동으로 단언된다.
  시나리오 — [test/multitenancy.md](./test/multitenancy.md) 시나리오 2.
- **강제 지점**: 한 곳 — `control-plane/internal/api/api.go` 의 `sessionRoute` 래퍼가 등록 시점에 호출자를 확인하고
  핸들러에 넘긴다. 예외는 `recover` 하나 — 세션 레코드가 없을 수 있어 매니페스트의 소속을 직접 비교한다.
- **리팩토링 제안**: 없음 — 2026-12-12 #389 로 해소.

## 변경 기록
- 2026-12-17 소유자 결정 — C3 완화: 모니터 레인을 Claude Code 로 돌릴 수 있게 `codex-manager` 주 컨테이너가 `oauth-token` 을
  받는 것을 범위 밖으로. 값이 부모 레인과 모델에 닿지 않는다는 경계는 남긴다.
- 2026-12-08 C1~C4 신설 — 저장소 소유자가 후보 넷을 모두 제약으로 올리고 소유자를 dlddu 로 정했다.
  신설 시점의 충돌(C3·C4)은 상태 추적 2026-12 판 「제약 충돌」에 있다.
- 2026-12-12 C5~C7 신설과 C1~C4 보강 — 코드를 리팩토링하듯 읽어 찾은 후보 10개 가운데 저장소 소유자가 셋(CAS 저장소로만
  쓰기, 타입 속성은 카탈로그 한 곳, 테넌트 격리)을 골랐다. 고르지 않은 후보(요청 본문 상한, 회차 입출력 상한,
  세션 간 에이전트 포트 차단, 컨테이너 CPU·메모리 상한, 동시 세션 수 상한, 삭제 세션 데이터 보존 기간,
  HTTP 호출 기한)는 제약이 아니다. 모든 제약에 `강제 지점`·`리팩토링 제안`을 붙였다.
- 2026-12-12 소유자 결정 — C3 완화: `subscription` `oauth-token`(AC-E7)과 인증 풀 슬롯 로그인(AC-N5)을 범위 밖으로.
  C4 (b) 완화: 범위를 `shell` 로. C6 은 리팩토링으로 해소(코드 PR 별도). 같은 날 C4 (a) 의 「확인 필요」였던 내부
  게이트웨이를 배포 레포 설정으로 확인했고, 셸·게이트 타입 밖의 워크로드 파드가 운영자로 control plane 에 닿는 길이
  있어 C4 (a) 의 새 충돌로 기록했다. 이 문서는 수동 승인 정책 MA1 대상이 됐다.
- 2026-12-12 C5·C7 리팩토링 머지(#388·#389) — 두 제약의 검증 방식·강제 지점을 갱신하고 리팩토링 제안을 지웠다.
- 2026-12-13 C6 리팩토링 머지(#390) — 파드 구성의 타입별 차이가 `workloadPodProfiles` 한 표로 모였다. C6 의 구현 충돌이
  해소됐고, C4 (b) 의 강제 지점이 그 표의 `hardened` 필드가 됐다.
- 2026-12-13 C2 검증 — 세션 ConfigMap·매니페스트·S3 키·허용목록 SQLite·상태 아카이브 tar 의 옛 형식 픽스처 테스트를 더했다(#398).
  같은 날 인증 풀 슬롯의 매니저 작업 DB 파일 픽스처를 더해 남은 제안을 닫았다.
