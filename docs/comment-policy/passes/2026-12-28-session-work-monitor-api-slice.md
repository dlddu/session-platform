# 세션 작업 기록 · 워크 모니터 · API 작업 축 주석 필요성 판정 (2026-12-28)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **268줄**을 가져왔다 —

- **세션 작업 기록 축 164줄** — `control-plane/internal/session/work.go` 133 · `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` 14 · `control-plane/test/e2e_drop_1_round_trip_test.go` 9 · `data-plane/cmd/agent/archive_mtime_test.go` 8
- **워크 모니터 회차 축 48줄** — `control-plane/internal/adapter/agent/work_monitor_round.go` 27 · `control-plane/internal/api/work_monitor_test.go` 21
- **API 작업 축 56줄** — `control-plane/internal/api/work.go` 56

**268줄 판정 — 제거 19 · 유지 249.** 원장 **L 表 7개 행**이 이 슬라이스다.

같은 파일이 **E 표**에도 올라온다(`control-plane/internal/api/work.go` · `control-plane/internal/api/work_monitor_test.go` 의 E 행) — 이번에 손댄 줄은 전부 L 표면의 줄머리 주석이라 E 행의 줄 수와 지문은 그대로 두고 **판정 칸도 `—` 로 남겼다**. 이번 패스가 E 표면을 판정했다는 뜻이 아니며, E 표면 잔여는 다른 슬라이스의 몫이다.

