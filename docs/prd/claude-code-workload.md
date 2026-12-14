# PRD: 세션 워크로드 — 클로드 코드 CLI

> 대상 요구사항: 세션 워크로드 타입에 **클로드 코드 CLI** 추가
> (기존 인터랙티브 쉘과 병존하는 두 번째 타입, `shell-workload.md`와 대응 관계)

## 달성 가치
- **V8 목적에 맞는 작업 환경 선택** — 세션 생성 시 워크로드 타입을 고를 수 있게 하고, 선택과 무관하게 V1~V5 보장이 동일하게 성립함을 확정 (AC-E1)
- **V1 세션 격리** — 에이전트 실행과 자격 증명을 세션 전용 워크로드 파드에 가둠 (AC-A1/A2 구체화). credential-proxy는 같은 파드 안의 사이드카 컨테이너이므로 AC-A2의 보조 파드가 아니다
- **V2 유휴 자원 회수** — 파일시스템 아카이브 기반으로 동결·회수 (AC-B1의 타입별 경로)
- **V3 끊김 없는 세션 연속성** — 메모리가 아닌 **대화 기록·작업 디렉터리** 보존으로 연속성 확보(AC-B2/B3 구체화), write/read를 프롬프트·실행 출력 시맨틱으로 확정 (AC-C2/C3 구체화)
- **V4 자유로운 멀티세션 전환** — 전환 후에도 동일한 offset 커서 규약으로 출력을 이어 읽음 (AC-C2 구체화)

> 📌 **가치 연결 규칙 (2026-08-08)**: `shell-workload.md`와 동일하게, 각 AC의 달성 가치는 자신이 구체화하는 상위 AC의 가치를 상속한다. 이전 판에서 참조하던 "V7 에이전트 세션"은 워크로드 타입을 가치로 올린 것이어서 `../values.md`에서 삭제되었다.
>
> ⚠️ **다만 AC-E1(타입 선택)은 예외다.** 이 AC는 상위 AC의 구체화가 아니라 새 축이라 상속할 가치가 없다. 2026-08-08 3차 개정에서 이를 뒷받침할 **V8(목적에 맞는 작업 환경 선택)** 이 신설되어 AC-E1 → V8로 직접 연결되었다(부가로 V1: 타입이 달라도 1세션=1전용 워크로드 파드 매핑 유지).

> 이 PRD는 세션 워크로드가 **단수(인터랙티브 쉘)에서 복수(타입)로 확장**되는 변경을 다룬다.
> AC-E1이 타입 선택이라는 새 축을 도입하고, AC-E2~E6은 `claude-code` 타입에서 기존 AC들
> (AC-A1·B1·B2·B3·C2·C3)이 어떻게 구체화되는지를 못박는다. 다른 타입의 대응 명세는
> `shell-workload.md`(AC-D1~D5)와 `minimax-code-workload.md`(AC-G1~G6)이며, 같은 상위 AC에
> 대한 **타입별 구체화**로 나란히 존재한다. 승인 게이트는 타입이 갖추는 능력으로 `approval-gate.md`(AC-F2~F6)가 정의한다.
>
> 📌 **역참조 (2026-09-03; 2026-11-05 갱신)**: 당시의 `approval-gated` 타입은 이 문서의 배선을 **복제하지 않고 재사용했다**. 그 타입은
> 2026-11-05 에 제거되었고, 지금 같은 재사용은 `minimax-code`(AC-G1~G4)가 하며, 아래의 「그 타입」은 게이트를 쓰는 타입(`approval-gate.md`)으로 읽는다 —
> 원샷 실행·직렬 큐·offset 커서·파일시스템 아카이브(AC-E2/E3/E5), credential-proxy의 **동작 계약**과
> optional `model`/`models` 기본값·soft catalog, 출력 증분 redaction(AC-E6)이 그대로 적용된다.
> 그 위에 얹히는 차이(egress 제한·승인 게이트·보조 파드·공유 볼륨·게이트웨이 자격 증명)만
> AC-F2~F6이 정의한다. **따라서 AC-E2·E3·E5·E6을 고칠 때는 그것을 재사용하는 타입도 함께 바뀐다.**
>
> ⚠️ **두 가지는 재사용하지 않는다 (2026-09-03 확정)**: ① credential-proxy의 **배치** — 이 문서는 워크로드
> 파드 안의 loopback 사이드카이고, `approval-gated`는 같은 계약의 프록시를 **세션 헬퍼 보조 파드의 컨테이너**로
> 옮겨 파드 IP에 바인딩한다(AC-F2·F4·F6). 동작 계약이 갈라지지 않도록 **정본은 계속 AC-E6**이며 배치만 타입별로 다르다.
> ② 주 컨테이너의 `k3s-mcp-token`과 **런타임 plugin 부트스트랩** — 부트스트랩이 K3s MCP·`github.com`으로
> 직접 나가야 하는데 `approval-gated`의 egress 허용 목록에 그 목적지가 없다. 2026-09-03에 그 타입에서는
> **부트스트랩을 아예 두지 않는 것**으로 확정했다(AC-F6). 따라서 이 문서의 plugin 배선을 고쳐도
> `approval-gated`는 영향을 받지 않으며, 반대로 **plugin이 제공하는 플랫폼 도구를 그 타입도 써야 한다면
> 세션 MCP 쪽에 따로 실어야 한다.**

## Acceptance Criteria

### AC-E1: 세션 워크로드 타입 선택
- **설명**: 세션 생성 요청은 워크로드 타입 `workloadType`을 받는다. 허용값은 `shell`·`claude-code`·`minimax-code`(AC-G1)·`codex-manager`(AC-J1)·`codex-task`(AC-M1)이며 *(2026-11-05: `approval-gated`(옛 AC-F1)는 제거되어 허용값이 아니다)*, **필드 생략만** `shell` 기본값으로 해석한다(explicit empty/null/비문자열은 400). 타입은 세션 수명 동안 **불변**이다(타입을 바꾸려면 새 세션을 만든다). 하나의 세션은 정확히 하나의 워크로드 타입을 가지고, control plane은 타입에 따라 서로 다른 data plane 워크로드(에이전트 모드/이미지)로 pod를 프로비저닝한다. 타입이 늘어나도 AC-A1(control plane은 워크로드를 직접 실행하지 않음)과 AC-A2(1 세션 = 1 전용 워크로드 파드)는 그대로 유지된다.
- **달성 가치**: V8, V1
- **구체화 대상**: AC-A1의 "실제 세션 워크로드" — 이제 **타입별로 분기**한다 (AC-D1은 `shell` 타입의 구체화, AC-E1~E6은 `claude-code` 타입의 구체화)
- **검증 방법**: `workloadType=claude-code`로 세션을 생성하면 해당 pod에서 클로드 코드 CLI 실행이 가능하고, `workloadType` 미지정 생성은 기존과 동일하게 `shell` 세션으로 동작함을 확인한다. explicit `""`/`null`/비문자열과 허용값 외 타입은 pod 생성 전 400으로 거부됨을 확인한다. 기존 세션 route에 workload/model 변경 필드를 보내면 400이고 원래 값이 유지됨을 확인한다.

### AC-E2: write = 프롬프트 1회 실행
- **설명**: `claude-code` 세션에서 `POST /sessions/{id}/write`의 `payload`는 **프롬프트**로 해석되어, 세션 pod 안에서 다음 형태의 1회 실행을 트리거한다 *(2026-11-12 개정: Claude Code CLI를 직접 띄우던 것을 Claude Agent SDK 러너로 바꿨다 — 아래 「구현 결정 (Agent SDK 러너)」. 같은 날 재개정: write가 그 턴의 권한 모드를 고를 수 있었다 — 2026-11-15 개정으로 철회해 모든 턴이 `auto`로 고정된다, 아래 「구현 결정 (headless 권한 정책)」)*:

  ```
  ANTHROPIC_BASE_URL=http://127.0.0.1:8091  ANTHROPIC_AUTH_TOKEN=<비밀이 아닌 proxy placeholder> \
    claude-runner [--model <선택된 모델>] [--effort <추론 수준>] [--resume] -- "<payload>"
  ```

  `claude-runner`(`data-plane/claude-runner`)는 Claude Agent SDK의 `query()`를 한 번 부르고, SDK는 이미지에 고정 설치된 Claude Code CLI를 자식 프로세스로 구동한다. 러너가 SDK에 고정으로 주는 옵션은 Claude Code 기본 시스템 프롬프트(`systemPrompt: {type: "preset", preset: "claude_code"}`), 모든 설정 원천(`user`·`project`·`local` — CLI 기본과 같다), 권한 모드 `permissionMode: "auto"`, partial message, 그리고 도구 권한 콜백 `canUseTool`(아래 「구현 결정 (headless 권한 정책)」)이다. 이 값들은 argv 플래그가 아니므로 에이전트나 프롬프트가 바꿀 수 없다. 권한 모드는 **모든 턴이 `auto`로 고정**이다 — write가 고를 수 없고(write 본문에 `permissionMode` 필드가 없어 실어 보내면 모르는 필드로 `400`), 러너도 `--permission-mode` argv를 받지 않는다 *(2026-11-15 개정)*. write가 그 턴에 대해 고를 수 있는 것은 하나뿐이다 — `toolApprovals: true`는 그 턴의 도구 호출을 **세션 소유자의 결정**에 건다(아래 「구현 결정 (턴 중 도구 승인)」). 모드와 달리 이것은 정책을 넓히지 않는다: 정책이 거부하는 호출은 사람에게 가지 않고 그대로 거부되므로, 고를 수 있는 것은 「정책이 허용하는 호출을 사람이 한 번 더 본다」뿐이다 *(2026-11-16 추가)*.

  실제 공급자 HTTPS URL·토큰은 별도 credential-proxy sidecar에만 ConfigMapKeyRef·SecretKeyRef로 주입된다. CLI와 도구가 실행되는 주 컨테이너는 localhost proxy와 비밀이 아닌 placeholder만 보며, proxy가 HTTPS 목적지를 고정하고 요청 자격 증명을 실제 토큰으로 교체한다. 평문 HTTP upstream은 같은 pod 네트워크에서의 패킷 관찰 위험 때문에 시작 시 거부한다.

  `--` 뒤 payload는 옵션이 아닌 단일 positional argv로 전달된다. 러너는 SDK 메시지를 한 줄에 하나씩 stdout JSONL로 내보내며(모양은 CLI `stream-json`과 같다), partial message가 실행이 끝나기 전의 assistant `text_delta`를 실어 나른다. 러너 자신의 안내(권한 거부 등)는 `{"type":"session_platform.notice","text":"[session-platform: …]"}` 줄이다. data plane은 JSONL 원문이나 최종 result를 사용자 출력으로 저장하지 않고, `text_delta`와 러너 안내만 한 번씩 순서대로 투영하며 diagnostic stderr(러너와 CLI의 stderr)도 같은 append-only 출력에 합친다. 세션 metadata가 `platform-default`이면 pod spec이 플랫폼 설정 ConfigMap의 optional `model` 키를 주 컨테이너의 `CLAUDE_CODE_MODEL` ConfigMapKeyRef로 둔다. 주 컨테이너가 시작하거나 재시작할 때 해석한 값이 비어 있지 않으면 `--model <ConfigMap 값>`을 넣고, 키가 없거나 값이 비어 있으면 `--model`을 생략해 설치된 Claude CLI 기본 선택에 위임한다. 구체 model을 명시한 세션은 ConfigMapKeyRef 대신 그 값을 literal `CLAUDE_CODE_MODEL`로 받아 ConfigMap 기본값보다 우선하며 `--model`의 단일 argv로 전달한다. **첫 성공 실행 이후**부터 `--resume`도 추가한다(실패·timeout인 첫 실행은 대화를 만든 것으로 보지 않는다 — 재개 대상은 AC-E4). 실행은 **원샷**이다 — 러너와 그 CLI 자식은 응답을 출력한 뒤 종료하며, 세션이 살아 있는 동안 상주하는 러너·CLI 프로세스는 없다. write는 쉘 타입(AC-D2)과 동일한 비블로킹 규약을 따른다: 실행 완료를 기다리지 않고 즉시 반환하고, 실행 중 출력은 AC-E3의 stream/read로 회수한다. 한 prompt payload는 최대 1 MiB이며 초과 write는 큐에 넣지 않고 `413 Payload Too Large`로 거부한다. 동일 세션에서 이전 실행이 아직 끝나지 않은 상태에서 다음 write가 오면 **직렬로 큐잉**된다 — 한 세션 안에서 두 개의 러너 실행이 동시에 돌지 않으며, 이것이 AC-E4의 대화 순서를 보장한다. bounded queue가 포화된 새 write는 `429 Too Many Requests`로 거부된다.

  각 invocation에서 증분 redaction 후 저장되는 **assistant text + diagnostic stderr는 marker를 포함해 16 MiB**로 제한한다. raw stream-json framing은 이 quota나 cursor에 포함하지 않는다. 넘친 tail은 버리고 이미 노출한 bytes를 고치지 않은 채 보존된 prefix 끝에 `[session-platform: invocation output truncated at 16 MiB]`를 붙인다. 해당 invocation과 이미 받아 둔 후속 queue는 정상적으로 직렬 실행한다.
