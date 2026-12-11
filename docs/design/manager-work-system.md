# 설계: 매니저 작업 체계 (manager work system)

| 항목 | 내용 |
|---|---|
| 상태 | 초안 (v0.3) |
| 작성자 | Claude |
| 최종 수정 | 2026-12-11 |
| 기준 PRD | [prd/manager-work-system.md](../prd/manager-work-system.md) (AC-N7~N17) |

## 한눈에 보기

매니저 작업 체계는 `codex-manager` 슬롯의 매니저 작업 DB(SQLite) 안에 사람이 맡긴 일을 **작업(task)과 턴(turn)** 으로 남기고, 그 상태를 **사건(event)** 으로만 움직이는 체계다. 흐름은 셋이 맞물린다. 부모 레인이 사람의 말을 모니터 레인에 넘기고, 모니터 레인이 작업을 등록·배정·수거·완료하며, 사람은 앱에서 요청을 제출해 검토 중인 작업을 다시 움직인다. 데이터는 합의한 두 테이블(`sp_work_tasks`·`sp_work_turns`)이 중심이고, 그 옆에 전이 의도·멱등 영수증·턴 부기·부모 기장·결과 관측·직접 진행·깨우기 의도가 **같은 트랜잭션**으로 붙는다. 이 문서는 현재 코드(스키마 버전 5) 기준이고, 새로 만들 테이블은 없다.

---

## 1. 기준 PRD

매니저 작업 체계 PRD는 대화가 아니라 슬롯의 기록에 일과 진행을 남겨 동결·복원·재시작을 건너 이어지게 하고(V3 장기 세션), 누가 무엇을 쓸 권리가 있는지를 플랫폼이 강제하게 한다(V1 세션 격리).

**적용 제약**: 해당 없음 — PRD에 적용 제약 절이 없고, 레포에 제약 문서가 없다.

| AC | 이름 | 다루는 흐름 |
|---|---|---|
| AC-N7 | 사용자 요청 — 앱이 원장에 남기고, 부모가 접수해 처리한다 | 2.2 (6번). 1~5번은 퇴역 — PRD 보완 단락 |
| AC-N8 | 보낼 선택지는 세션이 쓰고, 작업에는 이력이 남는다 | 2.2 (낡은 선택 거절), 2.5 (선택지 게시). 1·2·5~7번은 퇴역 — PRD 보완 단락, 4장 Q2 |
| AC-N9 | 작업 기록 — 합의한 `task`·`turn` 두 레코드로 옮긴다 | 2.3, 2.4, 2.9. 3·5~7번은 이관이 끝나 퇴역 — PRD 보완 단락 |
| AC-N11 | 매니저 파드의 두 레인 — 사람과 말하는 부모, 작업을 움직이는 모니터 | 2.3 |
| AC-N12 | 취소 — 끝난 작업의 둘째 이름이고, 근거는 구조화된 것만 쓴다 | 2.8 |
| AC-N13 | 사람이 판단하는 상태는 `review` 하나다 | 2.5, 2.9 |
| AC-N14 | 사람이 답하면 그 작업의 모니터 레인이 그 자리에서 안다 | 2.2, 2.6 |
| AC-N15 | 상태를 쓰는 것은 사건이다 — 서버가 결정하는 전이와 payload 검증 | 2.3, 2.4, 2.5, 2.8 |
| AC-N16 | 분리된 모니터가 지금 무엇을 하고 있는지, 세션 밖에서 읽힌다 | 2.6 |
| AC-N17 | 사람이 지목한 한 작업은 부모 레인이 직접 쓴다 | 2.7 |

---

## 2. 시퀀스 다이어그램

### 2.1 참여자

| 참여자 | 역할 |
|---|---|
| 사람(앱) | 레포 밖 채팅 앱의 작업 패널. 작업을 읽고, 선택지를 골라 초안을 채우고, 요청을 제출한다 |
| control plane | `/api/v1/sessions/{id}/work/...` 진입점. 테넌트 범위를 확인하고 파드로 중계한다. 세션을 깨우지 않는다 |
| 에이전트 | 매니저 파드의 워크로드 에이전트. 파드 네트워크에 열린 유일한 컨테이너이고, 두 레인을 경로 접두(`/monitor`)로 나눈다 |
| 사이드카 | 같은 파드의 `k3s-mcp-proxy` 컨테이너. 매니저 작업 DB를 여는 유일한 프로세스이고, db MCP·작업 보기·요청 저장·깨우기를 맡는다 |
| 매니저 작업 DB | 슬롯 PVC의 `manager-work.db`(SQLite). 도구 호출 하나가 트랜잭션 하나다 |
| 부모 레인 | 사람과 대화하는 레인. 기록은 읽기만 하고, 직접 진행 중인 작업 하나만 쓴다 |
| 모니터 레인 | 작업을 움직이는 레인. 기록 쓰기의 기본 주인이다 |
| 작업자 세션 | 모니터가 지시를 보내는 다른 세션(codex-task 등). 이 DB를 받지 않는다 |

### 2.2 사람의 요청 제출과 접수

