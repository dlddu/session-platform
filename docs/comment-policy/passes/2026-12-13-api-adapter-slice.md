# 2026-12-13 판정 패스 — API·어댑터 축 주석 필요성 판정 (rct_20261206-0001)

원장 L 표의 두 덩어리 — **API·저장 계약 축 7개 파일 205줄** 과 **어댑터·아카이브 축 6개 파일 169줄** — 를
필요성 시험으로 판정했다. **제거 17 · 유지 357**. 코드 동작은 한 줄도 바꾸지 않았다.

두 덩어리 모두 열린 PR 이 손대지 않는 파일로만 골랐다(열린 PR 94건의 변경 파일과 대조해 실측).
원장 두 행(9개 파일 211줄 · 11개 파일 426줄)은 이 판정 파일과 남은 파일이 섞여 있어
**파일 집합 기준으로 두 행으로 나누었다** — 원장 형식의 범위 불변식(행 사이 파일 집합은 서로소,
합집합 = 실측 파일 집합)을 그대로 지킨 분할이다.

## 판정 절차

필요성 시험은 하나다 — *"이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에
필요한 사실을 확인하는 데 상당한 비용을 치르는가?"* 예라면 그 결과를 적은 한 문장이 유지 사유다.
**사유를 한 문장으로 댈 수 없으면 지운다** — 애매함은 보존의 근거가 아니다.
판정은 주석 줄마다 다시 떼어 「지워서 잃는 것이 무엇인가」를 한 문장으로 적어 앞에서 뒤집었다.

유지 판단의 축은 네 가지였다 — ① 코드가 말하지 않는 계약(생략과 명시 null 의 구별, lane 별 커서 범위)
② 지금의 코드와 어긋나거나 앞으로 어긋날 자리(레거시 필드, 배포 뒤에야 보이는 상태) ③ 트랩(명시적 null 과
빈 배열, 키가 덮어써진 뒤의 복원) ④ 되돌리기 비용이 드는 순서·경합 계약.
반면 「왜 이런 형태인가」를 말하지 않는 계약 목록과, 같은 문서를 가리키기만 하는 포인터는 걸렀다.

## 걷은 것 — 17줄

| 파일 | 주석 | 왜 걷는가 |
| --- | --- | --- |
| `control-plane/internal/adapter/agent/stub.go` | `// NewStubClient returns an empty stub.` | 선언 재진술 — 생성자가 빈 스텁을 돌려준다는 것은 시그니처와 몸통이 말한다. |
| `control-plane/internal/adapter/agent/stub.go` | `// Steered is the text Steer was given for pod, in order.` | 선언 재진술 — 메서드 이름과 시그니처가 말하는 것을 그대로 옮겨 적었고 「in order」 는 반환값이 담긴 리스트의 당연한 성질이다. |
| `control-plane/internal/adapter/archive/agent_checkpointer.go` | `// NewAgentCheckpointer builds the agent-driven filesystem-archive checkpointer.` | 선언 재진술 — 생성자 이름과 시그니처가 만드는 대상을 그대로 옮겨 적었다. |
| `control-plane/internal/adapter/archive/agent_checkpointer.go` | `// Enabled reports that a real durable archive strategy is active.` | 선언 재진술 — 본문이 true 를 돌려주므로 그 뜻이 이미 코드에 있다. |
| `control-plane/internal/adapter/archive/checkpointer.go` | `// Enabled reports whether the real durable snapshot strategy is active.` | 선언 재진술 — 메서드 이름과 본문이 이미 말하는 전략 활성 여부다. |
| `control-plane/internal/adapter/archive/checkpointer.go` | `// NewStubCheckpointer returns the no-op checkpointer.` | 선언 재진술 — 생성자 이름과 시그니처가 만드는 대상을 그대로 옮겨 적었다. |
| `control-plane/internal/adapter/configmap/store_test.go` | `// The real holder can release it.` | 단언 재진술 — 바로 아래 코드가 소유자의 Unlock 이 성공해야 한다고 단언한다. |
| `control-plane/internal/api/api.go` | `// ---- request/response DTOs ----` | 장식·구분선 — 파일 안의 절 경계는 심볼 이름과 gofmt 이 이미 말하고, 지워도 어느 절인지 찾는 비용이 늘지 않는다. |
| `control-plane/internal/api/api.go` | `// Model is raw for the same reason; its contract is AC-E6.` | 선언 재진술 + 문서 재진술 — 같은 struct 의 바로 위 주석이 raw 인 이유를 이미 말하고, 남는 것은 AC-E6 이라는 문서 포인터뿐이다. |
| `control-plane/internal/api/api.go` | `// ReasoningEffort is raw for the same reason; its contract is AC-E8.` | 선언 재진술 + 문서 재진술 — 같은 형태. 「같은 이유」는 바로 위 주석이 말하고 남는 것은 AC-E8 포인터뿐이다. |
| `control-plane/internal/api/api.go` | `// ---- handlers ----` | 장식·구분선 — 함수 이름이 어느 구간인지 말하고 지워도 어느 절인지 찾는 비용이 늘지 않는다. |
| `control-plane/internal/api/api.go` | `// ---- tenancy ----` | 장식·구분선 — 같은 형태. |
| `control-plane/internal/api/api.go` | `// ---- helpers ----` | 장식·구분선 — 같은 형태. |
| `control-plane/internal/api/api_test.go` | `// switch (active -> active no-op)` | 단언 재진술 — 바로 아래 코드가 active → active 전환이 무연산이라는 것을 그대로 단언한다. |
| `control-plane/internal/api/config_test.go` | `// ReasoningEfforts is AC-E8's per-type list.` | 선언 재진술 + 문서 재진술 — 필드 이름과 타입이 이미 말하고 남는 것은 AC-E8 포인터뿐이다. |
| `control-plane/internal/api/workload_type_test.go` | `// AC-G1: the model contract is AC-E6's, unchanged.` | 문서 재진술 + 작업 흔적 — 「unchanged」 는 이 판정이 왜 있는지가 아니라 앞선 판정과의 관계를 적은 것이고 계약의 근거는 AC-E6 문서에 있다. |
| `control-plane/internal/static/static.go` | `// Handler returns an http.Handler that serves the SPA.` | 선언 재진술 — 시그니처가 이미 말하고 SPA 를 serve 한다는 사실은 패키지 주석이 이미 말한다. |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

