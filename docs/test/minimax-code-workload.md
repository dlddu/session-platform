# 테스트 문서: 세션 워크로드 — MiniMax Code CLI (minimax-code)

> [PRD](../prd/minimax-code-workload.md)의 AC 별 완료 조건과 검증 방법을 둔다. 이 타입의 사람이 읽는 테스트 시나리오(`검증 AC` 줄)는
> 아직 없다 — 지금의 검증은 아래 각 AC 의 단위·통합 테스트까지이고, 시나리오를 더하면 `scripts/e2e/check-scenario-mapping.sh` 의
> 규칙에 따라 e2e 파일이나 유예 행이 함께 필요하다. 승인 게이트 계약(AC-F2~F6)의 시나리오는 [`approval-gate.md`](approval-gate.md)가
> 이 타입의 세션으로 돈다.

## AC 별 완료 조건

> 2026-12-15 PRD 정리 때 PRD 본문·확정 항목·📌 단락을 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지 않는다. 정리 전 원문,
> 결정의 근거와 실측 기록, 남은 일은 [PRD 이력](../prd/history/minimax-code-workload.md)에 있다. 이 절에는 `검증 AC` 줄이 없어 커버
> 집계에 들어가지 않는다.

### AC-G1 완료 조건

> AC-G1: 워크로드 타입 `minimax-code` 선택

- **1.** 생성 요청의 `workloadType` 허용값에 `minimax-code` 가 있다. 필드 생략만 `shell` 로 해석하는 규칙, explicit empty/null/비문자열·허용값 밖 입력을 pod 생성 전에 400 으로 거부하는 규칙, 타입 불변 규칙은 AC-E1 과 같다.
- **2.** control plane 은 이 타입에 워크로드 파드(주 컨테이너 하나, 사이드카 없음)와 그 세션 전용 헬퍼 파드 하나(세션 MCP·credential-proxy·K3s MCP 프록시 컨테이너 셋, AC-G6)를 함께 프로비저닝한다.
- **3.** 배포가 이 타입의 이미지를 설정하지 않았으면 생성은 셸로 되돌아가지 않고 실패한다.
- **4.** `model` 필드 계약(생략=`platform-default`, 불변, pattern 검증, 구체 값은 ConfigMap 기본값보다 우선)은 AC-E6 그대로다. `mcode` 는 공급자 항목을 통해서만 모델을 고르므로, `platform-default` 이면서 ConfigMap 에 `model` 키가 없거나 비어 있으면 data plane 내장 기본값 `MiniMax-M3.1-Flash` 를 쓴다.

- **검증 방법**: `workloadType=minimax-code` 로 세션을 생성하면 워크로드 파드(컨테이너 하나)와 헬퍼 파드(컨테이너 셋)가 함께 기동되고 조회 응답의 타입·모델이 기대값임을 확인한다. 이미지 미설정 배포에서는 pod 없이 실패함을 확인한다. 잘못된 model 은 400 임을 확인한다.

### AC-G2 완료 조건

> AC-G2: write = `mcode exec` 1회 실행, read = assistant 메시지 텍스트

- **1.** 큐·바운드·커서·대화 연속성은 AC-E2~E4 그대로다 — 1 MiB 프롬프트 413, 64개·8 MiB 큐 429, 실행당 16 MiB·세션 256 MiB 출력 한도, 첫 **성공** 실행 이후에만 `--continue`.
- **2.** 한 번의 실행: `mcode exec --config <관리형 설정> --model custom_provider:session-platform/<모델> --permission full --effort xhigh --output-format stream-json [--continue] -- "<payload>"`. `--` 뒤 payload 는 옵션이 아닌 단일 positional argv 다.
- **3.** 권한 `full`, 추론 강도 `xhigh` 는 고정이다 — 상위 버전의 기본값 변경이 실행 방식을 바꾸지 못한다. 도구의 경계는 실제 자격 증명을 갖지 않고(AC-G3) 헬퍼 파드 밖으로 나갈 수 없는(AC-G6) 세션 파드다.
- **4.** 관리형 설정은 세션 모델에 추론 강도 선택지(항상 켜진 adaptive thinking)를 선언하고, 한도가 알려진 모델(`MiniMax-M3.1-Flash`: 컨텍스트 512k·출력 128k)에는 그 한도도 선언한다.
- **5.** data plane 은 stdout JSONL 에서 `agent_message` 항목의 `contentDelta` 만 순서대로 투영하고, 항목이 끝날 때(`item.completed`) 줄바꿈을 맞춘다. 델타 없이 끝난 항목은 완료 레코드의 `content` 로 한 번만 투영한다. reasoning·tool_call·생명주기 레코드는 사용자 출력이 아니다.
- **6.** 실패한 turn 은 `mcode` 가 stderr 에도 보고하므로 따로 투영하지 않고, stderr 는 AC-E3 대로 진단 출력으로 같은 버퍼에 합쳐진다.