> 다루는 범위: AC-N7 6번 · AC-N8 3번 · AC-N13 12번 · AC-N14 1~4·6번 · AC-N15 5번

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
    U->>CP: POST .../work/tasks/{taskID}/requests {id, text, author, choice_turn_id?}
    CP->>AG: POST /work/requests (테넌트 확인, 세션을 깨우지 않음)
    AG->>SC: POST /manager-work-db/work/requests (루프백)
    rect rgb(238, 242, 248)
    Note over SC,DB: 한 트랜잭션
    SC->>DB: 스키마 게이트, 같은 id 영수증 조회
    SC->>DB: 작업의 표시 상태 판정 (저장 전)
    alt 끝난 작업이거나 choice_turn_id가 지금 검토가 내놓은 선택지가 아님
        SC-->>AG: 409 task_closed 또는 stale_choice (롤백, 턴 없음)
    else 저장 가능
        opt 표시 상태가 review
            SC->>DB: 전이 의도 INSERT (receive_request, review→planned)
            SC->>DB: 작업 status=planned, version+1
        end
        SC->>DB: 턴 INSERT (request, requested_at) + 출처 INSERT (app_request, id, author)
        opt 고른 선택지에 action이 있음
            SC->>DB: 결정 INSERT (sp_work_request_decision)
        end
        SC->>DB: turn_version+1
        opt 레인 짝이 있고 판단을 기다리던 작업
            SC->>DB: 깨우기 의도 INSERT (pending)
        end
        SC->>DB: COMMIT
    end
    end
    opt 깨우기 의도가 있음
        SC->>AG: POST 127.0.0.1/monitor/write (task_id, turn_id, 시도 횟수)
        AG->>M: 모니터 큐에 프롬프트
        AG-->>SC: 접수 번호
    end
    SC-->>AG: 201 {turn, replayed: false, relay?}
    AG-->>CP: 201
    CP-->>U: 201 — 저장됨 / 모니터가 받음 / 아직 전달 못 함
```

**단계 설명**

1~3. 작업 id는 경로에만 있어 본문으로 다른 작업을 겨눌 수 없다. `author`는 인증 경계에서 호출자가 얻은 값이고 권한을 주지 않는다. 저장은 접근으로 세지 않고 스냅샷을 복원하지 않으며 턴을 시작하지 않는다.
5. 알릴지와 접수할지는 저장 **전의** 표시 상태로 정한다. 옛 이미지가 남긴 `blocked` 행도 읽기 경로(`workStatusAsShown`)가 답하는 값을 따른다.
6. 선택지를 실은 요청은 그 문장이 **지금** 검토가 내놓은 선택지와 정확히 맞을 때만 저장된다. 자유 입력은 이 검사를 받지 않는다.
7~8. 상태 이동은 전이 의도 행이 먼저 있어야 트리거를 통과한다. 사람이 일으킬 수 있는 사건은 `receive_request` 하나다.
9. 턴과 출처가 함께 쓰이고, 출처의 유니크 키 `(origin, source_id)`가 재시도를 두 번째 턴으로 만들지 않는다.
10. 결정 행은 `action`이 선언된 선택지를 골랐을 때만 생긴다.
12. 깨우기 의도는 턴과 같은 커밋에 있으므로 "아무도 모르는 요청"이 남지 않는다.
14~16. 루프백 홉은 트랜잭션 **밖**이다. 레인이 한가하면 바로 턴이 시작되고, 바쁘면 그 레인의 큐에서 기다린다. 전달문에는 사람의 말이 없고 두 id만 있다.
17~19. 응답의 `relay`는 `accepted`·`pending`(시도 횟수 포함) 중 하나이고, 알릴 일이 없었으면 아예 없다. 어느 것도 "처리됐다"는 뜻이 아니다.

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
    SC->>DB: 전이 의도 INSERT (create, →planned)
    SC->>DB: 작업 INSERT (트리거: planned이고 의도가 있어야 함)
    SC->>DB: 영수증 INSERT (request_id, 지문, 응답)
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
2~5. 접수 번호는 레인이 큐에 넣는 잠금 안에서 발급한다. 큐에 들어가지 못한 요청에는 번호가 없다. 같은 `request_id`·같은 원문의 재전송은 처음 번호를 돌려주고 프롬프트를 다시 올리지 않는다. 이 기억은 사이드카 메모리(최대 256개)에만 있다.
6~10. 새 작업은 `create` 사건으로 `planned`에서만 태어난다. 쓰기 도구는 `request_id`와 `expected_version`을 받고, 같은 id·같은 인자면 처음 커밋된 답을 돌려준다.
11~12. 턴 쓰기는 작업 `version`을 올리지 않고 `turn_version`과 `updated_at`만 움직인다. 앱이 보는 선택지가 작업 version에 묶여 있어서, 일상 부기가 화면을 무효로 만들면 안 되기 때문이다.
13~16. `lane_answer`는 그 턴의 상태와 답만 준다. 결과의 보관소는 원장이고, 접수 번호와 답은 그 런 안에서만 뜻이 있다.
17~18. 같은 파드·같은 DB이므로 부모는 현재 원장을 모니터에게 묻지 않고 직접 읽는다.

**예외 처리**: 앞 런의 접수 번호는 `unknown_run`, 발급한 적 없는 번호는 `absent`, 버려진 번호는 `expired`로 답한다. 레인이 재시작하면 큐에 있던 요청은 사라진 채로 그렇게 말하고, 다시 물을지는 부모가 정한다. 모니터의 대화는 아카이브 밖이라 재시작·복원 뒤 새 대화로 시작하고, 어디까지 했는지는 원장을 읽어 안다.

### 2.4 배정·수거·완료 — 기승인 정상 경로

> 다루는 범위: AC-N9 2번 · AC-N13 10번 · AC-N15 3·4·6·8번

사람의 판단이 필요 없는 일은 `planned → running → completed`로 간다. 각 상태 쓰기는 `task_put` 하나지만, 서버는 그 사건이 **실제로 일어났는지**를 이 작업·이 턴의 증거로 확인한다.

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
    M->>W: session_write (지시)
    M->>SC: turn_dispatch {dispatched}
    M->>SC: turn_patch {session_seq}
    SC->>AG: GET /turn (이 배정의 접수 증거)
    SC->>DB: 결과 관측 INSERT (sp_work_observed_turn), 트리거가 그때의 완료 기준 복사
    M->>SC: task_put {status: running}
    rect rgb(238, 242, 248)
    Note over SC,DB: claim 사건 — 최신 지시·살아 있는 claim·dispatched·관측된 접수 seq 확인
    SC->>DB: 전이 의도 INSERT (claim, planned→running), status 갱신
    end
    W-->>M: 작업 종료
    M->>SC: turn_patch {response, ended_at}
    SC->>DB: 관측된 final과 같을 때만 기록
    M->>SC: task_book_put {completion_check, criteria_met: true, remaining: []}
    SC->>DB: 기장 갱신, 완료 확인 INSERT (sp_work_result_check·sp_work_check_source)
    M->>SC: task_put {status: completed}
    rect rgb(238, 242, 248)
    Note over SC,DB: complete 사건 — 결과 턴·원래 기준·검증 기록·미처리 없음 재확인
    SC->>DB: 전이 의도 INSERT (complete, running→completed), status 갱신
    SC->>DB: 완료 결과 기록 (sp_work_completed_result)
    end
    alt 증거가 빠짐 또는 다른 작업·턴의 증거
        SC-->>M: conflict — 이동을 실제로 나르는 호출을 이름으로 안내 (전부 롤백)
    end
    alt 디버그 raw SQL로 status만 UPDATE
        DB-->>SC: 트리거 ABORT (의도 없는 상태 이동)
    end
```

