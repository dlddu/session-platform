# 18차 판정 패스 — 세션 작업 보존(preserved) 관측·기록 계열 (2026-12-16)

**범위** — `data-plane/cmd/agent/` 의 세션 작업 보존 계열 여덟 파일.
L 표면 8행 362줄(판정 전 실측): `session_work_preserved_observation.go` 101 · `session_work_preserved_record.go` 64 ·
`session_work_qualifier_completion_test.go` 43 · `session_work_decision_keys_test.go` 37 ·
`session_work_preserved_fields_test.go` 33 · `session_work_path_collision_test.go` 33 ·
`session_work_standing_test.go` 32 · `session_work_hold_enforcement_test.go` 19.
E 표면 2행 4줄(판정 전 실측): `session_work_preserved_observation.go` 2 · `session_work_preserved_fields_test.go` 2.

**판정 기준** — `docs/comment-policy/README.md` 「필요성 시험」: 이 주석을 지우면 이 코드를 고치러 온
사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가.
**결과** — 제거 0줄 · 유지 366줄(아래 유지 목록의 사유 한 문장씩).

## 걷은 것 — 0줄

없다. 이 범위의 366줄은 모두 필요 사유를 댈 수 있었다 — 아래 유지 목록에 사유를 한 문장씩 적었다.
덩어리 안에서 가장 약한 것은 파일 머리의 서술이 아니라 **관측과 의무의 구분**이고, 그것도 코드에
없으면 「관측이 권한이 아니다」 와 「의무는 지금도 묶인다」 를 같은 것으로 읽어 오판한다.

