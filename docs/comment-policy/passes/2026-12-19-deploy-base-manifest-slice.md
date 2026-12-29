# deploy/base 매니페스트 축 주석 필요성 판정 (2026-12-19)

정의 「판정 슬라이스」가 정한 덩어리 하나를 통째로 가져갔다 — `deploy/base/` 의 예시·운영 매니페스트
10파일의 L 표면 **404줄**이다. 제거 **33줄** · 유지 **371줄**.

이 축은 **배포 매니페스트**다. 예시 ConfigMap·Secret 과 control-plane Deployment·RBAC·kustomization 이
모두 「값을 어디서 읽고 누구에게 넘기는가」를 주석으로 고정해 둔 곳이고, 그 고정 대부분은 **코드 형태만으로는
드러나지 않는다** — env 이름의 짝, 인덱스 고정, 다른 레포(flux-cd-apps)에서의 프로비저닝 경로, RBAC 의
보안 근거. 그래서 이번 판정에서 걷힌 것은 **정보를 담지 않는 장식**과 **같은 사실을 두 번 말한 사본**이고
나머지는 유지 사유를 남겼다.

- 판정 기준: reconciler 모델 `tbm_session-platform-comment-necessity`의 「필요성 시험」 — 이 주석을 지우면
  이 매니페스트를 고치러 온 사람이 틀린 판단을 하거나 그 판단에 필요한 사실을 확인하는 데 상당한 비용을
  치르는가?
- 범위: `deploy/base/` 아래 L 표면 10행(404줄). D·E 표면은 이 축에 없다(Python·줄 끝 주석 없음).
- 기준선: 판정 2026-12-19(`main` `3988d02`) · 재기준 2026-12-29(`main` `559d08c`). 재기준 main 의 원장이 등재한
  이 10행의 줄 수 합은 404줄이다 — 정의 「판정 슬라이스」의 예산(400줄)을 채운 덩어리이고, 「덩어리 하나가 예산을
  넘으면 그 덩어리만 가져간다」에 따라 이 덩어리만 통째로 가져간다. 404줄은 2026-12-19 판정 뒤 `main` 이
  `deploy/base/codex-config-configmap.example.yaml` 에 붙인 4줄(`#545` `8dbca32`) 때문이다 — 그 4줄의 유지 사유는 아래
  `codex-config-configmap.example.yaml` 묶음에 적었다.
- 좌표: 줄 번호를 쓰지 않는다(R6) — 자리 이름은 파일 경로와 YAML 키·필드 이름으로 가리킨다.

## 걷은 것 — 33줄

| 자리 | 유형 | 판정 |
| --- | --- | --- |
| `deploy/base/checkpoint-s3-configmap.example.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 정보를 담지 않는다 — 앞뒤 문단이 이어지는 자리 구분은 읽는 사람이 파일의 구조로 알 수 있다. |
| `deploy/base/checkpoint-s3-configmap.example.yaml` — 「(REQUIRED — the pod will not start until this ConfigMap exists):」 1줄 | 같은 사실의 사본 | 같은 슬라이스의 `deploy/base/deployment.yaml` 가 이미 같은 사실을 말한다(「The ConfigMap is REQUIRED (no `optional`), so the pod will not start until it exists」) — 배포 쪽에 있는 한 문장이 정본이고, 예시 파일 쪽은 그 사본이었다. |
| `deploy/base/claude-code-config-configmap.example.yaml` — 빈 `#` 구분선 4줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/claude-code-credentials-secret.example.yaml` — 빈 `#` 구분선 5줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/codex-config-configmap.example.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/codex-credentials-secret.example.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/codex-task-config-configmap.example.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/codex-task-credentials-secret.example.yaml` — 빈 `#` 구분선 3줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/data-plane-rbac.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/deployment.yaml` — 빈 `#` 구분선 5줄 | 장식·구분선 | 위와 같다. |
| `deploy/base/kustomization.yaml` — 빈 `#` 구분선 2줄 | 장식·구분선 | 위와 같다. |

## 유지 — 371줄 (묶음마다 필요 사유 한 문장)

