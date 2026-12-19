# 테스트 문서: 세션 워크로드 — 인터랙티브 쉘

## 검증 대상 AC
- AC-D1: 세션 워크로드 = 인터랙티브 쉘 프로세스 (PRD: 세션 워크로드 — 인터랙티브 쉘)
- AC-D2: write = 쉘 입력(stdin) (PRD: 세션 워크로드 — 인터랙티브 쉘)
- AC-D3: read = 쉘 출력(stdout/stderr) (PRD: 세션 워크로드 — 인터랙티브 쉘)
- AC-D4: 보존 대상 상태 = 홈 디렉터리 파일 + 누적 출력 (복원은 새 쉘) (PRD: 세션 워크로드 — 인터랙티브 쉘)
- AC-D5: 유휴 판정 = 클라이언트 쉘 I/O 부재 (PRD: 세션 워크로드 — 인터랙티브 쉘)

## 검증 대상 제약

- C4: 워크로드는 플랫폼과 클러스터를 건드리지 못한다 ([제약 문서](../constraints.md))

## 상시 검사

- C4: CI 단위 테스트 `control-plane/test/client_orchestrator_test.go`(`TestClientOrchestrator_ShellPodMountsArchivableStateRoot`) — 셸 컨테이너가 non-root·권한 상승 불가·capability 전부 제거·seccomp `RuntimeDefault`

## 테스트 시나리오

### 시나리오 1: pod 안에 인터랙티브 쉘 1개 기동
- **사전 조건**: 세션 생성 API 호출로 새 세션 1개, 대상 pod가 Ready
- **실행 단계**: (a) 세션 pod 안의 프로세스 목록 조회 → (b) control plane 프로세스 목록 조회
- **기대 결과**: pod 안에 PTY에 연결된 쉘 프로세스(기본 `/bin/bash`)가 정확히 1개 존재. control plane에는 쉘 프로세스 없음
- **검증 AC**: AC-D1

### 시나리오 2: write로 명령 실행 후 read로 출력 회수
- **사전 조건**: active 세션 1개
- **실행 단계**: `payload="echo hello\n"`로 write → 잠시 후 read(`offset=0`)
- **기대 결과**: write는 명령 완료를 기다리지 않고 즉시 반환. read 응답 `payload`에 `hello` 포함, 응답에 다음 read용 `nextOffset` 커서 발급. 발급된 `nextOffset`으로 곧바로 재-read하면 (새 출력이 없는 한) 빈 `payload`
- **검증 AC**: AC-D2, AC-D3

### 시나리오 3: read는 offset 커서 기반 델타·offset=0은 전체(비파괴적)
- **사전 조건**: active 세션 1개
- **실행 단계**: `echo A` 실행을 write → read(`offset=0`, 1회차) → `echo B` 실행을 write → 1회차가 발급한 `nextOffset`으로 read(2회차) → read(`offset=0`, 3회차)
- **기대 결과**: 1회차 read에 `A` 포함 + `nextOffset` 발급. 2회차 read(커서 이후 델타)에는 `B`만 포함되고 `A`는 미포함. 3회차 read(`offset=0`)에는 `A`와 `B`가 실행 순서대로 **모두** 포함 — 서버는 출력을 버리지 않으므로 `offset=0` 재조회는 언제나 전체 누적 출력(비파괴적)
- **검증 AC**: AC-D3

