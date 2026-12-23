# 미점유 풀(E 표면·신규 L 행) 주석 필요성 판정 (2026-12-13 · 2026-12-22 재판정)

원장 **L 표 1개 행 · E 표 7개 행** — 합계 **42줄** — 에 필요성 시험을 돌렸다.
결과는 **제거 39줄 · 유지 3줄**.

이 슬라이스는 **남아 있던 미점유 풀 전체**다. 같은 모델의 열린 형제 task 67건이 이미 자기 축을
들고 있고(열린 PR 138건), 남은 행 중 **열린 PR 이 실제로 건드리는 파일**의 행은 definition
「판정 슬라이스」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 뺀다.
400줄 예산보다 **아래**에서 끝나는 사유는 「2026-12-22 재판정」 절에 적었다.

이 범위의 주석은 대체로 **바로 아래 코드·바로 옆 구현 파일의 doc 이 이미 말하는 것**이었다.
그래서 제거가 압도적으로 많았다. 남긴 세 줄은 **코드 형태만으로는 보이지 않는 사실**
때문이다 — 스트림 클라이언트의 timeout 부재, e2e 백엔드의 정적 env 키 인증, 그리고
스냅샷 뒤에 기준값을 잡는 순서.

범위(원장 행의 첫 파일 경로 사전순):

- `control-plane/internal/adapter/agent/` — `client.go` · `client_test.go`
- `control-plane/internal/adapter/checkpointstore/` — `store.go` · `store_test.go`
- `control-plane/internal/adapter/k8s/` — `orchestrator.go`
- `control-plane/internal/service/` — `manager_test.go` · `reaper.go`
- `data-plane/cmd/agent/` — `session_work_write_replies_test.go`

## 걷은 것 — 여덟 자리, 순 제거 39줄

