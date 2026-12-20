# PRD: 세션 아키텍처 & 격리

> 대상 요구사항: ① control plane API server + data plane pod, ⑤ 세션별 별도 pod

## 달성 가치
- **V1 세션 격리** — 세션별 전용 워크로드 pod 모델로 격리를 구조적으로 보장
- **V2 유휴 자원 회수** — control plane이 pod 생명주기를 단일 관리하여 회수 가능
- **V5 일관된 세션 상태** — control plane이 세션 메타데이터의 단일 진입점 역할
- **V8 목적에 맞는 작업 환경 선택** — 고른 에이전트가 플랫폼이 덧씌운 프롬프트 없이 그 CLI·SDK 그대로 동작한다 (AC-A5)

## Acceptance Criteria

### AC-A1: Control plane / data plane 분리
- **설명**: 시스템은 control plane API server와 data plane pod로 분리된다. Control plane은 세션 생성·조회·전환·스냅샷·복원 요청을 수신·오케스트레이션하고, 실제 세션 워크로드는 data plane pod에서만 수행된다. Control plane은 세션 자체 연산을 직접 수행하지 않는다.
- **달성 가치**: V1, V5
- **구체화 대상**: 「실제 세션 워크로드」는 워크로드 타입별로 분기한다 — 타입 선택 AC-E1, `shell` AC-D1, `claude-code` AC-E2~E6, `minimax-code` AC-G1~G6, 타입이 갖추는 능력인 승인 게이트 AC-F2~F6

### AC-A2: 세션당 전용 워크로드 Pod
- **설명**: 각 세션은 세션 워크로드를 실행하는 data plane pod(워크로드 파드) 정확히 하나에 매핑되고, 서로 다른 세션은 워크로드 파드를 공유하지 않는다. 워크로드 타입에 따라 세션은 워크로드를 실행하지 않는 보조 파드를 더 가질 수 있으며, 보조 파드도 세션 전용이고 수명이 세션에 묶인다.
- **달성 가치**: V1

### AC-A3: 세션 종료·동결 시 자원 회수
- **설명**: 세션이 종료되거나 스냅샷으로 동결되면 해당 세션의 data plane pod(워크로드 파드와, 있다면 보조 파드)와 점유 자원(CPU/메모리)이 회수된다.
- **달성 가치**: V2

### AC-A4: 세션 생성과 복원은 호출자의 연결보다 오래 산다
- **설명**: 세션 생성과 스냅샷 복원의 프로비저닝 라운드는 호출자의 HTTP 연결과 분리되어 진행된다. 호출자가 떠나도 라운드는 정해진 상한까지 이어지고, 성공하면 세션은 `active` 로 저장되어 다음 호출이 바로 쓴다.
- **달성 가치**: V5

### AC-A5: 플랫폼은 프롬프트로 하네스를 만들지 않는다
- **설명**: 에이전트 워크로드에서 모델이 받는 입력에 플랫폼이 쓴 문장을 넣지 않는다. 플랫폼이 모델의 동작을 바꾸려 할 때는 프롬프트가 아니라 도구 표면·권한 판정·설정·턴의 경계로 한다. 도구 설명·도구 결과·세션 출력의 안내 줄은 일어난 일과 기능만 적는다.
- **달성 가치**: V8 — 사용자가 고른 작업 환경이, 플랫폼이 몰래 덧씌운 지시 없이 그 CLI·SDK 그대로 동작한다. 플랫폼 보장(V1~V5)은 도구 표면·권한·설정·경계로 지킨다.

## 관련 문서
- [테스트 — 세션 아키텍처 & 격리](../test/architecture.md) — AC 별 완료 조건과 검증 방법
- [`shell-workload.md`](./shell-workload.md) · [`claude-code-workload.md`](./claude-code-workload.md) · [`minimax-code-workload.md`](./minimax-code-workload.md) · [`approval-gate.md`](./approval-gate.md)
- [PRD 이력](./history/architecture.md) — 정리 전 원문과 결정의 근거
