# 2026-12-31 판정 패스 — 세션 작업 회귀 표면 · 부모 채팅 복원 표면 8행 171줄 (제거 18 · 유지 153)

대상 범위: 원장 L 표의 7행 + E 표의 1행 —
`data-plane/cmd/agent/` 의 세션 작업 회귀 표면(`session_work_views_test.go` ·
`session_work_qualifier_completion_test.go` · `session_work_decision_keys_test.go` ·
`session_work_book_maintenance_test.go`)과 부모 채팅 복원 표면
(`control-plane/internal/service/parent_resume.go` · `data-plane/cmd/agent/parent_resume.go` ·
`data-plane/cmd/agent/parent_resume_test.go`) — L 표면 170줄 · E 표면 1줄.

판정 전 171줄(8행) · 제거 18줄 · 유지 153줄. 코드의 동작은 한 줄도 바꾸지 않는다(주석만).

## 제거 목록 (18줄)

| 파일 | 제거한 주석 | 이미 말하는 곳 |
| --- | --- | --- |
| `session_work_book_maintenance_test.go` | `// (1) Preflight writes nothing and names the slot and the target.` | 바로 아래 `o.preflight()` 호출과 `preflight did not name this slot` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (2) A new consistent copy, in its own run directory.` | 바로 아래 `o.backup()` 호출과 `the copy is not on disk` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (3) Apply. One transaction carries, replaces the triggers, re-checks and drops.` (2줄) | 바로 아래 `o.apply(runID)` 호출과 `apply = %d %v` 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (4) The facts are readable through the ordinary product read, on the lane that already makes it before it acts.` (2줄) | 바로 아래 `mustWork(t, s, "task_get", ...)` 호출과 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (5) The slot still works, and the retired calls are over.` | 바로 아래 `task_list`·`taskBookGetTool` 호출과 두 단언 — 코드 재진술 |
| `session_work_book_maintenance_test.go` | `// (6) Reopened, the slot stays converted and the run reads back.` | 바로 아래 슬롯 재열기와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (1) Eight exclusions, each once, on this record's own action/target/source — including the three that are nowhere in the body, and no extra copy for the five that are.` (3줄) | 바로 아래 `approval.excludes` 집계 루프와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (2) Two constraints as limits, one publication scope as a scope.` | 바로 아래 `approval.constraints` 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (3) The repo narrowing applies to this record's statements, keeps the plural entries, and the nested merge qualifier is not lost.` (2줄) | 바로 아래 `jsonFieldEquals(one.Qualifiers, "repo", ...)` 루프와 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (4) The sibling action's exclude is its own and is not mixed in.` | 바로 아래 `approval.<다른 action>.exclude` 단언 — 코드 재진술 |
| `session_work_decision_keys_test.go` | `// (5) The three previous boundaries are history, never current.` | 바로 아래 `approval.prior_limits` 등 세 경로 단언 — 코드 재진술 |
| `session_work_views_test.go` | `// before_turn_id with no value is "from the newest turn".` | 바로 아래 `read("...&before_turn_id=")` 호출과 `desc.Order != "desc"` 단언 — 코드 재진술 |
| `session_work_qualifier_completion_test.go` | `// Restart, then read both lanes' ordinary answer.` | 바로 아래 `upgraded.Close()` 와 재오픈 호출 — 코드 재진술 |

## 유지 목록 (153줄 — 묶음마다 필요 사유 한 문장)

### `session_work_views_test.go` (46줄 · 유지)

