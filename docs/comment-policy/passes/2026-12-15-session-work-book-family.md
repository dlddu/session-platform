# 22차 판정 패스 — 세션 작업 장부 계열 (2026-12-15)

**범위** — `data-plane/cmd/agent/` 의 장부(task book)·보존(book) 계열 여섯 파일.
L 표면 6행 356줄(판정 전 실측): `session_work_book_maintenance.go` ·
`session_work_book_retired.go` · `session_work_book_retired_test.go` ·
`session_work_task_book_retire.go` · `session_work_task_book_retire_test.go` · `session_work_task_book_slot_test.go`.

**이번 판정이 담지 않은 것** — `session_work_book_evidence.go`(9줄)·`session_work_book_converted_test.go`(45줄)·
`session_work_book_maintenance_test.go`(36줄)·`session_work_book_tamper_test.go`(20줄)·
`session_work_book_upgrade_test.go`(35줄) 다섯 행은 열린 PR이 그 파일을 고치고 원장에서도 `완료` 로
등재해 있어 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 이번 범위에서 뺀다.

**판정 기준** — `docs/comment-policy/README.md` 「필요성 시험」: 이 주석을 지우면 이 코드를 고치러 온
사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가.
**결과** — 제거 15줄 · 유지 341줄(아래 유지 목록의 사유 한 문장씩).

## 걷은 것 — 15줄

### 선언 재진술 9줄

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `session_work_book_maintenance.go` · `managerWorkDBBookMaintenancePath` | 제거 | 상수 이름이 이미 말하는 것을 다시 말한다 — 그 상수가 가리키는 것은 운영자 경로의 접두사 문자열뿐이다. |
| `session_work_book_maintenance.go` · `workBookMaintenance` | 제거 | 함수 이름이 이미 말하는 것을 다시 말한다 — 한 슬롯의 전환 실행을 소유한다는 사실은 시그니처에 담겨 있다. |
| `session_work_book_retired.go` · `workBookRetiredOnThisSlot` | 제거 | 함수 이름이 이미 말하는 것을 다시 말한다 — 일반 호출이 이 슬롯에서 끝났는지 묻는 함수라는 사실은 이름에 있다. |
| `session_work_book_retired_test.go` · `convertedSlot` | 제거 | 테스트 이름이 이미 말하는 것을 다시 말한다 — 소유자가 전환한 슬롯이라는 사실은 이름에 있다. |
| `session_work_task_book_retire.go` · `workBookQuerier` | 제거 | 타입 별칭이 이미 말하는 것을 다시 말한다 — 핸들이든 트랜잭션이든이라는 사실과 그 쓰임은 선언에 있다. |
| `session_work_task_book_slot_test.go` · `carryOneSlot` | 제거 | 함수 이름과 호출부가 이미 말하는 것을 다시 말한다 — 이 테스트들이 실행하는 이관 단계라는 사실은 이름에 있다. |

### 사본 6줄 — 포인터는 남기고 포인터가 가리키는 내용의 사본은 지운다

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `session_work_task_book_slot_test.go` · 전환 전 슬롯 설명 (앞쪽) | 제거 | 같은 문장이 `session_work_book_retired_test.go` 에 이미 있어 **사본**이다 — 이 테스트가 읽는 규칙은 그 파일의 한 곳에서 읽으면 된다. |
| `session_work_task_book_slot_test.go` · 전환 전 슬롯 설명 (뒤쪽) | 제거 | 같은 문장이 `session_work_book_retired_test.go` 에 이미 있어 **사본**이다 — 두 번 말해 둘 이유가 없다. |
| `session_work_task_book_retire_test.go` · 전환 전 슬롯 설명 | 제거 | 같은 문장이 `session_work_book_retired_test.go` 에 이미 있어 **사본**이다 — 근거는 한 곳에만 남긴다. |
| `session_work_book_retired_test.go` · 전환 전 슬롯 설명 | 유지(원본) | 이 파일이 그 문장의 원본이다 — 「기존 슬롯이 전환 전까지는 물린 테이블을 들고 있고 이 이미지는 그 테이블을 만들지 않는다」는 여기서 한 번만 말한다. |

