# 2026-12-12 세션 작업 실행 표면 — 주석 필요성 판정

- 판정일: 2026-12-12
- 범위: `data-plane/cmd/agent/session_work_*` 실행 표면 8개 파일 — 원장 L 표 8행.
- 판정량: **400줄 판정 — 제거 16 · 유지 384.**
- 기준: `docs/comment-policy/README.md` 「판정 기준」 — 필요성 시험(「이 주석을 지우면, 이 코드를 고치러 온 사람이
  틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」).

## 걷은 것 — 16줄

| 파일 | 걷은 주석 | 이미 말하는 곳(좌표) |
| --- | --- | --- |
| `session_work_cas_test.go` | `turnCursor` 보조 함수의 doc 2줄 — 「부모가 턴을 쓰기 위해 들고 있어야 하는 것」 | `turnCursor` 함수의 이름과 반환값 두 개(`task.version` · `turn_version`) |
| `session_work_review_surface_test.go` | `TestTheReviewSurfaceDoesNotPromiseADirectExitFromReview` 앞의 3줄 | 같은 파일 머리말 「What this file is for」 절 |
| `session_work_terminal_evidence_test.go` | `TestACompletionReadsTheDecisionRatherThanTheWords` 앞의 2줄 | 같은 파일 머리말 「Echoing the request was not reading the decision」 절 |
| `session_work_terminal_evidence_test.go` | `TestACompletionFollowsTheAcceptanceTheyPicked` 앞의 2줄 | 테스트 이름 자체 |
| `session_work_terminal_evidence_test.go` | `TestAClaimNeedsTheWorkToHaveGoneOut` 앞의 2줄 | 테스트 이름 자체 |
| `session_work_test.go` | 「An unassigned task is null, not an empty string.」 | `TestWorkTaskCRUDVersionAndRetire` 의 `unassigned` 단언 |
| `session_work_test.go` | 「A stale version loses.」 | `TestWorkTaskCRUDVersionAndRetire` 의 `wantWorkCode(..., "conflict")` 단언 |
| `session_work_test.go` | 「An ended turn has left the queue.」 | `TestWorkTurnLifecycleAndOpenQueue` 의 열린 큐 단언 |
| `session_work_test.go` | 「A turn id that belongs to another task is not on this one.」 | `TestWorkTurnIDsAreGlobalAndOrdered` 의 `wantWorkCode(..., "not_found")` 단언 |
| `session_work_test.go` | 「A patch has to say what it changes.」 | `TestWorkArgumentValidation` 의 빈 턴 `invalid_argument` 단언 |

모두 **선언 재진술** — 남은 코드·단언·테스트 이름·같은 파일의 머리말이 이미 같은 내용을 말한다.

## 유지 목록 — 384줄

남긴 주석마다(같은 사유를 공유하는 묶음마다) 필요 사유 한 문장.

### `data-plane/cmd/agent/session_work_cas_test.go` — 82줄