| 자리 | 유형 | 이미 말하는 곳 (좌표) |
| --- | --- | --- |
| `session_work_write_replies_test.go` · `TestAVersionNineSlotSplitsItsReceipts` 머리의 v9 슬롯 분할 계약 단락 (6줄) | 구현 문서 재진술 | `data-plane/cmd/agent/session_work.go` 의 `splitWorkReceipts` doc(“the reclaim claims leave sp_work_receipts for sp_work_reclaim_claims, and what stays is renamed sp_work_write_replies … that is a refusal rather than a merge”)·`workSchemaVersionWriteReplies` doc(“write idempotency keeps its first answers under that name”·“shared the old table under a monitor-pod/ key”)·`workReclaimKeyPrefix` doc(“the two key spaces never met”) — 세 doc 이 이미 말한다 |
| `session_work_write_replies_test.go` · `task_put` 재호출 위의 “The reply written before the step still answers a retry.” (1줄) | 코드 재진술 | 같은 구현 파일의 `workSchemaVersionWriteReplies` doc(“manager work DB write idempotency keeps its first answers under that name”)과 `replayWorkWrite` doc(“the same request_id with the same arguments returns what was committed then”)이 이미 말한다 |
| `session_work_write_replies_test.go` · `TestAWriteReplyIdIsOnePerDatabase` 머리의 request_id 스코프 단락 (3줄) | 코드 재진술 | `replayWorkWrite` doc(“the same id with different arguments is a conflict rather than a second action”)·`replayWorkWrite` 안의 지문 계산(도구 이름과 인자를 함께 해시한다)·테스트 함수 이름(`TestAWriteReplyIdIsOnePerDatabase`)이 이미 말한다 |
| `client_test.go` · `fakeAgent` 구조체 필드의 여덟 주석 (8줄) | 코드 재진술 | 같은 파일 `fakeAgent.handler` 의 각 핸들러가 이미 말한다 — `POST /checkpoint`·`POST /restore`·`POST /checkpoint/abort`·`POST /plugins/refresh`·`POST /questions/{id}/answer` 는 “status 가 0 이 아니고 200 이 아니면 http.Error” 를, `POST /restore` 는 요청 본문을 읽어 담는 코드로 본문 방향을, `GET /scheduler` 는 “빈 본문이면 503” 을 말하고, `POST /checkpoint` 은 `Content-Type` 과 본문으로 아카이브를 돌려준다 |
| `store.go` · `Config` 의 `Bucket`·`Region`·`Prefix`·`SessionName`·`Endpoint` 필드 주석 (5줄) | 코드 재진술 | 같은 파일 `NewS3` 의 검증 분기(“checkpoint S3 store needs bucket and region”)와 세션 이름 기본값 적용, `newWithAPI` 의 접두사 기본값 적용, 그리고 `Endpoint` 분기 안쪽 주석(“An S3-compatible backend (MinIO in the e2e SUT)”)이 이미 말한다 |
| `store_test.go` · `TestNewS3_ValidatesConfig` 의 세 케이스 주석 (3줄) | 코드 재진술 | 같은 테스트의 복합 리터럴(`{Bucket: "b"}`·`{Region: "us-east-1"}`)이 무엇이 빠졌는지 보여주고, `NewS3` 의 검증 분기와 오류 문구가 요구 조건을 다시 말한다 |
| `orchestrator.go` · `StubOrchestrator` 의 네 map 필드 주석 (4줄) | 코드 재진술 | 같은 파일의 접근자 `WorkloadFor`·`ModelFor`·`PluginsFor`·`SpecFor` 가 매개변수 이름과 doc 으로 “키가 세션 ID 이고 값이 무엇인지”를 이미 말하고, `SessionPods` 타입 이름과 `session` 패키지의 `Session.WorkloadType`·`Session.Model` doc(“fixed at creation”)이 채워지지 않은 값을 이미 말한다 |
| `reaper.go` · `delete(r.failures, sess.ID)` 뒤 주석 (1줄) | 코드 재진술 | 같은 파일 `IdleReaper` 머리 doc(“it implements only the plain ‘idle >= maxIdle -> snapshot’ rule”)와 `failures` 필드 doc(“failures counts consecutive snapshot failures per session”)가 이미 말하고, `session.StateSnapshot` doc(“the workload has been archived and its pod reclaimed”)이 왜 실패 계수를 지우는지도 말해 준다 |

## 유지 — 필요 사유를 댄 자리

줄 수는 그 자리(묶음)이 차지하던 주석 줄 수다. 합계 3줄.

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `client.go` · `NewHTTPClient` 의 `stream` 클라이언트 (1줄) | 1 | 이 클라이언트에는 **전체 timeout 이 없다** — 아카이브 전송은 요청 ctx 로만 제한되고 큰 아카이브 전송을 전체 timeout 이 중간에 자르기 때문이다. 같은 구조체 안의 다른 클라이언트에는 30초 timeout 이 있는데 왜 이쪽만 다른지는 코드 형태만으로는 드러나지 않는다 |
| `store.go` · `Config.RoleARN` (1줄) | 1 | 역할 ARN 이 비면 **앰비언트 자격 증명**(인스턴스 프로필·IRSA·정적 env 키)으로 돌아가고, 그 가운데 **정적 env 키가 S3 호환 e2e 백엔드의 인증 수단**이라는 사실은 `NewS3` 의 분기만으로는 드러나지 않는다 — e2e 백엔드가 왜 env 키로 인증되는지 모르면 e2e 를 세울 수 없다 |
| `manager_test.go` · `stoppedBefore := len(orch.stopped)` (1줄) | 1 | 기준값을 **스냅샷 뒤**에 잡는 이유(스냅샷이 원래 파드를 이미 멈췄으므로 복구가 멈춘 파드는 딱 1대여야 한다) — 앞뒤가 바뀌면 바로 아래 단언의 `1` 이 틀린 기대값이 된다 |

## 원장 행의 처리 — 다섯 행은 지웠다

