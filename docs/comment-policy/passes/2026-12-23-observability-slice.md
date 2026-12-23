# 관측성 계측 축 주석 필요성 판정 (2026-12-23)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 6행 · **277줄**
(L 277줄)을 필요성 시험으로 닫았다 — **제거 1줄 · 유지 276줄**(지운 자리를 3줄로 다시 껍질만 바꿔
최종 주석 줄은 277줄).

범위는 **관측성 계측 축**이다 — control plane 이 요청 경로에 직접 붙인 분산 추적 계측(W3C 트레이스
컨텍스트 전파 · 경계별 스팬 · OTLP/HTTP JSON 내보내기)과 그 계측을 검증하는 시험, 잔여 pod census
축의 시험, 그리고 data plane 의 회수 관측 축. 같은 모델의 열린 형제 task 의 계획 대조표와 대상 레포의 열린 PR 137건의
변경 파일 목록을 전수 대조해, 이 5행이 어느 형제·PR 과도 겹치지 않음을 확인했다(교집합 0).

## 제거 1줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `data-plane/cmd/agent/monitor_reclaim.go` 회수 클레임 표 머리 주석 | `workReclaimClaimDDL` 이라는 이름과 DDL 의 `uid TEXT PRIMARY KEY` 가 이미 말하는 「파드 UID 하나당 클레임 하나」 재진술 1줄 | ① 해당 코드 — 표 이름과 DDL 의 기본 키가 그 자리에 그대로 있다. 남긴 두 문장은 「버전 10 이전에는 이 행들이 답 신장과 같은 자리에 있었고, 파드의 결과이지 도구의 답이 아니라서 별도 표가 됐다」는 **왜 다른 표냐**의 이유이므로 지우지 않는다. 지운 문장만 떼어 같은 자리를 3줄로 다시 껍질만 바꿨다 |

나머지 276줄에서 「사유를 한 문장으로 댈 수 없는 주석」은 0줄이었다. 지운 줄이 주석 1줄뿐이니
비주석 줄은 **바이트 그대로**다.

## 유지 233줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다. 전부 「지우면 틀린 판단을 하거나 필요한 사실을
확인하는 데 비용이 든다」에 걸린 주석이다 — 코드가 보여 주지 못하는 계약·제약·관측 사실이 여기에
있다.

