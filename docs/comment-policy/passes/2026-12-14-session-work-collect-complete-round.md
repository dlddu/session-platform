# 2026-12-14 판정 패스 — 세션 작업 수거·완료·종료·회차 축

`rct_20261209-0002`(모델 `tbm_session-platform-comment-necessity`)가 가져간 슬라이스다.
원장의 L 표면에서 판정 칸이 `—`이면서 **열린 PR 이 한 줄도 고치지 않는** 7행을 골랐다.
다른 열린 PR 이 같은 파일을 고치면 원장 행이 겹쳐 충돌하므로, 그런 행은 이 패스의 몫이 아니다.

## 범위

| 파일 | 표면 | 판정 전 줄 | 판정 후 줄 | 지문 (판정 후) |
| --- | --- | ---: | ---: | --- |
| `data-plane/cmd/agent/session_work_round.go` | L | 31 | 29 | `35d6aac6cf22` |
| `data-plane/cmd/agent/session_work_round_test.go` | L | 52 | 48 | `b5d84fba35b7` |
| `data-plane/cmd/agent/session_work_completion.go` | L | 20 | 20 | `ff6d92c980b4` |
| `data-plane/cmd/agent/session_work_completion_test.go` | L | 7 | 7 | `beb9db2020be` |
| `data-plane/cmd/agent/session_work_terminal.go` | L | 9 | 9 | `1fa49f4e5dfa` |
| `data-plane/cmd/agent/session_work_terminal_contract_test.go` | L | 9 | 9 | `5f2909d3172b` |
| `data-plane/cmd/agent/session_work_collect_test.go` | L | 26 | 26 | `a2c68a07cc5c` |

**154줄 중 148줄 유지 · 6줄 제거.** D·E 표면에는 이 범위의 행이 없다(아래 두 표는 이 파일들에
등재된 행이 없다). 제거한 줄이 없어 두 표의 지문은 바뀌지 않는다.

## 판정 절차

정책 본문(「필요성 시험」)을 각 주석 묶음에 그대로 적용했다 — *「이 주석을 지우면, 이 코드를
고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」*
예라면 그 결과를 한 문장으로 적고, **사유를 한 문장으로 댈 수 없으면 지운다.**

이 범위는 2026-12 에 쓴 새 파일들이 많아 **「왜」형 주석이 많다.** 그래서 지운 줄은 여섯 줄이고
그 여섯 줄은 모두 **같은 범위 안에서 이미 살아남은 주석이 말하는 사실의 사본**이었다. 지울 때의
기준을 세 개로 고정했다.

1. **같은 범위에서 이미 말하는 사실을 다시 말한 줄**은 지운다. 살아남는 쪽은 *서로 다른 내용을
   더 많이 담는 쪽*이고, *그 자리만 읽고 있으면 알 수 없던 코드 모양*을 설명하는 쪽이다.
2. **식별자와 시그니처를 그대로 옮겨 적은 선언 재진술**에서, 사실이 더 없는 앞부분만 지운다.
3. 사유가 있었다면 고치고, 없었으면 지운다. 이 범위에서 **틀린 주석은 나오지 않았다** — 모두
   2026-12 의 현행 계약(AC-N15 퇴역 · AC-N19 완료 판정 · AC-N18 수거로)에 맞게 쓰여 있었다.

## 걷은 것 — 여섯 줄

