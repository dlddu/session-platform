# PRD: 세션 워크로드 — 클로드 코드 CLI

> 대상 요구사항: 세션 워크로드 타입 `claude-code`. write 한 번이 프롬프트 한 번의 실행이 되고, 출력은 offset 커서로 이어 읽으며,
> 대화와 작업 디렉터리는 세션 안에서 이어지고 동결·복원을 건넌다. 공급자·K3s MCP·GitHub 자격 증명은 모델의 대화 밖에 둔다.

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — 세션 생성 시 워크로드 타입과 추론 수준을 고르고, 선택과 무관하게 V1~V5 보장이 성립한다 (AC-E1·E8)
- **V1 세션 격리** — 에이전트 실행과 자격 증명을 세션 전용 워크로드 파드에 가둔다 (AC-A1/A2 구체화, AC-E6·E7·E9·E10)
- **V2 유휴 자원 회수** — 파일시스템 아카이브로 동결·회수한다 (AC-B1의 타입별 경로, AC-E5)
- **V3 끊김 없는 세션 연속성** — 대화 기록·작업 디렉터리·출력을 보존하고 write/read를 프롬프트·실행 출력으로 정한다 (AC-B2/B3·C2/C3 구체화, AC-E2~E5)
- **V4 자유로운 멀티세션 전환** — 전환 뒤에도 같은 offset 커서로 출력을 이어 읽는다 (AC-C2 구체화, AC-E3)

## Acceptance Criteria

### AC-E1: 세션 워크로드 타입 선택
- **설명**: 세션 생성 요청이 워크로드 타입을 고르고, 타입은 세션 수명 동안 바뀌지 않는다. 생략하면 `shell` 이다. 하나의 세션은 타입 하나를 갖고, control plane 은 타입에 맞는 data plane 워크로드로 파드를 만든다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-A1의 「실제 세션 워크로드」 — 타입별로 갈린다 (AC-D1은 `shell`, AC-E1~E10은 `claude-code`)

### AC-E2: write = 프롬프트 1회 실행
- **설명**: `claude-code` 세션의 write 는 프롬프트이고, 세션 파드 안에서 Claude Agent SDK 러너의 실행 한 번이 된다. 실행은 원샷이고 한 세션 안에서 직렬이며, write 는 완료를 기다리지 않는다. 모든 턴은 `auto` 권한 모드이고, 정해지지 않은 도구 요청은 플랫폼이 판정한다. 턴은 사람의 질문 답과 소유자의 도구 승인을 그 턴 안에서 기다릴 수 있다.
- **달성 가치**: V3
- **구체화 대상**: AC-C3(Write API 상태별 분기)의 write — `claude-code` 타입 버전

### AC-E3: read/stream = 실행 중 출력, offset 커서 기반 델타
- **설명**: `claude-code` 세션의 출력은 쉘 타입(AC-D3)과 같은 append-only offset 커서 규약을 따른다. 실행이 끝나기 전에도 확정된 출력이 stream 으로 오고, write 마다 입력과 출력이 turn 마커로 갈린다. 발급한 커서는 출력 한도·복원·컨테이너 재시작을 건너 유효하다.
- **달성 가치**: V3, V4
- **구체화 대상**: AC-C2의 JSON read와 같은 보존 커서를 쓰는 `claude-code` 실행 출력

### AC-E4: 대화 연속성 = pod에 지속되는 대화 기록
- **설명**: 같은 세션의 연속된 write 는 하나의 이어지는 대화다. N번째 프롬프트는 앞서 성공한 프롬프트·응답을 문맥으로 갖고, 세션의 작업 디렉터리는 실행 사이에 유지된다.
- **달성 가치**: V3

### AC-E5: 파일시스템 아카이브 기반 동결·복원
- **설명**: 유휴 한계에 닿은 `claude-code` 세션은 작업 디렉터리·대화 기록·누적 출력을 아카이브해 외부 저장소에 두고 파드를 회수한다. 재접근하면 새 파드에 복원해 동결 전 문맥과 커서 위에서 이어진다.
- **달성 가치**: V2, V3
- **구체화 대상**: AC-B1(동결)·AC-B2(복원)·AC-B3(무결성) — 메커니즘은 모든 타입이 이 아카이브이고, 타입마다 다른 것은 보존 대상이다(`shell` AC-D4 · `claude-code` 이 AC · 게이트를 쓰는 타입 AC-F5)

