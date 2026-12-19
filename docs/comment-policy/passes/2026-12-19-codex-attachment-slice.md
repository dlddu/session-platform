# codex-manager 첨부·문서 축 주석 필요성 판정 (2026-12-19)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 9행 · **382줄**
(L 377줄 + E 5줄)을 필요성 시험으로 닫았다 — **제거 5줄 · 유지 377줄**.

범위는 **codex-manager 채팅 첨부·문서 축**이다 — `data-plane/cmd/agent/` 의 `codex_attachments.go` ·
`codex_attachments_route.go` · `codex_attachments_route_test.go` · `codex_attachments_test.go` ·
`codex_documents.go` · `codex_documents_test.go` 6파일. 대상 레포의 열린 PR 126건의 변경 파일 목록과
전수 대조해 이 9행이 어느 열린 PR 과도 겹치지 않음을 확인했다(교집합 0).

## 제거 5줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `data-plane/cmd/agent/codex_attachments.go` 오류 변수 선언 위 doc 1줄 | `errAttachmentDigest` 가 「형식이 틀린 다이제스트」라는 뜻 | ① 해당 코드 — 오류 이름과 `errors.New("attachment digest is malformed")` 이 그 자리에 그대로 있다. 이름을 옮겨 적은 것이라 지워도 읽는 사람이 잃는 정보가 없다 |
| `data-plane/cmd/agent/codex_documents.go` `extractDocumentText` 위 doc 1줄 | 「한 문서의 텍스트가 턴에 주는 것」 | ① 해당 코드 — 함수 이름과 첫 줄의 `switch kind` 가 이미 말한다 |
| `data-plane/cmd/agent/codex_attachments.go` E 표면 줄 끝 주석 2줄 | `// 10,485,760` · `// 20,971,520` | ① 바로 앞 상수 `10 * 1024 * 1024` · `20 * 1024 * 1024` 의 십진수 사본 |

## 유지하되 고친 2줄 — 작업 흔적

| 위치 | 고친 것 | 이유 |
| --- | --- | --- |
| `data-plane/cmd/agent/codex_attachments.go` 파일 헤더의 `view_image` 항목 | 「(2026-12-17 decision)」 을 걷었다 | 결정의 **언제**만 남은 흔적이다 — 결정의 내용은 그대로 살아 있고 언제였는지는 커밋 이력이 복원한다 |
| `data-plane/cmd/agent/codex_attachments.go` `maxAttachmentBytes` doc | 「(2026-12-17 confirmed design)」 을 걷었다 | 같은 흔적 |

## 유지 377줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다. 전부 「지우면 틀린 판단을 하거나 필요한 사실을
확인하는 데 비용이 든다」에 걸린 주석이다 — 코드가 보여 주지 못하는 계약·제약·관측 사실이
여기에 있다.