- 「The exclusion the contract claims: two parents that both r…」 — 배타성 가드가 없었을 때 어떤 손실이 있었는지 — 가드 이전의 실패 양상을 지금의 코드만으로는 복원할 수 없다.
- 「Both parents read the task and see the same version」 — 두 부모가 **무엇을** 읽는지 — 단언의 전제가 코드에 없어 이 재현이 무엇을 시험하는지 알 수 없다.
- 「Parent one appends the turn that follows」 — 두 주체 중 누가 무엇을 하는지 — 둘의 결과가 배타성으로 읽히려면 주체가 이름되어야 한다.
- 「Parent two holds the same numbers it read before parent on…」 — 두 번째 주체가 **옛 숫자**를 들고 있을 때만 배타성이 성립한다 — 그 상태는 코드에 없다.
- 「The same exclusion for the parent's bookkeeping: two paren…」 — 승인 범위 교체에도 같은 배타 규칙이 걸리는 이유 — 승인 범위는 별도 표면이라 같은 규칙을 적용한다는 사실이 코드에 없다.
- 「Re-reading does not buy a second claim. A parent that read…」 — 카운터만으로는 재읽기가 두 번째 점유를 얻는다는 것 — 가드가 카운터가 아니라 소유권으로 판단하는 이유.
- 「Parent one takes it」 — 두 주체 중 누가 무엇을 하는지 — 결과가 배타성으로 읽히려면 주체가 이름되어야 한다.
- 「Parent two re-reads, so its counter is current, and still…」 — 재읽어도 거절되는 것이 이 가드의 핵심 — 코드만 보면 현재 카운터가 허용하는 것처럼 보인다.
- 「Handing it back is explicit, and then it can be taken agai…」 — 소유권을 명시적으로 반환해야 재점유가 된다 — 반환이 어떻게 해제되는지.
- 「Dispatch is for a turn somebody holds and has not finished…」 — 디스패치가 누구의 권한인지 — 소유 토큰과 재실행 여부가 코드에 없다.
- 「Nobody holds it yet, so there is nobody to act for it. A w…」 — 형식만 맞는 토큰으로는 충분하지 않다 — 거절 조건이 토큰 형식이 아니라 소유자 존재 여부다.
- 「The same request_id replays the committed answer. It must…」 — 재전송이 두 번째 권한이 아닌 이유 — 멱등 재시도 경로가 코드만으로는 위험해 보인다.
- 「A stale counter is refused even for the same key, so a ret…」 — 카운터가 낡았다는 사실만으로 재시도가 막힌다 — 오프라인 재시도에서 지킬 제약.
- 「A different operation key needs evidence the first never l…」 — 다른 키에는 별도 근거가 필요한 이유 — 근거 없이는 두 번째 발송이 생긴다.
- 「Finish the turn; dispatching for finished work is refused」 — 어떤 상태의 턴이 디스패치 대상인지 — 상태 전이표에 없는 제약.
- 「And a finished turn is not rewritten」 — 종료된 턴은 다시 쓰이지 않는다 — 이후 쓰기 경로에서 무엇이 막히는지.
- 「The point of separate lanes: a cursor advance and a turn w…」 — 커서와 턴 쓰기를 다른 레인에 둔 이유 — 화면이 들고 있는 선택지가 언제 무효가 되는지.
- 「A bookkeeping write (a cursor advance) and a patch to the…」 — 두 쓰기가 어느 레인에 닿는지 — 분기 이름만으로는 알 수 없다.
- 「The task's version has not moved, and the pick a screen is…」 — 버전이 안 움직였는데도 선택지가 유효하다 — 버전과 선택지 유효성이 서로 다른 축이다.
- 「The submission is what makes the old screen old: the choic…」 — 오래된 화면이 되는 지점이 제출이다 — 제출 전후가 다른 계약.
- 「storeWorkRequest is the one write a reader outside the ses…」 — 세션 밖 읽기자의 유일한 쓰기 — 이 계약의 정본 심볼이 어디인지.
- 「Roll the transaction back but report the refusal itself, n…」 — 거절과 커밋 실패를 구분해 돌려주는 이유 — 둘을 섞으면 거절이 서버 오류로 보인다.
- 「The counters are required, not optional. A writer that doe…」 — 카운터를 안 적으면 거절하는 이유 — 기본값으로 허용하면 배타성이 깨진다.
- 「workCall fills a missing counter for the tests that are ab…」 — 보조 함수가 카운터를 채우는 이유 — 필드 부재를 일부러 시험하는 경로가 따로 있다.
- 「takeTurn claims a turn and returns its id and the claim to…」 — 디스패치가 토큰을 필요로 하는 이유 — 토큰 없이는 소유자가 증명되지 않는다.
- 「The ownership the handover claims has to be enforced, not…」 — 소유권 주장이 검증되어야 한다는 이유와 이 가드 이전의 측정 — 왜 이 검사가 있는지.
- 「A second caller with current counters but no token is refu…」 — 현재 카운터만으로는 통과하는 것처럼 보이는 두 번째 주체가 거절된다 — 이 가드의 핵심 반례.
- 「Nothing was recorded for it」 — 거절이 기록을 남기지 않는다 — 부수 효과까지 고정하는 단언.
- 「The holder succeeds」 — 정상 경로가 남아 있다 — 거절만 남으면 가드가 과잉이라는 반례.
- 「Handing the turn back destroys the token, so the old holde…」 — 반환이 토큰을 무효화한다 — 반환 뒤 재사용을 막는 규칙.
- 「Re-taking it mints a different token, and the stale one st…」 — 재점유가 새 토큰을 만든다 — 오래된 토큰이 계속 거절되는 계약.
- 「What a recorded operation key is allowed to become. The ke…」 — 작업 키가 무엇으로 변할 수 있는지에 대한 규칙 — 멱등 키의 의미가 코드에 없다.
- 「intended -> dispatched is the forward step and is allowed」 — 허용되는 전이 방향 — 그 외 방향이 왜 막히는지.
- 「Re-recording the same key and target under a new request_i…」 — 같은 키를 새 요청 번호로 다시 기록해도 되는 이유 — 플랫폼은 외부 호출을 정확히 한 번 만들 수 없다.
- 「dispatched -> intended is refused: it would erase that som…」 — 역전이가 막히는 이유 — 무엇이 사라졌는지 복원되지 않는다.
- 「The same key cannot be pointed at a different target」 — 키가 대상을 바꿀 수 없는 이유 — 대상 변경은 멱등성을 깬다.
- 「And what was recorded is unchanged by the refusals」 — 거절이 기록을 바꾸지 않는다 — 부수 효과까지 고정하는 단언.
- 「A different key still needs evidence the first never lande…」 — 다른 키에도 같은 근거 규칙이 적용된다 — 근거 없이는 발송이 두 번 된다.

