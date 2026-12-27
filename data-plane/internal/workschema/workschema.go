// Package workschema holds the DDL of a new manager work DB.
//
// The statements live in .sql files so that the slot and the data-model
// checker apply the same DDL in the same order — one source, two readers. The
// two review triggers are not here: they stay in the agent package because the
// cleanup tool runs them on its own and they are not invariant-1 elements.
package workschema

import (
	"embed"
	"sort"
	"strings"
)

//go:embed *.sql
var files embed.FS

// Live is the DDL of a new DB: every .sql file of this package, in name order.
var Live = live()

// ReclaimClaimDDL is the reclaim claim table on its own. The upgrade path
// executes it apart from the rest of the DDL, so it keeps a file of its own and
// both paths read that file.
var ReclaimClaimDDL = file("0003_reclaim_claim.sql")

// ReviewSubjectTables is the review subject and its settlement without the
// open-decision index — the shape a slot that has not been upgraded yet carries.
var ReviewSubjectTables = file("0006_review_subject.sql")

func live() string {
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		b.WriteString(file(n))
	}
	return b.String()
}

func file(name string) string {
	b, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(b)
}
