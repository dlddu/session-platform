# 5차 판정 패스 — `session_work_task_restriction.go` · `session_work_cancel_test.go` (2026-12-15)

이번 패스는 **L 표면 2행 393줄**을 가져왔다. 두 범위는 파일을 공유하지 않으므로 두 덩어리이며,
정의 「판정 슬라이스」의 400줄 예산 안에 들어간다(393줄).

**재측정(2026-12-26)** — 이 패스는 `main` `72ca2a4` 위에서 다시 준비했다. 두 대상 파일
(`data-plane/cmd/agent/session_work_task_restriction.go` · `data-plane/cmd/agent/session_work_cancel_test.go`)의
주석 내용은 base `f4dfd40` 이후 변하지 않았고, 원장 두 행의 줄 수·지문도 그대로다
(272줄 `7e9e151bd24d` · 119줄 `495b2f734620`). 따라서 아래 판정·제거 목록·유지 사유는 유효하며
증분 재판정은 없다.

**400줄 예산의 잔여 7줄** — 정의 「판정 슬라이스」의 예산(400줄)에 못 미친 7줄의 사유를 밝힌다.
7줄짜리 미판정 L 행은 `control-plane/internal/adapter/agent/auto_archive.go`(7줄) ·
`control-plane/internal/adapter/checkpointstore/manifest.go`(7줄) ·
`control-plane/internal/adapter/k8s/workload_pod_profile_test.go`(7줄) ·
`control-plane/internal/repoaccess/stored_format_test.go`(7줄) ·
`control-plane/internal/service/stale_pod_census_test.go`(7줄) ·
`control-plane/internal/session/workload_catalog_test.go`(7줄) ·
`web/e2e/multitenancy-4-operator-ui.spec.ts`(7줄) 7개인데, `checkpointstore/manifest.go` 는 열린 PR #517 이
같은 파일을 고치고 `workload_catalog_test.go` 는 열린 PR #282 가 같은 파일을 고친다 — 정의 「좁히는 사유가
아닌 것」의 「파일이 실제로 겹치는 열린 PR」 사유가 성립한다. 나머지 5개는 열린 형제 task 의 원장에서
판정 칸이 이미 `완료`여서 형제 몫이다. 이번 패스가 가져갈 수 있는 7줄짜리 미판정 덩어리가 남아 있지 않다.

판정 결과는 **제거 2 · 유지 391**이다. 유지 391줄은 아래 표에 **같은 사유를 공유하는 묶음**으로 묶어
사유 한 문장씩 적었다 — 「유지는 기록으로 끝난다」.

거듭된 두 줄은 모두 **선언 재진술**이었다. 그 밖에 걷지 않은 것은 「사유를 한 문장으로 댈 수 없는 것이
없음」의 시험을 통과한 것이지, 통과했다고 봐서 되는 것이 아니다 — 아래 유지 표에 적었다.

## 걷은 것 — 선언 재진술 2줄

| 자리 | 실측 | 판정 |
| --- | --- | --- |
| `workStandingCurrent` 그룹 머리 주석 (`workStandingCurrent`·`workStandingSuperseded`·`workStandingPast` 위) | 그룹 안 식별자가 이미 「행이 어떤 대립에 서는가」를 말한다 — 그룹이 무엇에 대한 것인지는 코드에 그대로 있다 | 제거 — 선언 재진술 |
| `TestCancelBackfillDryRunsPagesAndRepeats` 의 페이지 커서 주석 | 아래 코드가 `after_id` 에 `next_cursor` 를 그대로 넘기는 것을 그대로 보인다 | 제거 — 선언 재진술 |

## 유지 — `session_work_task_restriction.go` (272줄)