**단계 설명**

1~2. 턴을 잡으면 `claim_token`이 발급된다. 이후 발송 기록은 이 토큰을 가진 쪽만 쓸 수 있다.
3~6. 발송 기록은 바깥 행동 **전에** `intended`로, 보낸 뒤 `dispatched`로 남긴다. `dispatched`를 `intended`로 되돌릴 수 없고, 같은 키의 대상을 바꿀 수 없다. 다른 키로 다시 보내려면 `observed: not_accepted`로 앞 시도가 닿지 않았음을 밝혀야 한다.
7~9. 접수 증거는 모델이 적은 값이 아니라 사이드카가 에이전트의 `/turn`에서 직접 가져온 것이다. 관측 행이 생길 때 그 시점의 완료 기준이 고정되어, 나중에 작업 설명을 고쳐도 그 결과가 답하던 질문은 바뀌지 않는다.
10~11. `claim`은 배정의 네 증거가 같은 배정에 속할 때만 열린다. 추가 착수 승인이나 토큰을 요구하지 않는다.
13~14. 턴의 `response`는 관측된 final과 같아야 한다. 끝난 턴의 원문 넷(`request`·`instruction`·`response`·`explanation`)은 그 뒤로 고치지 않는다.
15~16. 완료 확인은 검증자가 결과 턴·원래 기준·근거를 기장에 쓰는 것이다. 기장 쓰기는 작업 `version`을 움직이지 않는다.
17~19. 완료는 현재 결과·최신 검증·원래 기준·미처리 요청·질문·배정을 다시 확인한다.

**예외 처리**: 증거가 없거나 다른 작업·턴·version의 것이면 conflict이고 작업·턴·기장 변경과 영수증이 모두 되돌려진다. Go 계층을 거치지 않은 상태 변경(raw SQL, 미래의 writer)은 SQLite 트리거가 ABORT하고, 사이드카는 그것을 읽을 수 있는 거절로 번역한다. 의도 행은 주장된 사건의 기록이지, 바깥에서 실제로 일어났다는 증명이 아니다.

### 2.5 검토 열기와 닫기

> 다루는 범위: AC-N8 1~4번 · AC-N13 4·5·9·11·12번 · AC-N15 5번

사람의 판단이 필요한 작업은 `review`로 가고, 질문과 보낼 선택지가 **같은 턴에** 함께 기록된다. `review`를 떠나는 길은 사람의 제출 하나이고, 모니터는 제출로 `planned`가 된 **뒤에** 근거를 대고 닫는다.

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
    SC->>DB: 전이 의도 INSERT (ask, running→review)
    SC->>DB: 턴에 질문(축자)·선택지 기록, 기장 details.review 기록
    end
    SC-->>M: review 열림
    U->>SC: GET 작업·턴 (2.9) — 질문과 선택지 표시
    Note over U: 선택지를 누르면 초안만 채움 (호출 없음)
    U->>SC: 요청 제출 (2.2) — review→planned, 결정 기록
    M->>SC: task_review_resume {outcome{evidence, remaining}}
    rect rgb(238, 242, 248)
    Note over SC,DB: 열린 리뷰 이후 app_request 턴이 있어야 함
    SC->>DB: 전이 의도 INSERT (resume, planned→running)
    SC->>DB: 이전 검토를 details.review_history로 옮김 (from_status 기록)
    end
    opt 수락이 제출됨
        M->>SC: task_review_complete {accepted_turn_id, accepted_request, completion_criteria, evidence}
        SC->>DB: 전이 의도 INSERT (accept_and_complete, running→completed), 리뷰 닫기
    end
    alt 같은 승인을 다시 묻음
        SC-->>M: already_open (아무것도 쓰지 않음, 카운터 불변)
    else 표시상 review인 작업에 resume·complete·bare task_put
        SC-->>M: conflict — 사람의 제출이 먼저
    else 열린 리뷰가 있는 작업에 bare task_put running·completed
        SC-->>M: 거절 — 근거를 실은 두 호출로 닫거나 기장 교체
    end
