// Retiring the round's roster tables from a slot that still carries them.
//
// Nothing in this file has a caller in this image, and that is deliberate. The
// runtime release stops touching sp_work_round_item and sp_work_round (see
// session_work_round.go); taking them out of a slot is a separate step that a
// person runs once, after a verified consistent copy of that slot exists. An
// image that dropped them while opening a database would delete a person's rows
// on first contact, with no copy to be wrong against, so the step is written
// here and wired to nothing: migrateWork never reaches it.
//
// The copy is made with VACUUM INTO rather than a file copy. The slot runs with
// journal_mode=DELETE because it lives on NFS in production (manager_work_db_mcp.go),
// so there is no WAL to checkpoint and no shared-memory file to agree with;
// VACUUM INTO takes a read transaction and writes a whole, self-consistent
// database, which is the one primitive that is correct under either journal
// mode and does not stop a concurrent writer.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// workRoundCoreTables are the tables whose survival the copy is checked for.
// They are the agreed records and the bookkeeping a restore would have to bring
// back with them — if a copy is missing one of these it is not a copy of this
// slot, whatever its integrity check says.
var workRoundCoreTables = []string{
	"sp_work_meta", "sp_work_tasks", "sp_work_turns", "sp_work_turn_admin",
	"sp_work_turn_claim", "sp_work_task_book", "sp_work_round_effect", "sp_work_round_permit",
}

// workRoundBackupReport is what a verified copy leaves behind: where it is,
// when it was taken, what the copy's own integrity check said, and the row
// counts that were compared between the live slot and the copy. It carries no
// row contents — a report is evidence that the copy is whole, not a second
// place the work is written down.
type workRoundBackupReport struct {
	Path      string           `json:"path"`
	Source    string           `json:"source"`
	TakenAt   string           `json:"taken_at"`
	Integrity string           `json:"integrity_check"`
	Rows      map[string]int64 `json:"rows"`
	Bytes     int64            `json:"bytes"`
}

var errRoundBackupUnverified = errors.New("round retirement needs a verified backup of this slot first")

// workRoundBackupVerified reports whether this report may authorize a drop: the
// copy passed its own integrity check, it is a copy of this very slot, and the
// retired tables it is being taken for are in it with the counts the live slot
// had. A report of a different path, or one whose counts were never compared,
// authorizes nothing.
func (r workRoundBackupReport) verified(source string) error {
	switch {
	case r.Path == "" || r.Source != source:
		return fmt.Errorf("%w: the report names %q, not this slot", errRoundBackupUnverified, r.Source)
	case r.Integrity != "ok":
		return fmt.Errorf("%w: the copy's integrity check said %q", errRoundBackupUnverified, r.Integrity)
	case r.TakenAt == "":
		return fmt.Errorf("%w: the report has no time on it", errRoundBackupUnverified)
	}
	for _, table := range workRoundCoreTables {
		if _, ok := r.Rows[table]; !ok {
			return fmt.Errorf("%w: the copy was not checked for %s", errRoundBackupUnverified, table)
		}
	}
	return nil
}

// workRoundBackup writes a consistent copy of one slot to dest and verifies it
// before returning a report. dest must not exist: overwriting a copy is how an
// operator ends up with one file that is neither the old nor the new slot.
//
// The verification opens the copy as its own database, asks it for its own
// integrity check, and compares the row counts of every core table and of the
// retired tables between the live slot and the copy. Counts are compared rather
// than contents so that nothing from the records passes through this report.
func workRoundBackup(ctx context.Context, db *sql.DB, source, dest string, now time.Time) (workRoundBackupReport, error) {
	report := workRoundBackupReport{Path: dest, Source: source, TakenAt: now.UTC().Format(time.RFC3339Nano), Rows: map[string]int64{}}
	if strings.TrimSpace(dest) == "" {
		return report, errors.New("backup destination required")
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO "+sqliteQuote(dest)); err != nil {
		return report, fmt.Errorf("copy slot to %s: %w", dest, err)
	}
	copied, err := openWorkDBReadOnly(dest)
	if err != nil {
		return report, err
	}
	defer copied.Close()
	if err = copied.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&report.Integrity); err != nil {
		return report, fmt.Errorf("integrity check %s: %w", dest, err)
	}
	// Every core table and every retired table is counted on both sides. A
	// table the live slot does not have is skipped on both, which is how a slot
	// that never carried the settlement era passes the same check.
	for _, table := range append(append([]string{}, workRoundCoreTables...), workRoundRetiredTables...) {
		live, present, err := workTableRowCount(ctx, db, table)
		if err != nil {
			return report, err
		}
		if !present {
			continue
		}
		mirror, mirrored, err := workTableRowCount(ctx, copied, table)
		if err != nil {
			return report, err
		}
		if !mirrored || mirror != live {
			return report, fmt.Errorf("copy %s holds %d rows of %s, the slot holds %d", dest, mirror, table, live)
		}
		report.Rows[table] = live
	}
	if err = copied.QueryRowContext(ctx, "SELECT page_count*page_size FROM pragma_page_count(),pragma_page_size()").Scan(&report.Bytes); err != nil {
		return report, err
	}
	if err = report.verified(source); err != nil {
		return report, err
	}
	return report, nil
}