### `deploy/base/checkpoint-s3-configmap.example.yaml` (18줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 예시 ConfigMap · 워크로드 아카이브 S3 저장소 | 파일 이름(`checkpoint-s3`)만으로는 이 ConfigMap 이 어느 워크로드의 아카이브 저장소용인지 드러나지 않는다 — 읽는 사람은 env 이름만 보고는 다른 체크포인트 저장소와 구분하지 못한다. |
| control-plane 이 `configMapKeyRef` 로 읽는 네 키와 env 이름의 짝 | ConfigMap 의 키 이름과 control-plane 이 받는 env 이름의 **짝**이 이 파일 밖에 없다 — `deployment.yaml` 은 env 이름만 나열하고 키 이름은 여기만 있다. |
| 이 파일이 EXAMPLE-ONLY 이며 `kustomization.yaml` 에 올라가지 않음 | 매니페스트만 보면 배포 대상처럼 보여 base 에 들어가지 않는다는 사실이 여기서만 말해진다. |
| 운영 값은 flux-cd-apps 의 external-secrets 가 SSM 에서 렌더링 | 운영 프로비저닝 경로가 다른 레포에 있어 이 레포로 복원할 수 없다. |
| 수동 라운드 트립의 `kubectl create configmap` 예시 | `data:` 절은 `REPLACE_ME` 자리표시자라 그대로 복사해 쓸 수 없고, 실제로 쓰는 명령 형태는 여기만 있다. |
| 설정이지 credential 이 아니라는 이유(role-arn 가정 · 정적 키 없음) | ConfigMap 인지 Secret 인지를 정하는 근거가 코드에는 없다 — 이유가 없으면 credential 을 Secret 에 넣는 쪽으로 그린다. |
| 커밋된 Deployment 에 값을 넣지 않는 이유(환경마다 다르다) | 환경 차이가 있다는 사실은 코드가 말하지 않는다. |

### `deploy/base/claude-code-config-configmap.example.yaml` (53줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 비밀 아닌 설정 ConfigMap · 짝이 되는 Secret · `CLAUDE_CODE_CONFIG_CONFIGMAP` 이름과 기본값 | 이 ConfigMap 을 부르는 env 이름과 기본값이 `deployment.yaml` 의 다른 자리와 이어져 있고, 이 파일 안에는 키 데이터만 있다. |
| `base-url` — gateway 모드에서만 읽히고 구독 모드는 읽지 않음 | manifest 값만으로는 이 분기가 보이지 않고, subscription 모드 claude-code 가 이 주소를 읽는다고 잘못 읽으면 provider 연결이 깨진다(AC-E7). |
| `model` · `models` — 게이트웨이 모드가 읽고 구독 모드는 읽지 않음 | 같은 키가 인증 모드에 따라 읽히는지 여부가 여기서만 적혀 있다. |
| `subscription-model` · `subscription-models` — 구독 모드 전용 키와 control-plane 이 읽는 env 이름 | 키 이름과 control-plane 이 쓰는 env 이름의 짝이 파일 안에 없고, 잘못 엮으면 구독 세션이 기본 모델을 못 받는다(AC-E7). |
| `model`·`models` 가 어느 컨테이너·어느 평면으로 투영되는지 | 「플랫폼 기본 세션에만 주 컨테이너로」·「UI 스냅샷에는 control-plane 으로」가 manifest 값으로는 드러나지 않는다. |
| `ca-cert` — 시스템 루트를 대체가 아니라 추가하고 공개 인증서라는 판단 | 프록시가 인증서를 처리하는 방식이 여기서만 말해진다 — 없으면 사설 gateway 이 TLS 검증에 실패한다. |
| `k3s-mcp-url` · `plugin-marketplace-url` — https 요건과 토큰 권한이 마켓플레이스 URL 에 묶인다는 제약 | 단기 GitHub 토큰의 Git 권한 범위가 설정된 URL 로 정해진다는 사실이 다른 자리에 없다(AC-E6). |
| `model`·`models` 를 비우거나 빈 값으로 두었을 때의 동작 | 비웠을 때 CLI 가 스스로 고르거나 자유 입력이 남는다는 결과는 코드에 없고, 비운 것과 지정한 것의 차이가 여기만 적혀 있다. |
| 허용되는 모델 문자열 정규식과 단일 선행 `~` | 허용 범위가 manifest 에 없고, 규칙을 어기면 조용히 거절된다. |
| EXAMPLE-ONLY · 운영 값은 flux-cd-apps 의 external-secrets · `kubectl` 예시 | 실값의 출처와 수동 프로비저닝 명령이 여기만 있다. |

