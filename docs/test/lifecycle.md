# 테스트 문서: 세션 라이프사이클 & 워크로드별 스냅샷

## 검증 대상 AC
- AC-B1: 60분 유휴 후 스냅샷 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)
- AC-B2: 스냅샷 복원 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)
- AC-B3: 스냅샷·복원 무결성 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)
- AC-B4: 삭제된 세션 복원 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)
- AC-B5: 파드 종료 시 자동 아카이브 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)
- AC-B7: 세션 메모리 등급 — 생성 때 골라 배수로 정하고, 복원할 때만 바꾼다 (PRD: 세션 라이프사이클 & 워크로드별 스냅샷)

## 검증 대상 제약

- C2: 이미 쓰인 데이터는 새 이미지가 읽는다 ([제약 문서](../constraints.md))

## 상시 검사

- C2: CI 단위 테스트 `stored_format_test.go` — 옛 이미지가 쓴 픽스처(`testdata/formats/`)를 새 코드가 읽는지 단언한다. 세션 ConfigMap JSON(`control-plane/internal/adapter/configmap/`), S3 매니페스트·아카이브 키(`control-plane/internal/session/`, `control-plane/internal/adapter/checkpointstore/`), 레포 접근 허용목록 SQLite(`control-plane/internal/repoaccess/`), 상태 아카이브 tar·인증 풀 슬롯의 매니저 작업 DB(`data-plane/cmd/agent/`)

## 테스트 시나리오

### 시나리오 1: 60분 유휴 도달 시 스냅샷 (경계값 포함)
- **사전 조건**: active 세션 1개 존재, 유휴 타이머 측정 기준이 설정됨
- **실행 단계**: (a) 세션을 59분간 미사용 후 상태 확인 → (b) Claude 세션에는 passive output SSE를 열고 keepalive만 전달 → (c) 추가로 1분 더 미사용(누적 60분) 후 상태 확인
- **기대 결과**: 59분 시점에는 동결되지 않음. passive stream의 output/reset/keepalive 신호 자체는 `lastAccess`를 touch하지 않아 60분 시점에는 workload별 filesystem archive snapshot(*2026-11-01*: 모든 타입 공통 — 보존 대상만 `shell`=홈 디렉터리+scrollback, `claude-code`=workspace·HOME·대화+scrollback, 게이트 타입(`minimax-code`)=그것+공유 볼륨) 생성 + 상태 `snapshot` 전이 + pod 회수. reset 뒤 read(0) reconciliation을 실제 호출하면 일반 read 활동이므로 이 시나리오의 “미사용” 조건이 깨진다. 해당 workload의 snapshot gate가 꺼져 있으면 reaper는 대상을 skip/log하고 live pod를 보존하며, 명시적 Snapshot 호출은 unavailable 오류를 반환
- **검증 AC**: AC-B1

### 시나리오 2: 스냅샷 세션 접근 시 복원
- **사전 조건**: `snapshot` 상태 세션 1개 존재
- **실행 단계**: 해당 세션에 명시적 read(또는 write/전환) 요청 — passive stream은 복원 접근에서 제외
- **기대 결과**: workload별 archive 복원(모든 타입 filesystem archive, 복원 대상 pod는 `session-platform.dev/restore-archive` 주석을 가짐)으로 새 pod에 상태 복원, 상태 `active` 전이, 정상 응답
- **검증 AC**: AC-B2

### 시나리오 3: 복원 후 상태 무결성
- **사전 조건**: active 세션에 workload별 마커 상태(`shell`=홈 디렉터리 파일/output cursor — *2026-11-01 개정*, 이전 판은 인메모리 변수/cwd, `claude-code`=대화 기록/workspace/output cursor, 게이트 타입(`minimax-code`)=그것+공유 볼륨 파일) 세팅
- **실행 단계**: 세션 동결(스냅샷) → 이후 접근으로 복원 → 마커 상태 조회
- **기대 결과**: 동결 직전 마커 상태가 손실 없이 동일하게 보존됨. `shell`은 보존 대상이 아닌 환경 변수·cwd가 이어지지 않는 것(새 쉘)까지가 기대 결과다(AC-D4)
- **검증 AC**: AC-B3
- **구체 마커 구현**: `shell`의 홈 디렉터리 파일 보존·환경 변수/cwd 비보존·커서 왕복은 T-쉘워크로드 시나리오 4와 `TestScenario4_ShellArchiveIntegrity`(integration)·`TestShellArchive_HomeFilesSurviveAndTheShellStartsFresh`(배포 e2e)가 검증한다. 게이트 타입의 공유 볼륨 왕복은 T-승인게이트 시나리오 6이 검증한다. `claude-code`의 workspace·CLI home·resume flag·bounded scrollback·pre-snapshot cursor 왕복은 T-클로드코드 시나리오 6·8·9와 data-plane archive/control-plane transaction 단위 테스트가 검증한다. 실제 provider API를 호출하는 Claude 배포 smoke는 별도 opt-in 범위다.

