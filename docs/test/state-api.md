# 테스트 문서: 세션 상태 일관성 & Read/Write API

## 검증 대상 AC
- AC-C1: ConfigMap(resourceVersion CAS) + Lease 기반 atomic 상태 전이 (PRD: 세션 상태 일관성 & Read/Write API)
- AC-C2: Read API 상태별 분기 (PRD: 세션 상태 일관성 & Read/Write API)
- AC-C3: Write API 상태별 분기 (PRD: 세션 상태 일관성 & Read/Write API)
- AC-C4: 세션 간 자유 전환 (PRD: 세션 상태 일관성 & Read/Write API)
- AC-C5: pod를 잃은 세션은 not found로 정리된다 (PRD: 세션 상태 일관성 & Read/Write API)

## 테스트 시나리오

### 시나리오 1: 동시 요청 시 atomic 전이
- **사전 조건**: `snapshot` 또는 `idle` 세션 1개 존재
- **실행 단계**: 동일 세션에 복원·스냅샷·전환 요청을 동시 다발(N개)로 발생
- **기대 결과**: Lease/CAS 단일 승자만 전이하고 최종 상태가 유효한 단일 상태로 수렴하며, 중복 pod 기동·이중 스냅샷이 없음. 긴 Snapshot/Restore 동안 Lease heartbeat가 유지되고 Renew 실패/timeout은 side effect context를 취소. archive snapshot(모든 타입 공통, *2026-11-01*)에서는 private transaction·최신 `lastAccess`가 aggregate CAS/partial Touch로 함께 보존되고 stale owner는 새 generation을 commit/clear하지 못함 — `shell`도 같은 트랜잭션을 쓴다(이전 판의 「shell CRIU에는 durable post-dump transaction을 주장하지 않음」은 CRIU 퇴역으로 해소)
- **검증 AC**: AC-C1

### 시나리오 2: Read 상태별 분기
- **사전 조건**: `active`/`idle`/`snapshot` 상태 세션을 각각 준비
- **실행 단계**: 동일한 read 요청을 세 세션에 각각 호출
- **기대 결과**: active=직접 읽기 즉시 응답, idle=`idle→active` 승격 후 읽기, snapshot=workload별 archive 복원(모든 타입 공통, 보존 대상만 타입별) 후 읽기 — 각 경로로 처리되고 호출 후 세션 상태가 모두 `active`, 올바른 결과 반환
- **검증 AC**: AC-C2

### 시나리오 3: Write 상태별 분기
- **사전 조건**: `active`/`idle`/`snapshot` 상태 세션을 각각 준비
- **실행 단계**: 각 세션에 write 요청
- **기대 결과**: active=직접 write, idle=승격 후 write, snapshot=복원 후 write(거부 아님) — 대상이 `active`로 처리되어 데이터가 일관되게 반영, 상태 전이는 atomic
- **검증 AC**: AC-C3

### 시나리오 4: 세션 간 자유 전환
- **사전 조건**: 상태가 서로 다른 세션 여러 개 보유(active + snapshot 혼재)
- **실행 단계**: 세션들 사이를 순차/반복 전환
- **기대 결과**: 전환마다 대상 세션이 올바른 상태로 활성화(snapshot은 복원), 이전 세션 상태 보존, 격리 유지
- **검증 AC**: AC-C4

### 시나리오 4-1: pod를 잃은 세션
- **사전 조건**: 자동 아카이브가 없는 active 세션 1개(아카이브 게이트가 꺼진 타입이거나 파드가 업로드에 실패한 세션 — 업로드가 있는 경우는 `lifecycle.md` 시나리오 6)
- **실행 단계**: (a) control plane을 거치지 않고 세션 pod를 지운 뒤 read → (b) 같은 조건의 다른 세션에 write → (c) pod는 살아 있고 agent 호출만 실패하는 세션에 read
- **기대 결과**: (a)(b) 404를 반환하고 세션 레코드가 지워지며 로그인 슬롯이 풀린다. (c) 원래 오류(500)가 나고 레코드는 남는다
- **검증 AC**: AC-C5

