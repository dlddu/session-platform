# 2026-12-10 — control-plane 작업·레인·아카이브 축 주석 필요성 판정 (rct_20261110-0001)

`tbm_session-platform-comment-necessity` 의 판정 슬라이스다. 2026-11-10 트리거가 만든 원장 신규
10행 중 이번 PR로 닿을 수 있는 행(`control-plane/internal/service/create_detached_test.go`)과, 그
옆에 놓인 **세션 작업 기록(work)·레인(lane)·자동 아카이브·저장소 접근·GitHub 자격증명** 축의
26개 행을, 모델 정의 「판정 슬라이스」의 예산(400줄) 안에서 **400줄**을 통째로 읽어 판정했다.

**판정 결과 — 400줄 판정, 제거 103 · 유지 297.**

이 패스는 **주석이 아닌 줄의 내용을 하나도 바꾸지 않았다** — 제거는 전부 주석 줄에서만 일어났고,
남은 코드 변경은 `gofmt` 의 필드 정렬(공백뿐) 두 줄뿐이다.

`.github/workflows/` 네 행(L 202줄)과 E 표면 두 행은 **이번 PR 로 push 할 수 없어** 이 슬라이스에서
빼렸다(사유는 저장소 소유자에게 갔다 — `rct_20261108-0001` 이 같은 제약으로 같은 행들을 뺀 바 있다).
남은 L 미판정 잔여와 D·E 표면은 정의 「판정 슬라이스」의 다음 덩어리가 가져간다.

## 무엇을 제거했는가

지배 형태는 셋이다 — **AC·문서의 사본**(AC-N9·AC-N10·AC-N11·AC-N16·AC-E2·AC-E10·AC-B4·AC-B5·AC-C5
축자를 인용한 서술), **선언·코드 재진술**(doc 의 첫 문장이 함수·필드 이름이 말하는 그대로),
**작업 흔적**(리뷰가 뭘 봤다는 서술 · 「any more」 식의 이력).

