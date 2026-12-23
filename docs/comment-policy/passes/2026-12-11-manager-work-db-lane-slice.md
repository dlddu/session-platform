# 주석 필요성 판정 — 매니저 작업 DB · 매니저 레인 슬라이스 (2026-12-11 · 증분 재판정 2026-12-19)

- 대상: `dlddu/session-platform`@`main` (`3988d02`) — 원장 L 표 3행
- 범위: 판정 칸이 `완료`가 아닌 행을 파일 공유로 묶은 덩어리 단위로, definition 「판정 슬라이스」의
  400줄 예산 안에서 가져간 분량 — **L 표면 3행 397줄**
- 결과: **제거 4줄 · 유지 393줄**
- 기준: 필요성 시험 — 「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한
  사실을 확인하는 데 상당한 비용을 치르는가?」
- 좌표: 줄 번호를 쓰지 않는다(R6) — 자리 이름은 파일 경로와 심볼 이름으로 가리킨다.

이 슬라이스는 **두 덩어리**다 — 「매니저 작업 DB 축」(`manager_work_db_mcp.go` 169줄 +
`manager_work_db_mcp_test.go` 42줄 = 211줄)과 「매니저 레인 축」(`manager_lane.go` 186줄)이고,
합쳐 **397줄**로 400줄 예산 안에 들어온다. 이 축의 다음 덩어리(`minimax_code.go` 87줄)를 더하면
484줄이 되어 예산을 넘으므로 그 덩어리는 남긴다.

## 증분 재판정 (2026-12-19 — main `3988d02` 위에 재심)

2026-12-11 판정은 main `d5a50c1` 위에서 했다. 그 뒤 main 이 76커밋 진행해 이 세 파일의 주석이
바뀌었으므로 같은 범위를 현재 main 기준으로 다시 판정했다. 원장 행이 같으므로 새 파일을 만들지
않고 이 파일에 절을 더한다.

main 이 이 범위에 가져온 변화는 셋이다.

1. `manager_work_db_mcp.go` — **주석 6줄 증가**(163→169줄). 더해진 것은 `managerWorkDB` 구조체의
   `maintenance` 필드 doc 4줄과 유지 경로 접두사 블록 4줄이고, `laneToolDefinitions` 와
   `toolDefinitions` 두 블록이 갈고리처럼 다시 써졌다(합계 −2줄). 새 주석은 둘 다 필요 사유가
   있다 — `maintenance` doc 은 「핸들러와 함께 만들어 슬롯마다 하나뿐」·「루프백 전용이고 MCP
   도구가 아니다」를 말하고, 유지 경로 블록은 「모델이 못 닿는 경로」·「pod 안 exec 로만 들어간다」를
   말하므로 코드 모양만으로는 복원되지 않는다. **유지한다.**
2. `manager_work_db_mcp_test.go` — 주석 줄 수는 42줄로 같지만 `workToolNames` doc 의 한 줄이
   다시 써졌다(「감시 회로」가 빠지고 세 review 호출이 이어지는 순서 설명이 남았다). 순서가 각
   그룹의 의미를 말한다는 근거는 그대로여서 **유지한다.**
3. `manager_lane.go` — 주석 186줄이 그대로다(지문 `df1367f8af76` 동일). 2026-12-11 판정에서
   유지했던 근거가 그대로 성립하므로 **재판정이 필요한 변화가 없다.**

제거 대상 4줄은 현재 main 에도 그대로 있다 — `managerWorkDBLaneMCPPath` doc 1줄과 시험 도우미
doc 3줄. **제거 목록은 2026-12-11 판정과 같다.**

2026-12-11 판정이 이 파일의 유지 목록에서 `manager_work_db_mcp.go` 를 **154줄** 로 적었다 — 그
수는 당시 실측(162줄)과 어긋난다. 위 실측값(168줄)으로 고쳤다.

## 제거 목록 (4줄)

### 선언 재진술 — 코드와 이름이 이미 말한다

| 자리 | 유형 | 판정 |
| --- | --- | --- |
| `data-plane/cmd/agent/manager_work_db_mcp.go` · `managerWorkDBLaneMCPPath` doc 1줄 | 선언 재진술 | 「한 레인이 등록하는 주소」는 함수 이름(`LaneMCPPath`)과 바로 아래 한 줄짜리 본문(`laneMCPPath(managerWorkDBLanePathPrefix, lane, incarnation)`)이 말한다. 같은 사실은 `manager_lane.go` 의 `laneMCPPath` doc 이 주소 형식까지 더해 말하고 있어 두 군데에 사본이 생겼다. 제거. |

