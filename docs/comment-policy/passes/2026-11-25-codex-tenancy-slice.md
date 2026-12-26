# 판정 패스 — codex 워크로드·멀티테넌시 축 (2026-11-25)

범위(L 표면, 18행 · **398줄 판정, 제거 118 · 유지 280**): PR #203이 세운 codex 워크로드(AC-J1~J8·
AC-M1~M4)와 멀티테넌시(AC-K1~K5) 축 중 **control-plane 13행 187줄 + data-plane cmd/agent 5행 211줄**.
모델 정의의 「판정 슬라이스」(예산 400줄)를 한 덩어리로 가져간 것이다 — 누적 398줄에서 다음 덩어리
`data-plane/cmd/agent/codex_test.go`(36줄)를 더하면 434줄이 되어 예산을 넘으므로 여기서 멈췄다.

열린 PR #213(`codex-task-web-search`)이 점유한 파일 — `data-plane/cmd/agent/codex_config.go`·
`data-plane/codex-runner/lib.mjs`·`runner.test.mjs`·`surface-check.mjs`·`surface.mjs` — 은
「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 범위 밖이다. PR #201
(`reconcile/tbm_session-platform-comment-necessity-rct_20261104-0003-minimax-k3s-proxy-slice`, 미머지)의
20파일과는 0겹이다.

판정은 필요성 시험으로 한다 — 각 주석에 「지우면 이 코드를 고치러 온 사람이 틀린 판단을 하거나 확인에 큰 비용을
치르는가」를 묻는다. 코드를 바꾸지 않았다(주석 삭제와 doc 주석 문장 축소뿐).

## 제거 — 118줄

좌표는 「이 내용을 이미 말하는 곳」이다. AC 번호는 `docs/prd/codex-workload.md`·`docs/prd/codex-task-workload.md`·
`docs/prd/multitenancy.md`·`docs/prd/agent-auth-pool.md`의 AC, 그 밖의 AC는 해당 PRD.

| 파일 | 제거 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `control-plane/cmd/control-plane/codex.go` | `codexConfig` doc, `image` 필드 doc, `offered` doc, `codexArchiveOption` doc | 8 | 타입·필드·함수 이름과 바로 아래 코드, AC-J1·AC-J4~J6 |
| `control-plane/cmd/control-plane/codex_test.go` | `TestOfferedWorkloadTypesIncludesCodexOnlyWithImageAndSlot` 머리 | 1 | 테스트 이름·단언, AC-J1·AC-N6 |
| `control-plane/cmd/control-plane/tenancy.go` | `tenancyConfig` doc | 2 | 타입·필드 이름, AC-K1·AC-K3 (**주석이 전부 사라져 원장 행 삭제**) |
| `control-plane/internal/adapter/k8s/codex.go` | `CodexSchedulerMCPURL`·`K3SMCPProxyLoopbackURL` doc, `WithCodexCredentialsSecret`·`WithCodexConfigConfigMap`·`WithCodexTaskCredentialsSecret`·`WithCodexTaskConfigConfigMap` doc | 9 | 상수·함수 이름과 시그니처, AC-J1·AC-J6·AC-M1 |
| `control-plane/internal/api/tenancy_test.go` | 테스트 머리 7건 | 11 | 각 `Test*` 이름·단언, AC-K1~AC-K4·AC-J1 (`docs/prd/multitenancy.md`) |
| `control-plane/internal/session/codex.go` | `SteerStatusApplied` doc, `Applied` doc | 2 | 상수·메서드 이름과 본문, AC-J9 |
| `control-plane/internal/tenancy/resolver.go` | `Resolver` doc, `TokenReviewResolver` doc, `NewTokenReviewResolver` doc, `StaticResolver` doc, `Resolve` doc | 7 | 타입·함수 이름과 시그니처, AC-K1·AC-K4 |
| `control-plane/internal/tenancy/tenancy.go` | `Tenant`·`Allows`·`Config`·`accountPattern`·`Tenants`·`Lookup`·`ForServiceAccount`·`Caller`·`OperatorCaller`·`Sees`·`ErrNoTenant` doc | 13 | 각 식별자 이름과 바로 아래 코드, AC-K2~AC-K4 |
| `control-plane/internal/tenancy/tenancy_test.go` | `TestParseRejects` 머리 | 1 | 테스트 이름과 표의 각 케이스, AC-J1 |
| `control-plane/test/codex_orchestrator_test.go` | 파일 머리, `TestCodexChat_RefusesWithoutSlot` 머리, `optionalConfigMapRef` doc | 6 | 테스트 이름·단언·헬퍼 본문, AC-J1·AC-J3·AC-J6·AC-N6 |
| `control-plane/test/e2e_codex_2_pod_shape_test.go` | 슬라이스 머리 | 2 | 테스트 이름과 단언, AC-N6 (**주석이 전부 사라져 원장 행 삭제**) |
| `control-plane/test/harness_tenancy_test.go` | `tenantAlpha`·`tenantBeta` 등 상수 그룹 머리 | 1 | 상수 이름과 `deploy/overlays/e2e/e2e-tenancy.yaml` |
| `data-plane/cmd/agent/codex.go` | 파일 머리 15줄, `codexSkillsDirEnv`·`codexAgentURLEnv`·`codexSessionDBServerName`·`codexSchedulerServerName`·`codexAuthFile`·`codexAuthHomeRel`·`codexReasoningEfforts` doc, `task`·`effort`·`k3sProxyURL`·`agentBinary`·`sessionDBURL`·`schedulerURL`·`refreshSidecar` 필드 doc, effort 검증 주석, `runAgentSubcommand` doc, `loopbackAgentURL` doc | 39 | 상수·필드·함수 이름과 바로 아래 코드, AC-J1~J9·AC-M1~M4·AC-N6·AC-P1 |
| `data-plane/cmd/agent/codex_skills.go` | `codexSidecar` doc, `configured`·`revision` 필드 doc, `codexSkillMatches` doc | 5 | 타입·필드·함수 이름과 본문, AC-J5·AC-J7 |
| `data-plane/cmd/agent/codex_skills_mcp.go` | `maxCodexSkillsMCPLine` doc, `client` 필드 doc, `refreshSkills` doc | 4 | 상수·필드·함수 이름과 본문, AC-J5·AC-J7 |
| `data-plane/cmd/agent/codex_skills_mcp_test.go` | 테스트 머리 2건 | 4 | 테스트 이름·단언, AC-J5·AC-J7 (**주석이 전부 사라져 원장 행 삭제**) |
| `data-plane/cmd/agent/codex_stream.go` | `discarding`·`steer` 필드 doc, `jsonString` doc | 3 | 필드·함수 이름과 본문, AC-J2·AC-J9 |

