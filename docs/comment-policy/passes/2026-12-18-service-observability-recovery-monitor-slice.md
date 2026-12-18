# 2026-12-18 · 서비스·관측·리포어세스·모니터 판정 슬라이스

범위 18행 / **390줄 판정 — 제거 21 · 유지 369**. 이번 패스는 원장 L 표에서 `—`인 행 중 열린 PR과
겹치지 않는 덩어리를 정의의 「판정 슬라이스」(400줄) 안에서 가져온 것이다.

**판정 기준** — 「필요성 시험」: *이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그
판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?* 사유를 한 문장으로 댈 수 없으면 지운다
(definition 「판정 규칙」). 기계가 읽는 주석과 doc 주석 수준은 시험 면제다(definition 「유지 대상」).

**이번 패스가 쓴 두 가지 정리 규칙**

- **포인터는 남기고, 포인터가 가리키는 내용의 사본은 지웠다.** `// AC-xx:` 로 시작하는 블록에서 그
  AC 가 말하는 시나리오 설명은 테스트 코드가 이미 말하는 것이므로 지우고 좌표만 남겼다.
- **시그니처·코드만 옮겨 적은 doc 은 지웠다.** exported 식별자의 doc 주석은 유지 대상이지만 「그
  1줄이 시그니처를 그대로 옮겨 적기만 하는 경우」는 유지 대상이 아니다(definition 「유지 대상」).

## 제거 목록 (21줄)

| 파일 | 제거한 것 | 유형 |
| --- | --- | --- |
| `control-plane/internal/api/recover_test.go` | AC-B4·AC-K2 좌표에 붙은 시나리오 설명(2줄 → 1줄) | 저장소 문서 재진술 |
| `control-plane/internal/helperauth/helperauth_test.go` | double 이 TokenReview 를 표에서 답한다는 설명 | 코드 재진술 |
| `control-plane/internal/observability/metrics.go` | `RoundFinished`·`PodsReclaimed` 의 doc 2줄 | 시그니처 재진술 |
| `control-plane/internal/repoaccess/store.go` | `Add` 가 무엇을 하고 `created` 가 무슨 뜻인지 되풀이한 doc 2줄 | 코드 재진술 |
| `control-plane/internal/service/auto_archive_test.go` | double 의 `write` 가 무엇을 하는지 되풀이한 doc 1줄 | 코드 재진술 |
| `control-plane/internal/service/auto_archive_test.go` | AC-B5·AC-C5·AC-B4+AC-B5 좌표에 붙은 시나리오 설명(총 14줄 → 7줄) | 저장소 문서 재진술 |
| `control-plane/internal/service/github_credentials_test.go` | AC-E10 좌표에 붙은 시나리오 설명(2줄 → 1줄) | 저장소 문서 재진술 |
| `control-plane/internal/service/lost_pod_stale_test.go` | AC-C5 좌표에 붙은 시나리오 설명(6줄 → 3줄) | 저장소 문서 재진술 |
| `control-plane/internal/service/manager_lease_test.go` | Lease 를 넘기는 동작을 되풀이한 한 줄 | 코드 재진술 |
| `control-plane/internal/service/questions_test.go` | AC-E2 좌표에 붙은 시나리오 설명(3줄 → 1줄) | 저장소 문서 재진술 |

`control-plane/internal/helperauth/helperauth_test.go` 는 주석이 0줄이 되어 원장 행이 사라졌다
(행이 가리키는 파일 집합과 실측 파일 집합이 달라지면 원장 게이트가 R4 로 잡는다).

## 유지 목록 (369줄) — 남긴 주석마다 필요 사유 한 문장

