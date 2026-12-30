# 테스트 문서: 에이전트 인증 풀

## 검증 대상 AC
- AC-N1: 슬롯 = 이름이 고정된 PVC, control plane이 만들고 지우지 않는다 (PRD: 에이전트 인증 풀)
- AC-N2: 독점 임대 = 슬롯마다 Lease 하나, holder는 세션 id (PRD: 에이전트 인증 풀)
- AC-N3: 반납 = 동결 완료·삭제 시 (PRD: 에이전트 인증 풀)
- AC-N4: 로그인은 슬롯 파일, 에이전트가 HOME과 동기화하고 아카이브에서 뺀다 (PRD: 에이전트 인증 풀)
- AC-N5: 권한 — control plane은 PVC·Lease만, 세션은 자기 슬롯만 (PRD: 에이전트 인증 풀)
- AC-N6: `codex-manager` 슬롯 = 로그인 + 매니저 작업 DB, 컨테이너마다 제 몫만 마운트 (PRD: 에이전트 인증 풀)

> 📌 **SUT 설정**: kind e2e 오버레이가 `codex-task`를 켜고 풀 크기를 2로 둔다(`CODEX_TASK_AUTH_SLOTS`). 슬롯 PVC는 kind 기본
> 스토리지 클래스(local-path)로 만들어진다. `claude-code`는 어느 모드에서도 풀을 쓰지 않는다(AC-E7) — 풀 시나리오는
> 모두 `codex-task` 세션으로 관측한다. 실 계정 로그인은 할 수 없으므로 로그인 파일이 실제로 갱신되는 경로(AC-N4)는 단위 테스트가 맡는다.

## 테스트 시나리오

### 시나리오 1: 첫 세션이 슬롯을 임대하고 그 PVC만 마운트한다
- **사전 조건**: 풀 크기 2, 쥔 슬롯이 없는 SUT와 그 클러스터의 kube 접근
- **실행 단계**: `codex-task` 세션 하나를 만들고 슬롯 Lease·PVC·세션 파드를 조회한다
- **기대 결과**: Lease `codex-task-auth-<i>` 하나의 `holderIdentity`가 그 세션 id다. PVC `<네임스페이스>-codex-task-auth-<i>`가 라벨 `session-platform.dev/auth-pool=codex-task`·`session-platform.dev/auth-slot=<i>`와 함께 있다. 세션 파드의 PVC 볼륨은 그 슬롯 하나뿐이고 주 컨테이너만 `/var/run/session-platform/auth-slot`에 마운트하며 `AGENT_AUTH_SLOT_DIR`이 그 경로다
- **검증 AC**: AC-N1, AC-N2, AC-N5

### 시나리오 2: 슬롯이 다 차면 생성이 503이고 파드가 생기지 않는다
- **사전 조건**: 풀 크기 2, 쥔 슬롯이 없는 SUT
- **실행 단계**: `codex-task` 세션을 셋 만든다
- **기대 결과**: 앞의 둘은 서로 다른 슬롯을 쥔다. 셋째는 503(`auth pool exhausted`)이고 그 이름의 세션·파드가 없다
- **검증 AC**: AC-N2

### 시나리오 3: 삭제가 슬롯을 반납하고 PVC는 남는다
- **사전 조건**: 시나리오 2를 마친 SUT(슬롯 둘이 다 찼다)
- **실행 단계**: (a) 슬롯을 쥔 세션 하나를 지운다 → (b) `codex-task` 세션을 하나 더 만든다
- **기대 결과**: (a) 그 슬롯의 Lease에 holder가 없고 PVC는 남아 있다. (b) 새 세션이 그 슬롯을 쥐고 생성이 성공한다
- **검증 AC**: AC-N3, AC-N1

### 시나리오 4: 로그인 파일은 턴 앞뒤로 슬롯과 맞춰지고 아카이브에 들지 않는다
- **사전 조건**: 슬롯 디렉터리와 HOME을 가진 에이전트(`codex-task`·`claude-code` subscription)
- **실행 단계**: (a) 슬롯에 로그인 파일을 두고 턴을 돌린다 → (b) 턴 중에 HOME의 파일을 바꾼다 → (c) 턴 중에 HOME의 파일을 지운다 → (d) 동결 아카이브를 만든다 → (e) `GET /auth-slot`을 부른다
- **기대 결과**: (a) 턴이 시작될 때 HOME에 같은 내용이 있다. 슬롯에 파일이 없으면 HOME의 것도 지워진다. (b) 1초 안에, 그리고 턴 끝에 슬롯이 새 내용이다. (c) 턴 끝에 슬롯의 파일도 없다. (d) 아카이브에 HOME의 로그인 파일이 없다. (e) 슬롯 파일 유무가 `signedIn`으로 나온다
- **검증 AC**: AC-N4

