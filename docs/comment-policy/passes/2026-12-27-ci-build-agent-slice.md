# 판정 패스 — 빌드 파일 · control-plane 에이전트·API 축 + 매니저 레인 축 (2026-12-27 재슬라이스)

범위(L **14행 395줄** — **395줄 판정, 제거 33 · 유지 362**).

직전 패스(2026-12-17)를 **현재 main 기준으로 다시 잡았다**. 이 사이 main 이
`control-plane/cmd/control-plane/repo_access_test.go` · `adapter/archive/agent_checkpointer_test.go` ·
`adapter/checkpointstore/manifest.go` · `adapter/k8s/drop.go` · `adapter/k8s/repo_access.go` ·
`api/lane.go` 를 **열린 PR #517** 이 잡고 있어 그 6행(62줄)은 이 슬라이스에서 뺀다 — 파일이 실제로
겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다. 직전 패스가 제거했던
`api/questions_test.go` · `api/tool_approvals_test.go` 의 5줄은 되돌린다 — 그 두 행은 원장에 `—` 로
남고 다음 슬라이스가 가져간다.

- 제거 33줄 · 유지 362줄 — 근거는 아래 「제거」·「유지」 표.
- **무효 처리한 항목**: 위 6행의 판정은 **이번 시도에서 무효**다 — 원장에서 `—` 로 남아 다음 판정
  슬라이스가 가져간다.

## 제거 — 33줄

좌표는 「이 내용을 이미 말하는 곳」이다.

