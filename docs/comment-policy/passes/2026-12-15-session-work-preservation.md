# 2026-12-15 판정 패스 — 회차 보존 fixture 축

범위: L 표면 4행 — `data-plane/cmd/agent/session_work_scope_list_test.go` ·
`data-plane/cmd/agent/session_work_preservation_fixture_test.go` ·
`data-plane/cmd/agent/session_work_preservation_report_test.go` ·
`data-plane/cmd/agent/session_work_independent_restriction_test.go`.
**127줄 판정 — 제거 62 · 유지 65.** 기준은 `docs/comment-policy/README.md` 「필요성 시험」과 「판정 규칙」.

## 제거 목록

| 파일 | 심볼 | 제거 | 이미 말하는 곳 | 유형 |
| --- | --- | ---: | --- | --- |
| `session_work_scope_list_test.go` | `scopeListSlot` | 3줄 | 아래 픽스처 JSON 리터럴과 측정 블록 | 선언 재진술 · 픽스처 값 설명 |
| `session_work_scope_list_test.go` | 픽스처 `q-one`~`q-five` | 5줄 | 바로 아래 JSON 리터럴 | 픽스처 데이터 재진술 |
| `session_work_scope_list_test.go` | `TestAScopeStatedAsAListSurvivesTheConversion` | 9줄 | `at(...)` 단언들 | 판정 결과 서술 · 장식 구분선 |
| `session_work_scope_list_test.go` | `TestTheMeasuredListShapesAllSurvive` | 6줄 | 단언과 `wantItems` 산식 | 판정 결과 서술 · 산식 재진술 |
| `session_work_scope_list_test.go` | 픽스처 구성(`limitRows`·`nestedLists`) | 2줄 | 순회 코드 | 픽스처 구성 재진술 |
| `session_work_preservation_fixture_test.go` | `TestPreservationRecordsAndTheirResultsSurviveTheConversion` (첫 단락) | 4줄 | `again.work(task_get)` 비교와 `workTableIsThere` 검사 | 판정 결과 서술 · 장식 구분선 |
| `session_work_preservation_fixture_test.go` | 같은 테스트의 절차 재진술 | 1줄 | 바로 아래 `s.Close()` | 절차 재진술 |
| `session_work_preservation_fixture_test.go` | 단언 재진술 (a)·(b)·목표 소실 | 5줄 | `completed` 순회 단언과 `again.work` 비교 | 판정 결과 서술 |
| `session_work_preservation_fixture_test.go` | 픽스처 `seedTaskBook` | 2줄 | 바로 아래 맵 리터럴 | 픽스처 값 재진술 |
| `session_work_preservation_report_test.go` | `cancelledReportSlot` | 2줄 | 아래 코드가 같은 사실을 만든다 | 선언 재진술 |
| `session_work_preservation_report_test.go` | `TestTheFullReportAndEveryNamedFindingAreRecovered` | 1줄 | `byPath` 조회와 `reportFixtureFindings` 순회 | 장식 구분선 |
| `session_work_preservation_report_test.go` | 같은 테스트의 단언 재진술 | 3줄 | `byPath` 조회와 순회 단언 | 판정 결과 서술 |
| `session_work_preservation_report_test.go` | `TestNestedQualifiersKeepTheirShape` | 3줄 | 테스트가 만드는 한정자 값 | 픽스처 값 재진술 |
| `session_work_preservation_report_test.go` | 픽스처 `do_not_archive_or_delete` | 2줄 | 바로 아래 맵 리터럴 | 픽스처 값 재진술 |
| `session_work_independent_restriction_test.go` | `scopeFixtureRows` | 1줄 | 유지 목록의 같은 사실 | 장식 구분선 |
| `session_work_independent_restriction_test.go` | `scopeRow` | 1줄 | `Source:` 초기값 | 구조체 필드 재진술 |
| `session_work_independent_restriction_test.go` | `seedScopeFixture` | 3줄 | 함수 몸통 | 선언 재진술 |
| `session_work_independent_restriction_test.go` | `TestAnIndependentlyRecordedRestrictionSurvivesTheConversion` | 3줄 | `before` 집계와 `s.Close()` | 판정 결과 서술 · 장식 구분선 |
| `session_work_independent_restriction_test.go` | 절차 재진술 | 4줄 | `before` 집계와 `s.Close()` | 절차 재진술 |
| `session_work_independent_restriction_test.go` | 픽스처 INSERT·UPDATE | 2줄 | 바로 아래 SQL 리터럴 | 픽스처 데이터 재진술 |

## 유지 목록

