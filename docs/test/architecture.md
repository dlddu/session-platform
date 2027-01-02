# 테스트 문서: 세션 아키텍처 & 격리

## 검증 대상 AC
- AC-A1: Control plane / data plane 분리 (PRD: 세션 아키텍처 & 격리)
- AC-A2: 세션당 전용 워크로드 Pod (PRD: 세션 아키텍처 & 격리)
- AC-A3: 세션 종료·동결 시 자원 회수 (PRD: 세션 아키텍처 & 격리)

## 검증 대상 제약

- C1: 플랫폼은 모델 입력에 자기 문장을 넣지 않는다 ([제약 문서](../constraints.md))
- C6: 워크로드 타입의 속성은 타입 카탈로그 한 곳에서 선언한다 ([제약 문서](../constraints.md))

## 상시 검사

- C1: CI 단위 테스트 `data-plane/cmd/agent/prompt_harness_guard_test.go`(`TestNoPromptHarnessInPlatformSources`, `TestToolDescriptionsStateFunctionOnly`) — 플랫폼 소스에 지시 키·시스템 프롬프트 덧붙이기·`CLAUDE.md`·`AGENTS.md`·MCP `instructions`가 없고 도구 설명에 지시 문장이 없음
- C6: CI 단위 테스트 `control-plane/internal/session/workload_catalog_test.go`(`TestWorkloadTypeCatalogMatchesValidation` 등 — 카탈로그와 타입 검증·모델·플러그인·승인 게이트 판정이 어긋나지 않음)와 `control-plane/internal/adapter/k8s/workload_pod_profile_test.go`(파드 구성의 타입별 차이는 `workloadPodProfiles` 밖에서 타입 이름으로 비교하지 않음, 카탈로그와 프로필 표가 같은 타입 목록)

## 테스트 시나리오

### 시나리오 1: 세션 생성 시 data plane pod 기동
- **사전 조건**: control plane 정상 기동, 클러스터에 가용 자원 존재
- **실행 단계**: control plane API로 세션 1개 생성 요청
- **기대 결과**: 전용 data plane 워크로드 파드 1개가 기동되고, control plane 프로세스 내에는 세션 워크로드가 없음
- **검증 AC**: AC-A1

### 시나리오 2: 세션-워크로드 파드 1:1 매핑 및 격리
- **사전 조건**: 클러스터 정상
- **실행 단계**: 세션 3개 생성 → pod 목록 확인 → 세션 2의 워크로드 파드를 강제 종료
- **기대 결과**: 고유 워크로드 파드 3개 존재(1:1), 세션 2 종료가 세션 1·3에 영향을 주지 않음
- **검증 AC**: AC-A2

### 시나리오 2-1: 보조 파드도 세션 전용
- **사전 조건**: 보조 파드를 갖는 타입(승인 게이트를 쓰는 타입 — `minimax-code`) 세션 2개 — 세션마다 워크로드 파드 1 + 헬퍼 보조 파드 1(세션 MCP·credential-proxy와 타입이 더한 컨테이너)
- **실행 단계**: 두 세션의 pod 목록을 라벨로 조회 → 각 세션의 헬퍼 보조 파드와 그 컨테이너 둘 식별 → 한 세션을 삭제
- **기대 결과**: 보조 파드가 세션마다 별개로 존재하고 두 세션이 같은 보조 파드를 공유하지 않음. 세션 삭제 시 그 세션의 파드 둘이 함께 사라지고 다른 세션의 파드는 남음. 1:1 매핑 진술은 워크로드 파드 기준으로 계속 성립
- **검증 AC**: AC-A2 (AC-F4 구체화)

### 시나리오 3: 동결 시 자원 회수
- **사전 조건**: active 세션 1개와 그 세션의 pod(워크로드 파드, 타입에 따라 보조 파드)가 존재
- **실행 단계**: 해당 세션을 스냅샷으로 동결(또는 종료)
- **기대 결과**: 대상 세션의 pod가 모두 제거되고 클러스터 가용 자원이 회복됨
- **검증 AC**: AC-A3

