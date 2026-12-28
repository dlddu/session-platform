# sp_work_task_book 퇴역 — 플랫폼↔소비자 계약 (초안, 구현 중)

- 플랫폼 기준 main: `8b7576a8c4ee9553240de2ffe4b49d91c42619c0` (배포 `91ca1977a26992d6bad47710bcf0e0d125ea45e8`와 Go 코드 동일)
- 소비자 기준: `dlddu/plugin-marketplace@54b8a171f9f84fc6a908a90206b9d8c882245854`, 브랜치 `retire-task-book-consumer`
- 이 문서는 소비자가 fixture 를 핀할 수 있도록 **확정분을 먼저** 싣는다. 미확정은 「열린 결정」에 모았다.

## 1. 퇴역하는 것

| 대상 | 처리 |
|---|---|
| 표 `sp_work_task_book` | 퇴역. 다른 이름의 범용 JSON 기장으로 재도입하지 않는다(#260 금지) |
| 도구 `task_book_get` | `tools/list` 에서 빠지고, 부르면 퇴역 안내로 거절 |
| 도구 `task_book_put` | `tools/list` 에서 빠지고, 부르면 퇴역 안내로 거절. **조용히 성공하며 버리지 않는다** |
| `stage` · `owner` 칸 | 읽는 코드 없음(왕복만) → 퇴역 |
| `details` 의 플랫폼 미사용 키 | 퇴역 |

**새 표는 만들지 않는다.** 아래 §2 가 전부 기존 전용 구조다.

## 2. 대체 조회 위치 — 소비자 질문 3건에 대한 답

### 2-1. review·완료·dispatch 의 CAS 인자 — **변경 없음**
`book_version` 은 `sp_work_task_book` 이 아니라 **별도 표 `sp_work_task_guard`** 가 들고 있다
(`data-plane/cmd/agent/session_work_guard.go:51`). 따라서 퇴역 후에도:

- `task_get` 응답의 `turn_version` · `book_version` — **그대로 유지**
- `turn_dispatch` 의 `expected_turn_version` · `expected_book_version` — **그대로**
- `monitor_round_intent` 의 `task_version` · `expected_turn_version` · `expected_book_version` — **그대로** (이 도구는 2026-12-17 에 퇴역했다)
- `task_review_*` · `task_put` 의 `expected_version` — **그대로**

→ 소비자 fixture 에서 CAS 인자 변경 없음.

### 2-2. 기접수 원영수증 회수 — **기존 경로**
원접수 영수증은 `sp_work_turn_admin.ticket`(+ `worker_ended_at`)에 있고, 수거는 `turn_collect`.
`task_book` 은 이 경로에 관여하지 않는다. 재발송 불수락 증거도 `details.round_nonacceptance` 대신
**기존 `sp_work_round_retry` + `turn_admin` 영수증**으로 판정한다(실측 `round_nonacceptance` 키 0개 →
이관 대상 없음, 기능 유지).

### 2-3. 열린 검토 — **실제 turn + guard/decision 기준**
`details.$.review` 대신:
- 검토 중 여부: `sp_work_tasks.status='review'`
- 걸린 질문·선택지: **그 작업의 실제 열린 turn**(`turn_list`, `task_get.latest_turn`)
- 답변 확정: `sp_work_review_answer_decision`
- 사람의 제출: `sp_work_turn_origin`(origin `review_answer`)

실측 현재 reviewer 상태 1건은 위 조합으로 표현 가능. 과거 review JSON 11 / review_history 21 은
**산 소비자가 없는 과거 메모**라 보전하지 않는다.

### 2-4. 직접 진행 — `sp_work_direct`
`details.$.direct_execution` 폴백 제거. 실측 `direct_execution` 41건 중
**`sp_work_direct` 에 미등록인 old held 는 0건** → 전부 공식 표로 표현 가능.

### 2-5. 작업자 수거 매칭 — `task.session_id` · `turn_admin.operation_target`
`verifyWorkerResults` 의 `json_each(b.sessions)` 분기 제거.
**단, 실측 27건의 (task,session) 연결이 어느 쪽과도 맞지 않는다** → §4 차단 대상.

## 3. 전환 순서 · 혼용 경계 · 종료 조건

1. **플랫폼 런타임 먼저** — 위 §2 경로로 전환. 이 단계에서 `task_book_get/put` 은 아직 산다(구 소비자 보호).
2. **소비자 전환** — 스킬이 §2 경로를 읽고, '부모 확인' 메모 쓰기를 중단.
3. **슬롯 전환(per-slot)** — 사전 inventory → 분류 → 온라인 사본 → apply 트랜잭션 → 표 제거.
4. **종료 조건**: 해당 슬롯이 3단계를 마친 시점부터 그 슬롯의 `task_book_get/put` 은 **퇴역 거절**.
   전환 전 슬롯에서는 종전대로 동작한다. 즉 **거절은 슬롯 단위로 켜지고**, 구 소비자가
   「썼다」는 거짓 성공을 받는 구간이 없다.

## 4. 슬롯별 사전 점검에서 차단하는 것 (행 단위 사유)

apply 전에 아래가 남아 있으면 **그 슬롯만** 변환을 거절하고 사유를 행 단위로 보고한다.

| 유형 | 실측 | 사유 |
|---|---|---|
| 어느 공식 관계와도 맞지 않는 (task,session) 연결 | **27** | 수거 판정 근거가 사라질 수 있음 |
| 스킬이 쓰는 approval 키 | **108** | 플랫폼에 reader 없음 → 소비자와 공동 판정 필요 |
| preservation 키 | **31** | 동일 |

→ 이 세 가지는 **플랫폼이 임의로 버리지 않는다.** inventory 가 드러내고, 소유자/소비자가 판정한다.

## 5. 백업·원자성

SQLite 는 **쓰기 트랜잭션 안에서 VACUUM 할 수 없다.** 따라서: 정상 온라인 사본(`VACUUM INTO`) →
사본 `integrity_check` + 원본/사본 대조 → **별도 apply 트랜잭션**에서 쓰기 경합 감지·재검증 후 적용.
기존 슬롯에 저장된 트리거 `sp_work_review_preserves_offer` 본문이 `sp_work_task_book` 을 JOIN 하므로,
apply 트랜잭션이 **트리거를 같은 원자 단위에서 재작성**한다. 검증 없는 전 슬롯 자동 DROP 없음.

## 6. 열린 결정 (소비자 확인 필요)

- §4 의 108 approval / 31 preservation 을 **어디로** 옮길지, 혹은 소비자가 자기 쪽에서 들지.
  플랫폼은 새 범용 기장을 만들지 않으므로, 플랫폼에 남기려면 **용도가 하나인 좁은 관계**여야 하고
  그러려면 정확한 소비처·필드가 필요하다 → 소비자 답변 대기.
