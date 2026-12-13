# 테스트 문서: 매니저 작업 체계

## 검증 대상 AC
- AC-N7: 검토 답변 — 앱이 작업의 다음 턴으로 남기고, 그 저장이 검토를 `planned` 로 접수한다(2026-12-13 제목 정리 — 옛 제목 「사용자 요청 — 앱이 원장에 남기고, 부모가 접수해 처리한다」) (PRD: 매니저 작업 체계)
- AC-N8: 보낼 선택지는 모니터 레인이 검토를 열며 쓰고, 작업의 이력은 턴으로 남는다 (PRD: 매니저 작업 체계)
- AC-N11: 매니저 파드의 두 레인 — 사람과 말하는 부모, 작업을 움직이는 모니터 (PRD: 매니저 작업 체계)
- AC-N13: 사람이 판단하는 상태는 `review` 하나다 — 옛 `blocked` 는 퇴역했다(2026-12-13 제목 정리 — 옛 제목 「… 옛 `blocked` 는 입력의 별칭이고 출력의 판정이다」) (PRD: 매니저 작업 체계)
- AC-N14: 사람이 답하면 그 작업의 모니터 레인이 그 자리에서 안다 (PRD: 매니저 작업 체계)
- ~~AC-N15: 상태를 쓰는 것은 사건이다~~ — **2026-12-12 퇴역**. 2026-12-13 PRD 본문에서 빠져 [이력](../prd/history/manager-work-system.md)에만 있다. 시나리오 13 은 그 자리의 지금 계약(AC-N13 9번)을 본다
- AC-N16: 분리된 모니터가 지금 무엇을 하고 있는지, 세션 밖에서 읽힌다 (PRD: 매니저 작업 체계)
- AC-N17: 사람이 지목한 한 작업은 부모 레인이 직접 쓴다 — 권리가 옮겨 가고, 두 번 쥐이지 않는다 (PRD: 매니저 작업 체계)
- AC-N18: 돌아온 결과는 플랫폼이 턴에 쓴다 — 모델은 옮겨 적지 않는다 (PRD: 매니저 작업 체계)
- AC-N19: 작업을 끝내는 것은 모니터의 완료 판정이다 — 검토 답변은 판정의 근거일 뿐이다 (PRD: 매니저 작업 체계)

> 📌 **분리 (2026-12-10)**: 이 문서의 시나리오는 `agent-auth-pool.md` 에서 PRD 분리와 함께 옮겨 왔다. 시나리오 식별자가 e2e 등재표와
> Go 테스트 머리 주석에 이미 쓰이므로 **번호(6~14)를 그대로 둔다** — 그래서 이 문서는 시나리오 6 에서 시작한다. 레인 짝과 매니저 작업 DB 가 있는
> `codex-manager` SUT 설정은 [`agent-auth-pool.md`](agent-auth-pool.md) 의 SUT 설정과 시나리오 5 를 따른다.
>
> 📌 **AC-N17 은 아래 시나리오 표에 행이 없다.** 레인 둘의 writer 역할 이동은 **레인 짝을 실제로 세워야** 관측되는데, 시나리오 9 가 그
> 짝을 들고 있고 그 파일의 저작은 `tbm_session-platform-scenario-e2e` 소관이다. 그때까지 이 AC 의 검증은
> `data-plane/cmd/agent/session_work_direct_test.go`(레인 둘·격리 임시 DB)와 `session_work_lane_test.go`(레인별 도구 표면)이고,
> PRD 의 「검증 방법」이 무엇을 확인하는지의 정본이다. 시나리오를 신설하지 않은 것은 **1:1 매핑 규칙을 지키기 위해서**다 — 지금
> 둘 수 없는 e2e 파일을 약속하는 행은 유예 표를 늘릴 뿐이고, 검증은 이미 돌고 있다.
>
> 📌 **AC-N18 도 시나리오 표에 행이 없다(2026-12-12).** 수거는 새 화면이나 새 경로가 아니라 기존 흐름의 한 걸음을 바꾼 것이라,
> 실파드에서 그것을 밟는 시나리오는 이미 있다 — 시나리오 9 의 결과 도우미(`control-plane/test/e2e_lane_result_helpers_test.go`)가
> `lane_answer` 로 수거하고 `turn_collect` 로 닫는다. 수거의 거절·재호출·버전 7 슬롯 이동은 데이터 플레인 단위 테스트
> (`session_work_collect_test.go`·`session_work_remote_receipt_test.go`·`session_work_review_turn_contract_test.go`)가 맡고,
> PRD 의 「검증 방법」이 정본이다. 같은 이유로 시나리오를 신설하지 않았다.

## 테스트 시나리오

### 시나리오 6: 검토 답변은 작업의 다음 턴으로 남고 그 저장이 검토를 `planned` 로 접수하며, 검토 중이 아닌 작업은 답을 받지 않는다
> 📌 **개정 (2026-12-13)**: 옛 본문(원장 요청 테이블·`ledger_requests_claim`·`dispatch`·`ack`·claim 만료 뒤 재대조)은 스키마 버전 3에서
> 원장과 함께 퇴역한 경로를 시험했다 — 그 라우트와 도구는 지금 없다. 시나리오 번호는 e2e 등재표가 가리키므로 그대로 두고,
> AC-N7 의 지금의 계약(설명 1~7번)을 시험하도록 다시 썼다. 공개 API 의 409 본문은 메시지만 싣고, 괄호 안의 코드는 사이드카의 것이다.
- **사전 조건**: 파드가 살아 있는 `codex-manager` 세션 하나와 control plane 접근. 그 슬롯의 작업 셋 — ⑴ `t1`: 모니터가 `task_review_open` 으로
  질문과 선택지 둘을 실어 `review` 에 둔 작업(그 턴을 `q`, 첫 선택지를 `c1` 이라 한다), ⑵ `t2`: `planned` 작업, ⑶ `t3`: `completed` 작업.
  레인 짝(`manager-monitor-lane: "1"`)이면 모니터 레인의 대화를 읽을 수 있다
- **실행 단계**: (a) 세션 안에서 `t1` 을 `task_put` 으로 `planned`·`running` 에, `task_review_resume`·`task_review_complete` 로 각각 옮겨 본다 →
  (b) `POST /api/v1/sessions/{id}/work/tasks/t1/review-answers` 로 `{id: "ans-1", text: <c1 의 request_text>, author: "user-7", choice_turn_id: <q>}` 를
  보낸다 → (c) `t1` 과 그 턴 목록을 읽는다 → (d) 모니터가 `t1` 을 `running` 으로 가져간 뒤, (b) 와 같은 본문을 다시 보낸다 → (e) 같은 id 에
  다른 `text` 를 실어 보낸다 → (f) `t2` 에 자유 입력으로, 그리고 `choice_turn_id: <q>` 를 실어 보낸다 → (g) `t3` 에 보낸다 → (h) 없는 작업 id,
  남의 테넌트 세션 id, 매니저 작업 DB 가 없는 타입의 세션으로 같은 호출을 한다 → (i) 옛 경로 `POST …/ledger/tasks/t1/requests`·
  `POST …/work/tasks/t1/requests` 로 보낸다
- **기대 결과**: (a) 네 호출 모두 conflict 로 거절되고 `t1` 은 `review`·같은 version 에 남는다(7번 — `review` 를 떠나는 길은 답의 저장 하나).
  (b) 201 이고 응답이 새 턴을 돌려준다. 레인 짝이면 `relay` 가 붙는다(`accepted` 또는 `pending`). (c) `t1` 은 `planned`·version +1 이고, 열린
  턴이 하나 늘었으며 그 출처는 `review_answer`·`ans-1` 이다. 질문·선택지·`q` 턴·「무엇을·왜」·완료 기준은 그대로이고 `q` 는 닫히지 않았다.
  레인 짝이면 모니터 레인의 대화에 `t1` 과 새 턴의 id 가 나타나고 사람의 문장은 들어 있지 않으며, 부모 레인에는 아무것도 가지 않는다.
  (d) 200·`replayed: true` 이고 턴 수·상태(`running`)·version 이 그대로다. (e) 409 이고 아무것도 바뀌지 않는다. (f) 둘 다 409 —
  자유 입력은 검토 중이 아님(`not_in_review`), 선택을 실은 것은 낡은 선택(`stale_choice`) — 이고 `t2` 에 턴이 늘지 않는다. (g) 409(`task_closed`)이고
  턴이 늘지 않는다. (h) 404·404·501 이고 아무것도 저장되지 않는다. (i) 둘 다 404(또는 405)이고 아무것도 저장되지 않는다
- **검증 AC**: AC-N7

