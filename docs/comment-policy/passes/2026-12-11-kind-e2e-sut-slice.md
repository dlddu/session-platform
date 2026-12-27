# kind e2e SUT 배포·기동 축 주석 필요성 판정 (2026-12-11)

definition 「판정 슬라이스」가 정한 크기 규칙대로 가져온 한 덩어리다. 원장 13행 · **395줄**
(L 389줄 + E 6줄)을 필요성 시험으로 닫았다 — **제거 38줄 · 유지 357줄**.

범위는 **kind 기반 e2e SUT** 축이다 — `deploy/overlays/e2e/` 의 배포 매니페스트 8파일과
`scripts/e2e/` 의 기동·검사 스크립트 5파일. 같은 모델의 열린 형제 task 16건의 계획 대조표와
대상 레포의 열린 PR 48건의 변경 파일 목록을 전수 대조해, 이 13행이 어느 형제·PR 과도 겹치지
않음을 확인했다(교집합 0).

## 제거 38줄 — 「이미 말하는 곳」이 있는 주석

| 위치 | 제거한 것 | 이미 말하는 곳 (복원 경로) |
| --- | --- | --- |
| `scripts/e2e/check-scenario-mapping.sh` 헤더 (31줄) | 규칙 8항목 목록(시나리오 → 파일, 파일 → 시나리오, 비-시나리오 파일 등재, 두 등록표의 상호 배제, 없는 시나리오 참조 금지, 행·합계 일치, 유예 표, 미분류 공백 금지)과 매칭 단위 목록(`web/e2e/*.spec.ts` 만, Go 테스트·공용 하네스·integration 은 제외) | ② `docs/test/e2e.md` 「시나리오 ↔ e2e 매핑 규칙」 절 — 검사기가 강제하는 규칙의 정본이 그 절이며, 이 헤더는 그 절의 번호 옮겨 적기였다. 이 스크립트가 강제하는 규칙이 곧 그 절의 규칙이므로, 규칙이 바뀌면 스크립트가 따라가야 하고 그 기준은 스크립트 안에 두 벌로 남길 필요가 없다 |
| `scripts/e2e/check-scenario-mapping.sh` 줄 끝 주석 6줄 (E 표면) | `<path>\t<scenario id>` · `<path>` · `<marker>` → 행 구획의 형식 설명과 `block`·`overlap`·`check_num` 함수 인자의 의미 | ① 해당 코드 — 콜론·탭·마커 표기가 이미 그 자리에 그대로 있다. 형식만 다시 적은 것이라 지워도 읽는 사람이 잃는 정보가 없다 |
| `scripts/e2e/down.sh` 헤더 1줄 | 「kind 기반 e2e SUT 를 내린다」는 문장 | ① 스크립트 이름과 첫 줄의 명령 — `scripts/e2e/up.sh` 가 만든 것을 `down.sh` 가 되돌린다는 사실은 파일 이름과 호출 위치가 말한다 |

`scripts/e2e/down.sh` 는 이 패스 뒤 **주석 0줄**이 되어 원장에서 행이 빠졌다 — 주석이 없는 파일을
원장에 두면 게이트의 R2 가 실측 0 줄과 등재 1 줄을 비교해 붉어진다. 같은 이유로 E 표면의
`scripts/e2e/check-scenario-mapping.sh` 행도 사라졌다.

## 유지 357줄 — 묶음마다 필요 사유 한 문장

아래는 같은 사유를 공유하는 묶음별로 남긴 이유다. 전부 「지우면 틀린 판단을 하거나 필요한 사실을
확인하는 데 비용이 든다」에 걸린 주석이다 — 코드가 보여 주지 못하는 계약·제약·관측 사실이
여기에 있다.