| 위치 | 왜 남나 |
| --- | --- |
| `codex_attachments.go` 파일 헤더 | 모델이 경로를 고르지 않는 이유(열기 도구가 없어 샌드박스·권한을 넓힐 수 없고 `view_image` 를 되살린 경로가 아니기 때문에 첨부 입력 경로다) · 저장이 내용 주소라 재시도가 사본을 늘리지 않는 이유 · 검증이 경로 생기기 전에 끝나 「첨부는 붙었는데 턴이 볼 수 없는 것」이 없다는 보장 |
| `codex_attachments.go` 상수 블록 | 파일당·메시지당·턴당 상한이 서로 다른 실패(넘친 파일·넘친 메시지·argv 무한 성장)를 막는 이유, 첨부가 세션 상태 트리에 있어 스냅샷이 대화를 따라 싣는 이유, 파일 권한이 세션 상태 트리의 나머지와 같은 이유 |
| `codex_attachments.go` 오류 변수들 | 각 오류가 어느 실패를 말하는지 — 특히 다른 세션의 다이제스트도 「내 digest 가 아니다」로 떨어지는 이유(스토어는 자기 파드의 파일만 든다) |
| `codex_attachments.go` `imageKind`·`jpegMagic`·`sniffImageKind` | 종류를 선언 타입·파일 이름이 아니라 **바이트**에서 정하는 이유 — 둘 다 송신자가 틀릴 수 있는 값이라 그대로 믿으면 안 된다 |
| `codex_attachments.go` `attachmentKinds` | 조회와 `List` 가 이 세션이 가진 것을 다르게 보지 않게 한 표로 두는 이유 |
| `codex_attachments.go` `storedAttachment`·`attachmentStore` | 돌려주는 것이 «이름을 지목할 만큼»과 «온전성 확인»뿐이고 내용은 되돌려주지 않는 이유, 저장소가 세션 상태 트리 밑에 있는 이유 |
| `codex_attachments.go` `Put` | 메모리에 담지 않고 디스크로 스트리밍하는 이유(최악의 경우 200 MiB 상주), 임시 이름으로 쓰고 다 verifying 된 뒤 rename 해서 반쪽 파일에는 이름이 붙지 않는 이유 |
| `codex_attachments.go` `Put` 내부 주석 | 한 바이트를 넘어야 「정확히 한도」와 「더 큼」을 가르는 이유, 헤드를 먼저 읽어 지원하지 않는 형식을 파일이 생기기 전에 거절하는 이유, 문서를 완성된 파일에서 분류하는 이유(PDF 는 본문 전체가 필요하고 텍스트 파일은 전 바이트가 텍스트여야 식별된다), 판독 불가 문서를 그 이유로 거절하는 이유 |
| `codex_attachments.go` `Put` 결과·`attachmentLabel` | 재시도가 두 번째 사본을 만들지 않는 이유, 호출자가 준 이름이 경로로 쓰이지 않게 표식만 된다는 이유, 이름이 없으면 다이제스트로 물러나는 이유 |
| `codex_attachments.go` `textPathFor`·`pathFor`·`validAttachmentDigest` | 다이제스트가 경로가 되는 **한 곳**이 어디인지 — 호출자가 고른 문자열이 경로 조각에 닿지 않는다는 보장 |
| `codex_attachments.go` `resolvedAttachment`·`Resolve` | 러너에게 종류와 텍스트 경로를 각각 줘야 하는 이유(사진과 문서는 모델에 다르게 도달한다), 이 세션이 저장한 다이제스트만 해결되고 나머지는 `errAttachmentUnknown` 인 이유, 한 write 안의 중복 다이제스트가 하나로 접히는 이유 |
| `codex_attachments.go` `lookup`·`List`·`turnDigest` | 확장자가 달라도 다이제스트로 찾는 이유, `List` 가 파일 내용을 읽지 않는 이유, 턴 키가 «프롬프트와 첨부»를 함께 기억하는 이유(같은 말 + 다른 사진은 재전송이 아니라 재사용) |
| `codex_attachments_route.go` | 업로드와 write 를 두 요청으로 나눈 이유(턴이 아직 없어 바이트가 먼저 온다), 업로드가 멱등인 이유, 상태 코드가 415·413·404·422 로 갈리는 이유(누가 무엇을 고쳐야 하는지) |
| `codex_attachments_route_test.go` | 러너가 `--image <path>` 를 받는 위치 계약(AC-J5), 첨부만 있는 턴이 텍스트 입력 항목을 만들지 않는 이유, 되풀이된 이름이 한 첨부로 접히는 이유, 돌려주는 값이 내용 없이 메타데이터뿐인 이유 |
| `codex_attachments_test.go` | 합성 이미지만 쓰는 이유(사용자 파일과 첨부 내용이 로그나 단언 문장에 닿지 않는다), 바이트만 보고 판정하는 이유, 재전송이 사본을 늘리지 않는 이유, 다른 세션의 다이제스트를 경로·URI·URL 로 대신 보낼 수 없는 이유, 문서가 지원 형식에 들어오면서 판정 목록이 바뀐 이유 |
| `codex_documents.go` 파일 헤더·`maxExtractedTextBytes`·`maxInflatedStreamBytes`·`minExtractedRunes` | 문서의 **텍스트**가 턴에 도달하는 이유(셸·파일 열람·웹을 다시 여는 것은 이 경로가 피하려는 표면 변경), 새 도구를 더하지 않아 표면 검사와 이미지 빌드 게이트가 그대로인 이유, 텍스트 상한이 사람의 말이 남을 자리를 남기는 이유, 압축 폭탄이 업로드 10 MiB 를 수 GiB 로 부풀리지 못하게 하는 이유, 판독 최소 길이가 «스캔한 페이지» 를 «읽을 수 있는 문서» 로 세지 않게 하는 이유 |
| `codex_documents.go` `sniffDocumentKind`·`looksLikeText`·`errNoExtractableText`·`errNotUTF8Text` | 형식을 바이트에서 정하는 이유, 텍스트는 시그니처가 없어 UTF-8 이고 NUL 이 없는 것으로 정하는 이유(임의의 바이너리가 빠지는 이유), 판독 불가·암호화·특수 레이아웃을 «빈 성공» 대신 거절로 처리하는 이유 |
| `codex_documents.go` `extractPDFText`·`inflateIfCompressed`·`pdfStreamText`·`readPDFLiteral`·`readPDFHexString` | 글리프 위치가 아니라 문자열 리터럴을 읽는 이유(글꼴에 `/Widths` 가 없으면 글자가 한 좌표에 겹쳐 문장이 한 단어로 돌아온다), PDF 렌더러가 아닌 이유(암호화·CID 글꼴·교차참조 스트림은 벗어난다), 문자열 리터럴만 뽑아서 압축되지 않은 스트림도 정상인 이유, 중첩 괄호와 이스케이프를 처리하는 이유, 16진 문자열의 홀수 자릿수 처리 이유 |
| `codex_documents.go` `documentTurnInput` | 파일 이름을 함께 넣는 이유(여러 문서를 실은 턴의 질문이 의미를 가지려면 모델이 구분해야 한다), 문서의 문장을 펜스해 에이전트 지시로 읽히지 않게 하는 이유 |
| `codex_documents_test.go` | 합성 PDF 가 담아는 문장이 턴에 반드시 들어가야 하는 이유(«빈 성공»이 이 경로 전체가 막으려는 것), 손으로 만든 PDF 를 쓰는 이유(시험 대상 바이트와 시험 바이트가 같고 마커가 소스에 보인다), 공백이 보존되어야 하는 이유(글리프 위치가 아니라 리터럴을 읽는 이유), 잘라낼 때 잘렸다고 말하는 이유, 압축 폭탄을 거절하는 이유 |
