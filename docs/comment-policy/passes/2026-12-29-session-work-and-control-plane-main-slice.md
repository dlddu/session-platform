# 2026-12-29 판정 패스 — 세션 작업 수거·HTTP·검토 대상 축 + 컨트롤 플레인 진입점 축

- 판정일: 2026-12-29
- 범위: 원장 L 표면 4행(399줄) + E 표면 1행(1줄) = 400줄 — 정의 「판정 슬라이스」의 400줄 예산을 정확히 채운다.
- 결과: 제거 4줄 · 유지 396줄
- 제거 4줄은 원장 수치 칸에서 빠졌으므로, 이 패스가 다룬 다섯 행의 원장 줄 수는 합 396줄(399줄에서 4줄을 뺀 값)·E 1줄로 줄어든다.

## 제거 목록

| 대상 | 줄 수 | 불필요 유형 | 제거 사유 |
| --- | ---: | --- | --- |
| `control-plane/cmd/control-plane/main.go` — `graceful shutdown` | 1 | 장식·구분선(코드 재진술) | 어떤 종료 경로에 붙은 것인지가 아니라 무엇이라는 말만 되풀이한다 — 지워도 읽는 사람이 잃는 사실이 없다. |
| `control-plane/cmd/control-plane/main.go` — `buildCheckpointStore builds the checkpoint archive backend.` | 1 | 코드 재진술 | 함수 이름이 이미 말하는 것을 다시 적었다 — 이름만으로 행위가 드러난다. |
| `control-plane/cmd/control-plane/main.go` — `checkpointStoreDesc renders the selected backend for the startup log.` | 1 | 코드 재진술 | 함수 이름이 이미 말하는 것을 다시 적었다 — 이름만으로 행위가 드러난다. |
| `data-plane/cmd/agent/session_work_tasks.go` — `workTaskPutAnswer is what a put answers with.` | 1 | 코드 재진술 | 함수 이름이 이미 말하는 것을 다시 적었다 — 이름만으로 행위가 드러난다. |

## 유지 목록

남긴 주석은 같은 사유를 공유하는 묶음으로 적었다. 묶음마다 필요 사유 한 문장을 달았다.

### `control-plane/cmd/control-plane/main.go`

