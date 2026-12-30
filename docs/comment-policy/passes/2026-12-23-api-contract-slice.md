# 2026-12-23 판정 패스 — API·저장 계약 축 주석 필요성 판정 (rct_20261206-0001)

원장 L 표의 미점유 덩어리 하나 — **API·저장 계약 축 7개 파일 251줄** — 를 필요성 시험으로 판정했다.
**제거 10 · 유지 241**. 코드 동작은 한 줄도 바꾸지 않았다.

직전 시도(PR #422)가 잡았던 어댑터·아카이브 축 6개 파일은 **400줄 예산 안에서 row #22 의 미점유 덩어리
(399줄)와 함께 가져갈 수 없어**(251 + 399 = 650) 다음 판정 슬라이스로 넘긴다. 원장 9개 파일 행은 이 판정
파일의 7개 파일과 남은 2개 파일이 섞여 있어 **파일 집합 기준으로 두 행으로 나누었다** — 원장 형식의
범위 불변식(행 사이 파일 집합은 서로소, 합집합 = 실측 파일 집합)을 지킨 분할이다.

## 판정 절차

필요성 시험은 하나다 — *"이 주석을 지우면, 이 코드를 고치러 온 사람이 틀린 판단을 하거나 그 판단에
필요한 사실을 확인하는 데 상당한 비용을 치르는가?"* 예라면 그 결과를 적은 한 문장이 유지 사유다.
**사유를 한 문장으로 댈 수 없으면 지운다** — 애매함은 보존의 근거가 아니다.

## 걷은 것 — 10줄

| 파일 | 주석 | 왜 걷는가 |
| --- | --- | --- |
| `control-plane/internal/api/api.go` | `// ---- request/response DTOs ----` | 장식·구분선 — 파일 안의 절 경계는 심볼 이름과 gofmt 이 이미 말하고, 지워도 어느 절인지 찾는 비용이 늘지 않는다. |
| `control-plane/internal/api/api.go` | `// Model is raw for the same reason; its contract is AC-E6.` | 선언 재진술 + 문서 재진술 — 같은 struct 의 바로 위 주석이 raw 인 이유를 이미 말하고, 남는 것은 AC-E6 이라는 문서 포인터뿐이다. |
| `control-plane/internal/api/api.go` | `// ReasoningEffort is raw for the same reason; its contract is AC-E8.` | 선언 재진술 + 문서 재진술 — 같은 형태. 「같은 이유」는 바로 위 주석이 말하고 남는 것은 AC-E8 포인터뿐이다. |
| `control-plane/internal/api/api.go` | `// ---- handlers ----` | 장식·구분선 — 함수 이름이 어느 구간인지 말하고 지워도 어느 절인지 찾는 비용이 늘지 않는다. |
| `control-plane/internal/api/api.go` | `// ---- tenancy ----` | 장식·구분선 — 같은 형태. |
| `control-plane/internal/api/api.go` | `// ---- helpers ----` | 장식·구분선 — 같은 형태. |
| `control-plane/internal/api/api_test.go` | `// switch (active -> active no-op)` | 단언 재진술 — 바로 아래 코드가 active → active 전환이 무연산이라는 것을 그대로 단언한다. |
| `control-plane/internal/api/config_test.go` | `// ReasoningEfforts is AC-E8's per-type list.` | 선언 재진술 + 문서 재진술 — 필드 이름과 타입이 이미 말하고 남는 것은 AC-E8 포인터뿐이다. |
| `control-plane/internal/api/workload_type_test.go` | `// AC-G1: the model contract is AC-E6's, unchanged.` | 문서 재진술 + 작업 흔적 — 「unchanged」 는 이 판정이 왜 있는지가 아니라 앞선 판정과의 관계를 적은 것이고 계약의 근거는 AC-E6 문서에 있다. |
| `control-plane/internal/static/static.go` | `// Handler returns an http.Handler that serves the SPA.` | 선언 재진술 — 시그니처가 이미 말하고 SPA 를 serve 한다는 사실은 패키지 주석이 이미 말한다. |

## 유지 — 같은 사유를 공유하는 묶음마다 한 문장

| 묶음 | 파일 | 줄 | 유지 사유 |
| --- | --- | ---: | --- |
| api.go | `control-plane/internal/api/api.go` | 166 | API 계약 — 라우트 설계(DTO·테넌시·work 기록·monitor 회차)와 옵션·첨부 업로드의 경계(AC-D2·AC-E2·AC-J5·AC-K1·AC-N9·AC-N11·AC-N16)는 라우트 목록·필드 타입만으로는 복원되지 않는 계약이라 남긴다. |
| api_test.go | `control-plane/internal/api/api_test.go` | 5 | 시험 계약 — 어느 AC 를 어느 경로로 검증하는지와 쓰기 페이로드가 커서로 다시 읽혀야 하는 모양이 테스트 이름에 없다. |
| config_test.go | `control-plane/internal/api/config_test.go` | 6 | 시험 계약 — 카탈로그는 UI 피커이지 호환성 allowlist 가 아니고 null 은 생략 키와 다르고 승인 게이트는 타입이 아니라 능력이다(AC-E8·AC-F2~F6·AC-L1). |
| workload_type_test.go | `control-plane/internal/api/workload_type_test.go` | 12 | 시험 계약 — 작업 유형과 모델은 세션 수명 내 불변이고 권한 모드는 요청 본문에 없는 필드라 쓰기가 거부된다(AC-E1·AC-E2·AC-E6·AC-G1). |
| approval_idle_test.go | `control-plane/internal/service/approval_idle_test.go` | 20 | 시험 계약 — idle 정지는 AC-F3 때문이지 스냅샷 전략이 없어서가 아니며 사람이 답하는 동안에만 카운트가 잡힌다. |
| static.go | `control-plane/internal/static/static.go` | 8 | 패키지 doc — SPA 를 임베드해 한 포트에서 API 와 UI 를 함께 serve 하고 make build 전에 web 빌드가 먼저 필요하며 committed placeholder 가 embed 를 살린다. |
| store.go | `control-plane/internal/store/store.go` | 24 | 포트·동시성 계약 — 세션 메타데이터의 진실 원천이며 상태 전이와 점유 청가가 원자적이어야 하고 CAS 는 from 이 아니면 ErrConflict 이며 락은 token 으로 소유자를 식별해 aggregate 연산과 Unlock 을 fence 한다. |

합계 **유지 241줄** — 원장 L 표의 `완료` 행 241줄과 일치한다.

## 코드 동작은 변하지 않는다

바뀐 줄이 **전부 주석**임을 `git diff` 로 확인했다 — 주석이 아닌 코드 줄의 추가·삭제·변경은 0건이다.

## 남는 것

- **원장 L 표의 `완료` 행은 241줄 1개** — 이번 패스의 7개 파일이다.
- 원장 9개 파일 행을 나눈 뒤 남은 2개 파일 행(`main_test.go` 1줄 · `memory_test.go` 7줄)은 열린 PR(#127·#408)이
  손대므로 필요성 판정 대기다(8줄).
- **row #22 의 미점유 덩어리(8개 파일 399줄)** 는 다음 판정 슬라이스 몫이다.
- **D·E 표면은 미판정으로 남는다.**
