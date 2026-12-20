# PRD: 세션 워크로드 — Codex 작업용 (codex-task)

> 대상 요구사항: 세션 워크로드 타입 `codex-task` — 짧은 작업 세션을 여럿 띄우는 Codex 에이전트. `codex-manager`(`codex-workload.md`)의
> 러너·투영·플러그인 배선을 그대로 쓰고, `claude-code` 와 같은 권한 수준(셸·파일 편집·네트워크)으로 돌며, 로그인은 인증 풀의 슬롯에 둔다.

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — ChatGPT 구독으로 도는 코딩 에이전트를 고를 수 있게 하고, 모델·추론 수준을 세션마다 정한다 (AC-M1·M4)
- **V3 끊김 없는 세션 연속성** — 대화·작업 디렉터리는 세션 아카이브에, 로그인은 슬롯에 보존된다 (AC-M2·M3)
- **V1 세션 격리** — 실행 경계는 세션 전용 파드이고, 슬롯은 한 번에 한 세션만 쓰며, GitHub 자격 증명은 필요할 때 단명 토큰으로만 받는다 (AC-M1·M5, AC-N2)
- **V2 유휴 자원 회수** — 다른 에이전트 타입과 같은 파일시스템 아카이브로 동결·회수한다 (AC-M3)

## Acceptance Criteria

### AC-M1: 워크로드 타입 `codex-task` — claude-code 수준의 도구 표면
- **설명**: 세션 생성 요청은 `codex-task` 타입을 고를 수 있다. 파드는 `codex-manager` 와 같은 모양에 슬롯 PVC 를 더하고, 도구 표면은 `claude-code` 에 맞춰 셸과 파일 편집을 켜되 그 밖의 Codex 부가 기능은 끈다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-A1의 「실제 세션 워크로드」 — `codex-task` 갈래 (AC-M2~M5)

### AC-M2: 로그인은 슬롯의 `auth.json`, 빈 슬롯은 첫 프롬프트에서 device code
- **설명**: 이 타입의 ChatGPT 로그인은 세션이 임대한 풀 슬롯에 있다. 빈 슬롯을 받은 세션은 첫 프롬프트에서 device code 로그인을 안내하고, 그 로그인이 슬롯에 남아 같은 슬롯을 받는 다음 세션은 로그인하지 않는다.
- **달성 가치**: V3
- **구체화 대상**: AC-J3(로그인)을 「세션 HOME」에서 「풀 슬롯」으로 옮긴 것, AC-N4

### AC-M3: 파일시스템 아카이브, 로그인 제외, 전용 게이트
- **설명**: 동결·복원은 `codex-manager` 와 같은 파일시스템 아카이브이되 로그인 파일은 아카이브에 넣지 않는다. 외부 저장소 전송은 이 타입 전용 게이트 뒤에 두고, 동결이 커밋되면 슬롯을 반납한다.
- **달성 가치**: V2, V3
- **구체화 대상**: AC-B1·B2·B3, AC-N3

### AC-M4: 모델과 추론 수준을 세션마다 정한다
- **설명**: 생성 요청은 모델과 추론 수준(`reasoningEffort`)을 고를 수 있고, 둘 다 생성 때 고정되어 동결·복원을 건너 유지된다. 고르지 않으면 배포의 기본값, 그것도 없으면 모델의 기본값을 쓴다.
- **달성 가치**: V8
- **구체화 대상**: AC-E8(세션 추론 수준)의 `codex-task` 값

### AC-M5: GitHub 단명 토큰 설치 도구 — claude-code의 AC-E9와 같은 서버
- **설명**: K3s MCP 사이드카가 토큰을 가진 `codex-task` 파드에는 `claude-code` 의 AC-E9 와 같은 GitHub 토큰 설치 MCP 서버가 등록된다. 에이전트는 이 도구로 받은 단명 토큰을 git·gh 설정 파일에 넣어 셸에서 쓴다.
- **달성 가치**: V1
- **구체화 대상**: AC-E9(claude-code)의 `codex-task` 배선, AC-J6의 토큰 배치

## 관련 문서
- [테스트 — Codex 작업용](../test/codex-task-workload.md) — AC 별 완료 조건과 검증 방법
- [`codex-workload.md`](./codex-workload.md) · [`claude-code-workload.md`](./claude-code-workload.md) · [`agent-auth-pool.md`](./agent-auth-pool.md) · [`session-plugins.md`](./session-plugins.md) · [`session-scheduler.md`](./session-scheduler.md)
- [PRD 이력](./history/codex-task-workload.md) — 정리 전 원문과 결정 사항의 근거
