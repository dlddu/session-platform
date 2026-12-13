# 2026-12-13 MCP 도구 표면 축 판정 패스 — MCP 도구 표면(session_mcp · k3s_mcp_tool_deny) 주석 필요성 판정 (2026-12-13)

범위는 원장 L 표 9행 228줄 + E 표 1행 2줄 = 230줄이다 —
`data-plane/cmd/agent/k3s_mcp_tool_deny.go` 18줄 · `k3s_mcp_tool_deny_test.go` 2줄 ·
`session_mcp_argkeys_test.go` 1줄 · `session_mcp_drop.go` 56줄 · `session_mcp_drop_test.go` 14줄 ·
`session_mcp_git_push.go` 40줄 · `session_mcp_git_push_test.go` 29줄 ·
`session_mcp_repo_access.go` 30줄 · `session_mcp_repo_access_test.go` 38줄 ·
(E 표) `session_mcp_git_push.go` 2줄.

같은 축(에이전트가 밖으로 건네는 MCP 도구 표면)의 구현과 그 계약을 세우는 테스트다 —
세션 MCP의 파일 전달·허용목록 클론·허용목록 push, 그리고 K3s MCP 거부목록.
400줄 예산보다 작게 끝난 사유는 **파일이 겹치는 열린 PR**이다 — 이 축의 나머지 행
(`k3s_mcp_proxy.go` · `k3s_mcp_proxy_test.go` · `minimax_mcp_registration.go` · `minimax_tools.go` 는
열린 PR #201, E 표 `session_mcp_tools.go` 는 열린 PR #192)과, `session_mcp.go` · `session_mcp_test.go` 를
품는 L 표 대행(#137)이 열린 PR에 겹쳐 이 축에서 지금 가져갈 수 없다.

판정 결과: **제거 7줄(7건) · 유지 223줄(15묶음)**.

## 걷은 것 — 7건, 순 제거 7줄

| 자리 | 판정 | 실측 |
| --- | --- | --- |
| `session_mcp_drop.go` `do` 앞 doc (1줄) | 선언 재진술. 「do 는 요청 하나를 보내고 JSON 본문을 out 에 푼다. 상태가 want 가 아니면 *dropAPIError 다」 는 함수 이름과 시그니처·반환 타입을 그대로 옮겨 적은 것이지, 왜 이런 실패 형태를 택했는지(보내는 쪽과 받는 쪽의 계약)에 대한 사유가 없다 | 제거 |
| `session_mcp_drop.go` 구획 표식 「공유 볼륨 경로」 (1줄) | 장식·구분선. 아래 코드(`sharedRelPath` · `mkdirAllIn` · `dropSafeName`)가 경로 처리를 스스로 말하고 있다 | 제거 |
| `session_mcp_drop.go` 구획 표식 「drop_upload」 (1줄) | 장식·구분선. 도구 이름이 곧 구획의 이름이다 | 제거 |
| `session_mcp_drop.go` 구획 표식 「drop_download」 (1줄) | 장식·구분선. 도구 이름이 곧 구획의 이름이다 | 제거 |
| `session_mcp_drop.go` `keyed` 앞 doc (1줄) | 선언 재진술. 「keyed 는 drk_ 키로 메타데이터 요청 하나를 보낸다」 는 함수 이름과 인자에서 알 수 있는 사실만 옮겨 적었다 | 제거 |
| `session_mcp_drop.go` `stallReader` 앞 doc (1줄) | 선언 재진술. 「stallReader 는 읽을 때마다 정체 타이머를 다시 건다」 는 타입 이름과 `Read` 구현이 말하는 것을 그대로 옮겨 적었다. **정체를 잰다**는 판단 근거는 같은 파일의 `fetchInto` 앞 doc 에 있다 | 제거 |
| `session_mcp_repo_access.go` `githubRepo` 앞 doc (1줄) | 선언 재진술. 「githubRepo is a clone target this feature applies to」 는 타입 이름이 이미 말하는 것을 영어로 되뇌는 것이다 | 제거 |

## 유지 — 15묶음, 묶음마다 필요 사유 한 문장

| 묶음 | 필요 사유 |
| --- | --- |
| `session_mcp_drop.go` 파일 머리말 (8줄) | `drop_upload`·`drop_download` 가 무엇인지와 계약 원문(`docs/prd/drop-file-share.md` AC-I1~I4)의 위치·**바이트가 MCP 인자·결과를 지나가지 않는** 이유(그만큼 대화 컨텍스트를 태운다)·두 도구가 승인 게이트를 지나지 않는 이유(`docs/session-mcp-tool-surface.md` R1 의 명시적 예외) |
| `session_mcp_drop.go` 주소·타임아웃 (4줄) | 컨트롤 플레인 `adapter/k8s` 의 env 상수와 값을 맞춰야 하는 이유·인클러스터 주소가 Traefik→Sablier 를 지나 **잠든 drop 을 깨우는 첫 요청이 최대 1분** 걸린다는 사실(drop README)·전송 상한이 조각 크기보다 큰 이유(깨우기 대기 16 MiB 가 더해진다) |
| `session_mcp_drop.go` 정체·청크 (4줄) | 파일 전체에 마감 하나를 걸면 느린 링크에서 정상 전송을 자르기 때문에 **정체**를 잰다는 이유·서버의 64 MiB 상한이 어디서 오는지·같은 offset 에서 409 가 반복되면 서버와 합의가 안 되므로 무한 반복하지 않는 이유 |
| `session_mcp_drop.go` 아이디·클라이언트 (4줄) | drop 저장소의 아이디 규칙과 같아야 잘못된 아이디가 토큰 교환까지 가지 않는 이유(R3)·baseURL 이 비면 그 배포는 drop 도구가 없는 배포라는 사실·주소가 없으면 nil 을 돌려 그 배포의 도구 목록에서 빠지는 이유 |
| `session_mcp_drop.go` 오류·요청 (4줄) | drop 이 준 메시지가 한국어 문장이고 비밀을 담지 않는다는 사실·`{"error":…}` 응답과 평문 응답을 나눠 읽는 이유·길이를 자르는 이유(글은 원격이 정한다) |
| `session_mcp_drop.go` 키 교환 (4줄) | projected 토큰을 `drk_` 단기 키로 바꿔 **캐시하지 않는** 이유(키가 호출 사이에 프로세스 메모리에 남지 않는다)·만료 경계를 다루는 코드가 없어도 되는 이유 |
| `session_mcp_drop.go` 경로·`os.Root` (6줄) | 공유 볼륨 기준 상대 경로 계약(AC-F5)·`..` 조각과 볼륨 밖 절대 경로를 거절하는 이유·볼륨 밖을 가리키는 링크는 `os.Root` 가 막는다는 사실·Go 1.24 의 `Root` 에 `MkdirAll`·`Rename` 이 없어 조각별로 만들고 이름을 바꾸는 이유 |
| `session_mcp_drop.go` 이름 정리·업로드·다운로드 (9줄) | drop 이 준 이름을 믿지 않는 이유(구분자·제어 문자를 바꾸고 점 접두를 접두 `_` 로 바꾼다)·디렉터리를 받지 않는 이유·조각 API 를 쓰는 이유(메모리에 쌓지 않고 409 를 이어받는다)·`complete` 응답에 비밀번호가 없는 사실·목록이 말한 크기보다 1바이트 더 읽어 「더 길다」를 가리는 이유·하나라도 있으면 받기 전에 끝내 절반만 받은 상태를 남기지 않는 이유 |
| `session_mcp_drop_test.go` (14줄) | fakeDrop 이 drop 의 서비스 계정 교환·조각 업로드·받기 계약을 그대로 흉내 내는 이유·409 한 번을 끼워 넣어 이어 올리기를 시험하는 이유·307 재전송(Sablier 의 깨우기 동작)·각 단언이 막는 것(AC-I1 결과에 파일 내용이 없음 · AC-I3 게이트웨이에 아무것도 가지 않음 · R2 게이트 없으면 표면이 빈다 · 이름이 정화되지 않아도 대상 디렉터리 밖에 못 만든다) |
| `session_mcp_git_push.go` 파일 머리말 (15줄) | 워크로드 파드에 egress 가 없어 클론에서 만든 커밋이 이 도구로만 세션 밖으로 나갈 수 있다는 사실·게이트가 허용목록이라는 사실(`docs/session-mcp-tool-surface.md` R1 의 세 번째 예외)·**스크래치 bare 저장소로 먼저 fetch 하고 hooks off 로 push** 하는 이유(클론의 설정이 실행되지 않는다) |
| `session_mcp_git_push.go` 계약·보안 (13줄) | pushTimeout 이 클론과 같은 5분인 이유·clonePathBase 가 접수 번호뿐인 이유·분기 이름 규칙을 잘라 내는 이유(R3 — 허용목록과 토큰 발급 전에 막는다)·심볼릭 링크로 가리킨 디렉터리를 거부하는 이유·`--file` 로 config 를 읽어 include 를 따라가지 않는 이유·`GIT_CONFIG_PARAMETERS` 가 로컬 전송에서 버려져 `--upload-pack` 으로 타는 이유·클론이 다른 uid 소유(EFS 50000)라 `safe.directory` 가 필요하다는 사실과 그 위험을 받아들이기로 한 근거·refspec 앞에 `+` 를 붙이지 않아 non-fast-forward 를 강제하지 않는 이유 |
| `session_mcp_git_push_test.go` (29줄) | fakeClone 이 두는 모양과 무엇을 읽지 않는지·AC-H6 왕복(허용목록 → 단일 저장소 쓰기 토큰 → URL 스코프 헤더)·R3·심볼릭 링크 위험·허용목록 밖이면 아무것도 밀지 않고 요청 도구를 가리키는 이유·익명 폴백이 없는 이유·실패에서 자격 증명을 지우는 이유·클론에 심은 함정이 설정대로 실행되지 않는지·원격이 앞서면 stale 클론을 거부하는 이유·가짜 훅을 테스트 커밋 뒤에 넣는 순서 제약 |
| `session_mcp_repo_access.go` (30줄) | 허용목록의 의미와 AC-H4·AC-H5·컨트롤 플레인 env 와 값을 맞춰야 하는 이유·`githubPathPattern` 이 그 아래 아무것도 받지 않는 이유·두 halves 가 모두 있어야 할 때만 클라이언트가 있고 없으면 도구 목록에서 빠지는 이유·토큰을 매 호출마다 다시 읽는 이유·프록시가 토큰을 주입해 이쪽이 토큰을 보내지 않는 이유·헤더가 **승인한 그 URL** 로만 묶이는 이유·`scopedAuthEnv` 가 clone 의 `.git/config` 에 토큰을 남기지 않는 이유·요청 도구가 승인 게이트를 지나지 않는 이유(사람이 컨트롤 플레인에서 결정한다) |
| `session_mcp_repo_access_test.go` (38줄) | 허용목록이 게이트를 **대체**하는 것(허용목록 없으면 익명 클론·게이트 없으면 요청 도구가 없다 · 물을 수 없는 허용목록은 아무것도 클론하지 않는다)·토큰이 도구 결과·로그·사람이 읽는 승인 맥락 어디에도 남지 않는다는 AC-H5 계약·R2·R3·AC-H4·AC-F3·R7·프로젝션 토큰을 kubelet 이 제자리에서 회전한다는 사실·토큰을 못 쓴 경우의 표면(비밀은 지운다) |
| `k3s_mcp_tool_deny.go` · `k3s_mcp_tool_deny_test.go` (20줄) | 거부목록이 **다른 레포(`dlddu/reconciler-local`)의 클로드 설정과 같은 목록으로 유지되어야 하는** 이유·`*` 접두사 매칭이 클로드 권한 규칙과 같은 규칙인 이유·나머지 K3s MCP 도구(읽기·토큰 발급·AWS 설정)는 호출 가능한 이유·이 프록시가 거부목록의 유일한 집행 지점인 이유(AC-G5·AC-G6)·본문이 깨면 **거부**하는 이유(상류가 무엇을 할지 이 필터가 볼 수 없다)·도구 결과로 답하는 이유(모델이 실패 이유를 읽는다)·거부가 상류로 새지 않아야 하는 이유(프록시가 베러러를 쥐고 있어 새면 플랫폼 토큰으로 실행된다) |

## 남기는 형태

남긴 223줄은 모두 사유가 코드·문서 안에서 복원되지 않는 자리다 — 외부 계약(drop 저장소의 아이디 규칙·
청크 상한·Sablier 의 깨우기 동작 · `dlddu/reconciler-local` 의 거부목록), 클러스터·파일시스템 제약
(EFS 의 uid 50000 · `os.Root` · `GIT_CONFIG_PARAMETERS` 가 로컬 전송에서 버려지는 일), 그리고
각 테스트 단언이 막는 것. 지운 7줄은 같은 정보의 사본(선언 재진술 4건)과 구획을 알리는 장식(3건)이었다.
