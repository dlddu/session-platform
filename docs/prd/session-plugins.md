# PRD: 세션별 플러그인 선택

> 대상 요구사항: 세션을 만들 때 **그 세션에 설치할 마켓플레이스 플러그인**을 이름으로 지정
> (`claude-code-workload.md` AC-E6·`codex-workload.md` AC-J5·`minimax-code-workload.md` AC-G5의 플러그인 배선 위에 얹히는 세션 축)

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — 세션마다 그 일에 맞는 플러그인(스킬·명령·MCP)을 골라 받는다 (AC-L1이 AC-E1의 선택 축을 플러그인까지 넓힘)

## Acceptance Criteria

### AC-L1: 생성 시 플러그인 선택 — 고른 것만 받고, 세션 수명 동안 고정
- **설명**: 세션 생성 요청은 플랫폼 마켓플레이스의 플러그인 이름 목록을 고를 수 있고, 그 목록이 그 세션이 받는 플러그인의 전부다. 고르지 않으면 어느 타입이든 플러그인 없이 뜬다. 선택은 모델처럼 불변이라 동결·복원을 건너 유지된다.
- **달성 가치**: V8
- **구체화 대상**: AC-E1(·G1·J1·M1)의 타입 선택 — 같은 선택 축을 타입 안의 플러그인까지 넓힌 것. 플랫폼은 플러그인을 대신 고르지 않는다(AC-A5)

## 관련 문서
- [테스트 — 세션별 플러그인 선택](../test/session-plugins.md) — AC 별 완료 조건과 검증 방법
- [`claude-code-workload.md`](./claude-code-workload.md) · [`codex-workload.md`](./codex-workload.md) · [`codex-task-workload.md`](./codex-task-workload.md) · [`minimax-code-workload.md`](./minimax-code-workload.md) · [`architecture.md`](./architecture.md)(AC-A5)
- [PRD 이력](./history/session-plugins.md) — 정리 전 원문, 타입 기본 플러그인을 없앤 결정과 그 근거, 롤백 경계
