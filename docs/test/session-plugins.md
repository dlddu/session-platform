# 테스트 문서: 세션별 플러그인 선택

## 검증 대상 AC
- AC-L1: 생성 시 플러그인 선택 — 고른 것만 받고, 세션 수명 동안 고정 (PRD: 세션별 플러그인 선택)

> 📌 **SUT 설정**: kind e2e는 어느 타입에도 K3s MCP 토큰을 주지 않아 시더가 마켓플레이스를 받지 않는다(2026-11-13 인클러스터 마켓플레이스 철거).
> 이름이 마켓플레이스에 있는지는 AC-L1이 control plane의 검사 대상에서 뺐으므로, 두 시나리오 모두 마켓플레이스 없이 돈다 — 시나리오 1은 선택이 **실리는 자리**를 보고, 설치 결과는 보지 않는다.

## 테스트 시나리오

### 시나리오 1: 고른 플러그인이 그 타입의 설치 지점에 실리고, 동결·복원을 건너 유지된다
- **사전 조건**: `claude-code`·`codex-manager`·`codex-task`·`minimax-code` 이미지가 있는 SUT
- **실행 단계**: (a) 세 타입 각각에 `plugins`를 주어 세션 생성 → (b) 같은 타입을 `plugins` 없이 생성 → (c) (a)의 `claude-code` 세션을 동결한 뒤 switch로 복원 → (d) `GET /config`
- **기대 결과**: (a) `201`, 응답 `plugins`가 요청과 같은 순서의 같은 목록. `claude-code`는 워크로드 컨테이너의 `CLAUDE_CODE_PLUGINS`와 세션 파드 `k3s-mcp-proxy`의 `PLUGIN_SEED_PLUGINS`, `codex-chat`·`codex-task`는 세션 파드 `k3s-mcp-proxy`의 `PLUGIN_SEED_PLUGINS`, `minimax-code`는 헬퍼 파드 `k3s-mcp-proxy`의 `PLUGIN_SEED_PLUGINS`가 그 목록이고, 그 밖의 컨테이너에는 없다. `claude-code` 세션의 관리형 설정은 목록의 플러그인 가운데 사이드카 시드로 설치된 것(`<이름>@dlddu-plugins`)만 켠다 — 토큰 없는 SUT에서는 하나도 켜지지 않는다. (b) 응답에 `plugins`가 없다. `claude-code`는 `CLAUDE_CODE_PLUGINS`가 없고 사이드카 `PLUGIN_SEED_PLUGINS`가 비어 있으며, `minimax-code`는 변수가 없고 `codex-chat`·`codex-task`는 비어 있다 — 어느 타입이든 플러그인 없이 뜬다(`codex-chat`은 2026-11-14부터, AC-A5). (c) 복원된 세션의 `plugins`가 같고 복원 pod에도 같은 목록이 실린다. (d) `takesPlugins`가 `claude-code`·`codex-chat`·`codex-task`·`minimax-code`만 `true`
- **검증 AC**: AC-L1

### 시나리오 2: 받을 수 없는 선택은 pod 없이 400이다
- **사전 조건**: 아무 SUT
- **실행 단계**: 다음 본문으로 각각 세션 생성 — `plugins: null` · `plugins: []` · `plugins: "development"` · 중복 · `a/b`·`dev@other`·`,`가 든 이름 · 17개 · `shell`(타입 생략 포함)에 목록
- **기대 결과**: 전부 `400`이고 세션 목록과 pod 수가 변하지 않는다
- **검증 AC**: AC-L1


## AC 별 완료 조건