### 시나리오 7: 선택지는 세션이 쓰고 작업이 바뀌면 사라지며, 이력은 일어난 순서대로 남는다
- **사전 조건**: 파드가 살아 있는 `codex-chat` 세션과 그 원장의 작업 하나(`t1`, version 1)
- **실행 단계**: (a) 세션에서 `ledger_choices_put`으로 `t1`의 선택지 둘을 현재 version 기준으로 쓴다 → (b) `ledger_get t1`과 control plane의 작업 목록을 본다 → (c) `ledger_put`으로 `t1`의 상태를 옮긴다 → (d) 다시 (b)를 본다 → (e) 낡은 version 기준으로 `ledger_choices_put`을 시도한다 → (f) 앱에서 선택지 하나를 골라 요청을 저장한다 → (f-2) (c)에서 작업이 움직이기 전에 열어 둔 화면처럼, **낡은 version 기준의 `choice_id`와 `choice_basis_version`으로** 요청 저장을 다시 시도한다 → (g) 세션이 (f)의 요청을 claim→dispatch→ack 한다 → (h) `GET /api/v1/sessions/{id}/ledger/tasks/t1/events`를 `limit=2`로 두 페이지 읽는다
- **기대 결과**: (a) 응답에 `basis_version`과 쓴 순서의 선택지가 담긴다. (b) 작업 레코드가 그 선택지를 `request_text`까지 함께 싣는다. (c) version이 오른다. (d) 선택지가 **하나도 서빙되지 않는다**(지운 호출 없이). (e) `conflict`. (f) 요청이 `choice_id`와 함께 저장된다. (f-2) **409 `stale_choice`로 거부되고 아무것도 저장되지 않는다** — 재사용된 id 와 구별되므로 앱은 초안을 지우지 않고 작업을 다시 읽으면 된다. (g) 각 단계가 성공한다. (h) 이력이 `task_created`·`task_updated`(무엇이 움직였는지)·`choices_published`·`request_stored`(사람 원문)·`request_claimed`·`request_dispatched`·`request_settled` 순으로 보이고, 첫 페이지의 `next_cursor`로 이어 읽은 둘째 페이지가 겹치거나 빠지지 않으며, 어디에도 claim token·자격증명이 없다
- **검증 AC**: AC-N8

### 시나리오 8: 원장이 작업 레코드로 옮겨 가고, 앱은 그대로 쓰며, 되돌릴 길이 남는다
- **사전 조건**: 파드가 살아 있는 `codex-chat` 세션과 그 원장의 작업 둘(하나는 선택지와 접수된 사용자 요청이 있고, 하나는 모니터 행), control plane 접근, 앱은 **갱신하지 않은 상태**
- **실행 단계**: (a) 세션에서 `work_migrate({dry_run: true})`를 부르고 control plane의 작업 목록을 다시 읽는다 → (b) `work_migrate`를 실제로 부른다 → (c) 같은 `request_id`로 한 번 더, 이어서 다른 `request_id`로 한 번 더 부른다 → (d) **앱을 갱신하지 않은 채** control plane의 작업 목록을 읽고, 작업 하나에 `POST .../requests`로 사용자 요청을 저장한다 → (e) (a)에서 보던 화면의 낡은 `choice_id`로 요청 저장을 시도한다 → (f) 세션에서 `ledger_put`과 `ledger_get`을, 이어서 `task_get`·`turn_list({open: true})`를 부른다 → (g) `work_migration_report`를 부르고, 적힌 스냅샷 파일의 SHA-256을 직접 재계산한다 → (h) 이 세션을 아카이브했다가 **이 작업 전 이미지로** 복원해 control plane의 작업 목록을 읽는다
- **기대 결과**: (a) 쓸 행 수와 못 옮길 요청이 보고되지만 목록은 **(a) 전과 한 글자도 다르지 않다**(아무것도 쓰이지 않았다). (b) 상태가 `migrated`가 되고, 응답에 스냅샷 경로·크기·체크섬과 행 수가 담기며, 모니터 행은 **작업이 되지 않고** 보존 수로만 세어지고, 못 옮긴 요청에는 사유가 붙는다. (c) **두 호출 모두** `already_migrated`와 현재 보고를 돌려주고 행이 늘지 않는다 — 옮기기가 끝난 DB 는 `request_id`를 보기 전에 상태로 답하므로 같은 id 인지는 영향이 없다(`request_id`의 replay 가 걸리는 곳은 펜스가 올라 있는 **재개** 경로다). (d) 목록은 **옮기기 전과 같은 모양**이고(stage·owner·세션 관계까지 제자리에 있다) 요청 저장은 201이며, 그 요청은 작업의 **다음 턴**으로 들어간다. (e) `stale_choice`(409)로 거부되고 아무것도 저장되지 않는다. (f) `ledger_put`은 쓸 작업 도구를 이름으로 알려 주며 `conflict`로 거절되고 `ledger_get`은 **그대로 읽히며**(모니터 행·작업 이력 포함), `task_get`은 합의한 컬럼만·`turns_total`·최신 턴을 주고 `turn_list({open: true})`가 (d)의 턴을 집는다. (g) 보고의 체크섬이 재계산한 값과 같고, 현재 행 수가 (b)의 수와 맞는다. (h) 옛 이미지가 **DB를 열고** 원장을 그대로 서빙해 옮기기 전 작업이 다시 보인다 — 커토버 뒤에 쓴 턴은 원장에 없고, 원장에 만들어 넣지도 않는다
- **검증 AC**: AC-N9

