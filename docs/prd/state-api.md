# PRD: 세션 상태 일관성 & Read/Write API

> 대상 요구사항: ④ ConfigMap(resourceVersion CAS) + Lease 기반 atomic operation, ⑥ 세션 단위 read/write API (상태별 분기), ⑦ 세션 간 자유 전환

## 달성 가치
- **V3 끊김 없는 세션 연속성** — 상태와 무관하게 read/write가 동작
- **V4 자유로운 멀티세션 전환** — 세션 간 이동 보장
- **V5 일관된 세션 상태** — ConfigMap(resourceVersion CAS) + Lease 기반 atomic operation으로 상태 일관성 확보

## Acceptance Criteria

### AC-C1: ConfigMap(resourceVersion CAS) + Lease 기반 atomic 상태 전이
- **설명**: 세션 상태 전이(active ↔ idle ↔ snapshot)와 세션 점유는 ConfigMap 의 resourceVersion compare-and-swap 과 Lease 로 atomic 하게 처리된다. 동일 세션에 대한 동시 요청에서도 단일 승자만 상태를 전이하고, 상태는 control plane 의 모든 replica 에 같게 보인다.
- **달성 가치**: V5

### AC-C2: Read API 상태별 분기
- **설명**: 세션 단위 Read API 는 대상 세션을 먼저 `active` 로 만든 뒤 그 pod 에서 읽는다 — `active` 는 바로, `idle` 은 승격 후, `snapshot` 은 복원 후. read 가 반환하는 내용은 워크로드 타입마다 다르지만 append-only byte offset 커서 규약은 모든 타입이 같다.
- **달성 가치**: V3, V4
- **구체화 대상**: 타입별 read 내용 — AC-D3(`shell`), AC-E3(`claude-code`), AC-F3(게이트 타입의 승인 마커)

### AC-C3: Write API 상태별 분기
- **설명**: 세션 단위 Write API 도 대상 세션을 먼저 `active` 로 만든 뒤 write 를 적용한다 — `snapshot` 세션에 대한 write 도 거부하지 않고 복원 후 적용한다. write 가 반영하는 것은 타입마다 다르지만 비블로킹 반환은 모든 타입이 같다.
- **달성 가치**: V3, V5
- **구체화 대상**: 타입별 write 의미 — AC-D2(`shell`), AC-E2(`claude-code`), AC-F3(게이트 타입)

### AC-C4: 세션 간 자유 전환
- **설명**: 사용자는 보유한 여러 세션 사이를 자유롭게 전환할 수 있다. 전환 대상이 `snapshot` 이면 복원하여 `active` 로, 이미 `active` 면 그대로 접근시킨다. 전환은 워크로드 타입과 무관하게 같게 동작하며 세션 격리를 깨지 않는다.
- **달성 가치**: V4, V3

### AC-C5: pod를 잃은 세션은 not found로 정리된다
- **설명**: `active`·`idle` 세션의 워크로드 pod 가 control plane 모르게 사라지면, control plane 은 pod 가 실제로 없는지 확인한 뒤 세션을 정리하고 404 로 답한다 — 사라진 파드가 자동 아카이브를 올렸으면 지우지 않고 `snapshot` 으로 채택한다. 일시적인 연결 실패로는 세션을 지우지 않는다.
- **달성 가치**: V5
- **구체화 대상**: AC-A3(자원 회수)·AC-B5(자동 아카이브의 채택)

## 관련 문서
- [테스트 — 세션 상태 API](../test/state-api.md) — AC 별 완료 조건과 검증 방법
- [`lifecycle.md`](./lifecycle.md) · [`shell-workload.md`](./shell-workload.md) · [`claude-code-workload.md`](./claude-code-workload.md) · [`approval-gate.md`](./approval-gate.md)
- [PRD 이력](./history/state-api.md) — 정리 전 원문과 결정의 근거