## 유지 — 280줄 (사유)

| 대상 | 줄 | 필요 사유 |
| --- | ---: | --- |
| `Keep in sync with control-plane/internal/adapter/k8s (…)` 5건 (`control-plane/internal/adapter/k8s/codex.go` 4 · `data-plane/cmd/agent/codex.go` 1) | 9 | 두 모듈이 같은 env 이름·값을 따로 선언하므로 한쪽만 바꾸면 파드가 조용히 어긋난다 — 어느 파일이 정본인지 코드만으로는 드러나지 않는다 |
| 보안 불변식 — `validateCodexConfig`·`codexProfile`·`loopbackK3SMCPProxy`·`validateCodexClientEnv`·`validateLoopbackSidecarEndpoint`·`codexCredentialEnv`·`sessionDBMCPURL`·`codexK3SMCPProxy` doc | 30 | 지우면 다른 타입의 K3s 토큰·모델·자격증명이 워크로드 파드로 새는 방향의 수정을 막는 근거가 사라진다 — 토큰 보유자가 파드 밖으로 옮겨질 위험은 코드 형태에서 드러나지 않는다 |
| 테넌시 경계 — `DefaultAudience`·`Resolve`·`Parse`·`AnyWorkloadType`·`Grants are stored normalized…` doc과 `Grants are stored normalized`·`An omitted type is still an error` 주석 | 18 | 「ambient ServiceAccount 토큰이 테넌트 자격증명으로 두 번 쓰이면 안 된다」·「비어 있는 grant는 `shell`로 접힌다」·「망가진 grant는 조용히 넓어지지 않고 기동을 멈춘다」는 세 규칙은 코드만 읽으면 반대로 읽힌다 |
| 외부 시스템의 문서화되지 않은 동작 — `codexSkillNameSeparator` 머리의 스킬 경로 규칙(`$HOME/.agents/skills/<name>/SKILL.md`, `<plugin>--<skill>`), `codexPluginSkills`·`codexSkillsFromSeed`·`fetchCodexSidecar` doc | 24 | Codex CLI가 스킬을 어디서 찾고 어떤 이름으로 부르는지, marketplace 시드가 어떤 형식인지 — 레포 안의 다른 곳이 말하지 않는다 |
| 파일·심볼 경계 규칙 — `readCodexSkillFile`·`openRoot`·`listCodexSkillFiles`·`resolveCodexSkillName`·`skillDescription`·`serveCodexSkillsMCP` doc, `maxCodexSkillsMCPLine`·`codexSkillsRefreshTimeout` doc | 27 | `os.Root`가 이미 막는 것과 이 코드가 추가로 막는 것의 경계, MCP stdio 전송 규약(프레임당 한 줄), 타임아웃 산정 근거 — 지우면 심볼릭 링크로 다른 스킬 파일을 읽는 수정의 근거가 없어진다 |
| 스킬 동기화의 소유권 — `syncCodexSkills`·`installCodexSkill`·`codexSkillChanges`·`codexSkill` doc과 마커·HOME 보관 규칙 | 20 | 「태그 없는 디렉터리는 건드리지 않는다」·「마커를 먼저 써서 동기화가 끊겨도 다음 sync가 그 디렉터리를 소유한다」는 규칙은 코드만으로는 보이지 않는다 — 손으로 넣은 스킬이 지워지는 수정의 근거가 사라진다 |
| 러너·프로젝터 계약 — `argv`·`validateState`·`ensureHome`·`codexMaxRecordBytes`·`codexMaxDetailBytes`·`oneLine`·`errorMessage`·`withSteerDesk`·`Close` doc과 `discarding`·`steer` 외의 스트림 규칙 | 32 | 「프롬프트는 `--` 뒤에 와서 플랫폼 제어 플래그를 바꿀 수 없다」·「죽은 러너가 남긴 arg0 링크는 아카이브가 거부하는 절대 링크」·「잘린 JSON 레코드는 레코드가 아니다」는 세 규칙은 지우면 실패 모드로 읽힌다 |
| 레거시 워크로드 타입 호환 — `legacyWorkloadTypeCodexChat`·`legacyWorkloadTypeCodex`·`legacyWorkloadCodexChat` doc, `WorkloadTypeCodexManager`·`WorkloadTypeCodexTask` doc, tenancy 테스트의 `sample` grant 설명 | 20 | 「구 이름이 모든 입력 경로에서 아직 받아들여진다」는 사실은 배포된 테넌트 설정과 기존 세션 레코드에서만 온다 — 지우면 이전 이름으로 쓰인 세션이 조용히 사라지는 수정의 근거가 없다 |
| 스테어·도구 표면 — `Steered`·`SteerableWorkload`·`IsCodex` doc, `codexCLI`·`codexAgentURLEnv`·`agentURL` doc, `codexSidecar`·`probeSidecar`·`refreshSidecar` 관련 유지 문장 | 15 | 「applied는 '턴이 받았다'와 '턴에 못 미쳤다'를 가른다」·「빈 `agentURL`은 갱신 도구를 아예 내지 않는다」는 구분은 반환값 이름에서 드러나지 않는다 |
| e2e 하네스 — `execInAgent` doc, `TestCodex4_ModelSeesNoShellFileOrImageTool` doc, `tenantToken`·`doAs` doc, `TestCodexChat_SlotSplitsLoginAndDatabase` doc, `headerResolver` doc, `alpha's grant` 설명, `"*" is never echoed` 주석 | 20 | 「사이드카가 있는 파드라 API 서버가 기본 컨테이너를 고르지 않는다」·「빈 토큰은 Authorization 헤더를 보내지 않아 운영자가 된다」·「와일드카드는 양쪽에 펼친 목록으로 보인다」는 하네스 규칙은 테스트 이름만으로는 복원되지 않는다 |
| 패키지 주석 — `control-plane/internal/tenancy/tenancy.go` 의 패키지 doc | 4 | 패키지 doc은 Go 관례상 유지한다 — 「토큰 없는 요청은 운영자」의 기본 규칙을 패키지 수준에서 한 문장으로 남긴다 |

