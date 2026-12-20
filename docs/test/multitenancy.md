# 테스트 문서: 멀티테넌시 — 테넌트별 워크로드 타입과 세션 목록

## 검증 대상 AC
- AC-K1: 호출자 식별 — ServiceAccount 토큰, 없으면 운영자 (PRD: 멀티테넌시)
- AC-K2: 세션 소속과 가시성 (PRD: 멀티테넌시)
- AC-K3: 테넌트별 워크로드 타입 (PRD: 멀티테넌시)
- AC-K4: 운영자 화면과 운영자 전용 경로 (PRD: 멀티테넌시)
- AC-K5: 테넌트 설정과 하위 호환 (PRD: 멀티테넌시)

> 📌 **SUT 설정**: kind e2e 오버레이(`deploy/overlays/e2e/e2e-tenancy.yaml`)가 테넌트 셋을 둔다 — `e2e-alpha`(계정 `default/tenant-alpha`,
> 타입 `shell`·`codex-chat` — 옛 이름을 그대로 두어 `codex-manager` 로 읽히는 AC-J1 호환을 함께 지난다), `e2e-beta`(계정 `default/tenant-beta`, 타입 `shell`), `e2e-gamma`(계정 `default/tenant-gamma`, 타입 `"*"` — 제한 없음). 어느 테넌트도 주장하지 않는 계정
> `default/tenant-outsider`도 있다. 스위트는 실물 TokenRequest로 audience `session-platform` 토큰을 발급받는다 —
> 대역이 없다. control plane의 TokenReview 권한도 같은 파일이 붙인다.

## 검증 대상 제약

- C7: 테넌트는 다른 테넌트의 세션에 닿지 못한다 ([제약 문서](../constraints.md))

## 상시 검사

- C7: CI 단위 테스트 `control-plane/internal/api/session_routes_tenancy_test.go` — 세션 id 경로가 전부 `sessionRoute` 래퍼로 등록됐는지 소스로 확인하고, 래퍼로 등록된 경로 전부(19개)에서 다른 테넌트 호출이 없는 세션과 같은 답(404, 같은 본문)임을 단언한다

## 테스트 시나리오

### 시나리오 1: 테넌트는 자기 테넌트로 만들고 자기 세션만 본다
- **사전 조건**: 테넌트가 설정된 SUT. `e2e-alpha`·`e2e-beta` 계정의 audience `session-platform` 토큰
- **실행 단계**: (a) alpha 토큰으로 이름만 담아 세션 생성 → (b) beta 토큰으로 세션 생성 → (c) alpha 토큰으로 목록 조회 → (d) alpha 토큰으로 자기 세션 조회·write
- **기대 결과**: (a) `201`, 응답의 `tenant`가 `e2e-alpha`, 상태 `active`. (c) alpha 세션은 있고 beta 세션은 없으며, 목록의 모든 세션 `tenant`가 `e2e-alpha`. (d) 둘 다 `200`
- **검증 AC**: AC-K1, AC-K2

### 시나리오 2: 다른 테넌트와 무소속 세션은 없는 세션과 같다
- **사전 조건**: beta 토큰으로 만든 세션 B, 토큰 없이(운영자) 만든 세션 O
- **실행 단계**: (a) alpha 토큰으로 B·O 각각에 조회·read·write·switch·snapshot·delete → (b) 운영자로 B·O 조회 → (c) 운영자로 목록, `?tenant=e2e-beta` 목록 조회
- **기대 결과**: (a) 전부 `404`. (b) 둘 다 `200` — (a)의 시도가 아무것도 바꾸지 않았다. O의 `tenant`는 없다. (c) 전체 목록에 B가 있고, 필터 목록에는 B가 `tenant: e2e-beta`로 있다
- **검증 AC**: AC-K2
- **검증 제약**: C7

