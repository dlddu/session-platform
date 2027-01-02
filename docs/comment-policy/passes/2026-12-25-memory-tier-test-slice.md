# 2026-12-25 주석 필요성 판정 패스 — 메모리 등급 시험 축 슬라이스

## 범위

원장 L 표면 1행 / 주석 23줄 (제거 19 · 유지 4).

원장 L 표 `2026-12-13` 행 `control-plane/internal/adapter/k8s/memory_tier_test.go` — 이 행은 2026-12-24 감지 시점에 「열린 형제 task 의 계획·준비물도 지목하지 않고, 어떤 열린 PR 도 그 행을 원장 `완료` 로 올리지 않는」 미소유 몫으로 판정되어 이 슬라이스가 가져왔다. 정의 「판정 슬라이스」 의 400줄 예산 안이지만, 남은 미소유 대상은 이 1행 / 23줄뿐이다.

| 원장 행 | 파일 | 주석 줄(판정 전) | 지문(판정 전) |
| --- | --- | ---: | --- |
| L | `control-plane/internal/adapter/k8s/memory_tier_test.go` | 23 | `c78e4126c022` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `control-plane/internal/adapter/k8s/memory_tier_test.go` — `tierBytes` 표 위의 주석 (2줄) | 이 표를 계산식에서 만들어내면 시험이 구현을 그대로 반복해 아무것도 증명하지 못한다 — 표를 리터럴로 두는 이유가 그것이므로, 산술을 바꾸는 사람이 API 가 약속한 수와 먼저 대면하게 한다. |
| 2 | `control-plane/internal/adapter/k8s/memory_tier_test.go` — `TestTierMemoryBelowOneIsTierOne` 위의 주석 (2줄) | 등급이 1 미만인 값을 마지막으로 읽는 주체가 어댑터다 — API 가 이미 검증한 값이므로 여기서 0 이나 음수를 Kubernetes 에 넘기면 안 된다. |

## 제거 목록

제거 19줄. 남긴 두 묶음(4줄)을 뺀 나머지 19줄은 「이미 말하는 곳」에 같은 사실이 있다.

| 지운 주석 | 줄 수 | 이미 말하는 곳 |
| --- | ---: | --- |
| `TestTierMemoryIsTheFlooredNinthTenth` 위의 계약 설명 — `TierMemory` 는 등급마다 단위×9/10 을 바이트로 내린 값이고 API 문서의 GiB 수치는 그 바이트 수의 표시다 | 3 | `control-plane/internal/adapter/k8s/memory_tier.go` 의 `TierMemory` doc 주석 · API 스키마 `memoryMultiplier` 설명 |
| `TestTierMemoryIsTheFlooredNinthTenth` 안의 「문서화된 GiB 수치는 이 바이트의 표시다 — 내린 분수만큼 작다」 재진술 | 2 | API 스키마 `memoryMultiplier` 설명 — 「The GiB figures are the display of an exact byte count」 |
| `TestTierMemoryNeverRoundsUp` 위의 「내림이지 반올림이 아니다 · 노드를 과대 예약하지 않는다」 | 3 | API 스키마 `memoryMultiplier` 설명 — 「floored, never rounded up, to keep the tier inside its budget」 · `control-plane/internal/adapter/k8s/memory_tier.go` 의 `TierMemory` doc 주석 |
| `TestTierMemoryNeverRoundsUp` 안의 정수 비교식 재진술 (`got <= unit*tier*9/10 < got+1`) | 1 | 바로 아래 두 단언의 조건이 그 식을 그대로 적는다 |
| `TestTierMemorySerializesAsAnExactByteInteger` 위의 「Kubernetes 가 그대로 되읽는 정수 수량(접미사·지수·부동소수점 없음)」 | 2 | API 스키마 `memoryMultiplier` 설명 — 「The quantity is sent as a plain byte integer」 |
| `TestTierMemoryFitsInt64` 위의 int64 오버플로 경계 설명 — 「가장 큰 등급도 여유로 담긴다 · `TierMemory` 주석이 말한 경계를 이 시험이 지킨다」 | 4 | `control-plane/internal/adapter/k8s/memory_tier.go` 의 `TierMemory` doc 주석 — 「int64 cannot overflow here … (TestTierMemoryFitsInt64)」 |
| `tierBytes` 표 위 주석의 유도식·표시 수치 목록 (`floor(512Mi × tier × 9/10)` , `0.45GiB` ~ `14.4`) | 2 | API 스키마 `memoryMultiplier` 설명(등급별 바이트 수·GiB 표시 수치) · `control-plane/internal/adapter/k8s/memory_tier.go` 의 `TierMemory` doc 주석 |
| `TestTierMemoryBelowOneIsTierOne` 위 주석의 앞부분 — 「0 은 등급 1 의 저장 형태이고, 바닥값으로 읽힌다」 | 2 | `control-plane/internal/session/manager.go` 의 `MemoryMultiplier` doc 주석 — 「0 means 1」 |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 지운 것은 주석뿐이다 — 실행 코드·단언·시험 입력은 한 줄도 바뀌지 않았고, `gofmt` 차이도 없다.
- 원장 행의 줄 수·지문을 실측(4줄 · `f2f430a98dd3`)으로 고쳤다.