| 유지 주석(발췌) | 줄 수 | 필요 사유 |
| --- | ---: | --- |
| dataPlaneClaudeCodeImage is the image for `workloadType=claude-code` / approvalGatewayURL is the PocketAide approval API the helper pod's MCP / sharedVolumeStorageClass and sharedVolumeSize size the ReadWriteMany claim / highMemoryNodeSelector and highMemoryTolerations place a session whose / claudeArchiveEnabled explicitly permits workspace/conversation/output / shellArchiveEnabled permits a shell's home directory and scrollback to / autoArchiveEnabled has pods of every archive-gated type upload their own / claudeCodeDefaultModel is the effective, public default shown by the SPA. / claudeCodeModels is the ordered, public model catalog shown by the SPA. / metricsEnabled mounts the provisioning metrics exposition. Default off: | 27 | 환경 설정 항목 묶음 — 각 항목이 무엇을 켜는지, 빈 값이 무엇을 뜻하는지(무동작인지 오류인지), 기본값이 무엇인지를 적었다. 설정 이름만으로는 빈 값의 의미와 게이트 위치가 드러나지 않는다. |
| tracesEndpoint is the OTLP/HTTP base URL finished spans are posted to / tracesService is the service.name finished spans are reported under. It | 9 | 트레이싱 항목 묶음 — OTLP/HTTP 기준 URL과 service.name. 수집기가 없는 배포에서는 트레이싱이 완전히 꺼지는 것이 기본이며, 이름은 OTLP 환경 변수 관례를 따른다. |
| Command control-plane is the single entrypoint for the session platform | 6 | 이 바이너리가 무엇이며 무엇을 위임하는지 — API와 SPA를 한 포트에서 함께 서빙하고 도메인 로직은 session.Manager로 넘기는 경계가 여기서 정해진다. |
| Tracing wraps the logging handler rather than the other way round, so the | 5 | 트레이싱이 로깅 핸들러를 감싼다 — 서버 span이 이 프로세스 안에서 요청에 청구되는 모든 것을 덮는다. 게이트웨이에서 끊기던 추적이 한 요청 안의 저장·pod 읽기까지 한 span이 된다. |
| Parsed even when the volume is off, so a typo surfaces at startup rather / Like the volume size, a bad placement fails startup: a session landing | 5 | 볼륨 크기와 배치의 나쁜 값은 기동을 실패시킨다 — 의도하지 않은 크기로 묶인 클레임과 피해야 할 interruptible 노드에 놓인 세션은 조용히 지나간다. |
| Snapshot archives may contain workspace and conversation data. They are | 4 | 스냅샷 아카이브는 워크로드 타입별 게이트 뒤에만 영속 저장소로 나간다 — 어떤 타입이 어떤 게이트 뒤에 보내지는지가 배포 판단의 전제다. |
| AC-B1: the operational idle->snapshot trigger. Manual snapshots reach the | 4 | AC-B1 — 유휴→스냅샷 트리거. 수동 스냅샷도 같은 관리자 연산을 통해고, 실패한 스냅샷은 pod와 그 노드를 붙잡으므로 reaper가 회차들과 같은 레지스트리에 보고한다. |
| After the server, so the spans of the requests it was still draining are | 4 | 서버보다 뒤 — 아직 drain 중이던 요청의 span을 내보낸 뒤에 내보내기를 멈춘다. flush도 같은 기한으로 묶여, 응답 없는 수집기가 프로세스를 붙잡지 못하게 한다. |
| autoArchiveTypes are the types AC-B5 covers: every type whose archive gate / anyArchiveEnabled reports whether any workload type's archive gate is on, | 4 | autoArchiveTypes와 anyArchiveEnabled — 아카이브 게이트가 켜진 타입의 목록과, 어떤 타입의 게이트라도 켜져 있는지가 영속 저장소와 유휴 reaper를 필요로 하는 이유. |
| The control plane drives data plane pods AND stores session state via | 3 | 클러스터 접근 방식 — 파드 안에서는 인클러스터 설정, 로컬에서는 ambient kubeconfig. 어느 쪽이 잡히지 않으면 이 프로세스가 어떤 클러스터도 못 만진다. |
| The in-code fallback image has no session agent, so session pods will | 3 | 코드 안의 폴백 이미지에는 세션 에이전트가 없어서 쉘 readiness probe를 통과할 수 없다(AC-D1). 배포는 공개된 데이터 플레인 에이전트 이미지를 주입해야 한다. |
| Shell I/O (write→stdin, read→scrollback delta) AND checkpoint/restore ride | 3 | 쉘 I/O와 체크포인트·복원이 같은 에이전트 클라이언트를 쓴다 — 요청마다 pod 이름에서 IP를 풀어 세션 에이전트에 직접 붙는다(AC-D2/D3). |
| The leftover scan compares the workload pods the cluster holds against the | 3 | 잔여 스캔은 클러스터가 가진 워크로드 pod와 세션 기록을 대조한다. 레코드가 버리는 pod만 LEFTOVER_SWEEP_ENABLED가 허락할 때 지우고, 아니면 지울 것을 로그로만 남긴다. |
| Unconditional, unlike the reaper: the census is worth having even | 3 | census는 reaper와 달리 무조건 돈다 — 아카이브 전략이 꺼진 배포일수록 잔여 pod가 눈앞에 안 보이게 쌓인다. |
| idleScanInterval is how often the reaper scans for sessions past their | 3 | idleScanInterval — 유휴 제한(60분, session.MaxIdle)이 스캔 주기와 다른 값이라는 사실. 새로 유휴해진 세션을 얼마나 빨리 알아채는지만 정한다. |
| leftoverScanInterval is how often the leftover scan runs, and | 3 | leftoverScanInterval과 leftoverGrace — 스캔 주기와, 클러스터와 기록이 얼마나 오래 어긋난 뒤에야 차이가 잔여로 보이는지. |
| Checkpoint/archive store used by any explicitly enabled strategy: an S3 | 3 | 체크포인트/아카이브 저장소 — S3 버킷에 checkpointstore.NewS3로 닿고, checkpointS3Endpoint는 AWS가 아닌 S3 호환 백엔드를 가리킨다. |
| parseClaudeCodeDefaultModel validates the optional ConfigMap-backed default | 3 | parseClaudeCodeDefaultModel — 예약 별칭은 비었을 때의 폴백으로만 만들어진다. 직접 설정하면 ConfigMap 투영 실수를 숨긴다. |
| parseClaudeCodeModels decodes the optional ConfigMap-backed JSON catalog. It is | 3 | parseClaudeCodeModels — 표시용 설정이지 API 허용목록이 아니다. 기존 클라이언트는 session.NormalizeModel이 받는 어떤 모델도 제출할 수 있다. |
| Before the server, whose drain waits for the very requests these rounds | 2 | 서버보다 먼저 — 이 회차들이 처리 중인 요청의 drain을 기다리는 구조이며, 두 시간 모두 파드의 30초 종료 유예 안에 들어간다. |
| Propagated into session pods; the agent launches | 2 | 세션 파드로 전파되는 값 — 에이전트는 PTY에서 ${DATA_PLANE_SHELL:-/bin/bash} 를 실행한다(AC-D1). |
| The store is built below; pods are only built once it is set. | 1 | 저장소를 먼저 만들고 pod는 그 다음에 만들어진다 — 순서가 뒤집히면 pod이 잘못된 상태 저장소로 만들어진다. |
| Per-type image (AC-E1); empty is a no-op — see the config fields. | 1 | 타입별 이미지(AC-E1) — 빈 값은 무동작이며, 무엇을 뜻하는지는 설정 필드 이름만으로는 드러나지 않는다. |
| 게이트가 꺼진 배포에서 쉘 동결은 이 스텁이 거부한다(pod를 회수하지 않는다). | 1 | 게이트가 꺼진 배포에서는 이 스텁이 쉘 동결을 거부한다 — pod를 회수하지 않는다. |
| GET /config lists only these, so clients never offer a type whose create would fail. | 1 | GET /config는 이 목록만 알린다 — 클라이언트가 만들 수 없는 타입을 고르지 않게 하려는 것이다. |
| withLogging is a tiny request logger so the scaffolding is observable. | 1 | withLogging — 뼈대에 관측 가능성을 주는 아주 작은 요청 로거다. |

