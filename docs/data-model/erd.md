# ERD — 매니저 작업 DB

<!-- 이 파일은 `cd data-plane && go run ./cmd/datamodelcheck --emit-erd` 가 만든다. 손으로 고치지 않는다. -->

```mermaid
erDiagram
    sp_work_tasks ||--o{ sp_work_turns : "task_id"
```

## `sp_work_completion_verdict`

의미: [../../data-plane/internal/workschema/0005_completion_verdict.sql](../../data-plane/internal/workschema/0005_completion_verdict.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | YES | PK |
| result_turn_id | INTEGER | NO |  |
| criteria | TEXT | NO |  |
| evidence | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_direct`

의미: [../../data-plane/internal/workschema/0014_direct.sql](../../data-plane/internal/workschema/0014_direct.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| generation | INTEGER | NO | PK |
| selection_id | TEXT | NO |  |
| holder_lane | TEXT | NO |  |
| holder_incarnation | TEXT | NO |  |
| basis | TEXT | NO |  |
| version | INTEGER | NO |  |
| state | TEXT | NO |  |
| opened_at | TEXT | NO |  |
| released_at | TEXT | YES |  |
| release_reason | TEXT | YES |  |
| release_next_action | TEXT | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
| sp_work_direct_one_held | state | YES | state='held' |

## `sp_work_direct_event`

의미: [../../data-plane/internal/workschema/0015_direct_event.sql](../../data-plane/internal/workschema/0015_direct_event.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| generation | INTEGER | NO | PK |
| turn_id | INTEGER | NO | PK |
| result_turn | INTEGER | NO |  |
| user_turn | INTEGER | NO |  |
| kind | TEXT | NO | PK |
| detail | TEXT | NO | PK |
| delivery | TEXT | NO |  |
| settled | INTEGER | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_direct_source`

의미: [../../data-plane/internal/workschema/0015_direct_event.sql](../../data-plane/internal/workschema/0015_direct_event.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| turn_id | INTEGER | YES | PK |
| binding | TEXT | NO |  |
| lane | TEXT | NO |  |
| lookup_key | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_meta`

의미: [../../data-plane/internal/workschema/0002_core.sql](../../data-plane/internal/workschema/0002_core.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| version | INTEGER | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_preserved_obligation`

의미: [../../data-plane/internal/workschema/0011_preserved_obligation.sql](../../data-plane/internal/workschema/0011_preserved_obligation.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| forbids | TEXT | NO |  |
| field | TEXT | NO |  |
| target | TEXT | NO |  |
| basis | TEXT | NO |  |
| source_path | TEXT | NO |  |
| derived_from | TEXT | NO |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_preserved_observation`

의미: [../../data-plane/internal/workschema/0010_preserved_observation.sql](../../data-plane/internal/workschema/0010_preserved_observation.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| category | TEXT | NO |  |
| field | TEXT | NO |  |
| source_path | TEXT | NO |  |
| value_kind | TEXT | NO |  |
| text_value | TEXT | YES |  |
| bool_value | INTEGER | YES |  |
| int_value | INTEGER | YES |  |
| derived_from | TEXT | NO |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_preserved_record`

의미: [../../data-plane/internal/workschema/0009_preserved_record.sql](../../data-plane/internal/workschema/0009_preserved_record.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| state | TEXT | NO |  |
| target | TEXT | NO |  |
| source | TEXT | NO |  |
| basis | TEXT | NO |  |
| result_text | TEXT | YES |  |
| role | TEXT | NO |  |
| derived_from | TEXT | NO |  |
| source_path | TEXT | NO |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_reclaim_claims`

의미: [../../data-plane/internal/workschema/0003_reclaim_claim.sql](../../data-plane/internal/workschema/0003_reclaim_claim.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| uid | TEXT | YES | PK |
| fingerprint | TEXT | NO |  |
| outcome | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_retired`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| id | TEXT | YES | PK |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_review_answer_decision`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| turn_id | INTEGER | YES | PK |
| choice_turn_id | INTEGER | NO |  |
| choice_index | INTEGER | NO |  |
| action | TEXT | NO |  |
| target | TEXT | YES |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_review_subject`

의미: [../../data-plane/internal/workschema/0006_review_subject.sql](../../data-plane/internal/workschema/0006_review_subject.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| turn_id | INTEGER | NO |  |
| target | TEXT | NO |  |
| scope | TEXT | NO |  |
| route | TEXT | NO |  |
| question | TEXT | NO |  |
| basis | TEXT | NO |  |
| opened_at | TEXT | NO |  |
| closed_at | TEXT | YES |  |
| settlement_seq | INTEGER | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
| sp_work_review_subject_open | task_id | YES | - |

## `sp_work_round_effect`

의미: [../../data-plane/internal/workschema/0001_round.sql](../../data-plane/internal/workschema/0001_round.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task | TEXT | NO | PK |
| turn | INTEGER | NO | PK |
| action | TEXT | NO | PK |
| target | TEXT | NO |  |
| operation_key | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_round_permit`

의미: [../../data-plane/internal/workschema/0001_round.sql](../../data-plane/internal/workschema/0001_round.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| operation_key | TEXT | YES | PK |
| monitor | TEXT | NO |  |
| generation | INTEGER | NO |  |
| run | TEXT | NO |  |
| monitor_version | INTEGER | NO |  |
| task_version | INTEGER | NO |  |
| book_version | INTEGER | NO |  |
| linked_turn | INTEGER | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_round_retry`

의미: [../../data-plane/internal/workschema/0001_round.sql](../../data-plane/internal/workschema/0001_round.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| operation_key | TEXT | NO | PK |
| proof_id | TEXT | NO | PK |
| book_version | INTEGER | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_round_scope`

의미: [../../data-plane/internal/workschema/0001_round.sql](../../data-plane/internal/workschema/0001_round.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| id | INTEGER | YES | PK |
| scope | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_session_cleanup`

의미: [../../data-plane/internal/workschema/0013_session_cleanup.sql](../../data-plane/internal/workschema/0013_session_cleanup.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| session_id | TEXT | NO | PK |
| state | TEXT | NO |  |
| reason | TEXT | NO |  |
| recheck_when | TEXT | NO |  |
| recheck_at | TEXT | YES |  |
| evidence | TEXT | NO |  |
| failed_attempts | INTEGER | NO |  |
| last_error | TEXT | NO |  |
| delete_issued_at | TEXT | YES |  |
| deleted_at | TEXT | YES |  |
| updated_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_session_hold`

의미: [../../data-plane/internal/workschema/0012_session_hold.sql](../../data-plane/internal/workschema/0012_session_hold.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| session_id | TEXT | NO | PK |
| task_status | TEXT | NO |  |
| retained | INTEGER | NO |  |
| had_cursor | INTEGER | NO |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_task_guard`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | YES | PK |
| turn_version | INTEGER | NO |  |
| book_version | INTEGER | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_task_origin`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | YES | PK |
| origin | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_task_restriction`

의미: [../../data-plane/internal/workschema/0008_task_restriction.sql](../../data-plane/internal/workschema/0008_task_restriction.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| action | TEXT | NO |  |
| target | TEXT | NO |  |
| restrictions | TEXT | NO |  |
| source | TEXT | NO |  |
| quoted | TEXT | YES |  |
| describes_task | TEXT | YES |  |
| recorded_at | TEXT | NO |  |
| withdrawn_at | TEXT | YES |  |
| source_path | TEXT | NO |  |
| applies_to | TEXT | NO |  |
| explicit_denial | INTEGER | NO |  |
| statement_kind | TEXT | NO |  |
| qualifiers | TEXT | NO |  |
| derived_from | TEXT | NO |  |
| superseded | INTEGER | NO |  |
| standing | TEXT | NO |  |
| supersedes | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_task_settlement`

의미: [../../data-plane/internal/workschema/0006_review_subject.sql](../../data-plane/internal/workschema/0006_review_subject.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | NO | PK |
| seq | INTEGER | NO | PK |
| from_status | TEXT | NO |  |
| to_status | TEXT | NO |  |
| settled_at | TEXT | NO |  |
| evidence | TEXT | NO |  |
| remaining | TEXT | YES |  |
| accepted | INTEGER | YES |  |
| accepted_turn_id | INTEGER | YES |  |
| accepted_request | TEXT | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_task_title_original`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| task_id | TEXT | YES | PK |
| title | TEXT | NO |  |
| recorded_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_tasks`

의미: [../../data-plane/internal/workschema/0002_core.sql](../../data-plane/internal/workschema/0002_core.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| id | TEXT | YES | PK |
| session_id | TEXT | YES |  |
| title | TEXT | NO |  |
| description | TEXT | YES |  |
| completion_criteria | TEXT | YES |  |
| status | TEXT | NO |  |
| version | INTEGER | NO |  |
| created_at | TEXT | YES |  |
| updated_at | TEXT | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_turn_admin`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| turn_id | INTEGER | YES | PK |
| operation_key | TEXT | NO |  |
| operation_target | TEXT | NO |  |
| dispatch_state | TEXT | NO |  |
| dispatched_at | TEXT | NO |  |
| ticket | TEXT | YES |  |
| worker_ended_at | TEXT | YES |  |
| turn_key | TEXT | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
| sp_work_turn_admin_ticket | operation_target, ticket | YES | ticket IS NOT NULL |

## `sp_work_turn_claim`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| turn_id | INTEGER | YES | PK |
| claim_token | TEXT | NO |  |
| claimed_at | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |

## `sp_work_turn_origin`

의미: [../../data-plane/internal/workschema/0004_core_tables.sql](../../data-plane/internal/workschema/0004_core_tables.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| turn_id | INTEGER | YES | PK |
| origin | TEXT | NO |  |
| source_id | TEXT | NO |  |
| author | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
| sp_work_turn_origin_source | origin, source_id | YES | - |

## `sp_work_turns`

의미: [../../data-plane/internal/workschema/0002_core.sql](../../data-plane/internal/workschema/0002_core.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| id | INTEGER | YES | PK |
| task_id | TEXT | NO | FK → sp_work_tasks.id |
| session_seq | INTEGER | YES |  |
| request | TEXT | YES |  |
| instruction | TEXT | YES |  |
| response | TEXT | YES |  |
| explanation | TEXT | YES |  |
| question | TEXT | YES |  |
| choices | TEXT | NO |  |
| artifacts | TEXT | NO |  |
| requested_at | TEXT | NO |  |
| started_at | TEXT | YES |  |
| ended_at | TEXT | YES |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
| sp_work_turns_task | task_id, id | NO | - |

## `sp_work_write_replies`

의미: [../../data-plane/internal/workschema/0002_core.sql](../../data-plane/internal/workschema/0002_core.sql)

| 컬럼 | 타입 | NULL | 키 |
| --- | --- | --- | --- |
| id | TEXT | YES | PK |
| fingerprint | TEXT | NO |  |
| response | TEXT | NO |  |

| 인덱스 | 컬럼 | UNIQUE | 조건 |
| --- | --- | --- | --- |
