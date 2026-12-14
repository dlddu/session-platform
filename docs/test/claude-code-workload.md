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
- **검증 AC**: AC-E9

### 시나리오 17: 다른 세션이 지목해 GitHub 토큰을 설치한다 — 토큰은 대상 세션 파드 밖으로 나가지 않는다
- **사전 조건**: `claude-code` 또는 `codex-task` 세션 1개(대상). 그 세션의 사이드카에 K3s MCP 토큰이 있다. 테넌트가 설정된 환경과 그 테넌트의 토큰
- **실행 단계**: (a) 본문 없이 `POST /api/v1/sessions/{id}/github-credentials`를 부른다 → (b) `{"repositories":["repo"],"permissions":{"contents":"write"}}`로 부른다 → (c) 모르는 필드·`permissions` 값이 문자열이 아닌 본문·배열 본문으로 부른다 → (d) `codex-manager` 세션·다른 테넌트의 세션·없는 세션으로 각각 부른다 → (e) 사이드카에 K3s MCP 토큰이 없는 세션으로 부른다 → (f) K3s MCP가 토큰을 발급하지 않게 한 뒤 부른다 → (g) 동결된 세션을 복원한 뒤 같은 호출을 반복한다
- **기대 결과**: (a)(b) 200이고 응답은 대상 세션·상태 분기(`path`)·만료 시각·레포 선택·권한·쓴 파일 경로만 담고 **토큰이 없다**. 토큰은 대상 파드가 자기 사이드카로 발급해 자기 HOME에 쓴다 — 부른 쪽의 대화에도 제어면의 응답에도 토큰이 없다. (c) 400이고 아무것도 쓰지 않는다. (d) `codex-manager` 는 파드에 닿기 전에 422, 다른 테넌트·없는 세션은 404. (e) 503. (f) 502. 어느 거절에서도 아무 파일도 쓰지 않는다. (g) 복원된 파드가 그 자리에서 설치하고 같은 세션에 다시 부르면 github.com 자격 증명이 바뀐다
- **검증 AC**: AC-E10
