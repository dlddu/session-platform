# 세션 작업 기록 · 어댑터 · 워크 모니터 · API 작업 축 주석 필요성 판정 (2026-12-18)

이번 패스는 정의 「판정 슬라이스」의 규칙대로 **381줄**을 가져왔다 —

- **세션 작업 기록 축 164줄** — `control-plane/internal/session/work.go` 133 · `control-plane/test/e2e_claude_code_6_archive_freeze_test.go` 14 · `control-plane/test/e2e_drop_1_round_trip_test.go` 9 · `data-plane/cmd/agent/archive_mtime_test.go` 8
- **어댑터 소형 축 31줄** — `control-plane/internal/adapter/agent/auto_archive.go` 7 · `control-plane/internal/adapter/checkpointstore/auto_archive_test.go` 4 · `control-plane/internal/adapter/configmap/stored_format_test.go` 8 · `control-plane/internal/adapter/configmap/writes_only_here_test.go` 5 · `control-plane/internal/adapter/k8s/workload_pod_profile_test.go` 7
- **워크 모니터 회차 축 77줄** — `control-plane/internal/adapter/agent/work_monitor_round.go` 27 · `control-plane/internal/api/work_monitor_round.go` 29 · `control-plane/internal/api/work_monitor_test.go` 21
- **API 작업 축 99줄** — `control-plane/internal/api/work.go` 56 · `control-plane/internal/api/work_test.go` 43
- **셸 보안 축 10줄** — `control-plane/internal/adapter/k8s/shell_security.go` 10

**381줄 판정 — 제거 20 · 유지 361.**

원장 **L 表 15개 행**이 이 슬라이스다. 같은 파일이 **E 표**에도 올라온다(`control-plane/internal/api/work.go` · `control-plane/internal/api/work_monitor_test.go` 의 E 행) — 이번에 손댄 줄은 전부 L 표면의 줄머리 주석이라 E 행의 줄 수와 지문은 그대로 두고 **판정 칸도 `—` 로 남겼다**. 이번 패스가 E 표면을 판정했다는 뜻이 아니며, E 표면 잔여는 다른 슬라이스의 몫이다.

**CI 워크플로 축 205줄은 이번 패스에서 제외했다** — 필요성 시험과 제거 대상 결정(제거 27줄)까지는 끝냈지만 **제거를 적용한 커밋을 push 할 권한이 없다**(아래 「CI 워크플로 축 — 적용하지 못한 이유」). 그래서 원장 L 표 #1~#4 의 판정 칸은 `—` 로 남겼다.

## 걷은 것 — 20줄

| 자리 | 원래 주석 | 판정 |
| --- | --- | --- |
| `work.go` 파일 헤더 | 「These replaced the ledger shapes rather than sitting beside them. The ledger page had nowhere to put what the agreed model holds — a task's description and completion criteria, and a turn's instruction, the session's own final answer, the parent's explanation, its question and the artifacts — so a caller that only had it could show that work exists but never the work itself. Keeping both would have meant two shapes for one truth, and the slot's ledger is gone (AC-N10): there is nothing behind the second shape to read.」 | **변경 경위 재진술** — 어떤 모양을 왜 버렸는지는 이 파일의 계약이 아니다. 남긴 첫 문단이 **AC 포인터**(AC-N9·AC-N10)이고 현재 계약은 각 타입의 doc 이 말한다. 제거 |
| `work.go` 패키지 doc 끝 | 줄만 있는 `//` 구분선 한 줄(헤더 문단 바로 뒤) | **장식·구분선** — 위 문단이 걷힌 뒤 **아무것도 나누지 않게** 된 구분선이고 `gofmt` 도 패키지 doc 끝의 빈 줄을 지운다. 제거 |
| `control-plane/internal/adapter/agent/work_monitor_round.go` 경로 상수 | 「monitorRoundPath is the agent's round route.」 | **선언 재진술** — 상수 이름과 필드 이름이 같은 말을 한다. 제거 |
| `control-plane/internal/api/work_monitor_test.go` POST 단언 앞 | 「A read is a GET. A POST to the same path is not this route.」 | **선언 재진술** — 라우트의 메서드 등록과 단언 메시지가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` `listWorkTasks` doc | 「reads one keyset page of the slot's work tasks: the agreed task columns, how many turns each has, its latest turn, and whether it came from the ledger.」 | **선언 재진술** — 응답 구조와 커서 필드가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` `listWorkTurns` doc 머리 | 「reads one keyset page of one task's turns: what a person said, what went to the session doing the work, that session's own answer, the parent's explanation, its question and choices, the artifacts and the times. open=true narrows it to the turns that still need the parent.」 | **선언 재진술** — 응답 구조와 `open` 필터가 같은 말을 한다. 제거 |
| `control-plane/internal/api/work.go` doc 구분선 | 줄만 있는 `//` 구분선 한 줄(지운 문단 바로 아래) | **장식·구분선** — 위 문단이 걷힌 뒤 아무것도 나누지 않게 된 구분선. 제거 |
| `control-plane/internal/adapter/configmap/stored_format_test.go` 픽스처 이름 위 | 「Written by main 83268d2's encodeInto.」 | **커밋 이력 재진술** — 픽스처가 어느 바이트인지는 위 doc 블록이 이미 말하고, 커밋 해시는 git 이력에서 복원된다. 제거 |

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

