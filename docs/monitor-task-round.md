# 통합 모니터의 작업별 회차

기존 통합 예약의 프롬프트가 같은 모니터 레인을 깨운다. 스케줄러 변경 없이 SQLite의 한 트랜잭션이 스냅샷 시점의 **공식 상태가 planned·running 인 작업**과 그 작업의 미결 사용자 요청을 인덱싱한다(2026-12-14). 마지막 페이지 밖의 작업, 요청이 여러 개인 작업, 턴이 없는 최초 등록도 포함된다. review·completed·cancelled·unknown 작업은 열린 요청이 남아 있어도 쿼리 단계에서 빠진다 — 그 요청을 어떻게 할지는 작업 자신의 상태가 이미 답했기 때문이다(review 는 사람을 기다리고, completed·cancelled 는 끝났고, 모르는 상태는 사람이 정리할 일이다). 저장된 상태 칸으로 거르는 것이 곧 공식 상태로 거르는 것이다 — 아는 상태는 그대로 읽히고, 모르는 말은 planned·running 이 아니라 unknown 으로 투영된다(`projectUnknownWorkStatus`). 행은 내부 목록이며 Task·Turn 및 사용자의 검토 선택지를 생성하지 않는다. 회차는 항목마다 판단을 적지 않는다 — 어디까지 왔는지는 Task·Turn의 공식 기록과 작업자 영수증이 답한다(2026-12-14, monitor_round_settle 제거).

| 모니터 전용 도구 | 근거와 결과 |
|---|---|
| monitor_round_prepare | 대상은 공식 상태가 planned·running 인 작업과 그 작업의 열린 요청뿐이다. dry_run=true는 대상 수만 반환한다. 실제 준비는 running monitor와 version, note의 dispatch_mode=platform, generation, run.id가 모두 일치해야 한다. 같은 run은 기존 집합을 반환한다. |
| monitor_round_next | 최신 공식 상태·실제 턴·기장·버전·direct 담당을 읽는다. 목록을 소비하지 않고 페이지로 읽는다 — 순번(position)이 선행 키라 모든 작업의 첫 요청이 어느 작업의 두 번째 요청보다 먼저 나오고, 같은 순번에서는 시작하지 않은 검토 답변 턴이 먼저다. 다음 페이지는 직전 페이지 마지막 항목의 task_id·turn_id를 after_id·after_turn_id로 전달하고, next_cursor가 없으면 마지막 페이지다. 묶음은 기본 2개, 최대 6개이며 외부 호출을 시작하지 않는다. |
| monitor_round_intent | 최신 담당, 원장의 task·turn·book 버전, 미결 항목과 과거 intent를 확인한다. 실행 키는 슬롯별 난수·task·실제 turn(등록은 0)·행동·대상에서 만든다. 새 키만 한 번 may_attempt를 반환한다. 실제 턴은 기존 turn claim과 turn_dispatch를 통과해야 한다. |
| monitor_round_inspect | 이전 세대라도 목록 전량(tasks·items)과 항목별 action intent를 복구할 수 있다. 응답의 배열 이름은 inventory다. 다음 페이지는 next_cursor의 두 필드를 after_id·after_turn_id로 전달한다. |

외부 효과 전 최신 원문과 권한을 대조한다. direct 선택이 선행하면 모니터 인계를 차단하고, intent가 선행하면 direct 인수 시 이미 예약된 키가 보인다. 응답 유실과 unknown_run은 외부 결과 대조가 필요한 상태다. 작업자 접수·같은 seq의 final/end·결과 수락은 기존 계약을 사용한다. 완료·취소를 관측한 결과만으로 새 상태 전이를 쓰지 않는다. 삭제되거나 처리 불명인 작업은 그 항목 자체에 reconcile 행동과 원인이 실려 나오므로 페이지가 끊기지 않는다. 회차 항목에는 처리 여부·판단을 적는 칸도, 중단 지점을 남기는 체크포인트도 없다 — 중간에 끊긴 순회는 첫 페이지부터 다시 읽는다.

## 적용 및 복구

1. 플랫폼, 모니터 스킬, 작업 화면의 읽기 지원을 먼저 반영한다. 운영 전환 전 기존 읽기 경로와 dry_run 및 격리된 동일 데이터의 ID·턴별 대조를 수행한다.
2. 운영 전환 결정이 있으면 기존 monitor note에 dispatch_mode를 platform으로 기록한다. 각 run claim에 같은 note의 generation 및 run.id를 기록한다. 준비부터 마지막 페이지까지 monitor version을 유지하고, 남길 것이 있으면 작업 기장(task_book)과 공식 Task·Turn에 쓴다. 세대나 운영 선택이 바뀌면 오래된 run은 거절된다.
3. 레인 재시작 시 회차를 첫 페이지부터 다시 읽고 기존 영수증과 대조한다. 사이드카 재시작 시 기존 예약 유실 계약도 적용한다. Pod 검증 뒤 마지막 페이지까지 읽고 나면 원래 예약에서 다음 회차를 정한다. 정산 기록이 없으므로 이전 회차가 남긴 미결이 다음 회차의 우선순위가 되지 않는다.
4. 이전 경로로 복구할 때는 monitor_put CAS로 dispatch_mode를 해제하고 version을 올린다. inspect 및 task_book_get의 action_intents를 작업자 영수증과 대조한 뒤 기존 회차에 넘긴다. 이미 발행된 효과를 취소하거나 재전송하는 전환이 아니다. 새 10분 또는 작업별 예약을 만들지 않는다.

로컬 재현은 data-plane에서 `go test -p 1 ./cmd/agent -run '^TestRound|^TestARoundSlot' -count=1 -v`로 실행한다(위 표는 2026-12-14 실행값이다). SQLite 기반의 실제 작업 도구를 호출하며 운영 슬롯이나 운영 작업자를 사용하지 않는다. 목록 준비, 외부 작업자 접수 대기, 작업 자체의 완료 시간은 각각 구분해서 비교한다.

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