### `data-plane/cmd/agent/session_work_http.go` — 88줄

- 「The work records outside the session: one page of this slo…」 — 이 파일이 담는 표면의 전체 — 세션 밖에서 보이는 작업 레코드가 무엇인지, 무엇이 사라졌는지.
- 「managerWorkDBWorkTasksPath and managerWorkDBWorkTurnsPath…」 — 두 뷰의 경로가 사이드카에서 어디인지와 어느 파일과 맞춰야 하는지 — 어긋나면 조용히 다른 슬롯을 본다.
- 「managerWorkDBWorkRequestsPath is where a request from outs…」 — 요청이 어디에 저장되는지 — 이것이 이 경로의 유일한 쓰기라는 사실.
- 「workRequestBody is what the control plane sends. The autho…」 — 저자가 호출자 자신의 경계에서 온다는 것 — 앱이 저자를 지목할 수 없다는 보안 계약.
- 「ChoiceTurnID, when given, is the turn whose offered choice…」 — `ChoiceTurnID` 가 무엇을 가리키는지와 오래된 턴의 선택지가 왜 거절되는지.
- 「serveWorkRequests stores one person's request as the next…」 — 요청이 대화의 턴이 아니라 작업의 턴이라는 것 — 두 대화를 섞으면 되돌릴 수 없는 말이 된다.
- 「A SQLite message can name the database file; the reader ou…」 — SQLite 오류가 파일 이름을 뱉어도 밖에서는 분류만 나간다 — 경로가 외부로 새지 않는 이유.
- 「A replay of a request already stored answers 200 with the…」 — 재전송은 200·최초 저장은 201 — 호출자가 무엇을 보고 사람에게 말해야 하는지.
- 「Only present when there was a monitor lane to tell. Absent…」 — 인계 대상이 없을 때 필드가 비는 것 — 읽는 사람이 실패로 보여서는 안 된다.
- 「storeWorkRequest validates the request and appends it in o…」 — 요청의 검증과 턴 추가가 한 트랜잭션인 이유 — 둘이 따로 남으면 어디까지 갔는지 알 수 없다.
- 「Asked before the store, because storing is allowed to move…」 — 판단 대기 여부를 저장 **전에** 묻는 이유 — 저장이 그 상태 자체를 움직일 수 있다.
- 「The intent to tell the monitor lane is written in the same」 — 알림 의도를 턴과 같은 트랜잭션에 쓰는 이유 — 크래시 사이에 아무도 모르게 남는 요청이 생기지 않게.
- 「serveWorkTasks answers one keyset page of work tasks, reus…」 — 두 뷰가 한 구현을 공유하는 이유 — 세션 밖 읽기와 세션 안 `db` MCP가 다른 작업을 볼 수 없다.
- 「serveWorkTurns answers one keyset page of one task's turns…」 — `open=true` 가 무엇을 좁히는지 — 화면이 「누군가를 기다리는 중」을 물을 때의 답.
- 「Naming both bounds is refused rather than resolved: the tw…」 — 양쪽 경계를 함께 주면 거절하는 이유 — 어느 쪽을 뜻했는지 추측하면 다른 쪽의 페이지를 준다.
- 「workViewPreamble is the method and origin check both views…」 — 선행 검사가 이 배포에서 무엇을 막는가 — 루프백 바인드가 미래에 넓어지면 슬롯의 기록이 패킷 네트워크에 보인다.
- 「writeWorkView is the one answer path for both views, so a…」 — 두 뷰가 한 응답 경로를 공유하는 이유 — 오류 분류가 뷰마다 달라지면 호출자가 무엇이 오류인지 모른다.
- 「A SQLite message can name the database file; the reader ou…」 — SQLite 오류가 파일 이름을 뱉어도 밖에서는 분류만 나간다 — 경로가 외부로 새지 않는 이유.