### `control-plane/internal/adapter/agent/auto_archive.go`

- **`AutoArchiveTargetPath` doc** — 이 경로가 **data-plane 의 같은 리터럴과 같아야 한다**는
  사실이 control-plane 쪽 코드에는 드러나지 않는다(값이 어긋나면 업로드가 404 난다).
- **`SetAutoArchiveTarget` doc** — 넘기는 **헤더가 서명 커버리지 안에 있다**는 사실이
  코드 형태로는 보이지 않아, 헤더를 건드리면 서명 검증이 깨진다.
- **`ClearAutoArchiveTarget` doc** — **스냅샷 커밋 뒤 파드를 회수할 때 URL 을 회수해야**
  자동 아카이브가 생기지 않는다 — 회수와 아카이브 방지 사이의 관계는 호출 순서에서 드러나지
  않는다.

### `control-plane/internal/adapter/checkpointstore/auto_archive_test.go`

- **만료 창** — URL 의 만료가 **서명 절약시간을 넘지 않아야 한다**는 사실(캐시의 `Expires` 가
  실제 만료보다 `credentialsExpiryWindow` 만큼 빠르다)이 코드만으로는 드러나지 않는다.
- **진짜 서명** — **S3 호환 엔드포인트에 대한 path-style 서명**을 만들어야 하고 **체크섬이
  없으면 아카이브 업로드가 맞지 않는다**는 사실 때문에 mock 이 아니라 실제 서명이 필요하다.

### `control-plane/internal/adapter/configmap/stored_format_test.go`

- **픽스처 계약** — 각 픽스처는 **그날 실제로 이미지가 쓴 바이트**이고 **재생성·삭제하지
  않는다**(새 형식은 새 픽스처를 추가한다) — 라운드트립으로는 과거 형식의 깨짐을 못 잡는다.
- **옛 형식 픽스처** — `doubleMemory: true` 가 **옛 이미지의 2등급**을 뜻한다는 대응이 코드에
  없어, 옛 레코드를 읽는 사람이 다른 뜻으로 해석한다.

### `control-plane/internal/adapter/configmap/writes_only_here_test.go`

- **쓰기 계약** — 세션 레코드는 **이 패키지의 Store 를 통해서만** 쓰이며 그래서 모든 쓰기가
  compare-and-swap 과 Lease 를 지난다 — **패키지 밖의 ConfigMap 쓰기**는 store 안쪽 CAS
  검사로는 잡히지 않는다.

### `control-plane/internal/adapter/k8s/workload_pod_profile_test.go`

