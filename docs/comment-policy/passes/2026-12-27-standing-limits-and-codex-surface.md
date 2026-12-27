# 2026-12-27 주석 필요성 판정 패스 — 대행 한도·codex 표면 슬라이스

## 범위

원장 L 표면 2행 / 주석 37줄 (제거 5 · 유지 32).

정의 「판정 슬라이스」 의 400줄 예산 안이지만 미판정 풀 가운데 **열린 형제 task 의 PR 이 원장 행을 닫지 않았고, 그 행의 파일을 고치는 열린 PR 도 없는** 몫만 가져왔다 — 그 몫이 이 37줄뿐이어서 예산을 채우지 못했다.

| 원장 행 | 파일 | 주석 줄 | 지문 |
| --- | --- | ---: | --- |
| L | `control-plane/test/e2e_codex_4_tool_surface_test.go` | 5 | `04e629a1b6c0` |
| L | `data-plane/cmd/agent/session_work_standing_test.go` | 27 | `b5d6d79dd6ab` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `control-plane/test/e2e_codex_4_tool_surface_test.go` · `execInAgent` 의 doc 주석 | 이 도우미가 워크로드 컨테이너를 이름으로 고정하는 이유는 codex 파드에는 사이드카가 있어서 API 서버가 기본 컨테이너를 고르지 못하기 때문이다 — 그 사실을 모르면 왜 `container=session` 을 넘기는지 알 수 없다. |
| 2 | `control-plane/test/e2e_codex_4_tool_surface_test.go` · 표면 검사 머리 주석 | 여기서 돌리는 것은 이미지 빌드가 돌린 것과 같은 검사를 살아 있는 파드가 부팅할 때의 HOME 에 대서 돌리는 것이다 — 파드가 시작할 때 다시 쓴 관리 설정을 읽어야 하므로 빌드본 사본을 검사하면 안 되는 이유가 코드에 없다. |
| 3 | `data-plane/cmd/agent/session_work_standing_test.go` · 픽스처 상수 머리 주석 | 이 픽스처의 한국어 한도 문구는 시험용으로 지어낸 것이므로 — 주석을 지우면 읽는 사람이 실제 정책 문구로 오인해 근거 없는 값으로 취급한다. |
| 4 | `data-plane/cmd/agent/session_work_standing_test.go` · `standingRecord` 의 doc 주석 | `standingRecord` 가 만드는 것은 검증된 원본 모양의 기록이고 `stated` 가 nil 이면 그 결정이 기록에서 통째로 빠졌다는 뜻이다 — nil 과 빈 목록을 구별하지 않으면 제거된 결정이 남아 있는 것으로 읽힌다. |
| 5 | `data-plane/cmd/agent/session_work_standing_test.go` · `seedStandingSlot` 의 doc 주석 | 이 도우미가 심는 세 행(자기 출처의 옛 행 · 같은 문장 경로의 독립 출처 행 · 출처도 경로도 없는 행)이 시험의 세 갈래를 각각 재는 재료다 — 심는 쪽과 단언 쪽의 짝이 코드에 없어 이 짝을 모르면 단언이 무엇을 확인하는지 알 수 없다. |
| 6 | `data-plane/cmd/agent/session_work_standing_test.go` · 옛 표 모양 주석 | 여기서 옛 표 모양을 다시 만드는 이유는 심는 행이 실제로 새 열 이전의 모양이어야 옛 생성기 행이라는 전제가 성립하기 때문이다 — 모양이 그대로면 전제와 무관한 표를 심는다. |
| 7 | `data-plane/cmd/agent/session_work_standing_test.go` · 같은 경로·다른 출처 행 주석 | 두 번째 행은 같은 문장 경로에 다른 출처로 심는 것이고 그래서 경로만 보고 같은 결정으로 오인하면 안 된다 — 심는 쪽과 단언 쪽이 같은 경로를 쓴다는 사실을 알아야 출처별 처리를 구분할 수 있다. |
| 8 | `data-plane/cmd/agent/session_work_standing_test.go` · 빈 경로·무출처 행 주석 | 세 번째 행은 경로도 출처도 비어 있어서 출처를 특정할 수 없는 경우를 다루는 것이다 — 경로가 없다는 사실이 곧 출처가 없다는 뜻인 것을 모르면 이 행이 무엇을 재는지 알 수 없다. |
| 9 | `data-plane/cmd/agent/session_work_standing_test.go` · `convertStandingSlot` 의 doc 주석 | 이 도우미는 관리자 작업 DB의 기동 경로를 한 번 실제로 돌려 재개된 슬롯을 돌려준다 — 뒤의 모든 단언이 재개된 DB를 보게 되는 이유가 코드에 없다. |
| 10 | `data-plane/cmd/agent/session_work_standing_test.go` · 관측 기록 블록 | 옛 생성기 행이 검증된 기록의 수정·삭제·철회 뒤에도 현재로 읽히던 근거를 `c6d005d1` 에서 잰 관측(731건)이고 철회 시각 없는 행이 철회된 행 옆에 붙던 사례가 이 시험이 지키는 실패 양상이다 — 관측과 커밋 없이는 왜 세 갈래를 따로 보는지 알 수 없다. |
| 11 | `data-plane/cmd/agent/session_work_standing_test.go` · 다른 출처·무출처 갈래 머리 주석 | 이 시험이 지키는 것은 같은 문장 경로에서도 출처가 다르면 그 결정의 값과 효과가 남고 출처가 전혀 없는 행은 어느 쪽으로도 추정되지 않는다는 두 가지다 — 둘 다 단언만으로는 무엇을 보장하는지 알 수 없다. |
| 12 | `data-plane/cmd/agent/session_work_standing_test.go` · 재시도 뒤 중복 주석 | 중복 검사는 `convertStandingSlot` 가 이미 안에서 한 번 더 수행한 재시도까지 포함한 행을 본다 — 그 재시도 결과를 따로 보지 않으면 재시도가 만든 중복을 놓친다. |
| 13 | `data-plane/cmd/agent/session_work_standing_test.go` · `standingJSON` 의 doc 주석 | 기대 기록을 구현의 포맷 함수가 아니라 시험 픽스처 자신의 인코딩으로 만드는 이유는 구현이 틀려도 기대값이 같은 형태로 만들어지도록 하기 위해서다 — 같은 인코딩을 쓰면 구현의 버그가 기대값에 함께 번진다. |

