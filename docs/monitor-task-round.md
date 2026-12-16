# 통합 모니터의 작업별 회차

기존 30분 통합 예약의 프롬프트가 같은 모니터 레인을 깨운다(예약은 그대로다). 2026-12-14부터 회차는 **자기 명단을 만들지 않는다.** 모니터가 기존 읽기 도구로 살아 있는 기록을 직접 순회한다 — `task_list status=planned`, 이어서 `task_list status=running`(각각 자기 `next_cursor`를 `after_id`로), 그리고 그 결과의 각 작업마다 `turn_list open=true`(자기 `next_cursor`를 `after_turn_id`로). 새 명단·해시·커서는 없고, 쓰는 것도 없다. 마지막 페이지 밖의 작업, 요청이 여러 개인 작업, 턴이 없는 최초 등록도 포함된다. review·completed·cancelled·unknown 작업은 열린 요청이 남아 있어도 쿼리 단계에서 빠진다 — 그 요청을 어떻게 할지는 작업 자신의 상태가 이미 답했기 때문이다(review 는 사람을 기다리고, completed·cancelled 는 끝났고, 모르는 상태는 사람이 정리할 일이다). 저장된 상태 칸으로 거르는 것이 곧 공식 상태로 거르는 것이다 — 아는 상태는 그대로 읽히고, 모르는 말은 planned·running 이 아니라 unknown 으로 투영된다(`projectUnknownWorkStatus`). 순회는 Task·Turn 및 사용자의 검토 선택지를 생성하지 않고 아무것도 쓰지 않는다. 회차는 항목마다 판단을 적지 않는다 — 어디까지 왔는지는 Task·Turn의 공식 기록과 작업자 영수증이 답한다(2026-12-14, monitor_round_settle 제거).

**끊긴 순회는 첫 페이지부터 다시 읽는다.** 중단 지점을 남기는 저장된 커서가 없기 때문이고, 그래서 같은 회차를 두 번 돌아도 바깥 효과가 두 번 나가지 않는다 — 중복을 막는 것은 순회가 아니라 `sp_work_round_effect`의 실행 키와 그 권한(`sp_work_round_permit`), 그리고 발송 직전 `turn_dispatch`가 다시 보는 fence다.

**소비자가 알아야 할 동작 변화 하나**: 옛 명단에는 「시작하지 않은 검토 답변 턴을 같은 순번의 다른 턴보다 먼저」라는 우선순위 칸이 있었다. 순회에는 그 칸이 없고 `turn_list`는 턴의 출처를 싣지 않으므로, **그 우선순위는 사라졌다.** 검토 답변의 빠른 길은 원래 답변 통지이고 회차는 백스톱이므로 기능이 끊기지는 않지만, 백스톱 안에서의 순서는 작업 id·턴 id 순이다.

| 모니터 전용 도구 | 근거와 결과 |
|---|---|
| monitor_round_intent | 명단에 있었는지 묻지 않는다 — 살아 있는 작업·턴을 그대로 읽는다. 최신 담당, 원장의 task·turn·book 버전, 과거 intent를 확인하고, 작업의 현재 상태가 그 행동을 허용해야 한다(planned, 또는 cancel·실제 턴이면 running). 실행 키는 슬롯별 난수·task·실제 turn(등록은 0)·행동·대상에서 만든다. 새 키만 한 번 may_attempt를 반환한다. 실제 턴은 기존 turn claim과 turn_dispatch를 통과해야 한다. |
| monitor_round_inspect | 이 슬롯이 발급한 예약 원장을 읽는다 — 실행 키, 발급 당시 권한(permit), 받는 턴의 영수증 유무. 집계는 `reserved`·`uncollected`, 배열은 `reservations`(항목마다 `task_id`·`turn_id`·`action_intents`). **세대로 거르지 않는다** — 재시작이 대조해야 할 것은 옛 세대가 예약하고 수거하지 못한 키이기 때문이다. 다음 페이지는 next_cursor의 두 필드를 after_id·after_turn_id로 전달한다. |

외부 효과 전 최신 원문과 권한을 대조한다. direct 선택이 선행하면 모니터 인계를 차단하고, intent가 선행하면 direct 인수 시 이미 예약된 키가 보인다. 응답 유실과 unknown_run은 외부 결과 대조가 필요한 상태다. 작업자 접수·같은 seq의 final/end·결과 수락은 기존 계약을 사용한다. 완료·취소를 관측한 결과만으로 새 상태 전이를 쓰지 않는다. 삭제되거나 처리 불명인 작업은 그 항목 자체에 reconcile 행동과 원인이 실려 나오므로 페이지가 끊기지 않는다. 회차 항목에는 처리 여부·판단을 적는 칸도, 중단 지점을 남기는 체크포인트도 없다 — 중간에 끊긴 순회는 첫 페이지부터 다시 읽는다.

