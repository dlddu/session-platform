# 20차 판정 패스 — 선택지 스키마 시험 · 옛 턴 검토 회귀 (2026-12-25 재계획)

이 패스가 판정한 범위는 **2개 행 · 8줄**이다 — `data-plane/cmd/agent/session_work_choice_schema_test.go`(2줄)
와 `data-plane/cmd/agent/session_work_review_older_turn_test.go`(6줄)다. 원장 L 표의 판정 칸이 `—`이었던 행들 가운데
**열린 PR이 그 파일을 건드리지 않고, 같은 원장 행을 열린 형제 task의 PR이 이미 `완료`로 올리려 든 것도 아닌 행**만 골랐다.

> **재계획 (2026-12-25).** 이 패스는 2026-12-12(12행 394줄)·2026-12-14(5행 310줄) 두 차례에 걸쳐 같은 축
> (세션 작업 work 뷰·기록·HTTP 표면)으로 계획·준비됐고, 리뷰에서 「지금 그대로 머지할 수 없다」로 거부됐다 —
> base가 뒤처져 `mergeable_state=dirty`였고, 완료 기준의 행 값이 낡았으며, 열린 PR 파일 겹침을 잘못 세었다.
> 그 사이 대상 레포 `main`은 `b1b802a`까지 앞서 갔고 열린 PR은 142건이 되었다.
> **이번 판정 범위는 2행 8줄**이다 — 이전 슬라이스가 잡았던 5행 가운데 4행은 **열린 형제 PR이 같은 원장 행을
> `완료`로 올리려 든다**거나 **그 파일을 다른 열린 PR이 실제로 고친다** 해서 이 패스에서 뺐다
> (아래 「다른 주체에 넘긴 행」).

## 판정 절차

정책의 필요성 시험 그대로다 — 각 주석에 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나
그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」를 묻고, 예라면 그 결과를 한 문장으로 적어
이 패스의 유지 목록에 남겼다. **사유를 못 대면 지웠다.**

사전 제외는 두 가지였다 — 열린 PR이 같은 파일을 고치는 행, 그리고 **같은 원장 행을 열린 형제 task의 PR이 이미
`완료`로 올리려 든 행**. 파일이 실제로 겹치는 경우와 형제 PR이 실제로 그 행을 들고 있는 경우만 뺐고,
판단이 어려운 주석·원장 충돌은 좁히는 사유가 아니다. 뺀 행은 원장 판정 칸이 `—`로 그대로 남는다.

## 걷은 것 — 2건, 순 제거 4줄

| 자리 | 이미 말하는 곳 | 판정 |
| --- | --- | --- |
| `session_work_choice_schema_test.go` 의 「A turn write carries the same shape only to clear it …」 2줄 | 같은 패키지 `session_work_choices.go` 의 `workChoicesSchemaDescribed` doc — 「Turn writes carry it only to clear; task_review_open is the writer」 | 제거 — 사본을 지우고 정본을 가리키는 포인터 1줄만 남김 |
| `session_work_review_older_turn_test.go` 의 `reviewOnOlderTurn` doc 3줄 중 3행째 — 「the answers to the reviews before it and an ended result turn come after that turn」 | 바로 아래 두 개의 `INSERT INTO sp_work_turns` — 앞선 검토에 보낸 답·끝난 결과 턴을 넣는 코드 | 제거 — 코드 재진술(사본) |
| `session_work_review_older_turn_test.go` 의 `TestAnAnsweredReviewIsNotOfferedAgain` doc 3줄 중 1~2행 — 「A task put back to review without a question still carries its answered review as the open subject」 | 테스트 이름과 테스트 안의 `UPDATE sp_work_tasks SET status=? … workStatusReview` | 제거 — 코드 재진술(사본) |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장 (4줄)

| 자리 | 왜 유지인가 |
| --- | --- |
| `session_work_choice_schema_test.go` 의 포인터 1줄 | 이 배열을 **누가** 쓸 수 있는지는 정본 `workChoicesSchemaDescribed` doc에 있고, 여기 남긴 한 줄은 그 정본을 가리키는 포인터다 — 사본만 지운다 |
| `session_work_review_older_turn_test.go` `reviewOnOlderTurn` doc 2줄 | 이 도우미는 **최신 턴 검사를 통과하지 못한 이미지**(검토 질문이 옛 턴에 있고 그 뒤에 답·결과 턴이 있는 슬롯)를 만들어, 그 이미지를 읽는 경로의 회귀를 재현한다 |
| `session_work_review_older_turn_test.go` `TestAnAnsweredReviewIsNotOfferedAgain` doc 2줄 | 답받은 검토를 다시 제시하면 **사람이 이미 내린 결정을 한 번 더 묻게 된다** — 그래서 다시 제시하지 않는 것을 확인한다 |

## 다른 주체에 넘긴 행

| 원장 행 | 건드리는 열린 PR | 넘긴 근거 |
| --- | --- | --- |
| `session_work_http.go` 73줄 `667c94e4e01d` | #514 (`rct_20261216-0001` · planned) · #572 | #514 head 원장이 이 행을 `완료`로 올려 놓았고, #572가 이 파일을 실제로 고친다 |
| `session_work_records.go` 50줄 `e75ddf25a113` | #376 (`rct_20261125-0001` · planned) · #409 (`rct_20261203-0001` · planned) · #492 (`rct_20261215-0002` · review_rejected) | 세 PR의 head 원장이 이 행을 `완료`로 올려 놓았다 — #409가 이 파일도 고친다 |
| `session_work_open_decision.go` 21줄 `4bba67dc30b0` | #409 · #444 (`rct_20261209-0002` · planned) · #495 (`rct_20261216-0001` · planned) | 세 PR의 head 원장이 이 행을 `완료`로 올려 놓았다 |
| `session_work_views.go` 174줄 `cca81f57f71e` | #572 | #572가 이 파일을 실제로 고친다(+16/−1) — 이 행은 파일 겹침으로 뺐다 |
| `session_work_views_test.go` 47줄 `fc45c06f4267` | #376 | #376 head 원장이 이 행을 `완료`로 올려 놓았다 |

그 밖의 미판정 행(원장 L 표 422행 · 19,679줄 기준)은 이 패스에서 다루지 않는다 — 대부분은 열린 형제 task의 PR이
원장 행을 `완료`로 올리려 든 상태이고, 나머지는 파일이 겹치는 열린 PR이 있어 다음 패스가 가져간다.
