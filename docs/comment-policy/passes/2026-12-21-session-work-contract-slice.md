# 2026-12-21 판정 패스 — 세션 작업 계약·회귀 표면 10행 394줄 (제거 20 · 유지 374)

대상 범위: 원장 L 표의 10행 — `data-plane/cmd/agent/` 의 세션 작업 계약·회귀 표면
(`session_work_guard.go` · `session_work_records.go` · `session_work_completion.go` ·
`session_work_completion_record.go` · `session_work_review_carry.go` ·
`session_work_views_test.go` · `session_work_book_converted_test.go` ·
`session_work_qualifier_completion_test.go` · `session_work_decision_keys_test.go` ·
`session_work_book_maintenance_test.go`).

판정 전 394줄(10행) · 제거 20줄 · 유지 374줄. 코드의 동작은 한 줄도 바꾸지 않는다(주석만).

## 제거 목록 (20줄)

| 파일 | 제거한 주석 | 이미 말하는 곳 |
| --- | --- | --- |
| `session_work_book_maintenance_test.go` | `// (1) Preflight writes nothing and names the slot and the target.` | 바로 아래 `o.preflight()` 호출과 `preflight did not name this slot` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (2) A new consistent copy, in its own run directory.` | 바로 아래 `o.backup()` 호출과 `the copy is not on disk` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (3) Apply. One transaction carries, replaces the triggers, re-checks and drops.` (2줄) | 바로 아래 `o.apply(runID)` 호출과 `apply = %d %v` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (4) The facts are readable through the ordinary product read, on the lane that already makes it before it acts.` (2줄) | 바로 아래 `mustWork(t, s, "task_get", ...)` 호출과 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (5) The slot still works, and the retired calls are over.` | 바로 아래 `task_list`·`taskBookGetTool` 호출과 두 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (6) Reopened, the slot stays converted and the run reads back.` | 바로 아래 슬롯 재열기와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (1) Eight exclusions, each once, on this record's own action/target/source — including the three that are nowhere in the body, and no extra copy for the five that are.` (3줄) | 바로 아래 `approval.excludes` 집계 루프와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (2) Two constraints as limits, one publication scope as a scope.` | 바로 아래 `approval.constraints` 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (3) The repo narrowing applies to this record's statements, keeps the plural entries, and the nested merge qualifier is not lost.` (2줄) | 바로 아래 `jsonFieldEquals(one.Qualifiers, "repo", ...)` 루프와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (4) The sibling action's exclude is its own and is not mixed in.` | 바로 아래 `approval.<다른 action>.exclude` 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (5) The three previous boundaries are history, never current.` | 바로 아래 `approval.prior_limits` 등 세 경로 단언 — 코드 재진술 |
| `session_work_views_test.go` | `// before_turn_id with no value is "from the newest turn".` | 바로 아래 `read("...&before_turn_id=")` 호출과 `desc.Order != "desc"` 단언 — 코드 재진술 |
| `session_work_book_converted_test.go` | `// Until the owner converts it, the slot's bookkeeping is live and both lanes are offered it.` (2줄) | 바로 아래 `laneNames` 루프와 `is not offered its bookkeeping` 단언 — 코드 재진술 |
| `session_work_qualifier_completion_test.go` | `// Restart, then read both lanes' ordinary answer.` | 바로 아래 `upgraded.Close()` 와 재오픈 호출 — 코드 재진술 |

## 유지 목록 (374줄 — 묶음마다 필요 사유 한 문장)

### `session_work_guard.go` (46줄 · 전량 유지)

