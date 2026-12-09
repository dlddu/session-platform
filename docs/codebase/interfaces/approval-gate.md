# 승인 게이트·세션 MCP 도메인 인터페이스

승인 게이트를 갖는 타입은 지금 `minimax-code` 하나다(`control-plane/internal/session/minimax_code.go` `HasApprovalGate`).
그 세션은 워크로드 파드 밖에 헬퍼 파드를 하나 더 갖고, 세션 MCP와 credential proxy가 그 파드의 컨테이너로 산다(AC-A2, AC-F2).

## 세션 MCP 도구

- **방식**: MCP over HTTP (`SESSION_MCP_URL`, 헬퍼 파드 포트 8092, 경로 `/mcp` — `data-plane/cmd/agent/session_mcp.go` `sessionMCPPath`)
- **코드 위치**: `data-plane/cmd/agent/session_mcp.go`, 도구 정의 `session_mcp_tools.go`, git `session_mcp_git.go`·`session_mcp_git_push.go`, 레포 접근 `session_mcp_repo_access.go`, drop `session_mcp_drop.go`, 파일 `session_mcp_files.go`
- **소비 도메인**: 워크로드 실행 (minimax-code 에이전트가 이 MCP를 등록해 쓴다 — `minimax_tools.go`)
- **입력·출력**: 도구 7개 — `web_fetch_get`, `git_clone`, `ping`, `request_repo_access`, `git_push`, `drop_upload`, `drop_download`. 큰 승인 응답은 공유 볼륨(`SESSION_SHARED_DIR`)에 떨어뜨리고 워크로드 쪽 에이전트가 읽는다.
- **실패**: 승인 거절·시간 초과는 도구 결과로 돌아간다 (확인 필요 — 형식은 `approval_gateway.go`에서 확인)
- **지켜야 할 조건**:
  - 외부로 나가는 도구는 먼저 승인 게이트웨이(`approval_gateway.go` `approvalGateway.await`, PocketAide `POST /api/external/approvals`)를 통과해야 한다(AC-F3). 기다림은 게이트웨이 쪽 시간 제한이 묶고, 그동안 [GET /approval](#get-approval)이 "승인 대기"를 알려 유휴 회수를 막는다. 예외는 `drop_upload`·`drop_download`로, 조건은 `docs/session-mcp-tool-surface.md`의 R1 항목에 있다.
  - 허용 목록에 있는 레포의 `git_clone`은 목록 자체가 게이트라 승인을 묻지 않는다(AC-H5). 토큰은 K3s MCP proxy에서 그 레포 하나로 한정해 받는다.
  - `request_repo_access`·`git_push`는 레포 접근을 켠 배포(`REPO_ACCESS_URL`)에서만, drop 도구는 `DROP_URL`이 있는 배포에서만 열린다.
  - drop 도구의 인자·결과에는 경로·메타데이터만 싣고, 바이트는 컨테이너가 공유 볼륨과 drop 사이에서 직접 옮긴다(AC-I1).
- **사용 용어**: [세션 MCP](../glossary.md#세션-mcp-session-mcp), [승인 게이트](../glossary.md#승인-게이트-approval-gate), [공유 볼륨](../glossary.md#공유-볼륨-shared-volume), [drop](../glossary.md#drop)

## GET /notices

- **방식**: HTTP 롱 폴링
- **코드 위치**: 제공 `data-plane/cmd/agent/session_mcp_notices.go` (`noticesPath`), 꼬리 읽기 `session_mcp_notice_tail.go`
- **소비 도메인**: 워크로드 실행 (워크로드 파드의 에이전트가 헬퍼 파드의 알림을 끌어와 자기 출력 버퍼에 "대기 표시"로 넣는다)
- **출력**: 순번이 붙은 메모리 알림. 대기가 끝나는 세 가지 경우를 종류로 갖는다.
- **지켜야 할 조건**: 밀어 넣지 않고 끌어온다 — AC-F2의 egress 허용 목록 때문이다. 알림은 메모리에만 있다(`session_mcp_notices.go` 주석).
- **사용 용어**: [승인 게이트](../glossary.md#승인-게이트-approval-gate)

## GET /approval

- **방식**: HTTP
- **코드 위치**: 제공 `data-plane/cmd/agent/approval_wait.go` `serveApprovalWait` (`approvalWaitPath`), mux 등록은 `claude.go`
- **소비 도메인**: 세션 수명주기 (`adapter/agent/client.go` `AwaitingApproval` ← `service/manager.go` `Service.holdingForApproval`)
- **출력**: 이 세션이 지금 사람의 승인을 기다리는지
- **지켜야 할 조건**: 기다리는 동안에는 유휴 회수기가 세션을 얼리지 않는다. 사용자가 직접 요청한 Snapshot은 기다려도 얼린다(AC-F3). 응답을 읽지 못하면 보통 유휴 규칙을 적용한다.
- **사용 용어**: [유휴 회수](../glossary.md#유휴-회수-idle-reaper)

## repo-access 관리 API

- **방식**: HTTP
- **코드 위치**: `control-plane/internal/api/repo_access.go` (`GET /api/v1/repo-access`, `POST`·`DELETE /api/v1/repo-access/allowlist`, `POST /api/v1/repo-access/requests/{id}/approve`, `/reject`), 저장소 `control-plane/internal/repoaccess/store.go`
- **소비 도메인**: 진입점·테넌시 (`web/src/api/client.ts`의 `/repo-access` 호출, `web/src/app/AppShell.tsx`의 대기 요청 수 표시)
- **실패**: bearer 토큰이 있는 요청은 `session.ErrForbidden`(`ra.admin`), 기능이 꺼진 배포는 모든 경로가 503
- **지켜야 할 조건**: 관리 경로는 운영자(토큰 없는 요청)만 쓴다. 레포 이름은 소문자로 비교한다(`repoaccess.NormalizeRepo`). 같은 파일의 내부 경로(`GET /api/v1/internal/repo-access/check`, `POST /api/v1/internal/repo-access/requests`)는 헬퍼 파드의 세션 MCP가 부르는 도메인 안쪽 호출이고, 호출 파드는 [helperauth.Verifier](entry.md#helperauthverifier)로 증명한다(AC-H3).
- **사용 용어**: [허용 목록](../glossary.md#허용-목록-allowlist), [접근 요청](../glossary.md#접근-요청-access-request), [운영자](../glossary.md#운영자-operator)
