// Command datamodelcheck judges the data-model documents against the real
// schema of the manager work DB.
//
// It is the judge the data model asks for: docs/data-model/README.md declares
// where the migrations, the checker and the query scope are, and this command
// reads that declaration instead of hard-coding it. It applies the migrations
// to an empty database, reads the engine catalogue, compares it with
// docs/data-model/erd.md and reports what does not match.
//
// Exit codes: 0 aligned, 1 violation, 2 undecidable. Undecidable is never
// folded into 0 — a checker that cannot decide must say so.
package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

// scope is the range declaration of docs/data-model/README.md. The checker
// reads it from there and nowhere else — a second copy of the range in this
// file would be a second truth (contract C2).
type scope struct {
	migrations    string
	checker       string
	scope         []string
	exclude       string
	site          string
	sql           string
	schemaExclude string
}

// column is one column of one table as the engine catalogue reports it.
type column struct {
	name    string
	typ     string
	notNull bool
	pk      bool
	fk      string
}

// index is one index of one table with the label the catalogue uses.
type index struct {
	label     string
	columns   []string
	unique    bool
	condition string
}

// table is one table as the engine catalogue reports it.
type table struct {
	name    string
	columns []column
	indexes []index
	file    string
}

// violation is one difference between the engine catalogue and the document.
type violation struct {
	Invariant string `json:"invariant"`
	Kind      string `json:"kind"`
	Object    string `json:"object"`
	Detail    string `json:"detail"`
	Expected  string `json:"expected"`
}

// invariant is one of the three invariants with what the checker could say
// about it.
type invariant struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Status     string      `json:"status"`
	Reason     string      `json:"reason,omitempty"`
	Violations []violation `json:"violations,omitempty"`
}

// report is what --json prints.
type report struct {
	Checker    string      `json:"checker"`
	Engine     string      `json:"engine"`
	Migrations int         `json:"migrations"`
	Tables     int         `json:"tables"`
	Indexes    int         `json:"indexes"`
	Invariants []invariant `json:"invariants"`
	ExitCode   int         `json:"exitCode"`
}

var (
	jsonOut   = flag.Bool("json", false, "print the report as machine-readable JSON")
	emitERD   = flag.Bool("emit-erd", false, "print the ERD of the real schema and exit")
	readmeRel = "docs/data-model/README.md"
	erdRel    = "docs/data-model/erd.md"
)

func main() {
	flag.Parse()
	root, err := repoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: %v\n", err)
		os.Exit(2)
	}
	readme, err := os.ReadFile(filepath.Join(root, readmeRel))
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: %s 를 읽지 못했다 — %v\n", readmeRel, err)
		os.Exit(2)
	}
	sc, err := parseScope(string(readme))
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: 범위 선언을 읽지 못했다 — %v\n", err)
		os.Exit(2)
	}
	files, err := migrationFiles(root, sc.migrations)
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: 마이그레이션을 읽지 못했다 — %v\n", err)
		os.Exit(2)
	}
	db, err := applyMigrations(files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: 마이그레이션 적용이 실패했다 — %v\n", err)
		os.Exit(2)
	}
	defer db.Close()
	catalog, err := readCatalog(db, sc.schemaExclude, files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: 엔진 카탈로그를 읽지 못했다 — %v\n", err)
		os.Exit(2)
	}
	if *emitERD {
		if err := printERD(catalog, sc.migrations); err != nil {
			fmt.Fprintf(os.Stderr, "판정 불가: ERD 를 만들지 못했다 — %v\n", err)
			os.Exit(2)
		}
		return
	}
	doc, err := parseERD(filepath.Join(root, erdRel))
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: %s 를 읽지 못했다 — %v\n", erdRel, err)
		os.Exit(2)
	}
	rep := report{
		Checker:    "datamodelcheck",
		Engine:     engineVersion(db),
		Migrations: len(files),
		Tables:     len(catalog),
	}
	for _, t := range catalog {
		rep.Indexes += len(t.indexes)
	}
	inv1 := invariant{ID: "invariant-1", Title: "ERD ↔ 실제 스키마 전단사", Status: "aligned"}
	inv1.Violations = compare(catalog, doc)
	if len(inv1.Violations) > 0 {
		inv1.Status = "violated"
	}
	rep.Invariants = []invariant{
		inv1,
		{ID: "invariant-2", Title: "쿼리 패턴 카탈로그 ↔ 코드 쿼리 지점 전단사", Status: "not_implemented", Reason: "슬라이스 (2)가 카탈로그와 수동 형태를 만든다 — 이 골격은 아직 그 형태를 읽지 않는다"},
		{ID: "invariant-3", Title: "패턴 ↔ 인덱스 지원", Status: "not_implemented", Reason: "슬라이스 (3)이 지원 칸과 미사용 인덱스를 만들고 빈 DB 플랜을 잰다"},
	}
	code := 0
	for _, in := range rep.Invariants {
		switch in.Status {
		case "violated":
			code = 1
		case "not_implemented":
			code = 2
		}
	}
	rep.ExitCode = code
	if *jsonOut {
		b, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(b))
	} else {
		printReport(rep)
	}
	os.Exit(code)
}

