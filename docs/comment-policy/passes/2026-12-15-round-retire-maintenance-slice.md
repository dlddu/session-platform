# 2026-12-15 · round-retire-maintenance-slice

> `dlddu/session-platform`@main `45244de`(#433) 기준 **L 표 4개 행 + D 표 1개 행 — 합계 271줄** — 의
> 주석 필요성 판정 기록이다. 판정 271줄 → **제거 7줄 · 유지 264줄**, 재작성 1줄.
> 제거 사유는 「선언 재진술」과 「장식」 둘뿐이고, 나머지는 필요 사유를 한 문장으로 댈 수 있어 유지했다.
> 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

이 슬라이스는 **남아 있던 미점유 풀 전체**다. 원장 미판정 400행 중 324행/10,921줄은 열린 PR head 의
원장에서 `—` → `완료` 로 이미 전이된 행이고, 나머지 71행/5,140줄은 그 행의 **파일을 열린 PR이 실제로
건드린다**(definition 「판정 슬라이스」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」).
그러므로 남는 미점유 행은 이 5행/271줄뿐이라 400줄 예산보다 **아래**에서 끝난다(사유: 남은 대상이 없음
+ 파일이 겹치는 열린 PR).

이 축의 주석은 대체로 **운영 계약**을 말한다 — 무엇을 지우는지(로스터 표와 그 표 단독 색인만 · 헤더는
보존)·사본을 왜 `VACUUM INTO` 로 만드는지(NFS 의 DELETE 저널 모드)·왜 아무 때에도 자동으로 돌지 않는지
·증빙이 무엇을 만족해야 삭제되는지. 코드는 그 결과만 말하고 「왜 그런지」는 말하지 않으므로, 이 주석들은
대부분 코드가 말하지 못하는 사실과 조건을 담는다.

## 범위(원장 행의 첫 파일 경로 사전순)

- `data-plane/cmd/agent/session_work_round_maintenance.go` — L 58줄
- `data-plane/cmd/agent/session_work_round_maintenance_test.go` — L 51줄
- `data-plane/cmd/agent/session_work_round_retire.go` — L 92줄
- `data-plane/cmd/agent/session_work_round_retire_test.go` — L 59줄
- `scripts/check-prd-shape.py` — D 11줄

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

## 유지 목록 (264줄)

줄 수는 그 자리(묶음)가 차지하던 주석 줄 수다.

| 자리 | 줄 | 필요 사유 한 문장 |
| --- | ---: | --- |
| `session_work_round_retire.go` — 패키지 머리 | 19 | 이 파일이 무엇을 지우는지(로스터 표와 그 표 단독 색인만 · 헤더 `sp_work_round` 는 보존)·사본을 왜 `VACUUM INTO` 로 만드는지(NFS 의 DELETE 저널 모드라 WAL 도 공유 메모리 파일도 없어 파일 복사로는 온전한 사본을 보장하지 못한다)·왜 아무 때에도 자동으로 돌지 않는지(손으로 부르는 유지보수 경로뿐이고 드롭은 검증된 사본 없이는 거부한다) — 셋 다 코드가 말하지 않는다. |
| `session_work_round_retire.go` — `workRoundCoreTables` | 5 | 이 목록이 무엇의 생존을 보장하는지(복원이 함께 데려와야 하는 agreed 기록과 장부)·헤더가 목록 안에 있는 이유(보존 대상이라 사본이 그 헤더를 잃으면 그 슬롯의 복원이 불가능하다) — 목록 이름만으로는 알 수 없다. |
| `session_work_round_retire.go` — `workRoundBackupReport` | 5 | 보고서가 증거일 뿐 두 번째 기록 장소가 아니라는 사실(행 내용을 담지 않는다) — 보고서를 읽는 사람이 작업 내용의 복사본을 만들지 않는다는 계약이다. |
| `session_work_round_retire.go` — `workRoundBackupReport.SchemaVersion` | 2 | 스키마 버전이 달라지면 드롭을 멈추는 이유(다른 이미지가 그 슬롯을 맡았다는 뜻이다) — 필드 이름만으로는 멈춤 조건이 보이지 않는다. |
| `session_work_round_retire.go` — `verified` | 4 | 어떤 보고서가 삭제를 허가하는지(그 슬롯 사본·무결성 검사 통과·핵심 표 비교)·다른 경로의 보고서나 비교하지 않은 보고서는 아무것도 허가하지 않는다는 규칙 — 본문의 분기만으로는 「허가」라는 결과가 없다. |
| `session_work_round_retire.go` — `workRoundBackup` | 8 | 목적지 파일이 이미 있으면 거절하는 이유(덮어쓰면 옛 슬롯도 새 슬롯도 아닌 파일이 남고 이전 시도의 증거도 사라진다)·검증을 사본 자신의 무결성 검사와 행 수 비교로 하는 이유(내용을 통과시키지 않는다) — 코드는 복사만 하고 그 이유를 말하지 않는다. |
| `session_work_round_retire.go` — `workRoundBackup` 안쪽 | 3 | 양쪽(슬롯과 사본)에서 모두 세고, 슬롯에 없는 표는 양쪽에서 건너뛰는 이유(정착기 시대를 갖지 않은 슬롯도 같은 검사를 통과해야 한다) — 예외 처리가 결과만으로는 드러나지 않는다. |
| `session_work_round_retire.go` — `workRoundDropRetired` | 20 | 삭제 직전·삭제와 같은 트랜잭션 안에서 증빙을 다시 대조한다는 사실과, 다시 대조하는 항목 중 **명단의 행 수**만 드롭을 멈춰야 하는 조건인 이유(다른 이미지가 넣은 행은 사본에 없기 때문) — 코드는 조건 목록만 나열하고 왜 이것만 좁히는지 말하지 않는다. |
| `session_work_round_retire.go` — `workRoundDropRetired` 안쪽(이미 사라진 경우) | 2 | 명단이 이미 없을 때 성공으로 보고하지 않고 그대로 두는 이유(하지 않은 일을 성공이라 하지 않는다 · 중단된 실행의 재시도가 여기 도달한다) — 무조건 성공을 돌려주는 관례와 다르다. |
| `session_work_round_retire.go` — `workRoundDropRetired` 안쪽(헤더 단언) | 2 | 헤더를 가정하지 않고 단언하는 이유(드롭이 헤더를 가져가면 무언의 손실이다 · 여기가 가장 싼 확인 자리다) — 이 확인이 없으면 헤더 유실이 조용히 지나간다. |
| `session_work_round_retire.go` — `workRoundDroppedIndexNames` | 5 | 색인이 이 표에 달려 있는지와 정착기 시대의 이름이 지금 이 데이터베이스에서 이 표의 것인지를 함께 보고, 다른 표의 색인은 절대 건드리지 않는 이유(드롭이 자기 표 밖으로 나가지 않게 하는 것)·자동 색인은 `DROP TABLE` 에 맡기는 이유 — 코드는 색인 이름 조회만 보인다. |
| `session_work_round_retire.go` — `workTableRowCount` | 2 | 없는 표를 오류로 보지 않는 이유(연령이 다른 슬롯을 같은 검사기가 본다) — 오류로 처리하면 슬롯마다 따로 봐야 한다. |
| `session_work_round_retire.go` — `workTxRowCount` | 2 | 삭제할 트랜잭션 안에서 세는 이유(검사 뒤 드롭 사이에 값이 바뀔 수 없다) — 같은 일을 따로 부른 것과 결과가 다르다. |
| `session_work_round_retire.go` — `openWorkDBReadOnly` | 3 | 검증 대상을 읽기 전용으로 여는 이유(검증한 대상을 검증이 고치면 다른 대상을 검증한 셈이다) — 파일을 여는 한 줄만 보면 이 불변식이 없다. |
| `session_work_round_retire.go` — `sqliteIdent` | 4 | 들어오는 이름이 모두 이 파일이 통제하는 상수나 `sqlite_master` 에서 읽은 이름이고 호출자 문자열이 아니라는 사실, 그래서 인용이 안전하다는 것 — SQL 조립 경로를 고칠 사람이 이 경계를 모르면 위험해진다. |
| `session_work_round_retire.go` — `sqliteQuote` | 2 | 경로는 식별자가 아니라 문자 리터럴로 인용하는 이유(`VACUUM INTO` 하나가 파일명을 받는다) — 두 인용 함수가 갈라져 있는 이유를 말하지 않으면 한쪽으로 합쳐진다. |
| `session_work_round_retire_test.go` — `roundWalk` | 6 | 이 도우미가 라운드 전용 호출을 하나도 쓰지 않고 일반 기록 읽기만 쓴다는 사실(명단을 못 쓰는 이미지라는 것을 증명하려면 범용 읽기만으로 충분해야 한다)·빈 열린 페이지가 등록 케이스라 턴 0 으로 답한다는 규칙 — 코드는 호출 이름만 보인다. |
| `session_work_round_retire_test.go` — `armRetiredRosterTripwire` | 10 | 트립와이어를 뷰로 만들어 읽기와 쓰기를 모두 실패시키는 이유(이 드라이버가 노출하지 않는 authorizer 를 데이터베이스가 이미 강제하는 SQL 로 만든 것)·모든 이름 변경을 뷰보다 먼저 해야 하는 이유(`ALTER TABLE RENAME` 이 이미 있는 뷰를 다시 파싱해 먼저 건 트립와이어를 건드린다) — 순서를 바꾸면 조용히 통과하는 시험이 된다. |
| `session_work_round_retire_test.go` — `disarmRetiredRosterTripwire` | 3 | 되돌릴 때 뷰를 먼저 내리는 이유(무장할 때와 같은 순서 규칙) — 되돌림이 무장 규칙을 안 따르면 시험이 다른 상태를 검사한다. |
| `session_work_round_retire_test.go` — `TestTheRosterTripwireActuallyTrips` | 4 | 양성 대조군인 이유(잡지 못하는 트립와이어는 아래 두 시험을 아무 말 없이 통과시킨다) — 대조군이 없으면 두 시험의 실패가 무의미하다. |
| `session_work_round_retire_test.go` — `TestARoundTouchesNothingOfTheRetiredRoster` | 4 | 한 라운드 전체(순회·예약·감사·사람의 읽기·재시작)를 트립와이어를 armed 한 채 돌리는 이유(명단에 닿으면 그 호출이 조용히 성공하는 대신 실패한다) — 어느 단계가 명단을 읽는지 나열하지 않으면 범위를 잃는다. |
| `session_work_round_retire_test.go` — 위 시험 안의 구역 주석 | 6 | 각 구역이 무엇을 보려는 자리인지(명단이 있는 슬롯·순회·예약과 감사·사람의 화면·재시작·사람이 소유한 행이 그대로인지) — 시험이 무엇을 놓치면 조용히 통과하는지 알 수 없다. |
| `session_work_round_retire_test.go` — `TestARoundRunsWithTheRetiredTablesGone` | 3 | 표가 완전히 gone 된 상태에서도 라운드가 돌고 재시작이 그 표를 되살리지 않는다는 것이 게이트된 드롭이 남기는 상태라는 사실 — 상태가 다르면 시험이 다른 상태를 검사한다. |
| `session_work_round_retire_test.go` — 위 시험 안의 구역 주석 | 4 | 제거 전 상태를 일부러 만든 뒤 버리는 이유(시험이 가정하지 않고 상태를 말하게 한다)·되살아남는 곳은 재시작 뒤에야 보이므로 실제 재시작 뒤에 확인하는 이유 — 둘이 없으면 드롭이 표를 다시 만든다 해도 통과한다. |
| `session_work_round_retire_test.go` — `TestRetiredRosterCallsAreAnsweredWithTheWalk` | 3 | 두 명단 호출이 모든 레인의 목록과 디스패치에서 사라지고, 예전 목록을 가진 모니터에는 「unknown tool」 대신 대체된 두 순회를 알려준다는 계약 — 코드는 호출 이름만 지운다. |
| `session_work_round_retire_test.go` — 위 시험 안의 남은 도구 확인 | 1 | 남은 두 호출이 모니터 레인에 그대로 있다는 사실(퇴역이 다른 레인의 도구까지 건드리지 않았다) — 목록 전체를 보지 않으면 드러나지 않는다. |
| `session_work_round_retire_test.go` — `TestWorkRoundBackupGatesTheDrop` | 4 | 백업이 드롭의 관문이라는 계약(자기 슬롯의 온전한 사본·사본 자신의 무결성 검사·드롭 대상 행이 사본 안에 있음 — 하나라도 없으면 드롭은 거부하고 슬롯은 표를 유지한다) — 코드는 검사 순서만 보인다. |
| `session_work_round_retire_test.go` — 위 시험 안의 구역 주석 | 11 | 각 검사가 무엇을 막는 자리인지(증빙 없는 보고서·다른 슬롯의 보고서·사본이 스스로 복원되는지·정착기 색인까지 함께 떨어지는지·헤더가 보존되는지·재시도가 두 번째 삭제가 아닌지) — 단언 메시지만으로는 어떤 계약이 깨졌는지 드러나지 않는다. |
| `session_work_round_maintenance.go` — 패키지 머리 | 21 | 왜 사이드카의 루프백 HTTP 경로인가(그 슬롯의 데이터베이스를 여는 프로세스뿐이라 옆에서 띄운 유지보수 바이너리는 NFS 파일의 두 번째 writer 가 된다 · `kubectl exec` 은 30초 제한이라 1.5 GiB `VACUUM INTO` 는 불가능)·모델이 이 경로에 닿지 못하게 한 이유(MCP 도구가 아니고 루프백 리스너에만 있다)·런 기록을 파일로 두는 이유(사이드카 재시작에도 증빙이 남고 새 보호할 곳이 늘지 않는다) — 코드는 라우팅만 보인다. |
| `session_work_round_maintenance.go` — `managerWorkDBMaintenancePath` | 1 | 운영자가 부르는 경로의 모양(`<prefix>`/round-item/`<verb>` 와 runs/`<id>`) — 상수 값만으로는 읽어 쓴 뒤 어느 동사 뒤에 무엇이 오는지 불명확하다. |
| `session_work_round_maintenance.go` — `workRoundMaintenanceDir` | 2 | 런 디렉터리가 슬롯의 데이터베이스 디렉터리 밑에 있고 런 하나당 디렉터리 하나가 사본과 기록을 함께 둔다 — 파일이 슬롯의 볼륨에 있는지 슬롯의 권한을 따르는지 코드만으로는 보이지 않는다. |
| `session_work_round_maintenance.go` — `workRoundPhase*` | 3 | 런의 상태 기계(생성=copying·사본 통과=verified·명단 제거=applied·실패는 사유를 들고 보존) — 상수 값만으로는 각 값이 언제 붙는지 알 수 없다. |
| `session_work_round_maintenance.go` — `workRoundRun` | 3 | Error 가 코드가 아니라 사람의 말로 담기는 이유(읽는 사람이 분기하지 않고 다음 행동을 정한다) — JSON 형태만으로는 독자의 성격이 드러나지 않는다. |
| `session_work_round_maintenance.go` — `workRoundRun.Dropped` | 2 | Dropped 가 무엇을 제거했는지 적는 이유(기록이 성공뿐 아니라 범위의 증거다) — 필드 이름만으로는 그 목적을 알 수 없다. |
| `session_work_round_maintenance.go` — `workRoundRun.Preserved` | 1 | Preserved 가 드롭 뒤에도 남아 있는 것을 확인한 대상이라는 사실 — 제거 목록과 보존 목록이 같은 종류의 증거가 아니다. |
| `session_work_round_maintenance.go` — `workRoundMaintenance` | 3 | 한 번에 한 런이라는 불변식이 프로세스 안에서는 뮤텍스로, 프로세스를 넘어서는 곳에서는 런 디렉터리의 배타 생성으로 지켜지는 이유(재시작 뒤에도 지켜져야 한다) — 둘 중 하나만으로는 불변식이 절반이다. |
| `session_work_round_maintenance.go` — `serve` | 3 | 복사와 삭제를 한 동사로 묶지 않는 이유(사본을 먼저 보게 하는 것이 요점이다) — 라우팅 표만으로는 그 설계 의도가 없다. |
| `session_work_round_maintenance.go` — `startBackup` | 4 | 런 디렉터리를 배타 생성하는 이유(두 운영자가 달려도 사본 하나와 거절 하나가 생긴다) — mkdir 실패 처리만으로는 그 의도가 드러나지 않는다. |
| `session_work_round_maintenance.go` — `startBackup` 안쪽 | 2 | 요청에서 분리해 백그라운드로 도는 이유(그것을 시작한 exec 는 30초 뒤 죽어도 복사는 죽지 않는다) — 코드의 `context.WithoutCancel` 만으로는 왜인지가 없다. |
| `session_work_round_maintenance.go` — `apply` | 3 | 지금 이 슬롯 상태로 증빙을 다시 대조하는 대조가 드롭을 하는 트랜잭션 안의 `workRoundDropRetired` 에 사는 이유(검사 뒤 삭제 사이에 아무것도 움직일 수 없다) — 호출 구조만으로는 그 보장이 드러나지 않는다. |
| `session_work_round_maintenance.go` — `apply` 안쪽 | 1 | 재시도한 apply 가 두 번째 삭제가 아니라 같은 답이라는 규칙 — 멱등 동작을 기대하지 않으면 재시도가 위험해 보인다. |
| `session_work_round_maintenance.go` — `workRoundDroppedIndexesOf` | 2 | 드롭 전에 읽어야 하는 이유(런 기록이 무엇을 가져갔는지 말해야 한다) — 삭제 후에 읽으면 그 목록이 없다. |
| `session_work_round_maintenance.go` — `loadRun` | 2 | id 를 이 파일이 쓰는 기록 모양으로 검사하는 이유(런 디렉터리 밖으로 경로를 걸어 나갈 수 없다) — 파일 읽기만 보면 방어 코드의 이유가 없다. |
| `session_work_round_maintenance.go` — `writeRun` | 2 | 기록을 원자적으로 교체하는 이유(운영자가 읽는 동안 반쪽 기록을 보지 않는다) — 임시 파일 뒤 rename 한 줄만으로는 그 보장이 드러나지 않는다. |
| `session_work_round_maintenance_test.go` — `maintenanceSlot` | 4 | 유지보수 경로가 MCP 가 사는 같은 루프백 핸들러의 접두사라는 사실(메서드를 직접 부른 시험은 운영자가 닿을 수 있음을 증명하지 않는다) — 시험이 진짜 경로를 타는지 보이지 않는다. |
| `session_work_round_maintenance_test.go` — `maintenanceCall` | 1 | 운영자가 Pod 안에서 exec 로 하는 것과 같은 호출이라는 사실(경로를 실제 형태로 만든다) — 헬퍼가 무엇을 흉내 내는지 알 수 없다. |
| `session_work_round_maintenance_test.go` — `awaitRun` | 2 | 나중에 다시 exec 해서 사이드카가 남긴 파일을 읽는 방식이라는 사실(30초 제한을 넘는 방법) — 폴링이 왜 이 모양인지 드러나지 않는다. |
| `session_work_round_maintenance_test.go` — `populateRetiredSlot` | 4 | 대표 라이브 슬롯과 같은 모양으로 슬롯을 채우는 이유(열린 턴과 닫힌 턴·부모 장부·예약과 허가·정착기 시대의 명단과 헤더) — 픽스처의 모양이 계약의 절반이다. |
| `session_work_round_maintenance_test.go` — 위 픽스처 안의 구역 주석 | 2 | 재시작이 다시 찾아야 하는 예약과 예전 이미지의 명단·헤더 — 픽스처의 각 조각이 무엇을 재현하는지 알 수 없다. |
| `session_work_round_maintenance_test.go` — `TestOperatorBackupVerifyApplyOnARepresentativeSlot` | 5 | 운영자 경로 전체(백업 시작·뒤에 돌아와 읽기·적용·명단과 전용 색인만 사라지고 헤더와 다른 표는 그대로·재시작) — 경로 하나가 끊기면 아무 단언도 그걸 잡지 않는다. |
| `session_work_round_maintenance_test.go` — 위 시험 안의 단계 주석 | 13 | 각 단계가 무엇을 보증하는 자리인지(즉시 답하는 시작·나중에 읽기·독립 복원·적용·제거된 것과 보존된 것·재시도·재시작 뒤에도 남는 것) — 단계 경계가 어긋나면 시험이 다른 것을 검사한다. |
| `session_work_round_maintenance_test.go` — `TestApplyStopsWhenTheEvidenceNoLongerMatches` | 3 | 증빙이 더 이상 맞지 않을 때 적용이 멈추는 이유(각 경우가 멈춤 사유이지 드롭을 넓히는 사유가 아니다)·멈춘 뒤에도 명단이 그대로라는 것 — 코드가 멈춘 뒤 무엇을 안 하는지 말하지 않는다. |
| `session_work_round_maintenance_test.go` — 위 시험 안의 케이스 주석 | 4 | 각 중단 사유가 무엇을 말하는지(예전 이미지가 명단을 다시 썼다·다른 이미지가 스키마를 맡았다·승인에 쓰인 사본이 사라졌다) — 각 case 가 무엇을 깨는지 알 수 없다. |
| `session_work_round_maintenance_test.go` — 위 시험 안의 단언 주석 | 2 | 거부 뒤에도 아무것도 지워지지 않았다는 것과 런이 그 이유를 남긴다는 것 — 운영자가 나중에 읽을 근거다. |
| `session_work_round_maintenance_test.go` — `TestMaintenanceRefusesWhatWouldBeUnsafe` | 3 | 유지보수 경로가 위험을 만드는 것(다른 슬롯의 런·검증되지 않은 런·알 수 없는 런·이미 사본이 있는 자리에 다시 복사)을 거절한다는 것 — 거절이 없으면 안전하지 않은 상태가 조용히 진행된다. |
| `session_work_round_maintenance_test.go` — 위 시험 안의 구역 주석 | 4 | 다른 슬롯의 런도 정상 형식이면 거절한다는 사실(워커 테넌트의 데이터베이스는 이 경로의 일이 아니다)·같은 런 디렉터리에 두 번째 사본이 덮어쓰지 않는다는 사실 — 둘 다 코드만으로는 안전해 보인다. |
| `session_work_round_maintenance_test.go` — `TestStartingAndServingNeverDropsTheRoster` | 3 | 데이터베이스를 열고 제공하는 동안 드롭에 닿지 않는다는 것(평범한 기동이나 배포가 무엇도 지우지 못하게 하는 시험)·명단이 매번 그대로 있다는 확인 — 드롭이 기동 경로에 묶여 있었다면 이 시험이 그걸 잡는다. |
| `session_work_round_maintenance_test.go` — 위 시험 안의 구역 주석 | 1 | 어떤 도구 목록에도 유지보수 경로가 노출되지 않는다는 사실(모델이 닿을 수 없어야 한다) — 도구 정의 표를 훑지 않으면 이 노출을 놓친다. |
| `scripts/check-prd-shape.py` — 모듈 docstring 머리 | 3 | PRD 가 보완 단락과 완료 조건·검증 목록이 덧붙으며 다시 늘어난다는 사실과, 모양을 강제하는 기준이 `docs/prd/README.md` 「이력」 절의 정리 현황 표에 오른 PRD 에만 있다는 규칙 — 어느 PRD 를 검사 대상으로 삼는지 코드만으로는 알 수 없다. |
| `scripts/check-prd-shape.py` — P1 | 2 | AC 안의 칸이 설명·달성 가치·구체화 대상 셋뿐이라는 계약과 번호 항목·다른 칸을 두지 않는다는 규칙 — 검사 코드의 P1 메시지만으로는 규칙의 경계가 오해된다. |
| `scripts/check-prd-shape.py` — P2 | 1 | 보완·개정 단락과 퇴역 자리표시가 없어야 한다는 사실(세 종류의 표시를 어디서 찾는지) — 마커 목록만으로는 무엇을 금지하는지 드러나지 않는다. |
| `scripts/check-prd-shape.py` — P3 | 1 | 아직 정하지 않은 것을 적지 않는다는 계약과 그 말투(「아직 정하지 않」·「미정」·TBD·「열린 질문」) — 정규식만으로는 왜 금지하는지 없다. |
| `scripts/check-prd-shape.py` — P4 | 1 | AC 하나의 길이 상한이 `MAX_AC_CHARS` 이고 상한은 줄어들 수만 있다는 사실 — 상한값만으로는 왜 한계가 있는지 없다. |
| `scripts/check-prd-shape.py` — P5 | 3 | 짝 테스트 문서의 「AC 별 완료 조건」 절에 번호 항목과 검증 방법이 있어야 하고 PRD 에 없는 AC 의 절은 없어야 한다는 계약 — 짝 문서 대조의 방향(무엇이 있어야 하고 무엇이 없어야 하는지)이 코드만으로는 불명확하다. |

## 행별 집계

| 원장 행(범위) | 등재 줄 | 제거 | 유지 |
|---|---|---|---|
| `data-plane/cmd/agent/session_work_round_retire.go` | 92 | 4 | 88 |
| `data-plane/cmd/agent/session_work_round_retire_test.go` | 59 | 0 | 59 |
| `data-plane/cmd/agent/session_work_round_maintenance.go` | 58 | 3 | 55 |
| `data-plane/cmd/agent/session_work_round_maintenance_test.go` | 51 | 0 | 51 |
| `scripts/check-prd-shape.py` (D 표면) | 11 | 0 | 11 |
| 합계 | 271 | 7 | 264 |

재작성 1줄(`session_work_round_maintenance.go` 의 `workRoundPhase*` 묶음 제목)은 제거 7줄과 따로 세었다 —
제거와 재작성이 같은 줄 수를 만들지 않기 때문이다.
