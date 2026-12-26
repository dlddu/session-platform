# 2026-12-23 · free-slice (미점유 4행 74줄)

> `dlddu/session-platform`@main `36dd90e`(#550) 기준 **L 1행 61줄 + E 3행 13줄 = 4행 74줄**의 주석 필요성 판정 기록이다.
> 판정 대상 74줄 → **제거 0줄 · 유지 74줄**.
>
> 이 슬라이스가 고른 기준은 하나다 — **열린 PR 중 그 행의 파일의 주석을 실제로 고치는 PR이 하나도 없는 행**만 가져간다.
>definition의 「판정 슬라이스」 규칙이 좁히는 사유로 든 「파일이 겹치는 열린 PR」 을 주석 내용까지 대조해 좁힌 결과다
> (파일명 겹침만 보면 이 4행도 겹쳐 보이지만, 겹치는 PR은 그 파일의 주석 줄을 한 줄도 바꾸지 않는다 —
> 즉 이번 판정이 그 PR에 밀리지 않는다).
>
> 같은 사유를 공유하는 묶음마다 사유 한 문장을 적는다. 제거 목록은 없다 — 판정한 주석 전부(74줄)가
> 「지우면 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가」
> 에 예로 든 하나의 이유를 갖고 있었다.

## 제거 목록 (0줄)

없다.

## 유지 목록 (74줄)

| 범위 | 필요 사유 한 문장 |
|---|---|
| `control-plane/internal/adapter/k8s/minimax_code.go` 파일 머리의 「MiniMax Code runtime configuration (AC-G3, AC-G6)…」 | 이 타입의 파드가 승인 게이트의 파드 모양을 그대로 따르는 이유와, 두 프록시가 **이 타입 전용** Secret·ConfigMap 을 읽어 한 배포가 Anthropic 토큰과 MiniMax 구독 키를 나란히 둘 수 있는 이유 — 어느 타입의 자격증명이 다른 타입에 새는지를 여기서만 알 수 있다 |
| 같은 파일의 `MiniMaxCodeModelEnvVar` 설명 | 세션의 모델이 어디서 오고(세션 값 → ConfigMap 의 선택적 `model` 키) Secret·ConfigMap 키 이름이 **claude-code 의 이름을 그대로 쓴다**는 사실 — 키 이름을 바꿔 배포한 사람은 어느 타입의 키를 바꿨는지 모른다 |
| 같은 파일의 `MiniMaxK3SMCPProxyContainerName` 설명 | K3s MCP 토큰의 유일한 보유자가 헬퍼 파드 컨테이너라는 사실과, 그 토큰이 **아카이브되는 파드의 HOME 에 들어가지 않는다**는 이유 — 토큰이 노출되면 어디를 봐야 하는지가 달라진다 |
| 같은 파일의 `MiniMaxK3SMCPTokenSecretKey` 설명 | 이 키가 **선택**이라는 사실(없으면 프록시가 설정되지 않은 채 뜨고 세션은 K3s MCP 도구 없이 돈다) — 키가 반드시 있어야 한다고 믿는 사람은 「도구가 안 보인다」를 설정 실패로 오독한다 |
| 같은 파일의 `K3SMCPProxyURLEnvVar` 설명 | 워크로드 에이전트가 자기 K3s MCP 프록시를 찾는 방법 — 이 환경변수의 이름을 모르면 프록시 주소가 어디서 오는지 추적할 수 없다 |
| 같은 파일의 「Keep in sync with data-plane/cmd/agent (…)」 3곳 | 상수·값의 쌍둥이가 **다른 저장소**에 있다는 포인터 — 한쪽만 고치면 프로비저닝과 런타임이 서로 다른 값을 쓰게 된다 |
| 같은 파일의 `PluginSeedMarketplaceDirEnvVar` 설명 | 마켓플레이스 클론이 **자기 emptyDir** 를 얻어야 하는 이유(헬퍼 파드의 루트 파일시스템이 읽기 전용) — 읽기 전용 경로에 클론하려 하면 이 배포만 마켓플레이스 없이 뜬다 |
| 같은 파일의 `WithMiniMaxCredentialsSecret`·`WithMiniMaxConfigConfigMap` 설명 | 이 타입의 파드가 어느 **플랫폼 관리** Secret·ConfigMap 에서 키를 꺼내는지(사용자 제공이 아니다) — 누가 소유한 자격증명인지가 여기서만 말한다 |
| 같은 파일의 `miniMaxCodePod` 설명 | 상태 볼륨·상태 디렉터리 변수를 **claude-code 것을 그대로 쓰는** 이유(두 CLI 가 같은 원샷 러너에서 돌고 같은 트리를 아카이브한다)와 helperPod 인자가 무엇을 뜻하는지 — 볼륨을 따로 잡으면 두 CLI 의 아카이브 결과가 갈라진다 |
| 같은 파일의 `helperProxyContainers` 설명 | 프록시가 **타입마다** 다른 이유(각 게이트 타입이 자기 자격증명을 갖는다)와, 게이트에 들어온 타입에 대응이 없으면 **거부**되는 이유(다른 타입의 자격증명을 받는 대신) — 대응 케이스를 늘리는 사람은 그 부담을 모른다 |
| 같은 파일의 `miniMaxHelperProxies` 설명 | 이 타입의 프록시 구성이 무엇인지 — 헬퍼 파드 구성의 기준이 타입마다 달라, 여기 없으면 다른 타입의 프록시를 복사해 붙인다 |
| 같은 파일의 `repointToMiniMax` 설명 | 자격증명 프록시의 Secret·ConfigMap 참조를 claude-code 짝에서 이 타입으로 **전부** 옮긴다는 사실(AC-G3) — 하나라도 남으면 옛 타입의 키가 이 타입의 파드에서도 읽힌다 |
| 같은 파일의 `k3sMCPProxy` 설명 | K3s MCP 앞 컨테이너가 프록시의 경화·배치·탐침을 **재사용**하고 무엇이 다른지(워크로드·포트·읽는 Secret 키·업스트림 호출의 세션 id·마켓플레이스 클론용 스크래치 볼륨) — 다른 부분까지 같다고 믿으면 보안을 약하게 복사한다 |
| 같은 파일의 「plugins is the session's own selection (AC-L1); nil leaves the seeder on its built-in default.」 | 플러그인 시드가 세션의 선택을 받는지와 **nil 이 기본값을 그대로 둔다**는 계약 — nil 을 빈 목록으로 읽으면 세션의 플러그인 선택이 조용히 지워진다 |
| 같은 파일의 `helperProxyVolumes` 설명 | 헬퍼 파드 볼륨 목록이 **프록시 컨테이너가 필요로 하는 것**이라는 사실(마켓플레이스 클론용 스크래치 공간은 그 타입만) — 볼륨을 빼면 클론이 실패한다 |
| 같은 파일의 `helperPolicyPorts` 설명 | K3s MCP 프록시 포트를 **그 프록시를 돌리는 타입에만** 허용하는 이유 — 게이트 타입마다 경계가 정확히 두 포트로 유지된다 |
| `control-plane/internal/adapter/agent/client_test.go` 의 가짜 서버 필드 옆 주석 8줄 | 이 스텁이 **어떤 응답을 돌려주는지**와 상태값이 200 이 아닌 이유(해당 어댑터 경로를 강제로 통과시키기 위함)를 적는 유일한 자리 — 필드 이름과 타입만으로는 그 역할이 복원되지 않는다 |
| `control-plane/internal/adapter/checkpointstore/store_test.go` 의 「missing region」·「missing region」·「missing bucket」 3줄 | 각 경우가 **어느 결함을 겨냥하는지** — 라벨이 없으면 거의 같은 세 경우가 왜 함께 있는지 보이지 않는다 |
| `control-plane/internal/service/reaper.go` 의 「frozen: whatever failed before is settled」 | 동결된 세션의 실패 카운터를 **지우는** 이유(이전에 실패한 것은 이미 정리됐다) — 지우지 않으면 동결된 세션이 회수 대상에 계속 걸린다 |
| 같은 파일의 「still within the idle budget (e.g. the 59-minute boundary)」 | 반복을 **계속하는** 경계가 유휴 예산 안이라는 사실(59분 경계 예) — 경계값을 바꾸는 사람은 어디서 멈추는지 모른다 |
