# 2026-12-26 — 작업 회차·보존 검증 축 주석 필요성 판정

- task: `rct_20261214-0002` · 모델 `tbm_session-platform-comment-necessity`
- 범위: 원장 **L 표면 19행 / 390줄 + E 표면 1행 / 2줄 = 392줄** (판정 전 주석 줄 합계, 정의 「판정 슬라이스」 예산 400줄 이내) — **제거 70줄 · 유지 322줄**
- 판정 기준: `docs/comment-policy/README.md` 「필요성 시험」·「유지 대상」·「판정 규칙」·「운영 규칙 — 포인터는 남기고, 포인터가 가리키는 내용의 사본은 지운다」
- 축: 작업 회차(work round)·보존 기록(preservation)·독립 제한(independent restriction)·모니터 회차 검증 — 파일 19개
- 코드 변경: 주석 삭제만. 실행 코드·단언·시험 입력은 그대로다(gofmt 가 같은 블록의 키 정렬만 한 것이 2곳 있다).

## 제거 목록

제거한 줄마다 「어느 심볼이 이미 이 내용을 말하는가」를 적었다. 지문·식별자만으로 복원되지 않는
정보는 없었고, 남긴 주석이 그 자리를 말한다.

| 파일 · 심볼 | 이미 말하는 곳 | 제거 이유 |
| --- | --- | --- |
| `session_work_app_view_test.go` · `TestWorkViewsServeDescriptionWithoutTheBook` | 같은 심볼의 `DROP TABLE IF EXISTS sp_work_task_book` 문장과 그 뒤의 단언들 | 「슬롯이 전환되어 표가 없다」·「목록·상세·턴이 모두 답하고 description 은 그대로」는 코드와 단언이 그대로 말하는 내용이다 |
| `session_work_book_tamper_test.go` · `TestApplyRefusesAValueChangeThatKeepsEveryCount` | 같은 심볼의 `UPDATE sp_work_task_book` 문장과 `bookDumpOf` 비교 단언 | 「같은 바이트 길이를 제자리에서」·「아무것도 이관되지도 DROP 되지도 않았다」·「슬롯의 값이 훼손 전과 같다」·「다시 시도해도 거절된다」·「새 백업이 지금의 슬롯을 검증하고 전환한다」는 아래 코드와 단언의 재진술이다 |
| `session_work_book_tamper_test.go` · `TestApplyRefusesASwappedCopyOfTheSameSize` | 같은 심볼의 `newBookOperator(t, other).backup()` 호출과 뒤따르는 단언 | 「다른 슬롯이 자기 사본을 가져가 이 run 의 자리에 놓는다」·「새 run 은 이 슬롯이 진짜로 가져간 사본으로 전환된다」는 픽스처 코드와 단언이 말하는 내용이다 |
| `session_work_book_upgrade_test.go` · `TestASlotBuiltBeforeTheRestrictionPathsStillReadsAndConverts` | 같은 심볼의 `DROP TABLE`/`CREATE TABLE` 문장과 뒤따르는 `task_get`·`newBookOperator` 단언 | 「슬롯을 출시본 모양으로 되돌린다」·「같은 버전으로 다시 열면 열이 이름 단위로 늘고 실린 행이 남는다」·「통상 읽기가 없는 이름에서 실패하지 않고 답한다」·「소유자 경로가 끝까지 통한다」는 코드와 단언의 재진술이다 |
| `session_work_book_upgrade_test.go` · `slotDirOf` | 함수 이름과 반환값 | 「슬롯의 데이터베이스가 사는 디렉터리」는 서명이 그대로 말하는 내용이다 |
| `session_work_book_upgrade_test.go` · `TestTheApplyPreservesTheVerifiedOriginalNotTheEarlierCarry` | 같은 심볼의 `carryOneSlot` 호출·`UPDATE` 문장과 뒤따르는 `task_get` 단언 | 「슬롯을 열면 그때의 기록에서 한 번 이관된다」·「기록을 같은 바이트 길이로 고치고 새 사본을 뜬다」·「통상 읽기가 이 run 이 검증한 원본을 답한다」는 아래 코드와 단언이 말한다 |
| `session_work_book_upgrade_test.go` · `TestTheApplyInventsNothingForATaskWithNoRemainingOriginal` | 같은 심볼의 `DELETE FROM sp_work_task_book` 문장 | 「한 작업의 옛 원본을 사본을 뜨기 전에 지운다」는 그 `DELETE` 문장이 말한다 |
| `session_work_hold_enforcement_test.go` · `collectHoldWorker` | 함수 이름과 안의 호출 | 「배정을 내고 SID 의 실제 루프백 워커 영수증을 모은다」는 함수 이름과 호출이 말한다 |
| `session_work_hold_enforcement_test.go` · `TestNestedExplicitFalsesAreCarriedIndividually` | 같은 심볼의 경로 조회 단언 | 「한 번도 쓰이지 않은 형제는 absent 다」·「같은 컨테이너의 비불리언 형제도 살아남는다」는 단언이 말한다 |
| `session_work_hold_enforcement_test.go` · `TestACredentialValueIsNeverCopiedAnywhere` | 같은 심볼의 `const marker` 선언과 표·레인 순회 단언 | 「자격 증명 값이 설 자리에 무해한 표식」·「슬롯 어디에도 표식이 없다」·「통상 읽어에도 두 레인 어느 쪽에도 없다」·「자격 증명 주체는 관측과 두 상태를 distinction 한다」·「같은 컨테이너의 비민감 형제도 살아남는다」는 코드와 단언의 재진술이다 |
| `session_work_independent_restriction_test.go` · `scopeFixtureRows` | 같은 심볼의 `Source` 필드 값 | 「자기 출처, 옛 기록과 독립」은 필드 값이 말한다 |
| `session_work_independent_restriction_test.go` · `TestAnIndependentlyRecordedRestrictionSurvivesTheConversion` | 같은 심볼의 앞뒤 단언 | 「전환 전 두 레인이 모든 독립 제한을 읽는다」·「재시작 후 픽스처와 대조한다」는 아래 단언이 말한다 |
| `session_work_independent_restriction_test.go` · `TestReconcileFollowsEachOriginSeparately` | 같은 심볼의 `INSERT`·`UPDATE` 문장 | 「같은 문장, 다른 출처와 대상」·「옛 원본은 좁혀진다」는 그 문장들이 말한다 |
| `session_work_monitor_row_test.go` · `TestOpeningASlotDropsTheMonitorRowAndKeepsTheWork` | 같은 심볼의 단언 | 「모니터 행은 떨어지고 작업은 그대로, 다시 열어도 표는 돌아오지 않는다」는 단언의 재진술이다 |
| `session_work_monitor_row_test.go` · `TestEveryStoredSlotLosesTheMonitorRow` | 같은 심볼의 파일 순회 단언 | 「옛 이미지가 쓴 모든 파일이 그 표를 갖고, 모두 그것 없이 서비스된다」는 단언이 말한다 |
| `session_work_open_decision.go` · `openReviewTurn` | 함수 이름·시그니처와 `offerStands` | 「open review 가 물은 회차, 아니면 nil」은 서명이 그대로 말하는 내용이다 |
| `session_work_path_collision_test.go` · `collidingFixture` | 같은 심볼의 `Source`·`SourcePath` 필드 값 | 「725 의 리터럴: 독립 출처와 carry 자신도 쓰는 경로」·「52 개 비차단 행 중 26 개가 명시적 철회」는 필드와 반복문이 말한다 |
| `session_work_path_collision_test.go` · `TestAnIndependentRestrictionAtACollidingPathIsNotDeleted` | 같은 심볼의 `s.Close()` 재개방과 뒤따르는 단언 | 「v3 업그레이드 자체: 열 이름 단위로 열이 늘도록 다시 연다」·「경로만 근거로 carry 자신의 것으로 표시되지 않았다」·「허용 문장도 함께 이관됐다」는 코드와 단언이 말한다 |
| `session_work_path_collision_test.go` · `TestAdoptionIsByProofAndRetryAddsNothing` | 같은 심볼의 `INSERT` 문장 둘 | 「(a) 앞선 carry 가 진짜 쓸 수 있었던 행」·「(b) 같은 충돌 경로에 자기 출처와 문장을 가진 행」은 그 `INSERT` 들이 말한다 |
| `session_work_preservation_fixture_test.go` · `TestPreservationRecordsAndTheirResultsSurviveTheConversion` | 같은 심볼의 `s.Close()` 재시작과 뒤따르는 단언 | 「재시작하고 두 레인으로 읽는다」·「(a) 완료된 열 개의 기록이 자기 대상·출처·grounds 를 유지한다」·「(b) 다섯 결과 문장이 온전히 순서대로」·「대상은 사라지고 결과 문장이 복사되지 않았다」는 코드와 단언의 재진술이다 |
| `session_work_preservation_fixture_test.go` · `TestAPreservationRecordStatingNothingIsRefused` | 같은 심볼의 `seedTaskBook` 픽스처 리터럴 | 「keep / unpushed / uncollected / unclassified, 무엇에 대한 것인지 어디서 왔는지 어떤 grounds 인지 말한 것이 없다」는 픽스처 리터럴이 말한다 |
| `session_work_preservation_report_test.go` · `TestTheFullReportAndEveryNamedFindingAreRecovered` | 같은 심볼의 `byPath` 조회와 뒤따르는 단언 | 「보고서 그 자체」·「각 발견을 자기 이름으로 개별적으로」·「어느 문장도 다른 곳으로 복사되지 않았다」는 아래 조회와 단언이 말한다 |
| `session_work_preserved_fields_test.go` (E 표면) · `TestEveryObservedPreservationFieldIsCarried` | 같은 심볼의 `switch` 문 케이스 이름(`state`·`prose`) | 「기록 자체의 사실은 아래에서 확인한다」·「산문도 아래에서 확인한다」는 그 케이스 라벨과 코드가 그대로 말하는 내용이다. 이 두 줄을 지우니 이 파일의 E 표면 주석이 0줄이 되어 원장 E 표에서 이 행을 뺀다. |
| `session_work_preserved_fields_test.go` · `TestEveryObservedPreservationFieldIsCarried` | 같은 심볼의 단언 | 「기록 자체의 사실은 기록 행으로 온다」·「유일한 보고서와 다섯 개의 이름 붙은 발견, 각각 자기 자리로」는 아래 단언이 말한다 |

