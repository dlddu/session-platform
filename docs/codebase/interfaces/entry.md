# 진입점·테넌시 도메인 인터페이스

공개 표면 `/api/v1`(`control-plane/api/openapi.yaml`, `control-plane/internal/api/api.go`)은 SPA와 테넌트 클라이언트 같은 레포 밖 호출자가 쓴다. 여기에는 다른 도메인이 부르는 것만 적는다.

## 모니터 파드 회수 내부 API

- **방식**: HTTP
- **코드 위치**: `control-plane/internal/api/monitor_reclaim.go` `RegisterMonitorReclaim` (`POST /api/v1/internal/monitor/sessions/{id}/reclaim-workload-pod`)
- **소비 도메인**: 매니저 작업 체계 (`data-plane/cmd/agent/monitor_reclaim.go` — 매니저 파드 모니터 레인의 `reclaim_snapshot_workload_pod` 도구가 사이드카를 거쳐 `MONITOR_RECLAIM_URL`로 부른다, README §Monitor-scoped recovery)
- **입력**: 대상 작업자 세션 id와 회수할 파드(이름·UID·노드). 호출 파드는 `MonitorReclaimAudience`용 파드 바인딩 ServiceAccount 토큰을 보이고, [`helperauth`](#helperauthverifier)가 TokenReview로 그 토큰이 묶인 파드와 세션을 확인한다.
- **출력**: `session.Manager.ReclaimMonitorWorkloadPod`의 결과
- **실패**: 실행 중인 매니저 파드가 승인 슬롯의 PVC를 마운트하고 현재 Lease를 보유해야 한다. 세션 교체 전의 `owner` 값은 검사하지 않는다. 불변 ConfigMap `monitor-reclaim-<pod UID>`의 작업자 세션·UID·이름·노드가 요청과 일치해야 한다. 거절 시 모니터는 `X-Session-Reclaim: refused`가 붙은 4xx에서 `X-Session-Reclaim-Reason`으로 사유를 표시한다 — 가능한 값은 `control-plane/api/openapi.yaml` 의 `X-Session-Reclaim-Reason` 설명(control plane 이 내는 값 13종과 구버전 control plane 이 내던 `grant-absent-or-not-pinned`)에 적혀 있다.
- **지켜야 할 조건**: 운영에서는 `MONITOR_RECLAIM_GRANT_SOURCE=deployment`로 설정한다. 요청마다 같은 네임스페이스의 `control-plane` Deployment에서 최상위 애너테이션 `monitor-reclaim.session-platform.io/<ConfigMap UID>` 값이 `approved`인지 확인한다. 조회 실패나 미승인은 거절한다. 출처 설정이 비어 있을 때만 기존 단일 `MONITOR_RECLAIM_GRANT_UID`를 사용한다. 승인·철회 절차는 README의 Monitor-scoped recovery 절에 있다.
- **사용 용어**: [레인](../manager-work-system/glossary.md#레인-lane), [인증 슬롯](../glossary.md#인증-슬롯-auth-slot)

## helperauth.Verifier

- **방식**: 동기 호출
- **코드 위치**: `control-plane/internal/helperauth/helperauth.go` `Verifier` (`New`, `SessionID`, `Pod`)
- **소비 도메인**: 승인 게이트·세션 MCP (`api/repo_access.go`의 `HelperVerifier` 포트로 받는다). 같은 도메인의 `api/monitor_reclaim.go`도 `helperauth.New`로 쓴다
- **입력**: data plane 파드가 보낸 projected ServiceAccount 토큰
- **출력**: 토큰이 묶인 파드(`Pod`)와 그 파드의 세션 id(`SessionID`)
- **실패**: `helperauth.ErrUnauthenticated`
- **지켜야 할 조건**: 토큰의 ServiceAccount·audience와, 파드의 세션·역할 라벨이 모두 맞아야 한다. 파드 이름과 UID를 함께 확인해 같은 이름으로 새로 뜬 파드를 막는다(`boundPod`).
- **사용 용어**: [헬퍼 파드](../glossary.md#헬퍼-파드-helper-pod)
