# 주석 필요성 판정 슬라이스 — 작업 취소·직접 진행 2파일 (2026-12-11)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **400줄 한도 안에서 390줄**을 가져왔다.
원장 **L 표 2개 행**(단일 파일 2행)이고, **제거 42줄 · 유지 348줄**이다.

가져온 범위(main `3988d02d` 기준):

- `data-plane/cmd/agent/session_work_cancel.go` (원장 200줄 → 177줄)
- `data-plane/cmd/agent/session_work_direct.go` (원장 190줄 → 171줄)

400줄 예산이 390줄이 된 것은 main 이 두 파일의 주석을 10줄 줄였기 때문이다(205+195=400 → 200+190=390).
예산 안이며, 남은 몫은 같은 모델의 다음 판정 슬라이스가 이어받는다.

두 파일은 같은 모델의 열린 슬라이스가 이미 집은 파일과 겹치지 않는다 — 열린 PR 128건의
변경 파일 목록과 교집합이 0이다.

## 걷은 것 — 42줄

모두 **선언 재진술**이었다 — 주석이 그 자리에서 말하는 바로 아래 선언(식별자 이름·타입·필드)이
이미 말하는 것을 다시 진술한 줄이다. 필요성 시험에서 사유를 댈 수 없는 줄이다.

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `session_work_cancel.go` `taskCancelBackfillResult` doc 1줄 | "taskCancelBackfillResult is what one run reports." | **선언 재진술** — 이름과 필드 이름이 말한다. 제거 |
| `session_work_cancel.go` `cancelledTask` doc 1줄 | "cancelledTask is one task the backfill wrote the status onto." | **선언 재진술** — 이름과 `FromStatus`·`Evidence` 필드가 말한다. 제거 |
| `session_work_cancel.go` `cancelRefusal` doc 1줄 | "cancelRefusal is one task the backfill deliberately did not touch, and why." | **선언 재진술** — 이름과 `Reason` 필드가 말한다. 제거 |
| `session_work_cancel.go` `cancelEvidence` doc 3줄 | 이 장의 진술이 무엇인지(말했는지·어느 필드가 말했는지·왜 안 하는지) | **선언 재진술** — `Field`·`Cancelled`·`Refusal` 필드가 말한다. 제거 |
| `session_work_cancel.go` `readCancelEvidence` doc 2줄 | "readCancelEvidence reads the parent's details JSON for an explicit, structured statement that this task was called off." | **선언 재진술** — 함수 이름과 시그니처가 말한다. 제거. 아래 문단(받아들이는 두 형태와 거절 기준)은 남겼다 |
| `session_work_cancel.go` `cleanCancelTitle` doc 2줄 | "cleanCancelTitle takes the management prefix off a title and reports whether it took anything." | **선언 재진술** — 함수 이름과 시그니처가 말한다. 제거. 아래 문단(앞 접두사를 모두 떼는 이유·접두사뿐인 제목을 그대로 두는 이유)은 남겼다 |
| `session_work_cancel.go` `cancelCandidate` doc 2줄 | "cancelCandidate is one task as the scan reads it, before anything is decided about it." | **선언 재진술** — 이름과 네 필드가 말한다. 제거 |
| `session_work_cancel.go` `backfillCancelledTasks` doc 첫 1줄 | "backfillCancelledTasks is the one-off itself." | **선언 재진술** — 이름이 말한다. 제거. 아래 문단(작업 이름도 버전도 없이 후보를 스스로 찾고 하나의 트랜잭션 위에서만 된다는 이유)은 남겼다 |
| `session_work_cancel.go` `readCancelCandidates` doc 첫 1줄 | "readCancelCandidates reads one id-keyset page of tasks and says whether more follow." | **선언 재진술** — 이름과 시그니처가 말한다. 제거. 아래 문장(페이지보다 한 줄 더 읽는 이유)은 남겼다 |
| `session_work_cancel.go` `cancelStatementOf` doc 첫 1줄 | "cancelStatementOf answers what one task's bookkeeping says." | **선언 재진술** — 이름이 말한다. 제거. 아래 문장(기록이 아예 없는 것은 말하지 않은 것)은 남겼다 |
| `session_work_cancel.go` `writeCancelledTask` doc 2줄 | "writeCancelledTask writes the status, and the title the task had before the prefix came off it." | **선언 재진술** — 이름과 시그니처가 말한다. 제거 |
| `session_work_cancel.go` `originalTitleOf` doc 2줄 | "originalTitleOf answers the title a task had before the backfill took the management prefix off it." | **선언 재진술** — 이름과 시그니처가 말한다. 제거. 아래 문단(보존되지만 닿을 수 없는 것은 잃은 것과 같다는 이유·`task_get` 이 답한다는 포인터)은 남겼다 |
| `session_work_cancel.go` doc 앞 빈 구분선 4줄 | doc 주석 첫 줄과 본문 사이에 있던 빈 `//` 줄 | **장식·구분선** — doc 주석의 첫 줄을 걷고 남은 빈 구분선. `gofmt` 정규화가 함께 지웠다. 제거 |
| `session_work_direct.go` `directStateHeld/Released` doc 첫 1줄 | "directStateHeld/Released are the two states a direct-hold row is in." | **선언 재진술** — 상수 이름이 말한다. 제거. 아래 문장(Held 만 유일 인덱스가 센다는 이유)은 남겼다 |
| `session_work_direct.go` `directMutates` doc 1줄 | "directMutates names the two direct calls that write. task_direct_get reads." | **선언 재진술** — 바로 아래가 이름 두 개를 나열한다. 제거 |
| `session_work_direct.go` `workDirect` doc 1줄 | "workDirect is one direct-hold row as a caller reads it." | **선언 재진술** — 이름과 필드가 말한다. 제거 |
| `session_work_direct.go` `directInflightTurn` doc 3줄 | 이 구조가 담는 것(턴·누가 잡았는지·재발급된 증명·디스패치 기록) | **선언 재진술** — 필드 이름이 말한다. 제거. 아래 문단(`ClaimToken` 이 상속이라는 이유)은 남겼다 |
| `session_work_direct.go` `heldDirect` doc 1줄 | "heldDirect reads the one direct hold in place, if there is one." | **선언 재진술** — 이름과 시그니처가 말한다. 제거 |
| `session_work_direct.go` `directHistory` doc 첫 1줄 | "directHistory is every generation a task has been held under, oldest first." | **선언 재진술** — 이름과 반환 순서가 말한다. 제거. 아래 문단(반환된 행이 남아야 세대 번호가 의미를 갖는다는 이유)은 남겼다 |
| `session_work_direct.go` `checkDirectWrite` doc 2줄 | "checkDirectWrite is the boundary itself, run inside the write's own transaction for every record write that names one task." | **선언 재진술** — 이름과 호출 자리를 말한다. 제거. 아래 문단(트랜잭션 안에서 판정하는 이유)는 남겼다 |
| `session_work_direct.go` `claimDirect` doc 2줄 | "claimDirect takes the writer role for one task and answers with what is already in flight on it." | **선언 재진술** — 이름과 시그니처가 말한다. 제거 |
| `session_work_direct.go` doc 앞 빈 구분선 2줄 | doc 주석 첫 줄과 본문 사이에 있던 빈 `//` 줄 | **장식·구분선** — doc 주석의 첫 줄을 걷고 남은 빈 구분선. `gofmt` 정규화가 함께 지웠다. 제거 |