- **묶음 1 (파일 머리말)** — agreed task 의 version 은 task 가 옮길 때만 움직이므로 부모가 쓰는 두 가지(턴 쓰기·부모 장부)의 락으로 함께 쓸 수 없다(AC-N9). 이 분리는 코드만 보면 왜 다른 카운터가 필요했는지 드러나지 않는다.
- **묶음 2 (`workGuardTurn`/`workGuardBook`)** — 두 이름이 `sp_work_task_guard` 의 컬럼 이름이고 이 파일 밖에서 SQL 을 만들지 않으므로 호출자 입력으로 들어오지 않는다.
- **묶음 3 (`workGuards`)** — 한 번도 쓰이지 않은 슬롯에도 이름 붙일 카운터가 있어야 첫 쓰기자가 쥘 것이 생긴다.
- **묶음 4 (`swapWorkGuard`)** — WHERE 절이 기대값을 carries 하는 조건부 UPDATE 하나라 시험과 쓰기가 다른 쓰기자에게 갈라질 수 없다.
- **묶음 5 (`workGuardConflict`)** — 거부가 어느 두 숫자 중 하나가 움직였는지 말하지 않으면 부모가 무엇을 다시 읽어야 하는지 알 수 없다.
- **묶음 6 (`dropWorkGuard`)** — 퇴역한 id 는 다시 돌아오지 않으므로 카운터를 남겨두면 아무도 닿지 못하는 행만 남는다.

### `session_work_records.go` (50줄 · 전량 유지)

- **묶음 1 (파일 머리말)** — 원장 파일이 사라진 뒤에도 id 모양·오류 종류는 이 데이터베이스의 사실이므로 그 파일에 남지 않았다.
- **묶음 2 (`workID`)** — id 가 호출자 생성이라 모호한 첫 답을 같은 id 로 다시 시도할 수 있다.
- **묶음 3 (`workError`)** — 저장 오류가 SQL 이나 payload 를 실어가지 않는다는 규약은 코드에 없다.
- **묶음 4 (`workBookSession`)** — agreed task 가 session_id 하나만 가지는 것과 달리 세션 관계는 부모가 따로 남기는 기록이라 부모가 작업을 이어갈 수 있다.
- **묶음 5 (`workClock`)** — 도구 호출 밖의 쓰기 경로가 읽는 시계는 저장된 요청의 시각이 시험의 벽시계가 되지 않게 갈아 끼운다.
- **묶음 6 (`requestSafeInt`)** — JSON 리더가 값 그대로 옮길 수 있는 상한이라 그 위 값은 조용히 반올림되지 않고 거절된다.
- **묶음 7 (`dispatchIntended`/`dispatchDispatched`)** — 나갔던 사실을 지우면 나중 독자가 아무것도 나가지 않은 것으로 읽게 된다.
- **묶음 8 (`staleChoiceMessage`)** — 자체 코드(stale_choice)라 앱이 「이 화면은 낡았다」고 말하고 사람이 이미 친 글자를 지킬 수 있다.
- **묶음 9 (`newClaimToken`)** — 시각은 신원이 아니므로 두 부모가 같은 턴을 읽으면 같은 값을 들고turnstile 수 없다.
- **묶음 10 (`workViewCall`)** — 패널 읽기가 에이전트를 붙잡지 않게 짧게 두는 이유(사이드카가 정하는 문장 제한과는 별개).
- **묶음 11 (`maxWorkViewBytes`)** — 페이지 자체는 사이드카가 막고 이 한계는 자기 코드가 내지 않은 형태의 body 만 막는다.
- **묶음 12 (`workReporter`)** — 매니저 작업 DB 없는 워크로드 타입에 이것이 없다는 것이 「이 세션은 기록을 남기지 않는다」는 답의 경로다.
- **묶음 13 (`workViewLimit`)** — 범위 밖·숫자가 아닌 limit 을 조용히 잘라내지 않고 거절하므로 호출자가 자기가 asked 한 페이지를 받지 않는다.
- **묶음 14 (`workViewStatus`)** — 한 함수인 이유: 모든 뷰(작업·턴·저장된 검토 답)가 같은 거절을 같은 방식으로 분류한다.

### `session_work_completion.go` (20줄 · 전량 유지)