## 적용 및 복구

1. 플랫폼, 모니터 스킬, 작업 화면의 읽기 지원을 먼저 반영한다. 운영 전환 전 기존 읽기 경로와 격리된 동일 데이터의 ID·턴별 대조를 수행한다.
2. 운영 전환 결정이 있으면 기존 monitor note에 dispatch_mode를 platform으로 기록한다. 각 run claim에 같은 note의 generation 및 run.id를 기록한다. 첫 페이지부터 마지막 페이지까지 monitor version을 유지하고, 남길 것이 있으면 작업 기장(task_book)과 공식 Task·Turn에 쓴다. 세대나 운영 선택이 바뀌면 오래된 run은 거절된다.
3. 레인 재시작 시 회차를 첫 페이지부터 다시 읽고 기존 영수증과 대조한다. 사이드카 재시작 시 기존 예약 유실 계약도 적용한다. Pod 검증 뒤 마지막 페이지까지 읽고 나면 원래 예약에서 다음 회차를 정한다. 정산 기록이 없으므로 이전 회차가 남긴 미결이 다음 회차의 우선순위가 되지 않는다.
4. 이전 경로로 복구할 때는 monitor_put CAS로 dispatch_mode를 해제하고 version을 올린다. 구버전 이미지로 되돌리면 그 이미지가 `sp_work_round_item`·`sp_work_round`를 `CREATE TABLE IF NOT EXISTS`로 다시 만들고 다시 명단을 쓴다 — 아직 표를 지우지 않은 슬롯에서는 그대로 되돌아가고, 이미 지운 슬롯에서는 빈 표로 다시 시작한다(옛 행은 백업 사본에만 남는다). 신·구 이미지를 같은 슬롯에 번갈아 붙이는 것은 경계 밖이다. inspect 및 task_book_get의 action_intents를 작업자 영수증과 대조한 뒤 기존 회차에 넘긴다. 이미 발행된 효과를 취소하거나 재전송하는 전환이 아니다. 새 10분 또는 작업별 예약을 만들지 않는다.

로컬 재현은 data-plane에서 `go test -p 1 ./cmd/agent -run '^TestRound|^TestARound|^TestThe|^TestRetired|^TestWorkRound' -count=1 -v`로 실행한다(아래 측정 표는 2026-12-14 명단 시절의 실행값이고, 순회로 바뀐 뒤 다시 재지 않았다). SQLite 기반의 실제 작업 도구를 호출하며 운영 슬롯이나 운영 작업자를 사용하지 않는다. 목록 준비, 외부 작업자 접수 대기, 작업 자체의 완료 시간은 각각 구분해서 비교한다.

## 격리 환경 측정 예시

Linux arm64, Go 1.25.5, 임시 SQLite, 순차 호출, 같은 작업 집합을 사용했다. 운영 모델·원격 네트워크·다른 운영 작업의 큐 대기는 포함하지 않는다.

| 재현 조건 | 기존 경로 | 플랫폼 경로 |
|---|---|---|
| 27개 작업, 열린 턴과 등록 근거 58개 준비 | 읽기 84회. 전체 발견 뒤 마지막 항목 확인 156.42ms | 실제 준비 1회, 전체 집합 커밋 11.07ms. 감사 9페이지에서 누락·중복 0 |
| 같은 요청 2개, 영속 준비 호출과 첫/마지막 커밋 | 9회, 14.91 / 28.59ms | 1회, 10.75 / 10.75ms |
| 같은 2개 요청, 시작에서 각 작업자의 루프백 접수까지 | 55.01 / 138.99ms | 53.37 / 165.20ms |

마지막 작업자의 대기는 이 실행에서 늘었다. 준비시간 단축을 작업자 대기시간 단축으로 환산하지 않는다. 운영 적용 후 같은 정의로 접수 대기와 가장 오래 기다린 작업을 별도로 관측한다. dry_run 응답의 sha256은 작업 ID 오름차순·턴 번호 오름차순으로 각 항목을 `task_id/십진 turn_id`와 LF로 이어 계산한다. 기존 전체 페이지에서 만든 지문과 비교하면 개수만 같은 다른 대상을 검출할 수 있다.