- **검증 방법**: 모든 write 의 argv 에 `--permission full --effort xhigh` 가 있고, 관리형 설정의 세션 모델 정의가 `xhigh` 를 추론 강도 선택지로 담으며 `MiniMax-M3.1-Flash` 에는 512k/128k 한도를 담음을 확인한다. 첫 write 의 argv 에 `--continue` 가 없고 성공 후 두 번째 write 에는 있음을 확인한다. `--` 로 시작하는 프롬프트가 옵션으로 해석되지 않음을 확인한다. reasoning·tool_call 이 섞인 스트림에서 assistant 텍스트만, 중복 없이, 메시지마다 줄바꿈되어 투영됨을 확인한다.

### AC-G3 완료 조건

> AC-G3: 공급자 자격 증명은 이 타입 전용 Secret(설정은 전용 ConfigMap), 배치는 AC-F6 헬퍼 파드

- **1.** 플랫폼 Secret `minimax-code-credentials` 와 ConfigMap `minimax-code-config`(이름은 control plane 설정 `MINIMAX_CODE_CREDENTIALS_SECRET`·`MINIMAX_CODE_CONFIG_CONFIGMAP` 으로 바꿀 수 있다)의 키 이름·의미·어느 쪽에 드는지는 AC-E6 과 같다 — Secret 은 자격 증명(`auth-token`, AC-G5 의 `k3s-mcp-token`)만, ConfigMap 은 나머지(`base-url`·`model`·`ca-cert`).
- **2.** 필수 `base-url`·`auth-token` 과 선택 `ca-cert` 는 헬퍼 파드의 credential-proxy 컨테이너에만, 선택 `model` 은 `platform-default` 세션의 주 컨테이너에만 주입된다. `base-url` 은 MiniMax 의 Anthropic 호환 엔드포인트(예: `https://api.minimax.io/anthropic`)이고 `auth-token` 은 Token Plan Subscription Key 또는 종량제 API 키다. proxy 는 AC-E6 그대로 토큰을 `Authorization: Bearer` 로 주입한다.
- **3.** 주 컨테이너는 헬퍼 파드의 프록시 주소(`ANTHROPIC_BASE_URL=http://<헬퍼 파드 IP>:8091`, loopback 이면 기동 거부)와 비밀이 아닌 placeholder 만 본다. 시작 시 `ANTHROPIC_API_KEY`·`CLAUDE_CODE_OAUTH_TOKEN`·`MINIMAX_API_KEY`·`MCODE_PROVIDER_API_KEY`·`K3S_MCP_TOKEN` 등 CLI 가 스스로 읽을 수 있는 자격 증명 변수가 하나라도 있으면 기동을 거부한다.
- **4.** 두 타입의 Secret·ConfigMap 은 섞이지 않는다 — `minimax-code` 파드의 어떤 컨테이너도 `claude-code` Secret·ConfigMap 을 참조하지 않고, control plane 은 두 타입의 이름이 같으면 기동을 거부한다.
- **5.** 주 컨테이너가 K3s MCP 토큰을 받아 플러그인을 부트스트랩하는 경로는 이 타입에 없다 — K3s MCP 도구는 AC-G5 로만 들어온다.
- **6.** `mcode` 가 읽는 설정은 data plane 이 기동할 때마다 상태 트리 바깥에 다시 쓰는 관리형 파일 하나로, 헬퍼 파드의 proxy 를 가리키는 Anthropic-messages 공급자 하나와 세션 모델만 선언하고 데이터 기여(data contribution)와 자가 업데이트를 끈다. agent 는 `MCODE_DISABLE_EVAL_CAPTURE=1` 로 실행 단계 보고 업로드를 막는다. 이 파일은 아카이브되지 않으므로 복원이 낡은 설정을 되살리지 못한다.