- **달성 가치**: V3
- **구체화 대상**: AC-C3(Write API 상태별 분기)의 "write" 시맨틱 — `claude-code` 타입 버전
- **검증 방법**: active 세션에 `payload="1+1은?"`로 write 후 pod에서 위 exact argv의 `claude-runner` 프로세스가 1회 기동되고 응답 출력 후 종료함을 확인한다. write가 실행 완료를 기다리지 않고 반환하며, fake runner가 첫 delta 뒤 대기하는 동안에도 그 delta가 read와 SSE에 보이는지 확인한다. 연속 2회 write 시 두 실행이 겹치지 않고 순서대로 수행됨을 확인한다. 첫 실행 실패·timeout 뒤에는 `--resume`이 붙지 않고 첫 성공 뒤에만 붙음을 확인한다. 러너 단위 테스트로 SDK 옵션(시스템 프롬프트 preset·설정 원천·고정 `permissionMode: "auto"`·partial message)과 권한 판정을, 그리고 턴 입력(`TurnInput`)이 백그라운드 작업이 없으면 result에서 바로 닫히고, 있으면 그 작업의 완료 후속 result까지 열려 있으며, 러너 자신의 대기 상한이 없고 프롬프트 뒤에 아무 메시지도 내지 않는지를 확인한다(*2026-11-14 개정*, AC-A5). 어떤 턴의 argv에도 `--permission-mode`가 없고, write 본문에 `permissionMode`를 실으면 값과 무관하게 400임을 확인한다. *2026-11-27 추가 (실행 상한 기본값 제거)*: 기본 턴의 context 에 deadline 이 없고 그 턴이 자기 작업이 끝나는 순간 `ok` 로 닫히는지, `CLAUDE_CODE_RUN_TIMEOUT` 이 미설정·빈 값이면 상한 없음·양수면 그 값·`0`·음수·파싱 불가면 기동 실패인지, 배포가 설정한 상한은 여전히 턴을 끊어 `timeout` 으로 보고하고 resume 상태를 만들지 않는지, deadline 없는 턴도 셧다운이 즉시 회수해 `canceled` 로 닫는지 확인한다 — 상한의 유무는 벽시계를 기다리지 않고 턴 context 의 deadline 과 축소한 상한의 발화로 판정한다. prompt가 1 MiB를 넘으면 public API까지 413이고 실행되지 않으며, queue 포화 시 429, invocation 출력 초과 시 16 MiB 경계 안의 append-only truncation marker를 확인한다. *2026-11-14 추가 (턴 중 질문)*: 실행 중인 턴이 올린 `AskUserQuestion`이 control plane 목록에 보이고, 답하면 러너의 조회가 답을 받아 도구 입력에 `answers`로 얹혀 허용되며 질문·답이 출력에 안내로 남음을, 파드 안에서 온 답·턴 밖의 질문·모양이 틀린 질문·답 수가 맞지 않는 답이 거절됨을, 러너의 대기 상한·동결 시작·턴 종료가 질문을 닫고 모델이 일어난 일만 적힌 거부를 받음을 확인한다(AC-A5). *2026-11-16 추가 (턴 중 도구 승인)*: `toolApprovals: true`로 queue된 턴의 argv에만 `--approvals-url`이 붙고, 그 턴이 올린 도구 호출이 control plane 목록에 인자·`argsHash`·`epoch`와 함께 보이며, 소유자의 승인이 그 호출을 인자 그대로 허용하고 거절이 사유와 함께 거부함을, 같은 id에 다른 `argsHash`·다른 `epoch`·두 번째 결정·창이 지난 결정이 거절됨을, 파드 안에서 온 결정과 파드 자신의 IP에서 온 결정이 403임을, 정책이 스스로 정하는 도구(`AskUserQuestion`·플랜 모드 쌍)는 데스크가 403으로 거절함을, 중계할 곳이 없는 워크로드에 `toolApprovals`를 실으면 아무것도 쓰이지 않고 400임을, 한 턴에 열린 호출이 8개로 묶이고 재전달된 같은 요청이 하나로 합쳐짐을, 동결·턴 종료·복원이 열린 호출을 닫음을 확인한다.

> ✅ **구현 결정 (headless 권한 정책, 2026-08-08; 2026-11-12 개정·재개정; 2026-11-15 개정)**: 전용 session pod를 실행 경계로 삼는다. 세션 HOME의 플랫폼 관리 `.claude/settings.json`에는 코딩에 필요한 `Read`·`Write`·`Edit`·`Glob`·`Grep`·`Bash`만 허용 규칙으로 두며, 설정 파일은 파일시스템 아카이브에 포함해 복원 후에도 동일 정책을 유지한다. `--dangerously-skip-permissions`(SDK의 `bypassPermissions`)는 사용하지 않는다.
>
> *2026-11-12 재개정 (사용자 결정 — 저장소 소유자)*: 모든 턴은 **디폴트 `permissionMode: "auto"`**로 시작한다 — 설정 규칙이 정하지 않은 도구 요청은 CLI의 모델 분류기가 승인·거부한다(초판과 같다). 같은 날 SDK 러너 전환이 디폴트를 `default`로 바꿨으나 소유자가 auto가 디폴트여야 한다고 확인해 되돌렸다. write는 그 턴만 **`auto` 또는 `acceptEdits`**(파일 편집 자동 수락) 중 하나를 고를 수 있고, 그 밖의 모드(`default`·`plan`·`dontAsk`·`bypassPermissions`)는 고를 수 없다. 모드는 세션의 고정 속성이 아니라 턴마다의 선택이라, 모드를 고르지 않은 다음 write는 다시 `auto`로 돈다.
>
> *2026-11-15 개정 (사용자 결정 — 저장소 소유자)*: 턴 단위 모드 선택을 철회했다. **모든 턴은 `auto`로 고정**이며, write 요청의 `permissionMode` 필드와 러너의 `--permission-mode` argv를 없앴다. `acceptEdits`를 포함해 다른 모드는 어떤 경로로도 고를 수 없다.
>
> 설정 규칙도 `auto` 분류기도 정하지 않아 사람에게 물어야 할 도구 요청은 SDK의 `canUseTool` 콜백으로 **플랫폼이 결정적으로 판정**한다(`data-plane/claude-runner/lib.mjs`의 `decideTool`). 분류기가 판정하지 못하고 묻는 경우와 사람의 응답을 기다리는 도구가 여기에 닿는다.
> - **허용**: 플랫폼 내장 도구 목록(`Read`·`Write`·`Edit`·`MultiEdit`·`NotebookEdit`·`Glob`·`Grep`·`LS`·`Bash`·`BashOutput`·`KillShell`·`KillBash`·`TodoWrite`·`Task`·`TaskOutput`·`TaskStop`·`Agent`·`Skill`·`SlashCommand`·`ToolSearch`·`WebFetch`·`WebSearch`)과, 관리형 설정이 켠 **이 세션의 플러그인**(AC-E6·AC-L1)이 내놓는 MCP 도구(`mcp__plugin_<플러그인>_…`).
> - **사람에게 묻고 기다림 (`AskUserQuestion`, 2026-11-14 개정, 사용자 결정)**: 아래 「턴 중 질문」대로 턴을 유지한 채 사람의 답을 기다리고, 답을 도구 결과로 돌려준다. 이전에는 거부했다.
> - **사실만 적어 거부**: 플랜 모드(`EnterPlanMode`·`ExitPlanMode`) — 원샷 턴에는 플랜을 승인할 사람이 없으므로 「턴 중에는 아무도 질문에 답하거나 플랜을 승인할 수 없다」는 사실을 도구 결과로 돌려준다. 질문을 사람에게 전할 길이 없는 러너(`--questions-url` 없음)에서는 `AskUserQuestion`도 같은 결과로 거부한다. *2026-11-14 개정 (AC-A5)*: 거부 메시지는 일어난 일만 적는다 — 이전의 「스스로 정하고 가정을 밝힌 뒤 계속하라」, 허용 밖 도구에 붙던 「내장 도구나 세션 플러그인을 써라」 같은 지시는 뺐다.
> - **거부**: 그 밖의 모든 것 — 예컨대 클론한 저장소의 `.mcp.json`이 들여온 MCP 서버나 세션이 고르지 않은 플러그인의 도구. 모델은 「이 세션의 도구 표면이 아니다」는 도구 결과를 받는다.
> - **소유자의 결정을 기다림 (`toolApprovals`를 고른 턴, 2026-11-16 추가, 사용자 결정)**: 위 「허용」에 해당하는 호출은 아래 「턴 중 도구 승인」대로 턴을 유지한 채 세션 소유자의 승인·거절을 기다린다. **이 경로는 판정을 넓히지 않는다** — 이 목록이 거부하는 것은 그대로 거부되고, `AskUserQuestion`과 플랜 모드 쌍은 각자의 판정을 그대로 유지한다(묻는 쪽도 데스크가 거절한다).
>
> 콜백의 거부는 모두 출력에 `[session-platform: denied <도구>: <사유>]` 한 줄로 남는다. 이 안내는 러너 stdout으로 나오므로 assistant text와 같은 경로(증분 redaction·실행당 16 MiB quota)를 지난다. 묻는 경로에 결정적 목록을 쓰는 이유는 답할 사람이 없는 원샷 턴에서 그 요청이 실행마다 다르게 판정되지 않게 하고, 무엇이 왜 막혔는지를 사용자가 출력에서 바로 보게 하기 위해서다. 설정 원천은 CLI 기본과 같게 셋 다 읽으므로, 작업 디렉터리의 프로젝트 설정이 둔 허용 규칙은 콜백보다 먼저 적용된다(CLI 시절과 같다).

> ✅ **구현 결정 (턴 중 질문 — `AskUserQuestion`에 사람이 턴 안에서 답한다, 2026-11-14, 사용자 결정)**: 모델이 `AskUserQuestion`을 부르면 턴을 끝내지 않고 **그 턴 안에서** 사람의 답을 기다린다 — 답은 같은 턴의 도구 결과가 되어 모델이 이어서 일한다.
> - **경로**: 에이전트가 러너 argv에 자기 loopback 주소(`--questions-url http://127.0.0.1:<port>`)를 준다. 러너의 `canUseTool`이 질문(1~4개, 각 선택지 2~4개 — SDK 도구의 모양 그대로)을 에이전트의 loopback 전용 `POST /questions/ask`에 올리고 `GET /questions/ask/{id}`를 1초마다 묻는다. 사람은 control plane의 `GET /api/v1/sessions/{id}/questions`로 기다리는 질문을 보고 `POST /api/v1/sessions/{id}/questions/{questionId}/answer`(`{"answers": {질문 문장: 답}}`, 질문마다 하나, 다중 선택은 고른 라벨을 `, `로 이은 것, 선택지 밖의 답은 사람이 쓴 문장)로 답한다. 답이 오면 러너는 도구 입력에 `answers`를 얹어 허용한다(SDK가 정한 방식).
> - **모델이 스스로 답하지 못한다**: 답 경로는 파드 안(loopback·파드 자신의 IP)에서 온 요청을 403으로 거절한다 — 모델의 셸로는 답할 수 없고 control plane을 거친 사람만 답한다. 묻기·묻는 상태 조회는 반대로 loopback만 받는다.
> - **질문의 수명은 그 턴이다**: 턴이 끝나면 질문은 사라진다. 러너는 **20분**(`CLAUDE_RUNNER_QUESTION_WAIT_MS`로 조정 — 답이 오지 않는 질문에 턴을 무한히 매어 두지 않으면서, 답이 오면 모델이 이어갈 시간을 남긴다) 안에 답이 없으면 질문을 거두고 「N분 안에 아무도 답하지 않았다」로 거부한다(*2026-11-14*: 지시 문장은 뺐다, AC-A5). 동결(checkpoint)이 시작되면 열린 질문을 닫아 턴이 그 대기 때문에 동결을 붙잡지 않게 하고, 그 동안 새 질문은 409다. 한 턴에 열린 질문은 4개까지다.
> - **출력**: 질문과 답은 세션 출력에 플랫폼 안내(`[session-platform: question <id> — …]` 다음 줄마다 `? [머리말] 질문 (선택지 / …)`, 답하면 `[session-platform: question <id> answered]`와 `→ 질문: 답`)로 남고, 증분 redaction을 거친다. 작업 화면은 `claude-code` 세션이 동결되지 않은 동안 2초마다 질문을 묻고, 기다리는 질문을 콘솔 안 카드(선택지 + 「Other」 입력)로 보여 준다.
> - **유휴 판정**: 질문 대기는 유휴 예외가 아니다 — 대기 상한(20분)이 유휴 기준(60분)보다 짧아 대기만으로는 거기에 닿지 않는다(*2026-11-27 개정*: 근거에서 「턴 timeout 30분」을 뺐다 — 턴에 기본 상한이 없어졌다. 60분을 넘겨 도는 턴 자체의 처리는 아래 「실행에 플랫폼이 고른 상한을 두지 않는다」를 본다). 답은 write처럼 접근으로 센다. 목록 조회는 stream처럼 수동적이라 동결된 세션을 깨우지 않는다.