```

**단계 설명**

1~5. 검토는 `running`에서 연다(`ask`). `planned`에서는 제출로 받은 같은 미적용 사안만 다시 열고, `completed`·`cancelled`에서는 열지 않는다 — 정정은 새 작업이다(2026-12-11). 질문은 꾸미지 않고 그대로 저장하고, 선택지에는 보낼 문장이 적어도 하나 있어야 한다. 사람에게 묻는 길은 이 호출 하나다 — 일반 턴 쓰기는 질문·선택지를 비우는 것만 할 수 있다.
4. 한 작업에 사람이 들고 있는 열린 결정은 하나다. 다른 결정을 물으면 conflict다.
6~7. 선택지는 권한이 아니라 보낼 문장이다. 누르는 것은 요청 칸을 채우는 것이고, 제출해야 턴이 된다.
7. 제출은 2.2 흐름 그대로다. 검토 중인 작업에는 트리거(`sp_work_review_refuses_turn`)가 턴 추가를 막으므로, 접수가 먼저 일어난 뒤 턴이 쓰인다.
8~10. 재개는 무엇으로 확인했는지(`evidence`)와 남은 일(`remaining`)을 요구한다. 판정은 상태 낱말이 아니라 **열린 기록**이다 — 표시상 `review`가 아니면서 열린 리뷰를 든 작업에서 돈다.
11~12. 수락 완료는 최신 요청 턴의 `accept` 결정, 원문·완료 기준의 축자 일치, 남은 일·미결 요청·열린 질문 없음을 모두 요구한다.

**예외 처리**: CI 대기처럼 정책상 자동 재시도가 허용된 기술 대기는 `review`가 아니라 `running`에 머문다(`hold`, 기장의 `details.technical_wait`에 owner·due·retry). 열린 리뷰가 있는 작업에 bare `task_put`이 쓸 수 있는 상태는 허용목록(`planned`·`review`·`unknown`)뿐이다.

### 2.6 깨우기 재전달과 모니터 관측

> 다루는 범위: AC-N14 4~6번 · AC-N16

커밋과 홉 사이에서 끊긴 깨우기는 **다음 요청의 sweep**이 다시 들고 간다. 사람은 GET 하나로 모니터가 지금 무엇을 하고 있는지 읽는다. 이 읽기는 아무것도 시작하지 않는다.

```mermaid
sequenceDiagram
    autonumber
    actor U as 사람(앱)
    participant CP as control plane
    participant SC as 사이드카
    participant DB as 매니저 작업 DB
    participant AG as 에이전트
    participant M as 모니터 레인
    Note over SC: 요청 저장이 커밋된 뒤 sweep (최대 16행)
    SC->>DB: 깨우기 행 claim (조건부 UPDATE, 20초 리스)
    SC->>DB: 그 턴을 좁게 다시 읽기
    alt 턴이 이미 시작·종료됨 (정기 회차가 먼저 가져감)
        SC->>DB: 깨우기 행 DELETE (보내지 않음)
    else 아직 아무도 가져가지 않음
        SC->>AG: POST 127.0.0.1/monitor/write (task_id, turn_id, 시도 n)
        AG->>M: 프롬프트
        AG-->>SC: 접수 번호
        SC->>DB: state=delivered, ticket 기록
    end
    Note over M,DB: 모니터가 그 턴을 가져가면 깨우기 행 삭제
    U->>CP: GET /api/v1/sessions/{id}/work/monitor
    CP->>AG: GET /work/monitor
    AG->>SC: GET /manager-work-db/work/monitor
    SC->>DB: 깨우기 행 읽기 (최대 50)
    SC->>AG: GET /monitor/queue
    SC->>SC: 행마다 접수 번호의 런을 지금 런과 비교 (홉 최대 8)
    SC-->>U: {paired, lane{observed}, queue[waiting|lost_with_lane_restart|unobserved], activity{scope: this_lane_run}}
```

**단계 설명**

1. claim은 조건부 UPDATE 한 번이라 두 경로가 같은 행을 함께 집지 못하고, 홉 중에 죽은 프로세스가 행을 영원히 쥐지도 않는다.
2~3. 정기 회차와 이 경로가 같은 요청에 닿아도 업무가 한 번인 것은 **턴**이 막는다. 이미 시작된 턴이면 보내지 않고 행을 지운다.
4~7. 전달문은 그 작업과 그 턴만 다시 읽으라고, 한 번만 가져가라고, 승인도 새 작업도 범위 확대도 아니라고 말한다.
8~14. 모든 홉이 GET이다. 시작·취소·재전송을 하지 않고, 턴의 말이나 최종 답을 싣지 않는다.
12. 레인이 일하고 있는지는 레인 자신의 답이다. 답하지 않으면 `observed: false`와 이유가 온다 — 닿지 않는 레인을 쉬는 레인으로 그리지 않는다.
13. 앞 런이 발급한 접수 번호는 레인에게 묻지 않고 런 비교만으로 `lost_with_lane_restart`다. 행은 여전히 빚이고 다음 sweep이 다시 들고 간다.

**예외 처리**: 레인이 프롬프트를 받았는데 적지 못하고 죽으면 리스가 만료된 뒤 같은 전달 이름으로 다시 보내고 "두 번째 시도"라고 말한다. 레인 재시작은 레인이 `unknown_run`으로 답할 때만 다시 보낸다. 나이만으로는 절대 다시 보내지 않는다. 레인 하나인 매니저는 `paired: false`이고 큐 자체가 없다. 파드가 없는(스냅샷) 세션은 "쌍이 아님"이 아니라 409 "읽을 수 없음"이다.

### 2.7 직접 진행 — 부모가 한 작업을 쓴다

> 다루는 범위: AC-N17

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
    P->>SC: task_put / turn_patch / turn_dispatch / turn_append / task_book_put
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
6~7. 옮겨 가는 쓰기는 다섯뿐이다. `task_delete`·모니터 행·취소 백필·검토 세 호출은 옮기지 않고, 인자 앞의 레인 가드가 거절한다.
8~9. 다른 작업은 그대로 모니터가 쓰고 부모는 못 쓴다.
10~11. 지목과 넘기기를 함께 하면 일이 두 번 된다. 작업을 대지 않은 넘기기와 다른 작업의 넘기기는 그대로 동작한다.
12~14. 반납은 직접 진행 자신의 version에 대한 CAS다. 다음 지목은 generation을 올려 새 행을 덧붙이므로, 누가 언제부터 언제까지 쥐었고 왜 놓았는지가 남는다.

**예외 처리**: 쥔 채로 다른 `selection_id`를 들이대면 거절된다. 이미 반납된 직접 진행을 다시 반납하면 거절된다. 레인 하나인 매니저에게는 세 호출 모두 없다. 이 테이블을 모르는 옛 이미지는 부모 레인에 쓰기 도구를 아예 주지 않는 쪽으로 닫힌다.

### 2.8 취소와 취소 백필

> 다루는 범위: AC-N12 · AC-N15 2번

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
    rect rgb(238, 242, 248)
    Note over SC,DB: cancel 사건 — 최신 cancel 결정 + 구조화된 중단 진술
    SC->>DB: 전이 의도 INSERT (cancel), status=cancelled
    Note over DB: 열린 턴·발송 기록은 그대로 둔다
    end
    M->>SC: task_cancel_backfill {request_id, after_id?, limit?, dry_run?}
    loop 페이지의 각 작업
        alt completed이고 details.cancelled=true 또는 details.cancellation 객체
            SC->>DB: 전이 의도 INSERT (cancel_backfill), status=cancelled
            SC->>DB: 제목의 [취소] 접두 제거, 원래 제목 INSERT (sp_work_task_title_original)
        else 살아 있는 상태, 어긋난 근거, 읽을 수 없는 기장
            SC->>SC: refused (사유와 상태)
        end
    end
    SC-->>M: {scanned, 쓴 작업, already_cancelled, refused, counted_as_delivered, title_kept}
```