| 묶음 | 파일 | 줄 | 유지 사유 |
| --- | --- | ---: | --- |
| api.go | `control-plane/internal/api/api.go` | 11 | 패키지·옵션 doc — Go 관례의 최소 doc 이고, 각 줄은 서명에 없는 계약(스냅샷을 복사해야 불변인 이유·GET /config 만 걸러내는 경계·테넌트 미설정 시 오퍼레이터가 되는 기본값·Go 1.22 method+path 라우팅·nil 과 빈 map 의 구별)을 말한다. |
| api.go | `control-plane/internal/api/api.go` | 19 | 라우트 설계 — lane 이 독립 라우트가 아니라 파라미터이고 work 기록이 곧 task 표면이며 monitor 가 work/ 아래에 놓이는 이유(AC-N9·AC-N10·AC-N11·AC-N16)는 라우트 목록만으로는 복원되지 않는다. |
| api.go | `control-plane/internal/api/api.go` | 18 | 요청 DTO 계약 — 생략과 명시 null 의 구별·lane 별 커서 범위·0 을 거부하는 포인터·정책이 허용한 도구 호출만 큐에 든다는 사실(AC-E2)이 필드 타입에 드러나지 않는다. |
| api.go | `control-plane/internal/api/api.go` | 8 | 응답 DTO 계약 — refresh 변경의 평탄화·레거시 필드를 남기는 이유·테넌트 null 의 뜻·승인 게이트 표시·기본 모델이 null 이 되는 조건이 코드에 없다. |
| api.go | `control-plane/internal/api/api.go` | 10 | 캐시·목록·스트림 계약 — 롤아웃 직후 새 스냅샷을 보이게 하려면 캐시를 막아야 하고 카탈로그는 자체 목록을 그대로 내보내지 않으며 명시적 null 이 빈 배열과 다르게 디코드되고 Last-Event-ID 가 쿼리 커서를 이기는 규칙이 코드에 없다. |
| api.go | `control-plane/internal/api/api.go` | 11 | 세션·자격증명 계약 — snapshot 이 pod 를 회수하고 recover 는 복구된 매니페스트로 권한을 보며 GitHub 토큰이 pod 안에서만 쓰여 API 가 볼 수 없다는 사실과 501 이 나오는 이유가 코드에 없다. |
| api.go | `control-plane/internal/api/api.go` | 15 | 질문·승인 계약 — 질문은 사람이 답할 대기 항목이고 applied 와 rejected 가 다르고 결정이 호출 대상을 이름으로 가려야 하며 기록은 플랫폼의 몫이지 호출자의 것이 아니다(AC-E2·AC-J9). |
| api.go | `control-plane/internal/api/api.go` | 19 | 테넌시·호출자 규칙 — 요구한 테넌트가 아니라 세션 소유 테넌트가 기록되고 다른 테넌트에도 404 대신 409 로 답하며 기록에 남는 것은 요청이 증명한 신원이다. |
| api.go | `control-plane/internal/api/api.go` | 9 | 상태 코드 선택 — 세션은 있고 채팅이 없을 뿐인데 501 인 이유와 화면이 오래됐을 뿐인데 409 인 이유가 안 보인다. |
| api_test.go | `control-plane/internal/api/api_test.go` | 3 | 시험 계약 — 어느 AC 를 어느 경로로 검증하는지와 쓰기 페이로드가 커서로 다시 읽혀야 하는 모양이 테스트 이름에 없다. |
| api_test.go | `control-plane/internal/api/api_test.go` | 2 | 시험 계약 — 존재하지 않는 id 와 삭제 성공을 구분해야 하고 스냅샷 세션도 삭제 대상인 이유가 테스트 이름에 없다. |
| config_test.go | `control-plane/internal/api/config_test.go` | 2 | 시험 계약 — 카탈로그는 UI 픽커이지 호환성 allowlist 가 아니고 null 은 생략 키와 달라야 한다. |
| config_test.go | `control-plane/internal/api/config_test.go` | 3 | 시험 계약 — 승인 게이트는 타입이 아니라 능력이라 타입 이름을 모르는 클라이언트에도 명시적 bool 로만 전달된다(AC-F2~F6). |
| config_test.go | `control-plane/internal/api/config_test.go` | 1 | 시험 계약 — 레거시 필드는 claude-code 를 내보내지 않아도 기존 클라이언트를 위해 남는다. |
| workload_type_test.go | `control-plane/internal/api/workload_type_test.go` | 2 | 시험 계약 — createRaw 는 임의 본문을 보내고 거절되면 zero value 를 돌려준다. |
| workload_type_test.go | `control-plane/internal/api/workload_type_test.go` | 2 | 시험 계약 — 생성 유선은 불변 설정을 검증하고 정규화 값을 그대로 돌려준다(AC-E1·AC-E6). |
| workload_type_test.go | `control-plane/internal/api/workload_type_test.go` | 3 | 시험 계약 — approval-gated 는 한때 타입이었으나 이제 능력이라 다른 타입과 같이 미지의 값이고 모델 계약이 같으니 같은 입력이 거부된다(AC-G1). |
| workload_type_test.go | `control-plane/internal/api/workload_type_test.go` | 5 | 시험 계약 — 작업 유형과 모델은 세션 수명 내 불변이고 권한 모드는 요청 본문에 없는 필드라 쓰기가 거부된다(AC-E1·AC-E2·AC-E6). |
| approval_idle_test.go | `control-plane/internal/service/approval_idle_test.go` | 6 | 시험 계약 — 게이트는 타입의 능력이라 클러스터 없이 고정할 수 있는 타입은 minimax-code 뿐이고 스텁은 idle 경로가 요구하는 질문 하나만 답한다. |
| approval_idle_test.go | `control-plane/internal/service/approval_idle_test.go` | 6 | 시험 계약 — idle 정지는 AC-F3 때문이지 스냅샷 전략이 없어서가 아니며 사람이 답하는 동안에만 카운트가 잡힌다. |
| approval_idle_test.go | `control-plane/internal/service/approval_idle_test.go` | 4 | 시험 계약 — 사람이 결정하면 다른 것은 그대로이고 대조군 타입은 질문조차 안 받으므로 idle 규칙이 그대로다. |
| approval_idle_test.go | `control-plane/internal/service/approval_idle_test.go` | 4 | 시험 계약 — 예외는 idle 트리거에만 속하고 답할 수 없는 에이전트는 pod 를 붙들 수 없으며 보고하지 못하는 클라이언트는 규칙을 바꾸지 않는다. |
| static.go | `control-plane/internal/static/static.go` | 6 | 패키지 doc — SPA 를 임베드해 한 포트에서 API 와 UI 를 함께 serve 하고 make build 전에 web 빌드가 먼저 필요하며 committed placeholder 가 embed 를 살린다. |
| static.go | `control-plane/internal/static/static.go` | 2 | SPA 가 API 를 가리지 않게 하고 모르는 경로는 SPA 진입점으로 되돌아간다. |
| store.go | `control-plane/internal/store/store.go` | 13 | 패키지·포트 doc — 세션 메타데이터의 진실 원천이며 상태 전이와 점유 청구가 원자적이어야 하고 각 메서드가 어느 AC 를 잡는지 적는다. |
| store.go | `control-plane/internal/store/store.go` | 4 | 락 소유권 — Delete 와 Touch 는 소유 토큰과 최신 객체만 건드린다, 오래된 읽기의 메타데이터를 되살리지 않는다. |
| store.go | `control-plane/internal/store/store.go` | 5 | 동시성 계약 — CAS 는 from 이 아니면 ErrConflict 이고 락은 token 으로 소유자를 식별해 aggregate 연산과 Unlock 을 fence 한다. |
| store.go | `control-plane/internal/store/store.go` | 2 | 임차 — Renew 는 소유자만 연장할 수 있어 긴 아카이브 전송 중 다른 복제본이 살아있는 트랜잭션을 되살리지 못한다. |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 7 | 스텁 계약 — 실제 agent 와 같은 커서 의미를 갖되 셸을 실행하지 않으며 SteerOutcome 이 null 이면 applied 다(AC-D3·AC-J9·AC-N11). |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 9 | 워크 기록·리뷰 답변 — 슬롯과 같은 순서·id 멱등·작업 연결 규칙으로 저장해 시험이 페이지 단위로 읽고 저장된 답을 확인한다(AC-N9). |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 6 | 모니터 뷰 — Paired 를 담지 않으므로 pod 가 자기 모니터를 설명할 수 없고 읽기만 하는 뷰다(AC-N16). |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 7 | 사이드카 부재 — 토큰도 마켓플레이스도 없으므로 없음을 보고하고 질문도 없다(AC-E10). |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 10 | Steer 전달 — 적용됨을 보고하고 접수번호로 전달과 유실을 구별한다(AC-J9). |
| stub.go | `control-plane/internal/adapter/agent/stub.go` | 25 | 슬롯 규칙 재현 — 최신 턴만 유효한 선택·단일 승자·페이지 방향·답변 출처 표시는 슬롯의 규칙이라 슬롯을 보지 않으면 재현되지 않는다. |
| configmap/store_test.go | `control-plane/internal/adapter/configmap/store_test.go` | 3 | 시험 계약 — 백킹 객체는 세션과 1:1 로 이름·라벨되고 foreign ConfigMap 은 List 에 나오지 않아야 하며 Delete 는 멱등하다(AC-A3·V5). |
| configmap/store_test.go | `control-plane/internal/adapter/configmap/store_test.go` | 3 | 시험 계약 — 현재 상태가 idle 이라 active 전이는 충돌하고 락은 소유자가 풀어야 다른 보유자가 얻는다. |
| configmap/store_test.go | `control-plane/internal/adapter/configmap/store_test.go` | 3 | 시험 계약 — 갱신된 임차 기한은 처음 기한과 다르고 창 안에서는 경합이 거부되며 창이 지나면 낡은 락을 넘겨받을 수 있다. |
| configmap/store_test.go | `control-plane/internal/adapter/configmap/store_test.go` | 2 | 시험 계약 — tier 가 boolean doubleMemory 였던 때의 기록은 tier 2 로 읽히고 다음 쓰기가 memoryMultiplier 를 그 자리에 둔다. |
| envtest/go.mod | `control-plane/internal/adapter/configmap/envtest/go.mod` | 9 | 격리된 시험 전용 모듈 — envtest 의 큰 의존성 트리가 여기에만 있어 상위 모듈은 이 디렉터리를 빌드하지 않는다. |
| envtest/store_conflict_test.go | `control-plane/internal/adapter/configmap/envtest/store_conflict_test.go` | 11 | 가짜 클라이언트셋은 resourceVersion 낙관적 동시성을 강제하지 않아 CAS 경합을 재현하지 못한다 — 진짜 apiserver 만 두 번째 쓰기를 409 로 막는다(AC-C1). |
| envtest/store_conflict_test.go | `control-plane/internal/adapter/configmap/envtest/store_conflict_test.go` | 4 | 시험 계약 — KUBEBUILDER_ASSETS 가 없으면 건너뛰며 make test-envtest 가 apiserver·etcd 를 준비한다. |
| envtest/store_conflict_test.go | `control-plane/internal/adapter/configmap/envtest/store_conflict_test.go` | 5 | 시험 계약 — 경합 결과는 승자·충돌로만 분류하고 다른 오류는 실패이며 AC-C1 은 실제 resourceVersion·Create 승인 위에서 검증한다. |
| agent_checkpointer.go | `control-plane/internal/adapter/archive/agent_checkpointer.go` | 5 | 패키지 doc — 모든 워크로드 타입이 같은 생성자 fence 파일시스템 아카이브로 동결되고 그 아카이브가 pod 밖으로 나가 복구 대상 pod 로 다시 흘러야 한다. |
| agent_checkpointer.go | `control-plane/internal/adapter/archive/agent_checkpointer.go` | 8 | 채널 계약 — pod IP 를 호출마다 해석하고 생성자는 컨트롤 플레인이 이미 기록한 생성자다, Abort 는 전송은 끝났으나 영속 트랜잭션이 실패한 경우에만 쓴다(AC-E10). |
| agent_checkpointer.go | `control-plane/internal/adapter/archive/agent_checkpointer.go` | 3 | 설계 — 아카이브가 회수될 pod 안에서 만들어지므로 pod 가 사라진 뒤에도 남게 하려면 영속 저장소로 흘려야 한다. |
| agent_checkpointer.go | `control-plane/internal/adapter/archive/agent_checkpointer.go` | 13 | 순서 계약 — 데이터플레인 어드미션 장벽을 닫기 전에 생성자가 기록돼야 하고 실패 뒤의 롤백 판단은 서비스가 소유한다. 복원 경로 — 복구 에이전트가 워크로드 형식을 적용하고 키가 덮어써진 뒤에도 기록의 아카이브가 세션 것이라 복원되며 크기는 버퍼 없이 두 번째 순회 없이 센다(AC-B2·AC-B3·AC-E5). |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 4 | 패키지 doc — 모든 워크로드 타입이 pod agent 가 만든 생성자 fence 파일시스템 아카이브로 동결되고 꺼진 스텁은 Enabled=false 를 보고해 서비스가 pod 를 회수하기 전에 멈춘다. |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 8 | 포트 doc — 각 메서드가 어느 AC 를 잡는지 적어 있어 어느 요구가 아카이브 경로와 묶였는지 복원된다. |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 5 | 메서드 계약 — 어드미션 장벽은 이미 기록된 생성자 아래에서만 닫히고 Abort 는 cp.AbortToken 의 생성자를 열고 Restore 는 이미 준비된 복구 pod 에 아카이브를 적용한다. |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 4 | 저장소 계약 — 소비자 쪽에 정의해 이 패키지가 클라우드 SDK 를 끌지 않고 S3 구현은 checkpointstore 아래에 있다. |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 4 | 객체 계약 — Put 은 writer 메타데이터를 함께 담고 Get 은 그 writer 를 되돌려 준다. |
| checkpointer.go | `control-plane/internal/adapter/archive/checkpointer.go` | 4 | 스텁 계약 — 아카이브 게이트가 꺼진 워크로드에는 enabled=false 로 주입되고 서비스가 회수 전에 거부한다. |

합계 **유지 357줄** — 원장 J1 행 195줄 + J2 행 162줄 과 일치한다.

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**(또는 그 자리를 비운 빈 줄)임을 `git diff` 로 확인했다 — 주석이 아닌 코드 줄의
추가·삭제·변경은 0건이다. `gofmt -l control-plane/` 출력 없음.

## 남는 것

- **D·E 표면은 미판정으로 남는다** — 이번 패스의 범위는 L 표면 357줄뿐이다(D 179줄/5행, E 137줄/47행).
- 원장 두 행을 나눈 뒤 남은 4개 파일 행(2개 파일 6줄 · 5개 파일 257줄)은 열린 PR(#127·#408·#410·#253·#406)이
  손대므로 필요성 판정 대기다.
- 이 파일들의 주석이 다음에 낡을 자리는 `control-plane/internal/api/api.go` 의 라우트 설계 메모와
  `control-plane/internal/adapter/agent/stub.go` 의 슬롯 규칙 재현 단락이다 — 둘 다 코드 밖의 관계를 말하므로
  관계가 바뀌면 함께 다시 봐야 한다.