- **타입 이름을 쓸 수 있는 파일** — 이 패키지에서 **워크로드 타입 이름을 쓸 수 있는 유일한
  파일**이라는 규칙이 코드 형태로는 드러나지 않는다.
- **프로파일 선언 규칙** — 타입마다 다른 것은 **`workloadPodProfiles` 한 곳에** 선언되고 나머지
  코드는 이름으로 비교하지 않으므로, **새 타입은 프로파일 한 줄**로 끝난다.
- **두 목록의 상호 검증** — 카탈로그와 프로파일 목록이 따로 놀면 **프로파일 없는 타입이 배포되거나
  존재하지 않는 타입이 배포된다** — 단언 메시지만으로는 어느 목록이 어긋났는지 드러나지 않는다.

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

### `control-plane/internal/api/work_monitor_round.go`

- **파일 헤더** — **왜 `work/monitor` 아래에 있는지**(AC-N16 의 다른 절반 — 모니터 뷰는 레인이
  지금 무엇을 하는지 말하고 여기는 사람이 결정할 「다시 오는가」를 말한다)와 **왜 PUT 한 verb 인가**
  (두 번 눌러도 토글되지 않아야 한다 — 상태를 말하는 것이지 전환을 시키는 것이 아니다).
- **`monitorRoundManager` doc** — **인터페이스에 넣지 않은 이유** — 넣으면 다른 구현체가 전부
  컴파일 깨진다.
- **`readWorkMonitorRound` doc** — **세션 식별자를 받지 않는 이유** — 답은 경로의 그 세션의 모니터
  레인 하나에 대한 것이고 경로가 그 id 로 스코프된다.
- **`setWorkMonitorRound` doc** — **답이 스케줄러 소유 상태**라는 사실 — 화면이 한 상태만 보여야
  하고, 요청이 주기를 말하지 않았을 때 플랫폼이 고른 주기도 그대로 보인다.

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

### `control-plane/internal/api/work_test.go`

- **픽스처** — **잘라오기 전과 후의 두 상태**(턴 없는 새 작업 · 두 턴이 있는 이식된 작업)를
  대표한다 — 둘을 함께 둬야 전체 경로가 보인다.
- **사람을 기다리는 이식 작업** — 이 픽스처가 **부모의 대기 큐에 드는 상태**라는 사실이 이름에서
  드러나지 않는다.
- **AC-N9 테스트의 이유** — **원장 라우트는 설명도 완료 조건도 담을 수 없다** — 이 테스트가
  「작업이 존재한다」가 아니라 **「작업의 내용을 보여줄 수 있다」**를 검증한다.
- **턴 없는 작업** — **오류가 아니라 정상**이라 처리한다.
- **미기록 설명** — **null 로 말한다**(빈 문자열은 없는 값을 답처럼 보이게 한다).
- **턴의 모든 필드** — **턴의 나열 순서까지 앱에 닿는다** — 순서를 신뢰할 수 있는 근거는 이
  테스트 하나다.
- **턴의 출처** — **출처가 앱까지 전달된다** — 이식된 교환이 이 세션의 글로 보이면 안 된다.
- **`open=true`** — **부모의 큐**다(끝난 턴이 빠진다).
- **커서** — **중복도 누락도 없이 페이지를 돌는다** — 이 경로의 계약이다.
- **빈 페이지와 404** — **없는 id 를 빈 페이지로 답하면** 「아직 아무 일도 없었다」로 읽혀
  잘못된 id 가 드러나지 않는다.
- **거절의 분류** — **페이지 크기·도메인 밖 상태·작업 레코드가 없는 타입·다른 테넌트**가 각각
  어떤 답을 받는지가 라우트만으로 복원되지 않는다.
- **도메인 안의 필터** — **도메인 안의 상태 필터는 답한다**(위 거절과 짝을 이룬다).
- **은퇴한 `blocked`** — **도메인 밖과 같이 거절한다**(옛 필터가 조용히 빈 결과를 내지 않는다).
- **미배정 작업** — **`session_id="none"` 이 미배정을 묻는 방법**이라 코드에서 드러나지 않는다.
- **작업 레코드가 없는 타입** — **어떤 세션 타입이 이 라우트를 쓸 수 없는지**가 오류 코드 대응의
  전제다.