### 시나리오 5: optional body와 strict JSON validation
- **사전 조건**: active 세션 1개
- **실행 단계**: (a) body 없이 read/write/switch → (b) 각 route에 explicit `null`(top-level 또는 선언된
  field 값), unknown field, malformed JSON, 두 JSON 값을 이은 trailing input 전송 → (c) workloadType/model
  field로 immutable metadata 변경 시도 → (d) 8 MiB 초과 wire body 전송 → (e) snapshot `claude-code`
  세션에 decoded 1 MiB 초과 prompt write
- **기대 결과**: (a) read는 `offset=0`, write는 빈 payload, switch는 field 없음으로 정상 처리. (b)·(c)는
  모두 400이고 agent side effect와 workload/model 변경 없음. (d)·(e)는 413이고, (e)는 pod 복원이나
  agent write 전에 거부됨. 서버 body read는 30초로 제한됨
- **검증 AC**: AC-C2, AC-C3, AC-C4 (wire validation)

### 시나리오 6: passive live output stream cursor·상태 계약
- **사전 조건**: active, pod 보유 idle, snapshot 세션과 같은 append-only output bytes 준비
- **실행 단계**: 각 상태에서 `GET .../stream?offset=N` 호출 → output event 수신 → query와 다른 유효 `Last-Event-ID`로 재연결 → 현재 길이보다 큰 cursor → 음수/비정수 cursor → keepalive만 전달
- **기대 결과**: active/idle은 기존 pod에서만 stream하고 상태 승격·restore·`lastAccess` touch 없음. snapshot은 invalid-state이고 pod side effect 없음. output은 `id=nextOffset` 및 `{offset,payloadBase64,nextOffset}`이며 decoded byte 길이가 cursor 차이와 같고 Claude cursor는 UTF-8 경계다. Last-Event-ID가 query보다 우선한다. past-end cursor는 현재 길이를 `id`/`data.nextOffset`으로 갖는 reset, 음수/비정수 cursor는 400이다. SSE의 reset/keepalive 자체는 output이나 activity로 세지 않지만 클라이언트가 이어서 호출하는 read(0)은 일반 Read API대로 idle 승격·`lastAccess` 갱신 의미를 갖는다.
- **검증 AC**: AC-E3 (AC-C2 JSON read와 같은 보존 cursor, 별도 passive 상태 정책)


## AC 별 완료 조건

> [PRD](../prd/state-api.md)의 각 AC 가 무엇을 만족해야 하는지와 그 검증 방법은 여기 있다. PRD 는 AC 의 설명·가치·구체화 대상만
> 적는다. 2026-12-15 정리 때 PRD 본문과 📌 단락 둘(passive live output stream, HTTP body 계약)을 지금의 계약으로 접어 처음 번호를
> 매겼다. 번호는 바꾸지 않는다. 정리 전 원문과 결정의 근거는 [PRD 이력](../prd/history/state-api.md)에 있다. 이 절에는 `검증 AC`
> 줄이 없어 커버 집계에 들어가지 않는다.

### AC-C1 완료 조건

> AC-C1: ConfigMap(resourceVersion CAS) + Lease 기반 atomic 상태 전이

- **1.** 세션 상태 전이와 세션 점유는 ConfigMap 의 resourceVersion 낙관적 동시성(compare-and-swap)과 `coordination.k8s.io` Lease 로 처리된다. 공개 state 뿐 아니라 session aggregate 전체를 한 번에 비교·교체하는 CAS 를 쓰며, 동시 `Touch` 가 기록한 더 최신 `lastAccess` 는 merge 한다.
- **2.** 아카이브 동결에서는 aggregate 에 private owner/phase/generation transaction 이 들어가고 owner-fenced `preparing→committing` 전이를 쓴다. 모든 워크로드 타입(`shell` 포함)이 같은 아카이브 트랜잭션을 쓴다.
- **3.** 장시간 Snapshot·Restore·recovery 는 기본 15초 Lease 를 5초마다 갱신하고 각 Renew 에도 5초 deadline 을 적용해, holder 상실·hung API 호출 시 후속 side effect 를 취소한다.
- **4.** 동일 세션에 대한 동시 요청(예: 복원과 스냅샷)에서 Lease/CAS 단일 승자만 상태를 전이하고, 아카이브 transaction 에서는 단일 owner/phase 전이만 성공한다.
- **5.** 상태는 control plane 다중 replica 가 공유하므로 어느 replica 가 처리하든 같게 보인다.

