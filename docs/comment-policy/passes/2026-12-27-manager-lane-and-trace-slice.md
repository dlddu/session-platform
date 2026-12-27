# 2026-12-27 주석 필요성 판정 패스 — 매니저 레인 · K3s MCP 모니터 표면 · 관측 트레이스 슬라이스

## 범위

원장 L 표면 4행 / 주석 400줄 (제거 3 · 유지 397).

정의 「판정 슬라이스」 의 400줄 예산을 정확히 채웠다. 선택 기준은 (1) 열린 PR 139건의 변경 파일과
한 파일도 겹치지 않는 원장 행이고 (2) 「수동 승인 케이스」 MA1~MA6 경로에 닿지 않는 행이다.
(1)·(2) 둘 다 만족하는 행 가운데 예산 400줄을 정확히 채우는 조합을 골랐다.

| 원장 행 | 파일 | 판정 전 주석 줄 | 판정 후 | 지문(판정 후) |
| --- | --- | ---: | ---: | --- |
| L #232 | `data-plane/cmd/agent/manager_lane.go` | 186 | 186 | `df1367f8af76` |
| L #226 | `data-plane/cmd/agent/k3s_mcp_monitor_surface.go` | 100 | 100 | `b3c63817a591` |
| L #84 | `control-plane/internal/observability/trace.go` | 93 | 91 | `1d826e463e68` |
| L #74 | `control-plane/internal/api/trace_route_test.go` | 21 | 20 | `691f6681107c` |

## 유지 목록 (필요 사유 한 문장)

### `data-plane/cmd/agent/manager_lane.go`