### 시험 도우미 doc — 이름과 반환값이 이미 말한다

| 자리 | 유형 | 판정 |
| --- | --- | --- |
| `data-plane/cmd/agent/manager_work_db_mcp_test.go` · `managerWorkDBCall` doc 2줄 | 시험 도우미 doc | 「JSON-RPC 요청 하나를 보내고 디코딩된 응답을 돌려준다」는 함수 이름과 본문의 `json.Marshal`·`json.Unmarshal` 이 말한다. 제거. |
| `data-plane/cmd/agent/manager_work_db_mcp_test.go` · `managerWorkDBTool` doc 1줄 | 시험 도우미 doc | 「도구를 호출하고 디코딩된 본문과 isError 를 돌려준다」는 함수 이름과 반환값이 말한다. 제거. |

**포인터와 구분선은 남겼다.** 다른 패키지의 심볼을 가리키는 포인터(예: `manager_work_db_mcp.go` 의
「`control-plane/internal/adapter/k8s` 와 맞춰라」)는 지시자가 가리키는 곳을 잃으면 안 되므로 남겼고,
줄만 있는 `//` 문단 구분선은 긴 머리글에서 주제 단위를 갈라 놓는 구조이므로 남겼다(Go 슬라이스의 앞선
선례 — `session_work_cancel.go`·`session_work_direct.go` 슬라이스 — 와 같다).

## 유지 목록 (393줄) — 같은 사유를 공유하는 묶음마다 한 문장

### `data-plane/cmd/agent/manager_work_db_mcp.go` (168줄)

- 파일 머리글 — 매니저 작업 DB MCP 계약: 슬롯 PVC 의 디렉터리에 있는 SQLite 를 사이드카가 loopback 으로
  serves 하고 워크로드 컨테이너는 그 디렉터리를 마운트하지 않는다 — 경로와 등록 위치를 모르면 잘못된
  디렉터리를 열거나 잘못된 주소를 등록한다.
- 파일 머리글 — 레코드 도구가 대화로 들어오는 유일한 표면이고 raw SQL 은 debug 옵트인 없이는 목록에도
  호출도 없다 — 경계가 없으면 모델이 보이지 않는 도구를 부를 수 있다.
- 파일 머리글 — raw SQL 이 켜진 슬롯에서도 사람이 말하는 레인(parent)만이고 짝이 있는 매니저의 모니터
  레인은 아니다 — 모니터가 기록을 직접 쓰는 쪽이라 debug 문장은 그 쓰기 경계의 모든 guard 를 넘는 방법이다.
- `Keep in sync with control-plane/internal/adapter/k8s` — 환경변수·경로 이름을 양쪽이 같은 것으로 유지해야
  한다 — 한쪽만 고치면 사이드카와 컨트롤 플레인이 서로 다른 주소를 등록한다.
- `managerWorkDBLanePathPrefix` — 역할이 인자가 아니라 주소에 들어가는 이유(주소는 레인의 관리 설정에 있고 그
  설정은 플랫폼이 매 부팅마다 다시 쓰므로 모델은 읽지도 바꾸지도 못한다) — 부모 레인이 모니터로 부를 수
  없다는 것이 계약이다.
- `managerWorkDBRawSQLDebug` — 운영자가 뜻한 「켜짐」(true·1·yes)을 off 가 아니라 오류로 읽는다 — 오타가
  도구 제거처럼 보이면 debug 세션이 주어진 도구 없이 시작한다.
- `previousManagerWorkDBFileName` — 이름 교체 전 슬롯이 가진 파일 이름 — 이를 채택하지 않으면 재생성된
  채팅이 빈 데이터베이스를 연다.
- `managerWorkDBMaxRows` · `managerWorkDBMaxResultBytes` · `managerWorkDBMaxRows`/`managerWorkDBCallTimeout`
  — 잘렸음을 알려 주고 대화(result)와 인코딩된 크기와 문장 시간을 묶는 상한 — 상한이 없으면 결과 하나가
  대화 전체를 잠근다.
