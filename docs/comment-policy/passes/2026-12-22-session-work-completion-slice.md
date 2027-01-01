# 2026-12-22 · session-work-completion-slice

> `dlddu/session-platform`@main `3a038a3`(#546) 기준 **L 표면 11개 파일 248줄**의 주석 필요성 판정 기록이다.
> 판정 대상 248줄 → **제거 18줄 · 유지 230줄**.
> 제거 사유는 「코드 재진술」과 「중복」 둘뿐이고, 나머지는 필요 사유를 한 문장으로 댈 수 있어 유지했다.
> 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

이 슬라이스는 definition 「판정 슬라이스」의 **400줄 예산**을 채운다 — 앞선 시도(2026-12-13 배포 매니페스트 축 7행 152줄)와
합쳐 **18행 400줄**이 된다. 원장 L 표의 `data-plane/cmd/agent/session_work_*` 11행은 그 152줄을 제외한 미판정 248줄이고,
열린 형제 PR 이 건드리지 않는 행만 골랐다(열린 PR 238건의 변경 파일과 겹치지 않는다).

> **2027-01-02 재계획 — 이 패스가 다루는 범위가 줄었다.** 열린 형제 PR #578(`rct_20261214-0002`)이 원장에서
> `session_work_completion.go`·`session_work_direct_events.go`·`session_work_open_decision.go`·`session_work_open_decision_test.go`
> 네 행을 `완료` 로 올리는 주체라 이 네 행은 이 패스에서 빼고 (가)로 넘겼다. 이 패스가 지금 다루는 것은
> 나머지 **7개 파일 193줄**(제거 12줄 · 유지 181줄)이다. 아래 제거 목록 중 `session_work_completion.go` 두 건은
> 이 PR에 반영되지 않으므로 지워졌다 — 해당 파일은 머지 커밋에서 main 값 그대로다.

## 제거 목록 (18줄)

| 범위 | 제거한 것 | 이유 |
|---|---|---|
| `session_work_completion.go` | `workCompletionVerdictDDL` doc 의 「which collected result it judged, the task's completion criteria it quoted, and what it judged on.」 2줄 | **코드 재진술** — 바로 아래 `CREATE TABLE` 의 세 열이 이미 말한다. 열 이름을 다시 적어도 어느 열이 무엇인지 늘지 않는다. |
| `session_work_completion.go` | 「Which collected result meets the criteria is the monitor's judgement, made from everything it read — a review answer included. The platform does not narrow it by what the person picked (2026-12-12); it only refuses a verdict while somebody's request is still unanswered.」 4줄 | **중복** — 같은 말이 `session_work_completion_record.go` 의 `requireJudgeableResult` doc 에 정본으로 남아 있다. 판정 기준은 그 함수가 정의하는 쪽에 한 벌만 두는 편이 낫다. |
| `session_work_completion_record.go` | 패키지 doc 의 「It is its own call now, so what it needs is what it asks for: which result it judged, the task's own criteria quoted back, and what it judged on.」 2줄 | **코드 재진술** — 위의 `workCompletionVerdict` 구조체가 세 필드를 이미 말한다. |
| `session_work_records.go` | 패키지 doc 의 「the id shape, the error classes a caller distinguishes, the live session relations the parent keeps beside a task, and the bounds a read outside the session is served under.」 4줄 | **코드 재진술** — 이 파일의 목차를 옮겨 적은 것이라 아래 각 식별자의 doc 가 이미 그 자리를 말한다. |
| `session_work_records.go` | `workError` doc 의 오류 코드 나열(`invalid_argument` … `storage_error`) 1줄 | **코드 재진술** — 코드 어휘는 `workFail(...)` 호출부에서 찾을 수 있고, 남길 가치가 있는 것은 저장 오류가 SQL 이나 페이로드를 싣지 않는다는 사실뿐이다. |
| `session_work_records.go` | `workBookSession` doc 의 「which session, what it was for, how far the parent has read it (nextOffset, seq) and whether it is still live.」 2줄 | **코드 재진술** — 바로 아래 구조체의 필드 목록을 다시 적은 것이다. |
| `session_work_review_carry.go` | 패키지 doc 의 「and writes the facts each one states into the columns that mean those facts. Nothing else comes across: a key that is not a decision is not a decision」 1줄 | **코드 재진술** — 각 키가 어떤 열로 옮겨지는지는 아래 INSERT 문이 말한다. 남긴 «열 하나는 한 뜻» 이라는 원칙은 필요한 사유다. |
| `session_work_direct_events_test.go` | 「Real manager MCP, Codex stream projection, worker /write and /read, SQLite reopen, parent admission queue and commandRunner.Run boundary.」 2줄 | **코드 재진술** — 시험이 무엇을 통과시키는지는 테스트 이름과 코드가 말하고, 남길 가치가 있는 것은 외부 게이트웨이와 모델 명령이 더블이라는 사실이다. |

## 유지 목록 (230줄)

| 범위 | 필요 사유 한 문장 |
|---|---|
| `session_work_choices.go` 의 「Check presence on the input wire …」 2줄 | action 을 생략한 옛 드래프트도 유효하고 null 과 빈 문자열만 거부된다는 호환 규칙 — 이 분기를 지우면 옛 클라이언트가 보낸 사나운 초안까지 거절된다. |
| `session_work_choices.go` 의 「workChoicesSchemaDescribed … task_review_open is the writer.」 2줄 | 이 스키마를 어느 호출이 쓰는지(턴 쓰기는 비울 때만, 쓰는 쪽은 `task_review_open`)는 코드에 드러나지 않는다 — 두 곳이 다르게 쓰면 화면에 뜨는 질문이 사라진다. |
| `session_work_completion.go` 의 `workCompletionVerdictDDL` doc 3줄 | 판정 기준은 심판할 때와 완료할 때 두 번 대조되고 옛 사본은 남지 않는다는 사실 — 한 번만 대조하면 기준이 바뀐 뒤의 판정이 조용히 통과한다. |
| `session_work_completion.go` 의 `workCompletionVerdict` doc 3줄 | 완료를 가로막는 조건이 이 판정 하나뿐이고 완료 경로마다 따로 붙을 필요는 없다는 사실. |
| `session_work_completion.go` 의 `bookVerdict` doc 3줄 | `completion_check` 는 옛 이미지와 옛 스킬이 보내는 이름이라 새 이름이 없을 때만 받아야 한다 — 호환 이름을 버리면 옛 모니터의 판정이 조용히 사라진다. |
| `session_work_completion.go` 의 `requireCompletionVerdict` doc 5줄 | `completed` 로 가는 모든 길의 공통 조건이 하나뿐이고 남은 일이 있거나 판정의 대상 턴이 되돌려지면 판정은 회수된다는 사실 — 언제 이 행이 사라져야 하는지 모르면 완료 판정이 남은 판정을 막지 못한다. |
| `session_work_completion_record.go` 패키지 doc 18줄 | 완료 판정을 별도 호출로 뺀 이유(기록 쓰기와 커서·단계 표기가 권한·영수증에서 구분되지 않았던 것)와 판정 기준을 그대로 둔 이유, 그리고 카운터가 `sp_work_task_guard` 에 남아 있어 `task_get` 이 그대로 답한다는 사실. |
| `session_work_completion_record.go` 의 `taskCompletionVerdictTool` doc 2줄 | 이 도구가 대신하는 옛 필드(`record.completion_verdict`)의 이름 — 옛 호출이 무엇으로 바뀌었는지 알 수 있는 곳. |
| `session_work_completion_record.go` 의 `putCompletionVerdict` doc 6줄 | 거부를 카운터를 건드리지 않게 스왑을 먼저 하는 순서가 계약이라는 사실 — 순서를 바꾸면 거부가 갱신까지 해 버린다. |
| `session_work_completion_record.go` 의 `requireJudgeableResult` doc 7줄 | 두 경로가 갈라지지 않게 한 이유와, 어떤 수집 결과가 기준을 충족하는지는 모니터의 판단이고 플랫폼은 사람의 선택으로 좁히지 않는다는 판정 기준의 정본. |
| `session_work_completion_test.go` 의 「The counter the verdict swaps on is answered beside the task …」 2줄 | 스왑에 필요한 카운터가 작업 옆에서 답해지므로 이 fixture는 은퇴한 호출이 필요 없다는 사실. |
| `session_work_completion_test.go` 의 `legacyVerdictRecordArgs` doc 4줄 | 옛 기록 형태를 남겨 두는 이유(옛 별칭과 `task_put` 거부의 검사 대상) — 여기 없으면 그 검사가 사라진다. |
| `session_work_completion_test.go` 의 AC-N19 주석 4줄 | 완료에는 이 판정이 필요하고 기준을 인용하지 않으면 거절된다는 계약 — 검사를 옮기는 사람이 의미까지 옮기면 안 된다. |
| `session_work_completion_test.go` 의 「An existing slot still carries the retired bookkeeping …」 4줄 | 옛 슬롯은 소유자가 옮길 때까지 옛 기록을 그대로 들고 있고 이제 스키마가 그립지 않는다는 사실 — 옮기기 전까지는 살아 있는 데이터다. |
| `session_work_completion_test.go` 의 「Correcting a completed task's title is not a second way in.」 1줄 | 제목 수정은 완료로 가는 두 번째 길이 아니라는 사실 — 이 검사를 빼면 우회로가 생긴다. |
| `session_work_completion_test.go` 의 「A monitor still running the skill that names the verdict completion_check …」 2줄 | 옛 스킬이 두 이름을 함께 보내도 같은 것으로 읽히고 값이 다르면 거절된다는 호환 규칙. |
| `session_work_direct_events.go` 패키지 doc 2줄 | 수집된 승인이 구독 그 자체이고 원격 티켓은 부모가 턴 사이일 때만 플랫폼이 읽는다는 사실. |
| `session_work_direct_events.go` 의 `readDirectTicket` doc 2줄 | 키로 보낸 턴은 키로 물으면 되고 워커가 재시작돼도 그 키는 남는다는 사실. |
| `session_work_direct_events.go` 의 「The named turn needs no scrollback.」 2줄 | 지정한 턴 하나만 물으면 스크롤백이 필요 없고 에이전트가 오프셋을 실제 끝으로 자른다는 사실 — 이 값을 고치는 사람이 무엇을 건드리는지 모른다. |
| `session_work_direct_events.go` 의 「Re-read after the remote call.」 2줄 | 회수·재배치·새 워커·닫힌 턴·과거의 종료 관측은 그 관측을 무효화한다는 사실 — 재확인 없이 믿으면 이미 사라진 워커를 신뢰한다. |
| `session_work_direct_events.go` 의 「Steering may outlast an approval.」 2줄 | 승인보다 오래 사는 전달이 있으므로 워커가 그 호출을 더 보고하지 않으면 미전달 통지를 버려야 한다는 사실. |
| `session_work_direct_events.go` 의 「A dormant watcher must not create a slot DB or migrate unrelated records.」 1줄 | 자는 watcher는 슬롯 DB를 만들거나 남의 기록을 옮기지 않아야 한다는 사실. |
| `session_work_direct_events.go` 의 「Serialize dispatch with handoff.」 2줄 | 응답을 잃으면 같은 이벤트 키가 반복돼 받는 쪽이 원래 영수증을 돌려준다는 사실 — 중복 전달이 멈추는 이유. |
| `session_work_direct_events.go` 의 「A queue receipt acknowledges admission.」 2줄 | 큐 영수증은 접수 확인일 뿐이라 받는 러너가 끝날 때까지 outstanding 으로 두고 복구된 매니저가 잃어버린 큐를 회수하게 한다는 사실. |
| `session_work_direct_events.go` 의 「The runner indexes an acceptance under the token it observed at dispatch.」 2줄 | 러너는 발송 때 본 토큰으로 승인을 색인하고 클레임이 회전하거나 다른 레인으로 가도 그 조회는 읽기 전용으로 남는다는 사실. |
| `session_work_direct_events.go` 의 「session_write may have returned before its result reached the runner's receipt index.」 2줄 | `session_write` 가 회신이 러너 영수증 색인에 닿기 전에 돌아올 수 있어 두 번째 쓰기를 보내지 않고 기록된 의도만 맞춰야 한다는 사실. |
| `session_work_direct_events_test.go` 의 「The external gateway and model commands are isolated test doubles.」 1줄 | 외부 게이트웨이와 모델 명령이 더블이라는 사실 — 이 시험이 실제 외부에 닿지 않는다는 것을 안다는 전제다. |
| `session_work_direct_events_test.go` 의 「Projection finishes asynchronously, as it does in the runner.」 1줄 | 투영이 러너처럼 비동기로 끝난다는 사실 — 이 기다림을 없애면 단언이 경합에 걸린다. |
| `session_work_direct_events_test.go` 의 「User input arrives before the worker end.」 1줄 | 사용자 입력이 워커 종료 전에 도착하면 두 사건이 같은 직렬 큐를 지난다는 사실. |
| `session_work_direct_events_test.go` 의 「Replaying an earlier running/approval observation after the end must not wake a model.」 1줄 | 종료 뒤에 과거의 진행·승인 관측을 다시 흘려도 모델을 깨우지 않아야 한다는 사실 — 깨우면 종료 뒤에도 모델이 일어난다. |
| `session_work_guard.go` 패키지 doc 27줄 | 한 부모만 쓰는 카운터를 레인별로 따로 두는 이유(비교만 하고 바꾸지 않으면 두 부모가 동시에 이기고, 턴 쓰기와 부기 기록 쓰기가 읽은 버전을 나눠 쓰다 두 번째 부모가 첫 번째 턴을 덮어썼던 재현) — 이 파일의 계약을 모르고 한 카운터로 되돌리는 사람은 두 부모의 직렬성을 깨뜨린다. |
| `session_work_guard.go` 의 `workGuardTurn`·`workGuardBook` doc 4줄 | 두 이름은 `sp_work_task_guard` 의 열 이름이고 이 파일 밖에서 SQL 을 만들지 않으므로 호출자 입력이 될 수 없다는 사실. |
| `session_work_guard.go` 의 `workGuards` doc 3줄 | 없는 행은 1 로 만들고 한 번도 쓰이지 않은 레인에도 카운터가 있다는 사실 — 첫 쓰기자가 잡을 값이 있어야 한다. |
| `session_work_guard.go` 의 `swapWorkGuard` doc 7줄 | 비교와 쓰기를 한 조건부 UPDATE 로 묶어 사이에 다른 쓰기자가 끼어들 수 없게 하는 이유와, 반환값이 교환 뒤의 카운터라는 사실. |
| `session_work_guard.go` 의 `workGuardConflict` doc 3줄 | 거절이 어느 카운터를 다시 읽어야 하는지 말하지 않으면 부모가 두 수 중 무엇이 움직였는지 헤맨다는 사실. |
| `session_work_guard.go` 의 `dropWorkGuard` doc 2줄 | 은퇴한 id 는 되돌아오지 않으므로 카운터를 남겨 두면 아무도 못 닿는 행만 남는다는 사실. |
| `session_work_open_decision.go` 의 `workReviewDecisionDDL` doc 2줄 | 옛 이미지가 만든 트리거는 `blocked` 행도 review 로 보던 것을 남겨 두어야 하고 그 단어로는 이제 아무 행도 쓰지 않는다는 사실. |
| `session_work_open_decision.go` 의 `workDecisionTail` doc 6줄 | 이력은 물리적 턴 id 순서로 서고 review 화면은 `latest_turn.id` 를 제출하므로 투영과 제출 트랜잭션이 같은 outstanding offer 를 골라야 하며 review 밖에서는 아무것도 걸리지 않는다는 사실. |
| `session_work_open_decision.go` 의 「The outstanding offer is identified from the records themselves.」 6줄 | outstanding offer 를 레코드에서 직접 찾는 이유(review 중에는 새 턴이 안 붙으므로 마지막 턴이 그 질문의 턴이다)와 은퇴한 부기 기록이 사본을 들고 있던 것을 없앤 이유. |
| `session_work_open_decision_test.go` 의 「Recreate the pre-upgrade schema for a historical write.」 2줄 | 업그레이드 전 스키마를 다시 만들어 다음 실제 동작이 슬롯을 업그레이드해야 결정을 낼 수 있다는 사실. |
| `session_work_records.go` 패키지 doc 4줄 | 이 기본형들이 원장 파일에서 분리된 이유(원장은 사라졌지만 id 모양과 오류 종류는 이 데이터베이스에 대한 사실이지 처음 기록이 들어 있던 파일의 사실이 아니다). |
| `session_work_records.go` 의 `workID` doc 2줄 | id 가 호출자가 만든다는 사실 — 모호한 첫 응답을 같은 id 로 재시도할 수 있는 이유. |
| `session_work_records.go` 의 `workError` doc 2줄 | 저장 오류가 SQL 이나 페이로드를 싣지 않는다는 사실 — 저장층이 그대로 새면 안 되는 경로를 새지 않는다. |
| `session_work_records.go` 의 `workBookSession` doc 4줄 | 이 관계는 부모 자신의 기록이며(작업에는 `session_id` 하나만 있다) 워커 결과를 모은 뒤 부모가 이어 읽을 수 있게 하는 사실. |
| `session_work_records.go` 의 `workClock` doc 2줄 | 시험에서 시계를 갈아 끼우므로 저장된 요청의 시간이 시험의 벽시계가 되지 않는다는 사실. |
| `session_work_records.go` 的 `requestSafeInt` doc 3줄 | 버전·seq·턴 id 는 이 수보다 크면 조용히 내림하지 않고 거부한다는 사실. |
| `session_work_records.go` 의 `dispatchIntended`·`dispatchDispatched` doc 4줄 | 이미 밖으로 나간 사실은 되돌릴 수 없고 지우면 아무것도 나가지 않은 것처럼 보이게 된다는 사실. |
| `session_work_records.go` 의 `staleChoiceMessage` doc 3줄 | 이 메시지는 자체 코드(`stale_choice`)라 앱이 「이 화면은 낡았다」 고 말하고 사람이 이미 친 글은 지킬 수 있다는 사실. |
| `session_work_records.go` 의 `newClaimToken` doc 4줄 | 타임스탬프는 신원이 아니라서 소유권은 제시해야 하는 토큰이라는 사실 — 두 부모가 같은 턴을 읽어도 하나만 가질 수 있다. |
| `session_work_records.go` 의 `workViewCall` doc 3줄 | 사이드카보다 짧은 쪽 시간을 두 겹으로 감싸는 이유 — 패널 읽기가 에이전트를 붙잡아 둘 수 없다. |
| `session_work_records.go` 의 `maxWorkViewBytes` doc 2줄 | 사이드카가 이미 한 페이지를 제한하므로 이 값은 이 코드가 내지 않은 본문만 막는다는 사실. |
| `session_work_records.go` 的 `workReporter` doc 4줄 | 매니저 워크 DB가 없는 워크로드 타입은 sidecar 주소가 없고 그래서 중계가 빈 페이지가 아니라 「이 세션은 워크 기록을 두지 않는다」 고 답한다는 사실. |
| `session_work_records.go` 的 `workViewLimit` doc 3줄 | 범위 밖 숫자나 비숫자는 잘라내지 않고 거부하므로 호출자가 다른 페이지를 조용히 받지 않는다는 사실. |
| `session_work_records.go` 的 `workViewStatus` doc 3줄 | 세션 밖 읽는 쪽이 보는 상태를 한 함수가 정해 모든 보기(작업·턴·저장된 검토 답변)가 같은 거절을 같은 것으로 분류한다는 사실. |
| `session_work_review_carry.go` 패키지 doc 14줄 | 이관이 옮기는 것은 결정과 그 정산뿐이고 결정이 아닌 키는 결정이 아니며, 읽을 수 없는 행은 넘겨 사람에게 판단을 남기는 이유 — 여기서 지어낸 결정은 나중에 사람이 한 결정과 똑같이 읽힌다. |
| `session_work_review_carry.go` 의 `carryReviewSubjects` doc 7줄 | 정산은 기록이 옛 순서 그대로 옮겨져 사건 순서를 지킨다는 사실. |
| `session_work_review_carry.go` 의 「What past approvals still restrict is preserved first …」 3줄 | 과거 승인이 걸어 둔 제한을 먼저 옮기고 그것도 자체 멱등으로 처리한다는 사실 — 결정은 이미 옮겼어도 제한은 처음 옮기는 슬롯이 있다. |
| `session_work_review_carry.go` 의 「And the relations nothing official accounts for …」 3줄 | 공식이 설명하지 않는 관계도 같은 예에서 옮겨진다는 사실. |
| `session_work_review_carry.go` 의 「Idempotent: a slot already carried is left alone rather than doubled.」 2줄 | 이미 옮긴 슬롯은 두 배로 만들지 않고 한 트랜잭션이라 중간에 깨지면 아예 안 옮겨진 상태로 남는다는 사실. |
| `session_work_review_carry.go` 的 「The open decision, last, so it takes the seq after the settled ones …」 2줄 | 열린 결정을 마지막에 옮겨 순서(seq)가 정산 뒤를 잇게 된다는 사실. |
| `session_work_review_carry.go` 的 `carryReviewSettlements` doc 3줄 | 정산 항목은 닫은 결정과 짝을 지어 남긴다는 사실 — 어느 질문을 정산했는지가 뒤에도 남아 있어야 한다. |