> ✅ **구현 결정 (턴 중 도구 승인 — 도구 호출 하나를 세션 소유자가 턴 안에서 결정한다, 2026-11-16, 사용자 결정)**: write가 `toolApprovals: true`로 queue한 턴은, 정책이 허용하는 도구 호출마다 **그 턴 안에서** 세션 소유자의 결정을 기다린다 — 승인은 그 호출 하나를 모델이 만든 인자 그대로 허용하고, 거절은 사유와 함께 거부한다. 어느 쪽이든 턴은 그 결정을 받아 이어진다.
> - **경로**: 에이전트가 러너 argv에 자기 loopback 주소(`--approvals-url http://127.0.0.1:<port>`)를 주고, 이것은 그 턴을 고른 write에만 붙는다. 러너의 `canUseTool`이 호출(도구 이름·인자·`argsHash`)을 loopback 전용 `POST /approvals/ask`에 올리고 `GET /approvals/ask/{id}`를 1초마다 묻는다. 소유자는 control plane의 `GET /api/v1/sessions/{id}/tool-approvals`로 기다리는 호출을 보고 `POST /api/v1/sessions/{id}/tool-approvals/{approvalId}/decide`(`{"decision": "approve"|"deny", "argsHash": …, "epoch": …, "reason": …}`)로 결정한다.
> - **결정은 그 호출 하나에 묶인다**: 결정은 자신이 선 호출을 세 가지로 지목한다 — 요청 id, 인자 해시(`argsHash` = 도구 이름과 인자에 대한 sha256), 그리고 그 호출을 올린 **실행의 epoch**. 셋 중 하나라도 다르면 결정이 아니다(`409`) — 소유자가 읽은 뒤 모델이 인자를 바꾼 호출, 복원·재시작 이전 실행에서 읽은 목록으로 내린 결정이 여기서 걸린다. 이미 결정·종료된 호출은 두 번째 결정을 받지 않으므로(`404`) 재전송은 아무것도 바꾸지 않는다. 승인은 인자를 **고쳐 쓰지 않는다** — 소유자가 본 그 호출이 그대로 돌거나 돌지 않는다.
> - **모델이 스스로 승인하지 못한다**: 결정 경로는 파드 안(loopback·파드 자신의 IP)에서 온 요청을 403으로 거절한다 — 모델의 셸로는 자기 호출을 승인할 수 없고 control plane을 거친 소유자만 결정한다. 올리기·상태 조회는 반대로 loopback만 받는다. 「누가 결정했는지」는 control plane이 **그 요청이 인증한 신원**으로 적어 보내며 요청 본문에는 그 칸이 없다.
> - **정책의 거부는 그대로 거부다**: 사람에게 가는 것은 정책이 이미 허용한 호출뿐이다. 러너는 정책이 스스로 정하는 도구(`AskUserQuestion`·플랜 모드 쌍)를 묻지 않고, 데스크도 그 도구를 403으로 거절한다 — 그래서 어떤 러너도 상시 거부를 소유자의 결정거리로 바꿀 수 없다.
> - **분류기가 스스로 정하는 호출을 소유자에게 보내는 길 (PreToolUse `ask`, 2026-11-16, 사용자 결정)**:
>   `canUseTool` 에 닿는 것은 설정 규칙도 `auto` 분류기도 판정하지 못해 넘어온 호출뿐이라, 분류기가
>   스스로 승인·거절한 호출은 콜백을 건너뛰어 승인 데스크에 올라오지 않았다. 그래서 **이 턴에만**
>   SDK 의 `PreToolUse` 훅을 하나 붙인다 — 러너의 정책(`decideTool`)이 **이미 허용하는** 호출에
>   `permissionDecision: "ask"` 를 돌려주어 그 호출을 `canUseTool` 로 끌어오고, 거기서 소유자에게
>   묻는다. 훅은 **`ask` 외에는 아무것도 말하지 않는다**: `allow` 를 돌려주지 않으므로 설정의 deny
>   규칙이나 `decideTool` 을 돌아가는 길이 되지 않고, `deny` 도 돌려주지 않으므로 정책의 거부는
>   전과 같이 `canUseTool` 에서 거부되며 출력에 한 줄을 남긴다. 승인을 고르지 않은 턴에는 훅이
>   **붙지 않는다**(SDK 옵션에 `hooks` 키가 없다).
>   - **실측 근거 (SDK 0.3.220 / CLI 2.1.220, `scripts/experiments/pretooluse-probe`)**: `ask` 는
>     실제로 `canUseTool` 로 온다(같은 무해한 호출에서 baseline 콜백 0 → ask 케이스 1). 그리고
>     프로젝트 설정에 `permissions.deny: ["Read(./파일)"]` 을 둔 턴에서는 **훅도 콜백도 불리지 않은 채**
>     호출이 거부됐다(훅 0 · 콜백 0 · `tool_result` error 1). 같은 파일에 규칙이 없는 대조군은 성공했으므로
>     차단은 그 규칙 때문이다 — **이 버전의 `Read(파일)` 규칙에서 deny 는 훅보다 앞선다.**
>   - **제품 러너 통합 실측 (2026-11-16)**: 원격 `d269365` 를 clone 해 제품 `runner.mjs` 를 고치지 않고
>     돌리고 `--approvals-url` 자리에 테스트 대역 데스크를 두었다. 네 케이스 모두 exit 0 · 최종 `success`
>     — 승인은 `POST`1·`GET`1 뒤 도구 결과 성공, 거절은 같은 왕복 뒤 오류, 러너 대기 상한이 지나면
>     `GET`2 뒤 **`DELETE`1** 로 스스로 철회하고 거부로 닫으며, 승인을 고르지 않은 턴은 데스크를
>     **0건** 부르고 전과 같이 돈다. 데스크는 테스트 대역이므로 운영 control-plane·세션 MCP·공개 API 를
>     지나는 전체 e2e 로 넓혀 읽지 않는다.
>   - **일반화하지 않는다**: ⑴ 그 경로에서 `permission_denied` 시스템 메시지가 나오지 않아
>     `decision_reason_type="rule"` 을 직접 관측하지는 못했다. ⑵ 도구 이름 전체를 막는
>     `deny: ["Read"]` 는 도구 자체가 사라져(`tool_use` 0) 우선순위의 증거가 아니다. ⑶ 관리형
>     설정·다른 도구로는 넓히지 않는다.
>   - **분류기의 자동 거절은 `ask` 가 선점하지 않는다 (2026-11-17 (5) 실측, `classifier-probe-2.mjs`)**:
>     `.claude/settings.json` 에 Bash 전부 허용을 쓰라는 호출에 훅이 `ask` 를 돌려준 회차에서, 분류기가
>     거절했고(`permission_denied`, `decision_reason_type="classifier"`) `canUseTool` 은 불리지 않았으며
>     파일은 쓰이지 않았다. 그래서 분류기가 거절한 호출은 **소유자에게 가지 않고 거부로 끝난다** — 실행되는
>     쪽이 아니라 막히는 쪽이라, 남는 것은 소유자가 그 거절을 뒤집을 수 없다는 제한이지 안전 공백이 아니다.
>     같은 실측에서 분류기가 거절하지 않은 회차(설정 쓰기·작업 디렉터리 밖 쓰기·TLS 검증 끈 clone, 8/8)는
>     모두 훅 → `canUseTool` 로 왔다. 관측은 거절 1회차(대조군 거절 1회 포함 2회)라 **한 번의 관측**으로 읽는다.
>   - **분류기가 허용했을 Bash 호출 (2026-11-16 (4) 실측, `classifier-probe.mjs`)**: 판정 없는 훅만 둔
>     대조군에서 분류기가 스스로 허용해 바로 실행한 Bash 호출(콜백 0)이, `ask` 를 돌려준 턴에서는 4/4 모두
>     훅 → `canUseTool` 순으로 와서 실행되지 않았다(콜백 1). 분류기가 **허용**했을 호출을 `ask` 가 소유자
>     경로로 끌어오는 것은 `Read` 에 이어 `Bash` 에서도 보였다. 분류기 거절을 만들려던 「외부로 키 파일을
>     올리는」 모양의 요청은 모델이 도구 호출 자체를 하지 않아(훅 0 · 콜백 0) 분류기까지 가지 않았다.
> - **호출의 수명은 그 턴이다**: 턴이 끝나면 호출은 사라진다. 러너는 **20분**(`CLAUDE_RUNNER_APPROVAL_WAIT_MS`로 조정) 안에 결정이 없으면 호출을 거두고 거부하며, 데스크 자신의 창은 30분이라 러너가 사라진 요청도 닫힌다. 동결(checkpoint)이 시작되면 열린 호출을 닫아 턴이 그 대기 때문에 동결을 붙잡지 않게 하고, 그 동안 새 호출은 409다. 복원은 epoch를 새로 돌리고 데스크를 비운다. 한 턴에 열린 호출은 8개까지다(한 턴이 도구를 동시에 여러 개 부르므로 질문 데스크보다 넉넉하다).
> - **출력**: 올린 호출과 결정은 세션 출력에 플랫폼 안내(`[session-platform: tool call <id> — …]`, `? <도구> <argsHash>`, `? <인자>`, 결정 뒤 `[session-platform: tool call <id> approved|denied by <누가>]`와 사유)로 남고 증분 redaction을 거친다.
> - **유휴 판정**: 결정 대기는 유휴 예외가 아니다(질문과 같은 이유). 결정은 write처럼 접근으로 세고, 목록 조회는 stream처럼 수동적이라 동결된 세션을 깨우지 않는다.
>
> 이것은 `docs/prd/approval-gate.md`의 승인 게이트가 아니다 — 그쪽은 다른 타입의 세션 MCP가 자기 게이트웨이에 묻는 것이고, 여기는 claude-code 턴의 도구 호출을 세션 소유자가 결정하는 것이다.

> ✅ **구현 결정 (Agent SDK 러너, 2026-11-12, 사용자 결정)**: `claude-code`의 한 턴을 Claude Code CLI 직접 실행에서 Claude Agent SDK(`@anthropic-ai/claude-agent-sdk`, TypeScript) 러너로 바꿨다. 목적은 둘이다 — 대화를 「최근 대화」(`--continue`)가 아니라 **기록한 세션 ID**로 재개하는 것(AC-E4)과, 사람에게 물어야 할 도구 요청을 **플랫폼 콜백**으로 판정하는 것(위 권한 정책). 러너는 `codex-runner`와 같은 모양의 작은 Node 스크립트이고 큐·바운드·커서·turn 마커·아카이브·자격 증명 배치(AC-E2~E6)는 그대로 공용 원샷 러너의 것이다. SDK는 CLI를 자식으로 구동하는 얇은 계층이라, 이미지는 SDK를 그 번들 CLI 없이(`--omit=optional`) 설치하고 `pathToClaudeCodeExecutable`로 이미 고정 설치된 CLI를 가리킨다 — 한 바이너리가 턴과 플러그인 부트스트랩을 함께 맡는다. 구독 모드(AC-E7)의 `CLAUDE_CODE_OAUTH_TOKEN`은 러너가 받은 환경 그대로 CLI에 전해진다. SDK와 CLI는 비공개 프로토콜로 말하므로 릴리스를 함께 고정한다(SDK `0.3.N` ↔ CLI `2.1.N`, 현재 `0.3.220` ↔ `2.1.220`). 이미지 빌드가 `claude-runner --check-cli`로 두 버전이 어긋나면 실패한다. SDK의 기본값이 CLI와 다른 둘(시스템 프롬프트를 주지 않으면 빈 프롬프트, `permissionMode`)은 러너가 명시한다 — `permissionMode`는 write가 고른 값, 없으면 `auto`다.
>
> ✅ **구현 결정 (턴의 백그라운드 작업은 그 턴 안에서 끝낸다, 2026-11-12, 사용자 결정)**: CLI는 포그라운드 `sleep`을 막고 모델을 `run_in_background`로 이끌기 때문에, 한 턴이 백그라운드 Bash·에이전트를 띄우는 일이 흔하다. 러너가 첫 result에서 CLI를 끝내면 그 작업은 죽어 결과가 사라지고, 다음 턴의 재개에서 CLI가 「이전 프로세스의 완료 기록 없음 — stopped」 알림(`[SYSTEM NOTIFICATION - NOT USER INPUT] … No human input has been received …`)을 **그 턴 프롬프트와 같은 user 메시지**에 붙인다 — 모델은 프롬프트를 알림에 실려 온 지시로 읽고 인젝션으로 거부했다(운영 실측). 그래서 러너는 프롬프트를 스트리밍 입력(`TurnInput`)으로 주고, 그 턴이 띄운 백그라운드 작업이 남아 있는 동안(SDK `background_tasks_changed`) result 뒤에도 입력을 열어 둔다 — 작업이 턴 안에서 끝나면 CLI가 완료 알림으로 모델을 다시 깨우고, 그 후속 result 뒤 잠잠해지면(2초) 입력을 닫는다. 백그라운드 작업이 없던 턴은 result에서 바로 닫는다. *2026-11-14 개정 (사용자 결정, AC-A5)*: 러너 자신의 대기 상한은 없다 — 작업이 끝날 때까지 입력을 열어 두고, 끝을 정하는 것은 AC-E2의 실행 timeout(`CLAUDE_CODE_RUN_TIMEOUT`)뿐이다. 그 timeout에 걸린 턴은 오류로 끝나고 남은 작업은 CLI와 함께 죽는다(다음 재개에 CLI의 「stopped」 알림이 붙을 수 있다 — 사용자가 받아들인 대가). *2026-11-27 개정*: 그 timeout에는 **기본값이 없다** — 설정하지 않은 배포에서 턴의 끝을 정하는 것은 그 턴의 작업, 사용자의 중단, 에이전트의 셧다운이다(아래 「실행에 플랫폼이 고른 상한을 두지 않는다」). 이전에는 10분(`CLAUDE_RUNNER_BACKGROUND_WAIT_MS`) 뒤 「`TaskStop`으로 멈춰라」는 플랫폼 메시지를 넣고 2분 뒤 입력을 닫았으나, 플랫폼이 턴 안에 사용자 메시지를 끼워 넣는 것이라 뺐다. 한 턴의 출력에는 첫 답과 후속 답이 차례로 누적된다.


