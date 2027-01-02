# 테스트 문서: 역할 세션

## 검증 대상 AC
- AC-R1: 생성 시 역할 세션 표시 — 소유자가 쓴 역할을 바꾸지 않고 모델 지시로 받는다 (PRD: 역할 세션)

> 📌 **SUT 설정**: kind e2e 는 어느 타입에도 K3s MCP 토큰을 주지 않고 역할 저장소도 없다. 시나리오 1 은 표시가 **실리는 자리**를,
> 시나리오 2 는 에이전트·러너가 역할을 넘기는 길을 본다 — 둘 다 실 K3s MCP 없이 돈다.

## 테스트 시나리오

### 시나리오 1: 역할 세션 표시가 워크로드 컨테이너에 실리고, 동결·복원을 건너 유지된다
- **사전 조건**: `claude-code`·`codex-task`·`shell` 이미지가 있는 SUT
- **실행 단계**: (a) `claude-code`·`codex-task`·`shell` 각각에 `role: true` 를 주어 세션 생성 → (b) 같은 타입을 `role` 없이 생성 → (c) (a)의 `claude-code` 세션을 동결한 뒤 switch 로 복원 → (d) `minimax-code`·`codex-manager` 에 `role: true` 로 생성
- **기대 결과**: (a) `201`, 응답 `role` 이 `true`. `claude-code`·`codex-task` 워크로드 컨테이너에 `ROLE_SESSION=1` 이 있고 그 밖의 컨테이너에는 없다. (b) 응답에 `role` 이 없고 어느 컨테이너에도 `ROLE_SESSION` 이 없다. (c) 복원된 세션의 `role` 이 `true` 이고 복원 pod 의 워크로드 컨테이너에도 `ROLE_SESSION=1` 이 있다. (d) `400` 이고 세션 목록과 pod 수가 변하지 않는다
- **검증 AC**: AC-R1

### 시나리오 2: 역할 세션의 턴은 역할을 그대로 지시로 받고, 역할을 읽지 못하면 턴이 시작하지 않는다
- **사전 조건**: `role_get` 에 답하는 K3s MCP 대역(사이드카 자리)
- **실행 단계**: (a) 역할 세션의 `claude-code` 에이전트에 프롬프트 셋을 연달아 write → (b) 같은 에이전트에서 대역이 실패를 돌려주게 하고 write → (c) 대역을 되살리고 다시 write → (d) 러너가 SDK·app server 에 넘긴 시스템·개발자 지시를 확인
- **기대 결과**: (a) `role_get` 은 한 번만 불리고, 세 턴 모두 러너 argv 에 `--role-file <상태 디렉터리 옆의 파일>` 이 프롬프트 앞에 있다. (b) 러너가 뜨지 않고 그 턴은 오류로 끝나며, 세션 출력에 역할을 읽지 못해 턴이 시작하지 않았다는 줄이 남는다. (c) `role_get` 을 다시 부르고 턴이 돈다. (d) `claude-code` 는 `claude_code` 프리셋에 역할 원문을 `append` 로, `codex-task` 는 역할 원문을 스레드의 `developerInstructions` 로 받는다 — 원문 앞뒤에 플랫폼 문장이 없다. 역할 세션이 아닌 세션은 프리셋 그대로이고 `developerInstructions` 가 없다
- **검증 AC**: AC-R1


## AC 별 완료 조건

