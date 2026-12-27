# 데이터 모델 문서

이 폴더는 매니저 작업 DB(슬롯마다 파일 하나인 SQLite)의 **지도**다. 지도�� 실재와 어긋나면 지도�� 고친다 —
땅(코드)을 지도에 맞추지 않는다. 판정은 이 레포의 체커(`data-plane/cmd/datamodelcheck`)가 한다.

| 문서 | 짝을 이루는 실재 | 충돌 시 이기는 쪽 |
|---|---|---|
| [`erd.md`](./erd.md) | 마이그레이션을 전부 적용한 스키마 | **스키마** |
| [`query-patterns.md`](./query-patterns.md) 의 패턴·호출 지점 | 코드의 쿼리 지점 | 존재 여부는 **코드** |
| [`query-patterns.md`](./query-patterns.md) 의 지원 인덱스 칸 | 빈 DB 에서 엔진이 낸 쿼리 플랜 | **엔진** |

정합 상태 = **불변식 1 ∧ 불변식 2 ∧ 불변식 3**.

## 형태 정의

형태 = **(연산, 대상 테이블, 등치 조건 컬럼, 범위 조건, 정렬)**. 한 줄, 다섯 칸을 ` | ` 로 나눈다.

```text
<연산> <테이블[,테이블…]> | eq(<…>) | range(<…>) | order(<…>)
select sp_work_turns | eq(sp_work_turns.task_id) | - | order(sp_work_turns.id desc)
```

- 연산: `select` · `insert` · `update` · `delete` · `upsert`.
- 대상 테이블: `FROM`·`JOIN`·`UPDATE`·`DELETE FROM`·`INSERT INTO` 의 테이블. 여럿이면 이름순으로 `,` 연결.
- eq: `=`·`IS`·`IN (…)` 으로 비교되는 컬럼. 조인 등치는 `a.x=b.y`. 이름순·중복 제거.
- range: `<`·`<=`·`>`·`>=`·`BETWEEN`·`LIKE` 로 비교되는 컬럼. 이름순·중복 제거.
- order: `ORDER BY` 목록을 원래 순서대로, 각 항목에 `asc`/`desc`.
- 조건의 왼쪽이 컬럼이 아니라 식이면(`lower(email) = ?`) 식을 정규화해 그대로 쓴다 — `eq(lower(email))`.
- `OR` 로 묶인 조건, `!=`·`NOT`·`NOT IN` 은 형태에 넣지 않는다.
- 빈 칸은 `-`. 식별자는 소문자, 따옴표 제거. 테이블이 하나면 컬럼명만, 여럿이면 `테이블.컬럼`.
- 서브쿼리·CTE·`UNION` 은 바깥 쿼리와 한 형태로 합친다.

## 인덱스 라벨

- 마이그레이션이 이름을 준 인덱스 → 그 이름(`sp_work_turns_task`).
- PK → `PK(<테이블>)`.
- 제약에서 엔진이 만든 이름 없는 UNIQUE → `UNIQUE(<테이블>.<컬럼>,…)`.
- 조인 패턴의 지원 칸은 테이블마다: `sp_work_turns: sp_work_turns_task; sp_work_tasks: PK(sp_work_tasks)`.

## 추출 제외 범위

제외는 **쿼리가 아닌 것**만 뺀다. 제품 경로의 쿼리를 체커가 어려워한다는 이유로 빼지 않는다.
- 테스트 파일(`*_test.go`)과 테스트 픽스처(`/testdata/`)는 쿼리가 아니라 판정 대상이 아니다.
- 이 레포에는 SQLite DB 가 하나 더 있다 — 레포 접근 허용목록(`control-plane/internal/repoaccess/store.go`, 표 `allowlist`·`access_requests`). 이 모델은 매니저 작업 DB 만 본다.
- 스키마 관리용 표는 `schema-exclude` 로 뺀다.

체커와 versionScript 가 **함께** 읽는 블록 하나:

````text
```data-model-scope
migrations: data-plane/internal/workschema
checker: data-plane/cmd/datamodelcheck
scope: data-plane/cmd/agent
exclude: _test\.go$|/testdata/
site: \.(QueryContext|QueryRowContext|ExecContext|PrepareContext)\(
schema-exclude: ^sqlite_sequence$
sql: \b(FROM|JOIN|INTO|DELETE FROM) [a-z_]+\b|\bUPDATE [a-z_]+( +SET\b| *\\?$)|\bWHERE\b|\b(AND|OR) \(?[a-z_.()]+ *(=|<|>|!=|IN |IS |LIKE|BETWEEN)|\bORDER BY\b|\bON CONFLICT\b
```
````

## 풀스캔 허용 기준

기준 표는 [`fullscan-criteria.md`](./fullscan-criteria.md) 에 있다. 그 파일은 **사람이 소유한다** — data plane 은
기준을 여기서에 착지시키지 않고 제안 PR 로 올린다. 지원 인덱스가 없는 패턴의 현황 서술만 이 문서에 둔다.

## 체커

- 실행 명령: `cd data-plane && go run ./cmd/datamodelcheck --json`
- 엔진: SQLite (modernc.org/sqlite v1.46.0) — 빈 DB 에 마이그레이션을 순서대로 전부 적용한 뒤 카탈로그를 읽는다.
- CI: `.github/workflows/test.yml` 의 `data-plane` 잡 옆의 `datamodelcheck` 잡. 모드는 `report` — 세 불변식이 처음 참이 된 뒤 `gate` 로 바뀐다.
- 종료 코드: `0` 정합 · `1` 위반(리포트의 위반 항목이 gap) · `2` 판정 불가(엔진 없음, 마이그레이션 실패, 문서·블록 파싱 실패).
- 이 골격은 **불변식 1**(ERD ↔ 스키마)만 판정한다. 불변식 2·3 은 슬라이스 (2)·(3) 이 채우며, 그때까지 종료 코드는 `2` 다.
