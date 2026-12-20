# 20차 판정 패스 — 세션 작업 잔여 · 스케줄러 회차 · pod 회수 축 (2026-12-20)

**범위** — L 표면 15행 400줄(판정 전 실측): `session_work_parent.go` 80줄 · `session_work_monitor_row_test.go` 11줄 ·
`session_work_send_test.go` 11줄 · `session_work_direct_events_test.go` 6줄 · `scheduler_round_relay.go` 28줄 ·
`scheduler_round_test.go` 40줄 · `manager_monitor_claude_stream.go` 20줄 · `stale_pod.go` 61줄 ·
`k8s/stale_pod.go` 31줄 · `stale_pod_test.go` 16줄 · `reaper_stuck_test.go` 10줄 · `leftover.go` 30줄 ·
`leftover_archive.go` 28줄 · `leftover_archive_test.go` 15줄 · `workload_pod_type_test.go` 13줄.

**판정 기준** — `docs/comment-policy/README.md` 「필요성 시험」: 이 주석을 지우면 이 코드를 고치러 온
사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가.
**결과** — 제거 3줄 · 유지 397줄(아래 유지 목록의 사유 한 문장씩).

## 걷은 것 — 3줄

### 코드 재진술 3줄 — 선언이 이미 말하는 것을 다시 말한 줄

| 자리 | 판정 | 이유 |
| --- | --- | --- |
| `session_work_parent.go` · `taskBook` 앞 | 제거 | `taskBook is one task's bookkeeping as the storage holds it.` — 타입 이름이 이미 말하는 것을 한 번 더 말하는 재진술이라 지워도 잃는 사실이 없다. |
| `session_work_parent.go` · `readTaskBook` 앞 | 제거 | `readTaskBook answers one task's bookkeeping.` — 함수 이름과 서술이 같아서 지워도 읽는 사람이 잃는 사실이 없다. |
| `stale_pod.go` · `workloadPodLister` 앞 | 제거 | `workloadPodLister is the slice of the orchestrator a sweep needs.` — 인터페이스 이름과 필드 목록이 이미 말하는 재진술이다. |