- **검증 방법**: 제출된 pod spec 에서 주 컨테이너에 Secret 참조가 없고 ConfigMap 참조는 이 타입 ConfigMap 의 선택 `model` 뿐이며, 헬퍼 파드 credential-proxy 컨테이너의 `auth-token`(필수)이 이 타입 Secret 을, `base-url`(필수)·`ca-cert`(선택)이 이 타입 ConfigMap 을 가리키고, 두 파드의 어느 컨테이너도 `claude-code` Secret·ConfigMap 을 참조하지 않음을 확인한다. 주 컨테이너에 직접 자격 증명이나 loopback 프록시 주소를 넣으면 agent 가 기동을 거부함을 확인한다.

### AC-G4 완료 조건

> AC-G4: 파일시스템 아카이브, 전용 게이트

- **1.** 동결·복원은 AC-E5 의 파일시스템 아카이브 그대로다 — 입장 차단과 큐 소진, 작업 디렉터리·HOME(`mcode` 의 대화 기록이 있는 `~/.minimax` 포함)·누적 출력 버퍼의 아카이브, generation 펜스, 복원 후 커서 연속성.
- **2.** 아카이브 무결성 검사는 상태 트리의 형태(작업 디렉터리·HOME·런타임 상태)만 본다 — 이 타입의 HOME 에는 플랫폼 소유 파일이 없으므로 Claude 관리형 설정을 요구하지 않는다.
- **3.** 외부 스토리지 전송은 이 타입 전용 게이트 `MINIMAX_CODE_ARCHIVE_ENABLED`(기본 off) 뒤에 있다. 게이트가 꺼져 있으면 동결 요청은 다른 타입의 체크포인터로 넘어가지 않고 `ErrCheckpointDisabled` 로 거부되며 파드는 유지된다.
- **4.** 동결은 헬퍼 파드도 함께 회수하고(AC-F4), 복원은 새 헬퍼 파드와 새 워크로드 파드를 함께 세운다.
- **5.** 공유 디렉터리(`SESSION_SHARED_DIR`)가 있으면 그 내용도 아카이브에 담고, 복원 때 그 라운드의 새 공유 볼륨에 전개한다(AC-F5). 공유 볼륨 opt-in(`SESSION_SHARED_VOLUME_STORAGE_CLASS`)이 꺼진 배포에는 담을 내용이 없다.

- **검증 방법**: 게이트 on 에서 동결→복원 후 타입·모델이 유지되고, 작업 디렉터리·`~/.minimax`·출력·커서가 보존되며, 복원 후 첫 write 에 `--continue` 가 붙음을 확인한다. 게이트 off 에서는 동결이 거부되고 파드가 남음을 확인한다. 복원 대상 파드가 아카이브 주석(`session-platform.dev/restore-archive`)을 가짐을 확인한다. 공유 볼륨이 있는 배포에서는 동결 전 그 볼륨에 둔 파일이 복원 후 새 볼륨에 같은 내용으로 남음을 확인한다.

### AC-G5 완료 조건

> AC-G5: K3s MCP 도구 — 토큰은 헬퍼 파드의 K3s MCP 프록시에만