| 자리 | 제거한 줄 | 유형 | 이미 말하는 곳 |
| --- | --- | --- | --- |
| `roundSource` 상수 doc | 「Position interleaves tasks before serving their second and later requests.」 | 같은 범위의 사본 | 같은 파일의 `nextRoundBatch` doc — 「a task's position is what interleaves it, so every task's first open request is served before any task's second」. **덧붙여** 이 상수(`FROM`/`JOIN` 조각) 안에는 `position` 컬럼이 없어, 이 문장은 자기 상수가 담지 않은 것을 설명하고 있었다 |
| `validateRound` 의 커서 주석 | 「ids of the item the previous page ended on.」 | 같은 범위의 사본 | 같은 파일의 `nextRoundBatch` doc — 「The cursor is the two ids of the item the previous page ended on」. 남은 한 줄(「next and inspect page the same inventory with the same cursor」)이 이 자리의 일을 다 한다 — 커서의 정의를 두 번 적을 이유가 없다 |
| `roundInventory` 도우미 doc | 「roundInventory is the whole stored inventory of one round, read straight from」 | 선언 재진술 | 바로 아래 `SELECT … FROM sp_work_round_item` 가 그 사실을 말한다. 남은 문장(「Read straight from the table so a test can say the round's own pages changed nothing」)이 이 도우미의 **역할**을 말한다 — 표를 직접 읽어야 회차가 자기 페이지를 못 고쳤다는 걸 단언할 수 있다 |
| `TestRoundNextWalksEveryPageAndWritesNothing` doc | 「interrupted walk is simply read again from the first page.」 | 같은 범위의 사본 | 같은 파일의 `TestRoundNextWalksEveryPageAndWritesNothing` 안쪽 주석 — 「Reading the same round again starts at the first page and sees the same first item — an interrupted walk has nothing to resume from and needs none」. 같은 시험 안에서 **더 정확하게** 말하는 쪽이 이미 있어서, 앞 문장은 그 사본이었다 |
| `TestRoundPartialInventoryAndFairBatches` 안쪽 | 「Position is what interleaves the inventory, so the first page of three is / one item per task: the busy task's later requests wait behind them.」 (2줄) | 같은 범위의 사본 | `session_work_round.go` 의 `nextRoundBatch` doc(포지션이 엇갈리게 한다)이 정본이다. 이 자리의 단언은 `t.Fatal("a task monopolized the page", batch)` — **단언의 메시지가 이미 자리의 뜻을 말한다.** 덤으로 이 시험의 픽스처 쪽 주석(「its later ones must not crowd the first page」)도 같은 사실을 말하고 있어, 세 번째로 되풀이할 이유가 없었다 |

## 유지 — 148줄

각 묶음마다 필요 사유를 한 문장으로 적는다. 묶음은 같은 사유를 공유하는 줄의 연속 구간이다.

### `session_work_round.go` (29줄)

| 자리 | 필요 사유 |
| --- | --- |
| 파일 머리 doc | 발송을 허가할 수 있는 것은 기존 턴 클레임과 발송 장부뿐이라는 **안전 계약**이 코드 형태만으로는 보이지 않고, 인벤터리가 매니저 슬롯에 있어야 잃어버린 응답을 모니터 프로세스가 바뀌어도 다시 읽을 수 있다는 **내구성**이 그 저장 위치에서만 따라온다 |
| `roundSource` 상수 doc | `LEFT JOIN`이「열린 요청 없는 작업마다 등록 항목 하나」를 만들고, 이 집합을 한 트랜잭션이 **API 페이지 밖까지** 통째로 담는다는 사실은 SQL 조각을 읽고는 드러나지 않는다 — 페이지가 잘리는 지점이 여기서 결정된다 |
| `validateRound` 커서 주석 | `next`와 `inspect`가 **같은 커서**로 같은 인벤터리를 페이징한다는 사실은 두 도구의 인자가 왜 같이 검증되는지를 설명하지 않으면 검문이 우연으로 읽힌다 |
| `nextRoundBatch` doc | 한 작업의 첫 열린 요청이 다른 작업의 두 번째 요청보다 먼저 서빙되고 붐비는 작업이 앞 페이지를 다 차지 못한다는 **공평성**이 순서 컬럼의 뜻이며, 회차가 자기 항목에 흔적을 남기지 않아 중단된 모니터가 첫 페이지부터 다시 읽어도 된다는 **재시작 가능성**이 커서가 항목 id 두 개인 이유다 |
| `reserveRoundEffect` doc | 유레를 네트워크 홉 **전에** 기록하므로 응답을 잃으면 발송이 **억제될 수는** 있어도 다른 발송을 **허여할 수는** 없다는 성질이 이 허가의 안전 근거이며, 직접 진행으로 잡힌 작업과 승인 기장의 변경이 선택을 무효화한다는 점은 같은 성질의 다른 얼굴이다 |
| `roundEffects` doc | 예약 뒤 `turn_dispatch` 전에 직접 인계나 레거시 순회가 시작될 수 있어, 그 창에서도 예약이 보여야 한다는 **충돌 창** 설명이 없으면 이 조회가 불필요한 중복처럼 보인다 |
| `previewRound` doc | 정렬된 다이제스트는 운영자가 페이지를 넘겨 보며 키를 대조할 수 있게 하려고 있는 것으로, **무한한 인벤터리를 한 번의 모델 응답에 복사하지 않기 위해** 있는 장치다 |
| `consumeRoundRefusal` doc | 재시도가 **수신자의 거절 영수증**당 한 번씩만 되는 것과 타임아웃·유실된 확인에는 그런 영수증이 없다는 구분은 코드에 드러나지 않지만, 없으면 어떤 재시도 경로도 영수증으로 잘못 취급될 수 있다 |
| `guardRoundDispatch` doc | 등록 전용 작업을 첫 실제 배정 턴에 묶고 **허가하는 그 트랜잭션에서** 슬롯의 마지막 허가 스냅샷을 다시 확인한다는 두 단계 검사를 설명하지 않으면 코드가 한 번만 확인하는 것처럼 읽혀 보안 의미가 사라진다 |
| `guardRoundDispatch` 안쪽 주석 | 뒤따르는 지시 전용 요청이 앞선 턴이 끝난 뒤에는 독립이라는 규칙이 분기 없이 읽히면 「왜 여기서 넘어가는가」를 알 수 없다 |
| `roundDirectOwner` doc | 직접 진행 소유자를 **쓰는 쪽이 두 곳(새 슬롯의 슬롯 소유 행 · 옛 슬롯의 `direct_execution` 기장)**에 나눠 두었고, 코드가 그중 어디를 읽어야 하는지 말하지 않으면 두 경로가 동등해 보인다 |

### `session_work_round_test.go` (48줄)

| 자리 | 필요 사유 |
| --- | --- |
| `TestRoundSettlementIsNeitherOfferedNorCallable` doc | 정산 도구가 어느 레인에도 **노출되지 않고** 아무도 호출하지 못하며, 옛 도구 목록을 가진 모니터가 「unknown tool」이 아니라 **지금 사실대로** 답을 받는다는 것까지가 이 시험의 이름에 담기지 않은 절반이다 |
| `roundInventory` doc | 표를 직접 읽어야 **회차의 페이지를 아무것도 바꾸지 않았다는 것을 단언**할 수 있다 — 페이지 단위로만 보면 읽기가 쓰기를 남기지 않는지 알 수 없다 |
| `TestRoundNextWalksEveryPageAndWritesNothing` doc | 페이지가 스스로 끝나고 인벤터리가 준비가 커밋한 것과 **바이트 단위로 같고**, 개수와 감사 페이지가 나중 회차가 물려받을 항목별 판정을 싣지 않는다는 것은 페이지를 읽는 코드에서는 드러나지 않는다 |
| 픽스처 주석(「One task with several open requests」) | 열린 요청을 여러 개 심은 작업이 **앞 페이지를 밀지 못할 것**이면서 **순회가 끝나기 전까지는 다 도달해야 할 것**이라는 두 성질이 픽스처의 모양을 정한다 |
| 페이지 1 단언 위 주석 | 「한 페이지에 작업당 항목 하나」라는 규칙이 `turn_id`가 1이나 0이어야 한다는 **숫자 모양**으로 코드에 적혀 있어, 그 숫자가 무슨 뜻인지 알 수 없다 |
| 마지막 페이지 주석 | 마지막 페이지는 **꽉 찰 수 있지만 커서가 없다**는 규칙이 로그 메시지에는 없고, 커서 분기에서 무엇을 기대할지가 갈린다 |
| 「Nothing in the walk, the count or the audit touched a row.」 | 이 시험이 **순회·개수·감사 세 가지를** 함께 비교한다는 사실을 단언은 인벤터리 비교 한 건만 보여 준다 |
| 「Reading the same round again starts at the first page」 | 회차는 **중단 지점을 남기지 않으므로** 다시 읽으면 첫 페이지부터 같은 항목이 나오고, 복구할 것도 없다는 점이 커서 설계의 목적지다 |
| `TestARoundSlotWithUnsettledItemsOpensAndKeepsThem` doc | 옛 이미지가 남긴 미정산 행과 부분 색인을 **건드리지 않고** 그 위에서 회차를 돌리는 것이 이 시험의 계약이고, 코드만 보면 「왜 옛 행을 그대로 둔 채 여는지」가 없다 |
| 「Put the item table back the way the settling image left it.」 | `ALTER TABLE`로 만드는 옛 모양이 무엇을 재현하려는 것인지 알려 주는 한 줄이 없다면 이 시험의 준비가 무엇을 검증하는지 알 수 없다 |
| 「The open itself is what has to be proved」 | 슬롯을 여는 호출이 **스키마 게이트를 먼저 통과한다**는 순서가 이 시험의 전제이며, 그 순서가 바뀌면 「거절되었어야 하는 이유」가 사라진다 |
| 「Both old rows are still there」 | 옛 행이 **판정과 빈 칸을 그대로 가진 채** 남았다는 게 열림의 결과여야 하고, 그 두 칸이 무엇인지 말하지 않으면 단언이 무엇을 확인하는지 알 수 없다 |
| 「neither inherits nor repeats the blank」 | 새 회차가 옛 회차의 미정산 행을 **물려받지도 반복하지도 않아야** 하고, 그 행이 우선순위도 대기 수에도 영향을 주지 않아야 한다는 것이 격리의 기준이다 |
| 「The reservation is what the audit page carries」 | 감사 페이지에 실리는 것은 **예약**뿐이고 회차는 자기 옆에 읽은 자취를 남기지 않는다는 것이 감사 페이지의 뜻이다 |
| 「The inventory creates no user turn.」 | 인벤터리가 **사용자 턴을 새로 만들지 않는다**는 성질이 이 경계의 존재 이유이고, 없으면 턴이 늘어난 것을 아무도 눈치채지 못한다 |
| 「The work view is the task's own record」 | 회차가 **작업의 기록 옆에 두 번째 답을 얹지 않아** 읽는 사람이 낡은 판정을 옆에서 발견하지 못한다는 것이 이 경계의 목적이다 |
| `TestRoundWorkerWaitAndAdmission` doc | 두 팔 모두 **실제 슬롯과 루프백 워커 인용**을 쓰지만 러너만 **국소·합성**이므로 이 시간이 재질 큐 압력도 모델 추론도 **포함하지 않는다**는 한계가 코드에는 없다 |
| 「The pages are a read」 | 두 번째 작업에 닿는 것이 **재고에서 항목을 빼서가 아니라 첫 페이지가 끝난 커서로**라는 사실이 순회의 성질이며, 이게 아니면 순회가 재고를 소모하는 것처럼 보인다 |
| 「The worker's receipt on its own turn」 | 발송이 도착했다는 증거는 **그 턴의 워커 영수증**이고, 같은 배정을 다시 보내 달라는 요청은 그 기록 때문에 거절된다는 것이 거절의 근거다 |
| 「The round is still readable during the rollback」 | 롤백 중에도 회차가 **읽히고 그 항목이 예약이 걸린 그 항목 그대로**라는 것이 롤백 뒤에도 성립해야 하는 조건이다 |
| 「A task deleted after preparation is reported on its own item」 | 준비 뒤 삭제된 작업을 **그 항목 자리에서 보고**하고 페이지 전체를 내리지 않는다는 것이 항목 단위 격리의 기준이다 |
| `TestRoundPutsAnUnstartedReviewAnswerFirst` doc | 사람의 **시작되지 않은 검토 답변이** 다른 열린 턴보다 앞에 오며, 그것을 알려 주는 것이 턴의 출발 기원표이고 기wak을 모니터 레인에 닿았는지와 무관하다는 것이 회차가 존재하는 이유다 |

### `session_work_completion.go` (20줄)

| 자리 | 필요 사유 |
| --- | --- |
| `workCompletionVerdictDDL` doc | 판정 행이 **지금 인용한 기준**을 작업의 기준과 **쓸 때와 끝낼 때 두 번** 맞춰 본다는 것과 **옛 기준의 사본을 남기지 않는다**는 것이 이 표의 핵심 불변식이며, 열 이름만으로는 복원되지 않는다 |
| `workCompletionVerdict` 타입 doc | 이 구조는 **기장 쓰기에서 붙는 선택적 부분**이고 완료하려면 반드시 필요하다는 것이 타입 정의에는 없고, 확인 지점(`requireCompletionVerdict`)을 알려 주는 것이 사용처를 찾는 유일한 길이다 |
| `bookVerdict` doc | `completion_check`은 **버전 전환 전에 쓰던 이름**이라 옛 스킬을 도는 모니터도 그 이름으로 보내고, 새 이름이 없으면 그것을 받아들이는데, 이 호환이 깨지면 옛 모니터가 조용히 실패한다 |
| `recordCompletionVerdict` 안쪽 주석 | 어떤 수거 결과가 기준에 맞는지 **모니터의 판단**이고 검토 답변까지 포함해 읽은 것에서 나오며, 플랫폼은 사람이 고른 것으로 좁히지 않지만 **답하지 않은 요청이 남아 있으면 거절한다**는 것이 아래의 거절 분기가 무슨 뜻인지 말해 준다 |
| `requireCompletionVerdict` doc | `completed`로 가는 **모든 길이 공유하는 조건**이 이 하나이며, 판정 행이 **남아 있으면 아무도 되돌리지 않은 것**이라는 논리로 행의 존재를 신뢰할 수 있게 해 준다 |

### `session_work_completion_test.go` (7줄)

| 자리 | 필요 사유 |
| --- | --- |
| `TestCompletionNeedsTheMonitorsVerdict` doc | 완료 판정은 **모니터의 판단**이고 `task_book_put` 으로 쓰여 거기서 검증되며 완료는 이를 요구한다는 것이 AC-N19 의 계약이고, 시험 이름에는 **기준을 바꾸는 판정**을 거절한다는 두 번째 절반이 없다 |
| 「Correcting a completed task's title is not a second way in.」 | 끝난 작업의 **제목 고침이 두 번째 진입구가 아니다**는 걸 확인하는 단계인데, 왜 이 확인이 필요한지 말하지 않으면 시험 중간에 낯선 단계로 보인다 |
| `TestACompletionCheckIsReadAsTheVerdict` doc | 옛 스킬을 도는 모니터가 `completion_check` 이름으로 보내도 **같은 것으로 읽히고**, 두 이름을 **다른 값으로 함께 보내면 거절**된다는 호환 규칙이 이름에서는 드러나지 않는다 |

### `session_work_terminal.go` (9줄)

| 자리 | 필요 사유 |
| --- | --- |
| `workAssignment` doc | 워커 영수증은 **이 조합으로 정확히 색인**되어 배정되지 않은 일의 영수증을 읽지 않으며, 그래서 이 구조가 담는 것이 어떤 것인지가 영수증 조회 안전성의 근거다 |
| `currentResultTurn` doc | 결과 턴이 **워커에게 발송된 턴**과 **부모가 자기 답으로 닫은 요청** 두 종류이고 **수거돼야** 세어 진다는 것이 이 SQL의 `EXISTS`/`OR` 모양을 설명하지 않으면 읽을 수 없다 |
| `terminalDecisionResult` doc | 이 함수는 **사람이 고를 때 기록된 결정**에서 결과 턴을 다시 얻는다는 사실이 이름과 시그니처에 없어, 왜 턴을 다시 찾는지 알 수 없다 |

### `session_work_terminal_contract_test.go` (9줄)

| 자리 | 필요 사유 |
| --- | --- |
| 「Cancelled is as final as completed」 | 취소된 작업도 **완료와同样하게** 사람의 요청을 거절한다는 계약이 거절 단언의 근거인데, 이 한 줄이 없으면 409가 왜 나오는지가 없다 |
| `TestTerminalCompletedResultIsNotReopened` doc | 완료된 결과는 **정정을 받지 않는다** — 옆에 질문·선택지를 놓는 턴 쓰기도, 거기에 쌓이는 요청도, 다시 열리는 검토도 없는데, 세 거절이 한 문단으로 묶여 있지 않으면 단언 각각의 근거가 흩어진다 |
| `TestAmbiguousTerminalChoiceRollsBackSubmission` 준비 주석 | 지금은 **계획된 작업에 질문을 걸 수 있는 작성자가 없고** 옛 이미지만 가능했고 그 옛 이미지의 두 선택지가 한 문장을 공유할 수 있었다 — 그래서 **직접 SQL로 옛 모양의 행을 적는다**는 준비가 무엇을 재현하는지 알 수 없다 |
| 같은 시험의 자유 입력 주석 | 같은 접수 번호로 들어온 자유 입력은 **거절된 선택의 재전송이 아니고**(거절된 것은 남지 않았으므로), 그 자체로 **대기할 사람 없는 계획 작업**이라서 거절된다는 규칙이 두 거절의 차이를 설명하지 않으면 같아 보인다 |

### `session_work_collect_test.go` (26줄)

| 자리 | 필요 사유 |
| --- | --- |
| `workObservationDDLVersion7` doc | 이 구형 관측 표는 **옛 슬롯을 만들기 위해서만** 남긴 것이고 지금 이미지가 만드는 표가 아니므로, 남겨 둔 이유를 말하지 않으면 정리 대상처럼 보인다 |
| `TestAVersionSevenSlotCarriesItsObservationsOver` doc | 옛 슬롯은 워커 답을 **관측 행에 붙여 두었다가** 모니터가 옮겼고, 여는 단계는 **사실로 남은 것만** 새 기록으로 옮긴 뒤 나머지를 버린다 — 무엇이 어디로 갔는지 알지 않으면 이 시험이 무엇을 검증하는지 알 수 없다 |
| 「Put the slot back the way version 7 left it」 | 준비가 **답을 관측 행에만 두고** 턴과 발송 기록에는 아무것도 두지 않은 옛 모양을 만든다는 사실이 뒤의 단언이 무엇을 말하는지 정한다 |
| 「The lane that read the receipt is not asked again」 | 영수증을 읽은 레인을 **다시 부르지 않는다** — 영수증에 끝 시각이 이미 있으므로, 왜 `close` 가 워커 없이도 되는지가 여기의 근거다 |
| `TestTypedResultsAreRefusedEverywhere` doc | **돌아온 것을 작성자가 직접 적는 일은 어느 턴에서도 없다** — 새 턴에는 그 결론을 실어 줄 워커가 없고 요청은 부모의 답을 수거해 닫힌다는 규칙이 두 거절의 근거다 |
| 「Nobody was handed this turn and it is not a request」 | 수거가 거절되는 이유(넘겨진 워커도 없고 요청도 아니다)가 주석 없이 오류 코드만 보면 알 수 없다 |
| `TestACollectedReceiptCannotBeDeclaredNotAccepted` doc | 수거된 영수증은 **발송이 도착했다는 증거**이므로 「첫 것이 도착하지 않았다」는 탈출구가 **영수증 하나 생기면 닫힌다** — 그 증거가 무엇인지 말하지 않으면 거절이 무턱대고 보인다 |
| `TestACompletionVerdictQuotesTheTasksCriteriaAsTheyAreNow` doc | 판정은 **지금 작업에 적힌 기준을 인용**하고 옛 기준의 사본은 남기지 않으므로, 결과가 왔을 때의 기준으로 적힌 판정은 작업이 다른 말을 하는 순간 거절된다 |
| `TestAVersionEightSlotRenamesItsCompletionChecks` doc | 버전 8 슬롯은 판정을 **옛 이름의 표**에 남겼고 여는 단계는 **행을 그대로 두고 이름을 바꾸며** 슬롯을 현행 버전으로 올리고, **두 표가 같이 있는 슬롯은 아무것도 바꾸지 않고 거절**한다 — 이 세 갈래가 코드에 다 보이지 않는다 |
## 이 행들의 이전 기록 (원장 결과 칸에서 옮김)

원장에는 표와 「읊는 법」만 두므로, 이 7행의 **이전 결과 칸 기록**을 여기에 옮겨 둔다.

### `data-plane/cmd/agent/session_work_round.go`

원장 행의 이전 결과 칸 기록:

> 통합 모니터 작업별 회차. 필요성 판정 대기. · *2026-12-14 재측정(monitor_round_settle 제거 — 도구 노출·디스패치·핸들러와 `sp_work_round_item` 의 정산 컬럼 의존을 걷고 `monitor_round_next` 를 커서 페이지 읽기로): 24→31줄. 판정하지 않았다 — 판정 칸 `—`.*

### `data-plane/cmd/agent/session_work_round_test.go`

원장 행의 이전 결과 칸 기록:

> 통합 모니터 작업별 회차. 필요성 판정 대기. · *2026-12-13 재측정(검토 답변 통지를 한 번 보내고 끝으로 — 통지 행 `sp_work_review_answer_notice`·재전달·응답 `notice`·모니터 읽기의 대기 통지 목록·옛 필드 호환 제거, AC-N14·AC-N16 보완): 4→7줄. 판정하지 않았다 — 판정 칸 `—`.* · *2026-12-14 재측정(monitor_round_settle 제거 — 도구 노출·디스패치·핸들러와 `sp_work_round_item` 의 정산 컬럼 의존을 걷고 `monitor_round_next` 를 커서 페이지 읽기로): 7→52줄. 판정하지 않았다 — 판정 칸 `—`.*

### `data-plane/cmd/agent/session_work_completion.go`

원장 행의 이전 결과 칸 기록:

> AC-N15 통합 신규 범위. 필요성 판정 대기. *AC-N15 통합 재측정. 변경 주석의 필요성 판정 대기.* *2026-12-12 재측정(결과 관측을 걷고 수거로 — `turn_collect` 가 작업자 결과·부모 답을 턴에 직접 쓰고, 관측 묶음 테이블·기준 복사 트리거 제거, 스키마 버전 8): 이 범위의 주석이 바뀌었다 — 6→6줄. 판정하지 않았다 — 판정 칸 `—`.*

### `data-plane/cmd/agent/session_work_completion_test.go`

원장 행의 이전 결과 칸 기록:

> 등재 — 2026-12-12 AC-N15 퇴역으로 다시 쓴 `TestCompletionCheckIsValidatedWhereItIsWritten` 의 머리 주석이 이 파일의 첫 줄머리 주석이다. 필요성 판정 대기.

### `data-plane/cmd/agent/session_work_terminal.go`

원장 행의 이전 결과 칸 기록:

> 등록 — 2026-12-12 주석이 처음 생긴 파일(결과 관측을 걷고 수거로 — 남은 배정·결과 턴 도우미에 doc 주석, 스키마 버전 8). 필요성 기준 판정 대기.

### `data-plane/cmd/agent/session_work_terminal_contract_test.go`

원장 행의 이전 결과 칸 기록:

> 등록 — 2026-12-11 질문·선택지는 검토에서만, 끝난 작업은 다시 열지 않고 요청도 받지 않는다(correct 사건·정정 선택지 제거, task_closed). 필요성 기준 판정 대기. · 2026-12-12 「사람 요청」→「검토 답변」 이름·검토 중에만 받기로 재측정

### `data-plane/cmd/agent/session_work_collect_test.go`

원장 행의 이전 결과 칸 기록:

> 등록 — 2026-12-12 신규 파일(결과 관측을 걷고 수거로 — `turn_collect`, 스키마 버전 8). 필요성 기준 판정 대기. · 2026-12-13 재측정(매니저 작업 DB 쓰기 멱등성 용어 — 표 `sp_work_write_replies`·파드 회수 기록 `sp_work_reclaim_claims` 분리, 스키마 버전 10)(25→26줄, 판정하지 않았다 — 판정 칸 `—`)

## 코드 동작은 변하지 않는다

제거한 여섯 줄은 전부 **주석**이다. 남긴 줄도 그대로다. 지운 뒤에도 `go test ./cmd/agent/` 이 통과한다.

## 남는 것 / 다음에 열릴 자리

- 이 패스는 7행만 닫았다. 원장 L 표면의 미판정 잔여는 여전히 수만 줄이며, **열린 PR 이 이미
  건드리는 행은 이 모델의 몫이 아니다** — 파일이 겹치면 원장 행이 충돌한다.
- D·E 표면(각 5행·47행)에는 이 범위의 행이 없어 이 패스가 건드리지 않았다.
