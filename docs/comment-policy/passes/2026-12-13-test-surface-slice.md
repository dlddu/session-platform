# 테스트·데이터플레인 표면 주석 필요성 판정 (2026-12-13)

원장 L 표 19개 행과 E 표 13개 행 — 합계 **352줄** — 에 필요성 시험을 돌렸다. 결과는 **제거 7줄 · 유지 345줄**.
전부 「유지」이면 판정이 아니었으므로, 걷은 것과 남긴 것을 같은 밀도로 적는다.

이 패스의 범위는 **검증 표면**이다 — Go e2e 하네스·공용 하네스, 데이터플레인 에이전트의 셸 스냅샷·메모리·복원 표면,
Playwright e2e 스펙. 여기 있는 주석은 대체로 「이 단언이 언제 참이고 언제 거짓인가」를 말하는데,
그 말은 어느 것도 코드만으로는 나오지 않는다(배포 클러스터가 있어야 성립하는 반쪽, SIGSTOP 이 실제로
착지하기까지의 시간, OOM 이후 남는 기록). 그래서 유지가 많았다.

범위(원장 행의 첫 파일 경로 사전순):

- `control-plane/test/` 의 `e2e_architecture_2_1_auxiliary_pod_test.go` ·
  `e2e_claude_code_3_serial_queue_test.go` · `e2e_claude_code_4_stream_reconnect_test.go` ·
  `e2e_lane_result_helpers_test.go` · `e2e_state_api_5_wire_validation_test.go` ·
  `e2e_state_api_6_stream_contract_test.go` · `harness_shared_test.go`
- `data-plane/cmd/agent/` 의 `checkpoint.go` · `main_test.go` · `process_memory.go` ·
  `process_memory_test.go` · `restored_marker.go` · `restored_marker_test.go` ·
  `session_work_cancel_test.go` · `session_work_completion.go` · `session_work_review_answer_test.go` ·
  `session_work_review_turn_validation.go` · `session_work_round.go` · `session_work_round_test.go`
- `web/e2e/` 의 `codex-task-workload-1-agent-type.spec.ts` · `codex-workload-1-agent-type.spec.ts` ·
  `lifecycle-2-snapshot-restore.spec.ts` · `lifecycle-5-recover-deleted.spec.ts` ·
  `multitenancy-4-operator-ui.spec.ts`