- **묶음 1 (파일 머리말)** — 모니터의 최신 완료 판정 행이 무엇을 인용하고 무엇에 근거했는지, 오래된 사본을 두지 않는 이유.
- **묶음 2 (`workCompletionVerdict`)** — 완료에 필요한 조건(`requireCompletionVerdict`)이므로 다른 book 쓰기와 구분되는 전용 필드다.
- **묶음 3 (`bookVerdict`)** — 옛 이름(`completion_check`)을 이미지가 먼저 읽으므로 새 이름이 없을 때 그대로 받는다.
- **묶음 4 (판정 본문)** — 어떤 수집 결과가 기준에 맞는지는 모니터의 판단이며 플랫폼은 사람이 고른 것으로 좁히지 않는다(2026-12-12).
- **묶음 5 (`requireCompletionVerdict`)** — verdic 가 남아 있다는 사실이 곧 아무도 되돌리지 않은 상태라는 뜻이라 행이 살아 있어야 완료로 갈 수 있다.

### `session_work_completion_record.go` (35줄 · 전량 유지)

- **묶음 1 (파일 머리말)** — 완료 판정을 전용 호출로 분리한 이유: 이전처럼 장부 쓰기 안에 넣으면 「작업이 끝났다는 판단」이 커서 진행이나 단계 기록과 구분되지 않는다.
- **묶음 2 (머리말)** — 검사는 그대로 두고 표면만 바꾼 것이 「완료의 의미」를 새로 정하지 않았다는 사실.
- **묶음 3 (머리말)** — 비교·교환 값이 `sp_work_task_guard` 의 `book_version` 이라 퇴역 뒤에도 살아 있고 `task_get` 이 옆에서 답한다.
- **묶음 4 (`taskCompletionVerdictTool`)** — 옛 `record.completion_verdict` 필드를 대체하는 호출이라는 사실.
- **묶음 5 (`putCompletionVerdict`)** — 교환을 먼저 해 거절된 판정이 카운터를 건드리지 않고 오래된 값을 든 호출자가 인수를 weigh 되기 전에 먼저 알게 된다.
- **묶음 6 (`requireJudgeableResult`)** — 두 경로가 갈라지지 않도록 한 곳에 모은 이유.
- **묶음 7 (판정 본문)** — 어떤 수집 결과가 기준에 맞는지 판단의 근거가 무엇인지(검토 답 포함)라는 사실.

### `session_work_review_carry.go` (35줄 · 전량 유지)

- **묶음 1 (파일 머리말)** — 검토 결정과 정산을 지금의 관계로 옮기는 일의 성격과 읽을 수 없는 행은 지어내지 않는 이유.
- **묶음 2 (`carryReviewSubjects`)** — 결정이 없던 슬롯도 「옮길 것이 없음」이 성공인 이유.
- **묶음 3 (`carryReviewSubjects`)** — 정산이 기록의 순서대로 옮겨져 「어떤 질문을 정산했나」가 뒤에도 남는 이유.
- **묶음 4 (절차 주석)** — 보존된 승인 제한을 먼저·따로 옮겨 멱등이 성립하는 이유.
- **묶음 5 (절차 주석)** — 공식이 설명하지 않는 관계도 같은 자리에 두는 이유.
- **묶음 6 (절차 주석)** — 이미 옮긴 슬롯은 그대로 두고 transaction 하나라 중간 상태가 남지 않는 이유.
- **묶음 7 (절차 주석)** — 열린 결정을 마지막에 옮겨 seq 가 정산 다음을 받는 이유.
- **묶음 8 (`carryReviewSettlements`)** — 각 정산이 닫은 결정과의 연결을 그대로 갖는 이유.

### `session_work_views_test.go` (46줄 · 유지)