- **1.** K3s MCP 토큰은 헬퍼 파드의 세 번째 컨테이너 `k3s-mcp-proxy` 에만 둔다 — 이 타입 Secret 의 선택 키 `k3s-mcp-token` 에서 이 컨테이너에만 주입된다(`claude-code` Secret 은 참조하지 않는다). `mcode` 는 플러그인 MCP 설정의 헤더에서 `${VAR}` 를 치환하지 않아 토큰을 CLI 가 직접 쓰게 하면 아카이브되는 HOME 에 평문으로 남기 때문이다.
- **2.** 이 컨테이너는 AC-E6 credential-proxy 와 같은 구현(고정 HTTPS origin, 허용 목록 헤더만 전달, 호출자 `Authorization` 제거 후 `Bearer` 주입, 응답 토큰 redaction, 같은 하드닝·컨테이너 내부 readiness probe)과 AC-F6 의 헬퍼 배치(파드 IP 바인드, loopback 바인드 거부)를 쓴다. 허용 목록은 MCP Streamable HTTP 표면(`Accept`·`Content-Type`·`Mcp-Session-Id`·`Mcp-Protocol-Version`·`Last-Event-Id`·`User-Agent`), 포트는 `8093`, 상류는 K3s MCP 의 origin(`https://homelab-k3s-mcp.llkm.nl`)이다.
- **3.** 키가 없거나 비면 프록시는 기동하되 `/healthz` 가 `configured:false` 를 알리고 그 밖의 요청에 503 을 돌려준다 — 키 없는 배포는 K3s 도구 없는 세션이다.
- **4.** 프록시는 상류로 가는 모든 요청에 `X-Session-Platform-Session-Id: <세션 id>` 를 붙인다. 세션 id 는 control plane 이 이 컨테이너에 평문 `SESSION_ID` 로 넣고, 복원이 새로 만드는 헬퍼 파드에도 같은 값이 들어간다. 헤더는 허용 목록 필터가 호출자 헤더를 지운 뒤에 설정되므로 워크로드가 같은 이름의 헤더를 보내도 덮어쓰인다. `SESSION_ID` 가 없거나 헤더 값으로 쓸 수 없으면 헤더를 생략할 뿐 프록시는 동작한다. 이 값은 표시용(PocketAide 승인 상세의 세션 제목)이고 인가 판단에 쓰지 않는다.
- **5.** **plugin-marketplace 부트스트랩**은 이 프록시 컨테이너가 한다. 토큰이 있으면 기동 직후 ① 자기 프록시 핸들러를 프로세스 안에서 거쳐 K3s MCP `github_app_installation_token`(`plugin-marketplace`/`contents:read`)을 부르고 — 부트스트랩 코드는 K3s 토큰을 직접 다루지 않는다 — ② 단명 GitHub token 을 marketplace URL 범위의 프로세스 범위 Git `extraheader` 로만 넘겨(credential helper 비움, 프롬프트 끔) 전용 emptyDir 에 얕게 클론하고 ③ 세션이 고른 플러그인(`PLUGIN_SEED_PLUGINS`)마다 manifest 와 그 경로 필드(`skills`·`commands`·`agents`·`mcpServers`)가 가리키는 파일만 `source` 안에서 읽어 비밀 없는 번들로 만든다.
- **6.** 번들의 경로가 marketplace 밖으로 나가거나 symlink 면 거부하고, hook 은 싣지 않으며, 번들은 크기·파일 수 상한을 갖는다. 클론은 번들을 만든 뒤 지운다. 번들은 같은 포트의 `GET /plugin-seed` 로 내놓는다 — 부트스트랩 중 503, 끝나면 `ready`, 재시도 끝에 실패하면 `failed`, 토큰이 없으면 `unconfigured`. 실패는 프록시를 죽이지 않는다.
- **7.** 타입 기본 플러그인은 없다 — `plugins` 를 고르지 않은 세션의 시더는 마켓플레이스를 받지 않고 빈 번들을 내놓으므로 그 세션에는 플러그인도 K3s 도구도 없다. K3s 도구가 필요하면 `mcp-servers` 를 고른다(AC-L1).
- **8.** 워크로드 파드의 agent 는 기동·복원마다 상태 트리 밖 staging 디렉터리에 `/plugin-seed` 의 번들(부트스트랩이 끝날 때까지 기다린다)을 Claude 형식 플러그인으로 쓰고 HOME 의 `~/.minimax/plugins/` 에 통째로 복사한 뒤 플랫폼 표식(`.session-platform-managed`)을 남긴다.
- **9.** MCP 서버는 플러그인에 남기지 않고 `mcode` 의 서버 목록 `~/.minimax/mcp.json` 에 등록한다 — 세션 MCP(`session-platform-session-mcp` → 세션 MCP `/mcp`, AC-G6)와 번들이 선언한 서버 전부. 번들 서버 중 URL 이 K3s MCP(`K3S_MCP_URL`)와 같은 서버는 프록시 주소 + 원래 경로로 바꾸고 `oauthClientId` 와 `Authorization` 헤더를 지운다. 그 밖의 서버는 경고와 함께 뺀다. 플러그인에서는 서버 파일과 manifest 의 `mcpServers` 선언을 지우고 나머지 파일은 그대로 설치한다. 서버 이름은 marketplace 정의를 따르므로 `claude-code` 와 같은 `mcp__k3s__*` 도구 이름이 된다.
- **10.** 번들이 `failed`·`unconfigured` 면 플러그인 없이 세션 MCP 만 등록하고, 프록시에 끝내 닿지 못하면 기동을 실패시킨다 — 키 없음과 고장을 구분한다.
- **11.** 표식 있는 플러그인만 교체·제거하므로 복원된 HOME 이 이전 파드의 플러그인을 되살리지 못하고, 사용자가 세션 안에서 직접 넣은 플러그인은 남는다. `mcp.json` 도 같다 — 플랫폼 항목은 이름으로 병합하며 각 항목에 표식 키(`sessionPlatformManaged`)를 달고, 이번 기동이 등록하지 않는 표식 항목은 지우며, 표식 없는 사용자 항목과 파일의 다른 키는 그대로 둔다. 플러그인 파일과 `mcp.json` 에는 비밀이 없으므로 아카이브되어도 된다.