| 자리 | 제거한 이유 |
| --- | --- |
| `control-plane/cmd/control-plane/repo_access.go` · `dbPath` | 「`repoAccessDBPath` 밖의 값」은 필드 이름과 대입문이 그대로 말한다 — 선언 재진술 |
| `control-plane/cmd/control-plane/repo_access.go` · `internalURL` | 「헬퍼 파드가 이 컨트롤 플레인에 닿는 길」은 필드 이름·대입문과 AC-H3 축자가 말하는 그대로 |
| `control-plane/cmd/control-plane/repo_access_test.go` · 시나리오 주석 | 「이제는 사인인 설정이 필요 없다」는 AC-H2 재진술이고 「any more」는 작업 흔적 |
| `control-plane/internal/adapter/agent/github_credentials_test.go` · 시나리오 주석 | AC-E10 축자가 말하는 그대로 — 테스트 이름과 단언이 이미 말한다 |
| `control-plane/internal/adapter/agent/work.go` · `WorkTasks` doc | 함수 이름이 말하는 그대로 |
| `control-plane/internal/adapter/agent/work.go` · `WorkMonitor` doc | 담기는 세 가지와 「파라미터가 없다」는 타입·서명이 그대로 말한다 — 「누구 else's 세션으로 겨냥할 수 없는 읽기」는 결론의 반복이다 |
| `control-plane/internal/adapter/agent/work.go` · `WorkTurns` doc | 페이지의 방향과 `openOnly` 의 좁힘은 시그니처와 필드 이름이 그대로 말한다 |
| `control-plane/internal/adapter/archive/agent_checkpointer_test.go` · 두 시나리오 | AC-B5 축자 + 테스트 이름이 말하는 그대로 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `PutManifest` doc | 「manifest 를 덮어써서 항상 최신 스냅샷의 아카이브를 가리킨다」는 함수 이름과 AC-B4 축자가 말하는 그대로 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `GetManifest` doc | 「없으면 `session.ErrNotFound`」는 서명과 반환값이 그대로 말한다 |
| `control-plane/internal/adapter/k8s/drop.go` · `addDrop` doc | 「세션 MCP 컨테이너에만 준다」는 컨테이너 이름이 코드 그대로 말한다 |
| `control-plane/internal/adapter/k8s/memory_tier.go` · `scaledMemory` doc | 「기준 × 등급, 1 미만은 1」은 식이 그대로 말한다 |
| `control-plane/internal/adapter/k8s/repo_access.go` · `addRepoAccess` doc | 주는 것 두 가지가 대입문 그대로 |
| `control-plane/internal/adapter/k8s/session_db_test.go` · AC-N6 시나리오 | AC-N6 축자가 말하는 그대로 |
| `control-plane/internal/adapter/k8s/session_db_test.go` · 「두 번째 레인이 없는 타입」 | 조건문 분기가 그대로 말한다 |
| `control-plane/internal/api/github_credentials_test.go` · 시나리오 주석 | AC-E10 축자가 말하는 그대로 |
| `control-plane/internal/api/lane.go` · `requestLane` doc | 「없는 레인은 대화 · 매니저의 것이 아닌 레인은 거절」은 한 줄 위임(`session.NormalizeLane`)이 그대로 말하고 괄호의 포인터도 남기지 않는다 |
| `control-plane/internal/api/work.go` · `listWorkTasks` doc | 담기는 필드 목록은 타입이 그대로 말한다 |
| `control-plane/internal/api/work_monitor_test.go` · 분류 시나리오 | 분류 결과는 코드가 그대로 말한다 |
| `control-plane/internal/api/work_monitor_test.go` · 「읽기는 GET 이다」 | 메서드와 라우트가 그대로 말한다 |
| `control-plane/internal/api/work_test.go` · `workFixture` doc | 「리뷰가 봤던 상태」는 작업 흔적이고 픽스처의 모양은 코드가 그대로 말한다 |
| `control-plane/internal/api/work_test.go` · 이전 이미지 슬롯 상태 | AC-N13 축자가 말하는 그대로 |
| `control-plane/internal/api/work_test.go` · 단언 네 곳 | 빈 페이지·필드 도달·`open=true`·커서 — 단언문이 그대로 말한다 |
| `control-plane/internal/api/work_test.go` · 상태 필터 시나리오 | 단언과 도메인이 그대로 말한다 |
| `control-plane/internal/api/work_test.go` · 「작업 기록을 남기지 않는 타입」 | 단언문 그대로 |
| `control-plane/internal/api/work_test.go` · `open=true` 최신순 축소 | `listWorkTurns` doc 의 사본 |
| `control-plane/internal/helperauth/helperauth_test.go` · `reviewing` doc | 가짜의 정체가 이름과 본문 그대로 말한다 |
| `control-plane/internal/repoaccess/store.go` · `Add` doc | 「넣는다 · 이미 있으면 `created=false`」는 서명과 분기 그대로 |
| `control-plane/internal/repoaccess/store.go` · `Requests` doc | 「대기 중인 요청을 오래된 순으로」는 서명과 코드가 그대로 말한다 |
| `control-plane/internal/service/auto_archive.go` · `WithAutoArchives` doc | 「아카이브 게이트가 켜진 타입마다」는 조건문과 AC-B5 축자가 말하는 그대로 |
| `control-plane/internal/service/auto_archive.go` · `autoArchiveRenewBefore` doc | 「남은 수명이 이 값 이하이면 새로 발급」은 비교문이 그대로 말한다 |
| `control-plane/internal/service/auto_archive.go` · `armAutoArchive` doc | 「유효한 URL 이 남아 있으면 재사용」은 분기가 그대로 말한다 |
| `control-plane/internal/service/auto_archive.go` · `RefreshAutoArchiveTargets` doc | 「살아 있는 파드마다 유효한 URL 을 유지」는 함수 이름·본문이고 「유휴 재aper 가 부른다」는 호출부가 그대로 말한다 |
| `control-plane/internal/service/auto_archive.go` · `handleLostPod` doc | AC-C5·AC-B5 축자가 말하는 그대로 |
| `control-plane/internal/service/auto_archive.go` · `ReconcileLostPod` doc | 「하나의 세션에 `handleLostPod` 적용」은 본문과 시그니처 그대로 |
| `control-plane/internal/service/auto_archive_test.go` · 가짜 넷(`autoAgent`·`memAutoArchives`·`write`·`restoreRecorder`) | 가짜의 정체가 이름·타입·본문 그대로 말한다 |
| `control-plane/internal/service/auto_archive_test.go` · AC-B5·AC-B4·AC-C5 시나리오 열일곱 줄 | AC 축자가 말하는 그대로 — 정본은 서비스 쪽 `auto_archive.go` 의 doc 이다 |
| `control-plane/internal/service/github_credentials_test.go` · 시나리오 주석 | AC-E10 축자가 말하는 그대로 |
| `control-plane/internal/service/questions_test.go` · `questioningAgent` doc | 가짜의 정체가 이름과 본문 그대로 말한다 |
| `control-plane/internal/service/questions_test.go` · AC-E2 시나리오 | AC-E2 축자가 말하는 그대로 |