**CI 워크플로 축 205줄(원장 L 表 #1~#4)은 이번 패스에서 제외했다** — 이 축은 **다른 열린 형제 task 가 이미 맡고 있다**. `rct_20261120-0001`(PR #367 · `planned`)의 원장 diff 가 `.github/workflows/e2e.yml` 56줄 · `image.yml` 54줄 · `pr.yml` 33줄 을 **제거 0 · 유지** 로 `완료` 로 올리고 있고, `rct_20261112-0001`(PR #339 · `planned`)이 `.github/workflows/test.yml` 62줄을 `완료` 로 올린다. 두 PR 이 워크플로 파일 자체를 고치지 않으므로 워크플로 push 권한은 필요하지 않다.

**400줄 예산을 268줄에서 멈춘 사유** — 남은 예산 132줄에 들어갈 수 있는 미판정 행이 **하나도 없다**. 현재 원장의 미판정 행(L 414행 · D 6행 · E 47행)은 **전부 열린 PR 이 이미 `완료` 로 올리고 있다**. 즉 이번 슬라이스가 가져갈 수 있는 미판정 덩어리는 이 7개 행이 전부였다.

## 걷은 것 — 19줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `work.go` 파일 헤더 | 「These replaced the ledger shapes rather than sitting beside them. The ledger page had nowhere to put what the agreed model holds — a task's description and completion criteria, and a turn's instruction, the session's own final answer, the parent's explanation, its question and the artifacts — so a caller that only had it could show that work exists but never the work itself. Keeping both would have meant two shapes for one truth, and the slot's ledger is gone (AC-N10): there is nothing behind the second shape to read.」 | **변경 경위 재진술** — 어떤 모양을 왜 버렸는지는 이 파일의 계약이 아니다. 남긴 첫 문단이 **AC 포인터**(AC-N9·AC-N10)이고 현재 계약은 각 타입의 doc 이 말한다. 제거 |
| `work.go` 패키지 doc 끝 | 줄만 있는 `//` 구분선 한 줄(헤더 문단 바로 뒤) | **장식·구분선** — 위 문단이 걷힌 뒤 **아무것도 나누지 않게** 된 구분선이고 `gofmt` 도 패키지 doc 끝의 빈 줄을 지운다. 제거 |
| `control-plane/internal/adapter/agent/work_monitor_round.go` 경로 상수 | 「monitorRoundPath is the agent's round route.」 | **선언 재진술** — 상수 이름과 필드 이름이 같은 말을 한다. 제거 |
| `control-plane/internal/api/work_monitor_test.go` POST 단언 앞 | 「A read is a GET. A POST to the same path is not this route.」 | **선언 재진술** — 라우트의 메서드 등록과 단언 메시지가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` `listWorkTasks` doc | 「reads one keyset page of the slot's work tasks: the agreed task columns, how many turns each has, its latest turn, and whether it came from the ledger.」 | **선언 재진술** — 응답 구조와 커서 필드가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` `listWorkTurns` doc 머리 | 「reads one keyset page of one task's turns: what a person said, what went to the session doing the work, that session's own answer, the parent's explanation, its question and choices, the artifacts and the times. open=true narrows it to the turns that still need the parent.」 | **선언 재진술** — 응답 구조와 `open` 필터가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` doc 구분선 | 줄만 있는 `//` 구분선 한 줄(지운 문단 바로 아래) | **장식·구분선** — 위 문단이 걷힌 뒤 아무것도 나누지 않게 된 구분선. 제거 |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

### `control-plane/internal/session/work.go`

- **파일 헤더** — **AC 포인터**(AC-N9·AC-N10)와 이 파일이 다루는 세 기록(작업 행·턴 행·한 번의
  쓰기)의 정체.
- **`ErrWorkUnsupported`** — **어느 세션 타입이** 이 오류를 내는지(codex-chat 만이 관리자 작업
  DB를 갖는다)는 타입 목록에서 복원되지 않는다.
- **`ErrWorkUnavailable`** — 행이 슬롯 볼륨에 **아직 남아 있다**는 사실 때문에 「작업 없음」과
  「읽을 대상 없음」이 다르다. **읽기가 파드를 띄우지 않는 이유**도 여기에 있다(그러면 패널을
  여는 것이 스냅샷 복원이 된다).
- **`ErrWorkChoiceStale`** — 답변이 **화면이 뒤진 상태**라는 사실 때문에 **작업을 다시 읽는 것이
  도움**이고 **이미 입력한 말은 여전히 좋다** — 다른 오류와 다른 답을 준다.
- **`WorkTask` doc** — nil 은 「미배정·미기록」이지 **빈 문자열과 다르다**. 옛 원장에서 옮겨 온
  작업이 그 값을 갖는다 — 앱은 **빈 칸을 답처럼 보이지 않는다**.
- **`StoredStatus` doc** — 슬롯이 실제로 가진 단어를 **저장된 판정 축과 분리**해 들고 있기
  때문에, 사람이 한 작업에 대한 판정을 **나중에 확인할 수 있다**(믿고 넘어가지 않는다).
- **`WorkChoice` doc** — 이건 보낼 문장이지 **승인이 아니다**(도구 승인도 머지도 granting 하지
  않는다).
- **`WorkTurn` doc** — `Response` 는 **부모가 요약한 것이 아니라 세션 자신의 마지막 답**이고,
  nil 은 **아직 일어나지 않았거나 기록되지 않은 것**이라 읽는 쪽은 **턴이 진행된 만큼** 보여 준다.
- **`Origin` doc** — 네 값(빈 값·`user_request`·`review_answer`·`app_request`)의 뜻은 **코드에서
  복원되지 않는다**. **토큰·작업 키·배달 상태는 실리지 않는다** — 다른 시스템에 넘긴 것은 그쪽
  장부다.
- **`WorkTaskRecord` doc** — `Migrated` 는 **원장에서 옮겨 왔는지**를 말해, 옮겨 온 작업에만
  원장 이력·부모 장부가 있다는 사실을 읽는 쪽이 알 수 있다.
- **`WorkTaskPage` doc** — **페이지가 스냅샷이 아니라** 같은 행이 페이지 사이에 다시 나올 수
  있어 **읽는 쪽이 id 로 중복을 걸러야** 한다.
- **`WorkTurnCursor` doc** — 턴 id 가 **전체 DB 에서 증가**하므로 id 정렬이 **언제 일어났는지의
  순서**이고, **동률을 끊는 두 번째 키가 없다** — 그래서 어느 쪽 끝에서 읽어도 페이지 경계가
  화면 순서와 어긋나지 않는다.
- **`After` doc** — `After` 는 **오래된 쪽 페이지의 배타적 하한**이고 0 은 **그 작업의 가장 오래된
  턴부터**다.
- **`Newest` doc** — `Newest` 는 **최신 쪽 페이지**를 요청하고 그때 `Before` 는 **배타적 상한**이
  되어 0 이 **가장 새로운 턴부터**를 뜻한다 — 그래서 **최신 페이지는 한 번의 호출**이다.
- **`WorkTurnPage` doc** — `TaskVersion` 은 **그 턴들을 읽은 시점의 버전**이라, 이어 쓰는
  호출자가 **슬롯이 확인할 값을 갖는다**.
- **`Task` doc** — 작업은 **턴과 함께** 이동하므로 한 작업을 보여 주는 데 두 번째 호출이
  필요 없고, 그 두 번째 호출이 **다른 버전에 떨어질 위험**도 없다.
- **`NextCursor` doc** — 커서는 **읽은 방향으로** 이어간다(오래된 쪽 페이지의 최신 id, 최신 쪽
  페이지의 오래된 id). 마지막 페이지에서는 비어 있다.
- **`Order` doc** — `Order` 는 최신 쪽 페이지에서 `desc` 이고 원래의 오래된 쪽 페이지에서는
  비어 있다. **이 매개변수를 요청했는데 그 값이 없는 페이지를 받은** 경우, **슬롯이 그 매개변수를
  모르는 것**이고 **그 페이지를 뒤집힌 페이지로 읽으면 안 된다**.
- **`WorkPageLimit` doc** — 페이지 상한이 **작업 기록 쪽 상한과 같다**는 사실.
- **`ReviewAnswerTextMax` doc** — 상한이 걸리는 대상이 **한 검토 답변의 사람의 말**이고, 호출자
  쪽 한계가 더 작다는 기대.
- **`ReviewAnswerInput` doc** — 답변이 **작업의 다음 턴이 되는 이유**(사람의 말은 작업 옆의 행이
  아니라 **작업 위의 교환**이라 읽어올 요청 기록이 없다). `ID` 가 **멱등성 계약 전체**라 같은 id
  와 같은 내용이면 두 번 저장하지 않고 다른 내용이면 두 번째 턴이 아니라 충돌이다. `Author` 는
  **경계가 인증한 사람에서 파생한 호출자 값**이고 **장부일 뿐**이라 여기서 아무것도 승인하지
  않는다. 검토 중이 아닌 작업(`not_in_review`)과 끝난 작업(`task_closed`)은 답을 받지 않는다.
- **`ChoiceTurnID` doc** — 슬롯이 **최신이 아닌 턴에서 고른 pick 을 거절**하므로, 작업이 앞으로
  나간 사이에 열어 둔 화면이 **낡은 턴으로 행동할 수 없다**. 자유 입력은 nil 이고 **staleness 로
  거절되지 않는다**.
- **`ReviewAnswerStored` doc** — `Replayed` 는 **같은 내용으로 이미 저장된 id**였다는 뜻이라,
  **답을 못 본 호출자의 재시도가 안전**하다.
- **`WorkStatuses` doc** — `review` 는 **사람이 무언가를 정리해야 하는 자리**이고, 옛 `blocked` 는
  `review` 가 말하지 않은 말을 하지 않아 목록에서 빠졌다(AC-N13). 접기는 이름 바꾸기가 아니고
  그 자리에 무엇도 추가하지 않는다. `cancelled` 는 **호출되어 끝나지 않을 작업**(AC-N12)이라
  completed 와 따로 — **두 사람은 다른 질문에 답하기 때문**이고, 구분을 못 하는 필터는 **포기된
  일을 납품된 일로 센다**. 슬롯의 도메인과 **맞춰라**는 포인터가 있다(저장하는 쪽이 쓴 단어를
  밖에서 거를 수 없다).
- **`IsWorkStatus` doc** — 도메인 밖 값은 **빈 페이지로 답하지 않고 거절**한다 — 빈 페이지는
  「작업 없음」으로 읽히니까.

### `control-plane/internal/adapter/agent/work_monitor_round.go`

- **파일 헤더** — **AC 포인터**(AC-P5)와 이 hop 의 정체. **이 hop 이 세션의 스케줄을 켜고 끄는
  유일한 자리**이고 **턴은 시작하지 않는다**(스케줄러의 tick 이 첫 회차를 큐에 넣는다) — 라우트
  이름에서는 드러나지 않는다.
- **경로 동기화** — 경로는 **data-plane 의 리터럴과 같아야 한다**는 사실이 control-plane 쪽
  코드에는 없다.
- **`WorkMonitorRound` doc** — **pod 외에 매개변수가 없다**는 사실(답은 그 pod 의 모니터 레인
  하나에 대한 것이고 다른 곳을 겨냥할 수 없다)이 라우트에서 드러나지 않는다.
- **`SetWorkMonitorRound` doc** — **답이 요청이 아니라 스케줄러에서 읽힌다**는 사실 — 같은 코드가
  「30분마다 on」을 만들어 돌려주면 화면과 플랫폼이 어긋난다.
- **`roundSwitchError` doc** — **거절 세 종류를 구분한다**는 사실 — 다음 수단이 각각 다르다(스케줄러
  없는 이미지 / 한 대화만 도는 세션 / 스케줄러가 받지 않는 주기).

### `control-plane/internal/api/work_monitor_test.go`

- **모니터를 모르는 세션** — 한 대화만 도는 세션은 **쉬는 모니터처럼 답하지 않고** 없다고
  말한다(그렇지 않으면 화면에 없는 모니터가 보인다).
- **모양이 보존된다** — 세션 밖 읽는 사람에게 **레인의 자기 답**과 **이번 회차만의 활동 목록**이
  구분되어 전달된다.
- **패널은 읽기만 한다** — **패널이 프롬프트를 큐에 넣을 수 있으면** 한 번만 일어나야 할 일을
  두 경로로 하는 셈이다.
- **닿지 않는 레인** — **관측되지 않음으로 보고**(쉬는 레인으로 보고하면 이 화면이 막으려는 오독이
  그대로 난다).
- **짝은 그대로다** — 짝은 존재하고 관측만 빠진 것이므로 **세션 모양 뒤에 고장 난 모니터를 숨기지
  않는다**.
- **라우트의 분류** — **어떤 세션 타입이 질 수 없고 없는 세션이 어떻게 보이는지**가 라우트만으로
  복원되지 않는다.
- **두 표면의 짝** — 뷰와 레인 목록이 **같은 짝에 대해 답해야 한다** — 어긋나면 읽는 쪽이 어느 쪽을
  봐야 할지 알 수 없다.

### `control-plane/internal/api/work.go`

- **파일 헤더** — **AC 포인터**(AC-N9)와 **읽기가 수동적이라는 사실** — 스냅샷을 복원하지 않고
  접근으로 세지지 않아서 **작업을 열어 봐도 세션이 깨어나지 않는다**.
- **`listWorkTurns` doc 의 정렬 문단** — **기본이 오래된 쪽**이고 `before_turn_id` 가 **0 이어도
  들어간다**(0 은 「최신 턴부터」라는 뜻) — 그래서 **최신 화면의 첫 페이지가 한 번의 호출**이다.
- **양쪽 경계** — **두 경계를 함께 주면 거절한다** — 반대쪽 끝을 고르면 호출자가 요구하지 않은
  페이지를 답하게 된다.
- **`readWorkMonitor` doc** — **세션 식별자를 받지 않는 이유** — 답은 경로의 그 세션의 모니터 레인
  하나에 대한 것이고 페이징·필터로 다른 질문을 끌어낼 수 없다.
- **`createReviewAnswerReq` doc** — **작업이 경로에 있으므로 본문이 다른 작업을 가리킬 수 없다**.
- **`ChoiceTurnID` doc** — **슬롯이 최신이 아닌 턴의 pick 을 거절한다** — 오래 열린 화면이
  사라진 질문에 답할 수 없다.
- **`createReviewAnswer` doc** — **작업 필드를 고치지 않는 이유**(슬롯이 턴을 붙이므로 같은 작업을
  갱신하는 요청이 그 밑에서 갱신을 뺏어갈 수 없다)·**사람의 대화 턴을 시작하지 않고 스냅샷도
  복원하지 않는다**·**답변은 요청이 처리됐다고 말하지 않는다**(처리 완료를 말하는 것은 그 턴의
  끝이다)·**모니터 레인에 넘겼는지 여부**를 따로 구분한다·**작성자는 장부일 뿐**이라 여기서 아무것도
  승인하지 않는다·**다른 테넌트의 세션은 없는 세션과 똑같이 답한다**.
- **200/201 구분** — **같은 말로 이미 저장된 id 는 200, 처음 저장은 201** — 답을 못 본 호출자가
  재시도했을 때 둘을 구분한다.
- **`workLimit` doc** — **범위를 잘라내지 않고 거절한다** — 잘라내면 호출자가 요구하지 않은
  페이지 크기를 받는다.

### `control-plane/test/e2e_claude_code_6_archive_freeze_test.go`

- **파일 헤더** — 이 파일이 **무엇을 사고 무엇을 사지 않는지**와 이웃 파일과의 경계는
  `docs/test/e2e.md` 의 매핑 행과 §「남은 미검증 분기」가 갖는다(포인터).
- **exec 로 심는 이유** — **대역 공급자가 도구를 못 쓴다**는 벽이 있어 프롬프트가 아니라
  exec 로 심는다 — 그 벽이 `e2e.md` 의 예외 행에 적혀 있다.
- **복구를 읽기로 하는 이유** — 복구와 다음 호출을 **별도 사건**으로 두어야 **argv 탐침이
  복구된 파드에 붙어** 그 안에서 프롬프트가 돌기 전에 붙을 수 있다.
- **답신 뒤 대기** — **버퍼는 답신이 들어오면 settle** 되므로 뒤따르는 프레임들을 조금 기다려야
  **아래 두 읽기가 같은 커서**를 본다.
- **`waitPodReclaimed` doc** — 파드가 사라지거나 삭제 승인을 받을 때까지 **기본 30초 종료 유예를
  넘어** 폴링한다.

### `control-plane/test/e2e_drop_1_round_trip_test.go`

- **파일 헤더** — `docs/prd/drop-file-share.md` **AC-I1`I3** 을 배포된 SUT 에서: 공유 볼륨에 둔
  파일이 **실물 drop**(`deploy/overlays/e2e/e2e-drop.yaml`)으로 올라가고 같은 보관함이 다시
  공유 볼륨으로 내려온다. 도구 호출은 **공급자 대역의 e2e-tool 지시자**로 실 CLI 가 세션 MCP 에
  낸다(f3 과 같은 진입).
- **CLI 기동 뒤 TokenReview 까지** — 승인을 기다리지 않으므로 f3 보다 짧아도 되지만, **첫 호출의
  CLI 기동은 러너에 따라 길다**.
- **도구 인자** — 도구 인자에는 **이 경로만** 실린다(AC-I1).
- **보관함 확인** — **받는 사람이 쓰는 것과 같은 받기 API**로 묻고, 세션 MCP 를 거치지 않는다.
- **AC-I3 단언** — **승인을 기다린 적이 없다**는 사실(두 호출 모두 대기 마커 없이 끝났다).

### `data-plane/cmd/agent/archive_mtime_test.go`

- **파일 헤더** — 복원된 작업공간이 **동결된 시각을 그대로 갖는다**는 사실(파일·디렉터리, 상태
  트리와 공유 볼륨 양쪽). 과거 시각이 **초 단위**인 것은 **기본 tar 기록자가 그 정밀도로 ModTime
  을 적기 때문**이고 더 잘게 볼 일은 아니다.
- **깊이 우선 순서** — **파일이 먼저, 그다음 디렉터리가 깊은 쪽부터** — 자식을 부모 뒤에 찍으면
  부모가 안 움직이지만, **만들면** 움직인다.
- **심볼릭 링크** — 링크는 찍지 않는다 — **os.Chtimes 가 링크를 따라가** 찍으면 대상의 시각을
  바꾸고, 대상은 자기 아카이브 시각을 그대로 갖는다.


## CI 워크플로 축 — 적용하지 못한 이유 (205줄 · 판정 완료 · 적용 보류)

`.github/workflows/e2e.yml` 56 · `image.yml` 54 · `pr.yml` 33 · `test.yml` 62 = **205줄**은
**필요성 시험을 끝냈고 제거 대상도 정했다**(아래 「제거 대상」). 그러나 **제거를 적용한 커밋을
push 할 수 없다** — 이 작업의 자격증명이 `.github/workflows` 를 건드리는 push 를 GitHub 가
거부한다.

**실측 (2026-12-18 · 대상 레포 `dlddu/session-platform`)**

```
$ git push origin HEAD:refs/heads/reconcile/tbm_session-platform-comment-necessity-rct_20261112-0002-ci-workflow-session-work-slice
 ! [remote rejected] HEAD -> reconcile/... (refusing to allow a GitHub App to create or update workflow `.github/workflows/e2e.yml` without `workflows` permission)
```

**어느 자격증명인가** — MCP `k3s` 의 `github_app_installation_token` 이 `dlddu/session-platform` 에
대해 발급한 **설치 토큰**(요청 권한 `contents: write` · `pull_requests: write`). 그 App 설치의
실제 스코프는 **`contents=write` · `metadata=read` · `pull_requests=write`** 이고 **`workflows` 가
없다**(MCP 서버가 스코프 목록을 그대로 노출한다). `workflows=write` 를 함께 요청하면 서버가
거부한다 — 「the request fits none of this caller's token scopes」.

**선행 조건** — **저장소 소유자(dlddu)가 이 GitHub App 설치에 `workflows` 권한을 부여**하거나,
**`workflows` 스코프를 가진 자격증명으로 push**해야 한다. 그 전까지 이 축의 제거는 적용되지
않으므로 **원장 L 표 #1~#4 의 판정 칸은 `—` 로 남겼다**(제거가 안 갔는데 `완료` 로 두면 게이트가
줄 수와 지문을 어긋난 것으로 본다).

**덧붙이는 사실** — 이 PR 이 지닌 이전 커밋 `3b93ce98` 은 실제로 워크플로 네 파일을 바꾸어
push 한 이력이 있다. 즉 **제약은 저장소가 아니라 자격증명에 붙어 있다** — `workflows` 스코프를
가진 자격증명이면 같은 판정을 그대로 적용할 수 있고, 이 패스 문서의 제거 목록과 유지 목록이 그
근거다.

## 코드 동작은 변하지 않았다

- **비-주석 줄은 한 줄도 바뀌지 않았다** — 이 PR 의 diff 는 **주석 줄 19줄 삭제**와
  원장·패스 문서 갱신뿐이다(`gofmt` 가 지운 것 역시 주석 구분선 한 줄이다).
- `gofmt -l control-plane/` `data-plane/` 은 **빈 출력**이다.
- `go build ./...` 은 rc=0 이고 `go test` 는 건드린 패키지에서 ok 다.

## 남는 것

- **CI 워크플로 축 205줄**(원장 L 表 #1~#4) — **다른 열린 형제 task 가 이미 맡았다**:
  `rct_20261120-0001`(PR #367 · `planned`)이 e2e 56줄 · image 54줄 · pr 33줄 을 `완료` 로,
  `rct_20261112-0001`(PR #339 · `planned`)이 test 62줄을 `완료` 로 올린다.
- **L 표면 미판정 잔여 18851줄 / 414행** — 미판정 행 **전부가** 열린 PR 이 이미 `완료` 로
  올리고 있어 이번 슬라이스가 가져갈 수 있는 미판정 덩어리가 없다(예산 400줄 중 268줄만 가져갈
  수 있었다). 남은 몫은 **감지 단계**가 현재 상태로 다시 정해 새 task 로 잇는다.
- **D 표면 190줄/6행 · E 표면 135줄/47행** — 같은 이유로 열린 PR 이 이미 맡고 있어 **감지 단계**가 잇는다.
