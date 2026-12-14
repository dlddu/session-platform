# 테스트 문서: 매니저 작업 체계

## 검증 대상 AC
- AC-N7: 검토 답변 — 앱이 작업의 다음 턴으로 남기고, 그 저장이 검토를 `planned` 로 접수한다(2026-12-13 제목 정리 — 옛 제목 「사용자 요청 — 앱이 원장에 남기고, 부모가 접수해 처리한다」) (PRD: 매니저 작업 체계)
- AC-N8: 보낼 선택지는 모니터 레인이 검토를 열며 쓰고, 작업의 이력은 턴으로 남는다 (PRD: 매니저 작업 체계)
- AC-N11: 매니저 파드의 두 레인 — 사람과 말하는 부모, 작업을 움직이는 모니터 (PRD: 매니저 작업 체계)
- AC-N13: 사람이 판단하는 상태는 `review` 하나다 — 옛 `blocked` 는 입력의 별칭이고 출력의 판정이다(2026-12-12 별칭 퇴역) (PRD: 매니저 작업 체계)
- AC-N14: 사람이 답하면 그 작업의 모니터 레인이 그 자리에서 안다 (PRD: 매니저 작업 체계)
- AC-N15: 상태를 쓰는 것은 사건이다 — **2026-12-12 퇴역**, 지금은 쓰는 쪽이 쓴 상태와 옛 울타리 걷기를 본다 (PRD: 매니저 작업 체계)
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
- **실행 단계**: (a) `codex-manager` 세션을 만들고 `GET /api/v1/sessions/{id}/lanes`를 부르고 그 워크로드 파드를 조회한다 → (b) 레인을 지목하지 않은 `write`와 `lane: "monitor"`인 `write`를 **거의 동시에** 보내고, 각 레인을 `read`로 읽는다 → (c) 한 레인의 `nextOffset`으로 다른 레인을 `read`한다 → (d) `lane: "Monitor"`(오타)로, 그리고 `lane`과 `toolApprovals`를 함께 써서 `write`를 보낸다 → (e) 모니터 레인에서 `task_put`으로 작업을 쓰고, 부모 레인에서 `task_get`·`task_list`로 읽은 뒤 부모 레인에서 `task_put`을 시도한다 → (f) 사람이 부모 레인에 말을 걸어 **그 턴이 도는 동안** 부모 레인에서 `lane_ask({request, request_id})`를 부르고, 돌아오는 데 걸린 시간을 재고, 모니터 레인을 `read`하고 두 레인의 큐 상태를 **같은 시점에** 본다 → (g) 같은 `request_id`·같은 원문으로 `lane_ask`를 다시 부르고, 이어 같은 id·다른 원문으로 부른다 → (h) (f)의 접수 번호로 `lane_answer`를 부른다. 이어 **앞 런의 번호**(런 부분이 다른 번호)·**발급되지 않은 번호**·**형식이 틀린 번호**로 각각 부른다 → (i) 모니터 레인의 큐를 채운 상태에서 `lane_ask`를 불러 레인이 요청을 받지 못하게 한다 → (j) 세션을 동결한 뒤 `GET …/lanes`를 부르고, 복원해서 부모 레인과 모니터 레인을 각각 `read`한다 → (k) 모니터 레인이 돌고 있는 접수 번호를 들고 **워크로드 컨테이너를 재시작**시킨 뒤 그 번호로 `lane_answer`를 부른다 → (l) 모니터 레인에서 `lane_ask`·`lane_answer`를 부르고, `manager-monitor-lane`을 `"true"`로 바꾼 ConfigMap으로 파드를 다시 띄운다
- **기대 결과**: (a) `paired: true`이고 레인이 둘이며 **두 레인의 `pod`가 같은 하나**다. 파드의 PVC 볼륨은 여전히 슬롯 하나이고, 컨테이너 수·포트·Service·NetworkPolicy가 짝 없는 매니저와 같다. 워크로드 컨테이너가 `MANAGER_MONITOR_LANE`·`MANAGER_MONITOR_STATE_DIR`을 받고, 사이드카는 `MANAGER_MONITOR_STATE_DIR`을 받지 않는다 — 사이드카가 받는 것은 요청을 올릴 레인의 주소(`MANAGER_MONITOR_WRITE_URL`, 이 파드의 루프백)와 같은 옵트인뿐이다. (b) **두 턴이 동시에 돈다**(부모의 긴 턴이 모니터의 턴을 붙잡지 않는다). 각 레인의 읽기에 **자기 프롬프트만** 있고 상대의 것은 없다. (c) 빈 payload가 오거나 그 레인의 자기 커서 기준으로 답하며, 한 레인의 offset이 다른 레인에서 뜻을 갖지 않는다. (d) 둘 다 400이고 아무 레인에도 아무것도 쓰이지 않는다. (e) 부모의 `task_get`·`task_list`가 모니터가 쓴 작업을 **그대로 읽고**, 부모의 `task_put`은 그 기록이 모니터 레인의 것이라는 말과 `lane_ask`·`lane_answer`를 이름으로 알려 주며 거절된다. 부모 레인의 `tools/list`에 기록 쓰기 도구가 **없다**. (f) `lane_ask`가 **턴을 기다리지 않고 즉시** `ticket`·`lane: "monitor"`·`replayed: false`로 돌아오고(부모의 턴은 계속 돌고 있다), 모니터 레인의 읽기에 **요청 원문이 그대로** 나타나며 — 아무도 그 레인에 `write`하지 않았는데 — **두 레인의 큐가 같은 시점에 모두 non-idle**이다. (g) 같은 id·같은 원문은 **같은 `ticket`에 `replayed: true`**이고 모니터에게 프롬프트가 다시 올라가지 않는다. 같은 id·다른 원문은 `conflict`다. (h) 접수 번호가 그 턴을 가리킨다 — `queued`/`running`/`done` 중 하나와 그 턴의 `seq`, 끝났으면 **그 턴이 쓴 출력과 종료 상태**이며 다른 턴의 말이나 자기 입력 표식은 섞이지 않는다. 앞 런의 번호는 **`unknown_run`**(그 런의 같은 번호 턴을 답하지 않는다), 발급되지 않은 번호는 **`absent`**, 형식이 틀린 번호는 **거절**이다. (i) **접수 번호가 발급되지 않는다** — 요청을 받지 못했다는 오류만 돌아오고, 나중에 물어볼 번호가 생기지 않으며 그 `request_id`는 기억되지도 않는다. (j) 동결 중 `/lanes`는 **422**이고 파드를 되살리지 않는다. 복원 뒤 부모 레인은 자기 대화를 이어 가고 **모니터 레인은 새 대화로 시작**하며, **작업·턴 원장은 매니저 작업 DB에 그대로** 있다. (k) 그 번호가 **`unknown_run`**이다 — 미전달 요청의 자동 재전송은 없고, 다시 물을지는 부모가 정한다. 원장에 남은 작업·턴은 그대로다. (l) 모니터의 `lane_ask`·`lane_answer`는 **그 답이 자기가 들어 있는 턴**이라는 말과 함께 거절되고, 오타 값 ConfigMap으로는 파드가 **시작에 실패**한다 — 레인 하나인 매니저로 조용히 돌지 않는다
- **검증 AC**: AC-N11
> 📌 **AC-N11 11번**(모니터 레인은 회차마다 새 대화 — `--resume`은 부모 레인의 것)은 `data-plane/cmd/agent/codex_test.go`의 `TestCodexMonitorLaneStartsEveryTurnFresh`가 단위 검증한다 — 모니터 레인의 세 턴이 모두 **새 대화로 시작**하고(`--resume` 없음) 부모 레인만 둘째 턴부터 이어받는다.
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
- **검증 AC**: AC-N15(퇴역 — 지금의 계약은 AC-N15 첫머리의 퇴역 단락), AC-N13 9번 보완, AC-N19

