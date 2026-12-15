# 2026-12-15 — JS 러너·여정 프로토타입 주석 필요성 판정

> 패스: `rct_20261213-0001` (모델 `tbm_session-platform-comment-necessity`)
> 범위: L 표면 6행 247줄 + E 표면 1행 4줄 = **7행 251줄** (정의 「판정 슬라이스」의 400줄 예산 안)
> 결과: **제거 7줄 · 유지 251줄**

## 제거 목록 — 사유를 댈 수 없는 주석

| 파일 | 주석 | 유형 | 어떤 복원 경로가 이미 이 내용을 말하는가 |
| --- | --- | --- | --- |
| `data-plane/codex-runner/surface.mjs` | `FORBIDDEN_TOOLS is codex-manager's whole exclusion list (AC-J5).` | 선언 재진술 | 바로 아래 `FORBIDDEN_TOOLS` 상수 선언이 같은 내용을 말한다. AC-J5 포인터는 같은 파일의 앞쪽 주석(`codex-manager must have none (AC-J5)`)에 이미 있다. |
| `data-plane/codex-runner/lib.mjs` | `observe returns the notices one notification adds to the session output.` | 선언 재진술 | `observe` 메서드 시그니처와 이름이 같은 내용을 말한다. |
| `data-plane/codex-runner/lib.mjs` | `Try the other layout.` | 코드 흐름 재진술 | 예외 처리 블록이 다른 패키지 레이아웃을 시도한다는 사실 자체를 보인다. |
| `data-plane/codex-runner/runner.mjs` | `#waitForAgents resolves true once no sub-agent is busy, false at the deadline.` | 선언 재진술 | 메서드 이름과 반환식(`!busy`)이 같은 내용을 말한다. |
| `tools/journey-prototype.test.mjs` | `tools/journey-prototype.test.mjs` | 경로 재진술 | 파일 경로가 말해 준다. |
| `tools/journey-prototype.test.mjs` | `첫 행은 헤더` | 코드 재진술 | 표의 첫 행을 건너뛰는 코드가 이미 말한다. |

## 유지 목록 — 필요 사유 한 문장

| 파일 · 묶음 | 주석 수 | 필요 사유 |
| --- | ---: | --- |
| `data-plane/codex-runner/surface.mjs` | 8 | 모델에 어떤 도구를 주는지와 왜 금지하는지(셸·이미지·웹·번들 시스템 스킬)를 말하므로, 지우면 이 파일이 무엇을 막는지 알 수 없다. |
| `data-plane/codex-runner/surface-check.mjs` | 13 | 이 검사가 무엇을 렌더링하고 무엇을 실패시키는지(AC-J5·AC-M1)와 MCP 서버를 포함하지 않는 이유(코덱스는 서버를 기다리지 않는다)를 말하므로, 지우면 검사의 경계를 알 수 없다. |
| `data-plane/codex-runner/lib.mjs` | 85 | AC 포인터와 argv 계약·최소 환경·앱서버 시작 인자·샌드박스 정책·중간 조향 계약·프로토콜 버전 precondition·디렉터리는 아니지만 하위 에이전트 추적 규칙처럼 코드만으로는 보이지 않는 제약을 말하기 때문. |
| `data-plane/codex-runner/runner.mjs` | 63 | 실행 계약(사용법·AC-J2/J3/J5/J8·AC-M1/M2/M4)·디바이스 코드 만료 판단 근거·로그인 파일 위치·originator 유지 이유·조향 창 경합 처리·서브에이전트 대기 정책처럼 결정을 설명하지 않으면 오해가 생기는 지점을 말하기 때문. |
| `data-plane/codex-runner/runner.test.mjs` | 24 | 세 가지가 무엇을 고정하는지(챗 구성에 셸이 없는 것·태스크 구성이 챗 검사를 통과하면 안 되는 것·조향이 프롬프트가 아니라는 것)와 합병 경합·앱서버 알림 방식·턴 미시작 조향 처리를 말하므로, 지우면 단언이 왜 있는지 모른다. |
| `tools/journey-prototype.test.mjs` (L) | 54 | 브라우저로 집행하는 이유(정적 대조로는 배선이 끊긴 버튼을 구분 못 한다)·규약 SSOT 포인터·폐기 식별자 재사용이 drift 라는 사실·백틱 코드스팬 함정·재검토 표기 강도·`data-screen` 제약·미승급 갈래의 상태 구분처럼 교정 비용이 큰 판단을 말하기 때문. |
| `tools/journey-prototype.test.mjs` (E) | 4 | 각 줄 끝 주석이 무엇을 막는지와 왜인지(로컬 페이지 로드 흔들림·장식 폰트 요청·비활성 select 가 의도된 상태·예외 등재 갈래 표시)를 말하기 때문. |

## 원장 재판정 — `완료` 옛 행 되돌림

`control-plane/internal/adapter/k8s/workload_pod.go` · `control-plane/internal/service/workload_pod.go` ·
`data-plane/cmd/agent/monitor_reclaim_test.go` 세 행은 판정 칸이 `완료` 였지만 결과 칸에 `passes/` 링크가
없었다. 「유지는 기록으로 끝난다」 — 유지 사유를 남기지 않은 유지는 판정 완료가 아니다. 근거가 확인될 때까지
판정 칸을 `—` 로 되돌렸다.

## 범위 밖 (이번 패스가 맡지 않은 것)

- `data-plane/claude-runner/*` 227줄 — 열린 형제 `rct_20261104-0006`(status `approved`, PR
  [317](https://github.com/dlddu/session-platform/pull/317))의 변경 파일과 겹친다.
- 그 밖의 미소유 덩어리 — 정의 「판정 슬라이스」의 400줄 예산이 다음 패스에 남긴다.