- `managerWorkDB` — 첫 사용과 실패한 뒤 다시 여는 이유 — 준비되지 않은 디렉터리는 도구 오류를 만들 뿐
  사이드카(K3s MCP 를 함께 싣는 쪽)는 죽지 않는다.
- `rawSQL` — debug 옵트인이 아니면 `tools/list` 에도 `tools/call` 에도 없다 — 기록 도구는 이 값을 읽지 않는다.
- `monitorLane` — nil 은 저하 상태가 아니라 짝 없는 매니저의 정상 — 짝이 없는 매니저는 늘 그렇다.
- `maintenance` — 운영자의 회차 퇴역 경로이며 핸들러와 함께 만들어 슬롯마다 하나뿐인 이유 · 루프백 전용이고
  MCP 도구가 아니라는 사실 — 이 경로가 모델에게 보이면 안 되는 경계다.
- `handle` — `journal_mode` 이 DELETE 인 이유(슬롯은 생산에서 NFS(EFS) 위에 있고 WAL 의 공유 메모리가
  동작하지 않으며 파일을 여는 유일한 프로세스가 사이드카다) — 온클러스터 제약이다.
- `adoptPreviousManagerWorkDBFile` — 저널을 먼저 옮기는 이유와 두 이름 사이의 크래시 복구 — SQLite 가
  데이터베이스 이름으로 저널을 찾으므로 이름만 바꾸면 중단된 트랜잭션의 롤백을 잃는다.
- `managerWorkDBValue` · `managerWorkDBParams` · 배열·객체는 SQLite 유형이 없다는 도움말 — 스캔 값을
  JSON-safe 로 만들고 정수를 INTEGER 로 묶는 규칙 — 이 규칙이 없으면 값이 조용히 다른 형태로 바인딩된다.
- `managerWorkDBToolDefinitions` — 기록 도구 목록과 debug 옵트인 한정 raw SQL 쌍 — 보이지 않는 도구는
  쓰라고 권할 수 없다.
- 같은 원칙 — 부모 레인에게 쓰기 도구를 아예 제시하지 않는다 — 매번 「당신 것이 아니다」를 보여주는 편이
  규칙을 배우게 한다.
- `rawSQLOffered` — 한 호출자가 raw SQL 쌍을 받는 조건(debug 슬롯 + 사람이 말하는 레인) — 모니터는
  기록을 소유하므로 그 도구는 그 경계를 무너뜨리는 방법이다.
- `laneToolDefinitions` — 부모에게 제시되지만 선택 없이는 못 부르는 쓰기와 아예 제시하지 않는 쓰기(삭제·취소
  일회성)를 나누는 이유 · 목록은 선택을 읽지 못하므로 지금 어떤 작업이 선택됐는지 알 수 없고, 숨기면 그
  레인이 쓸 일을 못 하게 된다.
- `toolDefinitions` — 목록이 슬롯마다 달라지는 한 가지는 퇴역한 장부 쌍뿐이고 나머지는 어디서나 같다는
  사실(볼륨이 준비되지 않은 슬롯도 목록 전체로 답한다) — 목록이 짧아 보이면 정상 배포가 아니라 도구가 없는
  배포로 오독된다.
- `callTool` — 실패한 문장은 `isError` 결과이고 malformed 호출만 JSON-RPC 오류다 — 모델이 SQLite 의
  메시지를 봐야 무엇이 틀렸는지 안다.
- `callTool` — 인자보다 레인을 먼저 검사한다 — 옛 목록을 가진 클라이언트에게 이 경계가 유일한 보장이다.
- 선택의 소유 — 선택을 가져가고 넘기는 일은 부모 몫이다 — 모니터는 가져갈 상대가 아니라 넘겨받는 쪽이다.
- 이름이 사라진 도구 — 후계자를 알려 준다 — 옛 목록을 가진 부모가 「알 수 없는 도구」가 아니라 하는 일을
  배우게 한다.
- `serveMCP` · `withManagerWorkDBMCP` · 단일 레인 주소 — 주소가 레인을 정하고 K3s MCP 프록시의 deny 필터가
  그대로 남는다 — 다른 모든 요청이 프록시로 가야 한다.
- 유지 경로 접두사 — 동사와 run id 를 가진 경로이고 모델은 닿을 수 없으며(어떤 tools/list 에도 없다) 루프백
  리스너에만 있어 pod 안으로 exec 해야만 들어간다 — 운영자가 회차를 퇴근시키는 길이 모델에게 열리지 않아야
  한다.
