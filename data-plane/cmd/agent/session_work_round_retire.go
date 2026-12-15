// Taking the retired roster table out of one slot: copy, verify, then drop.
//
// Only sp_work_round_item and the indexes that table alone carried are ever
// deleted. The header sp_work_round keeps its schema, its rows and their
// values, and every other table and index is untouched — this image stopped
// reading the header too, but not reading something and deleting it are not the
// same decision (session_work_round.go, workRoundUntouchedTables).
//
// The copy is made with VACUUM INTO rather than a file copy. The slot runs with
// journal_mode=DELETE because it lives on NFS in production
// (manager_work_db_mcp.go), so there is no WAL to checkpoint and no shared
// memory file to agree with; VACUUM INTO takes a read transaction and writes a
// whole, self-consistent database, which is correct under either journal mode
// and does not stop a concurrent writer.
//
// Nothing here runs when a database is opened or when a pod starts. The only
// way in is the maintenance route an operator reaches by hand
// (session_work_round_maintenance.go), and the drop additionally refuses
// without a verified copy of that same slot.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// workRoundCoreTables are the tables whose survival the copy is checked for.
// They are the agreed records and the bookkeeping a restore would have to bring
// back with them — if a copy is missing one of these it is not a copy of this
// slot, whatever its integrity check says. The header is in the list because it
// is preserved, so a copy that lost it is a copy that cannot restore the slot.
var workRoundCoreTables = []string{
	"sp_work_meta", "sp_work_tasks", "sp_work_turns", "sp_work_turn_admin",
	"sp_work_turn_claim", "sp_work_round_effect", "sp_work_round_permit",
	workRoundPreservedHeader,
}

// workRoundOptionalTables are counted and compared between the slot and its
// copy whenever the slot has them, but their absence is not a fault. The
// retired bookkeeping is one: it is no longer part of the live schema, so a
// converted slot — and every slot created after the retirement — simply does
// not have it, and requiring it here would make those slots unbackupable.
var workRoundOptionalTables = []string{"sp_work_task_book"}

// workRoundBackupReport is what a verified copy leaves behind: where it is,
// when it was taken, what the copy's own integrity check said, the row counts
// that were compared between the live slot and the copy, and the copy's size.
// It carries no row contents — a report is evidence that the copy is whole, not
// a second place the work is written down.
type workRoundBackupReport struct {
	Path      string           `json:"path"`
	Source    string           `json:"source"`
	TakenAt   string           `json:"taken_at"`
	Integrity string           `json:"integrity_check"`
	Rows      map[string]int64 `json:"rows"`
	Bytes     int64            `json:"bytes"`
	// SchemaVersion is the slot's schema version at the time of the copy. The
	// drop refuses if the live slot has moved to a version this image does not
	// serve, because that means another image is in charge of it now.
	SchemaVersion int64 `json:"schema_version"`
}

var (
	errRoundBackupUnverified  = errors.New("round roster retirement needs a verified backup of this slot first")
	errRoundDropEvidenceMoved = errors.New("the evidence the drop was authorized on no longer matches the slot")
)

// verified reports whether this report may authorize a drop of that source: the
// copy passed its own integrity check, it is a copy of that very slot, and the
// tables the drop has to be safe about were compared. A report of a different
// path, or one whose counts were never compared, authorizes nothing.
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
	if _, ok := r.Rows[workRoundDroppedTable]; !ok {
		return fmt.Errorf("%w: the copy was not checked for %s, which is the table the drop removes",
			errRoundBackupUnverified, workRoundDroppedTable)
	}
	return nil
}

// workRoundBackup writes a consistent copy of one slot to dest and verifies it
// before returning a report. dest must not exist: overwriting a copy is how an
// operator ends up with one file that is neither the old nor the new slot, and
// is also how a retry would destroy the evidence the previous attempt left.
//
// The verification opens the copy as its own database, asks it for its own
// integrity check, and compares the row counts of every core table and of the
// roster between the live slot and the copy. Counts are compared rather than
// contents so that nothing from the records passes through this report.
func workRoundBackup(ctx context.Context, db *sql.DB, source, dest string, now time.Time) (workRoundBackupReport, error) {
	report, err := workSlotCopy(ctx, db, source, dest, now)
	if err != nil {
		return report, err
	}
	// The roster's own condition, unchanged: this is what a roster drop is
	// allowed to be authorized by, and no other target's rules reach it.
	if err := report.verified(source); err != nil {
		return report, err
	}
	return report, nil
}

