# 매니저 작업 체계 — 퇴역 용어

지금 코드에는 없지만 옛 문서·커밋·테스트 이름·주석 판정 원장에 남아 있는 용어를 모은다. 그런 이름을 보고 찾아왔을 때 무엇이었고 지금은 무엇이 그 자리를 맡는지 알 수 있게 하려는 파일이다. 지금 쓰는 용어는 [용어집](glossary.md)에 있다.

## 전이 이벤트 (Work event)

- **정의**: AC-N15는 상태 이동마다 `create`·`claim`·`ask`·`receive_request`·`resume`·`complete` 같은 사건 이름을 붙이고, 사건마다 일으킬 수 있는 쪽과 필요한 증거를 정하고, 의도 행 없는 상태 변경을 트리거로 막았다. 지금 상태는 쓰는 쪽이 version CAS 아래 쓴 값이다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, AC-N15 퇴역(session-platform #381)
- **코드 이름**: 없다. 옛 코드는 `session_work_transitions.go`(지금 `session_work_request_decisions.go`로 이름을 바꾸고 요청 결정 읽기만 남겼다)의 `workEvent`·`workTransitions`·`recordWorkTransition`, 테이블 `sp_work_transition_intent`와 트리거 둘이었다. 버전 4·5 슬롯은 열릴 때 그 테이블과 트리거를 지운다(`session_work.go` `workTransitionFenceDrops`)
- **혼동 주의**: 옛 문서·테스트 이름·커밋에 `receive_request`·`accept_and_complete` 같은 사건 이름이 남아 있다. 지금 코드에는 없다.
- **지금은**: 상태 쓰기는 [작업 상태](glossary.md#작업-상태-work-status), 검토를 떠나는 길과 열린 검토 기록의 보호는 [검토](glossary.md#검토-review) 항목이 설명한다. 퇴역 경위는 [PRD AC-N15](../../prd/manager-work-system.md)의 퇴역 단락에 있다.