| 자리 | 왜 유지인가 |
| --- | --- |
| 패키지 주석 | 이 관계는 **권한이 아니라 과거 승인 기록의 보존본**이다 — 아무도 이 행에서 허용을 읽지 않고, 실제 권한이 필요할 때만 공식 검토 경로가 열린다. 이 구분을 모르면 코드가 권한으로 오독되고 되돌리기 어려운 확장이 일어난다 |
| `workTaskRestrictionColumns` | `CREATE TABLE IF NOT EXISTS` 는 기존 테이블 모양을 그대로 두므로, 예전 슬롯이 가진 열을 모르면 변환된 슬롯이 첫 없는 열에서 읽기에 실패한다 — 열을 이름으로 더해야 하는 이유가 코드 표만으로는 보이지 않는다 |
| `workStatementLimit`·`workStatementScope` | 기록은 「허용된 것」과 「그 허용에 걸린 제한」을 두 문장으로 말하는데, 둘을 한 문장으로 뭉개면 '허용된 게이트 목록'이 '금지 목록'으로 뒤집힌다 — 두 값의 구분 목적이 식별자 이름만으로는 드러나지 않는다 |
| `workDerivedFromBook` | 기록에서 유도해 쓴 행만 재유도 대상이고, 독립적으로 기록된 제한(자기 행동·자기 대상·자기 출처, 기록과 무관)은 결정을 스스로 냈으므로 지우면 안 된다 — 이 소거 사고의 원인이 코드에 없다 |
| `workStandingPast` | 출처가 기록되지 않은 옛 행은 「오늘 믿고 행동할 수 있는 허용·금지」가 아니라 과거 관찰로 읽혀야 하고, 승인·현행 금지·배포 판정에서 제외되되 그 한 행이 건드리는 행동 직전에만 확인된다 — 판정 규칙이 코드 형태로는 보이지 않는다 |
| `There is deliberately no backfill by path` 블록 | 경로 접두사는 출처가 아니며, 예전 되돌리기가 그 접두사만 보고 지워버린 경위를 막는다 — 같은 실수를 반복하지 않게 하는 규칙이며, 파일 경로가 출처를 말한다는 통념을 코드 그대로 받아들이면 되살아난다 |
| `workTaskRestriction` 타입 | 「기록에 뭐가 있던 totality」를 담는 catch-all 필드가 **없다는 사실이 설계**다 — 필드 목록만 보면 빠진 것처럼 보인다 |
| `workTaskRestriction` 의 필드별 주석(`SourcePath`·`AppliesTo`·`ExplicitDenial`·`StatementKind`·`Qualifiers`·`Superseded`·`Supersedes`·`Standing`) | 각 필드가 어떤 구분을 담는지 — 출처 경로의 차이, 「그때의 한도」와 「지금의 한도」의 차이, 부재와 명시적 거절의 차이, 허용과 그 한도의 차이 — 가 필드 이름만으로는 드러나지 않는다 |
| `readTaskRestrictions` | 철회된 행을 숨기지 않고 철회와 함께 돌려준다 — 「허용됐다가 철회됨」과 「애초에 허용되지 않음」은 다른 답이고, 사람에게 물을지 읽는 쪽이 구분해야 한다 |
| `carryTaskRestrictions` | 각 형태를 **그것이 말하는 그대로** 옮긴다 — 한도만 있는 것은 한도, 인용은 인용, 설명 포인터는 복사본이 아니라 포인터(설명은 태스크의 것이고 태스크에 남는다). 이것이 변환의 의미다 |
| `carryTaskRestrictions` 안의 멱등 주석 | 이미 옮긴 슬롯은 두 배로 늘리지 않고 그대로 둔다 — 같은 이유로 판단한 다른 캐러의 결정을 따른다 |
| `reconcileTaskRestrictions` | 재유도는 마이그레이션이 아니라 **변환이 하는 일**이며, 나중에 기록을 고쳐 새로 받으면 apply는 실제로 검증한 원본의 한도를 보존해야 한다 — 「이미 옮겼다」는 이유로 건너뛰면 apply가 오래된 노트로 성공을 보고한다 |
| `writeTaskRestrictions` 안의 증명·채택 주석(`What this code can prove it wrote`·`Rows of unknown provenance`·`Rows this code cannot prove it wrote`) | 재유도가 지울 수 있는 것은 **이 코드가 썼다고 증명할 수 있는 행**뿐이고, 증명은 이름·경로가 아니라 **문장 대조**로만 된다 — 그 구분이 없으면 독립적으로 기록된 제한이 지워진다 |
| `The same statement, recorded by an image that had no column for part of it` | 열이 없던 옛 이미지가 남긴 같은 문장은 **빈칸만** 채워 보완하고 값을 덮어쓰지 않는다 — 보완과 덮어쓰기의 구분이 코드에 없다 |
| `workRestrictionKeys` | 같은 제한을 여러 이름(`restrictions`·`restriction`·`exclusions`·`excluded`·`limits`)으로 쓴 퇴장한 기록의 형태를 모두 읽어야 한다 — 하나만 읽으면 그 한도가 통째로 사라진다 |
| `workRestrictionKeys` 안의 `excludes`·`constraints` 주석 | 배제·제약 이름이 목록 밖에 있어 preflight를 통과하고도 일반 읽기에서 결정이 사라진 경위를 기록한다 |
| `workScopeKeys` | 허용 범위는 「그때 허용된 곳」으로 읽고 지금의 허가나 전면 금지로 읽지 않는다 — 범위라는 말은 「어디가 허용되었나」를 말하지 「그 밖이 지금 금지다」를 말하지 않는다 |
| `workPriorBoundaryKeys` | 정정 이전의 경계는 **이력으로만** 싣고 현행 허용으로 쓰지 않는다 — 더 넓은 옛 경계가 오늘의 배정·실행·게시·병합을 가능하게 만들면 안 된다 |
| `workScopeKey` | 허가와 그 한도는 다른 문장이라 읽는 쪽이 둘을 구분해야 한다 — 기록이 「이 게이트가 허용됐다」와 「그리고 이 한도 안에서만」을 함께 말할 수 있다 |
| `statedRestrictionsOf` | 퇴장한 기록이 쓴 여러 형태(직접 하한·행동 하한·범위 배제·그 시점의 한도·`approval.<action>: false`)를 **형태별로** 읽어야 한다 — 예전 패스가 첫 형태만 읽었을 때 다른 모든 형태의 한도가 사라지고도 행은 보존된 것처럼 남았고, 그게 행을 잃는 것보다 나쁘다 |
| `statedRestrictionsOf` 안의 스코프·좁힘 주석 | 한 단어 스코프는 **행동**이고 목록 스코프는 **허용된 것들의 집합**이라 서로 다른 문장이다(목록은 행동 칸에 넣지 않고 자체 문장으로 싣는다). 또 레포 한정(단수·복수)은 **이 기록의 문장만** 좁히며 형제 행동이나 더 넓은 범위로 번지지 않는다 |
| `statedRestrictionsOf` 안의 `Boundaries that applied before a correction` | 정정 이전 경계는 무엇으로 대체됐는지와 함께 이력으로 실리고 현행으로 쓰이지 않는다 |
| `statedRestrictionsOf` 안의 `(1)`·`(2)`·`(2a)`·`(2b)`·`(2c)` 주석 | 기록 형태별 읽기 순서 — 직접 하한, 한 단계 중첩, 명시적 거절, 중첩 허용, 중첩 하한 — 가 코드 구조만으로는 드러나지 않는 판정 순서라 번호가 순서를 고정한다 |
| `statedRestrictionsOf` 안의 `A record that states a scope and no limits at all` | 한도 없이 스코프만 말한 기록도 「그 스코프의 승인이 있었다」는 사실이라 **빈 목록과 읽은 경로**로 실어야 한다 — 그래야 슬롯이 변환되면서도 이 코드가 아무도 쓴 한도를 지어내지 않는다 |
| `workRestrictionInherit` | 중첩 문장이 좁은 대상·출처·인용·철회를 스스로 갖고 있으면 그것을 쓰고, 없으면 기록 값으로 되돌아간다 — 상속 규칙이 코드에 없다 |
| `workRecordNarrowing` | 레포 한정은 이 기록의 문장만 좁히고 형제 행동의 문장이나 더 넓은 범위로 번지지 않는다 |
| `workRestrictionQualifierKeys` | 좁힘 이름을 **쓴 그대로** 읽어야 「이 저장소의 그 PR」과 「그 저장소」가 같은 주장으로 합쳐지지 않는다 — 다른 저장소의 게이트가 이 저장소의 게이트로 굳어진다 |
| `workRestrictionIdentity` | 여덟 필드가 일치하는 것은 **질문**이지 답이 아니며, 인용·설명 포인터·명시적 거절·좁힘은 그 밖의 필드다 — 일치를 동일성으로 오독하면 다른 문장을 덮어쓴다 |
| `workRestrictionCompletion` | 빈 필드는 새 문장에서 채우고, 둘 다 말하는데 어긋나는 필드는 **덮어쓰지 않는다** — 그 두 반쪽이 두 문장을 하나와 다른 문장으로 가르는 기준이다 |
| `workRestrictionCompletion` 안의 충돌 주석(`The old row says something the record does not`·`{}` is what the column defaults to`·`A refusal and a statement of limits`·`A blank in a colliding row`·`An empty result leaves`) | 다른 문장으로 판정하는 기준(인용·qualifier·명시적 거절·빈 qualifier 기본값)과, 충돌 행의 빈칸을 형제 행에서 채우지 않는 규칙 — 충돌 처리 방식이 코드에 없다 |
| `workRestrictionQualifiers` | 열을 비우지 않으면서 **없는 좁힘을 만들지 않는다** — 둘 다 하지 않으면 후자가 퇴화한다 |
| `workRestrictionList` | 말된 목록은 목록 그대로, 단일 한도는 하나짜리 목록으로 — 그 외는 **빈 목록과 경로**로 실어, 뭔가 쓰였다는 사실은 보이되 이 코드가 독자를 지어내지 않는다 |
| `describesTaskOf` | 설명의 **포인터**를 지키고 복사본을 만들지 않는다 — 설명은 태스크의 것이고 태스크에 남는다 |
| `workRestrictionAccountedSQL` | 공식 기록과 같은지로 보지 않는다 — 같은 태스크의 어떤 요청이 있다는 사실은 다른 허용에 대한 증거가 아니고(행동·대상·한도·철회 중 하나라도 다르면 다른 사실이다) 좁거나 철회된 허가가 조용히 넓어지는 경로가 이것이다. 옛 판정이 무엇을 잘못했는지(중첩 한도를 가진 기록이 상위 스코프와 비교되지 않아 아예 인정되지 않았다)까지 경위로 남아 있다 |

## 유지 — `session_work_cancel_test.go` (119줄)

| 자리 | 왜 유지인가 |
| --- | --- |
| `bookWithDetails` | 시험 대상은 `details` 이고 그 옆 필드들은 매번 같은 부모 노트를 쓴다 — 픽스처가 무엇을 고정했는지 알아야 다른 필드가 판정에 영향을 주지 않는다는 게 보인다 |
| `prepareRunningCancellation` | 취소 결정이 실제 결과에 대해 리뷰로 사람에게 제시되고 계획 단계로 넘어가는 경로(AC-N13)를 가리킨다 — 어느 결정이 사람에게 어떤 경로로 나가는지는 코드만으로는 드러나지 않는다 |
| `backfilled` | 응답을 태스크 id로 인덱스해야 **위치가 아니라 태스크 기준으로** 단언할 수 있다 |
| `TestCancelledIsItsOwnSelectableStatus` 헤더 | `cancelled` 는 독립된 상태로 **추가**되고 기존 상태들은 그대로 읽힌다 — 추가된 값이 기존 값의 의미를 바꾸지 않는다는 불변식 |
| `unmigratedSlot` 호출 자리 (다섯 곳) | 기존 슬롯은 주인이 전환하기 전까지 퇴장한 장부를 그대로 갖고 있고 현행 스키마는 더 이상 그 장부를 만들지 않는다 — 이 픽스처가 왜 필요한지의 근거 |
| `Completed is untouched by the addition` | 추가가 `completed` 에 손대지 않아, 배달된 일을 묻는 읽는 쪽은 취소된 일을 받지 않는다 — 두 질문이 섞이지 않는다는 구분 |
| `A status outside the domain is still refused` | 도메인 밖 상태는 여전히 거부되고 그 거부가 **새 구성원까지 포함한 도메인 전체**를 이름 붙인다 — 오류 문구가 무엇을 담아야 하는지에 대한 계약 |
| `TestCancelBackfillWritesOnlyStructuredStatements` 헤더 | 일회성 도구는 **구조화된 필드**에 적힌 경우에만 상태를 쓰고, 산문·취소처럼 읽히는 문자열·제목 접두사·서로 어긋나는 두 필드는 손대지 않는다 — 무엇을 손대지 않을지가 규칙이다 |
| `Recorded as a boolean` / `Recorded as an object beside the task` / `An explicit no is a statement too` | 기록된 형태가 세 가지(불리언·태스크 옆 객체·명시적 아니오)이고 각각 이 도구가 쓰는 유일한 종류다 — 「아니오」도 침묵이 아니라 하나의 진술이다 |
| `Prose is not a statement` | 부모가 자신을 위해 쓴 산문은 기계가 읽는 플래그가 아니라는 선. 함께 적힌 사실 — `task_put` 은 은퇴한 단어를 거부하므로 옛 이미지가 남긴 행은 raw SQL 로만 만들 수 있다 |
| `A string that reads as cancellation` · `Two fields that disagree` · `A title that is nothing but the prefix` | 모양이 다른 문장은 읽지 않고 **보고**하며, 어긋나는 두 필드는 한쪽을 고르는 것이 아니라 disagreement 로 알리고, 접두사뿐인 제목은 원래 제목을 유지한 채 실행이 그 사실을 보고한다 — 세 규칙이 코드에 없다 |
| `The decorated title is cleaned` · `The object says which field spoke` | 정리된 제목과 원래 제목이 각각 어떤 필드인지, 어느 필드가 말했는지와 정리 전 제목이 취소 신호가 아니라는 사실 |
| `All three had been counted as delivered` | 세 건이 모두 배달로 세어졌던 것이 **지금 유일한 종류**라는 변경의 의미 — 무엇이 사라졌는지가 남는다 |
| `What was left alone is still exactly as it was` · `The written task says cancelled` | 건드리지 않은 것이 그대로였는지(상태·버전 포함), 상태는 태스크의 새 상태이므로 버전이 움직이고 그 옆에 제목이 함께 답했는지 — 버전 이동과 제목 보존의 규칙 |
| `TestCancelBackfillLeavesTurnsAndDispatchAlone` 헤더 · `The turn nobody answered` · `The operation the parent handed over` | 취소는 태스크가 **멈춘 지점**만 말하고 오게 된 경로(답하지 않은 턴, 이미 넘긴 dispatch)는 고치지 않는다 — 끝내지 않은 것은 끝내지 않았다는 것이 기록돼야 한다 |
| `TestCancelBackfillDryRunsPagesAndRepeats` 헤더 · `A dry run reports exactly what it would do` · `The last page reaches the end` | 건조 실행은 무엇을 할지 보고만 하고 기록을 건드리지 않으며, 마지막 페이지는 끝에 닿아 커서를 돌려주지 않는다 — 두 계약 |
| `Run again over everything` · `The same request_id replays the answer it committed` · `Pagination and the cursor are validated` | 두 번째 실행은 이미 취소된 것을 다시 쓰지 않고 처음 저장한 **정리된 제목이 아니라 원래 제목**을 남기며, 같은 `request_id` 는 커밋한 답을 재생하고 다른 인자는 두 번째 실행이 아니라 오용이며, 페이지와 커서 검증은 다른 모든 페이지와 같은 방식이다 — 멱등·재생·오용의 구분이 코드에 없다 |
| `TestCancelBackfillSaysNothingAboutTasksWithNoBookkeeping` 헤더 | 장부가 전혀 없는 태스크는 결정이 아니라 **침묵**이라 훑되되 거부로 보고하지 않는다 — 침묵과 거부를 다르게 다루는 규칙 |
| `The one-off does not call live work off` · `blocked` goes in as the stored byte | 이 도구는 아직 계획·수집 중인 태스크를 취소하지 않고, 은퇴한 단어는 **저장된 바이트**로 들어가 `task_put` 이 거부한다 — 저장 형식과 오용 경계 |
| `The row the one-off exists for` · `Before anything is written` · `The dry run and the real run have to pick the same rows` · `The reason carries the status` · `Nothing about a refused row moved` | 픽스처의 역할(도구가 존재하는 대상 행과 같은 페이지의 실사용 행, 쓰기 전 실사용 행의 모습), 건조 실행과 실제 실행이 **같은 행**을 골라야 하고 연습이 다르면 엉뚱한 대상에 쓸 수 있다는 점, 사유가 상태를 함께 실어 어느 실사용 행이 잡혔는지 읽는 쪽이 안다는 점, 거부된 행은 상태도 정리된 제목도 움직이지 않았다는 점 |
| `The eligible legacy row still migrated` · `Running it again writes nothing new` · `Live work still reaches cancelled` | 대상资格인 구 행도 이관되고 접두사는 벗겨 원본이 남으며, 다시 돌려도 새 기록은 없고 같은 실사용 행을 거부하며, 실사용 일은 취소에 도달하되 **스캔이 아니라 다른 경로로**라는 사실, 그리고 저장된 상태가 무엇을 뜻하는지 — 세 규칙이 코드에 없다 |
| `The scan will not touch it` · `The parent's own write does` · `a stale version is still refused` | 스캔은 그 행을 건드리지 않고, 부모 자신의 쓰기는 읽은 버전으로 이루어지며, 낡은 버전은 여전히 거부되어 좁힘이 느슨해지지 않았다 — 세 확인 |