// workSlotCopy is the part two targets genuinely share: one consistent online
// copy, opened again as its own database, its own integrity check, and a row
// count of every table either target cares about compared on both sides.
//
// It deliberately states no verdict. What counts as a *verified* copy belongs
// to the target being retired, because the tables a drop must be authorized
// against are the target's own — sharing that decision would let a change to
// one target move the other's evidence.
func workSlotCopy(ctx context.Context, db *sql.DB, source, dest string, now time.Time) (workRoundBackupReport, error) {
	report := workRoundBackupReport{Path: dest, Source: source, TakenAt: now.UTC().Format(time.RFC3339Nano), Rows: map[string]int64{}}
	if strings.TrimSpace(dest) == "" {
		return report, errors.New("backup destination required")
	}
	if _, err := os.Stat(dest); err == nil {
		return report, fmt.Errorf("a copy already exists at %s; retry into a new run rather than overwriting it", dest)
	} else if !os.IsNotExist(err) {
		return report, fmt.Errorf("check destination %s: %w", dest, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT version FROM sp_work_meta").Scan(&report.SchemaVersion); err != nil {
		return report, fmt.Errorf("read schema version: %w", err)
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
	// Every core table and the roster are counted on both sides. A table the
	// live slot does not have is skipped on both, which is how a slot that
	// never carried the settlement era passes the same check.
	counted := append(append([]string{}, workRoundCoreTables...), workRoundDroppedTable)
	for _, table := range append(counted, workRoundOptionalTables...) {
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
	return report, nil
}

// workRoundDropRetired takes the roster table and its own indexes out of one
// slot. It runs only against a report that verified a copy of that same slot,
// and it re-checks the evidence against the slot as it is *now* immediately
// before deleting anything, inside the same transaction as the delete.
//
// What is re-checked, and why each one:
//
//   - the report is still a verified report of this slot, and its copy is still
//     on disk and not empty — a copy that was moved or truncated is not
//     evidence any more;
//   - the slot's schema version is still the one the copy was taken at, so an
//     image that took the slot over since then stops this;
//   - the roster holds exactly the rows the copy holds. This image never writes
//     it, so a different count means some other writer did — an older image
//     re-entering the slot — and the rows it added are not in the copy. That is
//     the one condition that must stop the drop rather than widen it;
//   - the header is still there, and is still there afterwards.
//
// Core tables are deliberately *not* required to match: the slot keeps serving
// work while a copy is being verified, so tasks and turns move on. Requiring
// them to be unchanged would make the drop impossible rather than safe.
func workRoundDropRetired(ctx context.Context, db *sql.DB, source string, verified workRoundBackupReport) error {
	if err := verified.verified(source); err != nil {
		return err
	}
	info, err := os.Stat(verified.Path)
	if err != nil {
		return fmt.Errorf("%w: the copy at %s is not readable: %v", errRoundDropEvidenceMoved, verified.Path, err)
	}
	if verified.Bytes > 0 && info.Size() == 0 {
		return fmt.Errorf("%w: the copy at %s is empty", errRoundDropEvidenceMoved, verified.Path)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int64
	if err := tx.QueryRowContext(ctx, "SELECT version FROM sp_work_meta").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if verified.SchemaVersion != 0 && version != verified.SchemaVersion {
		return fmt.Errorf("%w: the slot is at schema version %d, the copy was taken at %d",
			errRoundDropEvidenceMoved, version, verified.SchemaVersion)
	}
	rosterNow, present, err := workTxRowCount(ctx, tx, workRoundDroppedTable)
	if err != nil {
		return err
	}
	if !present {
		// Already gone. Saying so is better than reporting success on work that
		// was not done, and a retry of an interrupted run lands here.
		return nil
	}
	if rosterNow != verified.Rows[workRoundDroppedTable] {
		return fmt.Errorf("%w: %s holds %d rows, the copy holds %d — something wrote to it after the copy, so stop and take a new copy",
			errRoundDropEvidenceMoved, workRoundDroppedTable, rosterNow, verified.Rows[workRoundDroppedTable])
	}
	headerBefore, headerPresent, err := workTxRowCount(ctx, tx, workRoundPreservedHeader)
	if err != nil {
		return err
	}

	indexes, err := workRoundDroppedIndexNames(ctx, tx)
	if err != nil {
		return err
	}
	for _, name := range indexes {
		if _, err := tx.ExecContext(ctx, "DROP INDEX IF EXISTS "+sqliteIdent(name)); err != nil {
			return fmt.Errorf("drop index %s: %w", name, err)
		}
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE IF EXISTS "+sqliteIdent(workRoundDroppedTable)); err != nil {
		return fmt.Errorf("drop table %s: %w", workRoundDroppedTable, err)
	}
	// The header is asserted rather than assumed: a drop that took it would be
	// a silent loss, and this is the cheapest place to find out.
	after, stillThere, err := workTxRowCount(ctx, tx, workRoundPreservedHeader)
	if err != nil {
		return err
	}
	if headerPresent && (!stillThere || after != headerBefore) {
		return fmt.Errorf("the drop would have taken %s (%d rows before, %d after); nothing was changed",
			workRoundPreservedHeader, headerBefore, after)
	}
	return tx.Commit()
}

// workRoundDroppedIndexNames is every index this database has that hangs off
// the roster, plus the names from the settlement era when they really are the
// roster's in this database. An index of any other table is never returned,
// which is what keeps the drop from reaching past its one table. Automatic
// indexes are left to the DROP TABLE.
func workRoundDroppedIndexNames(ctx context.Context, tx *sql.Tx) ([]string, error) {
	found := map[string]bool{}
	rows, err := tx.QueryContext(ctx,
		"SELECT name FROM sqlite_master WHERE type='index' AND tbl_name=? AND sql IS NOT NULL", workRoundDroppedTable)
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
	for _, name := range workRoundDroppedIndexes {
		var owner string
		err := tx.QueryRowContext(ctx, "SELECT tbl_name FROM sqlite_master WHERE type='index' AND name=?", name).Scan(&owner)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if owner == workRoundDroppedTable {
			found[name] = true
		}
	}
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	sort.Strings(out)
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

// workTxRowCount is workTableRowCount inside the transaction that will do the
// deleting, so what it reads cannot change between the check and the drop.
func workTxRowCount(ctx context.Context, tx *sql.Tx, table string) (int64, bool, error) {
	var present int
	if err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&present); err != nil {
		return 0, false, err
	}
	if present == 0 {
		return 0, false, nil
	}
	var rows int64
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM "+sqliteIdent(table)).Scan(&rows); err != nil {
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
