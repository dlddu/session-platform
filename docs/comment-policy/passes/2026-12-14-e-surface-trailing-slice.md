# 2026-12-14 주석 필요성 판정 패스 — E 표면 줄 끝·줄 중간 주석 슬라이스

## 범위

원장 E 표면 4행 / 주석 14줄 (제거 0 · 유지 14).

정의 「판정 슬라이스」 의 400줄 예산 안이지만 미판정 풀 가운데 **열린 형제 task 의 PR 이 원장 행을 닫지 않았고, 그 행의 파일을 고치는 열린 PR 도 없는** 몫만 가져왔다.

| 원장 행 | 파일 | 주석 줄 | 지문 |
| --- | --- | ---: | --- |
| E | `control-plane/test/e2e_f6_credential_split_test.go` | 1 | `3466c59acb86` |
| E | `data-plane/cmd/agent/session_mcp_git_push.go` | 2 | `efbad520777b` |
| E | `data-plane/cmd/agent/prompt_harness_guard_test.go` | 9 | `f6a22dd4e6ae` |
| E | `data-plane/cmd/agent/scrollback_mirror_test.go` | 2 | `f7816a642875` |

## 유지 목록 (필요 사유 한 문장)

| # | 주석 | 필요 사유 |
| --- | --- | --- |
| 1 | `control-plane/test/e2e_f6_credential_split_test.go` — `TestApprovalGateCredentialSplit_OnTheDeployedSUT` 의 조기 반환 분기 | 클러스터 없이 이 시험이 조용히 끝나도 되는 이유(선 계약은 create 가 이미 단정하고 나머지 단언은 클러스터가 필요함)를 말한다 — 조용한 반환을 버그로 오판하지 않게 하는 값이다. |
| 2 | `data-plane/cmd/agent/session_mcp_git_push.go` — `pushRequest` 구조체의 `source`·`remote` 필드 | push 요청의 두 출발점을 구분한다 — `source` 는 클론의 작업 트리(로컬 경로)이고 `remote` 는 허용 목록에 질의한 URL이다. 어느 URL이 검증됐는지가 실제 push 대상과 다를 수 있어 둘을 같은 것으로 읽으면 안 되는 계약이다. |
| 3 | `data-plane/cmd/agent/prompt_harness_guard_test.go` — `TestNoPromptHarnessInPlatformSources` 의 금지 문자열 목록 | 각 금지 문자열이 실제로 사는 곳(MCP initialize·codex config·codex app-server thread params·Agent SDK 옵션·Claude Code 플래그·메모리 파일)을 적어 이 목록이 왜 그렇게 좁은지를 보여준다 — 이름이 비슷한 스네이크 표기와 카멜 표기가 서로 다른 곳에서 온다는 사실은 이름만으로는 알 수 없다. |
| 4 | `data-plane/cmd/agent/scrollback_mirror_test.go` — 미러 파일을 닫고 쓰기 실패를 보는 시험 | 미러 파일을 일부러 닫아 쓰기 실패를 만드는 시험 순서와, 그 뒤의 쓰기가 미러 없이 스크롤백으로만 가며 다시 오류를 내지 않는다는 기대를 말한다 — 닫고 에러를 버리는 코드가 버그가 아니라 시험의 준비임을 알려 준다. |

## 제거 목록

없음 — 제거 0줄.

## 검증

- 원장 게이트 `python3 scripts/check_comment_policy.py` — 이 PR 의 head 에서 rc=0 「규칙 R1~R6 위반 없음」.
- 코드 파일의 주석은 한 줄도 지우지 않았다(제거 0) — 코드 동작과 시험 입력이 변하지 않는다.