### 시나리오 4: stream 단절이 snapshot을 자동 복원하지 않음
- **사전 조건**: workspace가 passive SSE를 보고 있는 Claude 세션과 동결 가능한 시계
- **실행 단계**: 60분 유휴 snapshot으로 pod 회수·SSE 단절 → SPA `onerror`와 후속 API 호출 관찰
- **기대 결과**: SPA가 native EventSource를 즉시 close하고 GET session으로 `snapshot`을 확인한 뒤 자동 stream/read 재시도를 하지 않음. Restore 화면으로 이동하며 사용자가 명시적으로 복원하기 전에는 새 pod가 생기지 않음
- **검증 AC**: AC-B1, AC-B2 (보조 AC-E3)

### 시나리오 5: 삭제된 세션을 id로 복원
- **사전 조건**: 아카이브 게이트가 켜진 타입(`shell`)의 active 세션 1개, 누적 출력에 마커 줄이 있음
- **실행 단계**: 세션 동결(`POST /snapshot`) → 삭제(`DELETE`) → 조회가 404인 것 확인 → `POST /sessions/{id}/recover` → 같은 id로 다시 recover → 한 번도 동결되지 않은 id로 recover
- **기대 결과**: 첫 recover가 200으로 **같은 id·이름**의 `active` 세션을 **동결 전과 다른 pod** 위에 돌려주고, 뒤이은 조회도 같다. offset 0 read가 동결 전 마커 줄을 포함한다(누적 출력 보존). 살아 있는 id의 recover는 409, 매니페스트가 없는 id는 404다
- **검증 AC**: AC-B4 (보조 AC-B2, AC-B3)
- **단위 수준 보조 검증**: 테넌트 범위(다른 테넌트 404 · 좁혀진 타입 403 · 운영자 허용)는 `control-plane/internal/api/recover_test.go`, 매니페스트 쓰기 실패 시 동결 롤백·게이트 꺼짐 503·거부 시 무기록은 `control-plane/internal/service/recover_test.go`, 매니페스트 키·버전·403과 404 구분은 `control-plane/internal/adapter/checkpointstore/manifest_test.go`가 검증한다.