### 시나리오 5: `codex-manager` 슬롯은 로그인과 매니저 작업 DB로 나뉘고, 매니저 작업 DB는 사이드카 MCP로만 닿으며 기본 표면은 작업 기록뿐이다
- **사전 조건**: `codex-chat` 풀이 있는 SUT(`CODEX_CHAT_AUTH_SLOTS` ≥ 1)와 그 클러스터의 kube 접근
- **실행 단계**: (a) `codex-manager` 세션을 만들고 그 워크로드 파드를 조회한다 → (b) 사이드카의 `/manager-work-db/mcp`에 `tools/list`를 부르고, 이어 `raw_exec`를 불러 본다 → (c) 배포가 `manager-work-db-raw-sql: debug`를 준 사이드카에서, 부모 레인(또는 레인 하나인 매니저)에는 `raw_query`·`raw_exec`가 목록에 있어 `raw_exec`로 테이블을 만들고 행을 넣은 뒤 `raw_query`로 읽고, 짝 매니저의 모니터 레인에는 그 둘이 목록에 없어 이름을 알고 불러도 거절되는 것을 본다 → (d) 없는 테이블을 `raw_query`한다 → (e) 세션을 지우고 같은 슬롯을 받은 새 `codex-manager` 세션에서 (c)의 읽기를 다시 한다
- **기대 결과**: (a) PVC 볼륨은 슬롯 `<네임스페이스>-codex-chat-auth-<i>` 하나다. 주 컨테이너는 subPath `auth`를 `/var/run/session-platform/auth-slot`에, `k3s-mcp-proxy`는 subPath `db`를 `/var/run/session-platform/manager-work-db`에 마운트하고, 슬롯 전체를 마운트하는 것은 초기화 컨테이너 `slot-init`뿐이다. 주 컨테이너는 `MANAGER_WORK_DB_MCP_URL=http://127.0.0.1:8093/manager-work-db/mcp`를 받고 `MANAGER_WORK_DB_DIR`·`MANAGER_WORK_DB_RAW_SQL`은 받지 않는다 — 그 스위치는 사이드카에만 ConfigMap 키 참조로 붙는다. (b) 도구 목록은 task_get, task_list, task_put, task_delete, turn_append, turn_patch, turn_list, turn_dispatch, turn_send, turn_collect, task_completion_verdict_put, task_review_open, task_review_resume, task_review_complete, session_cleanup_list, session_cleanup_delete, session_cleanup_retain, task_cancel_backfill 뿐이고(18개), `raw_exec` 호출은 `MANAGER_WORK_DB_RAW_SQL`을 가리키는 오류로 거절된다. (c) 옵트인된 사이드카에서도 **raw 도구는 부모 레인(또는 레인 하나인 매니저)에만 선다** — 그 레인의 `tools/list`에 `raw_query`·`raw_exec`가 있고 `rowsAffected`가 1이고 넣은 행이 돌아온다. 짝 매니저의 **모니터 레인**에는 `tools/list`에 그 둘이 없고, 이름을 알고 불러도 「`raw_exec` is the parent lane's debug tool: raw SQL is offered only to the lane a person talks to, never to the monitor」 오류(`jsonRPCInvalidParams` — -32602)로 거절된다. (d) `isError` 도구 결과에 SQLite의 메시지가 있다. (e) 앞 세션이 넣은 행이 그대로 있다
- **검증 AC**: AC-N6

> 📌 매니저 작업 체계 시나리오(6~14)는 2026-12-10 PRD 분리와 함께 [`manager-work-system.md`](manager-work-system.md) 로 옮겼다. 번호는 그대로다.


## AC 별 완료 조건