## 걷은 것 — 두 대목

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `web/e2e/lifecycle-2-snapshot-restore.spec.ts` 파일 머리의 「이 파일은 2026-09-12 축 개정(#132) 이후 처음 서는 매칭 단위다 … 옛 Go 파일 … 유예 표의 「Playwright 이관 미완료」 행이 됐다 … 같은 PR 이 그 Go 파일을 지운다」 문단 | 제거 | **작업 흔적** — 과거 이력의 서술이다. 「이 파일이 매칭 단위다」의 사실은 `docs/test/e2e.md` 의 매핑 행이 이미 갖고 있고, 이 문단이 지목한 옛 Go 파일은 이미 삭제되어 **가리킬 곳이 없는** 기록이다. 지금 이 파일이 무엇을 단언하는지는 다음 문단(브라우저를 쓰지 않고 `request` 픽스처만 쓰는 이유)이 말하고, 그 두 단언이 공개 API 표면에 그대로 나온다는 것이 유지 근거다 |
| `e2e_lane_result_helpers_test.go` 의 `collect` 안 「Saying again that the work went out restates that record」 한 줄 | 제거 | **작업 흔적** — 이 문장은 옛 주석이 무언가를 말했고 그것을 되풀이하지 말라는 편집 지시로만 읽힌다. 지금 코드에는 「work went out」 이라는 말 자체가 없어 지문의 대상이 없는 서술이다. 같은 자리에서 무엇을 왜 말하는지는 남겨 두었다(아래 유지 표) |

## 유지 — 필요 사유를 댄 자리

| 자리 | 필요 사유 한 문장 |
| --- | --- |
| `harness_shared_test.go` 패키지 주석 | 이 스위트가 **배포된 control-plane SUT 를 HTTP 로만** 두는 흑盒 시험이라는 것 — 내부 도메인 타입을 모르는 것이 계약이며, 실행법과 매핑은 `docs/test/e2e.md` 가 갖고 있다 |
| `harness_shared_test.go` 의 예산·미러·포드·셸 출력·exec 권한 | 각각 **단언이 성립하는 조건**이다(가장 느린 호출이 `create` 라 예산이 그만큼 크다 · SUT 가 상태를 남기므로 이름만으로는 충돌한다 · 단정 일관성 지연만 재시도해야 한다 · 출력은 포함 관계와 결국성으로 봐야 한다 · 이 helper 로 보이는 것은 **러너의 권한**이지 SUT 권한이 아니므로 증거가 아니다) |
| `harness_shared_test.go` 의 probe 자기 계수 주의 | probe 는 TTY 없이 exec 되므로 **자기 자신을 셀 수 없다** — 그 사실을 모르면 매 실행이 항상 한 건 이상으로 보고된다 |
| `e2e_state_api_6_stream_contract_test.go` 파일 머리 | 커서 계약 중 **두 개가 다른 시나리오의 저작 대기 행에도 나열된다** — 두 행을 나란히 놓아야 중복이 아님을 알 수 있는 이유다 |
| `e2e_state_api_6_stream_contract_test.go` 의 타입 재현·타임아웃·프레임 크기·SSE 판별·인코딩 비교·EventSource 재시도 | 각각 단언이 **왜 틀리지 않는가**를 정한다(에러를 임포트하지 않고 적는 이유 · 공유 클라이언트의 고정 타임아웃이 스트림을 끊는 이유 · 64 KiB 토큰 제한이 데이터 줄을 쪼개는 이유 · 코드가 아니라 SSE 프레임으로 파싱됐음을 보이는 방법 · 같은 바이트가 다른 인코딩으로 오는 이유 · 네이티브 EventSource 가 원래 URL 로 재시도하는 이유) |
| `e2e_architecture_2_1_auxiliary_pod_test.go` 파일 머리 | AC-A2(보조 파드 절)를 **배포 SUT 에 대해** 단언한다는 것 — 무엇을 대조군으로 두고 어느 이웃 파일이 그 몫을 갖는지는 매핑 행에 있다 |
| `e2e_architecture_2_1_auxiliary_pod_test.go` 의 PodRole 표기·helperPodsFor·삭제 단언·Pod Get | 각각 **같은 역할 쿼리를 두 폭으로** 비교한다는 사실(보조 역할로 좁히는 도구는 못 쓴다) · 삭제가 정말 회수했는지 확인하는 대조군 · **이미 삭제 표식이 있는 파드는 Get 에도 답한다** — 그 파드도 「건드리지 않음」의 일부다 |
| `e2e_state_api_5_wire_validation_test.go` 파일 머리 | AC-C2·C3·C4 의 wire validation 절을 **배포 SUT** 에서 단언한다는 것 — 무엇이 대조군이고 무엇을 범위 밖으로 두었는지는 매핑 행과 「남은 미검증 분기」가 갖는다 |
| `e2e_state_api_5_wire_validation_test.go` 의 DTO 밖 바이트·안정화 폴링·길이만 다른 필드·토큰 제출 | 각각 **단언이 오탐 없이 도는 조건**이다(DTO 가 표현하지 못하는 바이트를 직접 쏘는 이유 · 두 번 연속 같은 읽기라서야 안 움직이는 셸과 비교하는 이유 · 길이 외에 다른 차이가 없도록 고른 필드인 이유) |
| `e2e_state_api_5_wire_validation_test.go` 의 `(a)`·`(b)(c)`·`(d)`·`(e)` 표식 | 파일 머리말이 **아래 (a)~(e)** 를 가리키는 포인터라서 표식의 이름이 곧 좌표다 — 없애면 머리말의 참조가 끊긴다 |
| `e2e_state_api_5_wire_validation_test.go` 의 종료 유예 파드 | 스냅샷이 이미 회수한 파드도 List 에 답하므로 **「파드 없음」은 「이미 사라져 가는 파드가 아닌 것 없음」으로** 말해야 한다 — 복원이면 살아 있는 파드가 남았어야 하기 때문이다 |
| `e2e_claude_code_3_serial_queue_test.go` 파일 머리 | 이 파일이 사는 것과 시나리오 2·4 에 남기는 경계, 겹침 창을 **크기가 아니라 델타 간격**으로 만든 경위가 매핑 행에 있다는 것 — 매핑 행이 유일한 출처라는 선언 |
| `e2e_claude_code_3_serial_queue_test.go` 의 바이트 수·호출당 하나·settle 루프·위치 대조·카운트 대조 | 각각 **오탐을 막는 조건**이다(양쪽 숫자를 서로 유도하지 않아야 한쪽만 바뀌어도 여기서 실패한다 · 종료 개행이 마지막 델타 뒤에 와서 바이트 임계만으로 멈추면 아직 자라는 버퍼를 받는다 · **위치**로 봐야 동시 큐의 인터리빙이 걸린다 · 순서만 봐서는 재작송을 못 걸고 개수와 총 길이가 걸어야 한다) |
| `e2e_claude_code_4_stream_reconnect_test.go` 파일 머리 | 이 파일이 사는 것과 이웃 시나리오와의 경계가 매핑 행에 있다는 것 — 파일 머리말이 저작 슬라이스 노트로 이어지는 연결 |
| `e2e_claude_code_4_stream_reconnect_test.go` 의 크기·임계·청크 한계·호출당 하나·settle 루프·바이트 비교 | 각각 **재연결 대역이 거짓말하지 못하게 하는 조건**이다(작은 임계는 답이 도착하는 중에 반환해 버린다 · 청크 한계는 복사해 가져와야 테스트가 조용히 함께 틀어지지 않는다 · settle 루프 없이는 고정 버퍼와 살아 있는 스트림을 비교해 계약이 경합이 된다 · 부분 문자열이 아니라 바이트로 봐야 상류 재인코딩이 걸린다) |
| `e2e_lane_result_helpers_test.go` 의 `resultLanes` | 모니터가 하는 방식 그대로 **모니터 레인과 부모 레인을 통해 작업 하나를 driven** 하는 하네스 — 셋을 잇는 순서가 기대값의 절반이다 |
| `e2e_lane_result_helpers_test.go` 의 답 수집 단언 | 답을 읽는 행위 자체가 턴에 **영수증·인정된 seq·최종값**을 실었다 — 그 기록을 다시 말하면 되풀이가 된다 |
| `e2e_lane_result_helpers_test.go` 의 턴 종료 | 플랫폼은 **워커의 끝으로** 턴을 닫고 아무것도 입력하지 않는다 — 닫는 주체가 둘이라 단언이 갈린다 |
| `client_orchestrator_test.go` 의 peer 종료·tag 기본값(E 표면) | `Reach` 가 연 직후에 끊는 것과 **무태그가 최신을 뜻한다**는 계약 — 둘 다 코드 형태로는 안 보인다 |
| `e2e_a2_dedicated_pod_test.go` 의 매핑·경계(E 표면) | 맵의 어느 쪽이 키인지(`pod name -> session id`)와 **wire 계약만 단언하고 클러스터 반쪽은 배포 클러스터가 필요하다**는 범위 |
| `e2e_a3_pod_reclaim_test.go` 의 세 상태(E 표면) | `terminating` 인 파드가 아직 회수 중이고 **완전히 삭제된 뒤에야 자원이 회수된다** — 두 상태를 다르게 읽어야 회수를 정확히 단언할 수 있다 |
| `e2e_architecture_2_1_auxiliary_pod_test.go` 의 매핑(E 표면) | 맵의 어느 쪽이 키인지(`pod name -> what claims it`) — 타입만으로는 키와 값이 구별되지 않는다 |
| `e2e_c1_atomic_state_test.go` 의 `default` 분기(E 표면) | `read`·`write` 는 **세션을 감싸서** 돌려주고 그 기본 분기가 그 계약이다 |
| `e2e_c2_read_branches_test.go` 의 셸 출력(E 표면) | 셸이 말을 했다는 것은 **프롬프트 하나만으로도** 성립한다 — 출력 판정이 이 기준 위에서만 진짜가 된다 |
| `e2e_d5_idle_definition_test.go` 의 읽기 전용(E 표면) | 이 호출은 **유휴 시각을 재설정하지 않는다** — 아래 단언이 재는 값이 이 호출에 좌우되지 않는다 |
| `e2e_e1_workload_type_test.go` · `e2e_e6_credential_placement_test.go` · `e2e_f6_credential_split_test.go` 의 경계(E 표면) | 셋 다 **wire 계약만 단언하고 나머지는 클러스터가 필요하다** — 파일이 무엇을 검증하지 않는지 |
| `e2e_state_api_5_wire_validation_test.go` 의 API/pod 반쪽 경계(E 표면) | **API 반쪽만 단언하고 파드 반쪽은 배포 클러스터가 필요하다** — 어느 반쪽이 어디서 끝나는지 알 수 없다 |
| `integration_test.go` 의 스킵 조건(E 표면) | 클러스터나 에이전트 이미지에 닿지 못하면 **건너뛴다** — 왜 초록일 수 있는지가 이 한 줄에 있다 |
| `data-plane/cmd/agent/checkpoint.go` 파일 머리 | **어떤 것이 살아남고 무엇이 살아남지 않는가**(셸 홈과 스크롤백은 남고 프로세스 트리는 남지 않는다)와 복원이 새 셸을 여는 이유 — 계약의 절반이 여기 있다 |
| `data-plane/cmd/agent/checkpoint.go` 의 쓰기 차단·SIGSTOP·재개·abort·idempotent abort | 각각 **스냅샷 중 홈 디렉터리가 멈춰 있어야 하는 이유**와 되돌림의 의미를 정한다(쓰기Admission 을 닫고 트리를 멈춘 뒤에만 아카이브를 훑는다 · abort 는 둘을 다시 연다 · 이미 로컬에서 되돌린 시도는 성공으로 보고한다) |
| `data-plane/cmd/agent/checkpoint.go` 의 `pauseTree`·`waitStopped`·`resumePids`·`processTree`·`parentPID`·`processState`·`procStatFields` | 각각 **멈춤이 보장되지 않는 경계**를 적는다(스캔과 SIGSTOP 사이에 fork 하면 다음 회차에 잡힌다 · 데몬화된 프로세스는 닿지 않고 계속 돈다 · 다른 CPU 에서 돌던 프로세스는 커널에 다시 들어올 때 멈춘다 · SIGCONT 는 정지 역순으로 자식부터 · `/proc` 의 명령 이름에 공백과 괄호가 있을 수 있어 마지막 `)` 까지 건너뛴다) |
| `data-plane/cmd/agent/checkpoint.go` 의 아카이브 스트리밍 사유(E 표면) | 셸 아카이브를 스트리밍하는 경로가 **AC-B1·AC-D4 의 실체**인 이유 — 컨트롤 플레인이 언제 abort 를 부르는지 이 주석이 알려 준다 |
| `data-plane/cmd/agent/checkpoint.go` 의 자동 아카이브 | **파드가 사라지는 판**이라 트리를 멈춘 채로 쓰기를 거부한 뒤로 남기는 이유 — 강제 종료 전에 아카이브를 보는 창이 있다 |
| `data-plane/cmd/agent/main_test.go` 의 테스트 하네스·PTY·헬스·커서·HTTP·결정적 아님 | 각각 **단언이 도는 조건**이다(테스트가 셸을 죽이므로 재시작 감시기를 거는 이유 · PTY 슬레이브가 stdin 인 이유 · `/healthz` 가 셸 생존을 반영하는 이유 · 셸 출력 타이밍은 비결정적이라 포함 관계와 결국성으로만 본다) |
| `data-plane/cmd/agent/main_test.go` 의 출력 표식·오프셋 규칙·종료 뒤 읽기·WebSocket | 각각 **거짓말할 수 없는 조건**이다(입력 에코만으로는 산술 확장의 결과가 아니므로 표식이 필요하다 · 오프셋 0 은 전체를 되풀이한다 · 종료한 셸의 `/write` 는 503 이지만 `/read` 는 기록이므로 계속 답한다 · `/attach` 는 즉시 닫아도 살아남아야 컨트롤 플레인의 연결 handshake 와 같다) |
| `data-plane/cmd/agent/main_test.go` 의 헬스 재시도 사유(E 표면) | `/healthz` 가 **셸 생존을 그대로 미러링**하기 때문에 파드 준비 상태가 「셸 살아 있음」을 뜻하게 되는 이유 |
| `data-plane/cmd/agent/process_memory.go` 파일 머리 | 컨테이너 사용량만으로는 **어느 레인·어느 프로그램**이 한계에 닿았는지 안 보이고 샘플러가 그것을 기록한다는 것 — 한계 진단의 출발점 |
| `data-plane/cmd/agent/process_memory.go` 의 접기·destination·직전 샘플·이름 규칙·OTLP 수제 작성 | 각각 **샘플러의 판정 규칙**이다(임의 명령에서 이름이 무한히 늘어 작은 것들은 「other」 로 접는다 · 목적지가 없으면 마지막 샘플을 유지하고 한계에서 경고한다 · OOM 이후 남는 기록이 직전 샘플이다 · pid 1 인 에이전트 자식은 서브커맨드로 구분한다 · SDK 를 늘리지 않고 손으로 쓰는 이유) |
| `data-plane/cmd/agent/process_memory_test.go` 의 두 주석 | 샘플러가 **어느 레인·어느 프로그램**과 **어떤 이름**을 말하는지(플래그가 아니라 서브커맨드로) · OOM kill 뒤 다음 컨테이너가 **직전 샘플을 로그로 남기는** 것 — kill 뒤 유일한 기록 |
| `data-plane/cmd/agent/restored_marker.go` 파일 머리 | 복원이 끝난 뒤 컨테이너가 재시작되면 **다시 기다리지 말고 복원된 상태에서 시작해야 한다**는 것 — 마커는 상태 트리 **옆**에 두어 아카이브에 실리지 않고 잘린 복원이 표식을 남기지 않는다 |
| `data-plane/cmd/agent/restored_marker_test.go` 의 세 주석 | 복원된 claude 계열 파드가 **재시작 뒤 복원 상태에서 시작**한다는 것 · 복원이 끝나지 않은 파드는 **계속 기다린다**는 것 · 셸 에이전트가 복원을 같은 방식으로 기록한다는 것 — 세 가지 경우가 구분돼야 마커의 계약이 성립한다 |
| `data-plane/cmd/agent/session_work_cancel_test.go` 의 취소 계약 전체 | 취소가 **사람에게 물어 결정되는 경로**(AC-N13)로 흐르고, 상태 쓰기가 그 취소 자체라는 것 · 취소는 **추가형 상태**라 기존 상태가 그대로 읽히고 · 완료는 건드리지 않아 **전달된 작업과 취소된 작업을 갈라 읽는다** · 도메인 밖 상태는 거부되고 거부 사유가 도메인 전체를 밝힌다 — 유지되거나 사라질 수 있는지와 읽는 사람이 무엇을 기준으로 삼는지가 전부 여기 있다 |
| `data-plane/cmd/agent/session_work_cancel_test.go` 의 원장 판정(말·서술·문자열·제목·불일치) | **무엇이 «기록»이고 무엇이 «결정»인가**의 선이다(문장은 사람이 자신을 위해 쓴 것이므로 기계가 읽는 플래그가 아니다 · 명시적 아니오도 하나의 선언이다 · 제목 접두사는 판단이 아니라 장식이라 보고된다 · 서로 다른 두 필드가 다르면 어느 쪽을 고르지 말고 알린다) |
| `data-plane/cmd/agent/session_work_cancel_test.go` 의 취소가 **건드리지 않는 것** | 취소는 **어디서 멈췄는지만** 말하고 그곳에 오르는 길은 바꾸지 않는다(열린 턴은 열린 채로 남고 · 넘긴 작업은 기록된 채로 남고 · 아무도 답하지 않은 턴은 그대로 답하지 않은 턴이다) — 이 경계가 없으면 취소가 진행 중인 작업을 조용히 닫는다 |
| `data-plane/cmd/agent/session_work_cancel_test.go` 의 재시도·페이지·멱등 | dry run 과 실제 실행이 **같은 대상을 골라야** 예행이 예행이 되고, 재실행이 아무것도 새로 쓰지 않으며, **같은 id 의 재요청은 같은 답을 되풀이한다**는 것 — 멱등의 근거 |
| `data-plane/cmd/agent/session_work_completion.go` · `session_work_round.go` · `session_work_round_test.go` · `session_work_review_answer_test.go` · `session_work_review_turn_validation.go` | 세션 작업의 완료·라운드·검토 답변 경로가 **어느 시점에 무엇을 확정하는가**의 계약 — 상태 이름만으로는 알 수 없는 순서와 경계가 여기 있다 |
| `data-plane/cmd/agent/state_archive.go` 의 저장 형식 사유(E 표면) | 데이터 플레인 상태 아카이브가 **어떤 형식으로 읽어야 하는지**가 MA4 표면의 계약이라 이 저장 형식이 지켜져야 한다 — 형식이 바뀌면 읽는 쪽이 조용히 깨진다 |
| `web/e2e/lifecycle-2-snapshot-restore.spec.ts` 의 브라우저를 쓰지 않는 이유 | 기대 결과가 **상태 전이와 파드 교체**이고 둘 다 control-plane 의 공개 API 표면에 그대로 나오기 때문에, 화면을 경유하면 SPA 렌더 타이밍만 판정에 섞여 든다 |
| `web/e2e/lifecycle-2-snapshot-restore.spec.ts` 의 타임아웃 | 생성과 복원이 **실 파드 프로비셔닝에 블록**되므로 기본 타임아웃으로는 모자란다는 것 — 90초 예산의 근거가 공용 하네스의 타임아웃과 같다는 연결까지 있다 |
| `web/e2e/lifecycle-2-snapshot-restore.spec.ts` 의 사전 조건 대조·404 분기·명시적 트리거·새 파드·지속성 | 각각 **빈 단언을 막는 조건**이다(파드가 없으면 아래 「새 파드」 단언이 vacuous 해진다 · 배포 SUT 는 엔드포인트를 항상 갖고 오버레이가 쉘 아카이브 게이트를 켜므로 **skip 이 아니라 단언**이다 · 복원 트리거는 명시적 접근만이다 · 같은 이름이 돌아오면 동결이 회수하지 않았거나 복원이 재사용한 것이다 · 응답 하나로는 durable 한지 알 수 없다) |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` 파일 머리 | 배포 SUT 의 아카이브 저장소가 **MinIO(실물 S3 구현)** 라 매니페스트 쓰기·읽기와 없는 키의 404 가 운영과 같은 SDK 경로를 탄다 — 운영과 시험의 차이를 없애는 조건 |
| `web/e2e/lifecycle-5-recover-deleted.spec.ts` 의 터미널 에코 | 명령 줄 자체도 누적 출력에 남기므로 **산술 확장을 거친 결과만 찾아야** 「명령이 실제로 돌았다」를 단언할 수 있다 |
| `web/e2e/multitenancy-4-operator-ui.spec.ts` 파일 머리 | 브라우저는 bearer 없이 오므로 **운영자**이고, 테넌트 셋이 오버레이 ConfigMap 에 심긴다는 것 — alpha 의 grant 가 옛 이름 그대로여서 **AC-J1 의 호환이 실물로 지나는지**를 이 시나리오가 본다 |
| `web/e2e/multitenancy-4-operator-ui.spec.ts` 의 필터는 URL 에 산다 | 새로고침하거나 링크를 공유해도 **필터가 유지된다** — 화면 상태가 아니라 주소에 있는 이유 |
| `web/e2e/codex-task-workload-1-agent-type.spec.ts` · `codex-workload-1-agent-type.spec.ts` 파일 머리 | 둘 다 **프롬프트를 보내지 않는다** — 첫 프롬프트가 ChatGPT 기기 로그인을 열기 때문이고, 이 시나리오가 사는 것은 「고를 수 있고 화면으로 열린다」까지다. 타입 이름과 옛 별칭이 **AC-J1·M1·M4 밖에 있다** |

## 코드 동작은 변하지 않는다

지운 것은 주석뿐이다 — 함수를 고친 곳이 없고, 주석이 달린 스니펫의 코드 본문도 그대로다.
`git diff` 의 변경 줄 중 주석이 아닌 줄은 0건이다. 되돌리기는 이 PR 의 revert 하나로 되풀이된다.

## 남는 것

- **같은 파일이 두 표면에 모두 있으면 표면별로 따로 등재되므로**, 이번에 판정한 E 표면 13행은 같은 파일의
  L 표면 행과 별개다. 한쪽 표면을 판정해도 다른 쪽은 `—` 로 남는다.
- **D 표면(Python docstring)은 이번 범위에 파일이 없다** — 그 행들은 이번 슬라이스의 범위 밖이다.
- 줄 끝·줄 중간 주석 가운데 **문자열 리터럴 안에 있는 주석**은 모델 정의가 적은 사각지대이며
  이 패스도 그 밖을 보지 못한다.