### 시나리오 4: 플랫폼은 모델 입력에 자기 문장을 넣지 않는다
- **사전 조건**: 에이전트 타입 세션(`claude-code`, `codex-manager`) 각 1개. `codex-manager`은 로그인을 마친 세션
- **실행 단계**: (a) 프롬프트 하나를 write한다 → (b) 세션 안에서 1분 뒤 실행되는 예약을 건다(`codex-manager`) → (c) 오래 도는 백그라운드 작업이나 하위 에이전트를 띄우는 프롬프트를 write한다 → (d) 모델이 받은 입력을 확인한다(Codex rollout, 러너가 SDK·app server에 넘긴 입력)
- **기대 결과**: 모델 입력의 사용자 메시지는 write한 프롬프트·등록한 예약 프롬프트 원문뿐이다. 시스템·개발자 메시지는 에이전트 CLI·SDK의 것뿐이고 플랫폼 문장(`session-platform`, 도구 사용 지시)이 없다. 백그라운드 작업·하위 에이전트가 남아도 플랫폼이 턴 안에 메시지를 끼워 넣거나 턴을 스스로 열지 않는다 — 그 결과는 세션 출력의 안내 줄로만 남는다. 권한 거부의 도구 결과는 일어난 일만 적고, 플랫폼 MCP 도구 설명은 기능·제약만 적는다(언제 쓰고 결과로 무엇을 할지 정하는 문장이 없다). `plugins`를 주지 않고 만든 `codex-manager` 세션은 스킬이 없다(`list_skills`가 빈 목록)
- **검증 AC**: AC-A5
- **검증 제약**: C1


## AC 별 완료 조건

