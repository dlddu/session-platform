# 2026-12-20 세션 작업 직접 선택·대기·완료 기록 축 주석 필요성 판정

task: `rct_20261121-0001` (reconciler · `tbm_session-platform-comment-necessity`)
범위: `data-plane/cmd/agent/` 의 세션 작업 축 7행 · 판정 대상 주석 **390줄**
결과: **제거 11줄 · 유지 379줄** (7행 모두 `완료`)

## 범위

| 원장 행 | 범위 | 판정 전 | 판정 후 | 지문 |
| --- | --- | ---: | ---: | --- |
| L:2026-12-15(#284) | `data-plane/cmd/agent/session_work_completion_record_test.go` | 41줄 | 38줄 | `28d3b81d247b` |
| L:2026-12-03(#290) | `data-plane/cmd/agent/session_work_direct_test.go` | 93줄 | 92줄 | `7fa0f9221328` |
| L:2026-11-19(#291) | `data-plane/cmd/agent/session_work_guard.go` | 46줄 | 46줄 | `69027e9e2120` |
| L:2026-11-25(#296) | `data-plane/cmd/agent/session_work_lane_test.go` | 75줄 | 72줄 | `9b3eda956e90` |
| L:2026-12-15(#310) | `data-plane/cmd/agent/session_work_qualifier_completion_test.go` | 43줄 | 43줄 | `de91e9eeb703` |
| L:2026-12-14(#327) | `data-plane/cmd/agent/session_work_round_maintenance_test.go` | 53줄 | 52줄 | `b677dc37e5d9` |
| L:2026-12-15(#334) | `data-plane/cmd/agent/session_work_session_hold.go` | 39줄 | 36줄 | `a53e48dbf305` |

## 제거 목록 (11줄)

| 자리 | 원래 주석 | 판정 근거 (불필요 유형) |
| --- | --- | --- |
| `session_work_lane_test.go` · `newLaneTestDB` doc | `newLaneTestDB is a slot's database with both lanes' callers available.` | 선언 재진술 — 시그니처(`(*managerWorkDB, workCaller, workCaller)`)가 그대로 말한 것을 옮겨 적은 것. Go 관례상 최소 doc의 수준을 넘지 않는다. |
| `session_work_lane_test.go` · `TestParentLaneCannotWriteTheRecords` 「Nothing was written」 단언 | `Nothing was written.` | 코드 재진술 — 바로 아래 단언(`task_get` 결과가 비어 있음)이 같은 말을 한다. |
| `session_work_lane_test.go` · `mcpCall` doc | `mcpCall is one tools/call against a lane's MCP address over HTTP.` | 선언 재진술 — 시그니처(URL·도구 이름·인자)를 옮겨 적은 것. |
| `session_work_round_maintenance_test.go` · `maintenanceCall` doc | `maintenanceCall is one operator call, the way an exec into the pod makes it.` | 선언 재진술 — HTTP 호출 헬퍼의 이름을 옮겨 적은 것. |
| `session_work_completion_record_test.go` · `workTaskFieldsOf` doc | `workTaskFieldsOf is the task as task_put wants it, at one status.` | 선언 재진술 — 시그니처(`id, status`)가 그대로 말한 것을 옮겨 적은 것. |
| `session_work_completion_record_test.go` · `reviewOpenOf` doc | `reviewOpenOf is the decision this task is waiting on, read from the relation the decisions live in.` | 선언 재진술 — 반환값(열린 결정·존재 여부)이 그대로 말한 것을 옮겨 적은 것. |
| `session_work_session_hold.go` · `workSessionHold` doc 첫 줄 | `workSessionHold is one preserved relation as a reader gets it.` | 선언 재진술 — 타입 이름과 첫 문장이 같은 말이다. |
| `session_work_session_hold.go` · `readSessionHolds` doc | `readSessionHolds answers the relations held against one task.` | 선언 재진술 — 시그니처(작업 id → 관계 목록)가 그대로 말한 것을 옮겨 적은 것. |
| `session_work_direct_test.go` · `TestDirectMovesOneTasksWritesAndLeavesEveryOtherAlone` 「The parent now writes the selected task」 단언 | `The parent now writes the selected task.` | 코드 재진술 — 바로 아래 단언(부모 레인이 쓰기 성공)이 같은 말을 한다. |

## 유지 목록 (379줄 · 묶음마다 필요 사유 한 문장)

| 묶음 | 범위 | 유지 줄 | 필요 사유 (한 문장) |
| --- | --- | ---: | --- |
| A. 직접 선택 단일성 계약 | `session_work_direct_test.go` 92줄 전체 | 92 | 선택 하나가 쓰는 권리를 부모 레인으로 옮기는 단일성 계약(AC-N17)이라, 그 계약이 어디까지인지 코드만으로는 보이지 않아 필요한 주석은 남긴다. |
| B. 대조·교환(compare-and-swap) 카운터 | `session_work_guard.go` 46줄 전체 | 46 | 두 부모가 같은 버전으로 동시에 성공해 승자의 승인 범위를 덮어쓴 실제 재현 사례가 있어, 카운터 분리의 이유가 남지 않으면 같은 버그가 되살아난다. |
| C. 레인 표면 분리 | `session_work_lane_test.go` 남은 72줄 | 72 | 모니터·부모 레인의 권한 분리가 도구 목록과 권한 검사의 두 층에서 다르게 발현하므로, 어느 호출이 어느 레인 소속인지 읽는 사람이 바로 알 수 있어야 한다. |
| D. 유지보수 경로 | `session_work_round_maintenance_test.go` 남은 52줄 | 52 | 백업·적용 경로가 옛 로스터를 언제 지우고 언제 멈추는지(증거 재검증)가 운영 판단의 근거이므로 남긴다. |
| E. 한정자·완료 판정 | `session_work_qualifier_completion_test.go` 43줄 | 43 | 신원 8필드가 일치해도 의미는 같지 않아 Narrowing이 유실되었던 실패 사례를 다시 만들지 않으려면 그 경계가 필요하다. |
| F. 판정 기록·재시도 | `session_work_completion_record_test.go` 남은 38줄 | 38 | 판정 기록이 사람의 검토 답을 대신 답하지 않는다는 경계와 CAS·요청 키의 재시도 규칙이 코드에만 숨겨져 있지 않아야 한다. |
| G. 보존 관계(hold) | `session_work_session_hold.go` 남은 36줄 | 36 | 공식 기록이 설명하지 않는 (작업,세션) 관계를 보존하되 그것을 영수증으로 승격시키지 않는다는 계약이 전제되어야 한다. |

## 이후의 증분 재판정

(없음 — 이번 패스에서 제거한 주석을 되돌리지 않는다.)