> [PRD](../prd/session-plugins.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 의 용어·본문·「결정 사항」·「알려 둘 경계」를 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지
> 않는다. 정리 전 원문과 결정의 근거는 [PRD 이력](../prd/history/session-plugins.md)에 있다. 이 절에는 `검증 AC` 줄이 없어 커버 집계에
> 들어가지 않는다.

### AC-L1 완료 조건

> AC-L1: 생성 시 플러그인 선택 — 고른 것만 받고, 세션 수명 동안 고정

- **1.** `POST /sessions` 는 선택 필드 `plugins`(문자열 배열)를 받는다 — 플랫폼 마켓플레이스 `dlddu/plugin-marketplace`(이름 `dlddu-plugins`)의 플러그인 이름 목록이고 `@마켓플레이스` 접미사는 없다. 마켓플레이스는 하나다 — 배포가 `plugin-marketplace-url` 로 다른 원격을 가리킬 수는 있지만 세션이 임의의 마켓플레이스·git 원격을 지정하는 길은 없다.
- **2.** 생략하면 세션은 어느 타입이든 플러그인 없이 뜨고, 응답·저장 레코드에 `plugins` 가 없다. 타입 기본 플러그인은 없다.
- **3.** 지정하면 그 목록이 그 세션이 받는 플러그인의 전부다.
- **4.** 받는 타입은 `claude-code`·`codex-manager`·`codex-task`·`minimax-code` 다. `shell` 에 목록을 주면 400 이다. `GET /config` 의 `workloadTypes[].takesPlugins` 가 이를 알린다.
- **5.** 목록은 1~16개, 중복 없이, 각 이름은 `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$` 다. `null`·빈 배열·배열이 아닌 값·중복·형식 위반은 pod 를 만들기 전에 400 이다. 이름이 마켓플레이스에 실제로 있는지는 control plane 이 보지 않는다.
- **6.** 선택은 불변 메타데이터다 — 세션 레코드에 저장되고, 동결·복원을 건너 유지되며, 복원 pod 는 그 세션의 선택으로 뜬다. 기존 세션 경로로 바꿀 수 없다.
- **7.** 설치 지점은 모든 타입이 같다 — `k3s-mcp-proxy` 의 시더가 `PLUGIN_SEED_PLUGINS` 로 그 목록을 받는다(`claude-code`·`codex-manager`·`codex-task` 는 세션 파드의 loopback 사이드카, `minimax-code` 는 헬퍼 파드의 컨테이너). `claude-code` 는 워크로드 컨테이너에도 `CLAUDE_CODE_PLUGINS` 가 실려, 에이전트가 사이드카 시드에서 그 플러그인을 `<이름>@dlddu-plugins` 로 설치하고 관리형 설정에서 설치된 것만 켠다. 선택을 고르지 않은 세션에는 그 변수가 없고, 시더는 목록이 비면 마켓플레이스를 받지 않고 빈 번들을 내놓는다.
- **8.** 마켓플레이스에 없는 이름은 그 설치 지점에서 실패하고, 어느 타입이든 세션은 플러그인 없이 뜬다. `claude-code`·`codex-manager`·`codex-task` 의 K3s MCP 는 사이드카가 직접 잇으므로 그대로 남는다. `minimax-code` 의 K3s MCP 서버는 선택된 플러그인이 선언한 것에서만 등록되므로(AC-G5) 번들이 실패하거나 선택에서 K3s 서버를 선언한 플러그인(`mcp-servers`)을 빼면 K3s 도구가 없다.
- **9.** 여러 플러그인이 같은 MCP 서버를 선언하면 `minimax-code` 는 한 번만 등록한다. 같은 이름을 다르게 선언한 뒤쪽 플러그인의 서버는 경고와 함께 빠진다 — 겹치는 선언이 세션 기동을 실패시키지 않는다.
- **10.** 선택은 복원 때도 다시 설치된다. 선택한 플러그인이 뒤에 마켓플레이스에서 지워지거나 이름이 바뀌면 그 세션은 플러그인 없이 복원된다.
- **11.** 플러그인 새로고침(AC-J7)은 `codex-manager`·`codex-task` 에만 있고, 그 세션의 선택을 다시 받는다. `claude-code` 에는 새로고침이 없다. 테넌트(AC-K3)는 플러그인을 제한하지 않는다.

- **검증 방법**: 각 타입에 목록을 주어 만든 세션의 응답·레코드에 그 목록이 있고 해당 설치 지점 컨테이너에만 그 목록이 실리며, 생략한 세션에는(`codex-manager` 포함) 아무 목록도 실리지 않음을 확인한다. 동결 뒤 복원한 세션이 같은 목록을 유지하고 복원 pod 에도 실림을 확인한다. 위의 잘못된 요청이 모두 400 이고 pod 가 생기지 않음을 확인한다.