**단계 설명**

1~3. 취소는 사람이 해당 결과에 대해 제출한 최신 `cancel` 결정과 기장의 구조화된 중단 진술을 모두 요구한다.
4. 취소는 작업이 어디서 멈췄는지만 말한다. 아무도 답하지 않은 요청은 실제로 일어난 일이므로 열린 턴을 닫지 않는다. `cancelled`에서 나가는 사건은 없다.
5~7. 백필의 근거는 두 가지뿐이다. 산문과 제목의 `[취소]` 접두는 근거가 아니다. 명시적 `false`는 진술이므로 아무것도 하지 않는다.
8. `planned`·`running`·`review` 작업은 근거가 있어도 쓰지 않는다. 거기 적힌 취소는 요청된 것이고 효력이 정해지지 않았다.

**예외 처리**: `dry_run`은 전부 보고하고 아무것도 쓰지 않는다. 다시 돌리면 새로 쓰는 것이 없고, 처음 기록된 원래 제목이 이긴다. 접두만으로 된 제목은 그대로 두고 `title_kept`로 보고한다.

### 2.9 세션 밖에서 작업·턴 읽기

> 다루는 범위: AC-N9 4-2번 · AC-N13 1·3번

앱은 세션을 깨우지 않고 작업과 턴을 읽는다. 옛 낱말 `blocked`로 저장된 행은 디스크를 고치지 않고 근거로 판정해 답한다.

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

2. control plane은 `blocked`를 `review`로 바꿔 보내지 않는다. 옛 데이터 플레인에서는 `blocked`가 아직 제 상태이기 때문이다.
4~5. 필터는 판정 **뒤의** 상태로 고른다. 상태들은 작업 집합을 분할하므로 하나씩 훑으면 모든 작업을 한 번씩 본다. 스캔 상한에 걸린 짧은 페이지도 커서를 들고 돌아온다.
6. claim 토큰·operation key·발송 상태·부모 기장은 이 경로에 없다. 부모가 다른 시스템에 넘긴 것은 사람이 읽는 기록이 아니다.
11. `before_turn_id`를 주면 최신부터 주고 `order: "desc"`가 붙는다. `origin`은 세션이 쓴 턴이면 비어 있고, 요청 경로로 온 턴이면 `app_request`, 옛 원장에서 옮긴 턴이면 `user_request`다.

**예외 처리**: `limit`이 1~100 밖이거나 영역 밖 status는 빈 페이지가 아니라 400이다. 다른 테넌트의 세션은 없는 세션과 똑같이 답한다. codex-manager가 아니면 501이다.

---

## 3. ERD

### 3.1 관계도

새로 생기는 데이터는 없다. 아래는 현재 스키마(버전 5)에서 이 PRD의 흐름이 읽고 쓰는 테이블이다. 실선은 SQLite가 실제로 검사하는 외래 키(셋뿐)이고, 점선은 id를 값으로만 들고 코드가 정합성을 지키는 관계다.

**작업·턴과 부기**

```mermaid
erDiagram
    sp_work_tasks ||--o{ sp_work_turns : "턴"
    sp_work_tasks ||..o{ sp_work_transition_intent : "상태 사건"
    sp_work_tasks ||..o| sp_work_task_guard : "턴·기장 카운터"
    sp_work_tasks ||..o| sp_work_task_book : "부모 기장"
    sp_work_tasks ||..o| sp_work_task_origin : "출처"
    sp_work_tasks ||..o| sp_work_task_title_original : "원래 제목"
    sp_work_tasks ||..o{ sp_work_direct : "직접 진행 세대"
    sp_work_turns ||..o| sp_work_turn_claim : "점유"
    sp_work_turns ||..o| sp_work_turn_admin : "발송 기록"
    sp_work_turns ||..o| sp_work_turn_origin : "출처"
    sp_work_turns ||..o| sp_work_request_decision : "고른 결정"
    sp_work_turns ||..o| sp_work_request_wake : "깨우기 의도"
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
    sp_work_transition_intent {
        TEXT task_id PK
        INTEGER to_version PK
        TEXT event "create·claim·ask·receive_request 등"
    }
    sp_work_task_guard {
        TEXT task_id PK
        INTEGER turn_version
        INTEGER book_version
    }
    sp_work_task_book {
        TEXT task_id PK
        TEXT details "JSON: review·technical_wait·cancellation 등"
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
    }
    sp_work_turn_origin {
        INTEGER turn_id PK
        TEXT origin UK "app_request·user_request"
        TEXT source_id UK
    }
    sp_work_request_decision {
        INTEGER turn_id PK
        INTEGER choice_turn_id
        TEXT action
    }
    sp_work_request_wake {
        INTEGER turn_id PK
        TEXT task_id
        TEXT state "pending·delivering·delivered"
    }
```

**결과 관측과 완료 확인**