| 범위 | 남긴 이유 |
| --- | --- |
| `control-plane/internal/api/recover_test.go` | 도메인이 내는 등급만 유효하다는 규칙과 문자열로 준 등급이 숫자여도 계약 위반이라는 규칙은 케이스 목록만으로는 보이지 않으므로 남겼다. |
| `control-plane/internal/observability/metrics.go` | 라벨에 세션 id 를 넣지 않는 이유(무한 값 라벨이 계열을 늘어난다)와 어떤 값을 남겨야 하는지는 코드에서 복원되지 않는다. |
| `control-plane/internal/observability/metrics.go` | 라운드 결과·회수 이유·갱신 결과·운영 종류가 담는 축의 의미는 상수 값 이름만으로는 전달되지 않는다. |
| `control-plane/internal/observability/metrics.go` | 라운드 버킷이 초 단위인 이유(노드 스케일업과 이미지 pull 이 포함된다)와 닫힌 라벨 어휘 안에서만 조합이 제한된다는 동시성·할당 계약은 코드에 없다. |
| `control-plane/internal/observability/metrics.go` | nil 등록을 쓸 수 있다는 사실과 `LeaseRenewFailed` 가 미확인 회전도 세는 이유(재시도로 버티는 라운드가 보이지 않는다면 조기 경보가 없다)는 호출자가 알아야 할 계약이다. |
| `control-plane/internal/observability/metrics.go` | 노출 표면이 Prometheus 텍스트뿐이고 HTTP 를 열지 않는다는 사실, 그리고 기본으로 마운트하지 않는 이유(클러스터 내부에서 읽히는 경로가 늘어난다)는 정책 판단이라 주석에만 있다. |
| `control-plane/internal/observability/metrics_test.go` | 각 테스트가 지키는 불변식의 이유(접힘이 새 계열을 열지 않음 · 접힘이 대시보드가 읽는 어휘를 삼키지 않음 · 무관측 기록을 남기지 않음 · nil 등록을 쓸 수 있음)는 단언만으로는 드러나지 않는다. |
| `control-plane/internal/repoaccess/store.go` | 패키지가 단일 복제본 SQLite 를 쓰는 이유(AC-H1 이 AC-C1 의 예외로 남긴 근거)와 대소문자를 무시해 정규화하는 이유(GitHub 이름 규칙)는 코드에 없다. |
| `control-plane/internal/repoaccess/store.go` | `journal_mode` 를 롤백 기본값으로 두는 이유(운영에서 파일이 공유 파일시스템에 있어 WAL 의 공유 메모리 인덱스가 안전하지 않다)는 되돌리면 놓치는 제약이다. |
| `control-plane/internal/repoaccess/store.go` | 같은 세션의 같은 저장소 재요청이 첫 요청을 돌려주므로 순환하는 에이전트가 큐를 폭주시키지 못한다는 이유와, 승인이 그 저장소의 대기 요청을 함께 정리하는 이유는 동작만으로는 드러나지 않는다. |
| `control-plane/internal/service/auto_archive.go` | 서명된 URL 로 세션 아카이브 키에 직접 올리고 작성자를 스스로 이름 붙인다는 계약과, 커밋된 스냅샷 뒤 회수할 포드에서 URL 을 회수하지 않으면 같은 상태를 두 번 올린다는 이유는 프로토콜에 있다. |
| `control-plane/internal/service/auto_archive.go` | URL 재발급 임계값과 재전송 간격의 이유(컨테이너 재시작으로 URL 을 잃은 에이전트)와 기록·삭제 시 매니페스트가 아카이브를 남기는 이유(AC-B4·AC-B5 폴백)는 코드에서 복원되지 않는다. |
| `control-plane/internal/service/auto_archive.go` | 사라진 포드와 살아 있는 세션의 구분, 잠재 세션을 다시 읽어야 하는 이유, 아카이브를 채택하지 않을 때의 조건은 상태 전이의 판단 근거다. |
| `control-plane/internal/service/auto_archive_test.go` | 테스트 double(URL 서명·작성자 기록·스냅샷 복구 기억)이 무엇을 대신하는지, 그리고 포드가 스팟 회수처럼 사라지는 시나리오의 현실 대응은 코드가 말하지 않는다. |
| `control-plane/internal/service/create_detached_test.go` | 호출자가 떠난 뒤에도 프로비저닝이 멈추지 않고 세션이 목록에서 발견되어야 하는 이유(생성·복구·스냅샷 세 갈래)는 정책 판단이다. |
| `control-plane/internal/service/lost_pod_recover_test.go` | 「읽을 수 없음」과 「사라짐」을 구분해야 하는 이유(RBAC 거부·API 서버 불응이 살아 있는 세션을 잃게 하면 안 된다)가 이 파일의 핵심 계약이다. |
| `control-plane/internal/service/lost_pod_recover_test.go` | 살아 있는 세션·타 테넌트 레코드를 거절하는 이유와 동시 복구를 직렬화하는 이유(라운드 두 개가 남지 않게)는 안전성 근거라 코드만으로는 보이지 않는다. |
| `control-plane/internal/service/lost_pod_recover_test.go` | prepare 가 준비 중인 포드와 함께 사라졌을 때 웨지되지 않는 이유와, 포드가 아직 있으면 실패를 감추지 않는 이유는 폐기 판정의 근거다. |
| `control-plane/internal/service/lost_pod_recover_test.go` | 복구할 것이 없을 때 남은 레코드를 보존하는 이유와 거부된 승인이 세션에 비용을 남기지 않는 이유는 정합성 근거다. |
| `control-plane/internal/service/lost_pod_stale_test.go` | 오래된 목록을 그대로 답하는 double 은 긴 스캔이 시작 시점 목록을 유지하는 현실 상황을 대신한다. |
| `control-plane/internal/service/manager_lease_test.go` | 2026-11-17 리스 갱신 사고의 기록(갱신 하나의 실패를 소유 상실로 읽어 두 분을 쓴 포드를 지운 일)은 코드에서 복원되지 않고 이 테스트들의 존재 이유다. |
| `control-plane/internal/service/manager_lease_test.go` | 갱신 실패를 조준하는 지점이 잠금 획득이 아니라 라운드 중 갱신이어야 하는 이유와, 재시도가 유효 기간을 늘려서는 안 되는 앵커 규칙은 계약이다. |
| `control-plane/internal/service/manager_lease_test.go` | 실제 ConfigMap 저장소를 가짜 API 서버에 물려 Lease 의미를 실제 어댑터의 것으로 두는 이유, provision() 이 포드를 회수하는 계약, 다른 소유자를 넘겨 Lease 를 빼앗는 방식은 이중 회수 방지의 근거다. |
| `control-plane/internal/service/monitor_round.go` | 스냅샷 세션은 라운드를 보고할 곳도 전환할 곳도 없다는 사실과, 「꺼짐」과 「돌아오지 않음」이 다른 사실이라 지원 안 됨으로 대답한다는 구분이 코드로 드러나지 않는다. |
| `control-plane/internal/service/monitor_round.go` | 라운드를 켜도 대화는 건드리지 않고 첫 실행은 스케줄러 틱이 올린다는 사실은 「켜도 사람 채팅에 아무것도 안 뜬다」는 보장에 해당한다. |
| `control-plane/internal/service/recover_test.go` | 메모리 등급이 매니페스트에 남아 삭제 후에도 등급이 유지되고 포드 스펙까지 따라가는 이유, 그리고 복구가 등급을 바꿀 수 있다는 사실은 계약이다. |
| `control-plane/internal/service/recover_test.go` | 상위 두 등급이 형제 테스트로 고정되지 않은 이유(등급이 그 테스트들 뒤에 늘었다)와 유지·변경 두 케이스의 라벨은 증분 맥락이다. |
| `control-plane/internal/session/questions.go` | 질문을 보유하는 주체(data plane 에이전트)와 relay 만 하는 주체(control plane)의 분담, PendingQuestion 이 통째로 답해진다는 규칙, 질문이 대기 중이 아닌 세 경우(요청되지 않음·이미 답함·턴과 함께 닫힘)는 도메인 계약이다. |
| `control-plane/internal/session/work_monitor.go` | 짝이 없음과 쉬는 모니터, 유휴와 미관측, 이번 실행의 활동과 모니터의 이력이라는 세 구분을 유지하는 이유(오해는 언제나 안쪽 해석이 되는 쪽이다)는 형상 설계의 근거다. |
| `control-plane/internal/session/work_monitor.go` | 포인터와 「답 없음」 불리언을 고른 이유(도달 불가 레인을 쉬는 것으로 보이게 하지 않으려는 것)와 기록이 유일한 사본이라 출력을 두지 않는 규칙은 코드만으로 드러나지 않는다. |
| `control-plane/internal/session/work_monitor_round.go` | 스케줄과 레인의 차이(라운드가 없는 레인과 쉬는 레인이 AC-N16 으로 같아 보인다)와 「꺼짐」일 때 Interval·NextRunAt 을 비우는 이유(꺼진 스위치 옆의 「30분마다」는 일시 정지로 읽힌다)는 형상 결정의 이유다. |
| `control-plane/internal/session/work_monitor_round.go` | Paired 와 Enabled 를 분리한 이유(짝 없는 세션에는 켤 것이 없다), Running 이 Enabled 와 다른 사실(켜진 라운드는 보통 회차 사이), Runs 가 스케줄과 함께 초기화되는 이유와 sidecar 모양과의 동기 지시는 계약이다. |

## 이후의 증분 재판정

같은 범위에 주석이 늘면 이 파일에 절을 더한다(원장 행이 같다). 새 파일은 만들지 않는다.