## 판단이 갈린 것

- 테스트 파일의 머리 주석은 AC 번호만 남기는 한 줄을 남기지 않았다. `docs/prd/multitenancy.md`·
  `docs/prd/codex-workload.md`가 이미 말하는 내용의 사본이며, 테스트-AC 매핑은 `// 검증 AC:`·
  `// 검증 시나리오:` 지시자가 맡는다(두 지시자 모두 `DIRECTIVE` 목록에 있어 지문·판정에서 제외된다).
- `control-plane/internal/tenancy/tenancy.go` 의 패키지 doc과 `control-plane/internal/adapter/k8s/codex.go` 의
  파일 머리(코드x 런타임 구성의 개요)는 남겼다 — 둘 다 패키지·축 수준에서 무엇을 보장하는지 말하는 문장이라
  지우면 이 축이 무엇을 하는 축인지 코드에서 복원되지 않는다.
- `data-plane/cmd/agent/codex.go` 의 파일 머리 15줄은 지웠다. 파일 머리는 「이 파일이 무엇을 하는 파일인지」
  를 다시 말하는 자리이고, 그 내용은 각 함수 doc이 이미 말한다 — 반면 `control-plane/internal/adapter/k8s/codex.go`
  의 파일 머리는 「파드 안에서 토큰이 어디에 있는지」를 말해 남겼다.