### `data-plane/cmd/agent/session_work_open_decision.go` — 13줄

- 「A lifecycle-only book can identify an offer only on its la…」 — 오퍼는 최신 턴에서만 식별된다 — lifecycle 기록만으로는 오퍼와 결정이 서로 다른 사실이라 구분이 안 된다.
- 「A blocked row can still be active technical work. Match th…」 — 막힌 행이 아직 기술적 작업 중일 수 있다 — 기다림 판정의 자격 조건이 코드에 없다.
- 「Unicode White_Space, the set strings.TrimSpace uses in rea…」 — 공백 집합이 `strings.TrimSpace` 과 같다는 사실 — 경계 문자를 다르게 세면 기다림 판정이 조용히 달라진다.
- 「History stays ordered by physical turn id. On a review car…」 — 이력이 물리적 턴 id 순이라는 것 — 화면이 제출하는 `latest_turn.id` 와 제출 트랜잭션이 같은 오퍼를 골라야 한다.
- 「Without an identifiable offer the user can still submit th…」 — 오퍼가 없더라도 사람은자신의 문장을 제출할 수 있다 — 제출 경로가 막히면 대화가 닫힌다.

### `data-plane/cmd/agent/session_work_open_decision_test.go` — 6줄

- 「The review calls are the ones a selection never moves — a」 — 검토 호출은 선택지가 옮기지 않는다는 것 — 사람의 판단은 모니터가 기록한다(AC-N15).
- 「Recreate the pre-upgrade schema for a historical write. Th…」 — 이 테스트가 이전 스키마를 다시 만드는 이유 — 다음 실제 연산이 슬롯을 올그레이드한 뒤에야 결정을 낼 수 있다.

### `data-plane/cmd/agent/session_work_terminal_evidence_test.go` — 48줄

- 「What a terminal status has to stand on, and what it may no…」 — 종료 상태가 무엇에 서야 하는가 — 「증거처럼 보이지만 증명이 아니었던」 두 사례의 배경.
- 「Built here rather than through the shared helper, because…」 — 이 픽스처를 공용 헬퍼 대신 여기서 만드는 이유 — 이 파일이 시험하는 것은 증거의 모양이다.
- 「The turn the question goes on, and the answer the session…」 — 질문이 올라간 턴과 그 전에 세션이 답한 것 — 단언의 입력.
- 「claimAndDispatch walks the real assignment: the instructio…」 — 실제 배정 경로를 걸어 만드는 이유 — 저작자가 혼자 만들 수 없는 기록만이 증거가 된다.
- 「Picked, not typed: they took the choice the monitor offere…」 — 「선택한 것」과 「적은 것」의 차이 — 거절은 모니터를 통해 선택된 것이므로 텍스트로는 구분되지 않는다.
- 「Nothing moved: not the status, not the version, not the tu…」 — 아무것도 움직이지 않았다는 확인 — 거절이 상태·버전·턴을 건드리지 않아야 한다.
- 「The request turn has to be closed first — a completion ove…」 — 요청 턴이 먼저 닫혀야 한다 — 답하지 않은 요청 위의 완료는 아무도 하지 않은 일을 주장한다.
- 「TestFreeTextIsReceivedButIsNotADecision pins the third cas…」 — 자유 텍스트는 수락 선택과 바이트 단위로 같아도 결정을 정하지 않는다 — 요청과 선택은 다른 사실이다.
- 「An intention, not a dispatch: the row exists and its state…」 — 의도는 행일 뿐 발송이 아니다 — 상태가 「아직 나가지 않았다」를 말할 때에만 거절한다.
- 「The same turn, actually dispatched, is a claim」 — 같은 턴이 실제로 디스패치되었다면 claim이다 — 두 상태의 차이.
- 「latestRequestTurn reads the id of the person's newest subm…」 — 최신 요청 턴을 서버와 같은 방식으로 찾는 이유 — 모양으로 추측하면 다른 턴을 고른다.