### 시나리오 6: 파드 종료 시 자동 아카이브와 채택
- **사전 조건**: 아카이브 게이트와 자동 아카이브(`AUTO_ARCHIVE_ENABLED`)가 켜진 배포. 타입별(`shell`·`claude-code`·`minimax-code`) active 세션, 누적 출력에 마커 줄, 작업 디렉터리(홈)에 마커 파일. `claude-code`는 오래 도는 턴 하나와 대기 프롬프트 하나
- **실행 단계**: (a) control plane을 거치지 않고 세션 파드를 지운다(스팟 회수·노드 비우기와 같은 경로) → 파드가 사라진 뒤 read (b) 다른 세션을 `POST /snapshot`으로 동결한 뒤 그 세션의 아카이브 키(`sessions/<id>/checkpoint.tar`)와 `writer`를 확인 (c) 세 번째 세션을 `DELETE`로 지운 뒤 `POST /recover` (d) 자동 아카이브를 올릴 수 없는 세션(업로드 실패)의 파드를 지운 뒤 read
- **기대 결과**: (a) read가 200이고 세션이 **지우기 전과 다른 파드** 위의 `active`이며, 지우기 전 누적 출력 마커와 파일이 그대로다. `claude-code`는 진행 중이던 턴이 `status=canceled`로 끝나 있고 대기 프롬프트는 실행되지 않았으며 그 사실이 출력에 한 줄 남는다. `minimax-code`는 헬퍼 파드가 업로드를 중계한 뒤 사라진다 (b) 키의 `writer`가 동결의 세대(`generation:…`)다 — 동결로 회수된 파드는 자동 아카이브를 올리지 않는다. 세션마다 아카이브 객체는 하나다 (c) recover가 지우기 직전 상태로 `active`가 된다 — 한 번도 동결되지 않은 세션이어도 같다 (d) 키에 이전 동결이 남아 있어도 채택하지 않고 404이며 레코드가 지워진다(AC-C5)
- **검증 AC**: AC-B5 (보조 AC-B2, AC-B3, AC-B4, AC-C5)
- **단위 수준 보조 검증**: URL 전달·1시간 이하 갱신·10분 재전달, 채택과 정리, 이전 동결이 남은 키의 채택 거부, 리퍼의 채택, 동결 확정 시 URL 회수, 삭제 세션의 `writer`에 따른 복원 선택은 `control-plane/internal/service/auto_archive_test.go`, 세션당 키·`writer` 읽기(404와 403 구분)·2시간 미만 자격 거부·`writer` 헤더를 덮는 체크섬 없는 서명은 `control-plane/internal/adapter/checkpointstore/auto_archive_test.go`, 동결의 세션 키·세대 `writer`와 덮어쓰인 아카이브 복원(경고)은 `control-plane/internal/adapter/archive/agent_checkpointer_test.go`, 다른 주소 URL·메타데이터 밖 헤더 거부·`writer` 헤더 전달·`shell` 업로드 후 복원·URL 없음/회수됨/복원 전 건너뜀·턴 중단과 대기 프롬프트 폐기·헬퍼 중계와 대기는 `data-plane/cmd/agent/auto_archive_test.go`, 파드의 env·preStop·유예 시간은 통합 `control-plane/test/auto_archive_orchestrator_test.go`가 검증한다.


### 시나리오 8: 생성 시 메모리 등급 선택과 복원할 때의 등급 변경
- **사전 조건**: 등급 목록(`1`·`2`·`4`·`8`·`16`·`32`)을 아는 control plane 배포. 고메모리 배치 설정(`SESSION_HIGH_MEMORY_NODE_SELECTOR`·`SESSION_HIGH_MEMORY_TOLERATIONS`)이 켜진 배포와 꺼진 배포를 각각 쓴다
- **실행 단계**: (a) `memoryMultiplier` 를 생략한 생성(`codex-manager` 와 `shell` 타입) → (b) 등급 1·2·4·8·16·32 를 명시한 생성 → (c) 목록 밖 값(0·3·5)으로 생성 → (d) 등급 2 인 세션을 `snapshot` 으로 동결한 뒤 `POST /sessions/{id}/switch` 에 다른 등급을 실어 복원 → (e) 파드를 가진 세션에 다른 등급으로 switch·recover → (f) 옛 `doubleMemory` 플래그만 든 레코드를 읽기
- **기대 결과**: (a) `codex-manager` 는 등급 2, `shell` 은 등급 1 로 뜬다 — 생략은 타입 기본값이다 (b) 명시한 등급이 그대로 응답·레코드·파드에 실리고, 등급 2 이상이면 파드가 고메모리 노드 선택자·toleration 을 갖고 등급 1 의 세션은 그렇지 않다 (c) 400 이고 파드가 생기지 않는다 (d) `snapshot` 세션은 등급을 바꿔 복원할 수 있고 그 등급이 응답에 있으며 다음 복원에도 남는다 (e) 422 이고 그 세션의 등급·파드는 그대로다 (f) 옛 `doubleMemory` 레코드는 등급 2 로 읽힌다
- **검증 AC**: AC-B7
- **단위 수준 보조 검증**: `control-plane/internal/api/memory_test.go`(생략·명시·타입 기본값·목록 밖 값 400 과 파드 미생성 · 살아 있는 세션의 다른 등급 422), `control-plane/internal/session/memory_test.go`(등급 저장·타입 기본값·옛 `doubleMemory` 이관), `control-plane/cmd/control-plane/memory_placement_test.go`(노드 선택자·toleration 파싱), `control-plane/test/client_orchestrator_test.go`(등급 2 이상 파드의 노드 선택자·toleration 부착)

