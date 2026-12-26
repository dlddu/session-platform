# 2026-12-25 · session-work-round-slice

> `dlddu/session-platform`@main `2d33ef1`(#370) 기준 **L 표 8개 행 — 합계 400줄** — 의 주석 필요성
> 판정 기록이다. 판정 400줄 → **제거 7줄 · 유지 393줄**. 제거 사유는 「선언 재진술」과 「장식」 둘뿐이고,
> 나머지는 필요 사유를 한 문장으로 댈 수 있어 유지했다. 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

이 슬라이스는 **미소유 풀에서 남은 「세션 작업 회차·퇴역·유지보수 축」 전체**다. 원장 미판정 478행/20,049줄 중
224행/10,807줄은 열린 형제 PR head 의 원장에서 `—` → `완료` 로 이미 전이된 행이고(형제 task 가 그 행을
「닫음」으로 잡은 근거), 83행/5,472줄은 그 행의 **파일을 열린 PR이 실제로 건드린다**(definition 「판정 슬라이스」의
「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」). 남는 미소유 행은 171행/3,770줄이며 이 8행/400줄은
그 안의 회차·퇴역·유지보수 축 묶음이라 **400줄 예산을 정확히 채운다** — 예산보다 작게 끝내지 않는다.

이 축의 주석은 대체로 **운영 계약**을 말한다 — 무엇을 지우는지(로스터 표와 그 표 단독 색인만 · 헤더는 보존)·
사본을 왜 `VACUUM INTO` 로 만드는지(NFS 의 DELETE 저널 모드)·왜 아무 때에도 자동으로 돌지 않는지·증빙이 무엇을
만족해야 삭제되는지·부모 둘의 배타가 어떤 계수기로 지켜지는지. 코드는 그 결과만 말하고 「왜 그런지」는 말하지
않으므로, 이 주석들은 대부분 코드가 말하지 못하는 사실과 조건을 담는다.

## 범위(원장 행의 첫 파일 경로 사전순)

- `data-plane/cmd/agent/session_work_round.go` — L 90줄
- `data-plane/cmd/agent/session_work_round_retire.go` — L 107줄
- `data-plane/cmd/agent/session_work_round_maintenance.go` — L 58줄
- `data-plane/cmd/agent/session_work_round_test.go` — L 29줄
- `data-plane/cmd/agent/session_work_guard.go` — L 46줄
- `data-plane/cmd/agent/session_work_book_upgrade_test.go` — L 35줄
- `data-plane/cmd/agent/session_work_monitor_view_test.go` — L 27줄
- `data-plane/cmd/agent/session_work_app_view_test.go` — L 8줄

## 제거 목록 (7줄)

| 범위 | 제거한 것 | 이유 |
|---|---|---|
| `session_work_round_retire.go` — `workRoundBackupReport.SchemaVersion` | 「SchemaVersion is the slot's schema version at the time of the copy.」 1줄 | **선언 재진술** — 필드 이름과 `schema_version` json 태그가 이미 말하는 내용이다. 같은 묶음의 다음 줄이 유지 사유(다른 이미지가 그 슬롯을 맡았는지)를 그대로 남긴다. |
| `session_work_round_retire.go` — `workRoundBackup` | 「workRoundBackup writes a consistent copy of one slot to dest and verifies it before returning a report.」 2줄 | **선언 재진술** — 함수 이름과 시그니처가 이미 말하는 일이다. 같은 묶음의 다음 문장(목적지 파일이 있으면 안 된다)이 유지된다. |
| `session_work_round_retire.go` — `workRoundDropRetired` | 「workRoundDropRetired takes the roster table and its own indexes out of one slot.」 2줄 | **선언 재진술** — 함수 이름이 말하는 일에 삭제 대상 범위만 덧붙인 것이고, 그 범위(어떤 표와 어떤 색인만 지워지는지)는 이 파일의 패키지 머리 단락이 이미 말한다. |
| `session_work_round_retire.go` — `workTableRowCount` | 「workTableRowCount answers how many rows a table holds, and whether the database has it at all.」 2줄 | **선언 재진술** — 함수 이름과 반환값이 이미 말하는 내용이다. 같은 묶음의 다음 문장(없는 표를 오류로 보지 않는 이유)이 유지된다. |
| `session_work_round_maintenance.go` — `managerWorkDBMaintenancePath` | 「managerWorkDBMaintenancePath is the prefix the operator calls under.」 1줄 | **선언 재진술** — 상수 이름과 값이 이미 말하는 내용이다. 같은 묶음의 다음 문장(경로 모양)이 유지된다. |
| `session_work_round_maintenance.go` — `workRoundRunRecordName` | 「workRoundRunRecordName is the record an operator reads back.」 1줄 | **선언 재진술** — 상수 이름과 값 `run.json` 이 이미 말하는 내용이다. |
| `session_work_round_maintenance.go` — `workRoundBackupName` | 「workRoundBackupName is the copy itself.」 1줄 | **선언 재진술** — 상수 이름과 값 `slot-backup.db` 이 이미 말하는 내용이다. |

## 재작성 (1줄)

| 범위 | 한 줄 | 이유 |
|---|---|---|
| `session_work_round_maintenance.go` — `workRoundPhase*` 상수 묶음 | 「Run phases.」 제목만 지우고 뒤 문장을 이어붙였다 | **장식** — 상수 이름(`workRoundPhaseCopying` 등)이 이미 묶음의 정체(런의 단계)를 말하고, 제목 한 단어가 그 위에 얹히는 것은 구분선과 같은 장식이다. 뒤 문장은 그대로 남았다. |

## 유지 목록 (393줄)

줄 수는 그 자리(묶음)가 차지하던 주석 줄 수다.

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `session_work_round.go` — 패키지 머리 | 16 | 일반 라운드가 재고(인벤토리)를 갖고 있지 않고 살아 있는 기록을 매번 처음부터 다시 훑는 이유(예약 원장만 durable 이고 모니터의 행은 이 이미지에 없다)·어떤 키를 누가 허가하는지가 어디에 남는다는 사실 — 코드는 호출 순서만 보인다. |
| `session_work_round.go` — `workRoundUntouchedTables`·`workRoundDroppedTable`·`workRoundPreservedHeader` 묶음 | 31 | 「읽지 않는 것」과 「지우는 것」이 다른 목록인 이유(지우는 것은 되돌릴 수 없다)·헤더를 남기는 이유(운영자가 슬롯이 언제 준비됐는지 읽는 자리)·색인 목록을 이 이미지와 정착기 시대 이름까지 넓히는 이유(다른 표의 색인에 손대지 않게 하는 것) — 이름만으로는 삭제 범위가 정해지지 않는다. |
| `session_work_round.go` — `inspectRound`·`runRound`·`roundItem` 묶음 | 17 | 예약 원장을 읽는 호출이 왜 실행(run) 기준으로 좁히지 않는지(재시작 뒤 앞선 세대의 미수집 예약이 바로 그 목적이다)·커서를 어떤 모양으로 두는지(한 페이지 경계가 깨끗하게 갈릴 수 있는 두 id) — 결과 필드만으로는 읽는 목적이 드러나지 않는다. |
| `session_work_round.go` — 예약·전달 증거 묶음 | 31 | 예약 직후 전달이 시작될 수 있는 충돌 창과, 한 번 거절당 한 번의 재시도만 허용하는 근거(거절 기록이 있는 수신자만 다시 보낼 수 있다)·프로프 id 를 한 번만 소모하는 이유(한 거절이 두 번의 전송을 허가하지 않게 한다) — 재시도 조건이 코드만으로는 보이지 않는다. |
| `session_work_round.go` — `guardRoundDispatch` 묶음 | 14 | 예전 이미지가 남긴 예약과 두 번째 전송 사이를 막는 위치와, 허가 자체가 더 이상 유효하지 않은 경우(모니터의 행이 이 이미지에는 없다)에 무엇을 기준으로 한 번만 내보내는지 — 코드는 조건만 나열한다. |
| `session_work_round.go` — 선택 행을 읽는 자리 | 8 | 선택 기록을 어디에서 읽는지(#303 의 슬롯 전역 소유 행 또는 구형 direct_execution 장부)·읽을 수 없는 인계는 재조정해야 한다는 사실 — 두 저장소 중 어느 쪽이 정답인지 코드가 말하지 않는다. |
| `session_work_round.go` — 선택 표가 없는 슬롯 | 5 | 공식 기록이 없고 퇴역한 장부가 권위가 아니므로 「아무도 안 들고 있다」가 아니라 거절을 답하는 이유(여기서 「비었다"고 가정하면 사람이 들고 있는 작업을 모니터가 통째로 넘겨받는다) — 폴백 경로가 이 부류의 답을 지운다. |
| `session_work_round_retire.go` — 패키지 머리 | 19 | 이 파일이 무엇을 지우는지(로스터 표와 그 표 단독 색인만 · 헤더 `sp_work_round` 는 보존)·사본을 왜 `VACUUM INTO` 로 만드는지(NFS 의 DELETE 저널 모드라 WAL 도 공유 메모리 파일도 없어 파일 복사로는 온전한 사본을 보장하지 못한다)·왜 아무 때에도 자동으로 돌지 않는지(손으로 부르는 유지보수 경로뿐이고 드롭은 검증된 사본 없이는 거부한다) — 셋 다 코드가 말하지 않는다. |
| `session_work_round_retire.go` — `workRoundCoreTables`·`workRoundOptionalTables` | 10 | 이 목록이 무엇의 생존을 보장하는지(복원이 함께 데려와야 하는 agreed 기록과 장부)·헤더가 목록 안에 있는 이유(보존 대상이라 사본이 그 헤더를 잃으면 그 슬롯의 복원이 불가능하다)·퇴역한 장부가 선택 목록이어도 결함이 아닌 이유(정합된 슬롯과 새로 만들어진 슬롯에 그 표가 없다) — 목록 이름만으로는 알 수 없다. |
| `session_work_round_retire.go` — `workRoundBackupReport` | 5 | 보고서가 증거일 뿐 두 번째 기록 장소가 아니라는 사실(행 내용을 담지 않는다) — 보고서를 읽는 사람이 작업 내용의 복사본을 만들지 않는다는 계약이다. |
| `session_work_round_retire.go` — `SchemaVersion`·`verified` 묶음 | 6 | 스키마 버전이 달라지면 드롭을 멈추는 이유(다른 이미지가 그 슬롯을 맡았다는 뜻이다)·어떤 보고서가 삭제를 허가하는지(그 슬롯 사본·무결성 검사 통과·핵심 표 비교)·다른 경로의 보고서나 비교하지 않은 보고서는 아무것도 허가하지 않는다는 규칙 — 본문의 분기만으로는 「허가」라는 결과가 없다. |
| `session_work_round_retire.go` — `workSlotCopy`·목적지·검증 묶음 | 17 | 목적지 파일이 이미 있으면 거절하는 이유(덮어쓰면 옛 슬롯도 새 슬롯도 아닌 파일이 남고 이전 시도의 증거도 사라진다)·검증을 사본 자신의 무결성 검사와 행 수 비교로 하는 이유(내용을 통과시키지 않는다)·두 대상이 진짜 공유하는 것이 무엇이고 무엇을 공유하지 않는지 — 코드는 복사만 하고 그 이유를 말하지 않는다. |
| `session_work_round_retire.go` — `workRoundDropRetired` 재확인 목록 | 19 | 삭제 직전·삭제와 같은 트랜잭션 안에서 증빙을 다시 대조한다는 사실과, 다시 대조하는 항목 중 **명단의 행 수**만 드롭을 멈춰야 하는 조건인 이유(다른 이미지가 넣은 행은 사본에 없기 때문)·핵심 표는 일치하지 않아도 되는 이유(사본을 만드는 동안 슬롯이 계속 일한다) — 코드는 조건 목록만 나열하고 왜 이것만 좁히는지 말하지 않는다. |
| `session_work_round_retire.go` — 드롭 안쪽(없음·헤더) | 4 | 명단이 이미 없을 때 성공으로 보고하지 않고 그대로 두는 이유(하지 않은 일을 성공이라 하지 않는다 · 중단된 실행의 재시도가 여기 도달한다)·헤더를 가정하지 않고 단언하는 이유(드롭이 헤더를 가져가면 무언의 손실이다) — 무조건 성공을 돌려주는 관례와 다르다. |
| `session_work_round_retire.go` — 색인·행 수·열기·인용 묶음 | 18 | 색인이 이 표에 달려 있는지 확인하고 다른 표의 색인은 절대 건드리지 않는 이유(드롭이 자기 표 밖으로 나가지 않게 하는 것)·없는 표를 오류로 보지 않는 이유(연령이 다른 슬롯을 같은 검사기가 본다)·검증 대상을 읽기 전용으로 여는 이유(검증한 대상을 검증이 고치면 다른 대상을 검증한 셈이다)·들어오는 이름이 모두 상수 또는 `sqlite_master` 에서 읽은 이름이라 인용이 안전한 이유 — SQL 조립 경로를 고칠 사람이 이 경계를 모르면 위험해진다. |
| `session_work_round_maintenance.go` — 패키지 머리 | 21 | 왜 사이드카의 루프백 HTTP 경로인가(그 슬롯의 데이터베이스를 여는 프로세스뿐이라 옆에서 띄운 유지보수 바이너리는 NFS 파일의 두 번째 writer 가 된다 · `kubectl exec` 은 30초 제한이라 1.5 GiB `VACUUM INTO` 는 불가능)·모델이 이 경로에 닿지 못하게 한 이유(MCP 도구가 아니고 루프백 리스너에만 있다)·런 기록을 파일로 두는 이유(사이드카 재시작에도 증빙이 남고 새 보호할 곳이 늘지 않는다) — 코드는 라우팅만 보인다. |
| `session_work_round_maintenance.go` — 경로·디렉터리·상태기계·기록 모양 | 10 | 운영자가 부르는 경로의 모양과 런 디렉터리가 슬롯의 데이터베이스 디렉터리 밑에 있는 이유(사본이 슬롯의 볼륨과 권한을 따른다)·런의 상태 기계(생성=copying·사본 통과=verified·명단 제거=applied·실패는 사유를 들고 보존)·Error 가 코드가 아니라 사람의 말로 담기는 이유(읽는 사람이 분기하지 않고 다음 행동을 정한다) — JSON 형태만으로는 독자의 성격이 드러나지 않는다. |
| `session_work_round_maintenance.go` — `workRoundMaintenance`·`serve`·`startBackup` 묶음 | 12 | 한 번에 한 런이라는 불변식이 프로세스 안에서는 뮤텍스로, 프로세스를 넘어서는 곳에서는 런 디렉터리의 배타 생성으로 지켜지는 이유(재시작 뒤에도 지켜져야 한다)·복사와 삭제를 한 동사로 묶지 않는 이유(사본을 먼저 보게 하는 것이 요점이다)·두 운영자가 달려도 사본 하나와 거절 하나가 생기는 이유 — 라우팅 표만으로는 그 설계 의도가 없다. |
| `session_work_round_maintenance.go` — `apply`·안쪽·`workRoundDroppedIndexesOf` | 7 | 지금 이 슬롯 상태로 증빙을 다시 대조하는 대조가 드롭을 하는 트랜잭션 안의 `workRoundDropRetired` 에 사는 이유(검사 뒤 삭제 사이에 아무것도 움직일 수 없다)·재시도한 apply 가 두 번째 삭제가 아니라 같은 답이라는 규칙·드롭 전에 읽어야 하는 이유(런 기록이 무엇을 가져갔는지 말해야 한다) — 호출 구조만으로는 그 보장이 드러나지 않는다. |
| `session_work_round_maintenance.go` — `loadRun`·`writeRun` | 4 | id 를 이 파일이 쓰는 기록 모양으로 검사하는 이유(런 디렉터리 밖으로 경로를 걸어 나갈 수 없다)·기록을 원자적으로 교체하는 이유(운영자가 읽는 동안 반쪽 기록을 보지 않는다) — 파일 읽기만 보면 방어 코드의 이유가 없다. |
| `session_work_round_round_test.go` — `reserveLikeAnEarlierImage` | 4 | 이 도우미가 예전 이미지가 남긴 두 행(예약과 허가)을 직접 심는다는 사실(이 이미지는 그 두 행을 쓰지 않는다) — 픽스처가 없으면 재시축 시험이 성립하지 않는다. |
| `session_work_round_test.go` — 라운드 종료·재시작·페이지 묶음 | 12 | 라운드가 항목 쓰기가 아니라 마지막 페이지에서 끝나는 이유(그 호출은 어떤 레인의 목록에도 없고 목록을 가진 모니터는 「unknown tool」 대신 현재 사실을 듣는다)·재시작 뒤에도 예약이 남는다는 사실·커서가 이전 페이지가 끝난 행의 두 id 로 페이지나눔을 삼키는 계약 — 코드는 호출 이름만 보인다. |
| `session_work_round_test.go` — 거절·보내기 묶음 | 7 | 수신자의 거절이 기록되기 전에는 예약과 만난 보내기가 거절되고, 기록된 거절 하나는 정확히 한 번의 보내기만 풀어준다는 계약·아무도 예약하지 않은 작업은 평범히 보낸다는 사실 — 정책의 예외가 코드에서 드러나지 않는다. |
| `session_work_round_test.go` — 검토 답변 우선순위 묶음 | 6 | 사람이 제출한 검토 답변이 검토 상태의 작업을 계획 상태로 받으므로 다음 라운드 범위에 이미 들어 있고, 그 미시작 답변 턴이 먼저 온다는 사실 — 계획/실행 필터가 잘랐을 수 있는 유일한 경로라 시험이 실제 작성 경로에서 단언한다. |
| `session_work_guard.go` — 패키지 머리 | 27 | 부모 둘의 배타를 만드는 계수기가 세대(agreed task) 버전과 별개인 이유(턴 쓰기와 부모 장부는 작업의 새 상태가 아니라 옆의 기록이라 그 버전으로 잠그면 아무도 건드리지 않은 화면의 선택지가 무효가 된다)·비교만 하고 바꾸지 않는 것이 잠금이 아니라는 사실과 그 재현 — 이 파일이 고치는 버그의 재현을 문서로 남긴다. |
| `session_work_guard.go` — `workGuardTurn`·`workGuardBook`·`workGuards` | 10 | 두 lane 의 이름이 `sp_work_task_guard` 의 열 이름이고 이 파일 밖에서 SQL 을 만들지 않는다는 사실(그래서 이름이 호출자 입력이 되지 않는다)·처음 보는 작업에도 계수기가 생겨야 첫 쓰기자가 잡을 것이 생기는 이유 — 열 이름만 보면 이 경계가 보이지 않는다. |
| `session_work_guard.go` — `swapWorkGuard`·`workGuardConflict`·`dropWorkGuard` | 9 | 시험과 쓰기를 하나의 조건부 UPDATE 로 합친 이유(둘을 나누면 두 번째 쓰기자가 끼어든다)·반환값이 교환 뒤의 계수기인 이유(승자가 다음 쓰기에 들고 있어야 할 값이다)·거절이 「conflict」 만 말하지 않는 이유(어느 수가 움직였는지 알아야 한다)·삭제된 작업의 계수기를 지우는 이유 — 코드만으로는 경쟁의 결과를 설명할 수 없다. |
| `session_work_book_upgrade_test.go` — 구released 표와 측정 | 11 | 공급사가 낸 표가 정확히 어떤 모양인지(열 10개, 지금 읽는 데 필요한 세 개가 없음)와 #242 가 이 실측에서 무엇을 얻었는지(일반 적용과 새 백업이 HTTP 500 이었고 `no such column: source_path` 로 읽기가 실패했다) — 이유 없이 남은 표가 왜 위험한지 알 수 없다. |
| `session_work_book_upgrade_test.go` — 변환·보존 시험 묶음 | 24 | 구released 모양의 슬롯을 읽고 변환하면서 잃는 것이 없는지·그 행이 남은 채 열이 추가되는지·빈 경로는 작성자를 증명하지 못하므로 지우지 않고 옆에 한계를 함께 옮기는 이유 — 변환이 무엇을 보존한다고 말하는지 코드만으로는 알 수 없다. |
| `session_work_monitor_view_test.go` — 모양 선언·빈 모니터·관측 없음 묶음 | 14 | 이 시험이 서버의 모양을 빌리지 않고 따로 선언하는 이유(답에서 필드가 조용히 사라지면 시험이 실패해야 한다)·대화 하나만 도는 관리자에게 모니터를 답하지 않는 이유·관측되지 않은 lane 은 답의 모든 부분에 그렇게 말해야 한다는 것 — 화면이 무엇을 약속했는지 코드가 말하지 않는다. |
| `session_work_monitor_view_test.go` — 작업 중·미기록 알림·활동 묶음 | 11 | lane 이 턴을 돌면 그 런이 끝낸 수를 말하는 이유(가만히 보이는 lane 이 실제로 바빴는지 보이는 가장 싼 증거)·알림은 기록되지 않은 한 번의 전달이라 미룬 대기열이 없다는 것(빈 목록조차 「뒤처지지 않는 모니터」로 읽힌다)·활동이 이 런만의 것이라 말하는 이유 — 화면의 빈 상태가 오해를 부르는 자리마다 주석이 있다. |
| `session_work_monitor_view_test.go` — 두 읽기·티켓·쓰기 금지 묶음 | 15 | lane 의 두 읽기가 두 개의 질문이라 하나가 실패해도 다른 하나를 끌어내지 않는다는 것·티켓을 여기가 아니라 이 화면 옆에서 시험하는 이유(화면이 요구하는 모양 — 최신순·런 표기·더 많이 있을 때 말하는 것)·이 화면이 아무것도 시작하지 않고 아무것도 보내지 않는 이유(대화 화면이 프롬프트를 쌓을 수 있다면 한 번만 해야 할 일이 두 번째 길이 생긴다) — 화면의 계약이 코드에 없다. |
| `session_work_app_view_test.go` — 목록·상세·설명 원문 | 8 | 앱의 목록과 상세 화면이 `sp_work_tasks` 의 설명을 그대로 읽는다는 사실과, `sp_work_task_book` 이 아예 없는 슬롯에서 그 글자가 줄바꿈까지 바이트 그대로 돌아오는 이유(그 글자가 화면이 보여주는 「무엇을 · 왜」다) — 변환이 원문을 보존한다는 약속이 코드에 없다. |
| `session_work_app_view_test.go` — 사이드카 경유·응답 | 4 | 사이드카가 보는 제어 평면 중계가 앱 화면의 경로와 같다는 사실(추정하지 않고 시험한다) — 경로가 갈라져도 화면은 그대로 답할 수 있다. |

## 행별 집계

| 원장 행(범위) | 등재 줄 | 제거 | 유지 |
|---|---|---|---|
| `data-plane/cmd/agent/session_work_round.go` | 90 | 0 | 90 |
| `data-plane/cmd/agent/session_work_round_retire.go` | 107 | 4 | 103 |
| `data-plane/cmd/agent/session_work_round_maintenance.go` | 58 | 3 | 55 |
| `data-plane/cmd/agent/session_work_round_test.go` | 29 | 0 | 29 |
| `data-plane/cmd/agent/session_work_guard.go` | 46 | 0 | 46 |
| `data-plane/cmd/agent/session_work_book_upgrade_test.go` | 35 | 0 | 35 |
| `data-plane/cmd/agent/session_work_monitor_view_test.go` | 27 | 0 | 27 |
| `data-plane/cmd/agent/session_work_app_view_test.go` | 8 | 0 | 8 |
| 합계 | 400 | 7 | 393 |

재작성 1줄(`session_work_round_maintenance.go` 의 `workRoundPhase*` 묶음 제목)은 제거 7줄과 따로 세었다 —
제거와 재작성이 같은 줄 수를 만들지 않기 때문이다.

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 지운 것은 주석뿐이다 — 실행 코드·단언·시험 입력은 한 줄도 바뀌지 않았고, `gofmt` 차이도 없다.
- 원장 8행의 줄 수·지문을 실측값으로 고쳤다(판정 후 줄 수와 지문은 유지 목록과 1:1 로 맞춘다).