- **묶음 1 (`workViewGet`)** — control plane 이 읽는 방식(loopback·GET 전용)으로 부르는 이유.
- **묶음 2 (페이지 모양)** — 서버 구조체를 재사용하지 않고 테스트에 선언해 응답에서 필드가 조용히 사라지는 것을 실패로 만드는 이유.
- **묶음 3 (AC-N9 읽기)** — 작업이 존재하지만 작업 내용(설명·완료 기준·턴)이 오지 않는 경우를 잡는 이유.
- **묶음 4 (턴 기록)** — 부모가 쓰는 순서(사람의 말→세션으로 보낸 것→돌아온 것→질문)를 그대로 재현하는 이유.
- **묶음 5 (두 선택지 질문)** — 지금은 review 밖에서 질문을 단 수 없어 옛 평문 턴 쓰기 모양으로 남긴 이유(AC-N13).
- **묶음 6 (턴 페이지)** — agreed 턴 필드를 일어난 순서대로 모두 싣는 계약.
- **묶음 7 (origin)** — 이 이미지가 쓴 턴에는 origin 이 없다는 사실이 읽기 쪽에서 어떻게 보이는지.
- **묶음 8 (404)** — 없는 슬롯의 작업은 빈 페이지가 아니라 404 여야 하는 이유(빈 페이지는 「아직 턴 없음」으로 읽힌다).
- **묶음 9 (루프백 밖)** — 슬롯의 작업 기록은 파드의 것이므로 loopback·GET 밖 요청은 거절된다.
- **묶음 10 (빈 턴)** — 턴이 하나도 없는 작업이 정상이라 0행 집계로 실패하면 안 된다.
- **묶음 11 (origin 이 남는 이유)** — origin 이 보존 사본이 아니라 소유된 기록인 이유가 되살아난 턴의 표시에 남는다.
- **묶음 12 (옮긴 턴)** — 원장에는 지시나 세션의 답을 남기지 않았으므로 옮긴 턴이 그것을 주장하면 안 된다.
- **묶음 13 (양끝 페이징)** — 최신 교환부터 보여 주는 독자가 한 번에 가장 최근 턴들을 받고 커서가 과거로만 걷는 이유.
- **묶음 14 (기본 순서)** — 기본이 오래된 순서이고 응답의 order 칸은 비어 있다는 사실.
- **묶음 15 (뒤로 페이징)** — 두 개씩 뒤로 갈 때 모든 턴을 정확히 한 번씩 방문하는 계약.
- **묶음 16 (커서)** — 커서가 페이지의 가장 오래된 턴이므로 다음 페이지가 그것을 반복하지 않는다.
- **묶음 17 (bound)** — 뒤쪽 bound 도 앞쪽과 같이 exclusive 다.
- **묶음 18 (양끝 동시 지정)** — 양끝을 함께 이름하면 해석하지 않고 거절하는 이유.

### `session_work_book_converted_test.go` (43줄 · 유지)

- **묶음 1 (`armBookTripwire`)** — 이름을 무효화해。产品 어디에서도 옛 테이블을 찾으면 실패하는 실제 탐지기를 세우는 이유.
- **묶음 2 (트리프와이어 자체)** — 이 검사가 안 울리면 아래 패스 전체가 아무도 지켜보지 않은 초록이 된다.
- **묶음 3 (변환된 슬롯)** — 두 lane 의 실제 표면으로 몰아 통과시킨 이유.
- **묶음 4 (전환 절차)** — 소유자의 경로로 전환한 다음 이름을 무장하는 순서.
- **묶음 5 (lane 목록)** — 퇴역한 쌍이 목록에서 빠지는 이유(보여 준 모델은 호출하니 목록엔 남고 답은 거부가 된다).
- **묶음 6 (거부 종류)** — 거부가 「테이블 없음」이나 lane 오류가 아니라 퇴역의 거부여야 하는 이유.
- **묶음 7 (사람이 읽는 본문)** — 목록·상세 본문이 쓴 그대로(개행까지) 돌아와야 하는 이유.
- **묶음 8 (보존 사실)** — 보존 사실이 권한이 아니어야 하는 이유(보존된 관계는 권한이 아니고 표식만 남는다).
- **묶음 9 (실제 검토)** — 질문·선택지가 사람에게 보이고 읽혀야 하는 계약.
- **묶음 10 (저장된 트리거)** — 보호가 공식 기록에서 오는 이유.
- **묶음 11 (옛 테이블 접근 없음)** — 전부 지난 뒤에도 옛 테이블을 찾지 않았다는 사실.
- **묶음 12 (두 슬롯 병존)** — 미전환 슬롯과 전환 슬롯이 각자의 계약을 지키는 이유.
- **묶음 13 (재시작)** — 재시작 뒤에도 각 계약이 그대로인지 확인하는 이유.
- **묶음 14 (멱등성)** — 같은 실행을 다시 돌려도 같은 답이 오는 계약.