```mermaid
erDiagram
    sp_work_turns ||..o| sp_work_observed_turn : "수거한 결과"
    sp_work_observed_turn ||--o| sp_work_result_check : "완료 확인 (CASCADE)"
    sp_work_result_check ||--o| sp_work_check_source : "근거 턴 (CASCADE)"
    sp_work_turns ||..o| sp_work_result_offer : "결과에 내놓은 선택지"
    sp_work_turns ||..o| sp_work_decided_result : "결정을 낳은 요청 턴"
    sp_work_decided_result ||..|| sp_work_decided_basis : "그때의 문장·기준"
    sp_work_tasks ||..o| sp_work_completed_result : "완료 때의 결과"
    sp_work_observed_turn {
        INTEGER turn_id PK
        TEXT task_id
        TEXT operation_target UK
        TEXT ticket UK
        TEXT final_text
    }
    sp_work_result_check {
        INTEGER turn_id PK, FK
        TEXT criteria "관측 시점의 완료 기준"
        TEXT evidence
    }
    sp_work_check_source {
        INTEGER result_turn_id PK, FK
        INTEGER source_turn_id
    }
    sp_work_result_offer {
        INTEGER result_turn_id PK
        TEXT choices
        TEXT criteria
    }
    sp_work_decided_result {
        INTEGER receipt_id PK "요청 턴 id"
        INTEGER result_turn_id
    }
    sp_work_decided_basis {
        INTEGER receipt_id PK
        TEXT request_text
    }
    sp_work_completed_result {
        TEXT task_id PK
        INTEGER result_turn_id
        INTEGER task_version
    }
    sp_work_tasks {
        TEXT id PK
    }
    sp_work_turns {
        INTEGER id PK
    }
```

어느 작업에도 매이지 않는 테이블은 셋이다 — `sp_work_meta`(스키마 버전), `sp_work_receipts`(멱등 영수증), `sp_work_retired`(은퇴한 작업 id).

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
| status | TEXT | NOT NULL | `planned`·`running`·`review`·`completed`·`cancelled`. 옛 행에는 `blocked`가 남을 수 있다 |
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

#### sp_work_transition_intent — 전이 의도 (기존)

