# 매니저 작업 체계 — 데이터와 하위 영역

이 도메인의 저장소는 [매니저 작업 DB](../data.md#매니저-작업-db-sqlite) 하나와, 사이드카·에이전트 메모리에 있는 몇 가지다. 컬럼·인덱스·트리거와 보존 규칙은 레포 수준 [데이터](../data.md#매니저-작업-db-sqlite)에 있다. 여기는 테이블마다 **어느 하위 영역이 정의하고, 쓰고, 읽는지**만 적는다.

조사 방법: `data-plane/cmd/agent/`의 이 도메인 비테스트 파일에서 SQL 문자열의 `CREATE TABLE`, `INSERT`·`UPDATE`·`REPLACE`, `DELETE FROM`, `FROM`·`JOIN`을 파일별로 모았다(2026-12-10, `9477433`). 다른 영역의 함수를 불러서 쓰는 경우는 그 함수의 영역으로 센다. 예를 들어 세션 밖 경로가 `insertWorkTurn`으로 턴을 넣으면 작업·턴 기록의 쓰기다.

## 테이블

영역 이름 줄임: 저장소 · 기록(작업·턴 기록) · 전이(상태 전이·검토·종단) · 결과(결과 수거) · 기장(부모 기장·직접 진행) · 밖(세션 밖 경로·답변 통지) · 모니터(회차·회수).

### 작업과 턴

| 테이블 | 정의 | 쓰기 (넣기·바꾸기) | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_tasks` | 저장소 | 기록, 전이, 밖 | 기록 | 모니터, 기장, 결과, 전이 | [작업과 턴](../data.md#작업과-턴) |
| `sp_work_turns` | 저장소 | 기록, 전이 | 기록 | 모니터, 밖, 기장, 결과, 전이 | [작업과 턴](../data.md#작업과-턴) |
| `sp_work_retired` | 저장소 | 기록 | — | 밖 | [쓰기 응답과 은퇴 id](../data.md#쓰기-응답과-은퇴-id) |

- `sp_work_tasks`를 쓰는 영역이 셋이다.
    - 기록: `putWorkTask`, `touchWorkTask`, `deleteWorkTask`
    - 전이: `setWorkTaskStatus`, `writeCancelledTask`
    - 밖: 요청 접수 `receiveReviewAnswerOnReviewTask`
    - 세 영역 모두 version을 WHERE에 넣은 같은 모양의 UPDATE로 쓴다. 2026-12-12에 전이 펜스(의도 행·트리거)를 걷어냈으므로, 어느 상태로 옮길지는 쓰는 쪽의 규약이다. 검토를 떠나는 길만 요청 접수로 정해져 있다.
- `sp_work_turns`의 전이 쪽 쓰기는 검토를 열 때 질문·선택지를 턴에 적는 것이다. 사람이 제출하기 전 그 칸을 바꾸는 것은 트리거 `sp_work_review_preserves_offer`가 막는다.

### 상태 사건과 카운터

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_task_guard` | 저장소 | 저장소, 밖 | 저장소 | 모니터 | [작업과 턴](../data.md#작업과-턴) |
| `sp_work_write_replies` | 저장소 | 저장소 | — | 저장소 | [쓰기 응답과 은퇴 id](../data.md#쓰기-응답과-은퇴-id) |
| `sp_work_reclaim_claims` | 모니터(회수) | 모니터(회수) | 모니터(회수) | 모니터(회수) | [파드 회수 기록](../data.md#파드-회수-기록) |
| `sp_work_meta` | 저장소 | 저장소 | — | 저장소 | [스키마 버전](../data.md#스키마-버전) |

- `sp_work_task_guard`의 밖 쪽 쓰기는 요청 저장이 `turn_version`을 직접 하나 올리는 것이다(`storeReviewAnswerAsTurn`). `swapWorkGuard`를 거치지 않는다. 호출자가 들고 있는 값이 없는 쓰기라 비교할 것이 없다.
- 쓰기 응답과 파드 회수 기록은 버전 10 전에 `sp_work_receipts` 한 표에 있었다. 키 공간이 `request_id`와 `monitor-pod/<UID>`로 갈렸고, 겹치지 않는 것은 `workID` 모양(`/` 없음)에 기댔다. 버전 10이 두 표로 나눴다(`splitWorkReceipts`).

### 턴 부기와 출처

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_turn_claim` | 저장소 | 기록, 기장(직접 진행 토큰 재발급) | 기록 | 모니터, 결과, 전이 | [턴 부기](../data.md#턴-부기) |
| `sp_work_turn_admin` | 저장소 | 기록 | — | 모니터, 기장, 결과, 전이 | [턴 부기](../data.md#턴-부기) |
| `sp_work_turn_origin` | 저장소 | 기장(`recordTurnOrigin`, 검토 답변 경로가 부른다) | — | 전이 | [턴 부기](../data.md#턴-부기) |
| `sp_work_review_answer_decision` | 저장소 | 밖 | — | 기록, 결과, 전이 | [턴 부기](../data.md#턴-부기) |

### 부모 기장

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_task_book` | 저장소 | 기장, 전이(`writeReviewDetails`) | — | 모니터 | [부모 기장](../data.md#부모-기장) |
| `sp_work_task_origin` | 저장소 | 없음 — 지금 코드에는 쓰는 곳이 없고, 원장 이관이 남긴 행만 있다 | — | 기장 | [부모 기장](../data.md#부모-기장) |
| `sp_work_task_title_original` | 저장소 | 전이(취소 백필) | — | 전이 | [부모 기장](../data.md#부모-기장) |
| `sp_work_task_legacy`·`sp_work_turn_legacy` | 없음 — 옛 이관이 만든 테이블. 버전 2 → 3 단계에서 지우고, 버전 3 이상을 열 때도 남아 있으면 지운다(`dropWorkTransitionLeftovers`) | — | — | 읽는 곳 없음 | [스키마 버전](../data.md#스키마-버전) |

- `sp_work_task_book`의 전이 쪽 쓰기는 `details`만 바꾼다. stage·owner·sessions는 기장 영역만 쓴다. 둘 다 `book_version`을 잡는다.

### 수거와 완료 판정

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_turns`의 `response`·`session_seq`·`ended_at`(배정 턴), `explanation`·`ended_at`(부모가 답한 요청) | 기록 | 결과(`turn_collect`, `lane_answer`) | — | 모두 | [작업과 턴](../data.md#작업과-턴) |
| `sp_work_turn_admin`의 `ticket`·`worker_ended_at`·`turn_key` | 기록 | 결과 | 기록(다른 키로 다시 발송하면 비움) | 결과, 모니터, 회수 | [수거와 완료 판정](../data.md#수거와-완료-판정) |
| `sp_work_completion_verdict` | 전이 | 전이 | 전이(남은 일이 생기면), 기록(작업 삭제, 결과 턴을 다시 열거나 반납) | 기장 | 같음 |

- 버전 7까지 결과 영역이 쓰던 관측 묶음 일곱 테이블(`sp_work_observed_turn` 등)과 트리거는 버전 8에서 지웠다. 버전 7 이하 슬롯을 처음 열 때 결과 영역의 `collapseWorkObservation`이 옮기고 지운다.

### 세션 정리

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_session_cleanup` | 세션 정리(`session_work_session_cleanup.go`) | 세션 정리 | — | 세션 정리, 기록(`task_get`) | [세션 정리](../data.md#세션-정리) |

### 직접 진행

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_direct` | 기장 | 기장 | — | 모니터(`roundDirectOwner`) | [직접 진행](../data.md#직접-진행) |
| `sp_work_chat_answer` | 세션 밖 경로 | 작업·턴 | — | — | [채팅에서 받은 검토 답변](../data.md#채팅에서-받은-검토-답변) |
| `sp_work_parent_check` | 부모 확인(`session_work_parent_check.go`) | 부모 확인 | — | 부모 확인 | [부모 확인 요청](../data.md#부모-확인-요청) |

### 모니터 회차

| 테이블 | 정의 | 쓰기 | 지우기 | 읽기 | 상세 |
|---|---|---|---|---|---|
| `sp_work_round`·`_item`·`_scope`·`_effect`·`_permit` | 모니터 | 새 행은 쓰지 않는다. `_permit`의 `linked_turn`만 모니터 | — | 모니터. `_effect`는 기장·기록이 `roundEffects`·`guardRoundDispatch`로 읽는다 | [모니터 회차](../data.md#모니터-회차) |
| `sp_work_round_retry` | 모니터 | 모니터 | — | 읽지 않는다. `INSERT OR IGNORE`의 반영 행 수로 "이 증거를 이미 썼는가"만 판정한다(`consumeRoundRefusal`) | 같음 |

### 이관 흔적

| 테이블 | 정의 | 쓰기 | 비고 |
|---|---|---|---|
| `sp_work_migration` | 없음 | 저장소 `recordWorkMigrationStep` | 함수에 호출처가 없다. 테이블은 버전 2 → 3에서 지운다 |
| `sp_work_meta_final` | 없음 | 저장소 `endWorkTransitionRecords` | 버전 2 → 3 단계에서 잠깐 만들고 `sp_work_meta`로 이름을 바꾼다 |

## 메모리에 있는 것

DB 엔티티가 아니다. 사이드카나 에이전트가 재시작하면 사라진다.

| 무엇 | 하위 영역 | 코드 위치 | 상세 |
|---|---|---|---|
| 레인 인계 기억 (`request_id` → 접수 번호, 최대 256) | 레인·인계 | `session_work_lane.go` `monitorLaneClient.remember`·`replay`, `askedRequest` | [스케줄·레인 인계·승인 알림 (메모리)](../data.md#스케줄레인-인계승인-알림-메모리) |
| 배정을 실은 인계 (접수 번호 → `workAssignment`) | 레인·인계 | `monitorLaneClient.rememberAssignment`·`assignmentFor` | 같음 |
| 예약 | 스케줄러 | `scheduler.go` `scheduler` | 같음 |
| 작업자 접수 색인 | 결과 수거 (에이전트 프로세스에 산다) | `session_work_remote_receipt.go` `workerReceiptIndex` | [작업자 접수 색인](interfaces/results.md#작업자-접수-색인) |
