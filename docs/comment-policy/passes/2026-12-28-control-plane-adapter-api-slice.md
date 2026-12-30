# 2026-12-28 — control-plane 어댑터·API 축 주석 필요성 판정 (rct_20261110-0001)

`tbm_session-platform-comment-necessity` 의 판정 슬라이스다. 원장 행 순서(범위의 첫 파일 경로
사전순)를 따라, 판정 칸이 `—`이면서 **열린 PR 이 실제로 건드리지 않는** 덩어리를 골라
**400줄**(23개 행 · 23개 파일)을 통째로 읽어 판정했다.

**판정 결과 — 400줄 판정, 제거 54 · 유지 346.** 19개 행이 `완료`로 바뀌고, 주석이 0줄이 된
4개 파일의 행은 원장에서 사라졌다.

이 패스는 **주석이 아닌 줄의 내용을 하나도 바꾸지 않았다** — 제거는 전부 주석 줄에서만 일어났고,
코드 변경은 0줄이다.

직전 시도(2026-12-18 슬라이스)와 다른 점은 셋이다 — ① base 를 현재 main(`bb0c951`) 위로 올려
충돌을 없앴다 ② main 이 새로 붙인 `control-plane/internal/adapter/agent/work.go` 계측 주석
18줄을 다시 판정해 **유지**했다 ③ 열린 PR #342(`rct_20261112-0002`)가 건드리는
`control-plane/internal/adapter/configmap/stored_format_test.go` 행은 이번 슬라이스에서 뺐다.

## 무엇을 제거했는가

지배 형태는 셋이다 — **선언·코드 재진술**(doc 의 첫 문장이 함수·필드 이름이 말하는 그대로),
**AC·문서의 사본**(AC-N9·AC-N11·AC-N16·AC-B4·AC-B5·AC-E10 축자를 인용한 서술),
**작업 흔적**(「any more」 식의 이력).

| 자리 | 제거한 이유 |
| --- | --- |
| `control-plane/cmd/control-plane/repo_access.go` · `dbPath` | 「`repoAccessDBPath` 밖의 값」은 필드 이름과 대입문이 그대로 말한다 — 선언 재진술 |
| `control-plane/cmd/control-plane/repo_access.go` · `internalURL` | 「헬퍼 파드가 이 컨트롤 플레인에 닿는 길」은 필드 이름·대입문과 AC-H3 축자가 말하는 그대로 |
| `control-plane/cmd/control-plane/repo_access_test.go` · 시나리오 주석 | 「이제는 사인인 설정이 필요 없다」는 AC-H2 재진술이고 「any more」는 작업 흔적 |
| `control-plane/internal/adapter/agent/github_credentials_test.go` · 시나리오 주석 | AC-E10 축자가 말하는 그대로 — 테스트 이름과 단언이 이미 말한다 |
| `control-plane/internal/adapter/agent/lane_test.go` · 단언 하나 | 「각 레인 읽기는 그 레인의 대화만 본다」는 단언문이 그대로 말한다 |
| `control-plane/internal/adapter/agent/lane_test.go` · 마지막 refusal 문장 | 같은 파일의 앞 문장이 이미 말하는 같은 사실의 반복 — 이중 서술 |
| `control-plane/internal/adapter/agent/stub_lane.go` · `LaneWrites` doc | 필드 이름과 타입이 말하는 그대로 |
| `control-plane/internal/adapter/agent/stub_lane.go` · `Lanes` doc | 함수 이름이 말하는 그대로 |
| `control-plane/internal/adapter/agent/work.go` · `WorkTasks` doc | 함수 이름이 말하는 그대로 |
| `control-plane/internal/adapter/agent/work.go` · `WorkMonitor` doc | 담기는 세 가지와 「파라미터가 없다」는 타입·서명이 그대로 말한다 — 결론의 반복 |
| `control-plane/internal/adapter/agent/work.go` · `WorkTurns` doc | 페이지의 방향과 `openOnly` 의 좁힘은 시그니처와 필드 이름이 그대로 말한다 |
| `control-plane/internal/adapter/agent/work_error_test.go` · 시나리오 주석 | 정본은 `work.go` 의 `workWriteError` doc 이다 — 같은 사실의 복사 |
| `control-plane/internal/adapter/archive/agent_checkpointer_test.go` · 두 시나리오 | AC-B5 축자 + 테스트 이름이 말하는 그대로 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `PutManifest` doc | 「manifest 를 덮어써서 항상 최신 스냅샷의 아카이브를 가리킨다」는 함수 이름과 AC-B4 축자가 말하는 그대로 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `GetManifest` doc | 「없으면 `session.ErrNotFound`」는 서명과 반환값이 그대로 말한다 |
| `control-plane/internal/adapter/k8s/drop.go` · `addDrop` doc | 「세션 MCP 컨테이너에만 준다」는 컨테이너 이름이 코드 그대로 말한다 |
| `control-plane/internal/adapter/k8s/repo_access.go` · `addRepoAccess` doc | 주는 것 두 가지가 대입문 그대로 |
| `control-plane/internal/api/github_credentials_test.go` · 시나리오 주석 | AC-E10 축자가 말하는 그대로 |
| `control-plane/internal/api/lane.go` · `requestLane` doc | 「없는 레인은 대화 · 매니저의 것이 아닌 레인은 거절」은 한 줄 위임(`session.NormalizeLane`)이 그대로 말한다 |
| `control-plane/internal/api/lane_test.go` · 단언 셋 | 「스냅샷이 그대로였다 · 어느 쪽에도 쓰이지 않았다 · 채팅은 여전히 쓴다」는 단언문이 그대로 말한다 |
| `control-plane/internal/api/lane_test.go` · `readLane` doc | 헬퍼 이름과 반환값이 그대로 말한다 |
| `control-plane/internal/api/session_routes_tenancy_test.go` · `sessionRoutePrefix` doc | 상수 이름이 말하는 그대로 |
| `control-plane/internal/api/steer_test.go` · `steerServer` doc | 가짜의 정체가 이름과 본문 그대로 말한다 |
| `control-plane/internal/api/steer_test.go` · AC-J9 시나리오 | AC-J9 축자가 말하는 그대로 — 테스트 이름과 단언이 이미 말한다 |
| `control-plane/internal/service/auto_archive.go` · `autoArchiveRenewBefore` doc | 상수 이름과 타입(`time.Duration`)이 말하는 그대로 — 재서명 기준의 재진술 |
| `control-plane/internal/service/auto_archive.go` · `RefreshAutoArchiveTargets` doc | 「유효한 URL 을 가진 살아 있는 pod 을 유지한다」는 함수 이름이 말하는 그대로이고 「idle reaper 가 부른다」는 호출 사실이다 |
| `control-plane/internal/service/auto_archive.go` · `ReconcileLostPod` doc | 「`handleLostPod` 를 세션 하나에 적용한다」는 이름과 본문이 말하는 그대로이고 「idle reaper 를 위해」는 호출 사실이다 |

