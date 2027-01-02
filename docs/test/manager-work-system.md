# 테스트 문서: 매니저 작업 체계

## 검증 대상 AC
- AC-N7: 검토에 남긴 답은 사라지지 않고, 그 작업에 붙는다 (PRD: 매니저 작업 체계)
- AC-N8: 검토에는 무엇을 정해야 하는지와 고를 수 있는 답이 함께 온다 (PRD: 매니저 작업 체계)
- AC-N11: 맡긴 일이 도는 동안에도 매니저와 바로 이야기할 수 있다 (PRD: 매니저 작업 체계)
- AC-N13: 「검토」로 보이는 작업만 내 차례다 (PRD: 매니저 작업 체계)
- AC-N14: 답하면 기다리던 일이 바로 이어진다 (PRD: 매니저 작업 체계)
- ~~AC-N15: 상태를 쓰는 것은 사건이다~~ — **2026-12-12 퇴역**. 2026-12-13 PRD 본문에서 빠져 [이력](../prd/history/manager-work-system.md)에만 있다. 시나리오 13 은 그 자리의 지금 계약(AC-N13 9번)을 본다
- AC-N16: 내 일을 지금 누가 보고 있는지 알 수 있다 (PRD: 매니저 작업 체계)
- AC-N17: 「이건 네가 직접 끝까지 봐 줘」라고 한 작업은 대화하던 매니저가 직접 맡는다 (PRD: 매니저 작업 체계)
- AC-N18: 작업에 적힌 결과는 일한 쪽이 실제로 한 답이다 (PRD: 매니저 작업 체계)
- AC-N19: 「완료」는 약속한 기준을 채웠다는 뜻이고, 그 근거가 남는다 (PRD: 매니저 작업 체계)
- AC-N20: 일이 끝난 뒤 남은 그 자리만 모니터가 치운다 (PRD: 매니저 작업 체계)
- AC-N22: 직접 맡은 일도 판단할 것이 있을 때만 움직인다 (PRD: 매니저 작업 체계)
- AC-N23: 직접 맡은 일은 정한 데까지만 하고, 끝나면 내려놓는다 (PRD: 매니저 작업 체계)
- AC-N24: 끝난 작업이 쓰던 세션은 정리되거나, 남은 이유가 있다 (PRD: 매니저 작업 체계)
- AC-N25: PR 과 커밋의 상태는 짐작이 아니라 지금 GitHub 에서 확인한 것이다 (PRD: 매니저 작업 체계)
- AC-N26: 맡긴 일에 필요한 사실은 매니저끼리 확인하고, 사람에게 심부름을 시키지 않는다 (PRD: 매니저 작업 체계)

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
  (b) 201 이고 응답이 새 턴을 돌려준다. 레인 짝이면 `notice` 가 붙는다(`accepted` 또는 `pending`). (c) `t1` 은 `planned`·version +1 이고, 열린
  턴이 하나 늘었으며 그 출처는 `review_answer`·`ans-1` 이다. 질문·선택지·`q` 턴·「무엇을·왜」·완료 기준은 그대로이고 `q` 는 닫히지 않았다.
  레인 짝이면 모니터 레인의 대화에 `t1` 과 새 턴의 id 가 나타나고 사람의 문장은 들어 있지 않으며, 부모 레인에는 아무것도 가지 않는다.
  (d) 200·`replayed: true` 이고 턴 수·상태(`running`)·version 이 그대로다. (e) 409 이고 아무것도 바뀌지 않는다. (f) 둘 다 409 —
  자유 입력은 검토 중이 아님(`not_in_review`), 선택을 실은 것은 낡은 선택(`stale_choice`) — 이고 `t2` 에 턴이 늘지 않는다. (g) 409(`task_closed`)이고
  턴이 늘지 않는다. (h) 404·404·501 이고 아무것도 저장되지 않는다. (i) 둘 다 404(또는 405)이고 아무것도 저장되지 않는다