### `data-plane/cmd/agent/session_work_http.go`

| 유지 주석(발췌) | 줄 수 | 필요 사유 |
| --- | ---: | --- |
| The work records outside the session: one page of this slot's tasks, one page | 14 | 세션 밖에서 보이는 작업 표면이 무엇인지 — 작업 목록 한 페이지, 회차 목록 한 페이지, 사람의 검토 답변 하나뿐이고, 남은 것은 원장 축과 함께 사라졌다(AC-N10). |
| serveReviewAnswers stores one person's review answer as the next turn of a | 12 | serveReviewAnswers — 사람의 검토 답변을 작업의 다음 회차로 저장한다. 스냅샷을 복원하지도, 사람 대화의 회차를 새로 열지도 않는다. 답은 사람이 아니라 작업의 회차다. |
| storeReviewAnswer validates the answer and appends it in one transaction, so | 6 | storeReviewAnswer — 검증과 추가를 한 트랜잭션에서 하므로 회차와 출처 기록이 함께 확정되고, 그 뒤 모니터 레인에 알림 하나를 보낸다. |
| serveWorkTasks answers one keyset page of work tasks, reusing the same | 6 | serveWorkTasks — 세션 안의 db MCP 호출과 같은 listWorkTasks를 재사용한다. 구현이 하나뿐이라 세션 밖 읽는이가 세션과 다른 작업을 볼 수 없다. |
| managerWorkDBReviewAnswersPath is where a review answer from outside the | 5 | 세션 밖에서 오는 검토 답변이 저장되는 자리 — 이 경로의 유일한 쓰기이고, 쓰는 것은 작업의 다음 회차다. 사람의 말은 작업 옆의 행이 아니라 작업 위의 교환이다. |
| reviewAnswerBody is what the control plane sends. The author is the caller's | 4 | reviewAnswerBody는 컨트롤 플레인이 보내는 몸통이다 — 작성자는 경계가 인증한 사람에게서 유도한 것이며, 앱이 스스로 이름을 정할 수 없다. |
| ChoiceTurnID, when given, is the turn whose offered choices the person | 4 | ChoiceTurnID는 사람이 고른 선택지가 담긴 회차 — 그 회차가 최신이 아니면 플랫폼이 거절한다. 오래 열려 있던 화면이 뒤늦게 행동하지 못하게 하는 규칙이다. |
| workViewPreamble is the method and origin check both views share. The sidecar | 4 | workViewPreamble — 두 뷰가 공유하는 방식·출처 확인. 사이드카가 루프백에 묶여 있어 지금은 모두 내부에서 오지만, 나중에 더 넓게 묶이면 슬롯의 작업 기록이 그대로 노출되므로 검사를 둔다. |
| managerWorkDBWorkTasksPath and managerWorkDBWorkTurnsPath are these views' paths | 3 | 이 뷰의 경로는 사이드카에서 정해진다 — 같은 경로를 쓰는 다른 두 곳과 어긋나면 요청이 엉뚱한 곳으로 간다. |
| A replay of an answer already stored answers 200 with the same turn; a | 3 | 이미 저장된 답의 재전송은 같은 회차로 200, 첫 저장은 201 — 어느 쪽이든 답이 슬롯에 있다는 사실은 알려야 한다. |
| serveWorkTurns answers one keyset page of one task's turns, with every agreed | 3 | serveWorkTurns — 한 작업의 회차 한 페이지를 agreed 필드 전부와 함께 돌려준다. open=true는 아직 부모를 기다리는 회차로 좁힌다. |
| Naming both bounds is refused rather than resolved: the two pick | 3 | 양쪽 경계를 함께 명시하면 거절한다 — 두 경계는 기록의 서로 반대쪽을 가리키고, 어느 쪽인지 추측하면 요청하지 않은 페이지를 돌려준다. |
| A SQLite message can name the database file; the reader outside the | 2 | SQLite 오류 메시지가 데이터베이스 파일 이름을 담을 수 있다 — 세션 밖의 읽는자에게는 분류만 주고 상세는 로그에 남긴다. |
| writeWorkView is the one answer path for both views, so a work error is | 2 | writeWorkView — 두 뷰가 함께 쓰는 답 경로라서, 작업 오류의 분류도 원장 뷰가 자기 오류를 분류하는 것과 같아진다. |
| A SQLite message can name the database file; the reader outside the | 2 | SQLite 오류 메시지가 데이터베이스 파일 이름을 담을 수 있다 — 세션 밖의 읽는자에게는 분류만 주고 상세는 로그에 남긴다. |

