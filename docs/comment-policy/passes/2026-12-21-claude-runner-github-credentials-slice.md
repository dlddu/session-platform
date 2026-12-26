# claude-runner · GitHub 자격증명 축 주석 필요성 판정 (2026-12-21)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 L 표면 8행 · **204줄**을
필요성 시험으로 닫았다 — **제거 0줄 · 유지 204줄**.

범위는 **claude-code 러너의 호출 진입부와 GitHub 자격증명 설치 축**이다 —
`data-plane/claude-runner/runner.mjs` 39줄 · `data-plane/claude-runner/runner.test.mjs` 33줄 ·
`data-plane/cmd/agent/agent_cli.go` 34줄 · `data-plane/cmd/agent/credential_proxy_failure_test.go` 6줄 ·
`data-plane/cmd/agent/github_credentials_mcp.go` 64줄 ·
`data-plane/cmd/agent/github_credentials_mcp_test.go` 15줄 ·
`data-plane/cmd/agent/github_credentials_route.go` 9줄 ·
`data-plane/cmd/agent/main_subcommand_test.go` 4줄.

같은 모델의 열린 형제 task 65건의 계획 대조표와 대상 레포의 열린 PR 135건의 head 원장(판정 칸 `완료` 행)
·변경 파일 목록을 전수 대조해, 이 8행이 어느 형제·PR 과도 겹치지 않음을 확인했다(교집합 0).

## 제거 0줄 — 지울 주석이 이 범위에는 없었다

이 8행의 204줄은 **모두** 필요성 시험을 통과했다. 이유를 댈 수 없는 주석 — 선언 재진술, 저장소 문서
재진술, 작업 흔적, 장식 — 은 이 범위에 없었다. 그래서 「사유를 한 문장으로 댈 수 없으면 지운다」의
결과가 지우기가 아니라 유지로 끝났고, 유지의 근거는 아래 묶음별 한 문장에 남겼다.

## 유지 204줄 — 묶음마다 필요 사유 한 문장