이 패스가 판정한 8개 행 중 **주석이 0줄이 된 다섯 행**(`session_work_write_replies_test.go` 의 L 행 ·
`client_test.go` · `store_test.go` · `orchestrator.go` · `reaper.go` 의 E 행)은 원장에서 **지웠다** —
원장 등재는 **그 표면에 주석이 있는 파일**의 것이고, 0줄 행을 남기면 등재와 실측이 어긋난다.
남은 세 행은 주석 줄이 남으므로 줄 수·지문·판정 칸을 갱신해 `완료` 로 적었다.
판정 사실 자체는 이 패스 파일이 기록한다.

## 2026-12-22 재판정 — 현재 main 을 합친 트리에서 다시 판정

이 패스의 첫 판정은 base `db86df3` 기준이었다. 그 뒤 main 이 `3a038a3`(#546)까지 68커밋
앞질러 갔고, 그 사이 `reaper.go` · `session_work_write_replies_test.go` 의 주석이 **바뀌었다**.
PR #406 이 현재 main 과 충돌해 머지되지 않는 상태였으므로, main 을 merge 커밋으로 얹고 두 파일의
충돌을 풀어 **합친 트리**에서 다시 판정했다. 이 절이 그 재판정의 기록이다.

**바뀐 자리 두 군데** — main 이 문장을 새로 쓴 두 곳은 앞선 판정이 본 것과 달라서 다시 읽었다:

- `session_work_write_replies_test.go` 머리의 분할 계약 단락 — main 이 “to version 10” 을
  “to the current version” 으로 고쳤고, “still replay” 를 “still replay, and the slot moves” 로
  늘렸다. **판정은 그대로 제거**다 — 말하는 내용은 여전히 `splitWorkReceipts`·`replayWorkWrite`·
  `workReclaimKeyPrefix` 의 세 doc 이 이미 말하는 분할 계약이고, “bare UID” 라는 유일한
  구체 항목도 `workReclaimKeyPrefix` doc(“the two key spaces never met”)이 이미 덮는다.
- `reaper.go` · `delete(r.failures, sess.ID)` 뒤 주석 — 앞선 판정이 본 `continue // already frozen`
  을 main 이 **`// frozen: whatever failed before is settled`** 로 갈아끼웠다. **판정은 제거**다 —
  “frozen” 은 `session.StateSnapshot` 의 재진술이고, “whatever failed before is settled” 은
  `delete(r.failures, sess.ID)` 가 말하는 그대로다. 앞선 판정이 같은 자리(`// already frozen`)를
  코드 재진술로 제거한 것과 같은 판단이고, definition 「사유를 한 문장으로 댈 수 없으면 지운다」·
  「애매함은 보존의 근거가 아니다」에 따른다. 이 파일의 L 표면 주석(연속 실패 계수·stuck 임계·
  게이지 하강·이탈 세션)은 원장 L 행이 따로 잡고 있고 이번 슬라이스가 건드리지 않는다.

**400줄 예산보다 작게 끝나는 사유** — definition 「판정 슬라이스」의 「예산보다 작게 끝내려면 그
사유를 계획에 적는다」에 따른다. 이번 슬라이스가 가져가는 것은 **감지 gap이 지목한 범위** —
감지(2026-12-02) 시점의 변화 창(#291·#294)이 만든 13개 신규 원장 행과 그 시점의 미점유 풀 —
안에서 **다른 주체가 맡지 않은** 행 전부다. 그 13행 가운데 12행은 열린 형제 task 가 「닫음」으로
잡고 있고(각 형제 PR head 의 원장에서 `완료` 실측), 13번째 행(`session_work_review_turn_validation.go`)
은 담당 주체가 없어 **이 슬라이스가 함께 가져간다**(별도 패스 파일에 기록). 감지 이후 main 에
새로 등재된 행(2026-12-15~2026-12-22 물결)은 이 감지 gap 에 없으므로 **다음 감지**의 몫이다.