// repoRoot walks up from the working directory until the data-model README is
// there — the checker reads the declaration of the repository it judges.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, readmeRel)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s 를 찾지 못했다", readmeRel)
		}
		dir = parent
	}
}

// parseScope reads the data-model-scope block of the README.
func parseScope(text string) (scope, error) {
	var sc scope
	lines := strings.Split(text, "\n")
	in := false
	found := false
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !in {
			if trimmed == "```data-model-scope" {
				in = true
				found = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			break
		}
		if trimmed == "" {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return sc, fmt.Errorf("범위 블록의 줄에 키가 없다 — %q", trimmed)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "migrations":
			sc.migrations = value
		case "checker":
			sc.checker = value
		case "scope":
			sc.scope = strings.Fields(value)
		case "exclude":
			sc.exclude = value
		case "site":
			sc.site = value
		case "sql":
			sc.sql = value
		case "schema-exclude":
			sc.schemaExclude = value
		default:
			return sc, fmt.Errorf("범위 블록에 모르는 키가 있다 — %q", key)
		}
	}
	if !found {
		return sc, fmt.Errorf("README 에 data-model-scope 블록이 없다")
	}
	if sc.migrations == "" || len(sc.scope) == 0 || sc.site == "" || sc.sql == "" {
		return sc, fmt.Errorf("범위 블록에 migrations·scope·site·sql 이 모두 있어야 한다")
	}
	return sc, nil
}

// migrationFiles reads the migration files of the declared directory in name
// order — the order the slot applies them in.
func migrationFiles(root, dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	files := make([]string, 0, len(names))
	for _, n := range names {
		files = append(files, filepath.Join(root, dir, n))
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s 에 .sql 파일이 없다", dir)
	}
	return files, nil
}

// applyMigrations applies every migration to an empty database in order.
func applyMigrations(files []string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	// An in-memory database belongs to its connection — one connection only, so
	// that the catalogue is read from the same database the migrations ran on.
	db.SetMaxOpenConns(1)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			db.Close()
			return nil, err
		}
		if _, err := db.Exec(string(b)); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s — %w", filepath.Base(f), err)
		}
	}
	return db, nil
}

// readCatalog reads the schema the engine actually has.
func readCatalog(db *sql.DB, schemaExclude string, files []string) (map[string]table, error) {
	var skip *regexp.Regexp
	if schemaExclude != "" {
		re, err := regexp.Compile(schemaExclude)
		if err != nil {
			return nil, fmt.Errorf("schema-exclude 가 정규식이 아니다 — %w", err)
		}
		skip = re
	}
	creator := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for _, m := range regexp.MustCompile(`CREATE TABLE IF NOT EXISTS ([A-Za-z0-9_]+)`).FindAllStringSubmatch(string(b), -1) {
			creator[m[1]] = filepath.Base(f)
		}
	}
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name")
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		if skip != nil && skip.MatchString(name) {
			continue
		}
		names = append(names, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[string]table{}
	for _, name := range names {
		t, err := readTable(db, name)
		if err != nil {
			return nil, err
		}
		t.file = creator[name]
		out[name] = t
	}
	return out, nil
}

