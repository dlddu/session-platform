# 21차 판정 패스 — 코덱스 첨부 라우트 표면 (2행 59줄)

- **판정일**: 2026-12-26
- **task**: `rct_20261225-0002` (모델 `tbm_session-platform-comment-necessity`)
- **범위**: 원장 L 표의 행 2개 — `data-plane/cmd/agent/codex_attachments_route.go`(23줄) · `data-plane/cmd/agent/codex_attachments_route_test.go`(36줄) = **59줄**
- **결과**: **판정 59줄 · 제거 3줄 · 유지 56줄**

판정 기준은 reconciler `templates/comment-necessity.tbm.md` 「판정 기준 (고정부)」 — *"이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?"*

## 제거 목록

| 파일 | 지운 주석 | 이유 (불필요 유형) |
|---|---|---|
| `data-plane/cmd/agent/codex_attachments_route_test.go` | `// Regression: a text-only turn's argv is untouched by any of this.` | **코드 재진술 + 작업 흔적** — 테스트가 단언하는 argv가 그대로라 코드만 봐도 무엇을 보장하는지 알 수 있다. `Regression:` 머리말은 이력이 남는 곳이다. |
| `data-plane/cmd/agent/codex_attachments_route_test.go` | `// A readable document goes through, which is the point of this branch.` | **코드 재진술 + 소감** — "이 분기가 지점"이라는 말은 판정 대상이 아니다. 읽을 수 있는 문서가 통과한다는 사실은 테스트 이름과 단언에 이미 있다. |
| `data-plane/cmd/agent/codex_attachments_route_test.go` | `// No attachments at all stays the plain text path.` | **코드 재진술** — 첨부가 없을 때 평문 경로가 유지된다는 사실은 바로 아래 단언(`attachmentsChosen(nil)`)이 그대로 말한다. |

## 유지 목록

남긴 주석마다 필요 사유를 한 문장으로 적는다 (정의 「유지는 기록으로 끝난다」).