- **검증 방법**: 제출된 pod spec 에서 헬퍼 파드의 `k3s-mcp-proxy` 컨테이너만 이 타입 Secret 의 선택 `k3s-mcp-token` 을 참조하고 헬퍼 배치로 `:8093` 에 바인드하며 자기만 마운트하는 emptyDir 에 클론 경로를 가지고, 두 파드의 다른 어느 컨테이너도 `K3S_MCP_TOKEN` 을 받지 않음을 확인한다. 프록시가 토큰 없이 `configured:false`·503(`/plugin-seed` 는 `unconfigured`)으로 동작하고, 토큰이 있으면 호출자 `Authorization` 과 허용 목록 밖 헤더를 지운 채 `Bearer` 를 주입해 클라이언트 경로 그대로 상류 origin 에 전달하며, `Mcp-Session-Id` 가 양방향으로 보존되고 응답에 토큰 원문이 없음을 확인한다. 헬퍼 파드의 `k3s-mcp-proxy` 컨테이너(새 세트와 복원 세트 모두)가 평문 `SESSION_ID` 를 받고, 프록시가 상류 요청마다 그 값으로 `X-Session-Platform-Session-Id` 를 정확히 하나 붙이며, 호출자가 보낸 같은 이름의 헤더는 상류에 닿지 않고, `SESSION_ID` 가 없으면 헤더도 없음을 확인한다. 부트스트랩이 자체 `Authorization` 없이 프록시 핸들러로 GitHub token 을 받고, URL 범위 header 로 클론하며(실패 메시지에 header 없음), 선택 플러그인의 경로 필드 파일만 번들에 담고 hook·symlink·marketplace 밖 경로를 거부하며, 실패 시 `failed` 를 알림을 확인한다. agent 가 번들의 플러그인을 설치하면서 MCP 서버를 플러그인에서 꺼내 `mcp.json` 에 등록하고, 그중 K3s MCP 서버만 프록시로 바꾸고 인증 필드를 지우며 다른 서버는 빼고, `failed`·`unconfigured` 에서는 세션 MCP 만 등록하고, 닿지 않는 프록시에서는 기동을 실패시키며, 플러그인 밖 경로·세션 MCP 와 같은 서버 이름을 거부함을 확인한다. 플러그인 동기화가 설치·교체·표식 플러그인만 제거·symlink 거부를 지키고, `mcp.json` 병합이 사용자 항목·다른 키를 보존하고 이전 파드의 표식 항목만 지우며 읽을 수 없는 파일(비JSON·symlink 등)에 쓰지 않음을 확인한다. 핀된 `mcode`(0.6.12)가 `~/.minimax/mcp.json` 의 서버를 turn 마다 조회해 `mcp__<server>__<tool>` 로 모델 요청에 싣는 것은 2026-10-24 로컬 실측으로 확인했다(이력).

