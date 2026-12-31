# 2026-12-26 판정 패스 — claude-code 러너 테스트 축

- **범위**: `data-plane/claude-runner/runner.test.mjs` (L 표면) — 판정 대상 주석 30줄
- **결과**: **30줄 판정 — 제거 3 · 유지 30**
- **원장 행**: `docs/comment-policy/ledger.md` 의 L 표 `data-plane/claude-runner/runner.test.mjs` 행 (판정 칸 `—` → `완료`)

## 제거 목록

사유를 한 문장으로 댈 수 없어 지운 주석. 같은 내용을 이미 말하는 곳을 함께 적는다.

- `approvalHookDecision` 테스트의 「정책이 허용하는 호출만 사람에게 간다」 안내 문장 — 바로 뒤의 `for` 반복문과 그 안의 단언이 같은 말을 이미 한다(허용 목록의 경계는 코드가 아니라 단언이 담고 있다).
- `approvalHookDecision` 테스트의 「승인을 고르지 않은 턴에서는 어떤 도구도 훅의 몫이 아니다」 구역 안내 문장 — 바로 뒤의 반복문이 같은 단언을 이미 한다.
- `queryOptions` 훅 회귀 테스트의 「훅은 승인을 고른 턴에만 붙는다」 구역 안내 문장 — 바로 뒤 테스트 이름(`queryOptions carries hooks only for the turn that asked for them`)이 같은 말을 이미 한다.

## 유지 목록

남긴 주석마다 필요 사유 한 문장.

### 러너의 권한 모드와 자격증명 토큰 출처

- 「The permission mode is the runner's own (always auto), not a flag.」 — 러너가 `--permission-mode` 플래그를 받는다고 오해하고 플래그 파싱 분기를 추가하려는 사람에게, 권한 모드가 러너 고유 값이며 항상 auto 임을 알린다.
- 「The GitHub credentials server gets its tokens only through the sidecar.」 — 자격증명 서버의 토큰이 컨트롤 플레인에서 직접 내려온다고 오해해 사이드카를 우회하는 토큰 경로를 추가하려는 사람에게, 토큰은 사이드카를 통해서만 온다는 경계를 알린다.

### 아카이브 후방 호환과 토큰 요청의 부재

- 「An archive from before the SDK runner has no record: keep --continue's behaviour.」 — SDK 러너 이전 아카이브에 기록이 없다는 것을 모르면 기록 없는 아카이브의 resume 경로가 깨진 버그로 보고 기록을 요구하는 변경을 하려는 사람이 생긴다.
- 「Without the sidecar there is nothing to ask for a token.」 — 사이드카가 없을 때 자격증명 요청이 비는 것이 버그로 보이고 토큰을 직접 받는 경로를 넣으려는 사람에게, 토큰을 요청할 대상이 없다는 계약을 알린다.

### 도구 면 판정의 경계와 AC 귀속

- 「The platform's K3s MCP, when this turn registered it (AC-E6).」 — 이 단언이 어느 AC 가 요구한 것인지 코드에는 드러나지 않아, K3s MCP 허용 규칙을 바꿀 때 확인해야 할 AC 를 잃지 않게 한다.
- 「A server a cloned repository's .mcp.json brings is not the session's.」 — 클론한 저장소의 `.mcp.json` 이 가져온 서버가 세션의 도구 면에 속하지 않는다는 규칙은 코드에 없어, 저장소 설정만으로 세션 도구 면이 넓어지는 변경을 하려는 사람에게 경계를 알린다.
- 「AC-A5: a denial reports what happened; it does not steer the model.」 — 거부가 모델의 흐름을 바꾸지 않고 사실만 알린다는 AC-A5 의 요구를 코드로는 알 수 없어, 거부 메시지 형식을 바꿀 때 확인해야 할 AC 를 잃지 않게 한다.
- 「A plugin the session did not choose is not the session's either.」 — 「세션이 고르지 않은 플러그인」이 제외 기준이라는 규칙이 코드에 없어, 플러그인 목록 판정을 넓히려 하는 사람에게 기준을 알린다.
- 「Without a sidecar token the turn registered no K3s MCP to allow.」 — K3s MCP 가 허용되지 않는 원인이 사이드카 토큰 부재라는 점을 코드만으로는 알 수 없어, 토큰 경로를 고치라는 잘못된 수정으로 이어지는 것을 막는다.

### 테스트가 시간과 HTTP 계약에 기대지 않는 이유