// workRoundDropRetired takes the round's roster tables and their own indexes
// out of one slot. It runs only against a report that verified a copy of that
// same slot, so a slot nobody has copied keeps its rows, and a report from
// another slot cannot be pointed at this one.
//
// Only indexes that belong to the retired tables are dropped, and they are
// dropped by looking up what this database actually has rather than by name
// alone — an index name this image does not know but which hangs off a retired
// table would otherwise be left behind pointing at a table that is gone.
func workRoundDropRetired(ctx context.Context, db *sql.DB, source string, verified workRoundBackupReport) error {
	if err := verified.verified(source); err != nil {
		return err
	}
	indexes, err := workRoundRetiredIndexNames(ctx, db)
	if err != nil {
		return err
	}
	for _, name := range indexes {
		if _, err := db.ExecContext(ctx, "DROP INDEX IF EXISTS "+sqliteIdent(name)); err != nil {
			return fmt.Errorf("drop index %s: %w", name, err)
		}
	}
	for _, table := range workRoundRetiredTables {
		if _, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS "+sqliteIdent(table)); err != nil {
			return fmt.Errorf("drop table %s: %w", table, err)
		}
	}
	return nil
}

// workRoundRetiredIndexNames is every index this database has that hangs off a
// retired table, plus the names from the settlement era in case one survives
// without sqlite_master agreeing. Automatic indexes are left to the DROP TABLE.
func workRoundRetiredIndexNames(ctx context.Context, db *sql.DB) ([]string, error) {
	found := map[string]bool{}
	for _, table := range workRoundRetiredTables {
		rows, err := db.QueryContext(ctx,
			"SELECT name FROM sqlite_master WHERE type='index' AND tbl_name=? AND sql IS NOT NULL", table)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return nil, err
			}
			found[name] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
	}
	for _, name := range workRoundRetiredIndexes {
		found[name] = true
	}
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	sortStrings(out)
	return out, nil
}

// workTableRowCount answers how many rows a table holds, and whether the
// database has it at all. A missing table is not an error here: the same check
// runs against slots of different ages.
func workTableRowCount(ctx context.Context, db *sql.DB, table string) (int64, bool, error) {
	var present int
	if err := db.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&present); err != nil {
		return 0, false, err
	}
	if present == 0 {
		return 0, false, nil
	}
	var rows int64
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+sqliteIdent(table)).Scan(&rows); err != nil {
		return 0, false, fmt.Errorf("count %s: %w", table, err)
	}
	return rows, true, nil
}

// openWorkDBReadOnly opens a copy for checking without letting the check write
// to it: a verification that modified the thing it verified would be verifying
// something else.
func openWorkDBReadOnly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open copy %s: %w", path, err)
	}
	return db, nil
}

// sqliteIdent quotes an identifier this file controls. Every name passed here
// is a constant from the retirement lists or a name read out of sqlite_master,
// never a caller's string, and the quoting is here so that stays true if that
// ever changes.
func sqliteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// sqliteQuote quotes a path as a string literal, for the one statement that
// takes a filename rather than an identifier (VACUUM INTO).
func sqliteQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
