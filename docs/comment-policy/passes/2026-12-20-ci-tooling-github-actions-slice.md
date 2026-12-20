# 2026-12-20 — CI 검사기·셸 도구 축 · GitHub Actions 축 주석 필요성 판정

대상 파일: `scripts/check-docs-hub.py` · `scripts/check-fidelity-allowlist.py` · `scripts/check_comment_policy.py` · `scripts/e2e/api_shard.py` · `scripts/e2e/up.sh` · `.github/workflows/e2e.yml` · `.github/workflows/image.yml` · `.github/workflows/pr.yml`

판정 **396줄 — 제거 25 · 유지 371**(L 표 268줄·D 표 113줄·E 표 15줄 중).

판정 기준은 `docs/comment-policy/README.md` 「필요성 시험」이다 — *「이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을 치르는가?」*. 사유를 한 문장으로 댄 수 없는 주석은 지웠다.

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

## 유지 목록 (371줄)

| 파일 · 묶음 | 유지 사유(한 문장) |
| --- | --- |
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
| `.github/workflows/e2e.yml` — 머리 계약 블록 (L 29줄) | 이 워크플로는 PR head SHA 로 태그된 발행 이미지를 kind 에 싣고 그 태그가 없는 PR 은 이미지 발행이 끝날 때까지 기다리는 계약이며 이 파일 경로를 `scripts/check-fidelity-allowlist.py` 와 reconciler 모델이 함께 스캔한다 — 지우면 머신이 읽는 지시자가 사라져 경로를 함부로 바꿀 수 있다. |
| `.github/workflows/e2e.yml` — 잡 순서 근거 (L 8줄) | kind 생성이 잡의 첫 단계에서 백그라운드로 돌아야 이미지 pull 과 fixture 빌드가 겹칠 수 있고 `kind load` 는 노드의 containerd 만 쓰므로 Ready 를 기다리지 않는다는 사실은 단계 순서를 뒤집으면 그대로 깨진다 — 지우면 잡을 재배치하다가 e2e 가 90초짜리 의문으로 끝난다. |
| `.github/workflows/e2e.yml` — 도구 준비 근거 (L 5줄) | fixture 빌드가 PocketAide·drop 을 소스에서 함께 만들어서 Go 도구 체인이 필요하고 Playwright 설치는 apt 미러가 느려 잡을 덮어쓰는 사이 미리 시작한다는 사실은 코드가 이미 말하지 않는다 — 지우면 브라우저 설치가 잡 전체를 붙잡는다. |
| `.github/workflows/e2e.yml` — 발행 이미지 pull 근거 (L 5줄) | pull 은 `image.yml` 이 발행한 태그를 로컬 태그로 다시 붙여야 `make e2e-up` 이 어느 환경에서든 같은 뜻이고 태그가 없으면 발행이 끝날 때까지 재시도하며 발행 실패는 대기도 실패로 끝난다는 계약은 스크립트 안에서만 성립한다 — 지우면 로컬 빌드와 발행 바이트가 갈라진다. |
| `.github/workflows/e2e.yml` — 배포·타임아웃 근거 (L 8줄) | 배포는 이미지를 kind 에 싣고 오버레이를 적용한 뒤 8080 포트를 직접 긁어 확인하며 `go test -timeout=30m` 은 패키지당 기본 10분 한도로는 pod 하나를 띄우는 이 패키지를 못 담기 때문에 명시하는 것 — 지우면 테스트가 느린 러너와 멈춘 테스트를 구분하지 못한다. |
| `.github/workflows/e2e.yml` — fail-fast 근거 (L 1줄) | `fail-fast: false` 는 한 셰이드가 빨간색일 때 다른 셰드의 결과를 가리지 않기 위한 값이다 — 지우면 한 셰드의 실패가 나머지 셰드의 결과를 숨겨 원인을 볼 단서가 사라진다. |
| `.github/workflows/e2e.yml` — 줄 끝 주석 (E 5줄) | 줄 끝에 붙은 주석은 값 옆에 둔 이유(`actions: read` 가 이 실행의 잡 목록을 봐야 하는 이유 등)라 줄을 떼면 읽는 사람이 그 권한을 왜 넓히는지 알 수 없다 — 지우면 권한 상한이 임의로 보인다. |
| `.github/workflows/image.yml` — 머리 (L 24줄) | 이미지는 커밋 SHA 태그 하나로만 발행하고 운영이 무엇을 돌리는지는 deploy 브랜치의 마지막 커밋만 정본이며 경로 필터가 어떤 머지를 운영에 닿게 하는지가 여기 적혀 있다 — 지우면 태그 규칙과 운영 반영 규칙을 복원할 곳이 없다. |
| `.github/workflows/image.yml` — 실행 설정 (L 7줄) | 경로 필터의 패턴 순서가 뒤집히면 `!**/*.md` 가 먼저 맞을 수 있고 동시성 그룹과 SHA 환경변수는 PR 머지 커밋이 아니라 머지 head SHA 를 빌드해 태그와 이미지가 어긋나는 사고를 막는다 — 지우면 PR 이 다른 커밋의 이미지를 검증하게 된다. |
| `.github/workflows/image.yml` — provenance 단일 플랫폼 (L 2줄) | provenance 를 켜면 manifest list 가 붙어 e2e 의 `kind load` 경로와 노드 pull 경로가 갈라지므로 이 워크플로는 단일 arm64 이미지를 그대로 발행한다 — 지우면 e2e 가 이미지 pull 에서 실패한다. |
| `.github/workflows/image.yml` — pin 잡 (L 4줄) | pin 은 모든 매트릭스 leg 가 끝나야 하고 main push 에서만 돌아야 하며 이 잡만이 `contents: write` 를 갖는다 — 지우면 PR 이 운영 매니페스트를 고정하거나 조용히 실패하는 pin 이 생긴다. |
| `.github/workflows/image.yml` — 고정 대상 자리·검증 (L 8줄) | 고칠 자리는 control-plane 의 `image:` 줄과 data-plane 의 `DATA_PLANE_*_IMAGE` 값이고 파일을 나열하지 않고 `deploy/` 전체를 훑어야 새 참조도 빠짐없이 고정되며 고정되지 않은 참조가 남으면 실패한다 — 지우면 배포된 커밋과 이미지가 어긋나고 오류도 조용히 지나간다. |
| `.github/workflows/image.yml` — deploy 발행·조상 판정·lease (L 9줄) | main 은 ruleset 로 보호되어 봇 커밋이 막혀 있으므로 deploy 브랜치에 force-push 하고 늦게 끝난 옛 실행이 새 배포를 덮지 않게 조상 판정을 하며 lease 로 먼저 밀려난 경우를 막는다 — 지우면 늦은 실행이 최신 배포를 되돌린다. |
| `.github/workflows/pr.yml` — 머리 계약 블록 (L 21줄) | 이 워크플로가 브랜치 보호의 유일한 required check `pr-gate` 이며 e2e 는 `needs: image` 를 기다리지 않고 잡 안에서 태그를 기다리므로 경로 필터와 `if: always()` 까지 포함해 전체 판정 규칙이 여기에 있다 — 지우면 게이트가 어떤 잡을 언제 통과로 치는지 알 수 없다. |
| `.github/workflows/pr.yml` — concurrency (L 1줄) | 새 push 가 오면 이전 실행을 취소해야 러너를 놓지 않는다 — 지우면 옛 실행이 끝날 때까지 새 실행이 기다려 게이트가 늦게 판정된다. |
| `.github/workflows/pr.yml` — Playwright 버전 (L 2줄) | journey 잡의 Playwright 컨테이너 태그는 하네스 락파일에서 읽어야 의존성 갱신 때 버전이 조용히 어긋나지 않는다 — 지우면 브라우저 빌드와 라이브러리 버전이 서로 다른 상태로 조용히 어긋난다. |
| `.github/workflows/pr.yml` — 호출 권한 상한 (L 3줄) | GitHub 는 호출되는 워크플로의 모든 job 권한을 실행 전에 검증하므로 호출하는 쪽 상한도 pin 잡의 `contents: write` 만큼 열어야 한다 — 지우면 호출이 권한 부족으로 실패한다. |
| `.github/workflows/pr.yml` — pr-gate (L 6줄) | `if: always()` 를 빼면 선행 잡이 실패했을 때 required check 가 skipped 로 통과되어 게이트가 가장 필요한 순간에 열린다 — 지우면 실패한 잡을 통과로 본다. |
| `.github/workflows/pr.yml` — 줄 끝 주석 (E 1줄) | 줄 끝 주석은 `pull-requests: read` 권한이 paths-filter 가 PR 변경 파일을 API 로 읽는 데 필요하다는 이유라 줄을 떼면 권한이 임의로 보인다 — 지우면 경로 필터가 조용히 비어 있다. |

## 남은 것

- 이 패스는 원장 14개 행(L 6행·D 4행·E 4행)을 `완료` 로 올렸다.
- 이 축에서 아직 미판정인 것은 `scripts/check-render-fidelity.py`(열린 형제 PR #353 이 같은 파일을 고친다)·`.github/workflows/test.yml`(400줄 예산 소진)·`scripts/experiments/pretooluse-probe/*`(열린 PR #396 이 같은 파일을 고친다)이다.