### `deploy/base/claude-code-credentials-secret.example.yaml` (24줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 예시 전용 · 실 credential 금지 · 비밀 아닌 키는 다른 ConfigMap 에 | 이 Secret 에 무엇이 들어가고 무엇이 어디로 나가는지를 파일 단위로 구분해 주는 자리다. |
| `auth-token` — gateway 모드에서만 필수 · credential-proxy 로만 투영 · 구독 세션은 보지 않음 | 토큰이 어디까지 들어가는지가 키 이름만으로는 드러나지 않는다 — 구독 모드에 넣으면 세션이 토큰을 잘못 받는다. |
| `oauth-token` — 구독 모드 전용 · 모든 구독 세션이 공유 · 줄바꿈 없이 저장 | 긴-lived 토큰을 세션마다 발급하는 것이 아니라 공유한다는 사실과 저장 형식 제약(AC-E7)이 코드에 없다. |
| `k3s-mcp-token` — 사이드카로만 투영 · 없으면 K3s MCP 도구와 플러그인이 모두 사라짐 | 이 키가 없을 때의 결과가 manifest 에 없고, 도구가 조용히 사라진다고 하면 원인 파악에 오래 걸린다. |
| 게이트웨이 credential 은 사이드카 전용(AC-E6) | 토큰이 워크로드 컨테이너까지 따라가지 않는다는 경계가 다른 자리에 없다. |
| 프로비저닝 명령 | 실값을 넣는 명령 형태가 여기만 있다. |

### `deploy/base/codex-config-configmap.example.yaml` (62줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 비밀 아닌 설정 ConfigMap · PRD 포인터 · 모든 키가 선택 | PRD 위치와 키의 선택성 규칙이 manifest 값만으로는 드러나지 않는다. |
| `model` — 세션이 고른 모델이 우선하고 Codex 자체 기본값이 쓰인다 | 「세션 선택이 우선」이라는 결과가 코드에 없고, 여기서 사라지면 기본값 정책으로 오해된다. |
| `models` — UI picker 카탈로그이지 allowlist 가 아니다 | allowlist 로 오해하면 정상 카탈로그가 차단되므로 정책이 아니라 사실을 적어야 한다. |
| `reasoning-effort` — 세션이 고를 수 없고 모델 기본값으로 넘어간다 | 세션이 고를 수 없는 축이라는 경계(AC-J1)가 코드에 없다. |
| `k3s-mcp-url` · `plugin-marketplace-url` — 사이드카가 전달하는 주소와 기본값 · 플러그인 선택은 세션 몫 | 기본 주소가 무엇이고 무엇이 세션 선택인지가 다른 자리에 없다. |
| `manager-work-db-raw-sql` — `debug` 하나만 허용 · 부모 레인에만 raw_query/raw_exec · 오타 값은 꺼짐이 아니라 기동 실패 | 이 스위치의 경계와 실패 방식(AC-N6 개정)이 코드에 없고, 실패가 곧바로 드러나지 않는다. |
| `manager-monitor-lane` — 왜 배포 키인가(대화는 자신에게 두 번째 레인을 요구할 수 없다) · 슬롯 DB 를 든 사이드카도 같은 키를 읽는다 | 이 키의 성격과 두 곳이 같은 규칙으로 읽는다는 사실(AC-N11)이 manifest 에 없다. |
| `manager-monitor-runner` · `manager-monitor-codex-model` · `manager-monitor-codex-effort` · `manager-monitor-claude-model` · `manager-monitor-claude-effort` — 모니터 레인이 어느 CLI·어느 모델·어느 effort 로 돌지(AC-N11) · 키를 생략하면 대응하는 대화 설정의 상속을 따른다 · effort 값 범위는 `reasoning-effort` 와 같다 | 모니터 회차의 실행 주체와 그 기본값이 manifest 값으로는 드러나지 않는다 — 잘못 엮으면 모니터가 다른 CLI·다른 모델로 돌아가고 회차 결과가 조용히 달라진다. 상속 규칙도 env 이름과 짝이 여기만 있다. |
| `CODEX_CONFIG_CONFIGMAP` 이름·기본값 · EXAMPLE-ONLY | 이 ConfigMap 을 부르는 이름이 다른 타입과 겹치면 기동을 거부하는 계약이 코드에 없다. |