### 시나리오 3: 허용 타입만 만들고, 설정 응답도 허용 타입만 보인다
- **사전 조건**: beta 토큰(`shell`만 허용), gamma 토큰(`"*"`)
- **실행 단계**: (a) beta 토큰으로 `workloadType: codex` 생성 → (b) beta 토큰으로 `tenant: e2e-alpha` 생성 → (c) 운영자로 `tenant: e2e-beta, workloadType: codex` 생성 → (d) beta 토큰으로 `GET /config` → (e) 운영자로 `GET /config` → (f) gamma 토큰으로 `GET /config` → (g) gamma 토큰으로 알 수 없는 타입 생성
- **기대 결과**: (a)~(c) `403`, pod가 생기지 않는다. (d) `tenant.name`이 `e2e-beta`, `tenants`는 빈 배열, `workloadTypes`는 `shell` 하나. (e) `tenant`는 null, `tenants`는 세 테넌트. (f) `workloadTypes`와 `tenant.workloadTypes`가 둘 다 (e)의 `workloadTypes`와 같다 — `"*"`는 펼쳐져 나온다. (g) `400`
- **검증 AC**: AC-K3, AC-K4

### 시나리오 4: 운영자 화면 — 테넌트 필터·태그·테넌트로 생성
- **사전 조건**: 테넌트가 설정된 SUT를 운영자(토큰 없음)로 연 브라우저
- **실행 단계**: (a) 새 세션 화면을 연다 → (b) 테넌트 `e2e-alpha`를 고른다 → (c) `codex-manager`를 골라 세션을 만든다 → (d) 세션 목록에서 필터를 `e2e-alpha`로, 다시 `e2e-beta`로 바꾼다
- **기대 결과**: (a) 테넌트 선택이 있고 기본은 무소속이다. (b) 타입 카드가 `shell`·`codex-manager` 둘로 좁혀진다. (c) 만든 세션 카드에 `e2e-alpha` 태그가 붙는다. (d) `e2e-alpha`에서는 그 세션이 보이고 `e2e-beta`에서는 보이지 않는다
- **검증 AC**: AC-K4

### 시나리오 5: 거절된 호출자는 운영자가 되지 않는다
- **사전 조건**: 테넌트가 설정된 SUT
- **실행 단계**: (a) 토큰 아닌 문자열 Bearer로 `GET /sessions`·`GET /config` → (b) alpha 계정의 **apiserver audience** 토큰으로 같은 호출 → (c) `tenant-outsider` 계정의 `session-platform` audience 토큰으로 같은 호출 → (d) alpha 토큰으로 레포 접근 관리 API `GET /repo-access`
- **기대 결과**: (a)·(b) `401`. (c) `403`. (d) `403` — 기능이 꺼진 SUT라도 문에서 먼저 막힌다(운영자의 같은 호출은 `503`)
- **검증 AC**: AC-K1, AC-K4

### 시나리오 6: 설정 검증과 하위 호환
- **사전 조건**: control plane 기동 환경 셋 — `SESSION_PLATFORM_TENANTS`가 잘못된 것(대문자 이름·한 계정을 두 테넌트가 주장·알 수 없는 타입·알 수 없는 필드·`"*"`와 다른 타입의 혼합), 빈 것, 테넌시 이전에 만든 세션이 남아 있는 것
- **실행 단계**: (a) 잘못된 설정으로 기동 → (b) 빈 설정으로 기동해 운영자로 세션 API, Bearer로 `GET /sessions` → (c) 이전 세션을 운영자와 테넌트로 조회
- **기대 결과**: (a) 기동 실패. (b) 운영자 동작은 테넌시 이전과 같고 Bearer 호출은 `403`. (c) 이전 세션은 `tenant`가 없고 운영자만 본다(테넌트는 `404`)
- **검증 AC**: AC-K5


## AC 별 완료 조건