- 「A clock the test advances by hand, so TurnInput's waits run instantly.」 — 이 테스트가 시간에 기대지 않는 이유(테스트가 직접 돌리는 가짜 시계)는 코드만 보면 알 수 없어, 대기 로직을 실제로 기다리게 바꾸는 회귀를 막는다.
- 「askPerson's agent, in memory: POST /questions/ask opens, GET polls, DELETE gives up. answerAfter is how many polls go by before the answer appears.」 — 질문 에이전트 가짜가 어떤 HTTP 호출을 받는지(연다 · 폴링 · 포기)와 `answerAfter` 가 몇 번의 폴링 뒤에 답을 내는지 말하지 않으면, 가짜를 실제 서비스 호출로 바꾸려는 사람이 생긴다.
- 「askApproval's agent, in memory: POST /approvals/ask opens (or joins, for a redelivered requestId), GET polls, DELETE withdraws. decideAfter is how many polls go by before the decision appears.」 — 승인 에이전트 가짜의 HTTP 계약과 `decideAfter` 가 몇 번의 폴링 뒤 결정이 나오는지를 말하지 않으면, 가짜를 실제 서비스 호출로 바꾸려는 사람이 생긴다.
- 「The same control request joins the request already waiting.」 — 같은 제어 요청이 이미 대기 중인 요청에 합류한다는 재요청 규칙이 `rejoin` 이라는 이름밖에 없어, 중복 요청 방지를 깨뜨리는 변경을 막는다.

### 질문·승인 판정의 소유와 불변식

- 「Only the shape the agent takes goes over; previews stay with the model.」 — 질문 본문으로 넘어가는 것이 선택지 모양뿐이고 미리보기는 모델 쪽에 남는다는 분담은 코드에 없어, payload 를 통째로 넘기려는 변경을 막는다.
- 「A policy denial stays a denial even in a turn that can ask the owner.」 — 사람이 물을 수 있는 턴이어도 정책 거부는 그대로 거부라는 불변식은 코드에 없어, 승인 경로를 넓힐 때 깨뜨릴 계약을 남긴다.
- 「What the policy allows is what the owner decides.」 — 정책이 허용한 도구 호출을 사람이 고른다는 귀속 규칙이 코드에 없어, 승인 대신 자동 허용을 넣으려는 변경을 막는다.
- 「A turn that did not ask for approvals behaves exactly as before.」 — 승인을 요청하지 않은 턴이 이전과 완전히 같아야 한다는 회귀 기준이 코드에 없어, 승인 분기를 넓힐 때 깨뜨릴 기준을 남긴다.
- 「A question is a question in either turn, and a denial without a desk.」 — 질문이 있는 턴과 없는 턴에서 질문과 거부 판정이 같아야 한다는 불변식이 코드에 없어, 두 경로를 다르게 만드는 변경을 막는다.

### 호출 해시의 경계와 승인 훅의 출력 계약

- 「Anything else about the call is another call.」 — 호출의 어느 필드가 해시 대상인지(명시된 것 외에는 전부)는 코드만으로 알 수 없어, 해시 입력을 좁히려는 사람에게 경계를 알린다.
- 「Nested keys are ordered too, and a missing input is not an error.」 — 중첩 키도 정렬되고 빠진 입력이 오류가 아니라는 규칙이 코드에 없어, 키 정렬을 평탄화하거나 누락을 오류로 바꾸는 변경을 막는다.
- 「AC-E2 「턴 중 도구 승인」의 훅: 이 훅이 말할 수 있는 것은 "ask" 하나뿐이다.」 — 이 훅의 결과가 「ask」 하나뿐이라는 AC-E2 의 요구를 코드로는 알 수 없어, 훅 출력에 allow·deny 를 더하려는 변경 전에 확인할 AC 를 남긴다.
- 「정책이 거부하는 것과 정책이 스스로 정하는 것은 훅이 건드리지 않는다 — null 이면 훅은 아무 판정도 싣지 않고, 기존 canUseTool 이 그대로 거부한다.」 — 훅이 건드리지 않고 null 을 돌려 기존 `canUseTool` 이 거부하게 두는 계약이 코드에 없어, 훅에 판정을 얹으려는 변경을 막는다.
- 「이 훅이 "allow" 나 "deny" 를 내놓는 입력은 없다 — 있으면 설정의 deny 규칙과 decideTool 을 돌아가는 길이 된다.」 — 이 훅이 allow·deny 를 내놓는 입력이 없고 그런 입력은 deny 규칙과 `decideTool` 의 영역이라는 경계가 코드에 없어, 훅 출력에 판정을 얹으려는 변경을 막는다.
- 「Both asks are answered with the same request id, so one decision serves the redelivery too — the agent is what refuses to open a second request.」 — 두 ask 가 같은 request id 로 답해 한 결정이 재전달에도 쓰이고 두 번째 요청을 여는 쪽은 에이전트라는 규칙이 코드에 없어, 재전달 처리와 요청 개수 규칙을 잃지 않게 한다.