- **검증 방법**: 동일 세션에 복원/스냅샷/전환 요청을 동시 다발로 발생시켜, 최종 상태가 항상 유효한 단일 상태로 수렴하고 중복 pod 기동·이중 스냅샷이 발생하지 않음을 확인한다. 장시간 전이에서 Lease 가 갱신되고 Renew timeout/holder 상실 시 side effect 가 취소됨을 확인한다. 아카이브 동결에서는 stale owner 가 새 snapshot generation/phase 를 진전·삭제하지 못하고, `Touch` 와 aggregate CAS 가 겹쳐도 private transaction 과 최신 `lastAccess` 가 모두 보존됨을 확인한다.

### AC-C2 완료 조건

> AC-C2: Read API 상태별 분기

- **1.** Read 는 비-active 세션을 「active 보장 후 처리」한다 — `active` 는 pod 에서 직접 읽어 즉시 응답, `idle` 은 `idle→active` atomic 승격(AC-C1) 후 읽기(idle 은 pod 를 아직 보유), `snapshot` 은 복원(AC-B2)으로 `active` 전이 후 읽기. switch(AC-C4)·snapshot 접근(AC-B2)과 같은 원칙이다.
- **2.** read 가 반환하는 것은 타입마다 다르다 — `shell` 은 누적된 쉘 stdout/stderr(AC-D3), `claude-code` 는 실행마다 turn 마커(input·output·end)로 감싼 프롬프트와 투영된 assistant text delta·diagnostic stderr(AC-E3), 게이트를 쓰는 타입은 거기에 승인 대기·결정 in-band 마커가 섞인 같은 바이트열(AC-F3). append-only byte offset 커서 규약(비파괴·`offset=0`=전체)은 모든 타입이 같다.
- **3.** **passive live output stream**: `GET /sessions/{id}/stream` 은 「active 보장 후 처리」를 하지 않는다. 현재 세션을 `Get` 한 뒤 `active` 또는 pod 를 보유한 `idle` 에서만 기존 pod 의 같은 append-only output 을 SSE 로 전달한다. 상태를 승격하거나 snapshot 을 복원하거나 `lastAccess` 를 touch 하지 않으며 snapshot 에는 invalid-state 오류를 반환한다.
- **4.** stream 의 output event id 는 `nextOffset`, data 는 `{offset,payloadBase64,nextOffset}` 이고 decoded byte 길이는 `nextOffset-offset` 이다. Base64 는 정확한 byte 범위와 overlap 을 보존하며, `claude-code` 의 모든 서버 발급 cursor/event 경계는 UTF-8 code-point 경계다.
- **5.** 최초 연결은 non-negative query `offset` 을 쓰고, 재연결의 non-negative decimal `Last-Event-ID` 가 있으면 query 보다 우선한다. cursor 가 현재 보존 길이보다 크면 `reset` event 의 id 와 `data.nextOffset` 으로 현재 길이를 알린다. query/header cursor 가 음수·비정수이면 output side effect 없이 400 이다.
- **6.** reset 을 받은 SPA 는 decoder 의 미완성 bytes 를 버리고 read(`offset=0`)로 전체 콘솔을 교체한 뒤 read 가 발급한 cursor 에서 stream 을 재개한다. SSE 연결·output/reset event·comment keepalive 자체는 상태나 `lastAccess` 를 바꾸지 않지만, reset 뒤의 read 는 일반 Read 라 idle 을 active 로 승격하고 `lastAccess` 를 갱신할 수 있다.
- **7.** stream 연결은 workspace 수명 동안 유지되며 run/queue 완료 event 는 없다. SPA 는 전송 오류 시 native EventSource 를 먼저 닫고 세션 상태를 조회한다 — `active`/`idle` 만 마지막 cursor 로 backoff 재연결하고, `snapshot` 이면 read/stream 자동 재시도를 멈추고 Restore 화면으로 이동한다. stream 은 JSON body 와 30초 JSON I/O timeout 의 대상이 아닌 request-context-bounded GET 이다.
- **8.** **HTTP body 계약**(read·write·switch 공통): body 생략을 허용한다(read=`offset:0`, write=빈 payload, switch=필드 없음). body 가 있으면 JSON object 한 값만 허용하고 explicit `null`(top-level 또는 선언된 field 값)·unknown field·malformed JSON·trailing JSON 은 400 이다 — 기존 세션 route 로 불변인 workload/model 을 바꾸려는 요청도 400 이며 메타데이터는 바뀌지 않는다. 모든 JSON POST wire body 는 8 MiB 로 제한되고(초과 413) 서버는 body read 에 30초 timeout 을 둔다.