### `data-plane/cmd/agent/session_work_review_subject.go`

| 유지 주석(발췌) | 줄 수 | 필요 사유 |
| --- | ---: | --- |
| The subject of a review decision, as its own relation. | 19 | 검토 결정의 대상을 별도 관계로 둔 이유 — 무엇을·얼마나 넓게·어느 경로로·어느 회차 위에서·무엇을 근거로, 그리고 어느 상태에서 어느 상태로·무엇을 근거로 settle 하는지가 전부 결정에 대한 사실이라 전부 열이 된다. |
| closeReviewSubject settles a task: it records what the settlement was — from | 8 | closeReviewSubject — settle 결과를 그 자체의 행으로 남긴다. 정리는 또 다른 사실이므로 별도 행이어야 하고, 이미 열린 결정이 있으면 그 결정과 연결한다. |
| readOpenReviewSubject answers the open decision on one task in the shape its | 6 | readOpenReviewSubject — 열린 결정이 무엇이든 읽는 사람들이 이미 쓰는 모양으로 답해 「여기서 열려 있는 게 무엇인가」에 답이 하나뿐이게 한다. 아무것도 열린 게 없으면 not_found가 아니라 false다. |
| insertReviewSubject records a decision as opened. The seq is this task's own | 3 | insertReviewSubject — 결정을 열린 것으로 기록한다. seq는 이 작업의 다음 번호이므로 닫힌 행도 시계에 의존하지 않고 일어난 순서로 남는다. |
| The read above and this write are in one transaction, so a zero here is | 2 | 위 읽기와 이 쓰기가 한 트랜잭션이므로, 여기서 0이 나오는 것은 경합이 아니라 열린 결정이 아닌 것을 settle하려는 호출이다. |
| nullableWorkText keeps "they said nothing" apart from "they said the empty | 2 | nullableWorkText — 「아무 말도 안 했다」와 「빈 문자열을 말했다」를 읽는 쪽이 구분해야 하는 자리에서 둘을 가른다. |
| The index is what makes two open decisions on one task unrepresentable. | 1 | 이 인덱스가 한 작업에 열린 결정이 둘일 수 없게 만든다. |