| 위치 | 왜 남나 |
| --- | --- |
| `deploy/overlays/e2e/kustomization.yaml` 헤더 | overlay 가 프로덕션 base 와 다른 세 지점(로컬 빌드 이미지·NodePort·2 복제본)을 왜 여기서만 바꾸는지 — 2 복제본은 AC-C1 의 교차 복제 상태 공유를 위한 것이고 운영은 1 을 유지한다는 결정, `kind-config.yaml` 가 kustomization 이 아니라 CLI 설정이라 **넣으면 안 되는** 이유 |
| 같은 파일의 패치별 주석 | 각 patch 가 무엇을 가리키는지: MinIO 자격증명 Secret 이 운영의 external-secrets 와 다른 이유, claude-code·minimax-code·codex 의 ConfigMap·Secret 이 SUT 전용 임시값인 이유, AC-N11 매니저 쌍 opt-in, 공급자 스탠드인, 승인 게이트웨이(PocketAide 실물·IdP 만 대역), fetch-origin 과 drop 은 실 배포 가능·실 SA 교환이라 충실도 허용목록 밖인 이유, 테넌트 ServiceAccount, ReadWriteMany 볼륨 클래스, 세션 MCP 가 닿는 파일 공유 서비스 |
| 같은 파일의 이미지·env replace 블록 | 이미지를 레지스트리 대신 `kind load` 로 싣고 2 복제본을 도는 이유, env 인덱스 대응, **env/3 이후 replace 마다 `test` 로 이름을 먼저 확인하는 순서 규칙**(순서가 바뀌면 조용히 다른 변수가 뒤집힌다), 아카이브 게이트를 ON 으로 고정하는 이유(AC-D4 셸 왕복을 자동 단언으로), minimax-code·codex·codex-task 이미지가 ghcr 태그가 아니라 로컬 빌드라 없으면 ImagePullBackOff 인 이유, 슬롯 StorageClass(운영 efs·kind 는 비움), codex 매니저 슬롯 풀 크기, 네트워크 정책 제외(Kind 의 kindnet 도 NetworkPolicy 를 강제해 NodePort 헬스체크가 떨어진다) |
| `deploy/overlays/e2e/shared-volume-provisioner.yaml` 헤더 | kind 기본 `standard` 클래스가 ReadWriteOnce 밖의 접근 모드를 거부해 AC-F5 의 claim 이 서지 않고 세션 생성이 끝나지 않는 이유, 두 번째 local-path 프로비저너를 sharedFileSystemPath 모드로 두는 이유(노드 애피니티 없는 PV · 양 노드가 같은 호스트 디렉터리를 바인드 마운트해야 하는 전제), 운영 무영향, 이름 재사용과 클러스터 범위 이름만 바꾼 이유, 두 모드 배타성과 이 키의 의미, 이미지에 bake 된 이유와 kind 버전 고정, 기본 클래스로 두지 않는 이유 |
| `deploy/overlays/e2e/e2e-pocket-aide.yaml` 헤더·본문 | 승인 상대가 대역이 아니라 실 PocketAide 이고 IdP 만 대역인 이유(실 계정·브라우저 동의가 kind 안에서 불가능), oidc-mock 의 issuer 가 PocketAide 의 OIDC_ISSUER 와 글자까지 같아야 하는 이유(다르면 기동 시 log.Fatalf 로 죽음)·서명 키가 매 기동마다 새로 만들어져 이전 토큰이 무효가 되는 이유, TokenReview 바인딩이 없으면 외부 호출이 503(검증 불가)으로 보이는 이유, 복제 1 을 SQLite 단일 쓰기 불변식으로 고정한 이유와 emptyDir 저장소(재시작하면 호출자 등록이 사라진다), audience 가 control plane 의 projected 토큰 값과 같아야 하는 이유, 서비스 주소·포트·이름이 운영과 같아 base 값을 그대로 쓰는 이유 |
| `deploy/overlays/e2e/minio.yaml` 헤더·본문 | 스냅샷 아카이브는 세션 파드보다 오래 살면서 두 복제본이 공유해야 하고(스냅샷과 복원이 다른 복제본으로 갈 수 있다) 그래서 실제 S3 코드 경로를 그대로 쓰며 테스트 전용 저장소 대역이 아닌 이유, MinIO 이미지의 uid/gid 65532·셸 부재 때문에 init 컨테이너가 버킷 디렉터리를 만들어야 하는 이유, 최상위 디렉터리가 곧 버킷이라 서버 전에 만들어야 경합이 없��는 이유, 2026-10 부터 MinIO 가 무명 pull 을 거부해 ImagePullBackOff 였고 Chainguard 가 같은 업스트림을 소스에서 다시 빌드한다는 이유 |
| `deploy/overlays/e2e/claude-code.yaml` 헤더·본문 | 비-자격증명 키와 자격증명을 나누고 툴 실행 컨테이너에는 공급자 자격증명을 주지 않는 이유(hermetic 시험이 외부 API 로 placeholder 를 보내지 않게), **옛 루프백 주소를 반복하지 않는 이유**(검사기의 R10 이 이 파일 본문과 차단 행 리터럴을 대조하므로 과거 값이 주석에 남으면 설정이 옮겨간 뒤에도 통과한다), 발급자를 시스템 루트에 추가만 하는 이유와 나머지 AC-E6 왕복이 실물인 이유 |
| `deploy/overlays/e2e/e2e-drop.yaml` 헤더·본문 | 서버가 운영과 같은 코드이고 서비스 계정 교환(TokenReview)도 실물이라 치환이 없어 충실도 허용목록에도 오르지 않는 이유, 운영과 다른 지형(ExternalName·Traefik)·아키텍처(발행 이미지가 arm64 뿐이라 amd64 에서 못 돌아 소스 빌드로 싣는 이유)·저장소(빈 PVC, 보관 기간·용량 상한은 drop 자신의 몫), SA_ALLOW 이 이 SUT 네임스페이스의 session-mcp 뿐이고 프리뷰를 일부러 빼면 403 으로 닫힌 쪽으로 실패하는 이유, TokenReview 권한이 클러스터 범위라 drop 의 base 에 없고 운영은 flux-cd-apps 가 붙이는 이유, 패커에 ENTRYPOINT 가 없다는 사실 |
| `deploy/overlays/e2e/kind-config.yaml` 헤더 | NodePort 와 extraPortMapping 조합으로 백그라운드 포트포워드 없이 SUT 에 닿는 이유(오버레이가 Service 를 바꾸고 이 파일이 host 포트를 노드 포트로 넘긴다), AC-F5 — 양 노드가 같은 호스트 디렉터리를 바인드 마운트해야 sharedFileSystemPath 전제가 성립해 ReadWriteMany 가 서는 이유 |
| `deploy/overlays/e2e/minimax-code.yaml` 헤더 | 승인 게이트 e2e 가 이 타입을 띄우므로 프로바이더가 이 클러스터 안에 있어야 하고 claude-code 스탠드인과 같은 base-url·issuer·키를 쓰는 이유, k3s-mcp-token 을 두지 않는 이유(있으면 프록시가 github.com 에서 마켓플레이스를 당기는데 이 클러스터는 갈 수 없다) |
| `scripts/e2e/fixtures.sh` 헤더·본문 | 고정 이미지는 클러스터 없이 로컬 docker 에만 빌드하고 up.sh 가 kind 에 올리는 이유, 발행 이미지에는 IdP 가 없어 PocketAide·oidc-mock 을 한 커밋에서 소스로 빌드해야 하고 POCKET_AIDE_SHA 가 그 의존성의 유일한 핀이라는 이유, drop 발행 이미지가 arm64 뿐이라 amd64 에서 못 돌고 DROP_SHA 가 유일한 핀이며 같은 distroless 패커를 쓰는 이유 |
| `scripts/e2e/lane-runner/runner.sh` | 모니터 HOME 이 명시적으로 opt-in 한 시나리오만 스크립트 모델 출력을 쓴다는 제약, 두 실제 레인이 모두 바쁜 걸 시험이 관찰한 뒤에 첫 모델 응답을 푼다는 순서 계약, kind 에 외부 Codex 로그인이 없어 최종 모델 응답이 없고 테스트 러너가 텍스트를 준다는 사실(허용목록 지시자와 그 다음 줄) |
| `scripts/e2e/check-scenario-mapping.sh` 남은 13줄 | 어느 파일이 무엇의 정본인지(시나리오 집합은 `docs/test/*.md` 의 `### 시나리오 N:` 머리글, 매핑은 매칭 파일의 `// 검증 시나리오:` 머리글, 등록부는 `docs/test/e2e.md`)라는 포인터, 시나리오 식별자에 하위 번호(예 `2-1`)가 실제로 있으므로 머리글의 번호 토큰을 그대로 복사해야 하고 재번호하면 안 된다는 계약, 유예 표의 현행 대체 검증 칸과 대조해야 하는 이유(선언과 표가 함께 썩는다), 빈 표에서 grep 이 1 을 돌려 `set -e` 가 실패 출력 전에 죽으므로 그 명령 뒤에 OR 조건이 필요한 이유, 판단하지 않은 시나리오가 초록 아래 쌓이는 것을 막는 공백 0 규칙과 그 불변식, 남은 잔여가 유예뿐이라 다음 슬라이스가 무엇을 집어야 하는지 로그로 바로 보이는 이유 |