| 파일 | 묶음(심볼) | 필요 사유 |
| --- | --- | --- |
| `session_work_scope_list_test.go` | `TestAScopeStatedAsAListSurvivesTheConversion` | 리스트로 적힌 허용이 조용히 사라져도 preflight 가 ready 로 답하는 실측 실패를 이 테스트가 고정한다 |
| `session_work_scope_list_test.go` | 같은 테스트의 2번 항목 | 기록이 말한 것이 그것뿐이면 허용이 사라질 때 행 전체가 사라진다 |
| `session_work_scope_list_test.go` | `TestTheMeasuredListShapesAllSurvive` | 62/343/35/137 수치가 실측값이 아니라 이 픽스처가 대체하는 보고서의 값임을 밝힌다 |
| `session_work_scope_list_test.go` | 같은 테스트의 픽스처 구성 | 나머지를 마지막 행에 몰아 총합을 정확히 맞추는 픽스처 계산 규칙 |
| `session_work_preservation_fixture_test.go` | `preservationSlot` | 픽스처가 대체하는 보존 모양(기록 11개·취소 1개·결과 문장 5개)이 왜 이 조합인지 밝힌다 |
| `session_work_preservation_fixture_test.go` | 같은 심볼의 픽스처 값 | 식별자·문장이 모두 픽스처용으로 지어졌음을 밝힌다 |
| `session_work_preservation_fixture_test.go` | `TestPreservationRecordsAndTheirResultsSurviveTheConversion` | 이전 판정에서 기록이 있어도 preflight 가 ready 를 답하고 표가 버려진 실패를 이 테스트가 고정한다 |
| `session_work_preservation_fixture_test.go` | `TestAPreservationRecordStatingNothingIsRefused` | 누가 행동할 수 없는 기록을 거부하고 거부 사실이 재시작을 넘어 남아야 한다는 규칙 |
| `session_work_preservation_report_test.go` | `reportFixtureFindings` | 기대 문장이 DB 밖 픽스처여야 변환이 건드리지 않은 값과 비교된다 |
| `session_work_preservation_report_test.go` | `TestTheFullReportAndEveryNamedFindingAreRecovered` (반례) | 상태 행만 살아 보고 보고서·소견이 함께 사라진 과거 실패를 이 테스트가 고정한다 |
| `session_work_preservation_report_test.go` | 같은 테스트의 문장 비교 | 제안·관측·승인의 구분이 문장과 함께 보존되어야 하고 역할이 평탄화되지 않아야 한다 |
| `session_work_preservation_report_test.go` | `TestAKnownStatePlusAnUnplaceableKeyIsRefused` | 배치할 수 없는 키가 있으면 무엇이든 바뀌기 전에 이름으로 거부되고 예전에는 통과하던 모양을 고정한다 |
| `session_work_preservation_report_test.go` | `TestAPreservationDutyIsCarriedAndEnforcedAtReclaim` | 관측(그 시점의 사실)과 의무(지금의 구속)의 구분이 언제나 실어·거부 기준을 가르는 이유 |
| `session_work_preservation_report_test.go` | `TestNestedQualifiersKeepTheirShape` | 저장소 게이트와 별도 저장소 게이트는 별개의 요구이므로 하나가 다른 하나를 대신할 수 없다 |
| `session_work_independent_restriction_test.go` | `scopeRow` | 비교 기준이 변환이 건드리지 않은 DB 밖 픽스처여야 한다 |
| `session_work_independent_restriction_test.go` | `scopeFixtureRows` | 픽스처가 대체하는 보고된 생성기의 모양과 일부러 반복한 행의 이유 |
| `session_work_independent_restriction_test.go` | 같은 심볼의 독립 제한 | 독립 기록 제한은 legacy JSON 으로 재현되지 않으므로 별도 원본으로 남아야 한다 |
| `session_work_independent_restriction_test.go` | `TestAnIndependentlyRecordedRestrictionSurvivesTheConversion` | 이전 판정에서 독립 제한 행 전체가 지워졌고 행 수는 그대로 보여 변환이 완전해 보였다는 실패를 고정한다 |
| `session_work_independent_restriction_test.go` | `TestReconcileFollowsEachOriginSeparately` | 출처가 다르면 같은 문장이라도 합치지 말고 옛 출처가 말하지 않은 항목을 되살리지 말아야 한다 |

## 판정 뒤 남은 것

- 원장 L 표면의 이 4행은 판정 `완료` — 남은 미판정 373행은 다음 판정 슬라이스의 몫이다.
- 제거한 주석은 git 이력에 남는다.