> [PRD](../prd/architecture.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 본문을 지금의 계약으로 옮겼다 — AC-A5 의 금지 넷(1~4)은 원래 번호 그대로고 나머지는 처음 매겼다.
> 번호는 바꾸지 않는다. 정리 전 원문과 결정의 근거는 [PRD 이력](../prd/history/architecture.md)에 있다. 이 절에는 `검증 AC` 줄이 없어
> 커버 집계에 들어가지 않는다.

### AC-A1 완료 조건

> AC-A1: Control plane / data plane 분리

- **1.** Control plane 은 세션 생성·조회·전환·스냅샷·복원 요청을 받아 오케스트레이션한다.
- **2.** 실제 세션 워크로드는 data plane pod 에서만 돈다. Control plane 프로세스 안에서는 세션 워크로드가 실행되지 않는다.
- **3.** Control plane 이 받는 요청에는 서버 스팬 하나가 열린다. 스팬 이름은 처음에 메서드·경로로 시작하다가 매칭된 라우트 패턴으로 다시 지어진다 — 세션 id·작업 id 가 스팬 이름에 남지 않는다.
- **4.** `traceparent` 가 붙은 요청은 그 트레이스(trace id·부모 span id·`tracestate`)를 이어받는다. `traceparent` 가 없거나 형식이 틀린 요청은 트레이스를 열지 않는다 — 루트 span 을 새로 만들지 않는다.
- **5.** 스팬의 속성은 문자열·정수·불리언 스칼라만 담는다(라우트 템플릿·기록 id·개수·상태 코드류). 요청 본문·헤더·자격 증명은 스팬에 담기지 않는다.
- **6.** 스팬은 세션 파드로 나가는 읽기(`GET <경로>`)·파드 주소 조회(`pod.resolve`)·세션 저장 읽기(`store.get session`)·페이지 인코딩(`encode page`)·호출자 권한 확인(`authorize session caller`) 경계마다 열린다.
- **7.** 수집기 주소(`OTEL_EXPORTER_OTLP_ENDPOINT`)가 없으면 계측은 꺼진다 — 익스포터를 띄우지 않고 스팬도 없다. 있으면 완성된 스팬을 OTLP/HTTP JSON 으로 base 주소 뒤 `/v1/traces` 를 붙인 곳으로 낸다. 큐(2048개)가 차면 스팬을 버리고 버린 개수를 센다 — 수집기가 답하지 않아도 요청은 막히지 않는다.

- **검증 방법**: control plane 에 세션 생성 요청 시 별도 data plane pod 가 기동되며, control plane 프로세스 내부에서는 세션 워크로드가 실행되지 않음을 확인한다. 계측 계약은 `control-plane/internal/observability/trace_test.go`(`TestUntracedRequestStartsNoTrace`·`TestSpansNestUnderTheRouteNamedServerSpan`·`TestSpanAttributesCarryScalarsOnly`·`TestExporterAppendsTheOTLPTracesPath`·`TestExporterDropsInsteadOfBlocking`)와 `control-plane/internal/api/trace_route_test.go`(`TestTurnsReadSpansAreNamedByRouteNotByPath`)로 확인한다. 자동화: `cd control-plane && go test ./internal/observability/... ./internal/api/...`.

### AC-A2 완료 조건

> AC-A2: 세션당 전용 워크로드 Pod

- **1.** 각 세션은 워크로드 파드 정확히 하나에 매핑된다(1:1). 서로 다른 세션은 같은 워크로드 파드를 공유하지 않는다. 워크로드 타입(AC-E1)이 달라도 이 매핑은 같다 — 타입은 워크로드 파드 안에서 무엇이 도는지만 바꾼다.
- **2.** 보조 파드는 세션 워크로드를 실행하지 않고 그 워크로드가 쓰는 부수 기능만 제공하며, 수명이 세션에 묶이고 세션 간 공유되지 않는다. 1:1 매핑은 워크로드 파드에 대한 진술이므로 보조 파드가 그것을 깨지 않는다.
- **3.** 보조 파드를 갖는 것은 승인 게이트를 쓰는 타입(지금은 `minimax-code`)이고 세션마다 헬퍼 파드 하나를 갖는다. 수명·회수 규칙은 AC-F4 가 정한다. `shell`·`claude-code` 는 보조 파드가 없다 — `claude-code` 의 credential-proxy 는 같은 파드 안의 사이드카 컨테이너다(AC-E6).

- **검증 방법**: N개의 세션을 생성하면 N개의 고유 워크로드 파드가 존재하고 세션↔워크로드 파드 매핑이 1:1임을 확인한다. 한 세션 워크로드 파드의 강제 종료가 다른 세션에 영향을 주지 않음을 확인한다. 보조 파드를 갖는 타입에서는 보조 파드 역시 세션 전용으로 기동되어 다른 세션과 공유되지 않고, 세션이 회수될 때 함께 회수됨을 확인한다(AC-F4).

### AC-A3 완료 조건

> AC-A3: 세션 종료·동결 시 자원 회수

- **1.** 세션이 종료되거나 스냅샷으로 동결되면 그 세션의 워크로드 파드와 보조 파드가 모두 제거된다.
- **2.** 그 파드들이 점유하던 CPU·메모리가 클러스터에 돌아온다.
- **3.** 사용자가 세션을 삭제하면 세션 레코드를 지운 뒤 외부 스토리지에서 그 세션의 매니페스트와 아카이브(잔여 파드의 격리 아카이브, 옛 키 포함)를 지운다. 매니페스트를 먼저 지운다 — 중간에 실패해도 아카이브 없는 세션이 복원되지 않게 하기 위해서다. 파드를 내리기 전에 자동 아카이브 URL 을 거두어, 내려가는 파드가 지운 뒤에 다시 올리지 않게 한다. 스토리지 삭제가 실패해도 세션 삭제는 성공이며, 경고 로그에 세션 id 를 남긴다.
- **4.** 파드를 잃어 레코드가 정리된 세션(AC-C5)과 거절된 삭제는 아카이브와 매니페스트를 지우지 않는다.

- **검증 방법**: 세션 동결/종료 후 대상 pod 가 모두 제거되고 클러스터 가용 자원이 회복됨을 확인한다. 3·4번의 자동화: Go 단위 `control-plane/internal/service/recover_test.go`, `control-plane/internal/service/auto_archive_test.go`, `control-plane/internal/adapter/checkpointstore/delete_test.go`. 배포 SUT 에서 삭제한 세션의 복원이 404 임은 `lifecycle.md` 시나리오 5 가 확인한다.

### AC-A4 완료 조건

> AC-A4: 세션 생성과 복원은 호출자의 연결보다 오래 산다

- **1.** 세션 생성(`POST /api/v1/sessions`)의 프로비저닝 라운드는 호출자의 HTTP 연결과 분리되어 진행된다. 호출자가 떠나도 라운드는 취소되지 않고 오케스트레이터의 파드 대기 상한(5분)까지 이어지며, 성공하면 세션은 `active` 로 저장되어 목록 조회로 찾을 수 있다.
- **2.** 생성 라운드를 끝내는 것은 오케스트레이터의 상한과 그 뒤의 백스톱(15분)뿐이다. 실패한 라운드는 만든 파드를 회수한다(AC-A3).
- **3.** read·write·switch·recover 가 스냅샷 세션을 깨우는 복원 라운드(복원 파드 Ready·아카이브 적용·에이전트 도달 확인)도 호출자의 연결과 분리되어 같은 백스톱(15분)까지 이어지고, 성공하면 세션은 `active` 로 저장된다. 호출자가 먼저 떠나면 그 호출은 실패로 끝나지만 복원은 이어지므로, 다음 호출이 `active` 세션을 바로 쓴다.

- **검증 방법**: 이미 취소된 요청 컨텍스트로 생성을 호출해도 세션이 만들어져 목록에 나타남을, 이미 취소된 요청 컨텍스트로 스냅샷 세션의 복원을 호출해도 세션이 `active` 로 저장됨을 확인한다. 자동화: Go 단위 `control-plane/internal/service/create_detached_test.go`(`TestCreateOutlivesTheCallersContext`, `TestRestoreOutlivesTheCallersContext`).

### AC-A5 완료 조건

> AC-A5: 플랫폼은 프롬프트로 하네스를 만들지 않는다

에이전트 워크로드(`claude-code`·`minimax-code`·`codex-manager`·`codex-task`, 앞으로 생길 타입 포함)에서 플랫폼(control plane·에이전트 바이너리·러너·사이드카·헬퍼 파드)이 하지 않는 것:

- **1.** **시스템·개발자 지시** — 시스템 프롬프트 덧붙이기(`appendSystemPrompt` 따위), Codex `developer_instructions`·`instructions`, 플랫폼이 써넣는 `CLAUDE.md`·`AGENTS.md`·출력 스타일, MCP 서버가 `initialize` 에서 내놓는 `instructions`. 역할 세션(AC-R1)의 러너가 소유자가 쓴 역할(7번)을 원문 그대로 프리셋의 `append`·`developerInstructions` 에 넘기는 러너마다 한 줄은 이 금지가 아니다 — 그 앞뒤에 플랫폼 문장을 보태지 않는다.
- **2.** **사용자 프롬프트 손대기** — write 된 프롬프트 앞뒤에 안내·표식·머리말을 붙이거나 바꾸는 것. 예약 회차(AC-P2)도 등록된 프롬프트를 그대로 넣는다.
- **3.** **턴 안에 끼워 넣기** — 턴 도중에 플랫폼이 사용자 메시지를 더 보내는 것(예: 오래 도는 작업을 멈추라는 메시지).
- **4.** **플랫폼이 여는 턴** — 사용자의 write 나 사용자가 등록한 예약 회차가 아닌 계기로 플랫폼이 스스로 턴을 시작하는 것(예: 하위 에이전트 결과를 전하는 후속 턴).

하네스가 아닌 것:

- **5.** 에이전트 CLI·SDK 가 스스로 넣는 입력(Claude Code 프리셋 시스템 프롬프트, Codex 기본 지시·환경 맥락·스킬 목록, CLI 가 붙이는 작업 알림)은 플랫폼이 쓴 것이 아니다. 플랫폼은 그 입력을 고르는 설정(프리셋 선택·기능 끄기)만 쓴다.
- **6.** 도구 정의와 도구 결과는 모델이 도구를 볼 때·부를 때 받는 계약이다. 도구 설명은 기능과 제약만 — 그 도구가 무엇을 하고, 어떻게 부르며(인자·형식·한도), 결과를 어떻게 읽는지만 적는다. 「사용자에게 시각을 알려라」「이럴 때 써라」「따르기 전에 다시 읽어라」처럼 언제 쓰고 결과로 무엇을 할지 정하는 문장은 넣지 않는다. 도구 결과와 권한 거부 메시지도 일어난 일을 사실로 전할 뿐 모델이 다음에 어떻게 할지를 지시하지 않는다 — 다른 도구가 그 일을 한다는 사실(「`request_repo_access` 가 요청을 기록한다」)은 사실이므로 적을 수 있다.
- **7.** 사람이 고른 것 — write 된 프롬프트, 사람·모델이 등록한 예약의 프롬프트, 사람이 `AskUserQuestion` 에 준 답(AC-E2), 세션을 만든 쪽이 생성 시 고른 플러그인(AC-L1)의 스킬 내용, 역할 세션이 K3s MCP `role_get` 으로 받은 역할(소유자가 쓰고 승인한 글, AC-R1) — 은 플랫폼이 쓴 문장이 아니다. 플랫폼은 플러그인을 기본값으로 고르지 않는다 — 생성 시 `plugins` 를 주지 않은 세션은 어느 타입이든 플러그인 없이 돈다.
- **8.** 세션 출력에 남기는 `[session-platform: …]` 안내 줄과 러너 안내(로그인 안내 따위)는 사람이 읽는 기록이라 허용한다. 일어난 일만 적고 「프롬프트를 다시 보내라」「…에서 결정하라」 같은 지시 문장은 넣지 않는다. 그 줄이 모델 입력으로 흘러 들어가지 않는다.
- **9.** 새 기능이 모델에게 무언가를 알려야 할 것 같으면 먼저 도구 결과(모델이 부른 도구가 돌려주는 사실)나 세션 출력(사람에게)으로 풀 수 있는지 본다. 그래도 프롬프트가 필요하면 이 AC 를 먼저 개정한다 — 코드가 이 AC 를 앞지르지 않는다.

- **검증 방법**: 각 에이전트 타입에서 플랫폼이 만드는 모델 입력(러너가 SDK·app server 에 넘기는 입력, 관리형 설정, 플랫폼 MCP 서버의 `initialize` 응답)에 플랫폼 문장이 없음을 단위 테스트로 확인한다 — 턴 입력은 write 된 프롬프트 하나뿐이고 그 뒤에 아무것도 오지 않으며, 플랫폼이 스스로 턴을 열지 않고, 관리형 설정에 지시 키가 없고, 권한 거부 메시지와 도구 설명에 지시가 없고, `plugins` 를 주지 않은 세션이 플러그인을 받지 않음을. 실 모델 대화 기록(Codex rollout)에서 플랫폼 문장이 없음은 사람이 확인한다(로그인이 필요한 실 공급자 턴이라 e2e 가 아니다). 자동화: `data-plane/claude-runner/runner.test.mjs`(턴 입력이 프롬프트 뒤에 아무것도 내지 않음, 거부 메시지에 지시 없음), `data-plane/codex-runner/runner.test.mjs`(하위 에이전트가 남아도 플랫폼이 턴을 열지 않음), `data-plane/cmd/agent/codex_test.go`·`codex_task_test.go`(관리형 `config.toml` 에 `developer_instructions` 없음), `data-plane/cmd/agent/scheduler_test.go`(예약 회차가 등록한 프롬프트 그대로), `data-plane/cmd/agent/codex_plugin_refresh_test.go`(스킬 새로고침 뒤 다음 턴 프롬프트가 사용자의 것 그대로), `data-plane/cmd/agent/prompt_harness_guard_test.go`(`TestNoPromptHarnessInPlatformSources` — 플랫폼 소스에 지시 키·시스템 프롬프트 덧붙이기·`CLAUDE.md`·`AGENTS.md`·MCP `instructions` 가 없고 claude-code 시스템 프롬프트는 `claude_code` 프리셋 그대로이며, 역할을 넘기는 줄은 러너마다 정확히 한 줄; `TestToolDescriptionsStateFunctionOnly` — 플랫폼 MCP 도구 설명에 지시 문장이 없음), `control-plane/test/plugins_orchestrator_test.go`(`plugins` 를 주지 않은 `codex-manager`·`codex-task` 세션의 시더가 아무 플러그인도 받지 않음).