| `session_work_direct.go` `directUnlockedWrites` doc 5줄 | "They are exactly the calls the direct path needs and nothing adjacent: … (turn_append, turn_patch), … (turn_dispatch), … (task_put), and keep the cursors and approval scope beside it (task_book_put). Collecting the worker's result needs no new call at all —" | **코드와 모순** — main 이 이 목록을 11개 호출로 늘렸는데 주석은 옛 5개만 열거한다. `turn_collect` 가 목록에 들어와 "결과 수집에 새 호출이 필요 없다"는 주장도 코드와 어긋난다. 열거는 코드(리스트 리터럴)가 이미 말하는 것이라 지우고, 이유를 담은 마지막 문장만 남겼다. |

**포인터와 구분선은 남겼다.** 남은 쪽의 빈 `//` 구분선과 다른 파일·다른 심볼을 가리키는
포인터(경로·심볼 이름)는 지우지 않았다 — 지시자가 가리키는 곳을 잃으면 안 되고, 구분선은 주제 단위를
갈라 놓는 구조이기 때문이다.

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

### `data-plane/cmd/agent/session_work_cancel.go`

- **패키지 doc — 취소가 하지 않는 것** — 취소는 턴과 기록을 그대로 둔다. 아무도 답하지 않은 요청이 실제로 일어난 일이고, 여기서 닫으면 누구도 주지 않은 끝을 쓰게 된다.
- **패키지 doc — 백필이 고치는 대상** — `completed` 에 멈춘 행만 쓴다. 살아 있는 작업의 취소 기록은 「요청된 취소」일 뿐 「적용된 취소」가 아니며, 그 판단은 한 번성 도구가 아니라 사람이 해야 한다.
- **패키지 doc — 제목의 `[취소]` 접두사** — 접두사는 관리 장식이라 떼어내고, 떼기 전 제목은 한 번만 남긴다. 한 번성 정리로는 되돌릴 원본이 없다.
- **`taskCancelBackfillTool` doc** — 스크립트가 아니라 워크 도구인 이유. 다른 모든 쓰기와 같은 스키마 게이트·하나의 트랜잭션·재실행 가능한 접수 번호 아래에서 돌아야 한다.
- **`workCancelTitlePrefix` doc** — 접두사는 제목의 맨 앞에서만 매칭한다. 제목 어딘가에 적힌 「[취소]」는 사람의 말이지 표식이 아니다.
- **결과 구조체 필드 doc** — `dry_run` 은 실행 전에 검토하는 수단이고, `scanned` 는 「할 일이 없었다」와 「볼 것이 없었다」를 가르는 값이며, `refused` 는 보지 않고 넘긴 일을 밝히는 항이며, `next_cursor` 는 스냅샷이 아니니 재실행이 재읽지 않는다.
- **`cancelledTask` 필드 doc** — 쓰기가 원래 상태를 지우므로 `FromStatus` 와 `OriginalTitle` 이 그 사실의 유일한 잔여물이다.
- **`cancelEvidence` 필드 doc** — 말하지 않음과 「거짓」은 다른 답이고, 두 필드가 다르면 어느 쪽을 고를지 대신 알려 준다.
- **`readCancelEvidence` doc 본문** — 부모가 모호하지 않게 쓸 수 있는 형태는 둘뿐이다. 내용을 해석하기 시작하면 다시 산문을 읽는 것이 된다.
- **`cleanCancelTitle` doc 본문** — 앞 접두사를 모두 떼는 이유와, 접두사뿐인 제목을 빈 문자열로 두지 않는 이유.
- **`titleCarriesCancelPrefix` doc** — 「정리할 것이 없었다」와 「정리하면 아무것도 남지 않는다」를 가르는 질문이다.
- **`backfillCancelledTasks` 본문 doc** — 이름도 버전도 없이 후보를 스스로 찾는다. 호출자의 하나의 트랜잭션 위에서만 되어 전부 반영되거나 전혀 반영되지 않는다.
- **`backfillCancelledTasks` 본문 doc** — 페이지를 다 읽고 나서 쓴다. 읽는 중 같은 테이블에 쓰면 같은 커넥션에서 읽기와 쓰기가 겹친다.
- **`backfillCancelledTasks` 본문 doc** — 살아 있는 상태는 거절한다. 사람이 진행 중인 작업을 취소로 부르는 것이 백필이 하면 안 되는 일이다.
- **`backfillCancelledTasks` 본문 doc** — 거절 사유에는 화면에 보이는 상태를 적는다. 손으로 정리할 사람이 보게 될 단어를 적어야 한다.
- **`backfillCancelledTasks` 본문 doc** — 완료로 세는 수는 파생하지 않는다. 판정 폭이 좁았는지 읽는 사람이 `cancelled` 의 길이와 비교하기 위한 기준이다.
- **`readCancelCandidates` doc** — 페이지보다 한 줄 더 읽는다. 가득 찬 페이지가 빈 커서로 이어지지 않게.
- **`cancelStatementOf` doc** — 기록이 아예 없는 것은 말하지 않은 것이며, 대부분의 작업은 취소된 적 없다.
- **`writeCancelledTask` 본문 doc** — 원본 제목을 먼저 기록하고 첫 기록이 이긴다. 두 번째 실행이 이미 정리된 제목을 원본으로 남기면 안 된다.
- **`writeCancelledTask` 본문 doc** — 상태가 바뀌면 버전도 움직이고 `WHERE` 절에 상태까지 넣는다. 읽은 뒤 멈춘 사이에 바뀐 행을 취소로 확정하지 않기 위해.
- **`writeCancelledTask` 본문 doc** — 갱신이 0행이면 «뒤집힌 행»이지 «백필된 작업»이 아니다.
- **`originalTitleOf` doc** — 보존되지만 닿을 수 없는 것은 잃은 것과 같으니 `task_get` 이 답한다.