## 유지 — 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `session_work_parent.go` · 파일 머리 | 부모 기장이 무엇을 담는지와 agreed task·turn 이 무엇을 담지 않는지(승인 범위·커서·보존 상태·취소 메모)는 타입 형태만으로는 드러나지 않는다. |
| `session_work_parent.go` · 이관 산출물 | 이관된 기록의 필드를 통째로 교체하는 이유가 부분 갱신의 위험에 있다 — 부분 갱신이 두 부모의 작업을 서로 잃게 하는 방식이기 때문이다. |
| `session_work_parent.go` · `TaskVersion` | 이 값이 부모에게 보이는 상태이지 쓰기가 들는 값이 아니라는 구분은 상위 계층에서 계약을 볼 때 생략하면 안 된다. |
| `session_work_parent.go` · `BookVersion` | 이 레인에서 CAS 가 걸리는 값이 무엇이며 언제 움직이는지(기록이 쓰일 때만) 알아야 두 부모의 교체 경쟁을 읽을 수 있다. |
| `session_work_parent.go` · `taskBookGetTool`·`taskBookPutTool` | 이름이 옛 유래가 아니라 무엇인지로 지어졌고 옛 이름이 무엇으로 답해지는지라서, 옛 이름을 부르는 부모가 어디로 가야 하는지가 코드에는 없다. |
| `session_work_parent.go` · `workLegacyGetTool`·`workLegacyPutTool` | 퇴역한 두 이름이 무엇으로 답해지는지라서, 옛 도구를 호출하는 부모가 무엇을 대신 불러야 하는지가 코드에는 없다. |
| `session_work_parent.go` · 읽기·쓰기 계약 | 기록이 없는데도 존재하는 작업은 빈 기록으로 답하고 `not_found` 로 답하지 않는 이유와, 쓰기가 전체를 교체한다는 사실은 호출자가 버전을 다루는 방식을 정한다. |
| `session_work_parent.go` · `workTableExists` | 스키마 단계가 표를 먼저 확인해야 이미 그 단계를 지난 데이터베이스에서도 돌 수 있다는 이유가 코드에는 없다. |
| `session_work_parent.go` · `taskCameFromLedger` | `migrated` 표기와 「기록이 있다」 의 구분이 왜 다른 사실인지라서, 이 함수가 답하는 값을 오해하지 않게 하는 규칙이 코드에는 없다. |
| `session_work_parent.go` · 출처 표기 | 출처가 셋으로 나뉘는 역사와, 저장소 밖 id 와 사람이 쓴 말을 붙이는 방법이 어디에 정의되어 있는지 알 수 없다. |
| `session_work_parent.go` · `workPersonOriginsSQL` | 이름 변경 전에 준 답까지 세어야 업그레이드 전 답이 누락으로 읽히지 않는다는 이유가 SQL 목록에만 있다. |
| `session_work_parent.go` · `workTaskVersionOf` | 이 함수가 버전과 소유 여부를 함께 답하는 이유가 코드의 형태만으로는 드러나지 않는다. |
| `session_work_monitor_row_test.go` · 픽스처 | 슬롯을 여는 것이 모니터 행을 가져가고 되돌려 놓지 않는다는 사실이 이 시험의 요지이므로, 무엇을 증명하는지 코드 형태만으로는 드러나지 않는다. |
| `session_work_monitor_row_test.go` · 모니터 행의 기록 | 이전 이미지가 남긴 파일이 행의 표를 전부 갖고 있어 하나라도 모니터 행 없이 제공된다는 사실이 시험의 전제이다. |
| `session_work_monitor_row_test.go` · 도구 목록 | 행이 읽는 호출과 예약이 어느 레인 목록에도 없어서 목록을 가진 레인이 찾는 곳을 알려 주는 계약이 코드에는 없다. |
| `session_work_monitor_row_test.go` · 버전 12 게이트 | 새 버전 이미지가 이 슬롯을 제공하면 안 되는 이유가 게이트 규칙에만 있어 시험이 무엇을 지키는지 코드에는 없다. |
| `session_work_send_test.go` · `sendBench` | 픽스처가 실제 워커 서버와 사이드카 프록시를 사이에 둔 구조여야 잃어버린 회신 재현이 가능한데, 그 구조가 픽스처에만 있다. |
| `session_work_send_test.go` · `fail`·`noKeys` | 두 플래그가 각각 어떤 호출 경로를 흉내 내는지라서, 시험이 무엇을 깨뜨리는지 코드만으로는 갈린다. |
| `session_work_send_test.go` · 회신 유실 | 회신이 유실되면 턴이 영수증 없이 남는다는 사실이 이 시험이 증명하는 것이므로, 무엇을 확인하는지 코드에는 없다. |
| `session_work_send_test.go` · 양쪽 재시작 | 어느 쪽이 재시작하든 결과가 다시 기록돼야 하는 이유(인덱스가 메모리에 있고 티켓이 발급된 실행에서만 유효하다)가 여기만 있다. |
| `session_work_send_test.go` · 승인 질문 | 사람에게 물어보는 도구를 쓴 턴이 스스로 도는 턴으로 나가면 안 되는 이유가 이 시험의 전제이다. |
| `session_work_direct_events_test.go` · 시험 범위 | 이 시험이 실제로 감는 경계(매니저 MCP·프로젝션·SQLite 재열입·입장 대기열·명령 실행 경계)와 대체물로 격리한 바깥 경계가 코드만으로는 갈린다. |
| `session_work_direct_events_test.go` · 비동기 투영 | 투영이 러너에서처럼 비동기로 끝난다는 사실이 이 시험이 기다리는 방식이 정해지는 기준이다. |
| `session_work_direct_events_test.go` · 입력 선착 | 사용자 입력이 워커 종료보다 먼저 와도 같은 직렬 큐로 지난다는 사실이 순서를 잡는 기준이다. |
| `session_work_direct_events_test.go` · 재생 | 종료 뒤의 옛 관측을 재생해도 모델이 깨면 안 된다는 계약이 코드에는 없다. |
| `scheduler_round_relay.go` · 파일 머리 | 회차가 사이드카에 살고 에이전트가 그 컨테이너에 있다는 사실이 중계가 반드시 필요한 이유이며, 중계가 답을 바꾸지 않는다는 사실도 여기만 있다. |
| `scheduler_round_relay.go` · 라우트 배치 | 경로가 모니터 경로 아래에 놓인 이유와 같은 주제라서 읽을 수 있으면 서로도 읽을 수 있다는 규칙이 여기에만 있다. |
| `scheduler_round_relay.go` · 주소 파생 | 주소가 접미사를 자르는 방식이 아니라 경로를 바꿔 얻는 방식인 이유가 lane 주소가 MCP 경로 뒤에 lane 을 함께 싣는다는 사실에 있다. |
| `scheduler_round_relay.go` · `serveAgentMonitorRound` | 스케줄러가 없는 워크로드와 멈춘 회차를 서로 다른 답으로 구분해야 하는 이유가 코드에는 없다. |
| `scheduler_round_relay.go` · 상태 코드 | 400 과 409 가 호출자가 다르게Acting해야 하는 답이라서 하나의 실패로 합치지 않는 규칙이 코드에는 없다. |
| `scheduler_round_test.go` · 파일 머리 | 이 시험들이 왜 라우트를 통해 회차를 되읽는지(스케줄러의 실제 상태와 어긋나는 답이 바로 막으려는 실패다)가 파일 머리에만 있다. |
| `scheduler_round_test.go` · `pairedRoundScheduler` | 픽스처가 사람 채팅과 모니터 레인을 함께 둔 형태여야 회차의 주인이 사람이라는 전제를 시험할 수 있다. |
| `scheduler_round_test.go` · `roundThrough` | 시험이 핸들러와 상태 코드를 통과해야 하므로 메서드를 직접 부르지 않는 이유가 픽스처에만 있다. |
| `scheduler_round_test.go` · 꺼짐과 일시정지 | 꺼짐이 「간격만 비워진 회차」 로 읽히면 안 되는 이유가 화면이 정지 표시와 구별되지 않기 때문이다. |
| `scheduler_round_test.go` · 첫 실행 시각 | 켠 직후의 첫 실행이 지금부터 반 각이 아니라 지금이어야 하는 이유가 표시와 스케줄러의 어긋남을 막는 기준이다. |
| `scheduler_round_test.go` · 요청의 반사 | 답이 요청의 반사가 아니라 스케줄러의 상태여야 하는 이유가 이 시험의 존재 이유이다. |
| `scheduler_round_test.go` · 프롬프트 | 회차로 읽히는 프롬프트가 사람 말처럼 보이면 모니터가 알아들을 수 없으므로, 무엇을 보내야 하는지 여기서 정해진다. |
| `scheduler_round_test.go` · 진행 중과 켜짐 | 진행 중인 회차와 켜진 회차가 다른 사실이라 읽기가 둘을 나눠야 하는데, 그 구분이 코드에는 없다. |
| `scheduler_round_test.go` · 종료 후 반복 | 회차가 끝나도 루프가 간격대로 계속된다는 사실이 반복의 기대값이 정해지는 기준이다. |
| `scheduler_round_test.go` · 이미 꺼짐 | 꺼진 회차에 다시 끄는 것은 오류가 아니라는 규칙이 코드에는 없다. |
| `scheduler_round_test.go` · 스케줄 한도 | 스위치를 반복해도 세션의 스케줄 한도가 오르지 않아야 하는 이유가 한도가 사용자 동작으로 오르는 것을 막기 때문이다. |
| `scheduler_round_test.go` · 7일 상한 | 모델의 루프가 일주일로 막혀 「켬」 이 「꺼짐」 으로 보이면 표시와 스케줄러가 어긋나므로, 이 상한이 규칙이다. |
| `scheduler_round_test.go` · 모니터 레인 소유 | 모니터 레인이 다른 모든 스케줄을 소유하는 유일한 호출자라는 사실이 취소 대상의 경계를 정한다. |
| `scheduler_round_test.go` · 레인 주소 | 사람의 채팅에 조용히 등록되지 않고 이름으로 거절되는 이유가 lane 주소가 존재하는 이유이다. |
| `scheduler_round_test.go` · 기본 간격 | 간격이 없으면 거절이 아니라 플랫폼 기본이라는 규칙이 코드에는 없다. |
| `scheduler_round_test.go` · 경로 배치 | 회차가 모델 주소의 MCP 접두사 아래가 아닌 사이드카 고유 경로에 있다는 사실이 「모델을 거치지 않는다」 의 라우팅 뜻이다. |
| `manager_monitor_claude_stream.go` · `claudeMonitorProjector` | 이 투영기가 Codex 투영기와 같은 레인에서 무엇을 추가로 하는지, 그리고 영수증 없이 작업을 나눠주면 회수할 결과가 없다는 사실이 여기만 있다. |
| `manager_monitor_claude_stream.go` · 대기 중인 도구 호출 | 이 턴의 도구 호출 중 아직 결과가 없는 것만이라는 사실이 등록 경로를 정한다. |
| `manager_monitor_claude_stream.go` · `claudeMessageRecord` | 도구 결과가 모델에게 짧아지기 전의 원본이 여기서 읽힌다는 사실이 영수증을 어디서 읽는지 정한다. |
| `manager_monitor_claude_stream.go` · 프로토콜 줄 | 플랫폼으로 가는 프로토콜 줄이 대화의 줄이 아니라는 구분이 코드에는 없다. |
| `manager_monitor_claude_stream.go` · 도구 이름과 상태만 | 오류의 본문이 호출을 인용할 수 있어서 이름과 상태만 싣는 이유가 Codex 투영기와 같다. |
| `stale_pod.go` · `LeftoverKind` | 판정이 기계적이고 거친 것이며 기록이 이미 말하는 것만 묻는 이유가 있다 — 소유를 추측하는 순회는 살아 있는 세션의 pod 를 지우게 된다. |
| `stale_pod.go` · 각 종류 | 여섯 종류가 각각 어떤 기록 상태에서 나오는지와 왜 무엇도 말하지 않는 경우는 회수하지 않고 보고만 하는지가 코드에는 없다. |
| `stale_pod.go` · `Leftover` | 분류된 pod 와 그것을 판정한 기록을 함께 두어 보고가 두 번째 조회 없이 이유를 말할 수 있는 이유가 구조에만 있다. |
| `stale_pod.go` · `Swept` | 기계적 순회가 판단할 수 있는 두 모양만 건드리고 나머지는 더 많은 문맥이 있는 판단에 남기는 이유가 코드에는 없다. |
| `stale_pod.go` · `LeftoverPodScanner` | 스캐너가 읽기만 하고 판단을 따로 떼어 두는 이유가 분류를 실제 잔여물과 대조 가능하게 만든다. |
| `stale_pod.go` · `NewLeftoverPodScanner` | 유예 시간이 무엇을 뜻하는지(클러스터와 기록이 얼마나 다르면 잔여로 세는지)가 생성자 계약에만 있다. |
| `stale_pod.go` · `ScanOnce` | 읽기 실패를 빈 결과로 낮추면 모든 pod 가 미기록으로, 모든 잔여물이 이미 사라진 것으로 보이므로 실패로 중단하는 규칙이 코드에는 없다. |
| `stale_pod.go` · `classify` | 검사 순서가 안전 순서여서 pod 를 남길 이유를 먼저 다 규정한 뒤에야 행동할 이유를 보한다는 규칙이 코드에는 없다. |
| `stale_pod.go` · 매니저 레인·미상 타입 | 매니저 레인을 회수하면 감독자가 사라지고, 타입을 모르는 pod 를 건드릴 수 없는 이유는 순회의 눈앞에도 없기 때문이다. |
| `stale_pod.go` · 스냅샷 중 | 스냅샷이 날 때 기록은 상태 사이에서 확정 전 pod 집합을 말하지 않으므로 다른 pod 로 바뀔 수 있다는 사실이 여기 있다. |
| `stale_pod.go` · 나이 | 새 pod 와 뒤에 남은 pod 는 나이 외에 구분이 없고, 그래서 어린 불일치는 아직 판정이 아니다. |
| `k8s/stale_pod.go` · `ObservedWorkloadPod` | 이 구조가 apiserver 가 말하는 pod 중 「어떤 세션 기록이 아직 이 pod 를 소유하는가」 를 판단하는 데 필요한 것만으로 줄인 이유가 UID·Node 짝이 회수 펜스에 걸리는 근거와 함께 있다. |
| `k8s/stale_pod.go` · `Terminating` | 삭제 승인을 받은 pod 는 이미 가고 있으므로 진행 중으로 세고 아직 손댈 대상으로 세지 않는 규칙이 코드에는 없다. |
| `k8s/stale_pod.go` · `Target` | 이 좌표가 회수가 펜스를 걸는 단위라는 사실이 펜스 조건의 정체를 정한다. |
| `k8s/stale_pod.go` · `workloadPodSelector` | 두 라벨이 각각 플랫폼이 만들지 않은 것과 보조 pod 를 막는 역할을 하며, 보조 pod 가 두 번째 workload pod 로 읽히면 안 되는 이유가 여기만 있다. |
| `k8s/stale_pod.go` · `ListWorkloadPods` | 페이징이 선택이 아니라는 이유가 있다 — 한 페이지만 읽으면 그 뒤 pod 가 없는 것으로 처리되고 「없음」 은 순회가 우연히 도달하면 안 되는 결론이기 때문이다. |
| `k8s/stale_pod.go` · 세션 id 없는 pod | 이름으로 소유자를 지으면 순회가 엉뚱한 것을 지우게 되므로 건너뛰고 운영자에게 보이게 두는 이유가 여기만 있다. |
| `k8s/stale_pod.go` · 알 수 없는 타입 | 정규화를 쓰면 빈 타입이 shell 로 접혀 「무엇을 돌는지 말하지 않는 pod」 가 「shell 을 돈다」 는 확신이 되므로 정규화를 피하는 이유가 여기 있다. |
| `stale_pod_test.go` · `fakePodLister` | 스캐너의 일이 클러스터가 말하는 것과 저장된 기록을 대조하는 것이므로 시험이 클러스터 쪽을 직접 말하게 한 이유가 픽스처에만 있다. |
| `stale_pod_test.go` · 분류 시험 | 기록이 positively 말할 때만 잔여물이고 기록이 말하지 않은 것은 보호된다는 기계적 술어의 경계가 코드에는 없다. |
| `stale_pod_test.go` · 유예 고정 | 모든 pod 가 유예를 넘긴 고정 시각으로 나이가 매겨져야 단언이 벽시계에 의존하지 않는 이유가 픽스처에만 있다. |
| `stale_pod_test.go` · 각 경우 | 각 경우가 어떤 기록 모양(자기 pod 를 이름 붙인 경우·pod 를 전혀 이름 짓지 않은 경우·기록이 뒤처진 경우)을 시험하는지가 이름만으로는 갈린다. |
| `stale_pod_test.go` · 읽기 실패 | 반쯤 읽은 어느 쪽이든 잔여물을 만들거나 감추므로 실패를 빈 결과로 낮추지 않는 규칙이 코드에는 없다. |
| `reaper_stuck_test.go` · `failingSnapshotManager` | 같은 원인으로 매번 실패하는 스냅샷이 재시도로는 달라지지 않는 상황을 흉내 내는 이유가 픽스처에만 있다. |
| `reaper_stuck_test.go` · 막힌 스냅샷 시험 | 재시도로는 달라지지 않는 스냅샷이 다른 경고가 아니라 보이는 것으로 바뀌어야 하는 이유가 이 시험의 목적이기 때문이다. |
| `leftover.go` · `LeftoverArchiver` | 격리가 체크포인트와 다른 수명주기를 가지며 둘을 합치면 살아 있는 세션의 보관 키에 오래된 pod 의 내용이 얹히는 사고가 난다는 이유가 여기만 있다. |
| `leftover.go` · 타입 단언으로 찾음 | 서비스가 다른 선택적 어댑터 능력처럼 타입 단언으로 찾으므로 격리를 못 하는 배포는 깨진 동작 대신 동작이 없는 것을 내놓는다는 규칙이 여기 있다. |
| `leftover.go` · `ArchiveLeftoverPod` | 돌려주는 Checkpoint 가 「쓰였다는 증거」 이지 세션 체크포인트가 아니라는 구분과 그러한 기록을 남기지 말아야 하는 이유가 계약에만 있다. |
| `leftover.go` · 구현 | 격리가 사라지기 직전의 pod 안에서 만들어져야 하는 이유와 token 이 지속 가능한 펜스가 아니라 호출이 이 스트림 소속인 증명인 이유가 여기 있다. |
| `leftover.go` · 스텁 | 스텁이 「썼다고reporting 하지만 없는」 격리를 보고하지 않는 이유가 enabled=false 를 읽는 서비스의 계약에 있다. |
| `leftover_archive.go` · `QuarantineLeftoverPod` | 이 단계가 순회가 답할 수 없는 질문을 없애는 이유가 있다 — 답할 작업 원장이 매니저 pod 안의 저장소에 있어서 제어 평면에서는 판단할 수 없다. |
| `leftover_archive.go` · 단계 분리 | 보관과 확인만 하고 삭제는 호출자의 별도 단계라는 분리가 「증명이 먼저 존재해야 한다」 는 순서를 보이게 한다. |
| `leftover_archive.go` · 기록 요구 | 플랫폼이 모르는 세션의 pod 는 무엇을 위해 돌았는지 말하는 것이 없고 이 호출이 그것을 스스로 정하게 두지 않는다는 이유가 코드에는 없다. |
| `leftover_archive.go` · 동결 거부 | 살아 있는 세션의 workload 를 내리지 않으려면 먼저 동결해야 한다는 순서가 이 경계다. |
| `leftover_archive.go` · 확인 | 객체 저장소의 읽기 없이는 쓰여 보관과 보고된 보관을 구분할 수 없고 확인 없는 격리는 약속 위의 삭제 허가에 지나지 않는다는 이유가 여기 있다. |
| `leftover_archive.go` · 네임스페이스 | 네임스페이스를 어댑터에 맡기는 이유가 프로비저닝하는 쪽만 그 공간을 안다는 사실이 이 표면 전체의 규칙이다. |
| `leftover_archive.go` · 다른 쓰기 | 키를 누가 쥐고 있다는 증거 위의 삭제는 남의 보관을 지우는 것이라 그 증거로 삭제하지 않는 규칙이 코드에는 없다. |
| `leftover_archive_test.go` · 픽스처 | 격리 ref 와 객체 저장소의 시드 구성이 시험에만 있어 격리가 객체로 확인되는 과정을 재현할 수 있다. |
| `leftover_archive_test.go` · 격리 증명 | 보관 대상이 pod 자신의 키로 가고 그 키의 객체를 이 pod 가 썼을 때만 성공하는 것이 삭제를 무손실로 만드는 단계이므로, 무엇을 증명하는지 코드에는 없다. |
| `leftover_archive_test.go` · 세션 키 구분 | 세션의 보관은 세션마다 하나라 남은 pod 는 자기 키가 있어야 보존이 세션의 보관을 부수는 일이 되지 않는다는 이유가 여기만 있다. |
| `leftover_archive_test.go` · 시드 없음 | 보고된 ref 에 객체가 없는 경우를 시험하는 이유가 확인 없는 격리를 통과시키지 않기 위해서다. |
| `workload_pod_type_test.go` · `reclaimFixture` | pod 의 라벨 타입이 세션 타입과 다를 수 있고 그 불일치가 apiserver 측 펜스를 시험하는 방법이라는 사실이 픽스처에만 있다. |
| `workload_pod_type_test.go` · 모든 타입 수거 | 남은 pod 를 수거 가능하게 만드는 것이 세션이 상태를 어딘가에 확실히 두었다는 사실이지 어떤 워크로드였는지라는 사실이 아니므로, 코드x-task 만 남기고 나머지를 거절한 것이 어떤 안전성도 추가하지 않았다. |
| `workload_pod_type_test.go` · 라벨 단독 거절 | 기록이 claude-code 라고 말해도 거절은 pod 자신의 라벨에서 와야 하므로, 어느 게이트가 무엇을 확인하는지 알 수 있어야 거절 지점을 고칠 수 있다. |
