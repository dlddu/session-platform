# 2026-12-13 · session-work-test-slice

> `dlddu/session-platform`@main `556443a`(#405) 기준 L 표면 8개 행의 주석 필요성 판정 기록이다.
> 판정 대상 400줄 → 제거 10줄 · 유지 390줄. 제거 사유는 「문서 재진술」 하나뿐이고, 나머지는
> 필요 사유를 한 문장으로 댈 수 있어 유지했다. 같은 사유를 공유하는 묶음마다 한 문장을 적는다.

## 제거 목록 (10줄)

| 범위 | 제거한 것 | 이유 |
|---|---|---|
| `control-plane/test/e2e_state_api_5_wire_validation_test.go` | 머리의 매핑·경계·범위 밖 설명 4줄 | `docs/test/e2e.md` 의 매핑 행이 이미 말하는 내용(무엇을 단언하는지·이웃 파일과의 경계·남은 미검증 분기)을 파일 머리에 되풀이한 문서 재진술. 머리에는 빌드 태그와 시나리오 선언만 남긴다. |
| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` | 머리의 AC·매핑·대조군 설명 4줄 | 같은 저장소 문서가 이미 말하는 단언 범위와 대조군 설명을 파일 머리에 되풀이한 문서 재진술. |
| `control-plane/test/harness_shared_test.go` | 실행 방법·SUT·파일 매핑이 `docs/test/e2e.md` 에 있다는 2줄 | 같은 저장소 문서가 이미 말하는 내용을 파일 머리에 되풀이한 문서 재진술. 패키지가 무엇을 아는지(배치된 control plane 을 HTTP 로만 다루는 흑盒)는 남긴다. |

## 유지 목록 (390줄)

| 범위 | 필요 사유 |
|---|---|
| `e2e_state_api_5_wire_validation_test.go` — `a5Raw`·`a5Settled` | API DTO 가 표현하지 못하는 원시 바이트를 보내는 방법과 출력이 가라앉은 뒤의 비교 기준은, 코드가 말하지 않아 테스트가 놓치기 쉬운 곳이다. |
| `e2e_state_api_5_wire_validation_test.go` — `(a)`~`(e)` 분기 표식 | 이 파일이 단언하는 다섯 분기를 이름으로 가리키는 표식은 다른 분기 테스트와의 경계를 정한다. |
| `e2e_state_api_5_wire_validation_test.go` — 프롬프트 프로브·프로젝션 | 빈 페이로드가 대기 중인 줄을 제출하지 못한다는 단언과, 토큰이 나타날 수 없다는 대조가 없으면 프로브는 아무것도 검증하지 않는다. |
| `e2e_architecture_2_1_auxiliary_pod_test.go` — `PodRoleWorkload`·`helperPodsFor`·삭제 단언 | 역할 이름이 배포된 파드 스펙에서 어떻게 읽히는지, 보조 파드 헬퍼가 왜 이 비교에 못 쓰이는지, 삭제가 무엇을 회수해야 하는지는 테스트만 말하는 사실이다. |
| `e2e_state_api_6_stream_contract_test.go` — 매핑 행의 예외 | 이 파일이 단언하지 않는 두 커서 계약이 다른 시나리오의 저작 대기 행에 이미 적혀 있다는 사실은 겹침을 오해하지 않게 한다. |
| `e2e_state_api_6_stream_contract_test.go` — SSE 프레임·인코딩·EventSource 재시도 | 스트림이 SSE 프레임으로 읽혔는지, 두 표면이 같은 바이트를 다른 인코딩으로 내는지, 네이티브 EventSource 가 어떻게 재시도하는지는 코드가 말하지 않는다. |
| `harness_shared_test.go` — 패키지 머리 | 이 패키지가 배치된 control plane 을 HTTP 로만 다루며 내부 도메인 타입을 모른다는 사실이 다른 파일의 기대 형식을 정한다. |
| `harness_shared_test.go` — 예산·재시도·kube 권한·셸 출력 | SUT 를 대면할 때의 예산 크기와 재시도 이유, 관측이 권한 경계를 넘는다는 사실, 셸 출력을 정확히 비교하지 않는 이유는 단언의 신뢰도를 정한다. |
| `session_work_cancel_test.go` — 취소 상태의 가산 규칙 | 취소 상태가 기존 상태를 지우지 않고 더해지고 완료와 다른 종류라는 규칙은 코드가 말하지 않는다. |
| `session_work_cancel_test.go` — 취소 한정 판정(문장·접두사·문자열·불일치) | 무엇이 취소 문장으로 읽히고 무엇이 단순 문자열인지를 가르는 선은 사람이 읽어도 결정적이지 않다. |
| `session_work_cancel_test.go` — 스캔 한정과 생존 작업 | 한 번의 스캔이 진행 중인 작업을 닫지 않는다는 규칙과 그 예외는 운영 판단의 근거다. |
| `session_work_cancel_test.go` — 레거시 상태·버전·드라이런·재실행 | 폐기된 상태 표기, 버전 검사, 드라이런과 재실행의 의미는 되돌림 판단의 근거다. |
| `codex_plugin_refresh_lanes_test.go` — 레인별 설치 파일과 게이트 | 새로고침이 각 레인의 설치를 직접 확인해야 하는 이유와, 게이트가 어느 레인의 것인지는 코드가 말하지 않는다. |
| `claude_lane_isolation_linux_test.go` — 레인 격리·정리·상태 판독 | 동시 실행이 다른 레인의 프로세스를 건드리지 않는다는 계약과 좀비 상태를 읽는 법은 되돌리기 어려운 결함의 회귀 기준이다. |
| `session_work_views_test.go` — 뷰의 필드 선언·페이지·경계 응답 | 뷰가 담는 필드와, 경계 응답이 빈 페이지와 다른 이유는 프런트엔드가 의존하는 계약이다. |
| `manager_lane_test.go` — 레인 쌍 계약 | 두 레인이 동시에 돌 때의 분리·상태 디렉터리·DB 주소 규칙은 사람이 먼저 깨뜨리기 어려운 동시성 계약이다. |
| `writes_only_here_test.go` — ConfigMap 쓰기 제한 | 이 저장소 패키지 밖의 ConfigMap 쓰기 금지는 envtest 가 잡지 못하는 경계라 유지한다. |

## 행별 집계

| 원장 행(범위) | 등재 줄 | 제거 | 유지 |
|---|---|---|---|
| `control-plane/test/e2e_architecture_2_1_auxiliary_pod_test.go` + `control-plane/test/e2e_state_api_5_wire_validation_test.go` | 34 | 8 | 26 |
| `control-plane/test/e2e_state_api_6_stream_contract_test.go` + `control-plane/test/harness_shared_test.go` | 48 | 2 | 46 |
| `data-plane/cmd/agent/session_work_cancel_test.go` | 110 | 0 | 110 |
| `data-plane/cmd/agent/codex_plugin_refresh_lanes_test.go` | 61 | 0 | 61 |
| `data-plane/cmd/agent/claude_lane_isolation_linux_test.go` | 50 | 0 | 50 |
| `data-plane/cmd/agent/session_work_views_test.go` | 47 | 0 | 47 |
| `data-plane/cmd/agent/manager_lane_test.go` | 45 | 0 | 45 |
| `control-plane/internal/adapter/configmap/writes_only_here_test.go` | 5 | 0 | 5 |
| 합계 | 400 | 10 | 390 |

## 추가 판정 — 워크로드 파드 회수 축 10줄 (원장 형식 SSOT 보정)

아래 세 행은 원장 판정 칸이 이미 `완료` 였지만 유지 사유가 `passes/` 에 없어 원장 형식 SSOT
(「`완료`는 유지분의 사유가 `passes/` 에 적혀 있으면」)에 미달했다. 이번 패스에서 유지 사유를 적어
`완료` 표기를 정당화한다. 이 세 행은 정의 「판정 슬라이스」의 대상(판정 칸이 `완료` 가 아닌 행)이
아니므로 슬라이스 예산(400줄) 밖의 기록 보정이다.

| 범위 | 유지 줄 | 필요 사유 |
|---|---|---|
| `control-plane/internal/adapter/k8s/workload_pod.go` — 파드 삭제 시 종속 자원 보존 | 2 | 삭제 전에 공유 PVC 를 포함한 종속 자원을 보존하는 이유와, 소유권 증거의 변경을 GET 과 DELETE 사이에 ResourceVersion 으로 묶는 이유를 모르면 삭제가 다른 소유자의 파드까지 지울 수 있다. |
| `control-plane/internal/service/workload_pod.go` — 점유 임대 | 3 | 파드 회수가 복구와 같은 점유 임대를 잡고 진행 중인 아카이브나 저장된 세션을 건드리지 않는다는 규칙, 그리고 읽기와 쓰기를 임대보다 짧게 묶어야 하는 이유를 모르면 회수가 살아 있는 세션을 끊는다. |
| `data-plane/cmd/agent/monitor_reclaim_test.go` — 원시 SQL 스위치·워커 종료·회수 기록 | 5 | 부모 쌍을 여는 원시 SQL 스위치가 모니터의 복구 도구를 빼앗지 않아야 하는 이유와, 워커가 끝나지 않은 상태와 답이 도착한 뒤에도 워커의 종료 기록이 회신 옆에 남는 이유를 모르면 회수 계약의 회귀를 잡을 수 없다. |