### `data-plane/cmd/agent/session_work_direct.go`

- **패키지 doc — AC-N11 의 레인 분할이 맞지 않는 한 경우** — 사람이 이름으로 지목한 한 작업에서는 매 홉마다 아무도 원하지 않았던 상태(「수락됨, 결과 불명»)가 쌓였다. 경계를 느슨하게 하지 않고 옮긴다.
- **패키지 doc — 세 도구** — `task_direct_claim` 이 작성자 역할을 잡고 진행 중인 일을 물려주고, `task_direct_release` 가 되돌려주며, `task_direct_get` 이 지금 누구의 것인지 말한다.
- **패키지 doc — 네 성질** — 단일 작성자·단일 보유(부분 유일 인덱스가 데이터베이스 제약이다)·재시작이 아니라 상속·반환이 기록으로 남는다는 것. 각각 설명이 아니라 강제된다.
- **패키지 doc — DDL 과 롤백** — DDL 은 추가적이라 스키마 버전 상향이 없다. 롤백이 직접 진행 경로를 잃어도 기록을 잃지 않는다.
- **패키지 doc — 반환된 행** — 직접 보유는 한 작업에 일어난 일이고, 세대 번호가 의미를 가지려면 그 행이 남아 있어야 한다.
- **`directStateHeld/Released` doc** — `Held` 만 유일 인덱스가 세므로 두 번째 보유가 생기지 않는다.
- **`directBasisMax` · `directNoteMax` doc** — 사람의 말을 담는 길이 상한이다. 같은 이유로 같은 상한이 붙는다.
- **`directUnlockedWrites` doc** — 직접 보유가 풀어 주는 것은 레코드를 쓰는 호출이다. 이 목록의 이름만으로는 어느 레인이 그 레코드를 쓰는지 알 수 없다 — 직접 보유는 그 쓰기를 모니터 레인에서 부모 레인으로 옮긴다.
- **`directUnlockedWrites` doc — 되읽기 경로** — 되읽기 경로(`session_work_remote_receipt.go`)가 호출한 레인의 턴을 읽으므로, 부모가 워커에게 넘긴 것을 부모 레인이 증명할 수 있다.
- **`registersWorkTask` doc** — `expected_version` 0 은 저장된 작업을 맞힐 수 없다(`putWorkTask` 가 저장된 버전과 대조한다) — 그래서 직접 보유 없이 부모 레인이 이 호출을 해도 모니터가 이미 움직이는 작업을 바꿀 수 없다.
- **`ClaimToken` doc** — 재발급이 상속이다. 모니터의 토큰은 부모의 토큰이 나오는 즉시 멈추고 `started_at` 은 재작성되지 않는다 — 이미 시작된 배정을 「방금 시작」처럼 보게 하지 않기 위해.
- **`directToolDefinitions` 본문 doc** — 모니터에게는 읽기만 노출한다. 모니터를 고를 사람이 없고, 답이 「다른 레인이 없다」뿐인 호출은 보여 주지 않는다.
- **`directToolDefinitions` 본문 doc** — 빈 required 목록도 장식이 아니다. 모든 정의의 스키마는 required 하나를 읽으므로 아무것도 요구하지 않는 호출도 그렇게 말해야 한다.
- **`checkDirectWrite` doc 본문** — 판정은 쓰기 자신의 트랜잭션 안에서 한다. 밖에서 읽은 결정은 쓰기가 내리기 전에 낡아 있을 수 있다.
- **`workNamedTask` doc 본문** — 직접 보유는 한 작업에 대한 권한이다. 이름을 없는 호출은 그 대상이 될 수 없다.
- **`runDirectTool` doc** — 레인 검사가 이름으로 모니터와 단일 레인 매니저를 이미 거절했다.
- **`task_direct_get` 본문 doc** — 「보유 중인 것이 없다」를 찾지 않음으로 답하지 않는다. 아무것도 없는 것이 이 슬롯의 정상 상태다.
- **`claimDirect` 본문 doc** — 같은 선택의 재주장은 같은 선택이고, 다른 선택이 이미 잡힌 작업은 조용히 이름을 바꾸지 않고 거절한다 — 세대와 반환 기록이 무엇이 무엇을 했는지 말하기 때문이다.
- **`claimDirect` 본문 doc** — 다른 incarnation 에서의 재주장은 재시작이다. 그때는 세대가 아니라 이름과 버전이 움직이고, 사람이 한 번 고른 선택이 두 번째 선택이 되지는 않는다.
- **`claimDirect` 본문 doc** — 다음 세대의 행은 단순 `INSERT` 다. 유일 부분 인덱스가 두 번째 직접 보유를 막는다 — 읽기가 경합해도 제약이 보증이다.
- **`inheritDirectTurns` doc** — `started_at` 은 손대지 않는다. 이미 시작된 배정을 「방금 시작」처럼 보이게 하지 않기 위해.
- **`openDirectTurns` doc** — claim 과 release 가 함께 쓰는 읽기다. 둘의 차이는 토큰이 따라오느냐뿐이라 release 는 열려 있는 턴만 알려 줄 수 있다.
- **`directAnswer` doc** — 답은 보관·계기·진행 중인 일을 함께 준다 — 부모가 첫 쓰기에 쓸 카운터가 필요해서.
- **`releaseDirect` 본문 doc** — 열려 있는 턴은 그대로 함께 돌아간다. 넘기는 메모가 정확히 그것으로 이루어져 있다.
- **`directRefusesHandover` doc** — 이름을 없는 넘김은 대조할 대상이 없다. 이 코드는 없는 대상에 대한 추측을 하지 않는다.

