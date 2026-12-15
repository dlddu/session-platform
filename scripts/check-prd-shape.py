#!/usr/bin/env python3
"""정리된 PRD 의 모양 검사.

PRD 는 보완 단락·완료 조건·검증 목록이 덧붙으며 다시 늘어난다. docs/prd/README.md 「이력」 절의
정리 현황 표에 오른 PRD 에 대해, 그 README 가 정한 모양을 강제한다(표에 없는 PRD 는 보지 않는다):

  P1  AC(`### AC-…`) 안의 칸은 설명·달성 가치·구체화 대상 셋뿐이다. 번호 항목(`- **3.**`, `3.`)과
      다른 칸(검증 방법 등)은 PRD 에 두지 않는다.
  P2  보완·개정 단락과 퇴역 자리표시가 없다(📌, `보완 (2026-…`, `*(퇴역`).
  P3  아직 정하지 않은 것을 적지 않는다(「아직 정하지 않」, 「미정」, TBD, 「열린 질문」).
  P4  AC 하나(헤딩부터 다음 헤딩 앞까지)가 MAX_AC_CHARS 자를 넘지 않는다. 상한은 줄어들 수만 있다.
  P5  짝 테스트 문서 docs/test/<같은 이름>.md 의 「AC 별 완료 조건」에 PRD 의 AC 마다
      `### <AC> 완료 조건` 절이 있고, 그 절에 번호 항목과 `- **검증 방법**:` 이 있다. PRD 에 없는
      AC 의 절은 없다.
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PRD_DIR = ROOT / "docs" / "prd"
TEST_DIR = ROOT / "docs" / "test"
README = PRD_DIR / "README.md"
MAX_AC_CHARS = 800

FIELDS = ("설명", "달성 가치", "구체화 대상")
ITEM = re.compile(r"^\s*(- \*\*\d+(-\d+)?\.\*\*|\d+\.\s)")
FIELD = re.compile(r"^- \*\*([^*]+)\*\*:")
MARKERS = (
    (re.compile(r"📌"), "📌 단락"),
    (re.compile(r"(보완|개정) \(\d{4}-"), "보완·개정 단락"),
    (re.compile(r"\*\(퇴역"), "퇴역 자리표시"),
)
UNDECIDED = re.compile(r"아직 정하지 않|미정|TBD|열린 질문")


def refactored_prds() -> list[Path]:
    text = README.read_text(encoding="utf-8")
    section = text.split("## 이력", 1)[1] if "## 이력" in text else ""
    names = re.findall(r"^\| \[[^\]]+\]\(([a-z0-9-]+\.md)\)", section, re.M)
    return [PRD_DIR / n for n in names]


def ac_sections(text: str) -> list[tuple[str, str]]:
    parts = re.split(r"(?m)^(?=#{2,3} )", text)
    return [(m.group(1), p.rstrip()) for p in parts if (m := re.match(r"### (AC-[A-Z]\d+)", p))]


def check_prd(prd: Path) -> list[str]:
    errs = []
    rel = prd.relative_to(ROOT)
    if not prd.exists():
        return [f"{rel}: README 정리 현황 표에 있지만 파일이 없다"]
    text = prd.read_text(encoding="utf-8")
    acs = ac_sections(text)

    for ac, body in acs:
        for line in body.split("\n")[1:]:
            if ITEM.match(line):
                errs.append(f"P1 {rel} {ac}: 번호 항목은 테스트 문서의 완료 조건에 둔다 — {line.strip()[:60]}")
            m = FIELD.match(line)
            if m and m.group(1) not in FIELDS:
                errs.append(f"P1 {rel} {ac}: PRD 의 AC 에 「{m.group(1)}」 칸을 두지 않는다")
        if len(body) > MAX_AC_CHARS:
            errs.append(f"P4 {rel} {ac}: {len(body)}자 — 상한 {MAX_AC_CHARS}자")

    for n, line in enumerate(text.split("\n"), 1):
        for pat, what in MARKERS:
            if pat.search(line):
                errs.append(f"P2 {rel}:{n}: {what}")
        if UNDECIDED.search(line):
            errs.append(f"P3 {rel}:{n}: 정하지 않은 것은 설계 문서의 열린 질문에 둔다")

    test = TEST_DIR / prd.name
    if not test.exists():
        errs.append(f"P5 {rel}: 짝 테스트 문서 {test.relative_to(ROOT)} 가 없다")
        return errs
    ttext = test.read_text(encoding="utf-8")
    blocks = dict(
        (m.group(1), m.group(2))
        for m in re.finditer(r"(?ms)^### (AC-[A-Z]\d+) 완료 조건\n(.*?)(?=^#{2,3} |\Z)", ttext)
    )
    for ac, _ in acs:
        block = blocks.get(ac)
        if block is None:
            errs.append(f"P5 {test.relative_to(ROOT)}: 「### {ac} 완료 조건」 절이 없다")
            continue
        if not any(ITEM.match(l) for l in block.split("\n")):
            errs.append(f"P5 {test.relative_to(ROOT)} {ac}: 완료 조건 번호 항목이 없다")
        if not re.search(r"(?m)^- \*\*검증 방법\*\*:", block):
            errs.append(f"P5 {test.relative_to(ROOT)} {ac}: 「검증 방법」이 없다")
    for ac in sorted(set(blocks) - {a for a, _ in acs}):
        errs.append(f"P5 {test.relative_to(ROOT)}: PRD 에 없는 {ac} 의 완료 조건 절")
    return errs


def main() -> int:
    prds = refactored_prds()
    errs = [e for p in prds for e in check_prd(p)]
    if errs:
        print("\n".join(errs))
        print(f"PRD 모양 검사 실패: {len(errs)}건")
        return 1
    print(f"PRD 모양 검사 통과: 정리된 PRD {len(prds)}개")
    return 0


if __name__ == "__main__":
    sys.exit(main())
