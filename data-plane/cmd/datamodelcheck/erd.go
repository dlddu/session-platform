package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// docTable is one table as docs/data-model/erd.md declares it.
type docTable struct {
	name    string
	meaning string
	columns []column
	indexes []index
}

// printERD writes the ERD of the real schema — the document is made from the
// engine, never from an old copy of it.
func printERD(catalog map[string]table, migrations string) error {
	names := make([]string, 0, len(catalog))
	for n := range catalog {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("# ERD — 매니저 작업 DB\n\n")
	b.WriteString("<!-- 이 파일은 `cd data-plane && go run ./cmd/datamodelcheck --emit-erd` 가 만든다. 손으로 고치지 않는다. -->\n\n")
	b.WriteString("```mermaid\nerDiagram\n")
	for _, n := range names {
		for _, c := range catalog[n].columns {
			if c.fk == "" {
				continue
			}
			ref := strings.SplitN(c.fk, ".", 2)
			parent, child := ref[0], n
			parentCard := "|o"
			childCard := "o{"
			if c.notNull {
				parentCard = "||"
			}
			if uniqueColumn(catalog[child], c.name) {
				childCard = "o|"
			}
			b.WriteString(fmt.Sprintf("    %s %s--%s %s : \"%s\"\n", parent, parentCard, childCard, child, c.name))
		}
	}
	b.WriteString("```\n")
	for _, n := range names {
		t := catalog[n]
		b.WriteString("\n## `" + t.name + "`\n\n")
		link := "../../" + migrations + "/" + t.file
		b.WriteString("의미: [" + link + "](" + link + ")\n\n")
		b.WriteString("| 컬럼 | 타입 | NULL | 키 |\n| --- | --- | --- | --- |\n")
		for _, c := range t.columns {
			key := ""
			if c.pk {
				key = "PK"
			}
			if c.fk != "" {
				key = "FK → " + c.fk
			}
			null := "YES"
			if c.notNull {
				null = "NO"
			}
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", c.name, c.typ, null, key))
		}
		b.WriteString("\n| 인덱스 | 컬럼 | UNIQUE | 조건 |\n| --- | --- | --- | --- |\n")
		for _, ix := range t.indexes {
			unique := "NO"
			if ix.unique {
				unique = "YES"
			}
			cond := ix.condition
			if cond == "" {
				cond = "-"
			}
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", ix.label, strings.Join(ix.columns, ", "), unique, cond))
		}
	}
	_, err := os.Stdout.WriteString(b.String())
	return err
}

// uniqueColumn reports whether the column is the only column of a unique index.
func uniqueColumn(t table, name string) bool {
	for _, ix := range t.indexes {
		if ix.unique && len(ix.columns) == 1 && ix.columns[0] == name {
			return true
		}
	}
	return false
}

// parseERD reads the tables the document declares.
func parseERD(path string) (map[string]*docTable, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]*docTable{}
	var cur *docTable
	mode := ""
	for _, ln := range strings.Split(string(b), "\n") {
		trimmed := strings.TrimSpace(ln)
		if strings.HasPrefix(trimmed, "## `") && strings.HasSuffix(trimmed, "`") {
			name := strings.TrimSuffix(strings.TrimPrefix(trimmed, "## `"), "`")
			t := &docTable{name: name}
			out[name] = t
			cur = t
			mode = ""
			continue
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(trimmed, "의미:") {
			cur.meaning = strings.TrimSpace(strings.TrimPrefix(trimmed, "의미:"))
			continue
		}
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			cells := splitRow(trimmed)
			if len(cells) == 0 {
				continue
			}
			switch cells[0] {
			case "컬럼":
				mode = "columns"
				continue
			case "인덱스":
				mode = "indexes"
				continue
			}
			if isSeparator(cells[0]) {
				continue
			}
			if mode == "columns" && len(cells) >= 4 {
				c := column{name: cells[0], typ: cells[1], notNull: cells[2] == "NO"}
				switch cells[3] {
				case "PK":
					c.pk = true
				default:
					if strings.HasPrefix(cells[3], "FK → ") {
						c.fk = strings.TrimSpace(strings.TrimPrefix(cells[3], "FK → "))
					}
				}
				cur.columns = append(cur.columns, c)
				continue
			}
			if mode == "indexes" && len(cells) >= 4 {
				cond := cells[3]
				if cond == "-" {
					cond = ""
				}
				cols := []string{}
				for _, c := range strings.Split(cells[1], ",") {
					c = strings.TrimSpace(c)
					if c != "" {
						cols = append(cols, c)
					}
				}
				cur.indexes = append(cur.indexes, index{label: cells[0], columns: cols, unique: cells[2] == "YES", condition: cond})
				continue
			}
		}
	}
	return out, nil
}