## 원장 반영

- 이 슬라이스의 **2개 행**의 판정 칸을 `완료` 로 올렸다. 줄 수와 지문은 제거 후의 실측값이다 — `session_work_cancel.go` 177줄 `dd067061ae63` · `session_work_direct.go` 171줄 `d23b9b47f64b`.
- main 이 두 파일에 새로 넣은 `registersWorkTask` doc 4줄은 필요 사유가 있으므로 유지했고, 그 사유를 위 유지 목록에 적었다.
- main 이 `directUnlockedWrites` 목록을 늘리면서 남긴 낡은 doc 5줄은 코드와 모순되어 걷었다.
- 두 행 모두 이 패스에서 주석을 제거해 **줄 수와 지문이 함께 바뀌어 R2 갱신 대상**이었다 — 같은 PR 안에서
  등재 값도 현재 값으로 고쳤다.
- 주석이 0줄이 된 파일은 없다 — **행을 삭제하지 않았다.**
- 두 파일은 **E 표면**에도 올라가 있지 않아(줄 끝·줄 중간 주석 없음) E 표는 건드리지 않았다.

## 코드 동작은 변하지 않는다

제거한 주석은 전부 주석이었다. 제거 뒤 `gofmt` 정규화가 doc 주석의 빈 구분선만 함께 지웠다.
빌드·테스트 결과는 이 패스의 변경 전과 동일하다.