| # | 위치 | 남긴 주석(묶음) | 필요 사유 (한 문장) |
|---|---|---|---|
| 1 | `codex_attachments_route.go` 파일 doc | "The agent side of a chat message's attachments (AC-J5) … answers with the digest a later write uses to say \"this photo belongs to that turn\"" + "Two requests rather than one, because the turn does not exist yet when the bytes arrive …" | 업로드와 쓰기를 왜 두 경로로 나누는지(바이트가 도착할 때 턴이 아직 없다)는 코드 구조만으로는 보이지 않는다 — 없으면 한 요청으로 합치는 개량이 당연해 보인다. |
| 2 | `codex_attachments_route.go` 업로드 본문 | "One byte past the per-file ceiling is enough for Put to tell \"exactly at the limit\" from \"over it\" …" | 경계값 판정이 왜 한 바이트 더 읽는지(정확히 한도인 경우와 넘긴 경우를 구분하는 방법)는 코드에서 알 수 없다. |
| 3 | `codex_attachments_route.go` 업로드 본문 | "The name is only a label for the turn … and is sanitised before it is used; it never reaches a path." | 호출자가 보낸 이름이 경로가 되지 않도록 정화되는지, 그 이름이 무엇인지(모델에 보이는 표기) 코드만으로는 드러나지 않는다. |
| 4 | `codex_attachments_route.go` 상태 매핑 | "attachmentStatus maps a reason to a status the caller can act on: 415 and 413 are the sender's to fix …" | 상태 코드가 「누가 무엇을 고쳐야 하는가」를 뜻한다는 연결은 코드에 없고, 호출자가 422를 다른 것으로 오해할 수 있다. |
| 5 | `codex_attachments_route.go` 거절 사유 묶음 | "All three are \"this file cannot become turn input\" … 415 is the sender's to act on in every case." | 셋(미지원 형식·읽을 수 없는 문서·텍스트라고 우긴 파일)이 왜 같은 415로 묶이는지 알려주지 않으면 각 거절 사유가 별개 규칙으로 읽힌다. |
| 6 | `codex_attachments_route.go` `attachmentsChosen` | "attachmentsChosen reads the digests a write names. Repeating the parameter is how one message names several photos …" | 같은 파라미터를 반복하는 것이 여러 첨부를 가리키는 문법이라는 사실은 시그니처에서 드러나지 않는다. |
| 7 | `codex_attachments_route_test.go` 픽스처 doc | "codexAttachmentWorkload is a codex-manager workload wired for the route and argv tests: a real attachment store under a temp state dir …" | 이 픽스처가 실제 저장소를(temp state dir에) 써야 라우트 검증이 의미를 갖는다는 사실이 없다면 가짜 저장소로 통과할 수 있다. |
| 8 | `codex_attachments_route_test.go` argv 테스트 | "AC-J5: the runner is handed each attachment as `--image <path>` in front of the single positional prompt … The paths are the agent's own; the model names none of them." | 러너 argv의 순서(`--image` 가 위치 인자 앞에 온다)가 계약이며, 모델이 경로를 고르지 않는다는 것이 이 표면의 안전 조건이다. |
| 9 | `codex_attachments_route_test.go` 첨부 전용 턴 | "Attachment-only: the prompt stays the single positional and is empty, so the runner contributes no text item (runner userInput)." | 빈 프롬프트에서 러너가 빈 텍스트 항목을 덧붙이지 않는다는 규약은 러너 코드에 없어 이 테스트가 붙잡는다. |
| 10 | `codex_attachments_route_test.go` 업로드 테스트 | "The upload route is the only way bytes enter, and it answers with metadata — never with content." | 바이트가 들어오는 유일한 입구가 이 라우트라는 사실과, 답변이 내용을 담지 않는다는 것이 보안 계약이다. |
| 11 | `codex_attachments_route_test.go` 업로드 응답 테스트 | "The answer carries no content — only the fields of storedAttachment." | 응답이 내용을 되돌리지 않는다는 계약은 필드 목록만 봐서는 알 수 없다. |
| 12 | `codex_attachments_route_test.go` 재시도 테스트 | "A retry of the same message re-uploads the same bytes: same digest, and no second file." | 재시도가 같은 다이제스트로 같은 파일을 재사용한다는 멱등성 계약은 호출자 쪽에만 있다. |
| 13 | `codex_attachments_route_test.go` 거절 테스트 | "A PDF with no readable text and a too-short text file are both \"cannot become turn input\", which is 415 for the sender to act on." | 두 거절이 같은 분류로 묶이는 기준(읽을 수 없는 텍스트)과 호출자가 할 수 있는 일이 415라는 점을 함께 붙잡는다. |
| 14 | `codex_attachments_route_test.go` 쓰기 테스트 | "A write names which stored attachments belong to its turn. Anything it cannot name — another session's digest, a path, a URL — is refused with a reason rather than silently dropped." | 못 쓰는 첨부를 조용히 버리지 않고 사유로 거절한다는 계약이 실수로 사라지면 사용자는 첨부가 빠진 줄 모른다. |
| 15 | `codex_attachments_route_test.go` 중복 테스트 | "Named twice in one write is one attachment, not two." | 한 쓰기 안의 중복 다이제스트가 하나로 합쳐진다는 규약은 어디에도 적혀 있지 않다. |
| 16 | `codex_attachments_route_test.go` 중간 턴 전달 테스트 | "AC-J9: mid-turn delivery carries text only. A message with attachments is refused there — 422, the status the caller already treats as \"hold it for the next turn\" …" | 진행 중 턴 전달에서 첨부를 벗겨 버리지 않고 통째로 거절한다는 정책과, 거절 코드가 422여야 호출자가 다음 턴으로 넘기는 근거가 된다. |
| 17 | `codex_attachments_route_test.go` 거절 사유 테스트 | "The refusal names the reason, so the caller does not read it as \"ended\"." | 거절이 사유를 실어 보내야 호출자가 "작업이 끝났다"로 오해하지 않는다 — 그 구분이 응답 본문에만 있다. |
| 18 | `codex_attachments_route_test.go` 파라미터 정합 테스트 | "Sanity: the query parameter the handler checks is the same one a write uses to name attachments, so the two paths cannot drift apart." | 읽는 경로와 쓰는 경로가 같은 파라미터 이름을 써야 한다는 불변식은 두 곳의 코드를 나란히 봐야만 알 수 있다. |
| 19 | `codex_attachments_route_test.go` 미지원 워크로드 테스트 | "An unsupported workload refuses attachments at the write instead of accepting bytes the model will never be shown." | 모델이 보지 않을 바이트를 받지 않는다는 순서(쓰기 시점에 거절) 규칙은 코드가 어디서 막는지 알려주지 않는다. |
| 20 | `codex_attachments_route_test.go` 사진만 있는 메시지 테스트 | "A message may be photos with no words. Nothing in the queue rejects an empty prompt, so the turn is queued …" | 빈 프롬프트가 큐에서 막히지 않는다는 사실은 큐 코드에 없고, 여기서 막히면 "첨부 전용"이 아예 보내지지 못한다. |
| 21 | `codex_attachments_route_test.go` 큐 작업 테스트 | "The queued job carries the attachment, so the turn that runs it shows the photo rather than an empty message." | 큐에 실린 작업이 첨부까지 싣는다는 연결은 큐와 실행 사이에 흩어져 있어 이 테스트가 붙잡는다. |

## 다른 주체에 넘긴 행

| 행 | 사유 분류 | 이어받는 주체 |
|---|---|---|
| 원장 L 표 미판정 잔여 전체 (2026-12-26 실측 425행 19,733줄) | (다) | 정의 「판정 슬라이스」가 정한 잇는 방법 — 다음 판정 슬라이스 |
| `data-plane/cmd/agent/session_work_review_older_turn_test.go` 6줄 (이번 변화 창의 신규 행) | (가) | `rct_20261126-0001` (`planned`) — 닫음 행 「2행 8줄」 · 열린 PR #380 |
| `.github/workflows/*` 4행 (L 205줄 + E 3줄) | (라) | 저장소 소유자(dlddu)가 GitHub App 설치에 `workflows` 권한을 부여 |