## 제거 목록 — 5줄

| 자리 | 댄 사유 | 지운 이유 |
| --- | --- | --- |
| `session_work_standing_test.go` · 재시도 단언 앞 | 없음 | 바로 아래 단언이 재시도 결과의 단계를 같은 말로 검사한다. |
| `session_work_standing_test.go` · 첫 한도 단언 앞 | 없음 | 아래 단언이 첫 한도가 여전히 현재로 읽히면 실패시키며, 철회 형태에서는 첫 한도가 현재라는 예외까지 코드에 담겨 있다 — 주석은 그 예외를 빠뜨린 채 항상 그렇다고 말하므로 읽는 사람을 잘못된 쪽으로 이끈다. |
| `session_work_standing_test.go` · 철회 시각 단언 앞 (2줄) | 없음 | 아래 두 단언이 철회 시각이 정확히 하나인지만 검사한다. |
| `session_work_standing_test.go` · 과거 읽기 단언 앞 | 없음 | 아래 단언이 옛 문장이 `superseded` 로 표기되는지 검사한다 — 주석은 이를 「past」 라고 해 실제 표기와 다른 이름을 말하고 있다. |

## 검증

- `python3 scripts/check_comment_policy.py` — rc=0, `OK: 규칙 R1~R6 위반 없음`
- `git diff --name-only origin/main..HEAD | python3 scripts/review-policy/judge.py --policy docs/review-policy.md` — rc=0, 수동 승인 케이스 미접촉
