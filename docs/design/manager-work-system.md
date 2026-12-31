# 설계: 매니저 작업 체계 (manager work system)

| 항목 | 내용 |
|---|---|
| 상태 | 초안 (v0.20) |
| 작성자 | Claude |
| 최종 수정 | 2026-12-17 |
| 기준 PRD | [prd/manager-work-system.md](../prd/manager-work-system.md) (AC-N7~N19·N22·N23) |

## 한눈에 보기

매니저 작업 체계는 `codex-manager` 슬롯의 매니저 작업 DB(SQLite) 안에 사람이 맡긴 일을 **작업(task)과 턴(turn)** 으로 남기고, 그 상태를 version CAS 아래 움직이는 체계다. 흐름은 셋이 맞물린다. 부모 레인이 사람의 말을 모니터 레인에 넘기고, 모니터 레인이 작업을 등록·배정·수거·완료하며, 사람은 앱에서 검토 답변을 보내 검토 중인 작업을 다시 움직인다. 데이터는 합의한 두 테이블(`sp_work_tasks`·`sp_work_turns`)이 중심이고, 그 옆에 [쓰기 멱등성](../codebase/manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)의 쓰기 응답·턴 부기(점유·발송 기록과 작업자 영수증)·부모 기장·[완료 판정](../codebase/manager-work-system/glossary.md#완료-판정-completion-verdict)·직접 진행이 **같은 트랜잭션**으로 붙는다. 이 문서는 현재 코드 기준이고, 새로 만들 테이블은 없다. 2026-12-13에 답변 통지 행(`sp_work_review_answer_notice`)을 걷었다 — 검토 답변 통지는 기록 없이 한 번 보내고, 놓친 것은 정기 회차가 찾는다. 2026-12-14에는 회차의 항목별 정산(`monitor_round_settle`)을 걷고, 정규 회차가 읽는 범위를 공식 상태 `planned`·`running` 작업으로 좁혔고, 끝으로 회차의 명단 자체를 걷었다 — 회차는 `task_list`·`turn_list`로 살아 있는 기록을 순회하고, 어디까지 왔는지는 Task·Turn의 공식 기록이 답한다. 스키마 버전은 그대로 11이다(아래 v0.11~v0.15). 버전 10은 「멱등 영수증」을 「매니저 작업 DB 쓰기 멱등성」으로 부르며 그 표를 `sp_work_write_replies`로 바꾸고, 같은 표에 섞여 있던 파드 회수 기록을 `sp_work_reclaim_claims`로 나눈 것이다(2026-12-13). 버전 9는 모니터의 완료 판정을 그 이름으로 두고 완료의 조건으로 되살린 것이다(2026-12-12, AC-N19) — 표 이름이 `sp_work_completion_check`에서 `sp_work_completion_verdict`로 바뀌었다. 버전 8은 돌아온 결과를 플랫폼이 턴에 쓰게 한 것이다(2026-12-12, AC-N18) — 모델이 옮겨 적고 서버가 따로 남긴 관측 기록과 대조하던 「결과 관측」 묶음 일곱 테이블과 기준 복사 트리거가 없어졌다. 버전 7은 사람의 쓰기를 [검토 답변](../codebase/manager-work-system/glossary.md#검토-답변-review-answer)이라 부르며 이름을 바꾼 것이다(2026-12-12) — 테이블 둘의 이름이 바뀌었고, `review`가 아닌 작업은 답을 받지 않는다. 2026-12-12에 AC-N15(상태 전이 사건)가 퇴역해 사건 표·전이 의도·전이 트리거가 없어졌다.

---

## 1. 기준 PRD

매니저 작업 체계 PRD는 대화가 아니라 슬롯의 기록에 일과 진행을 남겨 동결·복원·재시작을 건너 이어지게 하고(V3 장기 세션), 누가 무엇을 쓸 권리가 있는지를 플랫폼이 강제하게 한다(V1 세션 격리).

**적용 제약**: 해당 없음 — PRD에 적용 제약 절이 없고, 레포에 제약 문서가 없다.

| AC | 이름 | 다루는 흐름 |
|---|---|---|
| AC-N7 | 검토에 남긴 답은 사라지지 않고, 그 작업에 붙는다 | 2.2 (지금의 계약 1~7번). 옛 1~5번은 퇴역 — PRD [이력](../prd/history/manager-work-system.md) |
| AC-N8 | 검토에는 무엇을 정해야 하는지와 고를 수 있는 답이 함께 온다 | 2.2 (낡은 선택 거절), 2.5 (선택지 게시). 5·6번은 턴이 이력, 7번은 퇴역 — PRD [이력](../prd/history/manager-work-system.md), 4장 Q2 |
| AC-N9 | 맡긴 일은 대화를 되짚지 않아도 작업으로 남아 있다 | 2.3, 2.4, 2.9. 3·5·7번은 이관이 끝나 퇴역 — PRD [이력](../prd/history/manager-work-system.md) |
| AC-N11 | 맡긴 일이 도는 동안에도 매니저와 바로 이야기할 수 있다 | 2.3 |
| AC-N12 | 그만둔 일은 해낸 일로 세지 않는다 | 2.8 |
| AC-N13 | 「검토」로 보이는 작업만 내 차례다 | 2.5, 2.9 |
| AC-N14 | 답하면 기다리던 일이 바로 이어진다 | 2.2, 2.6 |
| AC-N15 | 상태를 쓰는 것은 사건이다 — **2026-12-12 퇴역**. PRD 본문에서 빠져 [이력](../prd/history/manager-work-system.md)에만 있다. 지금은 쓰는 쪽이 쓴 상태와 검토 울타리(AC-N13 9번) | 2.3, 2.4, 2.5, 2.8 |
| AC-N16 | 내 일을 지금 누가 보고 있는지 알 수 있다 | 2.6 |
| AC-N17 | 「이건 네가 직접 끝까지 봐 줘」라고 한 작업은 대화하던 매니저가 직접 맡는다 | 2.7 |
| AC-N18 | 작업에 적힌 결과는 일한 쪽이 실제로 한 답이다 | 2.4, 2.5 |
| AC-N19 | 「완료」는 약속한 기준을 채웠다는 뜻이고, 그 근거가 남는다 | 2.4, 2.5 |
| AC-N22 | 직접 맡은 일도 판단할 것이 있을 때만 움직인다 | 2.7 |
| AC-N23 | 직접 맡은 일은 정한 데까지만 하고, 끝나면 내려놓는다 | 2.7 |
| AC-N24 | 끝난 작업이 쓰던 세션은 정리되거나, 남은 이유가 있다 | 3.2 `sp_work_session_cleanup` |
| AC-N25 | PR 과 커밋의 상태는 짐작이 아니라 지금 GitHub 에서 확인한 것이다 | 1.1 (저장하는 것이 없다) |
| AC-N26 | 맡긴 일에 필요한 사실은 매니저끼리 확인하고, 사람에게 심부름을 시키지 않는다 | 3.2 `sp_work_parent_check` |
| AC-N27 | 맡긴 일은 한 걸음이 끝나면 바로 다음으로 넘어간다 | 1.1 (저장하는 것이 없다) |

### 1.1 약속을 지키는 구조와 그 이유

PRD 는 사람이 겪는 것만 적는다. 그 약속을 지키려고 고른 구조와 이유는 여기에 둔다.

| AC | 고른 구조 | 이유 |
|---|---|---|
| AC-N7 | 답은 대화 메시지가 아니라 작업의 다음 턴으로 저장한다 | 메시지로 보내면 답이 쓰이는 중에는 받을 수 없고, 재시작·동결을 건너지 못한다 |
| AC-N8 | 선택지는 검토를 여는 레인이 쓴다 | 앱이 상태별로 들고 있던 고정 목록은 상태를 되풀이할 뿐이었다. 이 작업이 무엇을 기다리는지는 매니저만 안다 |
| AC-N9 | 합의한 `task`·`turn` 두 레코드에 쓰고, 레인의 기장은 `task_book_put` 으로 따로 둔다 | 합의한 모양에 맞추려고 기장을 버리지도, 기장을 위해 합의한 모양을 넓히지도 않는다 |
| AC-N11 | 한 파드가 대화를 둘 돌린다. 공유하는 것은 파드와 슬롯뿐이고, 모니터 레인의 CLI 는 배포가 고른다 | 턴은 직렬이라 대화 하나로는 사람에게 답하는 일과 벌여 둔 작업을 돌보는 일을 함께 못 한다 |
| AC-N12 | `cancelled` 를 `completed` 의 변종이 아닌 별도 종단 상태로 둔다 | 둘을 구별하지 못하는 독자는 버려진 일을 납품된 일로 센다 |
| AC-N13 | 사람을 기다리는 상태는 `review` 하나다. 「대기」·「차단」을 동급·하위 상태로 더하지 않는다 | 한 사실에 이름이 둘이면 읽는 쪽은 둘 다 물어야 하고 쓰는 쪽은 상대가 무엇으로 거를지 짐작해야 한다 |
| AC-N14 | 저장 경로는 그대로 두고 저장된 뒤에 알리는 한 걸음을 붙인다 | 모니터는 사람을 기다리는 작업을 보기를 멈추므로, 알리지 않으면 답이 다음 정기 회차까지 놓인다 |
| AC-N16 | 레인에 대해 묻는 읽기를 따로 둔다 | 작업 기록은 작업에 대해서만 답하고, 모니터 대화는 아카이브 밖이며 접수 번호는 그 런의 것이다 |
| AC-N17 | 쓰기 권리를 복제하지 않고 한 작업만 부모로 옮긴다 | 사람이 앞에 앉아 지켜보는 작업에서는 레인을 건널 때마다 「접수됐고 결과는 모른다」가 하나씩 붙는다 |
| AC-N18 | 결과는 플랫폼이 에이전트에게서 읽어 턴에 쓴다 | 모델이 옮겨 적으면 한 사실을 둘이 쓰게 되어 둘째 기록과 대조가 필요하다 |
| AC-N19 | 완료 판정의 기록을 `completed` 의 조건으로 둔다 | 판정이 조건이 아니면 읽는 사람을 위한 메모로만 남는다 |
| AC-N22 | 기다림은 플랫폼이 모델 없이 관측하고, 예약은 보조로 둔다 | 턴 안에서 기다리면 확인할 때마다 대화 전체가 다시 입력된다. 2026-12-15 부모의 큰 턴 둘(입력 1억 6,800만 토큰)에서 대기·감시가 절반 가까이였다 |
| AC-N23 | 범위와 멈춤선을 두고, 묻는 동안에는 지목을 쥔다 | 「끝까지」에 끝이 없으면 다른 레포의 수정까지 한 대화에서 이어진다. 쥔 채로 물어야 답이 같은 자리로 온다 |
| AC-N24 | 정리 상태를 작업 상태와 따로 두고, 대기는 저장하지 않고 끝난 작업에서 읽어 낸다 | 완료를 정리에 묶으면 삭제 실패가 끝난 일을 진행 중으로 보이게 한다. 대기를 등록하면 등록을 빠뜨린 세션이 다시 잊힌다 |
| AC-N25 | 조회 도구를 매니저 작업 DB MCP 에 두고, 토큰은 사이드카가 K3s MCP 에서 받아 그 자리에서 쓴다. 결과는 저장하지 않는다 | 모니터에는 셸도 웹 검색도 없어 PR 상태를 볼 길이 없었고, 2026-12-28 첫 정리 회차가 머지된 PR 을 「미확인」으로 적어 세션을 남겼다. 토큰을 레인에 주면 쓸 셸이 없고 대화에 남는다. 상태는 바뀌므로 적어 두면 낡는다 |
| AC-N26 | 요청과 답을 행으로 두고, 전달은 직접 진행 이벤트의 큐를 다시 쓴다 | 레인의 큐는 메모리라 재시작하면 사라지고, 통지만으로는 받은 것과 확인한 것을 구별할 수 없다. 검토 답변에 얹으면 매니저의 답이 사람의 답으로 읽힌다 |
| AC-N27 | 결과를 적는 루프(`recordTurnResults`)가 열린 턴의 종료를 모니터 레인에 알리고, 알린 것은 저장하지 않는다 | 종료를 이미 아는 곳이 거기다. 알릴 것은 「작업자는 끝났는데 열려 있는 턴」이라 기록에서 매번 다시 읽히므로, 통지 행을 두면 기록과 어긋날 두 번째 사본이 된다 |

---

## 2. 시퀀스 다이어그램

### 2.1 참여자

| 참여자 | 역할 |
|---|---|
| 사람(앱) | 레포 밖 채팅 앱의 작업 패널. 작업을 읽고, 선택지를 골라 초안을 채우고, 요청을 제출한다 |
| control plane | `/api/v1/sessions/{id}/work/...` 진입점. 테넌트 범위를 확인하고 파드로 중계한다. 세션을 깨우지 않는다 |
| 에이전트 | 매니저 파드의 워크로드 에이전트. 파드 네트워크에 열린 유일한 컨테이너이고, 두 레인을 경로 접두(`/monitor`)로 나눈다 |
| 사이드카 | 같은 파드의 `k3s-mcp-proxy` 컨테이너. 매니저 작업 DB를 여는 유일한 프로세스이고, db MCP·작업 보기·요청 저장·답변 통지를 맡는다 |
| 매니저 작업 DB | 슬롯 PVC의 `manager-work.db`(SQLite). 도구 호출 하나가 트랜잭션 하나다 |
| 부모 레인 | 사람과 대화하는 레인. 기록을 읽고, 새 작업을 `planned` 로 등록하고, 직접 진행 중인 작업 하나만 쓴다 |
| 모니터 레인 | 작업을 움직이는 레인. 기록 쓰기의 기본 주인이다 |
| 작업자 세션 | 모니터가 지시를 보내는 다른 세션(codex-task 등). 이 DB를 받지 않는다 |

### 2.2 사람의 요청 제출과 접수

> 다루는 범위: AC-N7 6번 · AC-N8 3번 · AC-N13 12번 · AC-N14 1~3번과 2026-12-13 보완 · AC-N15 5번

사람이 낸 요청은 그 작업의 **다음 턴**이 되고, 작업이 검토 중이었다면 같은 트랜잭션에서 `planned`로 접수된다. 모니터에게 알리는 일은 커밋한 **뒤에** 한다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant CP as control plane
    participant AG as 에이전트
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant M as 모니터 레인
    U->>CP: POST .../work/tasks/{taskID}/review-answers {id, text, author, choice_turn_id?}
    CP->>AG: POST /work/review-answers (테넌트 확인, 세션을 깨우지 않음)
    AG->>SC: POST /manager-work-db/work/review-answers (루프백)
    rect rgb(238, 242, 248)
    Note over SC,DB: 한 트랜잭션
    SC->>DB: 스키마 게이트, 같은 id 영수증 조회
    SC->>DB: 작업의 표시 상태 판정 (저장 전)
    alt 끝난 작업, review가 아닌 작업, 또는 choice_turn_id가 지금 검토가 내놓은 선택지가 아님
        SC-->>AG: 409 task_closed · not_in_review · stale_choice (롤백, 턴 없음)
    else 저장 가능 (표시 상태가 review)
        SC->>DB: 작업 status=planned, version+1 (WHERE status=review)
        SC->>DB: 턴 INSERT (request, requested_at) + 출처 INSERT (review_answer, id, author)
        opt 고른 선택지에 action이 있음
            SC->>DB: 결정 INSERT (sp_work_review_answer_decision)
        end
        SC->>DB: turn_version+1
        SC->>DB: COMMIT
    end
    end
    opt 레인 짝이 있고 처음 저장
        SC->>AG: POST 127.0.0.1/monitor/write (task_id, turn_id) — 한 번, 기록 없음
        AG->>M: 모니터 큐에 프롬프트
        AG-->>SC: 접수 번호 (보관하지 않음)
    end
    SC-->>AG: 201 {turn, replayed: false}
    AG-->>CP: 201
    CP-->>U: 201 — 저장됨
```

**단계 설명**

1~3. 작업 id는 경로에만 있어 본문으로 다른 작업을 겨눌 수 없다. `author`는 인증 경계에서 호출자가 얻은 값이고 권한을 주지 않는다. 저장은 접근으로 세지 않고 스냅샷을 복원하지 않으며 턴을 시작하지 않는다.
5. 받을지는 저장 **전의** 표시 상태로 정한다. `review`가 아니면 받지 않는다 — 끝난 작업은 `task_closed`, 선택을 실은 답은 `stale_choice`, 그 밖은 `not_in_review`(2026-12-12). 같은 id의 재시도는 이 판정보다 먼저 이미 있는 턴으로 답한다(옛 출처 `app_request`의 id도 찾는다). 옛 이미지가 남긴 `blocked` 행도 읽기 경로(`workStatusAsShown`)가 답하는 값을 따른다.
6. 선택지를 실은 답은 그 문장이 **지금** 검토가 내놓은 선택지와 정확히 맞을 때만 저장된다. 자유 입력은 이 검사를 받지 않는다.
7~8. 접수는 읽은 표시 상태와 version을 WHERE에 넣은 UPDATE 한 문장이다. 그 사이 작업이 움직였으면 conflict로 되돌린다. `review`를 떠나는 길은 이것 하나다.
9. 턴과 출처가 함께 쓰이고, 출처의 유니크 키 `(origin, source_id)`가 재시도를 두 번째 턴으로 만들지 않는다.
10. 결정 행은 `action`이 선언된 선택지를 골랐을 때만 생긴다.
12~14. 루프백 홉은 커밋 **뒤**, 트랜잭션 **밖**에서 한 번 한다. 레인이 한가하면 바로 턴이 시작되고, 바쁘면 그 레인의 큐에서 기다린다. 전달문에는 사람의 말이 없고 두 id와 전달 이름(`notice-<turn_id>`)만 있다. 같은 id 재시도(replay)는 보내지 않는다. 홉이 실패해도 응답은 201이고 다시 보내지 않는다 — 답은 턴에 있고 정기 회차가 찾는다(2.6).
15~17. 응답에 `notice`(옛 `relay`)가 없다(2026-12-13). 모니터가 받았는지는 2.6의 레인 상태로 본다.

**예외 처리**: 같은 id·같은 문장의 재시도는 200·`replayed: true`로 처음 턴을 돌려주고 상태·version·턴 수를 다시 움직이지 않는다. 같은 id·다른 문장, 지운 작업, 끝난 작업(`completed`·`cancelled`, `task_closed` — 2026-12-11), 파드 없음은 409, 없는 작업은 404, 레인 없는 타입은 501이다. 저장 중 어느 단계가 실패해도 작업은 있던 자리에 그대로 남는다.

### 2.3 인계와 작업 등록 — 두 레인

> 다루는 범위: AC-N9 1·2번 · AC-N11 3~6·9번 · AC-N15 2번

부모 레인은 사람의 말을 모니터에게 넘기고 **기다리지 않는다**. 모니터가 작업과 첫 턴을 쓰고, 부모는 같은 DB를 직접 읽는다.

```mermaid
sequenceDiagram
    autonumber
    participant P as 부모 레인
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant AG as 에이전트
    participant M as 모니터 레인
    P->>SC: lane_ask {request(원문), request_id}
    SC->>AG: POST 127.0.0.1/monitor/write
    AG->>M: 모니터 큐에 원문 그대로
    AG-->>SC: 접수 번호 (런 + 순번)
    SC-->>P: 접수 번호 (부모 턴은 막히지 않음)
    M->>SC: task_put {expected_version: 0, status: planned}
    rect rgb(238, 242, 248)
    Note over SC,DB: 한 트랜잭션
    SC->>DB: 작업 INSERT
    SC->>DB: 쓰기 응답 INSERT (request_id, 지문, 응답)
    end
    SC-->>M: {task}
    M->>SC: turn_append {request}
    SC->>DB: 턴 INSERT, turn_version+1, 작업 updated_at
    P->>SC: lane_answer {ticket}
    SC->>AG: GET /turn (그 접수 번호)
    AG-->>SC: queued / running / done + 그 턴의 답
    SC-->>P: 상태와 답
    P->>SC: task_get / turn_list (직접 읽기)
    SC-->>P: 작업·턴
    alt 부모가 task_put 등 쓰기를 부름
        SC-->>P: 거절 — 레인 가드 (task_direct_claim·lane_ask를 이름으로 안내)
    end
```

**단계 설명**

1. 레인의 역할은 인자가 아니라 MCP 주소(`/manager-work-db/mcp/lane/<role>/<incarnation>`)가 정한다. 그 주소는 플랫폼이 부팅마다 다시 쓰는 관리 설정에 있어 모델이 바꿀 수 없다.
   **같은 주소 모양을 쓰는 사이드카 서버가 셋이다** — 슬롯의 매니저 작업 DB(`/manager-work-db/mcp/lane/…`), 스케줄러(`/scheduler/mcp/lane/…`, `session-scheduler.md` AC-P2), 그리고 K3s MCP(`/mcp/lane/…`, *2026-12-03*) — 그리고 셋 다 **같은 파서 하나**(`laneCallerFromPath`)로 그 주소를 읽는다. 서로 어긋날 수 있는 파서 둘은 「어느 레인인가」에 답이 둘이 되는 것이다.
   K3s MCP 쪽에서 그 주소가 가르는 것은 기록의 소유가 아니라 **승인 대상 도구의 노출**이다(`codex-workload.md` AC-J6의 모니터 예외):
   - **항상 승인인 아홉**(`resource_create`·`resource_update`·`resource_patch`·`resource_delete`·`resource_delete_collection`·`resource_exec`·`resource_attach`·`resource_port_forward`·`resource_proxy`)은 모니터 주소에서 `tools/list`에서 빠지고 `tools/call`에서도 거절된다. 모니터는 **무인으로 돌고** 러너는 자기 도구 호출을 스스로 승인하므로, 게이트 대상 호출은 멈추는 것이 아니라 **아무도 요청하지 않은 승인으로 소유자를 깨운다**. `resource_proxy`는 GET까지 게이트라 인자 의존이 아니라 전량이다.
   - **`session_delete`** 도 모니터 주소에서 빠지고 거절된다. 승인 대상이어서가 아니라 공유·실행 여부를 묻지 않기 때문이고, 모니터의 삭제는 검사를 지나는 `session_cleanup_delete`(AC-N24) 하나로 남는다.
   - **인자에 따라 갈리는 둘**(`resource_get`·`resource_watch`)은 **표면에 남고** 민감한 `kind`(현재 `Secret`)만 거절된다. `tools/list`는 도구는 숨겨도 도구 안의 `kind` 하나는 숨길 수 없어, 빼면 Pod 상태·컨테이너 로그(`subresource=log`)·롤아웃 Ready 관측이 함께 사라진다.
   - 이 좁히기는 **서버 정책의 부분집합이며 상위집합이 아니다** — 게이트가 물을 것보다 더 거절할 수는 있어도 덜 거절하지 않고, 두 번째 게이트를 세우지도 않으므로 읽을 수 없는 인자는 추측하지 않고 서버로 넘긴다.
   - **좁아지는 것은 모니터 레인뿐이다.** 부모 레인(사람이 읽는 대화라 승인에 답할 사람이 있다)·레인 하나인 매니저(넘길 다른 레인이 없다)·`codex-task`·`claude-code`는 평범한 `/mcp`를 등록해 표면이 한 자도 달라지지 않는다 — 넷이 같은 프록시 컨테이너를 공유하므로 이 구분이 주소에 있어야 한다. 그래서 레인 라우팅은 도구 정책 **밖**을 감싼다(`allow-all`은 upstream을 그대로 돌려주므로, 정책 분기 안에 두면 레인이 있는 배포에서만 건너뛴다).
   - **모니터의 두 러너가 같은 주소를 받는다.** 배포가 `MANAGER_MONITOR_RUNNER`로 러너를 고르는데(생략·`codex`는 Codex, `claude`는 Claude Code), 주소 유도는 양쪽이 공유하는 `codexCLI.laneK3SMCPURL()` 하나다 — Codex는 관리 설정에 렌더하고 Claude 러너는 `--k3s-mcp-url`로 받는다. 한쪽에만 걸린 좁히기는 잊힌 러너 쪽 무인 레인에 전체 표면을 **조용히** 내준다.
2~5. 접수 번호는 레인이 큐에 넣는 잠금 안에서 발급한다. 큐에 들어가지 못한 요청에는 번호가 없다. 같은 `request_id`·같은 원문의 재전송은 처음 번호를 돌려주고 프롬프트를 다시 올리지 않는다. 이 기억은 사이드카 메모리(최대 256개)에만 있다.
6~10. 새 작업은 보통 `planned`로 만든다(서버는 상태가 영역 안의 낱말인지만 본다). 쓰기 도구는 `request_id`와 `expected_version`을 받고, 같은 id·같은 인자면 처음 커밋된 답을 돌려준다.
11~12. 턴 쓰기는 작업 `version`을 올리지 않고 `turn_version`과 `updated_at`만 움직인다. 앱이 보는 선택지가 작업 version에 묶여 있어서, 일상 부기가 화면을 무효로 만들면 안 되기 때문이다.
13~16. `lane_answer`는 그 턴의 상태와 답만 준다. 결과의 보관소는 원장이고, 접수 번호와 답은 그 런 안에서만 뜻이 있다.
17~18. 같은 파드·같은 DB이므로 부모는 현재 원장을 모니터에게 묻지 않고 직접 읽는다.

**예외 처리**: 앞 런의 접수 번호는 `unknown_run`, 발급한 적 없는 번호는 `absent`, 버려진 번호는 `expired`로 답한다. 레인이 재시작하면 큐에 있던 요청은 사라진 채로 그렇게 말하고, 다시 물을지는 부모가 정한다. 모니터의 대화는 아카이브 밖이라 재시작·복원 뒤 새 대화로 시작하고, 어디까지 했는지는 원장을 읽어 안다.

### 2.4 배정·수거·완료 — 기승인 정상 경로

> 다루는 범위: AC-N9 2번 · AC-N13 10번 · AC-N18 1·4~8번

사람의 판단이 필요 없는 일은 `planned → running → completed`로 간다. 각 상태 쓰기는 `task_put` 하나다. 서버는 version과 두 울타리 — 검토를 떠나는 길, 완료로 들어가는 길 — 만 본다. 배정은 모니터가 기록으로 남기는 규약이고(AC-N15 퇴역), 완료는 모니터의 완료 판정을 요구한다(AC-N19). 돌아온 결과는 모니터가 적지 않는다 — `turn_collect`가 플랫폼이 읽은 값을 턴에 쓴다(AC-N18).

```mermaid
sequenceDiagram
    autonumber
    participant M as 모니터 레인
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant AG as 에이전트
    participant W as 작업자 세션
    M->>SC: turn_patch {instruction, started_at}
    SC->>DB: 턴 갱신 + claim_token 발급 (sp_work_turn_claim)
    M->>SC: turn_dispatch {claim_token, operation_key, intended}
    SC->>DB: 발송 기록 INSERT (sp_work_turn_admin)
    M->>SC: turn_send {task_id, turn_id, claim_token}
    SC->>DB: 이 배정의 turn_key → 발송 기록
    SC->>W: session_write (턴의 지시, turnKey)
    W-->>SC: 접수 번호·수락 seq (같은 키면 처음 것)
    SC->>DB: 배정 재확인, ticket·dispatched → 발송 기록, 수락 seq → session_seq
    M->>SC: task_put {status: running}
    SC->>DB: status=running, version+1
    SC->>W: session_read (turnKey, 15초마다)
    W-->>SC: 작업 종료, final
    SC->>DB: final 원문 → response, 작업자 끝 시각 → worker_ended_at
    M->>SC: turn_collect {task_id, turn_id, close: true}
    SC->>DB: worker_ended_at → ended_at
    M->>SC: task_completion_verdict_put {task_version, turn_version, expected_book_version, result_turn_id, completion_criteria, evidence, checks}
    SC->>DB: 항목별 판정 저장, 미충족이 없으면 완료 판정 저장
    M->>SC: task_put {status: completed}
    SC->>DB: 완료 판정 확인(지금 기준 인용), status=completed, version+1
    alt version이 그 사이 움직임
        SC-->>M: conflict — 다시 읽어라 (전부 롤백)
    end
```

**단계 설명**

1~2. 턴을 잡으면 `claim_token`이 발급된다. 이후 발송 기록은 이 토큰을 가진 쪽만 쓸 수 있다.
3~9. 발송 기록은 바깥 행동 **전에** `intended`로 남긴다. `turn_send`는 배정으로 만든 키를 먼저 적고 그 키로 작업자에게 쓴 뒤, 돌아온 접수와 함께 `dispatched`로 정한다. 응답을 잃으면 같은 호출을 다시 한다 — 작업자는 가진 키의 턴을 다시 돌리지 않는다. `session_write`로 직접 보내는 옛 순서(보낸 뒤 `dispatched`, 이어서 수거)도 남아 있다. `dispatched`를 `intended`로 되돌릴 수 없고, 같은 키의 대상을 바꿀 수 없다. 다른 키로 다시 보내려면 `observed: not_accepted`로 앞 시도가 닿지 않았음을 밝혀야 한다.
수거는 값을 받지 않는다. 키로 보낸 턴은 그 키로 작업자에게 묻는다. 직접 보낸 턴은 사이드카가 배정(작업·턴·claim·발송 키·대상·지시)으로 색인된 작업자 영수증을 에이전트의 `/turn`에서 읽고, 트랜잭션 안에서 배정이 그대로인지 다시 확인한 뒤 접수 번호를 발송 기록에, 수락 seq를 턴에 쓴다. 영수증이 있다는 것은 일이 나갔다는 증거라 발송 상태도 `dispatched`로 정한다. `turn_patch`로 `session_seq`를 쓰는 것은 거절된다.
10~11. `running` 쓰기는 version만 맞으면 된다. 배정 증거(지시·claim·발송·영수증·접수 seq)는 턴 부기에 남지만 상태 쓰기가 그것을 요구하지는 않는다.
12~16. 작업자의 턴이 끝나면 사이드카가 그 `final_answer`를 원문 그대로 `response`에 쓰고, 작업자의 끝 시각을 영수증 옆(`worker_ended_at`)에 남긴다. 답 없이 끝났으면 끝 시각만 남는다. 작업자가 받은 적 없는 턴은 작업자에게 확인한 뒤 결과 없이 닫을 수 있다(`undelivered`). 배정 없는 요청은 부모의 답으로 닫는다 — 답할 때 묶지 않았으면 남은 답의 접수 번호를 대고, 뒤 턴이 이어받았으면 그 턴을 댄다(`handed_over`). `close: true`면 그 끝 시각으로 턴을 닫는다. `close`가 없으면 턴은 열린 채로 남아 결과에 대한 검토 질문을 같은 턴에 물을 수 있고(2.5), 나중에 닫을 때는 레인에 다시 묻지 않고 기록의 끝 시각을 쓴다. 끝난 턴의 원문 넷(`request`·`instruction`·`response`·`explanation`)은 그 뒤로 고치지 않는다.
17~18. 신규 `task_put`과 `task_direct_claim`에서 `task.delivery.kinds`에 모든 유형을, 스킬에는 `targets`에 설치 대상을 기록한다. 등록할 때 완료로 시작할 수 없다. 기존 활성 작업은 현재 기준을 보존하고 같은 상태에서 계획을 먼저 추가한다. 유형과 대상은 추가만 가능하고 기준은 새 줄에 덧붙인다. `task_get.delivery`가 최초 설명과 계획, 계산된 required, 마지막 assessment와 당시 버전을 반환한다.
19~20. 수거한 결과와 현재 기준을 읽고 판정한다. 각 checks 행은 item, state, turn_id, reference, observation을 담는다. met은 같은 작업의 닫힌 결과에 정확히 일치하는 `item | reference | observation` 한 줄을 요구한다. unmet은 이전 완료 판정을 철회한다. not_applicable은 선언한 유형에서 요구하지 않는 항목에만 쓸 수 있다. excluded는 최신 공식 사용자 요청과 대조하고 허용 범위의 artifact도 요구한다. 두 완료 경로 모두 작업·턴·기장 버전과 증거를 다시 검사한다. 서버는 관측의 출처를 확인한다. 유형 분류와 실제 운영에서 관측한 값의 의미는 담당자가 원 요청과 외부 원본에 대조한다.

**예외 처리**: version이 맞지 않으면 conflict이고 작업·턴·기장 변경과 쓰기 응답이 모두 되돌려진다. 상태 변경을 막는 트리거는 없다 — 버전 4·5 슬롯에 있던 전이 트리거는 버전 6으로 올릴 때 지운다. 수거의 거절은 이유를 문장으로 말한다 — 영수증이 아직 없음(작업자가 받지 않았거나 배정한 레인이 재시작함), 배정이 바뀜, 작업자가 끝나지 않아 닫을 끝 시각이 없음. 이미 적힌 것과 다른 영수증·seq·final·끝 시각은 덮어쓰지 않고 conflict다. 같은 값이면 아무것도 바꾸지 않고 `collected`로 답한다.

### 2.5 검토 열기와 닫기

> 다루는 범위: AC-N8 1~4번 · AC-N13 4·5·9·11·12번 · AC-N18 9번

사람의 판단이 필요한 작업은 `review`로 가고, 질문과 보낼 선택지가 **같은 턴에** 함께 기록된다. `review`를 떠나는 길은 검토 답변 하나이고, 모니터는 제출로 `planned`가 된 **뒤에** 근거를 대고 닫는다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant M as 모니터 레인
    M->>SC: task_review_open {turn_id, review{target, scope, route, question, basis, choices}}
    rect rgb(238, 242, 248)
    Note over SC,DB: 한 트랜잭션
    SC->>DB: 같은 target·scope·route가 열려 있는지 확인
    SC->>DB: status=review, version+1
    SC->>DB: 턴에 질문(축자)·선택지 기록, 기장 details.review 기록
    end
    SC-->>M: review 열림
    U->>SC: GET 작업·턴 (2.9) — 질문과 선택지 표시
    Note over U: 선택지를 누르면 초안만 채움 (호출 없음)
    U->>SC: 요청 제출 (2.2) — review→planned, 결정 기록
    M->>SC: task_review_resume {outcome{evidence, remaining}}
    rect rgb(238, 242, 248)
    Note over SC,DB: 열린 리뷰 이후 검토 답변 턴이 있어야 함
    SC->>DB: status=running, version+1
    SC->>DB: 이전 검토를 details.review_history로 옮김 (from_status 기록)
    end
    opt 모니터가 결과를 판정함 (검토 답변은 판정의 근거)
        M->>SC: task_completion_verdict_put {task_version, turn_version, expected_book_version, result_turn_id, completion_criteria, evidence, checks}
        M->>SC: task_review_complete {completion_criteria, evidence}
        SC->>DB: 완료 판정 확인, status=completed, version+1, 리뷰 닫기
    end
    alt 같은 승인을 다시 묻음
        SC-->>M: already_open (아무것도 쓰지 않음, 카운터 불변)
    else 표시상 review인 작업에 resume·complete·bare task_put
        SC-->>M: conflict — 검토 답변이 먼저
    else task_put으로 작업을 review로 옮김
        SC-->>M: conflict — 질문을 함께 적는 task_review_open으로
    else 열린 리뷰가 있는 작업에 bare task_put running·completed
        SC-->>M: 거절 — 근거를 실은 두 호출로 닫거나 기장 교체
    end
```

**단계 설명**

1~5. 검토는 살아 있는 작업에서 연다. 열린 검토가 있으면 같은 사안은 `already_open`, 다른 사안은 conflict이고, `completed`·`cancelled`에서는 열지 않는다 — 정정은 새 작업이다(2026-12-11). 질문은 꾸미지 않고 그대로 저장하고, 선택지에는 보낼 문장이 적어도 하나 있어야 한다. 사람에게 묻는 길은 이 호출 하나다 — 일반 턴 쓰기는 질문·선택지를 비우는 것만 할 수 있다.
4. 한 작업에 사람이 들고 있는 열린 결정은 하나다. 다른 결정을 물으면 conflict다. 수락·취소처럼 결과를 끝내는 선택지는 그 결과 턴을 target으로 가리켜야 하고, 그 턴에 수거된 결과(작업자 영수증·seq·`response`)가 있어야 한다 — 그래서 결과 턴은 수거하되 닫지 않은 채(`close` 없이) 질문을 받는다(AC-N18 4·9번).
6~7. 선택지는 권한이 아니라 보낼 문장이다. 누르는 것은 요청 칸을 채우는 것이고, 제출해야 턴이 된다.
7. 제출은 2.2 흐름 그대로다. 검토 중인 작업에는 트리거(`sp_work_review_refuses_turn`)가 턴 추가를 막으므로, 접수가 먼저 일어난 뒤 턴이 쓰인다.
8~10. 재개는 무엇으로 확인했는지(`evidence`)와 남은 일(`remaining`)을 요구한다. 판정은 상태 낱말이 아니라 **열린 기록**이다 — 표시상 `review`가 아니면서 열린 리뷰를 든 작업에서 돈다.
11~13. 검토 완료는 열린 검토가 있거나 이미 재개된 `running` 작업에서, 모니터의 완료 판정·완료 기준의 축자 인용·빈 남은 일·미결 요청 없음을 요구한다(AC-N19). 조사·설계는 해당 결과에 대한 공식 `accept` 선택이 필요하다. 일반 답변은 그 자체로 완료 판정이 되지 않는다. `evidence`는 답에서 읽은 것이고 닫힌 검토 이력에 남는다. `accepted`·`accepted_turn_id`·`accepted_request`는 선택이고 이력에 적힐 뿐이다(`accepted: false`는 거절).

**예외 처리**: CI 대기처럼 아무에게도 묻는 것이 아닌 기다림은 `review`가 아니라 `running`에 머문다. 기다리는 동안 다시 돌릴지는 모니터가 관측한 실행을 보고 판단한다(기장의 `details.technical_wait`는 2026-12-12 퇴역). 열린 리뷰가 있는 작업에 bare `task_put`이 쓸 수 있는 상태는 허용목록(`planned`·`review`·`unknown`)뿐이고, 그중 `review`는 이미 검토 중인 작업을 고칠 때만이다.

### 2.6 놓친 답변 통지와 모니터 관측

> 다루는 범위: AC-N14 2026-12-13 보완 · AC-N16

답변 통지는 기록하지 않으므로 다시 보내는 경로가 없다. 홉이 실패했거나, 커밋과 홉 사이에 사이드카가 죽었거나, 레인이 큐에 있던 프롬프트와 함께 재시작했으면 **모니터의 정기 회차**가 그 열린 턴을 찾는다. 사람은 GET 하나로 모니터가 지금 무엇을 하고 있는지 읽는다. 이 읽기는 아무것도 시작하지 않는다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant CP as control plane
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant AG as 에이전트
    participant M as 모니터 레인
    Note over M,DB: 정기 회차 (통지를 놓친 답도 여기서)
    M->>SC: task_list(status=planned), task_list(status=running)
    SC->>DB: 열린 턴 목록, 시작 안 한 검토 답변 턴(출처 review_answer)을 앞에
    M->>SC: 그 턴을 좁게 읽고 가져감 (started_at)
    M->>SC: turn_list(open=true, after_turn_id) → 작업마다 마지막 페이지까지, 쓰기 없음
    U->>CP: GET /api/v1/sessions/{id}/work/monitor
    CP->>AG: GET /work/monitor
    AG->>SC: GET /manager-work-db/work/monitor
    SC->>AG: GET /monitor/queue
    SC->>AG: GET /monitor/turns
    SC-->>U: {paired, lane{observed, working, epoch}, activity{scope: this_lane_run}}
```

**단계 설명**

1~4. 정기 회차는 답변 통지와 무관하게 진행 중·예정 작업의 열린 턴을 기록에서 찾는다. 사람의 제출은 같은 트랜잭션에서 작업을 `planned` 로 돌려놓으므로, 통지를 놓친 답도 다음 회차의 범위 안에 있다. 페이지는 각 읽기 자신의 커서로 이어 읽고 마지막 페이지에서 끝나며, 회차가 남기는 기록은 없다 — 명단도 항목도 만들지 않는다. 「시작하지 않은 검토 답변 턴을 먼저」는 명단의 우선순위였고 명단과 함께 퇴역했다(2026-12-14): 사람이 기다리는 답의 빠른 길은 답변 통지이고, 회차는 그것을 놓쳤을 때의 백스톱이다.
5. 답변 통지와 정기 회차가 같은 답에 닿아도 업무가 한 번인 것은 **턴**이 막는다. 이미 시작된 턴이면 모니터는 아무것도 하지 않는다(전달문과 모니터 스킬의 규칙).
6~11. 모든 홉이 GET이다. 시작·취소·재전송을 하지 않고, 턴의 말이나 최종 답을 싣지 않는다. 레인이 일하고 있는지는 레인 자신의 답이다. 답하지 않으면 `observed: false`와 이유가 온다 — 닿지 않는 레인을 쉬는 레인으로 그리지 않는다.

**예외 처리**: 레인 하나인 매니저는 `paired: false`이고 레인·활동이 없다. 파드가 없는(스냅샷) 세션은 "쌍이 아님"이 아니라 409 "읽을 수 없음"이다. 대기 중인 통지 목록(`queue`)은 없다(2026-12-13).

### 2.7 직접 진행 — 부모가 한 작업을 쓴다

> 다루는 범위: AC-N17, AC-N22, AC-N23

사람이 작업 하나를 지목하면 그 작업의 쓰기 권리가 모니터에서 부모로 **옮겨 간다**. 복제가 아니라 이동이고, 쥔 직접 진행은 슬롯 전체에서 많아야 하나다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람
    participant P as 부모 레인
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant M as 모니터 레인
    U->>P: "이 작업 직접 진행해줘"
    P->>SC: task_direct_claim {task_id, selection_id, expected_version, basis}
    rect rgb(238, 242, 248)
    Note over SC,DB: 한 트랜잭션
    SC->>DB: 직접 진행 INSERT (generation n, state=held) — 부분 유니크 색인
    SC->>DB: 열린 턴마다 claim_token 재발급 (started_at·발송 기록은 그대로)
    end
    SC-->>P: 직접 진행 행 + 열린 턴(접수 seq, 점유 여부, 발송 기록, 새 토큰)
    P->>SC: 작업 하나를 쓰는 호출 (task_put·turn_*·task_book_put·완료 판정·검토 세 호출)
    SC->>DB: 쓰기 자신의 트랜잭션 안에서 holder 확인 후 반영
    M->>SC: 같은 작업에 turn_patch
    SC-->>M: 거절 — selection_id·task_direct_get 안내
    P->>SC: lane_ask {task_id: 같은 작업}
    SC-->>P: 거절 (아무것도 보내기 전)
    P->>SC: task_direct_release {expected_direct_version, reason, next_action}
    SC->>DB: state=released, 시각·사유·다음 행동 (행은 남김)
    SC-->>P: open_turns (토큰 없이) — 인계 쪽지
    alt 다른 작업을 이미 쥐고 있음
        SC-->>P: conflict — 쥔 작업 이름
    else 부모 재시작 후 같은 selection_id로 다시 지목
        SC->>DB: holder 갱신, version+1, generation 그대로 (already_held)
    end
```

**단계 설명**

2~4. 쥔 직접 진행이 하나라는 보장은 Go 검사가 아니라 `sp_work_direct_one_held` 제약이다. 토큰 재발급으로 모니터의 옛 토큰은 그 턴에 더는 행동하지 못하고, `turn_dispatch`가 토큰을 요구하므로 둘 중 정확히 하나만 그 배정에 대해 행동한다.
6~7. 옮겨 가는 것은 작업 하나를 쓰는 호출이다(`directUnlockedWrites`): `task_put`·`turn_append`·`turn_patch`·`turn_dispatch`·`turn_send`·`turn_collect`·`task_book_put`·`task_completion_verdict_put` 과 검토 세 호출(2026-12-16). `task_delete`·취소 백필은 옮기지 않고, 인자 앞의 레인 가드가 거절한다.
8~9. 다른 작업은 그대로 모니터가 쓰고 부모는 못 쓴다.
10~11. 지목과 넘기기를 함께 하면 일이 두 번 된다. 작업을 대지 않은 넘기기와 다른 작업의 넘기기는 그대로 동작한다.
12~14. 반납은 직접 진행 자신의 version에 대한 CAS다. 다음 지목은 generation을 올려 새 행을 덧붙이므로, 누가 언제부터 언제까지 쥐었고 왜 놓았는지가 남는다.

**예외 처리**: 쥔 채로 다른 `selection_id`를 들이대면 거절된다. 이미 반납된 직접 진행을 다시 반납하면 거절된다. 레인 하나인 매니저에게는 세 호출 모두 없다. 이 테이블을 모르는 옛 이미지는 부모 레인에 쓰기 도구를 아예 주지 않는 쪽으로 닫힌다.

#### 기다리는 동안 — 이벤트로 잇고, 예약으로 놓친 것을 줍는다

```mermaid
sequenceDiagram
    autonumber
    participant P as 부모 레인
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant W as 작업 세션
    P->>SC: turn_send {task_id, turn_id, claim_token}
    SC->>W: 턴에 적힌 지시
    SC->>DB: 접수 번호·수락 seq
    P->>SC: schedule_once (30분 뒤 확인 하나)
    Note over P: 턴을 끝낸다. 지목은 쥔 채
    loop 5초마다, 모델 없이
        SC->>W: 그 접수의 상태 읽기
    end
    W-->>SC: 턴 종료 (CI 확인 포함)
    SC->>DB: sp_work_direct_event (generation, worker_end)
    SC->>P: 이벤트 한 건 — 부모가 쉬고 있을 때
    P->>SC: schedule_cancel, turn_collect
    alt 사람에게 물을 것이 있다
        P->>SC: task_review_open (쥔 채로)
        Note over SC,P: 답이 저장되면 review_answer 이벤트
    else 정한 데까지 했다
        P->>SC: task_direct_release
    end
```

이벤트는 작업자 턴의 종료, 도구 승인 대기, 접수를 읽을 수 없음, 검토 답변 네 가지다. 이벤트 행은 지목의 generation 과 함께 남고, 받은 부모의 턴이 끝날 때까지 미처리로 있어 재시작 뒤 다시 전해진다.

예약이 따로 필요한 이유는 둘이다. 끝나지도 묻지도 않고 멈춘 작업 세션은 이벤트를 내지 않는다. 그리고 유휴 회수는 예약이 있는 세션만 미루므로(AC-P3), 이벤트만 기다리면 매니저가 동결되면서 관측도 멈춘다.

**한계**: 예약은 파드가 바뀌면 사라진다(AC-P1 6번). 작업 세션을 기다리던 지목은 이벤트가 다시 잇지만, 배포 반영처럼 이벤트가 없는 것을 기다리던 지목은 부모의 다음 턴이 있어야 확인이 다시 걸린다.

### 2.8 취소와 취소 백필

> 다루는 범위: AC-N12

취소는 `completed`의 변종이 아니라 따로 이름 붙은 종단 상태다. 정상 경로는 사람의 취소 결정 위에서 모니터가 쓰고, 일회성 백필은 상태가 없던 시절 기장에만 적힌 취소를 옮긴다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant M as 모니터 레인
    U->>SC: 취소 선택지 제출 (2.2) — 결정 action=cancel 기록
    M->>SC: task_book_put {details.cancellation: {...}}
    M->>SC: task_put {status: cancelled}
    SC->>DB: status=cancelled, version+1
    Note over DB: 열린 턴·발송 기록은 그대로 둔다
    M->>SC: task_cancel_backfill {request_id, after_id?, limit?, dry_run?}
    loop 페이지의 각 작업
        alt completed이고 details.cancelled=true 또는 details.cancellation 객체
            SC->>DB: status=cancelled (WHERE version·status)
            SC->>DB: 제목의 [취소] 접두 제거, 원래 제목 INSERT (sp_work_task_title_original)
        else 살아 있는 상태, 어긋난 근거, 읽을 수 없는 기장
            SC->>SC: refused (사유와 상태)
        end
    end
    SC-->>M: {scanned, 쓴 작업, already_cancelled, refused, counted_as_delivered, title_kept}
```

**단계 설명**

1~3. 취소는 `task_put`으로 쓴다. 기장의 구조화된 중단 진술과 사람의 `cancel` 결정은 모니터가 남기는 기록이고, 상태 쓰기가 그것을 요구하지는 않는다(AC-N15 퇴역).
4. 취소는 작업이 어디서 멈췄는지만 말한다. 아무도 답하지 않은 요청은 실제로 일어난 일이므로 열린 턴을 닫지 않는다. 끝난 작업은 요청을 받지 않고 검토로 다시 열리지 않는다.
5~7. 백필의 근거는 두 가지뿐이다. 산문과 제목의 `[취소]` 접두는 근거가 아니다. 명시적 `false`는 진술이므로 아무것도 하지 않는다.
8. `planned`·`running`·`review` 작업은 근거가 있어도 쓰지 않는다. 거기 적힌 취소는 요청된 것이고 효력이 정해지지 않았다.

**예외 처리**: `dry_run`은 전부 보고하고 아무것도 쓰지 않는다. 다시 돌리면 새로 쓰는 것이 없고, 처음 기록된 원래 제목이 이긴다. 접두만으로 된 제목은 그대로 두고 `title_kept`로 보고한다.

### 2.9 세션 밖에서 작업·턴 읽기

> 다루는 범위: AC-N9 4-2번 · AC-N13 1·3번

앱은 세션을 깨우지 않고 작업과 턴을 읽는다. 이 이미지가 모르는 값으로 저장된 행(옛 `blocked` 포함)은 디스크를 고치지 않고 `unknown`으로 답한다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant CP as control plane
    participant AG as 에이전트
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    U->>CP: GET .../work/tasks?status=review&limit&after_id
    CP->>AG: GET /work/tasks (별칭을 풀지 않고 그대로)
    AG->>SC: GET /manager-work-db/work/tasks (루프백·GET 전용)
    SC->>DB: 그 상태로 판정될 수 있는 모든 행 SELECT (id 커서)
    SC->>SC: 행마다 표시 상태 판정, 페이지가 찰 때까지 이어 읽기
    SC-->>U: {tasks[합의 컬럼 + turns_total, latest_turn, migrated, stored_status?, status_basis?], next_cursor}
    U->>CP: GET .../work/tasks/{taskID}/turns?before_turn_id
    CP->>AG: GET /work/turns
    AG->>SC: GET /manager-work-db/work/turns
    SC->>DB: 턴 SELECT (task_id, id 색인) + 출처
    SC-->>U: {task, turns[합의 필드 + origin], next_cursor, order?}
    alt 없는 작업
        SC-->>U: 404 (빈 페이지가 아님)
    else 파드 없음·스냅샷
        CP-->>U: 409 — 지금 읽을 길이 없음
    end
```

**단계 설명**

2. control plane은 영역 밖 상태 필터를 400으로 거절한다. 퇴역한 `blocked`도 그렇다.
4~5. 필터는 판정 **뒤의** 상태로 고른다. 상태들은 작업 집합을 분할하므로 하나씩 훑으면 모든 작업을 한 번씩 본다. 스캔 상한에 걸린 짧은 페이지도 커서를 들고 돌아온다.
6. claim 토큰·operation key·발송 상태·부모 기장은 이 경로에 없다. 부모가 다른 시스템에 넘긴 것은 사람이 읽는 기록이 아니다.
11. `before_turn_id`를 주면 최신부터 주고 `order: "desc"`가 붙는다. `origin`은 세션이 쓴 턴이면 비어 있고, 검토 답변이면 `review_answer`, 버전 7 전 같은 경로가 저장한 턴이면 `app_request`, 옛 원장에서 옮긴 턴이면 `user_request`다.

**예외 처리**: `limit`이 1~100 밖이거나 영역 밖 status는 빈 페이지가 아니라 400이다. 다른 테넌트의 세션은 없는 세션과 똑같이 답한다. codex-manager가 아니면 501이다.

---

## 3. ERD

### 3.1 관계도

새로 생기는 데이터는 없다. 아래는 현재 스키마(버전 11)에서 이 PRD의 흐름이 읽고 쓰는 테이블이다. 실선은 SQLite가 실제로 검사하는 외래 키(하나뿐)이고, 점선은 id를 값으로만 들고 코드가 정합성을 지키는 관계다.

**작업·턴과 부기**

```mermaid
erDiagram
    sp_work_tasks ||--o{ sp_work_turns : "턴"
    sp_work_tasks ||..o| sp_work_task_guard : "턴·기장 카운터"
    sp_work_tasks ||..o| sp_work_task_book : "부모 기장"
    sp_work_tasks ||..o| sp_work_task_origin : "출처"
    sp_work_tasks ||..o| sp_work_task_title_original : "원래 제목"
    sp_work_tasks ||..o{ sp_work_direct : "직접 진행 세대"
    sp_work_turns ||..o| sp_work_turn_claim : "점유"
    sp_work_turns ||..o| sp_work_turn_admin : "발송 기록"
    sp_work_turns ||..o| sp_work_turn_origin : "출처"
    sp_work_turns ||..o| sp_work_review_answer_decision : "고른 결정"
    sp_work_tasks {
        TEXT id PK
        TEXT session_id "배정 세션, null이면 미배정"
        TEXT status "planned·running·review·completed·cancelled"
        INTEGER version "상태가 바뀔 때만 오름"
    }
    sp_work_turns {
        INTEGER id PK "DB 전역 증가 = 일어난 순서"
        TEXT task_id FK
        TEXT request "사람의 원문"
        TEXT question
        TEXT choices "JSON"
        TEXT started_at
        TEXT ended_at
    }
    sp_work_task_guard {
        TEXT task_id PK
        INTEGER turn_version
        INTEGER book_version
    }
    sp_work_task_book {
        TEXT task_id PK
        TEXT details "JSON: review·cancellation 등"
    }
    sp_work_task_origin {
        TEXT task_id PK
        TEXT origin "ledger"
    }
    sp_work_task_title_original {
        TEXT task_id PK
        TEXT title
    }
    sp_work_direct {
        TEXT task_id PK
        INTEGER generation PK
        TEXT state "held·released, held는 슬롯에 하나"
    }
    sp_work_turn_claim {
        INTEGER turn_id PK
        TEXT claim_token
    }
    sp_work_turn_admin {
        INTEGER turn_id PK
        TEXT operation_key
        TEXT dispatch_state "intended·dispatched"
        TEXT ticket "수거한 작업자 영수증"
        TEXT worker_ended_at "작업자의 끝 시각"
        TEXT turn_key "작업자에게 쓴 키"
    }
    sp_work_turn_origin {
        INTEGER turn_id PK
        TEXT origin UK "review_answer·app_request·user_request"
        TEXT source_id UK
    }
    sp_work_review_answer_decision {
        INTEGER turn_id PK
        INTEGER choice_turn_id
        TEXT action
    }
```

**완료 판정**

```mermaid
erDiagram
    sp_work_tasks ||..o| sp_work_delivery : "유형과 검증 내역"
    sp_work_tasks ||..o| sp_work_completion_verdict : "마지막 판정"
    sp_work_turns ||..o| sp_work_completion_verdict : "판정한 결과 턴"
    sp_work_completion_verdict {
        TEXT task_id PK
        INTEGER result_turn_id
        TEXT criteria "작업의 지금 완료 기준(인용)"
        TEXT evidence
    }
    sp_work_tasks {
        TEXT id PK
    }
    sp_work_turns {
        INTEGER id PK
    }
```

돌아온 결과는 별도 테이블에 두지 않는다 — 작업자의 final은 턴의 `response`, 부모의 직접 답은 `explanation`, 수락 seq는 `session_seq`, 영수증과 작업자 끝 시각은 발송 기록(`sp_work_turn_admin`)에 있다(AC-N18). 버전 7까지의 「결과 관측」 묶음(`sp_work_observed_turn`·`sp_work_result_check`·`sp_work_check_source`·`sp_work_result_offer`·`sp_work_decided_result`·`sp_work_decided_basis`·`sp_work_completed_result`와 트리거 `sp_work_capture_result_criteria`)은 버전 8에서 지웠다.

어느 작업에도 매이지 않는 테이블은 셋이다 — `sp_work_meta`(스키마 버전), `sp_work_write_replies`(쓰기 멱등성의 쓰기 응답), `sp_work_retired`(은퇴한 작업 id). 모니터의 파드 회수 기록 `sp_work_reclaim_claims`도 작업에 매이지 않지만 회수의 것이라 이 ERD 밖이다.

### 3.2 엔티티 상세

모든 엔티티는 기존이다. 컬럼 타입은 `TEXT`·`INTEGER` 둘이고, JSON도 `TEXT`로 저장한다. 출처는 [코드베이스 문서 — 데이터](../codebase/data.md)와 `data-plane/cmd/agent/session_work*.go`의 DDL이다.

#### sp_work_tasks — 작업 (기존)

사람이 맡긴 일 하나. 합의한 컬럼만 있고, 부모의 부기는 넣지 않는다.
읽고 쓰는 흐름: 2.2 (7~8단계 접수), 2.3 (6~10단계 생성), 2.4 (10~11·17~19단계), 2.5 (1~12단계), 2.8 (3~4·6~7단계), 2.9 (4단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| id | TEXT | PK | 1~128자 `[A-Za-z0-9_-]`. 지운 id는 다시 쓸 수 없다 |
| session_id | TEXT | | 배정된 세션. null이면 미배정 |
| title | TEXT | NOT NULL | 512바이트 이하 |
| description | TEXT | | 8,192바이트 이하 |
| completion_criteria | TEXT | | 완료 기준. 8,192바이트 이하 |
| status | TEXT | NOT NULL | `planned`·`running`·`review`·`completed`·`cancelled`. 옛 행에는 퇴역한 `blocked`가 남을 수 있고 `unknown`으로 읽는다 |
| version | INTEGER | NOT NULL | 상태가 바뀔 때만 오른다. `task_put`·검토 세 호출의 CAS 값 |
| created_at | TEXT | | |
| updated_at | TEXT | | 턴이 추가되면 움직인다. null이면 기록 없음 |

#### sp_work_turns — 턴 (기존)

작업에 일어난 사건 하나. 사람의 요청, 부모의 지시, 세션의 답, 사람에게 쓴 설명이 원문으로 남는다.
읽고 쓰는 흐름: 2.2 (9단계 생성), 2.3 (11~12단계), 2.4 (1~2·13~14단계), 2.5 (4단계 질문·선택지), 2.9 (10단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| id | INTEGER | PK AUTOINCREMENT | DB 전역 증가 — id 순서가 곧 일어난 순서 |
| task_id | TEXT | NOT NULL, FK → sp_work_tasks.id | 색인 `sp_work_turns_task (task_id, id)` |
| session_seq | INTEGER | | 작업자 세션의 접수 seq |
| request | TEXT | | 사람의 원문 |
| instruction | TEXT | | 부모·모니터가 세션에 넘긴 원문 |
| response | TEXT | | 그 세션의 최종 답 원문 (요약이 아님) |
| explanation | TEXT | | 사람에게 쓴 설명 |
| question | TEXT | | 검토 질문 (축자) |
| choices | TEXT | NOT NULL DEFAULT '[]' | JSON. 최대 6개, `{choice_id, label≤80, request_text≤1000, action?}` |
| artifacts | TEXT | NOT NULL DEFAULT '[]' | JSON. 최대 20개 |
| requested_at | TEXT | NOT NULL | |
| started_at | TEXT | | 점유된 시각. 직접 진행 인계가 바꾸지 않는다 |
| ended_at | TEXT | | 있으면 끝난 턴. 끝난 턴의 원문 넷은 고치지 않는다 |

#### sp_work_transition_intent — 전이 의도 (퇴역)

버전 4·5 슬롯에만 있던 테이블. 상태 이동 하나마다 사건 이름과 증거 한 줄을 남기고, 트리거 둘이 이 행 없는 상태 변경을 ABORT했다. 2026-12-12에 AC-N15와 함께 퇴역했고, 버전 6으로 올릴 때 트리거와 함께(행째) 지운다(`session_work.go` `workTransitionFenceDrops`).

#### sp_work_write_replies · sp_work_retired — 쓰기 응답과 은퇴 id (기존, 버전 10에서 `sp_work_receipts`의 이름을 바꿈)

쓰기 도구의 `request_id`별 첫 응답([매니저 작업 DB 쓰기 멱등성](../codebase/manager-work-system/glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)), 그리고 지운 작업 id. 버전 10 전에는 같은 표에 `monitor-pod/<UID>` 키로 파드 회수 기록이 함께 있었고, 버전 10으로 올릴 때 `sp_work_reclaim_claims`로 옮긴다(`splitWorkReceipts`).
읽고 쓰는 흐름: 2.3 (9단계), 모든 쓰기 도구 호출

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_write_replies | id | TEXT | PK | `request_id`. DB 전체에서 유일 |
| | fingerprint | TEXT | NOT NULL | `sha256(도구 이름 + 인자 JSON)` |
| | response | TEXT | NOT NULL | 처음 커밋된 응답 |
| sp_work_retired | id | TEXT | PK | 지운 작업 id. 같은 id로 다시 만들면 conflict |

#### sp_work_task_guard — 턴·기장 카운터 (기존)

작업 version과 별개로 턴 쓰기와 기장 쓰기를 각각 CAS로 지키는 카운터.
읽고 쓰는 흐름: 2.2 (11단계), 2.3 (12단계), 2.4 (1~4·13·15단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| task_id | TEXT | PK | |
| turn_version | INTEGER | NOT NULL | `turn_append`·`turn_patch`·`turn_dispatch`의 `expected_turn_version` |
| book_version | INTEGER | NOT NULL | `task_book_put`의 `expected_book_version` |

#### sp_work_turn_claim · sp_work_turn_admin — 점유와 발송 기록 (기존)

누가 그 턴을 잡았고, 바깥에 무엇을 보냈는지. 어떤 읽기 보기에도 나가지 않는다.
읽고 쓰는 흐름: 2.4 (2·4·6·9·16단계), 2.7 (4단계 토큰 재발급)

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_turn_claim | turn_id | INTEGER | PK | |
| | claim_token | TEXT | NOT NULL | 직접 진행 인계 때 재발급되어 옛 토큰을 무효로 만든다 |
| | claimed_at | TEXT | NOT NULL | |
| sp_work_turn_admin | turn_id | INTEGER | PK | |
| | operation_key | TEXT | NOT NULL | 바깥이 중복을 거르는 키 |
| | operation_target | TEXT | NOT NULL | 같은 키의 대상은 바꿀 수 없다 |
| | dispatch_state | TEXT | NOT NULL | `intended` → `dispatched` (되돌릴 수 없음). 수거가 영수증을 적으면 `dispatched`로 정한다 |
| | dispatched_at | TEXT | NOT NULL | |
| | ticket | TEXT | UK(operation_target, ticket) WHERE ticket NOT NULL | 수거한 작업자 영수증(버전 8). 다른 키로 다시 보내면 비운다. 있으면 `not_accepted` 재발송이 거절된다 |
| | worker_ended_at | TEXT | | 작업자의 끝 시각(버전 8). 열린 결과 턴을 레인 없이 닫는 근거 |
| | turn_key | TEXT | | `turn_send`가 작업자에게 쓴 키. 보내기 전에 적고, 다른 발송 키로 다시 보내면 비운다. 버전을 올리지 않고 열을 더했다 |

#### sp_work_turn_origin — 턴의 출처 (기존)

그 턴이 어디서 왔는지. 행이 없으면 세션이 쓴 턴이다.
읽고 쓰는 흐름: 2.2 (9단계), 2.5 (8단계 제출 확인), 2.9 (10단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| turn_id | INTEGER | PK | |
| origin | TEXT | NOT NULL, UK(origin, source_id) | `review_answer`(검토 답변)·`app_request`(버전 7 전 같은 경로가 저장한 말, 고쳐 쓰지 않음)·`user_request`(옛 원장 요청) |
| source_id | TEXT | NOT NULL, UK(origin, source_id) | 호출자가 준 요청 id. 재시도가 두 번째 턴이 되지 않게 한다 |
| author | TEXT | NOT NULL | 기장일 뿐 권한을 주지 않는다 |

#### sp_work_review_answer_decision — 고른 결정 (기존, 버전 7에서 `sp_work_request_decision`의 이름을 바꿈)

사람이 고른 선택지가 뜻하는 결정. `action`이 선언된 선택지를 골랐을 때만 생긴다.
읽고 쓰는 흐름: 2.2 (10단계), 2.8 (1·3단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| turn_id | INTEGER | PK | 제출로 생긴 요청 턴 |
| choice_turn_id | INTEGER | NOT NULL | 선택지를 내놓은 턴 |
| choice_index | INTEGER | NOT NULL | |
| action | TEXT | NOT NULL | `accept`·`reject`·`cancel` (옛 `correct` 행은 이력) |
| target | TEXT | | |
| recorded_at | TEXT | NOT NULL | |

#### sp_work_task_book · sp_work_task_origin · sp_work_task_title_original — 부모 기장 (기존)

합의한 작업에 없는 부모의 부기. 기장 쓰기는 작업 `version`을 움직이지 않는다.
읽고 쓰는 흐름: 2.4 (17~18단계 완료 판정), 2.5 (4·10단계 검토와 이력), 2.8 (2·6~8단계), 2.9 (6단계 `migrated`)

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_task_book | task_id | TEXT | PK | |
| | stage | TEXT | NOT NULL | |
| | owner | TEXT | NOT NULL | |
| | sessions | TEXT | NOT NULL | JSON. 세션 관계 64개까지 |
| | details | TEXT | NOT NULL | JSON, 64KiB까지. 코드가 읽는 키: `review`·`review_history`·`cancelled`·`cancellation`·`criteria_met`·`remaining` 등 |
| sp_work_task_origin | task_id | TEXT | PK | |
| | origin | TEXT | NOT NULL | `ledger` — 옛 원장에서 온 작업 |
| sp_work_task_title_original | task_id | TEXT | PK | |
| | title | TEXT | NOT NULL | 백필이 접두를 떼기 전 제목. 처음 기록이 이긴다 |
| | recorded_at | TEXT | NOT NULL | |

#### sp_work_delivery — 유형과 항목별 확인 (버전 14)

task_id별로 plan과 original_request를 보존한다. assessment와 task_version, turn_version, book_version은 함께 기록한다. 기존 완료 행이나 승인·연결을 변환하지 않는다. 구 이미지가 항목 검사를 건너뛰지 못하도록 스키마 게이트에서 버전 14를 모르는 이미지의 접근을 차단한다.

#### sp_work_completion_verdict — 완료 판정 (버전 8에서 `sp_work_completion_check`로 생기고, 버전 9에서 이름을 바꿈)

모니터가 수거된 결과 하나를 작업의 완료 기준에 비춰 만족한다고 판정한 마지막 기록. 작업마다 한 행이고, 새 판정이 덮어쓴다. 완료로 들어가는 쓰기가 이 행을 요구한다(AC-N19).
읽고 쓰는 흐름: 2.4 (17~20단계), 2.5 (11~13단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| task_id | TEXT | PK | |
| result_turn_id | INTEGER | NOT NULL | 수거되고 닫힌 결과 턴 |
| criteria | TEXT | NOT NULL | 쓸 때 작업의 `completion_criteria`와 글자 그대로 같아야 한다 |
| evidence | TEXT | NOT NULL | 판정 근거 |

남은 일이 생겨 기장이 `criteria_met`·빈 `remaining`을 잃으면 지워지고, 판정한 턴이 다시 열리거나 반납되면 함께 지워진다. 버전 7 이하 슬롯은 옛 `sp_work_result_check`에서 증거가 있는 마지막 판정을 옮겨 온다.

#### sp_work_session_cleanup — 세션 정리 (2026-12-25)

끝난 작업의 세션 하나를 어떻게 하기로 했는지. 작업과 세션의 쌍마다 한 행이고, 누가 손댄 쌍에만 행이 있다 — 끝난 작업의 세션인데 행이 없으면 대기다.
읽고 쓰는 흐름: `session_cleanup_list`·`session_cleanup_delete`·`session_cleanup_retain`(AC-N24)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| task_id · session_id | TEXT | PK | |
| state | TEXT | NOT NULL | `pending`·`retained`·`done` |
| reason · recheck_when | TEXT | NOT NULL | 유지하는 이유와, 무엇이 되면 지울 수 있는지 |
| recheck_at | TEXT | | 유지한 세션이 목록에 돌아오는 때 |
| evidence | TEXT | NOT NULL | 지우기 전에 말한 보존 근거 |
| failed_attempts · last_error | INTEGER · TEXT | NOT NULL | 연속으로 지우지 못한 횟수와 마지막 이유 |
| delete_issued_at · deleted_at | TEXT | | 삭제를 요청한 때와, 목록에서 사라진 것을 확인한 때 |
| updated_at | TEXT | NOT NULL | |

#### sp_work_parent_check — 부모 확인 요청 (2026-12-28)

모니터가 부모 채팅에 물은 것, 돌아온 근거, 모니터의 판단. 요청마다 한 행이고, 작업마다 끝나지 않은 행은 하나다(부분 유니크 색인).
읽고 쓰는 흐름: `parent_check_request`(모니터) → `parent_check_answer`(부모) → `parent_check_apply`(모니터), 거두기 `parent_check_withdraw`(AC-N26)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| id | INTEGER | PK, AUTOINCREMENT | 요청 번호 |
| task_id · turn_id | TEXT · INTEGER | NOT NULL | 작업과 물음이 나온 턴 |
| items · context | TEXT | NOT NULL | 확인할 항목과 필요한 근거(JSON), 배경 |
| basis | TEXT | NOT NULL | 물을 때의 설명·완료 기준·유형별 검증 계획·사람의 마지막 말의 지문. 달라지면 요청을 거둔다 |
| state | TEXT | NOT NULL | `requested`·`answered`·`applied`·`withdrawn` |
| results | TEXT | NOT NULL | 항목별 결과와 근거·한계·재개 조건(JSON) |
| conclusion · next_action · reason | TEXT | NOT NULL | 모니터의 판단과 다음 행동, 거둔 이유 |
| requested_at · answered_at · closed_at | TEXT | | |
| notify_lane · notify_attempt · notify_receipt | TEXT · INTEGER · TEXT | NOT NULL | 지금 알리는 레인, 전달 키가 되는 시도 번호, 레인이 준 접수 번호 |
| notify_ignored · notify_after | INTEGER | NOT NULL | 움직이지 않고 끝난 턴 수와 다시 알릴 때 |

#### sp_work_direct — 직접 진행 (기존)

작업마다 누가 언제부터 언제까지 쥐었고 왜 놓았는지를 세대별로 담는다.
읽고 쓰는 흐름: 2.7 (3·7·13·16단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| task_id | TEXT | PK | |
| generation | INTEGER | PK | 다음 지목이 올린다. 재시작 재지목은 올리지 않는다 |
| selection_id | TEXT | NOT NULL | 사람의 선택 하나 |
| holder_lane · holder_incarnation | TEXT | NOT NULL | 지금 실제로 쥔 레인 |
| basis | TEXT | NOT NULL | 지목 근거 |
| version | INTEGER | NOT NULL | 반납 CAS 값 |
| state | TEXT | NOT NULL | `held`·`released`. 부분 유니크 색인 `sp_work_direct_one_held (state) WHERE state='held'` |
| opened_at | TEXT | NOT NULL | |
| released_at · release_reason · release_next_action | TEXT | | 반납 기록 |

#### sp_work_meta — 스키마 버전 (기존)

행 하나, 컬럼 `version INTEGER NOT NULL`. 모든 호출이 같은 트랜잭션에서 먼저 확인한다(스키마 게이트).
읽고 쓰는 흐름: 모든 흐름의 첫 단계

### 3.3 관계와 데이터 규칙

- **DB는 세션이 아니라 슬롯의 것이다.** 채팅 세션을 지우고 다시 만들어도 같은 슬롯에 앉으면 같은 DB를 이어 쓴다. DB는 세션 아카이브 밖에 있다.
- **외래 키는 하나뿐이다** — 턴 → 작업. 나머지 부기는 id를 값으로만 들고, 함께 지우는 일은 `task_delete` 코드가 맡는다.
- **삭제는 작업 행·턴·완료 판정·턴 카운터만 지운다.** 기장·턴 옆 부기(점유·발송·출처·결정)·직접 진행 이력·쓰기 응답은 남는다. 남은 부기는 지워진 턴 id를 가리키지만, 턴 id는 다시 쓰이지 않으므로 충돌하지 않는다. 작업 id는 `sp_work_retired`로 영구 은퇴한다.
- **CAS 카운터는 셋이다.** 작업 `version`(상태·`task_put`·검토 세 호출), `turn_version`(턴 쓰기), `book_version`(기장 쓰기). 턴과 기장 쓰기가 작업 version을 올리지 않아, 일상 부기가 앱에 보이는 선택지를 무효로 만들지 않는다.
- **상태는 쓰는 쪽이 쓴 값이다.** 2026-12-12에 전이 펜스(`sp_work_transition_intent`, 트리거 `sp_work_tasks_insert_is_planned`·`sp_work_tasks_status_needs_an_event`)를 걷어냈다. 남은 제약은 version CAS와 검토 울타리(`review`를 떠나는 길은 요청 접수, 열린 검토 기록은 버려지지 않음), 그리고 완료로 들어가는 길의 완료 판정(AC-N19)이다. 표시된 상태를 그대로 다시 쓰는 갱신은 디스크의 옛 바이트를 지킨다.
- **검토 중인 작업은 트리거로도 보호된다.** `sp_work_review_refuses_turn`은 검토 중 작업에 턴 추가를 막고, `sp_work_review_preserves_offer`는 사람이 제출하기 전 열린 질문·선택지 변경을 막는다.
- **돌아온 결과는 플랫폼만 쓴다.** 턴의 `response`, 배정 턴의 `session_seq`·`ended_at`, 요청을 닫는 `ended_at`은 `turn_collect`(모니터 레인 배정은 `lane_answer`)가 에이전트에게서 읽은 값으로 쓴다. 일반 턴 쓰기는 이 칸을 쓰지 못한다(AC-N18).
- **완료 기준은 복사하지 않는다.** 판정은 작업에 지금 적힌 기준을 인용한다. 버전 7까지 결과 관측 행이 생길 때 기준을 복사하던 트리거는 없어졌다.
- **쥔 직접 진행은 슬롯에 많아야 하나다** — 부분 유니크 색인이 보장한다. 반납해도 행은 남는다.
- **밖으로 나가는 개체는 작업과 턴 둘뿐이다.** claim 토큰·operation key·발송 상태·부모 기장은 어떤 읽기 경로에도 나가지 않는다. 기장에는 녹취·자격 증명·로그인 코드를 넣지 않는다.
- **쓰기 응답과 은퇴 id에는 TTL이 없다.** 지우는 코드가 없고 슬롯의 저장 예산을 함께 쓴다.
- **스키마 버전.** 새 슬롯은 9로 만든다. 2는 전환 기록 테이블을 지우고 3으로, 3·4·5는 전이 펜스를 지우고, 6은 검토 답변 이름으로 바꾸고, 7 이하는 결과 관측 묶음을 발송 기록·턴·완료 판정으로 옮기고 지운 뒤 9로 한 번 올린다. 8은 `sp_work_completion_check`를 행째 `sp_work_completion_verdict`로 바꿔 9가 된다(둘 다 있으면 거절). 옛 원장(`sp_ledger_*`)이 하나라도 남은 슬롯과 모르는 버전은 거절한다. `sp_work_direct`는 버전을 올리지 않고 `CREATE TABLE IF NOT EXISTS`로 덧붙였다.
- **범위 밖.** 모니터 회차 테이블(`sp_work_round*`)은 [모니터 회차](../monitor-task-round.md)의 것이라 이 ERD에 넣지 않았다. 파드 회수 기록(`sp_work_reclaim_claims`)도 같은 이유로 넣지 않았다. 레인 인계 기억(`lane_ask`의 `request_id` → 접수 번호)과 레인의 최근 활동은 메모리에만 있어 DB 엔티티가 아니다.

---

## 4. 열린 질문

| 질문 | 영향 범위 | PRD 보완 필요 | 상태 |
|---|---|---|---|
| Q1. PRD 본문의 일부가 은퇴한 원장 경로를 설명한다. AC-N7 1~5번(`sp_ledger_user_requests`, `ledger_requests_claim`·`dispatch`·`ack`, `/session-db/ledger/requests`), AC-N8 5~7번(`sp_ledger_task_events`, `ledger_events_list`, `/ledger/events`), AC-N9 3·4·6·7번(`work_migrate`, `sp_work_migration`, `sp_work_*_legacy`)은 스키마 버전 3에서 테이블과 도구가 모두 제거됐다. 지금 같은 일은 턴과 출처(`app_request`), 턴 부기, `turn_dispatch`가 한다. 은퇴 사실은 [매니저 작업 체계 계약](../manager-work-system-contract.md)과 코드에만 있고 PRD에는 없다(AC-N10 본문도 없다). | AC-N7·N8·N9, 2.2·2.3·2.4, 턴 부기 엔티티 | 예 | 닫힘 — 2026-12-10 PRD 의 AC-N7·N8·N9 에 보완 단락 |
| Q2. 작업 이력을 사람이 읽는 길이 바뀌었다. AC-N8은 작업별 이력 줄(`task_created`·`request_stored` 등)을 약속했지만 지금은 턴 목록과 출처가 그 역할을 하고, 상태 이동 이력은 남지 않는다(전이 의도 테이블은 AC-N15와 함께 2026-12-12 퇴역). | AC-N8, AC-N15 | 반영함 | 닫힘 — 2026-12-12 상태 이동 이력을 남기지 않기로 함(AC-N15 퇴역) |
| Q3. 세션 밖 작업 경로 넷(`/work/tasks`·`turns`·`requests`·`monitor`)이 `control-plane/api/openapi.yaml`에 없다. 지금 모양의 정본은 `control-plane/internal/session/work.go`·`work_monitor.go` 타입이다. | 2.2·2.6·2.9 | 아니오 | 열림 |
| Q4. AC-N13 9번은 `task_review_open`이 `completed`를 포함한 **어떤 출발 상태도** 받는다고 하지만, AC-N15 3번과 현재 코드는 `running`(그리고 같은 미적용 사안의 `planned`, 제출된 `correct` 결정 위의 `completed`)으로 좁혔다. 두 AC 중 어느 쪽이 현재 계약인지 PRD에 적어야 한다. | AC-N13·N15, 2.5 | 예 | 닫힘 — 2026-12-10 AC-N13 9번에 보완(AC-N15 가 대체) |
| Q5. 쓰기 응답·은퇴 id·남은 부기에 TTL과 정리 코드가 없어 슬롯 저장 예산을 계속 쓴다. 보존 기간과 정리 주체를 정해야 한다. | `sp_work_write_replies`, `sp_work_retired`, 턴 부기 | 아니오 | 열림 |
| Q6. 테스트 문서 [`test/manager-work-system.md`](../test/manager-work-system.md)의 시나리오 6~8이 퇴역한 경로(`/ledger/tasks/.../requests`, `ledger_choices_put`, `work_migrate`)로 적혀 있다. 지금 경로로 다시 쓰거나 퇴역을 표시해야 하고, 시나리오 ↔ e2e 1:1 매핑(`scripts/e2e/check-scenario-mapping.sh`)도 함께 맞춰야 한다. | 테스트 시나리오 6~8 | 아니오 (테스트 문서 보완) | 열림 |

## 변경 이력

| 버전 | 날짜 | 내용 |
|---|---|---|
| v0.26 | 2026-12-31 | 사용자 요청 반영(AC-N27) — 모니터가 맡은 작업의 작업자 턴이 끝나면 결과 기록 루프가 모니터 레인에 알린다. 테이블·스키마 변경 없음 |
| v0.25 | 2026-12-31 | 사용자 요청 반영(AC-N26) — 모니터가 부모 채팅만 아는 사실을 직접 묻고 답을 한 번 반영한다. 표 `sp_work_parent_check` 과 도구 `parent_check_*` 다섯, 스키마 버전은 그대로 |
| v0.24 | 2026-12-31 | 사용자 결정 반영(AC-N25) — 매니저가 PR·커밋 상태를 GitHub 에서 직접 읽는 도구 `github_pull_request_get`·`github_commit_get`. 테이블·스키마 변경 없음 |
| v0.23 | 2026-12-25 | 사용자 결정 반영(AC-N24) — 끝난 작업의 세션 정리를 작업 상태와 따로 둔다. 표 `sp_work_session_cleanup` 과 도구 `session_cleanup_list`·`session_cleanup_delete`·`session_cleanup_retain`, 스키마 버전은 그대로 |
| v0.22 | 2026-12-25 | 사용자 요청 반영(AC-N18 16~18번) — 묶지 않은 부모 답을 상태에 남겨 `reply_ticket` 으로 수거하고, 뒤 턴이 이어받은 요청은 `carried_by_turn_id` 로 닫는다(`handed_over`) |
| v0.21 | 2026-12-23 | 사용자 결정 반영(AC-N18 15번) — `turn_send` 가 닿지 못했고 작업자에게도 기록이 없는 턴을 보내지 않고 닫는다(`undelivered`) |
| v0.1 | 2026-12-10 | 초안 작성 — PRD AC-N7~N17 기준, 스키마 버전 5 코드 기준 |
| v0.2 | 2026-12-10 | PRD 보완 반영 — Q1·Q4 닫힘, Q2 를 노출 여부 결정으로 좁힘, Q6(테스트 시나리오 6~8 퇴역 경로) 추가 |
| v0.4 | 2026-12-12 | AC-N15 퇴역 반영 — 사건 표·전이 의도·전이 트리거 제거, 상태 쓰기는 version CAS와 검토 울타리만, 스키마 버전 6, Q2 닫힘 |
| v0.5 | 2026-12-12 | 사용자 결정 반영 — 사람의 쓰기를 「검토 답변」이라 부르고 `review` 작업만 받는다(`not_in_review`). 경로 `.../review-answers`(옛 `.../requests` 호환), 출처 `review_answer`, 테이블 `sp_work_review_answer_decision`·`sp_work_review_answer_wake`, 스키마 버전 7 |
| v0.6 | 2026-12-12 | 사용자 결정 반영 — 기술적 대기(`details.technical_wait`) 퇴역. 옛 `blocked` 행은 언제나 `review`, CI 대기의 재시도는 모니터 판단 |
| v0.7 | 2026-12-12 | 사용자 결정 반영 — `blocked` 별칭 퇴역. 입력은 거절, 저장된 옛 행은 `unknown` |
| v0.8 | 2026-12-12 | 사용자 결정 반영(AC-N18) — 결과 관측을 걷고 수거로. 돌아온 결과는 `turn_collect`(모니터 레인 배정은 `lane_answer`)가 턴에 쓰고, 영수증·작업자 끝 시각은 발송 기록에, 완료 확인은 `sp_work_completion_check`에. 관측 묶음 일곱 테이블과 기준 복사 트리거 제거, 외래 키 하나, 스키마 버전 8 |
| v0.9 | 2026-12-12 | 사용자 결정 반영(AC-N19) — 「완료 확인」을 「완료 판정」으로 부르고 완료의 조건으로 되살림. `task_put(completed)`·`task_review_complete` 가 판정을 요구하고, 검토 완료는 `accepted` 를 요구하지 않으며 사람의 선택을 읽지 않는다. 표 이름 `sp_work_completion_verdict`, 스키마 버전 9 |
| v0.20 | 2026-12-17 | 사용자 결정 반영 — 모니터 행 퇴역. 표 `sp_work_monitor`와 도구 `monitor_get`·`monitor_list`·`monitor_put`·`monitor_delete`가 없어지고(스키마 버전 13, 열릴 때 지운다), 그 행을 조건으로 삼던 `monitor_round_intent`도 함께 없어졌다. 예약의 유무·주기는 스케줄러가, 할 일은 작업·턴이 답한다. 옛 이미지가 남긴 예약(`sp_work_round_effect`·`_permit`)은 `monitor_round_inspect`로 읽고, 다시 보내려면 받는 쪽의 거절 증거가 필요하다 |
| v0.19 | 2026-12-17 | PRD 를 사람이 겪는 장면으로 다시 쓴 것 반영 — AC 이름 교체, 구조를 고른 이유를 1.1 로 옮김. 직접 진행에 작업자 이벤트와 보조 예약(AC-N22)·범위와 멈춤선(AC-N23)을 더하고, 옮겨 가는 호출을 지금 코드에 맞춤 |
| v0.18 | 2026-12-17 | 사용자 결정 반영(AC-N18 11~14번) — 배정은 `turn_send` 하나로 보내고, 결과는 플랫폼이 턴의 키로 물어 적는다. 답 없이 끝난 턴(`failed`)과 작업자가 잃은 턴(`lost`)도 닫힌다. 발송 기록에 `turn_key` |
| v0.17 | 2026-12-15 | PRD 정리 반영 — PRD 는 AC 마다 설명·달성 가치·구체화 대상만 적고, 완료 조건(번호 항목)과 검증 방법은 [테스트 문서](../test/manager-work-system.md) 「AC 별 완료 조건」으로, 옛 본문·보완 단락·AC-N15 는 [PRD 이력](../prd/history/manager-work-system.md)으로 옮겼다. 1장 표의 「보완 단락」 참조와 AC-N9·N13 제목을 고쳤다. 설계 내용 변화 없음 |
| v0.16 | 2026-12-15 | 정정 — 물리 삭제 범위를 `sp_work_round_item`과 그 전용 색인으로 좁히고 헤더 `sp_work_round`의 스키마·행·값을 보존한다(apply가 삭제 전후로 단언). 운영자가 실제로 부르는 단일 슬롯 경로를 사이드카 루프백에 추가했다 — `POST .../maintenance/round-item/backup`(run id 즉시 반환, 사본은 사이드카 안에서 계속), `GET .../runs/<id>`, `POST .../apply`. MCP 도구가 아니고 시작·배포는 DROP을 부르지 않는다. apply 직전 같은 트랜잭션에서 사본·스키마 버전·명단 행 수(옛 writer 재진입 감지)·헤더를 재검증하고 어긋나면 정지. 스키마 버전 11 유지 |
| v0.15 | 2026-12-14 | 사용자 결정 반영 — 회차 명단 퇴역. 도구 `monitor_round_prepare`·`monitor_round_next`가 없어지고, 회차는 `task_list`(status=planned, 이어서 running)와 각 작업의 `turn_list`(open=true)를 각자의 커서로 순회한다. `monitor_round_inspect`는 예약 원장(`reserved`·`uncollected`·`reservations`)을 세대 구분 없이 읽고, `monitor_round_intent`는 명단 대신 살아 있는 작업·턴과 현재 상태를 본다. `sp_work_round_item`·`sp_work_round`과 전용 색인은 만들지도 읽지도 쓰지도 않으며(운영 스키마 21표·4색인), 남은 슬롯의 행은 보존하고 제거는 검증된 일관 백업을 요구하는 호출처 없는 2단계다. 끊긴 순회는 첫 페이지부터. 함께 퇴역: 명단의 「시작 안 한 검토 답변 턴 먼저」 우선순위 — 백스톱 순서는 작업 id·턴 id 순이고 빠른 길은 답변 통지다. 스키마 버전 11 유지 |
| v0.14 | 2026-12-14 | 사용자 결정 반영 — 정규 회차는 진행 중·예정 작업만 읽는다. `roundSource` 에 `t.status IN ('planned','running')` 를 더해 `review`·`completed`·`cancelled`·`unknown` 작업은 열린 요청이 남아 있어도 등록 항목조차 만들지 않는다. dry_run·실제 준비가 같은 상수를 쓰므로 집계·지문·페이지·조회가 한 집합을 본다. 스냅샷된 회차의 항목과 기존 영수증·중복 방지·발송 전 fence 는 그대로고, 사람의 목록·통계·개별 요청 읽기도 그대로다. 검토 답변은 저장되는 트랜잭션에서 작업을 `planned` 로 받으므로 다음 정규 회차가 계속 찾는다 |
| v0.13 | 2026-12-14 | 사용자 결정 반영 — 회차의 항목별 정산 제거. 도구 `monitor_round_settle`, `sp_work_round_item`의 `settlement`·`settled`(새 슬롯 한정)와 부분 색인 셋, `prepare`/`inspect`의 `pending`·`unknown` 집계, 이전 회차 미정산 우선순위, 작업 보기의 `monitor_observation`이 함께 없어졌다. `monitor_round_next`는 `after_id`·`after_turn_id`/`next_cursor`로 페이지를 읽고, 끊긴 순회는 첫 페이지부터 다시 읽는다. 스키마 버전 11 유지, 기존 슬롯의 칸·값은 보존 |
| v0.12 | 2026-12-13 | 사용자 결정 반영 — 답변 통지 행 `sp_work_review_answer_notice` 제거. 통지는 커밋 뒤 한 번, 기록·재시도 없음. 응답의 `notice`·모니터 읽기의 `queue` 제거, 정기 회차가 시작 안 한 검토 답변 턴을 먼저. 스키마 버전 11 유지 |
| v0.11 | 2026-12-13 | 용어 결정 반영 — 「깨우기」를 「검토 답변 통지」로. 표 `sp_work_review_answer_wake` → `sp_work_review_answer_notice`(스키마 버전 11), 검토 답변 저장 응답의 `relay` → `notice`, 모니터 보기의 `queue.handovers` → `queue.notices`, 전달 이름 `wake-<턴>` → `notice-<턴>` |
| v0.10 | 2026-12-13 | 용어 결정 반영 — 「멱등 영수증」을 「매니저 작업 DB 쓰기 멱등성」(줄여서 쓰기 멱등성)으로. 표 `sp_work_receipts` → `sp_work_write_replies`, 같은 표에 섞여 있던 파드 회수 기록은 `sp_work_reclaim_claims`로 분리, 스키마 버전 10 |
| v0.3 | 2026-12-11 | 사용자 결정 반영 — 사람에게 묻는 것은 검토뿐(일반 턴 쓰기는 질문·선택지를 비우기만), 끝난 작업은 검토를 열지 않고 요청도 받지 않는다(`task_closed`), `correct` 사건·결정 제거, `cancel` 은 `planned`·`running` 에서만 |
