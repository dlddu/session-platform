# Session Pod Platform 제약 문서

> 제약은 제품이 **넘으면 안 되는 경계**다. 가치(`values.md`)가 「무엇을 왜 만드는가」를 정한다면, 제약은
> 「어디까지 허용되는가」를 정한다. 가치는 계속 모든 문서의 최상위 판단 기준이고, 제약은 그 안에서 해법의
> 범위를 좁힌다. AC 와 달리 제약은 우선순위를 조정해 미룰 수 없고, 한 번 통과로 끝나지 않고 계속 지켜져야 한다.
>
> 📌 **신설 (2026-12-08)**: 이미 AC·수동 승인 정책·코드 주석에 흩어져 있던 경계 넷을 저장소 소유자가 골라
> 제약으로 올렸다. 각 제약의 **세부 경계는 그 출처 문서가 그대로 정한다** — 여기에 옮겨 적지 않는다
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
- **검증 방식**: 상시 검사 — 해당 경로 변경을 사람 눈에 올리는 `review/manual-approval`(MA4). 이 게이트는 호환
  여부를 **판정하지 않는다**. 자동 검사는 일부뿐이다 — 인증 풀 세션 DB 의 옛 이미지 행 읽기
  (`data-plane/cmd/agent/session_work_review_test.go`). 시나리오 없음.

### C3: 플랫폼 자격 증명은 에이전트가 도는 컨테이너와 출력에 나타나지 않는다
- **종류**: 규제·보안
- **경계**: 플랫폼이 Secret 으로 가진 자격 증명 — 공급자 토큰(`auth-token`·`oauth-token`), `k3s-mcp-token`,
  승인 게이트웨이 호출자 토큰 — 은 (a) 에이전트·사용자 명령이 도는 컨테이너의 환경·파일에 들어가지 않고,
  (b) 세션 조회 응답·read·SSE·로그·승인 컨텍스트에 나타나지 않는다. 그 값을 쓰는 것은 프록시 사이드카와
  헬퍼 파드의 컨테이너뿐이다. 세부 배치는 AC-E6·AC-F6·AC-G5·AC-J6 이 타입별로 정한다.
  **범위 밖**: 사용자가 세션 안에서 직접 한 로그인(`codex` device code 로 만든 `auth.json`)은 플랫폼이 가진
  자격 증명이 아니다.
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

### C4: 워크로드는 플랫폼과 클러스터를 건드리지 못한다
- **종류**: 규제·보안
- **경계**:
  (a) 워크로드 파드는 인증이 없는 control plane API 에 닿지 못한다 — control plane Service 로의 ingress 는
  traefik 과 헬퍼 파드만 받는다(`deploy/base/network-policy.yaml` `control-plane-ingress`).
  (b) 임의 명령을 실행하는 워크로드 컨테이너는 non-root(uid 1000)·권한 상승 불가·capability 전부 제거·
  seccomp `RuntimeDefault` 로 돈다(`control-plane/internal/adapter/k8s/shell_security.go`).
- **근거**: 수동 승인 정책 MA3·MA5(2026-11-04 저장소 소유자 결정) — ingress NetworkPolicy 가 인증 없는
  control plane API 를 지키는 유일한 선이고, 파드 보안 설정이 사용자 코드를 클러스터에서 떼어 놓는다.
  셸 컨테이너의 non-root 전환은 2026-11-01 보안 점검의 결정이다(#180).
- **소유자**: dlddu
- **적용 범위**: 전체
- **검증 방식**: 상시 검사 — `review/manual-approval`(MA3·MA5), CI 단위 테스트
  `control-plane/test/client_orchestrator_test.go`(셸 컨테이너의 보안 설정 단언).
  시나리오 — [test/approval-gate.md](./test/approval-gate.md) 시나리오 2(게이트 타입 워크로드 파드의 egress 차단 실측).
  정적 `control-plane-ingress` 정책의 집행은 자동 검사가 없다(2026-11-01 운영 실측 1회).

## 변경 기록
- 2026-12-08 C1~C4 신설 — 저장소 소유자가 후보 넷을 모두 제약으로 올리고 소유자를 dlddu 로 정했다.
  신설 시점의 충돌(C3·C4)은 상태 추적 2026-12 판 「제약 충돌」에 있다.