### AC-G6 완료 조건

> AC-G6: 헬퍼 파드·egress 경계·승인 게이트 — 승인 게이트의 AC-F2~F6을 그대로, K3s MCP만 예외

- **1.** 이 타입은 승인 게이트를 쓰고([`approval-gate.md`](../prd/approval-gate.md) 「적용 타입」) AC-F2~F6 을 문면 그대로 따른다 — 워크로드 파드 egress 는 kube-dns 와 자기 세션 헬퍼 파드의 포트로만, 헬퍼 파드 ingress 는 자기 세션 워크로드 파드로부터만(헬퍼 파드가 소유하는 세션별 네트워크 정책), 세션 MCP 의 외부 도구는 호출마다 승인 게이트를 지나고, 헬퍼 파드는 세션 전속 보조 파드로 동결·삭제 때 함께 회수되며, 배포가 클래스를 지정하면 워크로드 파드와 세션 MCP 컨테이너가 세션 전용 RWX 볼륨을 같은 경로에 마운트한다. 게이트웨이 3종은 세션 MCP 컨테이너에만 들어간다.
- **2.** 헬퍼 파드의 컨테이너가 셋이다 — 세션 MCP, credential-proxy(AC-G3), K3s MCP 프록시(AC-G5). 네트워크 정책의 헬퍼 포트는 `8091`·`8092` 에 `8093` 이 더해진다.
- **3.** 에이전트는 세션 MCP 를 AC-G5 의 `~/.minimax/mcp.json` 등록(서버 이름 `session-platform-session-mcp`)으로 쓴다. 승인 대기 마커는 같은 notice 피드를 같은 방식으로 읽어 쓴다.
- **4.** K3s MCP 도구는 세션 승인 게이트를 지나지 않는다 — 워크로드 파드는 헬퍼 파드의 K3s MCP 프록시를 거쳐 K3s MCP 에 직접 MCP 요청을 보낸다. K3s MCP 는 자체 승인 게이트(`dlddu/homelab-k3s-mcp` 의 `prd-approval-gate`)로 쓰기 도구를 사람의 승인 뒤에 둔다. 이 타입에서는 AC-F6 7번의 C2 를 K3s MCP 프록시 하나에 한해 적용하지 않고, C1·C3·C4 는 그대로 성립한다. 프록시의 상류는 시작할 때 고정된 K3s MCP origin 하나뿐이다.

- **검증 방법**: 제출된 오브젝트에서 헬퍼 파드가 세션 라벨·`minimax-code` 타입 라벨을 갖고 컨테이너 셋(세션 MCP·credential-proxy·k3s-mcp-proxy)을 가지며 서비스 어카운트 토큰을 마운트하지 않음, 워크로드 파드에 사이드카가 없고 세 헬퍼 주소(`:8091`·`:8092`·`:8093`)를 env 로 받음, 워크로드 egress·헬퍼 ingress 정책이 헬퍼 포트 셋을 정확히 허용함, 게이트웨이 3종이 세션 MCP 컨테이너에만 있음, 공유 볼륨 클래스가 있으면 워크로드 파드와 세션 MCP 가 같은 claim 을 같은 경로에 마운트함을 확인한다. 승인 대기를 보고하는 agent 에 대해 유휴 회수가 세션을 동결하지 않고 `lastAccess` 를 갱신하며, 대기가 끝나면 갱신이 멈춤을 확인한다. AC-F2 의 실클러스터 egress 실측(외부 목적지 차단, K3s MCP 프록시 경유만 성립)은 아직 하지 않았다. 자동화: `control-plane/test/minimax_code_orchestrator_test.go` 등.