> [PRD](../prd/multitenancy.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 의 용어·본문·「결정 사항」·「알려 둘 경계」를 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지
> 않는다. 정리 전 원문, 결정의 근거, 남은 일(운영 배포)은 [PRD 이력](../prd/history/multitenancy.md)에 있다. 이 절에는 `검증 AC` 줄이
> 없어 커버 집계에 들어가지 않는다.

### AC-K1 완료 조건

> AC-K1: 호출자 식별 — ServiceAccount 토큰, 없으면 운영자

- **1.** `Authorization: Bearer <토큰>` 이 있는 요청은 테넌트 호출자다. control plane 은 그 토큰을 TokenReview 로 audience `session-platform`(설정 `TENANT_TOKEN_AUDIENCE`)에 대해 검증하고, 인증된 사용자 이름 `system:serviceaccount:<ns>:<name>` 을 그 ServiceAccount 를 목록에 둔 테넌트로 바꾼다. audience 를 고정하므로 워크로드의 기본(apiserver audience) 토큰은 테넌트 자격 증명으로 쓰이지 않는다.
- **2.** 검증되지 않은 토큰·Bearer 가 아닌 헤더·빈 헤더는 401, 검증됐지만 어느 테넌트도 주장하지 않는 계정은 403 이다 — 어떤 경우에도 운영자로 떨어지지 않는다.
- **3.** `Authorization` 헤더가 아예 없는 요청은 운영자다 — 배포의 Authelia forward-auth 뒤 브라우저 SPA 와, 토큰 없이 부르는 내부 호출자. 운영자 경로는 「토큰이 없다」로 정해지므로, control plane 앞 NetworkPolicy(`deploy/base/network-policy.yaml`)가 들이는 traefik 게이트웨이로 토큰 없이 들어온 클러스터 안 호출자는 운영자가 된다.

- **검증 방법**: 테넌트 계정의 audience `session-platform` 토큰은 그 테넌트로, 위조 토큰·apiserver audience 토큰은 401 로, 미등재 계정 토큰은 403 으로 처리되고, 헤더 없는 요청은 운영자로 처리됨을 확인한다.

### AC-K2 완료 조건

> AC-K2: 세션 소속과 가시성

- **1.** 세션은 생성 시 소속 테넌트(`tenant`)를 받고 그 뒤 바뀌지 않는다 — 워크로드 타입처럼 세션 레코드(ConfigMap)에 저장되고 동결·복원을 건너 유지된다. 테넌트 호출자가 만든 세션은 항상 그 테넌트 소속이다. 테넌트가 없는 세션(테넌시 이전의 세션, 운영자가 테넌트 없이 만든 세션)은 무소속이다.
- **2.** 테넌트 호출자의 `GET /sessions` 는 자기 테넌트 세션만 돌려준다.
- **3.** 세션 id 를 받는 모든 경로(조회·read·write·stream·switch·snapshot·delete·recover)는 테넌트 호출자에게 다른 테넌트의 세션과 무소속 세션을 없는 세션과 똑같이 404 로 답한다 — 어떤 id 가 존재하는지도 알려 주지 않는다.
- **4.** 운영자는 모든 세션을 보고 조작하며, `GET /sessions?tenant=<이름>` 으로 한 테넌트만(빈 값이면 무소속만) 거를 수 있다. 테넌트 호출자가 이 필터를 보내면 400 이다.
- **5.** 격리는 API 표면의 가시성·생성 권한이다 — 세션 파드·아카이브·네임스페이스는 테넌트별로 나뉘지 않는다(모두 같은 네임스페이스).

- **검증 방법**: 두 테넌트가 각자 만든 세션이 각자의 목록에만 나타나고, 상대 세션과 무소속 세션의 id 경로가 모두 404 이며 그 시도 뒤에도 세션이 남아 있고, 운영자는 둘 다 보고 필터로 가를 수 있음을 확인한다.

### AC-K3 완료 조건

> AC-K3: 테넌트별 워크로드 타입

- **1.** 테넌트는 허용된 워크로드 타입 목록을 가진다. 목록이 `["*"]` 하나면 타입 제한 없음이다 — 배포가 내놓는 모든 타입이 허용되고, 나중에 더해지는 타입도 설정을 고치지 않고 따라온다.
- **2.** 세션 생성은 소속 테넌트가 그 타입(생략이면 `shell`)을 허용받았을 때만 성공하고, 아니면 pod 를 만들기 전에 403 이다. 테넌트 호출자가 요청 본문의 `tenant` 로 다른 테넌트를 지정해도 403 이다.
- **3.** 운영자는 `tenant` 로 소속을 지정해 생성할 수 있고(없는 테넌트면 400) 그때도 같은 허용 검사를 받는다. 운영자가 `tenant` 없이 만드는 무소속 세션은 배포가 내놓는 모든 타입을 쓸 수 있다.
- **4.** `GET /config` 는 테넌트 호출자에게 `workloadTypes` 를 그 테넌트 허용 목록으로 좁혀 내놓는다. `"*"` 테넌트의 목록은 운영자와 같고, 응답 어디에도 `"*"` 자체는 나오지 않는다(`tenant`·`tenants` 의 타입도 펼친 목록).
- **5.** 테넌트는 타입만 제한하고 플러그인(AC-L1)은 제한하지 않는다.

- **검증 방법**: 허용되지 않은 타입·다른 테넌트로의 생성이 403 이고 pod 가 생기지 않으며, 테넌트의 `GET /config` 가 허용 타입만 내놓음을 확인한다. `"*"` 테넌트의 `GET /config` 는 배포가 내놓는 타입 전부를 내놓고, 알 수 없는 타입 생성은 여전히 400 임을 확인한다.

### AC-K4 완료 조건

> AC-K4: 운영자 화면과 운영자 전용 경로

- **1.** `GET /config` 는 운영자에게 `tenants`(이름과 그 테넌트가 실제로 고를 수 있는 타입)를, 테넌트 호출자에게 `tenant`(자기 자신)를 내놓는다.
- **2.** 운영자 SPA 는 테넌트가 하나 이상 설정된 배포에서 세션 목록에 테넌트 필터(전체 · 각 테넌트 · 무소속)와 세션 카드의 테넌트 태그를, 새 세션 화면에 테넌트 선택(기본 무소속)을 보이고, 테넌트를 고르면 타입 카드를 그 테넌트의 타입으로 좁힌다. 테넌트가 없는 배포의 화면에는 이것들이 없다.
- **3.** 레포 접근 관리 API(`/api/v1/repo-access` 관리 경로, AC-H2)는 운영자 전용이다 — Bearer 헤더가 있는 호출은 검증 전에 403 이다(헬퍼 파드 내부 경로 AC-H3 은 그대로).

- **검증 방법**: 테넌트가 설정된 SUT 에서 운영자 화면에 필터·태그·선택이 보이고, 테넌트를 골라 만든 세션이 그 테넌트 태그를 달고 필터에 걸림을 확인한다. Bearer 호출의 레포 접근 관리 API 가 403 임을 확인한다.

### AC-K5 완료 조건

> AC-K5: 테넌트 설정과 하위 호환

- **1.** 테넌트 집합은 ConfigMap `session-platform-tenants` 의 `tenants.json` 을 control plane 환경 변수 `SESSION_PLATFORM_TENANTS` 로 투영한 기동 시점 스냅숏이다. 형식은 `{"tenants":[{"name","serviceAccounts","workloadTypes"}]}` — 이름은 DNS 라벨, 계정은 `<namespace>/<name>`, 한 테넌트에 계정 여럿을 둘 수 있다.
- **2.** 이름 형식·중복, 계정 형식·여러 테넌트의 같은 계정, 알 수 없는 타입·중복 타입, `"*"` 를 다른 타입과 함께 적은 목록, 알 수 없는 필드는 기동 실패다. 목록 생략·빈 목록은 「전부」로 읽지 않는다 — 넓은 권한은 `"*"` 로만 준다.
- **3.** 설정이 없거나 비면 테넌트가 없다 — 운영자 경로는 그대로이고 Bearer 호출은 모두 403 이다. 기존 세션은 무소속으로 남아 운영자만 본다.
- **4.** 토큰 검증에는 control plane ServiceAccount 의 `system:auth-delegator` 바인딩이 필요하다(클러스터 범위라 base 밖 — 운영은 flux-cd-apps, kind e2e 는 `deploy/overlays/e2e/e2e-tenancy.yaml`).

- **검증 방법**: 잘못된 설정이 기동을 실패시키고, 빈 설정에서 운영자 동작이 그대로이며 Bearer 호출이 403 임을 확인한다.