### `deploy/base/codex-credentials-secret.example.yaml` (15줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 키 하나 · 공급자 credential 없음 · ChatGPT 로그인은 세션이 직접 한다 | 왜 이 Secret 에 공급자 credential 이 없는지(AC-J3)가 코드에 없다. |
| `k3s-mcp-token` — 사이드카로만 투영 · Codex 컨테이너엔 없음 · 없으면 도구와 플러그인이 모두 없음 | 토큰의 사후 반경(AC-J6)과 부재의 결과가 manifest 에 없다. |
| `CODEX_CREDENTIALS_SECRET` 이름·기본값과 다른 타입과 달라야 하는 이유 | 키 이름이 같아 객체를 공유하면 codex 에 다른 타입의 토큰이 넘어가는 결과가 코드에 드러나지 않는다. |
| EXAMPLE-ONLY · 운영은 flux-cd-apps 의 external-secrets | 실값 출처가 다른 레포에 있다. |

### `deploy/base/codex-task-config-configmap.example.yaml` (21줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 비밀 아닌 설정 ConfigMap · PRD 포인터 · 모든 키가 선택 | PRD 위치와 키의 선택성 규칙이 manifest 값만으로는 드러나지 않는다. |
| `model` — 세션이 고른 모델이 우선 | 「세션 선택이 우선」이라는 결과가 코드에 없다(AC-M4). |
| `models` — UI picker 카탈로그이지 allowlist 가 아니다 | 카탈로그를 allowlist 로 오해하면 정상 세션이 막힌다. |
| `k3s-mcp-url` · `plugin-marketplace-url` — 전달 주소와 기본값 · 플러그인은 세션이 고르고 기본은 없음 | 기본 주소와 선택 주체가 다른 자리에 없다. |
| `reasoning-effort` — 세션이 지정하지 않았을 때의 기본값 | 지정하지 않았을 때의 결과가 코드에 없다(AC-M4). |
| `CODEX_TASK_CONFIG_CONFIGMAP` 이름·기본값이 codex-manager 의 것과 달라야 하는 이유 | 이름이 겹치면 거부되는 계약이 코드에 없다. |

### `deploy/base/codex-task-credentials-secret.example.yaml` (16줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — 키 하나 · 공급자 credential 없음 · 로그인은 인증 풀 슬롯에 있고 빈 슬롯은 첫 프롬프트에 디바이스 코드 | 로그인이 어디에 있는지(AC-N1~N4 · AC-M2)가 코드에 없다. |
| `k3s-mcp-token` — 사이드카 전용 투영 · Codex 컨테이너엔 없음 · 없으면 도구와 플러그인이 모두 없음 | 토큰의 반경(AC-M1 · AC-J6)과 부재의 결과가 manifest 에 없다. |
| `CODEX_TASK_CREDENTIALS_SECRET` 이름·기본값이 다른 타입과 달라야 하는 이유 | 키 이름이 겹쳐 객체를 공유하면 다른 타입의 토큰이 넘어간다. |
| EXAMPLE-ONLY · 운영은 flux-cd-apps 의 external-secrets | 실값 출처가 다른 레포에 있다. |

### `deploy/base/data-plane-rbac.yaml` (12줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — `view` ClusterRole 로 read-only discovery · Node 는 별도의 좁은 ClusterRole | 이 RBAC 조합의 이유와 Secret·권한 상승 RBAC 을 제외한다는 목적이 코드에 없다. |
| RBAC 은 가산이라 deny 규칙이 없고 `view` 재사용이 Secret 제외를 강제한다는 근거 | 근거가 없으면 「모든 리소스에서 Secret 만 뺀」 wildcard 를 제안하게 되고 그 위험은 테스트가 잡지 못한다. |
| 운영은 session-platform 네임스페이스 · kind 오버레이가 `default` 로 바꾼다 | 운영과 로컬의 차이를 manifest 만으로는 알 수 없다. |

