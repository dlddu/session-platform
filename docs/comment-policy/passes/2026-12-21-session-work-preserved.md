# 2026-12-21 — `session_work_preserved_observation.go` · `session_work_preserved_record.go` (판정 160줄)

`data-plane/cmd/agent/session_work_preserved_observation.go` · `data-plane/cmd/agent/session_work_preserved_record.go`.

표면: **L 158줄**(96+62) · **E 2줄**(observation.go) = 160줄. 이 패스가 판정한 원장 행은 L 2행과 E 1행이다.

## 제거 목록 — 선언 재진술 7곳

| 위치 | 제거한 것 | 근거 |
| --- | --- | --- |
| `workObservationCategories` doc | 「places each observed field name under what it is about」(2줄) | 식별자 이름이 이미 말하는 내용. 뒤 문장(기록이 실제로 쓴 이름을 정규화하지 않는다)만 남김 |
| `workObservationCredentialFields` doc | 「are the fields whose subject is a credential」 | 식별자 이름 재진술 |
| `readPreservedObligations` doc | 「answers the duties standing against one task」 | 식별자 이름 재진술 |
| `workPreservedObservation` doc | 「is one observed field as a reader gets it」 | 식별자 이름 재진술 |
| `readPreservedObservations` doc | 「answers what one task's record observed」 | 식별자 이름 재진술 |
| `workPreservedRecord` doc | 「is one stated preservation fact as a reader gets it」 | 식별자 이름 재진술 |
| `readPreservedRecords` doc | 「answers what was stated about keeping this task's work」 | 식별자 이름 재진술 |

## 유지 목록 — 묶음마다 필요 사유 한 문장

### `session_work_preserved_observation.go` (L 96줄 + E 2줄)

1. 파일 헤더 — 관측은 당시의 목격이지 현재 권한이 아니며, 그 구분이 코드 형태에 드러나지 않기 때문에 남긴다.
2. `workObservationCategories` 남은 doc — 기록이 실제로 쓴 이름을 정규화하지 않으면 보존 전 기록과 대조할 때 어느 키가 어디로 옮겨졌는지 찾을 수 없기 때문이다.
3. 범주 표와 네 범주 인라인 — 닫힌 범주 집합이 「기타」 함정을 막는 이유는, 배치 불가능한 필드를 「기타」로 봉하면 읽는 사람이 무엇이 빠졌는지 알 수 없기 때문이다.
4. `workObservationCredentialFields` · `workObservationRecorded` — 자격증명 값을 어디에도 읽지 않는 이유는, 읽는 순간 비밀 문자열이 행·거절·로그·픽스처로 새어 나가기 때문이다.
5. `workPreservationObligations` · `workPreservedObligation` — 의무를 관측과 다른 관계에 두는 이유는, 지금 금지된 것과 예전에 본 것을 한 표에서 구별할 수 없기 때문이다.
6. `statedObservationsOf` — 배치 불가능한 필드를 버리지도 「기타」로 보내지도 않고 이름으로 거절하는 이유는, 이름이 있어야 소유자가 무엇을 못 옮겼는지 알기 때문이다.
7. `flattenObservation` — 컨테이너를 통째로 마샬하지 않는 이유는, 통째로 마샬하면 다른 값 안에 자격증명 형제 값이 실려 오기 때문이다.
8. `flattenObservation`의 자격증명 주제 기여 — 어느 깊이에서도 자격증명 값이 기여하지 않는 이유는, 자격증명 값이 다른 필드의 깊이를 빌려 값으로 다시 나타나기 때문이다.
9. `flattenObservation`의 명시적 null — 「쓴 것과 빈 것」이 부재와 다르다는 이유는, 둘을 합치면 결측으로 읽히기 때문이다.
10. `flattenObservation`의 자식 범주 — 자식이 머리 컨테이너의 범주를 그대로 따르지 않는 이유는, `latest` 아래 머리도 remote에 관한 것이고 `merge_handoff` 아래 자격증명도 자격증명이기 때문이다.
11. `workObservationStatedNull` · `workObservationEmptyList` — 「쓴 것과 빈 것」을 한 이름으로 합치지 않는 이유는, 두 상태가 한 이름 아래에서 부재로 읽히기 때문이다.
12. `cleanupStateOf` — 기록이 실제로 한 말만 옮기고 침묵은 침묵으로 남기는 이유는, 침묵까지 해석하면 기록이 하지 않은 행동을 기록이 했다고 읽히기 때문이다.
13. `cleanupStateOf`의 음성 표현 — 음성 표현을 음성으로 읽고 미인식은 「미언급」으로 두는 이유는, 추측은 기록이 아니기 때문이다.
14. `workObservationSecretShaped` — 분류되지 않은 자격증명 이름 필드도 값을 읽지 않고 거절하는 이유는, 분류를 놓친 필드가 마지막 방어선에서 자격증명 값을 들고 지나갈 수 있기 때문이다.
15. `readPreservedObservations`의 세 원본 스냅샷 — 세 원본을 같은 스냅샷에서 읽는 이유는, 나중 대입이 앞선 무대상 보존 결정의 대상을 특정할 수 없기 때문이다.
16. `readPreservedObservations`의 재사용 워커와 이중 claim — 재사용된 워커의 보존 작업이 무관한 대상일 수 있고 같은 기록에 대한 두 번째 claim은 대상을 확정하지 못하게 하므로, 어느 쪽도 임의로 정하지 않는 이유는 대상을 잘못 정하면 무관한 작업이 회수되기 때문이다.
17. `statedObligationsOf` — 명시적인 의무만 이행하고 대상 이름을 못 찾으면 추정하지 않는 이유는, 추정된 대상에 금지를 적용하면 기록에 없던 의무가 생기기 때문이다.
18. `statedObligationsOf`의 「예 이외의 값」 — 「예」 이외의 값이 의무가 아니라는 이유는, 참이 아닌 값에 이 코드가 행동하면 기록하지 않은 행동을 하게되기 때문이다.
19. `carryPreservedObligations` — 이관이 멱등하고 재도출이 자기 행만 바꾸는 이유는, 자기 것이 아닌 행을 지우면 독립 기록이 사라지기 때문이다.
20. `workReclaimForbidden` — 회수가 보관과 삭제를 함께 하므로 금지 의무가 두 행동을 함께 금지하는 이유는, 회수만 막으면 삭제로 같은 결과가 나기 때문이다.
21. E 표면의 두 줄 끝 주석 — 각 범주가 무엇에 대한 관측인지를 표시하는 이유는, 범주 이름만으로는 무엇에 대한 것인지가 빠지기 때문이다.