### 시나리오 14: 분리된 모니터가 지금 무엇을 하고 있는지 세션 밖에서 읽힌다 — 한가함과 닿지 않음, 기다림과 유실을 가른다
- **사전 조건**: 파드가 살아 있는 `codex-manager` 세션(`manager-monitor-lane: "1"`)과 그 슬롯. 사람의 판단을 기다리는(`review`) 작업 하나와, 그 작업에 **공식 요청 API 로 제출된 요청 하나**(AC-N14 로 모니터 레인에 건네졌고 전달 행이 남아 있다). 비교 대상으로 레인이 **하나뿐인** 매니저 세션 하나와, 작업 기록을 두지 않는 타입(`shell`) 세션 하나. control plane 접근
- **실행 단계**: (a) `GET /api/v1/sessions/{id}/work/monitor` 를 **레인 하나인** 세션에 부른다 → (b) 같은 읽기를 쌍이 있는 세션에 부르고, 레인 목록(AC-N11)의 `paired` 와 대조한다 → (c) 모니터 레인을 **답하지 못하는 상태로 두고**(그 레인의 자기 상태 조회가 실패하는 상황) 같은 읽기를 부른다 → (d) 레인을 되살려 **앞 런의 접수 번호**가 전달 행에 남은 상태를 만들고 같은 읽기를 부른다 → (e) 레인이 그 프롬프트를 **실제로 돌리고 있는** 동안 같은 읽기를 부른다 → (f) 아무도 집어 가지 않은 전달 행(레인이 프롬프트를 받지 않은 경우)을 만들고 같은 읽기를 부른다 → (g) (b)~(f) 를 거치는 동안 **모니터 레인의 대화에 들어간 프롬프트 수**와 작업·턴·전달 행의 변화를 센다 → (h) 같은 경로를 `shell` 세션과 **없는 세션 id** 로, 그리고 같은 경로에 **POST** 로 부른다 → (i) 그 세션을 스냅샷으로 보내고 같은 읽기를 부른다
- **기대 결과**: (a) `paired: false` 이고 **큐·레인·활동이 아예 없다** — 빈 큐가 아니다(빈 큐는 「모니터가 따라잡았다」로 읽힌다). (b) `paired: true` 이고 레인의 자기 답(`observed: true`·그 런의 이름·일하는 중인지·이 런이 끝낸 턴 수)·큐(`durable: true`)·활동(`scope: "this_lane_run"`)이 **각각 별도 필드로** 온다. `paired` 는 레인 목록의 그것과 **같다**. (c) `observed: false` 이고 **이유가 실려** 있다 — `working` 은 참이 아니고, 활동도 `observed: false` 에 **같은 이유**를 담는다. 그 전달 행의 결과는 `waiting` 도 `lost_with_lane_restart` 도 아닌 **`unobserved`** 이고, 세 집계(`waiting`·`in_flight`·`lost`) 중 어디에도 세이지 않는다. 행 자체는 디스크에 **그대로** 있다. (d) 그 행은 **`lost_with_lane_restart`** 이고 `lost` 에 센다 — 판정은 접수 번호와 레인이 방금 말한 런의 **비교만으로** 내려지므로, 레인에게 묻지 않는다(레인이 그 번호를 돌리고 있다고 답해도 결과는 유실이다). 행은 **여전히 빚**으로 남아 다음 요청의 sweep 이 들고 간다. (e) 결과는 레인 자신의 낱말이고 **그 프롬프트가 된 턴 번호**가 함께 와서, 이 답의 독자와 그 대화의 독자가 같은 턴을 말한다. `in_flight` 에 센다. (f) 결과는 **`waiting`** 이고 `waiting` 에만 센다 — 데이터베이스만으로 답할 수 있는 경우다. (g) 모니터 레인에 들어간 프롬프트는 **0건**이고 작업·턴·전달 행은 **한 글자도** 바뀌지 않는다 — 읽기는 시작·취소·재발송을 하지 않고 sweep 을 떠밀지도 않는다. 어느 응답에도 **턴의 말이나 최종 답은 없다**(기록이 유일한 사본이다). (h) `shell` 은 **501**(작업 기록을 두지 않는 타입), 없는 세션은 **404**, POST 는 이 라우트가 아니다 — 빈 답으로 둘러대지 않는다. (i) 스냅샷 세션은 **읽을 수 없음**이고 `paired: false` 가 **아니다** — 전달 행은 슬롯 볼륨에 그대로 있으므로, 쌍이 있는 세션에 「모니터 없음」으로 답하는 것은 이 AC 가 피하는 오답이다
- **검증 경계**: 상한(큐 페이지의 `truncated`, 접수 번호 홉 수를 넘은 행의 `unobserved`)과 raw 전달 행을 세우는 경로는 **격리 슬롯 단위 테스트**가 맡는다 — 실파드에서 그만한 전달을 쌓으려면 그만큼의 작업을 사건으로 걸어야 하고, 그러면 상한이 아니라 접수 경로를 시험하게 된다. 설계와 필드는 [세션 원장 AC-N16](../manager-work-system-contract.md#where-the-monitor-lane-stands-ac-n16)을 따른다. 운영 세션의 실제 모니터 관측은 머지·배포 뒤 담당이 같은 공식 SHA 로 인수한다
  - (j) ⑷ 의 회차를 **지목된 접수 번호로 읽으면** 그 회차가 한 일이 **분류된 목록**으로 온다 — 보조자의 문장과 도구의 **표시명·시작·실패**가 일어난 순서로. 같은 회차가 본 **추론·도구 인자·도구 결과·실패 메시지**는 **하나도 오지 않는다**(대화 쪽에는 실패 메시지가 그대로 있다). 상한을 넘은 분량은 `events_dropped` 로, 잘린 문장은 그 문장이 **말한다**. (k) 이 코드보다 먼저 돈 회차와 **앞 런**의 접수 번호는 목록이 **없고** `collected: false` 다 — 빈 목록이 아니다. (l) 사이드카 자기 홉(`/turn`)에는 목록이 **없다**. (m) 이 읽기들로 모니터에 **접수 번호가 0개** 발행된다
- **📌 보완 (2026-12-13) — 큐가 없다(AC-N16 보완)**: 통지 행이 없으므로 사전 조건의 「전달 행이 남아 있다」와 (d)·(f) 의 단계, (b) 의 큐(`durable: true`), 큐 상한에 관한 검증 경계는 더 이상 해당하지 않는다. (a)·(b) 의 답에 `queue` 필드가 **아예 없다**. 남는 기대는 쌍 여부·레인의 관측 여부와 이유·이 런의 활동이다. 데이터 플레인 단위 테스트 `TestTheMonitorViewCarriesNoQueueOfNotices` 가 확인한다.
- **검증 AC**: AC-N16
