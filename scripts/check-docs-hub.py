#!/usr/bin/env python3
"""문서 포털 허브(docs/index.html) ↔ docs/ 아래 마크다운 문서 검사.

허브는 문서의 반영물이라, 문서를 더한 PR 이 허브를 고치지 않으면 그 문서는 포털에서
보이지 않는다. 사람이 기억해야만 지켜지던 이 규칙을 집합 비교로 강제한다:

  H1  허브의 `reader.html?doc=<경로>` 링크는 모두 docs/ 아래 실재 파일을 가리킨다.
  H2  docs/ 아래 모든 .md 는 허브에서 보인다. 보인다는 것은 둘 중 하나다.
        (a) 허브가 직접 링크한다.
        (b) 하위 디렉터리 D 의 입구 문서(D/README.md 또는 D/index.md)를 허브가 링크하고,
            그 입구에서 D 안의 상대 링크만 따라가 닿는다(디렉터리 링크는 그 안의 .md 전부).
            판정 이력·월별 집계처럼 입구가 목차를 갖는 묶음을 위한 길이다.

허브 머리 주석 안의 예시 링크는 문서가 아니므로 보지 않는다.
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DOCS = ROOT / "docs"
HUB = DOCS / "index.html"
ENTRY_NAMES = ("README.md", "index.md")


def hub_links() -> set[str]:
    text = re.sub(r"<!--.*?-->", "", HUB.read_text(encoding="utf-8"), flags=re.S)
    return {m.split("#", 1)[0] for m in re.findall(r'reader\.html\?doc=([^"\'#\s]+)', text)}


def md_links(path: Path) -> set[Path]:
    """`path` 안의 상대 링크가 가리키는 .md 파일들. 디렉터리 링크는 그 안의 .md 전부다."""
    out = set()
    text = path.read_text(encoding="utf-8")
    for target in re.findall(r"\]\(([^)\s]+)", text):
        target = target.split("#", 1)[0]
        if not target or re.match(r"^[a-z]+:", target):
            continue
        resolved = (path.parent / target).resolve()
        if resolved.is_dir():
            out |= {p.resolve() for p in resolved.glob("*.md")}
        elif resolved.suffix == ".md" and resolved.is_file():
            out.add(resolved)
    return out


def reachable_within(entry: Path, scope: Path) -> set[Path]:
    seen, todo = {entry}, [entry]
    while todo:
        for nxt in md_links(todo.pop()):
            if scope in nxt.parents and nxt not in seen:
                seen.add(nxt)
                todo.append(nxt)
    return seen


def main() -> int:
    errors = []
    links = hub_links()

    for rel in sorted(links):
        if not (DOCS / rel).is_file():
            errors.append(f"H1 허브 링크가 없는 파일을 가리킨다: {rel}")

    visible = {(DOCS / rel).resolve() for rel in links if (DOCS / rel).is_file()}
    for rel in sorted(links):
        entry = (DOCS / rel).resolve()
        if entry.name in ENTRY_NAMES and entry.parent != DOCS.resolve() and entry.is_file():
            visible |= reachable_within(entry, entry.parent)

    for md in sorted(DOCS.rglob("*.md")):
        if md.resolve() not in visible:
            errors.append(f"H2 허브에서 보이지 않는 문서: {md.relative_to(DOCS)}")

    total = len(list(DOCS.rglob("*.md")))
    if errors:
        print("\n".join(errors))
        print(f"\n실패 {len(errors)}건 — docs/index.html 에 행을 더하거나, 묶음의 입구 문서에서 링크한다.")
        return 1
    print(f"허브 검사 통과: 허브 링크 {len(links)}개, docs/ 마크다운 {total}개 모두 허브에서 보인다.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