- `managerWorkDBLaneCaller` · incarnation 은 secret 이 아니다 — prefix 밖 경로는 옆 라우트로, 안의 잘못된
  것은 이름으로 거절하고, incarnation 이 증명하는 것은 «이 레인의 다른 실행»뿐이다 — 남겨 둔 주석
  하나하나가 무엇을 증명하는지 말하지 않으면 이 주소를 누가 써도 되는지 판단할 수 없다.
- `errManagerWorkDBMCPURL` · `managerWorkDBRawSQLFromEnv` — loopback 가 아닌 주소는 등록하지 않고 미설정은
  off 그 외 값은 오류 — 오타가 조용히 도구 제거처럼 보이면 안 된다.

### `data-plane/cmd/agent/manager_work_db_mcp_test.go` (39줄)

- 파일 머리글 — 매니저 작업 DB MCP 시험이 고정하는 계약(AC-N6) — 시험 이름만으로는 무엇이 고정되는지
  안 보인다.
- `newTestManagerWorkDB` · `newTestManagerWorkDBWithRawSQL` — 기본 deployments(원장만 · raw SQL off)와
  debug sidecar 의 정확한 옵트인 값 — 기본과 debug 구분이 이름에 없다.
- `managerWorkDBLaneHandler` — `workCaller{}` 는 단일 레인 매니저다 — 짝이 나오기 전 슬롯이 등록한形状이다.
- `workToolNames` · `managerWorkDBToolNames` — 표면이 슬롯마다 같아진 이유와 각 그룹의 순서(합의된 기록 →
  부모의 장부 → 감시 회로 → 사람이 판단하는 세 review 호출 → 취소 일회성) — 순서가 각 그룹의 의미를
  말한다.
- AC-N6 시험 — 옵트인 없이는 raw SQL 이 목록에도 호출도 없다 / debug 옵트인 뒤 raw 쌍이 앞에 온다 /
  옵트인 값의 정확한 판정 / 인자 없는 raw 호출은 raw 라는 이유로 거절된다 — 경계가 어디인지 말하지 않으면
  경계가 흔들린다.
- 슬롯 파일과 재시작 — 파일은 슬롯의 것이라 다음 pod 가 거기서 찾는다 — 이전 이름의 슬롯이 보존하는
  것도 함께 고정한다.

### `data-plane/cmd/agent/manager_lane.go` (186줄)

- 파일 머리글 — 매니저 파드의 두 레인(AC-N11): 사람이 말하는 대화와 그 뒤의 작업은 시간이 맞지 않으므로
  한 파드가 두 worker 를 돈다 — 왜 두 개인지를 모르면 한 worker 로 되돌리는 사람이 생긴다.
- 파일 머리글 — 한 파드 안에서 두 세션이 아니라 두 레인인 이유(기록은 슬롯에 있고 사이드카가 loopback 으로
  묶으며 · 슬롯의 로그인은 하나라 두 파드는 네트워크 파일시스템 위의 한 파일에 두 writer 다 · 세션이
  컨트롤 플레인이 시작·동결·보관·삭제하는 단위다) — 이 선택의 근거는 코드 형태만으로는 복원되지 않는다.
- 파일 머리글 — 역할 분담과 그것이 강제된다는 사실(레코드 쓰기 도구가 부모 레인 표면에 없다) · 모니터의
  대화는 세션 보관물에 없고 receipt 는 그 실행 안에서만 뜻이 있다 — 이 구분이 무엇을 지키는지 모르면
  기록과 대화의 수명을 잘못 판단한다.
- `managerMonitorLaneEnv` · 옵트인 값 두 가지 — env var 이름과 오타가 off 로 읽히지 않는다는 사실 —
  오타가 «짝 없는 매니저»로 읽히면 그대로 굴러간다.
- `managerMonitorStateDirEnv` · `managerLanePathPrefix` · `agentLanesPath` — 상태 트리·레인 주소·이 파드가
  달리는 레인 목록의 위치 — 주소와 목록이 어디 있는지 모르면 클라이언트가 어느 경로로 붙는지 알 수 없다.
