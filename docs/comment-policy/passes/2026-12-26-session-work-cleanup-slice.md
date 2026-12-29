# 2026-12-26 주석 필요성 판정 패스 — 세션 정리·부모 답 기록 슬라이스

## 범위

원장 L 표면 3행 / 주석 54줄 (제거 3 · 유지 51).

정의 「판정 슬라이스」 의 400줄 예산 안이지만 미판정 풀 가운데 **열린 형제 task 의 PR 이 원장 행을 `완료` 로 올리지 않았고, 그 행의 파일을 고치는 열린 PR 도 없는** 몫만 가져왔다.

| 원장 행 | 파일 | 주석 줄(판정 전) | 지문(판정 전) |
| --- | --- | ---: | --- |
| L | `data-plane/cmd/agent/session_work_reply_record.go` | 16 | `93be19e44818` |
| L | `data-plane/cmd/agent/session_work_session_cleanup.go` | 34 | `d4069ea8b112` |
| L | `data-plane/cmd/agent/session_work_session_cleanup_test.go` | 4 | `e2fd5026a621` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `data-plane/cmd/agent/session_work_session_cleanup.go` — 파일 머리 주석 | 작업이 끝났다는 사실과 그 작업의 세션을 지운다는 사실은 별개다 — 여기서는 아무 작업 상태도 바꾸지 않고, 상태 쓰기도 정리 대기를 하지 않는다. |
| 2 | `data-plane/cmd/agent/session_work_session_cleanup.go` — `cleanupRecheckDefault` 상수 · `BlockedBy` 필드 | 기본 재확인 시간이 왜 7일인지(어떤 세션도 영구히 남지 않게 하려는 것)와 `BlockedBy` 가 지금 삭제를 막는 이유를 담은 값인지를 말해 준다 — 값만 보면 두 판단의 근거가 사라진다. |
| 3 | `data-plane/cmd/agent/session_work_session_cleanup.go` — `workSessionCleanupDDL` · `workSessionRelationsSQL` | 쌍의 행은 누군가 행동한 뒤에만 생기고, 디스패치 대상이 세션이 아닐 수도 있어 그 쌍은 생존 세션 목록과 절대 맞지 않는다 — 스키마와 조회문만으로는 이 두 사실이 드러나지 않는다. |
| 4 | `data-plane/cmd/agent/session_work_session_cleanup.go` — `runSessionCleanup` · 세션 목록의 빈 필드 검사 | control plane 에 묻는 두 요청을 호출자의 거래 밖에서 해야 하는 이유(그 거래가 슬롯의 유일한 연결을 쥐고 있다)와, 목록 필드가 없는 답을 빈 목록으로 읽으면 안 되는 이유를 말한다. |
| 5 | `data-plane/cmd/agent/session_work_session_cleanup.go` — `settleDeletedSessions` · `cleanupPending` 되돌림 · `requireDeletableSession` · `answerUnlistedSession` | 목록은 이 호출자의 테넌트만 보여 준다 — 세션이 목록에 없다는 사실만으로 삭제 확정이나 "삭제됨" 으로 읽으면 안 되고, 목록에 다시 오른 것은 옛 id 로 복구됐다는 뜻이다. |
| 6 | `data-plane/cmd/agent/session_work_session_cleanup.go` — 답 기록 · 거래 유지 · `requireRestingSession` | 답이 기다리지 않더라도 기록은 남겨야 하고, 확인과 삭제 사이에 이 세션으로 새 턴이 배정되지 않게 거래를 붙들어야 하며, 스냅샷은 읽기 자체를 거부하므로 그 예외를 둔다 — 동시성·순서 계약이라 코드 형태만으로는 알 수 없다. |
| 7 | `data-plane/cmd/agent/session_work_reply_record.go` — `parentReplyRecord` · `parentReplyFiles` | 기록이 티켓 책이 아니라 상태 트리에 사는 이유(재시작 뒤 티켓 책이 비고, 묶이지 않은 요청은 나중에야 드러난다)와 티켓이 숫자를 얻으면 문자 정렬이 무너지므로 `<run>-<number>` 를 newest-first 로 모으는 이유를 말한다. |
| 8 | `data-plane/cmd/agent/session_work_reply_record.go` — `couldAnswer` · `closeCarriedRequest` · `carrierOf` | 이 함수는 답이 무엇을 뜻하는지 판단하지 않고 "이 요청의 답일 수 없는" 경우만 막으며, 다른 회차의 수집 결과가 답이어도 나간 지시문이 그 요청을 이름해야 하고, 작성자가 쓴 설명은 완결 근거가 되지 못한다 — 경계가 코드만으로는 불명확하다. |
| 9 | `data-plane/cmd/agent/session_work_session_cleanup_test.go` — `cleanupPlane` 스탠인 · `session_recover` · 목록이 삭제 확정을 정한다 | 스탠인이 어느 시스템의 대역인지(K3s MCP 뒤쪽 control plane), 복구가 어느 도구로 일어나는지, 답이 유실됐어도 목록이 삭제 확정을 정하는 이유를 시험이 무엇을 검증하는지 알 수 있게 한다. |

## 제거 목록

| # | 주석 | 이미 그 내용을 말하는 곳 |
| --- | --- | --- |
| 1 | `upsertSessionCleanup` 의 doc 주석 | 함수 이름 `upsert` 와 바로 아래의 `INSERT OR IGNORE` — 뒤따르는 갱신이 평범한 `UPDATE` 인 사실은 코드에 그대로 보인다. |
| 2 | `readSessionCleanup` 의 doc 주석 | 함수 이름 `readSessionCleanup` 과 호출 경로 — `task_get` 이 이 함수로 그 작업의 정리 결정을 읽는다. |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 코드 파일의 실행 코드·단언·시험 입력은 한 줄도 바뀌지 않았다(제거 3줄은 전부 주석이다) — 코드 동작과 시험 입력이 변하지 않는다.