### AC-E6: 공급자 자격 증명은 credential-proxy sidecar, K3s MCP 토큰은 k3s-mcp-proxy sidecar, 플랫폼 모델은 optional ConfigMap
- **설명**: 자격 증명은 플랫폼 Secret 에, 자격 증명이 아닌 설정은 ConfigMap 에 둔다. 게이트웨이 모드에서 공급자 토큰은 loopback credential-proxy 사이드카에만, K3s MCP 토큰은 loopback k3s-mcp-proxy 사이드카에만 들어가고, CLI·도구가 도는 주 컨테이너와 세션 출력에는 어떤 토큰도 없다. 단 구독 모드(AC-E7)는 예외다 — 주 컨테이너가 그 Secret 의 `oauth-token` 을 받는다. 모델은 생성 시 고정되고, 생략하면 플랫폼 기본값을 따른다.
- **달성 가치**: V1

### AC-E7: 공급자 인증 모드 — Claude 구독(OAuth 토큰) 또는 게이트웨이
- **설명**: `claude-code` 의 공급자 인증은 control plane 설정이 고른다 — Claude 구독(장기 OAuth 토큰, 운영 기본) 또는 게이트웨이(AC-E6의 credential-proxy). 구독 모드는 인증 풀을 쓰지 않고, 주 컨테이너가 OAuth 토큰을 받는다.
- **달성 가치**: V3, V1
- **구체화 대상**: AC-E6(공급자 자격 증명 배치)를 구독 계정에 맞춘 것

### AC-E8: 세션 추론 수준(`reasoningEffort`) — 생성 시 고정
- **설명**: 세션 생성 요청은 추론 수준을 고를 수 있고, 그 값은 세션 수명 동안 고정되어 모든 실행에 적용된다. 이 필드를 받지 않는 타입에 주면 거절된다.
- **달성 가치**: V8
- **구체화 대상**: AC-E1(타입 선택)과 같은 축 — 생성 시 고르는 작업 환경에 추론 수준을 더한 것

### AC-E9: GitHub 단명 토큰은 대화를 거치지 않고 git·gh 설정 파일로 들어간다
- **설명**: K3s MCP 사이드카가 토큰을 가진 세션에서 모델은 도구 하나로 단명 GitHub 토큰을 발급받아 git·gh 설정 파일에 설치한다. 토큰은 도구 결과·대화·세션 출력·텔레메트리에 남지 않는다.
- **달성 가치**: V1
- **구체화 대상**: AC-E6(자격 증명 배치) — 사이드카의 K3s MCP 토큰으로 얻는 2차 자격 증명도 모델 컨텍스트 밖에 둔 것

### AC-E10: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다
- **설명**: 공개 API 로 `claude-code`·`codex-task` 세션 하나를 지목하면, 그 세션의 파드가 자기 K3s MCP 사이드카로 단명 GitHub 토큰을 받아 자기 git·gh 설정에 설치한다. 부른 쪽은 토큰을 받지 않는다.
- **달성 가치**: V1
- **구체화 대상**: AC-E9(같은 설치를 세션 자신이 부르는 경로)와 AC-E6의 토큰 배치

## 관련 문서
- 테스트: [`test/claude-code-workload.md`](../test/claude-code-workload.md) — AC 별 완료 조건과 검증 방법
- 같은 상위 AC 의 다른 타입: [`shell-workload.md`](shell-workload.md)(AC-D1~D5) · [`minimax-code-workload.md`](minimax-code-workload.md)(AC-G1~G6) · 승인 게이트 [`approval-gate.md`](approval-gate.md)
- 이력: [`history/claude-code-workload.md`](history/claude-code-workload.md) — 2026-12-15 정리 전 원문