### `deploy/base/deployment.yaml` (137줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — control-plane Deployment · REST API 와 SPA 를 한 포트로 · data-plane 파드 오케스트레이션(AC-A1) · SA 에서 네임스페이스를 얻는다 | `SESSION_NAMESPACE` env 가 필요 없는 이유가 코드에 없다. |
| 이미지는 image.yml 이 커밋 SHA 로 발행하고 `pin` job 이 deploy 브랜치의 세 자리를 고정한다 | deploy 브랜치가 「운영이 지금 어느 커밋을 돌리는가」의 단일 출처라는 사실이 여기서만 말해진다. |
| 손으로 고칠 일은 롤백뿐이고 되돌릴 커밋의 SHA 를 세 자리에 모두 적는다 | 한 자리만 고치면 이미지가 어긋나는 방식이 코드에 없다. |
| 태그가 불변이므로 `imagePullPolicy` 기본값이 옳다 | 기본값이 그대로 맞는 근거가 코드에 없다. |
| PR 프리뷰 오버레이가 이 base 를 그대로 쓰되 세 자리를 PR head SHA 로 덮어쓴다 | 프리뷰가 어느 커밋을 도는지 알 수 있는 경로가 여기만 있다. |
| 네임스페이스를 만드는 곳 · GHCR 패키지는 공개라 `imagePullSecret` 이 없다 · Flux 가 애노테이션을 주입 | 네임스페이스와 imagePullSecret 이 없는 이유가 manifest 만으로는 드러나지 않는다. |
| ⚙️ 표시(CI 가 관리하는 줄) | SHA 로 고정된 값을 사람이 고치는 사고를 막는 표식이다. |
| DATA_PLANE_*_IMAGE env 도 `pin` job 이 관리한다 | env value 는 kustomize 의 images 변환이 닿지 않는 자리라 CI 가 따로 고정해야 한다 — 고정 방식이 다른 이유가 여기만 있다. |
| 셸 데이터 전송 게이트와 S3 목적지 · off 면 프리즈를 거부한다 · PR 프리뷰는 이 이름을 false 로 덮어쓴다 | 게이트가 언제 켜지고 무엇을 아카이브하는지가 manifest 값에 없다. |
| 이 항목이 env 인덱스 2 를 유지해야 한다 | e2e 오버레이가 env 를 인덱스로 패치하므로 순서가 깨지면 엉뚱한 항목을 덮어쓴다. |
| claude-code Secret 이 담는 것과 담지 않는 것 | 토큰이 어디까지 들어가는지가 다른 자리에 없다(AC-E6). |
| `CLAUDE_CODE_CONFIG_CONFIGMAP` 을 바꾸면 두 `configMapKeyRef` 이름을 같은 리터럴로 바꿔야 한다 | Kubernetes 가 env 값을 보간하지 않아 깨지는 방식이 코드에 없다. |
| platform-default 모델과 UI 스냅샷 — 세션 파드는 자기 `configMapKeyRef` 를 따로 해석한다 | 두 소비자가 같은 값을 다른 방식으로 읽는다는 사실이 manifest 에 없다. |
| 순서 있는 모델 목록이 UI picker 용 JSON 배열이고 비우면 자유 입력이 남는다 | 빈 값의 결과가 코드에 없다. |
| claude-code 데이터 전송 게이트 · 목적지가 승인되기 전까지 끄라는 안내 · 프리뷰 오버레이의 false 덮어쓰기 | 게이트가 켜졌을 때 무엇이 아카이브되는지가 manifest 에 없다. |
| 워크로드 아카이브 S3 설정(버킷·ARN·리전·접두사)과 `checkpoint-s3` ConfigMap 을 쓰는 이유 · REQUIRED(no `optional`) 이라 pod 가 뜨지 않는다 · 운영은 external-secrets · kind e2e 는 MinIO · 수동 라운드 트립은 직접 만든다 | ConfigMap 의 출처와 부재의 결과가 다른 자리에 없다 — 이번 판정에서 제거한 예시 파일의 같은 문장 사본이 여기의 정본이다. |
| S3 설정이 credential 이 아니라 정적 키가 없고 assume-role 이라 ConfigMap 이라는 설명 | Secret/ConfigMap 선택의 근거가 코드에 없다. |
| minimax-code 워크로드(AC-G1~G4) · 이 세 항목이 env 목록 맨 끝이어야 한다 | e2e 오버레이가 env 를 인덱스로 잡아 앞쪽에 끼면 그쪽 패치가 엉뚱한 항목을 덮어쓴다. |
| minimax-code Secret 과 ConfigMap 의 역할 분담 · 이름이 겹치면 기동을 거부한다 | 두 타입의 credential 이 섞이면 안 되는 이유와 거부 동작이 코드에 없다. |
| minimax-code 데이터 전송 게이트 · 프리뷰 오버레이가 false 로 덮어써야 하고 그 변경이 먼저 들어가야 한다 | 안 그러면 프리뷰 control plane 이 체크포인트 저장소 없이 기동하다 종료한다는 결과가 manifest 에 없다. |
| 승인 게이트는 PocketAide · 주소는 게이트 뒤 타입의 헬퍼 파드에만 평문 env 로 전달된다 · 인증은 projected 토큰이고 호출자로 등록돼 있어야 한다 · 비우면 세션 MCP 가 도구를 하나도 내놓지 않는다 | 주소의 반경과 빈 값의 결과가 다른 자리에 없다. |
| drop 파일 전달 · audience 가 단기 키로 바뀌는 계약 · `SA_ALLOW` 에 session-platform/session-mcp 가 있어야 하고 없으면 403(fail-closed) · 첫 요청이 늦은 이유 · 비우면 drop 도구가 목록에 오르지 않는다 · env/16 인덱스 고정 | 도구의 노출 조건과 실패 방식이 코드에 없고 인덱스 고정도 여기에만 적혀 있다. |
| codex 워크로드와 멀티테넌시의 다섯 항목이 env 목록 맨 끝이어야 한다(env/19) · 이미지 고정 방식 | 인덱스 패치의 파괴 방식이 코드에 없다. |
| codex 세션은 ChatGPT 로그인을 스스로 한다 · `codex-credentials` 와 `codex-config` 의 키 범위 · 둘 다 없어도 세션이 뜬다 | 키의 범위와 부재의 결과가 manifest 에 없다. |
| codex 전용 데이터 전송 게이트 · 아카이브에 로그인 파일이 들어간다 · 프리뷰 오버레이의 false 덮어쓰기 | 게이트의 아카이브 대상이 무엇인지가 manifest 에 없다. |
| 테넌시 설정이 없으면 Bearer 호출이 403 · TokenReview 에 `system:auth-delegator` 바인딩이 필요하다 | 부재의 결과와 바인딩의 위치(rbac.yaml 머리말과 같은 이유로 base 밖)가 코드에 없다. |
| codex-task 워크로드와 에이전트 인증 풀의 일곱 항목이 env 목록 맨 끝이어야 한다(env/24·env/29) | 인덱스 패치의 파괴 방식이 코드에 없다. |
| codex-task 모델 카탈로그 · Secret 과 ConfigMap 의 키 범위 · 이름이 codex-manager 와 겹치면 안 된다(AC-M1) | 이름 충돌의 결과가 코드에 없다. |
| codex-task 전용 데이터 전송 게이트 · 아카이브에 로그인이 없고 셸이 만든 작업 디렉터리 파일이 들어간다 | 게이트의 아카이브 대상이 무엇인지가 manifest 에 없다(AC-N4). |
| 인증 풀 크기 · 슬롯 i 의 Lease·PVC 이름 규칙 · control-plane 이 만들었다 지우지 않는다 · 0 이면 이 타입이 `/config` 에 나오지 않는다 | 슬롯 수의 효과가 API 응답에 나타나지 않는다. |
| claude-code 공급자 인증 모드 · subscription 은 `oauth-token` 을 받아 사이드카 없이 붙고 gateway 는 base-url·auth-token 경로 | 두 모드가 토큰을 어디서 얻는지 차이가 manifest 에 없다(AC-E7). |
| 풀 슬롯 PVC 스토리지 클래스 · 기본 StorageClass 가 없어 비우면 Pending · efs 는 RWX 라 세션이 노드에 묶이지 않고 · efs 는 PVC 이름으로 경로를 정해 프리뷰 슬롯이 운영 슬롯과 겹치지 않는다 | 비웠을 때의 결과와 efs 를 고른 이유가 코드에 없다(AC-N1). |
| 구독 모드 claude-code 의 모델 카탈로그는 별도 선택 키에서 온다 · platform-default 세션 파드도 이 키를 읽는다 | 게이트웨이의 model·models 가 구독에서 뜻이 없다는 사실이 manifest 에 없다(AC-E7). |
| codex-manager 슬롯 풀 · 옛 이름 `codex-chat` 을 남긴 이유 · 슬롯 i 의 Lease·PVC 와 로그인·매니저 작업 DB co-location · 채팅이 장기 단일 세션이라 1 · 0 이면 타입이 안 나오고 · efs 는 NFS 라 매니저 작업 DB 는 WAL 을 안 쓴다 | 이름의 유래와 풀 크기·스토리지 선택의 이유(AC-N6)가 코드에 없다. |
| 파드 종료 시 자동 아카이브(AC-B5) · 아카이브 게이트가 켜진 타입이 스스로 상태를 묶어 서명한 2시간 URL 로 올리고 · env 인덱스 패치를 피하려고 맨 끝에 둔다 | 자동 아카이브의 경로와 주체가 manifest 에 없다. |

