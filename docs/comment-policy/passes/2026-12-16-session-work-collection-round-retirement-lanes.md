# 19차 판정 패스 — 세션 작업 수거·회차 퇴역·저장 형식·레인 계열 (2026-12-16)

**범위** — `data-plane/cmd/agent/` 세션 작업 계열 8개 파일 · `control-plane/internal/adapter/` 3개 파일 · `.github/workflows/test.yml` 1개 파일.
L 표면 13행 400줄(판정 전 실측): `.github/workflows/test.yml` 62 · `data-plane/cmd/agent/session_work_cancel_legacy_test.go` 84 ·
`data-plane/cmd/agent/session_work_round_retire_test.go` 63 · `data-plane/cmd/agent/stored_format_test.go` 47 ·
`data-plane/cmd/agent/session_work_collect_test.go` 30 · `control-plane/internal/adapter/agent/lane_test.go` 25 ·
`data-plane/cmd/agent/session_work_review_turn_contract_test.go` 21 · `data-plane/cmd/agent/session_work_completion_test.go` 17 ·
`data-plane/cmd/agent/session_work_open_decision.go` 14 · `data-plane/cmd/agent/session_work_terminal_contract_test.go` 13 ·
`data-plane/cmd/agent/session_work_review_answer_test.go` 10 · `control-plane/internal/adapter/k8s/shell_security.go` 10 ·
`control-plane/internal/adapter/agent/work_error_test.go` 4.

**판정 기준** — `docs/comment-policy/README.md` 「필요성 시험」: 이 주석을 지우면 이 코드를 고치러 온
사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가.
**결과** — 제거 6줄 · 유지 394줄(아래 유지 목록의 사유 한 문장씩).

## 걷은 것 — 6줄

| 자리 | 댄 사유 | 지운 이유 |
| --- | --- | --- |
| `session_work_collect_test.go` · `turn_collect` 거절 앞 | 없음 | 바로 아래 단언이 「아무것도 수거할 수 없다」 를 같은 말로 말하고 있어 지워도 읽는 사람이 잃는 사실이 없다. |
| `session_work_round_retire_test.go` · 사람의 읽기 묶음 앞 | 없음 | 아래 네 호출이 무엇을 읽는지 이미 보여 주고 그 위에 서술만 얹은 것이다. |
| `session_work_round_retire_test.go` · 모니터 레인 목록 단언 앞 | 없음 | 아래 단언이 남은 두 도구가 모니터 레인에 있는지 똑같이 검사한다. |
| `session_work_round_retire_test.go` · 합의된 기록 단언 앞 | 없음 | 「중요한 것이 다 남아 있다」 라는 말은 아래 단언과 실패 문구가 이미 말하는 것과 같다. |
| `stored_format_test.go` · 답 턴 단언 앞 | 없음 | 아래 단언이 턴 목록에서 그 답과 사람의 말을 찾아 비교한다. |
| `stored_format_test.go` · 답 재시도 단언 앞 | 없음 | 아래 단언이 같은 id 와 말이 턴으로 재생되는지 검사한다. |