### 시나리오 4: 복원 후 홈 디렉터리 파일 보존 · 새 쉘 기동(구체 마커) + 커서 연속성
> *2026-11-01 개정* — AC-D4가 「쉘 프로세스 트리 보존(CRIU)」에서 「홈 디렉터리 파일 + 누적 출력 보존, 복원은 새 쉘」로 바뀌면서 기대 결과를 뒤집었다. 이전 판은 `echo $MARKER`가 `42`, `pwd`가 `/tmp`를 돌려주기를 기대했다. 시나리오 번호는 e2e 매핑(`./e2e.md`) 식별자라 유지한다.
- **사전 조건**: active 세션에 `echo 42 > ~/marker.txt\n`, `export MARKER=42\n`, `cd /tmp\n`를 write하여 홈 디렉터리 파일과 프로세스 상태를 함께 세팅. 동결 직전 read로 `nextOffset` 커서를 확보(`cursorBefore`). 이 세션 타입의 아카이브 게이트(`SHELL_ARCHIVE_ENABLED`)가 켜져 있음
- **실행 단계**: 세션 동결(integration은 `Service.Snapshot` 직접 호출, deploy e2e는 제품 HTTP snapshot endpoint 호출) → 이후 접근으로 아카이브 복원(AC-B2) → `cat ~/marker.txt\n`·`echo "[$MARKER]"\n`·`pwd\n`를 write → (a) `cursorBefore`로 read, (b) `offset=0`으로 read
- **기대 결과**: (a) `cursorBefore` 델타 read에 `42`(홈 디렉터리 파일이 같은 내용으로 보존)와 `[]`(환경 변수는 보존되지 않음), 그리고 홈 디렉터리 경로(`pwd` — cwd는 보존되지 않고 새 쉘이 홈에서 시작)가 포함된다 — 이는 AC-B3(무결성)의 구체 마커 검증이다. 동시에 아카이브에 담겨 새 쉘 기동 전에 preload된 scrollback에서 복원 전 커서가 여전히 유효하다는 **커서 연속성**을 입증하며, 델타에는 동결 이전 입력이 재전송되지 않는다. (b) `offset=0` read에는 동결 전 입력 에코와 복원 후 출력이 실행 순서대로 모두 포함(비파괴적 전체 이력)
- **구현**: `control-plane/test/integration_test.go`의 `TestScenario4_ShellArchiveIntegrity`는 `SHELL_ARCHIVE_ENABLED=1`과 cluster가 준비된 경우 실행하고, kind SUT에서는 `control-plane/test/e2e_d4_process_tree_test.go`의 `TestShellArchive_HomeFilesSurviveAndTheShellStartsFresh`가 제품 snapshot endpoint를 통해 동결→복원을 건넌 마커를 단언한다 — 홈 디렉터리 파일(`~/d4marker.txt`)이 복원되고, 환경 변수(`$D4MARK`)는 비어 있으며, `pwd`가 `/session/state/home`이고, 동결 전 커서의 델타에 동결 전 출력이 섞이지 않으며, `offset=0`이 전체 이력을 반환한다(테스트는 위 단계의 `marker.txt`·`MARKER` 대신 이 이름을 쓴다). 커서 연속성의 나머지 절반은 AC-B3의 `e2e_b3_restore_integrity_test.go`가 소유한다. 아카이브 형식·복원 경로의 단위 검증은 data plane의 상태 아카이브 테스트가 갖는다
- **검증 AC**: AC-D4 (AC-B3 구체화)

### 시나리오 5: 유휴 판정은 클라이언트 I/O 기준
- **사전 조건**: active 세션 1개
- **실행 단계**: (a) write 없이 read만 호출 후 `lastAccess` 확인 → (b) read/write 없이 쉘이 자체 출력만 내는 상태(예: 백그라운드 로그 루프)로 두고 `lastAccess` 확인
- **기대 결과**: (a) read만으로도 `lastAccess`가 현재 시각으로 갱신됨. (b) 클라이언트 I/O가 없으면 쉘 자체 출력과 무관하게 `lastAccess`가 갱신되지 않아 유휴 카운트가 진행됨
- **검증 AC**: AC-D5

> 비고: 바쁜 포그라운드 작업 중 유휴 도달 시의 스냅샷 트리거는 AC-B1의 트리거 정책 확정 후 별도 시나리오로 추가한다(`../doc-tracker/`의 열린 항목 참고). *2026-11-01*: 개정된 AC-D4에서 그런 동결은 실행 중인 작업을 **중단시킨다**(프로세스는 복원되지 않는다) — 시나리오를 세울 때 기대 결과는 「작업이 이어진다」가 아니라 정책이 정한 동결 여부와 그 작업 유실의 표시다.


## AC 별 완료 조건