## 원장 반영

- 이 패스로 주석이 전부 사라진 파일 3개의 원장 행은 지웠다(빈 범위는 등재가 아니다 — R1):
  `control-plane/cmd/control-plane/tenancy.go` · `control-plane/test/e2e_codex_2_pod_shape_test.go` ·
  `data-plane/cmd/agent/codex_skills_mcp_test.go`.
- 남은 15개 행의 판정 칸을 `완료`로 바꾸고 줄 수·지문을 판정 후 실측값으로 갱신했다.
  게이트 `scripts/check_comment_policy.py` 는 rc=0 — R1~R6 위반 0.


## 2026-12-16 증분 재판정 (최신 main 병합 후)

### 왜 다시 쟀나

이 패스가 처음 올라갔을 때의 base는 `8f371bd`였고, 그 뒤 main 은 100여 커밋을 따라갔다.
main 진행으로 이 18행의 주석이 바뀌어(가장 크게 `data-plane/cmd/agent/codex.go` 73→131줄,
`control-plane/internal/session/codex.go` 25→61줄, `control-plane/internal/adapter/k8s/codex.go` 40→54줄)
첫 판정의 줄 수·지문이 원장 값과 어긋났고, 되살아난 파일(`control-plane/test/e2e_codex_2_pod_shape_test.go`)
은 등재 행이 빠진 채(R4) 남았다. 이번 증분은 **최신 main 을 이 패스에 병합한 트리에서
다시 판정한 결과**다 — 재측정만으로 닫지 않고, main 이 새로 더한 주석마다 필요성 시험을 걸었다.

### 제거 — 6줄 (증분)

| 파일 | 제거 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `data-plane/cmd/agent/codex.go` | `codexManagerWorkDBServerName` doc, `managerWorkDBURL` doc, `otelEndpoint` doc, `codexOTelFromEnv` doc | 6 | 상수·필드·함수 이름과 바로 아래 코드, AC-N6 (env 이름은 같은 파일의 OTel env 블록이 말함) |

첫 판정의 제거 118줄은 그대로다. 합계 **제거 124줄 · 유지 685줄**.

### 유지 — 증분 사유 (main 이 새로 더한 주석)

