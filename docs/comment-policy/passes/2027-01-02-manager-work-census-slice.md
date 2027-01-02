# 2027-01-02 · manager-work-census-slice

> `dlddu/session-platform`@main `c44d8df` 기준 **L 표면 2개 파일 17줄**의 주석 필요성 판정 기록이다.
> 판정 대상 17줄 → **제거 10줄 · 유지 7줄**(유지는 같은 사유를 공유하는 묶음 2개).
> 제거 사유는 「코드·이력 재진술」이고, 남긴 7줄은 필요 사유를 한 문장으로 댈 수 있어 유지했다.

원장 L 표의 `control-plane/internal/service/stale_pod_census_test.go` 행(7줄)과
`data-plane/cmd/agent/session_work_write_replies_test.go` 행(10줄)이 이번 슬라이스다 — 두 행 모두
등록 이후 아직 판정받지 않은 행이다.

이 두 덩어리를 고른 이유는 정의 「판정 슬라이스」의 좁힘 근거(「파일이 실제로 겹치는 열린 PR이 있을
때만 그 덩어리를 뺀다」)다. 열린 PR 132건의 변경 파일과 열린 형제 슬라이스 PR 의 원장 diff 를 전수
대조했을 때, 미판정 428행 가운데 이 두 덩어리를 제외한 426행은 열린 PR 이 그 파일을 손대거나
열린 형제 PR 의 원장 diff 가 그 행을 `완료` 로 전이시킨다. 남은 미판정은 427행 17,662줄이고
400줄 예산 안에서 가져갈 수 있는 미점유 덩어리는 이 두 개(17줄)뿐이었다.

## 범위

| 원장 행 | 파일 | 주석 줄(판정 전) | 지문(판정 전) |
| --- | --- | ---: | --- |
| L | `control-plane/internal/service/stale_pod_census_test.go` | 7 | `9981ada5af6b` |
| L | `data-plane/cmd/agent/session_work_write_replies_test.go` | 10 | `b76d55445343` |

판정 뒤 이 두 행의 줄 수·지문이 바뀌었다 — 7→4줄(`74e926899f6e`) · 10→3줄(`63dac847023e`).
원장도 같은 PR 에서 갱신했다.

## 유지 목록 (7줄 · 묶음 2개)

| # | 범위 | 필요 사유 한 문장 |
| --- | --- | --- |
| 1 | `control-plane/internal/service/stale_pod_census_test.go` — `TestLeftoverCensusReportsEveryKind` 앞의 census doc 주석 | 잔여 pod 계측은 종류가 하나도 없으면 그 계열이 지표에서 사라지는데, 사라진 계열과 스윕이 멈춘 것을 구분할 수 없어 알람이 읽는 값이 0 이어야 한다 — 이 사실을 모르면 0 을 내는 대신 계열을 빼는 개편을 한다. |
| 2 | `data-plane/cmd/agent/session_work_write_replies_test.go` — `TestAWriteReplyIdIsOnePerDatabase` 앞의 request_id doc 주석 | 같은 `request_id` 를 다른 쓰기 도구로 재사용하면 두 번째 동작이 아니라 충돌이어야 하는 계약 — 지문에 도구 이름이 들어가는 계산은 매니저 워크 DB 계층에 있어 이 테스트만 보면 id 를 도구마다 나누어 써도 된다고 읽힌다. |

## 제거 목록 (10줄)

| # | 범위 | 제거한 것 | 이유 (무엇이 이미 말하는가) |
| --- | --- | --- | --- |
| 1 | `data-plane/cmd/agent/session_work_write_replies_test.go` | `TestAVersionNineSlotSplitsItsReceipts` 앞 doc 주석 6줄 | 스킴 9 → 10 마이그레이션 이력의 서술 — 테스트가 그 전환을 그대로 수행한다(구 회수 테이블을 지우고 새 이름을 붙인 뒤 버전을 올리고 각 테이블의 행을 단언). 「버전 9 가 두 테이블을 하나에 두었다」는 지나간 사실이라 지금의 코드를 고치려는 사람이 되돌아갈 근거가 되지 않는다. |
| 2 | `data-plane/cmd/agent/session_work_write_replies_test.go` | `TestAVersionNineSlotSplitsItsReceipts` 안쪽의 재생 확인 주석 1줄 | 바로 아래 단언(첫 답과 같은 값을 요구하는 실패 메시지)이 같은 사실을 말한다 — 주석을 지워도 잃는 판단이 없다. |
| 3 | `control-plane/internal/service/stale_pod_census_test.go` | `TestLeftoverCensusReportsEveryKind` 안쪽의 종류 목록 주석 1줄 | 바로 아래 루프와 실패 메시지(종류가 하나도 없으면 사라지지 말고 0 이어야 한다)가 같은 사실을 말한다 — 코드 재진술. |
| 4 | `control-plane/internal/service/stale_pod_census_test.go` | `TestLeftoverCensusWithoutMetricsIsHarmless` 앞 doc 주석 2줄 | 테스트 이름과 본문이 이미 말한다 — 레지스트리를 nil 로 넘겨도 스윕이 찾은 pod 목록이 같다는 것을 단언한다. 계약이 아니라 재진술이다. |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 두 코드 파일의 변경은 **주석 10줄 제거뿐**이다 — 실행 가능한 코드는 한 줄도 바뀌지 않는다.
- 원장 L 표 2행의 판정 칸이 `완료` 이고, 줄 수·지문은 판정 뒤 실측값(4줄·`74e926899f6e` · 3줄·`63dac847023e`)이다.
