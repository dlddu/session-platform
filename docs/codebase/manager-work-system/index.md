# 코드베이스 문서 — 매니저 작업 체계 확대판

[매니저 작업 체계](glossary.md#매니저-작업-체계-manager-work-system) 도메인 **안쪽**을 9개 하위 영역으로 나눠 본 문서다. 레포 전체 체계([코드베이스 문서](../index.md))와 같은 규칙을 따른다. 사실의 원천은 코드이고, 모든 항목은 코드 위치를 가진다. 레포 수준 문서에 이미 있는 내용(테이블 컬럼, 도구 계약, 도메인 전체의 복잡성)은 옮기지 않고 링크한다. 용어만은 예외로, 이 도메인 용어는 이 폴더의 [용어집](glossary.md)에만 둔다.

- [하위 영역 관계도](domain-map.md) — 하위 영역 9개, 한 호출이 지나는 길, 관계마다 근거, 도메인 밖과의 경계
- 하위 영역 인터페이스:
    - [저장소·도구 표면](interfaces/store.md)
    - [작업·턴 기록](interfaces/records.md)
    - [상태 전이·검토·종단](interfaces/transitions.md)
    - [결과 수거](interfaces/results.md)
    - [부모 기장·직접 진행](interfaces/parent.md)
    - [레인·인계](interfaces/lanes.md)
    - [세션 밖 경로·답변 통지](interfaces/outside.md)
    - [모니터 루프·회차·회수](interfaces/monitor.md)
    - [스케줄러](interfaces/scheduler.md)
- [데이터와 하위 영역](data.md) — 테이블마다 정의·쓰기·지우기·읽기 영역
- [외부 의존성](external-dependencies.md) — SQLite, 루프백 에이전트, control plane 내부 API, 레포 밖 계약 상대
- [복잡성](complexity.md) — 하위 영역 사이에서 생기는 어려운 지점
- [용어집](glossary.md) — 이 도메인 용어 24개의 전체 항목. 사람이 보는 것 / 체계가 지키는 규칙 / 규칙을 지키는 장치 세 층으로 나누고 층 사이 사슬을 표로 이었다. 레포 [용어집](../glossary.md)에는 이 도메인 용어 항목이 없고, 레포 수준 문서도 이 용어집으로 링크한다
- [퇴역 용어](retired-terms.md) — 지금 코드에는 없지만 옛 문서·커밋에 남은 용어(전이 이벤트, 원장, 기술적 대기, blocked, 결과 관측, 완료 확인)

이 도메인의 제품 문서는 [PRD](../../prd/manager-work-system.md), [설계(시퀀스·ERD)](../../design/manager-work-system.md), [계약](../../manager-work-system-contract.md)이다.

## 마지막 점검

- 2026-12-13 — 에이전트 접점 정리. 스케줄러 하위 영역에 있던 루프백 클라이언트(`httpSchedulerAgent`)와 큐 상태(`agentQueueState`, `GET /queue`)가 워크로드 실행 `agent_loopback.go`의 `agentLoopbackClient`로 옮겨 가, 관계 표에서 저장소·결과 수거·레인 → 스케줄러 세 행을 지우고 [도메인 밖과의 경계](domain-map.md#도메인-밖과의-경계)에 이 도메인 → `agent_loopback.go` 행을 더했다. 에이전트 서버 경로는 세션 밖 경로의 `mountManagerWorkRoutes` 한 곳에서 단다. 복잡성 항목은 「에이전트에 닿는 루프백 클라이언트가 둘이다」로 고쳤다.
- 2026-12-13 — 경계 기준 정리. 3층에 [작업자 영수증](glossary.md#작업자-영수증-worker-receipt)을 세웠다. 작업자의 접수 번호를 배정으로 색인한 기록이고, 코드는 `remoteReceipt`·`workerReceiptIndex`다. 같은 뜻으로 "영수증"이라 부르던 접수 번호(ticket)는 레포 용어집의 [접수 번호](../glossary.md#접수-번호-turn-ticket)로 이름을 맞췄다. `agentEpoch` 정의가 `scheduler_agent.go`에서 워크로드 실행의 `turn_ticket.go`로 옮겨 가, [도메인 밖과의 경계](domain-map.md#도메인-밖과의-경계)에서 그 이름을 이 도메인 → 워크로드 실행 쪽 행으로 옮겼다.
- 2026-12-13 — 용어집 분리. 레포 용어집에 남아 있던 이 도메인 용어 22개의 한 줄 정의를 지우고, 레포 수준 문서·PRD·설계 문서가 그 항목으로 걸던 링크 72개를 이 폴더의 용어집으로 돌렸다. 퇴역 용어 「완료 확인」을 가리키던 자리 두 곳(이 용어집의 완료 판정 항목, 퇴역 용어의 결과 관측 항목)이 「완료 판정」과 뒤바뀌어 있던 것을 바로잡았다.
- 2026-12-13 — 용어 「깨우기」를 「검토 답변 통지」(줄여서 답변 통지)로 바꾸고 퇴역 용어에 옛 이름을 남겼다. 하위 영역 이름을 「세션 밖 경로·답변 통지」로, 데이터 「깨우기 의도」를 「답변 통지 행」으로 고쳤다. 같은 날 코드도 맞췄다 — 파일 `session_work_answer_notice.go`, 표 `sp_work_review_answer_notice`(스키마 버전 11), 응답 필드 `notice`·`queue.notices`, 전달 이름 `notice-<턴 id>`. 문서에 적힌 코드 이름이 코드에 있는지와 링크·앵커를 다시 대조했다(퇴역 설명의 옛 이름 제외).
- 2026-12-13 — 용어 「멱등 영수증」을 「매니저 작업 DB 쓰기 멱등성」으로 바꾸고(스키마 버전 10) 퇴역 용어에 옛 이름을 남겼다. 용어집 항목을 3층(장치)에서 2층(규칙)으로 옮기고, `sp_work_receipts`를 `sp_work_write_replies`와 파드 회수 기록 `sp_work_reclaim_claims`로 나눈 것을 데이터·저장소·회수·관계도·복잡성에 반영했다. 문서에 적힌 data plane 코드 이름이 코드에 있는지와 링크·앵커를 다시 대조했다(퇴역 설명의 옛 이름 제외).
- 2026-12-12 — 완료 판정(AC-N19, 스키마 버전 9) 반영. 「완료 확인」을 「완료 판정」으로 바꾸고 퇴역 용어에 옛 이름을 남겼다. 완료로 들어가는 쓰기(`putWorkTask`·`closeTaskReview`)가 판정을 요구하는 것, 검토 완료가 사람의 선택을 읽지 않는 것, 판정할 결과를 수락 결정으로 좁히지 않는 것을 상태 전이·기록·결과·부모 기장 인터페이스와 데이터에 반영했다. 문서에 적힌 data plane 코드 이름이 코드에 있는지와 링크·앵커를 다시 대조했다(퇴역 설명의 옛 이름 제외).
- 2026-12-12 — 결과 관측을 걷고 수거로(AC-N18, 스키마 버전 8) 반영. 용어 「수거」 신설·「결과 관측」 퇴역, 결과 수거 인터페이스를 `turn_collect`·수거한 칸의 거절·결과 턴과 결정·작업자 접수 색인으로 다시 썼고, 데이터·관계도·복잡성·직접 진행(여섯 쓰기)을 고쳤다. 문서에 적힌 data plane 코드 이름이 코드에 있는지와 링크·앵커를 다시 대조했다(퇴역 설명의 옛 이름 제외).
- 2026-12-12 — 전이 이벤트(AC-N15) 제거 반영. 사건 표·증거 검사·전이 의도·트리거를 가리키던 항목을 고치고, `session_work_transitions.go` → `session_work_request_decisions.go` 이름 바꿈을 반영했다. 문서에 적힌 data plane 코드 이름이 코드에 있는지 다시 대조했다(퇴역 설명의 옛 이름 제외).
- 커밋: `d5a50c1` (2026-12-11) — #343(사람에게 묻는 것은 검토뿐, 끝난 작업은 다시 열지 않는다) 반영 점검. 바뀐 파일이 가리키는 항목만 다시 봤다: 선택지의 `correct`·완료 후 정정 함수 삭제, 턴 쓰기의 질문 거절, `cancel` 출발 상태, 검토 열기 거절, 요청 저장의 `task_closed`. 문서에 적힌 코드 이름이 모두 코드에 있는지와 링크·앵커를 확인했다.
- 처음 작성: `9477433` (2026-12-10). data plane `cmd/agent` 비테스트 파일을 `go/types`로 타입 검사해 파일 사이 참조를 모았고(오류 0), SQL 문자열에서 테이블 접근을 모았다.
- 위험: 코드와 어긋난 항목 0 · 문서화되지 않은 의존 0 · 문서화되지 않은 외부 의존 0 · 근거 없는 관계 0 · 소유가 불분명한 데이터 0 (수용 6) · 용어 충돌 0 · 미정의 용어 0 · 소속 없는 코드 0

### 수용된 위험

하위 영역 여럿이 같은 테이블에 쓴다. 모두 한 DB·한 트랜잭션 안의 설계이고, 상태 쓰기는 전이 펜스가 지킨다. 자세한 내용은 [데이터](data.md)에 있다. — 2026-12-10

- `sp_work_tasks`: 기록·전이·밖
- `sp_work_turns`: 기록·전이
- `sp_work_task_book`: 기장·전이
- `sp_work_turn_claim`: 기록·기장
- `sp_work_task_guard`: 저장소·밖
- `sp_work_write_replies`: 저장소
- `sp_work_reclaim_claims`: 모니터(회수)

### 확인 필요

- 운영 슬롯의 모니터 행이 `dispatch_mode=platform`인지([복잡성](complexity.md#회차-실행-허가가-발송-경로에-끼어-있다))
- control plane `session` 타입과 data plane 보기의 JSON 모양을 무엇이 대조하는지([control plane 타입](interfaces/outside.md#control-plane-타입))