- **읽기가 수동** — **읽기가 쓰기로 바뀌지 않았다** — 세션이 깨어나지 않는 근거다.
- **`before_turn_id`** — **반대쪽 끝에서 읽는다** — 최신 교환을 위로 놓는 화면의 첫 페이지가 한 번의
  호출이고 거기서 되짚으면 중복도 누락도 없다.
- **경계가 없을 때** — **「최신 턴부터」** — 커서가 없는 화면이 하는 첫 호출이다. 응답이 그 사실을
  밝히므로 **오래된 쪽 페이지로 오해할 수 없다**.
- **한 개씩** — **커서가 페이지의 가장 오래된 id 라서** 되짚는 방향이 결정된다(2 다음 1).
- **기본** — **매개변수가 없으면 오래된 쪽**이고 순서를 말하지 않는다 — 부모가 기록을 접는 순서다.
- **최신 쪽에도 `open=true`** — **최신 페이지도 부모의 큐로 좁아진다**.
- **양쪽 경계·음수 경계** — **둘 다 거절한다**.

### `control-plane/internal/adapter/k8s/shell_security.go`

- **`ShellUserID` doc** — 값이 **data-plane/Dockerfile 의 `session` 계정과 같아야 한다** — 안
  같으면 셸이 이름 없는 숫자 uid 로 돈다.
- **`shellSecurityContext` doc** — **루트 파일시스템을 쓰기 가능으로 둔 이유** — 홈은 상태 EmptyDir 에
  있지만 일반 셸 사용이 `/tmp` 와 `/var/tmp` 에 쓰기 때문에, read-only 로 두면 일반 셸이 못 쓴다.
- **`workloadPodSecurityContext` doc** — **fsGroup 이 없으면 복구가 상태 루트를 이름 바꿀 수 없다** —
  EmptyDir 와 복구 대상의 소유자가 셸 사용자 그룹이어야 한다.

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

### 이 축의 제거 대상 (27줄 · 적용 보류)

