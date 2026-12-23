# 2026-12-13 판정 패스 — k8s 경계·서비스 회수·e2e 시험·루프백 축 주석 필요성 판정 (rct_20261206-0002)

원장 L 표의 미점유 덩어리 네 개 — **k8s 네트워크 경계 축 2개 파일 51줄** · **서비스 회수·보조 팟 축 2개 파일 31줄** ·
**control-plane e2e 시험 축 14개 파일 224줄** · **데이터 플레인 루프백 축 1개 파일 30줄** — 를
필요성 시험으로 판정했다. **제거 2 · 유지 334**. 코드 동작은 한 줄도 바꾸지 않았다.

네 덩어리 모두 열린 PR 137건이 손대지 않는 파일로만 골랐다(열린 PR 의 변경 파일과 원장 diff 를 전수 대조해 실측).
원장 세 행(5개 파일 471줄 · 6개 파일 627줄 · 24개 파일 432줄 — 2026-12-23 main 기준 재측정)은 이 판정 파일과 남은 파일이 섞여 있어
**파일 집합 기준으로 두 행으로 나누었다** — 원장 형식의 범위 불변식(행 사이 파일 집합은 서로소,
합집합 = 실측 파일 집합)을 그대로 지킨 분할이다.

## 판정 절차

필요성 시험은 하나다 — *"이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한
사실을 확인하는 데 상당한 비용을 치르는가?"* 예라면 그 결과를 적은 한 문장이 유지 사유다.
**사유를 한 문장으로 댈 수 없으면 지운다** — 애매함은 보존의 근거가 아니다.
판정은 주석 줄마다 다시 떼어 「지워서 잃는 것이 무엇인가」를 한 문장으로 적어 앞에서 뒤집었다.

유지 판단의 축은 다섯 가지였다 — ① 코드가 말하지 않는 계약(경계가 두 정책으로 함께 서야 하는 이유,
세션이 라운드 단위로 묶이는 이유, 소유 참조가 회수를 대신하는 이유) ② 지금의 코드와 어긋나거나 앞으로 어긋날 자리
(가짜 클라이언트셋이 못 잡는 것, 프로브가 자기 자신을 세지 않는 조건) ③ 트랩(PTY 에코로 구분되지 않는 표식,
큐에 들어가지 않은 거부를 증명하는 순서 논증) ④ 되돌리기 비용이 드는 순서·경합 계약(생성·회수·복원 순서,
소유 참조 권한) ⑤ 문서·AC 포인터(어느 시나리오를 어느 경로로 검증하는지).

반면 「무엇을 하는 함수」를 그대로 옮겨 적은 선언 재진술 두 줄은 걸렀다.

## 걷은 것 — 2줄

| 파일 | 주석 | 왜 걷는가 |
| --- | --- | --- |
| `control-plane/test/approval_gate_shared_volume_test.go` | `// withSharedVolume turns the opt-in on for the cases that assert the claim.` | 선언 재진술 — 함수 이름과 바로 아래 몸체가 「공유 볼륨 opt-in 을 켠다」를 이미 말하고, 그보다 남는 정보가 없다. |
| `data-plane/cmd/agent/agent_loopback.go` | `// agentQueueState is a lane's GET /queue.` | 선언 재진술 — 타입 이름이 큐 상태를 말하고, 경로 문자열은 같은 파일의 `agentQueuePath` 상수와 `/queue` 를 처리하는 `serveAgentQueue` 가 이미 말한다. |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