| 위치 | 왜 남나 |
| --- | --- |
| `control-plane/internal/observability/trace.go` 패키지 주석 | 이 파일이 왜 존재하는지를 실측으로 고정한다 — 2026-12-21 Tempo 트레이스에서 한 `HTTP GET` 스팬이 1.923s(전체 2.286s)를 쓰고 그 아래가 보이지 않아 느린 스토어 조회와 느린 세션 파드를 구분할 수 없었다는 관측 사실이 여기에 있다. 같은 묶음의 「왜 OpenTelemetry SDK 가 아니라 직접 손으로 적는가」는 control plane 이 관측성 벤더 의존을 싣지 않는 결정에서 온 것으로, SDK 를 쓰면 되돌릴 수 없다 |
| 같은 파일의 스팬 규칙 두 줄 | 스팬에 요청 본문과 자격증명이 들어가지 않는다는 규칙과, `traceparent` 가 없는 요청은 트레이스를 새로 열지 않는다는 규칙 — 두 규칙은 스팬이 이 클러스터 밖에도 보존된다는 사실에서 나오고, 없으면 헬스 프로브마다 아무도 요청하지 않은 트레이스가 나가거나 스팬에 본문이 실린다 |
| 같은 파일의 `SpanKind` · `statusError` · `traceFlagSampled` · `traceparentHeader` 정의 부근 | OTLP 스팬 종류가 이 경로의 셋(자체 작업·서버·클라이언트)뿐이라는 사실, 실패하지 않은 스팬을 명시적 OK 가 아니라 **미설정**으로 두는 것이 OTLP 기본값이라는 뜻, `traceparent` 플래그 바이트의 sampled 비트라는 W3C 정의, 그리고 헤더 이름이 W3C Trace Context 규격에 있다는 출처 — 규격이 바뀌면 여기 근거가 없다 |
| 같은 파일의 `SpanExporter` · `Tracer` · `NewTracer` · `Service` 부근 | `SpanExporter` 가 인터페이스인 이유(수집기 없이 트레이서를 시험하기 위해), `NewTracer` 가 nil 엽포터에서 모든 스팬을 no-op 으로 만드는 이유(수집기가 없는 곳에서는 추적을 꺼 두는 방법), 그리고 스팬이 어떤 신원으로 보고되는지 — 이 셋은 코드의 타입 서명에선 보이지 않는 결정이다 |
| 같은 파일의 `Span` · `WithTracer` · `tracerFrom` · `SpanFromContext` · `StartSpan` 부근 | 모든 메서드가 nil 리시버를 견디게 한 이유(계측을 넣을 때 호출 지점마다 가드를 치지 않게 한다), `WithTracer` 가 ctx 에 트레이서를 두는 이유(하위 경계가 생성자 인자 없이 자식 스팬을 만들 수 있어야 한다), `StartSpan` 가 추적할 것이 없으면 nil 을 돌려주는 이유(계측 없는 요청의 비용이 인터페이스 검사 한 번뿐이어야 한다) |
| 같은 파일의 `parentContext` · `newSpan` · `SetName` · `SetAttr` 부근 | 새 자식이 어느 트레이스 아래 매달리는지를 정하는 규칙, `SetName` 이 나중에 서버 스팬의 이름을 라우트 템플릿으로 바꾸는 이유(未经 mux 매칭 전에는 라우트 템플릿을 알 수 없다), `SetAttr` 가 스칼라만 받기 때문에 본문·자격증명이 실수로 수집기에 못 가는 것 — 다는 규칙이지 코드가 말해 주지 않는다 |
| 같은 파일의 `Fail` · `End` · `TraceID` · `Handler` · `statusRecorder` · `Flush` · `Inject` · `ParseTraceparent` 부근 | 실패 스팬의 메시지가 호출자 입력이 아니라 파드·상태·계급만을 담는 이유, **미샘플 스팬도 만들어서 id를 전파**하는 이유(게이트웨이가 한 번 정한 샘플링 결정이 트레이스를 둘로 찢지 않아야 한다), `Handler` 가 서버 스팬을 라우트 패턴으로 다시 이름 붙이는 이유(경로로 이름 붙이면 세션·태스크 id가 스팬 이름에 들어가 무한 카드널리티가 된다), `statusRecorder` 가 Flush 를 통과시켜야 하는 이유(세션 이벤트 스트림은 Flusher 가 아닌 writer 를 500 으로 받는다), `Inject` 가 다음 서비스의 스팬을 이 트레이스 아래 매달아 주는 이유, `ParseTraceparent` 가 버전 00 과 영(零) id 를 거부하는 이유(규격이 무효라고 부르는 것을 부모로 삼으면 조회 불가능한 트레이스에 붙는다) |
| `control-plane/internal/observability/trace_export.go` 패키지 주석 | protobuf 가 아니라 **JSON** 을 고른 이유(모든 수집기가 받는 OTLP 인코딩이고 표준 라이브러리만으로 낼 수 있는 것) — 규격 문서를 인용해 둔 것이 특히 중요하고, 그리고 큐가 **막지 않고 버린다**는 규칙(수집기가 멈추면 요청이 열려 있으면 안 된다 — 스팬은 요청의 측정치이지 요청 자체가 아니다) |
| 같은 파일의 `otlpTracesPath` · `otlpBatchMax` · `otlpBatchInterval` · `otlpQueueDepth` · `otlpExportTimeout` 부근 | 각 상한이 무엇을 지키기 위한 것인지 — 배치 크기와 간격(스팬이 얼마나 기다리고 한 POST 가 얼마나 커지는가), 큐 깊이(초과하면 버리는 것 — 막지 않는 이유와 같은 묶음), POST 시한(느린 수집기가 in-flight export 를 쌓지 못하게 하는 것) |
| 같은 파일의 `OTLPExporter` · `NewOTLPExporter` · `Export` · `Dropped` · `Run` · `drain` · `Shutdown` · `flush` 부근 | 자격증명을 싣지 않는 이유(수집기는 클러스터 안이고 인증을 넣으면 스팬이나 로그에서 토큰이 샐 여지가 생긴다), `Export` 가 절대 막지 않는 이유, `Dropped` 카운터가 있어야 트레이스 뷰가 불완전함을 말할 수 있는 이유, `Run` 이 하나의 고루틴인 이유(수집기가 닫힌 순서대로 배치를 본다), `drain` 이 종료 시점의 것만 비우는 이유(종료 신호 뒤 닫히는 스팬은 이 프로세스가 더 이상 serves 하지 않는 요청 것), `flush` 가 실패한 배치를 재시도하지 않는 이유(재시도가 이미 답하지 않는 수집기 뒤에 큐를 키운다) |
| 같은 파일의 OTLP 인코딩 절 부근 | `otlpAnyValue` 가 스팬이 가질 수 있는 세 형태만 가진 이유와 **나노초를 문자열로** 보내는 이유(OTLP/HTTP JSON 은 64비트 정수를 문자열로 인코딩하고 JSON 숫자는 double 로 읽는 모든 리더에서 나노초 정밀도를 잃는다), `scopeName` 이 이 패키지임을 밝히는 이유 |
| `control-plane/internal/observability/trace_test.go` 파일 머리말 | 시험이 패키지 안쪽에 있는 이유(보호할 성질인 스팬의 부모·이름·속성 집합이 의도적으로 exported 가 아니고, 이를 넓히면 시험 때문에 생산 표면이 나빠진다) |
| 같은 파일의 `TestUntracedRequestStartsNoTrace` · `TestSpansNestUnderTheRouteNamedServerSpan` | 패키지 주석의 규칙을 시험이 그대로 지킨다는 것 — traceparent 없는 요청이 루트를 만들면 헬스 프로브마다 아무도 요청하지 않은 트레이스가 나가고, 서버 스팬 하나가 그 아래 경계들을 감싸는 모양이 아니면 이 패키지가存在的 이유(한 덩어리로 뭉친 스팬)가 그대로다 |
| 같은 파일의 `TestSpanAttributesCarryScalarsOnly` · `TestParseTraceparentRefusesWhatCannotBeLookedUp` · `TestInjectHandsDownstreamTheCurrentSpanAsParent` · `TestTracestateIsCarriedThroughUntouched` | `SetAttr` 의 버리기 규칙(프롬프트·헤더 맵 같은 본문 모양 값이 클러스터 밖에 보존되는 수집기에 가지 않게 하는 것), 조회 불가능한 트레이스에 붙지 않는 이유, 다음 서비스가 서버 스팬이 아니라 **홉의 스팬 id**를 부모로 받아야 하는 이유(같은 요청을 두 트레이스로 나누지 않게), 그리고 벤더 상태를 해석하지 않고 그대로 통과시키는 이유(게이트웨이가 기록한 샘플링 결정이 홉에서 사라지지 않게) |
| 같은 파일의 `TestUnsampledTraceIsPropagatedButNotExported` · `TestServerSpanReportsTheStatusTheHandlerWrote` · `TestFailKeepsTheErrorAndEndExportsOnce` · `TestOTLPJSONEncodesIdsAndNanosAsStrings` · `TestExporterAppendsTheOTLPTracesPath` · `TestExporterDropsInsteadOfBlocking` · `TestRunPostsOneBatchOfOTLPJSON` | 미샘플도 전파하고 내보내기만 건너뛰는 중간 경우, 상태 없이 본문을 쓴 핸들러가 실제로 깨지는 경우, 실패한 경계가 오류 경로와 defer 두 곳에서 끝나 스팬이 두 번 나가 보이는 경우, 64비트 값을 문자열로 보내야 하는 인코딩 계약(따옴표가 그 핵심이라는 설명 포함), 콜렉터 루트 주소를 넣어도 경로가 달라지지 않게 하는 이유, **막지 않는 큐** 규칙(막는 큐는 타임아웃으로 실패해야 한다), 그리고 배치가 결정적으로 비워지는 이유(종료가 마지막 flush 를 기다린다) |
| `control-plane/internal/api/trace_route_test.go` 파일 · 시험 부근 | `tracedWorkManager` 라는 스텁이 있어 시험이 **이 계층이 만드는 스팬 트리만** 재는 이유(스토어·세션 파드가 섞이면 무엇을 잰는지 모른다), `discardSpans` 가 추적만 켜는 시험용 엽포터인 이유, `TestTracedSessionStreamStillFlushes` 가 계측 래퍼가 깨뜨릴 수 있는 유일한 경로를 집는 이유(게이트웨이가 모든 요청에 traceparent 를 붙이므로), `TestTurnsReadSpansAreNamedByRouteNotByPath` 가 OTLP 페이로드에서 재는 이유(수집기가 받는 쪽에서 이름 규칙이 관측된다), 그리고 경로로 이름 붙이면 세션·태스크 id마다 스팬 이름이 생겨 무한 카드널리티가 된다는 것 — 이름 바꾸기의 존재 이유 |
| `control-plane/internal/service/stale_pod_census_test.go` 부근 | census 는 경보가 읽는 값이므로 스위프가 보지 못한 종류도 0 을 말해야 한다(사라진 series 와 멈춘 스위프가 같아 보이고 둘을 구분하는 것이 이 수치의 존재 이유), 그리고 레지스트리 없이도 판정이 같아야 한다는 계약 |
| `data-plane/cmd/agent/monitor_reclaim.go` 회수 클레임 표 머리 주석(지운 1줄을 제외한 나머지) | 이 표가 답 신장과 분리됐다는 버전 이력이 **왜 다른 표냐**의 근거다 — 버전에 따라 답 신장의 키 아래에 섰던 행이 파드의 결과이지 도구의 답이 아니기 때문이라는 사실은 코드로 복원되지 않는다 |
| 같은 파일의 `canReclaim` 머리 주석 | `canReclaim` 이 raw SQL 디버그 스위치를 **보지 않는** 이유 — 부모가 슬롯의 관리자라 raw 로 쓴 행도 믿는다는 결정이지, 조건이 빠진 코드 모양만으로는 누락인지 결정인지 복원되지 않는다 |
| 같은 파일의 커밋 머리 주석 | 클레임을 네트워크 호출 **앞에** 커밋하는 이유 — 크래시나 응답 유실이 되돌릴 수 있는 pending 클레임 하나를 남기고 평범한 라운드는 그 호출을 재발하지 않기 때문이며, 순서를 뒤집으면 중복 전송이 열린다 |
| 같은 파일의 `verifyTaskWorkerTurns` 머리 주석 | 작업자 세션이 만진 작업을 **어떤 기록으로** 찾는가 — 태스크 자신의 세션 id 와 디스패치 기록의 대상, 그리고 퇴역한 수기 관계 목록을 읽지 않게 된 이유(그 목록에만 있는 관계는 슬롯의 사전 검사가 드러낸다). 쿼리만으로는 세 입력의 합집합을 복원할 수 없다 |
| 같은 파일의 보존 의무 검사 · 턴 대조 · 회수 가능성 판정 부근 | 보존 의무가 회수를 막는 규칙을 영수증보다 **먼저** 보는 이유(의무에 대한 거부가 답이기 때문), 나중 배정이 태스크의 현재 SID 를 바꿀 수 있어 **작업자 턴마다** 디스패치 기록과 대조하는 이유, `ended` 와 `responded` 를 따로 읽어야 「이 턴이 아무것도 만들지 않았다」와 「결과가 아직 오지 않았다」를 구분할 수 있는 이유, 그리고 영수증도 답도 없이 끝난 턴을 미보존으로 읽으면 중복 디스패치가 생겨 파드 회수를 영구히 막는다는 사실 |