- **묶음 1 (`workViewGet`)** — control plane 이 읽는 방식(loopback·GET 전용)으로 부르는 이유.
- **묶음 2 (페이지 모양)** — 서버 구조체를 재사용하지 않고 테스트에 선언해 응답에서 필드가 조용히 사라지는 것을 실패로 만드는 이유.
- **묶음 3 (AC-N9 읽기)** — 작업이 존재하지만 작업 내용(설명·완료 기준·턴)이 오지 않는 경우를 잡는 이유.
- **묶음 4 (턴 기록)** — 부모가 쓰는 순서(사람의 말→세션으로 보낸 것→돌아온 것→질문)를 그대로 재현하는 이유.
- **묶음 5 (두 선택지 질문)** — 지금은 review 밖에서 질문을 단 수 없어 옛 평문 턴 쓰기 모양으로 남긴 이유(AC-N13).
- **묶음 6 (턴 페이지)** — agreed 턴 필드를 일어난 순서대로 모두 싣는 계약.
- **묶음 7 (origin)** — 이 이미지가 쓴 턴에는 origin 이 없다는 사실이 읽기 쪽에서 어떻게 보이는지.
- **묶음 8 (404)** — 없는 슬롯의 작업은 빈 페이지가 아니라 404 여야 하는 이유(빈 페이지는 「아직 턴 없음」으로 읽힌다).
- **묶음 9 (루프백 밖)** — 슬롯의 작업 기록은 파드의 것이므로 loopback·GET 밖 요청은 거절된다.
- **묶음 10 (빈 턴)** — 턴이 하나도 없는 작업이 정상이라 0행 집계로 실패하면 안 된다.
- **묶음 11 (origin 이 남는 이유)** — origin 이 보존 사본이 아니라 소유된 기록인 이유가 되살아난 턴의 표시에 남는다.
- **묶음 12 (옮긴 턴)** — 원장에는 지시나 세션의 답을 남기지 않았으므로 옮긴 턴이 그것을 주장하면 안 된다.
- **묶음 13 (양끝 페이징)** — 최신 교환부터 보여 주는 독자가 한 번에 가장 최근 턴들을 받고 커서가 과거로만 걷는 이유.
- **묶음 14 (기본 순서)** — 기본이 오래된 순서이고 응답의 order 칸은 비어 있다는 사실.
- **묶음 15 (뒤로 페이징)** — 두 개씩 뒤로 갈 때 모든 턴을 정확히 한 번씩 방문하는 계약.
- **묶음 16 (커서)** — 커서가 페이지의 가장 오래된 턴이므로 다음 페이지가 그것을 반복하지 않는다.
- **묶음 17 (bound)** — 뒤쪽 bound 도 앞쪽과 같이 exclusive 다.
- **묶음 18 (양끝 동시 지정)** — 양끝을 함께 이름하면 해석하지 않고 거절하는 이유.

### `session_work_qualifier_completion_test.go` (42줄 · 유지)