- **검증 방법**: active/idle/snapshot 세션에 각각 read 를 호출하여, 각 경로(active 직접 / idle 승격 후 / snapshot 복원 후)로 처리되고 호출 후 최종 상태가 `active` 이며 올바른 결과를 반환함을 확인한다. body 계약은 시나리오 5, passive stream 은 시나리오 6 이 확인한다.

### AC-C3 완료 조건

> AC-C3: Write API 상태별 분기

- **1.** Write 는 read 와 같은 통일 규칙을 따른다 — `active` 는 pod 에 직접 write, `idle` 은 `idle→active` atomic 승격(AC-C1) 후 write, `snapshot` 은 복원(AC-B2)으로 `active` 전이 후 write. snapshot write 는 거부하지 않고 복원 후 적용한다.
- **2.** write 가 반영하는 것은 타입마다 다르다 — `shell` 은 쉘 stdin 입력(AC-D2), `claude-code` 는 프롬프트 1회 실행 트리거(AC-E2), 게이트를 쓰는 타입은 같은 프롬프트 실행이되 외부 도구가 승인 게이트에서 큐 안에 블로킹된다(AC-F3). 비블로킹 반환은 모든 타입이 같다 — 승인 대기도 write 의 반환을 늦추지 않는다.
- **3.** body 계약은 AC-C2 8번과 같다. `claude-code` write 는 decoded UTF-8 payload 1 MiB 를 추가로 제한하며, snapshot 세션도 이 검증을 복원보다 먼저 수행해 초과 prompt 를 413 으로 거부한다.
- **4.** **턴 키**: write 가 턴이 되는 타입에서 호출자는 그 턴에 자기 이름(`turnKey`, 글자·숫자·`_`·`-` 1~128자)을 붙일 수 있다. 세션은 키를 프롬프트가 큐에 들어가기 **전에** 자기 상태 트리에 남기고, 응답에 `turn_key` 로 되돌려 준다. 남기지 못하면 write 를 거부한다. `turn_key` 가 없는 응답은 키를 모르는 옛 이미지의 것이고, 그 세션에는 같은 키로 다시 보내도 턴이 하나 더 생긴다.
- **5.** 같은 키·같은 payload 를 다시 쓰면 새 턴을 만들지 않고 처음 접수를 `replayed: true` 로 돌려준다 — 응답을 잃은 뒤에도, 동결·복원이나 컨테이너 재시작으로 세션이 바뀐 뒤에도 같다. 같은 키·다른 payload 는 400 이다. 예외는 하나다: 세션이 받았지만 실행 전에 끝나 버린 프롬프트(`not_started`)는 같은 키로 다시 쓰면 큐에 들어간다.
- **6.** read 에 `turnKey` 를 주면 `turn` 이 그 키의 턴을 답한다(`ticket` 과 함께는 400). 상태는 `queued`·`running`·`done`·`not_started`·`absent` 이고, `done` 은 끝 상태·끝 시각과, 정상으로 끝났으면 최종 답을 담는다. 접수 번호와 달리 발급한 실행이 끝난 뒤에도 풀린다. 이전 실행이 열어 둔 턴은 출력의 끝 마커를 따르고, 없으면 `canceled` 로 닫는다. `absent` 는 이 세션에 기록이 없다는 뜻일 뿐 실행된 적이 없다는 증거가 아니다(옛 아카이브로 복원한 세션일 수 있다).
- **7.** `shell` 세션에는 턴이 없으므로 `turnKey` 를 준 read·write 는 활성화 전에 400 이다.

- **검증 방법**: active/idle/snapshot 세션에 각각 write 요청 시 대상이 `active` 로 처리되어 데이터가 일관되게 반영되고 상태 전이가 atomic 하게 일어남을 확인한다. 턴 키는 Go 단위 테스트가 본다 — 재전송·다른 payload·아카이브 복원·이전 실행이 열어 둔 턴·기록 실패는 `data-plane/cmd/agent/turn_key_test.go`, 라우트의 전달과 활성화 전 거절은 `control-plane/internal/api/turn_key_test.go`.