| 파일 | 제거한 것 | 줄 | 좌표 |
| --- | --- | ---: | --- |
| `.gitignore` | 구역 머리 주석 7줄(`# --- Go ---` 등) | 7 | 각 경로(`control-plane/bin/`·`web/node_modules/` 등)가 무엇을 무시하는지 이미 말한다 |
| `Makefile` | 파일 머리 2줄 | 2 | `build → embed → control-plane` 타깃 그래프가 `make build` 의 결과를 이미 말한다 |
| `control-plane/Dockerfile` | 파일 머리 2줄, stage 배너 3줄, 「overlay the freshly built SPA into the embed directory」 1줄 | 6 | 3개 `FROM` 스테이지와 `COPY --from=web /web/dist ./internal/static/dist` 한 줄 |
| `control-plane/internal/adapter/agent/lane.go` | `monitorLanePathPrefix` doc 1줄, `agentLanesPath` doc 1줄, `ReadLane` doc 1줄, `StreamLane` doc 1줄 | 4 | 식별자 이름과 바로 아래 시그니처 — 이름이 이미 말하는 것을 한 번 더 옮겨 적은 것이다 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` | `AutoArchiveURLLifetime` doc 2줄, `writerMetadataKey` doc 2줄, `URLBase` doc 1줄, `ArchiveWriter` doc 2줄 | 7 | 식별자 이름과 바로 아래 시그니처 — 값의 근거나 함정이 없는 이름 재진술 |
| `control-plane/internal/adapter/k8s/auto_archive.go` | `AutoArchiveRunPath` doc 1줄, `AutoArchiveBase` doc 1줄, `WithAutoArchive` doc 1줄 | 3 | 식별자 이름과 바로 아래 시그니처 |
| `control-plane/internal/api/repo_access.go` | `RepoAccessStore` doc 1줄 | 1 | 식별자 이름과 바로 아래 타입 |
| `control-plane/internal/api/repo_access_test.go` | `helpers` 테스트 헬퍼 doc 1줄 | 1 | 헬퍼 이름과 바로 아래 구현 |
| `control-plane/internal/helperauth/helperauth.go` | `New` doc 2줄 | 2 | 식별자 이름과 바로 아래 시그니처 |

**정렬만 바뀌었다.** `lane.go` 와 `k8s/auto_archive.go` 에서 const doc 을 걷어 내자 `gofmt` 이 같은
블록의 `=` 정렬을 넓혔다(`agentLanesPath = ` → `agentLanesPath        = `,
`AutoArchiveRunPath = ` → `AutoArchiveRunPath                  = `). 주석이 아닌 줄의 변경은 이
정렬 2줄뿐이고, `gofmt -l control-plane data-plane` 은 빈 출력이다.

## 유지 — 362줄 (사유)

사유는 「유지 목록에 남길 한 문장」이다. 같은 사유를 공유하는 묶음마다 한 줄씩 적었다.

| 대상 | 줄 | 필요 사유 |
| --- | ---: | --- |
| `.gitignore` — `go build` 가 에이전트 바이너리를 두 곳에 남기는 이유 | 2 | 무시 규칙이 왜 두 경로인지 — 빌드 산출물이 놓이는 위치 |
| `.gitignore` — embedded SPA 빌드 산출물 | 3 | placeholder `index.html` 은 추적하고 실제 자산은 커밋하지 않는 이유 |
| `Makefile` — `ENVTEST_DIR` 앞 1줄 (격리된 중첩 모듈) | 1 | 왜 이 디렉터리가 따로 떨어져 있는지 — 중첩 모듈이라 본 모듈에 의존성이 붙지 않는다 |
| `Makefile` — `##` 타깃 설명 전체 (`make help` 가 읽는다) | 44 | `make help` 가 읽는 타깃 설명 — 지우면 help 출력에서 사라진다 (기계가 읽는 주석, 시험 면제) |
| `control-plane/Dockerfile` — 의존성 레이어가 캐시되도록 매니페스트를 먼저 복사하는 이유 | 3 | 소스만 바뀌어도 의존성 다운로드를 다시 하지 않게 하는 순서의 근거 |
| `control-plane/cmd/control-plane/memory_placement.go` — `parseNodeSelector` doc | 2 | 함수 이름에 없는 env 변수 이름(`SESSION_HIGH_MEMORY_NODE_SELECTOR`)과 빈 값이 「선택자 없음」이라는 계약 |
| `control-plane/cmd/control-plane/memory_placement.go` — `parseTolerations` doc | 3 | env 변수 이름(`SESSION_HIGH_MEMORY_TOLERATIONS`)과 kubectl 표기의 허용 형태(`key=value:Effect`·`key:Effect`) — 호출자가 값을 어디서 읽는지 |
| `control-plane/internal/adapter/agent/auto_archive.go` — `AutoArchiveTargetPath` doc과 `data-plane/cmd/agent` 동기화 지시 | 3 | 경로 상수가 두 파일에 복제돼 있어 한쪽만 고치면 조용히 어긋난다 |
| `control-plane/internal/adapter/agent/auto_archive.go` — `SetAutoArchiveTarget` doc | 2 | 서명에 얹히는 헤더가 무엇인지 — 이름에서는 드러나지 않는다 |
| `control-plane/internal/adapter/agent/auto_archive.go` — `ClearAutoArchiveTarget` doc | 2 | 회수와 스냅샷 커밋의 순서 관계가 코드에 없다 |
| `control-plane/internal/adapter/agent/lane.go` — 파일 머리(레인=경로 접두사란 모델과 새 리스너·Service 불필요의 이유 · `data-plane` 과의 동기화 지시) | 11 | 접두사가 경계 그 자체라 리스너나 Service 를 새로 만들지 않는 설계와, 접두사·재고 경로가 두 파일에 복제돼 있다는 사실 |
| `control-plane/internal/adapter/agent/lane.go` — `lanePathPrefix` doc(부모 레인의 접두사가 빈 이유) | 3 | 레인을 모르는 클라이언트가 사람 채팅에 닿아야 한다 — 빈 접두사가 계약이다 |
| `control-plane/internal/adapter/agent/lane.go` — `WriteLane` doc(큐잉이 완료가 아니다) | 2 | 쓰기가 큐에 오른 것이지 끝난 것이 아니라는 계약 |
| `control-plane/internal/adapter/agent/lane.go` — `Lanes` doc과 404 를 「미지원」으로 다루는 절 | 7 | 「이 파드는 대화를 하나만 돈다」와 「이 파드는 대답이 없다」를 구별해야 하는 이유 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` — 서명만 걸었으므로 체크섬이 나중에 업로드되는 본문을 덮는다 | 2 | 체크섬을 안 거는 이유 — 나중에 파드가 올리는 아카이브 본문이 아니라 지금의 빈 본문을 덮기 때문 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` — `ArchiveRef` doc(스냅샷과 자동 아카이브가 같은 키를 덮어쓴다) | 2 | 한 세션의 아카이브 키는 하나 — 복구 대상이 결정되는 기준 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` — `AutoArchiveTarget` doc(허용 대상이 그 키 하나뿐 · 업로드가 특정 헤더를 실어야 한다) | 4 | 서명된 URL이 무엇에나 쓰이면 안 되고 그 세션의 아카이브 키로만, 그리고 특정 헤더를 실어 서야만 한다 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` — 캐시가 실제 만료보다 일찍 `Expires` 를 보고한다는 것 | 1 | 캐시가 서명보다 먼저 죽는 창이 남아 있다는 사실 |
| `control-plane/internal/adapter/checkpointstore/auto_archive.go` — `AutoArchiveBase` doc(서명 없는 URL이 파드가 받아들이는 유일한 목적지) | 2 | 파드가 받아들이는 목적지는 이것 하나뿐이라는 계약 |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` — 실제 서명의 형태(path-style · 2시간 · 체크섬 없음) | 2 | 모의 서명으로 통과시키면 업로드가 성립하는지 아무것도 검증되지 않는다 |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` — URL 이 서명한 자격증명보다 오래 살아남으면 안 된다는 것 | 2 | 만료가 서명보다 먼저여야 사람이 서명 재사용을 못 한다 — 수명과 서명의 순서 계약 |
| `control-plane/internal/adapter/k8s/auto_archive.go` — `AutoArchiveURLBaseEnvVar` doc(파드가 받아들이는 업로드 목적지는 하나뿐) | 3 | 자동 아카이브 URL의 목적지가 하나뿐이라는 사실 |
| `control-plane/internal/adapter/k8s/auto_archive.go` — `AutoArchiveGracePeriodSeconds` doc(아카이브와 업로드, spot 방해 2분) | 2 | 유예 시간의 구성(아카이브와 업로드가 그 안으로 들어와야 하고 spot 방해 2분이 남는다) — 숫자의 근거 |
| `control-plane/internal/adapter/k8s/auto_archive.go` — `AutoArchiveHoldPath` doc(헬퍼 파드가 워크로드 파드의 업로드가 끝날 때까지 중계한다) | 2 | 게이트된 세션에서는 헬퍼 파드가 중계 경로로 남아 있어야 한다 |
| `control-plane/internal/adapter/k8s/auto_archive.go` — `applyAutoArchive` doc(훅이 exec 인 이유) | 3 | preStop 훅이 httpGet 이면 게이트된 헬퍼 파드가 kubelet 트래픽을 받지 못해 호출되지 않는다 — 이유가 코드에 없다 |
| `control-plane/internal/api/repo_access.go` — `RepoAccess` doc(관리 경로와 헬퍼 경로의 인증 모델) | 5 | 관리 경로에 자체 로그인이 없고 ingress forward-auth 뒤에 있다는 사실과, nil 스토어가 기능을 끈다는 계약 |
| `control-plane/internal/api/repo_access.go` — `sessionLabels` 는 best effort | 2 | 요청이 세션보다 오래 살 수 있고 실패는 화면의 친절한 이름만 잃는다 |
| `control-plane/internal/api/repo_access_test.go` — 관리 경로에 자체 로그인이 없다(AC-H2) | 2 | ingress 의 forward-auth 가 문이라는 사실 |
| `control-plane/internal/api/repo_access_test.go` — 요청 등록에도 헬퍼 토큰이 필요하다 | 1 | 경로마다 다른 인증을 쓴다는 사실 |
| `control-plane/internal/helperauth/helperauth.go` — 패키지 머리 | 4 | 어떤 세션의 헬퍼 파드가 부르는지를 TokenReview 로 증명하는 방식이 코드 형태로는 보이지 않는다 |
| `control-plane/internal/helperauth/helperauth.go` — `SessionID` doc | 3 | 확신이 없으면 `ErrUnauthenticated` 이고 다른 오류는 인프라 실패뿐 — 실패 방식의 계약 |
| `control-plane/internal/helperauth/helperauth.go` — `sessionOfPod` doc | 2 | UID 가 토큰이 묶인 대상이라는 사실 — 이름이 바뀌면 교체된 파드로 넘어간다 |
| `data-plane/cmd/agent/manager_lane.go` — 파일 머리(매니저 파드의 두 레인 = 부모 대화와 모니터 작업 · 한 턴은 직렬이라 한 프로세트로는 안 되는 이유 · 한 파드면 되는 이유) | 45 | 이 설계의 이유(대화 하나로는 안 되는 이유, 두 파드가 아니라 두 레인이 되는 이유)가 코드 형태에 없다 |
| `data-plane/cmd/agent/manager_lane.go` — `managerMonitorLaneEnv` doc(환경 opt-in · unset 은 한 레인) | 5 | 이 환경이 무엇을 켜는지와 unset 이 무슨 뜻인지 — 코드가 그대로 말하지 않는다 |
| `data-plane/cmd/agent/manager_lane.go` — 그 opt-in 의 두 값(그 외는 off 가 아니라 거부) | 2 | 오타가 「짝 안 됨」으로 읽히면 안 된다는 설계 — 거부 방식의 계약 |
| `data-plane/cmd/agent/manager_lane.go` — `managerMonitorStateDirEnv` doc(상태 트리가 아카이브 트리 밖인 이유 · `control-plane` 과의 동기화) | 5 | 경로가 두 파일에 복제돼 있어 한쪽만 고치면 조용히 어긋난다 |
| `data-plane/cmd/agent/manager_lane.go` — `managerLanePathPrefix` doc | 4 | 모니터 레인의 대화 주소가 어디인지 — 경로가 곧 경계다 |
| `data-plane/cmd/agent/manager_lane.go` — `agentLanesPath` doc(재고는 파드가 답한다) | 5 | 재고를 제어 평면이 조립하면 없는 레인을 주장할 수 있다 — 누구의 답인지가 계약이다 |
| `data-plane/cmd/agent/manager_lane.go` — 레인 역할 상수 doc(레인 역할이 MCP 등록의 role 값과 같다) | 4 | 호출자가 역할을 인자로 고를 수 없어야 한다 — 권한 경계의 이유 |
| `data-plane/cmd/agent/manager_lane.go` — `otherLane` doc | 3 | 반대편 레인은 주어지지 않고 유도된다 — 주소 지정 방식의 전체 |
| `data-plane/cmd/agent/manager_lane.go` — `workCaller` doc | 6 | 호출자 신원이 설정이지 인자가 아니라야 하는 이유 — 모델이 스스로 주장할 수 없는 신원 |
| `data-plane/cmd/agent/manager_lane.go` — `laneMCPPath` doc | 4 | 주소가 prefix/role/incarnation 인 이유 — 재시작이 주소를 바꾸는 사실 |
| `data-plane/cmd/agent/manager_lane.go` — `laneCallerFromPath` doc(사이드카 두 곳이 이 파서 하나를 쓰는 이유) | 10 | 주소를 해석하는 파서가 둘이면 같은 주소가 두 답을 내게 된다 — 해석을 모으는 이유 |
| `data-plane/cmd/agent/manager_lane.go` — `managerLanePaths` doc(레인이 답하는 것의 경계) | 7 | 파드나 슬롯 단위의 일은 레인 주소로 두 번 일어나면 안 된다 — 경계의 이유 |
| `data-plane/cmd/agent/manager_lane.go` — 레인 큐 프롬프트 doc(loopback 전용) | 3 | 이 주소는 다른 레인의 「무엇이 왔나」에 답하는 것이지 공개 면이 아니다 |
| `data-plane/cmd/agent/manager_lane.go` — 인-턴 플러그인 갱신 doc(레인 경로여야 하는 이유 · 두 레인에 닿는다는 사실) | 11 | 갱신이 어느 레인의 턴 아래에서만 되는지 — 게이트가 걸리는 이유가 코드에 없다 |
| `data-plane/cmd/agent/manager_lane.go` — 최근 프롬프트 doc(loopback 전용 · 이 레인의 대화) | 3 | 이 경로가 레인 경로인 이유가 「이 레인의 대화」라는 사실에 있다 |
| `data-plane/cmd/agent/manager_lane.go` — `managerLane` doc | 1 | 이 구조체가 무엇인지 — 필드가 각자 다른 종류를 담는다 |
| `data-plane/cmd/agent/manager_lane.go` — `role` 필드 doc | 2 | 한 레인짜리 매니저는 비어 있다 — 기본값의 의미 |
| `data-plane/cmd/agent/manager_lane.go` — `incarnation` 필드 doc | 3 | 이 실행의 신원이 부팅마다 새로 발급되는 이유 — 이전 실행을 가리킬 수 없어야 한다 |
| `data-plane/cmd/agent/manager_lane.go` — `stateDir` 필드 doc | 1 | 비어 있으면 파드의 것을 쓴다는 기본값의 의미 |
| `data-plane/cmd/agent/manager_lane.go` — `slot` 필드 doc | 3 | 두 레인이 로그인 하나를 공유하므로 lock 이 한 프로세스의 것이라 경합이 없는 것 |
| `data-plane/cmd/agent/manager_lane.go` — `managerPairEnabled` doc(레인은 파드 생애와 함께 존재한다 · 오타는 오류) | 9 | 나중에 생긴 레인은 사람이 아무것도 넘기지 않은 레인이라 오타를 오류로 보는 이유 |
| `data-plane/cmd/agent/manager_lane.go` — `managerPairOptIn` doc | 5 | 사이드카가 같은 질문을 하므로 두 opt-in 이 갈라질 수 없다는 사실 |
| `data-plane/cmd/agent/manager_lane.go` — `managerMonitorStateDir` doc | 4 | 모니터 상태가 부모 아카이브에 들어가지 않는 이유 — 스냅샷과 동시 쓰기 위험 |
| `data-plane/cmd/agent/manager_lane.go` — `newLaneIncarnation` doc(무작위인 이유) | 4 | 두 실행을 구분하기만 하면 되므로 카운터 대신 무작위인 이유 |
| `data-plane/cmd/agent/manager_lane.go` — `errNotALaneDBURL` doc | 3 | 주소의 경로가 DB MCP 가 아니면 이 코드가 추측하게 된다는 사실 |
| `data-plane/cmd/agent/manager_lane.go` — `managerWorkDBLaneMCPURL` doc | 5 | 역할이 주소에 들어가는 이유 — 부팅마다 플랫폼이 관리 설정을 다시 써서 다른 레인·이전 실행으로 부를 수 없다 |
| `data-plane/cmd/agent/manager_lane.go` — `withManagerMonitorLane` doc(포트 하나 · 새 노출 없음 · 거부 규칙) | 9 | 포트를 하나만 쓰는 설계 이유와, 접두사 밑의 다른 경로를 이름으로 거절하는 이유(부모 대화로 답하는 것이 이 쌍이 막는 일) |
| `data-plane/cmd/agent/manager_lane.go` — 재고는 파드의 것 doc | 2 | 레인에 물으면 답이 누구에게 물었느냐에 달린다는 사실 |
| `data-plane/cmd/agent/manager_lane.go` — `laneView` doc(파드는 실려 있지 않다) | 4 | 파드가 답했다는 사실이 사실이 되려면 파드를 뷰에 넣지 않는 설계여야 한다 |
| `data-plane/cmd/agent/manager_lane.go` — `serveManagerLanes` doc(paired=false) | 4 | 「한 레인」과 「이 파드에게 물을 수 없다」를 구분해야 읽는 사람이 404 와 한 레인을 헷갈리지 않는다 |
| `data-plane/cmd/agent/manager_lane.go` — `pairManagerLanes` doc(순서 · 플러그인 스킬 목적) | 10 | 짝을 알려 주는 시점과 순서의 이유 — 그 창에 갱신이 끼면 한쪽 HOME 만 동기화되어 성공으로 보고된다 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — 파일 머리(에이전트 바이너리가 호출 단위 reaper 로 겸하는 이유) | 12 | 같은 프로세스의 두 호출이 각자의 분리된 도구를 구별할 수 없어서 호출마다 reaper 를 두는 이유 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — `claudeReaperArgvSeparator` doc | 2 | 서브명처럼 보이는 인자를 서브명으로 읽지 않게 하는 구분자 — 충돌 방지 이유 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — reaper 자신의 종료 코드 doc | 3 | 코드가 CLI 가 쓰는 범위 밖이라 실패 이유가(stderr ) 보인다 — 실패 표면의 계약 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — `claudeReaperArgv` doc | 1 | 이 함수가 무엇을 돌려주는지 — 이름과 같은 말이라 지울 수 있다 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — `runClaudeReaper` doc(종료 상태를 그대로 돌려주고 자손을 죽인다) | 7 | 종료 상태가 그대로 전달돼야 하는 이유와 stdin/stdout/stderr 이 에이전트의 것이라 바이트 순서가 CLI 의 것인 이유 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — 분리된 도구가 여기로 재부모가 된다 | 2 | 이 헬퍼를 쓰는 이유 그 자체 — 에이전트로 재부모되지 않게 하는 것 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — 취소·시간초과의 SIGTERM 이 정리로 이어져야 한다 | 4 | reaper 가 신호에 죽으면 도구가 에이전트로 재부모되어 이 헬퍼가 막는 일이 되살아난다 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — 자체 프로세스 그룹 | 2 | 취소 경로가 CLI 와 도구를 한 신호로 함께 죽이며 헬퍼는 남겨야 한다 — 격리 이유 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — CLI 가 reap 된 뒤 남은 자식들 | 3 | 아직 그룹에 남은 도구도 한 번에 죽이는 이유 — 회피 판단의 근거 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — `claudeReaperExit` doc | 5 | 신호로 죽은 CLI 를 그대로 재-raising 해 신호를 본 호출자가 같은 모양으로 보게 하는 이유 |
| `data-plane/cmd/agent/claude_reaper_linux.go` — 정리에 실패했는데 CLI 가 성공한 경우에도 턴이 실패한다 | 3 | 프로세스를 흘린 호출은 성공한 호출이 아니라는 계약 |