| # | 주석 묶음 | 필요 사유 |
| --- | --- | --- |
| 1 | 패키지 주석 — 매니저 파드가 두 레인(부모·모니터)을 두는 이유 | 한 턴이 직렬이라 사람에게 답하는 일과 백그라운드 작업을 한 대화에서 함께 못 한다는 계약을 말해 준다 — 이 파일의 모든 설계가 여기서 나온 분기다. |
| 2 | 패키지 주석 — 한 파드가 두 세션보다 나은 이유 | 슬롯 DB·로그인·아카이브가 파드 단위 계약이라 세션을 둘로 나누면 두 쓰기자가 한 파일을 두고 싸운다는 판단의 근거다. |
| 3 | `managerMonitorLaneEnv` · `managerMonitorStateDirEnv` | 이 환경 변수 이름이 control plane의 대응 상수와 짝을 이뤄야 하는 이중 등록 지점이다 — 한쪽만 고치면 다른 쪽과 어긋나 사람에게 아무 말 없이 단일 레인 매니저로 보이는 실패가 된다. |
| 4 | `managerLanePathPrefix` | 모니터 레인의 대화 주소가 부모 레인의 기존 경로와 겹치지 않아야 이 레포를 처음 쓰던 클라이언트가 그대로 사람 채팅을 talking 하게 되는 계약이다. |
| 5 | `agentLanesPath` | 어느 레인이 떴는지를 pod 자신이 답해야 control plane이 설정으로 조립해 없는 레인을 선언하는 일이 생기지 않는다. |
| 6 | `otherLane` | 레인이 둘뿐이라 「다른 레인」 이 주소 지정 방식 전체라는 사실 — 호출자가 조준할 다른 대상이 없다는 근거다. |
| 7 | `workCaller` | 호출 주체(레인·인카르네이션)가 인자가 아니라 설정으로만 정해진다는 계약이다 — 모델이 스스로 이름으로 다른 레인인 척할 수 없게 하는 값이다. |
| 8 | `laneMCPPath` | 주소에 이 실행의 인카르네이션이 들어가야 재시작이 주소를 바꿔 서버가 두 실행을 가를 수 있다는 것을 말해 준다. |
| 9 | `laneCallerFromPath` | 이 접두사의 주소가 아니면 옆 라우트에 넘기고 깨진 형식은 이름으로 거부한다는 규칙이다 — 뒤 핸들러로 흘려 잘못된 호출 주체를 허용하지 않게 한다. |
| 10 | `managerLanePaths` | 레인이 답하는 경로의 목록이다 — Pod·슬롯 단위의 일(checkpoint·restore·플러그인 갱신)을 레인 주소로 두 번 ways로 하지 않게 하는 경계다. |
| 11 | 큐·프롬프트·플러그인 갱신 경로 주석 | 인턴 레인의 플러그인 갱신은 「실행 중인 턴」 아래에서만 되고 갱신 대상은 호출한 레인의 HOME이라는 규칙이다 — 사람 채팅이 한가할 때 갱신이 거부되는 이유를 말해 준다. |
| 12 | `managerLane` · `role` | 단일 레인 매너저에서는 `role` 이 빈 값이라는 뜻이라 값의 의미를 못 읽는 사람이 없는 아니다. |
| 13 | `managerPairEnabled` | 한 번 읽어 pod의 수명 전체에 고정한다는 규칙이다 — 나중에 생긴 레인에는 사람 채팅이 아무것도 넘긴 적이 없어 빈 레인이 되는 실패를 막는다. |
| 14 | `managerPairEnabled` — 오타는 꺼짐이 아니라 오류 | opt-in 값을 오타내면 「짝 없는 매니저」 로 보일 수 있다는 이유다 — 그 상태는 짝 있는 매니저와 구별되지 않는다. |
| 15 | `managerPairOptIn` | opt-in 값만 떼어 읽는 이유다 — 두 opt-in이 어긋나면 «한쪽만 있는» 상태가 「둘 다 있는」 상태처럼 보여 회수 대상이 사라진다. |
| 16 | `managerMonitorStateDir` | 모니터 상태 트리를 아카이브 밖에 두는 이유다 — 부모의 스냅샷이 모니터의 대화물을 끌고 가지 않아야 스냅샷이 부모 아카이브와 모순되지 않는다. |
| 17 | `newLaneIncarnation` | 인카르네이션이 카운터나 시각이 아닌 무작위인 이유다 — DB는 두 실행을 가르기만 하면 되고 카운터는 재시작을 넘어 살아남을 자리가 필요해진다. |
| 18 | `errNotALaneDBURL` | lane 주소를 파생할 수 없는 주소는 추측하지 않고 거부한다는 규칙이다. |
| 19 | `managerWorkDBLaneMCPURL` | 역할이 주소 안에 박혀 있는 이유다 — 관리형 설정이 매 부팅마다 다시 쓰이므로 다른 레인이나 옛 실행인 척할 수 없다. |
| 20 | `withManagerMonitorLane` | 새 리스너를 만들지 않고 같은 포트의 `/monitor` 아래에 붙이는 이유다 — pod의 네트워크 경계가 그대로 유지된다. |
| 21 | `withManagerMonitorLane` — 접두사 밖 경로 거부 | 부모의 대화로 흘러 답하는 것이 이 쌍의 존재 이유를 무너뜨리므로 이름으로 거부한다는 규칙이다. |
| 22 | `laneView` · `serveManagerLanes` | pod의 것이 아니라 레인의 것인 답을 돌려주는 이유다 — 한 레인에게 물으면 답이 물은 쪽에 따라 달라진다. |
| 23 | `pairManagerLanes` | 짝을 정하는 시점이 두 레인이 만들어진 뒤·서빙 전인 이유다 — 그 창에 들어온 갱신이 한 HOME만 갱신하고 성공으로 보고하는 일이 생기지 않는다. |

### `data-plane/cmd/agent/k3s_mcp_monitor_surface.go`