### AC-C4 완료 조건

> AC-C4: 세션 간 자유 전환

- **1.** 전환 대상이 `snapshot` 이면 복원해 `active` 로, 이미 `active` 면 그대로 접근시킨다.
- **2.** 전환은 워크로드 타입과 무관하게 같게 동작하고, 여러 타입이 섞여 있어도 마찬가지다(AC-E1·AC-G1).
- **3.** 전환은 세션 격리(AC-A2 — 워크로드 파드 1:1 과 보조 파드의 세션 전속)를 깨지 않는다. body 계약은 AC-C2 8번과 같다.

- **검증 방법**: 여러 세션을 오가며 전환 시 매번 대상 세션이 올바른 상태로 활성화되고, 이전 세션의 상태가 보존됨을 확인한다.

### AC-C5 완료 조건

> AC-C5: pod를 잃은 세션은 not found로 정리된다

- **1.** 대상은 워크로드 pod 가 control plane 모르게 사라진 `active`·`idle` 세션이다(노드 축소·교체로 노드와 함께 사라짐, eviction).
- **2.** read/write 가 agent 호출에 실패하면 control plane 은 그 pod 가 실제로 없는지(없음, 또는 `Failed`/`Succeeded` 로 다시 돌지 않음) 확인한다. 사라졌고 자동 아카이브가 없으면 세션을 Terminate(AC-A3)해 레코드를 지우고 로그인 슬롯을 놓은 뒤(AC-N2) 404 로 답한다. 클라이언트는 404 를 「세션이 없어졌다」로 받아 새 세션을 연다.
- **3.** pod 가 아직 있거나 상태를 읽지 못하면 원래 오류를 그대로 돌려주고 세션을 유지한다 — 일시적인 연결 실패로 세션을 지우지 않는다.
- **4.** 사라진 파드가 자동 아카이브를 올렸으면 지우지 않는다 — 세션을 그 아카이브의 `snapshot` 으로 전이하고 read/write 는 복원 뒤의 결과로 답한다(AC-B5 8번).
- **5.** 같은 판단을 유휴 리퍼가 주기 스캔마다 해서, 아무도 접근하지 않는 세션도 파드를 잃으면 곧 채택되거나 정리된다.
- **6.** 파드가 없다는 것만으로는 잃은 것이 아니다 — 정리와 채택은 세션의 Lease 를 잡고 다시 읽은 기록이 **여전히 그 파드에서 돌고 있을 때만** 한다. 그 사이 동결됐거나, 다른 파드로 복원됐거나, 동결이 확정된 세션은 아무것도 바꾸지 않고 두며, read/write 는 지금 상태로 다시 시도한다.
- **7.** prepare 중이던 동결의 원본 파드가 사라져도 그 동결이 세션을 가두지 않는다 — prepare 는 커밋된 아카이브를 들고 있지 않고 그것이 닫은 입장 장벽은 그 파드 안에 살았으므로, 파드 소실이 확인되면 중단 요청이 실패해도 트랜잭션을 정리하고 접근을 이어 간다. 그러지 않으면 모든 read·write·유휴 동결이 같은 중단을 죽은 파드에 다시 던지고, 그 실패가 세션을 풀어 줄 이 정리에 닿기 전에 끝난다. 파드가 아직 있거나 상태를 읽지 못하면(3번) 중단 실패는 그대로 실패다 — 닿는 파드를 조용히 가둬 두지 않는다.

- **검증 방법**: 자동 아카이브가 없는 active 세션의 pod 를 control plane 을 거치지 않고 지운 뒤 read 와 write 가 각각 404 를 반환하고 레코드가 없어짐을 확인한다(자동 아카이브가 있을 때는 AC-B5). pod 가 살아 있는데 agent 호출만 실패하면 원래 오류가 나고 레코드가 남음을 확인한다. 목록을 읽은 뒤 동결·복원된 세션과 동결이 확정된 채 끊긴 세션이 스캔에도 남음을 확인한다. 자동화: Go 단위 `control-plane/internal/service/lost_pod_test.go`, `control-plane/internal/service/lost_pod_stale_test.go`(6번), `control-plane/internal/service/lost_pod_recover_test.go`(7번), 통합 `control-plane/test/client_orchestrator_gone_test.go`.