## 무엇을 유지했는가

유지는 **같은 사유를 공유하는 묶음**으로 적었다 — 파일·심볼 단위로 묶고 각 묶음에 필요 사유 한
문장을 댔다. 제거와 같은 밀도로 다시 확인했다 — 「유지를 일괄 처리하지 않는다」는 비대칭 비용
규칙을 지키기 위해서다.

| 묶음 | 유지 이유 |
| --- | --- |
| `control-plane/cmd/control-plane/repo_access.go` · `repoAccessDBPath` doc | 경로가 **왜 설정되지 않는가**(배포가 그 자리에 볼륨을 마운트하고 마운트가 없으면 기동이 죽는다)는 배포 사실 — 코드에 없다 |
| `control-plane/cmd/control-plane/repo_access.go` · `repoAccessConfig` doc | 「관리 화면에 사인인 자체가 없다 — 문은 배포의 인그레스(Authelia forward-auth)다」는 코드에 없는 사실이다 |
| `control-plane/cmd/control-plane/repo_access.go` · `helperURL` doc | 기본값의 **출처 매니페스트**를 가리킨다 — 그 출처는 코드에 없다 |
| `control-plane/cmd/control-plane/repo_access.go` · 타입 nil 서술 | 「타입 있는 nil 은 핸들러의 nil 검사를 무력화한다」는 이유 — Go 의 typed nil 함정이 코드 형태만으로는 보이지 않는다 |
| `control-plane/cmd/control-plane/repo_access_test.go` · 시나리오 | 「설정 없이 켜면 목록이 사라지는 자리를 만들어서 안 된다」는 실패 모드의 이유를 고정한다 |
| `control-plane/internal/adapter/agent/auto_archive.go` · 세 doc | 경로가 **data-plane 과 맞춰져야 한다**는 동기 계약과 URL 수명·서명 헤더 계약은 두 저장소 경로 사이에만 있다 |
| `control-plane/internal/adapter/agent/lane_test.go` · 시나리오 묶음 | 레인이 **경로 접두사 하나뿐**이어야 하는 이유(AC-N11)와 오타가 엉뚱한 대화로 가지 않는 이유를 고정한다 |
| `control-plane/internal/adapter/agent/stub_lane.go` · 묶음 doc | 스텁이 **레인마다 버퍼를 따로 두고** 부모 레인을 파드 자신의 버퍼와 같게 두어야 「레인 없는 호출이 예전과 같은 곳에 닿는다」가 관찰 가능한 성질이 된다 |
| `control-plane/internal/adapter/agent/work.go` · 파일 doc | 읽기 경로에 **SQL 이 없고** 읽기가 세션을 바꾸지 않으며, 옛 이미지가 404 로 답하는 것을 「비어 있음」과 구별하는 이유를 준다 |
| `control-plane/internal/adapter/agent/work.go` · `CreateReviewAnswer` doc | 슬롯이 201 과 200 을 나누는 이유(같은 단어의 재저장)와 **상태가 본문의 플래그보다 권위**인 이유(필드 이름이 바뀌면 조용히 첫 저장이 된다)는 코드에 없다 |
| `control-plane/internal/adapter/agent/work.go` · `workWriteError` doc | 슬롯의 오류 코드가 상태와 일대일로 대응하지 않아 **다음 행동이 오류마다 다르다**는 사실과 그 대응표 |
| `control-plane/internal/adapter/agent/work.go` · 계측 주석(18줄 · main 신규분) | span 이 **경로로 이름 붙는 이유**(URL 의 IP 는 안정적이지 않고 질의는 커서를 담는다), **헤더를 주입해 나중에 데이터 평면이 같은 트레이스 안에 들어가게 하려는 이유**, **decode 를 따로 재는 이유**(Do 는 헤더가 오면 끝나므로 느린 페이지 생성이 decode 시간으로 보일 때가 있다), **오류를 감싼 이유**(Do 의 오류는 커서까지 통째로 인용한다), **상태만으로 span 을 실패 처리하고 본문 메시지는 남기는 이유**(본문은 응답 바디라 커서·작업 id 를 커서가 남기는 트레이스에 넣으면 안 된다) — 계측이 왜 그렇게 생겼는지 코드 형태만으로는 보이지 않는다 |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` · 두 doc | 서명 URL 이 **자격증명보다 먼저 죽어야 한다**는 수명 계약과, 체크섬 없는 픽스처가 왜 업로드를 못 맞추는지 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `isMissingObject` doc | S3 는 **목록 권한이 없으면 없는 키에도 403 을 준다**는 외부 시스템의 문서화되지 않은 동작 — 코드에 없다 |
| `control-plane/internal/adapter/configmap/writes_only_here_test.go` · 제약 C5 | 세션 레코드가 **이 패키지의 Store 를 통해서만** 써져야 하는 제약과 CAS·Lease 를 우회하면 무엇이 깨지는지 |
| `control-plane/internal/adapter/k8s/drop.go` · audience·동기 doc | drop 토큰의 audience 가 **apiserver 기본 audience 가 아니다**는 계약과 data-plane 환경변수와의 동기점 |
| `control-plane/internal/adapter/k8s/repo_access.go` · audience·동기 doc | 저장소 접근 토큰의 audience 계약과 data-plane 과의 동기점 — 두 저장소 경로 사이에만 있다 |
| `control-plane/internal/adapter/k8s/shell_security.go` · 세 doc | **루트 파일시스템을 쓰기 가능으로 두는 이유**(셸 사용이 `/tmp` 에 쓴다)와 fsGroup 로 상태 디렉터리 소유권을 잡는 이유 — 컨테이너 런타임 제약 |
| `control-plane/internal/adapter/k8s/workload_pod_profile_test.go` · 제약 C6 | 워크로드 타입 이름을 **한 파일만** 허용한다는 제약과 새 타입이 프로필 한 줄이어야 하는 이유 |
| `control-plane/internal/api/lane.go` · 파일 doc | 레인이 **두 번째 세션 자원이 아니라 매개변수**인 이유와, 읽기가 세션을 깨우지 않아야 하는 이유(422) |
| `control-plane/internal/api/lane_test.go` · 시나리오 묶음 | 레인 주소가 **실제 HTTP 경로에서만** 성립한다는 이유와 읽기가 스냅샷을 깨우지 않아야 하는 계약 |
| `control-plane/internal/api/session_routes_tenancy_test.go` · 제약 C7 | 세션을 명명하는 **모든** 경로가 테넌트 검사 뒤에 등록돼야 하는 제약과, 본문까지 비교해야 하는 이유(스킵한 경로도 자기 이유로 404 를 낼 수 있다) |
| `control-plane/internal/api/steer_test.go` · 시나리오 묶음 | 레인이 없는 메시지·오타·빈 티켓의 거부가 **서버 경계**에서 이뤄져야 하는 이유와, 레인 없이 넘기면 모니터 레인이 일반 입력으로 열린다는 위험 |
| `control-plane/internal/repoaccess/stored_format_test.go` · 제약 C2 묶음 | **이전 이미지가 쓴 허용목록을 그대로 읽어야 한다**는 제약과, 픽스처를 재생성·삭제하면 그 제약이 증명되지 않는다는 이유 |
| `control-plane/internal/service/auto_archive.go` · `AutoArchives` doc | **pod 가** 서명된 URL 로 세션 아카이브 키에 직접 올리고 그것을 객체의 writer 로 이름 붙인다는 계약 — 인터페이스 시그니처에 없고 이걸 모르면 중간 hop 을 지운다 |
| `control-plane/internal/service/auto_archive.go` · `WithAutoArchives` doc | 옵션은 **아카이브 게이트가 켜진 타입에만** 자동 아카이브를 붙인다 — 타입별 게이트가 다른 파일에 있어 시그니처로는 보이지 않는다 |
| `control-plane/internal/service/auto_archive.go` · `autoArchiveRepushAfter` doc | **컨테이너 재시작으로 에이전트가 URL 을 잃는** 때문에 이미 유효한 URL 을 다시 민다 — 이름만으로는 재전송이 만료 때문인지 분실 때문인지 알 수 없다 |
| `control-plane/internal/service/auto_archive.go` · `armAutoArchive` doc | 기존 URL 의 남은 수명이 `autoArchiveRenewBefore` 이하일 때만 새로 서명한다 — 언제 재서명하는지는 호출부만으로 알 수 없다 |
| `control-plane/internal/service/auto_archive.go` · `disarmAutoArchiveBestEffort` doc | URL 을 회수하지 않으면 pod 이 **같은 상태를 두 번** 올린다 — 「best effort」가 무엇을 포기하는지는 코드에 없다 |
| `control-plane/internal/service/auto_archive.go` · Debug 로그 주석 | AC-B5 이전에 만들어진 pod 은 매 스캔 푸시를 거부한다 — 그 증상이 왜 나타나고 왜 Debug 레벨인지 코드만으로는 안 보인다 |
| `control-plane/internal/service/auto_archive.go` · `recordAutoArchiveOnDelete` doc | 삭제된 세션의 manifest 가 **곧 올라갈** 아카이브를 가리키고, 스냅샷이 커밋되면 그 아카이브가 대체값으로 남는다 — 순서가 뒤집히면 삭제 시점에 옛 키를 잃는다 |
| `control-plane/internal/service/auto_archive.go` · `lostPodSuperseded` doc | 표식이 뜻하는 것이 「pod 이 사라짐」이 아니라 **호출자가 레코드를 읽은 뒤 세션이 다른 곳으로 옮겨 갔다**임 — 이 구별이 없으면 살아 있는 세션을 종료한다 |
| `control-plane/internal/service/auto_archive.go` · `stillRunsIn` doc | frozen·다른 곳에서 복원됨·스냅샷 커밋 세 가지는 **유일한 복사본**이 아니라 pod 이 사라져도 잃는 게 없다 — 이 세 가지를 제외하지 않으면 pod 을 성급하게 종료한다 |
| `control-plane/internal/service/auto_archive.go` · `handleLostPod` doc | 넘겨받은 `sess` 는 **최신이 아닐 수 있어** Lease 아래에서 레코드를 다시 읽고 그 기준으로 결정한다 — 오래된 레코드로 판단하면 살아 있는 세션을 종료한다 |
| `control-plane/internal/service/auto_archive.go` · `adoptAutoArchive` doc | 키에 **옛 스냅샷** 이 남아 있는 경우(업로드가 닿지 않음)에도 false 를 돌려주고 아무것도 바꾸지 않는다 — 그 구분이 없으면 옛 스냅샷을 새 세션의 아카이브로 굳힌다 |

## 남은 몫

이 슬라이스가 가져간 뒤에도 원장 L 표에는 미판정 행이 남아 있다. 다음 판정 슬라이스가 그중
한 덩어리를 가져간다 — 정의 「판정 슬라이스」의 규칙대로다.

이번 슬라이스에서 **열린 PR 이 건드리는 덩어리**(예: `control-plane/internal/adapter/configmap/stored_format_test.go`
— PR #342) 는 가져가지 않았다.