## 유지 — 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `test.yml` · 파일 머리 | 이 워크플로에 단독 트리거가 없고 어떤 검사가 이미지 없이 domaja는지, 어떤 검사가 kind e2e 쪽에 있는지는 코드로 드러나지 않아 게이트를 어디에 붙여야 하는지 알 수 없다. |
| `test.yml` · 문서 게이트 묶음 | 게이트를 잡으로 쪼개면 러너 기동 비용이 검사 시간보다 커진다는 관측 사실이 코드에 없다. |
| `test.yml` · 충실도 seam 게이트 | 허용목록의 상한이 왜 줄어들 수만 있는지는 검사기 바깥의 계약이라 스텝만 보고는 알 수 없다. |
| `test.yml` · mockup seam 게이트 | 이 게이트가 렌더 충실도 쪽이고 앞 게이트가 e2e 충실도 쪽이라는 분담이 코드에 없어 어느 검사가 무엇을 막는지 알 수 없다. |
| `test.yml` · 주석 원장 게이트 | 원장 게이트가 없으면 판정된 범위에 더해진 주석이 영영 미판정으로 남는다는 사실이 워크플로에 드러나지 않는다. |
| `test.yml` · 시나리오 1:1 게이트 | 시나리오마다 선언 파일이 정확히 하나여야 하고 예외·유예 행을 어떻게 회계하는지 규정된 곳이 없다. |
| `test.yml` · 문서 허브 게이트 | 문서를 더한 PR 이 허브를 고치지 않으면 그 문서가 포털에서 사라진다는 실패 양상이 코드에 없다. |
| `test.yml` · PRD 모양 게이트 | PRD 가 덧붙이는 단락으로 AC 가 다시 불어나는 것을 막는다는 규칙이 코드에 없다. |
| `test.yml` · setup-go 캐시 | cache-dependency-path 를 주지 않으면 go.sum 을 못 찾아 vet 이 매번 ~60s 라는 관측 사실이 코드에 없다. |
| `test.yml` · e2e vet | e2e 시험이 위 vet 에 걸리지 않아 깨진 시험 파일을 잡아낼 곳이 클러스터 잡 하나뿐이라는 사실이 코드에 없다. |
| `test.yml` · in-process 하네스 | 배포본 kind SUT 판본과 이 하네스 판본이 다르고 셸 아카이브 회전은 SHELL_ARCHIVE_ENABLED 가 있어야 도는다는 사실이 코드에 없다. |
| `test.yml` · envtest 잡 | controller-runtime/envtest 를 중첩 모듈 안에 가둔 이유가 주 모듈에 런타임 의존이 없어야 하기라는 사실과 함께 코드에 없다. |
| `test.yml` · envtest 캐시 | 바이너리 버전 키가 ENVTEST_K8S_VERSION 이고 캐시가 맞으면 다운로드 없이 경로만 돌려준다는 사실이 코드에 없다. |
| `test.yml` · 여정 게이트 | 구조는 파일로 셀 수 있지만 버튼이 실제로 다음 단계로 데려가는지는 DOM 을 굴려야 안다는 사실과, 판정 기준만 있고 집행이 없으면 그 기준이 조용히 썩는다는 판단이 코드에 없다. |
| `test.yml` · tools/ 분리 | tools/ 가 제품 코드가 아니라 문서 게이트 전용 하네스라 web/ 과 의존성을 나눈다는 사실과 락파일을 ci 로 고정 설치한다는 사실이 코드에 없다. |
| `test.yml` · node:test 러너 | node:test 를 고른 이유(실패 메시지에 어느 규칙의 어느 단계가 나온다)가 코드에 없다. |
| `lane_test.go` · 파일 머리 | 레인으로 오가는 것이 경로 접두사 하나뿐이라는 사실(AC-N11)이 코드 형태만으로는 드러나지 않는다. |
| `lane_test.go` · lanePod 픽스처 | 픽스처가 어떤 경로를 기록하고 에이전트 자신의 경로와 모니터 접두 경로를 따로 답하는지 코드에 없다. |
| `lane_test.go` · TestLaneCallsLandOnTheLanesOwnPath | 부모 레인이 곧 에이전트 자신의 경로라서 레인을 모르는 호출자가 사람의 채팅에 닿는다는 설계 이유가 코드에 없다. |
| `lane_test.go` · 레인별 읽기 | 각 레인의 읽기가 그 레인의 대화만 보고 다른 대화를 보이지 않는다는 규칙이 코드에 없다. |
| `lane_test.go` · 레인 없는 읽기 | 레인 없는 읽기가 파드의 자기 읽기와 바이트 단위로 같아야 한다는 호환성 근거가 코드에 없다. |
| `lane_test.go` · 포트 하나 경계 | 요청된 모든 경로가 자기 경로 또는 그 접두사 아래여야 하고 바깥에 아무것도 추가되지 않아야 한다는 경계가 코드에 없다. |
| `lane_test.go` · TestLanePathPrefixRefusesWhatIsNotALane | 관리자가 아닌 레인은 요청을 보내기 전에 거절되고 그래서 오타가 엉뚱한 대화의 경로로 가지 않는다는 사실이 코드에 없다. |
| `lane_test.go` · TestLanesComesFromThePod | 레인 목록이 파드의 자기 답이고 그런 경로가 없으면 「레인 없는 파드」가 아니라 지원하지 않는 것으로 읽혀야 한다는 구분이 코드에 없다. |
| `lane_test.go` · 오류 구분 | «no such route» 가 아닌 오류는 오류로 남아야 하며 실패하는 파드가 대화 하나를 도는 파드로 읽히면 안 된다는 규칙이 코드에 없다. |
| `lane_test.go` · 릴레이 | 릴레이가 이름 붙은 레인의 자체 /steer 에 닿고 부모 레인은 맨 경로를 지킨다는 계약(AC-J9·AC-N11)이 코드에 없다. |
| `lane_test.go` · 이름 없는 레인 | 이 배포에 이름이 없는 레인은 아무것도 보내기 전에 거절된다는 규칙이 코드에 없다. |
| `work_error_test.go` · 파일 머리 | 거절된 검토 답변이 슬롯의 코드(task_closed·not_in_review)로 분류되고 그 둘이 다시 읽을 화면이 아니라 충돌로 보고된다는 뜻(AC-N7)이 코드에 없다. |
| `shell_security.go` · ShellUserID | 셸 컨테이너가 도는 UID 가 `data-plane/Dockerfile` 이 만드는 `session` 계정과 같아야 `id`·프롬프트·git 이 이름 있는 사용자를 보는 이유가 코드에 없다. |
| `shell_security.go` · shellSecurityContext | 임의 사용자 명령을 도는 워크로드가 하나뿐이고 루트 파일 시스템을 쓰기 가능하게 둔 이유(홈은 state EmptyDir 에 있어도 /tmp·/var/tmp 로는 써야 함)가 코드에 없다. |
| `shell_security.go` · workloadPodSecurityContext | 하드닝된 파드에 fsGroup 을 주는 이유(state EmptyDir 와 그 안으로 이름을 옮기는 복원이 셸 사용자 그룹 소유여야 함)가 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 파일 머리 | 퇴역한 `blocked` 바이트가 취소 백필에게 두 가지 답(옛 이미지가 쓴 바이트는 알 수 없음으로 읽고 두고, 오늘의 writer 는 그 말을 거부함)이라는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · legacyBlockedFixture | 픽스처가 옛 이미지가 남겼을 법한 행(상태 바이트·부모 장부·이미 가져간 턴)을 직접 심고 task_put 을 쓰지 않는 이유(이 이미지의 writer 로는 그 행을 만들 수 없다)가 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 활성 작업 먼저 | raw SQL 이 닿기 전에 작업 네임스페이스와 그 표가 이미 있어야 하는 순서가 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 사람 대기 행 | 근거 없이 사람을 기다리는 옛 행이 가장 흔하다는 관측이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 기계 대기 행 | 기술 대기를 실행 중으로 읽던 해석이 퇴역했기에 그 행도 검토로 읽힌다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 사람+취소 문장 | 사람을 기다리면서 취소 문장까지 지닌 행이 두 변경이 실제로 부딪히는 자리라는 사실(문장은 구조화라 읽을 수 있고 작업은 살아 있어 실행하면 안 된다)이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 기계+취소 문장 | 기계 대기도 같은 이유로 거절되고 바이트가 아니라 보이는 상태 이름으로 보고된다는 구분이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 이미 가져간 턴 | 백필이 이미 가져간 턴을 건드리면 안 되고 답 없는 질문은 사람 대기 두 행에만 있다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 첫 절반 시험 | 이 시험이 두 절반의 첫째이며 무엇을 묻는지(읽는 사람이 무엇을 보고 백필이 무엇을 결정하고 무엇이 움직였는지)가 코드에서 알 수 없다. |
| `session_work_cancel_legacy_test.go` · 읽는 사람 | 퇴역한 단어는 이 이미지가 모르는 상태라 알 수 없음으로 읽히고 바이트가 답으로 곁에 붙는다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 전 행 모습 | 일회성 작업 전의 행을 도구로 읽어 보는 방식(우회하지 말고)으로 읽어야 한다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 건조·실행·재실행 | 멱등이 아닌 일회성 작업은 타임아웃 뒤 다시 돌릴 수 없고 타임아웃이 이 작업의 끝이 될 방식이라는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 보고 가능한 두 행 | 구조화 문장을 지닌 두 행만 보고 가능하고 나머지 둘은 아무 말 없이 조용히 넘긴다는 규칙이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 사유 문구 | 사유가 보이는 상태 이름과 옛 바이트를 함께 적어야 아무도 더 이상 보고되지 않는 상태를 찾지 않는다는 규칙이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 아무것도 안 움직임 | 백필이 무엇을 건드리지 않아야 하는지(바이트·상태·제목·버전·턴·부모 장부)와 원제목 기록을 새로 깔지 않는다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 보여준 턴 | 사람에게 실제로 보여준 턴이 단어 그대로 남아야 하고 백필이 질문을 다시 쓰면 상태를 읽어온 역사를 고치는 셈이라는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 두 번째 절반 | 오늘의 writer 가 퇴역한 단어를 거부하고 아무것도 표에 못 쓰는다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 세 번째 질문 | 사람을 기다리는 작업이 실제로 `cancelled` 에 닿는 길(일회성 작업은 살아 있는 행을 거절하므로 보통 길로 가고 그 길은 제출된 요청으로 잠근다)이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 답하기 전 | 사람이 답하기 전에는 검토에서 아무것도 나가지 않고 `cancelled` 도 예외가 아니라는 규칙(답하지 않은 사람 없이 부른 것은 답 없이 재개한 것과 같은 잘못)이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 거절 후 그대로 | 거절이 작업의 질문과 상태를 그대로 뒀다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 답의 처리 | 사람이 자기 말로 소환을 요청하면 그 요청이 작업을 받고 같은 트랜잭션에서 검토가 계획으로 바뀐다는 규칙이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 요청만 저장 | 요청은 저장돼도 검토가 열려 있으므로 작업이 끝난 게 아니고 곧바로 `cancelled` 로 뛰면 질문이 바닥에 버려진다는 사실이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 보통 길 | 통과로는 보통 길(모니터가 돌아온 것을 읽고 연 검토를 닫고 읽은 버전으로 상태를 쓰고 `remaining` 은 취소 자체를 말함)이라는 규칙이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 취소 뒤 읽히기 | 취소된 작업이 무엇을 위한 것이냐(나중에 읽히기 위한 것) — 사람의 말과 그 검토가 모두 살아남아야 하는 이유가 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 한 요청 한 영수증 | 같은 요청을 다시 보내도 두 번째 턴이 되지 않는다는 규칙이 코드에 없다. |
| `session_work_cancel_legacy_test.go` · 기다리는 사람이 없을 때 | 취소 자체에는 문이 없고 답하지 않은 질문에만 문이 있다는 구분이 코드에 없다. |
| `session_work_collect_test.go` · 파일 머리 | 관측 표를 버전 7 슬롯이 어떤 모습으로 가졌는지와 이 이미지는 그 표를 만들지 않는다는 사실이 코드에 없다. |
| `session_work_collect_test.go` · 여는 시점의 이관 | 옛 이미지가 답을 관측 행에 남기고 모니터가 옮길 때까지 기다렸다는 사실과 여는 시점에 무엇이 어디로 옮겨지는지(영수증과 워커의 끝은 디스패치 기록으로, 수락된 seq 와 최종은 열린 턴으로, 최신 판단은 완료 판정으로)가 코드에 없다. |
| `session_work_collect_test.go` · 되돌리기 | 슬롯을 버전 7 이 남긴 모습으로 되돌리는 무엇(답이 관측 행에만 있고 턴과 디스패치 기록에는 수거된 게 없음)이 코드에 없다. |
| `session_work_collect_test.go` · 재요청 없음 | 영수증을 읽은 레인이 다시 읽히지 않는다는 규칙(기록이 이미 끝을 안다)이 코드에 없다. |
| `session_work_collect_test.go` · writer 는 답을 못 쓴다 | 새 턴에는 작업을 맡은 워커가 없고 요청은 부모의 답을 수거해 닫히므로 어느 턴에서든 writer 가 돌아온 것을 대신 쓰지 않는다는 규칙이 코드에 없다. |
| `session_work_collect_test.go` · 수거된 영수증 | 수거된 영수증이 디스패치가 도착했다는 증명이므로 «첫 번째가 도착하지 않았다» 는 탈출구가 닫힌다는 규칙이 코드에 없다. |
| `session_work_collect_test.go` · 완료 기준 인용 | 모니터는 지금의 완료 기준을 그대로 인용하고 이전 기준 사본은 남기지 않으므로 결과가 돌아온 시점의 기준을 인용한 판정은 거절된다는 규칙이 코드에 없다. |
| `session_work_collect_test.go` · 버전 8 슬롯 | 버전 8 이 판정을 완료 검사 이름 아래에 두었던 사실과 여는 시점의 표 이름 변경·슬롯 버전 이동·두 표를 함께 가진 슬롯의 거절이 코드에 없다. |
| `session_work_completion_test.go` · 카운터 픽스처 | 판정이 바꾸는 카운터의 답이 작업 옆에 있으므로 이 픽스처가 퇴역한 호출을 쓰지 않아도 된다는 사실이 코드에 없다. |
| `session_work_completion_test.go` · legacyVerdictRecordArgs | 이 도우미가 남겨둔 이유(퇴역한 completion_check 별칭과 task_put 위의 거부를 다루는 검사만을 위한 것)가 코드에 없다. |
| `session_work_completion_test.go` · 완료 판정 계약 | 완료 판정이 모니터의 판단이고 task_book_put 으로 쓰이며 그곳에서 검증되고 완료를 요구한다는 계약(AC-N19), 그리고 task_put 으로는 완료도 그 기준과 다른 기준도 못 쓴다는 규칙이 코드에 없다. |
| `session_work_completion_test.go` · 제목 정정 | 완료된 작업의 제목 정정이 두 번째 입구가 아니라는 규칙이 코드에 없다. |
| `session_work_completion_test.go` · 옛 스킬 이름 | 옛 스킬이 판정을 completion_check 라고 부르는 모니터도 같은 방식으로 읽히고 두 이름을 다른 값으로 함께 보내면 거절된다는 규칙이 코드에 없다. |
| `session_work_open_decision.go` · 파일 머리 | 옛 이미지가 만든 슬롯의 트리거 본문이 남아 있고 그 본문은 `blocked` 행도 검토로 본다는 사실(오늘 그 단어 아래로는 아무 행도 쓰이지 않는다)이 코드에 없다. |
| `session_work_open_decision.go` · 턴 순서 | 기록이 물리적 턴 id 순으로 남고 검토 카드에서 앱은 latest_turn.id 를 제출하므로 투영과 제출 트랜잭션이 같은 제안을 골라야 한다는 규칙이 코드에 없다. |
| `session_work_open_decision.go` · 미결 제안 | 미결 제안을 기록 자체에서 찾아내는 근거(검토 중인 작업은 새 턴을 받을 수 없으므로 마지막 턴이 질문이 있는 턴이다)와 퇴역한 장부가 옛 턴 id 사본을 담았다는 사실이 코드에 없다. |
| `session_work_review_answer_test.go` · 파일 머리 | 버전 6 슬롯을 열 때 검토 답 이름으로 오르는 절차(결정 기록은 행과 함께 이름이 바뀌고 통지 기록은 버려지고 트리거 본문이 새 출처를 세도록 다시 지어진다)가 코드에 없다. |
| `session_work_review_answer_test.go` · 되돌리기 | 슬롯을 버전 6 이 남긴 모습으로 되돌린다는 사실이 코드에 없다. |
| `session_work_review_answer_test.go` · 재시도 | 이름 바꾸기 전 라우트가 저장한 id 의 재시도는 그 저장의 재시도로 보고 이미 있는 턴으로 답한다는 규칙이 코드에 없다. |
| `session_work_review_answer_test.go` · 충돌 | 같은 id 에 다른 말이 오면 새 답이 아니라 충돌이라는 규칙이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 파일 머리 | 평범한 턴 쓰기는 아무것도 묻지 않고(AC-N13) 거부에도 카운터가 오르지 않으며 사람의 말은 영향받지 않는다는 계약이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 수락된 seq | 수락된 seq 는 워커 자신의 영수증에서 왔고 turn_patch 가 그것을 바꾸거나 지울 수 없다는 규칙이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 요청 종결 | 요청은 끝을 쳐서 닫히지 않고 거기에 묶인 부모의 답도 없으면 수거할 것도 없다는 규칙이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 러너·에이전트·사이드카 | 러너가 정해진 말을 주고 에이전트가 티켓을 붙이고 출력 범위를 정해 턴을 끝내며 사이드카가 MCP 를 따로 처리한다는 역할 분담이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 답 읽기의 효과 | 답을 읽는 것만으로 워커의 영수증·seq·최종이 턴에 실리고 writer 가 친 것은 그것으로 대신하지 않는다는 사실이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 세션 커서 | 이 코드가 쓰던 세션 커서가 퇴역으로 버려지는 사실 중 하나이고 워커의 seq 와 끝은 모든 읽는 사람이 물어보는 디스패치 기록에 있다는 사실이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 선택 lane 거절 | 선택이 turn_patch 를 움직일 수 있어 인자 앞이 아니라 작업 단위로 거절되고 그 거절은 도구 자신의 것(AC-N17, checkDirectWrite)이며 아무것도 선택되지 않은 기본 상태는 이 부모가 아무 작업의 기록도 쓰지 않는다는 사실이 코드에 없다. |
| `session_work_review_turn_contract_test.go` · 부모 답 수거 | 부모의 답을 수거하면 아무것도 치지 않고도 한 걸음으로 요청이 닫히며 말과 끝 모두 writer 의 것이 아니라는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · roundWalk | regular round 가 지금 모니터가 하는 그대로인지(계획 일과 실행 중인 일을 각각 커서로 나눠 페이징하고 그 페이지의 모든 작업에 열린 턴을 또 페이징)코드에서 알 수 없다. |
| `session_work_round_retire_test.go` · armRetiredRosterTripwire | 트립와이어가 이름 붙은 퇴역 표의 모든 읽기와 쓰기를 조용히 실패시키면서 행은 남기는 방식(표를 옮겨 두고 아무도 만들지 않는 표를 골라 둔 view 를 놓는다)과 모든 이름 변경이 view 보다 먼저여야 하는 이유(ALTER TABLE RENAME 이 이미 있는 view 를 다시 파싱한다)가 코드에 없다. |
| `session_work_round_retire_test.go` · disarmRetiredRosterTripwire | 무장한 뒤 사람이 소유한 것이 변하지 않았음을 증명할 수 있게 행을 원래 이름으로 되돌리며 view 가 이름 변경보다 먼저 가는 이유가 코드에 없다. |
| `session_work_round_retire_test.go` · 트립와이어 대조군 | 트립와이어가 아무것도 잡지 못하면 아래 두 시험이 아무 말 없이 통과하므로 이 하나가 명시적으로 명단을 건드려 읽기와 쓰기가 모두 실패하는지 따지는 대조군이라는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 전체 회차 | 회차 전체가 트립와이어를 무장한 채 돌아가고 아무것도 건드리지 않는다는 계약(걷기·예약·감사·사람의 읽기·재시작이 모두 무장 상태로 이뤄진다)이 코드에 없다. |
| `session_work_round_retire_test.go` · 옛 슬롯 | 슬롯이 옛 이미지의 명단과 그 행까지 그대로 들고 있다는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 걷기 | 걷기가 명단 없이도 처리할 수 있는 일을 찾아야 한다는 요구(명단을 건드리면 무장된 트립와이어가 실패로 드러낸다)가 코드에 없다. |
| `session_work_round_retire_test.go` · 예약 | 예약과 그 허가와 감사가 명단 없이도 끝나야 한다는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 재시작 | 재시작이 슬롯을 열 때 명단을 되살리지도 읽지도 않아야 한다는 규칙이 코드에 없다. |
| `session_work_round_retire_test.go` · 사람의 소유 | 사람이 소유한 것은 움직이지 않았어야 한다는 기준(명단의 행 수는 그대로여야 한다)이 코드에 없다. |
| `session_work_round_retire_test.go` · 표가 아예 없을 때 | 표를 통째로 떨어뜨린 뒤에도 회차가 돌고 재시작이 그 표를 다시 만들지 않아야 하며 이것이 통제된 드롭이 슬롯을 남기는 모양이라는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 지금 이미 만든 DB | 이 이미지가 만든 DB 에는 그 표가 없었다는 사실과 그래도 시험이 준성을 말하지 않고 드롭 뒤 모양을 말하도록 드롭한다는 것이 코드에 없다. |
| `session_work_round_retire_test.go` · 재열기 | 다시 열 때 재사용이 일어날 수 있으므로 드롭 직후만이 아니라 실제 재시작 뒤에 확인한다는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 도구 목록 | 두 명단 호출이 모든 레인의 목록과 디스패치에서 사라지고 옛 목록을 들고 있는 모니터는 «unknown tool» 이 아니라 그 자리를 대신하는 두 걷기를 안내받는다는 계약이 코드에 없다. |
| `session_work_round_retire_test.go` · 백업이 문 | 백업이 드롭을 문다는 사실(자기 슬롯 전체의 자기 증명 복사본·자체 무결성 검사 통과·드롭 대상 행이 그 안에 있음)이 코드에 없다. |
| `session_work_round_retire_test.go` · 미검증 보고서 | 검증되지 않은 보고서는 아무것도 허가하지 않고 표가 그대로 남는다는 규칙이 코드에 없다. |
| `session_work_round_retire_test.go` · 다른 슬롯 보고서 | 다른 슬롯에 대한 보고서를 이 슬롯에 겨눌 수 없다는 규칙이 코드에 없다. |
| `session_work_round_retire_test.go` · 복사본의 독립 복원 | 복사본이 스스로 열려 자체 무결성 검사를 통과하고 퇴역 행과 합의된 기록을 그대로 들고 있다는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 드롭의 범위 | 드롭은 그때야 실행되고 명단과 그 명단만 지닌 색인(包括 이 이미지가 만들지 않은 정산기 색인)만 가져가고 다른 것은 건드리지 않는다는 계약이 코드에 없다. |
| `session_work_round_retire_test.go` · 헤더 보존 | 헤더가 보존되어야 하는 대상(스키마·그 행·그 행의 값)이라는 사실이 코드에 없다. |
| `session_work_round_retire_test.go` · 재시도 | 이미 드롭된 슬롯에 다시 적용한 것은 두 번째 드롭도 오류도 아니라 같은 답이라는 규칙이 코드에 없다. |
| `session_work_terminal_contract_test.go` · 취소의 최종성 | 취소는 완료만큼 최종이고 사람의 요청은 거절된다는 규칙이 코드에 없다. |
| `session_work_terminal_contract_test.go` · 완료 결과의 정정 불가 | 완료된 결과는 정정을 받지 않고 턴 쓰기로 질문이나 선택지를 붙일 수도, 요청을 저장할 수도, 검토를 다시 열 수도 없다는 규칙이 코드에 없다. |
| `session_work_terminal_contract_test.go` · 옛 선택지 | 지금 이 writer 는 계획된 작업에 질문도 붙일 수 없고 옛 이미지는 붙일 수 있었으며 그 두 선택지가 한 문장을 공유할 수 있었다는 사실과, 옛 모습 그대로 심힌 행의 선택도 여전히 거절된다는 규칙이 코드에 없다. |
| `session_work_terminal_contract_test.go` · 자유 글 | 같은 id 아래의 자유 글은 거절된 선택의 재시도가 아니고(아무것도 남지 않았다) 자기 조건으로 거절되며 그 작업은 계획 상태이고 아무의 답도 기다리지 않는다는 규칙이 코드에 없다. |
| `stored_format_test.go` · 파일 머리 | 옛 이미지가 쓴 아카이브를 이 이미지가 되살리므로 얼어붙은 세션이 파일째 깨어난다는 제약(C2)과 픽스처를 다시 만들거나 지우면 안 된다는 규칙이 코드에 없다. |
| `stored_format_test.go` · 셸 아카이브 픽스처 | 셸 아카이브가 공유 볼륨 없이도 프라이빗 파일·빈 디렉터리·트리 안 심볼릭 링크를 담는다는 모양이 코드에 없다. |
| `stored_format_test.go` · 공유 볼륨 | 공유 루트가 생기기 전에 쓰인 아카이브도 유효하다는 사실(AC-F5)이 코드에 없다. |
| `stored_format_test.go` · 에이전트 아카이브 픽스처 | 에이전트 아카이브가 워크스페이스·홈·런타임 상태 파일·세션 공유 볼륨을 담는다는 모양이 코드에 없다. |
| `stored_format_test.go` · 매니저 작업 DB | 옛 이미지가 슬롯에 쓴 매니저 작업 DB 를 이 이미지가 계속 섬기는 이유(슬롯이 이미지를 outlive 하고 migrateWork 가 모르는 스키마에 거부를 답하므로 마지막으로 쓴 버전을 잊은 변경은 그 이미지가 만진 모든 슬롯의 작업 호출을 죽인다)와 픽스처의 출처·재생성 금지 규칙이 코드에 없다. |
| `stored_format_test.go` · 버전 9 파일 | 이 파일이 쓰기 영수증을 sp_work_receipts 에 두었다가 지금 이름으로 여전히 답한다는 사실과, 같은 id 에 다른 인자가 충돌이라는 규칙이 코드에 없다. |
| `stored_format_test.go` · 버전 10 픽스처 | 버전 10 DB 의 내용(계획 작업·검토 중 작업의 워커 턴 발사와 수거·그 쓰기 영수증·모니터의 회수 기록)과 픽스처 재생성 금지 규칙이 코드에 없다. |
| `stored_format_test.go` · 쓰기 영수증 | 같은 규칙(같은 id 에 다른 인자는 충돌)이 이 파일의 버전 10 에서도 그대로 성립한다는 사실이 코드에 없다. |
| `stored_format_test.go` · 회수 기록 | 같은 pod 가 기록된 결과로 답하고 아무것도 호출하지 않으며 같은 UID 가 다른 좌표로는 거절된다는 규칙이 코드에 없다. |
| `stored_format_test.go` · 웨이크 레코드 | 이 파일이 아직 웨이크 레코드를 들고 있고 나중 이미지들이 어느 이름으로도 두지 않았다는 사실과, 서빙하면 그 표를 버린다는 것이 코드에 없다. |
| `stored_format_test.go` · 버전 11 픽스처 | 버전 11 DB 의 내용(사이드카 경로로 답한 검토와 모니터 레인·답 턴과 그 출처·그 이미지가 아직 두던 통지 행), 이후 이미지가 통지를 한 번만 보내 기록을 남기지 않아 서빙이 그 표를 버리고 슬롯을 현재 버전으로 옮기며 답 자체는 턴으로 살아남아야 한다는 규칙, 픽스처 재생성 금지 규칙이 코드에 없다. |
| 여섯 파일 공통 · `An existing slot still carries the retired bookkeeping until its owner converts it` | 옛 슬롯이 아직 퇴역한 장부를 들고 있고 지금의 스키마는 그 장부를 만들지 않으므로 슬롯의 소유자가 직접 바꿀 때까지 그 상태로 남는다는 사실이 코드에 없다. |