실제 턴의 intent는 현재 claim_token도 확인한다. 등록 근거로 예약한 배정은 instruction만 있는 실제 인계 턴 하나에 같은 operation_key로 연결한다. 발송 직전 turn_dispatch(intended) 트랜잭션이 모니터 세대·version, 작업·권한 기장 버전을 다시 검사한다. 기존 영수증 보존은 권한 회수 후에도 가능하다. 미접수 재시도는 수신 측의 거절 증거를 task_book의 details.round_nonacceptance에 operation_key·target·proof_id·outcome=not_accepted·evidence로 기록한 경우에만 같은 키로 인수한다. 같은 증거는 한 번만 소비된다. 구 경로 복귀 표시는 monitor.note의 dispatch_mode=legacy이다. 기존 예약 키는 turn_dispatch에 observed=not_accepted, proof_id, expected_book_version을 명시하고 동일한 증거 검사를 통과해 회수한다.

직접 진행 소유자는 기존 슬롯의 task_book.details.direct_execution과 #303이 설치된 슬롯의 held 선택 행에서 읽는다. 소유 이관이 불명확하면 항목을 보류한다. 같은 Task의 task_get 및 task_book_get에는 아직 대조할 action_intents가 포함된다. #303의 인수 응답에서도 task에 포함된 동일 기록을 읽는다.

## 표 퇴역의 단계와 운영 runbook

런타임(1단계)과 표 제거(2단계)는 따로 간다. 1단계는 끝났고, 2단계는 **사람이 손으로 부르는 경로**다 — 평상시 시작·배포에서는 아무것도 지워지지 않는다.

### 물리 삭제 범위

지우는 것은 **`sp_work_round_item` 하나와 그 표에만 달린 색인**(`sp_work_round_order`, 정산 시절의 `_pending`·`_waiting`·`_history`)뿐이다. 헤더 **`sp_work_round`는 스키마·행·값 모두 보존**한다 — 이 이미지가 읽지 않는 것과 지우는 것은 다른 결정이고, 헤더는 작고 그 슬롯이 어떤 run을 준비했었는지를 사람이 읽는 자리다. 다른 표·색인은 건드리지 않는다. apply는 헤더가 삭제 전후로 그대로인지를 **단언**하고, 어긋나면 아무것도 바꾸지 않는다.

### 왜 사이드카의 HTTP 경로인가

슬롯 DB는 사이드카 **한 프로세스만** 연다(`manager_work_db_mcp.go`). 옆에서 별도 바이너리를 exec하면 NFS·DELETE 저널 위의 두 번째 writer가 된다. 그래서 유지보수도 그 프로세스가 서브한다. 같은 이유로 `kubectl exec`의 30초 제한도 해결된다 — POST는 밀리초 안에 run id를 돌려주고 1.5 GiB `VACUUM INTO`는 사이드카 안에서 계속 돈다. **MCP 도구가 아니며 어떤 tools/list에도 없다**(모델이 닿으면 안 된다). 루프백 리스너에만 있으므로 부르는 길은 그 파드 안에서의 exec 하나다.

run 기록은 사본 옆의 파일이라 **사이드카가 재시작해도 남는다**. 위치는 슬롯 DB 디렉터리 아래 `maintenance/round-item/<run id>/`(`slot-backup.db`, `run.json`) — 사본은 그 슬롯 저장소에 속하고, 이미 DB가 가진 영속 볼륨의 접근통제를 그대로 받는다. 새로 지킬 자리가 생기지 않는다.

### 대상 식별 — 운영 매니저 슬롯 하나

대상은 **운영 매니저의 manager-work DB가 있는 그 슬롯**이다. 작업자 테넌트는 별개이고 작업자 DB나 다른 슬롯은 대상이 아니다. 확인:

- 매니저 세션의 파드를 찾고(`session_list`의 workloadType `codex-manager`), 그 파드의 `k3s-mcp-proxy` 컨테이너에 들어간다.
- 그 컨테이너의 `MANAGER_WORK_DB_DIR`가 슬롯 DB 디렉터리다. 경로는 슬롯 PVC(`AuthSlotClaimName`)의 `db/`이고 파일은 `manager-work.db`.
- 모든 응답과 run 기록의 `slot` 필드가 그 경로를 말한다. **다른 경로를 말하는 run으로는 apply가 거절된다**(기록을 고쳐도 마찬가지).

### 필요 공간

사본은 원본과 같은 크기 정도다(1.54 GiB면 ≥1.6 GiB 여유). 같은 PVC에 쓰므로 미리 본다: `df -h <MANAGER_WORK_DB_DIR>`. 모자라면 `VACUUM INTO`가 실패하고 run이 `failed`로 그 이유를 남긴다 — 원본은 손대지 않는다.

### 명령

컨테이너 안에서 루프백으로 부른다(포트는 `k3sMCPProxyPort` 8093).

