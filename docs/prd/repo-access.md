# PRD: 비공개 레포 접근 — 허용 목록과 접근 요청 (repo-access)

> 대상 요구사항: 세션 MCP의 `git_clone`이 **사람이 레포 단위로 허락한 비공개 GitHub 레포**를 받을 수 있게 하고,
> 그 허락(허용 목록)을 control plane이 보관·관리하며, 세션이 허락을 **요청**할 수 있게 한다.
> 적용 대상은 세션 MCP가 있는 타입 — 승인 게이트를 쓰는 타입(지금은 `minimax-code`)이다.

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — 게이트가 걸린 에이전트 세션이 공개 레포에 묶이지 않고, 작업자가 고른 비공개 레포 위에서도 일할 수 있게 함 — 읽기만이 아니라 그 레포에 결과를 되돌려 쓰는 것까지 (AC-H5·H6)
- **V1 세션 격리** — 비공개 레포 자격 증명은 레포 하나·호출 한 번(클론은 읽기, 푸시는 쓰기)으로 좁혀 워크로드 파드 밖에서만 쓰고, 허락되지 않은 레포에는 어떤 경로로도 닿지 않게 함 (AC-H3·H5·H6)
- **V1 세션 격리 (관리 경계)** — 무엇을 열지는 배포의 인그레스 인증을 지난 사람만 정하고, 세션은 요청만 남길 수 있음 (AC-H2·H4)

## Acceptance Criteria

### AC-H1: 허용 목록 저장 — control plane의 SQLite, 단일 replica opt-in
- **설명**: 허용 목록과 대기 중인 접근 요청은 control plane 이 SQLite 파일 하나에 보관한다. 항목은 GitHub 레포 하나(`owner/repo`)다. 저장소는 opt-in 이고, 켠 배포는 control plane 을 replica 1개로 운영하며 파일을 영속 볼륨에 둔다.
- **달성 가치**: V1 (AC-H2·H5의 기반)
- **구체화 대상**: AC-C1(상태 공유)의 이 기능 한정 예외

### AC-H2: 관리 API와 화면 — 배포의 인그레스 인증(Authelia forward-auth) 뒤에서
- **설명**: control plane 은 허용 목록과 대기 요청을 관리하는 API 와 SPA 화면을 낸다. 이 경로에는 control plane 자체의 로그인이 없고, 배포가 인그레스에 건 forward-auth 를 지난 사용자 모두가 관리 권한을 가진다.
- **달성 가치**: V1

### AC-H3: 헬퍼 파드 → control plane 내부 API — 서비스 어카운트 토큰으로 신원 확인
- **설명**: 세션 MCP 는 control plane 의 내부 API 로 레포가 허용 목록에 있는지 묻고 접근 요청을 남긴다. 신원은 그 컨테이너에만 마운트되는 control plane audience 의 서비스 어카운트 토큰으로 확인하고, 내부 API 는 허용 목록을 바꾸지 못한다.
- **달성 가치**: V1
- **구체화 대상**: AC-F2·F6(헬퍼 파드의 자격 증명 자리)

### AC-H4: 접근 요청 도구 — 승인 게이트 대신 control plane의 사람 결정
- **설명**: 세션 MCP 는 레포 접근을 요청하는 도구를 낸다. 이 도구는 control plane 에 대기 항목을 남길 뿐 아무것도 열지 않으므로 승인 게이트를 거치지 않고, 그 항목을 허락할지는 사람이 control plane 에서 정한다.
- **달성 가치**: V1, V8
- **구체화 대상**: 세션 MCP 도구 표면 규칙 R1 의 명시적 예외

### AC-H5: 비공개 `git_clone` — 허용 목록 + 헬퍼 파드가 발급한 단명 토큰
- **설명**: 허용 목록이 있는 배포에서 `git_clone` 은 허용 목록에 있는 GitHub 레포만 받고, 그 판정이 승인 게이트를 대신한다. 헬퍼 파드가 그 레포 하나·읽기 권한의 단명 토큰을 발급받아 클론 한 번에만 쓰며, 목록에 없는 레포는 공개 레포라도 받지 않는다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-F3·F5·F6

### AC-H6: `git_push` — 허용 목록 레포로 브랜치 하나를 fast-forward
- **설명**: 허용 목록이 있는 배포에서 세션 MCP 는 `git_clone` 이 만든 클론의 브랜치 하나를 그 origin 에 fast-forward 로만 미는 `git_push` 를 낸다. 문은 클론과 같은 허용 목록이고, 쓰기 토큰은 그 레포 하나·푸시 한 번에만 쓰이며 에이전트가 쓴 git 설정을 읽는 프로세스에 닿지 않는다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-F3·F5·F6

## 관련 문서
- [테스트 — 비공개 레포 접근](../test/repo-access.md) — AC 별 완료 조건과 검증 방법
- [`approval-gate.md`](./approval-gate.md) · [`minimax-code-workload.md`](./minimax-code-workload.md) · [세션 MCP 도구 표면](../session-mcp-tool-surface.md)
- [PRD 이력](./history/repo-access.md) — 정리 전 원문, 결정 사항과 그 근거, 남은 일