### `deploy/base/kustomization.yaml` (13줄)

| 묶음 | 유지 사유 |
| --- | --- |
| 머리말 — base 매니페스트 · Flux 가 prod 오버레이로 · kind e2e SUT 가 재사용 · 환경 중립 기본값을 둔다 | 이 base 의 소비처와 「여기에 환경 값을 넣지 않는다」는 규칙이 코드에 없다. |
| 이 base 를 소비하는 곳 셋(운영 flux-cd-apps · PR 프리뷰 · e2e 오버레이)과 운영이 deploy 브랜치의 SHA 고정 커밋을 추적한다 | 소비처가 다른 레포에 있어 여기서 복원할 수 없다. |
| 2)·3) 은 base 의 env 를 이름 또는 인덱스로 덮어쓴다 · env 순서를 바꾸면 e2e 오버레이도 고쳐야 한다 | 인덱스 패치가 깨지는 방식이 코드에 없다. |

## 이 패스가 남기는 것

- 원장 L 표의 이 10행은 판정 칸이 `완료` 가 되고, 각 행의 주석 줄 수와 지문이 이번 판정 뒤의 실측값으로
  갱신된다 — 제거한 줄은 이 패스에서만 세었고, 원장에는 남은 값이 적힌다.
- `deploy/base/` 의 L 행은 2026-12-29 재기준 `main` 기준 17행 556줄이고, 이 슬라이스가 그 가운데 **10행 404줄**을
  가져갔다. 남은 **7행 152줄**(`minimax-code-config-configmap.example.yaml` 27 ·
  `minimax-code-credentials-secret.example.yaml` 25 · `network-policy.yaml` 19 · `rbac.yaml` 36 ·
  `service.yaml` 3 · `session-mcp-serviceaccount.yaml` 13 ·
  `session-platform-tenants-configmap.example.yaml` 29)은 열린 형제 `rct_20261203-0001`(PR #409)의 PR head
  원장에서 `완료` 로 올라가 있다 — 그 형제가 맡은 몫이다.
- `deploy/overlays/` 와 나머지 축은 이 슬라이스의 범위 밖이며, 정의 「판정 슬라이스」가 정한 400줄 예산은 이
  덩어리가 다 썼고 — 남은 몫은 다음 판정 슬라이스가 가져간다(감지 단계가 잇는다).