| # | 주석 묶음 | 필요 사유 |
| --- | --- | --- |
| 24 | 패키지 주석 — 무인 모니터 레인의 표면을 좁히는 이유 | codex는 자기 도구 호출을 자동 승인하므로 K3s MCP의 승인 게이트가 사람과 에이전트 사이의 유일한 지점이다 — 무인 레인이 게이트를 두드리면 아무도 부른 적 없는 승인 요청이 일어난다. |
| 25 | 패키지 주석 — 항상 게이트가 걸린 도구와 인자별 게이트 도구의 처리 차이 | tools/list 는 도구를 감출 수 있어도 인자 하나를 감출 수는 없기 때문에 두 처리 방식이 갈리는 근거다 — Pod 상태·로그·롤아웃 관찰이 몫이 여기서 사라진다. |
| 26 | `k3sMCPMonitorDeniedTools` | 항상 승인이 필요한 도구만 목록에 든 이유다 — resource_proxy 는 GET 까지 모두 게이트 대상이라 인자별 목록이 아니라 통째로 목록에 든다. |
| 27 | `k3sMCPMonitorKindGatedTools` | 종류별로만 게이트가 걸리는 읽기 목록이다 — 모니터가 Pod 상태를 보고 컨테이너 로그를 읽고 롤아웃을 기다리는 통로다. |
| 28 | `k3sMCPMonitorSensitiveKinds` | 서버의 민감 목록을 복사하지 않고 이 레인 자신의 규칙으로 둔 이유다 — 서버가 나중에 게이트를 넓혀도 이 줄이 거짓이 되지 않는다. |
| 29 | `maxK3SMCPListResponse` | tools/list 응답을 이만큼만 버퍼하는 이유다 — 목록이 아닌 큰 응답을 끝까지 모으면 필터가 자사 안에서 자라난다. |
| 30 | `narrowK3SMCPToMonitor` | 파싱되지 않는 본문을 전달하지 않고 거부하는 이유다 — 앞의 도구 정책 필터와 같은 선택이고, 위쪽이 무엇으로 만들지 모를 것을 그대로 넘기지 않는다. |
| 31 | 배치 전체 거부 | 한 HTTP 응답이 배치의 한 메시지만 거부할 수 없어 전체를 거부한다는 규칙이다 — 앞의 도구 정책 필터와 같은 선택이다. |
| 32 | `k3sMCPMonitorRefusal` | 빈 이름은 tools/call 이 아니라는 뜻이라 거부가 아니라 「그것이 아니다」 를 구별한다는 규칙이다. |
| 33 | `k3sMCPCalledKind` | 읽을 수 없는 인자를 없는 종류와 합치지 않는 이유다 — 둘을 합치면 깨진 호출이 의도된 통과처럼 조용히 보인다. |
| 34 | `k3sMCPListFilter` | 목록 응답을 버퍼해 좁힌 이름부터 빼는 이유다 — flush 를 그대로 통과시키지 않는 것은 실측 응답을 봐야 필터가 맞기 때문이다. |

### `control-plane/internal/observability/trace.go`

| # | 주석 묶음 | 필요 사유 |
| --- | --- | --- |
| 35 | 패키지 주석 — 이 파일이 답하려는 질문 | 2026-12-21 Tempo 트레이스 실측(스크린 1.923s 중 1.923s 가 이 API의 한 스팬 안에 있었음)이 계측의 출발점이다 — 관측 사실이라 주석이 유일한 근거다. |
| 36 | 패키지 주석 — SDK 를 쓰지 않는 이유 | control plane 이 관측 벤더 의존을 싣지 않는다는 같은 이유(지표도 직접 노출)를 든다 — 의존성 선택의 근거다. |
| 37 | 패키지 주석 — 스팬에 요청 본문·자격증명을 싣지 않는 규칙 | 이 스팬은 이 클러스터 밖에서도 보관되므로 무엇을 넣지 않는지가 규칙이다. |
| 38 | 패키지 주석 — traceparent 없는 요청은 추적을 시작하지 않는 규칙 | 여기서 만드는 span은 누군가의 추적을 이어 가는 것이지 새 루트를 만드는 것이 아니다 — 매 헬스 프로브마다 아무도 요청하지 않은 트레이스를 내보내는 것을 막는다. |
| 39 | `SpanKind` · `statusError` | OTLP 규약의 어느 값에 대응하는지 정한다 — 실패 없이 끝난 span을 OK 로 표기하지 않는 것이 OTLP 기본값이라 그대로 따른다. |
| 40 | `traceparentHeader` · `tracestateHeader` | W3C 트레이스 컨텍스트 헤더이며 앞단 게이트웨이가 두 개를 붙인다는 사실이다 — 관측 사실이라 코드만으로는 알 수 없다. |
| 41 | `SpanExporter` | 인터페이스인 이유다 — 수집기 없이 트레이서를 시험할 수 있어야 한다. |
| 42 | `Tracer` · `NewTracer` | nil exporter 면 모든 span 이 no-op 이라는 규칙이다 — 수집기가 없는 곳에 계측이 켜지는 것을 막는다. |
| 43 | `traceContext` · `Span` | 모든 메서드가 nil 수신자를 견디는 이유다 — 계측을 넣는 쪽이 없는 요청과 수집기 없는 프로세스를 따로 가드하지 않게 한다. |
| 44 | `WithTracer` · `SpanFromContext` | 자식 span 이 만들 ctx 를 들고 다니는 경로다 — 생성자 인자를 받지 않는 아래 경계들도 같은 ctx 에서 span 을 뽑아야 한다. |
| 45 | `StartSpan` · `parentContext` · `newSpan` | 이어 갈 trace 가 없으면 nil 을 돌려주는 이유다 — 계측 비용이 인터페이스 검사 한 번으로 끝나야 하는 이유가 여기에 있다. |
| 46 | `SetName` | 서버 span 은 mux 가 라우트를 맞추기 전에 열리므로 끝날 수 있는 이름(라우트 템플릿)만 안에서 알 수 있다는 이유다. |
| 47 | `SetAttr` | 문자열·정수·bool 만 싣고 나머지는 버리는 이유다 — 본문이나 자격증명을 담은 구조체가 실수로 수집기에 닿지 않게 한다. |
| 48 | `Fail` | 오류 메시지에 호출자 입력이 없다는 사실이 근거다 — 이 경로의 오류는 pod·상태·클래스만 이름 붙여 만들어진다. |
| 49 | `End` | span 을 닫고 샘플링된 것만 내보내는 규칙이다. |

