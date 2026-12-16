# 17차 판정 패스 — 세션 작업 저장·보존·가드 계열 (2026-12-16)

**범위** — `data-plane/cmd/agent/` 의 세션 작업 저장·보존·가드 계열 열한 파일과 `scripts/check-prd-shape.py`.
L 표면 11행 386줄(판정 전 실측): `session_work_review_subject.go` · `session_work_completion_record_test.go` ·
`session_work_session_hold.go` · `session_work_book_maintenance_test.go` · `session_work_review_carry.go` ·
`session_work_completion_record.go` · `session_work_book_upgrade_test.go` · `session_work_book_tamper_test.go` ·
`session_work_app_view_test.go` · `session_work_guard.go` · `session_work_records.go`.
D 표면 1행 11줄(판정 전 실측): `scripts/check-prd-shape.py`.

**판정 기준** — `docs/comment-policy/README.md` 「필요성 시험」: 이 주석을 지우면 이 코드를 고치러 온
사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가.
**결과** — 제거 1줄 · 유지 396줄(아래 유지 목록의 사유 한 문장씩).

## 걷은 것 — 1줄

### 사본 1줄 — 포인터는 남기고 포인터가 가리키는 내용의 사본은 지운다

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `session_work_review_subject.go` · `workReviewSubjectDDL` 앞 | 제거 | 같은 문장이 이 파일 머리의 마지막 문단에 이미 있어 **사본**이다 — 이 부분적 유일 인덱스가 무엇을 보장하는지는 머리 한 곳에서 읽으면 된다. |

