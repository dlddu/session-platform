# Session Pod Platform — Mockup 인덱스

브라우저 미리보기: <https://dlddu.github.io/session-platform/mockups/>
(문서 포털 진입점은 <https://dlddu.github.io/session-platform/>)

> 이 문서는 `가치 → 사용자 여정 → mockup ↔ 디자인 시스템` 사슬에서
> **mockup ↔ (여정 단계 · 가치 · 디자인 시스템)** 연결의 **단일 진실 원천**입니다.
> 상위 상태 추적은 [`../doc-structure-state.md`](../doc-structure-state.md),
> 여정 정의는 [`../user-journeys/`](../user-journeys/), 가치 정의는 [`../values.md`](../values.md)(V1~V5·V8) 참고.

> ⚠️ **파일명 주의**: `index.html`은 이 인덱스 문서가 아니라 **세션 목록(대시보드) mockup**입니다.
> mockup 매핑의 단일 소스는 이 `README.md`입니다.

> 📌 **식별자 전환 (2026-08-30)**: 여정·단계 식별자가 순번(`J1`, `J1-S1`)에서 슬러그(`JRN-…`, `STP-…`)로 바뀌었습니다.
> 구↔신 매핑표는 [`../user-journeys/README.md`](../user-journeys/README.md#구-식별자-매핑-2026-08-30-전환)에 있습니다.
> 아래 "마지막 갱신"의 과거 항목은 당시 기록이므로 옛 식별자를 그대로 둡니다.

---

## Mockup 목록과 매핑

| 파일 | 화면(`<title>`) | 시각화하는 여정 단계 | 달성 가치 | 디자인 시스템 |
|------|------|----------------------|-----------|----------------|
| [`index.html`](./index.html) | Sessions — control plane (세션 목록 대시보드 · 테넌트 필터·태그) | **`STP-session-list`** (보조: `STP-step-away`·`STP-switch-away`·`STP-freeze-confirm`) | V4 (보조 V1·V5·V8) | 미연결 — 인라인 임의 토큰 |
| [`new-session.html`](./new-session.html) | New session (새 세션 생성 · 테넌트 선택) | **`STP-create-request`, `STP-workspace-entry`, `STP-workload-choice`**(타입 카드 6종 + 추론 수준 + 테넌트 선택) | V1, V5, **V8** | 미연결 — 인라인 임의 토큰 |
| [`workspace.html`](./workspace.html) | Session workspace (활성 `shell` 세션 작업) | **`STP-isolated-work`, `STP-shell-attach`, `STP-command-input`, `STP-output-read`, `STP-shell-state-carry`, `STP-freeze-now`** | V1, V3, V2 | 미연결 — 인라인 임의 토큰 |
| [`agent-workspace.html`](./agent-workspace.html) | Agent session workspace (활성 `claude-code` · `codex-manager` · `codex-task` 세션 작업) | **`STP-prompt-submit`, `STP-response-watch`, `STP-conversation-carry`, `STP-agent-freeze-resume`, `STP-freeze-now`** | V8, V3, V2 (보조 V1) | 미연결 — 인라인 임의 토큰 |
| [`gated-workspace.html`](./gated-workspace.html) | Gated agent session workspace (승인 게이트를 쓰는 타입 — 지금은 `minimax-code` — 의 활성 세션 작업 · 워크로드 파드 + 헬퍼 파드) | **`STP-gated-prompt-submit`, `STP-approval-wait`, `STP-gated-result`, `STP-freeze-now`** | V8, V3, V2 (보조 V1) | 미연결 — 인라인 임의 토큰 |
| [`restore.html`](./restore.html) | Resume from session archive (`shell` 아카이브 복원 — 2026-11-01 이전 CRIU) | **`STP-restore-resume`(`shell`)** (보조: `STP-auto-freeze`) | V3, V2 | 미연결 — 인라인 임의 토큰 |
| [`repo-access.html`](./repo-access.html) | Repo access — control plane (비공개 레포 허용 목록 · 접근 요청 승인) | **`STP-access-review`, `STP-access-decide`** | V8, V1 | 미연결 — 인라인 임의 토큰 |

> **타입별 작업 화면이 넷으로 갈립니다 (2026-08-08 → 2026-09-03 → 2026-11-01 → 2026-11-05)**: `workspace.html`은 `shell` 타입,
> `agent-workspace.html`은 게이트가 없는 에이전트 타입(`claude-code` · `codex-manager` · `codex-task`), `gated-workspace.html`은 승인 게이트를 쓰는 타입
> (`../prd/approval-gate.md` 「적용 타입」 — 지금은 `minimax-code`) 전용입니다. 워크로드 타입은 다섯 종류(`shell` · `claude-code` · `minimax-code` ·
> `codex-manager` · `codex-task`)지만 화면은 세 장입니다 — 에이전트 타입끼리는 실행 모델이 같고, 화면을 가르는 것은 타입 이름이 아니라 **게이트 여부**입니다
> (구현은 `GET /config`의 `approvalGate`). `codex-manager`만의 차이는
> 첫 프롬프트의 ChatGPT 기기 로그인 안내(입력 줄 아래 한 줄 + 콘솔의 notice 줄)와 Workload 패널의 자격 증명 행입니다.
> *2026-11-05 전에는 `approval-gated` 타입이 따로 있었고 `minimax-code`는 `agent-workspace.html`을 썼다.*
>
> **Codex 분리와 추론 수준 (2026-11-07, AC-J1·AC-M1·AC-E8·AC-M4)**: 옛 `codex`는 `codex-manager`으로 이름이 바뀌었고 작업용 `codex-task`가
> 새 카드로 붙었습니다. `new-session.html`은 모델 아래에 추론 수준(`Reasoning effort`, 첫 칸 CLI default = 필드 생략)을 두고,
> `/config`의 `reasoningEfforts`가 빈 타입(`claude-code`·`codex-task` 밖)에서는 그 칸을 숨깁니다. 로그인 안내 한 줄은 `codex-manager`·`codex-task` 둘 다 받습니다.
>
> **테넌트 (2026-11-05, AC-K2·AC-K4)**: 배포에 테넌트가 하나라도 설정돼 있으면 운영자 화면이 둘 바뀝니다 —
> `index.html`에 테넌트 필터(All · 테넌트별 · No tenant, `?tenant=` 로 공유 가능)와 카드의 테넌트 태그,
> `new-session.html`에 타입 카드 앞의 테넌트 선택(기본 No tenant, 고르면 그 테넌트가 받은 타입만 남음).
> 호출자 자신이 테넌트면 선택 대신 고정 한 줄 `Tenant: <name>`이 보입니다(`?tenancy=tenant`).
> 테넌트가 하나도 없으면 두 화면은 이전과 똑같습니다(`?tenancy=none`). 세 갈래는 같은 파일의 쿼리로 재생합니다.
> `index.html`의 세션 카드는 workloadType 태그를 달고 타입에 따라 세 화면 중 하나로 링크합니다 — 이것이
> `JRN-shell-interaction`(쉘) · `JRN-agent-prompt-loop`(에이전트) · `JRN-approval-gated-work`(승인 게이트)가
> 갈리는 지점입니다. 고르는 순간은 넷 다 `new-session.html`의 같은 카드 묶음에서 일어납니다.
>
> 참고: `workspace.html`의 session shell 콘솔은 2026-07-01 쉘 명령 기준으로 갱신됨(옛 key/value write 예시 → `$ ls` / `$ npm run build` 등 쉘 입력·출력, 복원 시 env·cwd 보존 시연). `JRN-shell-interaction`과 정합.
> `restore.html` 콘솔도 2026-08-08 같은 기준으로 갱신됨(옛 key/value read/write 예시 제거 — 이전 판의 🟡 위험 해소).

> 7개 mockup 모두 인라인 CSS 변수를 사용 → 전부 **임의 스타일 mockup(🟢)**.
> `agent-workspace.html`은 `workspace.html`의, `gated-workspace.html`은 `agent-workspace.html`의 인라인 토큰을
> 복사해 만들었으므로 겉보기 일관성은 있으나, **시스템에 연결된 것은 아닙니다.**
>
> **2026-08-08 (4) 갱신 — 디자인 시스템 정본이 생겼습니다**: [`web/src/design/`](../../web/src/design/README.md)
> (토큰·프리미티브 `tokens.css`, 컴포넌트·패턴 `web/src/app/shell.css`). 코드가 정본이고 문서는 색인입니다.
> 다만 mockup 7개는 여전히 그 정본을 참조하지 않고 같은 값을 각자 인라인으로 갖고 있습니다 —
> 값은 일치하지만 **연결은 아니므로 "미연결" 상태는 유지**됩니다.
> 토큰 하나를 바꾸려면 최소 **7**곳 · 최대 **18**곳을 고쳐야 하며, 이 중복이 남은 🟢 위험의 실체입니다.
> **하나의 숫자가 아닙니다** — 고칠 곳의 수는 *어느 토큰이냐*에 따라 다릅니다. mockup만 쓰는
> 토큰(`--rail`·`--idle`·`--resume` 등)은 7곳이고, 문서 포털 허브(`docs/index.html`)와 여정
> 페이지(`docs/journeys/*/index.html`)까지 복제한 토큰(`--ink`·`--line`·`--text` 등)은 18곳입니다.
> **복제는 mockup 밖에도 있습니다** — 전체 목록과 처분은
> [디자인 시스템 README의 「토큰 복제 원장」](../../web/src/design/README.md#토큰-복제-원장)이
> 정본이고, 이 두 숫자는 `scripts/check-render-fidelity.py`(R10)가 레포 전수 실측으로 대조합니다.
> 방향 규칙: **코드를 먼저 고치고 mockup이 따라옵니다.**

---

## 화면 ↔ mockup 매핑 (SPA 구현 대조)

> 위의 표가 **mockup ↔ 여정 단계**를 잇는다면, 이 표는 **mockup ↔ SPA 구현 화면**을 잇습니다.
> 정합성 모델 `tbm_session-platform-mockup-render`가 "구현된 화면이 대응 목업과 시각적으로
> 일치하는가"를 판정하는 **기계 판독 가능한 매핑의 단일 소스**이며,
> `scripts/check-render-fidelity.py`(CI `render-fidelity` 잡)가 아래 표를 코드와
> **양방향 집합 동등성**으로 강제합니다 — 표에 없는 구현 파일도, 코드에 없는 표 행도 실패합니다.

매핑된 구현 파일 = **14**

| 구현 파일 | 종류 | 대응 mockup | 근거 | 상태 |
|-----------|------|-------------|------|------|
| `web/src/screens/Sessions.tsx` | screen | `docs/mockups/index.html` | 세션 목록 대시보드. 상태별 카드 + workloadType 태그 + 테넌트 필터(테넌트가 설정된 운영자에게만) | ✅ 매핑 |
| `web/src/screens/NewSession.tsx` | screen | `docs/mockups/new-session.html` | 생성 모달 · 테넌트 선택(또는 고정 한 줄) · 워크로드 타입 카드 · 프로비저닝 단계 뷰 | ✅ 매핑 |
| `web/src/screens/Workspace.tsx` | screen | `docs/mockups/workspace.html`, `docs/mockups/agent-workspace.html`, `docs/mockups/gated-workspace.html` | 한 화면이 `workloadType`에 따라 갈린다(`shell` / 게이트 없는 에이전트 / 게이트를 쓰는 에이전트). `claude-code`·`codex-manager`·`codex-task`는 `agent-workspace.html`을 함께 쓴다 — 실행 모델이 같아 같은 SSE 루프를 쓰고 갈리는 것은 카피(와 codex 계열의 로그인 안내 한 줄)뿐이다. 게이트를 쓰는 타입(`minimax-code`)은 `gated-workspace.html` — 같은 화면에서 갈리는 게 `Egress` 패널이다 | ✅ 매핑 (1:N) |
| `web/src/screens/Restore.tsx` | screen | `docs/mockups/restore.html` | 체크포인트 복원 화면 | ✅ 매핑 |
| `web/src/screens/RepoAccess.tsx` | screen | `docs/mockups/repo-access.html` | 레포 접근 화면(`/access`, AC-H2). 대기 요청 카드 · 허용 목록 표 · 추가 입력. 앱 자체 로그인은 없다(인그레스 forward-auth 가 문). mockup에 없는 비활성(`503`) 상태는 한 줄 안내로 그린다 | ✅ 매핑 |
| `web/src/screens/RepoAccess.css` | style | `docs/mockups/repo-access.html` | 이 화면 전용 CSS. 공용 셸과 섞이지 않게 `.access` 아래로 범위를 묶었다 | ✅ 매핑 |
| `web/src/app/AppShell.tsx` | component | `docs/mockups/index.html` | 뷰포트 + 64px 하단 레일. 7개 mockup이 공유하는 셸이라 정본 출처를 `index.html`로 고정 | ✅ 매핑 |
| `web/src/app/SessionCard.tsx` | component | `docs/mockups/index.html` | 세션 카드(vitals · freeze ring · snapshot body · 테넌트 태그) | ✅ 매핑 |
| `web/src/app/StateBadge.tsx` | component | `docs/mockups/index.html` | `session.State` 배지 | ✅ 매핑 |
| `web/src/app/Toast.tsx` | component | `docs/mockups/index.html` | `toast-wrap` / `toast`. 7개 mockup 공통이라 `index.html`로 고정 | ✅ 매핑 |
| `web/src/app/icons.tsx` | component | `docs/mockups/index.html` | 인라인 SVG 아이콘 1:1 이식(이 파일의 기존 주석이 이 규약의 선례) | ✅ 매핑 |
| `web/src/app/shell.css` | style | `docs/mockups/index.html` | 셸·공용 컴포넌트 CSS. `tokens.css`·`icons.tsx`와 같은 규약으로 `index.html`을 정본 출처로 고정하고, 화면별 패널 대조는 아래 「패널 구조 차집합」이 담당 | ✅ 매핑 |
| `web/src/app/DeleteSessionDialog.tsx` | component | — | 삭제 확인 대화상자. **SPA에만 있고 대응 mockup이 없다**(위 「미시각화 단계 메모」의 `STP-delete-confirm` ❌와 같은 사실) | ❌ 대응 mockup 없음 |
| `web/src/app/QuestionCard.tsx` | component | — | `claude-code` 턴의 `AskUserQuestion`에 답하는 콘솔 안 카드(AC-E2, 2026-11-14). **SPA에만 있고 대응 mockup이 아직 없다** — `agent-workspace.html`에 질문 대기 상태를 그리는 것이 후속이다 | ❌ 대응 mockup 없음 |

각 구현 파일은 헤더에 `mockup: <경로>` 선언 주석을 갖습니다(대응이 없으면 `mockup: none — <사유>`).
표와 선언이 어긋나면 게이트가 실패하므로, **둘 중 하나만 고치는 것은 불가능**합니다.

> 스캔 스코프는 정합성 모델의 as-is와 같게 `web/src/screens` + `web/src/app`이고, 대조 단위가 되는
> `.tsx`·`.css`만 등재합니다. `web/src/app/sessionRoutes.ts`는 경로 계산 헬퍼로 렌더 산출물이 없어
> 제외합니다. `web/src/design/`은 이탈의 **기준점(정본)**이라 대조 대상이 아닙니다.

### 구현이 없는 mockup

아직 대응 화면이 없는 mockup은 이 모델의 drift가 **아닙니다**(모델 정의: "아직 구현되지 않은
화면의 부재는 drift가 아니다"). 다만 구현이 착지하는 순간 매핑이 낡으므로, **구현 신호**를 함께
등재해 게이트가 그 시점을 잡아냅니다 — 신호가 `web/src/screens`·`web/src/app`에서 1건이라도
발견되면 게이트는 "매핑 표를 갱신하라"며 실패합니다.

| mockup | 구현 신호 (`git grep -F`) | 비고 |
|--------|---------------------------|------|

**현재 비어 있습니다.** `repo-access.html`이 마지막 항목이었고, SPA가 레포 접근 화면을 구현하면서
위 매핑 표의 `RepoAccess.tsx`·`RepoAccess.css` 행으로 옮겨갔습니다 — 게이트가 구현 신호
`RepoAccess`의 hit을 잡아 이 이동을 강제했습니다(그 전 항목 `gated-workspace.html`도 구현 신호
`approval-gated`로 같은 길을 밟았습니다). 표를 지우지 않고 비워 두는 것은 다음 미구현 mockup이
같은 자리에 등재되게 하기 위해서입니다.

---

## 패널 구조 차집합 (구현 대조)

mockup의 `<div class="panel">` 안 `<h4>` 제목과, 구현의 `className="panel…"` 직후 `<h4>` 텍스트를
뽑아 **쌍별로** 비교한 실측 원장입니다. 게이트가 매번 다시 계산해 이 표와 대조하므로 손으로
맞출 수 없습니다.

패널 차집합 상한 = **15**

| 구현 파일 | mockup | 이 쌍의 구현 패널 | mockup-only (구현에 없음) | impl-only (mockup에 없음) |
|-----------|--------|-------------------|---------------------------|---------------------------|
| `web/src/screens/Workspace.tsx` | `docs/mockups/workspace.html` | Actions | Vitals · Shell state · Lifecycle | Actions |
| `web/src/screens/Workspace.tsx` | `docs/mockups/agent-workspace.html` | Workload · Actions | Vitals · Conversation · Lifecycle | Actions |
| `web/src/screens/Workspace.tsx` | `docs/mockups/gated-workspace.html` | Workload · Egress · Actions | Vitals · Conversation · Approvals · Lifecycle | Actions |
| `web/src/screens/Restore.tsx` | `docs/mockups/restore.html` | — | Vitals · Lifecycle | — |

`Workspace.tsx`는 한 파일이 세 mockup을 그리므로 **쌍마다 그 변형이 실제로 그리는 패널만** 선언합니다
(`Workload` 패널은 `isAgent`일 때만, `Egress` 패널은 게이트를 쓰는 타입일 때만 렌더). 게이트는 쌍별
선언의 **합집합이 파일에서 추출한 패널 전체와 같은지**까지 확인하므로, 한 쌍에서 빼는 방식으로
차집합을 줄일 수 없습니다.

**읽는 법**: `Actions`가 세 쌍 모두에서 impl-only인 것은 같은 패널 하나가 세 대조에 나타난 것이지
패널이 셋이라는 뜻이 아닙니다. 상한 15는 (3+1)+(3+1)+(4+1)+(2+0)의 합입니다.

> **상한이 10에서 15로 늘었습니다.** 이 표의 상한은 이탈 원장의 OPEN 상한과 달리 실측과
> **등식**으로 묶여 있어(줄어도 실패합니다) 방향 규율이 걸려 있지 않습니다 — 늘어난 5는 정합성이
> 나빠진 것이 아니라 **대조 대상이 하나 늘어난 것**입니다. `gated-workspace.html`은 이전까지
> 「구현이 없는 mockup」이라 어느 쌍에도 세어지지 않았고, 이제 실제로 그리는 화면이 생기면서
> 그 mockup이 가진 패널 6개가 처음으로 차집합 계산에 들어왔습니다. 남은 mockup-only 4개 중
> `Approvals`가 유일하게 **의도적 보류**입니다 — 승인 대기·판정은 AC-F3이 별도 event type 없이
> 출력 바이트열의 in-band 마커로만 흘리기로 한 것이라, 패널이 읽을 구조화된 소스가 API에 없습니다.
> 콘솔 로그에는 이미 나타나므로 정보가 빠진 것은 아니고, 패널로 승격하려면 먼저 상류 계약이
> 필요합니다. `Vitals`·`Conversation`·`Lifecycle`은 세 쌍 모두에서 빠져 있는 기존 항목입니다.

> **이 표가 세는 것은 패널 층위까지입니다.** 패널 **내부**의 카피·수치(예: `Idle timer` ·
> `Auto-freeze at` · `Pod uptime` · `Resuming from session archive` · `Session workspace`,
> 역방향으로 `Delete session` · `Switch (AC-C4)`)는 아직 대조하지 않습니다 — 후속 작업이며,
> `Vitals`(CPU/메모리)·`Pod uptime`처럼 **실데이터 소스가 API에 있는지**부터 확인해야 방향
> (구현을 늘릴지 · mockup을 줄일지)이 정해지는 항목이 섞여 있습니다.
> (단, `agent-workspace.html`은 2026-11-27부터 Lifecycle 패널의 액션 줄에 codex 세션 전용
> `Refresh plugin skills` CTA(AC-J7)를 그린다 — 이 표는 패널 층위만 세므로 그 CTA는 여기서 세지 않는다.)

---

## 여정 단계별 시각화 커버리지

표기: ✅ 전용 화면 있음 · ⚠️ 부분/암시(전용 화면 없음) · ❌ 없음 · ⚪ 의도적 비시각화

### `JRN-session-creation`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-create-request` 세션 만들기 | ✅ | `new-session.html` (생성 플로우) |
| `STP-workspace-entry` 작업 공간 진입 | ✅ | `new-session.html` ("Schedule dedicated pod", 1:1 격리) |
| `STP-isolated-work` 격리된 작업 | ✅ | `workspace.html` (active 세션 read/write, 전용 pod 격리) |

### `JRN-idle-resume`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-step-away` 자리 비움 | ⚠️ | `index.html` 목록의 idle 상태 · `workspace.html` lifecycle (전용 화면 없음) |
| `STP-auto-freeze` 자동 동결 | ⚠️ | `restore.html` lifecycle "auto-freeze 60min" (동결 진행 전용 화면 없음) |
| `STP-reaccess` 재접근 | ❌ | 전용 화면 없음 (복원의 트리거) |
| `STP-restore-resume` 복원 후 재개 | ✅ | `restore.html`(`shell` archive — 홈 디렉터리 파일·출력을 가진 새 쉘) + `agent-workspace.html`(`claude-code` archive) |

### `JRN-multi-session-switch`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-session-list` 세션 목록 확인 | ✅ | `index.html` (상태별 목록 + workloadType 태그 + 테넌트 필터·태그) |
| `STP-switch-away` 다른 세션으로 이동 | ⚠️ | `index.html` ↔ `workspace.html`/`agent-workspace.html` 네비게이션으로 암시 |
| `STP-target-activation` 대상 세션 활성화 | ⚠️ | `workspace.html`이 snapshot 세션이면 `restore.html`로 전환 |
| `STP-switch-back` 원래 세션으로 복귀 | ❌ | 전용 화면 없음 |

### `JRN-concurrent-access`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-parallel-clients` 다중 클라이언트 접속 | ⚪ | 백엔드 동시성, UI 비대상 (아래 메모) |
| `STP-collision` 요청 충돌 | ⚪ | 백엔드 동시성, UI 비대상 (아래 메모) |
| `STP-consistent-result` 일관된 결과 | ⚪ | 백엔드 동시성, UI 비대상 (아래 메모) |

### `JRN-shell-interaction`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-shell-attach` 쉘 연결 | ✅ | `workspace.html` session shell — 쉘 attach·프롬프트 렌더 |
| `STP-command-input` 명령 입력 | ✅ | `workspace.html` input-row `$` 프롬프트 + 콘솔 쉘 명령(`$ ls`, `$ npm run build`) |
| `STP-output-read` 출력 확인 | ✅ | `workspace.html` term — 쉘 stdout 렌더(빌드 로그·상태 보존 문구) |
| `STP-shell-state-carry` 쉘 상태 축적 | ✅ | `workspace.html` **Shell state 패널** — cwd·env·shell var·background job (2026-08-08 신규) |

### `JRN-agent-prompt-loop`

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-workload-choice` 작업 환경 선택 | ✅ | `new-session.html` **workload type 카드**(shell/claude-code/minimax-code/codex-manager/codex-task — `minimax-code`가 승인 게이트 타입) + 테넌트 선택 + model 선택 + 불변성 안내 |
| `STP-prompt-submit` 프롬프트 전송 | ✅ | `agent-workspace.html` input-row `▸` 프롬프트 + passive output 연결 표시 (`codex`: 입력 줄 아래 로그인 안내 한 줄) |
| `STP-response-watch` 응답 확인 | ✅ | `agent-workspace.html` term — 실행 중 자동 append + 재연결 가능한 커서 표기 (`codex`: 첫 턴의 기기 로그인 notice 줄) |
| `STP-conversation-carry` 대화 이어짐 | ✅ | `agent-workspace.html` **Conversation 패널** — 턴 이력·작업 디렉터리·생성 파일 |
| `STP-agent-freeze-resume` 동결·복원 건너 이어감 | ✅ | `agent-workspace.html` snapshot 상태 콘솔 — 아카이브 기반, 복원 후 옛 문맥으로 응답 |

### `JRN-approval-gated-work` (2026-09-03 신설)

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-gated-prompt-submit` 게이트가 걸린 채 맡김 | ✅ | `gated-workspace.html` input-row + "outbound calls need your approval" 표시 · Egress 패널 |
| `STP-approval-wait` 승인 대기가 보임 | ✅ | `gated-workspace.html` 콘솔의 **awaiting approval 배지** + Approvals 패널(대기 항목·요청 식별자) |
| `STP-approval-decide` 승인·거절 결정 | ❌ | **전용 화면 없음 — 결정이 일어나는 승인 게이트웨이 화면이 이 레포 밖**이다. 세션 쪽에는 요청 식별자만 남아 두 화면을 눈으로 잇는다. ⚪(의도적 비시각화)로 볼지 ❌로 볼지 결정 대기 (`../user-journeys/README.md` 열린 결정) |
| `STP-gated-result` 승인 결과 위에서 이어감 | ✅ | `gated-workspace.html` 콘솔의 approved/rejected verdict + Conversation 패널의 shared volume 행 |

### `JRN-manual-freeze` (2026-08-30 신설)

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-freeze-decision` 접어두기 결정 | ❌ | 전용 화면 없음 — 접기/지우기를 한자리에서 비교하는 지점이 mockup에 없다 |
| `STP-freeze-now` 지금 접기 | ✅ | `workspace.html` "Freeze now" · `agent-workspace.html`·`gated-workspace.html` "Archive now" |
| `STP-freeze-confirm` 접힘 확인 | ⚠️ | `index.html`의 `snapshot` 배지로 암시 (완료 알림·되살릴 수 있음 문구 없음) |

### `JRN-session-deletion` (2026-08-30 신설)

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-delete-intent` 정리 대상 선택 | ❌ | `index.html` 카드에 삭제 진입점이 없다 (SPA에는 있음) |
| `STP-delete-confirm` 삭제 확인 | ❌ | 삭제 확인 대화상자 mockup 없음 (SPA `DeleteSessionDialog`만 존재) |
| `STP-delete-settled` 삭제 완료 확인 | ❌ | 전용 화면 없음 |

### `JRN-repo-access` (2026-10-24 신설)

| 단계 | 시각화 | mockup · 근거 |
|------|:---:|------|
| `STP-access-request` 에이전트가 레포 접근을 요청 | ⚠️ | `gated-workspace.html` 콘솔이 같은 자리지만 **허용 목록 거부와 접근 요청 마커는 그려져 있지 않다** — 여정 페이지(`journeys/JRN-repo-access/`)가 콘솔 장면으로 먼저 그렸다 |
| `STP-access-review` 대기 요청 검토 | ✅ | `repo-access.html` Pending requests 카드(레포·요청 세션·이유·시각) + Allowed repositories 표 |
| `STP-access-decide` 허락·거절 | ✅ | `repo-access.html` 요청 카드의 Allow/Reject, 허용 목록의 Add 입력과 Remove |
| `STP-private-clone` 허락한 레포를 받아 이어감 | ⚠️ | `gated-workspace.html` 콘솔의 awaiting/approved 마커와 공유 볼륨 행으로 암시 — 비공개 레포라는 표시는 없다 |

요약: ✅ 20 · ⚠️ 7 · ❌ 7 · ⚪ 3 (총 37단계 / 10여정)

---

## 여정 → 여정 mockup 페이지 매핑 (`docs/journeys/`)

> ⚠️ **위의 "여정 단계별 시각화 커버리지"(✅ 20 · ⚠️ 7 · ❌ 7 · ⚪ 3)와 다른 지표입니다.**
> 저 표의 ✅ 는 *어떤 화면 단위 mockup이 그 단계를 담고 있다* 는 뜻이고,
> 이 표의 ✅ 는 *그 여정 전용 페이지가 존재한다* 는 뜻입니다. 두 숫자를 섞어 세면
> 커버리지를 실제보다 높게 읽게 됩니다. 완료 기준으로는 **이 표**를 씁니다.

여정 하나 = `docs/journeys/<journey-id>/index.html` 하나. 페이지가 지켜야 할 마크업 규약은
[`../journeys/README.md`](../journeys/README.md) 에 있고, 그 규약과 아래 표의 정합성은
`tools/journey-prototype.test.mjs` 가 CI(`ci` 워크플로의 `journey-prototype` 잡)에서 집행합니다.
**페이지가 없는 여정도 반드시 `⏳ 예정` 또는 `⚪ 예외 등재` 로 이 표에 선언돼 있어야 합니다** —
선언되지 않은 여정이 있으면 CI가 실패합니다(침묵으로 누락을 감출 수 없습니다).

| 여정 | 단계 | 여정 mockup 페이지 | 상태 |
|------|------|--------------------|------|
| `JRN-session-creation` | `STP-create-request` · `STP-workspace-entry` · `STP-isolated-work` | [`journeys/JRN-session-creation/`](../journeys/JRN-session-creation/index.html) | ✅ 페이지 있음 |
| `JRN-idle-resume` | `STP-step-away` · `STP-auto-freeze` · `STP-reaccess` · `STP-restore-resume` | [`journeys/JRN-idle-resume/`](../journeys/JRN-idle-resume/index.html) | ✅ 페이지 있음 |
| `JRN-multi-session-switch` | `STP-session-list` · `STP-switch-away` · `STP-target-activation` · `STP-switch-back` | [`journeys/JRN-multi-session-switch/`](../journeys/JRN-multi-session-switch/index.html) | ✅ 페이지 있음 |
| `JRN-concurrent-access` | `STP-parallel-clients` · `STP-collision` · `STP-consistent-result` | — (그리지 않음) | ⚪ 예외 등재 |
| `JRN-shell-interaction` | `STP-shell-attach` · `STP-command-input` · `STP-output-read` · `STP-shell-state-carry` | [`journeys/JRN-shell-interaction/`](../journeys/JRN-shell-interaction/index.html) | ✅ 페이지 있음 |
| `JRN-agent-prompt-loop` | `STP-workload-choice` · `STP-prompt-submit` · `STP-response-watch` · `STP-conversation-carry` · `STP-agent-freeze-resume` | [`journeys/JRN-agent-prompt-loop/`](../journeys/JRN-agent-prompt-loop/index.html) | ✅ 페이지 있음 |
| `JRN-manual-freeze` | `STP-freeze-decision` · `STP-freeze-now` · `STP-freeze-confirm` | [`journeys/JRN-manual-freeze/`](../journeys/JRN-manual-freeze/index.html) | ✅ 페이지 있음 |
| `JRN-session-deletion` | `STP-delete-intent` · `STP-delete-confirm` · `STP-delete-settled` | [`journeys/JRN-session-deletion/`](../journeys/JRN-session-deletion/index.html) | ✅ 페이지 있음 |
| `JRN-approval-gated-work` | `STP-gated-prompt-submit` · `STP-approval-wait` · `STP-approval-decide` · `STP-gated-result` | [`journeys/JRN-approval-gated-work/`](../journeys/JRN-approval-gated-work/index.html) | ✅ 페이지 있음 |
| `JRN-repo-access` | `STP-access-request` · `STP-access-review` · `STP-access-decide` · `STP-private-clone` | [`journeys/JRN-repo-access/`](../journeys/JRN-repo-access/index.html) | ✅ 페이지 있음 |

현재 **9 / 9**(예외 1건 제외한 판정 대상 9개 전부). `⏳ 예정` 은 0건이고,
`⚪` 1건은 [`../doc-structure-state.md`](../doc-structure-state.md) 의 "수용된 위험" 등재분입니다.

**여정 간 분기의 미승급 링크**: `⏳ 예정` 여정을 대상으로 하는 분기는 기존 페이지에서
`data-branch-pending` 으로 표시돼 있습니다. 그 여정의 페이지가 생기는 순간 하네스가
**실패로 잡아** 실제 링크로 승급하게 강제합니다 — 페이지만 늘고 갈래가 끊긴 채 남는 상태를 막습니다.
승급된 링크는 하네스가 실제로 눌러 **대상 페이지의 그 단계가 열리는지**까지 확인합니다.
현재 남은 미승급 링크는 **0건**입니다 — 판정 대상 8개가 모두 페이지를 가지므로 여정 간 갈래는
전부 실링크입니다. 남아 있는 `data-branch-pending` 3건은 모두 `JRN-concurrent-access`(⚪) 대상이며
`data-branch-excepted` 를 동반합니다(앞으로도 페이지가 생기지 않는 갈래).
`JRN-concurrent-access`(⚪)를 향한 갈래는 페이지가 생기지 않으므로 `data-branch-excepted` 로
"안 만든 것"이 아니라 "그리지 않기로 한 것"임을 구분해 표시합니다.

---

## 화면 식별자 규약

**이 인덱스가 화면 식별자 규약의 단일 진실 원천(SSOT)다.** 규약 전문은
[`../journeys/README.md`](../journeys/README.md) 의 「10. 화면 식별자」 절이고,
여기서는 규약의 요약과 **어떤 식별자가 무엇을 가리키는지**를 등재한다.

- **화면(screen)** — 한 단계가 지나는 제품 표면 하나. 마크업은 `<div class="card screen" data-screen="<screen-id>">`.
  한 단계에 표면이 둘이면 **둘 다** `.screen` 이고 `data-screen` 가 서로 달라야 한다.
- **화면 식별자(screen-id)** — 구현 화면 이름의 kebab-case.
  **같은 화면은 단계·여정이 달라도 같은 식별자다** — 이 식별자가 mockup 화면 ↔ 구현 화면을 잇는 키다.
- **상태(state)** — 그 화면이 실제로 그리는 변형. 변형을 실현하는 요소에 `data-state="<state-id>"`.
  허용 값: `error` · `info` · `success` · `warning` · `pending` · `empty` · `result`.
- **`data-state` 는 화면 상태에만 쓴다.** 세션 생명주기 배지(`active` · `snapshot`)는
  `data-session-state` 다 — 구현 `web/src/app/SessionCard.tsx` 의 `data-state` 와 이름이 겹치지 않게 한다.
- **여정 밖 행동(off-path)** — 여정 경로에 속하지 않는 보조 행동. `data-offpath="<action-id>"`.
  `data-advance-to` · `data-branch-row` 를 함께 갖지 않는다.
- **화면별 앱 크롬** — 헤더·뒤로가기·헤더 액션·탭 바와 여정 밖 행동의 실측 목록은
  「화면별 앱 크롬·여정 밖 행동 목록」 절에 있다(화면 식별자 SSOT는 여기, 그 목록의 정본은 DOM).
- `data-state` · `data-offpath` 를 가진 요소는 반드시 화면 표면 안에 있어야 한다.

| 화면 식별자 | 구현 | mockup | 쓰는 여정 |
|-------------|------|--------|-----------|
| `new-session` | `web/src/screens/NewSession.tsx` | [`new-session.html`](./new-session.html) | `JRN-agent-prompt-loop` · `JRN-session-creation` |
| `sessions` | `web/src/screens/Sessions.tsx` | [`index.html`](./index.html) | `JRN-idle-resume` · `JRN-manual-freeze` · `JRN-multi-session-switch` · `JRN-session-deletion` |
| `workspace` | `web/src/screens/Workspace.tsx` | [`workspace.html`](./workspace.html) | `JRN-idle-resume` · `JRN-manual-freeze` · `JRN-multi-session-switch` · `JRN-session-creation` · `JRN-shell-interaction` |
| `agent-workspace` | `web/src/screens/Workspace.tsx` (`claude-code` 변형) | [`agent-workspace.html`](./agent-workspace.html) | `JRN-agent-prompt-loop` |
| `gated-workspace` | `web/src/screens/Workspace.tsx` (승인 게이트 타입 변형) | [`gated-workspace.html`](./gated-workspace.html) | `JRN-approval-gated-work` · `JRN-repo-access` |
| `restore` | `web/src/screens/Restore.tsx` | [`restore.html`](./restore.html) | `JRN-idle-resume` |
| `repo-access` | `web/src/screens/RepoAccess.tsx` | [`repo-access.html`](./repo-access.html) | `JRN-repo-access` |
| `delete-session-dialog` | `web/src/app/DeleteSessionDialog.tsx` | — (대응 mockup 없음) | `JRN-session-deletion` |
| `authelia-login` | — (외부 Authelia 화면) | — | `JRN-repo-access` |

**아래 「단계별 화면·상태 목록」 표가 하네스가 DOM과 대조하는 기준이다.**
DOM이 정본이고, 표와 DOM이 어긋나면 `tools/journey-prototype.test.mjs` 가 CI(`ci` 워크플 `journey-prototype` 잡)에서
**실패**한다 — 표를 손으로 DOM에 맞추는 게 아니라 어긋남을 고쳐야 한다.

---

## 화면별 앱 크롬·여정 밖 행동 목록

정의 5(i)3(단면이 아닌 화면)이 요구하는 축이다 — 화면마다 앱 크롬(헤더·뒤로가기·헤더 액션·탭 바)과
여정 밖 행동(다른 탭·메뉴 항목·보조 버튼)을 그린다. 여정 밖 행동은 `data-offpath` 로 표시하고
여정 경로의 행동(전진·분기)과 섞지 않는다. **같은 화면은 단계·여정이 달라도 같은 구조다** —
아래 표의 요소 집합은 화면 식별자별로 하나뿐이다. DOM이 정본이고 이 표는 그 실측이다 —
표와 DOM이 어긋나면 `tools/journey-prototype.test.mjs` 가 CI(`journey-prototype` 잡)에서 실패한다.

| 화면 식별자 | 앱 크롬 | 여정 밖 행동(`data-offpath`) | 표면 수 | 근거 |
|---|---|---|:--:|---|
| `sessions` | 헤더 액션(새로고침 · 새 세션) · 탭 바 | `act-refresh` · `act-new-session` · `tab-repo-access` · `act-account-menu` | 5 | `web/src/screens/Sessions.tsx`(Refresh·New session) · `web/src/app/AppShell.tsx`(레일) |
| `workspace` | 뒤로가기(← Sessions) · 탭 바 | `back-sessions` · `tab-repo-access` · `act-account-menu` | 13 | `web/src/screens/Workspace.tsx`(`← Sessions` 백 링크) · `web/src/app/AppShell.tsx`(레일) |
| `agent-workspace` | 뒤로가기(← Sessions) · 탭 바 | `back-sessions` · `tab-repo-access` · `act-account-menu` | 4 | `web/src/screens/Workspace.tsx`(게이트 없는 에이전트 변형) |
| `gated-workspace` | 뒤로가기(← Sessions) · 탭 바 | `back-sessions` · `tab-repo-access` · `act-account-menu` | 6 | `web/src/screens/Workspace.tsx`(승인 게이트 변형) |
| `restore` | 뒤로가기(← Sessions) · 탭 바 | `back-sessions` · `tab-repo-access` · `act-account-menu` | 1 | `web/src/screens/Restore.tsx`(`← Sessions` 백 링크) |
| `new-session` | 헤더(모달) · 탭 바 | `tab-repo-access` · `act-account-menu` | 2 | `web/src/screens/NewSession.tsx`(생성 모달) · `web/src/app/AppShell.tsx`(레일) |
| `delete-session-dialog` | 헤더(다이얼로그) · 탭 바 | `tab-repo-access` · `act-account-menu` | 1 | `web/src/app/DeleteSessionDialog.tsx` · `web/src/app/AppShell.tsx`(레일) |
| `repo-access` | 헤더 · 탭 바 | `tab-sessions` · `act-account-menu` | 2 | `web/src/screens/RepoAccess.tsx` · `web/src/app/AppShell.tsx`(레일) |
| `authelia-login` | **없음** | **없음** | 1 | 근거: 이 레포에 대응 구현 화면이 없다 — 인그레스가 Authelia forward-auth 에서 먼저 막는다. 사유: 외부 제품 화면이라 이 레포의 앱 크롬이 없고, 여정 페이지는 그 안내만 그린다. |

합계: 화면 표면 **35개 중 34개**가 앱 크롬을 담고, `data-offpath` 는 **103건**(크롬 102 + 기존 `cancel-create` 1)이다.
`authelia-login` 1건만 앱 크롬이 없는 쪽인데 그 사유는 위 표에 적었다 — 그려진 화면을 「의도적 제외」에
등재하면 하네스가 「등재했는데 DOM에 그려져 있다」로 실패하므로, 화면이 아니라 그릴 수 없는 **요소**
exclusion 은 이 표의 근거·사유 열이 그 자리다.

## 단계별 화면·상태 목록

여정 페이지 DOM(`docs/journeys/<journey-id>/index.html`)에서 뽑은 **(여정, 단계, 화면, 상태)** 실측 목록이다.
한 단계에 화면이 둘이면 두 줄로 나뉜다 — 화면 표면 35개 = 35줄.
상태는 그 화면이 실현하는 변형이고, 규칙 4의 분기 결과 메모(`[data-state-note]`)처럼 화면 뒤 구역에 붙는
장치의 상태는 그 단계의 마지막 화면에 속한다.

| 여정 | 단계 | 화면 | 상태 |
|------|------|------|------|
| `JRN-agent-prompt-loop` | `STP-workload-choice` | `new-session` | `info` · `result` |
| `JRN-agent-prompt-loop` | `STP-prompt-submit` | `agent-workspace` | `error` · `success` · `result` |
| `JRN-agent-prompt-loop` | `STP-response-watch` | `agent-workspace` | `info` · `result` |
| `JRN-agent-prompt-loop` | `STP-conversation-carry` | `agent-workspace` | `error` · `info` · `result` |
| `JRN-agent-prompt-loop` | `STP-agent-freeze-resume` | `agent-workspace` | `success` · `result` |
| `JRN-approval-gated-work` | `STP-gated-prompt-submit` | `gated-workspace` | `error` · `success` · `result` |
| `JRN-approval-gated-work` | `STP-approval-wait` | `gated-workspace` | `pending` · `info` · `result` |
| `JRN-approval-gated-work` | `STP-approval-decide` | `gated-workspace` | `result` |
| `JRN-approval-gated-work` | `STP-gated-result` | `gated-workspace` | `info` · `result` |
| `JRN-idle-resume` | `STP-step-away` | `workspace` | `error` · `info` · `result` |
| `JRN-idle-resume` | `STP-auto-freeze` | `sessions` | `empty` · `info` · `result` |
| `JRN-idle-resume` | `STP-reaccess` | `restore` | `error` · `result` |
| `JRN-idle-resume` | `STP-restore-resume` | `workspace` | `info` · `result` |
| `JRN-manual-freeze` | `STP-freeze-decision` | `workspace` | `error` · `result` |
| `JRN-manual-freeze` | `STP-freeze-now` | `workspace` | `error` · `result` |
| `JRN-manual-freeze` | `STP-freeze-confirm` | `sessions` | `empty` · `success` · `result` |
| `JRN-multi-session-switch` | `STP-session-list` | `sessions` | `error` · `empty` · `result` |
| `JRN-multi-session-switch` | `STP-switch-away` | `workspace` | `info` · `result` |
| `JRN-multi-session-switch` | `STP-target-activation` | `workspace` | `info` · `result` |
| `JRN-multi-session-switch` | `STP-switch-back` | `workspace` | `success` · `result` |
| `JRN-repo-access` | `STP-access-request` | `gated-workspace` | `result` |
| `JRN-repo-access` | `STP-access-review` | `authelia-login` |  |
| `JRN-repo-access` | `STP-access-review` | `repo-access` | `result` |
| `JRN-repo-access` | `STP-access-decide` | `repo-access` | `result` |
| `JRN-repo-access` | `STP-private-clone` | `gated-workspace` | `result` |
| `JRN-session-creation` | `STP-create-request` | `new-session` | `error` · `result` |
| `JRN-session-creation` | `STP-workspace-entry` | `workspace` | `error` · `result` |
| `JRN-session-creation` | `STP-isolated-work` | `workspace` | `result` |
| `JRN-session-deletion` | `STP-delete-intent` | `sessions` | `empty` · `result` |
| `JRN-session-deletion` | `STP-delete-confirm` | `delete-session-dialog` | `error` · `warning` · `result` |
| `JRN-session-deletion` | `STP-delete-settled` | `sessions` | `empty` · `success` · `result` |
| `JRN-shell-interaction` | `STP-shell-attach` | `workspace` | `info` · `result` |
| `JRN-shell-interaction` | `STP-command-input` | `workspace` | `warning` · `result` |
| `JRN-shell-interaction` | `STP-output-read` | `workspace` | `warning` · `error` · `result` |
| `JRN-shell-interaction` | `STP-shell-state-carry` | `workspace` | `info` · `result` |

---

## 의도적 제외

여정 문서의 시스템 응답·AC나 구현이 **요구하지만** 여정 mockup이 **그리지 않는** 화면·상태는
반드시 여기 등재한다. 등재는 **근거**와 **사유**를 함께 적는 것이고, **등재하지 않은 누락은 drift다**.

- **화면 `approval-gateway`** — 근거: `JRN-approval-gated-work` `STP-approval-decide` 의 터치포인트("외부 승인 게이트웨이의 알림과 승인 화면")와 AC-F3. 사유: 외부 제품 화면이라 이 레포가 그리지 않는다 — 요청 카드와 승인·거절 동작은 `gated-workspace` 화면 안에서 그린다.
- **여정 `JRN-concurrent-access`** — 근거: `docs/doc-structure-state.md` "수용된 위험" 등재(3단계, 재검토 시점 2027-06-27). 사유: "지키는 것은 화면이 아니라 결과의 일관성"이라 UI 시각화 대상이 아니다.

---

## 미시각화 단계 메모

- **🟠 신설 여정 미시각화 (2026-08-30)**: `JRN-session-deletion` 3단계 전부와 `STP-freeze-decision`이 ❌입니다.
  두 흐름은 **SPA에는 구현돼 있으나 mockup이 없습니다**(`web/src/app/DeleteSessionDialog.tsx`,
  `web/src/screens/Workspace.tsx`의 Freeze/Archive now). mockup을 추가할지, "구현이 앞선 흐름은 mockup 생략"으로
  수용할지 **결정 대기 중**입니다.
- **🟡 시각화 누락**: `STP-reaccess`(재접근), `STP-switch-back`(원래 세션 복귀). 의도적 제외인지 화면이 필요한지 **결정 대기 중**.
- **🟠 다른 제품에 걸친 단계 (2026-09-03)**: `STP-approval-decide`는 **외부 승인 게이트웨이의 화면**에서 일어납니다.
  이 레포가 그릴 대상이 아니므로 `JRN-concurrent-access`처럼 ⚪(의도적 비시각화)로 수용할지, 아니면
  세션 쪽에 승인 요청을 요약해 보여주는 최소 화면을 두어 ✅로 만들지 **결정 대기 중**입니다.
  현재는 보수적으로 ❌로 셉니다.
- **🟡 부분 시각화**: `STP-step-away`, `STP-auto-freeze`, `STP-switch-away`, `STP-target-activation`, `STP-freeze-confirm`
  — 상태 표시·네비게이션·전환 동작으로 암시되나 단계 전용 화면은 없음.
- **✅ 해결됨 (2026-08-08) — `STP-shell-state-carry`**: `workspace.html`에 Shell state 패널이 추가되어
  "축적된 쉘 상태가 다음 명령으로 이어지고 그대로 동결된다"를 렌더. 이전 ❌ → ✅.
- **✅ 해결됨 (2026-09-03) — `JRN-approval-gated-work` 4단계 중 3단계**: `approval-gated` 타입(AC-F1~F6)이
  상류에 확정되면서 `gated-workspace.html`을 신설하고 `new-session.html`에 세 번째 타입 카드를 더해
  제출·대기·결과가 화면을 얻었습니다. 남은 ❌ 1건은 위의 "다른 제품에 걸친 단계"입니다.
- **✅ 해결됨 (2026-08-08) — `JRN-agent-prompt-loop` 전 단계**: `claude-code` 워크로드 타입(AC-E1~E6)과 가치 V8이
  상류에 확정된 뒤 대응 화면이 없던 상태(🔴 위험)가 `new-session.html` 타입 선택 + `agent-workspace.html` 신설로 해소.
- **✅ 해결됨 (2026-07-01) — 쉘 루프 mockup 내용**: `workspace.html`의 session shell 콘솔이 옛 key/value write 예시에서
  **쉘 명령 입력·stdout 출력**으로 갱신되어 `JRN-shell-interaction`과 정합.
- **⚪ `JRN-concurrent-access` 전 단계 (의도적 비시각화)**: 이 여정이 지키는 것은 화면이 아니라 결과의 일관성이라
  UI에 그릴 대상이 아니다. 이전에 `restore.html`·`workspace.html`에 있던 **"Attached clients(operator + automation) +
  동시 atomic 전이" 패널**은 UI 구현 대상이 아니라는 판단으로 **2026-06-27 제거**됨.
  따라서 이는 *누락이 아니라 의도된 상태*다.

---

## mockup 내용의 잠정성

- **명시 model 예시 (AC-E6)**: `new-session.html`의 `model-a`/`model-b`는 optional
  `models` soft catalog가 있는 상태를 그린 자리표시자다. 실제 UI는 no-store config API의 concrete default를
  `<model> (platform default)` 한 항목으로 합치고 ordered catalog를 사용하며, missing/empty/`[]`이면 default 이름을
  안내하는 free-text 입력으로 돌아간다. catalog는 API allowlist가 아니다. `platform-default`는 특정 공급자 버전을
  API에 고정하지 않는 별칭이며, 새/복원 pod 또는 container restart 때 optional ConfigMap `model`을 우선하고
  missing/empty면 CLI 기본 선택에 위임한다. 실행 중 컨테이너는 ConfigMap 변경으로 즉시 바뀌지 않는다.
- **대화 재개 (AC-E4)**: 실제 계약은 첫 성공 실행 뒤 기록한 세션 ID로의 재개(*2026-11-12 전에는 `--continue`*)와 세션별 고정 HOME/workdir이다.
  mockup은 CLI flag 자체보다 사용자가 보는 연속 대화 결과를 표현한다.
- **codex 기기 로그인 예시 (AC-J3)**: `agent-workspace.html`의 `cluster-triage` 세션 콘솔에 찍힌 인증 URL과
  일회용 코드 `WXYZ-1234`, notice 문장, `k3s.pods_list` 호출과 응답은 전부 자리표시자다. 계약은 **첫 프롬프트가
  로그인되지 않은 세션에서 ChatGPT 기기 코드 로그인을 열고, URL과 코드를 플랫폼 notice 줄로 콘솔에 흘린 뒤
  로그인이 끝나면 같은 턴을 이어 간다**는 것과 **그 로그인이 세션 아카이브에 실려 동결·복원을 건넌다**는 것뿐이다.
  구현 콘솔은 평문이라 URL이 링크가 되지는 않는다.
- **테넌트 예시 (AC-K2·AC-K4)**: `pocket-aide`·`ops-bot`과 각자 받은 타입 목록은 자리표시자다. 실제 목록은
  `GET /api/v1/config`의 `tenants`(운영자) · `tenant`(테넌트 호출자)에서 오고, 테넌트 이름은 세션 생성 때 정해져 바뀌지 않는다.
- **승인 요청 예시 (AC-F3)**: `gated-workspace.html`의 `req-2c81`·`req-4f2a`, `rates.vendor.example`,
  `/shared` 경로는 전부 자리표시자다. 실제 외부 식별자는 `{세션ID}:{요청ID}` 규칙만 계약이고, 도구 이름·
  마운트 경로·대기 시간 표기는 구현 시 확정된다. 결정 UI는 이 레포 밖(승인 게이트웨이)이다.
- **보조 파드 표기 (AC-F4)**: mockup의 `helper/…` 파드 이름과 Egress 허용 목록 표기는 예시다.
  다만 **워크로드 파드와 헬퍼 파드(MCP·credential-proxy 컨테이너)가 함께 뜨고 함께 회수된다**는 사실,
  **자격 증명이 컨테이너 단위로 갈린다**는 사실, Egress 패널이 말하는 **"허용 목록에 외부 origin이 하나도
  없다"**는 AC-F2/F4/F6의 실제 계약이다.
  (2026-09-03 이전 판은 이 자리에 "공급자 HTTPS는 아직 허용 목록에 있다"는 경고를 달고 있었다 —
  공급자 프록시를 워크로드 파드 밖으로 내면서 해소되었다.)

---

## 마지막 갱신

- **2026-12-28 (rct_20261226-0001)** — **여정 mockup 화면에 앱 크롬과 여정 밖 행동을 시공한다 (정의 5(i)3·5(i)4)**: 9개 여정 페이지의 화면 표면 35개 중 34개가 그 화면 구역 안에 앱 크롬(헤더·뒤로가기·헤더 액션·탭 바)과 여정 밖 행동(`data-offpath`)을 담는다. 이전에는 35개 전체의 `data-offpath` 가 `cancel-create` 1건뿐이었고 탭 바·뒤로가기·다른 탭·메뉴 항목이 한 곳에도 그려지지 않았다 — 레포 자체 규약 `docs/journeys/README.md` 「단면 금지」도 「이 축의 실제 시공은 아직 없다」로 적혀 있었다. 크롬은 구현을 근거로 그렸다 — 백 링크는 `web/src/screens/Workspace.tsx`·`web/src/screens/Restore.tsx` 의 `← Sessions`, 레일(탭 바·계정 메뉴)은 `web/src/app/AppShell.tsx`, 헤더 액션은 `web/src/screens/Sessions.tsx` 의 Refresh·New session 이다. 여정 밖 행동은 `data-offpath` 로 표시했고 전진·분기와 섞지 않았다(규약 10). `data-offpath` 는 1건 → **103건**(화면 식별자별 목록은 위 「화면별 앱 크롬·여정 밖 행동 목록」). `authelia-login` 1개만 앱 크롬이 없다 — 외부 Authelia 화면이라 이 레포의 앱 크롬이 없고, 그 근거·사유를 같은 표에 적었다(그려진 화면은 「의도적 제외」에 등재할 수 없다 — 하네스가 「등재했는데 DOM에 그려져 있다」로 실패한다). 「의도적 제외」 2건과 「단계별 화면·상태 목록」 35행(화면·상태 집합 불변), 「화면 식별자 규약」의 화면 식별자 목록은 그대로다 — 이번에 더한 것은 앱 크롬 축뿐이고 화면·상태 집합은 늘지 않는다.

- **2026-11-27 (rct_20261107-0001)** — **`codex-task`를 세 화면 목업에 반영하고, 추론 수준 칸을 구현과 같은 컨트롤로 맞춘다 (AC-J1·AC-M4)**: 구현(`web/src/screens/Workspace.tsx`·`web/src/app/workloadKind.ts`·`web/src/app/sessionRoutes.ts`)은 `codex-task`를 codex 계열로 그린다 — 입력 placeholder는 codex-chat과 같은 `send a prompt — runs one Codex turn in the session pod`, 로그인 안내는 타입별로 다른 한 줄(`codex-manager` = `First prompt signs this session in to ChatGPT — …` · `codex-task` = `If this session's login slot is empty, the first prompt signs it in to ChatGPT — …`), 대화 예시는 codex 계열이 같은 갈래를 쓴다. 그런데 목업 `agent-workspace.html`은 이 갈래들이 `codex-manager` 전용이라 `codex-task` 세션이 claude 기본 문장으로 떨어지고 로그인 안내·codex 자격 증명 문구가 빠졌다. `index.html`도 `WS_PAGE`·`typeTag`에 `codex-task`가 없어 그 세션이 `workspace.html`로 링크되고 shell 태그로 보였다. 이번 갱신은 그 세 갈래를 `codex-manager`·`codex-task`가 함께 쓰는 묶음(`CODEX_WORKLOAD_TYPES`)으로 고치고, `codex-task` 예제 세션 1건을 각 화면 목록에 더했다. `new-session.html`의 추론 수준 칸은 목업이 `.seg` 세그먼트 버튼 행인데 구현은 네이티브 `select`(`.field select` — width 100%·40px·radius 10px·13px IBM Plex Mono)에 목업에 없는 힌트 `CLI default leaves the effort to the agent and its model.`를 붙인다 — 목업은 구현과 같은 컨트롤·같은 힌트를 그린다(기존 `.tenant-in` select 와 같은 규칙을 쓴다). mockup 수·매핑 표의 행·패널 구조 상한·여정 커버리지 합계는 변하지 않는다.
- **2026-11-27** — **codex 세션 전용 `Refresh plugin skills` CTA를 화면 목업에 반영 (AC-J7)**. `web/src/screens/Workspace.tsx`는 `codex-manager`·`codex-task` 세션의 Actions 패널에 `.btn.btn-ghost` 버튼(`Refresh plugin skills` · 대기 중 `Refreshing skills…` · title `Fetch the platform plugin skills again — the conversation is kept`)과 결과 알림 카피 5종을 두고 있는데 화면 목업에는 대응 요소가 없었다(`docs/mockups/*.html` 전체에서 `refresh` 0 hit). `agent-workspace.html`의 Lifecycle 패널 액션 줄(`.lc-actions` — 구현 `.action-stack`의 대응물)에 codex 세션에서만 보이는 버튼을 하나 더 그렸다. 라벨·title·대기 중 라벨·결과 알림 카피 5종(`This session has no plugin marketplace to refresh` · `Plugin skills are already up to date` · `Plugin skills refreshed — N added, M updated, K removed` · `Plugin skills refresh between turns — try again when the reply finishes` · `Could not refresh plugin skills: …`)은 구현과 1:1이고, `?refresh=unconfigured|upToDate|changed|busy|failed`로 각 결과를 골라 볼 수 있다(기본은 마켓플레이스가 없는 SUT의 실제 결과). 동결(snapshot) 화면에는 살아 있는 세션 CTA가 없다는 목업의 관례대로 이 버튼도 동결 화면에서는 숨긴다(구현은 `disabled` 로 비활성 표시한다 — 차이는 「패널 구조 차집합」의 후속 대조 대상). **mockup 수·매핑 표의 행·패널 구조 상한·여정 커버리지 합계는 변하지 않는다.**
- **2026-11-25** — **여정 mockup의 `sessions` 화면에 테넌트 필터·태그 (AC-K2·AC-K4)**: `docs/journeys/JRN-idle-resume`·`JRN-manual-freeze`·`JRN-multi-session-switch`·`JRN-session-deletion` 4개 페이지의 `sessions` 화면 5곳에 구현 `web/src/screens/Sessions.tsx` 의 테넌트 필터(전체 · 각 테넌트 · 무소속)와 `web/src/app/SessionCard.tsx` 의 테넌트 태그를 그렸다 — 이전엔 이 페이지들이 구현 화면의 단면이었다(화면 목업 `index.html` 에는 있고 여정 페이지에는 없던 축). 테넌트 필터가 0건을 만들 수 있으므로 `STP-session-list` 밖의 4개 화면에 `empty` 안내가 늘었고 아래 「단계별 화면·상태 목록」의 해당 4행에 `empty` 를 더했다. 테넌트 이름은 자리표시자다(`pocket-aide`·`ops-bot` — 「mockup 내용의 잠정성」 §테넌트 예시와 같다).
- **2026-11-14** — **턴 중 질문 카드 SPA 구현 (AC-E2)**: `web/src/app/QuestionCard.tsx`가 `claude-code` 턴의 `AskUserQuestion`에 답하는 콘솔 안 카드를 그린다. 대응 mockup이 없어 매핑 표에 ❌로 등재했다(매핑된 구현 파일 13→14). `agent-workspace.html`에 질문 대기 상태를 그리는 것은 후속이다.
- **2026-11-07** — **Codex 채팅용·작업용 분리와 추론 수준 (AC-J1·AC-M1·AC-E8·AC-M4)**: `codex`가 `codex-manager`으로 이름이 바뀌고 작업용 `codex-task`가 생기면서 세 mockup을 같은 PR의 SPA 구현과 함께 고쳤다. `new-session.html`은 `codex` 카드를 `codex-manager`으로 바꾸고 `codex-task` 카드(셸·파일 편집·네트워크, 로그인 슬롯)를 더했으며, 모델 아래에 `Reasoning effort` 세그먼트(첫 칸 CLI default = 필드 생략)를 `claude-code`·`codex-task`에서만 보이게 그렸다. `codex-task`의 고정 안내문은 로그인 슬롯(AC-N2) 문장이다(`claude-code`는 게이트웨이 모드에서도 같은 화면이라 안내문을 바꾸지 않았다). `index.html`·`agent-workspace.html`은 타입 리터럴만 `codex-manager`으로 바꿨다. 새 여정 단계 없이 기존 `STP-workload-choice`에 붙였다. mockup 수·매핑 표의 행·패널 구조·여정 커버리지 합계는 변하지 않았다.
- **2026-11-05** — **`codex` 워크로드 타입과 테넌트 반영 (AC-J1·AC-J3 · AC-K2·AC-K4)**: 다섯 번째 워크로드 타입 `codex`(ChatGPT 구독으로 도는 Codex SDK 에이전트)와 ServiceAccount 기반 테넌트가 상류에 들어오면서 세 mockup을 같은 PR의 SPA 구현과 함께 고쳤다. `new-session.html`에 `codex` 타입 카드(문구는 제어면 카탈로그의 description 그대로)와 그 타입의 고정 안내문을 넣고, 타입 카드 앞에 테넌트 선택(기본 No tenant · 고르면 그 테넌트가 받은 타입 카드만 남음)과 테넌트 호출자용 고정 한 줄 `Tenant: <name>`을 쿼리 `?tenancy=`로 갈라 그렸다. `index.html`에는 테넌트 필터(All · 테넌트별 · No tenant, `?tenant=`로 공유)와 카드 푸터의 테넌트 태그, `codex → agent-workspace.html` 경로·`◇ codex` 태그·세션 카드 2건을 더했다. `agent-workspace.html`에는 `codex` 세션 1건을 더해 첫 턴의 ChatGPT 기기 로그인 notice 줄(인증 URL·일회용 코드·로그인 완료)과 입력 줄 아래 안내 한 줄 "First prompt signs this session in to ChatGPT — watch the transcript for a link and code."를 그리고, Workload 패널의 자격 증명 행을 이 타입에서만 `Login: ChatGPT · this session only`로 바꿨다. 테넌트가 하나도 없는 배포에서 두 화면은 이전과 같다. 새 여정 단계 없이 기존 `STP-workload-choice`·`STP-session-list`·`STP-prompt-submit`·`STP-response-watch`에 붙였다. mockup 수·매핑 표의 행·패널 구조·여정 커버리지 합계는 변하지 않았다.
- **2026-11-05** — **`approval-gated` 타입 제거 — 게이트는 타입의 능력으로**: 승인 게이트가 독립 워크로드 타입이 아니라 타입이 갖추는 능력이 되면서(`../prd/approval-gate.md`, AC-F1 폐기) `new-session.html`의 `approval-gated` 카드를 걷고 `minimax-code` 카드를 게이트 타입으로(방패 아이콘·승인 카피·헬퍼 파드 안내문) 바꿨다. `index.html`·`new-session.html`에서 `minimax-code` 세션은 `gated-workspace.html`로 링크되고 `⏸ minimax-code` 태그를 단다. `gated-workspace.html`의 예시 세션·콘솔 라벨·`workloadType=` 줄은 `minimax-code`로, `repo-access.html`의 요청 카드 태그도 `minimax-code`로 고쳤다. 구현(`NewSession.tsx`·`SessionCard.tsx`·`workloadKind.ts`·`sessionRoutes.ts`)도 같은 변경에서 맞췄다. 패널 구조·mockup 수·매핑 행·여정 커버리지는 변하지 않았다.
- **2026-11-04 (rct_20261104-0003)** — **`new-session.html` 고정 안내문을 워크로드별로 (구현이 아니라 목업을 맞춤)**: 안내문이 정적 단일 문장 "Workload type and model are fixed…"라 모델을 고르지 않는 `shell`·`minimax-code`에는 사실과 다른 말(model을 고른다)을 하고 있었다. 구현(`NewSession.tsx`)은 이미 플랫폼 사실대로 워크로드별 문장이고 `web/e2e/journeys/j6-model-selection.spec.ts`가 agent 문장을 단언하므로, 구현을 되돌리지 않고 `pickType`이 타입별로 같은 4개 문장을 고르게 했다. 허용목록 이탈이 아니라 목업·구현 카피 일치. 패널 구조·mockup 수·매핑·여정 커버리지는 변하지 않았다.
- **2026-11-01 (2)** — **`minimax-code` 갈래를 목업에 반영 (AC-G1)**: 4번째 워크로드 타입 `minimax-code`(PRD `docs/prd/minimax-code-workload.md` AC-G1~G6)가 세션 목록과 에이전트 작업 화면에 반영되지 않은 채 있었다 — `agent-workspace.html`은 "minimax-code" 0건인 claude-code 고정값이었고(`claude-code session` · `Type: claude-code` · `workloadType=claude-code`), `index.html`의 `WS_PAGE`에 minimax-code가 없어 그 타입의 세션 카드가 쉘 화면(`workspace.html`)으로 링크되고 타입 태그도 찍히지 않았다. `agent-workspace.html`의 콘솔 라벨·입력 placeholder·Workload 패널의 `Type`·터미널의 `workloadType=` 줄을 세션의 타입에서 나오게 하고 minimax-code 세션 예시 1건을 추가했으며, `index.html`에 `minimax-code → agent-workspace.html` 경로와 `◇ minimax-code` 태그와 세션 카드 1건을 넣었다. claude-code 갈래의 입력 placeholder 문구(목업 "streams one claude -p response" 대 구현 "runs claude -p once in the session pod")는 2026-08-08 출처의 기존 차이라 목업 카피를 그대로 두고 이번 변경에서 닫지 않았다. mockup 수·매핑 표의 행·패널 구조·여정 커버리지는 변하지 않았다.
- **2026-11-01** — **CRIU 퇴역 반영 (AC-D4 개정)**: 모든 타입의 동결이 파일시스템 아카이브로 통일되고 쉘 복원이 「홈 디렉터리 파일·출력 이력을 가진 새 쉘」로 바뀐 것을 화면 카피에 맞췄다. `restore.html`·`workspace.html`의 복원 오버레이·콘솔·Shell state 패널에서 CRIU·프로세스 트리 보존 서술을 걷고 보존되는 것/되지 않는 것을 나눠 적었으며, `index.html`·`new-session.html` 카드의 `checkpoint` 라벨을 `archive`로, `agent-workspace.html`·`gated-workspace.html`의 「no CRIU」 문구를 걷었다. 같은 변경에서 SPA(`Restore.tsx`·`SessionCard.tsx`)도 같은 어휘로 갱신했다. 패널 구조·mockup 수·매핑·여정 커버리지는 변하지 않았다.
- **2026-10-24 (3)** — **레포 접근 화면의 앱 자체 로그인 제거**: control plane 전체가 배포의 Authelia forward-auth 뒤로 옮겨 가 화면의 OIDC 로그인이 중복이 됐으므로, `repo-access.html`에서 로그인 안내 화면·상태 전환·「Signed in as」 줄을 지우고, 허용 목록 표의 「Added by」 열을 「Source」(직접 추가 / 요청 허락)로 바꾼 뒤 `RepoAccess.tsx`도 같이 맞췄다. mockup 수·매핑·여정 커버리지는 변하지 않았다.
- **2026-10-24 (2)** — **레포 접근 화면 SPA 구현**: `web/src/screens/RepoAccess.tsx`(+ `RepoAccess.css`)가 `repo-access.html`을 `/access` 경로로 구현해, 이 mockup을 「구현이 없는 mockup」에서 화면 ↔ mockup 매핑 표로 옮겼다(매핑된 구현 파일 11→13). mockup 수·여정 커버리지는 변하지 않았다.
- **2026-10-24** — **`JRN-repo-access` 신설에 따른 mockup·여정 페이지 추가**: 비공개 레포 허용 목록과 접근 요청(PRD `repo-access`, AC-H1~H5)을 위해 화면 단위 mockup `repo-access.html`(대기 요청 카드·허용 목록 표·추가 입력·로그인 안내)과 여정 페이지 `journeys/JRN-repo-access/`(세션 콘솔 → 레포 접근 화면 → 허락 → 비공개 클론)를 신설했다. SPA 구현이 아직 없어 `repo-access.html`은 「구현이 없는 mockup」에 구현 신호 `RepoAccess`로 등재했다. 여정 9→10, 단계 33→37, mockup 6→7, 요약 ✅18→20 / ⚠️5→7, 여정 페이지 8/8→9/9. 두 신설 파일을 토큰 복제 원장에 `DUP`로 등재했고 유지비 문구를 게이트 계산값 7~18곳으로 갱신했다.
- **2026-09-03 (11)** — **여정 mockup lifecycle 클러스터 3종 신설**: `JRN-idle-resume`(4단계) · `JRN-manual-freeze`(3단계) · `JRN-session-deletion`(3단계) 페이지를 신설해 여정 mockup 커버리지가 **2 / 8 → 5 / 8** 이 되었다. 세 여정은 분기표가 서로를 가리켜 한 슬라이스로 묶어야 재작업이 없다. 파일럿 2종이 걸어둔 미승급 링크 6건 중 5건을 실링크로 승급했고(남은 1건은 `JRN-multi-session-switch` 대상), 하네스에 **승급 링크의 페이지 간 딥링크 검증**과 **예외 등재 여정 갈래(`data-branch-excepted`) 검사**를 더했다. **화면 단위 mockup 6종과 위의 커버리지 표는 건드리지 않았다** — 두 층위는 별개 지표다.
- **2026-09-03 (10)** — **여정 mockup 층위 신설**: 이 문서에 `docs/journeys/` 여정→페이지 매핑 표를 더하고, 여정 페이지 2종(`JRN-session-creation`·`JRN-shell-interaction`)과 마크업 규약(`../journeys/README.md`), 집행 하네스 `tools/journey-prototype.test.mjs` + CI `docs-journey-mockup` 을 신설했다. **화면 단위 mockup 6종과 위의 커버리지 표는 건드리지 않았다** — 두 층위는 별개 지표다.
- **2026-09-03 (9)** — **보조 파드를 헬퍼 파드 하나로 통합**: 상류에서 MCP와 credential-proxy를 별개 파드가 아니라 **한 헬퍼 파드의 컨테이너 둘**로 확정하여(AC-F4) Egress 패널을 헬퍼 파드 한 항목 + 컨테이너 두 줄로 접고, 자격 증명 행을 "mcp container / proxy container"로, 파드 표기를 둘로 줄였다. **mockup 수·커버리지·요약은 변하지 않는다.** 새 토큰 없이 기존 인라인 클래스만 재사용했다.
- **2026-09-03 (8)** — **공급자 프록시를 보조 파드로 이관**: AC-F2의 열린 결정이 ①(프록시를 사이드카에서 보조 파드로 분리)으로 확정되어 `gated-workspace.html`의 Egress 패널에서 경고(⚠️ 공급자 HTTPS가 허용 목록에 있음)를 걷어내고 허용 항목에 프록시 파드를, 차단 항목에 "공급자 API 직접"을 넣었다. Workload 패널의 자격 증명 행을 파드별 배치(게이트웨이 키=MCP · 공급자 토큰=프록시 · 워크로드 파드=없음)로 바꾸고, 파드 표기를 셋으로 확장했다. **mockup 수·단계 커버리지·요약은 변하지 않는다** — 같은 화면의 내용 갱신이다. 새 토큰·컴포넌트 없이 기존 인라인 클래스(`.eg`·`.ctx-note`·`.kv`)만 재사용했다.
- **2026-09-03 (7)** — **`approval-gated` 타입 신설에 따른 mockup 확충**: `gated-workspace.html` 신규 작성(승인 대기 배지·승인/거절 verdict·Approvals 패널·Egress 허용 목록 패널·공유 볼륨 행), `new-session.html`에 세 번째 타입 카드 추가(`STP-workload-choice`), `index.html` 카드의 타입 태그·링크 분기를 3종으로 확장. 여정 8→9, 단계 29→33, mockup 5→6, 요약 ✅15→18 / ❌6→7. 신규 여정의 ❌ 1건(`STP-approval-decide`)은 결정 화면이 이 레포 밖이라는 사실이 드러난 결과다. 임의 스타일 mockup 5→6(토큰 중복 6곳→7곳).
- **2026-08-30 (6)** — **여정 문서 전면 재작성에 따른 매핑 갱신**: 단계 식별자가 순번에서 슬러그로 전환되어 이 문서의 매핑을 여정별 표로 재구성했다. 여정 6→8(`JRN-manual-freeze`·`JRN-session-deletion` 신설), 단계 23→29, 요약 ✅14→15 / ⚠️4→5 / ❌2→6 / ⚪3. **mockup 파일 자체는 변경 없음** — 늘어난 ❌는 새로 문서화된 흐름(수동 동결 결정·세션 삭제)이 mockup에 없다는 사실이 드러난 결과다.
- **2026-08-09 (5)** — **J6 live output UX 갱신**: `agent-workspace.html`이 passive SSE 연결 상태와 실행 중 자동 append, `nextOffset` cursor 재개, snapshot Restore 전환을 표현하도록 갱신했다. 서버 run/queue 수는 추정하지 않으며 mockup 수·커버리지 합계는 변하지 않았다.
- **2026-08-08 (3)** — **J6 신설에 따른 mockup 확충**: `agent-workspace.html` 신규 작성(J6-S2~S5), `new-session.html`에 workload type·model 선택 추가(J6-S1 · V8), `workspace.html`에 Shell state 패널 추가(J5-S4 ❌→✅), `index.html` 카드에 workloadType 태그·타입별 링크 분기 추가, `restore.html` 콘솔을 쉘 기준으로 갱신(옛 key/value 예시 제거). mockup 4→5, 단계 총계 18→23, 요약 ✅8→14 / ❌3→2. **V8 시각화 부재(🔴) 해소.**
- **2026-07-01 (2)** — `workspace.html` session shell 콘솔을 쉘 명령 기준으로 갱신(key/value write 예시 제거 → `$` 프롬프트·쉘 stdout·복원 시 env/cwd 보존 시연). J5-S1~S3 ⚠️→✅, 요약 ✅8/⚠️4/❌3/⚪3. 디자인/레이아웃·임의 스타일 상태는 변화 없음.
- **2026-07-01** — 인터랙티브 쉘 확정(당시 가치 V6, 2026-08-08 삭제)에 따른 J5 신설 반영. `workspace.html`을 J5-S1~S3에 매핑(당시 콘솔 내용 갱신 필요=⚠️), J5-S4는 전용 화면 없음(❌). 단계 총계 14→18.
- **2026-06-27** — mockup 4종(index/new-session/restore/workspace) 매핑 최초 기록(인덱스 신설). restore/workspace의 J4 동시 접근 패널 제거 반영.