// splitRow splits one markdown table row into its cells.
func splitRow(ln string) []string {
	parts := strings.Split(strings.Trim(ln, "|"), "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// isSeparator reports whether the row is the dashed row under a header.
func isSeparator(cell string) bool {
	return cell != "" && strings.Trim(cell, "- ") == ""
}

// compare says where the engine catalogue and the document disagree.
func compare(catalog map[string]table, doc map[string]*docTable) []violation {
	var out []violation
	names := make([]string, 0, len(catalog))
	for n := range catalog {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := catalog[n]
		d, ok := doc[n]
		if !ok {
			out = append(out, violation{Invariant: "invariant-1", Kind: "table_missing_in_document", Object: n, Detail: "엔진 카탈로그에 있는 표가 ERD 에 없다", Expected: expectedTable(t)})
			continue
		}
		out = append(out, compareColumns(t, d)...)
		out = append(out, compareIndexes(t, d)...)
	}
	docNames := make([]string, 0, len(doc))
	for n := range doc {
		docNames = append(docNames, n)
	}
	sort.Strings(docNames)
	for _, n := range docNames {
		if _, ok := catalog[n]; !ok {
			out = append(out, violation{Invariant: "invariant-1", Kind: "table_not_in_engine", Object: n, Detail: "ERD 에 있는 표가 빈 DB 의 스키마에 없다", Expected: "-"})
		}
	}
	return out
}

// compareColumns compares the columns of one table.
func compareColumns(t table, d *docTable) []violation {
	var out []violation
	byName := map[string]column{}
	for _, c := range d.columns {
		byName[c.name] = c
	}
	for _, c := range t.columns {
		dc, ok := byName[c.name]
		if !ok {
			out = append(out, violation{Invariant: "invariant-1", Kind: "column_missing_in_document", Object: t.name + "." + c.name, Detail: "엔진 카탈로그에 있는 컬럼이 ERD 에 없다", Expected: fmt.Sprintf("| %s | %s | %s | %s |", c.name, c.typ, nullText(c.notNull), keyText(c))})
			continue
		}
		if dc.typ != c.typ {
			out = append(out, violation{Invariant: "invariant-1", Kind: "type_mismatch", Object: t.name + "." + c.name, Detail: "타입이 다르다", Expected: fmt.Sprintf("| %s | %s | %s | %s |", c.name, c.typ, nullText(c.notNull), keyText(c))})
		}
		if dc.notNull != c.notNull {
			out = append(out, violation{Invariant: "invariant-1", Kind: "nullability_mismatch", Object: t.name + "." + c.name, Detail: "NULL 허용이 다르다", Expected: fmt.Sprintf("| %s | %s | %s | %s |", c.name, c.typ, nullText(c.notNull), keyText(c))})
		}
		if keyText(dc) != keyText(c) {
			out = append(out, violation{Invariant: "invariant-1", Kind: "key_mismatch", Object: t.name + "." + c.name, Detail: "키가 다르다", Expected: fmt.Sprintf("| %s | %s | %s | %s |", c.name, c.typ, nullText(c.notNull), keyText(c))})
		}
	}
	for _, dc := range d.columns {
		found := false
		for _, c := range t.columns {
			if c.name == dc.name {
				found = true
			}
		}
		if !found {
			out = append(out, violation{Invariant: "invariant-1", Kind: "column_not_in_engine", Object: t.name + "." + dc.name, Detail: "ERD 에 있는 컬럼이 빈 DB 의 스키마에 없다", Expected: "-"})
		}
	}
	return out
}

// compareIndexes compares the indexes of one table.
func compareIndexes(t table, d *docTable) []violation {
	var out []violation
	byLabel := map[string]index{}
	for _, ix := range d.indexes {
		byLabel[ix.label] = ix
	}
	for _, ix := range t.indexes {
		dix, ok := byLabel[ix.label]
		if !ok {
			out = append(out, violation{Invariant: "invariant-1", Kind: "index_missing_in_document", Object: t.name + "." + ix.label, Detail: "엔진 카탈로그에 있는 인덱스가 ERD 에 없다", Expected: expectedIndex(ix)})
			continue
		}
		if strings.Join(dix.columns, ",") != strings.Join(ix.columns, ",") {
			out = append(out, violation{Invariant: "invariant-1", Kind: "index_columns_mismatch", Object: t.name + "." + ix.label, Detail: "인덱스 컬럼이 다르다", Expected: expectedIndex(ix)})
		}
		if dix.unique != ix.unique {
			out = append(out, violation{Invariant: "invariant-1", Kind: "index_uniqueness_mismatch", Object: t.name + "." + ix.label, Detail: "UNIQUE 여부가 다르다", Expected: expectedIndex(ix)})
		}
		if dix.condition != ix.condition {
			out = append(out, violation{Invariant: "invariant-1", Kind: "index_condition_mismatch", Object: t.name + "." + ix.label, Detail: "부분 인덱스 조건이 다르다", Expected: expectedIndex(ix)})
		}
	}
	for _, dix := range d.indexes {
		found := false
		for _, ix := range t.indexes {
			if ix.label == dix.label {
				found = true
			}
		}
		if !found {
			out = append(out, violation{Invariant: "invariant-1", Kind: "index_not_in_engine", Object: t.name + "." + dix.label, Detail: "ERD 에 있는 인덱스가 빈 DB 의 스키마에 없다", Expected: "-"})
		}
	}
	return out
}

// expectedTable renders the table the document should have.
func expectedTable(t table) string {
	var b strings.Builder
	b.WriteString("## `" + t.name + "`\n")
	for _, c := range t.columns {
		b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", c.name, c.typ, nullText(c.notNull), keyText(c)))
	}
	return b.String()
}

// expectedIndex renders the index row the document should have.
func expectedIndex(ix index) string {
	unique := "NO"
	if ix.unique {
		unique = "YES"
	}
	cond := ix.condition
	if cond == "" {
		cond = "-"
	}
	return fmt.Sprintf("| %s | %s | %s | %s |", ix.label, strings.Join(ix.columns, ", "), unique, cond)
}

// nullText renders the NULL column of the document.
func nullText(notNull bool) string {
	if notNull {
		return "NO"
	}
	return "YES"
}

// keyText renders the key column of the document.
func keyText(c column) string {
	if c.fk != "" {
		return "FK → " + c.fk
	}
	if c.pk {
		return "PK"
	}
	return ""
}

// printReport prints the report for a person.
func printReport(rep report) {
	fmt.Printf("체커: %s\n엔진: %s\n마이그레이션 파일 %d개 · 표 %d개 · 인덱스 %d개\n", rep.Checker, rep.Engine, rep.Migrations, rep.Tables, rep.Indexes)
	for _, in := range rep.Invariants {
		fmt.Printf("\n%s · %s — %s\n", in.ID, in.Title, in.Status)
		if in.Reason != "" {
			fmt.Printf("  %s\n", in.Reason)
		}
		for _, v := range in.Violations {
			fmt.Printf("  %s %s — %s\n", v.Kind, v.Object, v.Detail)
			if v.Expected != "" {
				fmt.Printf("    기대 행: %s\n", v.Expected)
			}
		}
	}
	fmt.Printf("\n종료 코드 %d — 0 정합 · 1 위반 · 2 판정 불가\n", rep.ExitCode)
}

// unused keeps filepath imported for the future slots of the checker.
var _ = filepath.Join
