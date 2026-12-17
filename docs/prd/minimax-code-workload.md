# PRD: 세션 워크로드 — MiniMax Code CLI (minimax-code)

> 대상 요구사항: 세션 워크로드 타입 `minimax-code` — MiniMax Code CLI(`mcode`) 에이전트가 `claude-code` 와 같은 실행 모델(원샷 프롬프트·
> 직렬 큐·커서·대화 연속성·아카이브) 위에서 승인 게이트를 쓰는 타입으로 돈다. 이 문서는 그 위에 얹히는 차이만 적는다.

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — 세션 생성 시 MiniMax 모델로 도는 코딩 에이전트를 고를 수 있게 하고, 선택과 무관하게 V1~V5 보장이 성립한다 (AC-G1)
- **V1 세션 격리** — 공급자·K3s MCP 자격 증명을 도구가 도는 컨테이너 밖에 두고 다른 타입의 자격 증명과 섞지 않으며, 워크로드 파드의 나가는 트래픽을 그 세션 헬퍼 파드로 묶는다 (AC-G3·G5·G6)
- **V2 유휴 자원 회수** — `claude-code` 와 같은 파일시스템 아카이브로 동결·회수 (AC-G4·G6)
- **V3 끊김 없는 세션 연속성** — 대화 문맥·작업 디렉터리·누적 출력이 동결·복원을 건너 보존되고, write/read 가 프롬프트·실행 출력 시맨틱을 따른다 (AC-G2·G4)
- **V4 자유로운 멀티세션 전환** — 전환 후에도 같은 offset 커서로 출력을 이어 읽는다 (AC-G2)

## Acceptance Criteria

### AC-G1: 워크로드 타입 `minimax-code` 선택
- **설명**: 세션 생성 요청은 `minimax-code` 타입을 고를 수 있다. 이 타입은 주 컨테이너 하나의 워크로드 파드와 그 세션 전용 헬퍼 파드로 뜨고, 이미지가 설정되지 않은 배포에서는 생성이 실패한다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-A1의 「실제 세션 워크로드」 — `minimax-code` 갈래 (AC-G2~G6, 그 위에 승인 게이트 AC-F2~F6)

### AC-G2: write = `mcode exec` 1회 실행, read = assistant 메시지 텍스트
- **설명**: write 한 번은 고정된 권한·추론 강도로 `mcode exec` 를 한 번 실행하는 것이고, 큐·바운드·커서·대화 연속성은 `claude-code`(AC-E2~E4)와 같다. read 에는 assistant 메시지 텍스트와 진단 출력만 투영된다.
- **달성 가치**: V3, V4
- **구체화 대상**: AC-C2(read)·AC-C3(write) — AC-E2/E3의 투영 규칙을 이 CLI의 스트림 형식에 맞춘 것

### AC-G3: 공급자 자격 증명은 이 타입 전용 Secret(설정은 전용 ConfigMap), 배치는 AC-F6 헬퍼 파드
- **설명**: 공급자 자격 증명과 설정은 이 타입 전용 Secret·ConfigMap 에 두고, 자격 증명은 헬퍼 파드의 credential-proxy 컨테이너에만 들어간다. 주 컨테이너는 프록시 주소와 placeholder 만 보며, `mcode` 가 읽는 설정은 플랫폼이 기동마다 아카이브 밖에 다시 쓴다.
- **달성 가치**: V1
- **구체화 대상**: AC-A1/A2의 세션 격리 — AC-E6 의 동작 계약을 AC-F6 의 배치로, 다른 공급자 Secret 에 재사용

### AC-G4: 파일시스템 아카이브, 전용 게이트
- **설명**: 동결·복원은 AC-E5 의 파일시스템 아카이브를 그대로 쓰고, 헬퍼 파드와 공유하는 볼륨이 있으면 그 내용도 담는다. 외부 저장소 전송은 이 타입 전용 게이트 뒤에 둔다.
- **달성 가치**: V2, V3
- **구체화 대상**: AC-B1(동결)·AC-B2(복원)·AC-B3(무결성) — `claude-code` 와 같은 메커니즘

### AC-G5: K3s MCP 도구 — 토큰은 헬퍼 파드의 K3s MCP 프록시에만
- **설명**: `minimax-code` 세션도 홈랩 K3s MCP 도구를 쓰고, 그 토큰은 헬퍼 파드의 K3s MCP 프록시 컨테이너에만 둔다. 그 컨테이너가 세션이 고른 플러그인을 비밀 없는 번들로 내놓고, 에이전트는 플러그인을 설치하고 MCP 서버를 `mcode` 의 서버 목록에 등록한다.
- **달성 가치**: V1
- **구체화 대상**: AC-A1/A2의 세션 격리 — AC-E6 의 프록시 계약을 두 번째 상류(K3s MCP)로, AC-F6 의 헬퍼 배치로 재사용

### AC-G6: 헬퍼 파드·egress 경계·승인 게이트 — 승인 게이트의 AC-F2~F6을 그대로, K3s MCP만 예외
- **설명**: 이 타입은 승인 게이트를 쓰고 AC-F2~F6 을 문면 그대로 따른다. 다른 것은 헬퍼 파드에 K3s MCP 프록시 컨테이너가 하나 더 있다는 것, 세션 MCP 를 `mcode` 의 서버 목록으로 등록한다는 것, K3s MCP 도구는 자체 승인 게이트가 있어 세션 승인 게이트를 지나지 않는다는 것이다.
- **달성 가치**: V1, V2
- **구체화 대상**: AC-A1의 「실제 세션 워크로드」가 가질 수 있는 네트워크 경계·보조 파드(AC-A2)·유휴 기준(AC-B1) — 승인 게이트 AC-F2~F6의 적용

## 관련 문서
- [테스트 — MiniMax Code](../test/minimax-code-workload.md) — AC 별 완료 조건과 검증 방법
- [`claude-code-workload.md`](./claude-code-workload.md) · [`approval-gate.md`](./approval-gate.md) · [`repo-access.md`](./repo-access.md) · [`session-plugins.md`](./session-plugins.md)
- [PRD 이력](./history/minimax-code-workload.md) — 정리 전 원문, 결정의 근거와 실측 기록, 남은 일