- 역할의 두 값 · `otherLane` · `workCaller` · `laneMCPPath` · `laneCallerFromPath` — 호출자의 역할과
  incarnation 이 설정이고 인자가 아니다(모델이 스스로 주장할 수 없는 정체) · «다른 레인»은 정해지지 않는다
  · 주소의 역할과 실행 id 가 서버가 두 실행을 가르는 기준 — 이 주소 규칙 없이는 한 레인이 다른 레인으로
  부를 수 있다.
- `managerLanePaths` · 큐 경로 · 플러그인 갱신 경로 · 최근 프롬프트 경로 — 레인이 답하는 것과 파드가 답하는
  것이 갈리는 기준(레인의 현재 턴·대화인가, 파드·슬롯인가) — 잘못 붙으면 한 번만 해야 할 일이 두 번 되고
  다른 레인의 HOME 이 갱신된다.
- `managerLane` 구조체와 필드(`role` · `incarnation` · `stateDir` · `slot`) — 필드의 뜻과 빈 값의 의미 —
  이 필드들이 비어 있다는 사실이 어떤 배치인지를 말하지 않으면 빈 값과 「미설정」이 구별되지 않는다.
- `managerPairEnabled` · `managerPairOptIn` — 짝은 파드 일생 동안 존재해야 하고 온 opt-in 값은 오류다 —
  짝이 나중에 생기면 사람의 대화는 아무것도 넘긴 적 없는 레인을 만나게 된다.
- `managerMonitorStateDir` · `newLaneIncarnation` · `errNotALaneDBURL` · `managerWorkDBLaneMCPURL` —
  모니터 상태 트리가 부모의 바깥에 있는 이유 · incarnation 이 임의 값인 이유 · 주소에서 레인을 끌어낼 수
  없는 경우의 오류 · 주소에 역할과 실행 id가 들어가는 이유 — 이 셋이 없으면 복원된 채팅이 빈 대화로
  열리고 주소를 추측하게 된다.
- `withManagerMonitorLane` — `/monitor` 를 같은 포트에 얹는 이유(새 리스너도 네트워크 정책도 없는) —
  경계가 그대로여야 하는 이유가 있다.
- 레인 목록 · `laneView` · `serveManagerLanes` — 목록은 파드의 것 · 레인 view 에 파드가 없는 이유(컨트롤
  플레인이 모든 레인에 같은 파드를 찍어 붙일 수 있는 근거) · 단일 대화 workload 는 그 하나와 `paired=false`
  를 답한다 — 이 셋이 있어야 읽는 쪽이 「한 레인」과 「이 파드에게 물어볼 수 없음」을 구분한다.
- `pairManagerLanes` — 짝을 알려 주는 시점(둘 다 만들어진 뒤 · 어느 하나도 요청을 받기 전) — 그 창에
  도착한 갱신이 한쪽 HOME 만 갱신하고 성공을 보고할 수 있다.

## 원장 반영

L 표의 세 행(`data-plane/cmd/agent/manager_work_db_mcp.go` · `data-plane/cmd/agent/manager_work_db_mcp_test.go` ·
`data-plane/cmd/agent/manager_lane.go`)의 판정 칸을 `완료` 로 올리고 줄 수·지문을 이번 판정 뒤 실측값으로
갱신했다. 제거는 주석뿐이라 이 세 파일의 L 표면 줄 수는 169→168 · 42→39 로 줄고 `manager_lane.go` 는
186줄 그대로다(제거 없음). 등재되는 지문은 `25acf298bbe2` · `18e4c514972c` · `df1367f8af76` 이다.

## 코드 동작은 변하지 않는다

제거한 네 줄은 전부 주석이었다. `gofmt` 정규화는 이 파일들에서 아무것도 바꾸지 않았다
(`gofmt -l` 출력 없음).

## 남는 것

이 축을 제외한 미판정 분량은 그대로다 — L 표면 미판정 잔여와 D·E 표면의 남는 몫은 다음 판정 슬라이스가
가져간다. 그중 이미 형제가 맡은 행은 여기 다시 적지 않는다 — D 표면의 `scripts/check-render-fidelity.py`
54줄과 E 표면의 같은 파일 1줄은 형제 task `rct_20261115-0003` 의 PR(#353)이 `완료` 로 올려 두었고,
L 표면의 `auth_pool.go` 150줄과 `manager_work_db_test.go` 9줄, `codex-config-configmap.example.yaml`
58줄은 각각 형제 PR(#282·#335·#356)이 맡았다.