## AC 별 완료 조건

> [PRD](../prd/lifecycle.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 머리의 범위 단락과 본문·날짜별 개정을 지금의 계약으로 접어 처음 번호를 매겼다. 번호는 바꾸지
> 않는다. 정리 전 원문, 퇴역한 요구사항 ②(CRIU), 결정의 근거는 [PRD 이력](../prd/history/lifecycle.md)에 있다. 이 절에는 `검증 AC`
> 줄이 없어 커버 집계에 들어가지 않는다.

### AC-B1 완료 조건

> AC-B1: 60분 유휴 후 스냅샷

- **1.** 동결·복원 메커니즘은 모든 워크로드 타입이 같다 — 에이전트가 세션의 상태 디렉터리와 누적 출력(scrollback)을 파일시스템 아카이브로 내보내고, control plane 이 generation 펜스 트랜잭션(prepare → committing → 회수, 실패 시 abort)으로 외부 스토리지에 중계한다. 유휴 한계·상태 전이·pod 회수 등 타이밍과 관측 가능한 계약은 모든 타입이 같다.
- **2.** 타입별로 다른 것은 아카이브의 내용과 게이트뿐이다 — `shell` 은 홈 디렉터리 파일 + scrollback(AC-D4, `SHELL_ARCHIVE_ENABLED`), `claude-code`·`minimax-code` 는 작업 디렉터리·HOME·대화 기록 + scrollback(AC-E5·AC-G4, 각자의 게이트), 게이트를 쓰는 타입은 거기에 세션 공유 볼륨 내용이 더해지고 헬퍼 보조 파드를 함께 회수한다(AC-F4·F5).
- **3.** 게이트가 꺼진 타입은 동결할 수 없다 — 리퍼는 세션을 live 로 두고 명시적 snapshot 은 service unavailable 로 거부된다.
- **4.** 「마지막 read/write」는 마지막 클라이언트 workload I/O 다 — `shell` 은 쉘 read/write(AC-D5), 에이전트 타입은 state-branched output read 와 prompt write(AC-E2/E3). 게이트를 쓰는 타입은 승인 대기가 진행되는 동안 클라이언트 I/O 가 없어도 `lastAccess` 를 갱신해 유휴 카운트를 멈춘다(AC-F3).
- **5.** passive SSE 연결·output/reset event·comment keepalive 는 상태를 바꾸거나 `lastAccess` 를 touch 하지 않으며 활동이 아니다. reset 뒤 전체 replay 를 위한 `POST /read` 는 일반 workload read 이므로 활동으로 세고 idle 을 승격할 수 있다.
- **6.** `shell` 은 동결이 진행되는 동안 쉘 프로세스 트리를 일시정지(SIGSTOP)하고 write 를 거부하며, 동결이 중단되면 재개(SIGCONT)한다.
- **7.** 명시적 동결 `POST /sessions/{id}/snapshot` 은 생성·복원처럼 호출자의 요청과 분리되어 자체 상한(15분) 안에서 끝까지 진행한다. 에이전트는 실행 중인 턴을 최대 5분 기다린 뒤 상태 전체를 내보낸다. 먼저 포기한 호출자는 Get·List 로 `snapshot` 이 된 것을 확인하고, 실패한 회차는 control plane 이 로그로 남긴다.

- **검증 방법**: 세션을 60분간 미사용으로 두면 스냅샷이 생성되고 상태가 `snapshot` 으로 바뀌며 pod 가 회수됨을 확인한다. 경계값(예: 59분)에서는 동결되지 않으며 output 없는 SSE keepalive 만으로 동결이 영구 차단되지 않음을 확인한다. snapshot 으로 stream 이 끊긴 뒤 SPA 가 자동 read/stream 으로 즉시 복원하지 않고 Restore 화면으로 이동하는지도 확인한다.

### AC-B2 완료 조건

> AC-B2: 스냅샷 복원

- **1.** `snapshot` 세션에 read/write/전환으로 접근하면 새 pod 에 아카이브를 전개하고 세션을 `active` 로 전이한다. 복원 대상 pod 에는 `session-platform.dev/restore-archive` 주석이 붙는다.
- **2.** `shell` 은 홈 디렉터리를 전개하고 scrollback 을 preload 한 뒤 그 홈에서 새 쉘을 기동한다(AC-D4). 에이전트 타입은 작업 디렉터리·HOME 을 전개한다(AC-E5).
- **3.** 게이트를 쓰는 타입은 새 헬퍼 보조 파드와 그 라운드의 새 공유 볼륨을 세우고 아카이브의 공유 볼륨 내용을 그 볼륨에 전개한다(AC-F4·F5).

- **검증 방법**: `snapshot` 세션 접근 시 복원이 수행되어 `active` 로 전이되고 응답 가능 상태가 됨을 확인한다.

### AC-B3 완료 조건

> AC-B3: 스냅샷·복원 무결성

- **1.** `shell` 은 홈 디렉터리 파일과 누적 출력 버퍼를 보존한다(AC-D4). 환경 변수·cwd·쉘 변수·실행 중인 프로세스·열린 FD 는 보존되지 않는다 — 복원 쉘은 새 쉘이다.
- **2.** `claude-code` 는 대화 기록·작업 디렉터리·누적 출력 버퍼를 보존한다(AC-E5).
- **3.** 게이트를 쓰는 타입은 거기에 세션 전용 공유 볼륨의 내용을 더해 보존한다(AC-F5).
- **4.** 모든 타입에서 복원 뒤 보존 대상 위에서 이어지고, 동결 전에 발급된 커서가 유효하다.

- **검증 방법**: `shell` 은 동결 전 홈 디렉터리 파일·scrollback cursor 를(그리고 환경 변수·cwd 가 이어지지 않음을), `claude-code` 는 대화 기록·작업 디렉터리·bounded output 과 cursor 를, 게이트를 쓰는 타입은 거기에 더해 공유 볼륨의 파일을 마커로 세팅 → 타입별 스냅샷 → 복원 후 동일 상태가 유지되는지 확인한다.

### AC-B4 완료 조건

> AC-B4: 삭제된 세션 복원

- **1.** 동결이 커밋될 때마다 control plane 은 아카이브와 같은 외부 스토리지에 세션의 매니페스트(세션 id·이름·워크로드 타입·모델·플러그인·추론 수준·메모리 등급(`memoryMultiplier`)·소속 테넌트·생성 시각과 방금 커밋한 아카이브 참조)를 세션 id 하나에 하나씩 덮어써 남긴다. 매니페스트를 쓰지 못한 동결은 아카이브 실패와 똑같이 롤백된다 — 커밋된 동결은 언제나 복원할 수 있다.
- **2.** 세션 레코드(ConfigMap)가 삭제(AC-A3)나 pod 유실 정리(AC-C5)로 사라져도 `POST /sessions/{id}/recover` 가 그 세션을 같은 id 로 되살린다 — 매니페스트로 `snapshot` 레코드를 다시 세운 뒤 AC-B2 와 같은 경로로 새 pod 에 아카이브를 전개하고 `active` 로 돌려준다.
- **3.** 되살아나는 것은 마지막 아카이브의 상태다 — 자동 아카이브(AC-B5)가 없으면 마지막으로 동결된 시점이고, 그 뒤의 작업은 돌아오지 않는다.
- **4.** 같은 id 의 세션이 아직 돌고 있으면 409(8번), 매니페스트가 없는 id 는 404 다. 매니페스트 이전에 사라진 세션의 아카이브는 메타데이터가 없어 복원 대상이 아니다.
- **5.** 호출자 범위는 AC-K2 를 따른다 — 테넌트 호출자는 매니페스트의 소속이 자기 테넌트인 세션만 복원하고, 다른 테넌트·무소속 세션의 id 는 없는 id 와 똑같이 404 다. 복원은 pod 를 세우므로 AC-K3 처럼 소속 테넌트가 지금도 그 워크로드 타입을 허용받아야 한다(아니면 403). 운영자는 모든 세션을 복원한다.
- **6.** 그 타입의 아카이브 게이트가 꺼져 있거나 외부 스토리지가 없는 배포는 503 이며 아무것도 쓰지 않는다. 레코드를 다시 세운 뒤 복원이 실패하면(예: 로그인 슬롯 소진) 세션은 `snapshot` 으로 남고 다음 접근이 AC-B2 대로 복원을 다시 시도한다.
- **7.** 자동 아카이브가 켜진 배포에서는 `active`·`idle` 세션을 지울 때도 control plane 이 파드를 지우기 전에 매니페스트를 쓴다 — 마지막 동결 아카이브 참조는 두고, 지워질 파드가 올릴 자동 아카이브의 참조(`autoArchive`)를 더한다. 복원은 그 자동 아카이브가 실제로 올라와 있으면 그것을, 없으면 마지막 동결 아카이브를 전개하며, 둘 다 없는 id 만 404 다. 둘 중 무엇이 남았는지는 객체의 `writer` 로 가린다(AC-B5 2번).
- **8.** 레코드가 남아 있어도 그 워크로드 pod 가 확실히 사라졌고 레코드가 이미 가리키는 소속이 매니페스트와 같으면 복구는 그 레코드를 **제자리에** 되세운다 — 레코드는 그 세션 메타데이터의 유일한 사본이라, 먼저 지우고 복구하라는 요구는 복구에 필요한 것을 먼저 파괴하라는 말이기 때문이다. 아직 도는 세션, pod 존재를 읽지 못한 경우(AC-C5 3번), 다른 테넌트가 쥔 레코드는 그대로 409 이며 레코드는 손대지 않는다. 제자리 복구는 레코드가 더 이상 가리키지 않게 되기 전에 죽은 회차에서 살아남은 파드를 회수한다.

- **검증 방법**: 동결 → 삭제한 세션이 복원 호출로 같은 id·이름·타입·소속으로 `active` 가 되고 새 pod 위에서 동결 전 누적 출력이 이어짐을 확인한다. 살아 있는 id 는 409, 매니페스트가 없는 id·다른 테넌트의 id 는 404, 허용이 좁혀진 타입은 403 이며 거부된 호출 뒤에 레코드·pod 가 생기지 않음을 확인한다. 삭제한 세션이 자동 아카이브로 복원됨은 AC-B5 의 자동화가 확인한다. pod 를 잃어 레코드만 남은 세션이 같은 id·소속·설정으로 제자리 복구되고, 살아 있는 세션·상태를 읽지 못한 경우·다른 테넌트의 레코드는 409 로 거절되며 그 레코드가 그대로 남음을 확인한다. 자동화: Go 단위 `control-plane/internal/service/lost_pod_recover_test.go`(8번).

### AC-B5 완료 조건

> AC-B5: 파드 종료 시 자동 아카이브

- **1.** 계기는 워크로드 파드의 삭제 전부다 — 스팟 회수·노드 비우기의 eviction, control plane 밖에서의 삭제, 사용자의 세션 삭제(AC-A3). 파드는 종료 직전에 AC-B3 과 같은 아카이브를 외부 스토리지에 직접 올리고, control plane 이 내려가 있어도 동작한다. 게이트는 배포 설정 `AUTO_ARCHIVE_ENABLED` 이고, 켜지면 아카이브 게이트가 켜진 타입 전부에 적용된다.
- **2.** **아카이브 키**: 세션의 아카이브는 키 하나(`sessions/<세션 id>/checkpoint.tar`)이고 동결(AC-B1)과 자동 아카이브가 모두 이 키에 덮어쓴다. 객체에는 쓴 쪽이 메타데이터 `writer` 로 붙는다 — 동결은 `generation:<세대>`, 자동 아카이브는 `pod:<파드 이름>`. 세션 레코드·매니페스트의 체크포인트도 같은 `writer` 를 기록한다. 옛 키(`<파드>/<세대>/checkpoint.tar`)로 동결된 세션은 그 키에서 복원되고 다음 동결부터 세션 키를 쓴다.
- **3.** **덮어쓰인 아카이브**: 복원은 객체의 `writer` 가 기록과 다르면 경고를 남기고 그 아카이브로 복원한다 — 같은 세션의 아카이브이므로 거부하지 않는다.
- **4.** **업로드 URL**: control plane 은 파드마다 세션의 아카이브 키에만, 그 파드를 `writer` 로 붙여서만 쓸 수 있는 서명 URL 을 2시간 유효하게 발급해 에이전트에 넣는다(서명이 `writer` 헤더를 덮어 파드가 다른 이름으로 쓸 수 없다). 유휴 리퍼의 주기 스캔마다 남은 시간이 1시간 이하면 새 URL 로 바꿔 넣고, 유효한 URL 도 10분마다 다시 넣는다. 파드는 생성 때 받은 그 키의 주소와 다른 URL 은 받지 않는다.
- **5.** **종료 직전 동작**: 파드의 종료 유예는 110초이고, 아카이브와 업로드는 100초 안에 끝나야 한다. 에이전트 타입은 진행 중인 턴을 기다리지 않고 멈추며(그 턴의 end 마커는 `status=canceled`), 시작하지 않은 대기 프롬프트는 버리고 그 수를 세션 출력에 사실로 남긴다. `shell` 은 프로세스 트리를 정지시키고 홈 디렉터리와 누적 출력을 묶는다. 이후 파드는 입력을 받지 않는다.
- **6.** **올리지 않는 경우**: URL 이 없거나 만료된 파드(아직 URL 을 받지 않은 생성·복원 중인 파드, 복원 전 대상 파드), control plane 이 동결을 확정한 뒤 회수하는 파드 — control plane 이 회수 직전에 URL 을 거둔다.
- **7.** **게이트 타입**: 워크로드 파드의 egress 가 헬퍼 파드뿐인 타입(`minimax-code`)은 헬퍼 파드의 세션 MCP 컨테이너가 업로드를 중계한다. 헬퍼는 같은 키의 주소로만 중계하고, 중계가 시작될 것이면 끝날 때까지 자기 종료를 미룬다(시작 알림이 15초 안에 없으면 미루지 않는다).
- **8.** **채택**: control plane 은 파드를 잃은 세션(AC-C5)을 만나면 — read·write 가 실패했을 때와 유휴 리퍼의 주기 스캔에서 — 세션의 아카이브 키를 그 파드가 썼는지(`writer`) 본다. 그 파드가 쓴 것이면 세션을 지우는 대신 그 아카이브를 체크포인트로 삼아 `snapshot` 으로 전이하고 매니페스트를 쓰며, 이어지는 접근은 AC-B2 경로로 복원되고 실패한 read·write 는 그 복원 뒤의 결과로 답한다. 키에 이전 동결이 남아 있거나 아카이브가 없으면 채택하지 않고 AC-C5 대로 정리한다.
- **9.** 파드는 자기 세션의 아카이브 키에 쓸 수 있으므로 자기 세션의 동결 아카이브를 덮을 수 있다 — 세션 안의 사용자 코드가 자기 세션의 상태를 바꾸는 것과 같은 범위이고, 다른 세션의 키에는 쓰지 못한다.

- **검증 방법**: 파드를 control plane 밖에서 지운 세션이 read 한 번으로 새 파드 위에서 `active` 가 되고 지우기 전 누적 출력·파일이 이어짐을, 업로드가 없으면 404 임을 확인한다. 동결 확정 회수 파드가 올리지 않음, URL 이 1시간 이하로 남으면 바뀜, 다른 주소의 URL 을 받지 않음, 진행 중 턴이 멈추고 대기 프롬프트가 버려짐, 게이트 타입의 중계와 헬퍼의 종료 지연, 삭제한 세션이 자동 아카이브로 복원됨을 확인한다. 종료 통보 없이 노드가 사라지는 경우·100초 안에 올릴 수 없는 크기·URL 만료보다 긴 control plane 장애는 검증 대상이 아니다(그때는 마지막 동결 아카이브까지만 남는다). 자동화: Go 단위 `control-plane/internal/service/auto_archive_test.go`(URL 전달·갱신, 채택·정리, 이전 동결이 남은 키는 채택 안 함, 리퍼 채택, 동결 확정 시 회수, 삭제 세션 복원과 `writer` 에 따른 선택), `control-plane/internal/adapter/checkpointstore/auto_archive_test.go`(세션당 키·`writer` 읽기·서명 수명·`writer` 헤더를 덮는 서명), `control-plane/internal/adapter/archive/agent_checkpointer_test.go`(동결이 세션 키에 세대 `writer` 로 쓰고, 덮어쓰인 아카이브도 복원), `control-plane/internal/adapter/agent/auto_archive_test.go`, `data-plane/cmd/agent/auto_archive_test.go`(주소 검증·shell 업로드 후 복원·건너뜀·턴 중단·중계·헬퍼 대기), 통합 `control-plane/test/auto_archive_orchestrator_test.go`(env·preStop·유예 시간, 헬퍼의 대기 훅).

### AC-B7 완료 조건

> AC-B7: 세션 메모리 등급 — 생성 때 골라 배수로 정하고, 복원할 때만 바꾼다

- **1.** 등급 집합은 `1`·`2`·`4`·`8`·`16`·`32` 이다 — `session.MemoryMultipliers` 가 정한 목록이고, 목록 밖 값은 400 이다. 등급 1 은 최소 등급이다.
- **2.** 생성(`POST /sessions`)의 `memoryMultiplier` 는 선택 필드다 — 생략하면 **타입의 기본 등급**(`codex-manager` 는 2, 그 밖의 타입은 1)으로 뜬다. 목록 안의 값을 명시하면 그 값이 그대로 등급이 된다.
- **3.** 등급은 세션의 불변 메타데이터다 — 세션 레코드에 저장되고, 동결을 지나도, 복원을 지나도 유지된다. 등급은 `snapshot` 상태에서도 그대로 있고, 복원 파드는 그 등급으로 뜬다.
- **4.** 등급 2 이상인 세션의 워크로드 파드는 그 등급의 request/limit 을 받는다 — 등급 단위 512Mi × 배수에 헤드룸 계수 9/10을 곱한 값이 request 와 limit 이 같고, 등급 1 인 세션의 파드는 그보다 작다.
- **5.** 등급 2 이상인 파드는 배치 설정(`SESSION_HIGH_MEMORY_NODE_SELECTOR`·`SESSION_HIGH_MEMORY_TOLERATIONS`)이 정한 고메모리 노드로 온디맨드 배치된다 — 설정이 없으면 등급 1 과 같은 스케줄 경로로 간다. 헬퍼 보조 파드는 옮기지 않는다.
- **6.** 등급은 복원할 때만 바뀐다 — `POST /sessions/{id}/switch`·`POST /sessions/{id}/recover` 의 `RestoreRequest.memoryMultiplier` 가 그 값이다. 이미 파드를 가진 세션(`active`·`idle`)은 다른 등급을 422 로 거절하고 등급·파드를 그대로 두며, 자기 등급을 다시 주는 것은 무변화다. `snapshot` 세션은 등급을 바꿔 복원할 수 있고 바꾼 등급이 그 뒤의 복원에도 남는다.
- **7.** 세션 응답은 `memoryMultiplier` 로 등급을 노출한다 — 값이 없으면 1 이다.
- **8.** 옛 `doubleMemory` 플래그만 있고 `MemoryMultiplier` 가 없는 레코드는 읽을 때 등급 2 로 이관한다 — 그 플래그는 읽기 전용이라 다시 써 저장된 레코드에는 남지 않는다.

- **검증 방법**: 등급을 생략한 생성이 타입 기본 등급(`codex-manager` 2, 그 밖의 타입 1)으로 뜨고, 등급 1·2·4·8·16·32 를 명시한 생성이 그 등급 그대로 응답·레코드·파드에 실리는 것을 확인한다. 목록 밖 값(0·3·5 등)은 400 이고 파드가 하나도 생기지 않음을 확인한다. 등급 2 이상인 파드의 request/limit 이 그 등급 값과 같고, 고메모리 배치 설정이 켜진 배포에서 그 노드 선택자·toleration 이 붙으며 꺼진 배포에서는 등급 1 과 같은 경로로 배치됨을 확인한다. 등급 2 인 세션을 동결한 뒤 다른 등급으로 복원하면 그 등급이 응답과 다음 복원에 남고, 이미 파드를 가진 세션에 다른 등급으로 switch·recover 하면 422 이며 등급·파드가 그대로임을 확인한다. 옛 `doubleMemory` 레코드가 등급 2 로 읽히는지 확인한다.
