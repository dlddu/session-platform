# 2026-12-12 — CI 검사기·셸 도구 축 주석 필요성 판정

대상 파일: `scripts/check-docs-hub.py` · `scripts/check-fidelity-allowlist.py` · `scripts/check_comment_policy.py` · `scripts/e2e/api_shard.py` · `scripts/e2e/up.sh` · `scripts/e2e/fixtures.sh`

판정 **262줄 — 제거 25 · 유지 237**(L 표 140줄·D 표 113줄·E 표 9줄 중).

판정 기준은 `docs/comment-policy/README.md` 「필요성 시험」이다 — *「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」*. 사유를 한 문장으로 댈 수 없는 주석은 지웠다.

## 제거 목록 (25줄)

| 파일 | 좌표 | 지운 주석 | 이미 말하는 곳 |
| --- | --- | --- | --- |
| `scripts/check-fidelity-allowlist.py` | 스캔 정의 블록 머리 | `# --- 모델 as-is 버전 스크립트와 동기화되는 스캔 정의 ---` | 장식·구분선 — 코드 위치를 말하지 않는다 |
| `scripts/check-fidelity-allowlist.py` | 스캔 정의 블록 머리 | `# --- 코드 스캔 ---` | 장식·구분선 |
| `scripts/check-fidelity-allowlist.py` | 문서 파싱 블록 머리 | `# --- 문서 파싱 ---` | 장식·구분선 |
| `scripts/check-fidelity-allowlist.py` | 등재 표 블록 머리 | `# --- 등재 표 (registry): CODE \| 카테고리 \| 구동 구간 \| 잔여 ---` | 열 이름은 이 파일 docstring의 R2 가 이미 적고 파서는 위치로 읽는다 |
| `scripts/check-fidelity-allowlist.py` | 미해소 위반 블록 머리 | `# --- 미해소 위반 (violations): 파일 \| 토큰 \| 무엇을 위조하는가 \| 제거 경로 ---` | 열 이름은 이 파일 docstring의 R9 가 이미 적는다 |
| `scripts/check-fidelity-allowlist.py` | 회계 표 블록 머리 | `# --- 회계 표 (ledger): 파일 \| 토큰 \| CODE \| 사유 ---` | 열 이름은 이 파일 docstring의 R3·R5 가 이미 적는다 |
| `scripts/check-fidelity-allowlist.py` | 대조 블록 머리 | `# --- 코드 스캔과 대조 ---` | 장식·구분선 |
| `scripts/check-fidelity-allowlist.py` | 집계 블록 머리 | `# --- 집계 ---` | 장식·구분선 |
| `scripts/check_comment_policy.py` | 원장 형식 블록 머리 | `# ── 원장 형식 ──` | 장식·구분선 |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R1 — 범위의 실재와 유효성` | 이 파일 docstring의 R1 항목 |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R2 — 등재값 ↔ 재측정` | 이 파일 docstring의 R2 항목 |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R3 — 범위 간 이중 계상` | 이 파일 docstring의 R3 항목 |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R4 — 전수(합집합 == 실측 파일 집합). 빠진 파일의 주석은 영원히 미판정으로 남는다.` | 이 파일 docstring의 R4 항목(같은 경고 포함) |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R5 — 판정 칸 표기 유효성` | 이 파일 docstring의 R5 항목 |
| `scripts/check_comment_policy.py` | `check_surface` 앞 | `# R6 — 줄 번호 좌표 금지(정책 디렉터리의 모든 마크다운)` | 이 파일 docstring의 R6 항목 |
| `scripts/check_comment_policy.py` | `main` 표면 집계 앞 | `# L — 모델 as-is 지문의 lines=·files= 값과 같은 표면.` | 이 파일 docstring의 표면 절 |
| `scripts/check_comment_policy.py` | `main` 표면 집계 앞 | `# D·E — 둘째 진단 줄 docstring=… eol=… unparsed=… 의 표면.` | 이 파일 docstring의 표면 절 |
| `scripts/check-fidelity-allowlist.py` | 표 행 구분선 판정 | `# 구분선` | 아래 코드가 구분선 행을 건너뛴다 |
| `scripts/check-fidelity-allowlist.py` | 표 헤더 판정 | `# 첫 행은 헤더` | 아래 코드가 헤더 행을 건너뛴다 |
| `scripts/check_comment_policy.py` | 표 행 구분선 판정 | `# 구분선` | 아래 코드가 구분선 행을 건너뛴다 |
| `scripts/check_comment_policy.py` | 표 헤더 판정 | `# 구분선 바로 앞 = 헤더` | 아래 코드가 헤더 행을 건너뛴다 |
| `scripts/check-fidelity-allowlist.py` | docstring `scan` | `(파일, 토큰) 쌍 집합과 CODE -> 마커가 있는 파일 집합을 돌려준다.` | 함수 이름과 시그니처가 반환값의 모양을 말한다 |
| `scripts/check_comment_policy.py` | docstring `policy_docs` | `R6 가 보는 범위 — 정책 디렉터리 안의 모든 마크다운(정렬).` | 함수 이름과 반환문이 범위를 말한다 |
| `scripts/e2e/up.sh` | 머리 사용 예시 블록 | `# scripts/e2e/up.sh # create cluster (if needed) + build + load + deploy` | 첫머리 설명과 단계 이름이 말한다 |
| `scripts/e2e/up.sh` | 머리 사용 예시 블록 | `# SKIP_IMAGE_BUILD=1 scripts/e2e/up.sh # same, but images are already built locally` | 이 스크립트 안의 SKIP_IMAGE_BUILD 설명이 말한다 |