| 묶음 | 파일 | 줄 | 유지 사유 |
| --- | --- | ---: | --- |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 15 | 경계 계약 — 두 정책이 함께 배포돼야 하는 이유(두 번째가 없으면 같은 네임스페이스의 어느 팟이든 헬퍼의 프록시 포트로 플랫폼 공급자 토큰을 빌려 쓸 수 있다)와, 클러스터가 실제로 강제하는지는 여기서 확인되지 않는다는 한계가 코드에 없다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 3 | 클러스터 사실 — kube-apiserver 가 모든 네임스페이스에 붙이는 불변 라벨이라 손으로 라벨하지 않고도 kube-system 을 셀렉터로 지명하는 방법이 된다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 4 | 이름 계약 — 정책 이름을 그 라운드의 헬퍼 팟 이름에서 뽑는 이유(라운드마다 유일하고 복원 라운드의 새 쌍이 대체하는 쌍과 충돌하지 않는다)가 이름 규칙에서 드러나지 않는다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 9 | 셀렉터·소유 계약 — 복원 중 두 라운드의 팟이 같은 세션 id 를 가져 두 팟 다 경계 안에 있어야 해서 셀렉터가 라운드가 아니라 세션 단위인 이유와, 소유가 그 라운드의 헬퍼 팟이라 정책이 팟과 함께 회수되는 계약(동결·삭제·실패 롤백)이 코드에 없다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 2 | DNS 규칙 — 이름을 찾는 것과 연결하는 것은 달라 허용목록이 후자를 정한다는 구분은 규칙만 보면 드러나지 않는다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 5 | 피어 격리 — 네임스페이스 셀렉터가 없어 이 네임스페이스 밖 팟과 맞지 않고, 세션 id 가 같은 네임스페이스의 다른 세션 헬퍼를 배제하는 이유가 규칙 형태에 없다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 5 | 순서 계약 — 소유 참조에 헬퍼 팟의 UID 가 필요하므로 팟 생성 뒤에, 대기·워크로드 팟 생성보다 먼저라 경계가 팟의 수명 전체를 덮는 이유가 호출 순서만으로는 드러나지 않는다. |
| network_policy.go | `control-plane/internal/adapter/k8s/network_policy.go` | 4 | 권한 계약 — BlockOwnerDeletion 을 일부러 끄는 이유(꺼면 control plane 이 pods/finalizers 갱신 권한을 요구해 정책 회수보다 넓은 권한이 된다)가 코드에 없다. |
| orchestrator_test.go | `control-plane/internal/adapter/k8s/orchestrator_test.go` | 2 | 시험 계약 — 세션의 팟 집합이 워크로드 팟과 타입이 요구하는 보조 팟의 합이라는 AC-A2·AC-F4 매핑이 시험 이름에 없다. |
| orchestrator_test.go | `control-plane/internal/adapter/k8s/orchestrator_test.go` | 2 | 시험 계약 — AC-A3 의 판정 기준이 첫 팟이 아니라 세션의 모든 팟이 사라진 것인지는 시험 이름에 없다. |
| reaper_test.go | `control-plane/internal/service/reaper_test.go` | 4 | 시험 계약 — idle→스냅샷 트리거가 AC-B1·AC-A3 이고 경계 사례가 어느 시나리오에 있는지, 그리고 각 세션을 자기 LastAccess 기준으로 나이를 매겨야 단언이 벽시계와 무관해지는 이유가 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 9 | 시험 설계 — AC-A2 의 절반이 세션 기록이 단일 팟을 가리키지 않기 전에는 표현되지 않았다는 사실과, 게이트 뒤 타입만 보조 팟을 붙이므로 스텁의 SetAuxiliaryPods 노브가 어떤 타입이 게이트를 쓰는지와 무관하게 계약을 고정한다는 설계가 코드에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 2 | 시험 계약 — 생성이 워크로드 팟과 나머지 보조 팟을 나눠 기록한다는 AC-A2 의 모양이 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 2 | 회수 계약 — 팟 집합이 저장 왕복을 견뎌야 control plane 재시작 뒤 회수가 워크로드 팟만 보지 않는 이유가 단언에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 3 | 회수 계약 — 동결이 세션이 가진 모든 팟을 회수하고 기록이 둘 다 잊어야 스냅샷된 세션이 아무 팟도 가리키지 않는 이유(AC-A3·AC-F4)가 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 2 | 복원 계약 — 복원이 새 이름으로 팟 집합 전체를 다시 만들고 세션이 보조 팟을 다시 소유해야 하는 이유(AC-B2)가 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 3 | 누출 계약 — 워크로드 팟만 회수하면 아무도 참조하지 않는 헬퍼 팟이 클러스터 수명 동안 남는 이유(AC-A3)가 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 4 | 실패 경로 — 도달 실패로 활성화되지 않은 세션이 아무것도 남기지 않아야 하고, 보조 팟이 어디에도 기록되지 않아 이 누출은 되돌릴 수 없다는 이유가 시험 이름에 없다. |
| auxiliary_pods_test.go | `control-plane/internal/service/auxiliary_pods_test.go` | 2 | 준비 확인 계약 — 보조 팟은 세션 에이전트를 띄우지 않으므로 준비 확인이 워크로드 팟만 겨눠야 하는 이유(AC-D1·AC-E1·AC-F4)가 시험 이름에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 3 | 시험 한계 — 가짜 클라이언트셋이 검증할 수 있는 범위와, 정책 강제 CNI 를 싣지 않은 kindnet 에서도 살 수 없는 나머지 절반이 docs/doc-tracker.md 에 열려 있다는 사실이 코드에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 4 | 포트 수 계약 — 헬퍼가 게이트에 필요한 것보다 K3s MCP 프록시 하나를 더 띄우므로 여기서의 헬퍼 포트 집합이 게이트의 두 포트에 하나를 더한 값인 이유(AC-G6)가 코드에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 3 | 격리 계약 — 네임스페이스 셀렉터가 없고 세션 id 가 같은 네임스페이스의 다른 세션 헬퍼를 배제하는 이유(AC-F2)가 규칙 형태에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 4 | 수명 계약 — 정책이 헬퍼 팟을 위해 존재하므로 그 팟과 함께 사라져야 하고, 소유 참조가 회수 코드에 정책 존재를 알려주지 않아도 동결·삭제·실패 롤백 전 경로에서 회수되게 하는 이유가 코드에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 3 | 적용 범위 — 자격증명 소지자를 팟 네트워크로 올리는 건 게이트 뒤 타입뿐이므로 정책도 그 타입에만 필요하고, shell·claude-code 세션에 정책은 애초 제한되지 않던 워크로드의 조용한 동작 변경이 된다는 이유가 코드에 없다. |
| approval_gate_network_policy_test.go | `control-plane/test/approval_gate_network_policy_test.go` | 4 | 복원 라운드 — 복원은 첫 팟 쌍이 회수되기 전에 두 번째 팟 쌍을 만들므로 정책이 새 헬퍼 팟 소유의 별개 객체여야 들어오는 라운드가 나가는 팟과 함께 사라지는 경계를 물려받지 않는 이유가 코드에 없다. |
| e2e_a1 | `control-plane/test/e2e_a1_plane_separation_test.go` | 5 | 대조 설계 — control plane 절반이 부재를 단언하므로 같은 exec 가 세션 팟에서는 성공한다는 대조가 필요하고 그 대조가 `e2e_d1_pty_shell_test.go` 에 있다는 사실이 문서 포인터만으로는 복원되지 않는다. |
| e2e_b3 | `control-plane/test/e2e_b3_restore_integrity_test.go` | 3 | SSOT 포인터 — 커서 계약의 정본이 어느 설계 노트인지가 파일 안에서 드러나지 않는다. |
| e2e_c3 | `control-plane/test/e2e_c3_write_branches_test.go` | 3 | SSOT 포인터 — idle 분기가 도달 불가능하고 어느 문서에 등록돼 있는지가 파일 안에서 드러나지 않는다. |
| e2e_c4 | `control-plane/test/e2e_c4_session_switch_test.go` | 2 | SSOT 포인터 — 이 파일이 검증하는 시나리오의 정본 문서가 파일 안에서 드러나지 않는다. |
| e2e_d1 | `control-plane/test/e2e_d1_pty_shell_test.go` | 3 | SSOT 포인터 — 셸 워크로드 시나리오의 정본 문서가 파일 안에서 드러나지 않는다. |
| e2e_d1 | `control-plane/test/e2e_d1_pty_shell_test.go` | 2 | 시험 역할 — 가짜 클라이언트셋 단위 시험이 팟 스펙만 검증하고 결과로 생기는 프로세스만 배포된 팟이 보여서 이 파일이 사는 것이 무엇인지가 파일 이름에 없다. |
| e2e_d1 | `control-plane/test/e2e_d1_pty_shell_test.go` | 2 | 순서 계약 — 생성이 팟 Ready 와 control plane 의 셸 에이전트 도달 둘 다를 기다린 뒤에만 돌아와 셸이 이미 떴어야 하는 이유가 코드에 없다. |
| e2e_d2 | `control-plane/test/e2e_d2_shell_write_test.go` | 3 | SSOT 포인터 — 셸 워크로드 시나리오의 정본 문서가 파일 안에서 드러나지 않는다. |
| e2e_d2 | `control-plane/test/e2e_d2_shell_write_test.go` | 3 | 구분 방법 — `$((…))` 표식이 출력에 들어가는 것은 bash 가 줄을 확장해 실행했을 때뿐이라 PTY 에코로는 계산값이 없으니 「stdin 에 주입됨」과 「되돌아옴」을 구분하는 근거가 코드에 없다. |
| e2e_d2 | `control-plane/test/e2e_d2_shell_write_test.go` | 2 | 단언 논증 — 둘째 명령이 43 을 찍으려면 첫째가 같은 셸의 stdin 에 먼저 들어갔어야 하며 그것이 AC-D2 라는 사실이 단언에 없다. |
| e2e_d3 | `control-plane/test/e2e_d3_read_cursor_test.go` | 2 | SSOT 포인터 — 읽기 커서 시나리오의 정본 문서가 파일 안에서 드러나지 않는다. |
| e2e_d4 | `control-plane/test/e2e_d4_process_tree_test.go` | 4 | SSOT 포인터 — AC-D4 의 검증 방법이 named 하는 표식이 무엇인지(셸이 홈 디렉터리와 스크롤백을 아카이브로 얼리고 그 홈에서 새 셸로 녹는다는 것)가 파일 안에서 드러나지 않는다. |
| e2e_d4 | `control-plane/test/e2e_d4_process_tree_test.go` | 2 | 경로 계약 — 셸 에이전트의 상태 루트가 어느 환경 변수로 가리켜지는지(에이전트의 홈이 그 home/ 자식)가 코드에 없다. |
| e2e_d4 | `control-plane/test/e2e_d4_process_tree_test.go` | 2 | 구분 방법 — 표식이 셸이 실행 시점에 만들기 때문에 PTY 의 입력 에코에는 절대 없으니 실행된 출력만 일치할 수 있다는 근거가 코드에 없다. |
| e2e_d4 | `control-plane/test/e2e_d4_process_tree_test.go` | 2 | 커서 계약 — 동결 전 커서가 그대로 프리로드된 스크롤백을 계속 가리켜서 그 델타에 복원 후 출력만 남는 이유가 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 4 | SSOT 포인터 — 이 파일이 어느 AC 를 어느 프로비전더 대역으로 검증하는지가 파일 안에서 드러나지 않는다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 17 | 단언하지 않은 것의 이유 — 비차단 쓰기·큐 포화 429·16 MiB 절단 표식·실패 후 `--resume` 유지 네 가지가 왜 이 SUT 에서 단언되지 않는지, 그리고 비차단성은 어느 시험이 어떤 방식으로 잡는지(가짜 러너를 붙잡아 두는 방법)가 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 3 | 대조 방법 — 프롬프트가 서로 구분돼야 포착된 argv 를 어느 쓰기에 돌릴 수 있고 대역은 어느 쪽이든 같은 상수를 답한다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 5 | 명령줄 계약 — 한 턴이 claude-runner 프로세스 하나이며 `node` 와 스크립트 뒤에 `--model`·`--effort`·`--resume` 이 오는 형태이고 권한 모드·부분 메시지·시스템 프롬프트는 러너 자신의 것이므로 이 명령줄에 없다는 사실(AC-E2)이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 16 | 프로브 계약 — 프로브가 호출 외에는 아무것도 세지 않아야 하는데 자기 명령줄과 명령 치환이 띄운 서브셸의 명령줄이 매칭 플래그를 포함하고, 러너 경로만 언급한 프로세스도 호출이 아니므로 argv[0] 이 node 여야 하는 것, 그리고 그 두 방어벽이 없으면 드라이런이wrong 프로세스를 셌다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 2 | 기본값 계약 — 모델을 비워 두면 세션이 `platform-default` 별칭을 타고 팟이 자격증명 Secret 의 선택적 `model` 키에서 그 값을 찾는다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 3 | 마감 계약 — 셸 시험보다 훨씬 긴 마감의 이유가 그 호출이 살아 있는 bash 로의 입력이 아니라 콜드 CLI 시작(프로세스 시작·설정 로드·프로비전더 왕복)이라기 때문이라는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 3 | 검증력 — 표식이 트리 어디에도 없으니 버퍼에서 찾으면 진짜 `claude` 호출이 돌아 에이전트가 보조 텍스트를 내보냈다는 것(끝점이 닿는 것만이 아니라 전체 루프)이 증명된다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 2 | 시험 설계 — argv·일회성 수명·직렬 큐잉이 모두 프로세스의 성질이라 컨테이너 프로세스 표를 한 번 훑으면 셋을 함께 검증한다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 2 | 순서 계약 — 쓰기 전에 샘플링을 시작해야 첫 호출이 세션 생성과 프로브 부착 사이에 끼어들 수 없다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 2 | 경로 계약 — 팟이 이미지의 claude-runner 래퍼를 띄우고 그것이 스크립트에서 node 를 exec 하며 이 저장소의 어떤 매니페스트도 runner 바이너리를 정하지 않는다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 2 | 검사 순서 — 한도가 세션 활성화보다 먼저 검사되므로 출력 커서가 움직일 수 없다는 사실이 코드에 없다. |
| e2e_e2 | `control-plane/test/e2e_e2_prompt_invocation_test.go` | 5 | 단언 논증 — 두 번째로 승인된 프롬프트가 거부가 큐에 들어간 적 없음을 증명하는 이유(프롬프트가 순서대로 도니라 초과분이었다면 그 답이 앞에 앉았을 것)와, 표식이 하나뿐이라는 사실이 413 이 쓰기 단위이지 세션 전체의 종결이 아님을 함께 보이는 근거가 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 6 | 등록·시험 설계 — 이 파일이 어느 등재 규칙으로 비-AC 매칭 단위인지, 답하는 서비스 외 경로 전부가 진짜여야 TLS 없는 대역이나 아무것도 신뢰하는 프록시도 통과하는 약한 시험이 되는 이유가 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 4 | 표식 — 표식이 배포 매니페스트에서 오고 트리 어디에도 없으므로 세션 팟 안에서 찾으면 바이트가 캐시나 기본값이 아니라 그 배포에서 왔다는 사실이 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 3 | 도구 계약 — `-sS` 가 본문을 깨끗이 유지하면서 전송 오류를 드러내고 `--fail-with-body` 가 프록시 5xx 를 본문까지 닿는 비정상 종료로 바꾸는 이유가 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 3 | 분리 이유 — 단일 JSON 객체로만 답하는 프로비전더는 배포된 SUT 에서 프록시의 증분 전달 경로를 건드리지 않으므로 이 경우를 따로 두는 이유가 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 2 | 출처 — 이름이 예시이고 지시자가 대역의 것이며 둘 다 어디에 적혀 있는지가 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 4 | 회귀 방어 — 대역이 tool_use 를 내보내지 않으면 이음매 집합도 허용 목록도 그대로 통과해 승인 왕복이 모든 게이트 초록인 채로 진입 불가능으로 돌아간다는 사실이 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 2 | 스트림 구분 — 도구 호출은 input_json_delta 로 스트리밍돼 다른 스트리밍 경우가 보지 못하는 형태라는 사실이 코드에 없다. |
| e2e_provider | `control-plane/test/e2e_provider_reachability_test.go` | 3 | 주입 증명 — 대역이 플랫폼 토큰 외에는 401 로 답하므로 표식을 담은 답이 주입이 일어나고 위조 헤더가 버려졌다는 것을 증명한다는 사실이 코드에 없다. |
| e2e_smoke | `control-plane/test/e2e_smoke_test.go` | 3 | 등록 — 이 파일이 어느 등재 규칙으로 비-AC 매칭 단위인지가 파일 안에서 드러나지 않는다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 12 | 시험 설계 — 가짜 클라이언트셋으로 무엇까지 볼 수 있고 무엇(MCP 컨테이너가 쓴 파일을 워크로드가 읽는 것·동결 복원을 견디는 볼륨)은 아직 구현되지 않아 나머지가 docs/doc-tracker.md 에 있는지를 밝히고, 볼륨이 opt-in 이라 클레임을 기대하는 모든 경우가 클래스를 설정하고 다른 쪽은 별도 시험이 담당한다는 사실을 담는다. 파일 이름이 e2e_* 가 아닌 이유(그 glob 은 AC↔e2e 매핑의 매칭 단위이고 AC-F5 전용 e2e 파일은 docs/test/e2e.md 등재 행을 요구하는데 이 스위트가 소유하지 않는다)도 여기서만 복원된다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 3 | 대역값 — 테스트 클래스가 실제 클러스터의 클래스 이름이 아니고, 시험하는 것이 설정된 이름이 클레임에 닿는지가 특정 이름이 아니라는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 3 | 해석 경로 — mountPath 가 팟의 볼륨 이름을 클레임까지 해석하므로 단언되는 것은 이름이 아니라 컨테이너가 실제로 보는 클레임이라는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 성질 — ReadWriteMany 가 두 팟이 볼륨을 동시에 붙드는 성질 그 자체라 단언으로 확인한다는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 4 | 함정 — 빈 문자열은 정적으로 프로비저닝된 볼륨에만 묶는 뜻이라 동적으로 프로비저닝하는 클러스터에서 클레임이 영원히 Pending 이고, 볼륨이 opt-in 이라 설정된 클래스는 항상 있다는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 기본값 — ReadWriteMany 클래스를 가진 클러스터는 기본 이름 아래에 두는 경우가 드물어 설정된 이름이 클레임에 닿아야 하는 이유가 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 핵심 성질 — AC-F5 의 핵심이자 잘못된 리팩터링이 가장 먼저 깨는 지점(같은 클레임·같은 경로·프록시 컨테이너 옆이 아님)이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 격리 — 마운트는 컨테이너별이라 같은 팟의 프록시 컨테이너도 그 경로를 보면 안 되는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 3 | 권한 의존 — 회수가 이 참조를 따르는 GC 이라 deploy/base/rbac.yaml 이 클레임에 삭제 권한을 주지 않는 이유와 참조 단언이 그 의존을 확인할 수 있는 유일한 자리라는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 라운드 — 나가는 라운드의 클레임을 재사용하면 들어오는 팟의 볼륨이 회수될 팟에 묶인다는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 2 | 적용 범위 — 볼륨을 나눌 두 팟이 있는 타입은 이 타입뿐이라 다른 타입에 클레임을 만들면 클러스터 저장소가 원래 필요 없던 타입의 의존이 된다는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 4 | opt-in 자체 — 모든 클래스가 노드 로컬인 클러스터엔 ReadWriteMany 클레임의 답이 없는데 게이트 세션은 그래도 서 있어야 하므로 설정 안 함은 클레임 없음이 아니라 AC-F5 이전 모양의 팟이라는 뜻인 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 4 | 경로 해석 — 두 컨테이너에 알려주는 경로는 상수가 아니라 마운트에서 해석하는데, 데이터 플레인이 필요한 건 「어떤 디렉터리」가 아니라 자기 팟이 클레임을 붙인 그 자리라 마운트를 옮기고 env 를 잊으면 MCP 가 아무것도 마운트되지 않은 자리에 쓰게 된다는 사실이 코드에 없다. |
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 1 | 보조 팟 없는 타입 — 볼륨을 나눌 상대 팟이 없는 타입은 볼륨과 경로를 알려줄 대상도 아니라는 사실이 코드에 없다.
| approval_gate_shared_volume | `control-plane/test/approval_gate_shared_volume_test.go` | 5 | opt-in 반대쪽 — 파일을 다루지 않는 컨테이너에는 디렉터리를 알려주지 않아 마운트가 만드는 분할과 같고, 클레임이 없으면 경로도 없어 데이터 플레인이 AC-F5 이전 모양으로 떨어지며 보조 팟 없는 타입에도 볼륨을 알려줄 게 없다는 사실이 코드에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 3 | 시험 소유 — 이 파일이 제출된 팟 스펙을 검증하고 그 절반의 소유자가 docs/test/e2e.md 에 적혀 있다는 사실이 파일 이름에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 2 | 하위 호환 — 타입 축 이전의 호출자가 이전과 같은 팟을 계속 받는다가 이 경계에서도 기본값이 유지된다는 사실이 코드에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 2 | 값 성격 — 값이 자격증명이 아니라 주소라 ConfigMap 에 없어도 생산 기본값이 그대로 남는다는 사실이 코드에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 2 | 선택성 — codex 와 마찬가지로 키 없는 Secret 은 프록시가 설정되지 않은 상태로 시작해 세션이 K3s MCP 도구·플러그인 없이 돌아간다는 사실이 코드에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 3 | CA 짝 — 프로비던더 CA 가 짝지어진 자격증명과 함께 가고 선택적이라 공개 인증서를 쓰는 게이트웨이는 키를 아예 빼고 프록시가 시스템 풀에 남는다는 사실이 코드에 없다. |
| workload_type_orchestrator | `control-plane/test/workload_type_orchestrator_test.go` | 3 | 거부된 대안 — 셸 이미지로 조용히 대체하면 호출자는 돌리지 않는 워크로드를 주장하는 세션을 받게 되고 그것이 수렴 모델이 거부하는 「스텁 뒤 게이트」 모양이라는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 10 | 소유 — 루프백 API 가 워크로드의 것이고 스케줄러(라운드 실행)와 작업 결과 수거(워커 영수증 읽기)가 둘 다 같은 에이전트의 호출자이므로 누구도 그 에이전트에 닿는 방법을 소유하지 않는다는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 2 | 제한 — 호출마다 모든 호출자가 같은 팟의 사이드카라 그때까지 답하지 않은 레인은 앞으로도 답하지 않는다는 전제로 호출을 제한하는 이유가 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 2 | idle 정의 — 큐 상태가 idle 인 것은 새 프롬프트가 바로 턴을 시작할 수 있을 때뿐(실행 중·대기 중이 없고 워커도 입장도 잡고 있지 않을 때)이라는 정의가 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 4 | 단일 주소 — 레인들이 하나의 리스너와 경로 접두사라 기본 주소 하나로 둘 다를 서브하고 잘못 잡을 두 번째 포트도 팟 밖에서 새로 닿는 것도 없다는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 3 | monitor 판단 — 이 팟이 쌍을 띄우는지는 monitor 여부로 갈리고, monitor 가 없으면 대화 하나만 닿으며 monitor 의 일정이 사람의 채팅에서 조용히 돌지 않고 거절된다는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 3 | 부모 경로 — 부모 레인은 에이전트 자신의 경로를 그대로 둬서 레인을 모르는 세션의 호출자는 이전과 정확히 같은 것에 닿는다는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 3 | 영수증 폴백 — 이 프롬프트에 대해 레인이 발급한 영수증이고, 너무 오래된 레인은 영수증 없이 답하니 호출자는 예전처럼 큐 상태로 정산한다는 사실이 코드에 없다. |
| agent_loopback | `data-plane/cmd/agent/agent_loopback.go` | 2 | 읽기 범위 — 상태만 읽고 턴의 출력은 레인의 대화 소유라 사이드카가 사본을 들고 있을 바가 없다는 사실이 코드에 없다. |

유지 목록의 줄 수 합은 **334**다 — 원장 `완료` 네 행(51 + 31 + 223 + 29 = 334줄)과 같고, 판정 줄 수는 걷기 전 336줄(334 유지 + 2 제거)이다.

## 범위 밖 (이번 패스가 건드리지 않은 것)

- **L 표면 미판정 잔여** — 열린 형제 판정 PR 이 `완료` 로 올리거나 손대고 있는 행 287행/14,067줄. 다음 판정 슬라이스의 몫이다.
- **미점유 덩어리 1개** — `data-plane/cmd/agent/` 축 26개 파일 505줄. 덩어리 하나가 400줄 예산을 넘어서 다른 덩어리와 함께 가져갈 수 없다.
- **D 표면 미판정 5행/179줄 · E 표면 미판정 47행/137줄** — 전부 열린 PR 이 손대는 파일이라 이번 슬라이스의 범위가 아니다.