| `e2e.yml` 파일 헤더 | 「Full-stack e2e against kind-deployed SUTs (deploy/overlays/e2e/): pull the two images image.yml publishes for this PR's head SHA, load them into kind, apply the e2e overlay, then run the Go API suite and the Playwright browser suite against the NodePort-exposed control-plane.」 | **절차 재진술** — 아래 스텝 이름과 `image`·`e2e` 워크플로의 호출 관계가 그 순서를 이미 말한다. 제거 |
| `e2e.yml` 파일 헤더 | 「Reusable workflow — pr.yml calls it for PRs that touch the SUT (control-plane, data-plane, web, deploy/, e2e scripts, Makefile, workflows). It starts beside `image`, not after it: everything up to the image load needs no image, so the pull waits for the tags inside the job and stops early if image.yml fails.」 | **절차·의존성 재진술** — `on: workflow_call` 과 job 그래프가 같은 사실을 말한다. 같은 문단 끝의 **경로 고정 사유는 남겼다**(아래 유지 표). 제거 |
| `e2e.yml` 이미지 적재 스텝 앞 | 「Load the pulled images into kind, apply the overlay, wait for the rollouts, and poll the SUT at http://localhost:8080 (host :8080 -> node :30080 via the extraPortMapping). No port-forward needed.」 | **절차 재진술** — 스텝 이름과 `extraPortMapping` 이 이미 그 일을 말한다. 제거 |
| `image.yml` 파일 헤더 | 「이미지 발행(ghcr) → 운영 매니페스트 pin(`deploy` 브랜치로 발행).」 | **선언 재진술** — 파일 이름과 job 이름이 같은 말을 한다. 제거 |
| `image.yml` 파일 헤더 | 「ghcr.io/dlddu/session-platform:`<sha>` control-plane (Go API + 내장 SPA, control-plane/Dockerfile)」·「ghcr.io/dlddu/session-platform-data-plane:`<sha>` data plane agent (data-plane/Dockerfile)」 | **선언 재진술** — build matrix 의 image 이름과 job 이름이 같은 일을 말한다. 제거 |
| `image.yml` pin 잡 | 「matrix 의 모든 leg 를 기다린다: 모든 이미지가 존재해야 어느 하나라도 고정한다.」 | **절차 재진술** — `needs` 가 기다림을 말하고, 핀 대상 목록이 두 이미지를 든다. 제거 |
| `image.yml` pin 잡 | 「main 푸시에서만. PR 은 이미지를 `<head sha>` 로 올려두기만 하고(e2e·프리뷰가 그 태그를 쓴다) 운영 매니페스트는 건드리지 않는다.」 | **조건 재진술** — `if` 조건과 job 분기가 같은 사실을 말한다. 제거 |
| `image.yml` pin 잡 | 「이 job 만 `deploy` 브랜치에 push 한다. 워크플로 기본값은 contents: read 유지.」 | **절차 재진술** — `permissions` 과 `if` 가 말한다. 제거 |
| `pr.yml` 파일 헤더 | 잡 흐름도(「changes ──┬─ test → test.yml … └─ e2e → e2e.yml …」) | **절차 재진술** — `needs` 그래프가 그 도형을 말한다. 제거 |
| `pr.yml` concurrency 앞 | 「PR 에 새 push 가 오면 이전 실행을 취소한다.」 | **절차 재진술** — `concurrency` 의 취소 설정이 말한다. 제거 |
| `test.yml` 첫 줄 | 「pr.yml 에서만 호출된다(단독 트리거 없음). 트리거와 단일 필수 체크(`pr-gate`)는 pr.yml 에 있다.」 | **절차 재진술** — `on: workflow_call` 이 단독 트리거 없음을 말하고, 필수 체크 이름은 `pr.yml` 이 가리키면 된다. 제거 |
| `test.yml` 마지막 | 「node:test 러너. 실패 시 어느 규칙의 어느 단계인지 메시지에 나온다.」 | **도구 재진술** — `node --test` 의 기본 출력 계약이지 이 파일만의 사실이 아니다. 제거 |

### 이 축의 유지 목록 (판정 근거 · 적용 보류)

### `.github/workflows/e2e.yml`

- **헤더의 경로 고정 사유** — 이 파일이 이 경로에 남아 있어야 하는 이유는 **레포 밖의 두 검사기가
  이 경로를 스캔하기 때문**이고(충실도 허용목록 검사·정합성 모델), 그 사실은 워크플로 안에서
  복원되지 않는다.
- **매트릭스 배치 문단** — shard 마다 **자기 kind SUT 를 따로** 두는 이유는 일부 테스트가
  「세션당 파드 하나」같은 **클러스터 전역 불변식**을 단언하기 때문에이고, API 묶음이
  직렬 대기하는 이유는 그 테스트들이 타이밍을 재기 때문이라 병렬화가 불가능하다.
- **벽시계 노트** — 러너가 arm64 인 것은 **게시된 이미지가 arm64 바이트**라서이고, 브라우저
  설치의 apt 단계가 러너 미러에서 **25MB 를 40kB/s 로 받는** 것은 **관측된 사실**이라 겹쳐
  돌리는 것으로 숨긴다.
- **kind 선행 스텝** — `--wait for Ready` 가 없는 이유는 **이미지 적재가 노드의 containerd 만
  필요**하고 rollout 대기는 `make e2e-up` 이 따로 하며, `cluster_name` 이 설정에서 오기 때문에
  `make e2e-up` 이 클러스터를 재생성하지 않는다.
- **브라우저 설치 선행** — 러너는 **job 이 끝날 때만** 고아 프로세스를 거두므로, 브라우저
  스텝이 뒤에 와야 하는 대로 **다음 스텝에서 회수**할 수 있다.
