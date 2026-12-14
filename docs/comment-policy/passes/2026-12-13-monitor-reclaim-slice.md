# 2026-12-13 · monitor-reclaim-slice

> `dlddu/session-platform`@main `556443a`(#405) 기준 L 표면 1개 행의 주석 필요성 판정 기록이다.
> 판정 대상 14줄 → 제거 2줄 · 유지 12줄. 제거 사유는 「코드 재진술」과 「커밋 이력 재진술」 둘뿐이고,
> 나머지는 필요 사유를 한 문장으로 댈 수 있어 유지했다. 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

## 제거 목록 (2줄)

| 범위 | 제거한 것 | 이유 |
|---|---|---|
| `data-plane/cmd/agent/monitor_reclaim.go` | 회수 클레임 표 설명의 첫 문장(`keeps one claim per reclaimed pod UID`) | `workReclaimClaimDDL` 이라는 이름과 DDL 의 `uid TEXT PRIMARY KEY` 가 이미 말하는 코드 재진술이다 — 무엇이 보장되는지는 코드에 그대로 남는다. |
| `data-plane/cmd/agent/monitor_reclaim.go` | `Until version 10 these rows sat beside the write replies under the key monitor-pod/<UID>;` | 버전 10 이전의 표 배치가 왜 그랬는지를 되짚는 커밋 이력 재진술이다 — git 이력에 남아 있고 코드 형태에서는 복원되지 않으므로 필요 사유가 아니다. |

남은 마지막 문장은 앞 문장을 지우면 대역이 끊기므로 자기 자신만 가리키게 다시 썼다 —
`A reclaim claim is a pod's outcome, not a tool's answer, so it has its own table.`

## 유지 목록 (12줄)

| 범위 | 필요 사유 |
|---|---|
| `data-plane/cmd/agent/monitor_reclaim.go` — 회수 클레임 표를 따로 두는 이유 | 회수 클레임은 도구 응답이 아니라 파드의 결과이므로 별도 표에 둔다는 결정은 표 이름과 열 이름만으로는 복원되지 않는다 — 이 표를 도구 응답 캐시에 합치는 사람이 틀린 판단을 한다. |
| `data-plane/cmd/agent/monitor_reclaim.go` — `canReclaim` 이 raw SQL 스위치를 보지 않는 이유 | 모니터 레인이 원시 SQL 디버그 스위치를 보지 않는 것은 부모(슬롯의 관리자)가 raw 로 쓴 행을 도구 응답만큼 신뢰한다는 결정이지 누락이 아니다 — 조건이 빠진 코드 모양만으로는 결정을 복원할 수 없다. |
| `data-plane/cmd/agent/monitor_reclaim.go` — 클레임을 네트워크 호출 전에 커밋하는 이유 | 클레임을 먼저 커밋해야 충돌이나 응답 손실에도 durable 한 pending 클레임 하나가 남고 같은 호출을 다시 내지 않는다는 순서·크래시 계약은 코드가 말하지 않는다. |
| `data-plane/cmd/agent/monitor_reclaim.go` — 워커 턴을 자기 배정 기록과 대조하는 이유 | 뒤쪽 배정이 작업의 현재 SID를 바꿀 수 있어서 워커 턴을 **자기 배정 기록**과 대조해야 하고, 영수증과 끝 시각은 배정 기록에 있으며 수락 seq 와 final 은 턴에 있다는 사실은 스키마가 말하지 않는다. |
| `data-plane/cmd/agent/monitor_reclaim.go` — 결과 질문이 걸린 열린 턴을 보존된 것으로 세는 이유 | 결과에 대한 질문이 남아 있는 턴은 아직 끝나지 않았어도 보존된 것으로 세야 하고 그 근거는 `session_work_collect.go` 에 있다는 규칙을 코드가 말하지 않는다 — 종료 시각을 합치는 한 줄만으로는 의도가 실수인지 결정인지 복원되지 않는다. |

## 행별 집계

| 원장 행(범위) | 등재 줄 | 제거 | 유지 |
|---|---|---|---|
| `data-plane/cmd/agent/monitor_reclaim.go` | 14 | 2 | 12 |
| 합계 | 14 | 2 | 12 |

## 이전 기록 — 원장 결과 칸에서 옮긴 재측정 노트

원장 행의 결과 칸에 남아 있던 재측정·재판정 기록은 원장 형식(「원장에는 표와 「읽는 법」만 둔다」)에
맞게 이 패스로 옮긴다. 이 기록이 말하는 것은 **과거 판정**이다 — 옛 기준(복원 가능성)·개정 전
판정이라 현재 기준(필요 사유)의 판정 완료가 아니므로, 이번 패스가 위에서 새로 판정했다.

- 등록(2026-12-03) 시 첫 줄의 설명 — 중복 전송을 막기 위한 intent 커밋과 과거 열린 요청의 소유·종료 증거 대조를 설명한다.
- 2026-12-09 재판정(AC-N6 개정 — 원시 SQL 디버그 옵트인이 모니터 회수 도구를 거두지 않는다): 5→9줄. 더한 4줄은 `canReclaim` 이 raw SQL 스위치를 **보지 않는** 이유 — 부모가 슬롯의 관리자라 raw 로 쓴 행도 믿는다는 결정 — 로, 조건이 빠진 코드 모양만으로는 누락인지 결정인지 복원되지 않는다. 필요 — 판정 `완료` 유지.
- 2026-12-12 재판정(결과 관측을 걷고 수거로 — `turn_collect`, 스키마 버전 8): 9→11줄. `verifyTaskWorkerTurns` 머리 주석을 다시 썼다 — 작업자의 영수증·끝 시각은 배정 기록에, 수락 seq·final 은 턴에 있고, **결과 질문 때문에 아직 열린 턴도 보존된 것으로 센다**는 것. 쿼리의 종료 시각을 합치는 한 줄만으로는 열린 턴을 일부러 받아들이는 것인지 실수인지 복원되지 않는다. 필요 — 판정 `완료` 유지.
- 2026-12-13 재측정(매니저 작업 DB 쓰기 멱등성 용어 — 표 `sp_work_write_replies`·파드 회수 기록 `sp_work_reclaim_claims` 분리, 스키마 버전 10): 11→14줄, 판정하지 않았다 — 판정 칸 `—`.
