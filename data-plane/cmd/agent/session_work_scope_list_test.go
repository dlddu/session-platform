package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"
)

// scopeListSlot is a slot whose approval records state their allowances as
// lists, which is the shape this file is about. Nothing here is a real record:
// the ids, the words and the counts are invented for the fixture.
func scopeListSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	for id, details := range map[string]string{
		// A top-level scope list beside a limit list. The limit list carries,
		// which is what makes the slot look accounted for.
		"q-one": `{"approval":{"scope":["gate-alpha","gate-beta","gate-alpha"],` +
			`"restrictions":["one repo"],"target":"repo-x","source":"answer-1"}}`,
		// A top-level scope list and nothing else stated.
		"q-two": `{"approval":{"scope":["gate-gamma","gate-delta"],"target":"repo-y"}}`,
		// Allowances stated under the name `limits`, as a list and as one.
		"q-three": `{"approval":{"scope":"act-one","limits":["bound-a","bound-b"]}}`,
		"q-four":  `{"approval":{"scope":"act-two","limits":"bound-c"}}`,
		// A scope list nested under the thing it qualifies, and a nested single.
		"q-five": `{"approval":{"act-three":{"scope":["gate-eps","gate-zeta"]}}}`,
		"q-six":  `{"approval":{"act-four":{"scope":"gate-eta"}}}`,
	} {
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, id, map[string]any{})
		workExec(t, s, "UPDATE sp_work_task_book SET details=? WHERE task_id=?", details, id)
	}
}

// Every allowance a record states as a list survives the conversion, in order,
// with its duplicates, told apart from a limit and attached to the path it was
// written at.
//
// The loss this pins is silent: a record whose scope is a *list* had that list
// dropped, and because some other key on the same row carried, the task counted
// as accounted for and the official preflight answered ready — so the slot
// converted and the allowance was simply gone.
func TestAScopeStatedAsAListSurvivesTheConversion(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	scopeListSlot(t, s)
	carryOneSlot(t, s)

	read := func(id string) []workTaskRestriction {
		t.Helper()
		var rows []workTaskRestriction
		workInTx(t, s, func(tx *sql.Tx) error {
			var err error
			rows, err = readTaskRestrictions(ctx, tx, id)
			return err
		})
		return rows
	}
	at := func(id, path string) (workTaskRestriction, bool) {
		for _, one := range read(id) {
			if one.SourcePath == path {
				return one, true
			}
		}
		return workTaskRestriction{}, false
	}

	// (1) The list is there, in order, duplicates kept, and it is not a limit.
	one, found := at("q-one", "approval.scope")
	if !found {
		t.Fatalf("q-one lost its scope list entirely: %+v", read("q-one"))
	}
	if one.Restrictions != `["gate-alpha","gate-beta","gate-alpha"]` {
		t.Fatalf("q-one scope list = %q, want order and the repeat kept", one.Restrictions)
	}
	if one.StatementKind != workStatementScope {
		t.Fatalf("q-one scope list reads as %q, not as an allowance", one.StatementKind)
	}
	if one.ExplicitDenial {
		t.Fatalf("q-one scope list reads as a refusal: %+v", one)
	}
	// Its own limit is still a limit, and the two are separate rows.
	limit, found := at("q-one", "approval.restrictions")
	if !found || limit.StatementKind != workStatementLimit || limit.Restrictions != `["one repo"]` {
		t.Fatalf("q-one's limit was folded into its allowance: %+v", read("q-one"))
	}

	// (2) A scope list on its own carries too — it is the only thing the record
	// states, so losing it loses the row.
	two, found := at("q-two", "approval.scope")
	if !found || two.Restrictions != `["gate-gamma","gate-delta"]` || two.Target != "repo-y" {
		t.Fatalf("q-two lost its only statement: %+v", read("q-two"))
	}

	// (3) Allowances written under `limits`, as a list and as one.
	three, found := at("q-three", "approval.limits")
	if !found || three.Restrictions != `["bound-a","bound-b"]` || three.Action != "act-one" {
		t.Fatalf("q-three lost its limits list: %+v", read("q-three"))
	}
	four, found := at("q-four", "approval.limits")
	if !found || four.Restrictions != `["bound-c"]` {
		t.Fatalf("q-four lost its single limit: %+v", read("q-four"))
	}

	// (4) A nested scope keeps what it was written under, list or single.
	five, found := at("q-five", "approval.act-three.scope")
	if !found || five.Restrictions != `["gate-eps","gate-zeta"]` || five.AppliesTo != "act-three" {
		t.Fatalf("q-five lost its nested scope list: %+v", read("q-five"))
	}
	six, found := at("q-six", "approval.act-four.scope")
	if !found || six.Restrictions != `["gate-eta"]` || six.AppliesTo != "act-four" {
		t.Fatalf("q-six lost its nested scope: %+v", read("q-six"))
	}

	// Nothing anywhere was turned into a blanket allowance or refusal.
	for _, id := range []string{"q-one", "q-two", "q-three", "q-four", "q-five", "q-six"} {
		for _, row := range read(id) {
			if row.StatementKind == workStatementScope && row.ExplicitDenial {
				t.Fatalf("%s turned an allowance into a refusal: %+v", id, row)
			}
			if row.Restrictions == "[]" && !row.ExplicitDenial {
				t.Fatalf("%s carried an empty statement that states nothing: %+v", id, row)
			}
		}
	}
}