- **이미지 pull 대기** — `make e2e-up` 이 **로컬 빌드와 여기(게시된 바이트) 두 경우에 같은 뜻**을
  갖게 하려면 로컬 태그로 적재해야 하고, 아직 없는 태그는 image.yml 이 발행할 때까지 재시도한다.
- **`-timeout` 명시** — go 의 기본 10분은 **패키지마다**라, 한 패키지가 테스트당 파드를 만드는
  이 묶음에는 안전 상한이 아니다. claude-code 테스트가 **차가운 CLI 호출**을 더 얹으므로 30m
  이 「멈춘 묶음」과 「느린 러너」를 구분한다.


### `.github/workflows/image.yml`

- **SHA 태그 하나만 발행** — `latest` 도 롤링 태그도 없는 이유는 **운영이 어느 커밋을 도는지
  deploy 브랜치와 그 끝 커밋의 Source-Commit 트레일러만 보면 되기 때문**이고, 태그가 불변이면
  `imagePullPolicy` 기본값(IfNotPresent)이 그대로 옳다.
- **트리거 문단** — main push 가 단독 실행하는 이유는 **테스트가 PR 에서 이미 통과했다는
  전제**이고, PR 호출 쪽에 경로 필터가 없는 이유는 **프리뷰가 PR head SHA 태그를 참조**하므로
  문서만 고친 PR 에도 그 SHA 의 이미지가 있어야 한다.
- **경로 필터 문단** — 필터가 운영 매니페스트에 닿는 머지만 고르는 이유는 **이미지 내용과
  운영 매니페스트만 새 SHA 로 갈아끼워야** 파드가 다시 뜨기 때문이다. 문서·e2e 하네스만 바뀐
  머지는 운영을 건드리지 않는다.
- **경로 필터 순서** — **마지막으로 매칭된 패턴이 이긴다**는 필터의 해석 규칙이라 파일에 적어 둔다.
- **동시성 그룹** — 호출자와 이름이 겹치면 서로의 실행을 잡아먹기 때문에 접두사를 다르게 하고,
  main 에서 이전 실행을 취소하는 것은 **늦게 끝난 옛 실행의 pin 이 조상 판정을 막기 때문**이다.
- **PR 체크아웃** — PR 에서는 기본 체크아웃이 `refs/pull/N/merge` 라 **태그와 이미지가 어긋나**,
  태그가 가리키는 커밋을 그대로 빌드한다.
- **cache-scope** — 예전 `ci.yml` 의 이름을 잇는 값이라, **바꾸면 첫 실행이 캐시 없이 빌드**한다.
- **provenance 를 켜지 않는 이유** — 켜면 manifest list 가 붙어 **e2e 의 pull → `kind load
  docker-image` 경로와 노드 pull 경로가 갈라**진다.
- **deploy 부모 커밋** — deploy 부모는 **main 의 HEAD 가 아니라 방금 빌드한 커밋**이고, 전체
  히스토리는 아래 조상 판정에 쓴다.
- **핀할 자리 찾기** — 고칠 자리는 **deploy/base/deployment.yaml 의 컨테이너 image 줄**과
  `DATA_PLANE_*_IMAGE` env 값이고, **파일 대신 패턴으로** deploy 전체에서 참조를 찾으므로
  매니페스트가 늘거나 참조가 새 자리에 생겨도 빠짐없이 고정된다. 패턴이 이름 바로 뒤에 콜론을
  요구하므로 `session-platform:` 이 `session-platform-data-plane:` 을 잡지 않는다.
- **고정 확인** — sed 가 조용히 빗나가지 않았는지 **개수를 못박지 않고 「고정되지 않은 참조
  0개」**로 본다.
- **deploy force-push** — main 은 ruleset(required status check)으로 보호되어 봇이 직접
  커밋할 수 없고, 대신 **「main@SHA + 고정 커밋 하나」**를 force-push 한다. 기본 GITHUB_TOKEN
  의 push 는 새 워크플로를 트리거하지 않고 어떤 워크플로도 deploy 푸시에 걸려 있지 않으므로
  **재귀가 없다**.