> [PRD](../prd/shell-workload.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 본문과 설계 노트·개정 단락을 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지 않는다. 정리 전
> 원문과 미해결 항목(바쁜 쉘을 동결해도 되는가, 누적 버퍼의 상한)은 [PRD 이력](../prd/history/shell-workload.md)에 있다. 이 절에는
> `검증 AC` 줄이 없어 커버 집계에 들어가지 않는다.

### AC-D1 완료 조건

> AC-D1: 세션 워크로드 = 인터랙티브 쉘 프로세스

- **1.** `workloadType` 을 생략한 세션은 `shell` 이다(AC-E1).
- **2.** pod 가 Ready 가 되면 그 안에서 정확히 하나의 인터랙티브 쉘이 PTY(pseudo-terminal)에 연결되어 기동된다. 기본 쉘은 `/bin/bash` 이고 `DATA_PLANE_SHELL` 환경 변수로 바꿀 수 있다.
- **3.** 이 쉘 프로세스와 그 자식 프로세스 트리가 세션 워크로드의 전부다. control plane 은 쉘을 직접 실행하지 않고 pod 오케스트레이션만 한다(AC-A1).

- **검증 방법**: 세션 생성 → pod Ready 후 해당 pod 안에 PTY 에 연결된 쉘 프로세스가 정확히 1개 존재함을 확인한다. control plane 프로세스에는 쉘이 없음을 확인한다.

### AC-D2 완료 조건

> AC-D2: write = 쉘 입력(stdin)

- **1.** `POST /sessions/{id}/write` 의 `payload` 는 대상 세션 쉘의 stdin(PTY master)에 그대로 주입된다. 개행이 포함된 입력은 쉘이 명령으로 해석·실행한다.
- **2.** write 는 입력을 전달하고 즉시 반환한다 — 명령 완료나 출력 수집을 기다리지 않는다(출력은 AC-D3 의 read 로 회수).
- **3.** 동결이 진행되는 동안 write 는 거부된다(AC-D4 4번).

- **검증 방법**: active 세션에 `payload="echo hello\n"` 로 write 후 read(`offset=0`)하면 출력에 `hello` 가 포함됨을 확인한다. write 가 명령 실행 완료를 기다리지 않고 반환함을 확인한다.

### AC-D3 완료 조건

> AC-D3: read = 쉘 출력(stdout/stderr), offset 커서 기반 델타

- **1.** `POST /sessions/{id}/read` 는 요청의 `offset`(직전 read 응답이 발급한 `nextOffset`, 생략 시 0) 이후에 쉘 PTY 에 누적된 출력(stdout·stderr 병합)을 순서 보존하여 `payload` 로 반환하고, 다음 read 에 쓸 `nextOffset`(현재 누적 길이)을 함께 발급한다.
- **2.** read 는 비파괴적이다 — 서버는 어떤 출력도 버리지 않으므로 `offset=0` 은 언제든 세션 시작 이후 전체 출력이고, 같은 `offset` 으로 여러 번 read 하면 같은 구간이 반복 반환된다.
- **3.** `offset` 이 현재 누적 길이보다 크면 빈 `payload` 와 현재 누적 길이의 `nextOffset` 을 반환한다. 아직 출력이 없으면 빈 `payload` 다.
- **4.** 동결·복원(AC-B2·AC-D4)을 거친 세션에서 복원 전 발급된 `nextOffset` 은 유효하다 — 동결이 scrollback 을 홈 디렉터리 파일과 같은 아카이브에 담고, 복원이 새 쉘을 기동하기 전에 같은 바이트열로 preload 하며, 복원된 쉘의 새 출력은 그 뒤에 이어 붙는다. 복원 전 커서로 read 하면 델타만, `offset=0` 은 동결 전·후 전체 이력이다.
- **5.** 컨테이너 재시작(RestartPolicy Always)은 빈 버퍼의 새 에이전트로 시작한다 — 복원은 이어지고 재시작은 이어지지 않는다.

- **검증 방법**: 여러 명령을 write 한 뒤 read(`offset=0`)하면 모든 명령의 출력이 실행 순서대로 전부 포함됨을 확인한다. 그 응답의 `nextOffset` 으로 곧바로 다시 read 하면 (새 출력이 없는 한) 빈 `payload` 가 반환되고, 그 사이 새 명령을 write 했다면 커서 이후의 신규 출력만 반환됨을 확인한다. `offset=0` 재조회는 여전히 전체 출력을 반환함을 확인한다(비파괴성). 복원 뒤 커서 연속성은 AC-D4 검증이 확인한다.

### AC-D4 완료 조건

> AC-D4: 보존 대상 상태 = 홈 디렉터리 파일 + 누적 출력 (복원은 새 쉘)

- **1.** 동결 때 쉘의 홈 디렉터리(`$SHELL_STATE_DIR/home`, pod 안에서는 `/session/state/home`) 아래 파일과 누적 출력(scrollback)을 파일시스템 아카이브에 담아 외부 스토리지에 저장하고 pod 를 회수한다. 복원(AC-B2) 때 새 pod 에 그 홈을 전개하고 scrollback 을 preload 한 뒤 새 쉘을 홈 디렉터리에서 기동한다.
- **2.** **보존되는 것**: 홈 디렉터리 아래의 파일·디렉터리와 그 내용, 누적 출력 이력(AC-D3 4번).
- **3.** **보존되지 않는 것**: 실행 중이던 프로세스(포그라운드·백그라운드 모두), `export` 한 환경 변수, 현재 작업 디렉터리(복원 쉘은 홈에서 시작), 쉘 변수·함수·alias, 열린 파일 디스크립터, 홈 디렉터리 밖의 파일(`/tmp` 등). 홈 안의 쉘 시작 파일(예: `~/.bashrc`)은 파일로서 보존되므로 새 쉘이 그것을 읽어 재구성하는 설정은 다시 적용된다.
- **4.** **동결 중 일관성**: 동결이 진행되는 동안 쉘 프로세스 트리는 일시정지(SIGSTOP)되고 write 는 거부된다. 동결이 중단(abort)되면 프로세스 트리를 재개(SIGCONT)하고 write 를 다시 받는다. 트랜잭션은 다른 타입과 같은 generation 펜스(prepare → committing → 회수, 실패 시 abort)를 따른다.
- **5.** **게이트**: 아카이브는 `SHELL_ARCHIVE_ENABLED=true` 로 명시적으로 허용해야 한다(코드 기본 `false`, 프로덕션 base·kind e2e 오버레이는 `true`). 비활성이면 리퍼는 세션을 live 로 두고 명시적 snapshot 요청은 service unavailable 로 거부되며 pod 는 유지된다.

- **검증 방법**: 동결 전 세션에서 `echo 42 > ~/marker.txt`, `export MARKER=42`, `cd /tmp` 를 write 하고 read 로 `nextOffset` 을 확보 → 스냅샷 → 복원 후 `cat ~/marker.txt; echo "[$MARKER]"; pwd` 를 write·read 하여 (a) `42` 가 반환되고(홈 디렉터리 파일 보존), (b) `[]` 가 반환되며(환경 변수 비보존), (c) `pwd` 가 홈 디렉터리를 가리킴(cwd 비보존 — 새 쉘)을 확인한다. 동결 전 커서로 read 하면 델타만, `offset=0` 은 동결 전·후 전체 이력을 반환함을 확인한다. 게이트 off 에서는 snapshot 이 거부되고 pod 가 남음을 확인한다.

### AC-D5 완료 조건

> AC-D5: 유휴 판정 = 클라이언트 쉘 I/O 부재

- **1.** `lastAccess`(AC-B1)는 그 세션에 대한 마지막 read 또는 write 시점이다.
- **2.** 쉘이 클라이언트 입력 없이 스스로 내는 출력(예: 백그라운드 작업 로그)은 `lastAccess` 를 갱신하지 않는다.
- **3.** 실행 중인 작업이 있어도 60분 클라이언트 유휴가 되면 동결 대상이고, 동결은 실행 중인 작업을 보존하지 않는다(AC-D4 3번).

- **검증 방법**: write 없이 read 만 반복해도 `lastAccess` 가 갱신됨을 확인한다. 반대로 read/write 없이 쉘이 자체 출력만 내는 상황에서는 `lastAccess` 가 갱신되지 않아 유휴 카운트가 진행됨을 확인한다.