```
# 1) 사본 시작 — 즉시 run id 를 돌려준다 (30초 제한과 무관)
curl -sS -XPOST http://127.0.0.1:8093/manager-work-db/maintenance/round-item/backup
# → {"run_id":"20261215T0103Z...","phase":"copying","slot":"/.../db/manager-work.db",...}

# 2) 나중에 다시 들어와 진행·종료·실패를 읽는다
curl -sS http://127.0.0.1:8093/manager-work-db/maintenance/round-item/runs/<run id>
# phase: copying | verified | failed  (failed 면 error 에 이유)
curl -sS http://127.0.0.1:8093/manager-work-db/maintenance/round-item/runs   # 전체 목록

# 3) 검증된 run 에만 apply
curl -sS -XPOST -d '{"run_id":"<run id>"}'   http://127.0.0.1:8093/manager-work-db/maintenance/round-item/apply
# → phase: applied, dropped: [sp_work_round_item, ...색인], preserved: [...핵심 표]
```

`verified` run의 `backup`에 **위치·시각·`integrity_check`·대조한 행 수·바이트·스키마 버전**이 들어 있다. 사본 자체를 더 보고 싶으면 그 경로를 읽기 전용으로 열어 `PRAGMA integrity_check`를 직접 돌리면 된다.

### 재시도·복구

- 사본이 `failed`면 **새 run**으로 다시 시작한다. 기존 사본을 덮어쓰지 않는다 — 덮어쓰면 직전 시도의 증거가 사라진다.
- 사본 중에 다시 POST하면 `409`와 진행 중인 run id가 온다(동시 두 벌 방지). 사이드카가 재시작해 run이 `copying`에 멈춰 있으면 그 run은 끝나지 않은 것이므로 새 run으로 다시 뜬다.
- apply를 재시도하면 같은 답을 돌려준다(두 번 지우지 않는다). 중간에 끊겨 표가 이미 없으면 apply는 성공으로 끝난다.

### apply 직전 재검증 — 어긋나면 멈춘다

삭제와 **같은 트랜잭션 안에서** 다시 본다. 하나라도 어긋나면 아무것도 지우지 않고 run에 이유를 남긴다.

| 재검증 | 어긋나면 |
|---|---|
| 보고서가 이 슬롯의 검증된 보고서인가, 사본이 아직 그 자리에 비어 있지 않게 있는가 | 정지 — 사본을 옮겼거나 잘렸다 |
| 슬롯의 스키마 버전이 사본 시점과 같은가 | 정지 — 다른 이미지가 슬롯을 넘겨받았다 |
| **`sp_work_round_item`의 행 수가 사본과 같은가** | 정지 — 이 이미지는 그 표를 쓰지 않으므로, 달라졌다면 **옛 버전 writer가 재진입**해 사본에 없는 행을 썼다는 뜻이다. 새 사본을 뜬다 |
| 헤더가 삭제 전후로 그대로인가 | 정지 — 범위를 벗어났다 |

핵심 표(작업·턴 등)의 행 수는 **일부러 일치를 요구하지 않는다.** 사본을 검증하는 동안에도 슬롯은 계속 일하므로, 일치를 요구하면 안전해지는 게 아니라 apply가 영원히 불가능해진다.

### 사후 검증

```
# 표와 전용 색인이 없고, 헤더와 핵심 표는 그대로
curl -sS http://127.0.0.1:8093/manager-work-db/maintenance/round-item/runs/<run id>   # dropped/preserved
```
그리고 다음 자연 회차가 평소대로 끝나는지(순회 → 마지막 페이지 → 종료, `monitor_round_inspect`의 예약 원장 유지)를 본다. 재기동해도 표는 다시 생기지 않는다.

### 순서 게이트

- **운영 backup을 시작하려면**: 1단계 새 이미지와 양 레인으로 기존 표가 남은 채 **첫 자연 회차의 무접근을 부모가 입증**한 뒤여야 한다.
- **apply를 하려면**: 거기에 더해 **그 슬롯의 백업이 `verified`** 여야 한다.
- 이 저장소의 어떤 시작·배포 경로도 DROP을 부르지 않는다. `migrateWork`는 이 경로에 닿지 않는다.

### 구버전 rollback·혼용 경계

구버전 이미지로 되돌리면 그 이미지가 `sp_work_round_item`을 `CREATE TABLE IF NOT EXISTS`로 다시 만들고 다시 명단을 쓴다. **아직 지우지 않은 슬롯**은 그대로 되돌아가고, **이미 지운 슬롯**은 빈 표로 다시 시작한다(옛 행은 사본에만 남는다). 헤더는 어느 쪽이든 그대로다. 신·구 이미지를 같은 슬롯에 번갈아 붙이는 것은 경계 밖이고, 그 상태로 apply를 부르면 위 행 수 재검증이 멈춘다.