| 묶음 | 줄 | 필요 사유 |
| --- | ---: | --- |
| 텔레메트리 자격증명 계약 (`control-plane/internal/adapter/k8s/codex.go` 11줄 · `data-plane/cmd/agent/codex.go` 11줄) | 22 | telemetry 토큰은 AC-J6 「워크로드 컨테이너에 자격증명이 없다」의 **유일한 의도된 예외**다 — 쓰기 전용이고 출력에서 재daction된다. 이 예외의 근거를 지우면 컨테이너의 자격증명을 없애는 수정이 되돌아온다. Grafana Cloud 쪽 계정·토큰 권한·delta→cumulative 같은 외부 시스템 동작과 `OTEL_RESOURCE_ATTRIBUTES`·W3C-baggage 인코딩 규칙은 레포 안의 다른 곳이 말하지 않는다 |
| 모니터 레인 격리 (`data-plane/cmd/agent/codex.go` 15줄 · `control-plane/test/codex_orchestrator_test.go` 2줄 · `control-plane/test/e2e_codex_2_pod_shape_test.go` 1줄) | 18 | 「레인 주소가 어느 대화인지를 말한다」·「monitor 가 파드 주소로 갱신을 물으면 사람의 채팅이 진행 중인지 묻는 것이 된다」는 규칙은 코드 형태에서 드러나지 않는다 — 지우면 한 레인이 다른 레인의 요청·일정에 닿는 수정이 조용히 통과한다. 테스트 쪽 두 줄은 AC-J6 예외 때문에 시크릿 하나가 허용되는 근거다 |
| Steer 영수증·레인 계약 (`control-plane/internal/session/codex.go` 36줄) | 36 | `Status`(배달이 무엇이 되었는가)와 `Target`(요청이 어디까지 갔는가)의 구분, 「영수증은 레인의 것」이라는 소유권, epoch 가 지나면 `unknown_run` 으로 떨어지는 규칙 — JSON 계약이라 코드만으로는 복원되지 않는다. `Seq` 의 0이 「확인하지 말라」는 뜻인 것도 필드 이름에서 드러나지 않는다 |
| 공개 이벤트 표면 (`data-plane/cmd/agent/codex_stream.go` 15줄) | 15 | 「_SESSION 밖의 독자가 보는 범위는 소유자의 대화가 이미 보이는 범위보다 넓지 않다」는 불변식과 「도구 실패는 이름·상태만 싣고 메시지는 싣지 않는다」는 이유(오류 본문이 호출 인자를 그대로 노출하기 때문)는 코드에서 복원되지 않는다. 게시 항목의 기본값이 「게시되지 않음」인 이유도 같은 자리에만 있다 |
| 스킬 갱신 레인 문장 (`data-plane/cmd/agent/codex_skills_mcp.go` 9줄) | 9 | 레인별로 한 줄씩 적는 이유(레인이 모델이 손댈 단위이고, 갱신하지 못한 레인이 있으면 「전부 최신」으로 읽힌다)와 시드 못 받은 레인을 사유와 함께 이름 붙이는 규칙은 출력 문장의 모양만으로는 복원되지 않는다 |
| 그 밖에 남긴 것 (`data-plane/cmd/agent/codex.go` OTel 보조 doc 16줄) | 16 | `codexOTel`·`authorization`·`errOTelIncomplete`·`otelFromEnv`·`runEnv`·`otelResourceValue`·산출기억의 단일 도그먼트 — 각각 「자격증명은 https 로만」·「Secret 과 ConfigMap 이 따로 도착하므로 텔레메트리 없이 뜨고 기동은 실패하지 않는다」·「SDK 가 값을 percent-decode 하지 않으니 구분자를 치환한다」 같은 결정이 코드 형태에 없다 |

### 원장 반영 (증분)

- `control-plane/test/e2e_codex_2_pod_shape_test.go` 는 첫 판정 뒤 주석이 0줄이 되어 행이 지워졌으나,
  main 이 이 파일에 주석을 되살려 행을 되살렸다(1줄 · `완료`).
- `control-plane/cmd/control-plane/tenancy.go` · `data-plane/cmd/agent/codex_skills_mcp_test.go` 는
  여전히 주석 0줄이라 행이 없다(빈 범위는 등재가 아니다 — R1).
- 나머지 15행은 줄 수·지문을 병합 트리 실측으로 갱신하고 판정 칸을 `완료` 로 두었다.
  게이트 `scripts/check_comment_policy.py` 는 rc=0 — R1~R6 위반 0.

## 2026-12-26 증분 재판정 (최신 main `c6c79420` 병합 후)

### 왜 다시 쟀나

이 패스의 두 번째 증분(2026-12-16)의 base 는 `f3fe10d`였고, 그 뒤 main 은 101커밋을 따라갔다
(`c6c79420`). main 진행으로 이 슬라이스의 네 파일에 새 주석이 들어와(총 41줄 —
`data-plane/cmd/agent/codex.go` 28 · `data-plane/cmd/agent/codex_stream.go` 8 ·
`control-plane/test/codex_orchestrator_test.go` 4 · `control-plane/test/e2e_codex_2_pod_shape_test.go` 1)
원장 15행의 줄 수·지문이 어긋났고, 새 주석은 필요성 시험도 · 유지 사유도 없었다. 이번 증분은
**최신 main `c6c79420` 을 이 브랜치에 `merge --no-ff` 로 얹은 트리에서 다시 판정한 결과**다 —
재측정만으로 닫지 않고, main 이 새로 더한 41줄마다 필요성 시험을 걸었다.

첫 판정 398줄(제거 118 · 유지 280) · 2026-12-16 증분 415줄(제거 6 · 유지 409) · 이번 41줄(제거 11 · 유지 30) —
**누적 854줄 판정 · 제거 135 · 유지 719**.

### 제거 — 11줄 (증분)