## 유지 목록 (237줄)

| 파일 · 묶음 | 유지 사유(한 문장) |
| --- | --- |
| `scripts/check-docs-hub.py` — docstring 11줄 | 허브는 문서의 반영물이므로 문서를 더한 PR이 허브를 고치지 않으면 그 문서가 포털에서 보이지 않는다 — 사람이 기억해야만 지켜지던 규칙을 집합 비교로 강제하는 이유가 여기 있다. |
| `scripts/check-fidelity-allowlist.py` — docstring R1~R11 (45줄) | 충실도 허용목록의 등재·회계·차단 요인 판정 규칙은 `docs/test/e2e.md` 와 대조해야 의미가 있고 규칙 문구 자체가 이 스크립트의 계약이다 — 지우면 어느 CODE 가 왜 통과 기준을 벗어나는지 복원할 곳이 없어진다. |
| `scripts/check-fidelity-allowlist.py` — L 24줄 | 금지·해소·소관·재검토 시점의 계약과 대안 순서(POSIX grep 왼쪽 최장 일치)·대조 범위는 코드 형태만으로는 보이지 않으며 이 파일의 docstring이 말하는 것의 운용 조건이다 — 지우면 판정을 통과시키려고 조건을 바꿔도 그 이유를 알 수 없다. |
| `scripts/check-fidelity-allowlist.py` — E 2줄 | 회계 표의 자리표 CODE 두 개는 문서 표와 대조하는 기준값이라 값의 의미를 잃는다 — 지우면 이 표가 '등재 대상 아님'을 뜻하는지 알 수 없다. |
| `scripts/check_comment_policy.py` — docstring 49줄 | R1~R6 규칙과 게이트가 재는 표면의 정의는 이 체커가 무엇을 보장하는지 말하는 유일한 자리다 — 지우면 게이트가 초록으로 새어 나가는 사고의 경로를 알 수 없다. |
| `scripts/check_comment_policy.py` — L 38줄 | 모델 as-is 스크립트와 글자 그대로여야 한다는 동기화 계약과 제외·언어군·표면의 선택 기준은 코드만으로는 복원할 수 없다 — 하나라도 갈리면 게이트가 세는 지문과 모델이 관측하는 지문이 달라진다. |
| `scripts/check_comment_policy.py` — E 3줄 | 미분류 파일이 지문에 들어가는 이유와 NONE·MIXED·MARKUP 언어군이 D·E 표면을 보지 않는 이유는 탐색 범위가 조용히 줄어드는 사고를 막는 근거다 — 지우면 표면 축소 경고가 사라진다. |
| `scripts/e2e/api_shard.py` — docstring 6줄 | 샤드를 가장 오래 걸리는 테스트부터(LPT) 나누는 근거와 측정 시간 표의 출처는 코드만으로는 복원되지 않는다 — 라운드로빈으로 돌다가 어떤 샤드가 임계 경로가 됐는지 안다. |
| `scripts/e2e/up.sh` — L 44줄 | 데이터 평면 이미지를 로컬에서 만들어 kind 에 싣는 이유와 e2e SUT 의 준비 순서(MinIO·provider·승인 게이트웨이·fetch-origin·e2e-drop·RWX 프로비저너)는 첫 요청이 리스너 준비를 기다리지 않으면 도구 실패로 오인되는 사고를 막는 계약이다 — 지우면 e2e 실패의 원인이 90초짜리 의문으로 남는다. |
| `scripts/e2e/fixtures.sh` — L 15줄 | 외부 서비스(PocketAide·drop)를 커밋에 고정해 함께 빌드하는 이유와 그 SHA 를 옮겨야 하는 시점은 pin 이 무엇을 보장하는지 모르면 아무도 옮기지 않는다 — 지우면 승인 게이트웨이와 파일 공유의 외부 API 변경이 조용히 깨진다. |

## 남은 것

- 이 패스는 원장 10개 행(`L 4행·D 4행·E 2행`)을 `완료` 로 올렸다.
- 이 축에서 아직 미판정인 것은 `scripts/check-render-fidelity.py`와 `scripts/e2e/check-scenario-mapping.sh`(열린 PR이 같은 파일을 고친다)·`scripts/experiments/pretooluse-probe/*`·`.github/workflows/*` 이다.