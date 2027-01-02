# PRD 읽는 법

`docs/prd/` 의 PRD 는 [제품 가치](../values.md)를 이루는 수단을 **Acceptance Criteria(AC) 단위**로 적는다. 넘으면 안 되는 경계는
[제약 문서](../constraints.md)에, AC 를 검증하는 시나리오는 [`docs/test/`](../test/)에, 문서 사이의 연결 상태는
[문서 체계 상태 추적](../doc-tracker/index.md)에 있다.

## 한 PRD 의 모양

- **달성 가치** — 이 PRD 가 기여하는 가치(`V1`…)와 그 방식. 각 AC 는 자신이 구체화하는 상위 AC 의 가치를 상속한다.
- **적용 제약** — 이 PRD 에서 실제로 경계에 걸리는 제약(`C1`…). 범위가 「전체」인 제약은 적지 않아도 적용된다.
- **AC** — `### AC-<문자><번호>: <이름>` 헤딩 하나가 AC 하나다. 각 AC 는 **설명**, **달성 가치**, **구체화 대상**을 갖는다.
  AC 를 만족하는 완료 조건(번호 항목)과 검증 방법은 PRD 에 적지 않고 그 PRD 의 테스트 문서 「AC 별 완료 조건」에 둔다. 집계는 이 헤딩을 센다([집계 규칙](../doc-tracker/index.md#집계-규칙--ac-테스트-커버)).

## 본문은 지금의 계약만 적는다

계약이 바뀌면 **본문을 고쳐 쓴다.** 옛 조항 위에 보완·개정 단락을 덧붙이지 않는다 — 덧붙인 단락이 쌓이면 지금의 계약은 단락들을
최신부터 거꾸로 적용해야 읽히고, 제목과 본문이 서로 다른 시점을 말하게 된다. 고치기 전의 문장은 아래 이력에 남는다.

## 계약이 아닌 문장은 적지 않는다

본문의 문장은 모두 지금 지켜지는 조건이어야 한다. 다음은 조건이 아니므로 PRD 에 두지 않는다.

| 적지 않는 것 | 두는 곳 |
|---|---|
| 아직 정하지 않은 것 | 설계 문서의 열린 질문 |
| 플랫폼이 할 수 없는 것(한계) | 설계 문서 |
| 여러 조건을 모아 다시 말하는 요약 | 두지 않는다 — 조건은 제자리에 한 번 |
| 퇴역 자리표시(퇴역한 항목·AC 의 한 줄, 퇴역 표) | 이력 |

## 번호는 바꾸지 않는다

코드·테스트·주석·e2e 등재표·상태 추적이 AC 번호, AC 의 완료 조건 번호(「AC-N13 9번」 — 테스트 문서 「AC 별 완료 조건」), 테스트
시나리오 번호로 가리킨다.

- 항목은 **번호마다 같은 주제**를 지금의 답으로 적는다. 다른 주제로 번호를 다시 쓰지 않는다.
- 주제째 없어진 항목과 퇴역한 AC 는 뺀다. 번호는 비워 두고 **다시 쓰지 않는다.** 무엇이었는지는 이력에 있다.
- 항목 번호는 `- **3.**` 처럼 글자로 적는다. 마크다운 번호 목록은 빈 번호를 당겨 다시 매기기 때문이다.

## 이력

정리하기 전의 원문 — 옛 조항, 보완·개정·퇴역 단락, 퇴역한 AC 의 본문 — 은 [`history/`](history/) 에 PRD 마다 한 파일로 **그대로**
둔다(파일 위치 때문에 상대 링크 경로만 바뀐다). 이력 파일은 고치지 않는다. 결정의 날짜와 사유는 이력 파일과 상태 추적의 월별
변경 이력에 있다.

| PRD | 지금의 계약만 적도록 정리 | 이력 |
|-----|--------------------------|------|
| [매니저 작업 체계](manager-work-system.md) | 2026-12-13 | [history/manager-work-system.md](history/manager-work-system.md) |
| [세션 워크로드 — 클로드 코드 CLI](claude-code-workload.md) | 2026-12-15 | [history/claude-code-workload.md](history/claude-code-workload.md) |
| [세션 워크로드 — Codex 매니저용](codex-workload.md) | 2026-12-15 | [history/codex-workload.md](history/codex-workload.md) |
| [승인 게이트 — 워크로드 타입이 갖추는 보호 장치](approval-gate.md) | 2026-12-15 | [history/approval-gate.md](history/approval-gate.md) |
| [세션 아키텍처 & 격리](architecture.md) | 2026-12-15 | [history/architecture.md](history/architecture.md) |
| [세션 라이프사이클 & 워크로드별 스냅샷](lifecycle.md) | 2026-12-15 | [history/lifecycle.md](history/lifecycle.md) |
| [세션 상태 일관성 & Read/Write API](state-api.md) | 2026-12-15 | [history/state-api.md](history/state-api.md) |
| [세션 워크로드 — 인터랙티브 쉘](shell-workload.md) | 2026-12-15 | [history/shell-workload.md](history/shell-workload.md) |
| [비공개 레포 접근 — 허용 목록과 접근 요청](repo-access.md) | 2026-12-15 | [history/repo-access.md](history/repo-access.md) |
| [세션 워크로드 — MiniMax Code CLI](minimax-code-workload.md) | 2026-12-15 | [history/minimax-code-workload.md](history/minimax-code-workload.md) |
| [세션 워크로드 — Codex 작업용](codex-task-workload.md) | 2026-12-15 | [history/codex-task-workload.md](history/codex-task-workload.md) |
| [에이전트 인증 풀](agent-auth-pool.md) | 2026-12-15 | [history/agent-auth-pool.md](history/agent-auth-pool.md) |
| [멀티테넌시 — 테넌트별 워크로드 타입과 세션 목록](multitenancy.md) | 2026-12-15 | [history/multitenancy.md](history/multitenancy.md) |
| [세션별 플러그인 선택](session-plugins.md) | 2026-12-15 | [history/session-plugins.md](history/session-plugins.md) |
| [세션 스케줄러 — 나중에·반복해서 도는 프롬프트](session-scheduler.md) | 2026-12-15 | [history/session-scheduler.md](history/session-scheduler.md) |
| [drop 파일 전달](drop-file-share.md) | 2026-12-15 | [history/drop-file-share.md](history/drop-file-share.md) |
| [역할 세션](role-sessions.md) | 2026-12-31 (처음부터 이 모양) | 없음 |

2026-12-15 에 모든 PRD 가 이 모양이 됐다. CI 의 `scripts/check-prd-shape.py` 가 `docs/prd/` 의 모든 PRD 에 대해 이 문서의 모양을
검사한다 — AC 칸(설명·달성 가치·구체화 대상), 보완·퇴역 표시와 미결정 문장의 부재, AC 하나의 길이 상한, 짝 테스트 문서의
「AC 별 완료 조건」. 새 PRD 는 처음부터 이 모양으로 쓰고 짝 테스트 문서를 함께 둔다. 이 표는 이력 파일이 있는 PRD 의 목록이다.