- **늦게 끝난 실행** — deploy 끝 커밋의 Source-Commit 트레일러가 이 SHA 의 후손이면 이미 앞서
  있으니 건너뛴다. **롤백은 main 에 revert PR 을 올리는 것**이라 그 머지가 새 SHA 로 다시
  여기를 탄다.
- **lease** — lease 로 **「읽은 뒤 누가 먼저 밀었으면」** 실패시킨다(old 가 비면 = 브랜치가
  없어야 함).


### `.github/workflows/pr.yml`

- **단일 진입점** — 브랜치 보호(main ruleset)가 요구하는 이 워크플로의 체크는 **`pr-gate` 하나**다.
- **e2e 가 `needs: image` 를 기다리지 않는 이유** — kind 생성과 fixture 빌드는 **이미지가
  필요 없어** 발행과 겹쳐 돌고, 태그는 job 안에서 기다린다(image 가 실패하면 그 대기도 실패로
  끝난다). e2e 는 **레지스트리에 올라간 바로 그 이미지**를 pull 해 쓰므로 테스트한 것과
  배포되는 것이 같은 바이트다.
- **PR 에서만** — main push 에서는 테스트를 다시 돌리지 않는다. **main 에 들어오는 커밋은
  이미 PR 에서 `pr-gate` 를 통과**했다. 수동 전체 실행은 PR 을 다시 열거나 빈 커밋을 올린다.
- **경로 필터 위치** — 필터는 워크플로 트리거가 아니라 `changes` 잡이 판정하므로, 해당 없는 잡은
  「실행 안 됨」이 아니라 **skipped 로 남고 `pr-gate` 가 그 skipped 를 판정에 넣는다**.
- **체크 추가** — job 을 만들거나(또는 workflow_call 파일을 불러) `pr-gate.needs` 에 넣는다.
  **브랜치 보호 설정은 건드리지 않는다.**
- **Playwright 태그** — journey 잡의 컨테이너 태그를 **하네스 락파일**에서 읽는다. 손으로 박아
  두면 의존성 갱신 때 브라우저 빌드와 라이브러리 버전이 **조용히 어긋난다**.
- **호출되는 쪽 권한 상한** — GitHub 는 실행 전에 호출되는 워크플로의 **모든 job 권한을 검증**한다.
  pin job 은 PR 에서 조건상 skip 되지만 `contents: write` 를 선언하므로 **호출하는 쪽 상한도 그만큼
  열어야** 한다. image.yml 은 자기 기본값을 `contents: read` 로 다시 좁힌다.
- **`pr-gate` job** — **`if: always()` 를 빼면 안 된다**: 선행 job 이 실패하면 이 job 은 기본적으로
  skipped 가 되고, **GitHub 는 skipped 인 required check 를 통과로 친다** — 게이트가 가장 필요한
  순간에 열린다. 그래서 항상 돌리고, 선행 job 이 하나라도 success 가 아니면 실패한다. 예외는
  경로 필터가 끈 e2e 하나뿐이다.


### `.github/workflows/test.yml`

- **호출 구조** — 이미지가 필요 없는 검사 전부(문서↔코드 게이트·lint·unit·in-process 통합
  하네스·envtest·여정 프로토타입)가 여기 있고, **이미지를 쓰는 kind e2e 는 `e2e.yml`** 이다
  (그 경로를 충실도 스크립트와 정합성 모델이 스캔하므로 이 파일에 합치지 않는다). 이 파일은
  `image` 를 기다리지 않고 PR 이 열리자마자 돈다.
- **PR head SHA 검사** — `sha` 는 PR head SHA 다. **기본 체크아웃(refs/pull/N/merge)이 아니라
  이미지 태그와 같은 커밋**을 검사한다.