### `session_work_qualifier_completion_test.go` (42줄 · 유지)

- **묶음 1 (`workRestrictionDDLAsReleased`)** — 열이 아예 없는 옛 릴리스 판(6ab8665, #478)을 그대로 쓰는 이유와 그 해시.
- **묶음 2 (기대값)** — 기대값을 DB 나 구현에서 읽어오지 않고 여기에 적은 이유(모두 이 픽스처에 지어낸 값).
- **묶음 3 (중첩 항목)** — 중첩 항목이 스코프를 없이 직접 키 세 개만 말하고 target 을 이름지 않아 여덟 정체 필드가 일치하는 이유.
- **묶음 4 (`seedReleasedQualifierSlot`)** — 픽스처가 옛 typed 행과 열이 없는 표를 만드는 이유.
- **묶음 5 (회수 실패)** — 어떤 실패를 잡는 테스트인지(identity 일치 시 derived_from 만 찍고 갔던 경로).
- **묶음 6 (업그레이드)** — 업그레이드가 열을 기본값과 함께 데려오는 사실.
- **묶음 7 (정체 필드 일치)** — 여덟 정체 필드가 실제로 일치해야 시험이 다른 경로가 아니라 고장 경로를 건드린다.
- **묶음 8 (소유자 경로)** — 소유자의 경로를 한 번만 지나는 이유.
- **묶음 9 (재시작)** — 재시작 뒤 두 lane 의 평범한 답이 그대로인지.
- **묶음 10 (저장소)** — 저장소가 qualifiers 에서 되살아나고 scope 가 아니라 다른 행이나 개수가 아니라 qualifiers 에서 오는 이유.
- **묶음 11 (`jsonFieldEquals`)** — 구현의 출력 모양을 믿지 않고 top-level 문자열 하나만 읽는 이유.
- **묶음 12 (정체≠의미)** — 정체 필드가 같다는 것이 의미가 같다는 뜻은 아니라는 이유.
- **묶음 13 (철회)** — 철회된 행이 되살아나지 않고 옛 한도가 현재가 되지 않는 이유(철회가 정체의 일부).
- **묶음 14 (재시도)** — 같은 실행을 다시 돌리는 것이 두 번째 전환이 아니라 같은 답인 이유.

### `session_work_decision_keys_test.go` (29줄 · 유지)

- **묶음 1 (기대 결정)** — 기대 결정을 이진 기록이나 DB 에서 읽어오지 않고 여기에 적은 이유(모두 지어낸 값).
- **묶음 2 (여덟 제외 문장)** — 다섯 개는 본문에도 쓰고 셋은 여기만 있는 이유.
- **묶음 3 (제약·공개 스코프)** — typed 행에도 본문에도 없는 두 제약과 한 공개 스코프인 이유.
- **묶음 4 (`decisionRecord`)** — 이 합성 기록이 무엇을 담는지(허용 목록이 받지 않은 키 아래의 결정·저장소 좁히기·섞이면 안 되는 형제 행동).
- **묶음 5 (이전 경계)** — 비교가 이름 내는 상태마다 경계가 하나씩 있다는 사실.
- **묶음 6 (`seedDecisionSlot`)** — fixture 가업그레이드로 qualifiers 열이 기본값과 함께 오도록 옛 typed 행을 만드는 이유.
- **묶음 7 (다섯 제외 문장)** — 본문은 결정을 읽는 곳이 아니고 개수도 바뀌면 안 된다는 사실.
- **묶음 8 (독립 행)** — 이 fixture 가 여덟 제외 중 하나를 복제하지 않게 하는 이유.
- **묶음 9 (서술)** — 이 테스트가 무엇을 증명하는지(한 번씩, 속성별로).
- **묶음 10 (`jsonListContains`)** — 구현의 포맷을 넘기지 않고 qualifiers 안의 이름 붙은 목록에서 문자열 하나를 읽는 이유.
- **묶음 11 (과거 경계)** — 과거의 더 넓은 경계가 현재의 행동을 가능하게 하지 않는 이유.
- **묶음 12 (알 수 없는 키)** — 모르는 키가 전환 전체를 거절하지 않는 이유.
- **묶음 13 (메모)** — 모르는 메모가 어떤 명세에도 옮겨 적히지 않는 이유.

### `session_work_book_maintenance_test.go` (28줄 · 유지)

- **묶음 1 (`bookOperator`)** — 소유자의 경로를 HTTP·run id·동사만으로 부르는 이유.
- **묶음 2 (`aSlotOnDisk`)** — 경로가 따로 있는 실제 격리 슬롯이라 두 개를 나란히 몰 수 있는 이유.
- **묶음 3 (전체 경로)** — 소유자 경로 전체(사전 점검→복사→적용→다시 읽기)가 한 슬롯에서 어떻게 도는지.
- **묶음 4 (사전 점검)** — 사전 점검이 아무것도 쓰지 않고 슬롯과 대상을 밝힌다는 사실.
- **묶음 5 (새 복사본)** — 복사본이 자기 run 디렉터리에 있다는 사실.
- **묶음 6 (복사본)** — 복사본이 따로 열려도 자기 무결성 검사를 통과하고 같은 행을 가진 데이터베이스라는 사실.
- **묶음 7 (적용)** — 적용이 한 트랜잭션 안에서 나르고 트리거를 바꾸고 재확인하고 버린다는 사실.
- **묶음 8 (읽기)** — 사실이 평범한 제품 읽기로 읽히고 그것이 행동 전에 이미 보이는 lane 위에서 된다는 사실.
- **묶음 9 (동작)** — 슬롯이 여전히 동작하고 퇴역한 호출은 끝났다는 사실.
- **묶음 10 (턴 쓰기)** — 평범한 턴 쓰기가 여전히들어가는 것이 바뀐 트리거가 지키는 일(옛 트리거 본문이 버린 테이블을 이름냈다면 여기서 실패한다).
- **묶음 11 (재열기)** — 다시 열어도 슬롯이 전환 상태이고 실행이 읽히는 사실.
- **묶음 12 (멱등성)** — 같은 실행을 다시 적용해도 같은 답이 오는 사실.
- **묶음 13 (거부)** — 적용이 거부는 것들과 그 뒤 원본이 온전히 남는 사실.
- **묶음 14 (재시도)** — 재시도가 새 복사본·새 검증이고 전환도 일으킨다는 사실.
- **묶음 15 (두 경우)** — 하나는 은퇴시킬 데이터를 바꾸고 다른 하나는 보존 관계를 분류하는 공식 세션 배정을 바꾼다는 사실.
- **묶음 16 (JSON 아님)** — JSON 이 아닌 상세는 분류할 수 없으니 대상을 그대로 둔 채 이 슬롯의 전환이 멈춰야 한다.
- **묶음 17 (슬롯 격리)** — 슬롯 하나를 전환하는 것이 다른 슬롯의 대상·데이터·실행·복사본·답에 아무 영향도 주지 않는 이유.
- **묶음 18 (복사본 선행)** — 두 번째 슬롯이 먼저 자기 복사본을 만들어 보존할 기존 백업이 있게 하는 이유.
- **묶음 19 (두 번째 슬롯)** — 두 번째 슬롯이 검사 가능한 모든 면에서 그대로인 사실.
- **묶음 20 (퇴역 호출)** — 소유자가 아직 전환하지 않았으니 두 번째 슬롯의 퇴역 호출이 여전히 동작하는 이유.
- **묶음 21 (실행 소유)** — 실행은 각 슬롯의 것이고 첫 슬롯의 run id 는 두 번째 슬롯의 것이 아니라는 사실.