### `data-plane/cmd/agent/session_work_test.go` — 73줄

- 「The work tools are exercised through tools/call arguments…」 — Go 구조체가 아니라 `tools/call` 인자로 시험하는 이유 — 어떤 필드를 명시했는지가 계약의 일부라 JSON 경로만 그걸 담는다.
- 「A dispatch also needs the token that holds the turn. Tests…」 — 디스패치에 턴을 잡는 토큰도 필요하고, 소유권 계약은 다른 파일이 고정한다 — 두 시험의 역할을 나눈 이유.
- 「A turn write holds both counters. A test about something e…」 — 턴 쓰기가 두 카운터를 모두 들고 가는 이유 — 명시된 카운터가 시험 대상이 아닐 때만 채워 넣는다.
- 「newWorkTask puts a task into the state a fixture asks for…」 — `newWorkTask` 가 **실제 경로로** 원하는 상태까지 걷는 이유 — 지금은 `planned` 로만 생성되고 이후 이동마다 증거가 필요하다.
- 「dispatchFixtureTurn records the assignment on this exact t…」 — 이 턴에 배정을 기록하는 이유 — 모델 러너만 스텁이고 나머지는 실제 경로다.
- 「A separate loopback sidecar serves the worker handover on…」 — 워커 인계에 별도의 루프백 사이드카가 필요한 이유 — 시험 대상인 릴레이는 자기 모니터 설정을 유지한다.
- 「putWorkTaskStatus moves one task with the ordinary writer,…」 — 슬롯이 가진 버전을 그대로 쓰는 이유 — 시험이 센 숫자를 쓰면 버전 대조가 헛돌게 된다.
- 「walkWorkTaskTo drives a freshly created task to `want` thr…」 — `walkWorkTaskTo` 가 허용된 사건만으로 목표 상태까지 걷는 이유 — 표가 허락하지 않은 경로는 시험하지 않는다.
- 「Every path out of `planned` that is not the receipt starts…」 — `planned` 밖으로 나가는 경로는 전부 누군가의 점유로 시작한다 — `takeWorkTurn` 이 그 자리다.
- 「A completion needs what the work produced and the turn it…」 — 완료에는 산출물과 닫힌 턴이 모두 필요하다 — 픽스처가 모니터처럼 순서대로 쓴다.
- 「`review` is reached by asking somebody something, which is」 — `review` 에는 누군가에게 물어서 도달한다 — 상태 값만으로는 그 이벤트가 아니다.
- 「A create is replayed, not repeated」 — 생성이 반복이 아니라 재생이라는 것 — 같은 `request_id` 는 버전도 올리지 않는다.
- 「The same request id with different arguments is a mistake,…」 — 같은 요청 번호에 다른 인자가 오면 그것은 실수지 두 번째 쓰기가 아니다 — 두 경우는 다른 답을 준다.
- 「A retired id is not revivable: a person removed that task」 — 폐기된 id 는 되살릴 수 없다 — 사람이 그 작업을 지웠다.
- 「One page at a time, cursor by id」 — 한 번에 한 페이지만, 커서는 id 기준이다 — 페이징 규칙이 정본에 없다.
- 「A turn is written as it happens: the request arrives, the…」 — 턴이 일어나는 순서대로 기록된다 — 각 단계가 자기 필드만 건드린다.
- 「Dispatch is recorded beside the turn, before the outside a…」 — 디스패치는 턴 옆에, 외부 동작 **이전**에 기록된다 — 순서가 바뀌면 둘이 어긋난다.
- 「A different key on a turn that already recorded one is ref…」 — 이미 키가 기록된 턴에 다른 키는 거절된다 — 첫 키가 이 DB 밖에서 성공했을 수 있다.
- 「started_at is not written again: the turn was taken above,…」 — `started_at` 은 다시 쓰지 않는다 — 그 턴은 위에서 잡혔고, 남의 턴을 잡는 것은 거절된다.
- 「Filling the answer in leaves the instruction given on the…」 — 답을 채워도 같은 턴에 건네진 지시문은 남는다 — 필드 단위 갱신의 경계.
- 「An explicit null clears one field and only that one. A tur…」 — 명시적 null은 그 필드 하나만 지운다 — 질문은 지울 수 있어도 새로 물을 수는 없다(AC-N13).
- 「A turn write holds the task's version but does not spend i…」 — 턴 쓰기는 태스크의 버전을 들고 가지만 쓰지 않는다 — 버전의 소유가 별도 축이다.
- 「Turn ids rise across the whole database, which is what mak…」 — 턴 id가 DB 전체에서 올라가는 이유 — id 순서가 일어난 순서가 된다(한 태스크 안에서도, 태스크 사이에서도).
- 「A turn needs a task: the database refuses an orphan rather…」 — 턴은 태스크를 필요로 한다 — DB가 고아 기록을 거절한다.
- 「A turn field the schema does not have is refused rather th…」 — 스키마에 없는 필드는 버려지지 않고 거절된다 — 조용히 버려지면 호출자는 그 필드가 적용됐다고 믿는다.
- 「The agreed task shape is a full replacement: every field i…」 — 합의된 태스크 모양은 전체 교체다 — 모든 필드를 명시해야 한다.
- 「The task and turn rows carry the agreed columns and nothin…」 — 태스크·턴 행은 합의된 컬럼만 가진다 — 스키마에서 뺀 필드가 다시 나타날 수 없다.
- 「The index the agreed shape asks for: a task's turns in id…」 — 합의된 모양이 요구하는 인덱스 — 태스크의 턴이 id 순서로 나온다.
- 「liveClaimToken reads the token currently holding one turn,…」 — 턴을 잡고 있는 토큰을 읽는 보조 함수 — 아무도 잡지 않았으면 빈 문자열.