> [PRD](../prd/role-sessions.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 번호는 바꾸지 않는다. 이 절에는 `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-R1 완료 조건

> AC-R1: 생성 시 역할 세션 표시 — 소유자가 쓴 역할을 바꾸지 않고 모델 지시로 받는다

- **1.** `POST /sessions` 는 선택 필드 `role`(불리언)을 받는다. 생략하거나 `false` 면 역할 세션이 아니고, 응답·저장 레코드에 `role` 이 없다.
- **2.** 받는 타입은 `claude-code`·`codex-task`·`shell` 이다. `shell` 은 모델 턴이 없어 역할 없이 시작할 턴도 없으므로 받는다. 그 밖의 타입(`minimax-code`·`codex-manager`)은 역할을 받아 넘기는 길이 없어 조용히 무시하는 대신 pod 를 만들기 전에 400 이다.
- **3.** 표시는 불변 메타데이터다 — 세션 레코드·스냅샷 매니페스트에 저장되고, 동결·복원을 건너 유지되며, 복원 pod 는 그 세션의 표시로 뜬다. 기존 세션 경로로 바꿀 수 없다.
- **4.** 표시가 실리는 자리는 워크로드 컨테이너의 환경 변수 `ROLE_SESSION=1` 이다(`claude-code`·`codex-task`). 표시하지 않은 세션에는 그 변수가 없다.
- **5.** 역할 세션의 에이전트는 파드마다 첫 턴에 K3s MCP 사이드카로 `role_get` 을 인자 없이 한 번 부르고, 결과의 `structuredContent.content` 를 상태 디렉터리 옆 `role-instructions.md` 에 쓴다. 그 파일은 스냅샷 아카이브에 들어가지 않는다 — 복원된 파드는 첫 턴에 다시 읽는다.
- **6.** 읽은 뒤의 턴은 다시 부르지 않고 같은 파일을 쓴다. 역할 내용이 바뀌어도 그 파드가 살아 있는 동안은 처음 읽은 역할로 돈다.
- **7.** 러너는 `--role-file <절대 경로>` 를 받아 그 파일을 읽는다. `claude-code` 러너는 `claude_code` 프리셋의 `append` 에, `codex-task` 러너는 `thread/start`·`thread/resume` 의 `developerInstructions` 에 원문을 그대로 넣는다. 플랫폼은 그 앞뒤에 아무 문장도 보태지 않는다. 대화 기록에 들어가지 않으므로 턴이 쌓여도 역할은 한 번만 선다.
- **8.** 역할을 읽지 못하면(사이드카가 없음, 응답 실패·오류·`isError`, 결과에 역할 내용이 없음, 러너가 파일을 읽지 못함) 그 턴은 모델을 부르지 않고 오류로 끝나며, 세션 출력에 일어난 일만 남는다. 실패는 기억하지 않아 다음 턴이 다시 읽는다.
- **9.** 역할 세션이 아닌 세션은 `role_get` 을 부르지 않고, 러너는 `--role-file` 을 받지 않는다 — 시스템 프롬프트는 프리셋 그대로이고 `developerInstructions` 가 없다. K3s MCP 가 멈춰도 역할 세션이 아닌 세션의 턴은 막히지 않는다.

- **검증 방법**: 각 타입에 `role: true` 를 주어 만든 세션의 응답·레코드에 표시가 있고 워크로드 컨테이너에만 `ROLE_SESSION=1` 이 실리며, 생략한 세션에는 없고, 받지 않는 타입은 400 이고 pod 가 생기지 않으며, 동결 뒤 복원한 세션과 그 pod 가 표시를 유지함을 확인한다. 에이전트가 `role_get` 을 파드마다 한 번 부르고 실패는 다음 턴에 다시 부르며, 역할을 읽지 못한 턴은 러너를 띄우지 않음을, 러너가 원문을 그대로 `append`·`developerInstructions` 로 넘김을 확인한다. 자동화: Go 단위 `control-plane/internal/api/role_test.go`(`TestCreateRoleSession`, `TestRoleSurvivesSnapshotRestoreOverHTTP`), integration `control-plane/test/role_orchestrator_test.go`(`TestRoleSession_WorkloadContainer`), `data-plane/cmd/agent/role_session_test.go`, 러너 단위 `data-plane/claude-runner/runner.test.mjs`·`data-plane/codex-runner/runner.test.mjs`, 가드 `data-plane/cmd/agent/prompt_harness_guard_test.go`(역할의 길이 러너마다 한 줄뿐).
