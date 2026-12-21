# 매니저 작업 체계 — 퇴역 용어

지금은 쓰지 않지만 옛 문서·커밋·테스트 이름·주석 판정 원장에 남아 있는 용어를 모은다. 그런 이름을 보고 찾아왔을 때 무엇이었고 지금은 무엇이 그 자리를 맡는지 알 수 있게 하려는 파일이다. 지금 쓰는 용어는 [용어집](glossary.md)에 있다.

## 전이 이벤트 (Work event)

- **정의**: AC-N15는 상태 이동마다 `create`·`claim`·`ask`·`receive_request`·`resume`·`complete` 같은 사건 이름을 붙이고, 사건마다 일으킬 수 있는 쪽과 필요한 증거를 정하고, 의도 행 없는 상태 변경을 트리거로 막았다. 지금 상태는 쓰는 쪽이 version CAS 아래 쓴 값이다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, AC-N15 퇴역(session-platform #381)
- **코드 이름**: 없다. 옛 코드는 `session_work_transitions.go`(지금 `session_work_request_decisions.go`로 이름을 바꾸고 요청 결정 읽기만 남겼다)의 `workEvent`·`workTransitions`·`recordWorkTransition`, 테이블 `sp_work_transition_intent`와 트리거 둘이었다. 버전 4·5 슬롯은 열릴 때 그 테이블과 트리거를 지운다(`session_work.go` `workTransitionFenceDrops`)
- **혼동 주의**: 옛 문서·테스트 이름·커밋에 `receive_request`·`accept_and_complete` 같은 사건 이름이 남아 있다. 지금 코드에는 없다.
- **지금은**: 상태 쓰기는 [작업 상태](glossary.md#작업-상태-work-status), 검토를 떠나는 길과 열린 검토 기록의 보호는 [검토](glossary.md#검토-review) 항목이 설명한다. 퇴역 경위는 [PRD AC-N15](../../prd/manager-work-system.md)의 퇴역 단락에 있다.

## 원장 (Ledger)

- **정의**: 작업 기록 이전에 채팅 슬롯의 일을 담던 모양. 작업 문서 하나에 부모의 부기까지 넣었다(`sp_ledger_tasks` 등, 도구 `ledger_*`). 지금 이미지에는 없다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 스키마 버전 3(AC-N10 — 원장을 작업 기록으로 옮기고 원장 테이블·도구를 지웠다)
- **코드 이름**: 원장 자체는 없다. 남은 것은 원장 테이블이 남은 슬롯을 스키마 게이트가 거절하는 데 쓰는 이름 목록 `workLedgerTables`와, 옛 `ledger_*` 도구 호출에 대신 부를 도구를 알려 주는 `workRemovedTools`(`data-plane/cmd/agent/session_work.go`)뿐이다
- **혼동 주의**: [매니저 작업 체계](glossary.md#매니저-작업-체계-manager-work-system)(옛 이름 "작업 원장")와 다르다. 코드 주석의 "the ledger"는 대개 이 옛 모양을 뜻한다. 옛 원장 테이블이 남은 슬롯은 서빙하지 않는다.
- **지금은**: [작업 기록](glossary.md#작업-기록-work-records)(task·turn)과 [부모 기장](glossary.md#부모-기장-task-book)이 그 자리를 맡는다.

## 기술적 대기 (Technical wait)

- **정의**: 이미 허락된 기계적 대기(CI 실행, 정책상 허용된 재시도)를 부모 기장 `details.technical_wait`에 담당·기한·재시도 조건(`owner`·`due`·`retry`) 세 가지로 적어 두는 진술. 플랫폼은 옛 이미지가 `blocked`로 쓴 행에 세 가지가 다 적혀 있으면 그 행을 `running`으로 해석했다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, 사용자 결정. 실패한 검사를 다시 돌릴지는 모니터가 관측한 실행을 보고 판단하고, 같은 head의 재시도 횟수는 실행 이력으로 제한한다. 퇴역 시점 운영 슬롯에 `blocked` 행은 없었다.
- **코드 이름**: 없다. 옛 코드는 `session_work_review.go`의 `readTechnicalWait`·`technicalWait`·`hasRetryCondition`·`workTechnicalWaitKey`와 `session_work_open_decision.go`의 `blockedTechnicalWaitSQL`·`workSpaceSQL`이었다. 2026-12-12 전 이미지가 만든 슬롯의 턴 트리거(`sp_work_review_refuses_turn`)에는 그 SQL이 남아 있다.
- **혼동 주의**: 기장에 `technical_wait` 키가 적힌 작업이 남아 있을 수 있다. 플랫폼은 그 키를 읽지 않고 지우지도 않는다. CI를 기다리는 작업을 `review`에 두지 않는다는 규칙은 그대로다 — 아무에게도 묻는 것이 아니므로 작업은 `running`에 머문다.
- **지금은**: 재시도 판단은 매니저 스킬의 몫이다. 옛 `blocked` 행도 2026-12-12에 퇴역해 `unknown`으로 읽힌다([blocked](#blocked-작업-상태)).

## blocked (작업 상태)

- **정의**: 사람이 정해 줘야 움직이는 작업을 가리키던 옛 상태. `review`와 같은 사실을 다른 이름으로 말해서, AC-N13이 `review`로 합치고 입력에서는 별칭(`task_put`·필터·HTTP 질의가 받아 `review`로 읽음), 출력에서는 근거로 판정하는 낱말로 남겼다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, 사용자 결정. 퇴역 시점 운영 슬롯에 그 낱말로 저장된 행은 없었다. 앱(PocketAide)은 이 낱말을 보내지 않는다.
- **코드 이름**: 없다. 옛 코드는 data plane `session_work_review.go`의 `workStatusBlockedLegacy`·`workTaskInputStatus`·`resolveWorkStatus`·`legacyBasisSuffix`·`taskHasOpenQuestion`, 응답 칸 `alias_applied`, control plane `session/work.go`의 `WorkStatusBlockedLegacy`·`IsWorkStatusFilter`였다.
- **혼동 주의**: 2026-12-12 전 이미지가 만든 슬롯의 검토 트리거에는 `blocked`를 `review`처럼 막는 본문이 남아 있다(`CREATE TRIGGER IF NOT EXISTS`). 다르게 답할 행이 없어서 그대로 둔다.
- **지금은**: 입력의 `blocked`는 영역 밖 상태처럼 `invalid_argument`(HTTP 400)로 거절한다. 그 낱말로 저장된 옛 행은 이 이미지가 모르는 값처럼 `unknown`으로 답하고, `stored_status: "blocked"`를 함께 싣는다([표시 상태 해석](interfaces/transitions.md#표시-상태-해석)).

## 완료 확인 (Completion check)

- **정의**: 지금의 [완료 판정](glossary.md#완료-판정-completion-verdict)이 2026-12-12 전까지 쓰던 이름. 검증자가 수거된 결과 하나를 작업의 완료 기준에 비춰 본 판정이었고, AC-N15가 퇴역한 뒤로는 완료 전이가 이것을 요구하지 않아 읽는 사람을 위한 기록으로만 남아 있었다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, AC-N19 신설(스키마 버전 9). 「확인」이 통과할 수도 실패할 수도 있는 검사처럼 읽혀 애매하다는 문제 제기에서 개념부터 다시 맞추고 용어를 정했다 — 행위·기록·완료 전이를 함께 담고, 완료의 조건으로 되살렸다.
- **코드 이름**: 옛 이름은 필드 `completion_check`, 테이블 `sp_work_completion_check`, `workCompletionCheck`·`recordCompletionCheck`·`workCompletionCheckDDL`이었다. 버전 8 슬롯은 열릴 때 표 이름을 바꾸고(`session_work_collect.go` `upgradeToVerdict`), `task_book_put`은 옛 필드 이름도 입력으로 받는다(`bookVerdict`).
- **혼동 주의**: 화면 여정의 「삭제 완료 확인」(`STP-delete-settled`)은 세션 삭제가 끝났는지 보는 단계로, 이 용어와 관계없다.
- **지금은**: [완료 판정](glossary.md#완료-판정-completion-verdict). 경위는 [PRD AC-N19](../../prd/manager-work-system.md)에 있다.

## 결과 관측 (Observed turn)

- **정의**: 작업자 세션이나 부모 레인이 낸 결과를 사이드카가 에이전트의 `/turn`에서 직접 가져와 턴 옆 별도 행에 남긴 기록. 모델은 같은 값(접수 seq·final·끝 시각)을 `turn_patch`로 턴에 옮겨 적었고, 서버는 그 값이 이 행과 글자·시각 하나까지 같아야 받아들였다. 행이 생길 때 트리거가 그 시점의 완료 기준을 복사했고, 결과에 낸 선택지·사람의 결정·완료 때의 결과도 이 행에 기대 따로 적혔다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-12, AC-N18 신설(스키마 버전 8). 한 사실을 둘이 쓰던 구조라 둘째 기록과 대조가 필요했고, 용어가 하는 일과 맞지 않는다는 문제 제기에서 개념이 필요한지부터 따져 걷었다.
- **코드 이름**: 없다. 옛 코드는 `session_work_terminal.go`의 `observeWorkIntake`·`observeDirectWorkAnswer`·`checkObservedPatch`·`requireObservedEnd`·`currentWorkObservation`·`bindSubmittedResult`·`rememberResultOffer`, `session_work_remote_receipt.go` `remoteEvidence`, `session_work_parent_reply.go` `parentEvidence`, 테이블 `sp_work_observed_turn`·`sp_work_result_check`·`sp_work_check_source`·`sp_work_result_offer`·`sp_work_decided_result`·`sp_work_decided_basis`·`sp_work_completed_result`와 트리거 `sp_work_capture_result_criteria`였다. 버전 7 이하 슬롯은 열릴 때 이것들을 발송 기록·턴·완료 확인 표로 옮기고 지운다(`session_work_collect.go` `collapseWorkObservation`, `session_work.go` `workObservationDrops`)
- **혼동 주의**: 옛 문서·주석 판정 원장·커밋에 "관측 행", "관측된 final", "결과 관측 묶음"이 남아 있다. 모니터 분리 가시성(AC-N16)의 `observed`·`unobserved`는 레인에게 물었는지를 말하는 다른 낱말이다.
- **지금은**: [수거](glossary.md#수거-collection)가 결과를 턴에 직접 쓰고, [완료 판정](glossary.md#완료-판정-completion-verdict)이 작업의 지금 기준과 대조한다. 경위는 [PRD AC-N18](../../prd/manager-work-system.md)에 있다.

## 멱등 영수증 (Receipt)

- **정의**: 매니저 작업 DB 쓰기 도구의 `request_id`별 첫 응답을 가리키던 이름. 같은 id·같은 인자면 그 응답을 돌려주고, 인자가 다르면 `conflict`였다. PRD는 같은 규칙을 "영수증 계약"(AC-N9)이라고 불렀다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-13, 용어 결정. "영수증"이 접수 번호·작업자 영수증 등 여러 뜻으로 쓰여 헷갈리고, 가리키는 것이 기록 한 행보다 규칙 전체라서 이름을 바꿨다. 스키마 버전 10에서 테이블 이름도 바꿨다.
- **코드 이름**: 옛 테이블 `sp_work_receipts`, 옛 함수 `workReceipt`·`storeWorkReceipt`. 버전 2~9 슬롯은 처음 열 때 `sp_work_receipts`를 `sp_work_write_replies`로 바꾸고, 같은 표에 `monitor-pod/<UID>` 키로 있던 파드 회수 행은 `sp_work_reclaim_claims`로 옮긴다(`session_work.go` `splitWorkReceipts`)
- **혼동 주의**: 옛 문서·커밋·테스트 이름에 "영수증"이 이 뜻으로 남아 있을 수 있다. 접수 번호(ticket)와 작업자 영수증은 이 이름이 아니었고 지금도 그 이름 그대로다.
- **지금은**: [매니저 작업 DB 쓰기 멱등성](glossary.md#매니저-작업-db-쓰기-멱등성-manager-work-db-write-idempotency)(줄여서 쓰기 멱등성)이 그 자리를 맡는다.

## 깨우기 (Request wake)

- **정의**: 지금의 [검토 답변 통지](glossary.md#검토-답변-통지-review-answer-notice)를 2026-12-13 전까지 부르던 이름. 사람의 판단을 기다리던 작업에 답이 저장되면 같은 파드의 모니터 레인 큐에 "이 작업·이 턴을 보라"는 플랫폼 문장을 한 번 넣는 일이었다. 그 일을 남겨 두는 행은 「깨우기 의도」라고 불렀다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-13, 용어 결정. 모니터 레인은 잠들어 있는 것이 아니라 큐가 있는 대화라서 "잠든 것을 깨운다"는 비유가 맞지 않았고, 같은 레포에서 Sablier가 잠든 drop을 깨우는 일·동결 세션 복원도 깨우기라 불러 헷갈렸다. 개념은 그대로이고 이름만 바꿨다. 같은 날 코드 식별자·테이블·API 필드·전달 이름도 맞췄다.
- **코드 이름**: 옛 코드는 `session_work_relay_wake.go`의 `noteReviewAnswerWake`·`relayReviewAnswerWake`·`deliverWakeIntent`·`wakeDeliveryPrompt`(전달 이름 `wake-<턴 id>`), `session_work_monitor_view.go`의 `monitorHandoverView`·`monitorHandovers`, control plane `session.ReviewAnswerRelay`·`WorkMonitorHandover`였다. 옛 테이블 `sp_work_review_answer_wake`(버전 7 전 `sp_work_request_wake`)는 버전 7~10 슬롯이 처음 열릴 때 `sp_work_review_answer_notice`로 이름이 바뀐다(`session_work.go` `renameAnswerNotices`, 스키마 버전 11). API 필드도 바뀌었다 — 검토 답변 저장 응답의 `relay`는 `notice`로, 모니터 보기의 `queue.handovers`는 `queue.notices`로. 새 이미지로 아직 재시작하지 않은 파드는 옛 필드를 내므로 control plane이 옛 이름도 읽어 새 이름으로 넘긴다(`internal/adapter/agent/work.go`). 코드 주석은 같은 일을 handover라고도 불렀는데, 용어집의 [인계](glossary.md#인계-handover)와는 다른 일이었다.
- **혼동 주의**: 레포의 다른 깨우기 — Sablier가 잠든 drop을 깨우는 첫 요청(`session_mcp_drop.go`, `docs/prd/drop-file-share.md`), 동결된 세션을 복원하는 일("세션을 깨우지 않는다"), 예약된 프롬프트가 모니터 회차를 시작하는 일 — 은 이 용어가 아니었고 지금도 그 뜻 그대로 쓴다.
- **지금은**: [검토 답변 통지](glossary.md#검토-답변-통지-review-answer-notice)(줄여서 답변 통지)다. 같은 날 통지 행(`sp_work_review_answer_notice`)과 응답의 `notice`·모니터 보기의 `queue`도 걷었다 — 통지는 기록 없이 한 번 보낸다. 그래서 위의 이름 바꾸기 단계(`renameAnswerNotices`)와 control plane 의 옛 필드 읽기도 지금은 없다.

## 모니터 루프 (Monitor row)

- **정의**: 모니터가 자기 감시 루프가 돌았는지, 마지막에 무엇을 봤는지 적어 두던 행. 제목·상태(`running`·`stopped`)·자유 메모(`note`)·버전이었고, 사람의 작업이 아니었다.
- **도메인**: 매니저 작업 체계
- **퇴역**: 2026-12-17, 사용자 결정(스키마 버전 13). `note`가 자유 메모라서 모니터가 스킬에 없는 설정을 스스로 만들어 적고 그대로 따랐다. 그중 `snapshot_resume_policy.enabled=false` 때문에 보관된 작업 세션을 복원하지 않아, 회차 하나가 대상 31건 중 3건만 조치했다. 예약은 스케줄러가, 할 일은 작업과 턴이 이미 답하므로 이 행만 답하는 사실이 없었다.
- **코드 이름**: 옛 테이블 `sp_work_monitor`, 옛 도구 `monitor_get`·`monitor_list`·`monitor_put`·`monitor_delete`, 이 행을 조건으로 삼던 `monitor_round_intent`. 버전 2~12 슬롯은 열릴 때 표를 지운다(`session_work.go` `workMonitorRowDrop`). 옛 도구 이름을 부르면 대신 볼 곳을 답한다(`monitorRowAnswer`)
- **혼동 주의**: 모니터가 지금 일하는지 세션 밖에서 읽는 `GET /work/monitor`(AC-N16)는 이 행을 읽은 적이 없고 그대로 있다.
- **지금은**: 루프가 등록돼 있는지, 주기와 다음 실행은 [스케줄](glossary.md#스케줄-schedule)이 답한다. 스케줄은 사이드카 메모리에 있으므로, 파드가 다시 뜨면 켜져 있었는지를 DB에서 알 수 없고 다시 켜야 한다.