### `data-plane/cmd/agent/session_work_tasks.go`

| 유지 주석(발췌) | 줄 수 | 필요 사유 |
| --- | ---: | --- |
| refuseToLeaveReviewWithoutTheAnswer is the review guard the ordinary task | 53 | refuseToLeaveReviewWithoutTheAnswer — 일반 작업 쓰기가 통과하는 검토 울타리다. review로 보이는 작업은 이 쓰기로 떠날 수 없고, 답이 이미 있으면 그 답의 기록과 짝을 이루어야 한다. |
| listWorkTasks pages tasks by id. session_id="none" selects the unassigned | 21 | listWorkTasks의 페이지 규칙 — 「세션 없음」을 빈 필터로 표현할 수 없어 별도 값으로 두고, 상태 필터는 저장된 단어가 아니라 읽는이가 보는 상태로 해석한다. |
| workStatusKeepsAQuestionOpen reports whether a task written at this status can | 10 | workStatusKeepsAQuestionOpen — 아직 누군가의 응답을 기다릴 수 있는 상태를 허용 목록으로 적었다 — 새로 늘어난 상태에도 「아직 물을 수 있다」는 뜻이 그대로 남는다. |
| The status a task_put writes is the status it writes, under version CAS, | 8 | task_put이 쓰는 상태는 그것이 쓰는 상태다 — 허용 이동표는 폐기되었고(AC-N15), 막는 세 가지 이동은 무엇을 대신 지장할 수 있었기 때문이다. |
| What a past approval still restricts, and what a session relation this | 7 | 과거 승인이 지금 무엇을 제한하는지와 귀속을 못 한 세션 관계가 무슨 상태인지 — 이미 권한이 있는 레인이 할당·재배차·수거·삭제 전에 읽는 사실이 코드에 드러나지 않는다. |
| refuseToEnterReviewWithoutTheQuestion keeps task_review_open the one way into | 7 | refuseToEnterReviewWithoutTheQuestion — review로 들어가는 유일한 길이다. 질문·선택지·검토 기록을 함께 쓰는 트랜잭션이 있고, 이 쓰기에는 그 자리가 없다. |
| workTasksRemain reports whether any candidate sits after the cursor. It | 6 | workTasksRemain — 「다음 페이지가 있는가」에 대한 정직한 답은 후보 기준이다 — 해결 후 남는 행이 아니라, 그 다음에 읽을 후보가 있는지로 말해야 한다. |
| The status is what this write says it is. Which moves to make is the | 5 | 상태는 이 쓰기가 말하는 그대로 쓰인다 — review를 떠나는 것·들어가는 것·완료로 가는 것의 울타리는 사람의 질문과 근거가 있어야만 열린다. |
| The task side of the work records. A task is replaced whole under its | 4 | 작업(task) 레코드는 읽은 버전 아래에서 통째로 교체된다 — 두 부모가 같은 작업을 각각 옮겼다고 믿는 것을 막는 규칙이 코드 형태에 없다. |
| The title this task had before a one-off took a management prefix off it, | 4 | 일회성 접두어가 벗겨지기 전 제목 — 그런 접두어가 없던 작업에서는 빈 문자열이 「제목이 원래 없었다」로 읽히지 않게 구분해 둔다. |
| workListChunk is how many candidate rows one read takes. It is the page | 4 | workListChunk은 호출자 한도가 아니라 한 번의 읽기가 가져가는 후보 수다 — 상태별 후보가 대부분 다른 상태로 떨어질 때 왕복 비용이 페이지 크기가 아니라 표 크기에 비례해야 한다. |
| workListScanMax bounds the candidates one call resolves. A page cut short | 4 | workListScanMax이 잘라낸 페이지는 커서를 돌려준다 — 상한은 한 페이지 값을 잃지 않는다. |
| A write that leaves the status where the reader saw it keeps the byte on | 4 | 읽힌 상태 그대로 쓰면 디스크의 바이트가 보존된다 — 이 이미지가 놓지 못하는 값은 보이는 그대로 unknown으로 보여야, 제목을 고치면서 저장된 값의 흔적을 지우지 않는다. |
| readWorkTask answers one task with the two facts a reader would otherwise | 3 | readWorkTask은 회차 수와 마지막 회차를 한 번에 준다 — 미응답 요청과 열린 질문이 사는 자리가 어디인지 읽는 사람이 알아야 한다. |
| The counters travel with the task because a writer needs them before it | 3 | 카운터는 작업과 함께 이동한다 — 쓰는 쪽이 쓰기 전에 필요로 하는 회차·장부 CAS 값이라, 어디서 읽는지 모르면 갱신 규칙을 깬다. |
| Resolved by validateWork before this runs, so an unknown status never | 3 | 상태는 validateWork가 앞에서 풀어 두었고, 사이드카 뷰가 직접 부를 때도 같은 규칙을 다시 거친다 — 두 경로가 서로 다른 상태를 보면 안 된다. |
| A short run is the last one: there is no candidate after it. That is | 3 | 짧은 실행이 마지막 실행인 것과 페이지가 먼저 찬 것은 다른 사실 — 채워지지 않은 실행 뒤에 못 읽은 행이 남을 수 있다. |
| A full page says nothing about whether more exists, and a page cut short | 3 | 찬 페이지는 더 있는지도 말해주지 않고 스캔 상한으로 잘린 페이지도 말해주지 않는다 — 빈 커서를 「전부였다」로 읽히게 하지 않고 물어봐야 한다. |
| workStatusCandidates is the SQL for "could resolve to this status". A row | 3 | workStatusCandidates — 도메인 밖 단어를 든 행은 unknown의 후보일 뿐 다른 어떤 상자에도 속하지 않는다. |
| readWorkTaskBatch reads one run of candidate rows after a cursor, in id | 3 | readWorkTaskBatch — 세션 필터는 해석이 필요 없으므로 SQL에서 적용해, 걸러낼 행을 밖으로 나르지 않는다. |
| The expected version is in the WHERE clause, so the test and the write | 3 | 기대 버전이 WHERE 절에 있어 시험과 쓰기가 한 문장이고, UPDATE가 걸리지 않은 것은 성공이 아니라 경합 손실이다. |
| touchWorkTask moves a task's updated_at without moving its version. A turn is | 3 | touchWorkTask — 회차는 작업의 새 상태가 아니라 작업 위의 사건이므로, 읽은 버전을 가진 부모도 그 작업을 여전히 쓸 수 있다. |
| The candidates ran out before the page filled, so there is | 2 | 후보가 먼저 소진되면 뒤에 남을 것이 없다 — 건너뛴 것들의 처리와 무관하다. |
| putWorkTask creates or replaces one task. created_at is written once and then | 2 | created_at은 한 번 쓰고 이후엔 이어 옮긴다 — 교체는 같은 작업의 새 상태이지 새 작업이 아니다. |
| Completed needs the monitor's completion verdict, quoting the criteria | 2 | 완료는 모니터의 완료 판정이며 이 쓰기는 그 판정의 근거 문장을 작업에 남긴다. |
| deleteWorkTask removes a task with its turns and retires the id. The parent's | 2 | deleteWorkTask — 작업의 회차와 함께 지우고 id는 회수한다. 부모 쪽 결정 기록은 작업 행보다 오래 산다. |
| Checked, not assumed: a delete that matched nothing means the version | 2 | 확인하지 않고 가정하지 않는다 — 삭제가 걸리지 않으면 삭제가 아니라 경합 손실이다. |

### `control-plane/cmd/control-plane/main.go` (E 표면)

| 유지 주석(발췌) | 줄 수 | 필요 사유 |
| --- | ---: | --- |
| dropURL string — drop 의 인클러스터 URL (헬퍼 파드가 쓰는 자리) | 1 | 헬퍼 파드가 드롭을 어디로 보내는지 알려 주는 값이고, 그 정본이 어느 문서인지(드롭 파일 공유 계약)를 가리키는 한 줄이 없다면 배포자가 값을 추측하게 된다. |