> [PRD](../prd/agent-auth-pool.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 머리의 개정 단락과 본문·보완·「결정 사항」을 지금의 계약으로 접어 처음 번호를 매겼다 — AC-N4 의
> 동기화 셋은 원래 번호 1~3 그대로다. 번호는 바꾸지 않는다. 정리 전 원문, 결정의 근거, 남은 일은
> [PRD 이력](../prd/history/agent-auth-pool.md)에 있다. 이 절에는 `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-N1 완료 조건

> AC-N1: 슬롯 = 이름이 고정된 PVC, control plane이 만들고 지우지 않는다

- **1.** 풀은 타입마다 하나다 — 지금은 `codex-task` 와 `codex-chat`(`codex-manager` 의 풀, AC-N6 1번). `claude-code` 는 풀을 쓰지 않는다(AC-E7). 풀 `<pool>` 의 슬롯 `i`(0 ≤ i < N)는 PVC `<네임스페이스>-<pool>-auth-<i>` 다 — 동적 프로비저너가 PVC 이름만으로 볼륨을 정할 수 있어, 네임스페이스가 다른 배포의 슬롯이 같은 디렉터리를 쓰지 않게 네임스페이스를 넣는다.
- **2.** N 은 control plane 설정(`CODEX_TASK_AUTH_SLOTS`·`CODEX_CHAT_AUTH_SLOTS`)이다. 0이면 그 타입은 풀이 없어 `GET /config` 에 나오지 않고 생성은 pod 없이 실패한다.
- **3.** PVC 는 처음 임대될 때 control plane 이 만든다 — `ReadWriteOnce`, 크기 `<POOL>_AUTH_STORAGE_SIZE`(기본 `16Mi`, `codex-chat` 은 매니저 작업 DB 를 담아 `1Gi`), 클래스 `<POOL>_AUTH_STORAGE_CLASS`(비면 클러스터 기본, 운영은 `efs`). 라벨은 `session-platform.dev/auth-pool=<pool>`, `session-platform.dev/auth-slot=<i>` 다.
- **4.** control plane 은 슬롯 PVC 를 지우지 않는다 — 세션이 지워져도, N 을 줄여도 남는다. N 을 줄이면 범위 밖 슬롯은 더 임대하지 않을 뿐이다. 없어진 풀(옛 `claude-code` 풀)의 PVC·Lease 도 지우지 않는다.
- **5.** 노드 국소 스토리지(local-path, kind e2e)에서는 PV 의 노드 친화성 때문에 그 슬롯을 받은 세션 파드가 그 노드에 뜬다. 운영의 `efs` 는 RWX 라 노드에 묶이지 않는다.

- **검증 방법**: 풀 크기 2의 배포에서 첫 세션 생성 뒤 PVC `<네임스페이스>-<pool>-auth-0` 이 라벨과 함께 생기고 세션 파드가 그것을 마운트함을 확인한다. 세션을 지운 뒤에도 PVC 가 남음을 확인한다. 풀 크기 0이면 `GET /config` 에 타입이 없고 생성이 pod 없이 실패함을 확인한다.

### AC-N2 완료 조건

> AC-N2: 독점 임대 = 슬롯마다 Lease 하나, holder는 세션 id

- **1.** 슬롯 `i` 의 임대는 `coordination.k8s.io` Lease `<pool>-auth-<i>` 다(PVC 와 같은 라벨, 이름에 네임스페이스 접두 없음). `holderIdentity` 가 세션 id 이면 그 세션이 슬롯을 쥔 것이다. 임대·반납은 resourceVersion 으로 CAS 하므로 두 control plane 경로가 같은 슬롯을 동시에 잡지 못한다.
- **2.** 로그인 전용 작업 세션은 슬롯을 파드가 있는 동안 쥔다(`codex-manager` 는 AC-N6 4번). 생성(AC-A1)과 복원(AC-B2)은 파드를 만들기 전에 임대하고, 파드 생성이 실패하면 반납한다.
- **3.** 고를 슬롯은 비어 있는 슬롯 가운데 로그인 상태(AC-N4 4번)가 `signed-in` → 모름 → `signed-out` 순, 같은 순위에서는 번호가 작은 것이다.
- **4.** 비어 있는 슬롯이 없으면 생성·복원은 파드 없이 503(`auth pool exhausted`)으로 실패한다. 복원 실패는 세션을 `snapshot` 에 남긴다.
- **5.** holder 가 남았지만 실제로는 쥐고 있지 않은 임대는 다음 임대가 회수한다. 회수 조건은 둘 다다: ① holder 세션이 레코드에 없거나 DB 없는 타입의 `snapshot` 상태이고, ② 임대의 `renewTime` 이 10분(생성·복원 한 번보다 긴 유예)보다 오래됐다.

- **검증 방법**: 풀 크기 1에서 첫 세션이 슬롯을 쥔 동안 두 번째 생성이 pod 없이 503 임을 확인한다. holder 가 지워진 세션이고 `renewTime` 이 오래된 임대는 다음 생성이 회수하고, 유예 안의 임대는 회수하지 않음을 단위 테스트로 확인한다. 로그인된 슬롯이 먼저 배정됨을 확인한다.

### AC-N3 완료 조건

> AC-N3: 반납 = 로그인 전용 타입 동결 완료·모든 타입 삭제 시

- **1.** 로그인 전용 타입은 동결이 커밋되어 파드가 지워진 뒤(AC-B1) 슬롯을 반납한다. 모든 타입은 삭제(`DELETE /sessions/{id}`)가 파드를 지운 뒤 반납한다. `codex-manager` 는 AC-N6 4번에 따라 삭제 때만 반납한다.
- **2.** 반납은 holder 가 자기 세션일 때만 지운다(CAS) — 이미 회수된 슬롯을 남의 것까지 풀지 않는다.
- **3.** 반납 실패는 동결·삭제를 실패시키지 않는다. 남은 임대는 AC-N2 5번의 회수 조건이 처리한다.
- **4.** 복원은 이전 슬롯을 고집하지 않는다 — 대화 기록은 세션 아카이브에, 로그인은 슬롯에 있으므로 다른 계정의 슬롯으로 복원해도 대화가 이어진다.

- **검증 방법**: 풀 크기 1에서 세션 A 를 동결하면 슬롯이 풀리고 세션 B 생성이 성공함을 확인한다. 이어서 A 에 접근하면 B 가 슬롯을 쥔 동안 503 이고 A 는 `snapshot` 에 남음을 확인한다. 삭제한 세션의 슬롯이 풀림을 확인한다.

### AC-N4 완료 조건

> AC-N4: 로그인은 슬롯 파일, 에이전트가 HOME과 동기화하고 아카이브에서 뺀다

슬롯 PVC 는 주 컨테이너의 `/var/run/session-platform/auth-slot` 에 마운트되고(`AGENT_AUTH_SLOT_DIR`), 그 안에 타입이 정한 로그인 파일 하나가 있다. 에이전트는 그 파일과 CLI 가 HOME 아래에서 읽고 쓰는 자리를 **복사로** 맞춘다 — symlink 를 두지 않는다(CLI 가 임시 파일 + rename 으로 바꿔 쓰면 symlink 가 끊겨 갱신된 토큰을 잃는다).

- **1.** 턴 시작 전: 슬롯 → HOME. 슬롯에 파일이 없으면 HOME 의 것도 지운다.
- **2.** 턴 중: 1초마다 HOME 의 파일이 바뀌었으면 HOME → 슬롯. 턴 중에 파드가 죽어도 갱신된 refresh token 이 슬롯에 남는다.
- **3.** 턴 끝: HOME → 슬롯. HOME 에서 파일이 사라졌으면(로그아웃) 슬롯의 것도 지운다.
- **4.** 쓰기는 임시 파일 + fsync + rename, 권한 0600 이다. 에이전트는 `GET /auth-slot` 으로 `{"signedIn": <슬롯 파일이 있고 비지 않음>}` 을 알리고, control plane 은 반납 직전에 그것을 읽어 Lease 의 `session-platform.dev/auth-state`(`signed-in`·`signed-out`)에 적는다(AC-N2 3번). 읽지 못하면 적지 않는다.
- **5.** HOME 의 로그인 파일은 세션 아카이브에 넣지 않는다 — 넣으면 복원이 낡은 토큰으로 슬롯의 새 토큰을 덮을 수 있다.
- **6.** 빈 슬롯을 받은 세션은 첫 프롬프트에서 그 타입의 로그인 흐름을 돈다(타입 PRD). 로그인 결과는 3번으로 슬롯에 남아 다음 세션은 로그인하지 않는다.

- **검증 방법**: 에이전트 단위 테스트로 턴 전·중·후 동기화(슬롯 없음 → HOME 삭제, HOME 갱신 → 슬롯 갱신, HOME 삭제 → 슬롯 삭제)와 아카이브에 로그인 파일이 없음을 확인한다. `GET /auth-slot` 이 슬롯 상태를 돌려주고 반납이 Lease 주석에 적음을 확인한다. 실 계정 로그인과 그 뒤의 토큰 갱신은 사람의 브라우저 승인이 필요해 e2e 로 검증하지 않는다.

### AC-N6 완료 조건

> AC-N6: `codex-manager` 슬롯 = 로그인 + 매니저 작업 DB, 컨테이너마다 제 몫만 마운트

- **1.** 이 타입의 풀 이름은 `codex-manager` 가 아니라 `codex-chat` 이다 — 이미 provision 된 Lease `codex-chat-auth-<i>`·PVC `<네임스페이스>-codex-chat-auth-<i>` 와 `CODEX_CHAT_AUTH_SLOTS` 를 그대로 쓴다. 풀 이름을 바꾸면 돌고 있는 세션이 슬롯을 잃는다.
- **2.** `codex-chat` 풀(`CODEX_CHAT_AUTH_SLOTS`·`_STORAGE_CLASS`·`_STORAGE_SIZE` 기본 `1Gi`)의 슬롯은 두 디렉터리로 나뉜다 — `auth/`(로그인 파일 `auth.json`)와 `db/`(매니저 작업 DB `manager-work.db`). DB 디렉터리는 세션이 아니라 슬롯의 것이다 — 채팅 세션을 지우고 새로 만들어도 같은 슬롯을 받으면 같은 DB 를 이어 쓴다. 옛 `db/<sessionID>/` 디렉터리는 자동으로 합치지 않고 보존한다.
- **3.** 같은 PVC 를 subPath 로 나눠 마운트한다 — 주 컨테이너는 `auth/` 만 `/var/run/session-platform/auth-slot` 에(동기화·아카이브 제외는 AC-N4 그대로), `k3s-mcp-proxy` 사이드카는 `db/` 만 `/var/run/session-platform/manager-work-db` 에(`MANAGER_WORK_DB_DIR`) 받는다. 사이드카는 로그인 파일에, 주 컨테이너는 DB 파일에 닿지 않는다. 초기화 컨테이너 `slot-init`(root, `CHOWN`·`FOWNER` 만)이 슬롯 전체를 마운트해 두 디렉터리를 만들고 `db/` 를 사이드카 사용자(65532)에게 넘긴다 — 소유자를 하나로 매핑하는 볼륨(`efs` access point)에서 chown 이 실패하면 무시한다.
- **4.** DB 가 있는 `codex-manager` 는 스냅샷·복구·복원 실패에도 슬롯을 유지하며 AC-N2 5번의 회수 대상이 아니다. 삭제 때 반납하고, 동결 중에도 풀 용량을 차지한다.
- **5.** 사이드카는 같은 포트의 `/manager-work-db/mcp` 에서 매니저 작업 DB MCP 를 서빙하고, 주 컨테이너는 그 주소만 받는다(`MANAGER_WORK_DB_MCP_URL`). 기본 표면은 작업 기록(`task_*`·`turn_*`)과 작업 기장(`task_book_get`·`task_book_put` — 기장이 퇴역한 슬롯에서는 목록에 없고, 부르면 퇴역 거절이 답한다)이고 레인마다 쓸 수 있는 것이 다르다(`manager-work-system.md` AC-N11·AC-N17, [매니저 작업 체계 계약](../manager-work-system-contract.md)).
- **6.** raw 도구 둘(`raw_query`·`raw_exec`)은 디버그 전용이다 — 배포가 사이드카에 `MANAGER_WORK_DB_RAW_SQL=debug` 를 주지 않으면 `tools/list` 에 서지 않고, 이름을 알고 불러도 그 스위치를 가리키는 오류로 거절된다. 값은 배포의 `codex-config` ConfigMap 키 `manager-work-db-raw-sql` 에서 사이드카 env 로만 들어가고 주 컨테이너는 받지 않는다. `debug` 가 아닌 값(`true`·`1`)은 사이드카 기동을 실패시킨다.
- **7.** 옵트인된 사이드카에서도 raw 도구는 부모 레인(또는 레인 하나인 매니저)에만 선다 — 모니터 레인에는 `tools/list` 에 서지 않고 불러도 부모 레인의 것이라는 오류로 거절된다. 부모 레인의 raw 는 제한하지 않고, raw 로 쓴 행도 타입 도구로 쓴 행과 같이 믿는다. 옵트인은 모니터의 잔류 작업 Pod 회수 도구(`reclaim_snapshot_workload_pod`)를 거두지 않는다.
- **8.** `raw_query` 는 행을 돌려주는 문장(최대 1000행·약 1MiB, 넘으면 `truncated`), `raw_exec` 는 바꾸는 문장(`rowsAffected`·`lastInsertId`; 매개변수가 없으면 `;` 로 이은 여러 문장)이다. 둘 다 `{sql, params?}` 를 받고 `params` 는 `?` 자리에 순서대로 묶인다. SQLite 가 거부한 문장은 `isError` 도구 결과로 메시지를 돌려주고, 한 문장은 30초로 끊는다.
- **9.** DB 는 `journal_mode=DELETE` 로 연다(운영 `efs` 는 NFS 라 WAL 의 공유 메모리가 동작하지 않고, 파일을 여는 프로세스는 사이드카 하나다). 사이드카가 뜰 때 디렉터리가 준비되지 않았으면 그 호출만 실패하고 다음 호출이 다시 연다. DB 는 아카이브에 들어가지 않는다.
- **10.** 세션 밖에서 읽는 길은 control plane `/api/v1/sessions/{id}/work/...`(사이드카 `/manager-work-db/work/...`)이고 읽기는 수동적이다 — 매니저 작업 DB 가 없는 타입은 501, 없는 세션과 남의 테넌트 세션은 404 다(AC-K2). 그 계약은 `manager-work-system.md` 가 정한다.

- **검증 방법**: 제출된 `codex-manager` pod spec 에서 PVC 가 자기 슬롯 하나이고, 주 컨테이너는 subPath `auth`, 사이드카는 subPath `db`, `slot-init` 만 슬롯 전체를 마운트함을 확인한다(`control-plane/test/codex_orchestrator_test.go`). 매니저 작업 DB MCP 단위 테스트로 옵트인 없는 사이드카의 `tools/list` 에 raw 가 없고 raw 호출이 스위치 이름과 함께 거절되는 것, `debug` 아닌 값이 오류인 것, 옵트인된 사이드카에서도 모니터 레인에는 raw 가 서지 않고 거절되며 부모 레인·단일 레인에는 서는 것, 옵트인된 사이드카에서 `raw_exec` → `raw_query` 왕복, SQLite 오류가 `isError`, 행 상한과 `truncated`, 늦게 생긴 디렉터리를 다음 호출이 여는 것, `/manager-work-db/mcp` 밖의 요청은 K3s MCP 프록시로 가는 것을 확인한다(`data-plane/cmd/agent/manager_work_db_mcp_test.go`). 제출된 pod spec 에서 그 스위치가 사이드카에만, ConfigMap 키 참조(optional)로 붙음을 확인한다(`control-plane/internal/adapter/k8s/manager_work_db_test.go`). 세션 밖 읽기는 `control-plane/internal/api/work_test.go` 가 확인한다.

### AC-N5 완료 조건

> AC-N5: 권한 — control plane은 PVC·Lease만, 세션은 자기 슬롯만

- **1.** control plane Role 은 이미 가진 `persistentvolumeclaims` create/get/list/watch 와 `leases` 전체 동사로 풀을 다룬다 — 새 권한이 없다.
- **2.** 세션 파드는 자기 슬롯 PVC 하나만 마운트하고, 다른 슬롯에 닿는 Kubernetes 자격 증명을 받지 않는다(타입별 SA 권한은 바뀌지 않는다).
- **3.** 슬롯의 로그인 파일은 그 세션의 주 컨테이너가 읽을 수 있다 — 프록시로 숨기지 않는다. 세션 안 에이전트가 그 계정의 토큰을 읽을 수 있다는 것이 이 풀의 알려진 대가다.

- **검증 방법**: 제출된 pod spec 에 PVC 볼륨이 자기 슬롯 하나뿐임을 확인한다. `deploy/base/rbac.yaml` 이 바뀌지 않음을 확인한다.