### 시나리오 9: 매니저 파드가 대화 둘을 한 파드에서 동시에 돌리고, 기록은 모니터가 쓰고 부모는 읽는다
- **사전 조건**: `codex-chat` 풀이 있는 SUT와 배포가 `manager-monitor-lane: "1"`을 준 codex ConfigMap, control plane 접근, 그 클러스터의 kube 접근
- **실행 단계**: (a) `codex-manager` 세션을 만들고 `GET /api/v1/sessions/{id}/lanes`를 부르고 그 워크로드 파드를 조회한다 → (b) 레인을 지목하지 않은 `write`와 `lane: "monitor"`인 `write`를 **거의 동시에** 보내고, 각 레인을 `read`로 읽는다 → (c) 한 레인의 `nextOffset`으로 다른 레인을 `read`한다 → (d) `lane: "Monitor"`(오타)로, 그리고 `lane`과 `toolApprovals`를 함께 써서 `write`를 보낸다 → (e) 모니터 레인에서 `task_put`으로 작업을 쓰고, 부모 레인에서 `task_get`·`task_list`로 읽은 뒤 부모 레인에서 `task_put`을 시도한다 → (f) 사람이 부모 레인에 말을 걸어 **그 턴이 도는 동안** 부모 레인에서 `lane_ask({request, request_id})`를 부르고, 돌아오는 데 걸린 시간을 재고, 모니터 레인을 `read`하고 두 레인의 큐 상태를 **같은 시점에** 본다 → (g) 같은 `request_id`·같은 원문으로 `lane_ask`를 다시 부르고, 이어 같은 id·다른 원문으로 부른다 → (h) (f)의 접수 번호로 `lane_answer`를 부른다. 이어 **앞 런의 번호**(런 부분이 다른 번호)·**발급되지 않은 번호**·**형식이 틀린 번호**로 각각 부른다 → (i) 모니터 레인의 큐를 채운 상태에서 `lane_ask`를 불러 레인이 요청을 받지 못하게 한다 → (j) 세션을 동결한 뒤 `GET …/lanes`를 부르고, 복원해서 부모 레인과 모니터 레인을 각각 `read`한다 → (k) 모니터 레인이 돌고 있는 접수 번호를 들고 **워크로드 컨테이너를 재시작**시킨 뒤 그 번호로 `lane_answer`를 부른다 → (l) 모니터 레인에서 `lane_ask`·`lane_answer`를 부르고, `manager-monitor-lane`을 `"true"`로 바꾼 ConfigMap으로 파드를 다시 띄운다
- **기대 결과**: (a) `paired: true`이고 레인이 둘이며 **두 레인의 `pod`가 같은 하나**다. 파드의 PVC 볼륨은 여전히 슬롯 하나이고, 컨테이너 수·포트·Service·NetworkPolicy가 짝 없는 매니저와 같다. 워크로드 컨테이너가 `MANAGER_MONITOR_LANE`·`MANAGER_MONITOR_STATE_DIR`을 받고, 사이드카는 `MANAGER_MONITOR_STATE_DIR`을 받지 않는다 — 사이드카가 받는 것은 요청을 올릴 레인의 주소(`MANAGER_MONITOR_WRITE_URL`, 이 파드의 루프백)와 같은 옵트인뿐이다. (b) **두 턴이 동시에 돈다**(부모의 긴 턴이 모니터의 턴을 붙잡지 않는다). 각 레인의 읽기에 **자기 프롬프트만** 있고 상대의 것은 없다. (c) 빈 payload가 오거나 그 레인의 자기 커서 기준으로 답하며, 한 레인의 offset이 다른 레인에서 뜻을 갖지 않는다. (d) 둘 다 400이고 아무 레인에도 아무것도 쓰이지 않는다. (e) 부모의 `task_get`·`task_list`가 모니터가 쓴 작업을 **그대로 읽고**, 부모의 `task_put`은 그 기록이 모니터 레인의 것이라는 말과 `lane_ask`·`lane_answer`를 이름으로 알려 주며 거절된다. 부모 레인의 `tools/list`에 기록 쓰기 도구가 **없다**. (f) `lane_ask`가 **턴을 기다리지 않고 즉시** `ticket`·`lane: "monitor"`·`replayed: false`로 돌아오고(부모의 턴은 계속 돌고 있다), 모니터 레인의 읽기에 **요청 원문이 그대로** 나타나며 — 아무도 그 레인에 `write`하지 않았는데 — **두 레인의 큐가 같은 시점에 모두 non-idle**이다. (g) 같은 id·같은 원문은 **같은 `ticket`에 `replayed: true`**이고 모니터에게 프롬프트가 다시 올라가지 않는다. 같은 id·다른 원문은 `conflict`다. (h) 접수 번호가 그 턴을 가리킨다 — `queued`/`running`/`done` 중 하나와 그 턴의 `seq`, 끝났으면 **그 턴이 쓴 출력과 종료 상태**이며 다른 턴의 말이나 자기 입력 표식은 섞이지 않는다. 앞 런의 번호는 **`unknown_run`**(그 런의 같은 번호 턴을 답하지 않는다), 발급되지 않은 번호는 **`absent`**, 형식이 틀린 번호는 **거절**이다. (i) **접수 번호가 발급되지 않는다** — 요청을 받지 못했다는 오류만 돌아오고, 나중에 물어볼 번호가 생기지 않으며 그 `request_id`는 기억되지도 않는다. (j) 동결 중 `/lanes`는 **422**이고 파드를 되살리지 않는다. 복원 뒤 부모 레인은 자기 대화를 이어 가고 **모니터 레인은 새 대화로 시작**하며, **작업·턴 원장은 매니저 작업 DB에 그대로** 있다. (k) 그 번호가 **`unknown_run`**이다 — 미전달 요청의 자동 재전송은 없고, 다시 물을지는 부모가 정한다. 원장에 남은 작업·턴은 그대로다. (l) 모니터의 `lane_ask`·`lane_answer`는 **그 답이 자기가 들어 있는 턴**이라는 말과 함께 거절되고, 오타 값 ConfigMap으로는 파드가 **시작에 실패**한다 — 레인 하나인 매니저로 조용히 돌지 않는다
- **검증 AC**: AC-N11
### 시나리오 11: 사람이 판단하는 상태는 review 하나이고, 옛 blocked 는 퇴역했다
- **사전 조건**: 파드가 살아 있는 `codex-chat` 세션과 그 슬롯의 작업 — ⑴ 상태 `running` 의 새 작업, 그리고 **옛 이미지가 `blocked` 로 적어 둔 다섯**: ⑵ 기장 없음, ⑶ 기장 `details.review: {target, applied: false}`, ⑷ 기장 `details.technical_wait: {owner, due, retry}`(셋 다), ⑸ 기장 `details.technical_wait: {owner, retry}`(`due` 없음), ⑹ 기장 `details.technical_wait: "CI 가 도는 중입니다"`(산문) — ⑷~⑹ 은 퇴역한 [기술적 대기](../codebase/manager-work-system/retired-terms.md#기술적-대기-technical-wait) 키가 남은 기장이다. control plane 접근
- **실행 단계**: (a) 세션에서 `task_put` 으로 어떤 작업의 상태를 `blocked` 로 쓰려 하고, 그 작업을 `task_get` 으로 읽고 슬롯의 저장된 값을 본다 → (b) `task_list({status: "review"})` 와 `task_list({status: "blocked"})` 를, 이어서 `task_list({status: "held"})` 를 부른다 → (c) 다섯 레거시 작업을 `task_get` 으로 읽는다 → (d) `task_list({limit: 1})` 로 모든 상태를 하나씩 끝까지 페이지한다 → (e) ⑴ 에 턴을 하나 더하고 `task_review_open` 으로 실제 대상(레포 읽기 권한)·범위·승인 경로·질문·근거를 기록한다. 이어서 **같은 target·scope·route** 로 다른 `request_id` 로 다시 부르고, 다른 target 으로도 부른다 → (f) 앱에서 그 작업에 요청을 제출하고(`POST …/work/tasks/{id}/review-answers`) 작업을 다시 읽는다 → (g) `task_review_resume` 을 `outcome.evidence` 없이, 이어서 `outcome.remaining` 없이 부르고 작업을 읽는다. 그다음 둘을 채워 부른다 → (h) `task_review_complete` 를 미수락·다른 완료 기준·남은 일 있음·열린 요청 있음·미적용 결정 있음으로 각각 부르고, 전부 갖춘 뒤 부른다 → (i) ⑵ 를 `task_review_resume` 으로 재개하고 그 작업의 기장과 턴을 본다 → (j) `task_put` 으로 ⑴ 을 `running` → `review` 로, 그리고 review 인 작업을 `completed` 로 쓴다. 이어 새 작업을 `planned` 로 등록한 직후 **슬롯의 모든 `sp_work_*` 테이블 행 수를 세고**, `task_put` 만으로 `planned` → `running` → `completed` 로 옮긴다 → (k) 조사 결과만 전달하고 `completed` 로 적힌 작업에, 사용자의 정정 진술과 모니터의 턴 대조를 근거로 담아 `task_review_open` 을 **한 번** 부른다 → (l) control plane 의 작업 목록을 `status=review` 와 `status=blocked` 로 읽는다
- **기대 결과**: (a) `invalid_argument` 로 거절되고 슬롯에 저장된 값은 그대로다 — 이 이미지는 옛 낱말을 받지 않는다(2026-12-12 퇴역). (b) `review` 필터는 답하고, `blocked`·`held` 는 모두 `invalid_argument` 로 거절된다(빈 페이지가 아니다). (c) 다섯 모두 이 이미지가 모르는 값이라 **`unknown`** 으로 답하고 `stored_status: "blocked"`·`status_basis` 를 함께 담는다 — 기장의 `review`·`technical_wait` 는 판정에 쓰지 않는다. **어느 것도 `blocked` 로 답하지 않으며**, 슬롯의 저장된 값은 다섯 다 **그대로 `blocked`** 다. ⑴ 에는 `stored_status`·`status_basis` 가 **없다**. (d) 상태별 페이지의 합집합이 작업 전체와 같고 **어느 작업도 두 번 나오지 않는다**. 꽉 찬 페이지는 커서를 들고, 마지막 페이지의 커서는 빈 문자열이다. (e) 첫 호출은 `already_open: false` 로 작업을 `review` 로 옮기고 질문이 그 턴에 **축자** 들어간다. 같은 결정의 재요청은 **`already_open: true` 로 아무것도 쓰지 않고**(작업 version·turn_version·book_version 불변) 둘째 승인이 생기지 않으며, 다른 결정은 `conflict` 다. (f) 요청은 **턴 하나**가 되고 작업은 **여전히 `review`** 다 — 제출만으로는 권한이 생기지도 상태가 움직이지도 않는다. (g) 증거 없는 resume 과 남은 일 없는 resume 은 모두 거절되고 작업은 **`review` 에 머문다**(승인 미적용은 review). 둘을 채우면 `running` 이 되고, 그 승인은 `details.review_history` 에 **확인 근거와 함께** 남고 열린 기록은 사라지며 **턴은 손대지 않았다**(질문이 그대로 있다). (h) 다섯 거절이 각각 제 이유를 말하고 작업은 `review` 를 벗어나지 않는다. 전부 갖추면 `completed` 가 되고 닫힌 항목이 이력에 쌓인다. (i) ⑵ 는 `unknown` 으로 보여 열린 검토가 없으므로 `task_review_resume` 이 `conflict` 로 거절된다 — 옛 행은 검토 흐름을 타지 않는다. (j) **둘 다 그대로 쓰인다** — 상태 값에 전이 제약이 없고(목표 모델의 「`completed` 의 정정」이 그 성질에 기댄다) 새 낱말이 별칭보다 불리하게 다뤄지지 않는다. 다만 울타리 없이 쓴 `review` 는 **기장을 남기지 않으므로** 「묻는 것: 미기록」으로 보인다. 등록 직후 행이 있는 테이블은 **작업 행과 쓰기 응답 둘뿐**이고 기장·카운터·출처·턴·claim·dispatch·모니터는 **전부 0건**이다 — 실행을 금지하는 플래그 같은 레코드가 합성되지 않는다. `planned → running → completed` 는 `task_put` 만으로 되고 추가 착수 승인·토큰·두 번째 호출을 요구하지 않으며, 그 답은 작업 하나만 담는다. (k) 그 **한 번의 호출**로 작업이 `review` 로 돌아오고 `review.basis` 에 정정 근거가 남으며, **턴은 손대지 않는다**(전달된 조사 결과가 그대로 있다) — 없던 `running` 을 거치지 않는다. (l) `status=review` 는 200, `status=blocked` 는 400 이고, 레거시 행의 레코드는 `unknown` 으로 `stored_status`·`status_basis` 를 담아 **바깥에서도 저장된 값을 볼 수 있다**
- **검증 AC**: AC-N13

### 시나리오 10: 판단을 기다리던 작업에 사람이 답하면 그 모니터 레인이 그 자리에서 알고, 한 번만 가져간다
- **사전 조건**: 시나리오 9의 SUT(`manager-monitor-lane: "1"`인 `codex-manager` 세션 하나, 두 레인이 떠 있다)와 그 슬롯 원장의 작업 둘 — `review`인 `t-review`(열린 턴 없음)와 `running`인 `t-running`
- **실행 단계**: (a) 모니터 레인에서 `t-review`에 선택지 둘이 붙은 턴을 쓴다 → (b) 앱 경로로 `POST /api/v1/sessions/{id}/work/tasks/t-review/review-answers`를 **선택지 원문**과 그 `choice_turn_id`로 보내고, 응답의 `relay`와 모니터 레인의 `read`를 본다 → (c) `t-running`에 같은 식으로 답을 보내고 모니터 레인의 `read`와 응답을 본다 → (d) (b)와 **같은 `id`·같은 본문**으로 다시 보낸다 → (e) 없는 작업 id로, 빈 본문으로, 그리고 (a)보다 **뒤에 쓴 턴이 있는 상태에서 (a)의 `choice_turn_id`**로 각각 보낸다 → (f) 부모 레인이 긴 턴을 도는 동안 또 다른 `review` 작업에 새 `id`로 답을 보낸다 → (g) 모니터 레인에서 그 턴에 `started_at`을 쓴 뒤, 또 다른 `review` 작업에 새 요청을 보낸다 → (h) 워크로드 컨테이너를 재시작시킨 뒤 `review` 작업에 새 요청을 보낸다 → (i) 레인이 하나인(`manager-monitor-lane` 없는) 매니저 세션에서 `review` 작업에 요청을 보낸다
- **기대 결과**: (a) 선택지가 그 턴에 붙는다. (b) 201이고 `relay.state: "accepted"`·`attempts: 1`이며, **모니터 레인의 읽기에 `task_id=t-review`와 그 `turn_id`·`delivery`·`attempt=1`이 나타나고 사람의 말은 그 안에 없다**. 부모 레인의 읽기에는 아무것도 늘지 않는다. (c) 409 `not_in_review`이고 **턴이 남지 않으며** 모니터 레인에 아무것도 가지 않는다 — 기다리던 작업이 아니므로 답을 받지 않는다(2026-12-12). (d) 200·`replayed: true`이고 턴은 하나이며 `relay.state: "accepted"`, 모니터 레인에 **두 번째 프롬프트가 가지 않는다**. (e) 각각 404·400·409(`stale_choice`)이고 **모든 경우 모니터 레인에 0건**, 원장은 그대로다. (f) 부모의 턴은 멈추지 않고, 모니터 레인은 한가하면 즉시, 돌고 있으면 **자기 큐에서 기다렸다가** 그 전달을 받는다 — 어느 쪽이든 전달은 하나다. (g) 그 턴에 대한 전달은 **다시 가지 않고** 그 의도 행이 사라진다(모니터가 이미 가져갔다). (h) 재시작으로 앞 런의 접수 번호가 `unknown_run`이 되므로 **그 전달만 `attempt=2`로 한 번 더** 가고, 이미 모니터가 가져간 턴에는 가지 않는다. (i) 201이고 `relay`가 없으며, **부모 레인에도 아무것도 가지 않는다** — 알릴 상대가 없는 것은 실패가 아니다
- **검증 AC**: AC-N14

### 시나리오 12: 취소는 끝난 작업의 둘째 이름이고, 백필은 구조화된 근거만 쓴다
- **사전 조건**: 파드가 살아 있는 `codex-chat` 세션과 그 슬롯의 작업 여섯 — (1) 상태 `completed` + 제목 `[취소] 결제 재시도` + 기장 `details.cancelled: true`, (2) 상태 `completed` + 열린 턴 하나(요청만 있고 `ended_at` 없음)와 그 턴의 dispatch 기장 + 기장 `details.cancellation: {at, by}`, (3) 상태 `running` + 기장 `details.cancelled: false`, (4) 상태 `review` + 제목 `[취소] 취소 흐름 점검` + **기장 없음**, (5) 상태 `running` + 기장 `details.cancelled: "true"`, (6) 상태 `review` + 기장 `details.cancelled: true`(끝나지 않은 일에 적힌 취소 진술). control plane 접근
- **실행 단계**: (a) 세션에서 `task_put`으로 어떤 작업의 상태를 `cancelled`로 쓰고, `task_list({status: "cancelled"})`와 `task_list({status: "completed"})`를, 이어서 `task_list({status: "aborted"})`를 부른다 → (b) `task_cancel_backfill({request_id, dry_run: true})`를 부른 뒤 여섯 작업을 다시 읽는다 → (c) `task_cancel_backfill`을 실제로 부른다 → (d) 작업 (1)·(4)·(6)을 `task_get`으로 읽는다 → (e) 작업 (2)의 `turn_list({open: true})`와 그 턴의 dispatch 기장을 본다 → (f) `task_cancel_backfill`을 **다른** `request_id`로 다시 부르고, 이어서 (c)와 **같은** `request_id`에 `limit`만 더해 부른다 → (g) control plane 의 작업 목록을 `status=cancelled`로 읽는다
- **기대 결과**: (a) `cancelled`로 쓴 작업이 `status=cancelled`에서만 나오고 `status=completed`에는 **없다** — 둘은 바꿔 쓸 수 없다. `aborted`는 빈 페이지가 아니라 `invalid_argument` 거절이고, 거절문이 `cancelled`를 포함한 영역을 이름으로 담는다. (b) 보고는 (1)·(2)를 쓸 것으로 들고 `counted_as_delivered`가 2이며 (6)을 사유와 함께 `refused`에 담는데, 여섯 작업은 **한 글자도 다르지 않다**(상태·제목·version 전부 그대로). 리허설과 실제가 **같은 대상**을 고른다. (c) (1)·(2)만 `cancelled`가 되고 version 이 하나씩 오른다. (3)은 명시적 `false`라서, (4)는 제목이 근거가 아니라서, (5)는 불린이 아니라서 쓰이지 않으며, (5)는 사유와 함께 `refused`에 담기고 (3)·(4)는 담기지 않는다(진술 없음과 거절은 다른 답이다). (6)은 구조화된 근거가 **있는데도** 쓰이지 않는다 — 끝나지 않은 일이라서이며, `refused`의 사유가 그 상태(`review`)를 이름으로 담는다. `counted_as_delivered`는 2다. (d) (1)은 제목이 `결제 재시도`이고 `original_title`이 `[취소] 결제 재시도`다. (4)는 상태 `review`·제목 그대로·version 1이고 `original_title`이 **없다** — 취소에 관한 작업이 취소되지 않았다. (6)도 상태 `review`·version 그대로이고 `original_title`이 **없다** — 살아 있는 일은 백필이 끊지 않고, `review`에서 `cancelled`로 **직행하는 길은 없다**(요청이 저장되며 `planned`이 된 뒤 부모가 읽은 version 으로 쓰는 정상 경로만 그 자리에 닿는다). (e) 열린 턴은 **여전히 열려 있고**(`ended_at` 없음) dispatch 기장의 operation key·상태가 그대로다 — 취소는 멈춘 자리만 말한다. (f) 다른 `request_id`는 `already_cancelled: 2`와 쓴 것 0을 보고하고 version 도 `original_title`도 움직이지 않는다. 같은 id·다른 인자는 `conflict`다. (g) 목록이 (1)·(2)를 `cancelled`로 싣는다 — 슬롯과 필터의 상태 영역이 같다
- **검증 AC**: AC-N12

### 시나리오 13: 상태는 쓰는 쪽이 쓴 값이다 — 옛 전이 울타리는 슬롯을 열 때 걷히고, 검토의 울타리만 남는다
> 📌 **개정 (2026-12-12)**: AC-N15(상태 전이 사건)가 퇴역해 이 시나리오의 옛 본문(사건 표·payload 증거·트리거 ABORT)은 더 이상 기대가
> 아니다. 시나리오 번호는 e2e 등재표가 가리키므로 그대로 두고, 지금의 계약을 시험하도록 다시 썼다.
- **사전 조건**: 파드가 살아 있는 `codex-manager` 세션(`manager-monitor-lane: "1"`)과 그 슬롯. 추가로 ⑴ AC-N15 이미지가 **스키마 버전 5** 로
  남긴 매니저 작업 DB 하나(`sp_work_transition_intent` 와 트리거 둘이 있고, 작업 둘이 `planned`·`running` 에 있다), ⑵ raw SQL 을 쓸 수 있는
  세션 `db` 경로. control plane 접근
- **실행 단계**: (a) ⑴ 의 슬롯에 아무 work 호출을 하나 보내고 `sp_work_meta.version`·`sqlite_master` 의 트리거·`sp_work_transition_intent`
  존재를 읽는다 → (b) 모니터 레인에서 `task_put({expected_version: 0})` 으로 작업을 `running` 으로 바로 만들고, 다른 작업을 `planned` 로 만든 뒤
  턴 없이 `running`·`completed` 로 옮긴다. 이어 그 작업에 결과를 수거해 완료 판정을 남기고 다시 `completed` 를 쓴다 → (c) `completed` 작업을 `task_put` 으로 `running` 에 다시 쓴다 → (d) `task_review_open` 으로
  `review` 에 둔 작업을 `task_put` 으로 `planned`·`running`·`cancelled` 로 옮겨 보고, 앱 경로로 요청을 제출한 뒤(`POST …/work/tasks/{id}/review-answers`)
  `task_put` 으로 `running` 을 써 본다 → (e) `task_review_resume` 으로 그 검토를 닫고 `task_put` 으로 `completed` 를 쓴 뒤, 결과에 완료 판정을 남기고 다시 쓴다 → (f) `completed`
  작업에 앱 경로로 요청을 제출하고, `task_review_open` 을 불러 본다 → (g) `db` 의 raw SQL 로 기존 작업의 `status` 를 `UPDATE` 한다
- **기대 결과**: (a) 그 한 호출로 버전이 **6** 이 되고 트리거 둘과 의도 테이블이 **없다**. 두 작업의 상태는 그대로 읽힌다 → (b) `running` 까지는
  모두 성공하고 version 이 하나씩 오른다 — 서버는 상태가 영역 안의 낱말인지만 본다. 판정 없는 `completed` 는 `conflict` 이고 거절문이
  `completion_verdict` 를 이름으로 대며, 판정을 남긴 뒤에는 성공한다(AC-N19 4번) → (c) 성공한다 — 끝난 작업을 `task_put` 이 막지 않는다
  → (d) 요청 전에는 셋 다 `conflict` 이고 거절문이 「`review` 를 떠나는 길은 사람의 요청」을 말한다. 제출하면 `planned` 가 되지만 열린 검토
  기록이 남아 있으므로 `running` 쓰기는 `conflict` 이고 거절문이 `task_review_resume`·`task_review_complete` 를 이름으로 댄다 → (e) resume 이
  `running` 으로 옮기고 검토를 이력으로 닫는다. 그 뒤 판정 없는 `completed` 는 `conflict` 이고, 판정을 남기면 성공한다 → (f) 요청은 409(`task_closed`)이고 턴이
  남지 않으며, `task_review_open` 은 `conflict` 이다 → (g) 성공한다 — 트리거가 없다
- **검증 경계**: 실파드 e2e 파일은 없다(옛 `e2e_auth_pool_13_transitions_test.go` 는 AC-N15 와 함께 지웠다). 지금의 검증은 데이터 플레인 단위
  테스트 `TestOpeningAFencedSlotDropsTheTransitionFence`·`TestANewSlotIsBornPastTheMove`·`TestCompletionNeedsTheMonitorsVerdict`·
  `TestWorkStatusWriteWillNotOrphanAnOpenReview`·`TestTerminalCompletedResultIsNotReopened`·`TestTerminalCancelAndMetadataAmend` 이다.
- **📌 보완 (2026-12-11) — 사람에게 묻는 것은 검토뿐이고, 끝난 작업은 다시 열리지 않는다**: (가) `running` 작업에 `turn_append`·`turn_patch` 로 질문이나 선택지를 적으면 `invalid_argument` 이고 턴 카운터가 오르지 않는다. 같은 턴에서 질문·선택지를 `null` 로 비우는 패치는 받는다. (나) `review` 가 아닌 작업의 `task_get`·작업 보기는 최신 턴을 질문·선택지 없이 내놓고, 턴 목록은 옛 이미지가 남긴 질문을 이력으로 그대로 싣는다. (다) `completed`·`cancelled` 작업에 요청을 저장하면 409(`task_closed`)이고 턴이 남지 않는다. 끝나기 전에 저장한 같은 id 재전송은 200 이다. (라) `completed` 작업에 `task_review_open` 은 `conflict` 이고 상태·version·턴이 그대로다. 데이터 플레인 단위 테스트(`TestReviewTurnQuestions`, `TestWorkViewsCarryTheAgreedModelOutOfTheSession`, `TestWorkCompletedTaskIsNotReopened`, `TestTerminalCompletedResultIsNotReopened`, `TestTerminalCancelAndMetadataAmend`)가 확인한다. 실파드 e2e 는 아직 이 경계를 밟지 않는다.
- **📌 보완 (2026-12-12) — 완료는 모니터의 완료 판정을 요구하고, 검토 답변은 판정의 근거일 뿐이다(AC-N19)**: (b)·(e) 의 완료 쓰기 기대를 그에 맞춰 고쳤다. 더해서 (마) 검토에 자유 입력으로 답한 작업을 모니터가 답한 뒤 판정을 남기고 `task_review_complete` 를 `outcome.accepted` 없이 부르면 `completed` 가 된다. (바) 판정 뒤 기장에 남은 일을 적으면 판정이 지워지고 검토 완료가 `conflict` 이다. (사) 버전 8 슬롯을 열면 `sp_work_completion_check` 가 행째 `sp_work_completion_verdict` 로 바뀌고 버전이 9 가 된다. 데이터 플레인 단위 테스트(`TestCompletionNeedsTheMonitorsVerdict`, `TestACompletionCheckIsReadAsTheVerdict`, `TestWorkReviewCompletesOnTheMonitorsVerdictWhateverTheAnswer`, `TestWorkReviewCompletionNeedsTheVerdict`, `TestAVersionEightSlotRenamesItsCompletionChecks`)가 확인한다.
- **검증 AC**: AC-N13(9번), AC-N19

### 시나리오 14: 분리된 모니터가 지금 무엇을 하고 있는지 세션 밖에서 읽힌다 — 한가함과 닿지 않음, 기다림과 유실을 가른다
- **사전 조건**: 파드가 살아 있는 `codex-manager` 세션(`manager-monitor-lane: "1"`)과 그 슬롯. 사람의 판단을 기다리는(`review`) 작업 하나와, 그 작업에 **공식 요청 API 로 제출된 요청 하나**(AC-N14 로 모니터 레인에 건네졌고 전달 행이 남아 있다). 비교 대상으로 레인이 **하나뿐인** 매니저 세션 하나와, 작업 기록을 두지 않는 타입(`shell`) 세션 하나. control plane 접근
- **실행 단계**: (a) `GET /api/v1/sessions/{id}/work/monitor` 를 **레인 하나인** 세션에 부른다 → (b) 같은 읽기를 쌍이 있는 세션에 부르고, 레인 목록(AC-N11)의 `paired` 와 대조한다 → (c) 모니터 레인을 **답하지 못하는 상태로 두고**(그 레인의 자기 상태 조회가 실패하는 상황) 같은 읽기를 부른다 → (d) 레인을 되살려 **앞 런의 접수 번호**가 전달 행에 남은 상태를 만들고 같은 읽기를 부른다 → (e) 레인이 그 프롬프트를 **실제로 돌리고 있는** 동안 같은 읽기를 부른다 → (f) 아무도 집어 가지 않은 전달 행(레인이 프롬프트를 받지 않은 경우)을 만들고 같은 읽기를 부른다 → (g) (b)~(f) 를 거치는 동안 **모니터 레인의 대화에 들어간 프롬프트 수**와 작업·턴·전달 행의 변화를 센다 → (h) 같은 경로를 `shell` 세션과 **없는 세션 id** 로, 그리고 같은 경로에 **POST** 로 부른다 → (i) 그 세션을 스냅샷으로 보내고 같은 읽기를 부른다
- **기대 결과**: (a) `paired: false` 이고 **큐·레인·활동이 아예 없다** — 빈 큐가 아니다(빈 큐는 「모니터가 따라잡았다」로 읽힌다). (b) `paired: true` 이고 레인의 자기 답(`observed: true`·그 런의 이름·일하는 중인지·이 런이 끝낸 턴 수)·큐(`durable: true`)·활동(`scope: "this_lane_run"`)이 **각각 별도 필드로** 온다. `paired` 는 레인 목록의 그것과 **같다**. (c) `observed: false` 이고 **이유가 실려** 있다 — `working` 은 참이 아니고, 활동도 `observed: false` 에 **같은 이유**를 담는다. 그 전달 행의 결과는 `waiting` 도 `lost_with_lane_restart` 도 아닌 **`unobserved`** 이고, 세 집계(`waiting`·`in_flight`·`lost`) 중 어디에도 세이지 않는다. 행 자체는 디스크에 **그대로** 있다. (d) 그 행은 **`lost_with_lane_restart`** 이고 `lost` 에 센다 — 판정은 접수 번호와 레인이 방금 말한 런의 **비교만으로** 내려지므로, 레인에게 묻지 않는다(레인이 그 번호를 돌리고 있다고 답해도 결과는 유실이다). 행은 **여전히 빚**으로 남아 다음 요청의 sweep 이 들고 간다. (e) 결과는 레인 자신의 낱말이고 **그 프롬프트가 된 턴 번호**가 함께 와서, 이 답의 독자와 그 대화의 독자가 같은 턴을 말한다. `in_flight` 에 센다. (f) 결과는 **`waiting`** 이고 `waiting` 에만 센다 — 데이터베이스만으로 답할 수 있는 경우다. (g) 모니터 레인에 들어간 프롬프트는 **0건**이고 작업·턴·전달 행은 **한 글자도** 바뀌지 않는다 — 읽기는 시작·취소·재발송을 하지 않고 sweep 을 떠밀지도 않는다. 어느 응답에도 **턴의 말이나 최종 답은 없다**(기록이 유일한 사본이다). (h) `shell` 은 **501**(작업 기록을 두지 않는 타입), 없는 세션은 **404**, POST 는 이 라우트가 아니다 — 빈 답으로 둘러대지 않는다. (i) 스냅샷 세션은 **읽을 수 없음**이고 `paired: false` 가 **아니다** — 전달 행은 슬롯 볼륨에 그대로 있으므로, 쌍이 있는 세션에 「모니터 없음」으로 답하는 것은 이 AC 가 피하는 오답이다
- **검증 경계**: 상한(큐 페이지의 `truncated`, 접수 번호 홉 수를 넘은 행의 `unobserved`)과 raw 전달 행을 세우는 경로는 **격리 슬롯 단위 테스트**가 맡는다 — 실파드에서 그만한 전달을 쌓으려면 그만큼의 작업을 사건으로 걸어야 하고, 그러면 상한이 아니라 접수 경로를 시험하게 된다. 설계와 필드는 [세션 원장 AC-N16](../manager-work-system-contract.md#where-the-monitor-lane-stands-ac-n16)을 따른다. 운영 세션의 실제 모니터 관측은 머지·배포 뒤 담당이 같은 공식 SHA 로 인수한다
  - (j) ⑷ 의 회차를 **지목된 접수 번호로 읽으면** 그 회차가 한 일이 **분류된 목록**으로 온다 — 보조자의 문장과 도구의 **표시명·시작·실패**가 일어난 순서로. 같은 회차가 본 **추론·도구 인자·도구 결과·실패 메시지**는 **하나도 오지 않는다**(대화 쪽에는 실패 메시지가 그대로 있다). 상한을 넘은 분량은 `events_dropped` 로, 잘린 문장은 그 문장이 **말한다**. (k) 이 코드보다 먼저 돈 회차와 **앞 런**의 접수 번호는 목록이 **없고** `collected: false` 다 — 빈 목록이 아니다. (l) 사이드카 자기 홉(`/turn`)에는 목록이 **없다**. (m) 이 읽기들로 모니터에 **접수 번호가 0개** 발행된다
- **검증 AC**: AC-N16

## AC 별 단위 테스트

> PRD 의 각 AC 가 「검증 방법」에 적던 단위·통합 테스트 목록이다(2026-12-13 PRD 에서 옮김). 위 시나리오가 사람이 읽는
> 검증 기준이고, 아래는 그 AC 를 지키는 코드 쪽 테스트다. 이 절에는 `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-N7 단위 테스트

데이터 플레인 단위 테스트가 `review` 작업에 저장된 답이 턴과 `planned` 를 한 커밋에 남기는 것, 그 밖의 상태가 움직이지 않는 것, 모니터가 가져간 뒤의 재전송이 `running` 을 유지하는 것, 거절이 작업을 `review` 에 두는 것, 트랜잭션 중간 실패의 롤백, 다른 작업에 번지지 않는 것, 물어본 것의 보존, 경합에서 턴 1개·전이 1회, 실제 제출 라우트(루프백 `POST /manager-work-db/work/review-answers`)의 201/200/409, 세션 밖 뷰의 가시성을 확인한다(`data-plane/cmd/agent/session_work_request_receipt_test.go`). 7번은 답이 저장되지 않은 `review` 작업을 어떤 writer 도 옮기지 못하는 것으로 확인한다(`session_work_review_test.go` `TestWorkNoWriterLeavesReviewWithoutTheRequest`). 이름 바뀌기 전 id 의 재전송과 스키마 버전 6→7 이름 이행은 `session_work_review_answer_test.go`, 알림 의도는 `session_work_relay_wake_test.go` 가 확인한다. control plane 경로는 다음 턴이 되는 것·재전송·낡은 선택 거절·거절 분류·검토 중이 아닌 작업의 거절·옛 라우트 이름의 부재를 확인한다(`control-plane/internal/api/work_request_test.go`).

### AC-N8 단위 테스트

데이터 플레인 단위 테스트로 선택지의 모양과 `action` 영역(`data-plane/cmd/agent/session_work_choice_schema_test.go`), 질문을 적는 쓰기와 검토를 여는 호출이 보낼 선택지를 요구하는 것(`session_work_review_turn_contract_test.go` `TestReviewTurnQuestionWritersRequireAnOffer`), 기장·턴 쓰기가 선택지를 무효로 만들지 않는 것(`session_work_cas_test.go` `TestWorkBookkeepingAndTurnWritesKeepChoicesValid`), 낡은 선택지의 `stale_choice`(`session_work_request_receipt_test.go`), 고른 원문이 내놓은 선택지 하나를 가리키는 것(`session_work_completion_test.go` `TestReviewChoiceTextMustIdentifyOneOfferedAction`)을 확인한다. control plane 경로의 낡은 선택 거절은 `control-plane/internal/api/work_request_test.go` 가 확인한다.

### AC-N9 단위 테스트

데이터 플레인 단위 테스트로 합의한 컬럼이 **정확히 그 컬럼인 것**·task/turn CRUD와 version CAS·은퇴·DB 전역 턴 순서·열린 턴 큐·동시 쓰기의 단일 승자·replay·인자 검증·상위 스키마 버전 거절을 확인하고(`data-plane/cmd/agent/session_work_test.go`), 턴의 점유·발송 규칙은 `session_work_cas_test.go`(`TestWorkTurnDispatchIsOwnedBoundedAndIdempotent`·`TestWorkTurnDispatchNeedsTheClaimThatHoldsTheTurn` 등)가 확인한다. 옛 저장 형식의 슬롯이 이 이미지에서 그대로 서빙되는 것은 C2 의 픽스처 테스트(`TestStoredManagerWorkDatabaseV10StillServes` 등)가 확인한다.

### AC-N11 단위 테스트

데이터 플레인 단위 테스트로 **두 레인이 실제로 동시에 도는 것**(두 run 이 동시에 활성 — 직렬 워커 하나로는 도달 불가)·서로의 대화와 커서가 분리된 것·`/monitor` 접두가 자기 대화만 서빙하고 나머지를 이름으로 거절하는 것·파드의 레인 목록·옵트인의 오타·잘못된 타입 거절·모니터 상태 디렉터리가 아카이브 밖인 것·레인 MCP 주소 유도와 파싱·incarnation 유일성을 확인한다(`data-plane/cmd/agent/manager_lane_test.go`). **회차마다 새 대화**(11번)는 같은 러너 대역으로 모니터 레인의 연속 성공 턴 어디에도 `--resume` 이 없고 부모 레인은 둘째 턴부터 붙는 것으로 확인한다(`codex_test.go` `TestCodexMonitorLaneStartsEveryTurnFresh`). **접수 번호**는 네 갈래의 섞임을 각각 확인한다 — 거절된 쓰기가 번호를 발급하지 않는 것·같은 원문 두 요청이 다른 번호를 받는 것·앞 런의 번호가 `unknown_run` 이고 같은 번호의 이번 런 것은 정상 응답인 것·버려진 번호가 `expired`·받은 적 없는 번호가 `absent`·형식이 틀린 번호는 추측하지 않고 거절하는 것, 그리고 **세 턴을 실제로 돌려 번호마다 자기 턴의 답만 돌아오고 다른 턴의 말이나 자기 입력 표식이 섞이지 않는 것**·`/turn` 이 루프백 전용인 것(`data-plane/cmd/agent/turn_ticket_test.go`). **넘기기**는 부모 표면에 기록 쓰기가 없는 것·가드가 한 번 더 거절하며 `lane_ask`·`lane_answer` 를 이름으로 말하는 것·모니터와 레인 하나짜리 매니저에게 넘기기 도구가 없고 거절문이 그 이유를 말하는 것·재전송이 처음 번호를 replay 하고 프롬프트를 다시 올리지 않는 것·같은 id 다른 원문이 conflict 인 것·레인이 요청을 받지 않으면 **번호를 발급하지 않고 기억하지도 않는 것**·인자 검증, 그리고 **아무것도 모의하지 않은 통합**으로 「부모가 자기 턴 안에서 넘기고 즉시 번호를 받아 **턴을 놓지 않은 채** 모니터가 원문 그대로의 요청으로 돌고, 기록을 쓰고, 부모가 그 번호로 그 턴의 답을 읽고 기록을 직접 읽는 것」을 확인한다(`data-plane/cmd/agent/session_work_lane_test.go`). 슬롯은 HOME 마다 턴 상태가 따로인 것과 **느린 레인이 빠른 레인의 갱신을 덮지 않는 CAS**를 확인한다(`data-plane/cmd/agent/auth_slot_lane_test.go`). control plane 은 레인 호출이 자기 경로에 닿는 것·레인 아닌 값이 요청 전에 거절되는 것·목록이 파드에서 오는 것(`internal/adapter/agent/lane_test.go`), 레인 read 가 다른 read 처럼 복원하고 stream 은 수동적인 것·목록이 세션의 파드를 찍는 것·레인+도구승인 거절(`internal/service/lane_test.go`), 그리고 **정상 진입점**에서 `/lanes` 가 한 파드를 말하는 것·수동성·레인을 지목한 write 가 그 레인에 닿고 서로 새지 않는 것·커서 분리·오타 400·레인+도구승인 400·레인 하나짜리 타입 501 을 확인한다(`internal/api/lane_test.go`). **실 파드**에서는 정상 생성 경로가 만든 한 파드에서 짝의 env 배선·`/lanes`·각 레인의 관리 설정에서 읽은 실제 MCP 주소·역할별 표면·`lane_ask` 가 **기다리지 않고** 번호를 돌려주는 것·재전송 replay·**모니터 레인의 버퍼에 요청 원문이 나타나는 것**·**두 레인이 동시에 턴 중인 것**·앞 런/미발급 번호의 거절·부모 쓰기 가드·모니터가 쓴 기록을 부모가 읽는 것·레인별 버퍼 분리를 확인한다(`control-plane/test/e2e_auth_pool_9_lane_pair_test.go`). kind에서는 모니터 모델의 응답을 시험 러너가 내보낸다. 파드의 agent가 그 응답을 같은 ticket의 `final_answer`로 수집하고 실제 종료 시각을 기록하는 경로를 검사한다. 외부 구독 로그인과 모델 판단은 별도 검증 대상이다. **운영 적용은 머지·배포 뒤 검증이다.**

### AC-N12 단위 테스트

데이터 플레인 단위 테스트로 `cancelled`가 `task_put`에 받아들여지고 `task_list`로 골라지며 `completed` 선택이 그것을 집지 않는 것·영역 밖 상태는 여전히 거절되고 거절문이 새 영역을 이름으로 담는 것, 백필이 구조화된 두 근거에서만 쓰고 명시 `false`·산문·제목 접두에는 아무것도 하지 않으며 어긋남과 잘못된 모양을 `refused`로 보고하는 것, `[취소]` 접두가 떨어지고 원문이 `task_get`의 `original_title`로 읽히는 것·접두만인 제목이 `title_kept`로 남는 것, `counted_as_delivered`가 `completed`에 앉아 있던 수인 것, 살아 있는 상태의 작업은 구조화된 근거가 있어도 리허설과 실제 모두에서 대상 0·변경 0이고 상태가 사유에 담겨 `refused`로 보고되는 것·`review`에서 `cancelled`로 직행하지 않는 것·쓰기 시점의 WHERE 가 version 과 **상태**를 함께 보아 그 사이 움직인 행을 conflict 로 돌리는 것, 취소가 열린 턴과 dispatch 기장을 건드리지 않는 것, `dry_run`이 아무것도 쓰지 않는 것·페이지 커서·재실행이 아무것도 더 쓰지 않는 것·같은 `request_id` 다른 인자가 conflict 인 것을 확인한다(`data-plane/cmd/agent/session_work_cancel_test.go`). 도구 표면에 이 일회성 도구가 **마지막으로** 등재되는 것은 `manager_work_db_mcp_test.go`가 단언한다. control plane 은 상태 필터 영역이 슬롯과 같은 것으로 확인한다.

### AC-N13 단위 테스트

데이터 플레인 단위 테스트로 **세션의 실제 `db` MCP(tools/call)와 사이드카 루프백 뷰·검토 답변 POST 를 실제로 밟아** 다음을 확인한다 — 영역에 옛 낱말이 없고 `blocked` 가 도구·필터·뷰에서 영역 밖 낱말로 거절되는 것(도구 `invalid_argument`·뷰 400, `TestWorkStatusDomainRefusesTheRetiredBlockedWord`·`session_work_cancel_legacy_test.go` `TestTheWriterInThisImageRefusesTheBlockedWord`), 옛 이미지가 적은 `blocked` 행이 근거의 모양과 무관하게 **디스크를 고치지 않고** `unknown` 과 저장된 낱말·`status_basis` 로 답하며 페이지에서 빠지지 않고 슬롯을 다시 열어도 그대로인 것(`TestWorkLegacyBlocked…` 세 시험), 상태들이 작업 집합을 **분할**하고 여러 페이지·limit 1 의 리필 경로에서도 중복·누락이 없는 것, 꽉 찬 페이지의 커서와 마지막 페이지의 빈 커서, `task_put` 이 전이 제약 없이 쓰는 것, **등록이 작업 행과 쓰기 응답 둘만 쓰고 나머지 레코드가 모두 0건인 것**·도구 표면에 권한 인자가 없는 것, 승인 개설의 축자 질문과 **동일 승인 재요청의 `already_open`**(카운터·version 불변)·다른 결정의 conflict, 증거·남은 일 없는 resume 의 거절과 review 유지, 완료의 검사와 정상 완료, **접수가 `planned` 로 옮긴 뒤에도 근거를 실은 resume·complete 가 돌고 이력에 `from_status` 가 남는 것**·답하지 않은 요청 위의 완료 거절·**열린 리뷰가 있는 작업의 bare `task_put` running·completed 거절과 planned·review·unknown 통과·`task_book_put` 으로 기장을 교체한 뒤의 통과·기록 없는 작업의 평상 경로**, 표시상 `review` 인 작업을 어떤 writer 도 답 없이 떠나지 못하는 것(`TestWorkNoWriterLeavesReviewWithoutTheRequest`), 접수 상태에서의 경합이 **처리·이력 한 번**이고 낡은 카운터가 거절되며 부모 레인은 역할로 막히는 것, 경합에서 **한 승자**와 패자의 재시도가 승인·턴을 중복시키지 않는 것·`request_id` replay, 읽을 수 없는 기장이 덮이지 않는 것, 버전 5 슬롯을 열면 전이 울타리가 걷히고 의도 행 없이 상태가 움직이며 새 슬롯은 그 뒤 버전으로 태어나는 것(`session_work_transition_test.go` `TestOpeningAFencedSlotDropsTheTransitionFence`·`TestANewSlotIsBornPastTheMove`), (`data-plane/cmd/agent/session_work_review_test.go`, `session_work_test.go`, `manager_work_db_mcp_test.go`). 완료 판정의 요구는 AC-N19 의 시험이 확인한다. control plane 은 **정상 진입점**에서 통합된 영역의 200·영역 밖 낱말(옛 `blocked` 포함)의 400 과 `stored_status`·`status_basis` 가 독자에게 도달하는 것을 확인한다(`control-plane/internal/api/work_test.go`). **운영 DB 에는 어떤 마이그레이션도 돌리지 않았다** — 판정은 읽기이고, 운영 적용은 머지·배포 뒤 검증이다.

### AC-N14 단위 테스트

데이터 플레인 단위 테스트가 **실제 레인 짝·실제 매니저 작업 DB·실제 사이드카 요청 경로**로 정상 경로를 확인한다 — 요청이 저장되면 모니터 레인의 대화에 두 id가 나타나고(사람의 말은 **들어 있지 않다**), 모니터가 그 id로 기록을 읽어 그 턴을 가져가며, 부모 레인에는 아무것도 가지 않는다. 그리고 **0건이어야 하는 것**(판단을 기다리지 않는 네 상태 전부 · 레인 하나인 매니저 · 없는 작업·빈 본문·지나간 선택지), **한 번이어야 하는 것**(같은 id 재전송 · 레인이 쥐고 있는 전달의 재발송 금지 · 모니터가 이미 가져간 턴), **다시 보내야 하는 것**(만료된 claim = 회신 유실 · `unknown_run` = 레인 재시작, 둘 다 「두 번째 시도」 표기와 함께), **거절되어야 하는 주소**(다른 파드·루프백 아닌 host·부모의 write·레인의 다른 경로)를 확인한다(`data-plane/cmd/agent/session_work_relay_wake_test.go`). **운영 적용과 실기기 확인은 머지·배포 뒤 검증이다.**

### AC-N16 단위 테스트

데이터 플레인 단위 테스트가 **실제 매니저 작업 DB·실제 사이드카 라우트·실제 홉**으로 네 구별을 각각 확인한다 — 레인 하나인 매니저가 `paired: false` 와 큐 부재로 답하는 것, 닿지 않는 레인이 **이유와 함께** `observed: false` 이고 그 행이 `waiting` 도 `lost` 도 아닌 `unobserved` 가 되는 것(그리고 그때도 행은 디스크에 그대로인 것), 앞 런의 접수 번호가 **레인에게 묻지 않고** 런 비교만으로 `lost_with_lane_restart` 가 되는 것(레인이 그 번호를 「running」이라 주장해도 그렇다), 아무도 집어 가지 않은 행이 `waiting` 인 것, 레인이 돌리고 있는 프롬프트가 **그 턴 번호와 함께** in-flight 인 것, 활동이 `scope` 를 싣고 큐의 내구성과 **별도 필드로** 오는 것, 자기 상태는 답하면서 활동을 못 주는 레인에서 **둘이 함께 무너지지 않는 것**, 큐·홉 상한이 각각 `truncated` 와 `unobserved` 로 **말해지는 것**, 그리고 이 읽기가 **프롬프트를 하나도 큐에 넣지 않고** 파드 밖·GET 아닌 호출이 거절되는 것(`data-plane/cmd/agent/session_work_monitor_view_test.go`). 역대조로 ①「닿지 않는 레인을 0값으로 접기」와 ②「런 비교를 빼고 레인에게 묻기」를 각각 넣어 해당 시험이 **실패하는 것**을 확인했다. control plane 은 **정상 진입점**에서 네 구별이 독자에게 **그대로 도달하는 것**·레인 목록과 `paired` 가 **같은 것**·타입·부재·메서드의 분류를 확인한다(`control-plane/internal/api/work_monitor_test.go`). **공개 목록(7번)** 은 같은 스트림을 투사와 목록에 **함께 통과시켜** 확인한다 — 보조자의 문장과 도구 표시명·시작·실패가 **일어난 순서로** 실리고, 같은 스트림이 나른 **추론·도구 인자·도구 결과·실패 메시지·검색어가 인코딩된 답에 한 글자도 없으며**(대화 쪽은 실패 메시지를 **그대로 유지**한다), 이름 없는 호출과 빈 문장은 **행이 되지 않고**, 두 상한이 `events_dropped`·`truncated` 로 **말해지고**, 두 회차의 목록이 **섞이지 않으며**, 기록되지 않은 회차 세 경우(발행하지 않는 레인·없는 번호·앞 런)가 모두 `collected: false` 인 것. 읽는 길은 **지목된 접수 번호의 읽기만** 목록을 싣고 사이드카 자기 홉은 싣지 않으며 **세 번의 읽기가 접수 번호를 0개 발행하는 것**까지 실제 HTTP 로 본다(`data-plane/cmd/agent/turn_public_events_test.go`). 모듈 사이의 이음은 **에이전트가 실제로 내보내는 바이트**를 control plane 의 모양으로 디코딩해, 네 종류가 살아남고 기록되지 않은 회차가 `collected: false` 로 도착하며 **보류한 것들이 들어갈 칸이 애초에 없는 것**으로 확인한다(`control-plane/internal/session/turn_public_event_test.go`). 역대조로 실패 메시지를 표시명에 실어 보내면 그 시험이 **실패하는 것**을 확인했다. **운영 세션의 실제 모니터 관측과 실기기 확인은 머지·배포 뒤 검증이다.**

### AC-N17 단위 테스트

데이터 플레인 단위 테스트가 **격리된 임시 매니저 작업 DB**에서 **레인 둘을 실제로 세워** 확인한다(`data-plane/cmd/agent/session_work_direct_test.go`) — 지목 전 부모의 쓰기가 거절되고 거절문이 `task_direct_claim` 을 이름으로 대는 것, 지목 뒤 **그 작업은 부모가 쓰고 모니터가 거절되며(거절문이 `selection_id`·`task_direct_get` 을 댄다) 다른 작업은 반대로 그대로인 것**, 직접 진행이 옮기는 여섯과 옮기지 못하는 일곱이 서로 배타적이고 후자가 **인자 앞에서** 거절되는 것, 둘째 지목이 쥔 작업을 이름으로 대며 거절되고 **`state='held'` 행이 1 로 남는 것**, 없는 작업·낡은 `expected_version` 의 거절. **인계**는 모니터가 점유·dispatch 까지 한 턴을 부모가 지목해 ① 열린 턴이 dispatch 기록·seq 와 함께 돌아오고 ② `started_at` 이 보존되고 ③ **토큰이 재발급되어 모니터의 옛 토큰이 더는 그 턴에 행동하지 못하고** ④ 상속한 토큰으로 같은 key·target 을 이어도 **dispatch 기록이 하나인 것**으로 확인한다. **재시작**은 다른 incarnation 의 같은 `selection_id` 재지목이 `already_held` 로 답하고 generation 이 그대로이며 holder 가 갱신되고 version 이 움직여 **재시작 전 version 의 반납이 거절되는 것**, 다른 `selection_id` 는 거절되는 것으로 확인한다. **쓰기 멱등성**은 같은 `request_id` 재호출이 **바이트까지 같은 답**을 주고 토큰을 다시 발행하지 않으며 행이 하나인 것·같은 id 다른 인자가 conflict 인 것으로 확인한다. **반납**은 낡은 version 의 거절·반납 기록(시각·사유·다음 행동)·`open_turns` 가 토큰 없이 실려 오는 것·두 번째 반납의 거절·반납 뒤 **모니터가 다시 쓰고 부모가 못 쓰는 것**·재지목이 generation 2 가 되고 **첫 generation 의 반납 기록이 이력에 그대로 남는 것**으로 확인한다. **넘기기 상호 배제**는 지목한 작업의 `lane_ask` 가 **대역에 아무것도 보내기 전에** 거절되고 다른 작업의 넘기기는 접수 번호를 받으며 반납 뒤에는 이 거절이 사라지는 것으로 확인한다. 레인별 도구 표면과 모니터·단일 레인의 거절은 `session_work_lane_test.go` 가 함께 고정한다. **kind e2e 시나리오는 이 변경에 없다** — 레인 짝 시나리오 9 의 저작 소관(`tbm_session-platform-scenario-e2e`)이고, 그때까지 이 AC 의 검증은 위 단위 스위트다. **운영 적용은 머지·배포 뒤 검증이다.**

### AC-N18 단위 테스트

데이터 플레인 단위 테스트가 **실제 매니저 작업 DB·실제 사이드카 MCP·실제 작업자/레인 런너**로 확인한다 —
  작업자 세션에 배정한 턴에서 `turn_patch` 로 쓴 seq·final·끝 시각이 모두 `invalid_argument` 로 거절되고 기록이 그대로인 것,
  작업자가 아직 끝나지 않았을 때 수거가 `accepted`(영수증·seq)로 답하고 닫기가 `conflict` 인 것, 레인이 작업자의 턴을 읽은 뒤
  `close` 수거가 final·끝 시각을 원문 그대로 쓰고 다시 불러도 바뀌지 않는 것(`session_work_remote_receipt_test.go`), `lane_answer`
  가 `answered` 로 수거하고 `close` 가 모니터의 끝 시각으로 닫는 것(`session_work_review_turn_contract_test.go`·
  `session_work_terminal_evidence_test.go`), 부모 답이 묶이지 않은 요청은 수거되지 않고 묶인 답은 한 번에 `explanation` 과 끝 시각으로
  닫히는 것, `turn_append` 의 `response` 거절, 수거된 영수증 위의 `not_accepted` 거절, 완료 판정이 지금의 기준으로만 통과하는 것,
  **버전 7 슬롯이 열릴 때 관측 행이 발송 기록·턴·판정 표로 옮겨지고 일곱 테이블과 트리거가 사라지며, 열린 턴이 레인 없이 기록만으로
  닫히는 것**(`session_work_collect_test.go`), 회수 검사가 열린 결과 턴을 보존된 것으로 세고 작업자가 끝나지 않은 턴을 거절하는 것
  (`monitor_reclaim_test.go`). 실파드에서는 시나리오 9 의 결과 도우미(`control-plane/test/e2e_lane_result_helpers_test.go`)가
  `lane_answer` 수거와 `turn_collect` 닫기를 밟는다. **운영 적용과 실세션 확인은 머지·배포 뒤 검증이다.**

### AC-N19 단위 테스트

데이터 플레인 단위 테스트가 실제 매니저 작업 DB·실제 사이드카 MCP 로 확인한다 — 판정 없는 `task_put(completed)` 가
  `conflict` 이고, 남은 일이 있는 판정이 거절되며, 판정 뒤 기준을 바꾸며 완료하는 쓰기가 거절되고, 판정이 있으면 완료되고 끝난 작업의
  제목 고침은 막히지 않는 것(`TestCompletionNeedsTheMonitorsVerdict`), 옛 이름 `completion_check` 로 보낸 판정이 같은 판정으로 읽히고
  두 이름이 어긋나면 거절되는 것(`TestACompletionCheckIsReadAsTheVerdict`), 자유 입력으로 답한 검토가 `outcome.accepted` 없이 모니터의
  판정만으로 완료되는 것(`TestWorkReviewCompletesOnTheMonitorsVerdictWhateverTheAnswer`), 판정이 물러난 뒤 검토 완료가 거절되는 것
  (`TestWorkReviewCompletionNeedsTheVerdict`), 버전 8 슬롯의 표 이름이 바뀌고 두 표가 함께 있으면 거절되는 것
  (`TestAVersionEightSlotRenamesItsCompletionChecks`). 실파드에서는 시나리오 9 의 결과 도우미가 판정을 남기고 완료한다.
  **운영 적용과 실세션 확인은 머지·배포 뒤 검증이다.**