| 파일 | 제거 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `data-plane/cmd/agent/codex.go` | `argvWithAttachments` doc 첫 줄(선언 재진술)과 그 아래 구분 `//`, `argvWithAttachments` 안의 `--document` 반복 서술 4줄, `monitorProofEnv` const doc | 7 | 함수·상수 이름과 바로 아래 코드, AC-J5·AC-N11 |
| `data-plane/cmd/agent/codex_stream.go` | `recordTo` doc, `turnRecorder` doc | 4 | 메서드·인터페이스 이름과 시그니처, AC-N16·AC-N18 |

`argvWithAttachments` 의 첫 줄은 함수 이름과 시그니처를 그대로 옮겨 적는 재진술이었고, 그 아래 본문은 남겼다 —
본문이 첨부 경로 계약의 유일한 자리다. 반복 서술은 같은 사실(문서를 텍스트 항목으로 넘긴다)을 함수
doc과 안쪽 블록이 두 번 말하고 있어 안쪽 쪽을 지웠다 — 근거는 함수 doc에 남았다. `recordTo`·`turnRecorder`
doc 은 메서드 시그니처를 그대로 옮겨 적는 재진술이다.

### 유지 — 증분 사유 (main 이 새로 더한 주석)

| 묶음 | 줄 | 필요 사유 |
| --- | ---: | --- |
| 첨부 입력 계약 (`data-plane/cmd/agent/codex.go` 11줄) | 11 | 「첨부 경로는 이 에이전트가 만든 경로라 모델이 고르거나 바꿀 수 없다」·「`--document` 는 추출된 텍스트 경로라 러너가 `text` 입력 항목으로 만든다」·「프롬프트는 `--` 뒤의 유일한 위치라 첨부 플래그는 앞에 붙는다」는 세 규칙은 코드 형태에서 드러나지 않는다 — 지우면 첨부가 프롬프트로 들어가거나 PDF 를 못 읽는 이유를 되찾으려면 설계 문서를 다시 파야 한다 |
| 레인 식별 계약 (`data-plane/cmd/agent/codex.go` 7줄) | 7 | 「lane 필드는 텔레메트리 환경 표시뿐 아니라 K3s MCP 주소의 역할 이름으로도 쓰인다」·「이번 실행의 incarnation 이 주소에 들어가 사이드카가 이 실행과 이전 실행을 가른다」·「lane 의 CLI 설정은 한 곳에서만 나오게 한다」는 규칙은 필드 이름에서 드러나지 않는다 — 지우면 한 lane 이 두 주소로 지목되는 수정의 근거가 사라진다 |
| 모니터 레인 증명 (`data-plane/cmd/agent/codex.go` 3줄) | 3 | 「monitor lane 의 증명은 워크 DB 가 다른 loopback 호출자와 monitor 를 가른다」는 보안 계약이라 코드만 읽으면 평범한 환경변수처럼 읽힌다 — 이 근거를 지우면 증명을 다른 호출자에게도 주는 수정이 통과한다 |
| 기록 표면 공유 (`data-plane/cmd/agent/codex_stream.go` 4줄) | 4 | 「Codex 와 Claude 프로젝터가 같은 기록 구조를 물려받으니 어느 러너의 lane 이든 같은 기록을 남긴다」는 규칙은 임베딩 구조에서 드러나지 않는다 — 지우면 러너마다 기록이 갈라지는 수정의 근거가 없다 |
| 시크릿 예외 계약 (`control-plane/test/codex_orchestrator_test.go` 4줄 · `control-plane/test/e2e_codex_2_pod_shape_test.go` 1줄) | 5 | 「AC-J6 예외는 이제 둘이다 — 텔레메트리 토큰과 아무 CLI 도 읽지 않는 이름의 monitor lane 토큰」과 「monitor 의 러너·모델·effort 는 부모의 것이 아니다」는 제약이라 테스트 이름과 단언만으로는 복원되지 않는다 — 지우면 워크로드 파드에 자격증명이 들어가는 수정이 통과한다 |

### 원장 반영 (증분)

- 15행의 줄 수·지문을 **병합 트리 실측값**으로 갱신하고 판정 칸을 `완료` 로 두었다
  (합계 434줄 — control-plane 9행 163줄 · data-plane cmd/agent 6행 271줄).
- `control-plane/cmd/control-plane/tenancy.go` · `data-plane/cmd/agent/codex_skills_mcp_test.go` 는
  여전히 주석 0줄이라 행이 없다(빈 범위는 등재가 아니다 — R1).
- 게이트 `scripts/check_comment_policy.py` 는 rc=0 — R1~R6 위반 0 · `L 판정 완료 962줄 / 30행`
  · `등재 파일 L 550 / 550` (이 패스 15행 = 434줄).