상태 이동 하나마다 사건 이름과 증거 한 줄. 트리거가 이 행 없는 상태 변경을 ABORT한다.
읽고 쓰는 흐름: 2.2 (7단계), 2.3 (7단계), 2.4 (11·18단계), 2.5 (3·9·12단계), 2.8 (4·6단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| task_id | TEXT | PK | |
| from_status | TEXT | | 생성이면 null |
| to_status | TEXT | NOT NULL | |
| to_version | INTEGER | PK | 같은 version의 둘째 의도는 PK 충돌로 경합을 드러낸다 |
| event | TEXT | NOT NULL | `create`·`amend`·`claim`·`hold`·`ask`·`receive_request`·`resume`·`complete`·`accept_and_complete`·`cancel`·`cancel_backfill`. 옛 이미지가 쓴 `correct` 행은 이력으로 남는다 |
| evidence | TEXT | | 증거 (JSON) |
| recorded_at | TEXT | NOT NULL | |

#### sp_work_receipts · sp_work_retired — 멱등 영수증과 은퇴 id (기존)

쓰기 도구의 `request_id`별 첫 응답, 그리고 지운 작업 id.
읽고 쓰는 흐름: 2.3 (9단계), 모든 쓰기 도구 호출

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_receipts | id | TEXT | PK | `request_id`. DB 전체에서 유일 |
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
읽고 쓰는 흐름: 2.4 (2·4·6단계), 2.7 (4단계 토큰 재발급)

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_turn_claim | turn_id | INTEGER | PK | |
| | claim_token | TEXT | NOT NULL | 직접 진행 인계 때 재발급되어 옛 토큰을 무효로 만든다 |
| | claimed_at | TEXT | NOT NULL | |
| sp_work_turn_admin | turn_id | INTEGER | PK | |
| | operation_key | TEXT | NOT NULL | 바깥이 중복을 거르는 키 |
| | operation_target | TEXT | NOT NULL | 같은 키의 대상은 바꿀 수 없다 |
| | dispatch_state | TEXT | NOT NULL | `intended` → `dispatched` (되돌릴 수 없음) |
| | dispatched_at | TEXT | NOT NULL | |

#### sp_work_turn_origin — 턴의 출처 (기존)

그 턴이 어디서 왔는지. 행이 없으면 세션이 쓴 턴이다.
읽고 쓰는 흐름: 2.2 (9단계), 2.5 (8단계 제출 확인), 2.9 (10단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| turn_id | INTEGER | PK | |
| origin | TEXT | NOT NULL, UK(origin, source_id) | `app_request`(요청 경로)·`user_request`(옛 원장 요청) |
| source_id | TEXT | NOT NULL, UK(origin, source_id) | 호출자가 준 요청 id. 재시도가 두 번째 턴이 되지 않게 한다 |
| author | TEXT | NOT NULL | 기장일 뿐 권한을 주지 않는다 |

#### sp_work_request_decision — 고른 결정 (기존)

사람이 고른 선택지가 뜻하는 결정. `action`이 선언된 선택지를 골랐을 때만 생긴다.
읽고 쓰는 흐름: 2.2 (10단계), 2.5 (11단계 수락 확인), 2.8 (1·3단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| turn_id | INTEGER | PK | 제출로 생긴 요청 턴 |
| choice_turn_id | INTEGER | NOT NULL | 선택지를 내놓은 턴 |
| choice_index | INTEGER | NOT NULL | |
| action | TEXT | NOT NULL | `accept`·`reject`·`cancel` (옛 `correct` 행은 이력) |
| target | TEXT | | |
| recorded_at | TEXT | NOT NULL | |

#### sp_work_request_wake — 깨우기 의도 (기존)

판단을 기다리던 작업에 요청이 왔다는 것을 모니터 레인에 알릴 일.
읽고 쓰는 흐름: 2.2 (12단계 생성), 2.6 (1~7·11단계)

| 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|
| turn_id | INTEGER | PK | 요청 턴 |
| task_id | TEXT | NOT NULL | |
| source_id | TEXT | NOT NULL | 전달 이름 |
| state | TEXT | NOT NULL | `pending` → `delivering`(20초 리스) → `delivered` |
| attempts | INTEGER | NOT NULL | 몇 번째 시도인지. 전달문에 실린다 |
| ticket | TEXT | NOT NULL | 받은 레인 런의 접수 번호 |
| recorded_at | TEXT | NOT NULL | |
| claimed_at | TEXT | NOT NULL | 리스 시작 |

#### sp_work_task_book · sp_work_task_origin · sp_work_task_title_original — 부모 기장 (기존)

합의한 작업에 없는 부모의 부기. 기장 쓰기는 작업 `version`을 움직이지 않는다.
읽고 쓰는 흐름: 2.4 (15~16단계 완료 확인), 2.5 (4·10단계 검토와 이력), 2.8 (2·6~8단계), 2.9 (6단계 `migrated`)

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_task_book | task_id | TEXT | PK | |
| | stage | TEXT | NOT NULL | |
| | owner | TEXT | NOT NULL | |
| | sessions | TEXT | NOT NULL | JSON. 세션 관계 64개까지 |
| | details | TEXT | NOT NULL | JSON, 64KiB까지. 코드가 읽는 키: `review`·`review_history`·`technical_wait`·`cancelled`·`cancellation`·`criteria_met`·`remaining` 등 |
| sp_work_task_origin | task_id | TEXT | PK | |
| | origin | TEXT | NOT NULL | `ledger` — 옛 원장에서 온 작업 |
| sp_work_task_title_original | task_id | TEXT | PK | |
| | title | TEXT | NOT NULL | 백필이 접두를 떼기 전 제목. 처음 기록이 이긴다 |
| | recorded_at | TEXT | NOT NULL | |

#### 결과 관측 묶음 (기존)

"이 결과는 실제로 이 배정에서 나왔고, 이 기준으로 판정됐다"는 사슬. 증거는 사이드카가 `/turn`에서 직접 가져온 것이다.
읽고 쓰는 흐름: 2.2 (선택지가 결과 턴을 가리키면 결정 결과 기록), 2.4 (9·16·19단계), 2.5 (11단계)

| 테이블 | 컬럼 | 타입 | 제약 | 설명 |
|---|---|---|---|---|
| sp_work_observed_turn | turn_id | INTEGER | PK | 수거한 작업자 결과 |
| | task_id | TEXT | NOT NULL | |
| | session_id · instruction · claim_token · operation_key | TEXT | | 배정의 증거 |
| | operation_target | TEXT | UK(operation_target, ticket) | 대상 없는 직접 답은 `ticket`만으로 유니크(`sp_work_direct_receipt`) |
| | ticket | TEXT | NOT NULL | 접수 번호 |
| | session_seq | INTEGER | | |
| | final_text · ended_at | TEXT | | 관측된 final과 끝 시각 |
| sp_work_result_check | turn_id | INTEGER | PK, FK → observed_turn (CASCADE) | 검증자의 완료 확인 |
| | task_id · ticket | TEXT | NOT NULL | |
| | criteria | TEXT | | 관측 시점의 완료 기준 (트리거 복사) |
| | evidence | TEXT | | |
| sp_work_check_source | result_turn_id | INTEGER | PK, FK → result_check (CASCADE) | |
| | source_turn_id · source_ticket | INTEGER · TEXT | NOT NULL | 확인 근거 턴 |
| sp_work_result_offer | result_turn_id | INTEGER | PK | 결과 턴에 내놓은 선택지 |
| | task_id · result_ticket · choices | TEXT | NOT NULL | |
| | criteria | TEXT | | |
| sp_work_decided_result | receipt_id | INTEGER | PK | 결정을 낳은 요청 턴 id |
| | task_id · result_ticket | TEXT | NOT NULL | |
| | result_turn_id | INTEGER | NOT NULL | |
| sp_work_decided_basis | receipt_id | INTEGER | PK | |
| | request_text | TEXT | NOT NULL | 그때 제출한 문장 |
| | criteria | TEXT | | 그때의 기준 |
| sp_work_completed_result | task_id | TEXT | PK | |
| | result_turn_id · task_version | INTEGER | NOT NULL | 완료 때의 결과 턴과 버전 |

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
- **외래 키는 셋뿐이다** — 턴 → 작업, 완료 확인 → 결과 관측, 근거 → 완료 확인(뒤의 둘은 CASCADE). 나머지 부기는 id를 값으로만 들고, 함께 지우는 일은 `task_delete` 코드가 맡는다.
- **삭제는 작업 행·턴·결과 관측·턴 카운터만 지운다.** 기장·전이 의도·턴 옆 부기(점유·발송·출처·결정·깨우기)·직접 진행 이력·영수증은 남는다. 남은 부기는 지워진 턴 id를 가리키지만, 턴 id는 다시 쓰이지 않으므로 충돌하지 않는다. 작업 id는 `sp_work_retired`로 영구 은퇴한다.
- **CAS 카운터는 셋이다.** 작업 `version`(상태·`task_put`·검토 세 호출), `turn_version`(턴 쓰기), `book_version`(기장 쓰기). 턴과 기장 쓰기가 작업 version을 올리지 않아, 일상 부기가 앱에 보이는 선택지를 무효로 만들지 않는다.
- **상태 이동에는 사건이 있어야 한다.** 트리거 `sp_work_tasks_insert_is_planned`·`sp_work_tasks_status_needs_an_event`가 의도 행 없는 INSERT·status UPDATE를 ABORT한다. 같은 상태 갱신(`amend`)은 사건 없이 된다. 의도 테이블은 버전 4에서 빈 채로 시작했고 백필하지 않았다.
- **검토 중인 작업은 트리거로도 보호된다.** `sp_work_review_refuses_turn`은 검토 중 작업에 턴 추가를 막고, `sp_work_review_preserves_offer`는 사람이 제출하기 전 열린 질문·선택지 변경을 막는다.
- **완료 기준은 관측 시점에 고정된다.** `sp_work_capture_result_criteria` 트리거가 결과 관측 행이 생길 때 그 작업의 완료 기준을 복사한다.
- **쥔 직접 진행은 슬롯에 많아야 하나다** — 부분 유니크 색인이 보장한다. 반납해도 행은 남는다.
- **밖으로 나가는 개체는 작업과 턴 둘뿐이다.** claim 토큰·operation key·발송 상태·부모 기장은 어떤 읽기 경로에도 나가지 않는다. 기장에는 녹취·자격 증명·로그인 코드를 넣지 않는다.
- **영수증과 은퇴 id에는 TTL이 없다.** 지우는 코드가 없고 슬롯의 저장 예산을 함께 쓴다.
- **스키마 버전.** 새 슬롯은 5로 만든다. 2는 전환 기록 테이블을 지우고 3으로, 3·4는 빠진 테이블·트리거를 만들고 5로 한 번 올린다. 옛 원장(`sp_ledger_*`)이 하나라도 남은 슬롯과 모르는 버전은 거절한다. `sp_work_direct`는 버전을 올리지 않고 `CREATE TABLE IF NOT EXISTS`로 덧붙였다.
- **범위 밖.** 모니터 루프·회차 테이블(`sp_work_monitor`, `sp_work_round*`)은 [모니터 회차](../monitor-task-round.md)의 것이라 이 ERD에 넣지 않았다. 레인 인계 기억(`lane_ask`의 `request_id` → 접수 번호)과 레인의 최근 활동은 메모리에만 있어 DB 엔티티가 아니다.

---

## 4. 열린 질문

| 질문 | 영향 범위 | PRD 보완 필요 | 상태 |
|---|---|---|---|
| Q1. PRD 본문의 일부가 은퇴한 원장 경로를 설명한다. AC-N7 1~5번(`sp_ledger_user_requests`, `ledger_requests_claim`·`dispatch`·`ack`, `/session-db/ledger/requests`), AC-N8 5~7번(`sp_ledger_task_events`, `ledger_events_list`, `/ledger/events`), AC-N9 3·4·6·7번(`work_migrate`, `sp_work_migration`, `sp_work_*_legacy`)은 스키마 버전 3에서 테이블과 도구가 모두 제거됐다. 지금 같은 일은 턴과 출처(`app_request`), 턴 부기, `turn_dispatch`가 한다. 은퇴 사실은 [매니저 작업 체계 계약](../manager-work-system-contract.md)과 코드에만 있고 PRD에는 없다(AC-N10 본문도 없다). | AC-N7·N8·N9, 2.2·2.3·2.4, 턴 부기 엔티티 | 예 | 닫힘 — 2026-12-10 PRD 의 AC-N7·N8·N9 에 보완 단락 |
| Q2. 작업 이력을 사람이 읽는 길이 바뀌었다. AC-N8은 작업별 이력 줄(`task_created`·`request_stored` 등)을 약속했지만 지금은 턴 목록과 출처가 그 역할을 하고, 전이 의도 테이블을 밖에서 읽는 도구가 없다(`workTransitionHistory`는 호출처가 없다). PRD 에는 지금의 상태를 적었다. 남은 것은 상태 이동 이력을 앱에 따로 보여 줄지의 결정이다. | AC-N8, AC-N15, `sp_work_transition_intent` | 반영함 — 노출 여부는 결정 필요 | 열림 |
| Q3. 세션 밖 작업 경로 넷(`/work/tasks`·`turns`·`requests`·`monitor`)이 `control-plane/api/openapi.yaml`에 없다. 지금 모양의 정본은 `control-plane/internal/session/work.go`·`work_monitor.go` 타입이다. | 2.2·2.6·2.9 | 아니오 | 열림 |
| Q4. AC-N13 9번은 `task_review_open`이 `completed`를 포함한 **어떤 출발 상태도** 받는다고 하지만, AC-N15 3번과 현재 코드는 `running`(그리고 같은 미적용 사안의 `planned`, 제출된 `correct` 결정 위의 `completed`)으로 좁혔다. 두 AC 중 어느 쪽이 현재 계약인지 PRD에 적어야 한다. | AC-N13·N15, 2.5 | 예 | 닫힘 — 2026-12-10 AC-N13 9번에 보완(AC-N15 가 대체) |
| Q5. 멱등 영수증·은퇴 id·남은 부기에 TTL과 정리 코드가 없어 슬롯 저장 예산을 계속 쓴다. 보존 기간과 정리 주체를 정해야 한다. | `sp_work_receipts`, `sp_work_retired`, 턴 부기 | 아니오 | 열림 |
| Q6. 테스트 문서 [`test/manager-work-system.md`](../test/manager-work-system.md)의 시나리오 6~8이 퇴역한 경로(`/ledger/tasks/.../requests`, `ledger_choices_put`, `work_migrate`)로 적혀 있다. 지금 경로로 다시 쓰거나 퇴역을 표시해야 하고, 시나리오 ↔ e2e 1:1 매핑(`scripts/e2e/check-scenario-mapping.sh`)도 함께 맞춰야 한다. | 테스트 시나리오 6~8 | 아니오 (테스트 문서 보완) | 열림 |

## 변경 이력

| 버전 | 날짜 | 내용 |
|---|---|---|
| v0.1 | 2026-12-10 | 초안 작성 — PRD AC-N7~N17 기준, 스키마 버전 5 코드 기준 |
| v0.2 | 2026-12-10 | PRD 보완 반영 — Q1·Q4 닫힘, Q2 를 노출 여부 결정으로 좁힘, Q6(테스트 시나리오 6~8 퇴역 경로) 추가 |
| v0.3 | 2026-12-11 | 사용자 결정 반영 — 사람에게 묻는 것은 검토뿐(일반 턴 쓰기는 질문·선택지를 비우기만), 끝난 작업은 검토를 열지 않고 요청도 받지 않는다(`task_closed`), `correct` 사건·결정 제거, `cancel` 은 `planned`·`running` 에서만 |