## 유지 목록

남긴 주석은 같은 사유를 공유하는 묶음마다 필요 사유 한 문장을 적었다. 사유가 없는 유지는 없다.

| 파일 · 묶음 | 남긴 줄 | 필요 사유 (한 문장) |
| --- | ---: | --- |
| `session_work_app_view_test.go` · 목록·상세 경로 | 4 | 슬롯에 표가 전혀 없어도 앱의 목록과 상세가 `description` 원문을 줄바꿈까지 그대로 돌려주어야 하므로, 이 패스가 없으면 표가 사라진 것이 조용히 통과한다. |
| `session_work_app_view_test.go` · 사이드카 경로 | 2 | 컨트롤 플레인이 중계하는 사이드카 조회를 앱 화면과 같은 경로로 실측하지 않으면 화면 밖의 조회만 깨지는 일이 숨는다. |
| `session_work_book_tamper_test.go` · 값 비교 도구 | 2 | 변환이 읽는 값 전체를 통째로 비교해야 한 바이트만 바꾼 거부가 통과할 수 없다. |
| `session_work_book_tamper_test.go` · 개수와 값 | 4 | 개수는 같아도 값은 다를 수 있고 #242 operator fixture가 실제로 두 개가 200 applied 로 답해 대상을 DROP 했으므로, 이 구분은 코드만으로는 보이지 않는다. |
| `session_work_book_tamper_test.go` · 동일 크기 사본 교체 | 2 | 이 run 의 권한은 길이가 아니라 실제로 검증한 사본이므로, 같은 크기의 다른 유효 DB를 넣었을 때의 거부는 크기만으로는 알 수 없다. |
| `session_work_book_upgrade_test.go` · 출시본 DDL | 2 | 검사 대상이 출시본 공급자가 만든 열 개짜리 표라는 사실은 코드에 남아 있지 않다. |
| `session_work_book_upgrade_test.go` · #242 측정 | 5 | #242 가 491a16c0 슬롯의 HTTP 500 과 `no such column: source_path` 를 실제로 측정했으므로 이 사실은 저장소 어디에도 없다. |
| `session_work_book_upgrade_test.go` · 보존과 유보 | 3 | 빈 경로는 provenance 를 증명하지 못하므로 지우지 않고 보존한다는 판단의 이유가 코드에는 없다. |
| `session_work_book_upgrade_test.go` · #242 검증 원본 | 5 | #242 가 8278bd2 슬롯에서 새 사본은 `no upload / new note` 로 읽히는데 같은 run 의 적용은 200 을 답한 채 옛 문장을 그대로 보여 준 사실을 담고 있다. |
| `session_work_book_upgrade_test.go` · 무조작 원칙 | 2 | 전이가 아직 읽을 수 없는 작업에 대해 사실을 지어내지 않는다는 계약은 코드에 없다. |
| `session_work_choices.go` · 입력 와이어 계약 | 2 | 누락된 action 은 유효한 옛 초안이고 null 과 빈 문자열은 공개 열거형의 값이 아니라는 구분은 유효성 검사 코드가 아니라 공개 계약에 있다. |
| `session_work_choices.go` · 스키마 작성자 | 2 | 이 배열을 쓸 수 있는 곳이 어디인지(턴 쓰기는 비우기만, `task_review_open` 이 유일한 작성자)는 코드만으로 드러나지 않는다. |
| `session_work_completion_test.go` · 판정 카운터 | 2 | 판정이 바꾸는 카운터가 작업 옆에 답하므로 이 픽스처는 퇴역한 호출로 기록을 만들 필요가 없다는 사실이 코드에 없다. |
| `session_work_completion_test.go` · 옛 기록 도구 | 4 | 이 도구가 남는 이유는 퇴역한 별칭과 `task_put` 거절을 다루는 검사뿐이며, 어디까지 쓰이는지가 코드에는 없다. |
| `session_work_completion_test.go` · 완료 판정 계약 | 5 | 완료 판정은 모니터의 판단이고(task_book_put 으로 쓰고 거기서 검증한다) `task_put` 은 그것 없이는 완료를 못 쓰며 교체하는 기준을 인용한 판정도 못 쓴다는 계약(AC-N19)은 코드에 없다. |
| `session_work_completion_test.go` · 옛 슬롯 | 2 | 살아 있는 스키마가 더는 만들지 않는 퇴역 기록을 슬롯 소유자가 전환하기 전까지 지니는 이유가 코드에 없다. |
| `session_work_completion_test.go` · 제목 수정 | 1 | 완료된 작업의 제목을 고치는 것이 완료로 들어가는 두 번째 길이 아니라는 규칙은 코드에 없다. |
| `session_work_completion_test.go` · 별칭 판정 | 2 | `completion_check` 라는 이름을 쓰는 모니터가 아직 돌고 있어도 같은 방식으로 읽히고 두 이름을 다른 값으로 함께 보내면 거절된다는 계약은 코드에 없다. |
| `session_work_direct_events.go` · 패키지 설계 | 4 | 수집된 승인은 구독 그 자체이고 부모 대화가 회차 사이에 있을 때만 플랫폼이 원격 티켓을 읽는다는 설계는 코드에 없다. |
| `session_work_direct_events.go` · 티켓 조회 | 4 | 키로 보낸 회차는 그 키로 물어야 워커 재시작이 그 키를 잃지 않는다는 사실이 코드에 없다. |
| `session_work_direct_events.go` · 오프셋 | 2 | 이름 붙은 회차는 스크롤백이 필요 없고 에이전트가 오프셋을 실제 끝으로 자른 뒤에도 그 회차를 돌려준다는 계약이 코드에 없다. |
| `session_work_direct_events.go` · 재관측 | 2 | 원격 호출 뒤 다시 읽어야 하는 이유(릴리스·회수, 새 워커, 닫힌 회차, 이전의 종료 관측이 이 관측을 무효화한다)가 코드에 없다. |
| `session_work_direct_events.go` · 승인보다 오래된 스티어링 | 2 | 승인이 끝난 뒤에도 스티어링이 남을 수 있어 워커가 그 호출을 보고하지 않으면 미전달 통지를 버려야 하는 이유가 코드에 없다. |
| `session_work_direct_events.go` · 잠자는 watcher | 1 | 잠든 watcher 가 슬롯 DB를 만들거나 무관한 기록을 이관해서는 안 되는 이유가 코드에 없다. |
| `session_work_direct_events.go` · 직렬화 | 2 | 분배와 인계의 직렬화가 필요한 이유(응답을 잃으면 같은 이벤트 키가 수신 큐에서 반복돼 원 영수증이 답한다)가 코드에 없다. |
| `session_work_direct_events.go` · 영수증 수명 | 2 | 큐 영수증은 승인일 뿐 수신 러너가 끝날 때까지 outstanding으로 남아야 복구된 매니저가 잃어버린 큐를 되찾을 수 있다는 계약이 코드에 없다. |
| `session_work_direct_events.go` · 토큰 바인딩 | 2 | 러너가 분배 때 관측한 토큰으로 승인을 색인하고 claim 이 회전하거나 다른 레인으로 옮겨도 그 읽기 전용 조회를 유지해야 하는 이유가 코드에 없다. |
| `session_work_direct_events.go` · 결과 지연 | 2 | `session_write` 가 러너의 영수증 색인에 닿기 전에 결과를 돌려줄 수 있어 두 번째 쓰기를 보내지 않고 의도만 정리해야 하는 이유가 코드에 없다. |
| `session_work_guard.go` · 카운터 설계 | 27 | 두 부모를 배타로 만드는 카운터가 회차 쓰기와 부모 기록에 갈려야 하는 이유와, 과거에 두 부모가 같은 버전을 읽고 비교만 한 뒤 둘 다 성공한 실측 사실(두 회차가 생겼고 패자의 승인 범위가 남았다)이 코드에 없다. |
| `session_work_guard.go` · 레인 이름 | 2 | 두 레인 이름이 `sp_work_task_guard` 의 열 이름이고 이 파일 밖에서 SQL을 만들지 않아 호출자 입력이 되지 않는다는 사실이 코드에 없다. |
| `session_work_guard.go` · 카운터 읽기 | 2 | 처음 쓰이지 않은 레인에도 이름 붙일 카운터가 있어야 첫 쓰는 쪽이 잡을 것이 있다는 계약이 코드에 없다. |
| `session_work_guard.go` · compare-and-swap | 6 | 시험과 쓰기를 한 UPDATE 에 묶어야 정확히 한 부모만 성공할 수 있다는 사실과, 돌려주는 값이 승자가 다음 쓰기에 쥘 카운터라는 계약이 코드에 없다. |
| `session_work_guard.go` · 충돌 이름 | 2 | 거부가 「conflict」 만 말하면 부모가 어느 수가 움직였는지 헤매므로 레인 이름을 실어야 한다는 이유가 코드에 없다. |
| `session_work_guard.go` · 삭제 | 1 | 폐기된 id는 되살아나지 않으므로 카운터를 남겨 두면 아무도 닿지 못하는 행만 남는다는 이유가 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 픽스처 모양 | 4 | 두 의무와 통제 행이 각각 어느 승인 형식인지와 모든 값이 이 픽스처 için 지어졌다는 사실(문서·코드 어디에도 없음)이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 중첩 명제 | 3 | 명제 map 이 비문자열 값을 건너뛰던 시기에 슬롯을 ready 로 통과시킨 사실이 코드에 없다. |
| `session_work_hold_enforcement_test.go` · 자격 증명 격리 | 3 | 자격 증명 값이 어느 깊이에서도 컨테이너·문자열 열·통상 읽기·거절로 새지 않는다는 계약이 코드에 없다. |
| `session_work_independent_restriction_test.go` · 픽스처 형태 | 4 | 데이터베이스 밖에 만든 행과 비교해야 변환이 보지 못한 값과 비교하게 되고, 62행 343문장 중 10행 21문장이 차단된다는 실측 모양이 코드에 없다. |
| `session_work_independent_restriction_test.go` · 독립 기록 | 5 | 독립 기록된 제한은 옛 JSON 으로 재현할 수 없고, 실제로 변환이 모든 제한 행을 지우고 옛 JSON 이 만들 수 있는 것만 다시 세웠다는 손실 사실이 코드에 없다. |
| `session_work_independent_restriction_test.go` · 출발점 분리 | 3 | 한 출발점에서 갈아엎는 것이 다른 출발점까지 뻗으면 안 된다는 규칙이 코드에 없다. |
| `session_work_monitor_row_test.go` · 슬롯 모양 | 2 | 모니터 행을 슬롯에 둔 옛 형태를 되살리는 것이 이 시험의 출발점이라는 사실이 코드에 없다. |
| `session_work_monitor_row_test.go` · 호출 위치 | 3 | 모니터 행의 호출과 예약을 어느 레인 목록에도 없고 목록이 든 레인에는 지금 어디 있는지가 알려진다는 사실이 코드에 없다. |
| `session_work_monitor_row_test.go` · 버전 관문 | 2 | 모르는 버전을 만난 게이트는 아무것도 건드리기 전에 거부한다는 계약이 코드에 없다. |
| `session_work_monitor_view_test.go` · 전용 형태 | 3 | 화면이 읽는 모양을 서버와 공유하지 않아야 필드가 조용히 사라지는 일이 시험이 아닌 공유 구조 변경으로 남는다는 이유가 코드에 없다. |
| `session_work_monitor_view_test.go` · 한 레인 | 2 | 한 대화만 굴리는 매니저는 모니터가 아니며 쉬는 모니터처럼 보이는 레인으로 답하지 않고 그 사실을 말한다는 계약이 코드에 없다. |
| `session_work_monitor_view_test.go` · 관측 불가 | 3 | 답하지 않을 레인은 쉬는 레인이 아니고 그 레인에 의존하는 모든 항목이 관측되지 않았다고 말한다는 구분이 코드에 없다. |
| `session_work_monitor_view_test.go` · 작업 중 | 2 | 회차 중 레인은 작업 중이며 이번 실행이 몇 개를 끝냈는지 말하는 것이looks idle 인 레인이 실제로 바빴다는 가장 싼 증거라는 사실이 코드에 없다. |
| `session_work_monitor_view_test.go` · 통지 대기열 | 2 | 기록되지 않은 한 번의 전달이므로 보여줄 통지 대기열이 없고 빈 것조차 슬롯이 더 이상 좇지 않는 일을 처리한 모니터처럼 읽힌다는 사실이 코드에 없다. |
| `session_work_monitor_view_test.go` · 실행 범위 | 2 | 활동이 이번 실행의 것이고 그것뿐이라는 말 없이는 재시작이 사라진 일로 보고될 수 있다는 사실이 코드에 없다. |
| `session_work_monitor_view_test.go` · 두 읽기 | 2 | 레인의 두 읽기는 두 질문이고 하나가 실패해도 다른 하나를 끌어가지 않는다는 사실이 코드에 없다. |
| `session_work_monitor_view_test.go` · 최근 프롬프트 | 2 | 이 화면은 최신순으로 회차 이름까지 보여 주고 보유보다 적게 보여줄 때 그 사실을 말한다는 이유가 코드에 없다. |
| `session_work_monitor_view_test.go` · 종료 상태 | 2 | 끝나지 않은 회차는 종료 상태가 0 이 아니라 absent 라야 잘 끝난 회차로 읽히지 않는다는 계약이 코드에 없다. |
| `session_work_monitor_view_test.go` · 읽기 전용 | 3 | 이 화면은 아무것도 시작·전송하지 않으며 프롬프트를 큐에 넣을 수 있는 화면이면 한 번만 해야 할 일을 두 번째 길이 만드는 것된다는 사실이 코드에 없다. |
| `session_work_open_decision.go` · 옛 DDL | 3 | 옛 이미지가 만든 트리거 본문이 남아 있고 이제 그 단어 아래로는 아무 행도 쓰지 않는다는 사실이 코드에 없다. |
| `session_work_open_decision.go` · 이력 순서 | 14 | 이력이 물리 회차 id 순으로 남는 이유와, 검토 카드가 최신 회차가 아니라 오래된 회차의 제안을 물을 수 있어 아무것도 묻지 않는 검토를 보여 주면 안 된다는 규칙이 코드에 없다. |
| `session_work_open_decision.go` · 제안 유효성 | 4 | 답이 저장되기 전에 열린 답은 앞선 검토의 것이고 openedAt 이 비면 그 뒤의 모든 답을 센다는 판정 규칙이 코드에 없다. |
| `session_work_open_decision_test.go` · 과거 기록 | 2 | 과거 쓰기를 위해 전환 전 스키마를 다시 만들면 다음 실제 연산이 슬롯을 전환해야 그 결정에 답할 수 있다는 사실이 코드에 없다. |
| `session_work_parent_reply.go` · 맥락 결합 | 2 | 플랫폼 DB 로 끝난 러너의 호출만 다음 최종答复과 요청을 연결할 수 있고 한 발화 안의 두 맥락은 모호하다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 충돌 픽스처 | 3 | 경로 접두사는 누가 그 행을 썼는지 말하지 못하므로 독립 기록과 carry 의 경로가 겹치는 픽스처가 이 시험의 출발점이라는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 기록 자체 | 3 | 독립 행의 제한 문장과 출처는 book 에서 오지 않으므로 기록에 대한 어떤 규칙도 그것을 재현할 수 없다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · #725 측정 | 8 | 725 가 4570fa6 에서 전환 전 52/52 제한과 26/52 철회를 읽고 전환 후 0/52 를 읽은 실측 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 세기 도구 | 2 | 두 레인의 독립 제한과 명시적 철회를 DB 밖 픽스처와 대조해야 균열이 드러난다는 사실이 코드에 없다. |
| `session_work_path_collision_test.go` · 채택 기준 | 3 | 지금의 기록에서 정확히 재현되는 행만 채택하고 재현되지 않는 행은 두지 않으며 재시도가 무엇도 늘리지 않는다는 계약이 코드에 없다. |
| `session_work_preservation_fixture_test.go` · 픽스처 모양 | 6 | 보존 기록 열 한 개와 다섯 개의 결과 문장이 오직 이 픽스처에만 있어 그 문장들이 어디에도 없으면 복구할 수 없다는 사실이 코드에 없다. |
| `session_work_preservation_fixture_test.go` · 손실 사실 | 8 | 이전에는 작업이 dispatch 대상만 있으면 보존된 것으로 세어져 공식 사전검사가 blocker 0 으로 ready 를 답했고 적용이 그 표를 DROP 했으며 이 문장들만 사본이었다는 사실이 코드에 없다. |
| `session_work_preservation_fixture_test.go` · 거절 계약 | 5 | 아무도 행동할 수 있는 말 없는 기록은 슬롯이 바뀌기 전에 거절되고, 종료 상태가 그 근거가 아니며 행을 치우는 것이 통과할 길이 아니라는 규칙이 코드에 없다. |
| `session_work_preservation_report_test.go` · 픽스처 모양 | 4 | 기대 문장들이 DB 밖에 있어 변환이 건드리지 않은 것과 비교하고 모든 값이 이 픽스처에만 있다는 사실이 코드에 없다. |
| `session_work_preservation_report_test.go` · 반례 | 8 | 상태 행만 남고 보고서와 다섯 발견이 사라진 반례에서 한 줄이 쓰인 행이 작업 수준 검사를 참으로 만들어 공식 사전검사가 ready 를 답했고 적용이 그 표를 DROP 했다는 사실이 코드에 없다. |
| `session_work_preservation_report_test.go` · 역할 | 4 | 문장은 각각 비교되고 나중으로 미룬 제안은 승인이 아니며 당시의 관측은 지금의 관측이 아니므로 역할이 문장과 함께 다닌다는 규칙이 코드에 없다. |
| `session_work_preservation_report_test.go` · 배치 불가 키 | 4 | 알려진 상태와 이 이미지가 놓지 못하는 키 하나가 함께 있을 때 무엇이 바뀌기 전에 키 이름으로 거절되는지가 코드에 없다. |
| `session_work_preservation_report_test.go` · 의무와 관측 | 5 | `unpushed_commits` 는 당시의 관측이라 지역 범주로 이관되고, 지금의 의무 중 대상을 이름낼 수 없는 것은 관측이 아니며, `do_not_archive_or_delete` 는 이제 대상에 묶여 회수에서 집행된다는 구분이 코드에 없다. |
| `session_work_preservation_report_test.go` · 중첩 한정 | 5 | 같은 저장소의 다른 pull request, 다른 저장소의 자체 게이트, 허용된 대상 수, 어떤 head 를 검토했고 어떤 head 를 무효라 했는지的中첩 한정자가 자기 모양을 지키는 것이 코드에 없다. |
| `session_work_preservation_report_test.go` · 두 개의 게이트 | 1 | 두 게이트는 하나의 요구가 아니라 별개의 요구라는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 픽스처 모양 | 5 | 열한 개의 미연결 종료 기록이 DB 밖에 있어 변환 후 비교가 변환이 보지 못한 것과 비교되고 어떤 값도 진짜 식별자도 자격 증명도 아니라는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 손실 사실 | 8 | 이 기록들이 통째로 거절되어 32/32 가 전혀 전환되지 못했고, 산문만 이관했을 때 `unpushed=false` 뿐인 기록이 아무것도 회복하지 못한 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 사전검사 | 4 | 이 전환은 자기 트랜잭션 안에서 이관하고 다시 확인하므로 사전검사는 이 형태들을 pending 으로 보고한다가 되어야 하고, 놓을 수 없는 필드가 없어야 한다는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 컨테이너 | 2 | 컨테이너는 자식들로 이관되고 컨테이너 이름 자체는 아무것도 담지 않는다는 계약이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 목록 | 2 | 목록과 객체는 요소별로 각자의 경로에 이관되고 컨테이너는 문자를 담지 않는다는 계약이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 색인 경로 | 1 | 색인 경로는 필드가 아니라 경로로 키가 매겨진다는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · absent | 1 | 아무도 쓰지 않은 필드는 false 도 0 도 아니라 absent 라는 계약이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 최소 반례 | 2 | 상태 밖의 내용이 false 불리언 하나뿐인 기록도 그 불리언을 전이해야 산문만으로는 아무것도 회복되지 않는다는 사실이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 배치 불가 관측 | 3 | 이 이미지가 아직 놓지 못하는 필드는 이름으로 거절하고 이름이 자격 증명인 필드는 값을 읽지 않는다는 계약이 코드에 없다. |
| `session_work_preserved_fields_test.go` · 이름 분류 | 1 | 자격 증명 모양은 값이 아니라 이름으로 분류된다는 사실이 코드에 없다. |
| `session_work_remote_receipt.go` · 기록 색인 | 3 | 이 유한 인덱스를 쓰는 것은 매니저 러너의 메인 스레드 도구 이벤트뿐이고 MCP 나 HTTP 삽입 경로가 없다는 사실이 코드에 없다. |
| `session_work_remote_receipt.go` · 대상 이름 | 2 | 쓰기 와이어가 대상을 이름하기 때문에 그 대상에 대한 경쟁 의도를 구별할 수 없다는 사실이 코드에 없다. |