## 유지 — 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `session_work_review_subject.go` · 파일 머리 | 이 관계의 열이 무엇을 담는지와 열린 결정의 정의가 코드 형태만으로는 드러나지 않는다 — 옛 일반 기장 blob 이 왜 열로 나뉘는지, 열림이 `closed_at IS NULL` 한 가지로 정해지는 이유가 여기에만 있다. |
| `session_work_review_subject.go` · `readOpenReviewSubject` | 열린 결정이 없으면 `not_found` 가 아니라 `false` 로 답하는 것이 정상 상태의 표현이므로, 호출자가 없는 기록과 미해결 질문을 구분하지 않게 하는 규칙이 코드에는 없다. |
| `session_work_review_subject.go` · `insertReviewSubject` | 결정 seq 는 이 작업의 다음 seq 를 쓰므로 정렬 기준이 벽시계가 아니라 이력 순서가 되며, 그 계약을 모르면 닫힌 행의 순서를 되짚을 방법이 없다. |
| `session_work_review_subject.go` · `closeReviewSubject` | 정산이 질문이 아니라 별개의 사실이라 별도 행으로 두었으므로, 질문 없이도 끝난 작업과 정산을 남긴 작업을 구별하려면 이 규칙을 알아야 한다. |
| `session_work_review_subject.go` · 트랜잭션 안의 쓰기 | 읽기와 쓰기가 한 트랜잭션 안이라 여기서 0이 나오는 것은 경쟁이 아니라 닫히지 않은 결정을 정산하려는 호출이라는 뜻이므로, 이 구분이 없으면 오류의 원인을 오해한다. |
| `session_work_review_subject.go` · `nullableWorkText` | 빈 문자열과 「아무것도 말하지 않음」 을 나눠 담아야 읽는 쪽이 둘을 구분하므로, 이 함수가 없으면 무엇을 빈 값으로 받아야 하는지 알 수 없다. |
| `session_work_completion_record_test.go` · `collectedWork` · `startAndCollectFixtureWork` | 결과를 모으지 않은 픽스처와 모은 픽스처가 같은 슬롯을 다른 모양으로 만들어, 판정이 어느 턴을 대상으로 하는지가 코드만으로는 갈린다. |
| `session_work_completion_record_test.go` · `workTaskCriteriaOf` | 판정은 이 작업의 완료 조건을 그대로 인용해야 하므로, 픽스처가 그 조건을 어디서 읽어 오는지 알아야 다음 픽스처를 같은 방식으로 만들 수 있다. |
| `session_work_completion_record_test.go` · `workTaskFieldsOf` | 상태 인자는 저장된 작업의 상태가 아니라 넘겨 받은 상태로 들어가므로, 이 함수가 어느 상태를 담는지 모르면 `task_put` 이 무엇을 갱신할지 틀리게 판단한다. |
| `session_work_completion_record_test.go` · `reviewOpenOf` | 여기 읽히는 결정은 이 작업이 기다리는 결정 그 하나뿐이므로, 다른 결정을 대신 넣으면 증명이 다른 것을 증명해 버린다. |
| `session_work_completion_record_test.go` · `turnVersionOfTask` | 판정이 걸어야 하는 값이 턴 레인의 카운터이므로, 그 카운터가 어디에 사는지 알아야 다음 작성자가 들 값을 정한다. |
| `session_work_completion_record_test.go` · `verdictArgs` | CAS 값은 퇴역한 도구 없이도 읽는 방식으로만 가져와야 하므로, 이 호출이 어느 값을 실어야 하는지 정해 두지 않으면 시험이 옛 도구에 묶인다. |
| `session_work_completion_record_test.go` · `bookVersionFromTaskGet` | 「가장 새 CAS 값은 퇴역한 도구 없이도 알 수 있어야 한다」는 요구를 여기서 고정하므로, 요구가 무엇인지 모르면 이 호출이 무엇을 증명하는지 알 수 없다. |
| `session_work_completion_record_test.go` · 판정 호출 | 판정이 별도 호출이므로 어느 결과·카운터·조건에 묶이는지가 호출 계약의 전부여서, 그 계약이 코드 형태만으로는 드러나지 않는다. |
| `session_work_completion_record_test.go` · 카운터 이동 | 다음 작성자가 들 카운터가 여기서 바뀐 값이라는 사실이 반환값의 의미를 정하므로, 그 관계를 모르면 대조할 카운터를 잘못 고른다. |
| `session_work_completion_record_test.go` · 완료 | 완료가 정산 기록 없이도 성립한다는 사실이 이 시험의 요지이므로, 무엇을 증명하는지 코드의 형태만으로는 드러나지 않는다. |
| `session_work_completion_record_test.go` · 거부 | 거부가 어떤 호출을 쓰는지 말하므로, 호출자는 옛 기록 대신 새 호출을 찾아야 하고 그 지시가 여기서 온다. |
| `session_work_completion_record_test.go` · 거부 세 가지 | 판정이 거부하는 조건이 셋(미수집 결과·다른 작업의 조건·답을 기다리는 사람)이 각각 따로 거부되어야 하므로, 무엇이 무엇을 막는지 알 수 없다면 계약이 복원되지 않는다. |
| `session_work_completion_record_test.go` · 세 가지 사례 | 각 사례가 어느 불변식을 깨는지 이름 붙여 두었으므로, 실패했을 때 무엇을 고칠지 바로 안다. |
| `session_work_completion_record_test.go` · 답을 기다리는 사람 | 이 사람의 요청이 결과보다 뒤에 저장되어야 아직 답하지 않은 것이 되므로, 두 사실의 선후 관계가 판정의 조건이다. |
| `session_work_completion_record_test.go` · 원자성 | 거부한 호출이 중간 상태를 남기지 않아야 하므로, 한 번에 쓴 뒤 남은 것의 부재가 증명 대상이다. |
| `session_work_completion_record_test.go` · CAS 와 요청 키 | CAS 와 요청 키가 두 모니터의 중복 판정과 재시도의 중복을 함께 막으므로, 이 둘이 없으면 같은 결과가 두 번 기록될 수 있다. |
| `session_work_completion_record_test.go` · 같은 요청의 재현 | 같은 요청과 같은 인자는 저장된 답을 그대로 되돌려야 하므로, 멱등성의 기준이 무엇인지 여기서 정해진다. |
| `session_work_completion_record_test.go` · 다른 인수 | 키가 같아도 인자가 다르면 그 요청이 아니므로, 어느 지점에서 구별되는지 알아야 재시도 판정을 고칠 수 있다. |
| `session_work_completion_record_test.go` · 낡은 카운터 | 앞선 쓰기의 카운터를 들고 있던 두 번째 모니터가 덮어쓰지 말고 다시 읽으라 말해야 하므로, 이 거부의 방향이 규칙이다. |
| `session_work_completion_record_test.go` · 사람의 열린 질문 | 판정이 사람의 열린 질문에 답하지도 건드리지도 않아야 하므로, 이 경계가 코드만으로는 드러나지 않는다. |
| `session_work_completion_record_test.go` · 기다리는 동안의 판정 | 기다리는 중에 판정하는 것은 허용되되 질문과 선택지는 건드리지 않아야 하므로, 허용과 금지를 나누는 기준이 여기 있다. |
| `session_work_session_hold.go` · 파일 머리 | 공식 영수증이 아닌 (작업,세션) 관계를 「보존」 으로만 남기는 것과 그것이 아무 권한도 주지 않는다는 사실이 코드 형태만으로는 드러나지 않는다. |
| `session_work_session_hold.go` · `workSessionHold` | 보존 표시와 커서 표시를 정산으로 합치지 않고 표시 그대로 보고해야 호출자가 「이건 보존 표시였다」 고 말할 수 있으므로, 이 구분이 없다면 표기가 판정으로 바뀐다. |
| `session_work_session_hold.go` · `Accounted` | 이 값이 언제나 false 인데도 명시적으로 쓰는 이유는 행의 존재를 반대 방향의 증거로 오해하지 않게 하기 위함이므로, 이 이유가 코드에는 없다. |
| `session_work_session_hold.go` · `readSessionHolds` | 이 작업이 들고 있는 보존 관계를 읽는 경로가 여기 하나이므로, 읽는 쪽과 쓰는 쪽이 같은 목록을 본다는 사실이 코드에는 없다. |
| `session_work_session_hold.go` · `carrySessionHolds` | 공식 기록이 이미 말하는 관계는 이관하지 않고 옛 목록이 말한 것만 옮긴다는 규칙이 이관의 경계이므로, 이 경계가 코드에는 없다. |
| `session_work_session_hold.go` · `workSessionHoldAccountedSQL` | 보존된 관계를 막지 않게 만드는 것은 「행을 보존했다 는 사실이 곧 정산」 이기 때문이므로, 이 등식이 코드에는 없다. |
| `session_work_book_maintenance_test.go` · `bookOperator` | 소유자가 쓰는 경로를 HTTP·run id·동사만으로 재현해야 하므로, 그 재현 방식이 시험의 기준이다. |
| `session_work_book_maintenance_test.go` · `aSlotOnDisk` | 두 슬롯을 나란히 몰 수 있어야 서로 간섭하지 않는다는 것을 증명할 수 있으므로, 격리된 슬롯이 두 개 필요하고 그 사실이 픽스처에만 있다. |
| `session_work_book_maintenance_test.go` · 전체 경로 | 프리플라이트·사본·적용·드롭의 순서가 이 전환의 계약이므로, 각 단계가 무엇을 보장하는지 알 수 없다면 순서를 바꿔도 통과한다. |
| `session_work_book_maintenance_test.go` · 프리플라이트 | 먼저 무엇이 설명되지 않는지 말하고 아무것도 쓰지 않는다는 사실이 소유자가 안전하게 볼 수 있는 근거이므로, 이 순서가 코드에는 없다. |
| `session_work_book_maintenance_test.go` · 새 복사본 | 새 복사본이 자기 실행 디렉터리에 있고 일관된 상태라는 것이 소유자가 적용 전에 확인해야 할 첫 번째 물건이다. |
| `session_work_book_maintenance_test.go` · 복사본은 자기 데이터베이스 | 복사본이 독립적으로 열려 자체 무결성 검사를 통과하고 같은 행을 든다는 것이 진짜 복사본의 조건이므로, 이 확인이 없으면 적용의 전제가 없다. |
| `session_work_book_maintenance_test.go` · 적용 | 한 트랜잭션 안에서 옮기고 트리거를 갈아끼우고 재확인하고 내린다는 순서가 요구이므로, 순서가 뒤바뀌면 결과가 달라진다. |
| `session_work_book_maintenance_test.go` · 사실이 읽힘 | 전환 뒤에도 제품의 평범한 읽기 경로로 사실이 읽혀야 하므로, 이 확인이 없으면 슬롯이 전환되었지만 아무도 읽지 못하는 상태가 통과한다. |
| `session_work_book_maintenance_test.go` · 슬롯이 동작 | 슬롯이 여전히 동작하고 퇴역한 호출이 사라졌다는 두 사실이 전환의 성공 조건이므로, 둘을 따로 확인해야 어느 쪽이 깨졌는지 안다. |
| `session_work_book_maintenance_test.go` · 평범한 턴 쓰기 | 교체된 트리거가 옛 테이블 이름을 가리키면 평범한 턴 쓰기가 깨지므로, 이 회귀가 전환의 안전을 증명한다. |
| `session_work_book_maintenance_test.go` · 재열기 | 재시작 뒤에도 전환 상태가 유지되어야 하므로, 실행 기록만 남기고 상태가 되돌아가는 것을 이 확인이 잡는다. |
| `session_work_book_maintenance_test.go` · 같은 실행의 재시도 | 같은 실행을 다시 적용하는 것은 두 번째 전환이 아니라 같은 답이어야 하므로, 멱등성의 기준이 여기 있다. |
| `session_work_book_maintenance_test.go` · 적용이 거부하는 것 | 적용이 거부해야 하는 경우와 그 뒤에도 원본이 그대로여야 한다는 것이 전환의 안전 조건이므로, 무엇이 무엇을 보장하는지 알 수 없다면 위험한 전환이 된다. |
| `session_work_book_maintenance_test.go` · 사본 뒤의 평범한 쓰기 | 사본이 검증된 뒤에도 평범한 쓰기가 닿아야 하므로, 전환이 읽기 전용이 아닌 것을 확인하는 회귀다. |
| `session_work_book_maintenance_test.go` · 재시도의 갈래 | 재시도가 새 사본과 새 검증을 만들어 전환을 끝내는지, 아니면 같은 사본을 다시 보는지를 갈라야 하므로, 두 경로가 다름이 중요하다. |
| `session_work_book_maintenance_test.go` · 두 갈래의 변경 | 거부 경로가 데이터의 모양과 공식 세션 배정 두 갈래를 따로 다루므로, 어느 갈래를 고정해야 하는지 구분되어야 한다. |
| `session_work_book_maintenance_test.go` · 분류할 수 없는 값 | 분류할 수 없는 값은 아무것도 분류할 수 없으므로 변환은 대상을 그대로 두고 멈춰야 하고, 이 정지 규칙이 코드에는 없다. |
| `session_work_book_maintenance_test.go` · 다른 슬롯 | 한 슬롯의 전환이 다른 슬롯의 목표·데이터·실행·사본·답에 손대지 않아야 하므로, 이 고립이 확인되지 않으면 전환의 범위가 알 수 없다. |
| `session_work_book_maintenance_test.go` · 두 번째 슬롯의 사본 | 두 번째 슬롯이 먼저 자기 사본을 떼므로 보존해야 할 기존 백업이 생긴다 — 그 순서가 회귀의 전제다. |
| `session_work_book_maintenance_test.go` · 두 번째 슬롯의 무변 | 두 번째 슬롯이 확인할 수 있는 모든 면에서 그대로여야 하므로, 무언가가 번졌는지 알 수 있게 해 주는 기준이다. |
| `session_work_book_maintenance_test.go` · 퇴역한 호출 | 전환하지 않은 슬롯에서는 퇴역한 호출이 여전히 동작해야 하므로, 전환이 전역이 아님을 확인한다. |
| `session_work_book_maintenance_test.go` · 실행 기록 | 실행 id 는 슬롯마다 소유하므로 첫 슬롯의 실행 id 가 두 번째 슬롯의 것이 아니어야 하고, 이 구분이 코드에는 없다. |
| `session_work_review_carry.go` · 파일 머리 | 옛 일반 기록의 두 키(열린 결정과 그 앞의 정산)를 읽어 사실별로 열에 옮기는 것이 이관의 전부이며, 결정이 아닌 키는 넘어오지 않는다는 규칙이 코드 형태만으로는 드러나지 않는다. |
| `session_work_review_carry.go` · `carryReviewSubjects` | 정산을 먼저 옮기고 각 정산이 닫은 결정과의 연결을 간직한다는 사실이 「어떤 질문을 정산했는가」 를 사후에도 답하게 한다. |
| `session_work_review_carry.go` · 제한부터 보존 | 과거 승인이 제한으로 먼저 보존되고 그것만의 멱등성을 갖는다는 순서가 굳어진 규칙이므로, 어느 순서로 옮기면 안전한지 모르면 복구할 수 없다. |
| `session_work_review_carry.go` · 보존 관계 | 공식 기록이 설명하지 않는 관계도 같은 발판에서 옮긴다는 사실이 두 종류를 다르게 취급하지 않는다는 근거다. |
| `session_work_review_carry.go` · 멱등성 | 한 트랜잭션이라 크래시가 나면 반쯤 옮겨진 상태가 아니라 아예 안 옮긴 상태가 남으므로, 이 보장이 코드에는 없다. |
| `session_work_review_carry.go` · 열린 결정은 마지막 | 열린 결정을 마지막에 옮겨야 닫힌 결정 뒤의 seq 를 받으므로, 표의 순서가 일어난 순서가 된다는 규칙이 여기서 온다. |
| `session_work_review_carry.go` · `carryReviewSettlements` | 정산 항목이 어디로 갔는지와 어떤 결산을 닫았는지를 함께 적어야 「어떤 질문이 정산되었는가」 가 남으므로, 그 연결 규칙이 코드에는 없다. |
| `session_work_completion_record.go` · 파일 머리 | 완료 판정이 전용 호출이면서 무엇을 요구하는지는 바뀌지 않았다는 사실과 비교-교환 값이 여전히 `book_version` 이라는 점이 이 파일에만 있다. |
| `session_work_completion_record.go` · `taskCompletionVerdictTool` | 이 도구가 일반 기장 쓰기의 `record.completion_verdict` 자리를 대체한다는 사실이 도구 이름만으로는 드러나지 않는다. |
| `session_work_completion_record.go` · `putCompletionVerdict` | 거부된 판정이 카운터를 그대로 두도록 교환을 먼저 두는 순서가 계약이므로, 순서를 바꾸면 카운터가 어긋난 채 남는다. |
| `session_work_completion_record.go` · `requireJudgeableResult` | 어느 수집된 결과가 조건에 맞는지 판단하는 것은 모니터의 판단이고 플랫폼은 사람이 고른 것으로 좁히지 않되 미해결 요청만 막는다는 분담이 코드에는 없다. |
| `session_work_book_upgrade_test.go` · `workRestrictionDDLBeforeThePaths` | 출시본 공급자가 만든 표가 정확히 어떤 열을 가졌는지를 알아야 업그레이드 후 무엇이 남는지를 대조할 수 있으므로, 그 모양을 그대로 옮겨 둔다. |
| `session_work_book_upgrade_test.go` · 전환 시험 | #242 가 실제로 두 절반을 잰 사실(출시본 슬롯이 HTTP 500 과 `no such column: source_path` 를 냈다)이 이 시험이 왜 있는지의 근거이므로, 시험의 이유가 코드에는 없다. |
| `session_work_book_upgrade_test.go` · 슬롯 되돌리기 | 출시본 모양의 옛 표와 이전 이관이 남긴 행을 그대로 되돌려야 업그레이드 앞뒤를 같은 입력으로 비교할 수 있다. |
| `session_work_book_upgrade_test.go` · 열 추가 | 같은 버전으로 다시 열 때 열이 이름으로 더해지고 옮겨진 행이 살아남아야 하므로, 이 두 사실이 버전에 관계없이 유지되어야 하는 이유가 코드에는 없다. |
| `session_work_book_upgrade_test.go` · 보통 읽기 | 없는 열에서 읽기가 실패하는 것이 이 변환이 고쳐야 하는 실제 결함이므로, 보통 읽기가 답해야 한다는 것이 이 시험의 요지다. |
| `session_work_book_upgrade_test.go` · 소유자 경로 | 읽기뿐 아니라 소유자의 전환 경로가 그 슬롯 위에서 끝까지 동작해야 하므로, 적용 경로의 회귀가 함께 필요하다. |
| `session_work_book_upgrade_test.go` · 중첩 한도 | 옛 행이 잃어버린 중첩 한도가 지금은 읽힌다는 사실이 이 변환이 지켜야 할 계약이다. |
| `session_work_book_upgrade_test.go` · 출처 | 비어 있는 경로는 그 행을 누가 썼는지 말하지 못하므로 지우지 않고 남기며, 기록이 말하는 중첩 한도만 옆에 옮긴다는 판단이 규칙이다. |
| `session_work_book_upgrade_test.go` · `slotDirOf` | 슬롯의 데이터베이스가 사는 디렉터리를 얻는 방법이 픽스처마다 다른 곳에서 정의되면 경로가 어긋나므로, 한 곳에서 모으는 이유가 있다. |
| `session_work_book_upgrade_test.go` · 적용이 보존하는 한도 | 적용은 이번 실행이 실제로 검증한 원본의 한도만 보존하고 과거 이관이 우연히 옮긴 것은 보존하지 않으므로, 그 구분이 코드에는 없다. |
| `session_work_book_upgrade_test.go` · 한 번 이관 | 기록이 그때 상태였을 때 한 번만 이관된다는 사실이 여러 번 이관이 쌓이지 않음을 말하므로, 이 순서가 기준이다. |
| `session_work_book_upgrade_test.go` · 같은 길이 편집 | 같은 바이트 길이로 고쳐도 새 사본이 새 내용을 담게 되어야 하므로, 이 시험이 그 차이를 지킨다. |
| `session_work_book_upgrade_test.go` · 보통 읽기가 원본을 답함 | 이번 실행이 검증한 원본을 보통 읽기가 돌려주어야 하므로, 그 대조가 검증의 핵심이다. |
| `session_work_book_upgrade_test.go` · 원본이 없는 작업 | 옛 원본이 사라진 작업은 있는 것만 옮기고 없는 사실을 지어내지 않아야 하므로, 이 제한이 규칙이다. |
| `session_work_book_upgrade_test.go` · 원본 제거 | 사본을 뜨기 전에 한 작업의 옛 원본을 지우는 순서가 이 시험의 전제다. |
| `session_work_book_tamper_test.go` · `bookDumpOf` | 변환이 읽는 모든 값을 슬롯이 든 그대로 비교해야 한 바이트라도 조용히 바뀐 거부가 통과하지 못하므로, 통째로 비교해야 한다. |
| `session_work_book_tamper_test.go` · 개수는 값이 아니다 | 행 수·표 수·스키마 버전이 같아도 값은 다를 수 있고 변환은 값을 옮기므로, 개수만 비교하는 검사는 통과할 수 있다 — #242 의 운영자 픽스처가 이 둘 다 200 으로 통과시켰다. |
| `session_work_book_tamper_test.go` · 같은 길이 | 같은 바이트 길이의 값을 제자리에서 바꿔야 「같은 길이」 우회만 막을 수 있으므로, 이 형태가 시험의 전제다. |
| `session_work_book_tamper_test.go` · 아무것도 옮기지 않음 | 거부 뒤 옮긴 것이 없고 내린 것이 없어야 하므로, 이 부재가 거부의 증거다. |
| `session_work_book_tamper_test.go` · 슬롯의 값이 그대로 | 거부가 슬롯의 값을 그대로 두어야 하므로, 무엇을 복원하지 않고 무엇을 파괴하지 않았는지가 확인 대상이다. |
| `session_work_book_tamper_test.go` · 재시도도 거절 | 같은 실행을 다시 걸면 또 거절되어야 하므로, 「결국 받아들여지는」 경로가 없는지 확인한다. |
| `session_work_book_tamper_test.go` · 새 사본 | 현재 상태의 슬롯을 새로 뜨면 검증하고 전환할 수 있어야 하므로, 오염 뒤에도 정상 경로가 남는지 본다. |
| `session_work_book_tamper_test.go` · 사본 교체 | 검증한 사본을 같은 크기의 다른 정상 데이터베이스로 바꾸면 안 되므로, 이 실행의 권한은 경로가 아니라 실제로 검증한 사본에 있다는 규칙이 여기서 확인된다. |
| `session_work_book_tamper_test.go` · 다른 슬롯의 사본 | 다른 슬롯이 자기의 사본을 떼서 이 실행의 자리에 놓는 것은 유효한 데이터베이스이고 크기도 같으므로, 그 우회만 막는다. |
| `session_work_book_tamper_test.go` · 새 실행 | 새 실행은 이 슬롯이 직접 뜬 사본으로 전환되어야 하므로, 우회 뒤에도 정상 경로가 남는지 확인한다. |
| `session_work_app_view_test.go` · 파일 머리 | 목록·상세 화면이 `sp_work_tasks` 의 description 을 그대로 읽고 이를 바이트 단위로 되돌려 주는 것이 이 시험의 요지이므로, 표가 아예 없는 슬롯에서라도 성립해야 한다. |
| `session_work_app_view_test.go` · 슬롯은 전환됨 | 테이블이 그냥 없을 뿐 전환은 된 슬롯이어야 하므로, 전환과 존재를 갈라 보는 기준이 여기 있다. |
| `session_work_app_view_test.go` · 목록·상세·턴 | 목록·상세·턴이 모두 답하고 description 이 그대로여야 하므로, 세 경로가 같은 값을 본다는 것이 확인 대상이다. |
| `session_work_app_view_test.go` · 사이드카 뷰 | 사이드카가 쓰는 뷰가 앱 화면이 오는 경로이므로, 이 뷰가 실제로 쓰이는지 확인한다. |
| `session_work_guard.go` · 파일 머리 | agreed task 의 version 이 다른 두 종류의 쓰기에는 잠금으로 쓸 수 없고 각 레인이 카운터를 따로 갖는 이유(승인 범위·세션 커서·보존이 함께 무효화되면 안 된다)와 비교만 하고 바꾸지 않으면 잠금이 아니라는 재현 사실이 여기에만 있다. |
| `session_work_guard.go` · `workGuardTurn` · `workGuardBook` | 이 이름들이 `sp_work_task_guard` 의 열 이름이고 이 파일 밖에서 SQL 을 만들지 않으므로 이름이 호출자 입력이 될 수 없다는 사실이 코드에는 없다. |
| `session_work_guard.go` · `workGuards` | 한 번도 쓰이지 않은 레인에도 카운터가 있어야 첫 작성자가 들 것이 있으므로, 행을 처음 만들 때 1 로 두는 규칙이 여기 있다. |
| `session_work_guard.go` · `swapWorkGuard` | 검사와 쓰기가 한 번의 조건부 UPDATE 라서 둘이 분리될 수 없고 같은 값을 가진 두 부모 중 정확히 하나만 성공하며, 돌려주는 값이 다음 쓰기가 들 값이라는 규칙이 코드에는 없다. |
| `session_work_guard.go` · `workGuardConflict` | 거부가 「충돌」 만 말하면 두 카운터 중 어느 쪽이 움직였는지 알아야 하므로, 어느 카운터를 다시 읽어야 하는지 말해야 한다. |
| `session_work_guard.go` · `dropWorkGuard` | 삭제된 작업의 카운터를 지워야 아무도 닿지 못하는 행이 남지 않으므로, 이 이유가 코드에는 없다. |
| `session_work_records.go` · 파일 머리 | 이 파일의 기본기(아이디 모양·오류 종류·세션 관계·읽기 경계)가 무엇이고 그것들이 옛 원장과 무관한 이 데이터베이스의 사실(원장은 AC-N10 으로 퇴역)이라는 점이 여기唯一的 자리다. |
| `session_work_records.go` · `workID` | 호출자가 직접 만들어 쓰는 모양이므로 모호한 첫 응답을 같은 아이디로 다시 시도할 수 있게 하는 근거가 여기 있다. |
| `session_work_records.go` · `workError` | 거부 코드 종류가 호출자가 행동을 나누는 기준이고 저장 오류가 SQL 이나 페이로드를 싣지 않는다는 규칙이 코드에는 없다. |
| `session_work_records.go` · `workBookSession` | 부모가 작업 옆에 두는 자기 기록(세션·용도·읽은 위치·살아 있는지)이고 agreed task 는 세션 아이디 하나만 가진다는 구분이 코드에는 없다. |
| `session_work_records.go` · `workClock` | 도구 호출 밖의 쓰기 경로가 읽는 시계가 시험에서 바꿔 끼워지므로, 저장된 요청의 시간이 시험 벽시계와 다르다는 사실이 여기 있다. |
| `session_work_records.go` · `requestSafeInt` | JSON 읽기가 신뢰할 수 있는 정수 상한이므로, 버전·seq·턴 아이디가 그 위에서 조용히 반올림되지 않고 거절되어야 하며 그 상한이 코드에는 없다. |
| `session_work_records.go` · `dispatchIntended` · `dispatchDispatched` | 바깥 동작에 대해 부모가 기록할 수 있는 두 사실이 「정했다」 와 「넘겼다」 이고 둘째가 첫째로 되돌아갈 수 없는 이유(사라지면 아무것도 나가지 않은 것처럼 보인다)가 여기 있다. |
| `session_work_records.go` · `staleChoiceMessage` | 오래된 화면에서 고른 선택을 「이 화면은 낡았다」 고 말하며 사람이 이미 친 글은 지키라는 규칙이 코드에는 없다. |
| `session_work_records.go` · `newClaimToken` | 타임스탬프는 신원이 아니므로 두 부모가 같은 턴을 읽으면 같은 값을 들게 되고, 그래서 소유권은 제시해야 하는 토큰이라는 규칙이 여기 있다. |
| `session_work_records.go` · `workViewCall` | 사이드카가 진술 자체를 제한하지만 이 호출은 한 홉을 더 짧게 잡아 화면 읽기가 에이전트를 붙잡지 못하게 하므로, 두 제한의 분담이 코드에는 없다. |
| `session_work_records.go` · `maxWorkViewBytes` | 사이드카가 스스로 페이지를 제한하므로 여기서는 이 코드가 내보낸 것이 아닌 본문만 막는 이중 안전장치다. |
| `session_work_records.go` · `workReporter` | 관리자 작업 데이터베이스가 없는 워크로드 유형은 그것이 없어서 중계가 「이 세션은 작업 기록을 두지 않는다」 고 답하는 경로가 여기 있다. |
| `session_work_records.go` · `workViewLimit` | 없는 한도는 기본값을 두고 범위를 벗어난 값은 잘라내지 않고 거절하므로, 호출자가 자기가 물어본 것과 다른 페이지를 조용히 받지 않는다는 규칙이 여기 있다. |
| `session_work_records.go` · `workViewStatus` | 모든 뷰(작업·턴·저장된 검토 답변)가 같은 거부를 같은 방식으로 분류해야 하므로, 한 함수로 모은 이유가 코드에는 없다. |
| `scripts/check-prd-shape.py` · 모듈 docstring | P1~P5 각 규칙이 어느 PRD 를 대상으로 하고 기준 문서가 `docs/prd/README.md` 인지를 한 곳에서 말하므로, 규칙을 고치러 온 사람이 어느 조건을 손대야 하는지 알 수 있다. |