## 무엇을 유지했는가

유지는 **같은 사유를 공유하는 묶음**으로 적었다 — 파일·심볼 단위로 묶고 각 묶음에 필요 사유 한
문장을 댔다. 제거와 같은 밀도로 다시 확인했다 — 「유지를 일괄 처리하지 않는다」는 비대칭 비용
규칙을 지키기 위해서다.

| 묶음 | 유지 이유 |
| --- | --- |
| `control-plane/cmd/control-plane/memory_placement.go` · 두 파서 doc | 두 env 이름(`SESSION_HIGH_MEMORY_NODE_SELECTOR`·`SESSION_HIGH_MEMORY_TOLERATIONS`)이 **이 파일 밖 어디에도 없다** — 이 두 주석이 유일한 기록이라 지우면 배포 설정의 이름을 되찾을 길이 없다 |
| `control-plane/cmd/control-plane/repo_access.go` · `repoAccessDBPath` doc | 경로가 **왜 설정되지 않는가**(배포가 그 자리에 볼륨을 마운트하고 마운트가 없으면 기동이 죽는다)는 배포 사실 — 코드에 없다 |
| `control-plane/cmd/control-plane/repo_access.go` · `repoAccessConfig` doc | 「관리 화면에 사인인 자체가 없다 — 문은 배포의 인그레스(Authelia forward-auth)다」는 코드에 없는 사실이다 |
| `control-plane/cmd/control-plane/repo_access.go` · `helperURL` doc | 기본값의 **출처 매니페스트**(`deploy/base/service.yaml`)가 코드에 없다 |
| `control-plane/cmd/control-plane/repo_access.go` · 타입 nil 주석 | **왜 typed nil 을 쓰지 않는가**(핸들러의 nil 검사가 헛돌게 된다)는 코드 형태로는 보이지 않는다 |
| `control-plane/cmd/control-plane/repo_access_test.go` · 고정 경로 시나리오 | 「볼륨이 없으면 켜서는 안 된다」는 테스트가 지켜야 할 계약 — 실패하면 목록이 컨테이너 파일시스템에 남는다 |
| `control-plane/internal/adapter/agent/auto_archive.go` · `AutoArchiveTargetPath` doc | **data-plane 의 짝 상수와 맞춰야 하는 동기화 지점**이 여기에 있다 — 레포 안 다른 곳에서 복원되지 않는다 |
| `control-plane/internal/adapter/agent/auto_archive.go` · `SetAutoArchiveTarget` doc | **서명 URL 이 어떤 헤더를 덮는지**(범위 밖이면 검증이 빈틈난다)는 서명에 보이지 않는다 |
| `control-plane/internal/adapter/agent/auto_archive.go` · `ClearAutoArchiveTarget` doc | **왜 회수 전에 URL 을 가져가야 하는가**(파드가 같은 상태를 두 번 아카이브하지 않게)는 호출 순서에서만 드러난다 |
| `control-plane/internal/adapter/agent/work.go` · 파일 헤더 | 「이 경로에 SQL 이 없다」·「404 를 unsupported 로 말하는 이유(빈 페이지는 「할 일 없다」는 거짓말이 된다)」·「모니터 레인으로 넘기는 것은 이 클라이언트가 하지 않는다」는 **경계 계약** — PRD 와 코드 어느 쪽에도 이 형태로는 없다 |
| `control-plane/internal/adapter/agent/work.go` · 경로 동기화 doc | data-plane 의 네 상수와 맞춰야 하는 **동기화 지점** |
| `control-plane/internal/adapter/agent/work.go` · 커서 0 doc | **값이 0 이어도 보내는 이유**(존재 자체가 최신순을 묻는 신호다)는 코드가 말하지 않는다 |
| `control-plane/internal/adapter/agent/work.go` · `CreateWorkRequest` doc | **201 과 200 의 구분**(같은 말을 다시 보낸 호출자가 답을 못 봤을 때 구별할 수 있어야 한다)이 코드가 아니라 계약에 있다 |
| `control-plane/internal/adapter/agent/work.go` · 상태와 본문의 관계 doc | **본문의 플래그만 믿으면 필드 이름이 바뀌는 날 모든 저장이 첫 저장이 된다** — 방어 방향이 코드에 없다 |
| `control-plane/internal/adapter/agent/work.go` · `workWriteError` doc | **슬롯의 오류 코드가 상태 코드와 일대일이 아니다**(409 하나로 판단하면 재시도해야 할 것과 다시 읽어야 할 것을 헷갈리게 된다) |
| `control-plane/internal/adapter/agent/work.go` · 상태 폴백 doc | **이미지가 모르는 코드일 때 상태로 떨어진다**(사이드카를 못 만난 경우까지) — 폴백의 이유가 코드에 없다 |
| `control-plane/internal/adapter/agent/work.go` · `readWork` doc | **409 는 마이그레이션이 DB 를 잡고 있는 상태**(재시도지 실패가 아니다)와 **404 를 라우트와 미존재로 못 가른다**는 사실 |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` · 두 시나리오 | **캐시 만료가 진짜 만료보다 이른 이유**(서명 자격증명이 먼저 죽는다)와 **경로 방식·체크섬 없는 서명**이라는 S3 계약 |
| `control-plane/internal/adapter/checkpointstore/manifest.go` · `isMissingObject` doc | **S3 는 목록 권한이 없으면 없는 키에도 403 으로 답한다** — 외부 시스템의 문서화되지 않은 동작이며, 여기 없으면 「없음」으로 오독된다 |
| `control-plane/internal/adapter/k8s/drop.go` · 파일 헤더 | 「워크로드 파드는 drop 에 닿지 않고 토큰도 받지 않는다」는 **보안 경계** — 워크로드 컨테이너 쪽에서 복원되지 않는다 |
| `control-plane/internal/adapter/k8s/drop.go` · `DropTokenAudience` doc | **apiserver 기본 audience 토큰이 아니라면 drop 은 apiserver 를 부를 수 없다**는 함정 |
| `control-plane/internal/adapter/k8s/drop.go` · `WithDropURL` doc | **비우면 기능이 꺼진다**(토큰이 투영되지 않아 도구가 오르지 않는다) — 빈 값의 의미가 코드에 없다 |
| `control-plane/internal/adapter/k8s/memory_tier.go` · `WithHighMemoryPlacement` doc | **배치는 클러스터의 말**(어떤 노드가 큰 요청을 받을지, 중단 가능 용량에서 멀리할지는 클러스터가 정한다)과 **헬퍼 파드는 옮기지 않는다**(세션 상태가 없고 작다) |
| `control-plane/internal/adapter/k8s/repo_access.go` · 파일 헤더 | **허용목록 밖 요청을 접수하고 토큰을 만드는 흐름, 워크로드 파드까지는 닿지 않는다**는 경계 |
| `control-plane/internal/adapter/k8s/repo_access.go` · 동기화 doc | data-plane 의 두 env 이름과 맞춰야 하는 **동기화 지점** |
| `control-plane/internal/adapter/k8s/repo_access.go` · `RepoAccessTokenAudience` doc | **컨트롤 플레인이 그 토큰을 apiserver 에 재사용할 수 없다**는 이유 |
| `control-plane/internal/adapter/k8s/repo_access.go` · `WithRepoAccess` doc | **비우면 기능이 꺼진다**(토큰이 투영되지 않는다) |
| `control-plane/internal/adapter/k8s/session_db_test.go` · AC-N11 시나리오 | **레인들은 리스너 하나를 공유하고 레인은 경로 접두사다** — 사이드카가 옆 대화만 깨울 수 있는 구조의 이유 |
| `control-plane/internal/adapter/k8s/session_db_test.go` · 모니터 대화 시나리오 | **사이드카가 그 위치를 알면 손대지 말아야 할 트리에 쓸 수 있다**는 격리 이유 |
| `control-plane/internal/adapter/k8s/shell_security.go` · 세 doc | **셸 사용자 이름이 data-plane/Dockerfile 의 `session` 계정과 같아야 한다**·**루트 파일시스템을 쓰기 가능하게 두는 이유**(state 는 EmptyDir 에 있지만 셸은 `/tmp`·`/var/tmp` 에 쓴다)·**fsGroup 이 필요한 이유**(state EmptyDir 와 복구로 이름을 바꾸는 작업의 소유자가 셸 사용자 그룹이어야 한다) |
| `control-plane/internal/api/lane.go` · 파일 헤더 | **두 번째 세션도 두 번째 라우트도 없다**(레인은 세션 읽기·쓰기·스트림의 파라미터이고 기본값은 대화)와 **이 쌍을 켠 배포에서 옛 호출자가 그대로 닿는다**는 하위 호환 계약 |
| `control-plane/internal/api/lane.go` · `laneParam` doc | **경로 세그먼트가 아니라 쿼리·본문 필드인 이유**(레인은 독립 자원이 아니다) |
| `control-plane/internal/api/lane.go` · `listSessionLanes` doc | **읽기만 하는 계약**(스냅샷을 복원하지 않고 접근으로도 세지 않는다)과 **동결 세션은 422 로 답한다**(읽는 자가 파드를 깨우면 안 된다) |
| `control-plane/internal/api/work.go` · 파일 헤더 | **두 라우트 모두 읽기이고 수동적**(세션을 깨우지 않는다) — 「작업을 열어도 세션이 깨어나지 않는다」는 계약 |
| `control-plane/internal/api/work.go` · `listWorkTurns` doc | **before_turn_id 가 0 이어도 존재해야 한다**(최신순을 묻는 신호)와 **기본이 오래된 순**(기록을 접는 순서) |
| `control-plane/internal/api/work.go` · 양쪽 경계 doc | **양쪽 경계를 함께 주면 거절한다**(반대쪽 끝을 고르면 질문을 안 페이지에 답한다) |
| `control-plane/internal/api/work.go` · `readWorkMonitor` doc | **이 라우트는 경로의 세션 id 로만 겨눈다**(다른 사람의 세션을 겨눌 수 없다) |
| `control-plane/internal/api/work.go` · `createWorkRequestReq` doc | **작업은 경로에 있고 본문이 다른 작업을 가리킬 수 없다** |
| `control-plane/internal/api/work.go` · `ChoiceTurnID` doc | **슬롯이 지나간 턴의 선택을 거절한다**(열려 있던 화면이 이미 묻지 않는 질문에 답하지 못하게) |
| `control-plane/internal/api/work.go` · `createWorkRequest` doc | **작업 필드를 쓰지 않는다**(슬롯이 턴을 붙이므로 같은 작업 갱신 밑에서 뺏지 않는다)·**요청이 처리되었다고 답하지 않는다**(턴 끝이 말한다)·**저자는 경계에서 파생한 기록일 뿐**(도구·승인·머지를 허락하지 않는다) |
| `control-plane/internal/api/work.go` · 200/201 doc | **같은 말의 재저장과 첫 저장을 구분해 돌려주는 이유**(답을 못 본 호출자가 스스로 턴을 비교하지 않아야 한다) |
| `control-plane/internal/api/work.go` · `workLimit` doc | **범위를 벗어나면 잘라내지 않고 거절한다**(호출자가 자기가 물은 페이지가 아닌 페이지를 받지 않게) |
| `control-plane/internal/api/work_monitor_test.go` · 시나리오 여섯 | **빈 큐와 「모니터가 따라잡았다」는 다르고**(모니터가 없다)·**관측되지 않은 레인과 쉬는 레인의 구분**·**세 결과가 세 단어로 온다**·**패널은 읽기만 한다**(프롬프트를 넣으면 한 번만 해야 할 일이 두 번 되는 길이 생긴다)·**쌍은 여전히 존재하고 관측만 없다**(없는 쌍으로 보고하면 깨진 모니터가 세션 모양에 숨는다)·**두 표면이 같은 쌍에 대해 다르게 말할 수 있다**(읽는 사람이 어느 쪽이 맞는지 알 수 없다) |
| `control-plane/internal/api/work_test.go` · 여덟 묶음 | **원장 라우트는 설명도 완료 기준도 턴 내용도 실을 수 없다**(앱이 작업의 존재가 아니라 내용을 보여줘야 한다)·**빈 문자열이 아니라 null**(비어 있지 않다는 척하지 않게)·**이전 이미지가 쓴 교환이 이 세션의 글로 보이지 않게**·**모르는 id 에 빈 페이지를 주면 「아직 아무 일도 없었다」로 읽힌다**·**범위 밖·도메인 밖은 빈 페이지가 아니라 거절**·**옛 단어를 여전히 받는다**(옛 단어여서 400 으로 답하지 않는다)·**미배정 작업만 보는 방법이 값 하나에 묶여 있다**·**읽기가 쓰기로 바뀌지 않는다**·**한 번의 호출로 최신 교환이 위에 오르고 커서가 뒤로 가며 과거까지 중복·누락 없이 닿는다**·**커서는 페이지의 가장 오래된 id**·**경계가 없으면 최신순**·**두 경계를 함께 주면 거절** |
| `control-plane/internal/repoaccess/store.go` · 다섯 묶음 | **단일 복제본이 소유하는 SQLite 한 파일**(AC-H1 이 예외인 이유)·**GitHub 의 소유자·저장소 이름은 대소문자를 가리지 않는다**(외부 시스템의 성질)·**journal_mode 를 rollback 기본값으로 둔다**(운영에서 파일이 네트워크 파일시스템에 있어 WAL 의 공유 메모리 인덱스가 안전하지 않다)·**같은 세션의 같은 저장소 재요청은 첫 것을 돌려준다**(도는 에이전트가 대기열을 부순다)·**승인 하나가 그 저장소의 대기 요청을 모두 지운다**(다 같은 것을 물었기 때문) |
| `control-plane/internal/service/auto_archive.go` · 일곱 묶음 | **파드가 서명된 URL 로 세션의 아카이브 키에 곧장 올리고 스스로를 writer 로 남긴다**는 구조·**컨테이너 재시작으로 URL 을 잃은 에이전트를 위해 유효한 URL 을 다시 보낸다**·**커밋된 스냅샷 뒤 회수 전에 URL 을 가져가는 이유**(URL 을 남긴 파드는 같은 상태를 중복 아카이브한다)·**AC-B5 이전에 만들어진 파드는 매 스캔의 푸시를 거절한다**·**삭제된 세션의 manifest 가 곧 쓸 아카이브를 가리키고 마지막 스냅샷의 아카이브는 폴백으로 남는다**·**키에 옛 스냅샷만 남아 있는 경우(파드의 업로드가 닿지 않은 경우)는 그대로 두고 아무것도 바꾸지 않는다**·**커밋된 스냅샷은 이미 내구성이 있다 — 복구가 그걸 다 쓴다** |
| `control-plane/internal/service/auto_archive_test.go` · 파드 소멸 시나리오 | **스팟 회수가 파드를 가져가는 방식 그대로** — 테스트가 재현하는 상황의 정체 |
| `control-plane/internal/service/create_detached_test.go` · 네 시나리오 | **호출자가 중간에 떠나도 프로비저닝을 끊지 않는다**(프록시 타임아웃 등) — 세션은 저장소에 남고 다음 호출이 그를 찾는다. 복구·온디맨드 스냅샷도 같다 |

## 남는 것 / 다음에 열릴 자리

- **`.github/workflows/` 네 행(L 202줄)·E 표면 두 행(6줄)** — 이 GitHub App 설치 토큰에 `workflows`
  권한이 없어 GitHub 가 push 를 거부한다(`refusing to allow a GitHub App to create or update workflow
  ... without 'workflows' permission`). 이번 PR 로 그 여섯 행을 건드릴 수 없다 — 자격 증명에
  `workflows` 권한을 준 저장소 소유자가 풀어야 한다.
- **남은 L 미판정** — 정의 「판정 슬라이스」가 정한 다음 판정 슬라이스가 가져간다. 이번에 판정한
  26개 행 밖에 아직 `—` 인 행이 남고, 그중 이번 트리거(2026-11-10)가 만든 행도
  `data-plane/cmd/agent/credential_proxy_failure_test.go` · `deploy/overlays/preview/kustomization.yaml` ·
  `deploy/overlays/prod/kustomization.yaml` 세 행이 여기에 든다.
- **D·E 표면 전체** — D 179줄/5행 · E 137줄/47행. 이번 슬라이스는 L 표면만 가져갔다.