- **묶음 1 (`workRestrictionDDLAsReleased`)** — 열이 아예 없는 옛 릴리스 판(6ab8665, #478)을 그대로 쓰는 이유와 그 해시.
- **묶음 2 (기대값)** — 기대값을 DB 나 구현에서 읽어오지 않고 여기에 적은 이유(모두 이 픽스처에 지어낸 값).
- **묶음 3 (중첩 항목)** — 중첩 항목이 스코프를 없이 직접 키 세 개만 말하고 target 을 이름지 않아 여덟 정체 필드가 일치하는 이유.
- **묶음 4 (`seedReleasedQualifierSlot`)** — 픽스처가 옛 typed 행과 열이 없는 표를 만드는 이유.
- **묶음 5 (회수 실패)** — 어떤 실패를 잡는 테스트인지(identity 일치 시 derived_from 만 찍고 갔던 경로).
- **묶음 6 (업그레이드)** — 업그레이드가 열을 기본값과 함께 데려오는 사실.
- **묶음 7 (정체 필드 일치)** — 여덟 정체 필드가 실제로 일치해야 시험이 다른 경로가 아니라 고장 경로를 건드린다.
- **묶음 8 (소유자 경로)** — 소유자의 경로를 한 번만 지나는 이유.
- **묶음 9 (재시작)** — 재시작 뒤 두 lane 의 평범한 답이 그대로인지.
- **묶음 10 (저장소)** — 저장소가 qualifiers 에서 되살아나고 scope 가 아니라 다른 행이나 개수가 아니라 qualifiers 에서 오는 이유.
- **묶음 11 (`jsonFieldEquals`)** — 구현의 출력 모양을 믿지 않고 top-level 문자열 하나만 읽는 이유.
- **묶음 12 (정체≠의미)** — 정체 필드가 같다는 것이 의미가 같다는 뜻은 아니라는 이유.
- **묶음 13 (철회)** — 철회된 행이 되살아나지 않고 옛 한도가 현재가 되지 않는 이유(철회가 정체의 일부).
- **묶음 14 (재시도)** — 같은 실행을 다시 돌리는 것이 두 번째 전환이 아니라 같은 답인 이유.

### `session_work_decision_keys_test.go` (29줄 · 유지)

- **묶음 1 (기대 결정)** — 기대 결정을 이진 기록이나 DB 에서 읽어오지 않고 여기에 적은 이유(모두 지어낸 값).
- **묶음 2 (여덟 제외 문장)** — 다섯 개는 본문에도 쓰고 셋은 여기만 있는 이유.
- **묶음 3 (제약·공개 스코프)** — typed 행에도 본문에도 없는 두 제약과 한 공개 스코프인 이유.
- **묶음 4 (`decisionRecord`)** — 이 합성 기록이 무엇을 담는지(허용 목록이 받지 않은 키 아래의 결정·저장소 좁히기·섞이면 안 되는 형제 행동).
- **묶음 5 (이전 경계)** — 비교가 이름 내는 상태마다 경계가 하나씩 있다는 사실.
- **묶음 6 (`seedDecisionSlot`)** — fixture 가업그레이드로 qualifiers 열이 기본값과 함께 오도록 옛 typed 행을 만드는 이유.
- **묶음 7 (다섯 제외 문장)** — 본문은 결정을 읽는 곳이 아니고 개수도 바뀌면 안 된다는 사실.
- **묶음 8 (독립 행)** — 이 fixture 가 여덟 제외 중 하나를 복제하지 않게 하는 이유.
- **묶음 9 (서술)** — 이 테스트가 무엇을 증명하는지(한 번씩, 속성별로).
- **묶음 10 (`jsonListContains`)** — 구현의 포맷을 넘기지 않고 qualifiers 안의 이름 붙은 목록에서 문자열 하나를 읽는 이유.
- **묶음 11 (과거 경계)** — 과거의 더 넓은 경계가 현재의 행동을 가능하게 하지 않는 이유.
- **묶음 12 (알 수 없는 키)** — 모르는 키가 전환 전체를 거절하지 않는 이유.
- **묶음 13 (메모)** — 모르는 메모가 어떤 명세에도 옮겨 적히지 않는 이유.

### `session_work_book_maintenance_test.go` (28줄 · 유지)

- **묶음 1 (`bookOperator`)** — 소유자의 경로를 HTTP·run id·동사만으로 부르는 이유.
- **묶음 2 (`aSlotOnDisk`)** — 경로가 따로 있는 실제 격리 슬롯이라 두 개를 나란히 몰 수 있는 이유.
- **묶음 3 (전체 경로)** — 소유자 경로 전체(사전 점검→복사→적용→다시 읽기)가 한 슬롯에서 어떻게 도는지.
- **묶음 4 (사전 점검)** — 사전 점검이 아무것도 쓰지 않고 슬롯과 대상을 밝힌다는 사실.
- **묶음 5 (새 복사본)** — 복사본이 자기 run 디렉터리에 있다는 사실.
- **묶음 6 (복사본)** — 복사본이 따로 열려도 자기 무결성 검사를 통과하고 같은 행을 가진 데이터베이스라는 사실.
- **묶음 7 (적용)** — 적용이 한 트랜잭션 안에서 나르고 트리거를 바꾸고 재확인하고 버린다는 사실.
- **묶음 8 (읽기)** — 사실이 평범한 제품 읽기로 읽히고 그것이 행동 전에 이미 보이는 lane 위에서 된다는 사실.
- **묶음 9 (동작)** — 슬롯이 여전히 동작하고 퇴역한 호출은 끝났다는 사실.
- **묶음 10 (턴 쓰기)** — 평범한 턴 쓰기가 여전히들어가는 것이 바뀐 트리거가 지키는 일(옛 트리거 본문이 버린 테이블을 이름냈다면 여기서 실패한다).
- **묶음 11 (재열기)** — 다시 열어도 슬롯이 전환 상태이고 실행이 읽히는 사실.
- **묶음 12 (멱등성)** — 같은 실행을 다시 적용해도 같은 답이 오는 사실.
- **묶음 13 (거부)** — 적용이 거부는 것들과 그 뒤 원본이 온전히 남는 사실.
- **묶음 14 (재시도)** — 재시도가 새 복사본·새 검증이고 전환도 일으킨다는 사실.
- **묶음 15 (두 경우)** — 하나는 은퇴시킬 데이터를 바꾸고 다른 하나는 보존 관계를 분류하는 공식 세션 배정을 바꾼다는 사실.
- **묶음 16 (JSON 아님)** — JSON 이 아닌 상세는 분류할 수 없으니 대상을 그대로 둔 채 이 슬롯의 전환이 멈춰야 한다.
- **묶음 17 (슬롯 격리)** — 슬롯 하나를 전환하는 것이 다른 슬롯의 대상·데이터·실행·복사본·답에 아무 영향도 주지 않는 이유.
- **묶음 18 (복사본 선행)** — 두 번째 슬롯이 먼저 자기 복사본을 만들어 보존할 기존 백업이 있게 하는 이유.
- **묶음 19 (두 번째 슬롯)** — 두 번째 슬롯이 검사 가능한 모든 면에서 그대로인 사실.
- **묶음 20 (퇴역 호출)** — 소유자가 아직 전환하지 않았으니 두 번째 슬롯의 퇴역 호출이 여전히 동작하는 이유.
- **묶음 21 (실행 소유)** — 실행은 각 슬롯의 것이고 첫 슬롯의 run id 는 두 번째 슬롯의 것이 아니라는 사실.

### `control-plane/internal/service/parent_resume.go` (4줄 · 유지)

- **묶음 1 (`ParentResume` doc 주석)** — 이 경로는 pod 에 묶인 서비스 계정으로만 열리고 세대 값은 클라이언트가 준 세션 id 가 아니라 출발 pod UID 라는 사실(코드만 보면 클라이언트 값이 들어와도 그대로 지나갈 수 있다).
- **묶음 2 (`RunParentResumes`)** — 스냅샷 트랜잭션과 복원이 둘 다 세션 Lease 을 잡고, 새 컨트롤러가 커밋된 삭제를 마칠 수 있고 버려진 prepare 를 되돌릴 수 있다는 동시성·순서 계약.

### `data-plane/cmd/agent/parent_resume.go` (2줄 · 유지)

- **묶음 1 (`observe`)** — 러너가 시작하기 전에 잃어버린 영수증은 내구 턴 장부가 not_started 를 분명히 보고할 때만 재시도 가능하고 부재는 그 증거가 아니라는 사실.

### `data-plane/cmd/agent/parent_resume_test.go` (1줄 · 유지)

- **묶음 1** — 확인이 사라진 뒤에도 러너가 이미 키 턴을 받아 둔 상태라는 사실(러너를 다시 돌리면 안 되는 이유).

### `data-plane/cmd/agent/parent_resume.go` (1줄 · 유지 — E 표면)

- **묶음 1 (`h` 필드의 줄 끝 주석)** — 이 필드는 `scheduler.mu` 가 지키는 공유 상태라는 동시성 계약(타입 선언만으로는 알 수 없다).