### `data-plane/cmd/agent/session_work_review_surface_test.go` — 50줄

- 「What this file is for: the surface a model is handed said…」 — 이 파일의 목적 — 모델에게 보이는 설명이 코드의 반대말을 말했고 그래서 생긴 파일이다.
- 「schemaText is every word of one tool a model is shown: the…」 — `schemaText` 가 도구 설명뿐 아니라 인자 설명 안의 문장까지 모은 이유 — 인자만 읽는 호출자도 호출자다.
- 「① The sentences that were wrong are gone from the whole su…」 — 틀렸던 문장이 두 도구뿐 아니라 전체 표면에서 사라졌어야 하는 이유 — 같은 안내가 여러 곳에 복사되어 있었다.
- 「② Every tool that writes a task's status away from review…」 — review 를 벗어날 수 있는 도구마다 선행조건이 적혀야 하는 이유 — 목록이 새 도구를 추가하면 이 단언이 먼저 실패한다.
- 「"submit" covers submitted/submitting/submission, which is…」 — 「submit」 이 계약이 쓰는 단어라는 것 — 표기 하나가 실제로 어느 도구를 가리키는지 정한다.
- 「③ And the behaviour those sentences describe. Measured, no…」 — ③ 은 텍스트가 아니라 실측이다 — review 상태의 작업이 세 기록자를 모두 거절한다.
- 「The refusal has to name the exit, or a caller learns only…」 — 거절이 탈출구를 말해야 하는 이유 — 호출자는 무엇이 잘못되었는지만 배우고 무엇을 해야 할지는 배우지 못한다.
- 「Nothing moved on any of the three refusals」 — 세 거절 중 어느 것도 아무것도 움직이지 않는다 — 부수 효과까지 고정하는 단언.
- 「④ The positive half, so ③ is not passing because the calls…」 — ④ 는 ③ 이 깨진 호출들 때문에 통과한 것이 아니라면 안 된다 — 사람 제출 후 설명이 가리키는 호출이 동작한다.
- 「Completion is still not reachable here, exactly as the cor…」 — 이 자리에서는 완성이 아직 닿지 않는다 — 요청이 아무도 닫지 않은 턴에 도착했다.
- 「Resume is, and it is what the description points at」 — resume 는 닿는다 — 설명이 가리키는 쪽이 실제로 되는지.
- 「TestALegacyTechnicalWaitIsRefusedUnderTheStatusItIsShownAt…」 — 레거시 `blocked` 행의 기반 메모가 무엇을 말해야 하는가 — 분류와 메모가 반대로 적혀 있었다.
- 「A legacy row with no statement reads as review, and there…」 — 요청이 없는 레거시 행은 review 로 읽히고 그 메모도 review 라고 한다 — 고친 것은 상수 교체가 아니라 해결된 상태의 전달이다.
- 「closingArgs is one well-formed call to either closing tool…」 — 닫는 도구 호출을 잘-formed하게 만드는 이유 — 거절은 규칙을 시험한 것이지 인자 부족이 아니다.
- 「A completion names the turn the acceptance is on — the per…」 — 완성이 수락이 놓인 턴을 가리켜야 한다 — 남이 한 말을 참으로 단언하는 대신(AC-N15).