- **문서 게이트를 한 잡에** — python3 표준 라이브러리·sh 만으로 도는 게이트들을 한 잡에 모았고,
  각각 수 초짜리라 **잡 넷을 띄우는 러너 기동 비용이 본 작업보다 컸다**. 한 게이트가 실패해도
  나머지가 모두 판정을 내도록 뒤 스텝은 `!cancelled()` 로 돈다.
- **e2e 를 vet 이 보는 이유** — e2e 묶음은 `e2e` 빌드 태그 뒤에 있어 위 vet 이 **컴파일하지
  않는다** — 깨진 e2e 파일을 잡는 건 클러스터가 필요한 잡뿐이다. 여기서 vet 하면 모든 PR 이
  타입체크한다.
- **in-process 하네스** — API 핸들러를 **인메모리 스텁 어댑터** 위에 올려 **외부 인프라 없이**
  매 PR 에 돈다. 배포된 kind-SUT 판은 `e2e.yml` 에 있다.
- **envtest** — 실제 kube-apiserver·etcd 충돌 묶음(AC-C1 단일 승자)은 **격리된 하위 모듈**에
  있고 controller-runtime/envtest 도 거기만 있어 주 모듈은 **런타임 의존성을 얻지 않는다**.
- **ENVTEST_K8S_VERSION** — setup-envtest 가 받는 apiserver/etcd 바이너리는 이 값으로 고정되므로
  그 값을 키로 캐시한다. 히트하면 `setup-envtest use` 가 **다운로드 없이 경로만** 돌려준다.
- **여정 게이트** — 여정↔페이지·단계 집합 같은 구조는 **파일을 읽어 셀 수 있지만**, 「버튼이
  실제로 다음 단계로 데려가는가」·「입력이 진짜 입력인가」·「정상 경로 밖 상태에 도달하는가」는
  **DOM 을 굴려야** 알 수 있다. **판정 기준만 있고 집행이 없으면 그 기준은 조용히 썩는다.**
- **공식 Playwright 이미지** — 러너에서 `playwright install --with-deps` 를 하면 apt 미러가 25MB 를
  42kB/s 로 내려 **10분씩** 걸리는 일이 잦았다(브라우저·시스템 의존성이 이미지에 들어 있다).
  태그는 `pr.yml` `changes` 잡이 락파일에서 읽은 버전이다.
- **tools/ 분리** — `tools/` 는 **제품 코드가 아니라 문서 게이트 전용 하네스**라 web/ 과 의존성을
  나눈다. 락파일을 커밋해 두었으므로 ci 로 고정 설치한다.


## 코드 동작은 변하지 않았다

- **비-주석 줄은 한 줄도 바뀌지 않았다** — 이 PR 의 diff 는 **주석 줄 20줄 삭제**와
  원장·패스 문서 갱신뿐이다(`gofmt` 가 지운 것 역시 주석 구분선 한 줄이다).
- `gofmt -l control-plane/` `data-plane/` 은 **빈 출력**이다.
- `go build ./...` 은 rc=0 이고 `go test` 는 건드린 패키지에서 ok 다.

## 남는 것

- **CI 워크플로 축 205줄** — 판정은 끝났고 적용만 보류다(위 「적용하지 못한 이유」).
- **D 표면 190줄/6행 · E 표면 135줄/48행** — 이번 슬라이스에 이 표면의 행이 없다. 정의
  「판정 슬라이스」의 크기 규칙이 정한 다음 덩어리로 **감지 단계**가 잇는다.
- **L 표면 미판정 잔여 17725줄 / 372행** — 같은 규칙의 다음 덩어리로 **감지 단계**가 잇는다
  (예산 400줄 중 381줄을 가져갔고, 다음 덩어리인 `control-plane/internal/api/work_request_test.go`
  70줄이 남은 19줄 예산을 넘는다).
- 이번 패스가 건드린 **`.github/workflows/e2e.yml` · `.github/workflows/pr.yml` 의 E 행**은
  **그대로 `—`** 다 — 이번 패스는 L 표면만 판정했다.