## 판단이 갈린 것

- **`kustomization.yaml` 의 env 인덱스 대응 목록을 남겼다.** 지문(인덱스→키 대응)을 반복한 것이니 ② 재진술로 볼 수도 있다. 남긴 이유는 이 목록이 **replace 의 순서를 검증하는 규칙**(env/3 이후에는 `test` 가 먼저 온다)과 한 덩어리여서, 목록만 남기고 규칙을 잃으면 순서가 바뀌었을 때 조용히 다른 변수가 뒤집힌다 — 는 함의를 잃기 때문이다.
- **`kustomization.yaml` 의 패치별 주석을 하나로 묶어 적었다.** 패치마다 이유가 다르지만 전부 「이 SUT 가 운영과 다른 지점」的 근거이므로 같은 묶음의 한 문장으로 적었다. 개별 이유가 다르면 다음 패스가 이 행을 다시 열 때 근거를 잃는다.
- **e2e SUT 의 「대역」 표기를 그대로 뒀다.** 정의의 「정합 상태」는 주석의 필요성만 보지 않고 표기의 정확성도 보지 않는다 — 오탐의 근거는 「유지는 기록으로 끝난다」에 남긴다.

## 코드 동작은 변하지 않았다

비-주석·비-공백 줄이 판정 전후 **바이트 동일**이다. 제거한 것은 주석 줄뿐이고 실행 경로에 손대지 않았다.
`scripts/e2e/check-scenario-mapping.sh` 는 헤더 주석만 줄었고 함수·grep·sed 호출은 그대로다.

## 남는 것

**이 슬라이스 밖이다.** 원장 L 표면의 미판정 잔여와 E 표면 잔여는 같은 모델의 다음 판정 슬라이스가
definition 「판정 슬라이스」의 크기 규칙(400줄)을 그대로 이어받는다.