## 증분 재판정 (2026-12-29 · current main 위 재측정)

같은 범위(원장 L 표 2행)에 대한 증분 재판정이다 — 앞 절의 제거 목록과 유지 목록은 그대로 유효하고,
여기서는 **재측정 결과와 그때와 달라진 사실만** 적는다.

- **두 파일의 주석 내용은 2026-12-11 판정 이후 바뀌지 않았다.** main 이 두 파일을 건드린 것은 코드 한 줄뿐이고
  주석은 그대로다(원장 등재 지문이 `61953281929b` · `1e3f6f7daebf` 로 동일). 그래서 **제거 42줄과 유지 목록의
  사유 한 문장도 그대로** 유효하다 — 필요성 시험을 다시 돌릴 대상이 새로 생기지 않았다.
- **제거 후 실측값은 이전과 같다** — `session_work_cancel.go` 177줄 `dd067061ae63` ·
  `session_work_direct.go` 171줄 `d23b9b47f64b`. 원장 2행의 등재값도 이 값이다.
- **앞 절의 「열린 PR 128건의 변경 파일 목록과 교집합이 0」은 2026-12-11 시점의 사실이다.** 지금은
  `session_work_direct.go` 를 건드리는 열린 PR 이 2건 있다 — PR #582(데이터 모델 슬라이스)와 PR #593(기능 PR)이고,
  둘 다 **코드**를 바꾸며 주석은 건드리지 않는다. PR #582 의 head 원장은 이 파일의 행을 175줄 `db248c47e90f` 로
  바꿔 두었으므로, 그 PR 이 먼저 머지되면 이 슬라이스의 원장 2행 등재값은 그 값에 맞춰 다시 재측정해야 한다.
- **이 패스의 PR 은 사람 수동 승인을 받는다** — 두 파일은 `docs/review-policy.md` MA4 표면
  (`data-plane/cmd/agent/session_work*.go`)이다. 판정기는 status 를 붙이지 않고, 저장소 소유자가 head 커밋에
  `review/manual-approval` status 를 붙여야 머지할 수 있다.
