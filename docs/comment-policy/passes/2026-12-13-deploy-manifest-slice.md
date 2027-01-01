# 배포 매니페스트(deploy/) 축 주석 필요성 판정 (2026-12-13)

원장 **L 표 7개 행** — 합계 **152줄** — 에 필요성 시험을 돌렸다.
결과는 **제거 33줄 · 유지 119줄**.

이 슬라이스는 **배포 매니페스트 축** 중 열린 PR이 건드리지 않는 파일 7개다. 같은 모델의 열린
형제 task가 자기 축을 들고 있고(#356·#357이 `deploy/base`·`deploy/overlays/e2e`의 나머지를,
#283·#333·#335가 다른 축을), 이 축에서 열린 PR이 **실제로 건드리는 파일**의 행은 definition
「판정 슬라이스」의 「파일이 실제로 겹치는 열린 PR이 있을 때만 그 덩어리를 뺀다」에 따라 뺀다.
그래서 이 패스는 400줄 예산보다 **아래**에서 끝난다(사유: 파일이 겹치는 열린 PR).

범위(원장 행의 첫 파일 경로 사전순):

- `deploy/base/minimax-code-config-configmap.example.yaml`
- `deploy/base/minimax-code-credentials-secret.example.yaml`
- `deploy/base/network-policy.yaml`
- `deploy/base/rbac.yaml`
- `deploy/base/service.yaml`
- `deploy/base/session-mcp-serviceaccount.yaml`
- `deploy/base/session-platform-tenants-configmap.example.yaml`

## 걷은 것 — 33줄

| 자리 | 유형 | 이미 말하는 곳 |
| --- | --- | --- |
| `minimax-code-config-configmap.example.yaml` 머리 — 「which must differ from the claude-code ConfigMap's name (AC-G3)」와 「(default `minimax-code-config`)」 | 코드 재진술 | `control-plane/cmd/control-plane/minimax_code.go` 의 기동 거부 검사가 두 이름이 같으면 기동을 막고, 기본값도 그 파일의 환경변수 읽기에 있다 |
| 같은 파일 — 「projected only into the helper pod's credential-proxy container」 | 저장소 문서 재진술 | `docs/prd/minimax-code-workload.md` AC-G3 이 필수 키가 헬퍼 파드 credential-proxy 컨테이너에만 들어간다고 이미 말한다 |
| 같은 파일 — 「Omit it (or leave it empty) to run the data plane's built-in default, MiniMax-M3.1-Flash」 | 코드 재진술 | `data-plane/cmd/agent/minimax_code.go` 의 기본 모델 상수가 그 값을 갖고 있다(세션 지정 모델이 이긴다는 사실은 남겼다) |
| 같은 파일 — `kubectl create configmap` 예시와 「otherwise create it directly, e.g.」 | 주석 처리된 코드 | 예시 YAML 본문이 이미 이름과 키를 보여 준다 |
| `minimax-code-credentials-secret.example.yaml` 머리 — 「Example only; do not commit real credentials.」와 「Like it, it holds credentials only;」 | 일반 위생 조언 · 코드 재진술 | 파일 이름의 `.example` 과 본문의 `REPLACE_ME` 가 이미 말하고, 키 목록이 자격증명만 담음을 보여 준다 |
| 같은 파일 — 「The tool-running container … sees helper pod URLs and a non-secret placeholder, never a key.」 | 저장소 문서 재진술 | `docs/prd/minimax-code-workload.md` AC-G6 이 이 배치를 이미 말한다 |
| 같은 파일 — `kubectl create secret` 예시와 「Provision out-of-band, for example:」 | 주석 처리된 코드 | 예시 YAML 본문이 이미 키 이름을 보여 준다 |
| `network-policy.yaml` — 「허용하는 것은 kube-dns, API 서버(6443 — …), 그리고 사설·링크로컬 대역을 뺀 인터넷이다」 | 코드 재진술 | 같은 파일의 policy 본문이 그 목록을 그대로 갖고 있다(6443 이 data-plane SA view 경로라는 이유만 남겼다) |
| `rbac.yaml` 머리 — 「so the Role also grants configmaps and coordination.k8s.io/leases」와 「polls it to Ready (get)」 의 `(get)` | 코드 재진술 | 아래 `configmaps`·`leases`·`pods` 규칙이 그 말과 동사를 그대로 갖고 있다 |
| `session-platform-tenants-configmap.example.yaml` — 요청 권한 세 문단(운영자·403·401) | 저장소 문서 재진술 | `docs/prd/multitenancy.md` 가 403 규칙을 이미 갖고 있다 |
| 같은 파일 — projected serviceAccountToken 볼륨 스니펫 | 주석 처리된 코드 | 스니펫이 말하는 것(오디언스·만료)을 한 문장으로 남겼다 |

## 유지 — 119줄, 사유 한 문장씩

| 자리 | 필요 사유 |
| --- | --- |
| `minimax-code-config-configmap.example.yaml` 머리 | 운영자가 이 예시를 그대로 적용할 때 필요한 이름 계약(ConfigMap 이름 환경변수와 키 이름)이 YAML 본문에는 보이지 않는다 |
| 같은 파일 — `base-url` 오리진 단락 | 계정 발급 오리진과 API 오리진이 다르면 키가 거부되는 사실을 코드와 PRD 어디에도 적어 두지 않았다 |
| 같은 파일 — `model` 우선순위 단락 | 세션에서 지정한 모델이 이 값보다 우선한다는 계약은 코드만 봐서는 드러나지 않는다 |
| 같은 파일 — `ca-cert` 포인터 | 사설 게이트웨이 인증서 의미는 같은 형식의 다른 예시 파일에 있고 포인터만 있으면 충분하다 |
| 같은 파일 — EXAMPLE-ONLY 단락 | kustomization 에 없는 이유(값이 out-of-band 로 주입됨)를 알아야 운영자가 누락을 추적하지 않는다 |
| `minimax-code-credentials-secret.example.yaml` 머리 | 비자격증명 키가 다른 ConfigMap 에 있다는 사실이 이 Secret 의 사용처를 결정한다 |
| 같은 파일 — 두 키의 의미 단락 | 키 값의 형식(`sk-cp-` 와 종량제 키가 모두 `Authorization: Bearer` 로 나간다)과 k3s-mcp-token 이 없으면 어떤 도구가 사라지는지가 코드에 없다 |
| 같은 파일 — AC-G6 배치 단락 | 두 토큰이 어느 컨테이너에만 들어가는지가 이 Secret 을 다루는 사람의 첫 질문이다 |
| 같은 파일 — EXAMPLE-ONLY 단락 | kustomization 에 없는 이유(값이 out-of-band 로 주입됨)를 알아야 운영자가 누락을 추적하지 않는다 |
| `network-policy.yaml` 머리 | 이 정적 경계와 세션마다 생기는 AC-F2 정책이 별개임을 알아야 두 경계의 역할을 헷갈리지 않는다 |
| 같은 파일 — control-plane-ingress 단락 | control plane API 에 인증이 없고 외부 경계가 인그레스의 forward-auth 라는 사실은 코드에서 드러나지 않는다 |
| 같은 파일 — 내부 호출자 단락 | pocket-aide·homelab-k3s-mcp·헬퍼 repo-access 가 어느 경로로 닿는지와 헬퍼 직결이 기본 경로라는 사실이 없다 |
| 같은 파일 — shell-workload-egress 단락 | 사용자 코드를 root 로 돌리는 파드라는 이유와 API 서버 6443 을 여는 이유가 없다 |
| 같은 파일 — 집행 주체 단락 | k3s 의 kube-router 가 집행하고 e2e 오버레이는 둘 다 지운다는 사실이 없다 |
| `rbac.yaml` 머리 | 스냅샷과 복원이 파드 안 agent 가 직접 하므로 별도 권한이 필요 없다는 설명이 없으면 권한이 빠진 것으로 보인다 |
| 같은 파일 — Flux 적용 단락 | namespace 를 의도적으로 비워 둔 이유와 적용 주체가 flux-cd-apps 라는 사실이 없다 |
| 같은 파일 — pods·configmaps·leases 규칙 주석 | 각 규칙이 어떤 세션 자원을 지키는지(메타데이터 ConfigMap·점유 Lease)가 없다 |
| 같은 파일 — networkpolicies 규칙 단락 | update/patch/delete 가 없는 이유(경계는 한 번만 쓰고 owner reference 로 회수된다)가 없다 |
| 같은 파일 — PVC 규칙 단락 | create 만 있는 이유가 바로 위 단락과 같은 이유라는 사실이 묶어 읽혀야 한다 |
| 같은 파일 — TokenReview 단락 | 클러스터 범위 바인딩이 base 에 없는 이유(모든 base 소비자가 같은 객체 이름을 다툼)와 누가 붙이는지(flux-cd-apps)가 없다 |
| `service.yaml` 머리 | 외부 트래픽이 이 Service 로 오는 길(flux-cd-apps 의 IngressRoute)이 이 레포 밖에 있다 |
| `session-mcp-serviceaccount.yaml` 머리 | 이 ServiceAccount 가 audience `pocket-aide` 토큰의 발신자이며 PocketAide 가 호출자로 인식하는 방식이 없다 |
| 같은 파일 — RoleBinding 없음 단락 | 헬퍼 파드가 apiserver 를 부르지 않는다는 사실과 자동 마운트를 끈 이유가 없다 |
| 같은 파일 — PocketAide 등록 단락 | 등록이 없으면 401 로 거절되어 게이트 도구가 전부 실패한다는 실패 모드가 없다 |
| `session-platform-tenants-configmap.example.yaml` 머리 | 테넌트 집합을 control plane 이 어디서 읽는지(키 `tenants.json`)가 없다 |
| 같은 파일 — 테넌트 정의 단락 | 이전 이름(`codex-chat`)으로 적힌 권한이 그대로 읽히고 더 옛 이름(`codex`)은 여기서 거절된다는 규칙이 코드와 문서 어디에도 없다 |
| 같은 파일 — projected 토큰 단락 | 테넌트 파드가 마운트하는 토큰의 오디언스와 만료가 없다 |
| 같은 파일 — TokenReview 단락 | 클러스터 범위 바인딩이 base 에 없고 어디서 붙는지(flux-cd-apps)가 없다 |
| 같은 파일 — EXAMPLE-ONLY 단락 | kustomization 에 없는 이유가 없다 |

## 남기는 형태

남긴 주석은 전부 **코드·문서에 없는 사실**을 말하거나 **다른 곳을 가리키는 포인터**다.
포인터는 남기고(대상 파일·환경변수·AC 번호) 그 대상이 말하는 내용의 사본은 지웠다.

## 코드 동작은 변하지 않는다

이 패스는 주석만 지우고 남겼다. yaml 본문·리소스·권한·배포 대상은 한 줄도 바뀌지 않는다.


## 2027-01-02 추가 판정 (main 이 그 사이에 새 주석을 넣었다)

- `deploy/base/session-platform-tenants-configmap.example.yaml` — `session-platform/data-plane` 이 매니저 파드 자신의 계정이고 그 사이드카의 플랫폼 도구(AC-J10)가 그 테넌트의 작업자 세션에 닿는다는 사실 두 줄 + 구분선 한 줄을 **유지**했다. 이 문장을 지우면 테넌트 목록에 낯선 계정이 들어온 것으로 보고 지워 버리는 수정이 일어난다.
