# 2026-12-31 역할 세션 축 주석 필요성 판정

- 대상 파일: data-plane/cmd/agent/role_session.go · data-plane/cmd/agent/role_session_test.go · control-plane/internal/api/role_test.go · control-plane/test/role_orchestrator_test.go
- 표면: L(줄머리 주석) 4행 30줄 — D·E 표면은 이 네 파일에 없다
- 판정일: 2026-12-31 · task: rct_20261127-0001 · 모델: tbm_session-platform-comment-necessity
- 기준선: origin/main aaa9e9f (#617 역할 세션) — 턴 티켓 축 PR(#387) head 위에 main 을 얹은 뒤 재측정

## 제거 목록 — 선언 재진술·사본 주석 (5줄)

| 위치 | 부류 | 사유 |
| --- | --- | --- |
| roleSessionEnv 상수 위 doc | 선언 재진술 | 상수 이름이 「역할 세션 환경변수」를 말하고 값이 ROLE_SESSION 이라 무슨 표식인지는 코드만 봐도 알 수 있다. AC-R1 표기는 저장소 문서 재진술이다. |
| roleGetTool 상수 위 doc | 선언 재진술 | 「이름이 말하는 도구를 돌려준다」를 그대로 옮겨 적은 것이고, 그 값(role_get)이 무엇을 부르는지는 호출 지점이 말한다. |
| roleSessionFromEnv 함수 doc | 선언 재진술 | 함수 이름과 반환형이 「환경변수에서 온 역할 소스」를 말하고, 역할 세션이 아니면 nil 인 조건은 바로 아래 코드가 말한다. |
| roleServer 테스트 헬퍼 doc | 선언 재진술 | 헬퍼 이름과 시그니처(status·contentType·reply 를 받아 httptest.Server 와 호출 횟수 카운터를 돌려준다)가 이미 말한다. |
| TestRoleIsReadOnceAndKeptForEveryTurn 앞 doc | 선언 재진술 | 테스트 이름이 「역할은 한 번 읽고 모든 턴에 유지된다」를 그대로 말한다. |

제거 5줄 · 유지 25줄.

## 유지 목록 — 필요 사유 (묶음마다 한 문장)

| 묶음 | 필요 사유 |
| --- | --- |
| roleSessionEnv 동기화 주석 | 환경변수 이름이 data-plane 과 control-plane/adapter/k8s 두 지점에 따로 박혀 있어 한쪽만 고치면 role 세션 표식이 통째로 사라지는데, 그 동기화 의무는 코드 형태만으로는 드러나지 않는다. |
| roleFileFlag doc | 이 플래그를 받는 쪽이 claude-runner 와 codex-runner 두 러너이므로 하나만 고치면 다른 러너에서 역할이 빠진다 — 무엇이 함께 바뀌어야 하는지는 코드만으로는 드러나지 않는다. |
| roleFileName doc | 파일을 state 디렉터리 안이 아니라 옆에 두는 이유는 그 안의 아카이브가 파일을 실어 보내 새 pod 가 옛 역할을 물려받지 않게 하려는 것이고, 그 배치가 왜 그런지는 코드만으로는 드러나지 않는다. |
| roleInstructions doc | 역할을 한 번만 읽어 모든 턴에 쓰는 것은 읽은 버전이 세션 시작 시점의 것으로 고정돼야 하고 그래야 프로바이더의 프롬프트 캐시가 유지되기 때문이다 — 매 턴 다시 읽는 구현이 왜 틀린지는 코드 형태만으로는 드러나지 않는다. |
| roleInstructions.path doc | 읽기 실패를 기억하지 않아야 다음 턴이 다시 시도하고, 기억하면 한 번의 실패가 세션 내내 읽기 실패로 남는다 — 그 계약은 코드 형태만으로는 드러나지 않는다. |
| roleInstructions.readRole doc | 이 호출은 스스로 인증하지 않고 사이드카가 K3s MCP 베어러와 이 세션 id 를 붙이며, 답은 그 id 에 묶인 역할이다 — 그 인증 경로가 코드만으로는 드러나지 않는다. |
| withRoleFile doc | 역할 플래그를 argv 의 옵션 구분자 앞에 넣어야 프롬프트 문자열이 플래그 자리로 파싱되지 않는다 — 그 순서 계약이 코드 형태만으로는 드러나지 않는다. |
| TestRoleSessionTurns 앞 doc | 테스트 이름이 무엇을 막는지 말하지 않으므로, 이 시험이 「역할이 턴에 실리는 것」과 「역할을 읽지 못하면 러너를 띄우지 않는 것」을 함께 지킨다는 사실을 읽는 사람은 알 수 없다. |
| TestCreateRoleSession 앞 doc | 역할을 앞에 못 쓰는 타입은 pod 가 생기기 전에 요청을 거절한다는 계약이 테스트 이름만으로는 드러나지 않는다. |
| TestRoleSurvivesSnapshotRestoreOverHTTP 앞 doc | 스냅샷이 모델처럼 역할 표시를 그대로 보존하고 복원 pod 도 role 세션으로 다시 프로비저닝된다는 사실이 코드만으로는 드러나지 않는다. |
| TestRoleSession_WorkloadContainer 앞 doc | 실제 client-go 오케스트레이터 시험에서 표시가 **읽는 타입의** workload 컨테이너에만 닿아야 한다는 계약(다른 컨테이너에는 가지 않는다)이 테스트 이름만으로는 드러나지 않는다. |

## 이후의 증분 재판정

- 이 패스 이후 네 파일의 주석이 바뀌면 다음 패스에서 증분 재판정한다.
- 2026-12-31 재측정: 턴 티켓 축 PR(#387) head 5b549dd 위에 origin/main aaa9e9f 를 병합하고 역할 세션 축 4행을 함께 판정했다 — role_session.go 16줄 · role_session_test.go 2줄 · role_test.go 5줄 · role_orchestrator_test.go 2줄.
