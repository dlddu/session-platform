# 테스트 문서: 세션 워크로드 — 클로드 코드 CLI

## 검증 대상 AC
- AC-E1: 세션 워크로드 타입 선택 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E2: write = 프롬프트 1회 실행 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E3: read/stream = 실행 중 출력, offset 커서 기반 델타 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E4: 대화 연속성 = pod에 지속되는 대화 기록 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E5: 파일시스템 아카이브 기반 동결·복원 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E6: 공급자 자격 증명은 sidecar Secret, 플러그인 토큰은 main Secret, 플랫폼 모델은 optional ConfigMap (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E7: 공급자 인증 모드 — Claude 구독(OAuth 토큰) 또는 게이트웨이 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E8: 세션 추론 수준(`reasoningEffort`) — 생성 시 고정 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E9: GitHub 단명 토큰은 대화를 거치지 않고 git·gh 설정 파일로 들어간다 (PRD: 세션 워크로드 — 클로드 코드 CLI)
- AC-E10: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다 (PRD: 세션 워크로드 — 클로드 코드 CLI)
## 검증 대상 제약

- C3: 플랫폼 자격 증명은 에이전트가 도는 컨테이너와 출력에 나타나지 않는다 ([제약 문서](../constraints.md))

## 상시 검사

- C3: CI 단위 테스트 `data-plane/cmd/agent/credential_proxy_test.go` — 응답의 토큰 제거, 허용 목록 밖 헤더 제거, 주 컨테이너의 실제 자격 증명 거부

## 자동화 상태 (2026-08-09)

- data plane fake runner 단위 테스트가 exact argv(`claude-runner [--model <m>] [--effort <e>] [--resume] -- <prompt>`, *2026-11-12 Agent SDK 러너로 개정 · 2026-11-15 턴 단위 권한 모드 철회*), concrete `CLAUDE_CODE_MODEL`의 단일 `--model` argv와 empty/`platform-default` fallback, 비블로킹 write, process 종료 전 `text_delta` append, 러너 안내(`session_platform.notice`) 줄의 투영, 1 MiB prompt 제한, bounded serial queue, 첫 성공 뒤 `--resume`, 고정 HOME/workdir, managed tool settings을 검증한다.
- 러너 단위 테스트(`data-plane/claude-runner`, `node --test` — CI와 이미지 빌드가 함께 돌린다)가 argv 해석, SDK 옵션(Claude Code 시스템 프롬프트 preset·설정 원천 셋·고정 `permissionMode: "auto"`·`--permission-mode` argv의 usage 거부·partial message), 턴 입력 `TurnInput`(백그라운드 작업이 없으면 result에서 닫힘, 있으면 완료 후속 result 뒤 잠잠할 때 닫힘 — *2026-11-12 추가*; *2026-11-14 개정*: 러너 자신의 대기 상한이 없고 프롬프트 뒤에 아무 메시지도 내지 않음, AC-A5), 세션 ID 기록 왕복과 재개 계획(새 대화 / 기록한 ID 재개 / 기록 없음 → 최근 대화 / 기록한 대화 소실 → 새 대화), `canUseTool` 판정(플랫폼 내장 도구·세션 플러그인 도구 허용, 플랜 모드·그 밖의 MCP 도구 거부 — 거부 메시지에 지시 문장이 없음, AC-A5)을 검증한다. *2026-11-14 추가*: `--questions-url`(loopback만) 해석과 `askPerson`(질문 전달·답을 `answers`로 얹은 허용·대기 상한 뒤 철회와 거부·동결로 닫힌 질문·에이전트 거절·턴 중단, `CLAUDE_RUNNER_QUESTION_WAIT_MS` 해석)을 검증한다. 이미지 빌드는 `claude-runner --check-cli`로 SDK와 설치된 CLI의 릴리스가 같은지 확인한다. stream 테스트는 SSE event id와 `{offset,payloadBase64,nextOffset}`의 decoded byte invariant, 직접 agent와 public proxy 모두의 `Last-Event-ID` 우선 재접속, 서버 발급 UTF-8 경계, stale cursor reset, read reconcile, stdout/stderr write 사이에 걸친 incremental redaction을 검증한다. 축소한 deterministic limit로 live invocation truncation marker와 cumulative terminal marker·기존 cursor 불변을 같은 production 경계 로직에서 검증한다. credential-proxy 테스트는 loopback bind, **HTTPS-only** 고정 upstream, 인증·라우팅 헤더 제거/토큰 주입, 1xx·최종 응답 redaction, upstream EOF 전 safe SSE chunk 전달, response-read 경계 split-token redaction, 축소 limit를 주입한 raw-upstream 64 MiB SSE cap 로직과 주 컨테이너의 실제 credential 거부를 검증한다.
- *2026-11-14 추가 (턴 중 질문, AC-E2)*: data plane 단위 테스트(`claude_questions_test.go`)가 실행 중인 턴의 질문이 목록에 오르고 답이 러너 조회에 돌아가며 질문·답 안내가 redaction을 거쳐 출력에 남음, 답 경로가 loopback·파드 자신의 IP에서 403, 묻기·조회가 파드 IP에서 403, 턴 밖 질문 409, 모양이 틀린 질문 400, 턴당 4개 초과 429, 러너 철회·동결 시작이 질문을 닫음, 턴이 끝나면 질문이 사라짐, `--questions-url` 없는 워크로드는 404임을 검증한다. control plane 단위 테스트가 목록·답의 `claude-code` 한정(그 밖 422)·테넌트 범위(404)·동결 세션은 깨우지 않고 빈 목록·에이전트 400/404의 매핑을 검증한다. 실제 모델이 `AskUserQuestion`을 부르는 흐름은 공급자 호출이 필요해 e2e로 돌리지 않는다.
- *2026-11-27 추가 (실행 상한 기본값 제거, AC-E2)*: data plane 단위 테스트(`claude_run_deadline_test.go`)가 기본 턴의 context 에 deadline 이 **없고** 그 턴이 자기 작업이 끝나는 순간 `status=ok` 로 닫힘을, `CLAUDE_CODE_RUN_TIMEOUT` 이 미설정·빈 값이면 상한 없음·양수 duration 이면 그 값·`0`·음수·파싱 불가면 기동 실패임을, 배포가 설정한 상한은 여전히 턴을 끊어 `status=timeout` 으로 보고하고 resume 상태를 만들지 않음을, deadline 없는 턴도 셧다운이 즉시 회수해 `status=canceled` 로 닫음을 검증한다. 상한 경계는 **벽시계를 기다리지 않고** 판정한다 — 「없음」은 `ctx.Deadline()` 부재로, 「있음」은 50ms 로 축소한 상한이 실제로 발화하는 것으로 본다. 30분(또는 어떤 긴 상한)이 실시간으로 지나간 뒤의 성공은 이 스위트가 재지 않는다.
- archive 단위 테스트가 accepted queue drain/admission barrier, CP-supplied generation 기반 abort와 stale abort 거부, workspace·CLI home·resume flag·bounded scrollback 왕복, pre-snapshot cursor, output-full 복원 후 507, traversal/symlink 방어를 검증한다.
- control plane 단위 테스트가 write 본문에 `permissionMode`를 실으면 값과 무관하게 모르는 필드로 400임을 검증한다(*2026-11-15 개정*: 모든 턴이 `auto` 고정).
- control plane 단위/통합 테스트가 workload/model 계약(각 필드 생략만 default, explicit workload `shell` 허용, explicit empty/null/비문자열·앞뒤 공백·허용값 밖 입력은 400), existing-session route의 immutable-field 변경 시도 400, 필수 base URL ConfigMapKeyRef/token SecretKeyRef의 sidecar 한정, `platform-default` 주 컨테이너의 optional `model` ConfigMapKeyRef와 구체 model의 literal 우선, 주 컨테이너의 localhost placeholder, sidecar 보안 컨텍스트, data-plane ServiceAccount/token 연결, Claude pod의 아카이브 복원 분기(`session-platform.dev/restore-archive` 주석)와 disabled-strategy 안전성을 검증한다. 배포 RBAC 검증은 일반 리소스 read 허용과 Secret read 거부를 함께 확인한다. `CLAUDE_CODE_DEFAULT_MODEL`과 `CLAUDE_CODE_MODELS` parser 테스트는 concrete default와 JSON array·model pattern·빈/공백 항목·중복·reserved alias를 엄격히 검증하고, config API 테스트는 concrete default 또는 fallback alias·ordered/non-null catalog·`no-store`와 catalog 밖 model의 API 허용을 검증한다. 단위 테스트는 durable prepare/commit 순서, crash-boundary recovery, owner fence, Lease Renew timeout/loss, latest-only Touch와 aggregate CAS도 검증한다.
- Playwright `web/e2e/journeys/j6-agent-prompt-loop.spec.ts`는 API route fixture로 non-empty config catalog picker, missing/empty catalog의 기존 free-text 입력, picker/model 요청, workload별 route/card, newline 없는 prompt, UTF-8 경계 SSE chunk 자동 append, cursor 재연결·read catch-up, stale cursor reset의 decoder 폐기·전체 replay, snapshot 오류 뒤 Restore 이동을 검증한다. UI는 output 연결 상태만 표시하고 서버 내부 running/queued 상태를 주장하지 않는다.
- 실제 공급자 API를 호출하는 배포 full-stack 테스트는 비용·자격 증명·응답 비결정성 때문에 자동화 범위에 포함하지 않는다. 별도 opt-in smoke에서는 러너가 구동한 설치된 Claude Code가 process 종료 전에 첫 `text_delta`를 실제 방출하는지 확인한다.


## 테스트 시나리오

### 시나리오 1: 워크로드 타입 선택과 불변성
- **사전 조건**: 없음
- **실행 단계**: (a) `workloadType=claude-code`로 세션 생성 → (b) `workloadType` 미지정 및 explicit `shell`로 각각 생성 → (c) 허용값 외 타입(`foo`) 및 explicit `""`/`null`/비문자열로 생성 시도 → (d) (a)의 read/write/switch route에 workload/model 변경 필드를 보냄
- **기대 결과**: (a) 클로드 코드 CLI 실행이 가능한 pod가 기동되고 세션 조회 응답의 타입이 `claude-code`. (b) 두 요청 모두 기존과 동일한 `shell` 세션(PTY 쉘 1개, AC-D1). (c) 모두 pod 생성 전에 400 거부. (d) 모든 route가 400으로 거부하고 원래 타입·모델 유지
- **검증 AC**: AC-E1

### 시나리오 2: write 1회 = claude 1회 실행, 비블로킹
- **사전 조건**: active 상태의 `claude-code` 세션 1개
- **실행 단계**: output SSE를 연 뒤 `payload="1+1은?"`로 write → fake runner가 첫 text delta를 쓰고 release 전 대기 → SSE/read 확인 → runner release·process 종료
- **기대 결과**: write는 실행 완료를 기다리지 않고 즉시 반환. pod 안에서 `claude-runner [--model <선택된 모델>] [--resume] -- <prompt>` exact argv 프로세스(이미지의 `node /opt/claude-runner/runner.mjs …`)가 1회 기동 후 종료(상주 프로세스 없음). argv에 `--permission-mode`·`--dangerously-skip-permissions`·`--continue`는 없다 — 모든 턴은 러너가 고정한 `auto`로 돌고, 재개 대상은 러너가 정한다. runner release 전 첫 delta가 SSE와 같은 cursor의 read에 보인다. concrete `CLAUDE_CODE_MODEL`만 model 플래그를 만들고 empty/`platform-default`는 이를 생략하며, `--`는 대시로 시작하는 prompt의 옵션 해석을 차단한다. 첫 성공 실행 이후 invocation만 `--resume`을 사용한다.
- **검증 AC**: AC-E2, AC-E3

### 시나리오 3: 연속 write는 직렬 실행
- **사전 조건**: active 상태의 `claude-code` 세션 1개
- **실행 단계**: 첫 write의 실행이 끝나기 전에 두 번째 write 호출 → 두 실행의 시작·종료 시각과 read 출력 순서 확인
- **기대 결과**: 두 `claude` 실행 구간이 겹치지 않음(직렬). read(`offset=0`) 출력이 write를 보낸 순서대로 누적되고, 각 turn이 `input seq=n` 블록(그 실행의 프롬프트) → `output seq=n` → 응답 → `end seq=n status=ok` 순서로 닫힌 뒤 다음 turn이 열린다
- **검증 AC**: AC-E2

### 시나리오 4: live stream·재접속·read reconcile
- **사전 조건**: active 상태의 `claude-code` 세션 1개
- **실행 단계**: 프롬프트 A를 write하며 UTF-8 경계의 SSE output 두 chunk 수신 → 첫 event 뒤 연결 중단 → query에는 다른 offset을 두고 `Last-Event-ID`로 재연결 → 프롬프트 B 출력 수신 → 현재 길이보다 큰 cursor로 연결해 reset 수신 → POST read(`offset=0`) → 마지막 cursor로 POST read
- **기대 결과**: output마다 `id=nextOffset`, decoded `payloadBase64` 길이=`nextOffset-offset`이고 cursor는 code-point 경계다. Last-Event-ID가 query보다 우선하고 A·B bytes가 누락·중복 없이 한 번씩 표시된다. reset은 payload 없이 현재 길이를 id/`nextOffset`으로 발급하며 그 신호 자체는 `lastAccess`를 바꾸지 않는다. SPA는 decoder를 폐기한 뒤 일반 Read API read(0)의 A·B 전체 이력으로 콘솔을 교체하고 그 cursor에서 재연결한다. 이 read는 idle 승격·`lastAccess` 갱신 의미를 유지한다. 마지막 cursor read는 빈 delta이며 raw stream-json final/result로 text delta가 중복되지 않는다.
- **검증 AC**: AC-E3

### 시나리오 5: 대화·작업 디렉터리 연속성과 세션 간 격리
- **사전 조건**: active 상태의 `claude-code` 세션 두 개(S1, S2)
- **실행 단계**: (a) S1에 `"내 이름은 다르마야"` write → `"내 이름이 뭐야?"` write → read → (b) S2에 `"내 이름이 뭐야?"`만 write → read → (c) S1에 `"touch marker.txt"` 취지의 프롬프트 write → `"작업 디렉터리에 어떤 파일이 있어?"` write → read
- **기대 결과**: (a) 두 번째 응답에 "다르마" 포함(대화 이어짐). (b) S2 응답은 이름을 알지 못함(세션 간 대화 격리, AC-A2). (c) 두 번째 응답에 `marker.txt` 포함(실행 간 작업 디렉터리 유지)
- **검증 AC**: AC-E4
- **비고**: 첫 성공 실행 뒤 재개(*2026-11-12부터* 러너가 기록한 SDK 세션 ID로 `--resume`, 그 전에는 `--continue`)와 세션별 고정 HOME/workdir를 사용하도록 확정했으며, fake runner와 archive 왕복 테스트로 해당 wiring을 자동 검증한다. 실제 응답 의미(“다르마” 포함)는 provider opt-in smoke 대상이다.

### 시나리오 6: 아카이브로 동결·회수, 복원 후 연속성
- **사전 조건**: `claude-code` 세션 1개에 대화 몇 턴 + 파일 생성 프롬프트 수행. 동결 직전 read로 커서 확보(`cursorBefore`)
- **실행 단계**: 유휴 한계 도달(또는 스냅샷 직접 호출)로 동결 → 아카이브 생성·pod 상태 확인 → 재접근으로 복원 → 동결 전 대화를 참조하는 프롬프트 write, 작업 디렉터리 조회 프롬프트 write → (a) `cursorBefore`로 read, (b) `offset=0`으로 read
- **기대 결과**: 동결 시 작업 디렉터리·대화 기록·출력 버퍼 아카이브가 생성되며 pod가 회수되어 자원이 회복됨(AC-A3). control plane은 `preparing`을 agent 호출 전에, archive ref를 포함한 `committing`을 pod Stop 전에 durable하게 남긴다. 복원 후 세션이 `active`가 되고, 동결 전 대화 참조 프롬프트가 정상 응답하며 동결 전 생성 파일이 남아 있음. (a) `cursorBefore` 델타 read가 유효하게 동작(복원 전 커서가 깨지지 않음). (b) `offset=0`에 동결 전·후 출력이 순서대로 모두 포함
- **검증 AC**: AC-E5 (AC-B1/B2/B3의 `claude-code` 타입 경로)

### 시나리오 7: 자격 증명 주입, 기본 모델, UI catalog
- **사전 조건**: 플랫폼 Secret에 필수 `auth-token`과 선택 `k3s-mcp-token`을, 플랫폼 ConfigMap에 필수 `base-url`과 선택적 `model`·`models` 변형을 준비
- **실행 단계**: (a) 세션 생성 요청 본문에 base URL·토큰을 넣어 생성 시도 → (b) 세션 pod의 주 컨테이너·credential sidecar·`k3s-mcp-proxy` sidecar 환경과 보안 컨텍스트 확인 → (c) proxy에 위조 인증·라우팅 헤더를 넣어 테스트 upstream에서 관찰 → (d) upstream이 첫 safe SSE chunk를 flush하고 EOF 전 block하며 token literal을 response read 경계에 나누는 응답과 raw 64 MiB 초과 SSE 응답 전달 → (e) token literal을 stdout/stderr 여러 runner write에 나누어 출력하며 매 SSE event·read·control plane 로그 검색 → (f) non-empty/missing/empty `model` ConfigMap 키로 각각 `model` 미지정 세션을 프로비저닝하고 구체 model 세션도 생성 → (g) OpenRouter 선행 `~` alias와 일반 model을 생성하고 explicit empty/null/비문자열·앞뒤 공백·invalid pattern으로도 생성 시도 → (h) `CLAUDE_CODE_DEFAULT_MODEL`을 missing/empty/concrete/invalid로, `CLAUDE_CODE_MODELS`를 선행 `~` alias를 포함한 valid ordered array, unset/empty/`[]`, malformed JSON, object, null, 빈/공백/invalid/중복/`platform-default` 항목으로 각각 시작 → (i) config API와 생성 UI를 확인하고 catalog 밖 valid model로 API 생성 → (j) singular `model`을 변경한 뒤 실행 중 컨테이너, container restart, 새 pod, 복원 pod를 비교하고 plural `models`는 rollout 전후를 비교 → (k) `CLAUDE_CODE_CONFIG_CONFIGMAP`을 custom 이름으로 바꾼 Deployment의 두 ConfigMap ref 확인
- **기대 결과**: (a) 요청의 base URL·토큰은 unknown field로 400 거부됨. (b) 필수 base URL/token은 credential sidecar에만, 선택 `k3s-mcp-token`은 optional SecretKeyRef로 `k3s-mcp-proxy` sidecar에만 있고, 주 컨테이너에는 localhost URL·placeholder와 loopback `K3S_MCP_PROXY_URL`만 있으며 Secret 참조가 없다. pod는 `data-plane` ServiceAccount/token으로 일반 Kubernetes 리소스를 읽을 수 있지만 Secret 읽기는 거부됨. entrypoint는 부트스트랩 없이 agent를 시작한다. 토큰이 있으면 sidecar가 K3s MCP에서 `plugin-marketplace`/`contents:read` 단명 GitHub token을 받아 URL 범위 header로 마켓플레이스를 클론하고 세션이 고른 플러그인을 시드로 서빙하며, agent는 그것을 로컬 마켓플레이스로 설치하고 러너에 `--k3s-mcp-url`을 넘긴다. managed settings는 고른 것 가운데 설치된 plugin만 활성화한다. 토큰이 없으면 sidecar `/healthz`가 `configured:false`이고 세션은 K3s MCP·플러그인 없이 뜬다. `platform-default` 주 컨테이너에는 optional `model` ConfigMapKeyRef가 있고 구체 model 세션에는 같은 환경 변수가 literal이며, control plane에는 Deployment가 공개 `model`·`models` 키만 투영하고 provider/K3s credential은 없음. (c) upstream은 **HTTPS origin으로 고정**되고 평문 HTTP 설정은 시작 시 거부되며 실제 Authorization 하나만 전달됨. (d) client가 upstream release/EOF 전에 첫 safe SSE chunk를 받고 split token은 어느 순간에도 노출되지 않으며 proxy는 전체 SSE body를 메모리에 모으지 않고 raw upstream 64 MiB 상한을 집행함. (e) runner write 경계 중간을 포함해 provider token과 `K3S_MCP_TOKEN` 문자열이 read/SSE/log 어디에도 일시적으로도 노출되지 않음. (f) non-empty ConfigMap model은 `--model <ConfigMap 값>`, missing/empty는 `--model` 생략이며 구체 model은 literal로 ConfigMap보다 우선함. (g) 모두 pod 생성 전 400. (h) missing/empty default는 fallback alias, concrete default는 config에 노출되고 invalid default는 startup 실패한다. valid array는 입력 순서대로 수용되고 unset/empty/`[]`는 non-null 빈 catalog이며 나머지는 startup 실패. (i) `GET /api/v1/config`가 concrete default 또는 fallback alias와 catalog를 `Cache-Control: no-store`로 반환하고 credential은 노출하지 않음. non-empty catalog면 default를 `<model> (platform default)`로 합친 picker, 빈 catalog면 free-text 입력이며 catalog 밖 valid model도 API에서 201. (j) singular 변경은 실행 중 컨테이너에 즉시 반영되지 않고 container restart 또는 새/복원 `platform-default` pod의 다음 시작부터 반영되며, concrete model은 literal을 유지함. singular와 plural의 UI 표시는 control-plane rollout 전에는 바뀌지 않고 rollout 뒤 config/UI에 함께 반영됨. (k) `CLAUDE_CODE_CONFIG_CONFIGMAP`과 두 공개 설정 env의 `valueFrom.configMapKeyRef.name`이 같은 custom literal을 가리킴
- **검증 AC**: AC-E6
- **검증 제약**: C3

### 시나리오 8: prompt·invocation·누적 출력 상한, queue drain, archive 연속성
- **사전 조건**: fresh `claude-code` 세션. 테스트에서는 production과 같은 로직에 축소한 deterministic limit를 주입
- **실행 단계**: (a) 1 MiB 초과 prompt write → (b) 한 invocation이 저장-output limit를 넘는 text delta/stderr 생성하며 SSE 관찰 → (c) 기존 `nextOffset`을 발급받은 뒤 cumulative limit를 넘기며 그 직전에 후속 prompt도 미리 수락 → (d) 새 prompt write → (e) output-full 세션 checkpoint/restore → 복원 전 cursor로 read하고 다시 write
- **기대 결과**: (a) prompt는 큐에 들어가거나 실행되지 않고 control-plane API까지 413. (b) 이미 SSE로 노출한 bytes를 고치지 않고 invocation truncation marker가 live append되며 전체가 limit 안에 남음(운영값 16 MiB, raw JSONL framing은 quota 제외). (c) 기존 bytes는 바뀌지 않고 cumulative terminal marker가 전체 limit 안에 live append되며(운영값 256 MiB), 미리 수락된 prompt는 모두 직렬 실행되지만 marker 이후 출력은 버려짐. (d)·(e) 신규 write는 control-plane API까지 507. checkpoint/restore 뒤에도 full buffer·terminal marker·`nextOffset`·resume state가 같고 복원 전 cursor가 정확한 delta를 가리킴
- **검증 AC**: AC-E2, AC-E3, AC-E5

### 시나리오 9: passive stream 상태·오류 복구
- **사전 조건**: 같은 output cursor를 가진 active, pod 보유 idle, snapshot 세션과 제어 가능한 SSE 단절 준비
- **실행 단계**: 각 상태에서 stream 연결 → active stream에 keepalive만 전달하며 시간 진행 → 연결 오류 발생 시 SPA 동작 관찰 → snapshot 상태에서 자동 read 호출 여부 확인
- **기대 결과**: active/idle은 기존 pod output을 stream하되 상태 승격·restore·`lastAccess` touch가 없고, keepalive도 cursor/유휴 시간을 바꾸지 않음. snapshot stream은 invalid-state이며 pod를 만들지 않음. SPA는 EventSource를 즉시 닫고 GET session 후 active/idle만 마지막 cursor로 backoff 재연결하며 snapshot은 read fallback 없이 Restore 화면으로 이동
- **검증 AC**: AC-E3, AC-E5 (보조 AC-B1/B2)

### 시나리오 10: 구독 모드 — 프록시·슬롯 없는 파드, OAuth 토큰으로 바로 실행
- **사전 조건**: `CLAUDE_CODE_AUTH_MODE=subscription`, Secret `claude-code-credentials`에 `claude setup-token`이 발급한 `oauth-token`, Claude 구독 계정
- **실행 단계**: (a) `claude-code` 세션을 만들어 파드를 조회한다 → (b) 프롬프트를 보낸다 → (c) 두 번째 `claude-code` 세션을 동시에 만들어 프롬프트를 보낸다 → (d) 출력에서 토큰 값을 찾는다
- **기대 결과**: (a) 파드에 credential-proxy 컨테이너·슬롯 PVC가 없고 주 컨테이너에 `ANTHROPIC_*` env가 없으며, `CLAUDE_CODE_AUTH_MODE=subscription`과 `claude-code-credentials`/`oauth-token`을 가리키는 secretKeyRef `CLAUDE_CODE_OAUTH_TOKEN`이 있다. (b) 로그인 안내 없이 첫 프롬프트가 실행된다. (c) 두 세션이 같은 토큰으로 함께 실행된다(풀 상한·503 없음). (d) 출력 어디에도 토큰 값이 없다
- **검증 AC**: AC-E7

### 시나리오 11: 추론 수준은 생성 시 정해지고 실행 argv까지 간다
- **사전 조건**: SUT와 그 클러스터의 kube 접근
- **실행 단계**: (a) `GET /config`를 읽는다 → (b) `reasoningEffort=max`로 `claude-code` 세션을 만든다 → (c) 같은 필드를 `shell`·`minimax-code`·`codex-manager` 생성에 준다
- **기대 결과**: (a) `claude-code` 항목의 `reasoningEfforts`가 `low`·`medium`·`high`·`xhigh`·`max`이고, 받지 않는 타입은 빈 배열이다. (b) 조회 응답의 `reasoningEffort`가 `max`이고 주 컨테이너가 `CLAUDE_CODE_EFFORT=max`를 받는다. (c) 모두 400이고 파드가 없다
- **검증 AC**: AC-E8

### 시나리오 12: 턴 중 도구 승인 — 소유자가 호출 하나를 결정한다
- **사전 조건**: active `claude-code` 세션, 그 세션을 보는 테넌트 토큰
- **실행 단계**: (a) `toolApprovals: true`로 write 한다 → (b) 턴이 도구 호출을 올린 뒤 `GET /sessions/{id}/tool-approvals`를 읽는다 → (c) 목록의 `argsHash`·`epoch`로 `decide`에 `approve`를 보낸다 → (d) 같은 호출에 두 번째 결정을 보낸다 → (e) 다른 호출을 `deny`로 결정한다
- **기대 결과**: (a) 그 턴의 argv에만 `--approvals-url`이 붙는다. (b) 올린 호출이 도구 이름·모델이 만든 인자·`argsHash`·`expiresAt`과 함께 보이고, 응답의 `epoch`가 이 실행을 가리킨다. (c) 200이고 호출이 인자 그대로 허용돼 턴이 이어지며, 출력에 「approved by …」 안내와 사유가 남는다. (d) 404 — 결정은 한 번이다. (e) 호출이 사유와 함께 거부되고 턴은 그 거부를 받아 이어진다
- **검증 AC**: AC-E2

### 시나리오 13: 결정은 그 호출·그 실행에만 묶인다
- **사전 조건**: 시나리오 12의 (b)까지 진행한 세션
- **실행 단계**: (a) 다른 `argsHash`로 결정한다 → (b) `epoch`를 빼고 결정한다 → (c) 다른 `epoch`로 결정한다 → (d) 결정 창(30분)이 지난 뒤 결정한다 → (e) 세션을 복원한 뒤 복원 전 목록의 `epoch`로 결정한다
- **기대 결과**: (a) 409이고 호출은 그대로 기다린다 — 소유자가 읽은 뒤 바뀐 인자는 그 호출이 아니다. (b) 400. (c) 409. (d) 404이고 출력에 「expired undecided」가 남는다. (e) 409 — 복원은 새 실행이고 데스크는 비어 있다
- **검증 AC**: AC-E2

### 시나리오 14: 모델은 자기 호출을 승인하지 못하고, 정책의 거부는 사람에게 가지 않는다
- **사전 조건**: 시나리오 12의 (b)까지 진행한 세션, 파드 안의 셸
- **실행 단계**: (a) 파드 안에서 결정 경로를 부른다 → (b) 파드 자신의 IP로 부른다 → (c) 러너로서 `AskUserQuestion`·`EnterPlanMode`·`ExitPlanMode`를 승인 데스크에 올린다 → (d) 파드 밖에서 올리기·상태 조회를 부른다 → (e) `shell` 세션에 `toolApprovals: true`로 write 한다
- **기대 결과**: (a)(b) 403 — 결정은 control plane을 거친 소유자만 한다. (c) 모두 403이고 그 도구의 판정은 정책 그대로다. (d) 403 — 올리기·조회는 세션 자신의 러너만 한다. (e) 400이고 아무것도 쓰이지 않는다
- **검증 AC**: AC-E2

### 시나리오 16: GitHub 단명 토큰은 대화를 거치지 않고 git·gh 설정 파일로 들어간다
- **사전 조건**: K3s MCP 사이드카가 configured인 `claude-code` 세션 1개(사이드카에 K3s MCP 토큰이 있고 그 토큰으로 GitHub App 설치 토큰을 발급할 수 있다). 그 세션의 파드 안에서 HOME 이 고정되어 있고, K3s MCP 를 대신할 가짜(루프백) 서버를 세울 수 있다
- **실행 단계**: (a) 그 세션의 러너 argv를 본다 → (b) 러너가 등록한 MCP 서버 목록과 그 서버 도구의 허용 여부를 본다 → (c) 가짜 K3s MCP 로 `github_credentials_install` 도구를 `{"repositories":["repo"],"permissions":{"contents":"write"}}`로 부른다 → (d) 그 세션 HOME 의 `~/.git-credentials`·`~/.gitconfig`·`~/.config/gh/hosts.yml`·`~/.config/gh/config.yml` 을 읽는다 → (e) 다른 호스트의 자격 증명 줄과 다른 hosts 블록, `config.yml` 의 최상위 `version` 을 미리 넣어 둔 상태에서 다시 부른다 → (f) 도구 결과(JSON·SSE 응답)를 읽고, 업스트림이 토큰 모양의 오류를 내는 경우를 만든다
- **기대 결과**: (a) 러너 argv에 `--github-credentials-agent <절대경로>`가 `--k3s-mcp-url` 뒤에 있다. 사이드카가 unconfigured면 둘 다 없고, `--github-credentials-agent` 은 `--k3s-mcp-url` 없이 거부된다. (b) `github` 이름의 stdio 서버(`github-credentials-mcp --k3s-mcp-url <사이드카 주소>`)가 등록되고 그 서버의 도구(`mcp__github__…`)만 허용된다. (c) 도구 인자가 K3s MCP `github_app_installation_token` 의 인자로 **그대로** 전달된다 — 바꾸지 않는다. (d) `~/.git-credentials` 에 `https://x-access-token:<토큰>@github.com` 한 줄이 있고(0600), `~/.gitconfig` 에 `credential.https://github.com.helper = store` 항목이 하나뿐이며, `~/.config/gh/hosts.yml` 의 `github.com` 블록만 `user: x-access-token`·`git_protocol: https` 로 바뀌었고(0600), `~/.config/gh/config.yml` 의 최상위 `version: "1"` 이 있으면 그대로다. (e) 다른 호스트 줄과 다른 hosts 블록은 보존되고 `github.com` 항목은 하나뿐이다 — 다시 불러도 중복되지 않는다. (f) 도구 결과에는 만료 시각·레포 선택·권한·쓴 파일 경로와 안내 문장만 있고 **토큰이 없다**. 업스트림 오류 문장의 토큰 모양(`gh?_…`·`github_pat_…`)은 가려졌고 아무 파일도 쓰지 않았다
- **📌 검증 경계 (2026-12-25)**: 이 시나리오의 기대 결과는 **파드 안의 HOME** 에 쓰인 실 토큰 파일과 그 파일이 대화·출력에 남지 않는 것이다 — kind SUT 에는 GitHub App 설치가 실물로 없어 토큰을 발급할 대상 앱이 없고, 발급 자체가 `EXT` 성격이라 전용 e2e spec 을 세울 수 없다. 지금의 검증은 매칭 공간 밖의 단위 테스트다 — 러너 argv 배선은 `data-plane/cmd/agent` 의 `go test`(`github_credentials_mcp_test.go` — `TestClaudeRunnerArgvGitHubCredentials`), 설치·다른 호스트 보존·gh config 이관·오류 가림·토큰 모양 거부는 같은 파일(`TestGitHubCredentialsInstallWritesFilesNotResult`·`TestGitHubCredentialsMergeKeepsOtherHosts`·`TestMarkGHConfigMigrated`·`TestGitHubCredentialsUpstreamErrorWritesNothing`·`TestGitHubCredentialsRejectsOddTokens`·`TestRunGitConfigScopedHelper`)
- **검증 AC**: AC-E9

### 시나리오 17: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다
- **사전 조건**: `claude-code` 또는 `codex-task` 세션 1개(대상). 그 세션의 사이드카에 K3s MCP 토큰이 있다. 테넌트가 설정된 환경과 그 테넌트의 토큰
- **실행 단계**: (a) 본문 없이 `POST /api/v1/sessions/{id}/github-credentials`를 부른다 → (b) `{"repositories":["repo"],"permissions":{"contents":"write"}}`로 부른다 → (c) 모르는 필드·`permissions` 값이 문자열이 아닌 본문·배열 본문으로 부른다 → (d) `codex-manager` 세션·다른 테넌트의 세션·없는 세션으로 각각 부른다 → (e) 사이드카에 K3s MCP 토큰이 없는 세션으로 부른다 → (f) K3s MCP가 토큰을 발급하지 않게 한 뒤 부른다 → (g) 동결된 세션을 복원한 뒤 같은 호출을 반복한다 → (h) 매니저(codex-chat) 세션이 K3s MCP `session_github_credentials_install` 로 같은 대상을 지목한다
- **기대 결과**: (a)(b) 200이고 응답은 대상 세션·상태 분기(`path`)·만료 시각·레포 선택·권한·쓴 파일 경로만 담고 **토큰이 없다**. 토큰은 대상 파드가 자기 사이드카로 발급해 자기 HOME에 쓴다 — 부른 쪽의 대화에도 제어면의 응답에도 토큰이 없다. (c) 400이고 아무것도 쓰지 않는다. (d) `codex-manager` 는 파드에 닿기 전에 422, 다른 테넌트·없는 세션은 404. (e) 503. (f) 502. 어느 거절에서도 아무 파일도 쓰지 않는다. (g) 복원된 파드가 그 자리에서 설치하고 같은 세션에 다시 부르면 github.com 자격 증명이 바뀐다. (h) 대상 파드가 그 자리에서 설치하고 대화·도구 결과에 토큰이 남지 않는다
- **📌 검증 경계 (2026-12-25)**: 기대 결과는 **호출자 세션과 대상 세션이 함께 있는** 경로라 호출자 파드와 대상 파드가 둘 다 있어야 하고, 확인하려는 것은 대상 파드 HOME 의 실 토큰 파일과 그 파일이 파드 밖으로 나오지 않는 것이다 — kind SUT 에는 GitHub App 설치가 실물로 없어 발급할 대상 앱이 없다. 지금의 검증은 매칭 공간 밖의 단위 테스트다 — 에이전트 경로는 `data-plane/cmd/agent` 의 `go test`(`github_credentials_mcp_test.go` — `TestGitHubCredentialsRouteInstallsInThisPod`·`TestGitHubCredentialsRouteRefusals`), 제어면 경로는 control plane `go test`(`internal/service/github_credentials_test.go`·`internal/api/github_credentials_test.go`·`internal/adapter/agent/github_credentials_test.go` — 타입이 아닌 세션의 422·테넌트 밖 404·본문 오류 400·사이드카 토큰 없음 503·발급 실패 502 와 동결 세션의 복원 후 전송). 매니저 호출자 경로의 도구는 이 저장소가 아니라 `dlddu/homelab-k3s-mcp` 의 `prd-session-github-credentials-install` 이 갖는다 — 그쪽 도구로 검증한다
- **검증 AC**: AC-E10

## AC 별 완료 조건

> [PRD](../prd/claude-code-workload.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 본문과 보완 단락·구현 결정을 지금의 계약으로 접어 번호를 처음 매겼다 — 번호는 바꾸지 않고, 빠지는
> 번호는 퇴역한 조건이다. 정리 전 원문과 실측 근거는 [PRD 이력](../prd/history/claude-code-workload.md)에 있다. 이 절에는 `검증 AC` 줄이
> 없어 커버 집계에 들어가지 않는다.

### AC-E1 완료 조건

> AC-E1: 세션 워크로드 타입 선택

- **1.** 생성 요청은 `workloadType` 을 받는다. 허용값은 `shell`·`claude-code`·`minimax-code`(AC-G1)·`codex-manager`(AC-J1)·`codex-task`(AC-M1)이다. **필드 생략만** `shell` 로 해석하고, explicit 빈 문자열·`null`·비문자열과 허용값 밖의 타입은 파드 생성 전 400 이다.
- **2.** 타입은 세션 수명 동안 불변이다 — 바꾸려면 새 세션을 만든다. 기존 세션 route 에 workload·model 변경 필드를 보내면 400 이고 원래 값이 유지된다.
- **3.** 하나의 세션은 정확히 하나의 타입을 갖고, control plane 은 타입에 따라 다른 data plane 워크로드(에이전트 모드·이미지)로 파드를 만든다. 타입이 늘어나도 AC-A1(control plane 은 워크로드를 직접 실행하지 않는다)과 AC-A2(1 세션 = 1 전용 워크로드 파드)는 그대로다.

- **검증 방법**: `workloadType=claude-code` 로 세션을 만들면 그 파드에서 클로드 코드 CLI 실행이 되고, `workloadType` 을 생략하면 기존과 같이 `shell` 세션으로 동작함을 확인한다. explicit `""`/`null`/비문자열과 허용값 밖 타입은 파드 생성 전 400 임을 확인한다. 기존 세션 route 에 workload/model 변경 필드를 보내면 400 이고 원래 값이 유지됨을 확인한다.

### AC-E2 완료 조건

> AC-E2: write = 프롬프트 1회 실행

- **1.** `POST /sessions/{id}/write` 의 `payload` 는 프롬프트이고, 세션 파드 안에서 `claude-runner [--model <모델>] [--effort <수준>] [--resume] -- "<payload>"` 실행 한 번을 일으킨다. payload 는 `--` 뒤의 단일 positional argv 다. 게이트웨이 모드(AC-E7)에서는 `ANTHROPIC_BASE_URL=http://127.0.0.1:8091` 과 비밀이 아닌 placeholder `ANTHROPIC_AUTH_TOKEN` 만 받는다.
- **2.** `claude-runner`(`data-plane/claude-runner`)는 Claude Agent SDK(`@anthropic-ai/claude-agent-sdk`)의 `query()` 를 한 번 부르고, SDK 는 이미지에 고정 설치된 Claude Code CLI 를 자식 프로세스로 구동한다 — SDK 는 번들 CLI 없이(`--omit=optional`) 설치되고 `pathToClaudeCodeExecutable` 로 그 CLI 를 가리킨다. SDK 와 CLI 는 릴리스를 함께 고정한다(SDK `0.3.N` ↔ CLI `2.1.N`, 지금 `0.3.354` ↔ `2.1.354`). 이미지 빌드는 `claude-runner --check-cli` 로 두 버전이 어긋나면 실패한다.
- **3.** 러너가 SDK 에 고정으로 주는 옵션은 Claude Code 기본 시스템 프롬프트(`systemPrompt: {type: "preset", preset: "claude_code"}`), 모든 설정 원천(`user`·`project`·`local`), `permissionMode: "auto"`, partial message, 도구 권한 콜백 `canUseTool` 이다. argv 플래그가 아니므로 에이전트나 프롬프트가 바꿀 수 없다.
- **4.** 모든 턴의 권한 모드는 `auto` 다. write 본문에는 `permissionMode` 필드가 없어 실어 보내면 모르는 필드로 400 이고, 러너는 `--permission-mode` argv 를 받지 않는다. `--dangerously-skip-permissions`(SDK `bypassPermissions`)는 쓰지 않는다.
- **5.** 세션 HOME 의 플랫폼 관리 `.claude/settings.json` 은 `Read`·`Write`·`Edit`·`Glob`·`Grep`·`Bash` 만 허용 규칙으로 두고, 아카이브에 포함되어 복원 뒤에도 같다. 작업 디렉터리의 프로젝트 설정이 둔 허용 규칙은 콜백보다 먼저 적용된다.
- **6.** 설정 규칙도 `auto` 분류기도 정하지 않은 도구 요청은 `canUseTool` 이 결정적으로 판정한다(`data-plane/claude-runner/lib.mjs` 의 `decideTool`).
  - **허용**: 내장 도구(`Read`·`Write`·`Edit`·`MultiEdit`·`NotebookEdit`·`Glob`·`Grep`·`LS`·`Bash`·`BashOutput`·`KillShell`·`KillBash`·`TodoWrite`·`Task`·`TaskOutput`·`TaskStop`·`Agent`·`Skill`·`SlashCommand`·`ToolSearch`·`WebFetch`·`WebSearch`), 관리형 설정이 켠 이 세션의 플러그인이 내놓는 MCP 도구(`mcp__plugin_<플러그인>_…`, AC-L1), 플랫폼이 연결한 K3s MCP 도구(`mcp__k3s__*`, AC-E6 14번)와 GitHub 설치 도구(AC-E9).
  - **사람에게 묻고 기다림**: `AskUserQuestion` — 14~18번. 질문을 사람에게 전할 길이 없는 러너(`--questions-url` 없음)에서는 아래 플랜 모드와 같이 거부한다.
  - **사실만 적어 거부**: 플랜 모드(`EnterPlanMode`·`ExitPlanMode`) — 「턴 중에는 아무도 질문에 답하거나 플랜을 승인할 수 없다」는 사실을 도구 결과로 돌려준다.
  - **거부**: 그 밖의 모든 것(예: 클론한 저장소의 `.mcp.json` 이 들여온 MCP 서버, 세션이 고르지 않은 플러그인의 도구) — 「이 세션의 도구 표면이 아니다」를 도구 결과로 돌려준다.
- **7.** 콜백의 거부는 모두 출력에 `[session-platform: denied <도구>: <사유>]` 한 줄로 남고, 거부 메시지는 일어난 일만 적는다(모델에게 지시하지 않는다). 이 안내는 러너 stdout 으로 나와 assistant text 와 같은 경로(증분 redaction·실행당 16 MiB)를 지난다.
- **8.** 러너는 SDK 메시지를 한 줄에 하나씩 stdout JSONL 로 내보내고(CLI `stream-json` 과 같은 모양), 자기 안내는 `{"type":"session_platform.notice","text":"[session-platform: …]"}` 줄이다. data plane 은 JSONL 원문이나 최종 result 를 출력으로 저장하지 않고, assistant `text_delta` 와 러너 안내만 순서대로 한 번씩 투영하며 러너·CLI 의 stderr 도 같은 append-only 출력에 합친다.
- **9.** `--model` 은 AC-E6 의 유효 모델이 있을 때만 붙는다. `--resume` 은 **첫 성공 실행 이후**에만 붙는다 — 실패·timeout 인 첫 실행은 대화를 만든 것으로 보지 않는다(AC-E4).
- **10.** 실행은 원샷이다 — 러너와 CLI 자식은 응답을 낸 뒤 끝나고, 세션 동안 상주하는 러너·CLI 프로세스는 없다. write 는 쉘 타입(AC-D2)과 같이 실행 완료를 기다리지 않고 즉시 반환하며, 출력은 AC-E3 으로 회수한다.
- **11.** 한 prompt payload 는 최대 1 MiB 이고 넘으면 큐에 넣지 않고 413 이다. 이전 실행이 끝나지 않았을 때 온 write 는 **직렬로 큐잉**되어 한 세션 안에서 두 실행이 함께 돌지 않으며(AC-E4 의 대화 순서), bounded queue 가 차면 새 write 는 429 다.
- **12.** 한 실행에서 증분 redaction 뒤 저장하는 assistant text 와 stderr 는 marker 를 포함해 16 MiB 까지다(raw JSONL 은 이 quota 와 커서에 들지 않는다). 넘친 tail 은 버리고, 이미 노출한 bytes 를 고치지 않은 채 남은 prefix 끝에 `[session-platform: invocation output truncated at 16 MiB]` 를 붙인다. 그 실행과 이미 받아 둔 후속 큐는 정상으로 직렬 실행한다.
- **13.** 러너는 프롬프트를 스트리밍 입력(`TurnInput`)으로 준다. 그 턴이 띄운 백그라운드 작업이 남아 있는 동안(SDK `background_tasks_changed`) result 뒤에도 입력을 열어 두고, 작업의 완료 후속 result 뒤 2초 잠잠하면 닫는다. 백그라운드 작업이 없던 턴은 result 에서 바로 닫는다. 러너 자신의 대기 상한은 없고, 플랫폼은 턴 안에 사용자 메시지를 끼워 넣지 않는다. 한 턴의 출력에는 첫 답과 후속 답이 차례로 쌓인다.
- **14.** 실행 시간 상한 `CLAUDE_CODE_RUN_TIMEOUT` 에는 기본값이 없다. 미설정·빈 값이면 턴의 context 에 deadline 이 없고, 양수 duration 이면 그 시간에 턴을 끊어 `status=timeout` 으로 보고하며 resume 상태를 만들지 않는다. `0`·음수·파싱 불가는 기동 실패다. 턴은 그 작업이 끝날 때(`ok`), 사용자의 중단과 에이전트 셧다운(`canceled` — 즉시 회수하고 턴을 닫는다), 호출자가 명시로 준 deadline, 부모 context 의 취소로 끝나며, 상한을 대신하는 감시자는 없다. 호출이 끝날 때 거두는 범위는 그 턴 자신의 프로세스 트리다.
- **15.** 60분(AC-B1)을 넘겨 도는 턴의 세션에 동결 시도가 와도 턴을 죽이지 않는다 — 동결은 도는 턴을 최대 5분 기다린 뒤 끝나지 않으면 408 로 실패하고, 턴은 계속 돈다.
- **16.** **턴 중 질문.** 모델이 `AskUserQuestion` 을 부르면 턴을 끝내지 않고 그 턴 안에서 사람의 답을 기다리고, 답은 같은 턴의 도구 결과가 된다. 에이전트가 러너 argv 에 `--questions-url http://127.0.0.1:<port>` 를 주고, 러너는 질문(1~4개, 각 선택지 2~4개)을 loopback 전용 `POST /questions/ask` 에 올려 `GET /questions/ask/{id}` 를 1초마다 묻는다. 사람은 `GET /api/v1/sessions/{id}/questions` 로 보고 `POST /api/v1/sessions/{id}/questions/{questionId}/answer`(`{"answers": {질문 문장: 답}}` — 질문마다 하나, 다중 선택은 고른 라벨을 `, ` 로 이은 것, 선택지 밖의 답은 사람이 쓴 문장)로 답한다. 러너는 도구 입력에 `answers` 를 얹어 허용한다.
- **17.** 답 경로는 파드 안(loopback·파드 자신의 IP)에서 온 요청을 403 으로 거절한다 — 모델의 셸로는 답할 수 없다. 묻기와 묻는 상태 조회는 loopback 만 받는다.
- **18.** 질문의 수명은 그 턴이다. 20분(`CLAUDE_RUNNER_QUESTION_WAIT_MS`) 안에 답이 없으면 러너는 질문을 거두고 「N분 안에 아무도 답하지 않았다」로 거부한다. 동결이 시작되면 열린 질문을 닫고 그 동안 새 질문은 409 다. 한 턴에 열린 질문은 4개까지다.
- **19.** 질문과 답은 세션 출력에 플랫폼 안내(`[session-platform: question <id> — …]`, 질문마다 `? [머리말] 질문 (선택지 / …)`, 답하면 `[session-platform: question <id> answered]` 와 `→ 질문: 답`)로 남고 증분 redaction 을 거친다. 작업 화면은 동결되지 않은 `claude-code` 세션의 질문을 2초마다 묻고 콘솔 안 카드(선택지 + 「Other」 입력)로 보인다.
- **20.** 질문 대기는 유휴 예외가 아니다. 답은 write 처럼 접근으로 세고, 목록 조회는 stream 처럼 수동적이라 동결된 세션을 깨우지 않는다.
- **21.** **턴 중 도구 승인.** write 가 `toolApprovals: true` 로 큐에 넣은 턴만 러너 argv 에 `--approvals-url http://127.0.0.1:<port>` 가 붙고, 정책(6번)이 허용하는 도구 호출마다 그 턴 안에서 세션 소유자의 결정을 기다린다. 러너는 호출(도구 이름·인자·`argsHash`)을 loopback 전용 `POST /approvals/ask` 에 올려 `GET /approvals/ask/{id}` 를 1초마다 묻고, 소유자는 `GET /api/v1/sessions/{id}/tool-approvals` 로 보고 `POST /api/v1/sessions/{id}/tool-approvals/{approvalId}/decide`(`{"decision": "approve"|"deny", "argsHash": …, "epoch": …, "reason": …}`)로 결정한다. 승인은 그 호출 하나를 모델이 만든 인자 **그대로** 허용하고, 거절은 사유와 함께 거부한다. 이것은 `approval-gate.md` 의 승인 게이트와 다른 경로다.
- **22.** 이 경로는 판정을 넓히지 않는다 — 정책이 거부하는 호출은 사람에게 가지 않고 그대로 거부되며, `AskUserQuestion` 과 플랜 모드 쌍은 각자의 판정을 유지하고 데스크도 그 도구를 403 으로 거절한다.
- **23.** 결정은 요청 id·인자 해시(`argsHash` = 도구 이름과 인자에 대한 sha256)·그 호출을 올린 실행의 `epoch` 셋으로 호출 하나를 지목하고, 하나라도 다르면 409 다. 이미 결정·종료된 호출은 두 번째 결정을 받지 않는다(404).
- **24.** 결정 경로는 파드 안(loopback·파드 자신의 IP)에서 온 요청을 403 으로 거절하고, 올리기와 상태 조회는 loopback 만 받는다. 누가 결정했는지는 control plane 이 그 요청이 인증한 신원으로 적어 보내며 요청 본문에는 그 칸이 없다.
- **25.** 승인을 고른 턴에만 SDK `PreToolUse` 훅을 붙여, 정책이 이미 허용하는 호출에 `permissionDecision: "ask"` 를 돌려 분류기가 스스로 허용했을 호출도 `canUseTool` 로 끌어온다. 훅은 `ask` 외에는 돌려주지 않는다 — 설정의 deny 규칙과 분류기의 자동 거절은 훅보다 앞서 그대로 거부로 끝나고, 소유자는 그것을 뒤집을 수 없다. 승인을 고르지 않은 턴의 SDK 옵션에는 `hooks` 키가 없다.
- **26.** 호출의 수명은 그 턴이다. 20분(`CLAUDE_RUNNER_APPROVAL_WAIT_MS`) 안에 결정이 없으면 러너가 호출을 거두고 거부하며, 데스크 자신의 창은 30분이다. 동결이 시작되면 열린 호출을 닫고 그 동안 새 호출은 409 다. 복원은 epoch 를 새로 돌리고 데스크를 비운다. 한 턴에 열린 호출은 8개까지이고, 다시 전달된 같은 요청은 하나로 합쳐진다. 중계할 곳이 없는 워크로드의 write 에 `toolApprovals` 를 실으면 아무것도 쓰지 않고 400 이다.
- **27.** 올린 호출과 결정은 세션 출력에 플랫폼 안내(`[session-platform: tool call <id> — …]`, `? <도구> <argsHash>`, `? <인자>`, 결정 뒤 `[session-platform: tool call <id> approved|denied by <누가>]` 와 사유)로 남고 증분 redaction 을 거친다. 결정 대기는 유휴 예외가 아니고, 결정은 접근으로 세며, 목록 조회는 수동적이다.

- **검증 방법**: active 세션에 `payload="1+1은?"` 로 write 하면 파드에서 위 argv 의 `claude-runner` 가 한 번 떠 응답을 내고 끝남을 확인한다. write 가 실행 완료를 기다리지 않고 반환하며, fake runner 가 첫 delta 뒤 대기하는 동안에도 그 delta 가 read 와 SSE 에 보이는지 확인한다. 연속 두 write 가 겹치지 않고 순서대로 돌고, 첫 실행 실패·timeout 뒤에는 `--resume` 이 붙지 않고 첫 성공 뒤에만 붙음을 확인한다. 러너 단위 테스트로 SDK 옵션(시스템 프롬프트 preset·설정 원천·고정 `permissionMode: "auto"`·partial message)과 권한 판정을, 턴 입력이 백그라운드 작업이 없으면 result 에서 바로 닫히고 있으면 그 작업의 완료 후속 result 까지 열려 있으며 러너 자신의 대기 상한이 없고 프롬프트 뒤에 아무 메시지도 내지 않음을 확인한다. 어떤 턴의 argv 에도 `--permission-mode` 가 없고 write 본문의 `permissionMode` 는 값과 무관하게 400 임을 확인한다. 기본 턴의 context 에 deadline 이 없고 그 턴이 작업이 끝나는 순간 `ok` 로 닫히는지, `CLAUDE_CODE_RUN_TIMEOUT` 이 미설정·빈 값이면 상한 없음·양수면 그 값·`0`·음수·파싱 불가면 기동 실패인지, 설정한 상한은 턴을 끊어 `timeout` 으로 보고하고 resume 상태를 만들지 않는지, deadline 없는 턴도 셧다운이 즉시 회수해 `canceled` 로 닫는지 — 벽시계를 기다리지 않고 턴 context 의 deadline 과 축소한 상한의 발화로 — 확인한다. prompt 가 1 MiB 를 넘으면 공개 API 까지 413 이고 실행되지 않으며, 큐 포화 시 429, 실행 출력 초과 시 16 MiB 경계 안의 append-only truncation marker 를 확인한다. **턴 중 질문**: 실행 중인 턴이 올린 `AskUserQuestion` 이 control plane 목록에 보이고, 답하면 러너가 답을 받아 도구 입력에 `answers` 로 얹어 허용하며 질문·답이 출력에 안내로 남음을, 파드 안에서 온 답·턴 밖의 질문·모양이 틀린 질문·답 수가 맞지 않는 답이 거절됨을, 러너의 대기 상한·동결 시작·턴 종료가 질문을 닫고 모델이 일어난 일만 적힌 거부를 받음을 확인한다. **턴 중 도구 승인**: `toolApprovals: true` 로 큐에 넣은 턴의 argv 에만 `--approvals-url` 이 붙고, 그 턴이 올린 도구 호출이 control plane 목록에 인자·`argsHash`·`epoch` 와 함께 보이며, 승인이 그 호출을 인자 그대로 허용하고 거절이 사유와 함께 거부함을, 같은 id 에 다른 `argsHash`·다른 `epoch`·두 번째 결정·창이 지난 결정이 거절됨을, 파드 안과 파드 자신의 IP 에서 온 결정이 403 임을, 정책이 스스로 정하는 도구(`AskUserQuestion`·플랜 모드 쌍)를 데스크가 403 으로 거절함을, 중계할 곳이 없는 워크로드의 `toolApprovals` 가 400 임을, 한 턴에 열린 호출이 8개로 묶이고 재전달된 같은 요청이 하나로 합쳐짐을, 동결·턴 종료·복원이 열린 호출을 닫음을 확인한다.

### AC-E3 완료 조건

> AC-E3: read/stream = 실행 중 출력, offset 커서 기반 델타

- **1.** `POST /sessions/{id}/read` 는 요청 `offset`(직전 응답의 `nextOffset`, 생략 시 0) 이후에 쌓인 출력을 돌려주고 새 `nextOffset` 을 발급한다. 비파괴 catch-up·reconcile·`offset=0` 전체 replay 용으로 계속 지원한다.
- **2.** 정상 UI 경로는 `GET /sessions/{id}/stream?offset=N` 의 workspace 수명 SSE 다. 실행이 끝나기 전에도 안전하게 확정된 새 bytes 마다 `event: output` 을 보내고, event id 는 서버가 발급한 `nextOffset`, data 는 `{offset,payloadBase64,nextOffset}` 이다. 저장 출력은 valid UTF-8 이고 모든 서버 발급 커서와 event 경계는 code-point 경계다(base64 는 byte 범위 검증을 위한 wire encoding 이다). 재연결의 `Last-Event-ID` 는 query `offset` 보다 우선한다.
- **3.** 연결은 실행 하나가 끝나도 닫히지 않고 run/queue 상태 event 를 만들지 않는다. comment keepalive 는 연결만 유지하고 커서나 `lastAccess` 를 바꾸지 않는다. stream 은 수동 관찰 경로라 active/idle 의 기존 파드만 읽고, 상태를 승격하거나 snapshot 을 복원하지 않으며 `lastAccess` 를 갱신하지 않는다.
- **4.** 쌓이는 것은 러너 JSONL 에서 순서대로 투영한 assistant `text_delta`·러너 안내(`session_platform.notice`)와 stderr 다. raw JSONL 과, delta 를 중복하는 최종 result 는 쌓지 않는다.
- **5.** 각 실행은 **turn 마커**로 감싸여 바이트열만으로 write 마다 입력과 출력을 가를 수 있다. 마커는 RS(`0x1E`)로 시작해 개행으로 끝나는 한 줄이고, 한 turn 은 다음 순서로 기록된다.

  ```
  0x1E "session-platform input seq=<n> at=<RFC3339 UTC 초>" LF   <프롬프트> LF
  0x1E "session-platform output seq=<n>" LF                      <assistant text·stderr·platform notice>
  0x1E "session-platform end seq=<n> status=<ok|error|timeout|canceled> at=<RFC3339 UTC 초>" LF
  ```
- **6.** RS 는 마커만 쓴다 — 프롬프트·투영된 출력·platform notice 의 RS 는 지우고 저장하므로 바이트열의 RS 는 언제나 마커의 시작이다. 마커 줄은 한 번의 append 로 기록되어 read 응답이 마커 한가운데서 끊기지 않는다(SSE chunk 는 끊을 수 있어 클라이언트는 개행 전의 RS 조각을 보류한다).
- **7.** input 블록은 큐에서 꺼내 실행을 시작할 때 input 마커·프롬프트·output 마커를 한 번에 기록하므로, 대기 중인 프롬프트는 보이지 않는다. 프롬프트는 끝 개행을 걷고 개행 하나로 닫으며, 출력과 같은 credential redaction·UTF-8 정규화를 거친다.
- **8.** end 마커는 출력 sink 를 모두 flush 한 뒤 기록한다. `status` 는 성공(`ok`, wait-delay 종료 포함)·실행 시간 초과(`timeout`)·agent 종료로 인한 취소(`canceled`)·그 밖의 실패(`error`)다. 출력이 개행으로 끝나지 않았으면 마커 앞에 개행을 붙인다(input 마커 앞도 같다). 복원한 출력의 마지막 turn 에 end 가 없으면 복원이 그 turn 을 `status=canceled` end 마커로 닫은 뒤 쓰기를 받는다.
- **9.** seq 는 세션 안에서 1부터 늘어나는 turn 번호이고, 복원과 컨테이너 재시작 뒤에는 보존된 출력의 input 마커 수에서 이어 센다. 마커는 세션 256 MiB 한도에는 들고 실행당 16 MiB quota 에는 들지 않으며, 한도가 차면 마커도 더 기록되지 않아 마지막 turn 에 end 가 없을 수 있다.
- **10.** 입력 기록은 agent 가 같은 scrollback 에 직접 append 한다(CLI 의 대화 기록 파일을 읽지 않는다). 그래서 커서·SSE·`offset=0` replay·256 MiB 한도·아카이브가 그대로 적용되고 `minimax-code` 도 같은 worker 경로로 얻는다. 사람이 읽는 표현은 클라이언트가 만든다 — SPA 는 마커를 `▸ <프롬프트>` 로 그리고 실패한 turn 에 `◆ turn ended: <status>` 를 덧붙인다.
- **11.** credential literal 과 불완전 UTF-8 suffix 는 다음 runner write 까지 보류할 수 있고, 한 번 커서로 노출한 bytes 는 다시 쓰지 않는다. 요청 커서가 지금 보존 길이보다 크면 stream 은 출력 대신 `event: reset`, `id=currentLength`, `{"nextOffset":currentLength}` 를 보낸다. 브라우저는 미완성 decoder state 를 버리고 `POST /read` 의 `offset=0` 전체 이력으로 콘솔을 바꾼 뒤 그 `nextOffset` 에서 stream 을 다시 연다(이 read 는 일반 Read API 라 idle 을 active 로 승격하고 `lastAccess` 를 갱신할 수 있다). 전송 오류에서는 native 자동 재접속을 먼저 닫고 세션 상태를 확인해, active/idle 이면 마지막 커서로 backoff 재연결하고 snapshot 이면 자동 stream/read 로 복원하지 않고 Restore 화면으로 간다.
- **12.** 누적 scrollback 은 terminal marker 를 포함해 256 MiB 까지다. 다음 출력이 경계를 넘으려는 순간 기존 bytes 를 고치지 않고 남은 prefix 와 `[session-platform: session output limit reached; further prompts are disabled]` 를 append 해 닫으므로, 이미 발급한 커서는 그대로 유효하다. 그 전에 받은 큐의 프롬프트는 끝까지 실행하되 출력은 버리고, 그 뒤의 새 write 는 507 이다.
- **13.** 누적 출력은 상태 디렉터리 옆의 거울 파일(`/session/state.scrollback`, lane 마다 자기 상태 디렉터리 옆)에도 쓰여, **같은 파드 안의 컨테이너 재시작**(OOM kill·crash) 뒤 그 파일을 이어 받는다 — 같은 bytes 라 발급한 `nextOffset` 이 그대로 유효하고, seq 는 이어 세며, 죽은 컨테이너가 열어 둔 turn 은 `canceled` 로 닫는다. 거울은 버퍼보다 먼저 써서 읽는 쪽이 받은 bytes 가 늘 파일에 있고, 쓰기가 실패하면 거울을 멈추고 파일을 지운다(그때 재시작은 빈 출력으로 시작한다). 파일은 emptyDir 에 있어 파드와 수명이 같고 아카이브에는 들지 않으며, 256 MiB 를 넘는 파일은 쓰지 않는다.

- **검증 방법**: write 뒤 프로세스가 끝나기 전에 둘 이상의 SSE output delta 가 순서대로 오고, event id/data 커서와 decode 한 byte 수가 맞으며 모든 커서가 UTF-8 code-point 경계임을 확인한다. 중간에 연결을 끊고 `Last-Event-ID` 로 다시 붙어 누락·중복 없이 이어 받고, 같은 커서의 POST read 가 같은 저장 bytes 를 valid UTF-8 로 돌려주며 `offset=0` 은 전체 이력을 돌려줌을 확인한다. 지금 길이보다 큰 커서에는 reset 이 발급되고 SPA 가 decoder state 폐기 → read(0) 화면 교체 → 새 커서 stream 순으로 복구해야 한다. runner write 가 UTF-8 rune 이나 credential 중간에서 갈려도 잘못된 문자나 secret 이 한 번도 노출되지 않아야 한다. 각 실행이 input·output·end 마커로 실행 순서대로 감싸이고 seq 가 1부터 늘며 복원 뒤 이어지고, 프롬프트의 credential literal 도 치환되며, 프롬프트·출력에 섞인 RS 가 지워지고, 실패한 실행의 end 가 `status=error`, 개행 없이 끝난 출력 뒤에 개행이 붙음을 확인한다. 축소한 결정적 limit 로 기존 커서를 발급한 뒤 256 MiB 와 같은 경계 로직을 넘겨 live terminal marker·커서 불변·받은 큐의 drain·뒤의 507 을 검증한다.

### AC-E4 완료 조건

> AC-E4: 대화 연속성 = pod에 지속되는 대화 기록

- **1.** 같은 세션의 연속된 write 는 하나의 대화다. 각 실행은 원샷이지만 다음 실행이 대화 기록을 이어받으므로, N번째 프롬프트는 앞서 **성공한** 프롬프트·응답을 문맥으로 갖는다.
- **2.** 성공한 첫 실행까지는 새 대화이고 그 뒤 write 부터 재개다. 첫 실행 실패·timeout 은 재개 상태를 만들지 않는다.
- **3.** 세션별 고정 HOME 과 작업 디렉터리를 쓰고, 작업 디렉터리는 실행 사이에 유지되어 이전 실행이 만든 파일을 다음 실행이 본다. 대화 ID 는 control plane 메타데이터에 저장하지 않는다.
- **4.** 재개는 기록한 세션 ID 로 **정확히 그 대화**를 잇는다 — 러너가 SDK 의 `system/init` 메시지가 알려 준 `session_id` 를 세션 HOME 의 `.claude/session-platform-session.json`(`{"version":1,"sessionId":…}`)에 기록하고, 재개 턴은 SDK `resume: <그 ID>` 를 쓴다. 기록은 세션 HOME 안이라 아카이브가 함께 나른다.
- **5.** 기록이 없는 재개(기록을 쓰기 전에 만들어져 동결된 세션)는 가장 최근 대화를 잇는다(SDK `continue: true`). 기록은 있는데 그 대화 기록 파일이 디스크에 없으면(SDK `getSessionInfo` 가 못 찾으면) 다른 대화를 짐작해 잇지 않고 새 대화를 시작하며 출력에 그 사실을 한 줄 남긴다. 기록은 새 세션 ID 를 받는 즉시 쓰므로, 재개 턴이 도중에 실패해도 다음 턴은 같은 대화를 잇는다.

- **검증 방법**: `write("내 이름은 다르마야")` → `write("내 이름이 뭐야?")` 뒤 read 하면 두 번째 응답에 「다르마」가 있음을 확인한다(문맥 이어짐). 다른 세션에서 같은 두 번째 프롬프트를 돌리면 이름을 모름을 확인한다(세션 간 대화 격리, AC-A2). `write("touch marker.txt")` 뒤 `write("작업 디렉터리에 어떤 파일이 있어?")` 의 응답에 `marker.txt` 가 있음을 확인한다.

### AC-E5 완료 조건

> AC-E5: 파일시스템 아카이브 기반 동결·복원

- **1.** 유휴 한계(AC-B1)에 닿으면 세션의 작업 디렉터리·대화 기록(재개 기록 포함)·누적 출력 버퍼를 아카이브해 외부 저장소에 두고 파드를 회수한다. 원샷 실행이라 보존할 상주 프로세스 트리는 없다.
- **2.** 재접근(AC-B2)하면 새 파드에 아카이브를 복원한 뒤 `active` 로 전이하고, 복원 뒤의 write 는 동결 전 대화 문맥과 작업 디렉터리 위에서 이어진다.
- **3.** 누적 출력 버퍼(256 MiB terminal marker 와 output-full 상태 포함)가 아카이브에 들므로 복원 전에 발급한 `nextOffset` 은 복원 뒤에도 유효하고, 이미 output-full 이었다면 복원 뒤 새 write 도 계속 507 이다.
- **4.** 이 경로는 작업 디렉터리·대화·출력을 외부 저장소로 보내므로 `CLAUDE_CODE_ARCHIVE_ENABLED=true` 로 명시 허용해야 한다(기본 `false`). 비활성이면 파드를 회수하지 않고 snapshot 요청을 거부한다.
- **5.** control plane 은 128-bit generation·현재 Lease owner·source 파드를 가진 private durable `preparing` transaction 을 먼저 aggregate CAS 로 저장한 뒤 그 generation 을 agent 에 넘긴다. agent 는 admission 을 닫고 받은 큐를 drain 해 같은 generation 의 아카이브를 내보낸다. 아카이브 ref 가 durable 해지면 control plane 은 파드 삭제 전에 transaction 을 `committing` 으로 CAS 한다. `preparing` 실패·재시작은 새 holder 가 owner 를 먼저 CAS 로 claim 한 뒤 **그 generation 만** abort 하고 조건부로 transaction 을 지운다. `committing` 이후의 Stop/finalize 실패는 abort 하거나 admission 을 다시 열지 않고, recovery 가 Stop 을 idempotent 하게 재시도한 뒤 한 번의 aggregate CAS 로 `snapshot` 을 확정한다. 활성 checkpoint 와 다른 generation 의 늦은 abort 는 409 라 새 barrier 를 열 수 없고, 이미 abort 된 generation 의 재요청은 idempotent 하다.
- **6.** Snapshot·Restore·recovery 는 기본 15초 Lease 를 5초마다 갱신하고 각 Renew 호출에도 5초 deadline 을 둔다. holder 상실·멈춘 Renew 는 진행 중 side effect 의 context 를 취소한다. `Touch` 는 최신 aggregate 의 `lastAccess` 만 단조 증가시키고, transaction CAS 는 더 최신 `lastAccess` 를 merge 하므로 오래된 metadata 가 owner/phase fence 를 덮지 않는다.

- **검증 방법**: `claude-code` 세션이 유휴 한계에 닿으면 아카이브가 생기고 파드가 회수됨을 확인한다(AC-A3 의 자원 회복도 같이 성립). 재접근하면 새 파드로 복원되어 `active` 가 되고, 동결 전 대화를 참조하는 프롬프트가 정상 응답하며 동결 전에 만든 파일이 작업 디렉터리에 남아 있음을 확인한다. 동결 직전에 받은 `nextOffset` 으로 복원 뒤 read 하면 델타만 오고, `offset=0` 은 동결 전·후 전체 이력을 돌려줌을 확인한다.

### AC-E6 완료 조건

> AC-E6: 공급자 자격 증명은 credential-proxy sidecar, K3s MCP 토큰은 k3s-mcp-proxy sidecar, 플랫폼 모델은 optional ConfigMap

- **1.** 플랫폼 설정은 둘이다 — 자격 증명만 담는 Secret(`auth-token`·`k3s-mcp-token`, 이름 `CLAUDE_CODE_CREDENTIALS_SECRET`, 기본 `claude-code-credentials`)과 자격 증명이 아닌 키를 담는 ConfigMap(`base-url`·`model`·`models`·`ca-cert`·`k3s-mcp-url`·`plugin-marketplace-url`, 이름 `CLAUDE_CODE_CONFIG_CONFIGMAP`, 기본 `claude-code-config`). 키 이름과 필수·선택은 어느 쪽에 있든 같다. control plane 은 두 객체를 Kubernetes API 로 읽지 않고 파드 spec 과 자기 Deployment env 에서 이름으로만 참조한다. 운영의 Secret 은 external-secrets 가 SSM 에서 렌더한다(flux-cd-apps).
- **2.** 게이트웨이 모드에서 ConfigMap 의 **필수** `base-url` 과 Secret 의 **필수** `auth-token` 은 각각 `ANTHROPIC_BASE_URL`·`ANTHROPIC_AUTH_TOKEN` 으로 세션 파드의 localhost credential-proxy 사이드카에만 주입된다. CLI·Bash 가 도는 주 컨테이너는 localhost URL 과 비밀이 아닌 placeholder 만 받는다.
- **3.** 세션 파드는 전용 `data-plane` ServiceAccount token 을 마운트하고, 기본 `view` ClusterRole 을 클러스터 범위로 바인딩해 Secret 을 뺀 읽기 권한만 갖는다. 파드의 컨테이너(주 컨테이너·credential-proxy·`k3s-mcp-proxy`)는 네트워크만 공유하고 PID·파일시스템은 공유하지 않는다.
- **4.** credential-proxy 는 시작 때 **HTTPS** upstream origin 을 고정하고(평문 HTTP upstream 은 시작 거부), 허용 목록에 든 Anthropic/Claude/Stainless 요청 헤더만 전달한 뒤 플랫폼 토큰 하나를 주입한다. CONNECT·Upgrade 와 모든 요청 trailer 를 거부·제거하고, 중간 1xx 를 포함한 응답에서 토큰 리터럴이 클라이언트로 나가지 않게 한다. 공급자 SSE 응답은 raw upstream 64 MiB 상한 안에서 전체 buffering 없이 증분 전달하여, 안전한 upstream flush 가 EOF 전에 CLI 에 닿는다. tail-safe redactor 는 토큰 후보 suffix 를 응답 read 경계 너머까지 보류한다.
- **5.** 자격 증명은 세션 생성 요청으로 지정할 수 없고(모르는 필드로 400), 세션 조회 응답·로그·read·SSE 출력 어디에도 토큰 값이 없다. runner 출력의 증분 redactor 도 토큰이 여러 runner write 에 걸쳐도 가능한 match suffix 를 보류한다.
- **6.** optional `ca-cert` 는 자격 증명이 아니라 신뢰 앵커다. 공급자 `base-url` 이 공개 저장소가 모르는 발급자의 사설 게이트웨이일 때만 필요하고, credential-proxy 컨테이너에만 `ANTHROPIC_CA_CERT` 로 optional ConfigMapKeyRef 주입된다(주 컨테이너에는 없다). proxy 는 이 PEM 번들을 시스템 루트 풀에 **더할** 뿐 대체하지 않으며, 키가 없거나 비면 시스템 풀만 쓴다. 값이 비어 있지 않은데 인증서가 하나도 파싱되지 않으면 proxy 시작이 실패한다. 이 키는 HTTPS 고정 요구를 낮추지 않는다.
- **7.** ConfigMap 의 optional `model` 은 플랫폼 기본값이다. 세션 metadata 가 `platform-default` 일 때만 주 컨테이너의 `CLAUDE_CODE_MODEL` 에 optional ConfigMapKeyRef 로 들어가고 사이드카에는 없다. 키가 없거나 비면 `--model` 을 생략해 설치된 CLI 의 기본 선택을 쓴다. 생성 요청에 구체 `model` 을 주면 그 값이 literal `CLAUDE_CODE_MODEL` 로 들어가 플랫폼 기본값보다 우선한다. model 필드의 **생략만** `platform-default` 이고, explicit 빈 값·`null`·비문자열·앞뒤 공백·허용 pattern 밖의 값은 파드 생성 전 400 이다. 세션의 model 또는 별칭은 수명 동안 불변이다.
- **8.** 주 컨테이너는 ConfigMap 이나 literal 에서 얻은 비어 있지 않은 유효 model 을 `^(~[A-Za-z0-9][A-Za-z0-9._:/-]{0,126}|[A-Za-z0-9][A-Za-z0-9._:/-]{0,127})$` 로 다시 검증한다(선행 `~` 하나는 OpenRouter moving alias, 전체 128자 상한). invalid ConfigMap 값은 CLI argv 로 넘기지 않고 agent 시작을 실패시킨다.
- **9.** optional `models` 는 모델 선택 UI 를 위한 순서 있는 soft catalog(JSON string array)다. Deployment 는 공개 설정 `model`·`models` 를 control plane 의 `CLAUDE_CODE_DEFAULT_MODEL`·`CLAUDE_CODE_MODELS` 로 키 단위 투영하고, `base-url`·`auth-token` 은 주입하지 않으며 Secret 읽기 권한도 주지 않는다. `CLAUDE_CODE_CONFIG_CONFIGMAP` 이름을 바꾸면 두 env 의 `configMapKeyRef.name` 을 같은 이름으로 함께 patch 해야 한다. 값이 없거나 빈 문자열·`[]` 이면 catalog 는 빈 배열이고 free-text 모델 입력을 유지한다. 비어 있지 않은 값은 control plane 시작 때 엄격히 검사하고(각 항목에 7번과 같은 pattern), 빈 항목·앞뒤 공백·중복·예약 별칭 `platform-default`·JSON `null`·배열 외 값은 시작 실패다.
- **10.** `GET /api/v1/config` 는 구체 ConfigMap model 이 있으면 그것을 `defaultModel` 로, 없거나 비면 `platform-default` 를 `models` catalog 와 함께 `Cache-Control: no-store` 로 공개한다. UI 는 구체 기본값을 `<model> (platform default)` 한 항목으로 합쳐 보이고, 그 선택의 생성 요청에서는 model 을 생략한다. catalog 는 선택 편의일 뿐이라 목록 밖의 유효 model 도 생성 API 가 허용한다.
- **11.** singular `model` 변경은 `platform-default` 주 컨테이너가 다음에 시작될 때(새 세션 파드, 복원으로 다시 만드는 파드, 컨테이너 재시작) 적용되고, 도는 컨테이너나 구체 model 세션은 바꾸지 않는다. UI 의 `model`·`models` 는 control plane 이 시작 때 읽은 값이라 Deployment rollout 뒤에 반영된다. `platform-default` 별칭은 불변이지만 복원·재시작 시점의 플랫폼 기본값에 따라 유효 모델은 달라질 수 있다.
- **12.** K3s MCP 토큰은 세션 파드의 loopback `k3s-mcp-proxy` 사이드카(`127.0.0.1:8093`)만 Secret 의 **선택** `k3s-mcp-token` 을 `K3S_MCP_TOKEN` 으로 받는다. 주 컨테이너·credential-proxy·control plane 에는 주입하지 않으며, agent 는 주 컨테이너에 `K3S_MCP_TOKEN` 이 있으면 기동을 거부한다. 주 컨테이너는 사이드카 주소 `K3S_MCP_PROXY_URL`(loopback 이 아니거나 포트가 다르면 기동 거부)과 주소류 `K3S_MCP_URL` 만 받는다. 사이드카는 고정 HTTPS 상류, MCP Streamable HTTP 허용 목록 헤더만 전달, 호출자 `Authorization` 을 지우고 bearer 주입, 응답 토큰 redaction, 상류 요청에 세션 ID 헤더를 지키며, 도구 정책은 `allow-all` 이다(쓰기 승인은 K3s MCP 자체 게이트가 한다).
- **13.** 플러그인은 사이드카 시드로 설치된다. 사이드카는 세션이 고른 플러그인(`plugins`, AC-L1)을 `PLUGIN_SEED_PLUGINS` 로 받아, 자기 토큰으로 K3s MCP 에서 `plugin-marketplace`/`contents:read` 단명 GitHub token 을 받고 URL 범위 header 로 마켓플레이스를 클론한 뒤 고른 플러그인을 `/plugin-seed` 번들(비밀 없음)로 서빙한다. 주 컨테이너의 agent 는 기동·복원 때 한 번 그 번들을 받아 상태 트리 밖에 로컬 마켓플레이스 `dlddu-plugins` 로 펼치고, 핀된 CLI 로 `claude plugin marketplace add <로컬 경로>`·`claude plugin install <이름>@dlddu-plugins` 를 실행해 아카이브되지 않는 plugin cache 에 설치한 뒤 그 cache 를 턴에 넘긴다. 번들 안의 K3s MCP 서버(URL 이 `K3S_MCP_URL` 과 같은 것)는 설치 전에 뺀다. 세션 HOME 의 managed settings 는 고른 것 가운데 실제로 설치된 플러그인만 켜고, `plugins` 를 고르지 않은 세션은 아무 플러그인도 켜지 않는다. entrypoint 는 어떤 타입에서도 부트스트랩 없이 agent 를 exec 한다.
- **14.** K3s MCP 는 플러그인이 아니라 플랫폼이 직접 연결한다 — 사이드카가 토큰을 가졌을 때 agent 가 매 턴 러너에 `--k3s-mcp-url http://127.0.0.1:8093/<K3s MCP 경로>` 를 넘기고, 러너는 그것을 SDK `mcpServers` 의 `k3s` 서버(인증 헤더 없음)로 등록한다.
- **15.** 토큰이 없으면 사이드카는 unconfigured 로 떠 `/healthz` 가 `configured:false` 를 알리고, 세션은 K3s MCP 도구도 플러그인도 없이 뜬다 — 실패가 아니다. 사이드카가 끝내 답하지 않거나 시드·설치가 실패해도 파드를 죽이지 않고 경고와 함께 그 부분 없이 뜬다.
- **16.** 사이드카의 두 상류 주소 `k3s-mcp-url`·`plugin-marketplace-url` 은 optional 주소류 키로 `K3S_MCP_URL`·`PLUGIN_SEED_MARKETPLACE_URL` 에 들어가고, 없거나 비면 `https://homelab-k3s-mcp.llkm.nl/mcp`·`https://github.com/dlddu/plugin-marketplace.git` 를 쓴다. K3s MCP 주소는 HTTPS 만 받는다.
- **17.** `GET /api/v1/config` 의 `workloadTypes` 배열은 이 배포가 만들 수 있는 타입(셸은 항상, 나머지는 이미지가 설정된 것만)을 표시 순서대로 내놓는다. 각 항목은 `type`·`label`·`description`·`takesModel`·`input`(`prompt`|`terminal`)·`defaultModel`·`models`·`reasoningEfforts`(AC-E8)이고, `defaultModel`·`models` 는 10번과 같은 뜻이다(`takesModel=false` 면 `defaultModel` 은 `null`, `models` 는 빈 배열; `minimax-code` 는 `platform-default` 와 빈 catalog). 기존 `claudeCode` 필드는 하위 호환으로 남는다. 목록은 표시용이며 생성 API 의 검증 범위를 바꾸지 않는다.
- **18.** 하나의 data-plane 이미지가 PTY shell 과 Claude Code CLI 를 함께 담고 `DATA_PLANE_WORKLOAD` 로 시작 모드를 가른다. 파드 label/env 와 control plane 의 불변 workload spec 이 고른 모드를 끝까지 전달한다.

- **검증 방법**: ConfigMap 의 필수 HTTPS `base-url` 과 Secret 의 필수 `auth-token` 이 credential-proxy 사이드카에만 들어가고, 주 컨테이너에는 localhost URL·placeholder 와 loopback `K3S_MCP_PROXY_URL` 만 있으며 Secret 참조가 없음을 확인한다. `k3s-mcp-proxy` 사이드카만 선택 `k3s-mcp-token` 을 optional SecretKeyRef 로, optional `k3s-mcp-url`·`plugin-marketplace-url` 을 optional ConfigMapKeyRef 로 받아 loopback 에 바인딩하고 세션의 `plugins` 를 `PLUGIN_SEED_PLUGINS` 로 받는지, entrypoint 가 어떤 타입에서도 부트스트랩 없이 agent 를 exec 하는지 확인한다. agent 가 주 컨테이너의 `K3S_MCP_TOKEN`·loopback 이 아닌 사이드카 주소를 거부하고, 사이드카 시드의 고른 플러그인만 로컬 마켓플레이스로 펼쳐(K3s 서버는 빼고 다른 MCP 서버는 그대로) 설치하며, managed settings 가 설치된 것만 켜는지 확인한다. 사이드카가 configured 일 때만 러너 argv 에 `--k3s-mcp-url` 이 실리고 러너가 그것을 `k3s` MCP 서버로 등록·허용하는지, unconfigured·시드 실패·설치 실패에서 세션이 K3s MCP·플러그인 없이 뜨는지 확인한다. 파드가 `data-plane` ServiceAccount 와 token 을 쓰고 일반 클러스터 리소스는 `get/list/watch` 가 되지만 Secret 은 거부됨을 확인한다. 사이드카가 loopback 에만 바인딩되고 평문 HTTP·고정 upstream 밖 목적지·허용 목록 밖 요청 헤더·CONNECT/Upgrade 를 거부하거나 지우며, 중간 1xx 응답도 자격 증명을 흘리지 않음을 확인한다. optional `ca-cert` 가 credential-proxy 에만 있고 주 컨테이너에는 없으며, 값이 있으면 그 발급자가 서명한 사설 게이트웨이에 닿고 같은 설정에서 공개 발급 upstream 의 검증도 계속 성공하며, 키가 없거나 비면 시스템 풀만 쓰고, 인증서가 하나도 없는 비어 있지 않은 번들은 proxy 시작 실패임을 확인한다. 지연 가능한 테스트 upstream 이 첫 safe SSE chunk 를 flush 한 뒤 EOF 를 막아도 client 가 그 chunk 를 받고, 토큰을 응답 read 여러 개에 나누어도 어느 chunk 에도 원문이 없으며 raw upstream 64 MiB SSE 상한을 전체 buffer 없이 지키는지 확인한다. 생성 요청의 자격 증명 필드는 400 이고 세션 조회 응답과 read/SSE 출력에 토큰 문자열이 없음을, runner 에서도 토큰을 여러 stdout/stderr write 에 나누어도 중간 SSE event 에 원문이 없음을 확인한다. `platform-default` 세션의 주 컨테이너만 optional `model` ConfigMapKeyRef 를 갖고, 값이 있으면 그 값으로 실행하고 없거나 비면 `--model` 을 생략하며, 구체 `model` 세션은 literal 환경 변수로 우선하고, explicit empty/null/비문자열·앞뒤 공백·invalid pattern 은 400 임을 확인한다. 공개 `model`·`models` 만 control plane 환경에 키 단위 투영되고 credential 은 없는지, custom ConfigMap 이름에서 두 ref 이름이 함께 patch 되는지 확인한다. unset/empty/`[]` 는 config API 의 non-null 빈 배열과 free-text UI 로 이어지고, 올바른 배열은 순서대로 나오며, malformed JSON·null·배열 외 값·빈/공백/invalid/중복/예약 항목은 control plane 시작 오류인지 확인한다. config 응답은 구체 기본값 또는 `platform-default` 와 catalog 만 담고 `Cache-Control: no-store` 이며, catalog 밖 유효 model 도 API 로 생성되는지 검증한다. singular `model` 변경은 새/복원 파드와 컨테이너 재시작의 실행값에 반영되고, UI 값은 control plane rollout 뒤에 함께 반영되는지 확인한다. kind e2e 는 K3s MCP 토큰 없이 돈다([e2e](e2e.md)).

### AC-E7 완료 조건

> AC-E7: 공급자 인증 모드 — Claude 구독(OAuth 토큰) 또는 게이트웨이

- **1.** 인증 모드는 control plane 설정 `CLAUDE_CODE_AUTH_MODE` 가 고른다 — `subscription`(운영 기본, `deploy/base/deployment.yaml`) 또는 `gateway`. 비면 `gateway` 이고 그 밖의 값은 control plane 기동 실패다. 두 모드 모두 이미지가 설정되어 있으면 `GET /config` 에 나온다.
- **2.** `subscription`: 플랫폼 Secret(`CLAUDE_CODE_CREDENTIALS_SECRET`, 기본 `claude-code-credentials`)의 **필수** 키 `oauth-token`(`claude setup-token` 이 발급하는 장기 OAuth 토큰)을 주 컨테이너가 `CLAUDE_CODE_OAUTH_TOKEN` 으로 받는다(secretKeyRef). 모든 구독 세션이 이 토큰 하나를 함께 쓰고 인증 풀(`agent-auth-pool.md`)을 쓰지 않는다 — 슬롯 PVC·Lease 가 없고 세션 수에 풀 상한도 없으며, 슬롯을 준 구독 세션 생성은 파드 없이 거부된다. 주 컨테이너는 `CLAUDE_CODE_AUTH_MODE=subscription` 을 받는다.
- **3.** `subscription` 파드에는 credential-proxy 사이드카가 없고, 주 컨테이너는 `ANTHROPIC_BASE_URL`·`ANTHROPIC_AUTH_TOKEN`·`ANTHROPIC_API_KEY` 를 받지 않는다. 에이전트는 그중 하나라도 있거나 `CLAUDE_CODE_OAUTH_TOKEN` 이 비었거나 공백·줄바꿈을 품으면 기동을 거부하고, 거부 메시지에 토큰 값이 없다. CLI 는 공급자에 직접 붙고 로그인 단계가 없다. 토큰은 출력 redaction 대상이다.
- **4.** `subscription` 의 모델 카탈로그는 같은 ConfigMap 의 선택 키 `subscription-model`·`subscription-models`(control plane `CLAUDE_CODE_SUBSCRIPTION_DEFAULT_MODEL`·`CLAUDE_CODE_SUBSCRIPTION_MODELS`)이고, `platform-default` 파드는 `subscription-model` 을 읽는다(없으면 CLI 기본). 게이트웨이의 `model`·`models` 는 이 모드에서 쓰지 않는다.
- **5.** `gateway`: AC-E6 그대로 — loopback credential-proxy 가 ConfigMap `base-url` 과 Secret `auth-token` 을 들고 주 컨테이너는 placeholder 만 본다. `CLAUDE_CODE_OAUTH_TOKEN` 은 받지 않는다.
- **6.** OAuth 토큰은 세션 안에서 CLI 와 그 도구(Bash 등)가 읽을 수 있다 — 프록시로 숨기지 않는다(AC-N5 와 같은 노출 수준). 토큰 교체는 Secret 을 바꾼 뒤 시작하는 주 컨테이너(새 세션·복원·컨테이너 재시작)부터 적용된다.
- **7.** 텔레메트리: `subscription` 주 컨테이너는 Grafana Cloud OTLP 게이트웨이로 CLI 의 메트릭·이벤트·트레이스를 보낸다. ConfigMap 의 선택 `otel-endpoint`·`otel-username` 과 Secret 의 선택 `otel-token` 을 `CLAUDE_CODE_OTEL_ENDPOINT`·`_USERNAME`·`_TOKEN` 으로, 세션 id 를 `SESSION_ID` 로 받는다. 에이전트는 러너 환경에 `CLAUDE_CODE_ENABLE_TELEMETRY=1`, `OTEL_{METRICS,LOGS,TRACES}_EXPORTER=otlp`, `CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1`, `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, `OTEL_EXPORTER_OTLP_ENDPOINT`, Basic 인증 `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE=cumulative`, `service.instance.id=<세션 id>` 의 `OTEL_RESOURCE_ATTRIBUTES` 를 더한다.
- **8.** 텔레메트리는 `OTEL_LOG_USER_PROMPTS=1`·`OTEL_LOG_ASSISTANT_RESPONSES=1`·`OTEL_LOG_TOOL_DETAILS=1`·`OTEL_LOG_TOOL_CONTENT=1` 로 프롬프트·응답·도구 인자·도구 출력 본문까지 보낸다(속성당 60KB 에서 잘림). 원시 API 본문(`OTEL_LOG_RAW_API_BODIES`)은 보내지 않는다. 도구가 읽은 파일·명령 출력이 그대로 외부로 나가며 출력 redaction 은 텔레메트리에 걸리지 않는다. 사용자·토큰 중 하나만 있으면 경고 뒤 텔레메트리 없이 뜨고, 토큰과 헤더는 redaction 대상이다. `gateway` 모드에는 이 배선이 없다.

- **검증 방법**: `subscription` 에서 제출된 파드 spec 에 credential-proxy 컨테이너·`ANTHROPIC_*` env·슬롯 PVC 가 없고, `CLAUDE_CODE_AUTH_MODE=subscription` 과 `claude-code-credentials`/`oauth-token` 을 가리키는 필수 secretKeyRef `CLAUDE_CODE_OAUTH_TOKEN` 이 있으며, 텔레메트리용 선택 참조(`otel-endpoint`·`otel-username`·`otel-token`)와 `SESSION_ID` 가 있음을 확인한다(`gateway` 에는 없다). 슬롯을 준 구독 세션 생성은 파드 없이 거부된다. `gateway` 에서는 AC-E6 의 모양 그대로이고 `CLAUDE_CODE_OAUTH_TOKEN` 이 없음을 확인한다. 에이전트 단위 테스트로 `subscription` 주 컨테이너가 토큰이 없거나 공백을 품거나 `ANTHROPIC_*` 가 있으면 기동을 거부하고(거부 메시지에 토큰 값이 없다), 토큰이 redaction 목록에 있음을 확인한다.

### AC-E8 완료 조건

> AC-E8: 세션 추론 수준(`reasoningEffort`) — 생성 시 고정

- **1.** 생성 요청의 선택 필드 `reasoningEffort` 는 `claude-code` 와 `codex-task`(AC-M4)만 받는다. 다른 타입에 주면 파드 생성 전 400 이다.
- **2.** `claude-code` 의 값은 `low`·`medium`·`high`·`xhigh`·`max`(CLI `--effort`) 중 하나이고, 빈 문자열·비문자열·목록 밖은 400 이다. 생략하면 세션에 저장하지 않고 CLI 기본값을 쓴다.
- **3.** 값은 생성 시 고정이다 — 세션 레코드의 `reasoningEffort` 로 조회 응답에 나오고, 동결·복원을 건너 유지되며, 바꾸려면 새 세션을 만든다.
- **4.** `GET /config` 의 각 타입 항목은 `reasoningEfforts` 배열을 내놓고(받지 않는 타입은 빈 배열), 세션 생성 화면은 그 목록이 빈 타입에서 선택지를 숨긴다.
- **5.** `claude-code` 파드는 값을 `CLAUDE_CODE_EFFORT` 로 받고 모든 실행 argv 에 `--effort <값>` 을 붙인다.

- **검증 방법**: `reasoningEffort=max` 로 만든 `claude-code` 세션의 조회 응답·파드 env·실행 argv 에 그 값이 있음을 확인한다. `shell`·`minimax-code`·`codex-manager` 에 주면 400 이고 파드가 없음을 확인한다. `GET /config` 가 타입별 목록을 내놓고, 세션 생성 화면이 그 목록이 빈 타입에서 선택지를 숨김을 확인한다.

### AC-E9 완료 조건

> AC-E9: GitHub 단명 토큰은 대화를 거치지 않고 git·gh 설정 파일로 들어간다

- **1.** K3s MCP 사이드카(AC-E6)가 토큰을 가진 파드에서 러너는 MCP 서버 `github` 를 하나 더 등록한다 — 에이전트 바이너리를 stdio 서버로 띄운 것(`/agent github-credentials-mcp --k3s-mcp-url <사이드카 MCP 주소>`)이다. 러너 argv 의 `--github-credentials-agent <경로>` 는 `--k3s-mcp-url` 과 함께일 때만 받는다. 사이드카가 토큰을 갖지 않으면 서버를 등록하지 않는다.
- **2.** 도구는 `github_credentials_install` 하나다. 인자는 K3s MCP `github_app_installation_token` 의 인자(`repositories`·`permissions`)이고 **바꾸지 않고 그대로** 넘긴다 — 무엇을 발급할지는 K3s MCP 의 판단이다.
- **3.** 서버는 루프백 사이드카로 그 도구를 부르고(K3s MCP 토큰은 사이드카에만 있다) 받은 `ghs_` 토큰을 HOME 의 git·gh 파일에 직접 쓴다.
  - `~/.git-credentials` — `https://x-access-token:<토큰>@github.com` 한 줄. 다른 호스트 줄은 두고 `github.com` 줄만 바꾼다(0600).
  - `~/.gitconfig` — `credential.https://github.com.helper = store`(`--replace-all` 이라 거듭 불러도 한 항목).
  - `~/.config/gh/hosts.yml` — `github.com` 블록만 바꾸고 다른 호스트 블록은 둔다(`user: x-access-token`, `git_protocol: https`, 0600).
  - `~/.config/gh/config.yml` — 최상위 `version` 이 없을 때만 `version: "1"` 을 더하고 나머지는 둔다. 없으면 gh 가 첫 실행에 hosts.yml 을 다계정 형식으로 옮기며 사용자 이름을 조회하는데, 설치 토큰은 그 조회를 못 해 모든 gh 명령이 실패한다.
- **4.** 도구 결과는 만료 시각·레포 선택·권한(K3s MCP 가 알려 준 그대로)과 쓴 파일 경로뿐이고 토큰을 싣지 않는다. 업스트림 오류 문장도 토큰 모양(`gh?_…`·`github_pat_…`)을 가린 뒤에만 싣고, 업스트림 오류면 아무 파일도 쓰지 않는다.
- **5.** 토큰 파일은 HOME 에 그대로 두어 동결 아카이브에 함께 실린다. 수명이 약 1시간이라 복원된 세션에서는 이미 만료돼 있고, 필요하면 도구를 다시 부른다.
- **6.** K3s MCP 의 `github_app_installation_token` 은 그대로 열려 있다 — 이 도구는 토큰을 모델에 건네지 않는 길을 더할 뿐이다.

- **검증 방법**: 사이드카가 configured 인 세션의 러너 argv 에 `--github-credentials-agent` 가 `--k3s-mcp-url` 뒤에 있고 러너가 `github` stdio 서버를 등록·허용하는지, unconfigured 면 둘 다 없는지 확인한다(에이전트·러너 단위 테스트). 가짜 K3s MCP 로 도구를 부르면 인자가 그대로 전달되고, 세 파일에 토큰이 쓰이며, 도구 결과에 토큰이 없음을 확인한다(JSON·SSE 응답 둘 다). 다른 호스트의 자격 증명·hosts 블록이 보존되고 거듭 불러도 `github.com` 항목이 하나임을, 업스트림 오류에서는 아무 파일도 쓰지 않고 오류 문장의 토큰이 가려짐을 확인한다.

### AC-E10 완료 조건

> AC-E10: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다

- **1.** 공개 API `POST /api/v1/sessions/{id}/github-credentials` 는 `claude-code`·`codex-task` 세션 하나를 지목한다. 본문은 선택이고 `repositories`(문자열 배열)·`permissions`(이름 → 수준 문자열) 두 필드만 받아 K3s MCP `github_app_installation_token` 에 그대로 넘긴다. 그 밖의 필드·`null` 은 400 이다.
- **2.** control plane 은 세션 타입을 확인한 뒤(그 밖의 타입은 파드에 닿기 전 422) write 와 같이 유휴 세션을 깨우고 동결된 세션은 복원한 다음, 세션 파드 에이전트의 `POST /github-credentials` 에 본문을 넘긴다. 에이전트는 AC-E9 의 설치를 그대로 돌린다(루프백 사이드카로 발급, git·gh 네 파일). 같은 세션에 다시 부르면 github.com 자격 증명이 바뀐다.
- **3.** 에이전트 응답과 control plane 응답은 만료 시각·레포 선택·권한·쓴 파일 경로와 세션·`path` 뿐이다 — 부른 쪽의 대화에도, control plane·K3s MCP 의 응답에도 토큰이 없다.
- **4.** 거부는 구분된다: 대상 타입 아님 422 · 인자 오류 400 · 대상 사이드카에 K3s MCP 토큰 없음 503 · K3s MCP 가 발급하지 않음 502 · 테넌트 밖의 세션 404. 어느 거부에서도 파일을 쓰지 않는다.
- **5.** 토큰을 발급받는 호출자는 대상 세션의 사이드카다 — K3s MCP 의 호출자별 상한은 부른 쪽이 아니라 대상 사이드카의 K3s 토큰에 걸린다.
- **6.** 주된 호출자는 매니저(codex-chat) 세션이다 — K3s MCP 의 `session_github_credentials_install` 로, `session_create` 로 만들고 `session_write` 로 일을 맡기는 작업 세션에 일을 맡기기 전에 자격 증명을 넣는다. AC-E9(세션 자신이 부르는 도구)와 함께 쓴다.

- **검증 방법**: 에이전트 경로가 자기 사이드카로 발급해 자기 HOME 에 쓰고 응답에 토큰이 없는지, codex-manager(404)·사이드카 토큰 없음(503)·발급 거부(502)·배열 본문(400)에서 아무것도 쓰지 않는지 확인한다(에이전트 단위 테스트). control plane 클라이언트가 상태 코드를 세션 오류로 옮기는지, 서비스가 동결된 세션을 복원한 뒤 그 파드로 보내고 다른 타입은 파드에 닿기 전에 거절하는지, API 가 테넌트 범위·422·400·503 을 지키는지 확인한다(control plane 단위 테스트). K3s MCP 쪽 도구는 `dlddu/homelab-k3s-mcp` 의 `prd-session-github-credentials-install` 이 갖는다.