### `data-plane/cmd/agent/session_work_round.go` — 24줄

- 「A regular round has one durable inventory in the manager s…」 — 회차 하나의 재고가 관리자 슬롯에 하나뿐이라는 것 — 워커 인계를 승인할 수 있는 것은 기존 턴 점유·디스패치 원장뿐이다.
- 「A left join emits one registration item for a task without…」 — 왼쪽 조인이 등록 항목을 하나씩 낸다는 것 — 한 트랜잭션이 API 페이지 뒤의 태스크까지 함께 담고, 위치가 요청을 마치기 전에 태스크를 끼워 넣는다.
- 「Take at most one turn per task per batch. A busy task cann…」 — 배치당 태스크당 턴을 하나만 가져간다 — 바쁜 태스크가 큐를 채우지 못한다.
- 「The guard records an attempt before the network hop. Losin…」 — 네트워크 홉 전에 시도 기록이 남는 이유 — 회신이 사라져도 발송이 늘어날 수 없다.
- 「A direct handover or a legacy sweep can begin after reserv…」 — 예약 이후 디스패치 전에 직접 인계나 레거시 스윕이 시작될 수 있다 — 그 창에서도 예약을 보아야 한다.
- 「The ordered digest lets an operator compare every key with…」 — 정렬된 다이제스트가 무한 재고를 한 응답에 복사하지 않고 비교하게 하는 이유.
- 「A refused hop can be retried once per independently record…」 — 거절된 홉은 수신자가 독립적으로 남긴 거절 증빙이 있을 때만 한 번 다시 시도된다 — 타임아웃이나 유실된 확인에는 그런 증빙이 없다.
- 「Bind registration-only work to its first real assignment t…」 — 등록만 된 작업을 첫 실제 배정 턴에 묶고 권한 스냅샷을 다시 보는 이유 — 철회 뒤에도 수집은 남아 있다.
- 「A later instruction-only follow-up is independent after th…」 — 뒤따르는 지시만 있는 후속 작업은 앞선 것이 끝나면 독립이다.
- 「Read the selection where its writer keeps it: #303's slot-…」 — 선택을 그것을 쓰는 자가 보관하는 곳에서 읽는다 — 슬롯 소유 행이 있으면 그쪽, 없으면 이전 슬롯의 기록.