> ✅ **구현 결정 (실행에 플랫폼이 고른 상한을 두지 않는다, 2026-11-27, 사용자 결정)**: 한 invocation 의 실행 시간 상한(`CLAUDE_CODE_RUN_TIMEOUT`)에서 **기본값 30분을 없앴다**. 설정하지 않은 배포에서 턴의 context 는 deadline 없이 취소만 나른다 — 정상적으로 일하고 있는 턴이 플랫폼이 고른 벽시계에 일괄로 끊기지 않는다. 30분은 「이 턴은 길다」와 「이 턴은 걸렸다」를 구분하지 못했고, 긴 작업이 완성 직전에 `status=timeout` 으로 버려지는 것이 실제 손실이었다. 상한을 늘리는 것은 같은 문제를 더 뒤로 미루는 것뿐이라 택하지 않았다.
>
> 상한을 **대신하는 새 감시자는 두지 않는다**. 턴을 끝내는 것은 그대로다 — 그 턴의 작업이 끝나는 것(`status=ok`), 사용자의 중단과 에이전트 셧다운(`status=canceled`, 즉시 회수하고 턴을 닫아 보고한다), 호출자·API 가 **명시로** 준 deadline, 부모 context 의 취소. 배포가 `CLAUDE_CODE_RUN_TIMEOUT` 에 양수 duration 을 주면 그 턴은 전과 똑같이 끊기고 `status=timeout` 으로 보고되며 resume 상태를 만들지 않는다. 미설정·빈 값은 상한 없음이고, `0`·음수·파싱 불가는 조용히 상한을 세우는 대신 **기동을 실패**시킨다. 턴마다 자기 자손만 거두는 소유 분리(#273)와 레인 형제 격리는 그대로다 — 상한이 사라져도 호출이 끝날 때 거두는 범위는 자기 프로세스 트리다.
>
> **남는 상호작용 (정책 변경 아님)**: 유휴 회수(AC-B1, 60분)는 클라이언트 접근으로 재는데 도는 턴은 `lastAccess` 를 갱신하지 않으므로, 60분을 넘겨 도는 턴의 세션에는 동결 시도가 올 수 있다. 그 시도는 턴을 죽이지 않는다 — 동결은 도는 턴의 배수를 최대 5분 기다린 뒤 끝나지 않으면 `408` 로 실패하고 (`defaultClaudeCheckpointDrainTimeout`), 턴은 계속 돈다. 이 경로의 정책(긴 턴을 유휴 예외로 볼 것인가)은 이 결정의 범위 밖이고, 필요하면 AC-B1 쪽에서 따로 정한다.
### AC-E3: read/stream = 실행 중 출력, offset 커서 기반 델타
- **설명**: `claude-code` 세션의 출력은 쉘 타입(AC-D3)과 **동일한 append-only offset 커서 규약**을 따른다. `POST /sessions/{id}/read`는 요청 `offset`(직전 응답이 발급한 `nextOffset`, 생략 시 0) 이후에 누적된 출력을 반환하고 새 `nextOffset`을 발급한다. 이 JSON read는 비파괴적 catch-up·reconcile·`offset=0` 전체 replay 용으로 계속 지원한다.

  정상 UI 경로는 `GET /sessions/{id}/stream?offset=N`의 workspace 수명 SSE다. 실행이 끝날 때까지 기다리지 않고 안전하게 확정된 새 bytes마다 `event: output`을 보낸다. event id는 서버가 발급한 `nextOffset`이고 data는 `{offset,payloadBase64,nextOffset}`이다. base64는 정확한 byte 범위·길이·overlap 검증을 보존하기 위한 wire encoding이며 UTF-8 rune 중간 cursor를 허용하기 위한 것이 아니다. 증분 redaction을 마친 Claude 저장 출력은 valid UTF-8이고 모든 서버 발급 cursor와 event 경계는 code-point 경계다. 재연결 요청에 `Last-Event-ID`가 있으면 query `offset`보다 우선한다. 연결은 한 invocation 완료로 닫히지 않으며 run/queue 상태 event도 만들지 않는다. comment keepalive는 연결만 유지하고 output cursor나 `lastAccess`를 바꾸지 않는다. stream은 passive 관찰 경로라 active/idle의 기존 pod만 읽고 상태를 승격하거나 snapshot을 복원하지 않으며 `lastAccess`도 touch하지 않는다.

  누적 대상은 러너 stdout JSONL에서 순서대로 투영한 assistant `text_delta`·러너 안내(`session_platform.notice`)와 diagnostic stderr다. raw JSONL과 delta를 중복하는 최종 result는 누적하지 않는다. 각 invocation은 **turn 마커**로 감싸여, 클라이언트가 바이트열만으로 write마다 입력과 출력을 갈라 볼 수 있다 — 쉘에서 PTY echo가 입력을 출력에 남기는 것에 해당하는 입력 기록이다. 마커는 RS(`0x1E`)로 시작해 개행으로 끝나는 한 줄이고, 한 turn은 다음 순서로 기록된다.

  ```
  0x1E "session-platform input seq=<n> at=<RFC3339 UTC 초>" LF   <프롬프트> LF
  0x1E "session-platform output seq=<n>" LF                      <assistant text·stderr·platform notice>
  0x1E "session-platform end seq=<n> status=<ok|error|timeout|canceled> at=<RFC3339 UTC 초>" LF
  ```

  - **RS는 마커만 쓴다** — 프롬프트·투영된 출력·platform notice에서 RS를 제거하고 저장하므로, 바이트열의 RS는 언제나 마커의 시작이다. 마커 줄은 한 번의 append로 기록되어 read 응답이 마커 한가운데서 끊기지 않는다(SSE chunk 경계는 끊을 수 있어 클라이언트는 개행 전의 RS 조각을 보류한다).
  - **input 블록**: 큐에서 꺼내 실행을 시작하는 시점에 input 마커·프롬프트·output 마커를 한 번에 기록한다. 그래서 아직 대기 중인 프롬프트는 보이지 않는다. 프롬프트는 끝 개행을 걷고 개행 하나로 닫으며, 출력과 같은 credential redaction·UTF-8 정규화를 거친다.
  - **end 마커**: 출력 sink를 모두 flush한 뒤 기록한다. `status`는 성공(`ok`, wait-delay 종료 포함)·실행 시간 초과(`timeout`)·agent 종료로 인한 취소(`canceled`)·그 밖의 실패(`error`)다. 출력이 개행으로 끝나지 않았으면 마커 앞에 개행을 붙인다(input 마커 앞도 같다). 복원한 출력의 마지막 turn에 end가 없으면(그 turn 도중 파드가 end를 쓰지 못하고 사라졌다) 복원이 그 turn을 `status=canceled` end 마커로 닫은 뒤 쓰기를 받는다 — 그 turn은 복원된 파드에서 다시 돌지 않으므로, 닫지 않으면 end를 기다리는 클라이언트가 끝없이 기다린다.
  - **seq**는 세션 안에서 1부터 늘어나는 turn 번호다. 복원 시 보존된 출력의 input 마커 수에서 이어 센다. 같은 pod 안에서 컨테이너가 재시작한 때도 같다(아래 「컨테이너 재시작」).
  - 마커는 세션 256 MiB 한도에는 포함되지만 실행당 16 MiB 출력 quota에는 포함되지 않는다. 한도가 차면 마커도 더 기록되지 않으므로 마지막 turn에 end가 없을 수 있다.

  credential literal과 불완전 UTF-8 suffix는 다음 runner write까지 보류할 수 있으며, 한 번 cursor로 노출한 bytes는 이후 절대 다시 쓰지 않는다. 요청 cursor가 현재 보존 길이보다 크면 stream은 출력 대신 `event: reset`, `id=currentLength`, `{"nextOffset":currentLength}`를 보낸다. 브라우저는 미완성 decoder state를 버리고 `POST /read`의 `offset=0` 전체 이력으로 콘솔을 교체한 뒤 그 read의 `nextOffset`에서 stream을 다시 연다. SSE reset 신호 자체는 passive지만 이 `POST /read` 복구는 일반 Read API이므로 idle을 active로 승격하고 `lastAccess`를 갱신할 수 있다. 전송 오류에서는 native 자동 재접속을 먼저 닫고 세션 상태를 확인한다. active/idle이면 마지막 cursor로 backoff 재연결하고, snapshot이면 자동 stream/read로 복원하지 않고 Restore 화면으로 이동한다. 즉 워크로드 타입이 달라도 **보존·커서 계약은 동일**하고, 그 안에 담기는 내용만 쉘 출력과 에이전트 출력으로 갈린다.

  Claude 누적 scrollback은 terminal marker를 포함해 **256 MiB**로 제한한다. 다음 출력이 이 경계를 넘기려는 순간 기존 bytes를 다시 쓰지 않고 남은 prefix와 `[session-platform: session output limit reached; further prompts are disabled]`를 append해 닫는다. 따라서 이미 발급한 byte offset은 그대로 유효하다. 이 전에 수락된 queued prompt는 끝까지 실행하되 이후 출력은 버리고, terminal marker 뒤의 새 write는 `507 Insufficient Storage`로 거부한다.
- **달성 가치**: V3, V4
- **구체화 대상**: AC-C2의 JSON read와 같은 보존 cursor를 사용하는 `claude-code` live output 구체화
- **검증 방법**: write 후 process가 종료되기 전에 둘 이상의 SSE output delta가 순서대로 도착하고, event id/data cursor와 decoded byte 수가 일치하며 모든 cursor가 UTF-8 code-point 경계임을 확인한다. 중간에 연결을 끊은 뒤 `Last-Event-ID`로 재접속해 누락·중복 없이 이어 받고, 동일 cursor의 POST read가 같은 저장 bytes를 valid UTF-8로 반환하며 `offset=0`은 전체 이력을 반환함을 확인한다. current length보다 큰 cursor에는 reset이 발급되고 SPA가 decoder state 폐기→read(0) 화면 교체→새 cursor stream 순으로 복구해야 한다. runner write가 UTF-8 rune이나 credential 중간에서 갈려도 잘못된 문자나 secret이 한 번도 노출되지 않아야 한다. 각 실행이 input·output·end 마커로 실행 순서대로 감싸이고 seq가 1부터 늘며 복원 후 이어지고, 프롬프트에 든 credential literal도 치환되며, 프롬프트·출력에 섞인 RS가 제거되고, 실패한 실행의 end가 `status=error`, 개행 없이 끝난 출력 뒤에 개행이 붙음을 확인한다. 축소한 결정적 limit로 기존 커서를 발급한 뒤 256 MiB와 같은 경계 로직을 넘겨 live terminal marker·커서 불변·accepted queue drain· 후속 507을 검증한다. 같은 pod 안에서 컨테이너가 재시작된 뒤에도 커서와 turn 번호가 이어지는지 확인한다 — 재시작은 상태 디렉터리 옆의 `state.scrollback` 거울 파일을 이어 받아 재시작 전에 발급한 `nextOffset`이 그대로 유효하고 seq가 거울 파일의 input 마커 수에서 이어 세어지며, 죽은 컨테이너가 열어 둔 turn은 `status=canceled` end 마커로 닫힌다. 거울 파일이 scrollback 한도(256 MiB)를 넘으면 이어 받지 않고 빈 출력으로 시작하고, 거울 쓰기가 실패하면 거울을 멈추고 파일을 지운 뒤 새 컨테이너는 빈 출력으로 시작하는지도 확인한다 (`shell` 타입은 컨테이너 재시작이 곧 셸 프로세스 종료이므로 이 범위가 아니다). 이 규칙은 `data-plane/cmd/agent/scrollback_mirror_test.go`의 `TestClaudeScrollbackSurvivesAContainerRestart`·`TestClaudeScrollbackSurvivesAContainerRestartAfterARestore`· `TestClaudeScrollbackResumeClosesATurnTheContainerDiedIn`·`TestClaudeScrollbackMirrorOverTheLimitStartsEmpty`· `TestScrollbackMirrorThatFailsIsRemoved`가 단위 검증한다.

> ✅ **구현 결정 (turn 마커, 2026-10-25 — 같은 날 앞선 `▸` echo를 대체)**: 입력 기록은 CLI가 HOME에 남기는 대화 기록 파일을 읽어 오지 않고 agent가 같은 scrollback에 직접 append한다. 대화 기록 파일은 CLI마다 형식이 다르고 문서화되지 않았으며, offset 공간이 출력과 달라 순서를 맞추려면 별도 병합이 필요하다. 같은 scrollback에 두면 커서·SSE·`offset=0` replay·256 MiB 한도·아카이브가 그대로 적용되고 `claude-code`·`minimax-code`가 같은 worker 경로로 함께 얻는다. 처음 넣은 `▸ <프롬프트>` 줄은 사람이 읽기엔 충분했지만 입력과 출력의 경계를 기계가 가를 수 없어(프롬프트·응답이 같은 모양의 줄을 담을 수 있다), PocketAide가 write마다 입력/출력을 접어 보이려면 경계가 필요했다. 그래서 출력에 나오지 않는 RS 센티널을 쓰는 마커로 바꿨다. 사람이 읽는 표현은 클라이언트가 만든다 — SPA는 마커를 `▸ <프롬프트>`로 바꿔 그리고 실패한 turn에 `◆ turn ended: <status>`를 덧붙인다.

> 📌 **개정 (컨테이너 재시작, 2026-12-04)**: 누적 출력은 agent 메모리에 있어, 아카이브·복원(AC-E5)은 커서를 이어도 **같은 pod 안의 컨테이너 재시작**(OOM kill·crash)은 빈 출력과 1부터 다시 세는 seq로 시작했다 — 세션 상태 디렉터리는 pod의 emptyDir에 남아 대화는 이어지는데 출력만 끊겼다. 2026-12-04 `codex-manager` 채팅 컨테이너가 OOM으로 재시작한 뒤, 읽는 쪽이 들고 있던 커서가 새 출력의 끝을 넘어 다음 turn의 시작을 보지 못했고 답이 끝나도 화면에 오지 않았다. 이제 agent는 누적 출력을 **상태 디렉터리 옆의 거울 파일**(`/session/state.scrollback`, lane마다 자기 상태 디렉터리 옆)에 함께 쓰고, 컨테이너가 다시 뜨면 그 파일을 이어 받는다: 같은 bytes라 이미 발급한 `nextOffset`이 그대로 유효하고, seq는 파일의 input 마커 수에서 이어 세며, 죽은 컨테이너가 열어 둔 turn은 복원 때처럼 `canceled`로 닫는다. 거울은 버퍼보다 먼저 써서 읽는 쪽이 받은 bytes가 늘 파일에 있고, 쓰기가 실패하면 거울을 멈추고 파일을 지운다 — 재시작은 그때 예전처럼 빈 출력으로 시작할 뿐, 읽는 쪽이 받은 것보다 짧은 사본을 이어 받지 않는다. 파일은 emptyDir에 있어 pod와 수명이 같고 아카이브에는 들어가지 않는다(아카이브에는 scrollback 항목이 따로 있다). 한도(256 MiB)를 넘는 파일은 쓰지 않는다. `shell` 타입은 컨테이너 재시작이 곧 셸 프로세스의 종료라 이 범위가 아니다.

### AC-E4: 대화 연속성 = pod에 지속되는 대화 기록
- **설명**: 같은 세션에 대한 연속된 write는 **하나의 이어지는 대화**로 처리된다. 각 실행은 원샷이지만, 클로드 코드 CLI가 pod 파일시스템에 남기는 대화 기록을 다음 실행이 이어받으므로, N번째 프롬프트는 앞서 **성공한** 프롬프트·응답을 문맥으로 갖는다. 성공한 첫 실행까지는 새 대화 모드이고 그 이후 write부터 재개(resume) 모드다(첫 실행 실패·timeout은 resume 상태를 만들지 않는다). 세션의 작업 디렉터리도 실행 간 유지되어, 이전 실행이 만든 파일을 다음 실행이 그대로 본다.
- **달성 가치**: V3
- **검증 방법**: `write("내 이름은 다르마야")` → `write("내 이름이 뭐야?")` 후 read하면 두 번째 응답이 "다르마"를 포함함을 확인한다(문맥 이어짐). 별개 세션에서 같은 두 번째 프롬프트를 실행하면 이름을 알지 못함을 확인한다(세션 간 대화 격리, AC-A2). `write("touch marker.txt")` 후 `write("작업 디렉터리에 어떤 파일이 있어?")` 응답에 `marker.txt`가 포함됨을 확인한다.

> ✅ **구현 결정 (재개 방식, 2026-08-08; 2026-11-12 개정)**: 첫 실행은 새 대화를 시작하고, 성공한 첫 실행 이후부터 재개 모드로 잇는다. 세션별 고정 HOME과 작업 디렉터리를 사용하며, 별도 대화 ID를 control-plane 메타데이터에 저장하지 않는다. resume 플래그와 CLI 기록은 파일시스템 아카이브에 함께 보존된다.
>
> *2026-11-12 개정 (사용자 결정, Agent SDK 러너)*: 초판은 재개를 `--continue`(작업 디렉터리의 **가장 최근** 대화)로 했다. 이제 러너가 SDK가 알려 준 세션 ID(`system/init` 메시지의 `session_id`)를 세션 HOME의 `.claude/session-platform-session.json`(`{"version":1,"sessionId":…}`)에 기록하고, 재개 턴(`--resume`)은 SDK `resume: <그 ID>`로 **정확히 그 대화**를 잇는다. 기록은 세션 HOME 안에 있으므로 아카이브가 그대로 나른다. 경계 셋: ① 기록이 없는 재개 — 개정 전에 만들어져 동결된 세션 — 은 예전처럼 가장 최근 대화를 잇는다(SDK `continue: true`). ② 기록은 있는데 그 대화 기록 파일이 디스크에 없으면(SDK `getSessionInfo`가 못 찾으면) 다른 대화를 짐작해 잇지 않고 새 대화를 시작하며 출력에 그 사실을 한 줄로 남긴다. ③ 기록은 새 세션 ID를 받는 즉시 쓰므로, 재개 턴이 도중에 실패해도 다음 턴은 같은 대화를 잇는다(첫 실행 실패는 에이전트가 `--resume`을 붙이지 않으므로 새 대화다). 이 개정은 `claude-code`만의 것이다 — 같은 AC를 재사용하는 `minimax-code`(AC-G2)는 여전히 `--continue`다.

### AC-E5: 파일시스템 아카이브 기반 동결·복원
> 📌 **개정 (2026-11-01)**: 초판 제목은 「CRIU 비대상 — …」였고, 쉘 타입만 CRIU로 프로세스 트리를 보존한다는 대비 위에 서 있었다. CRIU가 모든 워크로드에서 퇴역하면서 이 AC가 정의한 아카이브가 **모든 타입의 공통 동결 경로**가 됐다(`shell`의 보존 대상은 AC-D4, 게이트 타입의 공유 볼륨은 AC-F5). 아래 계약 자체는 바뀌지 않는다.
- **설명**: `claude-code` 세션은 원샷 실행 모델이라 동결 시점에 보존해야 할 상주 프로세스 트리가 존재하지 않는다. 유휴 한계 도달 시(AC-B1) 시스템은 세션의 **작업 디렉터리·대화 기록·누적 출력 버퍼를 아카이브하여 외부 스토리지에 저장**하고 pod를 회수한다. 재접근 시(AC-B2)에는 새 pod에 아카이브를 복원한 뒤 `active`로 전이하며, 복원 후의 write는 동결 이전 대화 문맥과 작업 디렉터리 위에서 이어진다. 누적 출력 버퍼(256 MiB terminal marker와 output-full 상태 포함)가 아카이브에 포함되므로 **복원 전 발급된 `nextOffset` 커서는 복원 후에도 유효**하고, 이미 output-full이었다면 복원 후 새 write도 계속 507이다(AC-E3의 커서 연속성 — 모든 타입이 scrollback을 같은 filesystem archive에 직렬화한다).
- **달성 가치**: V2, V3
- **구체화 대상**: AC-B1(동결)·AC-B2(복원)·AC-B3(무결성) — 메커니즘은 모든 타입이 이 아카이브이고, 타입별로 다른 것은 보존 대상이다(`shell`=홈 디렉터리 파일+scrollback, AC-D4 · `claude-code`=이 AC · 게이트를 쓰는 타입=이 AC+공유 볼륨, AC-F5)
- **검증 방법**: `claude-code` 세션이 유휴 한계에 도달하면 아카이브가 생성되고 pod가 회수됨을 확인한다(AC-A3의 자원 회복도 동일하게 성립). 재접근 시 새 pod로 복원되어 `active`가 되고, 동결 전 대화를 참조하는 프롬프트가 정상 응답하며 동결 전에 만든 파일이 작업 디렉터리에 남아 있음을 확인한다. 동결 직전 확보한 `nextOffset`으로 복원 후 read하면 델타만 반환되고, `offset=0`은 동결 전·후 전체 이력을 반환함을 확인한다.
> 🔐 작업 디렉터리·대화·출력을 외부 저장소로 전송하므로 이 경로는 `CLAUDE_CODE_ARCHIVE_ENABLED=true`로 명시적으로 허용해야 한다(기본값 `false`). 비활성 상태에서는 pod를 회수하지 않고 snapshot 요청을 거부한다.

> ✅ **구현 결정 (아카이브 crash recovery, 2026-08-08)**: control plane은 128-bit generation·현재 Lease owner·source pod를 가진 private durable `preparing` transaction을 먼저 aggregate CAS로 저장한 뒤, 그 generation을 agent에 넘긴다. agent는 admission을 닫고 accepted queue를 drain해 같은 generation의 archive를 내보낸다. archive ref가 durable해지면 control plane은 pod 삭제 전에 transaction을 `committing`으로 CAS한다. `preparing` 실패/재시작은 새 holder가 owner를 먼저 CAS로 claim한 뒤 **그 generation만** abort하고 조건부로 transaction을 지운다. `committing` 이후의 Stop/finalize 실패는 abort하거나 admission을 다시 열지 않고, recovery가 Stop을 idempotently 재시도한 뒤 한 번의 aggregate CAS로 `snapshot`을 확정한다. 활성 checkpoint와 다른 generation의 늦은 abort는 409이므로 새 barrier를 열 수 없고, 이미 abort된 generation 재요청은 idempotent하다.
>
> Snapshot·Restore·recovery는 기본 15초 Lease를 5초마다 갱신하며 각 Renew 호출에도 5초 deadline을 둔다. holder 상실·hung Renew는 진행 중 side effect의 context를 취소한다. `Touch`는 최신 aggregate의 `lastAccess`만 단조 증가시키고, transaction CAS는 더 최신 `lastAccess`를 merge하므로 owner/phase fence를 stale metadata가 덮지 않는다.


### AC-E6: 공급자 자격 증명은 credential-proxy sidecar, K3s MCP 토큰은 k3s-mcp-proxy sidecar, 플랫폼 모델은 optional ConfigMap
- **설명**: 플랫폼 설정은 둘로 나뉜다 — 자격 증명만 담는 플랫폼 전역 Kubernetes **Secret**(`auth-token`·`k3s-mcp-token`, 이름은 `CLAUDE_CODE_CREDENTIALS_SECRET`, 기본 `claude-code-credentials`)과 자격 증명이 아닌 키를 담는 **ConfigMap**(`base-url`·`model`·`models`·`ca-cert`·`k3s-mcp-url`·`plugin-marketplace-url`, 이름은 `CLAUDE_CODE_CONFIG_CONFIGMAP`, 기본 `claude-code-config`). 키 이름과 필수/선택 여부는 어느 쪽에 있든 같다. ConfigMap의 **필수** `base-url`과 Secret의 **필수** `auth-token` 키는 각각 `ANTHROPIC_BASE_URL`·`ANTHROPIC_AUTH_TOKEN`으로 세션 pod의 localhost credential-proxy sidecar에만 주입된다. Claude CLI·Bash가 실행되는 주 컨테이너에는 실제 공급자 자격 증명을 주입하지 않고, localhost URL과 비밀이 아닌 proxy placeholder만 준다. 세션 pod에는 전용 `data-plane` ServiceAccount token을 마운트하며, Kubernetes 기본 `view` ClusterRole을 클러스터 범위로 바인딩해 Secret을 제외한 읽기 권한만 제공한다. pod의 컨테이너(주 컨테이너·credential-proxy·`k3s-mcp-proxy`)는 네트워크만 공유하고 PID·파일시스템은 공유하지 않는다. proxy는 시작 시 **HTTPS** upstream origin을 고정하고, 허용 목록에 든 Anthropic/Claude/Stainless 요청 헤더만 전달한 뒤 플랫폼 토큰 하나를 주입한다. CONNECT·Upgrade와 모든 요청 trailer를 거부/제거하고, 중간 1xx를 포함한 응답에서 토큰 리터럴이 클라이언트로 노출되지 않게 한다. Provider SSE response는 raw upstream 64 MiB 상한 내에서 whole-body buffering 없이 증분 전달하여 안전한 upstream flush가 EOF 전에 Claude CLI에 도달한다. proxy의 tail-safe redactor는 token 후보 suffix를 response read 경계 너머까지 보류하므로 split credential도 일시적으로 노출하지 않는다. 자격 증명은 세션 생성 요청으로 지정할 수 없고, 세션 조회 응답·로그·read·SSE 출력 어디에도 토큰 값이 노출되지 않는다. runner 출력의 별도 증분 redactor도 token이 여러 runner write에 걸쳐도 가능한 match suffix를 보류한다. 별도의 optional `ca-cert` 키는 자격 증명이 아니라 **신뢰 앵커**다 — CA 인증서는 공개 물건이므로 주소류 설정에 가깝다. 공급자 `base-url`이 공개 저장소가 모르는 발급자의 사설 게이트웨이일 때만 필요하며, 자기가 짝지어진 자격 증명과 같은 **credential-proxy 컨테이너에만** `ANTHROPIC_CA_CERT`로 optional ConfigMapKeyRef 주입되고 주 컨테이너에는 노출되지 않는다. proxy는 이 PEM 번들을 시스템 루트 풀에 **추가**할 뿐 대체하지 않으므로, 공개 발급 엔드포인트를 쓰는 배포도 이 키가 있는 채로 계속 동작한다. 키가 없거나 값이 비면 지금까지처럼 시스템 풀만 쓰고 `deploy/base/` 매니페스트는 한 줄도 달라지지 않는다. 값이 비어 있지 않은데 인증서가 하나도 파싱되지 않으면 첫 요청까지 미루지 않고 proxy 시작을 실패시킨다 — 조용히 시스템 신뢰로 되돌아가면 그 키를 넣은 이유였던 게이트웨이로의 모든 호출이 거부되기 때문이다. 이 키는 신뢰하는 발급자 집합만 넓히며, upstream origin을 시작 시 **HTTPS**로 고정하는 요구를 낮추지 않는다. 반면 ConfigMap의 `model` 키는 자격 증명이 아닌 **optional 플랫폼 기본값**이다. 세션 metadata가 `platform-default`일 때만 주 컨테이너의 `CLAUDE_CODE_MODEL`에 optional ConfigMapKeyRef로 주입되고 sidecar에는 노출되지 않는다. 키가 없거나 값이 비면 Claude CLI의 기존 기본 선택을 쓰도록 `--model`을 생략한다. 생성 요청의 `model` 필드에 구체 값을 명시하면 ConfigMapKeyRef 대신 그 값을 literal `CLAUDE_CODE_MODEL`로 주입하여 플랫폼 기본값보다 우선한다. model 필드의 **생략만** 안정적인 별칭 `platform-default`로 해석하며 explicit empty/null/비문자열, 앞뒤 공백이 있는 값, 허용 pattern 밖의 값은 pod 생성 전에 400으로 거부한다. 세션에 저장된 model 또는 별칭은 수명 동안 불변이다(다른 설정을 고르려면 새 세션을 만든다 — AC-E1의 타입 불변성과 같은 규칙).

  K3s MCP 토큰은 codex(`codex-workload.md` AC-J6)와 같은 자리에 둔다 — 세션 pod의 **loopback `k3s-mcp-proxy` 사이드카**(`127.0.0.1:8093`)가 Secret의 **선택** `k3s-mcp-token`을 `K3S_MCP_TOKEN`으로 받는 유일한 컨테이너다. 주 컨테이너와 credential-proxy, control plane에는 주입하지 않으며, agent는 주 컨테이너에 `K3S_MCP_TOKEN`이 있으면 기동을 거부한다. 주 컨테이너는 사이드카 주소 `K3S_MCP_PROXY_URL`(loopback이 아니거나 포트가 다르면 기동 거부)과 주소류 `K3S_MCP_URL`(optional ConfigMapKeyRef)만 받는다. 사이드카는 minimax-code·codex와 같은 구현이다: 고정 HTTPS 상류, MCP Streamable HTTP 허용 목록 헤더만 전달, 호출자 `Authorization` 제거 후 bearer 주입, 응답 토큰 redaction, 상류 요청에 세션 ID 헤더. 쓰기의 승인은 K3s MCP 자체 게이트가 하므로 사이드카의 도구 정책은 `allow-all`이다. **플러그인 부트스트랩도 사이드카가 한다**: 세션이 고른 플러그인(`plugins`, AC-L1)을 `PLUGIN_SEED_PLUGINS`로 받아, 자기 토큰으로 K3s MCP에서 `plugin-marketplace`/`contents:read` 단명 GitHub token을 받고 URL 범위 header로 마켓플레이스를 클론한 뒤 고른 플러그인을 `/plugin-seed` 번들(비밀 없음)로 서빙한다. 주 컨테이너의 agent는 기동·복원 때 한 번 그 번들을 받아 상태 트리 밖에 **로컬 마켓플레이스 `dlddu-plugins`**로 펼치고, 핀된 CLI로 `claude plugin marketplace add <로컬 경로>`·`claude plugin install <이름>@dlddu-plugins`를 실행해 아카이브되지 않는 plugin cache에 설치한 뒤 그 cache를 턴에 넘긴다. 세션 HOME의 managed settings는 **고른 것 가운데 실제로 설치된 플러그인만** 켠다. 번들 안의 K3s MCP 서버(URL이 `K3S_MCP_URL`과 같은 것)는 설치 전에 뺀다 — K3s MCP는 플러그인이 아니라 **플랫폼이 직접** 연결한다: 사이드카가 토큰을 가졌을 때 agent가 매 턴 러너에 `--k3s-mcp-url http://127.0.0.1:8093/<K3s MCP 경로>`를 넘기고, 러너는 그것을 SDK `mcpServers`의 `k3s` 서버(인증 헤더 없음)로 등록하며 `mcp__k3s__*` 도구를 권한 정책에서 허용한다. 토큰이 없으면(키 없음) 사이드카는 unconfigured로 떠 `/healthz`가 `configured:false`를 알리고, 세션은 K3s MCP 도구도 플러그인도 없이 뜬다 — 실패가 아니다. 사이드카가 끝내 답하지 않거나 시드·설치가 실패해도 pod를 죽이지 않고 경고와 함께 그 부분 없이 뜬다(codex와 같다). 사이드카가 쓰는 두 상류 주소 `k3s-mcp-url`·`plugin-marketplace-url`은 optional 주소류 키로 각각 `K3S_MCP_URL`·`PLUGIN_SEED_MARKETPLACE_URL`에 주입되며, 없거나 비면 프로덕션 기본값(`https://homelab-k3s-mcp.llkm.nl/mcp`, `https://github.com/dlddu/plugin-marketplace.git`)을 쓴다. K3s MCP 주소는 사이드카가 **HTTPS만** 받으므로 평문 주소로 재정의할 수 없다.

  주 컨테이너는 ConfigMap 또는 literal에서 얻은 non-empty effective model도 `^(~[A-Za-z0-9][A-Za-z0-9._:/-]{0,126}|[A-Za-z0-9][A-Za-z0-9._:/-]{0,127})$`로 다시 검증한다. 선행 `~` 하나는 OpenRouter moving alias를 지원하며 전체 길이 상한은 128자다. invalid ConfigMap 값은 CLI argv로 넘기지 않고 data-plane agent 시작을 실패시킨다.

  별도의 optional `models` 키는 모델 선택 UI를 위한 **순서가 있는 soft catalog**이며 JSON string array로 저장한다. Deployment는 공개 설정인 `model`과 `models`를 각각 control plane의 `CLAUDE_CODE_DEFAULT_MODEL`과 `CLAUDE_CODE_MODELS` 환경 변수로 키 단위 투영하고, 공급자 연결 설정인 `base-url`·`auth-token`은 주입하지 않으며 Secret 읽기 권한도 주지 않는다. `CLAUDE_CODE_CONFIG_CONFIGMAP` 이름을 기본값에서 바꾸면 Deployment의 `CLAUDE_CODE_DEFAULT_MODEL`과 `CLAUDE_CODE_MODELS`의 `valueFrom.configMapKeyRef.name`을 같은 literal 이름으로 함께 patch해야 한다(Kubernetes는 env 값을 ConfigMap ref 이름으로 동적 치환하지 않는다). 값이 없거나 빈 문자열 또는 `[]`이면 catalog는 빈 배열이고 기존 free-text 모델 입력을 유지한다. 비어 있지 않은 값은 control-plane 시작 시 JSON string array인지 엄격히 검사하고, 각 항목에 세션 model과 같은 pattern(`^(~[A-Za-z0-9][A-Za-z0-9._:/-]{0,126}|[A-Za-z0-9][A-Za-z0-9._:/-]{0,127})$`)을 적용한다. 빈 항목·앞뒤 공백·중복·reserved alias `platform-default`·JSON `null`·배열 외 값은 설정 오류로 시작을 실패시킨다. `GET /api/v1/config`는 concrete ConfigMap model이 있으면 이를 `defaultModel`로, missing/empty면 `platform-default`를 반환하고 `models` catalog와 함께 `Cache-Control: no-store`로 공개한다. UI는 concrete default를 `<model> (platform default)` 한 항목으로 합쳐 표시하고 그 선택의 create request에서는 model을 생략한다. provider credential은 공개하지 않는다. catalog는 선택 편의만 제공하므로 목록 밖의 유효한 model도 Create Session API가 계속 허용한다.

  singular `model` ConfigMap 변경은 `platform-default` 주 컨테이너가 다음에 시작될 때(새 세션 pod, snapshot 복원으로 재생성되는 pod, 기존 pod의 container restart) 적용되고 실행 중인 컨테이너나 concrete-model 세션 환경을 즉시 바꾸지 않는다. UI에 표시하는 singular `model`과 plural `models`는 모두 control-plane 시작 시 읽는 환경 snapshot이므로 Deployment rollout 뒤에 config API와 UI에 반영된다. 따라서 세션 metadata의 `platform-default` 별칭은 불변이지만 복원·재시작 시점의 플랫폼 기본 설정이 달라졌다면 유효 provider model은 달라질 수 있다.
- **달성 가치**: V1
- **검증 방법**: ConfigMap의 필수 HTTPS `base-url`과 Secret의 필수 `auth-token`이 credential-proxy sidecar에만 주입되고 주 컨테이너에는 localhost URL·placeholder와 loopback `K3S_MCP_PROXY_URL`만 있으며 Secret 참조가 없음을 확인한다. `k3s-mcp-proxy` sidecar만 선택 `k3s-mcp-token`을 optional SecretKeyRef로, optional `k3s-mcp-url`·`plugin-marketplace-url`을 optional ConfigMapKeyRef로 받고 loopback에 바인딩하며, 세션의 `plugins`를 `PLUGIN_SEED_PLUGINS`로 받는지 확인한다. entrypoint는 어떤 타입에서도 부트스트랩 없이 agent를 exec하는지 확인한다. agent가 주 컨테이너의 `K3S_MCP_TOKEN`·loopback이 아닌 사이드카 주소를 거부하고, 사이드카 시드의 고른 플러그인만 로컬 마켓플레이스로 펼쳐(K3s 서버는 빼고 다른 MCP 서버는 그대로) 설치하며, managed settings가 설치된 것만 켜는지 확인한다. 사이드카가 configured일 때만 러너 argv에 `--k3s-mcp-url`이 실리고 러너가 그것을 `k3s` MCP 서버로 등록·허용하는지, unconfigured·시드 실패·설치 실패에서 세션이 K3s MCP·플러그인 없이 뜨는지 확인한다. pod가 `data-plane` ServiceAccount와 token을 사용하고 일반 클러스터 리소스에는 `get/list/watch`가 가능하지만 Secret `get/list/watch`는 거부됨을 확인한다. sidecar가 loopback에만 바인딩되고 평문 HTTP·고정 upstream 외 목적지·허용 목록 밖 요청 헤더·CONNECT/Upgrade를 거부하거나 제거하며, 중간 1xx 응답도 자격 증명을 누출하지 않음을 확인한다. optional `ca-cert`가 credential-proxy 컨테이너에만 optional ConfigMapKeyRef로 있고 주 컨테이너에는 없음을 확인한다. 값이 있으면 그 발급자가 서명한 사설 게이트웨이 upstream에 도달하고, 같은 설정에서 공개 발급 upstream의 검증도 계속 성공하며(신뢰 확대가 기존 신뢰를 약화하지 않는다), 키가 없거나 값이 비면 시스템 풀만 쓰고, 인증서가 하나도 없는 비어 있지 않은 번들은 proxy 시작 실패임을 확인한다. 지연 가능한 테스트 upstream이 첫 safe SSE chunk를 flush한 뒤 EOF를 막아도 proxy client가 release 전에 그 chunk를 받고, token을 response read 여러 개에 나누어도 어느 pre-release chunk에도 원문이 없으며 raw upstream 64 MiB SSE 상한을 full-body buffer 없이 지키는지 확인한다. 생성 요청의 자격 증명 필드는 unknown field로 400 거부되고 세션 조회 응답과 read/SSE 출력에 토큰 문자열이 포함되지 않음을 확인한다. runner에서도 token을 여러 stdout/stderr write에 나누어도 중간 SSE event에 원문이 없어야 한다. `platform-default` 세션의 주 컨테이너만 optional `model` ConfigMapKeyRef를 가지며, ConfigMap 값이 비어 있지 않으면 그 값으로 실행하고 키가 없거나 값이 비면 `--model`을 생략하는지 확인한다. 구체 `model`로 생성한 세션은 literal 환경 변수를 사용해 ConfigMap 기본값보다 우선하고, explicit empty/null/비문자열·앞뒤 공백·invalid pattern은 400임을 확인한다.

> ✅ **구현 결정 (K3s MCP 토큰을 사이드카로, 2026-11-13, 사용자 결정)**: 주 컨테이너에 필수 `k3s-mcp-token`을 주입하고 `entrypoint.sh`가 agent 시작 전에 플러그인을 부트스트랩하던 배선을 걷고, codex와 같은 loopback `k3s-mcp-proxy` 사이드카로 옮겼다. 토큰은 이제 **선택**이다. K3s MCP는 플러그인(`mcp-servers`)을 고르지 않아도 플랫폼이 직접 연결하며, 플러그인은 사이드카 시드로 설치된다. 아래 두 노트의 「진입점」은 지금의 agent 설치를 가리킨다. kind e2e는 codex처럼 토큰 없이 돈다(`../test/e2e.md`).

> 📌 **2026-11-12 (AC-L1 개정)**: 타입 기본 플러그인은 **없다** — `plugins`를 고르지 않은 세션은 진입점이 플러그인 부트스트랩(K3s MCP 토큰 요청·마켓플레이스 추가·설치)을 건너뛰고, 관리형 설정은 아무 플러그인도 켜지 않는다. 아래 07일 노트와 위 설명의 `session-platform@dlddu-plugins`는 세션이 그 플러그인을 고른 경우의 동작이다(`session-plugins.md`).

> 📌 **2026-11-07 (AC-L1)**: 위의 `session-platform@dlddu-plugins` 설치는 이제 **타입 기본값**이다 — 세션이 생성 시 `plugins`를 고르면 진입점은 그 목록만 설치하고 관리형 설정도 그 목록만 켠다(`session-plugins.md`).

  공개 `model`과 `models`만 control-plane 환경에 키 단위 투영되고 credential은 없는지 확인하고, custom 설정 ConfigMap 이름을 쓸 때 두 ConfigMap ref 이름이 함께 patch되는지 확인한다. unset/empty/`[]`는 config API의 non-null 빈 배열과 free-text UI로 이어져야 한다. 올바른 배열은 순서대로 노출되고, malformed JSON·null·배열 외 값·빈/공백/invalid/중복/reserved 항목은 control-plane startup 오류인지 확인한다. config 응답은 concrete default 또는 fallback `platform-default`와 catalog만 포함하고 `Cache-Control: no-store`이며, catalog 밖 valid model도 API로 생성되는지 검증한다. singular `model` 변경은 새/복원 pod와 container restart의 실행값에 반영되고, singular/plural UI snapshot은 control-plane rollout 뒤에 함께 반영되는지 확인한다.

> ✅ **구현 결정 (모델 정책, 2026-08-08; 2026-08-09 개정)**: model은 workload type과 함께 생성 시 확정되어 불변이다. `platform-default`는 특정 공급자 모델 버전을 API에 하드코딩하지 않는 세션 메타데이터 별칭이다. 이 별칭의 유효 모델은 플랫폼 설정의 optional `model` 키(2026-11-02부터 ConfigMap)로 운영자가 선택하며, 키가 없거나 비면 설치된 Claude Code CLI의 기본 선택에 위임한다. 구체 세션 model은 literal 값으로 이 플랫폼 기본값보다 우선한다.

> ✅ **구현 결정 (모델 카탈로그, 2026-08-09)**: optional `model`과 `models`는 control-plane rollout 단위의 UI default와 soft catalog다. `GET /api/v1/config`가 concrete default 또는 fallback alias와 catalog를 공개하되 Create Session API의 allowlist로 사용하지 않으며, 빈 catalog는 기존 free-text 입력을 보존한다.

> ✅ **구현 결정 (워크로드 타입 목록, 2026-10-23)**: `GET /api/v1/config`가 `workloadTypes` 배열로 이 배포가 생성할 수 있는 타입(셸은 항상, 나머지는 이미지가 설정된 것만)을 표시 순서대로 공개한다. 각 항목은 `type`·`label`·`description`·`takesModel`·`input`(`prompt`|`terminal`)·`defaultModel`·`models`이고, `defaultModel`·`models`의 의미는 위 모델 카탈로그 결정과 같다(`takesModel=false`면 `defaultModel`은 `null`, `models`는 빈 배열). minimax-code는 control plane이 그 ConfigMap을 읽지 않으므로 `platform-default`와 빈 catalog다. 외부 클라이언트는 이 목록으로 타입 선택과 생성 요청 검증을 하므로 타입 추가에 클라이언트 배포가 필요 없다. 기존 `claudeCode` 필드는 하위 호환을 위해 유지한다. 목록은 표시용이며 Create Session API의 검증 범위를 바꾸지 않는다.

> ✅ **구현 결정 (설정·자격 증명 분리, 2026-11-02)**: 운영의 플랫폼 Secret은 external-secrets 가 SSM 에서 렌더한다(flux-cd-apps). 그 Secret에서 자격 증명이 아닌 키를 ConfigMap `claude-code-config`(`CLAUDE_CODE_CONFIG_CONFIGMAP`)로 옮겨, Secret `claude-code-credentials`에는 `auth-token`·`k3s-mcp-token`만 남겼다. 키 이름, 필수/선택 여부, 어느 컨테이너에 들어가는지는 하나도 바뀌지 않았다 — 바뀐 것은 pod spec이 그 키를 `secretKeyRef` 대신 `configMapKeyRef`로 읽는다는 것뿐이다. control plane은 두 객체를 Kubernetes API로 읽지 않고 pod spec과 자기 Deployment env에서 이름으로만 참조하므로 RBAC은 변하지 않는다. 세션 pod의 `data-plane` 서비스 어카운트는 `view`로 ConfigMap을 읽을 수 있지만 그 안에는 자격 증명이 없다.

> ✅ **구현 결정 (이미지/모드, 2026-08-08)**: 하나의 data-plane 이미지에 PTY shell과 Claude Code CLI를 포함하고(*2026-11-01*: CRIU 바이너리는 제거됐다) `DATA_PLANE_WORKLOAD`로 시작 모드를 분기한다. Kubernetes pod label/env와 control-plane의 immutable workload spec이 선택한 모드를 끝까지 전달한다.

### AC-E7: 공급자 인증 모드 — Claude 구독(OAuth 토큰) 또는 게이트웨이
- **설명**: `claude-code`의 공급자 인증은 control plane 설정 `CLAUDE_CODE_AUTH_MODE`가 고른다 (2026-11-07 사용자 결정: 운영은 OpenRouter 게이트웨이에서 Claude 구독으로 옮긴다).
  - **`subscription`** (운영 기본, `deploy/base/deployment.yaml`): 플랫폼 Secret(`CLAUDE_CODE_CREDENTIALS_SECRET`, 기본 `claude-code-credentials`)의 **필수** 키 `oauth-token` — `claude setup-token`이 발급하는 장기 OAuth 토큰 — 을 주 컨테이너가 `CLAUDE_CODE_OAUTH_TOKEN`으로 받는다(secretKeyRef, 값을 pod spec에 쓰지 않는다). 모든 구독 세션이 이 토큰 하나를 함께 쓰며, 인증 풀(`agent-auth-pool.md`)을 쓰지 않는다 — 슬롯 PVC·Lease가 없고 세션 수에 풀 상한도 없다. 파드에는 credential-proxy 사이드카가 **없고**, 주 컨테이너는 `ANTHROPIC_BASE_URL`·`ANTHROPIC_AUTH_TOKEN`·`ANTHROPIC_API_KEY`를 받지 않는다. 에이전트는 그중 하나라도 있거나 `CLAUDE_CODE_OAUTH_TOKEN`이 비었거나 공백·줄바꿈을 품으면 기동을 거부한다. CLI는 공급자에 직접 붙고 로그인 단계가 없다. 토큰은 다른 자격 증명처럼 출력 redaction 대상이다. 주 컨테이너는 이 모드를 `CLAUDE_CODE_AUTH_MODE=subscription`으로 받는다. 모델은 게이트웨이와 따로 고른다 — 게이트웨이의 `model`·`models`(OpenRouter id)는 구독에서 뜻이 없고 `approval-gated`가 계속 읽으므로, 같은 ConfigMap의 선택 키 `subscription-model`·`subscription-models`(control plane `CLAUDE_CODE_SUBSCRIPTION_DEFAULT_MODEL`·`CLAUDE_CODE_SUBSCRIPTION_MODELS`)가 이 모드의 UI 카탈로그이고, `platform-default` 파드는 `subscription-model`을 읽는다(없으면 CLI 기본).
  - **`gateway`**: AC-E6 그대로 — loopback credential-proxy가 ConfigMap `base-url`과 Secret `auth-token`을 들고 주 컨테이너는 placeholder만 본다. `CLAUDE_CODE_OAUTH_TOKEN`도 받지 않는다. e2e(공급자 대역)와 되돌리기용으로 남긴다.

  값이 비면 `gateway`, 그 밖의 값은 control plane 기동 실패다. 두 모드 모두 이미지가 설정되어 있으면 `GET /config`에 나온다.

  토큰은 세션 안에서 CLI와 그 도구(Bash 등)가 읽을 수 있다 — 이전의 슬롯 로그인 파일(`$HOME/.claude/.credentials.json`)과 같은 노출 수준이고, 프록시로 숨기지 않는다(AC-N5와 같은 대가). 토큰 교체는 Secret을 바꾸면 그 뒤에 시작하는 주 컨테이너(새 세션, 복원, 컨테이너 재시작)부터 적용된다.

  *텔레메트리 (2026-12-01 사용자 결정)*: `subscription` 주 컨테이너는 codex-manager(codex-workload AC-J6 예외)와 같은 Grafana Cloud OTLP 게이트웨이로 CLI의 메트릭·이벤트·트레이스를 보낸다. ConfigMap의 선택 `otel-endpoint`·`otel-username`과 Secret의 선택 `otel-token`을 `CLAUDE_CODE_OTEL_ENDPOINT`·`_USERNAME`·`_TOKEN`으로, 세션 id를 `SESSION_ID`로 받는다. 에이전트는 러너 환경에 Claude Code 공식 변수(`CLAUDE_CODE_ENABLE_TELEMETRY=1`, `OTEL_{METRICS,LOGS,TRACES}_EXPORTER=otlp`, `CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1`, `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, `OTEL_EXPORTER_OTLP_ENDPOINT`, Basic 인증 `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE=cumulative`, `service.instance.id=<세션 id>`의 `OTEL_RESOURCE_ATTRIBUTES`)를 더한다. *2026-12-01 본문 수집(사용자 결정)*: `OTEL_LOG_USER_PROMPTS=1`·`OTEL_LOG_ASSISTANT_RESPONSES=1`·`OTEL_LOG_TOOL_DETAILS=1`·`OTEL_LOG_TOOL_CONTENT=1`로 프롬프트·응답·도구 인자·도구 출력 본문까지 보낸다(속성당 60KB에서 잘림). 원시 API 본문(`OTEL_LOG_RAW_API_BODIES`)은 보내지 않는다. 대가: 도구가 읽은 파일·명령 출력이 그대로 외부(Grafana Cloud)로 나가며, 출력 redaction은 텔레메트리에 걸리지 않는다. 사용자·토큰 중 하나만 있으면 경고 후 텔레메트리 없이 뜨고, 토큰과 헤더는 redaction 대상이다. 토큰은 OAuth 토큰과 같은 노출 수준이다(도구가 환경변수를 읽을 수 있다). `gateway` 모드는 모든 자격 증명을 프록시 사이드카에 두므로 이 배선을 하지 않는다.
- **달성 가치**: V3, V1
- **구체화 대상**: AC-E6(공급자 자격 증명 배치)를 구독 계정에 맞춘 것
- **검증 방법**: `subscription`에서 제출된 pod spec에 credential-proxy 컨테이너·`ANTHROPIC_*` env·슬롯 PVC가 없고, `CLAUDE_CODE_AUTH_MODE=subscription`과 `claude-code-credentials`/`oauth-token`을 가리키는 필수 secretKeyRef `CLAUDE_CODE_OAUTH_TOKEN`이 있고, 텔레메트리용 선택 참조(`otel-endpoint`·`otel-username`·`otel-token`)와 `SESSION_ID`가 있음을 확인한다(`gateway`에는 없다). 슬롯을 준 구독 세션 생성은 pod 없이 거부된다. `gateway`에서는 AC-E6의 모양 그대로이고 `CLAUDE_CODE_OAUTH_TOKEN`이 없음을 확인한다. 에이전트 단위 테스트로 `subscription` 주 컨테이너가 토큰이 없거나 공백을 품거나 `ANTHROPIC_*`가 있으면 기동을 거부하고(거부 메시지에 토큰 값이 없다), 토큰이 redaction 목록에 있음을 확인한다.

> ✅ **구현 결정 (구독 인증을 OAuth 토큰으로, 2026-11-12 사용자 결정)**: 2026-11-07의 구독 모드는 인증 풀 `claude-code`의 슬롯에 `claude auth login --claudeai` 결과(`.credentials.json`)를 두고, 빈 슬롯이면 첫 프롬프트가 URL 안내 → 다음 write를 코드로 받는 두 단계 로그인을 돌았다. 이를 `claude setup-token`의 장기 OAuth 토큰 하나를 Secret에서 주입하는 방식으로 바꿨다 — ① 세션마다·슬롯마다 사람이 로그인할 필요가 없고 ② setup-token 토큰은 refresh token처럼 쓸 때마다 바뀌지 않아 독점 임대(AC-N2)의 이유가 없다. 로그인 흐름(`claude auth status`/`login` 호출, 프롬프트 보류, `[login code]` 기록)과 `claude-code` 풀(`CLAUDE_CODE_AUTH_SLOTS`·`_STORAGE_CLASS`·`_STORAGE_SIZE`)을 걷었다. 모드 이름 `subscription`과 모델 카탈로그 키는 그대로다. 이미 만들어진 슬롯 PVC `<네임스페이스>-claude-code-auth-<i>`와 Lease `claude-code-auth-<i>`는 control plane이 지우지 않으므로(AC-N1) 운영자가 정리한다.

### AC-E8: 세션 추론 수준(`reasoningEffort`) — 생성 시 고정
- **설명**: 생성 요청은 선택 필드 `reasoningEffort`를 받는다. 이 필드를 받는 타입은 `claude-code`와 `codex-task`(AC-M4)뿐이고, 다른 타입에 주면 pod 생성 전 400이다. 값은 타입마다 정해진 목록 중 하나이고(`claude-code`: `low`·`medium`·`high`·`xhigh`·`max` — CLI의 `--effort`), 빈 문자열·비문자열·목록 밖은 400이다. 생략하면 세션에 저장하지 않고 CLI의 기본값을 쓴다. 값은 모델·타입처럼 **생성 시 고정**이다 — 세션 레코드의 `reasoningEffort`로 조회 응답에 나오고, 동결·복원을 건너 유지되며, 바꾸려면 새 세션을 만든다. `GET /config`의 각 타입 항목은 `reasoningEfforts` 배열을 내놓는다(받지 않는 타입은 빈 배열). `claude-code` 파드는 `CLAUDE_CODE_EFFORT`로 받고 모든 실행 argv에 `--effort <값>`을 붙인다. 승인 게이트 타입 `minimax-code`는 받지 않는다.
- **달성 가치**: V8
- **구체화 대상**: AC-E1(타입 선택)과 같은 축 — 세션 생성 시 고르는 작업 환경에 추론 수준을 더한 것
- **검증 방법**: `reasoningEffort=max`로 만든 `claude-code` 세션의 조회 응답·파드 env·실행 argv에 그 값이 있음을 확인한다. `shell`·`minimax-code`·`codex-manager`에 주면 400이고 파드가 없음을 확인한다. `GET /config`가 타입별 목록을 내놓고, 세션 생성 화면이 그 목록이 빈 타입에서는 선택지를 숨김을 확인한다.

### AC-E9: GitHub 단명 토큰은 대화를 거치지 않고 git·gh 설정 파일로 들어간다
- **설명**: K3s MCP 사이드카(AC-E6)가 토큰을 가진 파드에서 러너는 MCP 서버 `github`를 하나 더 등록한다 — 에이전트 바이너리를 stdio 서버로 띄운 것(`/agent github-credentials-mcp --k3s-mcp-url <사이드카 MCP 주소>`)이고, 러너 argv의 `--github-credentials-agent <경로>`는 `--k3s-mcp-url`과 함께일 때만 받는다. 도구는 `github_credentials_install` 하나다. 인자는 K3s MCP `github_app_installation_token`의 인자(`repositories`·`permissions`)이며 **바꾸지 않고 그대로** 넘긴다 — 무엇을 발급할지는 그 도구를 직접 부를 때와 같이 K3s MCP의 판단이다(2026-12-09 사용자 결정). 서버는 루프백 사이드카로 그 도구를 부르고(K3s MCP 토큰은 여전히 사이드카에만 있다), 받은 `ghs_` 토큰을 HOME의 git·gh 파일에 직접 쓴다:
  - `~/.git-credentials` — `https://x-access-token:<토큰>@github.com` 한 줄. 다른 호스트 줄은 그대로 두고 `github.com` 줄만 바꾼다(0600).
  - `~/.gitconfig` — `credential.https://github.com.helper = store`(`--replace-all`이라 거듭 불러도 한 항목).
  - `~/.config/gh/hosts.yml` — `github.com` 블록만 바꾸고 다른 호스트 블록은 그대로 둔다(`user: x-access-token`, `git_protocol: https`, 0600).
  - `~/.config/gh/config.yml` — 최상위 `version` 이 없을 때만 `version: "1"` 을 더한다. 없으면 gh가 첫 실행에 hosts.yml을 다계정 형식으로 옮기며 사용자 이름을 조회하는데, 설치 토큰은 그 조회를 할 수 없어 모든 gh 명령이 실패한다. 나머지 gh 설정은 그대로 둔다.

  도구 결과는 만료 시각·레포 선택·권한(K3s MCP가 알려 준 그대로)과 쓴 파일 경로뿐이고 **토큰은 싣지 않는다**. 업스트림의 오류 문장도 토큰 모양(`gh?_…`·`github_pat_…`)을 가린 뒤에만 결과에 싣는다. 그래서 토큰은 대화·세션 출력·텔레메트리에 남지 않는다. 파일은 HOME에 그대로 두므로 동결 아카이브에 함께 실린다(2026-12-09 사용자 결정 — 수명이 약 1시간이라 복원된 세션에서는 이미 만료돼 있고, 필요하면 도구를 다시 부른다). K3s MCP의 `github_app_installation_token`은 그대로 열려 있다 — 이 도구는 토큰을 모델에 건네지 않는 길을 **더하는** 것이지 기존 길을 닫지 않는다. 사이드카가 토큰을 갖지 않으면 서버를 등록하지 않는다.
- **달성 가치**: V1
- **구체화 대상**: AC-E6(자격 증명 배치) — 사이드카에 둔 K3s MCP 토큰으로 얻는 2차 자격 증명도 모델 컨텍스트 밖에 둔 것
- **검증 방법**: 사이드카가 configured인 세션의 러너 argv에 `--github-credentials-agent`가 `--k3s-mcp-url` 뒤에 있고 러너가 `github` stdio 서버를 등록·허용하는지, unconfigured면 둘 다 없는지 확인한다(에이전트·러너 단위 테스트). 가짜 K3s MCP로 도구를 부르면 인자가 그대로 전달되고, 세 파일에 토큰이 쓰이며, 도구 결과에 토큰이 없음을 확인한다(JSON·SSE 응답 둘 다). 다른 호스트의 자격 증명·hosts 블록이 보존되고 거듭 불러도 `github.com` 항목이 하나임을, 업스트림 오류에서는 아무 파일도 쓰지 않고 오류 문장의 토큰이 가려짐을 확인한다.

> ✅ **구현 결정 (2026-12-09, 사용자 결정)**: 대상 파일은 git(`~/.git-credentials` + helper)과 gh(`hosts.yml`) 둘 다, 발급 범위는 K3s MCP 도구 인자를 그대로 전달, 토큰 파일은 HOME에 그대로 둔다(아카이브에서 따로 빼지 않는다). Codex 쪽은 셸이 있는 `codex-task`에만 같은 서버를 붙인다(`codex-task-workload.md` AC-M5) — `codex-manager`는 셸이 꺼져 있어 git·gh를 실행할 수 없다(AC-J5).

### AC-E10: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다
- **설명**: 공개 API `POST /api/v1/sessions/{id}/github-credentials`는 `claude-code`·`codex-task` 세션 하나를 지목해, **그 세션의 파드**가 자기 K3s MCP 사이드카로 단명 GitHub 토큰을 발급받아 자기 HOME의 git·gh 설정에 설치하게 한다. 본문은 선택이고 `repositories`(문자열 배열)·`permissions`(이름 → 수준 문자열) 두 필드만 받으며 K3s MCP `github_app_installation_token`에 **그대로** 넘긴다(그 밖의 필드·`null`은 400). 주로 codex-chat(매니저) 세션이 K3s MCP의 `session_github_credentials_install`로 부른다 — 매니저가 `session_create`로 만들고 `session_write`로 일을 맡기는 작업 세션에, 일을 맡기기 전에 자격 증명을 넣는 경로다(2026-12-09 사용자 결정).
  - **흐름**: 제어면은 세션 타입을 확인한 뒤(그 밖의 타입은 422, 파드에 닿기 전) write와 같이 유휴 세션을 깨우고 동결된 세션은 복원한 다음, 세션 파드 에이전트의 `POST /github-credentials`에 본문을 넘긴다. 에이전트는 AC-E9의 설치 로직을 그대로 돌린다 — 루프백 사이드카로 발급, `~/.git-credentials`·`~/.gitconfig` helper·`~/.config/gh/hosts.yml`·`config.yml`의 `version`. 같은 세션에 다시 부르면 github.com 자격 증명이 바뀐다(만료 뒤 갱신).
  - **토큰은 대상 파드 밖으로 나가지 않는다**: 에이전트 응답·제어면 응답은 만료 시각·레포 선택·권한·쓴 파일 경로와 세션·분기(`path`)뿐이다. 그래서 부른 쪽의 대화에도, 제어면·K3s MCP의 응답에도 토큰이 없다.
  - **거부의 구분**: 대상 타입 아님 422 · 인자 오류 400 · 대상 사이드카에 K3s MCP 토큰 없음 503 · K3s MCP가 발급하지 않음 502(어느 경우에도 파일을 쓰지 않는다) · 테넌트 밖의 세션 404(다른 세션 API와 같은 범위).
  - **발급 범위**: 토큰을 발급하는 호출자는 대상 세션의 사이드카다. 그래서 K3s MCP의 호출자별 상한은 부른 매니저가 아니라 대상 세션 사이드카의 K3s 토큰에 걸린다 — 두 타입의 Secret이 같은 토큰을 가지면 범위도 같다.
- **달성 가치**: V1
- **구체화 대상**: AC-E9(같은 설치를 세션 자신이 부르는 경로)와 AC-E6의 토큰 배치 — 2차 자격 증명을 부른 쪽 컨텍스트 밖, 그것을 쓰는 파드 안에만 둔다
- **검증 방법**: 에이전트 경로가 자기 사이드카로 발급해 자기 HOME에 쓰고 응답에 토큰이 없는지, codex-manager(404)·사이드카 토큰 없음(503)·발급 거부(502)·배열 본문(400)에서 아무것도 쓰지 않는지 확인한다(에이전트 단위 테스트). 제어면 클라이언트가 상태 코드를 세션 오류로 옮기는지, 서비스가 동결된 세션을 복원한 뒤 그 파드로 보내고 다른 타입은 파드에 닿기 전에 거절하는지, API가 테넌트 범위·422·400·503을 지키는지 확인한다(제어면 단위 테스트). K3s MCP 쪽 도구는 `dlddu/homelab-k3s-mcp`의 `prd-session-github-credentials-install`이 갖는다.

> ✅ **구현 결정 (2026-12-09, 사용자 결정)**: 부르는 곳은 codex-chat 세션, 저장되는 곳은 지목한 작업 세션. 경로는 K3s MCP의 `session_` 도구 + 이 공개 API(`session_write`와 같은 길). 대상은 `claude-code`·`codex-task` 세션 전부. AC-E9(세션 자신이 부르는 도구)는 그대로 둔다 — 둘 다 쓴다.