### `session_work_preserved_record.go` (L 62줄)

1. 파일 헤더 — 기록이 말한 사실(대상·출처·근거·상태·결과 본문)을 각자의 칸으로 보존해야 하는 이유는, dispatch target만으로 「처리됨」으로 세면 목표·출처·근거·결과 본문이 함께 사라지기 때문이다.
2. `workPreservationFactKeys` · `workPreservationSentenceKeys` — 기록 자신의 사실과 어디에도 없는 산문을 담은 키를 나누는 이유는, 산문을 사실 키로 세면 다섯 개 조사결과가 한 덩어리로 뭉개지기 때문이다.
3. `statedPreservationOf` — 배치 불가능한 키를 버리지 않고 반환하며 문장을 각자 위치와 이름으로 묶는 이유는, 키별 복사는 범용 원장으로 돌아가고 버리는 것은 이 파일이 막으려는 조용한 손실이기 때문이다.
4. `workPreservedRecord`의 Role doc — 이름이 문장과 함께 이동해야 하는 이유는, 제안은 승인이 아니고 과거 관측은 현재의 것이 아니기 때문이다.
5. `preservationUnaccountedKeys` — 이 읽기가 프리플라이트의 자체 판독이고 아무것도 쓰지 않는 이유는, 같은 정보를 두 쓰기 경로에서 다시 만들면 어느 쪽이 진짜인지 갈리지 않기 때문이다.
6. `carryPreservedRecords` · `reconcilePreservedRecords` — 앞선 이관이 새 원본에 대한 증거가 아니므로 재도출하고 독립 기록된 행은 지우지 않는 이유는, 이관이 끝났다는 사실만으로 새로 검증한 원본이 설명되지는 않기 때문이다.
7. `workPreservationAccountedSQL` — 「처리됨」의 정의가 dispatch target 존재가 아니라는 이유는, 그 규칙이면 목표·출처·근거·결과 문장만 가진 기록이 프리플라이트를 통과해 apply가 표를 버리게 되기 때문이다.
8. `writePreservedObservations` — 독립 기록된 행은 이 코드가 만든 행만 지우는 이유는, 이 코드가 파생하지 않은 사실을 지우면 사람이 볼 근거가 사라지기 때문이다.
