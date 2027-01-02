# 2027-01-02 · 미점유 6행(242줄) 주석 필요성 판정 — 제거 0 · 유지 242

reconciler task `rct_20261222-0001` · ToBeModel `tbm_session-platform-comment-necessity` ·
대상 레포 `dlddu/session-platform`@main `00c1bc1`(#626) 기준.

definition 「판정 슬라이스」의 400줄 예산 안에서 **6행 · 242줄**(L 4행 232줄 · E 2행 10줄)을 가져왔다.
현재 미판정 428행 가운데 **열린 형제 task 의 준비물 PR 이 그 행의 원장 판정 칸을 `완료` 로 바꾸지 않는 행이면서,
그 행 파일의 주석 줄을 고치는 열린 PR 도 없는 행**이 이 6행뿐이다. 남은 422행(364행은 열린 형제 task 가,
58행은 열린 PR 이 주석 줄을 고쳐 이미(가)/(다)로 나뉜 몫)은 이 슬라이스에서 빠진다.

## 범위

| 표면 | 원장 행 | 범위 | 줄 | 제거 | 유지 |
| --- | --- | --- | ---: | ---: | ---: |
| L | 2026-11-02 | `control-plane/internal/adapter/k8s/minimax_code.go` | 61 | 0 | 61 |
| L | 2026-12-03 | `data-plane/cmd/agent/session_work_direct_test.go` | 93 | 0 | 93 |
| L | 2026-12-15 | `data-plane/cmd/agent/session_work_session_hold.go` | 39 | 0 | 39 |
| L | 2026-11-05 | `data-plane/codex-runner/runner.test.mjs` | 39 | 0 | 39 |
| E | 2026-11-04 | `control-plane/internal/adapter/agent/client_test.go` | 8 | 0 | 8 |
| E | 2026-11-04 | `control-plane/internal/service/reaper.go` | 2 | 0 | 2 |
| | | **합계** | **242** | **0** | **242** |

**제거 0줄** — 이 6행의 주석 242줄은 전부 필요성 시험(「이 주석을 지우면, 이 코드를 고치러 온 사람이
틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」)에 예로 든 이유를 갖고 있었다.
주석 줄을 한 줄도 지우지 않았으므로 대상 파일의 줄 수·지문은 원장 등재값 그대로다.

## 유지 목록 (242줄 · 묶음 19개)

| # | 표면 · 범위 | 필요 사유 한 문장 |
| --- | --- | --- |
| 1 | L · `control-plane/internal/adapter/k8s/minimax_code.go` 파일 머리 블록 | 이 타입의 파드가 승인 게이트의 파드 모양을 그대로 따르고(CLI 컨테이너는 자격증명을 들지 않고 세션 헬퍼 파드를 통해서만 외부에 닿는다), 두 프록시가 이 타입 전용 Secret·ConfigMap 을 읽기 때문에 한 타입의 토큰이 다른 타입에 보이지 않는다는 사실은 코드 형식만으로는 드러나지 않는다 — 이 주석이 없으면 파드 모양을 단순화하려는 사람이 이 격리를 되돌린다. |
| 2 | L · 같은 파일의 환경 변수 이름 블록(`MiniMaxCodeModelEnvVar`·`MiniMaxK3SMCPProxyContainerName`·`MiniMaxK3SMCPTokenSecretKey`·`K3SMCPProxyURLEnvVar`·`PluginSeedMarketplaceDirEnvVar`) | 키 이름을 claude-code 것이 그대로 쓰는 이유·토큰을 보관하는 유일한 컨테이너가 헬퍼 파드여서 아카이브되는 컨테이너의 HOME 에 토큰이 들어가지 않는 이유·키가 없으면 프록시가 비연성으로 뜨고 세션이 K3s MCP 도구 없이 돈다는 사실·마켓플레이스 클론 위치가 read-only 루트여서 emptyDir 가 따로 필요한 이유는 이름과 타입에서 복원되지 않는다. |
| 3 | L · 같은 파일의 `WithMiniMaxCredentialsSecret`·`WithMiniMaxConfigConfigMap` | 어느 Secret·ConfigMap 을 쓰는지가 타입마다 다른 이유(플러그인별로 자격증명 저장소를 갈라 둔다)를 이 두 선택자가 말하지 않으면, 다른 타입의 자격증명을 참조하는 변경이 그대로 통과한다. |
| 4 | L · 같은 파일의 `miniMaxCodePod`·`helperProxyContainers`·`miniMaxHelperProxies`·`repointToMiniMax` | 상태 볼륨과 상태 디렉터리 변수 이름을 claude-code 것과 같게 두는 이유(데이터 플레인이 두 CLI 를 같은 one-shot 러너에서 돌리고 같은 트리를 아카이브한다)·프록시가 타입별이어야 하는 이유와 게이트에 들어온 타입에 대응이 없으면 다른 타입의 자격증명을 주지 않고 거부하는 것·자격증명 프록시의 모든 참조를 이 타입 것으로 옮기는 것은 코드의 이름이 말하지 않는다. |
| 5 | L · 같은 파일의 `k3sMCPProxy`·`helperProxyVolumes`·`helperPolicyPorts` | K3s MCP 프록시가 provider 프록시의 경화를 재사용하면서 워크로드·포트·Secret 키·세션 id·스크래치 볼륨은 다른 이유·마켓플레이스 스크래치 볼륨이 필요한 이유·네트워크 정책이 이 타입의 헬퍼 포트만 여는 이유를 함수 이름만으로는 알 수 없다 — 이 주석이 없으면 두 프록시의 차이를 경계 용도인 줄 알고 합친다. |
| 6 | L · `data-plane/cmd/agent/session_work_direct_test.go` 의 도우미 함수(`directWork`·`seedDirectTask`·`putStatusArgs`) | `directWork` 가 MCP 핸들러가 아니라 `callWork` 를 거치는 이유(도구가 스스로 내는 답과 스스로 내는 거부를 얻고, 인수 앞에서 일어나는 거부는 `laneTool` 로 가야 한다)·아직 아무도 고르기 전의 기록을 소유하는 것이 모니터 레인이라는 사실·상태 이름만 바꾸는 `task_put` 을 써서 「누가 쓸 수 있나」만 증명하고 버전을 붙여 카운터가 아니라 경계에서 실패하게 한 이유는 함수 이름에서 드러나지 않는다. |
| 7 | L · 같은 파일의 테스트 이름에 붙은 성질 서술(`TestDirectMovesOneTasksWritesAndLeavesEveryOtherAlone`·`TestDirectUnlocksSixWritesAndNoMore`·`TestOnlyOneDirectIsHeldAtATime`·`TestDirectClaimInheritsWorkAlreadyInFlight`·`TestDirectClaimReplaysRatherThanSelectingTwice`·`TestDirectSurvivesTheParentRestarting`·`TestDirectReleaseIsRecordedAndCompareAndSwapped`·`TestDirectKeepsOneTaskOffTheHandover`·`TestTheMonitorReadsWhichTaskToSkip`·`TestDirectToolsValidateTheirArguments`) | 각 테스트가 고정하는 성질이 무엇인지(단일 쓰기자·선택은 레인 승격이 아님·같은 시점에 하나만 보유·이미 나간 작업을 이어받기·대여는 되돌림이라 실패하면 기록되지 않음)는 테스트 이름만으로는 알 수 없고, 이 성질들의 합이 AC-N17 의 계약이다 — 이름만 남으면 무엇을 보장하는 테스트인지 복원하는 비용이 든다. |
| 8 | L · 같은 파일의 테스트 본문 단계 주석 | 각 단계 주석은 바로 다음 단언이 **어느 레인(모니터·부모)의 어느 쪽**을 고정하는지(쓰는지·거부하는지·소유가 옮겨간 것인지)를 밝힌다 — 단언문과 실패 메시지는 그 방향을 조각으로만 말하고, 두 레인의 경계가 이 파일 전체의 존재 이유(AC-N17)라 그 방향을 잃으면 테스트가 무엇을 보장하는지 읽는 사람이 단언을 하나씩 다시 맞춰야 한다. |
| 9 | L · `data-plane/cmd/agent/session_work_session_hold.go` 파일 머리 블록 | 이 표가 보존하는 것이 **공식 영수증이 아닌 관계**라는 사실과, 보존 마크·이전 커서 쌍·종료 태스크의 관계가 각각 무엇을 말하지 **않는**지(보존 표식은 남겨 두라는 메모이고 이전 커서는 커서가 어디까지 갔는지이며 종료 태스크의 관계는 결과가 수집됐는지와 무관하다)는 스키마와 필드 이름에서 드러나지 않는다 — 이 주석이 없으면 이 행을 수집 증거로 읽는 사람이 생긴다. |
| 10 | L · 같은 파일의 `workSessionHold`·`Accounted` | `Retained`·`HadCursor` 를 판정으로 접지 않고 보존 마크·커서 마크로 보고해야 하는 이유(호출자가 「보존으로 표시됐다」와 「커서가 여기까지 왔다」를 각각 말할 수 있어야 하고 어느 쪽도 「결과가 수집됐다」로 바뀌면 안 된다)와, `Accounted` 를 항상 false 로 써 두는 이유(행의 존재가 반대 방향의 증거로 오독되지 않게)가 코드만으로는 드러나지 않는다. |
| 11 | L · 같은 파일의 `readSessionHolds`·`carrySessionHolds` | 공식 기록(태스크의 own session_id 나 턴의 dispatch 대상)이 이미 말하는 관계는 공식 쪽에서 읽고, 여기로는 **보존 목록이 말한 것만**(어느 태스크·어느 세션·어느 상태·보존 마크나 커서 쌍이 있었는지) 옮긴다는 사실 — 무엇이 옮겨져 오고 무엇이 빠지는지는 함수 이름이 말하지 않는다. |
| 12 | L · 같은 파일의 `workSessionHoldAccountedSQL` | 보존된 행이 방해가 아니게 되는 구조가 「행을 계정에 쓰는 것」뿐이며, 그 과정에서 아무것도 증거로 승격되지 않는다는 사실(같은 제약 검사 모양을 쓰되 판정은 그대로다)이 쿼리문만으로는 드러나지 않는다 — 없으면 이 SQL 이 증거를 세우기도 한다고 읽는다. |
| 13 | L · `data-plane/codex-runner/runner.test.mjs` 의 역할 세션 계약 | 역할 세션의 역할이 스레드에 **개발자 지침으로** 닿는다는 사실과 그것이 시작과 재개 **양쪽**에서 성립한다는 것은 코드가 아니라 코덱스 쪽 계약이라 이 리포의 코드에서 복원되지 않는다 — 이 주석이 없으면 역할 지침이 시작에만 적용된다고 가정한다. |
| 14 | L · 같은 파일의 첨부 인자 규칙 주석 | 빈 첨부(문서 텍스트가 비면 항목이 아니라 통째로 무시)·누락 파일(알림과 함께 버림)·플래그처럼 보이는 경로(그래도 값으로 취급)·`detail` 을 비워 두는 이유(코덱스 자신의 기본값을 쓰게 한다)는 인자 조립 코드가 흩어져 있어 한곳에 모이지 않는다 — 주석이 없으면 첨부 인자를 정리하는 사람이 이 규칙들을 임의로 통일한다. |
| 15 | L · 같은 파일의 steer 입력 형식 주석 | 첨부가 붙은 메시지는 steer 에 닿기 전에 422 로 거부되므로(호출자가 메시지 전체를 큐에 넣는다) steer 입력은 텍스트 모양이어야 하고 이미지 항목을 만들면 안 된다는 사실은 코드가 두 곳에 흩어져 있다 — 이 주석이 없으면 steer 가 이미지 항목을 받아들인다. |
| 16 | L · 같은 파일의 fake codex 하네스·chat config 주석 | 가짜 코덱스가 `login status`·`login --device-auth` 에 답하고 app-server 로서 `$CODEX_HOME/scenario.json` 의 JSON-RPC 시나리오를 재생하며 argv·환경·보낸 메시지를 기록하는 방식(턴/시작마다 한 스텝 목록, 턴/중단 뒤 이어지는 스텝 포함)과, chat config 는 shell 이 없어야 한다(모델에 보인다)는 사실은 하네스 파일 여러 개와 스크립트에 흩어져 있다 — 모르면 시나리오를 고치는 사람이 규약을 되짚어야 한다. |
| 17 | L · 같은 파일의 이벤트 처리·steer 계약 주석 | `coalesce` 가 알림 선처리를 결정적으로 만드는 이유(응답 뒤에 온 알림을 드물게 먼저 처리하던 경합을 없앤다)·스폰된 에이전트 알림이 오는 경로(스폰한 스레드의 `spawnAgent` 항목과 에이전트 자신의 이벤트뿐이고 `thread/started` 는 없다)·`turn/started` 없이 끝난 턴의 알림이 같은 읽기에서 먼저 처리되면 러너가 영원히 기다리던 사실(약 30% 재현)이 코드에 없어, 코덱스 쪽 이벤트를 가정해 고치는 사람이 반복되는 멈춤을 재현하지 못한다. |
| 18 | E · `control-plane/internal/adapter/agent/client_test.go` 의 스텁 필드 줄 끝 주석 | 각 필드가 어떤 응답을 돌려주는지(`/checkpoint` 가 준 아카이브·`/restore` 가 받는 아카이브·`/scheduler` 의 빈 응답은 503) 그리고 non-200 이 **어떤 오류 경로를 강제하기 위한 값**인지는 필드 이름과 타입만으로는 복원되지 않는다 — 이 주석이 없으면 스텁을 고친 사람이 200 으로 되돌려 오류 경로가 안 걸리는 테스트를 만든다. |
| 19 | E · `control-plane/internal/service/reaper.go` 의 줄 끝 주석 | 동결된 세션의 실패 카운터를 지우는 이유(이전에 실패한 것은 정리됐다)·반복을 계속하는 경계가 유휴 예산 안이라는 사실은 코드의 `continue` 와 `delete` 만으로는 복원되지 않는다 — 이 주석이 없으면 재시도 종료 조건을 고치는 사람이 두 동작의 목적을 서로 바꿔 놓는다. |

## 제거 목록

없음 — 242줄 전부 유지다. 제거 사유가 적힐 줄이 없다.

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 주석 줄은 한 줄도 지우지 않았다 — 대상 6파일의 주석 줄 수와 지문은 원장 등재값 그대로이고, 바뀐 것은 원장 6행의 판정 칸과 결과 요약·`passes/` 링크, 그리고 이 패스 파일이다.