| 위치 | 왜 남나 |
| --- | --- |
| `data-plane/claude-runner/runner.mjs` 헤더 | 러너 한 호출이 무엇을 끝내는지(호출 1회 = SDK 턴 1회 · 이 턴이 띄운 백그라운드 작업이 턴 안에서 끝나고 기다림의 상한은 턴 타임아웃뿐 · 질문 대기는 `CLAUDE_RUNNER_QUESTION_WAIT_MS` · 승인 대기는 `CLAUDE_RUNNER_APPROVAL_WAIT_MS` · `--mode monitor` 는 어느 파일로 넘어가는지)는 코드 여러 곳에 흩어 있어 헤더 한 곳에서만 관계가 보인다 |
| 같은 파일의 `transcriptExists` · `checkCli` | SDK 재개 조회가 실패했을 때는 「아직 없다」와 「있다」를 구분할 수 없다는 사실(그래서 resume 을 시도하고 CLI 가 보고하게 둔다), 그리고 SDK 가 구동하는 CLI 와 이미지 속 CLI 가 같은 릴리스여야 하는 이유(다른 버전이면 사설 프로토콜이 어긋난다) — 둘 다 코드 형태로는 보이지 않는 계약 |
| 같은 파일의 승인 훅 주석 | 훅이 `ask` 하나만 내놓는 이유(그대로 두면 자동 분류기가 소유자 모르게 호출을 판정해 버려 질문·승인이 소유자에게 도달하지 않는다)와 정책 거부가 훅이 아니라 `canUseTool` 에 남는 위치, 2026-11-16 실측(선행 도구 사용 프로브) 근거 |
| 같은 파일의 `runTurn` | 대화 ID 를 CLI 가 알려주는 즉시 `onSession` 으로 넘겨야 하는 이유(뒤에서 턴이 실패해도 다음 resume 이 쓸 대화가 남지 않는다) |
| `data-plane/claude-runner/runner.test.mjs` 전체 | 각 주석이 그 단언이 무엇을 잡는지(권한 모드는 플래그가 아니라 러너 소유 · GitHub 자격증명은 사이드카 경로로만 온다 · 사이드카가 없으면 토큰을 요구할 대상이 없다 · 이 턴이 등록한 MCP·플러그인과 세션 것이 아닌 것을 구분한다 · 정책 거부는 거부가 그대로 남는다 · 두 질문은 같은 요청 id 로 묶여 한 결정이 재전달까지 함께 처리된다)를 테스트 이름만으로는 알 수 없는 형태로 고정한다 |
| `data-plane/cmd/agent/agent_cli.go` 전체 | 이 파일이 `claude.go` 와 나누는 경계(실행 모델은 공유하고 CLI 가 결정하는 것만 여기 온다), 그리고 AC-E2·E4·E5·E6·E8·E9·E10 의 어느 요구가 어느 필드·함수에 붙는지 — AC 번호는 코드에 없어서 되짚을 때 이 주석이 유일한 지점이다 |
| `data-plane/cmd/agent/credential_proxy_failure_test.go` 전체 | 무응답 타임아웃을 「닫힌 연결」으로 읽어야 하는 이유(자격증명·업스트림 장애로 오인하면 원인을 잘못 고친다), 연결 실패와 전송 지연 초과의 응답 코드 구분(504 대 502) |
| `data-plane/cmd/agent/github_credentials_mcp.go` 헤더 | 토큰이 대화·출력·텔레메트리에 남지 않게 한 이유와 2026-12-09 결정(인자를 K3s MCP 호출 그대로 통과시킨다), 그리고 발행 결과가 만료·대상·권한만 실린다는 계약 |
| 같은 파일의 서버 이름·타임아웃·토큰 접두사 | 두 CLI 가 같은 서버 이름으로 등록해야 하는 이유(등록된 도구 이름이 달라지면 호출이 놓친다), 타임아웃이 K3s MCP 승인 대기 시간과 같아야 하는 이유(짧으면 승인 전에 끊긴다), 토큰 접두사 목록으로 스크럽해야 하는 이유(오류 문자열이 토큰을 실어 나가지 않게) |
| 같은 파일의 loopback·파일 쓰기·gh 마이그레이션 | 사이드카는 loopback 이라 환경 프록시가 호출을 옮겨가면 안 되는 이유, 토큰이 URL userinfo 와 YAML 스칼라에 들어가므로 토큰 문자집합 밖의 글자가 두 파일의 의미를 바꾸는 이유, 파일 교체는 심볼릭 링크를 따라 쓰지 않고 이름 교체로 하는 이유, gh 의 `config.yml` 에 버전이 없으면 `hosts.yml` 마이그레이션이 토큰으로는 실패해 모든 gh 명령이 죽는 이유 |
| `data-plane/cmd/agent/github_credentials_mcp_test.go` 전체 | 각 테스트가 잡는 것(인자가 K3s MCP 에 그대로 도달하고 결과에는 토큰이 아니라 파일 경로만 나오는 것 · 다른 host 의 항목이 남고 github.com 항목이 하나만 남는 것 · gh 설정이 보존되는 것 · 거부 응답이 토큰 모양을 싣지 않고 아무것도 쓰이지 않는 것 · AC-E9 의 세션 안 경로와 AC-E10 의 지목 경로가 다른 HOME 을 쓰는 것) |
| `data-plane/cmd/agent/github_credentials_route.go` 전체 | AC-E10 경로(다른 세션이 지목하면 이 파드의 사이드카가 발행하고 이 파드 HOME 에 기록한다), 그리고 지원 workload 를 가르는 기준(셸이 있는 타입인지, 사이드카에 토큰이 있는지) |
| `data-plane/cmd/agent/main_subcommand_test.go` 전체 | TestMain 이 테스트 바이너리에 헬퍼 모드를 주는 이유(`go test` 에서 `os.Executable` 이 이 바이너리라 러너를 실제로 돌려 볼 수 있고 reaper 모드가 이미지에서처럼 답해야 한다) |

## 판단이 갈린 것

- **`runner.test.mjs` 의 한국어 훅 주석 8줄을 남겼다.** `runner.mjs` 의 영어 훅 주석과 같은 내용을
  다시 적은 것이니 ② 재진술로 볼 수도 있다. 남긴 이유는 이 8줄이 시험이 무엇을 단언하는지
  말하는 자리이고, 구현 쪽 주석을 지우면 시험이 검증하는 계약의 근거가 함께 사라지기 때문이다.
- **사용법 블록을 남겼다.** `runner.mjs` 헤더의 플래그 나열은 러너의 CLI 사용법이라 문서로
  옮길 수 있지만, 옮길 자리는 `docs/prd/claude-code-workload.md`(AC-E2/E4)이고 그 문서를
  건드리는 일은 이번 슬라이스의 범위 밖이다 — 옮기면 원장과 패스가 아니라 PRD 가 먼저 바뀌어야 한다.

## 코드 동작은 변하지 않았다

이번 패스는 **주석 한 줄도 지우지 않았다**. 주석 줄을 포함한 모든 줄이 판정 전후 바이트 동일하다.
원장 8행의 판정 칸과 판정일·결과 칸만 바뀌고 패스 파일이 하나 생겼다.

## 남는 것

**이 슬라이스 밖이다.** 원장 L 표면의 미판정 잔여와 D·E 표면 잔여는 같은 모델의 다음 판정
슬라이스가 definition 「판정 슬라이스」의 크기 규칙(400줄)을 그대로 이어받는다.