## 유지 — 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `session_work_preserved_observation.go` · 파일 머리 | 관측이 네 범주(remote·local·artifact·closing)로 갈리고 불리언 세 상태가 구분된다는 사실이 코드 형태만으로는 드러나지 않는다 — 「확인했다」 와 「아무도 안 봤다」 를 같은 것으로 읽으면 소유자가 무엇을 믿어야 할지 알 수 없다. |
| `session_work_preserved_observation.go` · 파일 머리 · 권한 경계 | 관측은 권한이 아니고 의무가 아니라는 구분이 코드에 없어서, 읽은 사람이 옛 관측을 현재 권한으로 취급하게 된다. |
| `session_work_preserved_observation.go` · 파일 머리 · 자격증명 정규화 | 자격증명 필드는 「처리되었다는 관측」만 싣고 값은 절대 읽지 않는다는 규칙이 코드에 없어서, 이 파일을 고치는 사람이 값을 실어 보존할 수 있다. |
| `session_work_preserved_observation.go` · 범주 집합 앞 | 범주 집합이 닫힌 집합이라 배치할 수 없는 필드는 「기타」 가 아니라 이름으로 거부된다는 규칙이 코드 형태만으로는 드러나지 않는다. |
| `session_work_preserved_observation.go` · 값 상태 상수 앞 | 없는 필드는 아예 행을 만들지 않는 네 번째 상태라는 설명이 코드에 없어서, 필드가 없다는 사실과 거짓이 구별되지 않는다. |
| `session_work_preserved_observation.go` · 범주 맵 네 묶음 | 각 필드 이름이 어느 범주로 갈리는지(원격·로컬·유지물·마무리)는 코드의 키 이름만으로는 복원되지 않으므로, 소유자가 어느 종류의 증거를 찾는지 알 수 없다. |
| `session_work_preserved_observation.go` · 자격증명 필드 집합 | 자격증명 취급을 값이 아니라 **필드 이름**으로 결정한다는 규칙이 코드에 없어서, 필터링을 빠뜨리면 비밀 문자열이 행·거부 사유·로그로 새어나간다. |
| `session_work_preserved_observation.go` · 기록 상수 | 자격증명 필드가 남기는 값이 「기록되었다」 뿐이라는 사실이 코드에 없어서, 읽는 사람이 실제 값이 들어 있다고 오해한다. |
| `session_work_preserved_observation.go` · 의무 집합 | **현재의 의무**와 **당시의 관측**이 어느 필드에 속하는지 가르는 기준이 코드에 없고, 이 구분을 놓치면 옛 관측이 지금의 권한으로 쓰인다. |
| `session_work_preserved_observation.go` · 의무 타입 | 의무가 아무것도 허용하지 않고 금지만 걸어 둔다는 사실이 코드 형태만으로는 드러나지 않는다 — 읽는 사람이 권한으로 착각한다. |
| `session_work_preserved_observation.go` · `readPreservedObligations` | 이 태스크에 남아 있는 의무를 어디서 읽는지 알 수 없으면, 실행 전에 무엇을 지켜야 하는지 확인할 방법이 없다. |
| `session_work_preserved_observation.go` · 관측 타입 | 관측 한 줄이 담는 축(범주·이름·값·위치)이 코드에 없어서, 이 행이 무엇을 말한 것인지 되짚을 수 없다. |
| `session_work_preserved_observation.go` · `readPreservedObservations` | 한 태스크의 관측을 읽는 경로가 여기 하나이므로, 읽는 쪽과 쓰는 쪽이 같은 기록을 본다는 사실이 코드에는 없다. |
| `session_work_preserved_observation.go` · `statedObservationsOf` | 배치할 수 없는 필드를 **버리지 않고 이름으로 돌려준다**는 규칙이 코드 형태만으로는 드러나지 않는다 — 버리면 조용한 손실이 된다. |
| `session_work_preserved_observation.go` · 줄 끝 주석 · 미해결 의무 | 미해결 의무를 장부(owner preflight)에 남겨 두는다는 규칙이 코드 뒤 주석에만 있어, 책을 읽는 사람이 이 사실 없이 처리한다. |
| `session_work_preserved_observation.go` · 줄 끝 주석 · 의무 대 관측 | 의무가 관측이 아니라 의무로 실려 나간다는 구분이 줄 끝 주석에만 있어, 두 종류의 기록을 같은 것으로 다루게 된다. |
| `session_work_preserved_record.go` · 파일 머리 | 보존 기록이 무엇을 말하는지(무엇에 대한 것·어디서 온 말·당시의 근거·남겨진 상태)와 **결과 문장이 유일한 사본**이라 별도 열이 필요했다는 사실이 코드 형태만으로는 드러나지 않는다. |
| `session_work_preserved_record.go` · 파일 머리 · 옛 실패 | 「디스패치 대상이 하나라도 있으면 정산으로 봤다」 는 옛 규칙이 무엇을 놓쳤는지(apply 가 표를 버려 결과 문장도 함께 사라졌다)를 알 수 없으면 같은 판정을 되풀이한다. |
| `session_work_preserved_record.go` · `workPreservedRecord` | 보존 기록 한 줄의 열 구성이 코드에 없어서, 읽는 사람이 무엇이 원장이고 무엇이 파생인지 구분하지 못한다. |
| `session_work_preserved_record.go` · `Role` | 역할 이름이 함께 다녀야 하는 이유(제안은 승인이 아니고 과거 관측은 현재 관측이 아니다)가 코드에는 없다 — 필드만 보면 왜 문자열을 그대로 실어야 하는지 알 수 없다. |
| `session_work_preserved_record.go` · `readPreservedRecords` | 이 태스크의 보존 기록을 읽는 경로가 여기 하나이므로, 읽는 쪽과 쓰는 쪽이 같은 목록을 본다는 사실이 코드에 없다. |
| `session_work_preserved_record.go` · `workPreservationFactKeys` | 기록 자체의 사실 키 네 개가 무엇인지 알 수 없으면, 이 코드가 무엇을 정산으로 치고 무엇을 말로 남기는지 알 수 없다. |
| `session_work_preserved_record.go` · `workPreservationSentenceKeys` | 어딘가_else에도 없는 산문(보고·소견·작업이 취소되어 턴이 되기 전의 내용)을 품는 키가 따로 있다는 사실이 코드에 없다. |
| `session_work_preserved_record.go` · `statedPreservationOf` | 배치 불가능한 키를 **버리지 않고 미정산으로 돌려주어** preflight 와 apply 가 그 자리를 거부하게 한다는 규칙이 코드 형태만으로는 드러나지 않는다. |
| `session_work_preserved_record.go` · 소견 이름 정렬 | 소견 이름을 정렬해 읽는 순서를 안정적으로 만든다는 규칙이 코드에 없어서, 같은 기록이 매번 다른 순서로 보인다. |
| `session_work_preserved_record.go` · 미정산 키 | 이름 붙여 돌려주는 것이 목적이라는 사실이 코드에 없고, 여기서 놓치면 소유자는 어느 키가 문제인지 알 수 없다. |
| `session_work_preserved_record.go` · 기록과 관측의 경계 | 기록 자체가 아닌 것은 관측이고 그 관측 리더가 배치한다는 구분이 코드에 없어서, 무엇이 미정산으로 남는지 알 수 없다. |
| `session_work_preserved_record.go` · `preservationUnaccountedKeys` | 이 조회가 preflight 자신의 읽기이고 아무것도 쓰지 않는다는 사실이 코드에 없다 — 호출자가 부수효과를顾虑할지 알 수 없다. |
| `session_work_preserved_record.go` · `carryPreservedRecords` | 이관이 멱등하고 이미 이관된 슬롯은 그대로 둔다면, 재실행이 무엇을 기대하는지 알 수 없다. |
| `session_work_preserved_record.go` · `reconcilePreservedRecords` | 예전 이관 결과가 새 원본에 대한 증거가 아니라는 이유(그래서 다시 유도한다)가 코드에 없다. |
| `session_work_preserved_record.go` · 삭제 가드 | 이 코드가 유도한 행만 지우고 독립적으로 기록된 행은 건드리지 않는다는 경계가 코드에 없다 — 지우는 쪽이 무엇을 근거로 삼는지 알 수 없다. |
| `session_work_preserved_record.go` · `workPreservationAccountedSQL` | 이 조건이 「이 태스크에 디스패치 대상이 어딘가 있다」 가 **아님**을 밝히는 이유(그 옛 규칙이 결과 문장만 있던 기록을 통과시켜 apply 가 표와 함께 지웠다)가 코드에 없다. |
| `session_work_preserved_record.go` · `writePreservedObservations` | 관측을 기록의 사실 옆에 쓰고 자기 것이 아닌 행은 지우지 않는다는 규칙이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 픽스처 | 합성 픽스처가 데이터베이스 밖에 들고 있고 실 식별자·자격증명 값을 담지 않는다는 사실이 코드에 없어서, 시험 값을 안전하게 다룰 방법을 알 수 없다. |
| `session_work_preserved_fields_test.go` · `seedUnlinkedTerminal` | 이 픽스처가 어떤 상태의 레코드(세션도 없고 디스패치도 없는 취소 1건·완료 10건)를 심는지 알 수 없으면, 시험이 무엇을 검증하는지 알 수 없다. |
| `session_work_preserved_fields_test.go` · 시험 머리 | 이 시험이 무엇을 붙들고 있는지(불리언·0 개수·리스트·없는 필드가 그대로 보존되는지)와 그 실패가 어떤 손실인지가 코드 형태만으로는 드러나지 않는다. |
| `session_work_preserved_fields_test.go` · preflight 주석 | 이 배치 가능해야 하는 모양들만 통과하고 배치 불가능한 필드는 나타나지 않아야 한다는 계약이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 컨테이너 | 컨테이너가 자식들로 실리고 컨테이너 이름 자체는 아무것도 담지 않는다는 규칙이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 리스트·객체 | 리스트와 객체도 요소별로 자기 자리에서 실린다는 규칙이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 인덱스 경로 | 인덱스 경로가 필드가 아니라 경로로 묶인다는 규칙이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 없는 필드 | 아무도 쓰지 않은 필드는 거짓도 0 도 아닌 **없음** 이라는 구분이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 기록의 사실 | 기록 자체의 사실은 기록 행으로 온다는 분리가 코드에 없다. |
| `session_work_preserved_fields_test.go` · 유일한 보고 | 유일한 보고와 다섯 소견이 각자 제 자리로 온다는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 반례 | 상태 밖의 내용이 거짓 불리언 하나뿐인 기록을 택한 이유(산문만 실으면 아무것도 복원되지 않는다)가 코드에 없다. |
| `session_work_preserved_fields_test.go` · 배치 불가능 필드 | 여전히 배치할 수 없는 필드는 이름으로 거부되고, 자격증명 이름의 값은 끝까지 읽지 않는다는 규칙이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 자격증명 판정 | 자격증명 모양을 값이 아니라 이름으로 판정한다는 규칙이 코드에 없다 — 값으로 판정하면 값이 새어나갈 수 있다. |
| `session_work_preserved_fields_test.go` · 줄 끝 주석 두 곳 | 「산문을 제외한 나머지는 아래에서 확인한다」 와 「기록 자체의 사실은 아래에서 확인한다」 의 구분은 줄 끝 주석에만 있어, 코드를 읽는 사람이 무엇이 검사 대상인지 알 수 없다. |
| `session_work_qualifier_completion_test.go` · 픽스처 테이블 | 이 시험이 **#478 이 만든 그대로의 테이블 모양**에서 출발한다는 사실(정성자 열이 아예 없는 상태)와 그 리비전 해시가 코드에 없다 — 열이 업그레이드로 생기는 시점을 알 수 없다. |
| `session_work_qualifier_completion_test.go` · 기대값 픽스처 | 기대값을 데이터베이스나 구현에서 읽어 오지 않고 여기 고정한다는 사실이 코드에 없다 — 시험이 구현을 그대로 베끼는지 알 수 없다. |
| `session_work_qualifier_completion_test.go` · 중첩 항목 | 중첩 항목이 직접 키 셋과 스코프 여부를 어떻게 말하는지, 그리고 저장소가 대상(target)과 다른 사실이라는 구분이 코드에 없다. |
| `session_work_qualifier_completion_test.go` · `seedReleasedQualifierSlot` | 옛 형태의 행을 먼저 심고 업그레이드로 열이 생기게 하는 순서가 코드에 없다 — 열이 없던 상태가 왜 시험 대상인지 알 수 없다. |
| `session_work_qualifier_completion_test.go` · 테이블 되돌리기 | 시험이 테이블을 배포된 모양으로 되돌리는 이유(열이 정말 업그레이드로 arrives 해야 한다)가 코드에 없다. |
| `session_work_qualifier_completion_test.go` · 시험 머리 | 정성자 열이 없던 때 쓰인 행도 좁혀지기를 되찾아야 한다는 사실과, 동일성 일치에서 유도 해시가 찍히고 말아 새 읽은 문장이 기록되지 않았던 실패가 코드에 없다. |
| `session_work_decision_keys_test.go` · 기대값 픽스처 | 기대 결정이 이관이나 데이터베이스에서 읽어 온 것이 아니라 여기 고정되어 있다는 사실이 코드에 없다. |
| `session_work_decision_keys_test.go` · 제외 문장 픽스처 | 제외 문장 중 다섯 건만 본문에 있고 셋은 여기만 있다는 사실이 코드에 없으면, 검사할 문장 집합을 알 수 없다. |
| `session_work_decision_keys_test.go` · 제약·공개 범위 픽스처 | 제약 둘과 공개 범위 하나가 형식 행에도 본문에도 없다는 사실이 코드에 없다 — 어디까지 읽어들여야 하는지 알 수 없다. |
| `session_work_decision_keys_test.go` · `decisionRecord` | 합성 레코드가 제한 목록이 받지 않던 키 아래의 결정과 저장소 좁히기·형제 동작을 담는다는 사실이 코드에 없다. |
| `session_work_decision_keys_test.go` · 이전 경계 픽스처 | 이전 경계가 상태별로 하나씩 있다는 사실(과거 기록이지 현재 권한이 아님)이 코드에 없다. |
| `session_work_decision_keys_test.go` · `seedDecisionSlot` | 옛 형식의 행을 눕혀 업그레이드로 정성자 열이 기본값과 함께 오는지 확인하는 이유가 코드에 없다. |
| `session_work_decision_keys_test.go` · 본문 중복 픽스처 | 다섯 건의 제외가 본문에도 있는 상태에서 개수가 바뀌지 않아야 한다는 규칙이 코드에 없다. |
| `session_work_decision_keys_test.go` · 독립 행 픽스처 | 조합 업그레이드 사례를 시험하기 위해 독립적으로 기록된 행을 하나 두는 이유가 코드에 없다. |
| `session_work_decision_keys_test.go` · 시험 머리 | 각 결정이 자기 동작·대상·출처로 한 번씩 배정되고 범위가 범위 그대로 남아야 한다는 계약이 코드에 없다. |
| `session_work_decision_keys_test.go` · 업그레이드 순서 | 업그레이드 → 백업 확인 → apply 한 번 → 재시작 이 순서가 계약이라는 사실이 코드에 없다. |
| `session_work_decision_keys_test.go` · 확인 항목 다섯 | 검사할 다섯 가지(각각의 배정·제약과 범위·저장소 좁히기·형제 제외·과거 경계)가 코드 형태만으로는 드러나지 않는다. |
| `session_work_decision_keys_test.go` · `jsonListContains` | 이 도우미가 구현의 서식(JSON 이외)을 신뢰하지 않는다는 전제가 코드에 없다. |
| `session_work_decision_keys_test.go` · 과거 경계 시험 | 과거의 더 넓은 경계가 현재의 동작을 가능하게 하지 않고, 모르는 키 하나가 변환 전체를 거부하지 않는다는 규칙이 코드에 없다. |
| `session_work_decision_keys_test.go` · 알 수 없는 메모 | 알 수 없는 메모가 어떤 문장으로도 옮겨 적히지 않는다는 사실이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 픽스처 | 두 개의 의무와 통제 슬롯이 각각 어떤 모양인지(#7 은 금지 + 과거 청결/원격 관측, #24 은 금지 + 미推送 분기·커밋)와 모든 값이 합성이라는 사실이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 할당 수집 | 슬롯의 실제 루프백 워커 영수증을 수집한다는 사실이 코드에 없다 — 시험이 무엇을 기다리는지 알 수 없다. |
| `session_work_hold_enforcement_test.go` · 중첩 불리언 | 중첩 불리언이 명시적인 false 로 실리고 결코 **없음** 과 구별된다는 사실이 코드에 없다 — 옛 문장 맵이 값이 아닌 항목을 건너뛰어 슬롯이 준비됨으로 통과했던 실패를 알 수 없다. |
| `session_work_hold_enforcement_test.go` · 형제 결측 | 쓰이지 않은 형제는 없음으로 남는다는 규칙이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 비불리언 형제 | 같은 컨테이너의 비불리언 형제도 살아남아야 한다는 규칙이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 자격증명 값 | 자격증명 값이 어느 깊이에서도 컨테이너·문자열 열·일반 읽기·거부 사유로 복사되지 않는다는 사실이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 합성 표식 | 자격증명 자리에는 무해한 합성 표식만 놓였다는 사실이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 표식 부재 | 슬롯 어디에도 그 표식이 나타나지 않는다는 것을 확인하는 이유가 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 일반 읽기 | 일반 읽기 쪽으로도 새지 않는다는 확인이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 자격증명 주제 | 자격증명 주제는 관측만 싣고 두 상태가 구별된다는 규칙이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 비민감 형제 | 같은 컨테이너의 비민감 형제(0 셋과 참조 포함)가 살아남는다는 규칙이 코드에 없다. |
| `session_work_path_collision_test.go` · `collidingRow` | 이 픽스처가 **같은 자리**에 이관이 스스로 쓰는 경로와 독립 제한을 겹쳐 두는 이유(경로 접두사는 행의 작성자를 말해주지 못한다)가 코드에 없다. |
| `session_work_path_collision_test.go` · `collidingFixture` | 725 입력을 재현한다는 사실과 어디에서 무엇을 가져왔는지가 코드에 없다 — 픽스처를 다시 만들 방법이 없다. |
| `session_work_path_collision_test.go` · 픽스처 입력 | 독립 출처와 이관이 쓰는 경로라는 두 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 철회 픽스처 | 52개 비차단 행 중 26개에 명시적 철회가 있다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · `seedCollidingFixture` | 독립 제한의 문장과 출처가 장부에서 오지 않아 기록에 대한 어떤 규칙으로도 재현할 수 없다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 시험 머리 | 경로가 겹치는 독립 제한은 이관이 지울 대상이 아니고 명시적 철회도 함께 남아야 한다는 규칙이 코드에 없다. |
| `session_work_path_collision_test.go` · 시험 머리 · 측정값 | 725 가 `4570fa6` 에서 잰 값(전환 전 두 레인 모두 52/52 와 26/52, 전환 후 0/52 와 철회 없음)이 코드에 없으면, 이 검사가 무엇을 붙들며 있는지 알 수 없다. |
| `session_work_path_collision_test.go` · 업그레이드 | v3 업그레이드가 열을 이름으로 붙이는 것을 확인하는 이유가 코드에 없다. |
| `session_work_path_collision_test.go` · 표식 결과 | 경로만 근거로 이관 자신의 행으로 표시된 것이 없다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 허용 문장 | 같은 시점에 실린 허용 문장까지 함께 확인한다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · `countIndependent` | 두 레인을 읽어 독립 제한과 철회를 세고 픽스처와 대조한다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 재시도 | 기록과 정확히 같은 행은 복제하지 않고 채택하며, 다시 시도해도 복제도 부활도 없다는 규칙이 코드에 없다. |
| `session_work_path_collision_test.go` · 두 사례 | 재현 가능한 행과 재현 불가능한 행의 구분이 코드에 없다 — 무엇을 채택하고 무엇을 두는지 알 수 없다. |
| `session_work_standing_test.go` · 기대값 픽스처 | 기대값이 데이터베이스 밖에도 이관의 출력 밖에도 고정되어 있다는 사실이 코드에 없다. |
| `session_work_standing_test.go` · `standingRecord` | 기록이 옛 생성기와 현재의 검증된 원본 두 모양으로 주어지고 `stated` 가 nil 이면 기록에서 결정이 사라졌다는 뜻이라는 사실이 코드에 없다. |
| `session_work_standing_test.go` · `seedStandingSlot` | 옛 생성기 행이 같은 자리에 같은 출처로 있는지, 그리고 독립 출처 행·빈 경로 행을 함께 두는 이유가 코드에 없다. |
| `session_work_standing_test.go` · 배포된 테이블 모양 | 행이 새 열보다 먼저 쓰였다는 사실(그래서 이전 열 모양으로 심는다)이 코드에 없다. |
| `session_work_standing_test.go` · 같은 문장 경로 | 같은 문장을 담은 경로라도 출처가 다르면 자기 결정이라는 규칙이 코드에 없다. |
| `session_work_standing_test.go` · 빈 경로 | 출처가 전혀 없는 빈 경로는 출처를 알 수 없으므로 알 수 없음으로 표시한다는 규칙이 코드에 없다. |
| `session_work_standing_test.go` · `convertStandingSlot` | 소유자의 경로를 한 번 돌리고 재시작한 뒤 열린 슬롯을 돌려주는 것이 시험의 절차라는 사실이 코드에 없다. |
| `session_work_standing_test.go` · 재시도 | 같은 실행을 다시 돌려도 부활도 복제도 없다는 확인이 코드에 없다. |
| `session_work_standing_test.go` · 시험 머리 | 검증된 기록이 수정·삭제·철회하면 옛 생성기 행은 더 이상 현재가 아니고 그래도 양쪽 레인에서 귀속 가능한 과거 관측으로 읽힌다는 규칙이 코드에 없다. |
| `session_work_standing_test.go` · 시험 머리 · 측정값 | 731 이 `c6d005d1` 에서 잰 값(수정 시 두 제한이 모두 현재로 읽힘, 삭제 시 첫 제한이 남음, 철회 시 철회 시각 없는 행이 옆에 남음)이 코드에 없으면 이 검사가 무엇을 붙들고 있는지 알 수 없다. |
| `session_work_standing_test.go` · 첫 제한 | 첫 제한은 이제 현재가 될 수 없다는 사실이 코드에 없다. |
| `session_work_standing_test.go` · 철회 시각 | 문장 하나만 남고 철회 시각 없는 짝 행은 없다는 확인이 코드에 없다. |
| `session_work_standing_test.go` · 과거 보존 | 옛 문장이 과거로 남고 읽힌다는 확인이 코드에 없다. |
| `session_work_standing_test.go` · 동시 제한 | 다른 출처의 동시 제한이 같은 자리에서 값과 효과를 유지하고 출처 없는 행은 추측하지 않고 알 수 없음으로 표시된다는 규칙이 코드에 없다. |
| `session_work_standing_test.go` · 재시도 후 중복 | `convertStandingSlot` 이 이미 돌린 재시도 뒤에도 중복이 없다는 확인이 코드에 없다. |
| `session_work_standing_test.go` · `standingJSON` | 기대값이 구현의 서식을 빌리지 않도록 픽스처 자체의 기록을 인코딩한다는 사실이 코드에 없다. |