### `control-plane/internal/api/trace_route_test.go`

| # | 주석 묶음 | 필요 사유 |
| --- | --- | --- |
| 50 | `tracedWorkManager` | 인프라 없이 한 턴 조회만 답하는 시험용 대역이다 — 이 시험이 재는 것은 이 계층이 만든 span 트리뿐이고 스토어나 세션 pod 의 기여는 없다. |
| 51 | `TestTracedSessionStreamStillFlushes` | 계측이 부수적으로 깨뜨릴 수 있는 유일한 경로다 — Flush 가 아닌 writer 에 대한 500 응답과 게이트웨이가 붙이는 traceparent 의 조합이다. |
| 52 | `TestTurnsReadSpansAreNamedByRouteNotByPath` | 경로로 이름 매기면 세션·태스크 id 마다 span 이 늘어 무한해지므로 라우트 패턴으로 이름 매긴 이유다 — 계측 자체의 목적이 여기서 온다. |
| 53 | Shutdown 대기 · 페이로드를 맵으로 디코딩 | flush 가 끝나야 배치가 와이어에 오르고 OTLP 인코더의 계약은 다른 패키지에서 검증된다는 두 사실이다 — 여기서 같은 계약을 다시 묶지 않는 이유다. |

## 제거 목록

| # | 위치 | 제거한 주석 | 사유 |
| --- | --- | --- | --- |
| 1 | `control-plane/internal/observability/trace.go` — `Tracer.Service` getter | `// Service is the identity this tracer's spans are reported under.` | 선언 재진술이다 — `func (t *Tracer) Service() string { return t.service }` 가 같은 말을 한다. |
| 2 | `control-plane/internal/observability/trace.go` — `tracerFrom` | `// tracerFrom reads the tracer ctx carries, if any.` | 선언 재진술이다 — `ctx.Value(tracerKey{}).(*Tracer)` 와 타입 단정이 「없으면 nil」 을 이미 말해 준다. |
| 3 | `control-plane/internal/api/trace_route_test.go` — `discardSpans` | `// discardSpans is an exporter for a test that only needs tracing switched on.` | 선언 재진술이다 — 타입 이름과 `Export` 의 빈 구현이 같은 말을 한다. |

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- `python3 scripts/check-docs-hub.py` — rc=0 (새 패스 파일이 허브에서 보인다).
- 주석 3줄을 지웠고 코드는 한 줄도 바꾸지 않았다 — 제거한 3줄은 모두 Go doc 주석이라 실행 결과가 변하지 않는다.