## 판단이 갈린 것

- **`trace.go` 의 `SpanKind`·`statusError`·`traceFlagSampled` 부근을 남겼다.** `SpanKind` 설명은 이 경로의
  세 종류만 쓴다는 것을 다시 적은 면이 있고, `traceFlagSampled` 는 이름이 말하는 것을 그대로 적은
  면이 있다. 남긴 이유는 두 설명 모두 **규격이 정한 뜻**(OTLP 스팬 종류 · STATUS_CODE_ERROR ·
  W3C 플래그 바이트)에 대한 정본 인용이라 규격이 바뀌면 코드만으로는 알 수 없고, `statusError` 의
  「실패하지 않은 스팬은 미설정」은 OTLP 기본값에 대한 해석이라 정본이 밖에 없다.
- **`trace.go` 의 `Tracer`·`Service` 한 줄짜리 설명을 남겼다.** 필드 이름이 말하는 것을 반복한
  면이 있다. 남긴 이유는 이 두 줄이 각각 **신원 하나**로 수렴한다는 결정(`Tracer` 가 한 서비스
  신원으로 스팬을 만들고 `Service` 가 그 보고 주체다)을 코드에서 확인할 수는 있지만 그 *의사결정*
  을 적은 것이고, 이 축의 스팬이 어느 신원으로 보고되는지는 트레이스 뷰를 읽는 사람이 놓치면
  되돌리기 어려운 오독이다.