// The whole measured shape at once: 62 records whose allowance is a top-level
// list, 343 stated items between them, 5 records stating bounds under `limits`,
// and nested allowances as 35 lists and 137 single words. Every number here is
// a count from the report this fixture stands in for; every value is invented.
//
// What it checks is that nothing is stringified, nothing is joined, and no row
// becomes a blanket allowance or a blanket refusal.
func TestTheMeasuredListShapesAllSurvive(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const topRows, topItems = 62, 343
	const limitRows = 5
	const nestedLists, nestedSingles = 35, 137

	// 62 top-level allowance lists sharing 343 items, with the remainder put on
	// the last row so the total is exact.
	per := topItems / topRows
	for i := 0; i < topRows; i++ {
		count := per
		if i == topRows-1 {
			count = topItems - per*(topRows-1)
		}
		items := make([]any, count)
		for j := range items {
			items[j] = fmt.Sprintf("gate-%02d-%02d", i, j)
		}
		id := fmt.Sprintf("top-%02d", i)
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
			"scope": items, "target": fmt.Sprintf("repo-%02d", i), "source": "answer-" + id,
		}})
	}
	// 5 records stating bounds under `limits`: three as lists, two as one word.
	for i := 0; i < limitRows; i++ {
		id := fmt.Sprintf("lim-%02d", i)
		var stated any = fmt.Sprintf("bound-%02d", i)
		if i < 3 {
			stated = []any{fmt.Sprintf("bound-%02d-a", i), fmt.Sprintf("bound-%02d-b", i)}
		}
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
			"scope": "act-" + id, "limits": stated,
		}})
	}
	// Nested allowances: 35 as lists, 137 as single words, spread over records.
	for i := 0; i < nestedLists+nestedSingles; i++ {
		id := fmt.Sprintf("nest-%03d", i)
		var stated any = fmt.Sprintf("gate-n-%03d", i)
		if i < nestedLists {
			stated = []any{fmt.Sprintf("gate-n-%03d-a", i), fmt.Sprintf("gate-n-%03d-b", i)}
		}
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
			fmt.Sprintf("act-%03d", i): map[string]any{"scope": stated},
		}})
	}
	carryOneSlot(t, s)

	// Every stated item is accounted for, as an item, nowhere joined.
	items, scopeRows, limitStated := 0, 0, 0
	workInTx(t, s, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx,
			"SELECT statement_kind,restrictions,explicit_denial FROM sp_work_task_restriction")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var kind, stated string
			var denial bool
			if err := rows.Scan(&kind, &stated, &denial); err != nil {
				return err
			}
			var decoded []string
			if err := json.Unmarshal([]byte(stated), &decoded); err != nil {
				t.Fatalf("a statement was not kept as a list: %q", stated)
			}
			if denial {
				t.Fatalf("a stated allowance or bound became a refusal: %q", stated)
			}
			switch kind {
			case workStatementScope:
				scopeRows++
				items += len(decoded)
			case workStatementLimit:
				limitStated++
			default:
				t.Fatalf("a row carries no statement kind: %q %q", kind, stated)
			}
		}
		return rows.Err()
	})
	// The top-level lists account for exactly their items, and the nested ones
	// for theirs: 343 plus two per nested list plus one per nested single.
	wantItems := topItems + nestedLists*2 + nestedSingles
	if items != wantItems {
		t.Fatalf("stated allowance items = %d, want %d", items, wantItems)
	}
	if scopeRows != topRows+nestedLists+nestedSingles {
		t.Fatalf("allowance rows = %d, want %d", scopeRows, topRows+nestedLists+nestedSingles)
	}
	if limitStated != limitRows {
		t.Fatalf("bound rows = %d, want %d", limitStated, limitRows)
	}
}
