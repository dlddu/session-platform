# 2027-01-02 미점유 풀 400줄 주석 필요성 판정 (rct_20261202-0002)

- 대상: `dlddu/session-platform`@main `42acfe9`(#443) 위에 merge 커밋 `fb5f19c`로 얹은 트리
- 범위: 원장 L 표 **26행 + E 표 1행** / 주석 **400줄** (제거 80줄 · 유지 320줄)
- 원장 행이 0줄이 된 **8행**은 등재에서 빠졌다(L 7행 · E 1행)
- 판정 기준: definition 「필요성 시험」 — *"이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?"*

이번 슬라이스는 definition 「판정 슬라이스」가 정한 400줄 예산을 **빈틈없이 채웠다**. 원장 행을 파일 공유로 묶은 덩어리 단위로, **열린 PR이 그 행의 파일의 주석 줄을 실제로 고치는 행**(즉 다른 주체가 이미 맡은 행)을 뺀 뒤의 미점유 덩어리를 원장 순서대로 가져왔다.

## 제거 목록 (80줄)

좌표는 심볼 이름으로 가리킨다(줄 번호 좌표 금지 · R6).

| 파일 | 자리(유형) | 지운 주석 | 이미 말하는 곳 |
| --- | --- | --- | --- |
| `control-plane/cmd/control-plane/codex_task_test.go` | 테스트 머리 doc 주석 | `AC-E7: a subscription offers its own picker…` · `AC-M1, AC-N1: a pooled type is offered only with a slot…` | `docs/prd/` 의 해당 AC 조항과 테스트 이름 |
| `control-plane/cmd/control-plane/minimax_code_test.go` | 테스트 머리 doc 주석 | `AC-G3: the two agent types must not be configured onto one Secret or one ConfigMap.` | 같은 테스트의 단언 두 개 |
| `control-plane/cmd/control-plane/tenancy.go` | `tenancyConfig` doc 주석 | `tenancyConfig is docs/prd/multitenancy.md's deployment input…` | `docs/prd/multitenancy.md` 와 구조체 필드 이름 |
| `control-plane/internal/adapter/agent/github_credentials_test.go` | 테스트 머리 doc 주석 | `AC-E10: the client sends the K3s MCP arguments…` | `docs/prd/` 의 AC-E10 과 테스트 이름 |
| `control-plane/internal/adapter/k8s/memory_tier.go` | 구분선 | 빈 `//` 한 줄 | 앞뒤 두 묶음이 이미 문단으로 갈라져 있다 |
| `control-plane/internal/api/minimax_code_test.go` | 테스트 머리 doc 주석 | `AC-G1: the create wire contract accepts minimax-code…` | `docs/prd/` 의 AC-G1 과 테스트 이름 |
| `control-plane/internal/api/plugin_refresh_test.go` | 테스트 머리 doc 주석 | `AC-J7: POST /sessions/{id}/plugins/refresh is a codex session's own…` | `docs/prd/` 의 AC-J7 과 테스트 이름 |
| `control-plane/internal/api/plugins_test.go` | 테스트 머리 doc 주석 2건 | `AC-L1: the create wire contract takes an optional plugin list…` · `AC-L1: the config catalog tells clients which types take a plugin list.` | `docs/prd/` 의 AC-L1 과 테스트 이름 |
| `control-plane/internal/api/reasoning_effort_test.go` | 테스트 머리 doc 주석 | `AC-E8: the reasoning effort's wire contract — echoed and copied to the pod…` | `docs/prd/` 의 AC-E8 과 테스트 이름 |
| `control-plane/internal/session/memory.go` | doc 주석 2건 | `ValidMemoryMultiplier reports whether m is one of MemoryMultipliers.` · `Fold sets *multiplier to 2 when it is unset and the legacy flag is true.` | 함수 시그니처와 본문 |
| `control-plane/internal/session/minimax_code_test.go` | 테스트 머리 doc 주석 | `AC-G1: minimax-code is a valid type with the agent model contract of AC-E6.` | `docs/prd/` 의 AC-G1 과 테스트 이름 |
| `control-plane/internal/session/plugins_test.go` | 테스트 머리 doc 주석 | `AC-L1: an omitted plugin list keeps the type default…` | `docs/prd/` 의 AC-L1 과 테스트 이름 |
| `control-plane/internal/session/workload_catalog_test.go` | 테스트 안 doc 주석 | `The alias is a name, not a type: it stays out of the offered catalog…` | 같은 테스트 앞의 `codex-chat` 별칭 설명 |
| `control-plane/test/auto_archive_orchestrator_test.go` | 테스트 머리 doc 주석 2건 | `AC-B5: a pod of a covered type is told its one upload destination…` · `A type the option does not cover keeps the plain pod.` | `docs/prd/` 의 AC-B5 과 테스트 이름 |
| `control-plane/test/e2e_auth_pool_9_lane_pair_test.go` | 구분선 16줄 · 테스트 머리 doc 7줄 | `// ---- …` 구획 표식 11줄 · 빈 `//` 5줄 · `The pod-side facts of AC-N11…` · `lanePairPod is the session's one pod…` · `execOut runs a command in the workload container…` · `TestAuthPool9_ParentHandsTheRequestToTheMonitorAndKeepsTalking is the design's point on a real pod…` | 테스트 함수 이름과 본문, 남은 산문 묶음이 이미 이유를 말한다 |
| `control-plane/test/e2e_codex_task_4_effort_test.go` | doc 주석 2건 | `configEfforts is the reasoningEfforts list /config offers for a type.` · `assertNoSessionNamed checks a refused create left no session…` | 함수 시그니처와 본문 |
| `control-plane/test/shared_volume_test.go` | 파일 머리 doc 3줄 | `AC-F5's shared volume, asserted against the deployed SUT.` · 빈 `//` 2줄 | 남은 파일 머리 산문이 파일의 목적을 말한다 |
| `data-plane/cmd/agent/codex_skills_mcp_test.go` | 테스트 머리 doc 주석 | `AC-J5: the stdio handshake codex performs, then both tools.` | `docs/prd/` 의 AC-J5 과 테스트 이름 |
| `data-plane/cmd/agent/codex_steer.go` | doc 주석 6건 | `steerPath is the control plane's route on the pod IP.` · `steerOutcome is what one steered message did.` · `open hands the desk the running turn's runner stdin.` · `steer hands text to the running turn and waits for the runner's verdict.` · `steerReply is the runner's stdout line for one steered message.` · `routeSteerReply hands one runner reply line to the desk that waits for it.` | 함수 시그니처와 필드 이름 |
| `data-plane/cmd/agent/codex_task_test.go` | 테스트 머리 doc 주석 | `AC-M1: codex-task's config opens the sandbox and keeps the shell…` | `docs/prd/` 의 AC-M1 과 테스트 이름 |
| `data-plane/cmd/agent/minimax_code_test.go` | 테스트 안 doc 주석 | `The healthz body names the workload the pod actually runs.` | 같은 테스트의 단언 |
| E 표 · `control-plane/internal/adapter/checkpointstore/store.go` | 줄 끝 주석 3건 | `target S3 bucket (required)` · `AWS region (required)` · `STS role session name (default defaultSessionName)` | 필드 이름, `defaultSessionName` 상수 |
| E 표 · `control-plane/internal/adapter/k8s/client_orchestrator.go` | 줄 끝 주석 2건 | `platform Secret referenced by claude-code pods` · `its non-credential counterpart` | 필드 이름과 옆 필드의 `ConfigMap` |
| E 표 · `control-plane/internal/adapter/k8s/orchestrator.go` | 줄 끝 주석 4건 | `sessionID -> …` 네 줄 | 필드 이름과 타입 |

## 유지 목록 (320줄) — 묶음마다 필요 사유 한 문장

| 원장 행 (표면) | 유지 줄 | 묶음 | 필요 사유 |
| --- | ---: | --- | --- |
| `control-plane/cmd/control-plane/minimax_code_test.go` (L) | 2 | 아카이브 게이트 | 이미지가 없는 타입에 게이트를 켜면 조용히 죽는 게이트가 아니라 기동 실패가 나야 하는 이유를 말하지 않으면 이 단언이 왜 두 결과를 구분하는지 읽을 사람이 모른다. |
| `control-plane/internal/adapter/agent/work_error_test.go` (L) | 4 | 거절 분류 | `task_closed` 와 `not_in_review` 가 둘 다 충돌로 보고되는 이유(작업 자체는 그대로다)는 오류 코드만 봐서는 알 수 없다. |
| `control-plane/internal/adapter/archive/agent_checkpointer_test.go` (L) | 4 | 아카이브 소유 | 세션의 아카이브 키 하나를 덮어쓰며 세대까지 기록하는 이유와, 다른 작성자가 덮어썼어도 그 세션의 것이므로 복구를 진행하는 이유를 말하지 않으면 단언이 이상해 보인다. |
| `control-plane/internal/adapter/k8s/memory_tier.go` (L) | 22 | 메모리 등급 | 단위·여유 계수·버림 계산·정수 오버플로 경계와 `WithHighMemoryPlacement` 이 클러스터 배치 문제로 남는 이유(어느 노드가 큰 요청을 담는지는 클러스터가 말하는 것)는 코드의 수식만으로 드러나지 않는다. |
| `control-plane/internal/api/github_credentials_test.go` (L) | 4 | 토큰 발급 | 스텁 에이전트에는 K3s MCP 사이드카가 없어 토큰을 못 낸다는 사실을 몰라도 테스트는 통과하지만, 그 사실이 무엇을 뜻하는지 읽는 사람은 모른다. |
| `control-plane/internal/api/plugin_refresh_test.go` (L) | 1 | 운영자 범위 | 운영자가 모든 테넌트의 세션을 보고 새로 고칠 수 있다는 것은 테스트 이름만으로는 알 수 없는 권한 범위다. |
| `control-plane/internal/api/plugins_test.go` (L) | 2 | 플러그인 선택 불변 | 선택이 모델처럼 불변이라는 것과 스냅샷이 기본값이 아니라 고른 값을 그대로 쓴다는 것은 코드 형태로는 드러나지 않는다. |
| `control-plane/internal/api/reasoning_effort_test.go` (L) | 3 | 추론 강도 | 구형 타입 이름을 create 가 거절하는 이유(호출부가 이미 codex-manager 로 옮겨 갔다)와 풀이 꽉 찬 풀이가 와이어에는 오류 분류만 오르는지는 문서에서 확인해야 한다. |
| `control-plane/internal/helperauth/helperauth_test.go` (L) | 1 | 토큰 리뷰 | 가짜가 토큰별 테이블에서 TokenReview 를 답한다는 사실이 없으면 이 테스트가 무엇을 흉내 내는지 알 수 없다. |
| `control-plane/internal/service/auth_pool_test.go` (L) | 8 | 슬롯 규칙 | 슬롯을 파드가 있는 동안만 잡는다는 규칙, 풀이 꽉 찼을 때 동결이 풀리지 않는다는 사실, 슬롯을 돌려주는 조건, 대여가 사라진 세션의 회수, 풀이 없는 타입이 슬롯을 안 잡는다는 것, 목록 밖 강도가 파드까지 못 간다는 것, 구 레코드가 codex-manager 로 읽힌다는 것 — 어느 하나가 규칙 그 자체다. |
| `control-plane/internal/service/plugin_refresh_test.go` (L) | 3 | 새로 고침 | 새로 고침이 쓰기와 같이 세션을 활성으로 되돌리고 그 전에 동결을 푸는 순서가 코드만으로는 드러나지 않는다. |
| `control-plane/internal/session/memory.go` (L) | 12 | 메모리 등급 | 기본 등급이 2인 이유(장시간 세션이 1Gi 에 걸렸고 상위 등급이 스팟 노드를 피한다)와 구 이중 메모리 플래그가 읽기 전용이라는 사실, 없으면 1 로 본다는 규칙이 남아야 코드 밖에서 모른다. |
| `control-plane/internal/session/minimax_code_test.go` (L) | 2 | 프롬프트 경계 | 셸만 원시 stdin 을 받고 나머지 에이전트 워크로드는 제어 평면 프롬프트 경계를 받는다는 구분은 코드만으로 드러나지 않는다. |
| `control-plane/internal/session/workload_catalog_test.go` (L) | 5 | 타입 별칭 | 저장 레코드는 예전 이름(`codex`)을 남겨도 되지만 요청은 안 된다는 비대칭, `codex-chat` 별칭이 어디까지 받아들여지는지, 계약이 정규화된 타입을 따른다는 사실이 남아야 배포된 테넌트 설정과 읽는 사람이 맞춘다. |
| `control-plane/test/auto_archive_orchestrator_test.go` (L) | 2 | 게이트된 중계 | 게이트된 세션의 헬퍼가 워크로드 파드의 업로드를 중계하고 종료를 붙잡는다는 사실이 코드로 드러나지 않는다. |
| `control-plane/test/e2e_auth_pool_9_lane_pair_test.go` (L) | 84 | 실제 파드 검증 | 이 파일이 있는 이유(단위 테스트가 사지 못하는 배포 단계의 절)·요청이 그대로 다른 레인에 닿는지·두 레인이 동시에 도는지·재시도가 두 번째 턴이 아닌지·선택이 없는 파드가 기본이라는 사실이 모두 실측으로만 살 수 있는 knowledge다. |
| `control-plane/test/shared_volume_test.go` (L) | 38 | 공유 볼륨 | 이 파일이 `e2e_*_test.go` 이름이 아닌 이유(선언 게이트의 1:1 매핑을 이 변경이 소유하지 않는다)와 실제 클러스터에서만 산지 되는 주장(클래스가 노드마다 붙으면 모든 스펙 단언이 통과하고 여기서만 깨진다)을 잃지 않게 한다. |
| `data-plane/cmd/agent/auth_slot_test.go` (L) | 15 | 슬롯 수명 | 슬롯이 턴 전 권위이고 턴 뒤에는 HOME 이며, 실패한 pull 을 로그아웃으로 읽어 슬롯을 지우면 안 된다는 사실, HOME 파일이 JSON 이 아니면 슬롯을 덮지 않는다는 규칙이 남아 있어야 재발을 막는다. |
| `data-plane/cmd/agent/codex_skills_mcp_test.go` (L) | 3 | 스킬 갱신 | 갱신 도구가 답을 만들 때 MCP 자체를 실패시키지 않는다는 것이 코드만으로는 드러나지 않는다. |
| `data-plane/cmd/agent/codex_steer.go` (L) | 63 | 중간 전달 | 이 파일 전체가 설명하는 것 — 흐름(제어 평면 → 러너 stdin → app server steer → stdout 되돌림)과 타깃 없는 메시지의 0 수신, 배수 잠금의 이유(파이프 인터리빙), os/exec 이 stdin 복사로 붙잡혀 Run 이 못 끝나는 함정, 재전송이 두 번째 턴을 만들지 않는 이유 — 어느 하나를 잃으면 코드가 왜 이렇게 생겼는지 알 수 없다. |
| `data-plane/cmd/agent/k3s_mcp_proxy_test.go` (L) | 5 | 프록시 계약 | 선택 키가 없을 때 사이드카가 구성되지 않았다고 말하고 기동은 성공해야 하며(플러그인을 건너뛰는 이유), 세션 이름은 워크로드가 아니라 프록시가 붙여야 하고 안 붙으면 헤더를 아예 보내지 않는다는 규칙이 남아야 한다. |
| `data-plane/cmd/agent/minimax_code_test.go` (L) | 23 | mcode 계약 | 프롬프트가 플래그처럼 보여도 프롬프트로 남는 것, 관리 설정이 보관 트리 밖·비공개이고 루프백 프록시를 가리키는 것, effort 를 못 받는 모델을 거절하는 것, 응답 상한, 보조 메시지 텍스트만 세션 출력에 나가는 것, 아카이브 왕복이 설정 재생성을 포함하는 것 — 각 규칙이 성립하지 않으면 다른 방식으로 깨진다. |
| `data-plane/cmd/agent/minimax_mcp_registration_test.go` (L) | 5 | 등록 파일 | 사용자 서버와 다른 키가 살아남고 이전 파드가 남긴 표식이 지워지며 플랫폼 이름이 우선한다는 규칙이 파일이 어떻게 쓰이는지 알려 준다. |
| `data-plane/cmd/agent/session_mcp_argkeys_test.go` (L) | 1 | 로그 위장 | 도구 호출 로그에 인자 이름만 남고 값이 남지 않는다는 사실은 코드만으로는 알 수 없다. |
| E 표 · `control-plane/internal/adapter/checkpointstore/store.go` | 3 | S3 설정 | 빈 RoleARN 이 인스턴스 프로파일·IRSA·정적 키의 앰비언트 자격을 쓴다는 사실과 그중 정적 키가 S3 호환 e2e 백엔드의 인증 방식이라는 점, 키 접두사·엔드포인트 기본값이 왜 기본값인지가 남아야 한다. |
| E 표 · `control-plane/internal/adapter/k8s/client_orchestrator.go` | 4 | 헬퍼 주소 | PocketAide 기본 주소와 저장소 접근·drop 도구가 쓰는 클러스터 내부 주소가 무엇인지, 셸 오버라이드 값이 비면 기본값이라는 사실이 남아야 한다. |
| E 표 · `control-plane/test/e2e_f4_helper_pod_test.go` | 1 | 파드 구분 | 같은 파일이 헬퍼 파드와 워크로드 파드를 함께 다루므로 어느 쪽을 부르는지 한 줄로 알 수 있어야 한다. |