// readTable reads the columns, the foreign keys and the indexes of one table.
func readTable(db *sql.DB, name string) (table, error) {
	t := table{name: name}
	rows, err := db.Query("PRAGMA table_info(" + name + ")")
	if err != nil {
		return t, err
	}
	for rows.Next() {
		var cid int
		var cname, ctype string
		var notNull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &cname, &ctype, &notNull, &dflt, &pk); err != nil {
			return t, err
		}
		t.columns = append(t.columns, column{
			name:    cname,
			typ:     normalizeType(ctype),
			notNull: notNull != 0,
			pk:      pk > 0,
		})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return t, err
	}
	rows.Close()
	fkRows, err := db.Query("PRAGMA foreign_key_list(" + name + ")")
	if err != nil {
		return t, err
	}
	for fkRows.Next() {
		var id, seq int
		var refTable, from, to string
		var onUpdate, onDelete, match string
		if err := fkRows.Scan(&id, &seq, &refTable, &from, &to, &onUpdate, &onDelete, &match); err != nil {
			return t, err
		}
		for i := range t.columns {
			if t.columns[i].name == from {
				t.columns[i].fk = refTable + "." + to
			}
		}
	}
	if err := fkRows.Err(); err != nil {
		fkRows.Close()
		return t, err
	}
	fkRows.Close()
	idxRows, err := db.Query("PRAGMA index_list(" + name + ")")
	if err != nil {
		return t, err
	}
	type idxEntry struct {
		name   string
		unique bool
	}
	var entries []idxEntry
	for idxRows.Next() {
		var seq int
		var iname string
		var unique, partial int
		var origin string
		if err := idxRows.Scan(&seq, &iname, &unique, &origin, &partial); err != nil {
			idxRows.Close()
			return t, err
		}
		if origin == "pk" {
			continue
		}
		entries = append(entries, idxEntry{name: iname, unique: unique != 0})
	}
	idxRows.Close()
	var idxs []index
	for _, e := range entries {
		cols, err := indexColumns(db, e.name)
		if err != nil {
			return t, err
		}
		label := e.name
		if strings.HasPrefix(e.name, "sqlite_autoindex_") {
			label = "UNIQUE(" + name + "." + strings.Join(cols, ",") + ")"
		}
		cond, err := indexCondition(db, e.name)
		if err != nil {
			return t, err
		}
		idxs = append(idxs, index{label: label, columns: cols, unique: e.unique, condition: cond})
	}
	if err := idxRows.Err(); err != nil {
		return t, err
	}
	sort.Slice(idxs, func(i, j int) bool { return idxs[i].label < idxs[j].label })
	t.indexes = idxs
	return t, nil
}

// indexColumns reads the columns of one index in order.
func indexColumns(db *sql.DB, name string) ([]string, error) {
	rows, err := db.Query("PRAGMA index_info(" + name + ")")
	if err != nil {
		return nil, err
	}
	var cols []string
	for rows.Next() {
		var seqno, cid int
		var cname sql.NullString
		if err := rows.Scan(&seqno, &cid, &cname); err != nil {
			return nil, err
		}
		if cname.Valid {
			cols = append(cols, cname.String)
		}
	}
	err = rows.Err()
	rows.Close()
	return cols, err
}

// indexCondition reads the WHERE clause of a partial index.
func indexCondition(db *sql.DB, name string) (string, error) {
	var ddl sql.NullString
	if err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?", name).Scan(&ddl); err != nil {
		return "", err
	}
	if !ddl.Valid {
		return "", nil
	}
	text := ddl.String
	idx := strings.LastIndex(strings.ToUpper(text), " ON ")
	if idx < 0 {
		return "", nil
	}
	rest := text[idx:]
	close := strings.Index(rest, ")")
	if close < 0 {
		return "", nil
	}
	tail := strings.TrimSpace(rest[close+1:])
	if !strings.HasPrefix(strings.ToUpper(tail), "WHERE ") {
		return "", nil
	}
	return strings.TrimSpace(tail[len("WHERE "):]), nil
}

// normalizeType is the type string the engine reports, normalized: upper case,
// one space between words.
func normalizeType(t string) string {
	return strings.Join(strings.Fields(strings.ToUpper(t)), " ")
}

// engineVersion reports the engine and its version.
func engineVersion(db *sql.DB) string {
	var v string
	if err := db.QueryRow("SELECT sqlite_version()").Scan(&v); err != nil {
		return "SQLite (알 수 없음)"
	}
	return "SQLite " + v + " (modernc.org/sqlite)"
}