## 유지 — 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `session_work_book_maintenance.go` · 파일 머리 | 이 경로는 모델이 닿지 못하는 운영자 전용 주소이고 회차 유지 경로와 공유하는 것은 백업 비교뿐이라, 두 경로가 하나처럼 흐르면 어느 한쪽의 변경이 다른 쪽의 증거를 옮겨 갈 수 있다. |
| `session_work_book_maintenance.go` · `workBookMaintenanceDir` | 한 대상의 실행 기록이 다른 대상의 기록으로 읽히면 안 되므로 회차 실행 디렉터리 옆에 두되 그 안에는 두지 않는다. |
| `session_work_book_maintenance.go` · `errBookApplyDrifted` | 복사본이 검증된 뒤 슬롯이 쓰였으면 그 증거로는 아무것도 적용하지 않고 원본을 그대로 두므로, 소유자가 새 복사본을 떠야 하는 이유가 남는다. |
| `session_work_book_maintenance.go` · `errBookNotReady` | 아무도 설명하지 못하는 행이 남아 있으면 이 슬롯은 전환 대상이 아니라는 뜻이므로, 오류 문구가 그 사실까지 말해야 호출자가 무엇을 고쳐야 하는지 안다. |
| `session_work_book_maintenance.go` · `preflight` | 쓰지 않으면서 어느 슬롯과 어느 대상을 향한 것인지 말하므로, 소유자가 엉뚱한 슬롯에 손대지 않게 한다. |
| `session_work_book_maintenance.go` · `backup` | 실행 디렉터리를 독점 생성하므로 두 소유자가 동시에 달려도 실행 하나와 거부 하나가 되고, 재시도는 기존 복사본을 덮어쓰지 않으며 새 실행이 옆에 생긴다. |
| `session_work_book_maintenance.go` · 적용 재시도 | 같은 적용을 다시 시도한 것은 두 번째 전환이 아니라 같은 답이어야 하므로, 그 구분을 코드 밖에서만 말할 수는 없다. |
| `session_work_book_maintenance.go` · 롤백 | 트랜잭션이 되돌려졌으니 슬롯과 대상은 그대로이고 실행 기록이 이유를 남기며, 드리프트는 새 복사본으로 재시도한다는 사실이 다음 소유자를 위한 지식이다. |
| `session_work_book_maintenance.go` · `workBookRequiredTables` | 사람이 읽는 기록과 전송 사실이 대조된 복사본만이 전환을 허가하고, 이미 전환된 슬롯의 복사본은 아무것도 허가하지 않으므로, 어느 표를 대조해야 하는지는 코드 형태만으로 드러나지 않는다. |
| `session_work_book_maintenance.go` · `workBookBackupVerified` | 경로가 없거나 다른 슬롯의 복사본이거나 무결성 검사가 통과하지 않았거나 개수를 대조하지 않은 복사본은 아무것도 허가하지 않으므로, 조건의 다섯 갈래가 코드에는 숫자로만 보인다. |
| `session_work_book_maintenance.go` · `workBookCarriedRelations` | 전환이 남겨야 하는 기록을 실행 기록에 적어야 전환의 증거가 성공만이 아니라 범위가 되므로, 이 목록이 무엇을 담는지 코드로 드러나지 않는다. |
| `session_work_book_maintenance.go` · `workBookConvert` | 순서가 의도적이어서 — 복사본을 내릴 트랜잭션 안에서 다시 대조하고 되돌릴 수 있는 것만 옮기고 저장된 트리거를 이 이미지의 본문으로 되살린 뒤 옮겨진 상태에서 사전검사를 통과시켜야 마지막에 대상을 내린다. |
| `session_work_book_maintenance.go` · SQLite writer 예약 | writer 예약은 데이터를 바꾸지도 않고 행 트리거도 깨뜨리지 않는 0행 UPDATE로 얻으므로, 그 사실을 모르면 이 코드가 왜 UPDATE를 하는지 알 수 없다. |
| `session_work_book_maintenance.go` · fence 단계 | 대조한 표에 사이에 끼어든 쓰기가 보이면 그것은 소유자가 새 복사본을 떠야 한다는 신호이므로, 이 조건이 멈춤의 이유라는 점이 코드에는 없다. |
| `session_work_book_maintenance.go` · carry 단계 | 옮기는 각 단계는 멱등이라 크래시 뒤 재시도해도 두 번 옮기지 않으며, 제한은 이번 실행이 검증한 기록에서 다시 유도되므로 그 이유가 코드에는 없다. |
| `session_work_book_maintenance.go` · 저장된 트리거 | 오래된 이미지가 쓴 슬롯은 사라질 테이블을 조인하는 트리거 본문을 담고 있어 내리면 평범한 턴 쓰기가 깨지고, SQLite는 본문을 쓰인 그대로 두므로 지우고 다시 만들어야 한다. |
| `session_work_book_maintenance.go` · 사전검사 재실행 | 아무도 설명하지 못하는 행이 하나라도 있으면 대상을 그대로 둔 채 여기서 멈추므로, 이 재실행이 전환의 조건이라는 점이 드러나지 않는다. |
| `session_work_book_maintenance.go` · 커밋 전 확인 | 「전환됨」과 「사실이 읽힌다」가 두 상태가 아니라 하나여야 하므로, 옮긴 기록을 확인한 뒤에야 커밋한다는 사실이 코드만으로는 불명확하다. |
| `session_work_book_maintenance.go` · `workBookStoredTriggers` | 이 이미지가 소유하는 트리거 이름이며 전환 중 `workReviewDecisionDDL` 에서 다시 만들어진다는 사실은 왜 이 목록이 여기 있는지 알려 준다. |
| `session_work_book_retired.go` · 파일 머리 | 전환은 슬롯 단위이고 슬롯 자신이 어느 상태인지 말하므로, 잘못 설정한 플래그에서 추론하지 않고 무엇도 두 번 알려주지 않아도 되며, 전환 후 두 호출이 갈리는 이유(한쪽은 되감기할 수 있고 다른 쪽은 past 답이 없다)가 여기에만 있다. |
| `session_work_book_retired.go` · `workRetiredBookDDL` | 이 DDL 을 살아 있는 스키마 밖의 여기에 둬야 이 테이블을 가진 데이터베이스가 이미 그 테이블을 가진 것뿐이 되므로, 그 이유가 코드에는 없다. |
| `session_work_book_retired.go` · `workRetiredBookTables` | 전환이 지우는 대상을 한 번만 이름 붙여야 운영 스키마와 검사 장치가 범위 disagrees 하지 않으므로, 그 이유가 코드에는 없다. |
| `session_work_book_retired.go` · `bookListingWait` | 도구 목록이 하나의 연결을 기다리는 시간에 상한을 두는 이유는 유지보수 트랜잭션이 길어져도 러너가 턴을 시작하지 못하는 일이 없어야 하기 때문이고, 그 상한이 2초인 값까지는 코드에 드러나지 않는다. |
| `session_work_book_retired.go` · `bookkeepingRetired` | 명확한 예가 아니면 아니라고 판단하는 근거는 두 실패의 대가가 다르기 때문이다 — 너무 오래 걸리면 거절 한 번으로 끝나고 너무 빨리 끊으면 미전환 슬롯에 필요한 호출이 사라진다 — 이 비대칭은 코드 형태만으로는 드러나지 않는다. |
| `session_work_book_retired.go` · `refuseRetiredBookRead` | 읽기 거부는 각 사실이 어디로 갔는지까지 말해야 호출자가 추측하거나 멈추지 않는다. |
| `session_work_book_retired.go` · `refuseRetiredBookWrite` | 전환 전에 커밋된 쓰기는 이 지점 앞에서 되감기되므로, 이 거부에 도달하지 않는다는 사실이 없다면 여기서 무엇이 빠졌다고 오해할 수 있다. |
| `session_work_book_retired_test.go` · `unmigratedSlot` | 이니셔티브 이 이미지가 남긴 그대로의 슬롯이며 소유자가 전환하기 전까지 물린 장부를 들고 있다는 사실이 픽스처의 기준이다. |
| `session_work_book_retired_test.go` · 네이티브 없는 스키마 충돌 | `sp_work_meta` 가 없는 데이터베이스에서 만든 표는 다음 열 때 네임스페이스 충돌로 읽히므로, 이 슬롯이 이 표보다 먼저 스키마를 갖게 됐다는 사실이 코드에는 없다. |
| `session_work_book_retired_test.go` · 전환된 슬롯의 재현 | 이 이미지가 만드는 데이터베이스에는 물린 장부가 없고 다시 열어도 늘지 않으며, 살아 있는 스키마는 덧붙이기로 매 열 때 실행되므로 남은 CREATE 가 전환된 슬롯에서 다음 재시작 때 호출을 되살릴 수 있다. |
| `session_work_book_retired_test.go` · 전환 경로 | 실제로 이관된 슬롯이야 단순히 만들어진 슬롯이 아니며, 덧붙이는 살아 있는 스키마가 매 열 때 실행된다는 것이 남은 CREATE 가 보이는 유일한 자리이므로, 이 구분이 코드만으로는 불명확하다. |
| `session_work_book_retired_test.go` · 되감기 | 이미 답한 쓰기가 같은 키로 다시 오면 원래 답을 그대로 되감기하고副作用 없이 끝나며, 되감기의 근거는 표가 아니라 영수증이라, 이 구분이 실제 동작의 핵심이다. |
| `session_work_book_retired_test.go` · 새 쓰기 거부 | 이 슬롯이 본 적 없는 키는 새 쓰기라 거부되며, 되감기와 새 거부를 가르는 기준은 키가 같은지가 아니라 답의 존재 여부이므로, 그 기준이 코드에는 없다. |
| `session_work_book_retired_test.go` · 읽기 거부 | 읽기에는 request_id 가 처음부터 없었으므로 되감을 past 답이 없고, 빈 기록으로 답하지 않고 outright 로 거절하므로 두 거절의 답이 다르다. |
| `session_work_book_retired_test.go` · `TestTheRetiredPairIsListedWhenTheSlotCannotBeRead` | 데이터베이스를 물을 수 없을 때조차 퇴역한 두 도구를 목록에서 숨기지 않는 이유는 추측으로 감추면 미전환 슬롯의 살아 있는 기록을 빼앗기 때문이며, 이 보존 규칙은 테스트 이름만으로는 드러나지 않는다. |
| `session_work_book_retired_test.go` · `TestStaleBookVersionPointsAtTaskGet` | 장부 버전이 낡았을 때 읽으라고 안내할 곳이 기장 도구 둘뿐이고 나머지 호출은 모든 슬롯이 지닌 `task_get` 을 가리키는 이유가 코드만으로는 드러나지 않는다. |
| `session_work_task_book_retire.go` · 파일 머리 | 이 읽기는 쓰기 트랜잭션을 열지 않고, 사실이 마지막 자리를 잃을 수 있는 종류를 행 단위로 이름 붙여야 사람이 결정할 수 있으며, 슬롯 소유자가 확인하고 사본을 확보한 뒤에야 전환하므로, 그 순서가 코드에만 있다. |
| `session_work_task_book_retire.go` · `workBookBlocker` | 값이 사람의 말을 담지 않고 키 이름이나 id 만 담는다는 사실이 사전검사가 사실 모양에 대한 증거라는 뜻이므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_retire.go` · blocker 종류 | 네 종류가 각각 마지막 자리가 사라질 사실을 가리키므로, 이 분류 자체가 막으려는 실패를 말해 준다. |
| `session_work_task_book_retire.go` · `workBookUnaccountedKeys` | 키의 존재 자체는 문제가 아니고, 소유자가 답할 질문과 그 답의 근거가 함께 있어야 사전검사가 대시보드의 숫자가 아니라 닫을 수 있는 일이 되므로, 그 구조가 코드에는 없다. |
| `session_work_task_book_retire.go` · `workBookPreflight` · `workBookPreflightTx` | 슬롯에 아무것도 없으면 준비된 답이고 블로커가 있으면 그 행별 이유를 말하며, 테이블이 없던 슬롯도 같은 답으로 받아들이므로, 이 규칙이 코드 형태만으로는 드러나지 않는다. |
| `session_work_task_book_retire.go` · `workBookTableExists` | 표 확인을 호출자의 트랜잭션이 아니라 핸들에서 하는 이유가 사전검사가 자체 읽기라는 사실이므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_retire_test.go` · 픽스처 | 픽스처가 공식 기록이 되풀이하지 않는 세션 관계·스킬 소유 승인 키·보존 키·읽히지 않는 details 를 담아야 블로커 네 종류가 각각 한 번씩 나오므로, 그 구성이 코드에는 없다. |
| `session_work_task_book_retire_test.go` · 승인 키 | 두 스킬 소유 키는 근거가 실려 있기 전까지 블로커이며, 태스크 어딘가에 dispatch 대상이 있다는 사실은 보존 기록이 무엇에 대한 것인지와 어떤 근거 위인지에 대해 아무것도 말하지 않으므로, 이 구분이 코드에는 없다. |
| `session_work_task_book_retire_test.go` · fences | 일반 호출은 공식 기록을 읽고 공식 기록이 없으면 넓히지 않고 거절하므로, 보관 전용으로 쓴 직접 hold 가 아무것도 허가하지 않는다는 사실이 코드에는 없다. |
| `session_work_task_book_retire_test.go` · 회수 검사 | 회수는 공식 기록이 작업자 결과를 회수했음을 보일 때만 허용되고, 물린 장부에만 묶인 세션은 더 이상 그 검사를 넓히지 않아 사전검사가 그 관계를 사람에게 내놓으므로, 이 대조가 코드에는 없다. |
| `session_work_task_book_slot_test.go` · `bookSlotShape` | 소유자가 측정한 모양(27 관계 전부 장부 전용, 19가 종료 태스크·8이 활성 태스크, 활성 8 전부가 보존 표식을 들고 그중 3개만 옛 seq/end_seq 쌍을 들고)을 픽스처가 그대로 재현하고, 그것이 판정이 아니라 기록이며 판단은 검사에 남기므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · `workInTx` | 핸들이 연결 하나만 허용하므로 트랜잭션을 열어 둔 채 제품 경로를 부르면 자기 자신과 교착하므로, 이 함수의 계약이 코드만으로는 드러나지 않는다. |
| `session_work_task_book_slot_test.go` · 승인 모양 | 소유자가 요청이 전혀 없는 태스크에서 측정한 다섯 승인 문장 모양을 그대로 쓰고, 27 관계와의 교집합은 한 번도 측정되지 않았으므로 어느 검사도 둘을 서로의 증거로 읽지 않으므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 보존된 제한 | 보존된 제한은 권한이 아니며 어떤 권리도 넓히지 않아야 하고(수집·회수·정산 세 동작이 각자의 공식 증거를 여전히 요구한다), 제한과 출처는 살아남지만 권한은 넓어지지 않아야 하므로, 이 대조가 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 명시적 목록·인용문 | 명시 목록은 문장이 아니라 목록 그대로 보존되고 인용문은 그 말과 출처를 함께 보존하며, 태스크 설명을 가리키던 것은 가리키는 포인터만 남고 사본은 남기지 않으므로, 이 구분이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 서로 다른 주장 | 행동·대상·출처·철회가 다르면 다른 주장이고 각각 자신의 행과 자신의 경로로 옮겨지므로, 다른 문장 옆에서 읽어내거나 접어 넣지 않는 규칙이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 중첩 모양 | 중첩된 모양은 자기 행동·자기 좁은 대상과 출처·자기 철회를 갖는데, 측정된 모양이 이 회귀를 붙들게 한 이유는 중첩 모양이 전부 `"[]` 로 옮겨왔어도 행은 보존된 것처럼 보였기 때문이므로, 그 사실이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 명시적 false | 명시적 false 는 존재하지 않음과 다르며(존재하지 않음은 행 자체가 없다), 둘을 같은 것으로 읽으면 안 되므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 사전검사와 옮김 | 사전검사는 아무도 설명하지 못하는 행만 이름 붙이고 옮김이 승인을 설명하는 것이며, 옮기기 전에는 모든 문장이 사람 앞에 있고 옮긴 뒤에는 제한이 보존되어 슬롯이 전환될 수 있으므로, 이 차이가 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 장부 전용 관계 | 장부 전용 관계는 활성·종료 여부와 보존 표식·옛 커서 쌍 유무에 관계없이 수집·회수·삭제 중 어느 것도 허가하지 않으며, 셋 중 어느 것도 공식 영수증이 아니고 종료 여부도 버릴 이유가 아니므로, 이 규칙이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 세션과 태스크의 짝 | 사전검사는 각 관계의 태스크 이름을 함께 말해야 하고 한 세션이 여러 태스크에 묶일 수 있으므로 사실은 세션이 아니라 짝이므로, 그 구분이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 열린 결정의 이관 | 기다리던 사람이 있던 슬롯은 이관 뒤에도 기다리는 것으로 읽혀야 하며, 그렇지 않으면 첫 상태 쓰기가 그들의 질문을 지나쳐 버리므로, 이 불변식이 코드에는 없다. |
| `session_work_task_book_slot_test.go` · 결정 레코드 | 결정이 레코드 속 다른 무엇의 사본이 아니어야 하므로 결정이 말하는 사실이 아닌 키는 옮겨오지 않으며, 없애는 대상은 「쓰는 사람이 거기에 둔 것」이라는 뜻의 열이기 때문에, 이 구분이 코드에는 없다. |
