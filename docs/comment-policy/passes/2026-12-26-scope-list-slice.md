# 2026-12-26 — 범위 목록 축 주석 필요성 판정

- task: `rct_20261225-0001` · 모델 `tbm_session-platform-comment-necessity`
- 범위: 원장 **L 표면 1행 / 37줄** (판정 전 주석 줄 합계, 정의 「판정 슬라이스」 예산 400줄 이내) — **제거 25줄 · 유지 12줄**
- 판정 기준: `docs/comment-policy/README.md` 「필요성 시험」·「유지 대상」·「판정 규칙」
- 축: 범위 목록(scope list) — 파일 1개
- 코드 변경: 주석 삭제만. 실행 코드·단언·시험 입력은 그대로다.

## 제거 목록

제거한 줄마다 「어느 심볼이 이미 이 내용을 말하는가」를 적었다. 지문·식별자만으로 복원되지 않는
정보는 없었고, 남긴 주석이 그 자리를 말한다.

| 파일 · 심볼 | 이미 말하는 곳 | 제거 이유 |
| --- | --- | --- |
| `session_work_scope_list_test.go` · `scopeListSlot` | 함수 이름 `scopeListSlot` 과 그 안의 픽스처 리터럴 | 「범위 목록을 적은 승인 기록을 가진 슬롯」은 함수 이름과 바로 아래 리터럴이 그대로 말하는 재진술이다 |
| `session_work_scope_list_test.go` · `scopeListSlot` 픽스처 리터럴(`q-two`·`q-three`·`q-four`·`q-five`·`q-six`) | 각 리터럴의 JSON | 「범위 목록 하나만 적은 것」·「`limits` 아래에 목록으로·단일로 적은 것」·「중첩 범위 목록과 중첩 단일」은 바로 아래 JSON 리터럴이 그대로 말하는 내용이다 |
| `session_work_scope_list_test.go` · `TestAScopeStatedAsAListSurvivesTheConversion` (doc 앞 문단) | 테스트 이름과 뒤따르는 단언들 | 「목록으로 적은 허용이 순서와 중복을 지키며 한계와 구분되어 쓰인 경로에 붙는다」는 테스트 이름과 단언이 말하는 내용이고, 빈 줄 구분선은 장식이다 |
| `session_work_scope_list_test.go` · `TestAScopeStatedAsAListSurvivesTheConversion` (케이스 주석) | 각 케이스 바로 뒤의 단언 | 「목록이 순서와 중복을 지키고 한계가 아니다」·「자기 한계는 여전히 한계이고 둘은 별개 행이다」·「그것만 적은 기록은 그것을 잃으면 행을 잃는다」·「`limits` 아래의 허용」·「중첩 범위가 쓰인 자리 그대로 남는다」·「어디도 전부 허용이나 전부 거절이 되지 않는다」는 뒤따르는 단언이 말하는 재진술이다 |
| `session_work_scope_list_test.go` · `TestTheMeasuredListShapesAllSurvive` (doc 둘째 문단) | 뒤따르는 반복문의 단언 | 「문자열로 되지 않고 결합되지 않으며 행이 전부 허용이나 전부 거절이 되지 않는다」는 아래 단언이 말하는 내용이고, 빈 줄 구분선은 장식이다 |
| `session_work_scope_list_test.go` · `TestTheMeasuredListShapesAllSurvive` (픽스처 구성 주석) | 아래 반복문과 상수 선언 | 「62 목록이 343 항목을 나눠 가지며 나머지를 마지막 행에 얹어 합이 정확하다」·「`limits` 아래 5 기록」·「중첩 허용 35 목록과 137 단어」는 아래 반복문과 상수 선언이 그대로 말하는 내용이다 |
| `session_work_scope_list_test.go` · `TestTheMeasuredListShapesAllSurvive` (단언 앞 주석) | 뒤따르는 단언 | 「매 항목이 항목으로 남고 결합되지 않는다」·「목록은 각자의 항목을, 중첩 목록은 두 항목씩, 중첩 단일은 하나씩 정확히 맞춘다」는 아래 단언이 말하는 재진술이다 |

## 유지 목록

남긴 주석은 같은 사유를 공유하는 묶음마다 필요 사유 한 문장을 적었다. 사유가 없는 유지는 없다.

| 파일 · 묶음 | 남긴 줄 | 필요 사유 (한 문장) |
| --- | --- | --- |
| `session_work_scope_list_test.go` · `scopeListSlot` (doc) | 「여기 적힌 것은 실측 기록이 아니다 — id·단어·개수는 이 픽스처를 위해 발명했다」 | 이 파일의 id와 개수는 실측이 아니라 발명된 값이라 — 실측 기록으로 오인하면 이 시험이 무엇을 대신 증명하는지 잃는다 |
| `session_work_scope_list_test.go` · `scopeListSlot` 픽스처 `q-one` | 「범위 목록 옆에 한계 목록이 있어 — 그것이 슬롯을 회계된 것처럼 보이게 한다」 | scope 목록이 조용히 사라져도 다른 키가 대신 버티어 가려지는 함정을 이 픽스처가 재현해야 하므로 — 이 이유가 없으면 q-one 에 한계 목록을 둔 이유가 코드에 남지 않는다 |
| `session_work_scope_list_test.go` · `TestAScopeStatedAsAListSurvivesTheConversion` (doc 뒤 문단) | 「scope 가 목록인 기록에서 목록이 조용히 사라지는 순간 — 같은 행의 다른 키가 대신 버티면 작업이 회계된 것으로 세어지고 공식 preflight 가 ready 를 답해 슬롯만 전환되고 허용은 그냥 없어진다」 | 목록이 사라진 순간이 조용히 가려지는 경로를 이 시험이 붙잡는 이유 — 이 설명이 없으면 버그의 종류(데이터가 조용히 사라짐)가 코드에서 읽히지 않는다 |
| `session_work_scope_list_test.go` · `TestTheMeasuredListShapesAllSurvive` (doc 앞 문단) | 「62 기록·343 항목·5 한계 기록·35 목록·137 단어 … 이 수치는 이 픽스처가 대신 서는 report 에서 온 값이고 모든 값은 발명했다」 | 이 수치들이 실측이 아니라 발명값이라는 사실 — 실측으로 읽으면 기대값의 출처가 사라지고 이 시험이 무엇을 대신 증명하는지 알 수 없다 |