- **📌 보완 (2026-12-13) — 응답에 `notice` 가 없다**: (b) 의 「레인 짝이면 `notice` 가 붙는다」는 더 이상 기대가 아니다. 응답은 `{turn, replayed}` 뿐이다(AC-N14 2026-12-13 보완).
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
- **실행 단계**: (a) `codex-manager` 세션을 만들고 `GET /api/v1/sessions/{id}/lanes`를 부르고 그 워크로드 파드를 조회한다 → (b) 레인을 지목하지 않은 `write`와 `lane: "monitor"`인 `write`를 **거의 동시에** 보내고, 각 레인을 `read`로 읽는다 → (c) 한 레인의 `nextOffset`으로 다른 레인을 `read`한다 → (d) `lane: "Monitor"`(오타)로, 그리고 `lane`과 `toolApprovals`를 함께 써서 `write`를 보낸다 → (e) 모니터 레인에서 `task_put`으로 작업을 쓰고, 부모 레인에서 `task_get`·`task_list`로 읽은 뒤 부모 레인에서 `task_put`으로 새 `planned` 작업을 등록하고, 그 작업을 다시 `task_put`으로 고쳐 본다 → (f) 사람이 부모 레인에 말을 걸어 **그 턴이 도는 동안** 부모 레인에서 `lane_ask({request, request_id})`를 부르고, 돌아오는 데 걸린 시간을 재고, 모니터 레인을 `read`하고 두 레인의 큐 상태를 **같은 시점에** 본다 → (g) 같은 `request_id`·같은 원문으로 `lane_ask`를 다시 부르고, 이어 같은 id·다른 원문으로 부른다 → (h) (f)의 접수 번호로 `lane_answer`를 부른다. 이어 **앞 런의 번호**(런 부분이 다른 번호)·**발급되지 않은 번호**·**형식이 틀린 번호**로 각각 부른다 → (i) 모니터 레인의 큐를 채운 상태에서 `lane_ask`를 불러 레인이 요청을 받지 못하게 한다 → (j) 세션을 동결한 뒤 `GET …/lanes`를 부르고, 복원해서 부모 레인과 모니터 레인을 각각 `read`한다 → (k) 모니터 레인이 돌고 있는 접수 번호를 들고 **워크로드 컨테이너를 재시작**시킨 뒤 그 번호로 `lane_answer`를 부른다 → (l) 모니터 레인에서 `lane_ask`·`lane_answer`를 부르고, `manager-monitor-lane`을 `"true"`로 바꾼 ConfigMap으로 파드를 다시 띄운다
- **기대 결과**: (a) `paired: true`이고 레인이 둘이며 **두 레인의 `pod`가 같은 하나**다. 파드의 PVC 볼륨은 여전히 슬롯 하나이고, 컨테이너 수·포트·Service·NetworkPolicy가 짝 없는 매니저와 같다. 워크로드 컨테이너가 `MANAGER_MONITOR_LANE`·`MANAGER_MONITOR_STATE_DIR`을 받고, 사이드카는 `MANAGER_MONITOR_STATE_DIR`을 받지 않는다 — 사이드카가 받는 것은 요청을 올릴 레인의 주소(`MANAGER_MONITOR_WRITE_URL`, 이 파드의 루프백)와 같은 옵트인뿐이다. (b) **두 턴이 동시에 돈다**(부모의 긴 턴이 모니터의 턴을 붙잡지 않는다). 각 레인의 읽기에 **자기 프롬프트만** 있고 상대의 것은 없다. (c) 빈 payload가 오거나 그 레인의 자기 커서 기준으로 답하며, 한 레인의 offset이 다른 레인에서 뜻을 갖지 않는다. (d) 둘 다 400이고 아무 레인에도 아무것도 쓰이지 않는다. (e) 부모의 `task_get`·`task_list`가 모니터가 쓴 작업을 **그대로 읽고**, 부모가 등록한 새 작업을 모니터가 읽는다. 있는 작업을 고치는 부모의 `task_put`은 그 기록이 모니터 레인의 것이라는 말과 `task_direct_claim`·`lane_ask`를 이름으로 알려 주며 거절된다. 부모 레인의 `tools/list`에 기록 쓰기 도구가 **없다**. (f) `lane_ask`가 **턴을 기다리지 않고 즉시** `ticket`·`lane: "monitor"`·`replayed: false`로 돌아오고(부모의 턴은 계속 돌고 있다), 모니터 레인의 읽기에 **요청 원문이 그대로** 나타나며 — 아무도 그 레인에 `write`하지 않았는데 — **두 레인의 큐가 같은 시점에 모두 non-idle**이다. (g) 같은 id·같은 원문은 **같은 `ticket`에 `replayed: true`**이고 모니터에게 프롬프트가 다시 올라가지 않는다. 같은 id·다른 원문은 `conflict`다. (h) 접수 번호가 그 턴을 가리킨다 — `queued`/`running`/`done` 중 하나와 그 턴의 `seq`, 끝났으면 **그 턴이 쓴 출력과 종료 상태**이며 다른 턴의 말이나 자기 입력 표식은 섞이지 않는다. 앞 런의 번호는 **`unknown_run`**(그 런의 같은 번호 턴을 답하지 않는다), 발급되지 않은 번호는 **`absent`**, 형식이 틀린 번호는 **거절**이다. (i) **접수 번호가 발급되지 않는다** — 요청을 받지 못했다는 오류만 돌아오고, 나중에 물어볼 번호가 생기지 않으며 그 `request_id`는 기억되지도 않는다. (j) 동결 중 `/lanes`는 **422**이고 파드를 되살리지 않는다. 복원 뒤 부모 레인은 자기 대화를 이어 가고 **모니터 레인은 새 대화로 시작**하며, **작업·턴 원장은 매니저 작업 DB에 그대로** 있다. (k) 그 번호가 **`unknown_run`**이다 — 미전달 요청의 자동 재전송은 없고, 다시 물을지는 부모가 정한다. 원장에 남은 작업·턴은 그대로다. (l) 모니터의 `lane_ask`·`lane_answer`는 **그 답이 자기가 들어 있는 턴**이라는 말과 함께 거절되고, 오타 값 ConfigMap으로는 파드가 **시작에 실패**한다 — 레인 하나인 매니저로 조용히 돌지 않는다
- **검증 AC**: AC-N11
### 시나리오 11: 사람이 판단하는 상태는 review 하나이고, 옛 blocked 는 퇴역했다
- **사전 조건**: 파드가 살아 있는 `codex-chat` 세션과 그 슬롯의 작업 — ⑴ 상태 `running` 의 새 작업, 그리고 **옛 이미지가 `blocked` 로 적어 둔 다섯**: ⑵ 기장 없음, ⑶ 기장 `details.review: {target, applied: false}`, ⑷ 기장 `details.technical_wait: {owner, due, retry}`(셋 다), ⑸ 기장 `details.technical_wait: {owner, retry}`(`due` 없음), ⑹ 기장 `details.technical_wait: "CI 가 도는 중입니다"`(산문) — ⑷~⑹ 은 퇴역한 [기술적 대기](../codebase/manager-work-system/retired-terms.md#기술적-대기-technical-wait) 키가 남은 기장이다. control plane 접근
- **실행 단계**: (a) 세션에서 `task_put` 으로 어떤 작업의 상태를 `blocked` 로 쓰려 하고, 그 작업을 `task_get` 으로 읽고 슬롯의 저장된 값을 본다 → (b) `task_list({status: "review"})` 와 `task_list({status: "blocked"})` 를, 이어서 `task_list({status: "held"})` 를 부른다 → (c) 다섯 레거시 작업을 `task_get` 으로 읽는다 → (d) `task_list({limit: 1})` 로 모든 상태를 하나씩 끝까지 페이지한다 → (e) ⑴ 에 턴을 하나 더하고 `task_review_open` 으로 실제 대상(레포 읽기 권한)·범위·승인 경로·질문·근거를 기록한다. 이어서 **같은 target·scope·route** 로 다른 `request_id` 로 다시 부르고, 다른 target 으로도 부른다 → (f) 앱에서 그 작업에 요청을 제출하고(`POST …/work/tasks/{id}/review-answers`) 작업을 다시 읽는다 → (g) `task_review_resume` 을 `outcome.evidence` 없이, 이어서 `outcome.remaining` 없이 부르고 작업을 읽는다. 그다음 둘을 채워 부른다 → (h) `task_review_complete` 를 미수락·다른 완료 기준·남은 일 있음·열린 요청 있음·미적용 결정 있음으로 각각 부르고, 전부 갖춘 뒤 부른다 → (i) ⑵ 를 `task_review_resume` 으로 재개하고 그 작업의 기장과 턴을 본다 → (j) `task_put` 으로 ⑴ 을 `running` → `review` 로, 그리고 review 인 작업을 `completed` 로 쓴다. 이어 새 작업을 `planned` 로 등록한 직후 **슬롯의 모든 `sp_work_*` 테이블 행 수를 세고**, `task_put` 만으로 `planned` → `running` → `completed` 로 옮긴다 → (k) 조사 결과만 전달하고 `completed` 로 적힌 작업에, 사용자의 정정 진술과 모니터의 턴 대조를 근거로 담아 `task_review_open` 을 **한 번** 부른다 → (l) control plane 의 작업 목록을 `status=review` 와 `status=blocked` 로 읽는다
- **기대 결과**: (a) `invalid_argument` 로 거절되고 슬롯에 저장된 값은 그대로다 — 이 이미지는 옛 낱말을 받지 않는다(2026-12-12 퇴역). (b) `review` 필터는 답하고, `blocked`·`held` 는 모두 `invalid_argument` 로 거절된다(빈 페이지가 아니다). (c) 다섯 모두 이 이미지가 모르는 값이라 **`unknown`** 으로 답하고 `stored_status: "blocked"`·`status_basis` 를 함께 담는다 — 기장의 `review`·`technical_wait` 는 판정에 쓰지 않는다. **어느 것도 `blocked` 로 답하지 않으며**, 슬롯의 저장된 값은 다섯 다 **그대로 `blocked`** 다. ⑴ 에는 `stored_status`·`status_basis` 가 **없다**. (d) 상태별 페이지의 합집합이 작업 전체와 같고 **어느 작업도 두 번 나오지 않는다**. 꽉 찬 페이지는 커서를 들고, 마지막 페이지의 커서는 빈 문자열이다. (e) 첫 호출은 `already_open: false` 로 작업을 `review` 로 옮기고 질문이 그 턴에 **축자** 들어간다. 같은 결정의 재요청은 **`already_open: true` 로 아무것도 쓰지 않고**(작업 version·turn_version·book_version 불변) 둘째 승인이 생기지 않으며, 다른 결정은 `conflict` 다. (f) 요청은 **턴 하나**가 되고 작업은 **여전히 `review`** 다 — 제출만으로는 권한이 생기지도 상태가 움직이지도 않는다. (g) 증거 없는 resume 과 남은 일 없는 resume 은 모두 거절되고 작업은 **`review` 에 머문다**(승인 미적용은 review). 둘을 채우면 `running` 이 되고, 그 승인은 `details.review_history` 에 **확인 근거와 함께** 남고 열린 기록은 사라지며 **턴은 손대지 않았다**(질문이 그대로 있다). (h) 다섯 거절이 각각 제 이유를 말하고 작업은 `review` 를 벗어나지 않는다. 전부 갖추면 `completed` 가 되고 닫힌 항목이 이력에 쌓인다. (i) ⑵ 는 `unknown` 으로 보여 열린 검토가 없으므로 `task_review_resume` 이 `conflict` 로 거절된다 — 옛 행은 검토 흐름을 타지 않는다. (j) **둘 다 그대로 쓰인다** — 상태 값에 전이 제약이 없고(목표 모델의 「`completed` 의 정정」이 그 성질에 기댄다) 새 낱말이 별칭보다 불리하게 다뤄지지 않는다. 다만 울타리 없이 쓴 `review` 는 **기장을 남기지 않으므로** 「묻는 것: 미기록」으로 보인다. 등록 직후 행이 있는 테이블은 **작업 행과 쓰기 응답 둘뿐**이고 기장·카운터·출처·턴·claim·dispatch·모니터는 **전부 0건**이다 — 실행을 금지하는 플래그 같은 레코드가 합성되지 않는다. `planned → running → completed` 는 `task_put` 만으로 되고 추가 착수 승인·토큰·두 번째 호출을 요구하지 않으며, 그 답은 작업 하나만 담는다. (k) 그 **한 번의 호출**로 작업이 `review` 로 돌아오고 `review.basis` 에 정정 근거가 남으며, **턴은 손대지 않는다**(전달된 조사 결과가 그대로 있다) — 없던 `running` 을 거치지 않는다. (l) `status=review` 는 200, `status=blocked` 는 400 이고, 레거시 행의 레코드는 `unknown` 으로 `stored_status`·`status_basis` 를 담아 **바깥에서도 저장된 값을 볼 수 있다**
- **검증 AC**: AC-N13

### 시나리오 10: 판단을 기다리던 작업에 사람이 답하면 그 모니터 레인이 그 자리에서 알고, 한 번만 가져간다
- **사전 조건**: 시나리오 9의 SUT(`manager-monitor-lane: "1"`인 `codex-manager` 세션 하나, 두 레인이 떠 있다)와 그 슬롯 원장의 작업 둘 — `review`인 `t-review`(열린 턴 없음)와 `running`인 `t-running`
- **실행 단계**: (a) 모니터 레인에서 `t-review`에 선택지 둘이 붙은 턴을 쓴다 → (b) 앱 경로로 `POST /api/v1/sessions/{id}/work/tasks/t-review/review-answers`를 **선택지 원문**과 그 `choice_turn_id`로 보내고, 응답의 `relay`와 모니터 레인의 `read`를 본다 → (c) `t-running`에 같은 식으로 답을 보내고 모니터 레인의 `read`와 응답을 본다 → (d) (b)와 **같은 `id`·같은 본문**으로 다시 보낸다 → (e) 없는 작업 id로, 빈 본문으로, 그리고 (a)보다 **뒤에 쓴 턴이 있는 상태에서 (a)의 `choice_turn_id`**로 각각 보낸다 → (f) 부모 레인이 긴 턴을 도는 동안 또 다른 `review` 작업에 새 `id`로 답을 보낸다 → (g) 모니터 레인에서 그 턴에 `started_at`을 쓴 뒤, 또 다른 `review` 작업에 새 요청을 보낸다 → (h) 워크로드 컨테이너를 재시작시킨 뒤 `review` 작업에 새 요청을 보낸다 → (i) 레인이 하나인(`manager-monitor-lane` 없는) 매니저 세션에서 `review` 작업에 요청을 보낸다
- **기대 결과**: (a) 선택지가 그 턴에 붙는다. (b) 201이고 `notice.state: "accepted"`·`attempts: 1`이며, **모니터 레인의 읽기에 `task_id=t-review`와 그 `turn_id`·`delivery`·`attempt=1`이 나타나고 사람의 말은 그 안에 없다**. 부모 레인의 읽기에는 아무것도 늘지 않는다. (c) 409 `not_in_review`이고 **턴이 남지 않으며** 모니터 레인에 아무것도 가지 않는다 — 기다리던 작업이 아니므로 답을 받지 않는다(2026-12-12). (d) 200·`replayed: true`이고 턴은 하나이며 `relay.state: "accepted"`, 모니터 레인에 **두 번째 프롬프트가 가지 않는다**. (e) 각각 404·400·409(`stale_choice`)이고 **모든 경우 모니터 레인에 0건**, 원장은 그대로다. (f) 부모의 턴은 멈추지 않고, 모니터 레인은 한가하면 즉시, 돌고 있으면 **자기 큐에서 기다렸다가** 그 전달을 받는다 — 어느 쪽이든 전달은 하나다. (g) 그 턴에 대한 전달은 **다시 가지 않고** 그 의도 행이 사라진다(모니터가 이미 가져갔다). (h) 재시작으로 앞 런의 접수 번호가 `unknown_run`이 되므로 **그 전달만 `attempt=2`로 한 번 더** 가고, 이미 모니터가 가져간 턴에는 가지 않는다. (i) 201이고 `relay`가 없으며, **부모 레인에도 아무것도 가지 않는다** — 알릴 상대가 없는 것은 실패가 아니다
- **📌 보완 (2026-12-13) — 답변 통지는 한 번 보내고 끝이다(AC-N14 보완)**: (b) 응답에 `notice` 가 없고, 모니터 레인의 읽기에는 `task_id`·`turn_id`·`delivery` 가 나타나며 `attempt=` 는 없다. (d) 재전송은 아무것도 보내지 않는다. (g) 통지 행은 없다 — 모니터 쪽 규칙(시작된 턴이면 아무것도 하지 않음)이 같은 일을 한 번으로 지킨다. (h) 재시작으로 큐에 있던 프롬프트가 사라져도 **다시 보내지 않는다** — 그 답은 모니터의 정기 회차가 열린 턴으로 찾고, 시작하지 않은 검토 답변 턴을 먼저 집는다. 추가로 (j) 레인이 거절한 통지는 저장을 실패시키지 않고(201), 다음 답이 그것을 다시 들고 가지 않는다. 데이터 플레인 단위 테스트(`TestANoticeTheLaneWouldNotTakeIsNotRetried`, `TestAResentRequestSendsOneNoticeRatherThanTwo`, `TestRoundPutsAnUnstartedReviewAnswerFirst`, `TestTheNoticeRecordIsDroppedOnOpen`)가 확인한다.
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
- **📌 보완 (2026-12-13) — 큐가 없다(AC-N16 보완)**: 통지 행이 없으므로 사전 조건의 「전달 행이 남아 있다」와 (d)·(f) 의 단계, (b) 의 큐(`durable: true`), 큐 상한에 관한 검증 경계는 더 이상 해당하지 않는다. (a)·(b) 의 답에 `queue` 필드가 **아예 없다**. 남는 기대는 쌍 여부·레인의 관측 여부와 이유·이 런의 활동이다. 데이터 플레인 단위 테스트 `TestTheMonitorViewCarriesNoQueueOfNotices` 가 확인한다.
- **검증 AC**: AC-N16

### 시나리오 20: 일이 끝난 뒤 남은 그 자리만 모니터가 치운다
- **사전 조건**: 스냅샷으로 끝난 워커 세션의 파드가 남아 있고, 그 워커가 맡았던 작업이 모두 끝났고, 그 결과가 슬롯의 매니저 작업 기록에 다 모여 있다. 그 파드의 UID 로 이름 붙은 불변 grant ConfigMap(`monitor-reclaim-<pod UID>`)이 슬롯 번호·작업자 테넌트·세션·파드 이름·UID·노드를 적고 있고, 그 ConfigMap 의 UID 가 `control-plane` Deployment 에서 승인돼 있다. 슬롯 저장소를 붙인 매니저 파드가 그 슬롯의 Lease 를 쥐고 있고, 레인 짝이 켜져 있다.
- **실행 단계**: (a) 모니터 레인이 그 워커의 작업이 모두 끝나고 기록이 다 모인 뒤 회수 도구를 그 파드의 좌표로 부른다 → (b) 아직 끝나지 않은 작업이 남아 있거나 그 워커의 턴마다 발송 기록과 끝 시각이 맞지 않는 상태에서 같은 부름을 반복한다 → (c) 허가에 없는 대상·좌표가 하나라도 어긋난 대상·다른 슬롯의 파드로 같은 부름을 한다 → (d) 그 슬롯의 Lease 를 쥐지 않은 파드에서 같은 부름을 한다 → (e) 같은 UID 를 다른 좌표로 다시 부른다 → (f) 회수가 끝난 뒤 그 파드의 남음을 따로 본다
- **기대 결과**: (a) 그 자리만 사라진다 — 다른 파드도 다른 세션의 기록도 그대로다. 회수 전 그 파드의 스냅샷과 삭제 봉인은 지켜진다. (b) 거절된다 — 아무것도 지워지지 않고 회수 기록도 남지 않는다. (c) 모두 거절된다 — 좌표가 하나라도 어긋나거나 허가에 없는 대상이면 아무것도 바뀌지 않는다. (d) 거절된다 — 자리를 쥔 파드만 그 일을 할 수 있다. (e) 거절된다 — 한 UID 는 한 좌표에만 속한다. (f) 회수의 답은 `accepted`·`terminating`·`absent` 셋 중 하나이고, 파드가 실제로 없어졌는지는 그 답이 아니라 따로 본다.
- **검증 경계**: 회수 도구는 모니터 레인의 사이드카 안에서만 서고, 레인 짝이 켜져 있고 그 레인의 증명 다이제스트가 맞을 때만 목록에 오른다. 허가는 대상 파드의 UID 로 이름 붙은 불변 ConfigMap 이고 그 UID 를 `control-plane` Deployment 가 승인해야 하며, 신원은 이름이 아니라 슬롯의 Lease 홀더로 정한다 — 브라우저도 control-plane 의 공개 API 도 이 표면에 닿지 않는다. 그래서 이 시나리오의 검증은 단위 테스트가 맡고, e2e 등재표의 `manager-work-system.md#시나리오 20` 예외 행이 그 대체 검증 수단을 적는다.
- **검증 AC**: AC-N20

## AC 별 완료 조건

> [PRD](../prd/manager-work-system.md)의 각 AC 가 무엇을 만족해야 하는지 — 코드·테스트가 「AC-N7 3번」처럼 가리키는 번호 항목 — 는
> 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만 적고, 각 AC 의 검증 방법도 여기 있다. 번호는 바꾸지 않고, 빠진 번호는 퇴역한 항목이다(원문은
> [PRD 이력](../prd/history/manager-work-system.md)). 이 절에는 `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-N7 완료 조건

> AC-N7: 검토에 남긴 답은 사라지지 않고, 그 작업에 붙는다

- **1.** **저장 위치는 작업 기록의 턴이다.** 답은 그 작업의 **다음 턴**과 그 출처(`sp_work_turn_origin`, `origin = review_answer`, `source_id = id`)로 **한 커밋**에 남는다(AC-N9). `(origin, source_id)` 유니크가 재전송을 둘째 턴으로 만들지 않는다. 턴의 `request` 칸과 선택지의 `request_text` 는 처음 맡긴 일도 담는 넓은 이름이라 그대로다.
- **2.** **경로는 POST 세 단이고, 저장은 수동적이다.** control plane `POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers`(`{id, text, author, choice_turn_id?}`) → 에이전트 `/work/review-answers` → 사이드카 `POST /manager-work-db/work/review-answers`(루프백 전용). 작업 id 는 경로에 있으므로 본문이 다른 작업을 겨눌 수 없다. 접근으로 세지 않고 스냅샷을 복원하지 않으며 턴을 시작하지 않는다. 범위 규칙은 AC-K2 와 같다(남의 테넌트는 없는 세션과 동일). `author` 는 사람을 인증한 경계에서 호출자가 스스로 도출한 **기장**이고, 답의 본문은 사람의 입력일 뿐 세션이 할 수 있는 일의 범위를 넓히지 않는다.
- **3.** **판정 순서와 응답.** 판정은 저장된 낱말이 아니라 **읽기 경로가 그 작업에 답하는 상태**(`workStatusAsShown`)로, 이 저장이 턴을 더하기 **전에** 한다.
   - ① **같은 id 재전송**은 어떤 판정보다 먼저 이미 있는 그 턴으로 답한다(200, `replayed`). 상태를 다시 옮기지 않으므로, 앱이 응답을 못 받아 다시 보낸 늦은 재시도가 모니터가 가져간 작업을 큐로 끌어내리지 않는다. 같은 id·다른 본문은 conflict(409)다. 이름이 바뀌기 전 출처 `app_request` 로 저장된 id 의 재전송도 그 턴으로 답한다.
   - ② 없는 작업은 404, 지워진 작업은 conflict(409)다.
   - ③ 보이는 상태가 `completed`·`cancelled` 이면 `task_closed`(409). 정정이나 후속은 **새 작업**이다 — 사람은 채팅으로 매니저에게 말한다.
   - ④ 보이는 상태가 `review` 가 아니면(`planned`·`running`·`unknown`) 아무도 묻지 않았으므로 `not_in_review`(409). 덧붙일 말은 채팅으로 매니저에게 한다. 다만 선택을 실었으면 화면이 낡은 것이므로 `stale_choice`(409)다 — 앱이 사람이 쓴 초안을 지우지 않고 다시 읽게 하려는 구분이다.
   - ⑤ `review` 인데 `choice_turn_id` 가 지금 검토가 내놓은 선택지의 턴이 아니면 `stale_choice`(409, AC-N8 3번).
   - 그 밖의 응답: 201 저장 · 404 없는 세션 · 409 파드 없음 · 501 매니저 작업 DB 없는 타입 · 400 형식. 거절은 어느 것도 턴을 남기지 않는다.
- **4.** **수용된 답은 검토를 `planned` 로 접수한다** — 6번이 정한 그대로다. 새 턴과 `review` → `planned` 와 작업 `version` 상승이 **같은 커밋**이고, 어느 단계가 실패하면 작업은 `review` 에 그대로 남는다. 여기서 `planned` 는 「들어왔고 아직 아무도 인수하지 않았다」는 접수 대기이며 승인도 착수도 아니다. 앱의 별도 PUT 이나 낙관적 상태 변경이 이 전이를 대신하지 않는다.
- **5.** **물어본 것은 보존된다.** 질문과 그 옆 선택지, 질문이 적힌 턴, 작업의 「무엇을·왜」와 완료 기준, 부모의 기장은 손대지 않는다. 사람이 문장을 보낸 것만으로 결정이 정리되지는 않는다.
- **6.** **처리는 모니터 레인이 한다.** 저장이 커밋된 뒤 그 작업의 모니터 레인에 두 id(`task_id`·`turn_id`)를 한 번 보낸다(AC-N14). 모니터가 답의 내용과 그 사람이 실제로 가진 권한을 대조하고, **실제 후속 배정이 있을 때만** `running` 을 쓴다 — 수락·보류·설명·적용되지 않은 승인은 그 자체로 아무 상태도 옮기지 않는다. 작업을 닫는 것은 모니터의 완료 판정이고, 검토 답변은 그 근거일 뿐이다(AC-N19). 부모 레인은 기록을 쓰지 않으며(AC-N11 3번), 레인이 하나인 매니저는 알릴 상대 없이 자기 회차에서 같은 턴을 찾는다.
- **7.** **`review` 를 떠나는 길은 검토 답변의 저장 하나다.** 표시상 `review` 인 작업은 일반 `task_put` 으로도, `task_review_resume`·`task_review_complete` 로도 다른 상태로 옮겨지지 않는다(conflict) — 그 쓰기는 사람의 질문에 사람 대신 답하는 일이고, 저장된 답 없는 `planned` 는 답이 아니라 빈 큐 자리다. 먼저 받은 승인, 그려 놓고 보내지 않은 선택, 다른 곳에서 준 승인, 누군가 수락한 결과는 어느 것도 그 답이 아니다. 질문을 열어 둔 채 작업을 고치는 것은 된다 — 상태를 `review` 로 두고 쓴다. 두 검토 호출이 맞출 쪽은 AC-N13 12번이 정한다.
- **8.** **부모 채팅에서 한 답도 같은 저장이다.** 부모 레인의 `task_review_answer`(`{task_id, review_turn_id, question, message, choice?, context?}`)가 1·3·4·5번의 저장을 그대로 부른다 — 같은 트랜잭션, 같은 거절, 같은 한 번의 전달이다. `review` 인 작업이면 직접 진행(AC-N17)으로 쥐지 않아도 된다.
   - **본문은 부모가 옮긴 글이 아니다.** 에이전트가 받은 메시지(`/write`, 도는 턴에 넣은 `/steer`)를 사람의 말로 입증된 것과 아닌 것 각각 최근 64개까지 메모리에 두고, 사이드카가 루프백 `GET /person-messages` 로 읽어 `message` 와 **전체가 같은** 것을 찾아 그 원문을 저장한다. 일부만 같거나 아직 큐에 있어 모델이 읽지 않은 것이면 `message_not_found` 다. 에이전트가 재시작하면 앞의 메시지는 확인할 수 없어 거절한다.
   - **사람이 앱 채팅에 친 말로 입증돼야 한다.** control plane 은 토큰으로 증명된 ServiceAccount(AC-K1)가 `PERSON_CHAT_SERVICE_ACCOUNTS` 에 있을 때만 에이전트에 `X-Session-Person-Message` 를 붙인다. 앱 채팅 백엔드의 전용 계정만 넣는다. 다른 세션(K3s MCP 의 계정), 앱의 세션 탭 계정, 토큰 없는 호출(운영자 화면 포함), 파드 안에서 쓴 예약·이벤트는 같은 문장이어도 `sender_not_proven` 이고, 부모는 앱의 검토 화면에서 답하도록 안내한다. 설정이나 헤더가 없으면 아무 메시지도 입증되지 않는다.
   - **지금 열린 질문에 대한 답이어야 한다.** `review_turn_id`·`question` 이 지금 검토와 다르거나 메시지가 검토를 열기 전에 온 것이면 `stale_review` 다.
   - **선택지를 고쳐 말한 답은 결정이 아니다.** 메시지가 `choice` 하나를 가리키는 말뿐일 때만(「2번」, 선택지의 이름이나 문장 그대로) 앱에서 고른 것과 같이 결정으로 기록한다. 말이 더 붙으면 원문이 답이고, 가리킨 선택지는 `sp_work_chat_answer` 에 참고로만 남는다(`decided: false`).
   - **맥락은 원문과 따로 남는다.** 질문·가리킨 선택지·부모가 적은 `context` 는 `task_get`·`turn_list` 의 `chat_answers` 로 읽는다. 턴의 `request` 에는 사람의 말만 있다.
   - **전달은 한 번이고 어디로 갔는지 답한다**(`handoff`). 직접 진행 중이면 `parent_direct`(부모에게 직접 진행 이벤트), 아니면 `monitor_notified` 또는 통지를 못 받은 `monitor_next_round` 다. 같은 메시지·같은 검토로 다시 부르면 첫 턴을 `replayed` 로 답하고 다시 알리지 않는다.
   - 머지·도구 호출·commit status 의 승인은 이 답으로 대신하지 않는다. 입증하는 것은 앱의 채팅 계정까지다. 그 채팅에 로그인한 사람을 가려 주는 것은 앱이고 이름은 넘어오지 않으므로 `author` 는 `parent-chat` 이다. **한계**: 세션 파드의 포트에 직접 접속하는 클러스터 안의 다른 파드는 이 헤더를 꾸밀 수 있다. 앱의 답을 중계하는 에이전트 `/work/review-answers` 와 같은 경계이고, 클러스터 내부 파드를 신뢰하는 이 경계를 유지하기로 했다(2026-12-28 소유자 결정, 상태 추적 2026-12 판 「수용된 위험」).
- **사람이 답했는지**를 묻는 판정은 출처 `review_answer`·`app_request`(이름 바뀌기 전 같은 경로)·`user_request`(원장에서 옮겨 온 요청)를 모두 센다. 이미 저장된 `app_request` 에는 `planned`·`running` 에 덧붙인 말도 섞여 있어 고쳐 쓰지 않는다.
- **앱은** 검토 중인 작업에만 입력 칸과 「답변 보내기」를 보이고, 끝난 작업과 검토 중이 아닌 작업에는 입력 칸을 숨긴다.

- **검증 방법**: 데이터 플레인 단위 테스트가 `review` 작업에 저장된 답이 턴과 `planned` 를 한 커밋에 남기는 것, 그 밖의 상태가 움직이지 않는 것, 모니터가 가져간 뒤의 재전송이 `running` 을 유지하는 것, 거절이 작업을 `review` 에 두는 것, 트랜잭션 중간 실패의 롤백, 다른 작업에 번지지 않는 것, 물어본 것의 보존, 경합에서 턴 1개·전이 1회, 실제 제출 라우트(루프백 `POST /manager-work-db/work/review-answers`)의 201/200/409, 세션 밖 뷰의 가시성을 확인한다(`data-plane/cmd/agent/session_work_request_receipt_test.go`). 7번은 답이 저장되지 않은 `review` 작업을 어떤 writer 도 옮기지 못하는 것으로 확인한다(`session_work_review_test.go` `TestWorkNoWriterLeavesReviewWithoutTheRequest`). 이름 바뀌기 전 id 의 재전송과 스키마 버전 6→7 이름 이행은 `session_work_review_answer_test.go`, 답변 통지는 `session_work_answer_notice_test.go` 가 확인한다. 8번은 부모 레인의 MCP 주소와 에이전트의 `/write`·`/steer` 를 실제로 거쳐 `session_work_chat_answer_test.go` 가 확인한다 — 고쳐 말한 선택지의 원문 보존, 말만으로 고른 선택지, 거절되는 답, 직접 진행 작업의 한 번 전달, 앱과의 경합, 저장 실패의 롤백, 다른 세션·예약·꾸민 헤더의 거절. 어느 계정의 쓰기에 헤더가 붙는지는 `control-plane/internal/api/person_message_test.go` 가 TokenReview 부터 파드에 닿은 요청까지 확인한다. control plane 경로는 다음 턴이 되는 것·재전송·낡은 선택 거절·거절 분류·검토 중이 아닌 작업의 거절·옛 라우트 이름의 부재를 확인한다(`control-plane/internal/api/work_request_test.go`).

### AC-N8 완료 조건

> AC-N8: 검토에는 무엇을 정해야 하는지와 고를 수 있는 답이 함께 온다

- **1.** **선택지를 적는 호출은 `task_review_open` 하나다.** 그 호출이 질문(`question`)과 선택지(`choices`)를 그 작업의 턴에 싣고, 같은 트랜잭션에서 작업을 `review` 로 옮긴다(AC-N13 4번). 선택지는 최대 6개, `{choice_id, label ≤ 80자, request_text ≤ 1000자, action?}` 이고 `action` 은 `accept`·`reject`·`cancel` 셋이다. 이 호출은 **그 작업을 쓰는 레인**이 부른다 — 보통은 모니터이고, 직접 진행 중인 작업은 부모다(AC-N17 1번). 레인은 세션이 아니다 — 세션·파드는 하나다. 일반 턴 쓰기(`turn_append`·`turn_patch`)는 질문·선택지를 **비우는 것만** 할 수 있고, 적으려 하면 `invalid_argument` 로 거절된다.
- **2.** **읽기는 검토 중인 작업의 선택지만 내놓는다.** `review` 가 아닌 작업은 최신 턴을 질문·선택지 없이 내놓으므로 고를 수 있는 선택지가 없다. 옛 이미지가 검토 밖에 남긴 질문·선택지는 턴 목록에 이력으로만 남는다.
- **3.** **낡은 선택지는 숨기는 것으로 그치지 않고 저장에서 거부된다.** 검토 답변이 실은 `choice_turn_id` 가 지금 검토가 내놓은 선택지의 턴이 아니면 `stale_choice`(409)로 거절되고 턴은 남지 않는다(AC-N7 3번 ⑤). 검토 중이 아닌 작업에 선택을 실어 보내도 화면이 낡은 것이므로 `stale_choice` 다(AC-N7 3번 ④). 거부는 재사용된 id 와 구별되는 코드이므로 앱은 「화면이 낡았다」고 말하고 **이미 쓴 초안을 지우지 않으며** 작업을 다시 읽는다. 자유 입력에는 고른 선택지가 없고 이 규칙에 걸리지 않는다.
- **4.** 선택지는 **보낼 문장**이며 **권한이 아니다** — 호출별 도구 승인·사람 머지 게이트를 대신하지 않는다. 앱은 라벨을 보여 주고, 누르면 `request_text` 로 답변 칸을 채우며(전송 아님), 저장할 때 그 선택지를 낸 턴(`choice_turn_id`)을 함께 보내 모니터가 자기 문장 중 무엇이 돌아왔는지 안다(결정 기록 `sp_work_review_answer_decision`, AC-N18 9번). 선택지가 없으면 앱은 **없다고 말하고** 자유 입력을 남긴다.
- **5.** **작업의 이력은 그 작업의 턴들이다**(AC-N9 4-2번) — 무엇을 요청받고, 무엇을 지시하고, 무엇이 돌아왔는지가 원문으로 남는다.
- **6.** **이력의 읽기는 턴 읽기 경로다**(AC-N9 4-2번 `GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns`). 범위는 물어본 그 작업 하나이고 claim token·operation key·dispatch state 는 들어가지 않으며, 읽기는 수동적이다(AC-N6 과 같음: 접근으로 세지 않고 스냅샷을 복원하지 않는다).

- **검증 방법**: 데이터 플레인 단위 테스트로 선택지의 모양과 `action` 영역(`data-plane/cmd/agent/session_work_choice_schema_test.go`), 질문을 적는 쓰기와 검토를 여는 호출이 보낼 선택지를 요구하는 것(`session_work_review_turn_contract_test.go` `TestReviewTurnQuestionWritersRequireAnOffer`), 기장·턴 쓰기가 선택지를 무효로 만들지 않는 것(`session_work_cas_test.go` `TestWorkBookkeepingAndTurnWritesKeepChoicesValid`), 낡은 선택지의 `stale_choice`(`session_work_request_receipt_test.go`), 고른 원문이 내놓은 선택지 하나를 가리키는 것(`session_work_completion_test.go` `TestReviewChoiceTextMustIdentifyOneOfferedAction`)을 확인한다. control plane 경로의 낡은 선택 거절은 `control-plane/internal/api/work_request_test.go` 가 확인한다.

### AC-N9 완료 조건

> AC-N9: 맡긴 일은 대화를 되짚지 않아도 작업으로 남아 있다

- **1.** **합의한 모양이 전부다.** `sp_work_tasks`는 `id`·`session_id`(null이면 미배정)·`title`·`description`·`completion_criteria`·`status`·`version`·`created_at`·`updated_at`(null이면 기록 없음)이고, `sp_work_turns`는 `id`·`task_id`·`session_seq`·`request`(사람의 원문)·`instruction`(세션에 넘긴 원문)·`response`(그 세션의 최종 답 원문)·`explanation`(사람에게 쓴 설명)·`question`·`choices`·`artifacts`·`requested_at`·`started_at`·`ended_at`이다. 두 엔터티에 **그 밖의 것은 더하지 않는다** — `sp_work_tasks`를 읽는 쪽은 합의한 컬럼만 본다. turn의 `id`는 DB 전체에서 증가하므로 그것이 곧 일어난 순서이고, `(task_id, id)`로 색인된다. 상태 영역은 `planned`·`running`·`review`·`completed`·`cancelled`·`unknown` 이다. 영역은 **더하기만 하고 이름을 바꾸지 않는다** — 이름을 바꾸면 사람이 이미 「막혔다」·「끝났다」로 본 작업이 움직인다(`cancelled` 는 그렇게 더해졌다, AC-N12. 옛 `blocked` 의 퇴역은 AC-N13 1번). `response`는 요약이 아니다(그것은 `explanation`이다).
- **2.** **도구와 쓰기 규칙.** 기본 도구는 `task_get`·`task_list`·`task_put`·`task_delete`·`turn_append`·`turn_patch`·`turn_list`·`turn_dispatch` 이고, 그 뒤 AC-N11~N19 가 더한 호출(검토 세 호출·`task_book_put`·`task_cancel_backfill`·직접 진행 세 호출·`turn_collect` 등)을 포함한 전체 표면은 [계약 문서](../manager-work-system-contract.md)가 가진다. 모든 변이가 `request_id`와 `expected_version`을 받는다 — 같은 id·같은 인자는 **그때 커밋된 답**을 돌려주고, 같은 id·다른 인자는 conflict 다(쓰기 멱등성. 처음 답은 `sp_work_write_replies` 에 남고, 같은 표에 섞여 있던 파드 회수 기록은 `sp_work_reclaim_claims` 로 나뉘었다 — 스키마 버전 10). `expected_version`은 그 작업의 **현재** version이어야 하므로 같은 작업을 읽은 두 writer 가 다음 턴을 둘 다 쓸 수 없다. 턴 쓰기는 작업 version을 올리지 않지만(턴은 작업의 새 상태가 아니라 작업에 일어난 사건) `updated_at`을 움직인다. `task_put`은 **전체 교체**이고, 지운 id는 영구 은퇴한다. `turn_list({open: true})`는 아직 할 일이 남은 턴(요청이 왔고 `ended_at`이 없는 것)만 고르며, 턴은 읽기가 아니라 **응답과 `ended_at`이 쓰이는 것으로** 소비된다(결과를 쓰는 쪽은 AC-N18).
   - **턴의 점유와 발송은 턴 옆의 기장이다.** `turn_patch` 가 턴을 잡으며 claim token 을 주고, `turn_dispatch` 는 **외부 행동 전에** 실행 의도(operation key·대상, `intended` → `dispatched`)를 적는다. 만료된 claim 은 재실행 허가가 아니다 — 적힌 dispatch 가 있으면 **다른** operation key 는 `observed = not_accepted`(앞 시도가 닿지 않았음을 확인했다는 진술) 없이 거절되고, 적힌 key 로의 재전송은 허용된다(외부가 그 key 로 중복을 걸러 낸다). 만료된 보유자의 토큰은 거절되므로 늦게 돌아온 writer 가 새 보유자 위에 덮어쓰지 못한다. 수거된 작업자 영수증이 있으면 `not_accepted` 도 거절된다(AC-N18 7번).
- **4.** **옮겨 온 기록은 원장이 실제로 적은 것만이다.** 이관으로 옮겨진 작업·턴과 그 **출처**(`sp_work_task_origin`·`sp_work_turn_origin`)는 남아 4-2번의 `migrated`·`origin` 으로 답한다. 그 기록은 옮길 때의 규칙대로 읽는다 — 원장이 원문으로 남긴 적 없는 세션 지시·최종 답은 `instruction`·`response` 가 null 이고, 요청의 `result` 는 부모가 사람에게 쓴 문장이므로 `explanation` 이며, 원장에 없던 시각·seq 는 추측하지 않은 null 이다. 지난 관리 이벤트는 턴이 아니고(저장된 사용자 요청만 턴이 됐다), 모니터 행은 사람의 작업이 아니므로 작업이 되지 않았다. 상태·승인·완료는 데이터가 옮겨졌다는 이유로 움직이지 않았다.
- **4-2.** **합의한 모양은 앱까지 닿는다.** 작업 레코드는 자기 읽기 경로를 갖는다: 사이드카 `GET /manager-work-db/work/tasks`·`GET /manager-work-db/work/turns?task_id=`(루프백·GET 전용) → 에이전트 `/work/tasks`·`/work/turns` → control plane `GET /api/v1/sessions/{id}/work/tasks`·`GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns`. 작업 레코드는 합의한 컬럼과 `turns_total`·`latest_turn`·`migrated`(원장에서 옮겨 왔다)를 싣고, 이 이미지가 모르는 저장 상태는 `unknown` 과 함께 `stored_status`·`status_basis` 를 싣는다(AC-N13 1번). 턴은 합의한 모든 필드와 `origin`(빈 값 = 레인이 쓴 턴 · `user_request` = 원장 요청에서 옮겨 온 턴 · `app_request` = 검토 답변으로 이름이 바뀌기 전 앱 경로로 들어온 턴 · `review_answer` = 검토 답변, AC-N7)을 싣는다. **claim token·operation key·dispatch state 는 이 경로에 없다** — 다른 시스템에 넘긴 것은 기장이고 사람이 읽는 것이 아니다. 페이지는 id 키셋이고, 범위 밖 limit 과 영역 밖 status 는 빈 페이지가 아니라 **거절**이며, 턴 0개는 빈 페이지지만 **없는 작업은 404**다(빈 페이지는 「아직 아무 일도 없다」로 읽혀 잘못된 id 를 가린다). **작업의 이력은 그 턴들이다** — 없는 이력을 만들어 내지 않고, 지난 관리 이벤트를 턴으로 꾸미지 않는다.
- **6.** **스키마 버전이 문을 지킨다.** `sp_work_meta` 는 이 네임스페이스의 버전 컬럼 하나만 든다. 이 이미지보다 높은 버전이 쓴 DB 는 읽지 않고 **거절**하고, 옛 원장 테이블이 하나라도 남은 슬롯도 서빙하지 않고 `schema_version` 으로 거절한다. 낮은 버전의 슬롯은 처음 열릴 때 호출자의 트랜잭션 안에서 한 번 옮긴다(버전별 내용은 AC-N18 10번·AC-N19 8번과 [설계 문서](../design/manager-work-system.md)). 이미 쓰인 데이터를 새 이미지가 읽어야 한다는 경계는 [제약 C2](../constraints.md)가 정한다.

- **검증 방법**: 데이터 플레인 단위 테스트로 합의한 컬럼이 **정확히 그 컬럼인 것**·task/turn CRUD와 version CAS·은퇴·DB 전역 턴 순서·열린 턴 큐·동시 쓰기의 단일 승자·replay·인자 검증·상위 스키마 버전 거절을 확인하고(`data-plane/cmd/agent/session_work_test.go`), 턴의 점유·발송 규칙은 `session_work_cas_test.go`(`TestWorkTurnDispatchIsOwnedBoundedAndIdempotent`·`TestWorkTurnDispatchNeedsTheClaimThatHoldsTheTurn` 등)가 확인한다. 옛 저장 형식의 슬롯이 이 이미지에서 그대로 서빙되는 것은 C2 의 픽스처 테스트(`TestStoredManagerWorkDatabaseV10StillServes` 등)가 확인한다.

### AC-N11 완료 조건

> AC-N11: 맡긴 일이 도는 동안에도 매니저와 바로 이야기할 수 있다

- **1.** **한 세션·한 파드다 — 세션을 둘로 쪼개지 않는다.** 이유는 셋이고, 모두 이미 있는 계약에서 나온다. ① **작업 기록은 이 파드가 마운트한 슬롯에 있고**(AC-N6) 그 사이드카는 루프백에 바인드한다 — 파드를 둘로 하면 DB 사본을 둘 두거나 거기까지 네트워크 경로를 내야 하는데, 한 파드는 둘 다 필요 없고 **두 레인이 같은 사이드카로 같은 기록을 읽는다**. ② **슬롯의 로그인은 하나다**(AC-N4) — 한 슬롯에 파드 둘은 네트워크 파일시스템 위에서 한 파일을 쓰는 writer 둘이지만, 한 파드의 두 레인은 **한 프로세스의 잠금**을 지난다. ③ **세션은 control plane이 시작·동결·아카이브·삭제하는 단위다** — 채팅 하나에 세션 둘이면 그 각각이 둘이 되고, 스냅샷이 어느 쪽의 것인지 둘이 합의해야 한다. (`docs/monitor-separation.md`의 조사 결론 — 「지금 계약 위에서 **세션 분리**는 이득이 비용보다 작다」 — 는 그대로 유효하다. 이 AC는 세션 분리가 아니라 **한 파드 안의 실행 컨텍스트 분리**이며, 그 조사가 비용으로 꼽은 네 가지(원장 단일 원본·권한 축소 불가·알림 단일 담당·스킬 revision 분기)를 **지불하지 않는다**: 기록은 한 DB 그대로이고, 권한은 아래 3번처럼 플랫폼이 강제하며, 알림과 사람 보고는 부모에 남고, 스킬 집합은 파드 하나의 것이다. 다만 **설치본은 레인마다 하나다** — 레인마다 HOME이 다르므로(7번) 「집합이 하나」는 공짜가 아니라 새로고침이 클론 하나를 **레인마다 설치해** 유지하는 것이다. AC-J7 「레인이 둘인 파드」.)
- **2.** **옵트인은 배포의 플래그 하나다.** 워크로드 컨테이너 env `MANAGER_MONITOR_LANE=1`(ConfigMap 키 `manager-monitor-lane`). `manager-work-db-raw-sql`과 같은 이유로 **세션 생성 옵션이 아니다** — 매니저 파드가 무엇인지를 바꾸는 일이고, 채팅이 자기 자신의 두 번째 레인을 요구할 수는 없다. 없거나 `0`은 **레인 하나인 매니저**이고, 짝 도입 전에 만들어진 세션은 전부 그대로 그렇게 동작한다. `1`도 `0`도 아닌 값은 **파드 시작 실패**다 — 켜려다 오타 낸 배포가 「애초에 짝이 아닌 매니저」와 똑같이 보이면 안 된다. 레인은 `codex-manager`(와 구 `codex-chat`)의 것이며, 다른 타입에 요구하면 거절한다.
- **3.** **기록은 모니터가 쓰고 부모는 직접 읽는다 — 플랫폼이 강제한다.** 예외는 둘이다: 부모는 새 작업을 `planned` 로 **등록**하고(12번), 사람이 지목한 한 작업을 직접 쓴다(AC-N17). 부모 레인의 도구 표면에 **기록 쓰기가 없다**(`task_put`·`task_delete`·`turn_append`·`turn_patch`·`turn_dispatch`·`task_book_put`). 목록에서 빼는 것으로 끝내지 않고 **인자 앞의 가드**가 한 번 더 거절하며(옛 목록을 쥔 클라이언트), 거절문은 그 기록이 어느 레인의 것인지와 넘기는 방법을 이름으로 말한다. 반대로 **읽기는 부모가 직접 한다** — 같은 파드·같은 DB이므로 현재 기록을 보려고 모니터에게 물어볼 필요가 없고, 그것이 파드를 하나로 둔 이득이다. **이 분리는 스킬 문장이 아니라 주소로 성립한다**: 레인의 역할은 사이드카 MCP 주소(`/manager-work-db/mcp/lane/<role>/<incarnation>`)에 있고, 그 주소는 플랫폼이 부팅마다 다시 쓰는 레인의 **관리 설정**에 있어 모델이 읽거나 바꿀 수 없다. 즉 부모 레인은 모니터로 호출할 **주소가 없다**. 레인 하나인 매니저는 표면 전체를 그대로 가진다 — 기록이 속할 다른 레인이 없으므로 좁히면 유일한 호출자에게서 쓰기를 빼앗는 것이다.
- **4.** **왕복은 직접 건넨 요청이고, 돌아오는 것은 접수 번호다 — 부모는 기다리지 않는다.** 부모는 사람의 요청을 **원문 그대로** 같은 파드의 사이드카에 넘기고(`lane_ask`), 사이드카는 그것을 모니터 레인의 **자기 큐에** 루프백으로 올린 뒤 그 레인이 발급한 **접수 번호**를 즉시 돌려준다. 부모의 턴은 사람의 턴이므로 **모니터의 답을 기다리며 막히지 않는다** — 막힌다면 대화이기를 그만둔 것이고, 레인을 둘 둔 이유가 바로 그것이다. 나중에 그 번호로 `lane_answer` 를 불러 **그 모니터 턴의 상태와 실제 답변**(queued·running·done + 그 턴이 쓴 출력과 종료 상태)을 받는다. 홉은 이미 파드에 있는 것뿐이다 — 사이드카는 매니저 작업 DB를 여는 유일한 프로세스이고(AC-N6) 두 레인이 모두 부르는 유일한 프로세스이며, 닿는 방법은 스케줄러가 이미 사람의 채팅에 쓰는 그 루프백 홉이다(AC-P2). 새 listener·control plane 홉·파드 밖에서 닿는 것이 늘지 않는다. **모니터에게는 이 두 도구가 없다** — 모니터의 답은 자기가 들어 있는 턴 그 자체이고, 여기서 부모의 턴을 시작시키면 말하지 않은 사람 앞에 글이 나타난다. **세션 간 요청함은 없다**: 레인 사이의 메시지 테이블(`sp_work_relay`·`sp_work_relay_claim`)과 `relay_send`·`relay_list`·`relay_claim`·`relay_ack`·`relay_status`, 그리고 그것을 돌리던 깨우기·재전달 절차는 이 설계에 없다.
- **5.** **같은 요청 재전송은 두 번째 턴이 아니다.** `lane_ask` 는 부모의 `request_id` 를 받는다. 같은 id·같은 원문은 **처음 발급된 접수 번호를 그대로** 돌려주고(`replayed: true`) 모니터에게 프롬프트를 다시 올리지 않으며, 같은 id·다른 원문은 **conflict** 다 — 답이 유실된 부모는 같은 호출을 다시 해서 자기가 이미 무엇을 했는지 배운다. 이 기억은 **그 런의 것**이다(사이드카 메모리): 접수 번호는 발급한 런에서만 뜻이 있으므로, 재시작을 건너 기억했다면 더 이상 풀 수 없는 번호를 돌려주게 된다.
- **6.** **접수 번호는 다른 턴의 답을 주지 않는다 — 네 갈래 모두.** 번호는 레인 자신의 것이고(발급한 **런**과 그 런의 **몇 번째 프롬프트**인지), 네 가지 섞임을 각각 막는다. ① **발급되지 않은 접수**: 번호는 그 책에서만 나오고, **큐에 들어가지 못한 요청에는 번호가 아예 발급되지 않는다**(거절은 접수 번호 없이 돌아온다) — 받은 적 없는 번호는 `absent` 다. ② **동시 요청**: 번호는 큐에 넣는 그 잠금 안에서 뽑으므로 원문이 똑같아도 **두 번호·두 항목**이 되고 겹칠 수 없다. ③ **이미 끝난 턴**: 항목마다 **자기 출력의 스크롤백 경계**를 턴 시작과 끝에 적어 두고, 런 안에서 스크롤백은 append-only 이므로 그 경계는 뒤에 몇 턴이 더 와도 같은 바이트를 뜻한다 — 요청 자체도 그 안에 들어가지 않는다(입력 표식 뒤부터가 답이다). ④ **재시작**: 번호 앞에 **런**이 붙고, 재시작한 레인은 새 런에 빈 책이고 번호는 1부터 다시 시작하므로 어제의 번호가 오늘의 첫 턴을 가리킬 수 있다 — 그래서 **런을 책보다 먼저 확인해** `unknown_run` 으로 답한다. `absent` 와 구별되는 이유는 호출자의 다음 행동이 다르기 때문이다. 책은 유한하므로 가장 오래된 항목은 버려지고 그 번호는 `expired` 로 답한다 — **이름 있는 거절이지 틀린 답이 아니다**. **재시작 시 미전달 요청의 자동 재전송은 보장하지 않는다**: 레인과 함께 사라진 요청은 사라진 채로 그렇게 말하고, 다시 물을지는 사람 앞에 있는 부모가 정한다.
- **7.** **모니터의 대화는 아카이브에 없다.** 모니터 레인의 상태 디렉터리는 아카이브되는 트리 **옆**에 둔다(env `MANAGER_MONITOR_STATE_DIR`). 그래서 스냅샷·복원·컨테이너 재시작은 모두 모니터를 **새 대화로** 시작시키고, 사람의 아카이브는 모니터의 대화를 싣지 않으며 체크포인트 중의 모니터 쓰기가 그 아카이브를 깨뜨리지 않는다. 의도된 것이다 — 모니터가 어디까지 했는지의 기록은 **매니저 작업 DB**의 작업 기록이고, 믿을 수 없는 대화를 들고 돌아온 레인도 결국 기록을 읽어야 제자리를 안다. 모니터 레인은 **복원 모드로 기다리지 않는다** — 기다릴 것이 없고, 기다리면 복원 내내 작업이 방치된다.
- **8.** **진입점은 세션의 것 그대로이고, 레인은 그 매개변수다.** 두 번째 세션 id도, 별도 라우트 묶음도 없다. `POST /api/v1/sessions/{id}/read`·`/write`의 본문과 `GET …/stream`의 질의에 `lane`(`parent`·`monitor`)이 붙고 **생략은 사람의 채팅**이다 — 레인을 모르는 클라이언트는 전에 보낸 것을 그대로 보내 전에 닿은 곳에 닿는다. 레인 아닌 값은 **거절**이고 채팅으로 조용히 떨어지지 않는다(오타가 「모니터를 보고 있다」는 착각이 된다). **레인마다 출력 버퍼가 다르므로 커서도 다르다** — 한 레인의 offset은 다른 레인에서 아무 뜻이 없다. 레인을 지목하면서 턴의 도구 호출을 세션 소유자에게 묻는 것(AC-E2)은 **둘 다 성립할 수 없으므로 거절**한다. 레인 하나짜리 워크로드에 `monitor`를 지목하면 501이고, 이는 「채팅이 없다」와 구분된다. 파드 안에서는 두 레인이 **같은 포트**에 있고(모니터는 `/monitor` 접두), 그 접두 아래에서 **자기 대화만** 서빙한다 — 접두 아래의 다른 경로는 부모 핸들러로 떨어지지 않고 이름으로 거절된다. 새 listener·새 Service·NetworkPolicy 변경이 없고, **파드 밖에서 닿을 수 있는 것이 늘지 않는다**.
- **9.** **오래 남는 것은 작업 기록이다.** 접수 번호와 그 답은 **런 범위**다 — 답은 그 런의 스크롤백에 있고 모니터의 대화는 아카이브 밖이므로(7번), 재시작을 건너 남지 않는다. 그래서 **무엇을 결정했고 무엇이 됐는지는 모니터가 기존 SQLite 작업 기록에 쓴다**(AC-N9의 `sp_work_tasks`·`sp_work_turns`와 그 쓰기 멱등성·CAS 계약 그대로), 그리고 **부모는 그것을 직접 읽는다**(3번). `lane_ask`/`lane_answer` 는 **턴을 시작시키고 그 턴의 답을 받는 길**이지 결과의 보관소가 아니다 — 보관소는 작업 기록이고, 그것은 재시작·동결·복원을 건너 슬롯에 남는다(AC-N6).
- **10.** **짝이 한 파드에 있다는 것을 밖에서 확인할 수 있다.** `GET /api/v1/sessions/{id}/lanes`가 이 세션의 파드가 **실제로 돌리는** 대화와 그 각각이 있는 파드를 답한다. 목록은 **파드 자신의 답**(`GET /lanes`)에서 오고 control plane이 설정에서 조립하지 않는다 — 설정으로 만든 답은 두 번째 레인 시작에 실패한 파드를 「짝」이라고 말할 수 있다. 파드는 한 번에 자기 것만 답하므로, control plane이 돌려받은 모든 레인에 **세션의 파드를 찍는 것**이 주장이 아니라 사실이 된다. 이 읽기는 작업 읽기처럼 **수동적이다** — 스냅샷을 복원하지 않고 접근으로 세지 않으므로, 짝의 모양을 확인하는 독자가 파드를 깨우는 일이 없다(동결된 세션은 422).
- **11.** **모니터는 회차마다 새 대화다 — `--resume` 은 부모 레인의 것이다.** 7번은 재시작을 건너 대화를 버렸지만, 한 런 **안에서는** 모니터도 AC-E4 를 따라 첫 성공 뒤 모든 턴을 이어 붙였다. 그래서 같은 대화가 회차마다 앞 회차의 프롬프트(부모가 넘긴 인계문·정기 회차 문구)와 답을 모두 싣고 커졌고, 그 비용은 매 회차가 다시 냈다. 모니터가 어디까지 했는지는 처음부터 **작업 기록**의 것이고(9번) 매 회차가 그것을 다시 읽으므로, 이어 붙인 대화가 더하는 것은 **기록과 어긋날 수 있는 둘째 기억**뿐이다. 이제 모니터 레인의 러너 호출에는 **`--resume` 이 붙지 않는다** — 회차마다 새 스레드다. 바뀌지 않는 것: 부모 레인은 그대로 AC-E4 를 따르고(사람의 대화는 이어져야 한다), 레인 하나인 매니저와 `codex-task` 도 그대로다. 접수 번호·스크롤백·커서·공개 이벤트는 **런 범위**이고 대화와 무관하므로(6·8번·AC-N16) 그대로 동작하며, 회차를 넘어 이어져야 할 것은 작업 기록의 작업·턴·기장에 적는다 — 「다음 회차에 이어서」는 대화가 아니라 기록의 일이다.
- **12.** **새 작업은 부모가 바로 등록한다.** 사람이 채팅에서 맡긴 새 작업을 `lane_ask` 로 넘기면, 기록이 생기기 전에 모니터 레인이 재시작할 때 그 요청이 큐와 함께 사라진다(6번). 그래서 부모 레인의 `task_put` 은 `expected_version: 0`·`status: "planned"` 일 때 지목 없이도 받는다 — 커밋된 답이 오면 작업은 슬롯에 남아 있고, 모니터는 다음 회차의 `planned` 순회에서 찾는다. **권리는 만드는 것까지다**: `planned` 가 아닌 상태로 만들면 `invalid_argument` 이고, 이미 있거나 지워진 id 는 `conflict` 이며, 등록한 작업이라도 고치려면 지목(AC-N17)이나 모니터가 필요하다. `expected_version: 0` 은 있는 작업과 맞을 수 없으므로 이 길로는 모니터가 움직이는 작업을 바꿀 수 없다. 다른 작업을 직접 진행하는 중에도 등록할 수 있다.
- **13.** **모니터 레인의 CLI 는 배포가 고른다.** ConfigMap `codex-config` 의 `manager-monitor-runner`(워크로드 컨테이너 env `MANAGER_MONITOR_RUNNER`)가 없거나 `codex` 면 Codex, `claude` 면 Claude Code 다. 다른 값, 그리고 토큰 없는 `claude` 는 **파드 시작 실패**다(2번과 같은 이유). 부모 레인은 어느 값에서도 Codex 다. Codex 모니터는 `manager-monitor-codex-model`·`manager-monitor-codex-effort`를 각각 `MANAGER_MONITOR_CODEX_MODEL`·`MANAGER_MONITOR_CODEX_EFFORT`로 받는다. 비어 있거나 생략된 항목만 부모의 해당 값을 물려받는다. 추론 강도는 AC-J1 7번과 같은 목록을 따르며 잘못된 값이면 시작을 거부한다. Claude 모니터의 모델과 추론 강도는 `manager-monitor-claude-model`·`manager-monitor-claude-effort`(`low`·`medium`·`high`·`xhigh`·`max`)이고, 없으면 CLI 기본값이다. Claude 모니터에는 Codex 설정을 적용하지 않는다. 로그인은 Secret `claude-code-credentials` 의 `oauth-token` 이며 이 레인은 슬롯의 Codex 로그인을 쓰지 않는다. 이 레인의 CLI 는 `claude-code` 세션의 것과 따로 고정된다(`data-plane/claude-monitor-runner/`) — 모니터의 모델이 요구하는 판이 작업 세션의 CLI 를 바꾸지 않는다.
  - **도구 표면은 Codex 모니터와 같다**: 세션이 고른 플러그인의 스킬(같은 이름), K3s MCP, 레인 주소로 부르는 매니저 작업 DB 와 스케줄러. 셸·파일 쓰기·웹·하위 에이전트는 없다. 내장 도구는 `Skill`·`Read`·`ToolSearch` 셋이고 `Read` 는 설치된 스킬과 CLI 가 길어서 파일로 남긴 도구 결과만 연다 — 실제 경로로 판정하므로 `..` 나 링크로 벗어날 수 없다.
  - **토큰은 이 레인의 러너에만 닿는다**: 에이전트가 시작할 때 자기 환경에서 지우고 모니터 러너의 환경에만 넣는다. 부모 레인의 러너는 물려받지 않고, 출력에서는 redaction 된다.
  - **나머지 계약은 러너와 무관하게 성립한다**: 회차마다 새 대화(11번), 턴 중간 전달(AC-J9), 플러그인 새로고침이 두 레인에 닿는 것(AC-J7), 공개 이벤트(AC-N16), 작업자 접수 기록과 수거(AC-N18).

- **검증 방법**: 데이터 플레인 단위 테스트로 **두 레인이 실제로 동시에 도는 것**(두 run 이 동시에 활성 — 직렬 워커 하나로는 도달 불가)·서로의 대화와 커서가 분리된 것·`/monitor` 접두가 자기 대화만 서빙하고 나머지를 이름으로 거절하는 것·파드의 레인 목록·옵트인의 오타·잘못된 타입 거절·모니터 상태 디렉터리가 아카이브 밖인 것·레인 MCP 주소 유도와 파싱·incarnation 유일성을 확인한다(`data-plane/cmd/agent/manager_lane_test.go`). **회차마다 새 대화**(11번)는 같은 러너 대역으로 모니터 레인의 연속 성공 턴 어디에도 `--resume` 이 없고 부모 레인은 둘째 턴부터 붙는 것으로 확인한다(`codex_test.go` `TestCodexMonitorLaneStartsEveryTurnFresh`). **러너 선택**(13번)은 설정값의 오타·토큰 부재 거절, 토큰이 다른 러너의 환경에 없는 것, 레인의 argv, Claude 스트림에서 접수 기록과 공개 이벤트가 Codex 와 같이 남는 것(`manager_monitor_claude_test.go`), 러너의 도구 정책·`Read` 범위·턴 중간 전달(`data-plane/claude-runner/monitor.test.mjs`), 파드 spec 의 선택 참조(`control-plane/test/codex_orchestrator_test.go`)로 확인한다. **접수 번호**는 네 갈래의 섞임을 각각 확인한다 — 거절된 쓰기가 번호를 발급하지 않는 것·같은 원문 두 요청이 다른 번호를 받는 것·앞 런의 번호가 `unknown_run` 이고 같은 번호의 이번 런 것은 정상 응답인 것·버려진 번호가 `expired`·받은 적 없는 번호가 `absent`·형식이 틀린 번호는 추측하지 않고 거절하는 것, 그리고 **세 턴을 실제로 돌려 번호마다 자기 턴의 답만 돌아오고 다른 턴의 말이나 자기 입력 표식이 섞이지 않는 것**·`/turn` 이 루프백 전용인 것(`data-plane/cmd/agent/turn_ticket_test.go`). **등록**(12번)은 부모가 만든 `planned` 작업이 모니터의 순회에 나타나는 것·재전송이 처음 답을 돌려주는 것·부모가 등록한 작업을 고치지 못하는 것·있는 id 와 지워진 id 의 거절·`planned` 가 아닌 등록의 거절·다른 작업을 쥔 채 등록하는 것을 확인한다(`session_work_lane_test.go` `TestParentLaneRegistersNewWork`). **넘기기**는 부모 표면에 기록 쓰기가 없는 것·가드가 한 번 더 거절하며 `lane_ask`·`lane_answer` 를 이름으로 말하는 것·모니터와 레인 하나짜리 매니저에게 넘기기 도구가 없고 거절문이 그 이유를 말하는 것·재전송이 처음 번호를 replay 하고 프롬프트를 다시 올리지 않는 것·같은 id 다른 원문이 conflict 인 것·레인이 요청을 받지 않으면 **번호를 발급하지 않고 기억하지도 않는 것**·인자 검증, 그리고 **아무것도 모의하지 않은 통합**으로 「부모가 자기 턴 안에서 넘기고 즉시 번호를 받아 **턴을 놓지 않은 채** 모니터가 원문 그대로의 요청으로 돌고, 기록을 쓰고, 부모가 그 번호로 그 턴의 답을 읽고 기록을 직접 읽는 것」을 확인한다(`data-plane/cmd/agent/session_work_lane_test.go`). 슬롯은 HOME 마다 턴 상태가 따로인 것과 **느린 레인이 빠른 레인의 갱신을 덮지 않는 CAS**를 확인한다(`data-plane/cmd/agent/auth_slot_lane_test.go`). control plane 은 레인 호출이 자기 경로에 닿는 것·레인 아닌 값이 요청 전에 거절되는 것·목록이 파드에서 오는 것(`internal/adapter/agent/lane_test.go`), 레인 read 가 다른 read 처럼 복원하고 stream 은 수동적인 것·목록이 세션의 파드를 찍는 것·레인+도구승인 거절(`internal/service/lane_test.go`), 그리고 **정상 진입점**에서 `/lanes` 가 한 파드를 말하는 것·수동성·레인을 지목한 write 가 그 레인에 닿고 서로 새지 않는 것·커서 분리·오타 400·레인+도구승인 400·레인 하나짜리 타입 501 을 확인한다(`internal/api/lane_test.go`). **실 파드**에서는 정상 생성 경로가 만든 한 파드에서 짝의 env 배선·`/lanes`·각 레인의 관리 설정에서 읽은 실제 MCP 주소·역할별 표면·`lane_ask` 가 **기다리지 않고** 번호를 돌려주는 것·재전송 replay·**모니터 레인의 버퍼에 요청 원문이 나타나는 것**·**두 레인이 동시에 턴 중인 것**·앞 런/미발급 번호의 거절·부모 쓰기 가드·모니터가 쓴 기록을 부모가 읽는 것·레인별 버퍼 분리를 확인한다(`control-plane/test/e2e_auth_pool_9_lane_pair_test.go`). kind에서는 모니터 모델의 응답을 시험 러너가 내보낸다. 파드의 agent가 그 응답을 같은 ticket의 `final_answer`로 수집하고 실제 종료 시각을 기록하는 경로를 검사한다. 외부 구독 로그인과 모델 판단은 별도 검증 대상이다. **운영 적용은 머지·배포 뒤 검증이다.**

### AC-N12 완료 조건

> AC-N12: 그만둔 일은 해낸 일로 세지 않는다

- **1.** **영역은 가산적이다.** `planned`·`running`·`review`·`completed`·`cancelled`·`unknown`(옛 `blocked` 는 퇴역했다, AC-N13 1번). 이름을 바꾸지 않으므로 슬롯이 이미 들고 있는 모든 상태는 그대로 자기 자신으로 읽힌다(AC-N9 1번의 조항 그대로). 영역은 슬롯(`session_work.go`)과 control plane 필터(`session.WorkStatuses`)에서 **같아야** 한다 — 슬롯이 쓰는 상태를 필터가 거절하면 밖에서 고를 수 없는 작업이 생긴다.
- **2.** **`completed`와 `cancelled`는 둘 다 종단(terminal)이고 서로 바꿔 쓸 수 없다.** 끝난 작업을 묶는 독자는 둘을 **함께** 묶고, 납품된 것을 묻는 독자는 `completed`만 묻는다. 두 묶음은 각 쪽에서 **한 번만** 이름이 붙으므로(슬롯의 `workTerminalStatuses`) 한쪽을 고치고 다른 쪽을 잊는 일이 생기지 않는다.
- **3.** **취소는 작업이 어디서 멈췄는지만 말하고, 어떻게 거기까지 왔는지는 고쳐 쓰지 않는다.** 취소된 작업은 가진 턴을 전부 그대로 두고, **열려 있던 턴도 열린 채로 둔다** — 아무도 답하지 않은 요청이 실제로 일어난 일이고, 여기서 닫으면 아무도 주지 않은 끝을 쓰는 것이다. 턴 옆의 dispatch 기장도 그대로다: 부모가 이미 다른 시스템에 넘긴 동작은 일어났고, 작업을 불러 세운 것이 그것을 되돌리지 않는다. 그래서 이 상태에는 **자기만의 정리 작업이 없다**.
- **4.** **백필은 구조화된 명시 근거만 쓴다.** 이 상태가 없던 동안 부모는 취소를 둘 데가 둘뿐이었고 둘 다 상태가 아니었다 — 사람이 읽지 않는 자기 기장(`details`)과, 보이게 할 유일한 수단이던 제목의 `[취소]` 접두. 그래서 사실은 **두 번 적혔고 상태 필터가 읽는 자리에는 한 번도 적히지 않았다**. `task_cancel_backfill({request_id, after_id?, limit?, dry_run?})`이 그 작업들에 상태를 쓴다. **대상은 이미 멈춘 작업뿐이다** — `completed`에 앉아 배달된 것으로 세어지던 행이 이 일회성이 존재하는 이유다. 아직 살아 있는 작업(`planned`·`running`·`review`, 그리고 이 이미지가 모르는 상태)은 구조화된 근거가 있어도 **쓰지 않고** 상태를 사유에 담아 `refused`로 보고한다: 거기 적힌 취소는 **요청된** 취소이고 효력이 발생했는지는 정해지지 않았으며, 사람이 한창 하고 있는 일을 스캔이 끊는 것이 이 백필이 해서는 안 될 단 하나다. 살아 있는 일이 `cancelled`에 닿는 길은 정상 경로다 — 검토 답변이 저장되며 `review`가 `planned`가 되고(AC-N7 4번) 모니터가 읽은 version 으로 상태를 쓴다. 근거로 **인정하는 것은 둘뿐**이다: `details.cancelled`가 JSON `true`, 또는 `details.cancellation`이 JSON 객체(객체의 **존재**가 진술이고 그 안의 시각·주체·사유는 부모의 것이라 읽지 않는다). 나머지는 그대로 두거나 **보고**하며, 해석하지 않는다 — 명시적 `false`는 침묵이 아니라 진술이므로 아무것도 하지 않고, 산문은 깃발이 아니며, 불린이 아닌 값·객체가 아닌 값·읽히지 않는 details JSON·`false`와 취소 객체가 **서로 어긋나는 경우**는 `refused`로 보고한다.
- **5.** **제목은 근거가 아니다.** 제목은 사람이 읽도록 쓴 것이고, 그것을 기계가 읽는 깃발로 쓰면 `[취소] 취소 흐름 점검` 같은 **취소에 관한** 작업이 취소된다. 접두는 관리용 장식이므로, 백필이 **실제로 쓴** 작업에서만 제목의 접두를 떼고, 떼기 전 제목은 `sp_work_task_title_original`에 **원문 그대로** 보존해 `task_get`이 `original_title`로 답한다 — 정리는 한 번뿐이고, 버린 원문과는 대조할 수 없다. 접두만으로 이루어진 제목은 그대로 두고 `title_kept`로 보고한다(작업에는 제목이 있어야 한다).
- **6.** **한 번만 쓰고, 다시 돌려도 안전하다.** 답은 `scanned`·쓴 작업마다 그 전 상태와 진술한 필드·`already_cancelled`·사유가 붙은 `refused`·`counted_as_delivered`(쓴 것 중 `completed`에 앉아 있던 수 = 이 일회성 도구가 존재하는 이유)를 담고, `after_id`/`limit`으로 페이지한다. `dry_run`은 그 전부를 보고하고 **아무것도 쓰지 않는다**. 다시 돌리면 새로 쓰는 것이 없고(이미 `cancelled`인 작업은 세기만 한다), **처음 기록된 `original_title`이 이긴다** — 두 번째 패스가 이미 정리된 제목을 원문으로 적을 수 없다.

- **검증 방법**: 데이터 플레인 단위 테스트로 `cancelled`가 `task_put`에 받아들여지고 `task_list`로 골라지며 `completed` 선택이 그것을 집지 않는 것·영역 밖 상태는 여전히 거절되고 거절문이 새 영역을 이름으로 담는 것, 백필이 구조화된 두 근거에서만 쓰고 명시 `false`·산문·제목 접두에는 아무것도 하지 않으며 어긋남과 잘못된 모양을 `refused`로 보고하는 것, `[취소]` 접두가 떨어지고 원문이 `task_get`의 `original_title`로 읽히는 것·접두만인 제목이 `title_kept`로 남는 것, `counted_as_delivered`가 `completed`에 앉아 있던 수인 것, 살아 있는 상태의 작업은 구조화된 근거가 있어도 리허설과 실제 모두에서 대상 0·변경 0이고 상태가 사유에 담겨 `refused`로 보고되는 것·`review`에서 `cancelled`로 직행하지 않는 것·쓰기 시점의 WHERE 가 version 과 **상태**를 함께 보아 그 사이 움직인 행을 conflict 로 돌리는 것, 취소가 열린 턴과 dispatch 기장을 건드리지 않는 것, `dry_run`이 아무것도 쓰지 않는 것·페이지 커서·재실행이 아무것도 더 쓰지 않는 것·같은 `request_id` 다른 인자가 conflict 인 것을 확인한다(`data-plane/cmd/agent/session_work_cancel_test.go`). 도구 표면에 이 일회성 도구가 **마지막으로** 등재되는 것은 `manager_work_db_mcp_test.go`가 단언한다. control plane 은 상태 필터 영역이 슬롯과 같은 것으로 확인한다.

### AC-N13 완료 조건

> AC-N13: 「검토」로 보이는 작업만 내 차례다

- **1.** **접는 것은 개명이 아니었고, 옛 낱말은 퇴역했다.** 개명은 사람이 이미 본 작업을 움직이고, 일괄 UPDATE 는 운영 DB 를 고친다. 그래서 디스크는 고치지 않는다. 필터·`task_put`·HTTP 질의·control plane 필터는 `blocked` 를 영역 밖 낱말처럼 `invalid_argument`(HTTP 400)로 거절하고 `alias_applied` 는 없다. 그 낱말로 저장된 옛 행은 이 이미지가 모르는 값처럼 `unknown` 으로 답하고, 저장된 바이트를 `stored_status: "blocked"` 로, 그렇게 읽은 까닭을 `status_basis` 로 함께 싣는다. 페이지에서 빠지지 않는다. 스키마 변경·새 테이블·마이그레이션이 **없다**.
- **3.** **필터·정렬·집계의 정규화는 페이지를 자른 뒤다.** `status` 필터는 **읽는 쪽이 보는 상태**로 고른다. 이미 자른 페이지를 후처리로 걸러 내면 짧은 페이지가 나오고 건너뛴 행이 조용히 사라지므로, 쿼리는 그 상태로 **판정될 수 있는 모든 행**을 고르고 판정은 돌아온 행 위에서 하며, **페이지가 찰 때까지 이어 읽는다**. 커서는 여전히 id 이고 앞으로만 가므로 이어 읽기는 건너뛴 행을 다시 읽고 다시 건너뛴다 — 넘어가지 않는다. 스캔 상한에 걸려 짧게 끊긴 페이지는 **빈 커서가 아니라 커서를 들고** 돌아온다(상한은 페이지를 들지 행을 잃지 않는다). 상태들은 작업 집합을 **분할**한다 — 레거시 행까지 포함해 모든 작업이 정확히 하나에 속하므로, 상태를 하나씩 훑으면 모든 작업을 한 번씩 본다(중복도 누락도 없다).
- **4.** **`review` 를 드나드는 것은 전용 호출이다.** 상태만 쓰는 것은 쉬운 절반이고, `review` 를 뜻있게 만드는 것은 **정확한 대상·범위·공식 승인 경로·사람이 답할 수 있는 질문·근거**가 같은 트랜잭션에 함께 착지하는 것이다. `task_review_open`(→ review)이 그것을 **같은 논리 턴에** 기록하고 옮기며, 질문은 **축자 저장**된다(꾸미지 않는다). 보이는 상태가 `completed`·`cancelled` 인 작업에서는 열리지 않는다(`conflict`) — 잘못 끝난 일의 정정은 **새 작업**이다. `task_review_resume`(→ running)은 열린 검토 뒤에 저장된 검토 답변과, **무엇으로 확인했는지**(`outcome.evidence`)·**남은 일**(`outcome.remaining`)을 요구하고, 하나라도 비면 거절되어 **작업은 있던 자리에 머문다** — 보류·승인 미적용은 review 다. `task_review_complete`(→ completed)는 열린 검토가 있거나 이미 재개된 `running` 작업에서, 모니터의 **완료 판정**(AC-N19 4번)·빈 `outcome.remaining`·**열린 요청 0**을 요구하고 열린 검토를 **닫는다**(11번). `outcome.accepted` 는 요구하지 않으며 `false` 만 거절한다(AC-N19 6번). 열린 요청 0 때문에 답변이 도착한 턴을 먼저 닫아야 완료할 수 있다. 이 셋은 평범한 상태 쓰기를 둘러싼 울타리가 **아니다**(9번). `review` 로 들어가는 길은 `task_review_open` 하나다(14번). 다만 **이 셋도 `review` 를 떠나는 길은 아니다**: 뒤의 두 호출은 검토 답변이 작업을 `planned` 로 접수한 **뒤에** 돌고, 표시상 `review` 인 작업에 부르면 거절된다(12번). 셋이 더하는 것은 상태가 뜻을 갖게 하는 **기록**이다. 옛 이미지가 질문 없이 `review` 로 적은 행은 읽는 쪽에도 묻는 것이 없는 채로 보인다.
- **5.** **같은 승인을 두 번 만들지 않는다.** 같은 `target·scope·route` 를 다시 물으면 둘째 승인이 아니다 — `already_open` 으로 **아무것도 쓰지 않고 카운터도 올리지 않는다**(다른 `request_id` 여도, 사람이 새 요청을 남긴 뒤여도). 이 판정은 **카운터를 집기 전에** 하므로 낡은 값을 쥔 부모가 경합으로 승인을 쌓을 수 없다. 열린 승인이 있는데 **다른** 결정을 물으면 conflict 다 — 한 작업에 사람이 들고 있는 열린 결정은 하나다. running → review 는 한 번의 쓰기이고, 그 사이에 다른 상태를 거치지 않는다.
- **6.** **「선택지를 눌러 초안 채움」·「제출」·「모니터가 읽고 running」은 별개다.** 누르는 것은 답변 칸을 채우는 것이고(권한이 아니다, AC-N8 4번), 제출은 검토 답변의 저장으로 **턴 하나**가 되어 검토를 `planned` 로 접수할 뿐 `running` 으로 옮기지 않는다(AC-N7 4번). running 으로 옮기는 것은 모니터가 내용을 확인하고 실제 권한 적용·CI·머지 결과 같은 전제와 이어갈 일을 확인한 뒤 부르는 `task_review_resume` 이다.
- **7.** **기술 대기는 running 에 머문다.** CI 가 진행 중이거나 정책상 자동 재시도가 허용된 대기는 **아무에게도 질문이 아니다** — 그것을 review 에 두면 없는 결정을 사람 앞에 만든다. 실패한 검사를 다시 돌릴지는 미리 적어 둔 진술이 아니라 **모니터가 관측한 실행을 보고** 판단하며, 플랫폼은 대기의 근거를 따로 읽지 않는다(옛 기장의 `details.technical_wait` 는 읽지 않고, 남은 키는 지우지 않는다). 기장 레인(`task_book_put`)은 작업 version 을 움직이지 않으므로 기장을 적는 것이 화면을 무효화하지 않는다. `task_review_open` 은 `route` 와 `question` 을 요구하므로 기술 대기로는 모양 자체가 통과하지 않는다.
- **8.** **보존.** 과거 `blocked` 의 원인·근거, 이력·턴·선택, 승인 대기, owner/CAS, cursor 와 dispatch receipt 는 전부 그대로다. 어느 호출도 턴의 `request`·`instruction`·`response`·`explanation` 과 `ended_at` 을 바꾸지 않는다(원천 이력 비변경). 덮어쓰는 승인 기록은 `details.review_history` 로 **누적**되고, 레거시 행을 resume/complete 할 때는 **저장된 낱말과 그것을 읽은 근거**가 그 항목에 들어간다 — 그러지 않으면 왜 붙잡혀 있었는지의 유일한 기록이 지워진다. 읽을 수 없는 JSON 기장은 **덮지 않는다**(유일한 사본일 수 있다).
- **9.** **상태 값에 전이 제약을 두지 않는다.** 작업 레코드는 **전체 교체 + version CAS** 로 쓰이고, `task_put` 은 영역 안의 상태를 주어진 대로 쓴다. 거절하는 이동은 `review` 로 들어가는 것(14번)과 떠나는 것(12번), 있는 작업을 완료 판정 없이 `completed` 로 옮기는 것(AC-N19)이다. 새 작업은 `review` 말고는 어느 상태로든 만들 수 있고, 끝난 작업도 `task_put` 으로는 다시 움직일 수 있으며, `unknown` 도 영역 안의 낱말이다. 읽은 상태를 그대로 다시 쓰는 갱신은 디스크의 옛 바이트(이 이미지가 모르는 값)를 덮어쓰지 않는다. 버전 4·5 슬롯에 있던 전이 울타리(전이 의도 테이블 `sp_work_transition_intent` 와 `sp_work_tasks` 의 트리거 둘)는 처음 열릴 때 호출자의 트랜잭션 안에서 행째 걷히고 버전이 6 이 된다 — 절반만 걷힌 DB 는 남지 않는다. 전이의 규율은 모니터의 몫이다(운영 구성). 정정이나 후속은 새 작업이다.
- **10.** **등록은 아무것도 합성하지 않는다.** `task_put` 한 번이 쓰는 것은 **작업 행과 그 쓰기 응답 둘뿐**이다 — 기장·카운터·출처·턴·claim·dispatch는 전부 0건이고, 실행을 금지하는 플래그 같은 레코드는 **존재하지도 합성되지도 않는다**(합의한 컬럼만 있는 테이블이므로 들어갈 자리가 없다). `planned → running` 과 `running → completed` 는 `task_put` 하나로 되고 추가 착수 승인·토큰을 요구하지 않는다 — 다만 `completed` 는 그 전에 기장 쓰기로 남긴 모니터의 완료 판정을 요구한다(AC-N19 4번). 일반 기능 추가에 `execution_authorized:false` 류의 값을 만들지 않는다는 뜻이고, 도구 표면에도 그런 인자가 없다.
- **11.** **리뷰를 떠나는 판정은 상태 낱말이 아니라 열린 기록이다.** 검토 답변이 저장되면 검토를 기다리던 작업은 같은 트랜잭션에서 `planned` 로 접수된다(AC-N7 4번) — 사람이 문장을 보낸 것으로 결정이 정리되지는 않으므로 **기록된 리뷰는 열린 채** 남고 상태 바이트만 움직인다. 그래서 `task_review_resume`·`task_review_complete` 는 **열린 리뷰를 든, 그러나 표시상 `review` 가 아닌** 작업에서 돈다 — 접수된 그 상태다. 표시상 `review` 는 이 조건이 아니다 — 12번대로 거절된다. `planned` 에 대한 규칙이 아니다 — 표시상 `review` 가 아닌 어떤 상태든 열린 기록이 있으면 닫을 수 있고, 기록이 없으면 닫을 수 없다. 이미 재개되어 열린 리뷰가 없는 `running` 작업의 `task_review_complete` 는 닫을 리뷰 없이 완료만 한다(4번). 이력 항목의 `from_status` 가 큐에서 닫혔다는 사실을 남긴다. 반대로 **열린 리뷰를 버려두고 지나갈 수는 없다**: 열린 리뷰가 있는 작업에 `task_put` 으로 `running`·`completed` 를 쓰면 거절된다(「도는 중」으로 읽히는데 사람이 기다린다는 기록은 읽기 경로에 없는 곳에만 남는다). 9번의 「전이 제약 없음」과 다른 것이다 — 「어느 상태에서 어디로」가 아니라 「이 쓰기가 **버려두고 갈 기록**이 있는가」를 묻는 정합성 검사이고, 그래서 기록이 없는 작업은 전과 같이 어디로든 가며, 지나갈 길이 둘 있다(근거를 실은 두 호출로 닫기, 또는 `task_book_put` 으로 기장 교체). **완료는 그 리뷰를 닫는다** — `outcome.evidence` 가 사람의 답에서 모니터가 무엇을 읽었는지 말하고 닫힌 검토 이력에 남으며(AC-N19 6번), 답하지 않은 요청 턴이 남아 있으면 여전히 거절된다.
- **12.** **`review` 를 떠나는 길은 검토 답변의 저장 하나다 — 이 두 호출도 그 길이 아니다.** AC-N7 7번이 계약이고, 이 AC 의 두 출구가 맞출 쪽이다. 표시상 `review` 인 작업에서는 **일반 `task_put` 과 `task_review_resume`·`task_review_complete` 가 모두 거절**된다 — 일반 writer 는 `planned`·`unknown` 을 포함해 `review` 를 벗어나는 **어떤 목적 상태도** 쓸 수 없고(답 없이 옮긴 `planned` 는 비어 있는 큐 자리를 답으로 만든다), 열린 정식 리뷰 기록·질문의 유무와 **무관**하다. 과거 신청·보내지 않은 선택 초안·다른 곳의 승인·누군가의 결과 수락·답 도착 전에 읽은 version 은 그 답을 대신하지 않는다 — 질문 옆에 적을 **근거**다(`task_book_put`·`turn_patch`). 판정은 persisted row 에서 계산한 **표시상** 상태와 **목적** 상태를 비교한다. 사람이 **선택지 중 하나를 고르거나 자기 말로 써서 제출**하면 그 답이 저장되는 같은 트랜잭션에서 작업이 `planned` 로 접수되고(AC-N7 4번), **그때부터** 모니터가 기존 권한과 실제 잔여 업무로 판단해 resume·complete 한다. 판정은 접수·일반 writer 와 **같은 읽기 경로**(`workStatusAsShown`)에 묻는다 — 세 writer 가 「어느 작업이 검토 중인가」를 두고 어긋날 수 없다. 접수 뒤의 출구는 **답이 실제로 저장돼 있을 것**을 적극적으로 확인한다(열린 리뷰의 턴 이후에 출처가 `review_answer`·`app_request`·`user_request` 인 턴이 있을 것 — AC-N7 「사람이 답했는지」) — 상태만 `review` 를 벗어난 다른 쓰기로는 열리지 않는다. **묻는 질문은 보낼 문장을 적어도 하나 올린다**: 이탈이 그 사람의 제출에 달렸으므로 아무것도 올리지 않은 질문은 자유 입력만 남긴다. 자유 입력은 선택지 유무와 무관하게 늘 열려 있다.
- **13.** **고아 방지는 허용목록으로 쓴다.** 열린 리뷰가 있는 작업에 bare `task_put` 이 쓸 수 있는 것은 **질문이 아직 열려 있을 수 있는 세 상태**(`planned`·`review`·`unknown`)뿐이다. `review` 는 이미 `review` 로 보이는 작업을 고칠 때만이다(14번). 거절 목록이 아니라 허용목록으로 적은 이유는, 「끝났다」의 둘째 이름이 더해지는 날 그 구멍이 저절로 막히게 하려는 것이다 — `cancelled`(AC-N12)가 정확히 그 모양이었다.
- **14.** **`task_put` 은 작업을 `review` 로 옮기지 않는다.** 질문·선택지를 실을 자리가 없어서, 그렇게 들어간 작업은 사람에게 정할 것이 보이지 않고 12번 때문에 도구로 되돌릴 수도 없다. 만들 때와 어느 상태에서 옮길 때 모두 `conflict` 이고, 거절문은 `task_review_open` 을 이름으로 댄다. 이미 `review` 로 보이는 작업의 제목·설명·완료 기준을 고치는 쓰기는 받는다. 답은 왔지만 이전 검토 기록이 아직 열린 작업도 같다 — 이전 검토를 닫은 뒤 새로 연다.

- **검증 방법**: 데이터 플레인 단위 테스트로 **세션의 실제 `db` MCP(tools/call)와 사이드카 루프백 뷰·검토 답변 POST 를 실제로 밟아** 다음을 확인한다 — 영역에 옛 낱말이 없고 `blocked` 가 도구·필터·뷰에서 영역 밖 낱말로 거절되는 것(도구 `invalid_argument`·뷰 400, `TestWorkStatusDomainRefusesTheRetiredBlockedWord`·`session_work_cancel_legacy_test.go` `TestTheWriterInThisImageRefusesTheBlockedWord`), 옛 이미지가 적은 `blocked` 행이 근거의 모양과 무관하게 **디스크를 고치지 않고** `unknown` 과 저장된 낱말·`status_basis` 로 답하며 페이지에서 빠지지 않고 슬롯을 다시 열어도 그대로인 것(`TestWorkLegacyBlocked…` 세 시험), 상태들이 작업 집합을 **분할**하고 여러 페이지·limit 1 의 리필 경로에서도 중복·누락이 없는 것, 꽉 찬 페이지의 커서와 마지막 페이지의 빈 커서, `task_put` 이 전이 제약 없이 쓰는 것, **등록이 작업 행과 쓰기 응답 둘만 쓰고 나머지 레코드가 모두 0건인 것**·도구 표면에 권한 인자가 없는 것, 승인 개설의 축자 질문과 **동일 승인 재요청의 `already_open`**(카운터·version 불변)·다른 결정의 conflict, 증거·남은 일 없는 resume 의 거절과 review 유지, 완료의 검사와 정상 완료, **접수가 `planned` 로 옮긴 뒤에도 근거를 실은 resume·complete 가 돌고 이력에 `from_status` 가 남는 것**·답하지 않은 요청 위의 완료 거절·**열린 리뷰가 있는 작업의 bare `task_put` running·completed 거절과 planned·unknown 통과·`task_book_put` 으로 기장을 교체한 뒤의 통과·기록 없는 작업의 평상 경로**, 표시상 `review` 인 작업을 어떤 writer 도 답 없이 떠나지 못하는 것(`TestWorkNoWriterLeavesReviewWithoutTheRequest`), `task_put` 이 어느 상태에서도 `review` 로 옮기거나 `review` 로 만들지 못하고 `review` 작업의 제목 정정은 받는 것(`session_work_review_submission_test.go` `TestTaskPutDoesNotEnterReviewWithoutAQuestion`), 접수 상태에서의 경합이 **처리·이력 한 번**이고 낡은 카운터가 거절되며 부모 레인은 역할로 막히는 것, 경합에서 **한 승자**와 패자의 재시도가 승인·턴을 중복시키지 않는 것·`request_id` replay, 읽을 수 없는 기장이 덮이지 않는 것, 버전 5 슬롯을 열면 전이 울타리가 걷히고 의도 행 없이 상태가 움직이며 새 슬롯은 그 뒤 버전으로 태어나는 것(`session_work_transition_test.go` `TestOpeningAFencedSlotDropsTheTransitionFence`·`TestANewSlotIsBornPastTheMove`), (`data-plane/cmd/agent/session_work_review_test.go`, `session_work_test.go`, `manager_work_db_mcp_test.go`). 완료 판정의 요구는 AC-N19 의 시험이 확인한다. control plane 은 **정상 진입점**에서 통합된 영역의 200·영역 밖 낱말(옛 `blocked` 포함)의 400 과 `stored_status`·`status_basis` 가 독자에게 도달하는 것을 확인한다(`control-plane/internal/api/work_test.go`). **운영 DB 에는 어떤 마이그레이션도 돌리지 않았다** — 판정은 읽기이고, 운영 적용은 머지·배포 뒤 검증이다.

### AC-N14 완료 조건

> AC-N14: 답하면 기다리던 일이 바로 이어진다

- **1.** **알리는 경우는 하나다 — 검토 답변이 저장에 성공했을 때.** 검토 답변은 `review` 작업에만 저장되므로(AC-N7 3번) 저장된 답은 언제나 사람의 판단을 기다리던 작업의 것이다. **저장이 실패하면 0건**이다: 없는 작업, 사람의 말이 아닌 본문, **작업이 이미 지나간 선택지**(AC-N8 3번의 거절), 검토 중이 아닌 작업·끝난 작업에 보낸 말(`not_in_review`·`task_closed`)은 턴도 만들지 않으므로 알릴 것도 없다 — 그런 작업에 덧붙일 말은 채팅으로 매니저에게 하고, 모니터는 자기 회차에서 기록을 읽는다. 같은 id 재전송은 이미 있는 턴으로 답하고 아무것도 보내지 않는다(5번 ①). **선택지를 누르는 것·초안을 고치는 것은 제출이 아니므로 0건**이다 — 앱에서 그것은 답변 칸을 채우는 일이다.
- **2.** **받는 곳은 그 작업을 가진 관리 세션의 기존 분리 모니터 레인 하나다.** 직접 진행 중인 작업의 답은 모니터가 아니라 쥔 부모에게 간다(AC-N22 2번). 모니터에 닿는 길은 이 파드의 `/monitor/write`(AC-N11 4번의 루프백 홉)뿐이고, 그 주소는 **127.0.0.1의 그 경로가 아니면 기동에서 거절**된다 — 다른 파드를 가리킬 수 있는 사이드카는 남의 세션에서 턴을 시작시킬 수 있는 사이드카다. **부모에게 대신 보내지 않는다**(부모 레인은 사람의 대화이고, 거기에 플랫폼의 말을 넣으면 말하지 않은 사람 앞에 글이 나타난다). **새 worker·새 세션·새 예약·새 타이머를 만들지 않는다** — 모니터의 기존 통합 회차 하나는 그대로이고 그것이 여전히 최후의 보루다. 레인이 하나인 매니저는 알릴 상대가 없으므로 **아무것도 기록하지 않고 아무것도 보고하지 않는다**(실패가 아니다). 레인이 **한가하면 그 자리에서 턴이 시작되고, 바쁘면 그 레인의 자기 큐에서 기다린다** — 큐는 그 레인의 것이고 새로 만든 것이 아니다.
- **3.** **건너가는 것은 두 id뿐이다.** `task_id`와 `turn_id`, 그리고 그 전달의 이름(`notice-<턴 id>`). 사람의 말은 싣지 않는다 — 말은 턴에 있고, 프롬프트에 둔 두 번째 사본은 기록과 어긋날 수 있다. 전달문은 모니터에게 **그 작업과 그 턴만 좁게 다시 읽으라**고, **한 번만 가져가라**고, 그리고 이것이 **승인도 새 작업도 범위 확대도 아니고 자기 회차를 대체하지도 않는다**고 말한다. 소비 계약은 플러그인 마켓플레이스의 모니터 스킬이 소유한다.
- **4.** **통지는 기록하지 않는다.** 검토 답변의 **처음 저장**이 커밋된 뒤, 레인 짝이면 그 파드의 모니터 레인에 두 id 와 전달 이름을 **한 번** 보낸다. 통지 행·claim·리스·시도 횟수는 없다. 접수 번호는 이 프로세스의 메모리에만 있다. 홉은 저장 트랜잭션 **밖**이다(네트워크 호출이 슬롯의 유일한 연결을 붙잡으면 다른 모든 독자가 그만큼 멈춘다). 옛 통지 표(`sp_work_review_answer_notice`, 그 전 이름 `sp_work_review_answer_wake`·`sp_work_request_wake`)는 열 때 행째로 지운다.
- **5.** **통지를 읽은 것으로 끝내지 않는다 — 배정이 기록될 때까지 본다.** 사이드카는 배정 접수가 없는 열린 검토 답변 턴을 10초마다 턴에서 다시 읽는다. ① **복원이 필요한 담당**: 담당 세션이 내려간 것을 본 뒤 올라오고, 앞선 통지의 턴이 끝났으면 재개 통지(`resume-<턴 id>`)를 한 번 보낸다. 정기 회차를 기다리지 않는다. 담당을 **새로 만들어야** 했으면 생성이 끝날 때까지 id 가 없으므로 `session_list` 의 `pendingCreates` 를 본다 — 답이 저장된 뒤부터 그 통지의 턴이 끝날 때까지 시작된 생성이 끝나면(성공이든 실패든) 한 번 보낸다. 6분이 지나도록 목록에서 사라진 생성은 실패로 본다. 실패는 턴마다 한 번만 알리고 그 뒤는 회차가 맡는다. 생성과 작업을 잇는 기록은 없어서 다른 일의 생성으로 통지가 한 번 더 갈 수 있고, 어느 세션이 제 것인지는 모니터가 가린다. ② **모니터가 읽지 못한 통지**(홉 거절, 큐에 있다가 레인 재시작)는 다시 보낸다. ③ **사이드카 재시작**: 24시간 안의 열린 턴에서 이어받아 턴마다 한 번 보낸다. ④ **보내지 않는 것**: 접수가 있는 턴(그 작업의 뒤 턴에 있는 접수 포함), 끝난 턴, `planned`·`running` 이 아닌 작업, 부모가 직접 쥐었거나 부모에게 이벤트로 간 답, 담당이 내내 올라와 있었는데 모니터가 읽고 배정하지 않은 답(다른 대기로 판단한 것). ⑤ **같은 답 재전송**: replay 는 아무것도 보내지 않는다. ⑥ **한 번만 실행**: 통지가 겹치거나 정기 회차가 먼저 닿아도 턴의 접수와 `turn_send` 의 키가 업무를 한 번으로 지킨다. 이 확인은 세션을 복원하거나 작업자에게 쓰거나 기록을 바꾸지 않는다. 정기 회차는 그대로 최후의 보루다.
- **6.** **응답은 저장만 말한다.** 검토 답변 저장의 응답은 `{turn, replayed}` 이고 `notice` 가 없다 — 저장됨과 「모니터가 받음」을 따로 말하지 않는다. 받았는지는 AC-N16 의 레인 상태와 정기 회차로 본다. **어느 것도 「처리됐다」가 아니다** — 그것은 턴이 끝났을 때만 참이다.
- **검증 방법**: 데이터 플레인 단위 테스트가 **실제 레인 짝·실제 매니저 작업 DB·실제 사이드카 요청 경로**로 정상 경로(모니터 레인에 두 id 가 나타나고 사람의 말은 들어 있지 않으며 부모 레인에는 아무것도 가지 않는 것), **0건이어야 하는 것**(검토가 아닌 네 상태 · 레인 하나인 매니저 · 저장 실패), replay 의 0건, 저장 경로가 거절된 통지를 스스로 다시 보내지 않는 것, 모니터가 이미 가져간 턴의 replay 가 아무것도 시작하지 않는 것, 동시 답 중 하나만 저장되고 한 번만 알리는 것, 거절되어야 하는 주소, 옛 통지 표의 삭제(버전 10·11)를 확인한다(`data-plane/cmd/agent/session_work_answer_notice_test.go`). 5번은 `session_work_answer_follow_test.go` 가 정기 타이머 없이 확인한다 — 복원이 필요한 담당과 새로 만든 담당에게 실제 `turn_send` 가 한 번 나가고 세션도 한 번만 만드는 것과 그 뒤 회차가 다시 보내지 않는 것, 후속이 없으면 회차까지 0건인 것, 바쁜 레인, 생성 실패와 잊힌 생성, 두 답변의 생성이 겹치는 것, 거절·레인 재시작·사이드카 재시작, 보내지 않는 경우들. `session_work_round_test.go` 가 검토 답변 턴의 우선, `session_work_review_answer_test.go` 가 버전 6 슬롯의 옛 표 삭제를 확인한다. **운영 적용과 실기기 확인은 머지·배포 뒤 검증이다.**

### AC-N16 완료 조건

> AC-N16: 내 일을 지금 누가 보고 있는지 알 수 있다

- **1.** **읽기 하나이고 인자가 없다.** 사이드카 `GET /manager-work-db/work/monitor`(루프백·GET 전용) → 에이전트 `/work/monitor` → `GET /api/v1/sessions/{id}/work/monitor`. 작업 읽기 둘과 **같은 모양의 경로**이고 같은 방식으로 수동적이다 — 복원도 접근도 턴도 없다. 답은 **그 세션의 모니터 레인 하나**에 대한 것이므로 넘길 페이지도 다른 곳을 가리킬 인자도 없다. **겨눌 수 없는 읽기는 남의 세션에 겨눌 수 없는 읽기다.**
- **2.** **구별이 이 모양의 전부다 — 그리고 모두 틀린 쪽이 안심시키는 쪽이다.** ① **쌍이 아님 ≠ 쉬는 모니터**: 레인 하나인 매니저는 `paired: false` 와 레인·활동의 부재로 답한다 — 모니터는 아예 없다. ② **한가함 ≠ 관측되지 않음**: 레인이 일하고 있는지는 **레인 자신의 답**(그 레인의 `/queue`)이고, 답하지 않으면 `observed: false` 가 **이유와 함께** 그렇게 말한다 — 0값으로 두면 **닿지 않는 레인이 쉬고 있는 레인으로 그려지고**, 그것이 이 읽기를 여는 사람이 잡으려는 바로 그 실패다. ④ **이 런의 활동 ≠ 모니터의 이력**: 최근 활동은 레인의 메모리 접수부라 재시작을 넘지 못한다(설계상 레인은 빈 표와 새 런 id 로 시작한다). 활동은 `scope: "this_lane_run"` 을 싣는다 — 섞은 독자는 **재시작을 사라진 일로 보고**한다. 놓친 답은 이 읽기가 아니라 정기 회차가 찾는 열린 턴이다.

- **4.** **본문은 싣지 않는다.** 턴의 말도 최종 답도 없다 — 크기 제한이 아니라 **기록이 유일한 사본**이라는 같은 규칙이다(AC-N9·AC-N14 3번). 턴의 말은 레인 자신의 대화에 있고 그것은 이미 레인 인자로 읽을 수 있으며, 모니터가 **결정한 것**은 그가 쓴 작업 기록에 있다. 여기 둔 세 번째 사본은 둘 중 어느 쪽과도 어긋날 수 있다. 이 읽기가 답하는 질문 — 「그 요청이 어떻게 됐나」 — 는 상태·종료 상태·시각 셋으로 **완전히** 답해진다.
- **5.** **시작·취소·재발송을 하지 않는다.** 이 읽기는 레인에게 GET 만 한다. 이미 돌고 있는 요청을 조종하는 것과 일을 배정하는 것은 **다른 경로의 몫**이다 — 둘 중 하나라도 할 수 있는 뷰는 **한 번만 일어나야 하는 일의 두 번째 길**이다.
- **6.** **쌍에 대해 두 표면이 어긋나지 않는다.** 이 뷰의 `paired` 와 레인 목록(AC-N11)의 `paired` 는 같은 사실이다. 어긋날 수 있는 두 표면은 그중 하나를 **볼 가치가 없는 쪽**으로 만들고, 독자는 어느 쪽인지 알 길이 없다. 파드가 없는 세션(스냅샷)은 **쌍이 아님이 아니라 읽을 수 없음**이다 — 쌍이 있는 세션에 「모니터 없음」으로 답하는 것이 바로 이 AC 가 피하는 안심시키는 오답이다.
- **7.** **한 회차가 무엇을 했는지는 발생 지점에서 공개된 몇 가지로만 나간다.** 접수 번호가 나르는 것은 그 회차의 **최종 답** 하나였으므로, 아직 도는 회차는 보여 줄 것이 없고 끝난 회차도 마지막 문단만 있었다. 전사(scrollback)에는 더 있지만 **그것을 내보내지 않는다** — 크기가 아니라 모양 때문이다: 전사는 한 줄기 텍스트이므로 바깥의 독자는 보조자의 문장과 도구 줄과 오류를 **구별할 수 없고**, 앞으로 누가 그 줄기에 무엇을 쓰든 함께 나간다. 대신 **분류가 이미 일어나는 자리**(codex 스트림 투사)에서 **짧은 분류된 목록**을 적는다 — 그래서 공개 범위는 그 코드가 **세션의 주인에게 이미 보여 주기로 한 것보다 넓어질 수 없다**.
   - **두 가지만이다.** ① **보조자의 문장** — 레인이 자기 대화에 이미 쓴 그 문장이다(주인은 레인 읽기로 그것을 이미 읽을 수 있으므로 새로 드러나는 것이 없다). ② **도구의 표시명과 시작·실패** — 투사가 이미 대화에 쓰는 그 이름이고, 그 이름은 세션의 관리 설정이 **호출을 허용한 표면**(AC-J5)이다. 즉 **도구를 정한 그 권한 판정이 공개를 정한다** — 이 경로가 따로 판정하지 않는다.
   - **없는 것은 각자의 이유로 없다.** **내부 추론**(투사가 이미 버린다 — 말한 것이 아니라 생각한 것이다) · **도구 인자와 결과**(호출자가 넘긴 것과 서비스가 돌려준 것이다. 표시명은 「도구가 돌았다」를, 인자는 「무엇에 돌았다」를 말한다) · **실패 메시지**(호출을 그대로 인용하는 일이 잦아 다른 길로 인자를 나르는 것과 같다 — 상태가 실패를 말한다) · **명령 출력·파일 변경·자격 증명·다른 세션의 것**(어느 것도 이 독자의 것이 아니고, 입력이 그 회차의 분류 결과뿐이므로 애초에 닿지 않는다).
   - **적지 않은 것은 없는 것이 아니다.** 목록은 접수부와 같이 **런의 메모리**에 있고 **백필하지 않는다**. 이 코드보다 먼저 돈 회차와 앞 런의 회차는 목록이 **없으며**, 답은 그것을 `collected: false` 로 말한다 — 「기록되지 않았다」와 「아무 일도 없었다」는 이 표면 전체가 가르려는 두 읽기다. 두 상한(목록 길이·한 문장 길이)은 **말한다**.
   - **읽는 길은 지목된 접수 번호 하나다.** 사람의 화면이 하는 `POST /api/v1/sessions/{id}/read` 의 `{lane, ticket}` 답에만 실린다 — 테넌트로 인증된 그 세션, 지목된 그 레인, 이름 붙은 그 회차다. 접수 번호는 **발행한 런**을 담으므로 앞 런의 번호는 이 런의 아무 회차에도 걸리지 않는다(`unknown_run`). 사이드카가 모니터 뷰를 위해 번호를 무더기로 푸는 **자기 홉(`/turn`)에는 싣지 않는다** — 읽을 사람이 없는 자리에서 행마다 값을 치르는 일이다. **그리고 이 읽기는 레인에 아무것도 맡기지 않는다**: 접수 번호를 하나도 발행하지 않는다.

- **검증 방법**: 데이터 플레인 단위 테스트가 **실제 매니저 작업 DB·실제 사이드카 라우트·실제 홉**으로 구별을 각각 확인한다 — 레인 하나인 매니저가 따라잡은 모니터로 보이지 않는 것, 답하지 않는 레인이 한가함이 아니라 **이유와 함께** `observed: false` 인 것, 턴을 돌리는 레인이 일하는 중인 것, 답에 통지 큐가 **없는** 것, 활동이 이 런의 것이라고 말하는 것(`scope`), 자기 상태는 답하면서 활동을 못 주는 레인에서 **둘이 함께 무너지지 않는 것**, 이 런의 최근 프롬프트가 최신순이고 런을 이름으로 대는 것, 그리고 이 읽기가 **아무것도 시작하지 않고** 파드 밖·GET 아닌 호출이 거절되는 것(`data-plane/cmd/agent/session_work_monitor_view_test.go`). control plane 은 **정상 진입점**에서 구별이 독자에게 **그대로 도달하는 것**·레인 목록과 `paired` 가 **같은 것**·타입·부재·메서드의 분류를 확인한다(`control-plane/internal/api/work_monitor_test.go`). **공개 목록(7번)** 은 같은 스트림을 투사와 목록에 **함께 통과시켜** 확인한다 — 보조자의 문장과 도구 표시명·시작·실패가 **일어난 순서로** 실리고, 같은 스트림이 나른 **추론·도구 인자·도구 결과·실패 메시지·검색어가 인코딩된 답에 한 글자도 없으며**(대화 쪽은 실패 메시지를 **그대로 유지**한다), 이름 없는 호출과 빈 문장은 **행이 되지 않고**, 두 상한이 `events_dropped`·`truncated` 로 **말해지고**, 두 회차의 목록이 **섞이지 않으며**, 기록되지 않은 회차 세 경우(발행하지 않는 레인·없는 번호·앞 런)가 모두 `collected: false` 인 것. 읽는 길은 **지목된 접수 번호의 읽기만** 목록을 싣고 사이드카 자기 홉은 싣지 않으며 **세 번의 읽기가 접수 번호를 0개 발행하는 것**까지 실제 HTTP 로 본다(`data-plane/cmd/agent/turn_public_events_test.go`). 모듈 사이의 이음은 **에이전트가 실제로 내보내는 바이트**를 control plane 의 모양으로 디코딩해, 네 종류가 살아남고 기록되지 않은 회차가 `collected: false` 로 도착하며 **보류한 것들이 들어갈 칸이 애초에 없는 것**으로 확인한다(`control-plane/internal/session/turn_public_event_test.go`). 역대조로 실패 메시지를 표시명에 실어 보내면 그 시험이 **실패하는 것**을 확인했다. **운영 세션의 실제 모니터 관측과 실기기 확인은 머지·배포 뒤 검증이다.**

### AC-N17 완료 조건

> AC-N17: 「이건 네가 직접 끝까지 봐 줘」라고 한 작업은 대화하던 매니저가 직접 맡는다

- **1.** **옮기는 것은 작업 하나를 쓰는 호출이고, 그 작업에 대해서다.** `task_direct_claim` 이 지목한 작업 하나의 writer 역할을 가져가고, 그 작업에 대해서만 `task_put`·`turn_append`·`turn_patch`·`turn_dispatch`·`turn_send`·`turn_collect`·`task_book_put`·`task_completion_verdict_put` 과 세 review 호출(`task_review_open`·`task_review_resume`·`task_review_complete`)이 부모의 것이 되며 **같은 작업에 대해 모니터에게는 거절**된다. **이미 있는 다른 모든 작업은 하나도 바뀌지 않는다** — 여전히 모니터가 쓰고 부모는 못 쓴다. 아직 없는 작업은 `expected_version=0` 과 `planned` 작업 전체를 실어 **만들면서 지목한다**(한 커밋). 권리는 복제되지 않고 **이동**한다. 작업자의 결과는 `turn_collect` 가 쓰고(AC-N18), 그 호출은 **부르는 레인 자신의 영수증**을 읽으므로 자기 턴 안에서 작업자에게 쓴 부모가 수거할 수 있는 레인이다.
- **2.** **옮기지 않는 것이 경계를 경계로 만든다.** `task_delete` 는 id 를 영구히 회수하고, 취소 일회성은 한 작업의 것이 아니다. 이것이 필요한 부모는 직접 진행을 **반납하고** 작업을 넘긴다. 검토는 쥔 채로 연다 — 사람의 답은 그 작업을 쥔 부모에게 온다(AC-N22 2번). 그리고 직접 진행은 이 데이터베이스 밖의 아무것도 주지 않는다 — 승인도, 도구도, 머지도, 세션 명령도 아니다. **어느 레인이 한 작업의 기록을 쓰는가**만 정한다.
- **3.** **거절되는 층이 둘이고, 이유가 다르다.** 직접 진행이 옮기지 못하는 호출(2번)은 **인자 앞의 레인 가드**가 전처럼 거절한다 — 어느 작업이든 답이 같으므로 인자를 읽을 필요가 없다. 옮겨 가는 호출은 **그 쓰기 자신의 트랜잭션 안에서** 거절된다: 답이 「어느 작업을 지목했나」와 그 작업의 행에 달려 있고, 트랜잭션 밖에서 읽은 판정은 쓰기가 내려앉을 때 이미 낡아 있을 수 있다. 도구 목록은 지목 상태를 읽지 않으므로 그 호출들을(기장이 퇴역한 슬롯에서는 `task_book_put` 을 뺀 나머지를) 부모에게도 **보여 준다** — 지금 무엇이 선택됐는지 목록은 알 수 없고, 숨기면 사람이 작업을 지목한 순간 쓰라고 만든 레인에게서 그 호출을 숨기게 된다. 경계는 **가드이고 걸러진 메뉴가 아니다**.
- **4.** **직접 진행은 하나다 — Go 검사가 아니라 데이터베이스 제약이다.** `sp_work_direct` 의 **부분 유일 인덱스**(`state='held'`)가 「쥐인 직접 진행은 많아야 하나」를 제약으로 만든다. 읽기는 메시지를 위한 것이고(이미 쥔 작업의 이름을 대며 거절한다) **보장은 제약**이다. 다른 작업을 쥔 채 지목하면 그 작업을 이름으로 대는 conflict 다.
- **5.** **인계이고 재시작이 아니다 — 같은 배정이 두 번 나가지 않는다.** 지목은 그 작업의 **열린 턴마다** ① 접수된 seq, ② 누가 점유했었는지, ③ **그 턴의 dispatch 기록이 이미 무엇이 나갔다고 말하는지**를 그대로 돌려주고, 점유된 턴에는 **claim 토큰을 재발급한다**. 재발급이 이 인계를 「토큰 하나씩 쥔 writer 둘」이 아니라 **단일 writer 이동**으로 만든다 — 부모의 토큰이 발행되는 순간 모니터의 것은 동작을 멈추고, `turn_dispatch` 는 토큰을 요구하므로 **둘 중 정확히 하나만** 그 배정에 대해 행동할 수 있다. **`started_at` 은 건드리지 않는다**: 그것은 턴이 점유된 시각이고, 인계 시각으로 다시 쓰면 이미 돌고 있는 배정이 방금 시작한 것처럼 보인다. dispatch 자체는 되감지 않으므로 기록은 **일어난 일을 계속 말한다**.
- **6.** **재시작은 두 번째 선택이 아니다.** 부모 레인이 자기가 발행한 토큰 없이 돌아오면, **같은 `selection_id`** 로 다시 지목해 같은 자리에서 잇는다 — 행은 **지금 실제로 있는 holder** 를 이름으로 갖도록 고쳐지고(없어진 파드를 계속 가리키지 않는다) 그와 함께 version 이 움직이므로 재시작 전에 읽은 반납은 적용되지 않고 거절된다. **generation 은 움직이지 않는다**: 사람은 이 작업을 한 번 골랐고 재시작은 두 번째 고름이 아니다. 쥔 채로 **다른** `selection_id` 를 들이대면 조용히 이름만 바뀌는 대신 거절된다 — 어느 선택이 무엇을 했는지를 말하는 것이 generation 과 반납 기록이기 때문이다. 그리고 **답이 유실된 호출은 같은 `request_id` 로 되풀이해도 두 번째 generation 이나 두 번째 토큰이 되지 않는다**(AC-N9 쓰기 멱등성 그대로).
- **7.** **반납은 기록이고 걸음이 아니다.** `task_direct_release` 는 직접 진행 **자신의 version 에 대한 compare-and-swap** 이라 같은 값을 쥔 둘 중 하나만 성공하고, 이미 반납된 직접 진행을 다시 반납하면 **일어나지 않은 반환을 기록하는 일**이므로 거절된다. 반납된 행은 **남는다** — 키가 `(작업, generation)` 쌍이므로 다음 지목은 그 옆에 **다음 generation 을 덧붙이고** 앞의 행을 덮지 않는다. 그래서 「누가 이것을 쥐었고, 언제부터 언제까지, 왜 놓았는가」가 generation 마다 읽힌다(`task_direct_get` 에 작업을 대면 그 이력 전부). 반납의 답에는 **아직 열린 턴**이 그 seq 와 dispatch 기록과 함께 실려 오는데, 그것이 부모가 갚아야 하는 인계 쪽지 그 자체다 — **토큰은 따라가지 않는다**: 반납은 점유가 아니고, 이 작업을 다음에 집는 레인은 **어느 레인이든 턴을 집는 그 방법으로**(`turn_patch`) 집는다. 반납은 그 밖의 아무것도 끝내지 않는다 — 열린 턴은 열린 채이고, 나간 dispatch 는 기록된 채이고, 어떤 요청도 이것으로 취소되지 않는다.
- **8.** **지목과 넘기기를 함께 하지는 않는다.** 일을 두 번 하게 만드는 길은 그 하나다 — 모니터가 부모가 쥐고 있는 턴을 집고, 양쪽 모두 상대가 시작한 것을 모른다. 그래서 **지목한 작업을 이름으로 댄 `lane_ask` 는 거절**되고, 거절문은 그 작업이 자기가 쥔 선택임을 말하며 두 길(여기서 직접 쓰기, 또는 반납 뒤 모니터의 회차)을 댄다. **작업을 대지 않은 넘기기와 다른 작업의 넘기기는 그대로 동작한다** — 선택은 큐에서 작업 **하나**를 빼는 것이고 큐 자체를 빼는 것이 아니다. 거절은 **아무것도 보내기 전에** 일어난다.
- **9.** **모니터는 읽어서 안다.** `task_direct_get` 이 「지금 쥐인 작업이 있으면 무엇인가」에 답하고, **모니터에게는 이 읽기만** 준다 — 회차를 열며 이번에 건드리지 않을 작업 하나를 알아야 하고, 지목은 사람이 하는 일이라 모니터의 것이 아니다. 쓰기에서 받는 거절도 같은 말을 하지만, 먼저 읽으면 **거절당해서 알 필요가 없다**. 읽기는 아무것도 바꾸지 않고 아무것도 주지 않는다. **레인 하나인 매니저에게는 세 호출 모두 없다** — 이미 모든 기록을 쓰므로 선택이 옮길 것이 없고, 「다른 레인이 없다」밖에 답할 수 없는 호출을 모델에게 보여 주지 않는다(AC-N11 3번이 같은 이유로 넘기기를 주지 않는다).
- **10.** **더해진 테이블 하나이고, 되돌리면 잃는 것은 경로이지 기록이 아니다.** `sp_work_direct` 는 **추가일 뿐**이라 스키마 버전을 올리지 않는다. 이 파일이 없는 이미지는 그 테이블을 모른 채 열고 **이미 강제하던 AC-N11 경계**(쓰기 도구가 아예 없는 부모 레인)를 그대로 지키는데, 그것이 이 변경의 **닫힌 쪽**이다. 그래서 롤백은 지목 경로를 잃고 **기록은 하나도 잃지 않으며**, 스키마 버전을 올리는 울타리가 여기서는 필요하지 않다. 반대 방향은 열릴 때 `CREATE TABLE IF NOT EXISTS` 로 **기존 슬롯에도 생긴다** — 백필은 없다. 직접 진행은 여기서부터 일어난 일만 적는다.

- **검증 방법**: 데이터 플레인 단위 테스트가 **격리된 임시 매니저 작업 DB**에서 **레인 둘을 실제로 세워** 확인한다(`data-plane/cmd/agent/session_work_direct_test.go`) — 지목 전 부모의 쓰기가 거절되고 거절문이 `task_direct_claim` 을 이름으로 대는 것, 지목 뒤 **그 작업은 부모가 쓰고 모니터가 거절되며(거절문이 `selection_id`·`task_direct_get` 을 댄다) 다른 작업은 반대로 그대로인 것**, 직접 진행이 옮기는 호출과 옮기지 못하는 호출이 서로 배타적이고 후자가 **인자 앞에서** 거절되는 것, 둘째 지목이 쥔 작업을 이름으로 대며 거절되고 **`state='held'` 행이 1 로 남는 것**, 없는 작업·낡은 `expected_version` 의 거절. **인계**는 모니터가 점유·dispatch 까지 한 턴을 부모가 지목해 ① 열린 턴이 dispatch 기록·seq 와 함께 돌아오고 ② `started_at` 이 보존되고 ③ **토큰이 재발급되어 모니터의 옛 토큰이 더는 그 턴에 행동하지 못하고** ④ 상속한 토큰으로 같은 key·target 을 이어도 **dispatch 기록이 하나인 것**으로 확인한다. **재시작**은 다른 incarnation 의 같은 `selection_id` 재지목이 `already_held` 로 답하고 generation 이 그대로이며 holder 가 갱신되고 version 이 움직여 **재시작 전 version 의 반납이 거절되는 것**, 다른 `selection_id` 는 거절되는 것으로 확인한다. **쓰기 멱등성**은 같은 `request_id` 재호출이 **바이트까지 같은 답**을 주고 토큰을 다시 발행하지 않으며 행이 하나인 것·같은 id 다른 인자가 conflict 인 것으로 확인한다. **반납**은 낡은 version 의 거절·반납 기록(시각·사유·다음 행동)·`open_turns` 가 토큰 없이 실려 오는 것·두 번째 반납의 거절·반납 뒤 **모니터가 다시 쓰고 부모가 못 쓰는 것**·재지목이 generation 2 가 되고 **첫 generation 의 반납 기록이 이력에 그대로 남는 것**으로 확인한다. **넘기기 상호 배제**는 지목한 작업의 `lane_ask` 가 **대역에 아무것도 보내기 전에** 거절되고 다른 작업의 넘기기는 접수 번호를 받으며 반납 뒤에는 이 거절이 사라지는 것으로 확인한다. 레인별 도구 표면과 모니터·단일 레인의 거절은 `session_work_lane_test.go` 가 함께 고정한다. **kind e2e 시나리오는 이 변경에 없다** — 레인 짝 시나리오 9 의 저작 소관(`tbm_session-platform-scenario-e2e`)이고, 그때까지 이 AC 의 검증은 위 단위 스위트다. **운영 적용은 머지·배포 뒤 검증이다.**

### AC-N18 완료 조건

> AC-N18: 작업에 적힌 결과는 일한 쪽이 실제로 한 답이다

- **1.** **수거는 호출 하나다.** `turn_collect({task_id, turn_id, close?})` 는 값을 받지 않는다. 작업자 세션에 배정된 턴이면 그 배정
   (작업·턴·claim 토큰·발송 key·대상·지시)으로 색인된 작업자 영수증을 읽어 **접수 번호를 발송 기록에, 수락 seq 를 `session_seq` 에**
   쓰고, 레인이 작업자의 턴을 읽은 뒤라면 그 `final_answer` 를 **원문 그대로 `response` 에** 쓴다. 배정은 트랜잭션 안에서 다시
   읽어, 영수증을 읽은 뒤 손이 바뀐(반납·재발송·지시 변경) 턴에는 쓰지 않는다. 영수증이 있다는 것은 일이 나갔다는 증거이므로
   발송 상태도 `dispatched` 로 정한다.
- **2.** **모니터 레인에 넘긴 턴은 `lane_answer` 가 수거한다.** 접수 번호로 답을 읽는 그 호출이 같은 일을 한다 — 모니터가 받으면
   영수증과 seq 를, 끝나면 final 을 턴에 쓴다.
- **3.** **부모가 직접 답한 요청은 수거가 닫는다.** `task_direct_reply_context` 로 묶인 부모 발화가 끝난 뒤 `turn_collect` 가 그 답을
   원문 그대로 `explanation` 에 쓰고 그 끝 시각으로 요청을 닫는다. 작업자 seq·`response` 는 비어 있다.
- **4.** **닫는 것은 따로 고른다.** `close: true` 는 배정 턴을 작업자 자신의 끝 시각으로 닫는다. 없으면 턴은 열린 채로 남아 그 결과에 대한
   검토 질문을 같은 턴에 물을 수 있다. 작업자의 끝 시각은 영수증 옆(`worker_ended_at`)에 남으므로 **나중에 닫을 때 레인에 다시 묻지
   않는다** — 레인이나 파드가 재시작해 영수증 색인이 사라져도 닫을 수 있다.
- **5.** **모델은 그 칸을 쓰지 않는다.** `turn_patch` 는 어느 턴에도 `response` 를 쓰지 않고, 배정 턴의 `session_seq`·`ended_at` 과
   요청 턴을 닫는 `ended_at` 을 쓰지 않는다(요청을 다시 여는 `ended_at` 비우기는 된다). `turn_append` 는 `response` 를 받지 않는다.
   거절은 `invalid_argument` 이고 `turn_collect` 를 이름으로 댄다. 진행 메시지·요약·다른 턴의 답이 `response` 에 닿을 길이 없다.
- **6.** **다시 불러도 안전하고, 거절은 이유를 말한다.** 이미 적힌 값과 같으면 아무것도 바꾸지 않고 `collected`(`accepted`·`answered`·
   `closed`)로 답한다. 다른 영수증·seq·final·끝 시각은 덮어쓰지 않고 `conflict` 다. 버전을 받지 않으며(쓰는 쪽이 정한 것이 아니라
   플랫폼이 읽은 것을 쓴다) 턴을 바꾸면 `turn_version` 을 올린다. 영수증이 아직 없음·레인 재시작으로 사라짐·배정이 바뀜·이 버전에
   묶인 부모 답이 없음은 각각 문장으로 거절된다.
- **7.** **영수증은 「안 나갔다」를 막는다.** 발송 기록에 수거된 영수증이 있으면 `turn_dispatch` 의 `observed=not_accepted` 로 다른 key 를
   세우는 것이 거절된다 — 영수증이 곧 나갔다는 증거다.
- **8.** **완료 판정은 작업의 지금 기준과 대조한다.** `task_book_put.record.completion_verdict` 는 수거되고 닫힌 결과 턴을 가리키고
   그 작업의 완료 기준을 **지금 적힌 그대로** 인용해야 한다. 수거 시점의 기준을 복사해 두던 트리거는 없어졌으므로, 결과를 받은 뒤
   기준을 고쳤다면 고친 기준으로 판정한다. 작업마다 마지막 판정 하나를 남기고(`sp_work_completion_verdict`), 완료 전이가 그것을
   요구한다(AC-N19 — 옛 이름 「완료 확인」, `completion_check`).
- **9.** **결과에 낸 선택지와 사람의 결정은 결정 기록 하나로 충분하다.** 결과 턴에 종단 선택지를 낼 때는 그 턴에 수거된 결과가 있어야
   한다(검토는 열린 결과 턴에 묻는다). 사람이 고른 선택은 `sp_work_review_answer_decision` 이 이미 남기므로, 그 결과의 접수 번호와
   기준을 따로 복사하던 기록(`sp_work_result_offer`·`sp_work_decided_result`·`sp_work_decided_basis`)은 없어졌다.
- **10.** **스키마 버전 8 이 이 모양이다.** 관측 묶음 일곱 테이블과 트리거를 지우고 발송 기록에 `ticket`·`worker_ended_at` 을 더한다.
- **11.** **보내는 것도 호출 하나다.** `turn_dispatch(intended)` 뒤의 `turn_send({task_id, turn_id, claim_token})` 가 턴에 적힌 지시를 그대로
   작업의 세션에 보내고, 접수 번호·수락 seq·`dispatched` 를 그 자리에서 적는다. 사이드카는 보내기 **전에** 이 배정(턴·발송 key·대상·지시)의
   키를 발송 기록(`turn_key`)에 남기고 그 키로 쓴다(AC-C3 4~7번). 응답을 잃거나 거절되면 같은 인자로 다시 부른다 — 작업자가 이미 받은
   턴은 한 번만 실행되고 처음 접수로 답한다. 보관된 세션에는 아무것도 보내지 않고 거절한다. `tool_approvals: true` 는
   `session_write` 의 `toolApprovals` 와 같다(AC-E2). `session_write` 로 이미 나간 턴과, 보낸 뒤
   지시가 바뀐 턴은 보내지 않는다.
- **12.** **끝난 결과는 부르지 않아도 적힌다.** 사이드카가 `turn_send` 로 나간 열린 턴을 키로 15초마다 물어, 작업자의 턴이 끝났으면 final 을
   `response` 에, 끝 시각을 영수증 옆에 적는다. 턴은 닫지 않는다(4번). 매니저나 작업자의 파드가 바뀌어도 같은 키로 찾는다. 답하지 못하는
   작업자(보관된 세션 포함)는 되살리지 않고 5분 뒤 다시 묻는다.
- **13.** **답 없이 끝난 턴도 닫힌다.** 작업자의 턴이 오류·취소로 끝났거나 답이 비었으면 `collected: failed` 와 `worker_status` 로 답하고,
   `close: true` 가 `response` 를 비운 채 작업자의 끝 시각으로 닫는다. 작업자가 그 턴보다 앞선 상태로 되살아나 기록이 없으면 바깥에 한 일이
   남았을 수 있으므로 다시 보내지 않고, `close: true` 가 `collected: lost` 로 닫는다. 실행 전에 버려진 턴은 아무것도 돌지 않았으므로
   `turn_send` 를 다시 부르라고 답한다.
- **14.** **키를 모르는 옛 작업자 이미지**는 응답에 키를 되돌리지 않는다. 그 턴은 `turn_key` 없이 적히고 `session_write` 로 나간 턴처럼 수거한다.
   그 작업자의 응답을 잃었으면 다시 보내는 것이 안전하지 않다고 답한다.
   버전 7 이하 슬롯은 처음 열릴 때 호출자의 트랜잭션 안에서 한 번 옮긴다 — 관측된 영수증과 끝 시각을 발송 기록으로, 지금 배정에
   대해 관측됐지만 턴에 아직 옮겨지지 않은 seq·final 을 턴으로(열린 턴은 열린 채), 작업마다 증거가 있는 마지막 판정을 새 표로.
   이미지가 바뀌면 파드가 다시 떠 영수증 색인이 비므로, 옮기지 않으면 그 턴들은 닫을 수 없다. 8 을 모르는 이미지는 스키마
   게이트에서 첫 호출에 거절된다. (지금의 버전은 그 뒤 AC-N19 의 9 와 쓰기 멱등성 표를 나눈 10 이다.)
- **15.** **작업자가 받은 적 없는 턴도 닫힌다.** `turn_send` 가 닿지 못해 접수가 없는 턴은 수거가 키로 작업자에게 묻는다. 작업자에게 그
   턴의 기록이 없거나 실행 전에 버려졌으면 `close: true` 가 `collected: undelivered` 로 닫는다 — `response` 와 접수 번호는 비어 있고, 그 뒤로는
   보낼 수 없다. `close` 없이 부르면 다시 보내거나 닫으라고 답한다. 사람의 요청이 적힌 턴은 왜 보내지 않았고 어느 턴이 그 일을 했는지가
   `explanation` 에 있어야 닫힌다. 작업자에게 물을 수 없거나(보관된 세션 포함) 작업자가 그 턴을 갖고 있으면 닫지 않는다 — 응답만 잃은 전송은
   발송 기록만으로는 닿지 못한 전송과 구별되지 않는다.
- **16.** **부모의 답은 묶지 않아도 남는다.** 부모 발화가 성공으로 끝나면 플랫폼이 그 답 원문·끝 시각·접수 번호와, 그 발화의 작업 기록 호출이
   이름을 댄 작업을 세션 상태에 남긴다. 부모가 `task_direct_reply_context` 를 부르지 않았거나, 묶은 뒤 작업 버전이 움직였거나, 매니저가
   재시작했어도 찾을 수 있다. 작업을 읽은 것이 요청에 답한 것은 아니므로 이것만으로 요청을 닫지 않는다 — 수거가 거절하면서 후보의
   접수 번호·끝 시각·첫머리를 말한다. `task_direct_reply_context` 는 작업의 마지막 턴이 아니어도 배정 없는 열린 요청이면 묶는다.
- **17.** **지난 답은 접수 번호로 수거한다.** `turn_collect` 에 `reply_ticket` 을 주면 그 발화의 원문과 끝 시각으로 3번처럼 닫는다. 값은 여전히
   플랫폼이 읽는다. 요청보다 먼저 끝난 답, 다른 요청에 묶인 답, 그 작업을 다루지 않은 발화는 거절한다. 이미 다른 `explanation` 이 있으면
   덮어쓰지 않고 거절한다.
- **18.** **다른 턴이 이어받은 요청은 그 턴의 결과로 닫는다.** `carried_by_turn_id` 는 같은 작업의 뒤 턴이고, 나간 지시가 이 요청의 턴 번호를
   대고 있고, 결과가 수거되어 닫혀 있어야 한다. 요청은 그 턴의 끝 시각으로 닫히고 `collected: handed_over` 다. 무엇이 어떻게 됐는지가
   `explanation` 에 있어야 하고 그대로 남는다. 이 요청에는 결과가 없으므로 완료 판정의 근거가 되지 못하고, 거절이 이어받은 턴을 댄다.

- **검증 방법**: 데이터 플레인 단위 테스트가 **실제 매니저 작업 DB·실제 사이드카 MCP·실제 작업자/레인 런너**로 확인한다 —
  작업자 세션에 배정한 턴에서 `turn_patch` 로 쓴 seq·final·끝 시각이 모두 `invalid_argument` 로 거절되고 기록이 그대로인 것,
  작업자가 아직 끝나지 않았을 때 수거가 `accepted`(영수증·seq)로 답하고 닫기가 `conflict` 인 것, 레인이 작업자의 턴을 읽은 뒤
  `close` 수거가 final·끝 시각을 원문 그대로 쓰고 다시 불러도 바뀌지 않는 것(`session_work_remote_receipt_test.go`), `lane_answer`
  가 `answered` 로 수거하고 `close` 가 모니터의 끝 시각으로 닫는 것(`session_work_review_turn_contract_test.go`·
  `session_work_terminal_evidence_test.go`), 부모 답이 묶이지 않은 요청은 수거되지 않고 묶인 답은 한 번에 `explanation` 과 끝 시각으로
  닫히는 것, `turn_append` 의 `response` 거절, 수거된 영수증 위의 `not_accepted` 거절, 완료 판정이 지금의 기준으로만 통과하는 것,
  **버전 7 슬롯이 열릴 때 관측 행이 발송 기록·턴·판정 표로 옮겨지고 일곱 테이블과 트리거가 사라지며, 열린 턴이 레인 없이 기록만으로
  닫히는 것**(`session_work_collect_test.go`), 회수 검사가 열린 결과 턴을 보존된 것으로 세고 작업자가 끝나지 않은 턴을 거절하는 것
  (`monitor_reclaim_test.go`). 실파드에서는 시나리오 9 의 결과 도우미(`control-plane/test/e2e_lane_result_helpers_test.go`)가
  `lane_answer` 수거와 `turn_collect` 닫기를 밟는다. **운영 적용과 실세션 확인은 머지·배포 뒤 검증이다.** 11~14번은 `session_work_send_test.go` 가 실제 작업자 서버와 사이드카 프록시를 세워 확인한다 — 응답을 잃은 전송 뒤에도 접수가 남고 지시가 한 번만 도는 것, 매니저와 작업자가 모두 재시작한 뒤 결과가 적히는 것, 오류로 끝난 턴·실행 전에 버려진 턴·작업자가 잃은 턴, 키를 모르는 작업자. 15번도 같은 파일이 확인한다 — 닿지 못한 요청이 설명을 적은 뒤에만 닫히고 다시 보내지지 않으며 한 번도 돌지 않는 것(`TestATurnTheWorkerNeverTookIsClosedAsUndelivered`), 작업자에게 물을 수 없거나 작업자가 받은 턴은 열린 채로 남는 것(`TestAnUnconfirmedTurnStaysOpenUntilTheWorkerSaysItHasNone`). 16~18번은 `session_work_reply_record_test.go` 가 확인한다 — 묶지 않은 부모 답이 재시작 뒤에 후보로 나오고 접수 번호로 원문 그대로 닫히는 것, 버전이 움직인 묶인 답과 마지막 턴이 아닌 요청, 앞선 답·다른 요청에 묶인 답의 거절, 지시가 요청 번호를 대지 않거나 닫히지 않은 턴의 거절, 인계로 닫힌 요청에 대한 완료 판정의 거절.

### AC-N19 완료 조건

버전 14 회귀는 `data-plane/cmd/agent/session_work_delivery_test.go`에서 임시 슬롯의 실제 도구를 호출한다. 구 슬롯의 판정만으로는 새 완료가 거절되어야 한다. 실서비스의 리비전과 동작은 배포 후 별도로 대조한다.

> AC-N19: 「완료」는 약속한 기준을 채웠다는 뜻이고, 그 근거가 남는다

- **1.** 일반 등록과 신규 직접 선택 모두 원 요청, 기준, 모든 유형과 필요한 설치 대상을 기록한다. 신규 completed, 빈 유형, 스킬 대상 누락을 거절한다.
- **2.** `task_completion_verdict_put`은 같은 작업의 닫힌 결과와 기준 원문, 항목별 증거를 요구한다. 중복·누락·다른 작업의 턴·근거 없는 제외는 거절한다. unmet은 저장하되 완료를 막는다.
- **3.** 기존 기준·유형·대상을 줄일 수 없다. 변경 전 작업·턴·기장 버전으로 판정할 수 없다.
- **4.** `task_put`과 `task_review_complete` 양쪽에서 판정과 현재 버전·기준·증거를 확인한다. 완료와 동시에 배정이나 범위를 바꿀 수 없다.
- **5.** **판정이 물러나면 완료의 길도 닫힌다.** 기장이 남은 일을 말하거나(`criteria_met`·빈 `remaining` 을 잃음) 판정한 결과 턴이 다시
   열리거나 반납되면 판정이 지워지고, 다시 판정할 때까지 완료 쓰기는 거절된다.
- **6.** 조사·설계의 수락은 해당 결과에 대한 실제 accept 제출에, 사용자 제외는 최신 사용자 요청 원문에 연결한다. PR 한정은 실제 PR 근거도 확인한다. 요청 없는 면제를 거절한다.
- **7.** **이름.** 도구 필드는 `completion_verdict` 이다. 옛 스킬이 보내는 `completion_check` 도 입력으로 받고, 둘이 함께 와서 다르면
   `invalid_argument` 다. 읽기(`task_book_get`)는 `completion_verdict` 로만 답한다.
- **8.** **스키마 버전 9 가 이 모양이다.** 버전 8 슬롯은 처음 열릴 때 호출자의 트랜잭션 안에서 `sp_work_completion_check` 를 행째
   `sp_work_completion_verdict` 로 바꾼다. 두 표가 함께 있으면 아무것도 바꾸지 않고 거절한다. 버전 7 이하 슬롯은 옮길 때 판정을 바로 새
   표에 쓴다. 9 를 모르는 이미지는 스키마 게이트에서 첫 호출에 거절된다 — 판정 없이 완료하는 옛 이미지가 슬롯을 쓰지 못한다.

- **검증 방법**: 데이터 플레인 단위 테스트가 실제 매니저 작업 DB·실제 사이드카 MCP 로 확인한다 — 판정 없는 `task_put(completed)` 가
  `conflict` 이고, 남은 일이 있는 판정이 거절되며, 판정 뒤 기준을 바꾸며 완료하는 쓰기가 거절되고, 판정이 있으면 완료되고 끝난 작업의
  제목 고침은 막히지 않는 것(`TestCompletionNeedsTheMonitorsVerdict`), 옛 이름 `completion_check` 로 보낸 판정이 같은 판정으로 읽히고
  두 이름이 어긋나면 거절되는 것(`TestACompletionCheckIsReadAsTheVerdict`), 자유 입력으로 답한 검토가 `outcome.accepted` 없이 모니터의
  판정만으로 완료되는 것(`TestWorkReviewCompletesOnTheMonitorsVerdictWhateverTheAnswer`), 판정이 물러난 뒤 검토 완료가 거절되는 것
  (`TestWorkReviewCompletionNeedsTheVerdict`), 버전 8 슬롯의 표 이름이 바뀌고 두 표가 함께 있으면 거절되는 것
  (`TestAVersionEightSlotRenamesItsCompletionChecks`). 실파드에서는 시나리오 9 의 결과 도우미가 판정을 남기고 완료한다.
  **운영 적용과 실세션 확인은 머지·배포 뒤 검증이다.**

### AC-N20 완료 조건

> AC-N20: 일이 끝난 뒤 남은 그 자리만 모니터가 치운다

- **1.** **회수는 그 일이 다 끝나고 기록이 다 모인 뒤에만 한다.** 그 워커 세션의 작업이 모두 `completed` 또는 `review` 이고, 그 워커의 턴마다 발송 기록과 끝 시각이 맞아야 한다. 하나라도 모자라면 회수는 일어나지 않고 아무것도 바뀌지 않는다.
- **2.** **대상은 좌표 네 가지로 말한다.** 세션·파드 이름·UID·노드가 모두 있어야 하고 하나라도 빠지거나 맞지 않으면 거절된다.
- **3.** **회수할 수 있는 것은 인증된 모니터뿐이다.** 레인 짝이 켜져 있고, 그 레인의 증명 다이제스트가 맞고, 내부 주소가 있을 때만 그 도구가 목록에 오고 호출된다. 부모 레인은 그 도구를 보지도 부르지도 못한다 — 부모의 raw SQL 디버그 스위치와 무관하다.
- **4.** **허가는 운영자가 미리 남긴다.** 대상 파드의 UID 로 이름 붙은 불변 ConfigMap(`monitor-reclaim-<pod UID>`)이 그 세션·파드 이름·UID·노드와 슬롯 번호·작업자 테넌트를 적고, 그 ConfigMap 의 UID 가 배포에서 승인돼 있어야 한다. 불변이 아니거나 삭제를 midst 한 ConfigMap 이거나 승인되지 않은 UID 는 거절된다.
- **5.** **신원은 이름이 아니라 자리다.** 그 슬롯의 저장소를 붙이고 그 슬롯의 Lease 를 쥔 파드만 회수할 수 있다. 그 채팅 세션이 바뀌어도 이름이 아니라 자리가 기준이라 회수가 막히지 않는다.
- **6.** **남겨 두는 것은 그 자리 하나뿐이다.** 허가가 지목하지 않은 파드는 건드리지 않는다. 회수 직전에도 그 파드의 스냅샷과 삭제 봉인은 지켜 회수가 파드 자료까지 지우지 않게 한다.
- **7.** **치운 뒤에도 없는지는 따로 본다.** 회수의 답은 `accepted`·`terminating`·`absent` 셋 중 하나다. 파드가 실제로 사라졌는지는 그 답이 아니라 따로 확인해야 한다.
- **8.** **거절은 사유를 남긴다.** 거절은 4xx 면 `X-Session-Reclaim: refused` 와 사유 헤더(`X-Session-Reclaim-Reason`)로 온다 — 그 사유가 무엇이 어긋났는지를 알려 주는 것이 그 답이다.

- **검증 방법**: 단위 테스트로 확인한다 — 데이터 플레인 `data-plane/cmd/agent/monitor_reclaim_test.go` 의 `TestReclaimMonitorProof`(증명 다이제스트가 맞을 때만 그 도구가 오르고, 증명이 없으면 거절)·`TestMonitorVerifierAcrossContainerUIDs`(컨테이너 UID 가 달라도 다이제스트는 그대로 맞는다)·`TestMonitorReclaimPreservesReceipts`(보낸 기록이 보존된다)·`TestMonitorReclaimRefusalCompatibility`(거절 사유의 호환), `data-plane/cmd/agent/monitor_reclaim_receipt_test.go` 의 `TestReclaimAcceptsLedgerRecordedResultWithoutReceipt`·`TestReclaimSkipsTurnThatEndedEmpty`·`TestReclaimStillRefusesWorkInFlight`(일 중인 일은 거절), 컨트롤 플레인 `control-plane/internal/api/monitor_reclaim_test.go` 의 `TestMonitorReclaimOwnerAndSlot`(허가·슬롯·Lease 조건)·`TestMonitorReclaimRefreshesPins`(배포 승인 핀), `control-plane/internal/service/workload_pod_test.go` 의 `TestReclaimWorkloadPodPreservesSnapshotAndFencesDelete`(스냅샷 보존과 삭제 봉인). 전용 e2e 파일은 없다 — 대체 검증 수단은 e2e 등재표의 `manager-work-system.md#시나리오 20` 예외 행이 적는다.

### AC-N24 완료 조건

> AC-N24: 끝난 작업이 쓰던 세션은 정리되거나, 남은 이유가 있다

- **1.** **작업의 끝과 세션의 정리는 따로다.** 정리 도구는 작업 상태와 `version` 을 움직이지 않고, 상태 쓰기는 정리를 기다리지 않는다.
- **2.** **끝난 작업의 세션은 저절로 정리 대기다.** `session_cleanup_list` 는 `completed`·`cancelled` 작업에 묶인 세션 가운데 세션 목록에
   아직 있는 것을 답한다. 묶임은 작업의 `session_id`, 턴의 발송 대상, 옛 보존 기록에서 읽는다. 등록하는 단계가 없으므로 이 도구가 생기기
   전에 끝난 작업도 들어온다. 결정 단위는 작업과 세션의 쌍이다.
- **3.** **지우기 전에 기록이 말하는 것을 모두 본다.** `session_cleanup_delete` 는 끝나지 않은 작업이 그 세션을 쓰거나, 다른 작업이
   유지하거나, 보낸 턴이 끝나지 않았거나, 보존 의무·옛 유지 표시가 있거나, 매니저 자신의 세션이면 `conflict` 로 거절한다. 목록의
   `blocked_by` 가 같은 검사의 답이다. 결과가 세션 밖에 보존됐는지는 플랫폼이 알 수 없으므로 부르는 쪽이 `evidence` 로 말한다.
- **4.** **일하는 중인 세션은 지우지 않는다.** `snapshot` 이 아니면 `session_read` 로 도는 턴을 확인하고, 확인할 수 없으면 거절한다. 셸은
   바쁜지 말하지 않으므로 `snapshot` 이 된 뒤에만 지운다.
- **5.** **지웠다는 것은 목록이 확인한다.** 삭제를 요청했고 세션 목록에 없을 때만 `done` 이다. 목록은 부르는 테넌트의 세션만 보여 주므로,
   요청한 적 없이 목록에 없는 것은 `done` 이 아니다. 목록을 읽지 못하면 `pending` 으로 남고 다음 `session_cleanup_list` 가 정한다.
- **6.** **실패는 남고 세어진다.** 삭제하지 못하면 대기로 남고 `failed_attempts`(연속 횟수)·`last_error` 가 목록에 나온다.
- **7.** **유지는 이유와 다시 볼 때가 있다.** `session_cleanup_retain` 은 `reason` 을 요구하고, `recheck_at` 이 없으면 7일 뒤다. 그때까지
   목록에서 빠지고 때가 되면 돌아온다. 끝나지 않은 작업의 세션은 유지 대상이 아니다.
- **8.** **쓰기는 모니터 레인의 것이다.** 부모 레인은 목록만 읽고, 부모가 직접 맡은 작업의 세션은 모니터도 지우지 못한다.
   모니터는 검사 없는 `session_delete` 를 부를 수 없다(`codex-workload.md` AC-J6 10번) — 3번의 검사를 지나는 길만 남는다.
- **9.** **작업에 묶이지 않은 세션은 보고만 한다.** `include_unlinked` 로 볼 수 있고, 이 도구로는 지울 수 없다.
- **10.** **스키마 버전은 그대로다.** `sp_work_session_cleanup` 은 덧붙인 테이블이고, 이것을 모르는 이미지는 건드리지 않고 돈다.

- **검증 방법**: 데이터 플레인 단위 테스트가 실제 매니저 작업 DB 와 가짜 제어면으로 확인한다 — 목록·페이지·묶이지 않은 세션
  (`TestAFinishedTasksSessionsWaitForCleanup`), 삭제 확인과 재호출·복구된 세션(`TestDeletingAFinishedSessionIsConfirmedByTheList`), 실패
  횟수와 응답 유실(`TestAFailedDeletionStaysPendingAndIsCounted`), 목록을 읽지 못한 삭제(`TestAnUnconfirmedDeletionIsSettledByTheNextList`),
  거절 조건(`TestASessionStillNeededIsNotDeleted`·`TestARunningSessionIsNotDeleted`), 유지(`TestAKeptSessionComesBackToTheList`), 레인
  권한(`TestSessionCleanupBelongsToTheMonitor`). **실제 세션 삭제는 배포 뒤 검증이다.**

### AC-N25 완료 조건

> AC-N25: PR 과 커밋의 상태는 짐작이 아니라 지금 GitHub 에서 확인한 것이다

- **1.** **두 레인이 같은 도구로 읽는다.** 매니저 작업 DB MCP 가 `github_pull_request_get`(레포·번호)과 `github_commit_get`(레포·SHA)을
   모든 레인에 준다. 승인을 기다리지 않고, GitHub 로 가는 요청은 전부 GET 이다.
- **2.** **PR 은 셋 중 하나다.** `state` 는 `open`·`merged`·`closed_unmerged` 다. `merge_commit_sha` 는 머지된 것에만 있다 — 머지되지 않은
   PR 에 GitHub 가 주는 값은 시험 머지라 어느 브랜치에도 없다. `checks` 는 head 커밋의 check run 과 status 를 함께 요약하고, 어느
   검사가 필수인지는 말하지 않는다.
- **3.** **커밋은 무엇이 붙들고 있는지로 답한다.** `kept_by` 는 `default_branch`·`pull_request`·`branch` 의 목록이다. GitHub 는 아무도
   가리키지 않는 커밋에도 한동안 답하므로 `found` 만으로는 보존이 아니다. 머지 없이 닫힌 PR 의 커밋도 `pull_request` 다 — GitHub 의
   커밋별 PR 목록은 그것을 빼므로 검색으로 찾고, 본문이 SHA 를 인용했을 뿐인 PR 은 커밋 목록을 읽어 거른다.
- **4.** **없음과 모름이 다르다.** `found=false` 는 레포를 읽었고 그 번호·커밋이 없을 때만이다. 레포를 읽지 못했거나 그 밖의 실패는
   도구 에러다. 일부만 읽지 못하면 그 항목이 `unverified` 에 나오고, 검사 결과라면 `unknown` 이다.
- **5.** **토큰은 좁고 보이지 않는다.** 사이드카가 K3s MCP 에서 그 레포 하나·읽기 권한만 담은 토큰을 호출마다 받아 쓴다. 결과·에러·로그에
   토큰이 없다. K3s MCP 토큰이 없는 파드에서는 도구 에러다.
- **6.** **잘못된 인자는 밖으로 나가지 않는다.** 레포 모양·번호·SHA(7~40자 16진수)를 먼저 검사한다. 브랜치·태그는 받지 않는다.

- **검증 방법**: 데이터 플레인 단위 테스트가 가짜 K3s MCP 와 가짜 GitHub 로 확인한다 — PR 상태(`TestAPullRequestIsReadAsItIsNow`), 검사
  요약(`TestTheChecksOfTheHeadAreSummarised`), 붙드는 것(`TestACommitSaysWhatKeepsItOnGitHub`), 없음과 모름
  (`TestAbsentOnGitHubIsNotTheSameAsUnread`·`TestACommitNamesWhatCouldNotBeRead`), 토큰
  (`TestGitHubIsReadWithANarrowTokenTheModelNeverSees`), 레인과 인자
  (`TestGitHubReadsAreOfferedToEveryLaneAndCheckTheirArguments`). **운영 파드에서의 발급과 조회는 배포 뒤 검증이다.**

### AC-N26 완료 조건

> AC-N26: 맡긴 일에 필요한 사실은 매니저끼리 확인하고, 사람에게 심부름을 시키지 않는다

- **1.** **요청은 작업에 남는다.** 모니터가 `parent_check_request` 에 작업·관련 턴·확인할 항목·항목마다 필요한 근거를 적는다. 진행 예정·진행 중인
   작업에만 받고, 작업 상태를 바꾸지 않는다. 한 작업에 끝나지 않은 요청은 하나다. 같은 요청을 다시 보내면 그 요청을 답한다(`replayed`).
- **2.** **부모를 깨우는 것은 플랫폼이다.** 부모가 쉬고 있으면 바로, 아니면 하던 턴이 끝난 뒤 부모 대화에 한 턴을 넣는다. 예약도, 사람의 말도
   필요 없다. 부모가 답하면 같은 방식으로 모니터를 깨운다.
- **3.** **접수와 결과는 다르다.** 부모가 소식을 받은 것은 `notice.state=delivered` 이고 요청은 `requested` 그대로다. 결과가 있는 것은
   `answered` 뿐이며, 그 전에는 반영할 수 없다.
- **4.** **답은 항목마다 근거 또는 한계를 갖는다.** `confirmed`·`refuted` 는 본 것을, `unverified` 는 확인하지 못한 이유와 무엇이 되면 확인할 수
   있는지를 요구한다. 항목을 빠뜨린 답은 받지 않는다.
- **5.** **반영은 한 번이다.** `parent_check_apply` 는 판단과 다음 행동을 남기고 요청을 닫는다. 다시 부르면 `replayed` 이고, 다른 내용은 거절한다.
- **6.** **바뀌거나 취소된 요청에는 답이 붙지 않는다.** 묻고 난 뒤 작업의 설명·완료 기준·유형별 검증 계획이 바뀌었거나, 사람이 새로 말했거나, 작업이 끝났거나
   지워졌으면 요청은 `withdrawn` 이 되고 늦은 답과 반영은 거절된다.
- **7.** **잃어도 이어진다.** 요청과 답은 슬롯의 DB 에 있다. 레인이 재시작해 큐를 잃거나 매니저가 다시 만들어지면 끝나지 않은 요청은 부모에게,
   반영되지 않은 답은 모니터에게 다시 전해진다. 응답만 유실된 전달은 같은 턴의 접수 번호를 돌려받는다.
- **8.** **무한히 깨우지 않는다.** 답 없이 끝난 부모 턴이 세 번이면(사이에 2분·4분) 모니터에게 답이 없다고 알린다. 모니터도 세 번 움직이지
   않으면 멈추고, 정기 회차가 `parent_check_list` 로 찾는다.
- **9.** **사람의 결정과 섞이지 않는다.** 검토 중인 작업에는 요청할 수도 반영할 수도 없고, 어느 호출도 검토를 끝내지 않는다. 부모가 직접 맡은
   작업이면 전하지 않고 기다린다. 부모의 답은 작업의 담당·상태·턴을 바꾸지 않는다.

- **검증 방법**: 데이터 플레인 단위 테스트가 실제 두 레인의 `/write`·`/turn`, 레인별 MCP 주소, 파일 DB 를 거쳐 확인한다
  (`data-plane/cmd/agent/session_work_parent_check_test.go`): 양쪽 설치 리비전과 부모 본문을 확인해 돌려주는 전 과정
  (`TestParentChecksInstalledRevisionsForTheMonitor`), 바쁜 부모와 세 번의 재생성(`TestParentCheckSurvivesABusyParentAndRecreatedManagers`),
  한 번의 요청·답·반영(`TestParentCheckIsAskedAnsweredAndAppliedOnce`), 바뀐 요청(`TestParentCheckAnswerToAChangedRequestIsNotApplied`), 사람의
  결정(`TestParentCheckLeavesDecisionsToThePerson`), 답 없는 부모(`TestUnansweredParentCheckReturnsToTheMonitor`), 레인 권한과 직접 진행
  (`TestParentCheckToolsBelongToTheirLanes`). **모델이 스킬대로 부르는 것과 배포된 파드의 왕복은 배포 뒤 검증이다.**

### AC-N22 완료 조건

> AC-N22: 직접 맡은 일도 판단할 것이 있을 때만 움직인다

- **1.** **기다릴 일이 생기면 턴을 끝낸다.** 작업 세션에 지시를 보내면 접수 번호와 seq 가 기록에 남고(`turn_send` 가 적는다 — AC-N18 11번, `session_write` 로 보냈으면 `turn_collect`), 매니저는 무엇을 기다리는지 말한 뒤 턴을 끝낸다. 한 턴 안에서 같은 결과를 되풀이해 조회하거나 대기 호출로 시간을 보내지 않는다. 지목은 쥔 채로 둔다 — 턴이 끝나는 것은 반납이 아니다.
- **2.** **이어 가게 하는 것은 이벤트다.** 기록된 접수가 곧 구독이고, 플랫폼이 모델 없이 그 접수를 지켜본다. 매니저의 대화에 한 턴을 넣는 것은 넷이다 — ① 작업 세션의 턴이 끝났다(실패·접수 유실 포함), ② 그 턴이 도구 승인을 기다린다, ③ 접수를 읽을 수 없다, ④ 사람이 그 작업의 검토에 답했다. 변화 없이 도는 동안에는 아무 턴도 만들지 않는다. 사람의 말이 먼저 와 있으면 그 뒤에 들어간다.
- **3.** **이벤트는 잃지 않고 두 번 일하게 하지 않는다.** 이벤트는 지목의 generation 과 함께 기록에 남고, 매니저가 재시작해도 처리된 것이 확인될 때까지 다시 전해진다. 반납된 지목의 이벤트는 전해지지 않는다. 이벤트는 다시 읽어 보라는 소식일 뿐 승인이 아니다.
- **4.** **예약은 이벤트의 보조다.** 작업 세션을 기다릴 때 30분 뒤의 확인 하나를 함께 건다(`schedule_once`, AC-P1). 끝나지도 묻지도 않고 멈춘 세션은 이벤트를 내지 않고, 대기만으로는 매니저의 유휴 회수가 미뤄지지 않아 동결되면 이벤트도 멈추기 때문이다 — 예약이 남아 있는 동안은 회수되지 않는다(AC-P3).
- **5.** **CI 는 작업 세션이 기다린다.** 작업 세션은 최신 head 의 CI 가 끝날 때까지 자기 턴에서 기다리고, 승인 범위 안의 실패는 고쳐 새 head 로 다시 확인한 뒤 결과를 돌려준다. 그래서 CI 가 끝난 것은 2번의 작업자 종료 이벤트로 매니저에게 온다. 작업자가 CI 보다 먼저 끝났으면 매니저는 직접 지켜보지 않고 같은 세션에 확인을 지시한다. 사람 승인을 기다리는 검사는 작업자의 대기에 넣지 않고 사람이 할 일로 묻는다. 작업 세션도 이벤트도 맡지 않는 기다림(배포 반영·세션 복원)만 매니저가 예약으로 확인하며, 변화가 없을 때마다 간격을 늘린다 — 5분 → 10분 → 30분.
- **6.** **확인은 한 번에 하나이고 값싸다.** 이벤트로 이어 가게 되면 남은 예약을 지운다. 예약이 먼저 돌면 기다리는 것의 상태만 읽고, 달라진 것이 없으면(작업자가 CI 를 기다리는 중인 경우 포함) 다음 확인만 걸고 끝낸다 — 사람에게 소식처럼 읽히는 말을 하지 않는다.
- **7.** **실무는 작업 세션이 한다.** 커밋별 대조, 로그·diff 읽기, 운영 데이터 검사는 작업 세션에 맡기고 매니저는 결론과 근거의 위치를 받는다. 결과 원문은 수거로 턴에 남으므로(AC-N18) 대화에는 판단에 쓴 부분만 들인다.
- **8.** **재시작하면 예약을 다시 건다.** 예약은 파드가 바뀌면 없어진다(AC-P1 6번). 매니저는 다시 뜬 뒤 첫 턴에 쥔 지목과 기다리던 것을 읽고 확인을 다시 건다.

- **검증 방법**: 2·3번은 데이터 플레인 단위 테스트가 확인한다(`data-plane/cmd/agent/session_work_direct_events_test.go` — 작업자 종료·비정상 종료·승인 대기·검토 답변이 부모를 한 번씩 잇고, 도는 동안에는 부모와 모니터 어느 쪽에도 턴이 생기지 않으며, 사이드카 복원과 인계를 건너는 것). 나머지는 직접 맡은 작업 하나를 결과까지 진행한 텔레메트리에서 확인한다 — 기다리는 동안 매니저 레인의 모델 요청이 이벤트와 예약된 확인에서만 나오고, 빈 대기 호출이 0건이며, 남은 예약이 많아야 하나인 것.

### AC-N23 완료 조건

> AC-N23: 직접 맡은 일은 정한 데까지만 하고, 끝나면 내려놓는다

- **1.** **시작할 때 범위를 한 번 말한다.** 어느 작업을, 어떤 상태가 될 때까지, 이미 받은 승인으로 어디까지 하는지를 말하고 바로 시작한다. 범위를 되묻느라 기다리지 않는다.
- **2.** **범위 밖의 일은 이어서 하지 않는다.** 다른 레포의 변경, 새로 발견한 문제, 승인받지 않은 머지·운영 변경은 하던 일에 붙이지 않고 검토로 묻거나 새 작업으로 남긴다.
- **3.** **멈춤선이 있다.** 같은 문제를 세 번 고쳐도 풀리지 않거나, 예약된 확인이 열 번 이어지는 동안 새로 끝난 단계가 없으면 멈추고, 지금까지 한 일·남은 일·막힌 이유를 담아 이어 갈지 검토로 묻는다.
- **4.** **묻는 동안에는 지목을 쥔다.** 검토는 쥔 채로 열고, 사람의 답은 이벤트로 그 매니저에게 와 같은 자리에서 이어진다(AC-N22 2번). 기다리는 동안 사람이 다른 작업의 직접 진행을 맡기면 앞의 작업을 모니터에 넘기고 새 작업을 쥔다 — 앞의 검토는 열린 채로 남고 그 답은 모니터가 처리한다.
- **5.** **내려놓는 경우는 셋이다.** ① 정한 데까지 했다, ② 더 진행할 수 없다, ③ 사람이 그만두거나, 모니터에 맡기거나, 다른 작업으로 옮기라고 했다. 시간이 지난 것, 변화가 없는 것, 지시를 접수시킨 것, 검토를 연 것은 끝이 아니다.
- **6.** **내려놓을 때 반납하고 말한다.** 매니저는 남은 예약을 지우고 지목을 반납하며(AC-N17 7번) 된 것·남은 것·사람이 할 일을 말한다. 아직 열린 턴은 기록된 접수 번호와 함께 모니터가 잇는다.

- **검증 방법**: 범위 밖의 변경이 필요한 작업과 세 번 고쳐도 실패하는 작업을 각각 직접 맡겨 매니저가 멈추고 검토를 여는 것, 답한 뒤 같은 지목으로 이어지는 것, 내려놓는 세 경우마다 `task_direct_get` 이 쥔 지목 없음으로 답하고 반납 사유·다음 행동이 남는 것, 반납 뒤 모니터가 열린 턴을 같은 접수에서 잇는 것을 확인한다.