- **`monitor_reclaim.go` 의 머리 주석을 지운 뒤 3줄로 다시 껍질만 바꿨다.** 「삭제한다」가 아니라
  「이 문장은 이미 말하는 곳이 있다」를 기록하기 위한 것이고, 남은 두 문장이 이전 버전의 키 이름
  을 함께 말하므로 3줄이 되어야 읽힌다 — 줄 수를 억지로 맞추지 않는다.
- **`trace_export.go` 의 `OTLPExporter`·`NewOTLPExporter`·`Export`·`Dropped`·`Run` 한 줄짜리
  설명을 남겼다.** 함수 이름이 말하는 것을 반복한 면이 있다. 묶어서 보니 이 파일은 「수집기가
  답하지 않으면 버린다」라는 규칙의 구현이고 각 한 줄은 그 규칙의 어느 부분(큐에 넣기·버린 수
  세기·한 고루틴으로 비우기·차단하지 않기)을 붙잡는다 — 묶음으로 남겨야 규칙이 읽힌다.

## 코드 동작은 변하지 않았다

비-주석·비-공백 줄이 판정 전후 **바이트 동일**이다. 지운 것은 주석 문장 1줄뿐이고 실행 경로에
손대지 않았다. `monitor_reclaim.go` 는 주석 1줄을 지우고 같은 자리를 3줄로 다시 껍질만 바꿨다.
이 PR 이 건드리는 파일은 원장 표와 이 패스 파일과 그 Go 파일 하나다.

## 남는 것

**이 슬라이스 밖이다.** 원장 L 표면의 미판정 잔여와 D·E 표면 잔여는 같은 모델의 다음 판정 슬라이스가
definition 「판정 슬라이스」의 크기 규칙(400줄)을 그대로 이어받는다.
