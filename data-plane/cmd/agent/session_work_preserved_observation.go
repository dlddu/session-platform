// What a preservation record observed at the time, kept as observations.
//
// Refusing every key this image had no column for was the starting point, not
// the answer: it left all 32 records unconvertible. The facts those keys carry
// are real and they group into four things a reader actually asks about —
//
//	remote    what was confirmed to exist away from this machine, and where
//	local     the working tree, and what was uncommitted or unpushed
//	artifact  a path, a ref, a digest, a copy or an archive that was kept
//	closing   what was observed as the work ended: cleanup, counts, final marks
//
// A row is one observed field of one record, filed under the category of what
// it is about, with the name it was written under, the value as it was stated,
// and where in the record it sat. The category is a closed set and the value is
// typed, so this is not a key-value memo ledger: a reader asks "what was
// observed about the remote on this task" and gets an answer, rather than being
// handed a blob to parse.
//
// The three states a boolean field can be in are kept apart, because they are
// three different sentences: `false` says it was checked and was not so, `0`
// says a count was taken and was none, and an absent field says nobody wrote
// anything. Collapsing them is how "we confirmed nothing is unpushed" becomes
// indistinguishable from "nobody looked".
//
// Nothing here is a permission. An observation of the time does not lift a
// prohibition and does not become a present authority — it records that
// somebody once saw something, which is what a person needs in order to decide
// anything now.
//
// Credential and token fields are normalised to the *observation* only: that a
// cleanup, a deletion or a revocation was recorded. No credential string, token
// or secret value is ever read into a row, a refusal, a log or a test fixture.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
)

const workPreservedObservationDDL = `
CREATE TABLE IF NOT EXISTS sp_work_preserved_observation (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	category TEXT NOT NULL,
	field TEXT NOT NULL,
	source_path TEXT NOT NULL,
	value_kind TEXT NOT NULL,
	text_value TEXT,
	bool_value INTEGER,
	int_value INTEGER,
	derived_from TEXT NOT NULL DEFAULT '',
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);
`

// The categories. A closed set: a field this image cannot place in one of them
// is still refused, with its name, rather than being filed as "other".
const (
	workObservationRemote   = "remote"
	workObservationLocal    = "local"
	workObservationArtifact = "artifact"
	workObservationClosing  = "closing"
)

// How a value was stated. Absent fields produce no row at all, which is the
// fourth state and the reason these three are named.
const (
	workObservationText = "text"
	workObservationBool = "bool"
	workObservationInt  = "int"
	workObservationList = "list"
)

// workObservationCategories places each observed field name under what it is
// about. The names are the ones the records actually use, spelling and all.
var workObservationCategories = map[string]string{
	// Away from this machine: what was confirmed, and where it can be seen.
	"remote": workObservationRemote, "remote_confirmed": workObservationRemote,
	"remote_preserved": workObservationRemote, "remote_recheck": workObservationRemote,
	"remote_ref": workObservationRemote, "remote_head": workObservationRemote,
	"remote_original_commits": workObservationRemote, "links": workObservationRemote,
	"pr_urls": workObservationRemote, "main_sha": workObservationRemote,
	"main_tip": workObservationRemote, "merge_head": workObservationRemote,
	"merge_sha": workObservationRemote, "merge_handoff": workObservationRemote,
	"shared_relation": workObservationRemote, "latest": workObservationRemote,
	"app_head": workObservationRemote, "platform_head": workObservationRemote,
	"head": workObservationRemote, "heads": workObservationRemote,
	"branch": workObservationRemote, "sha": workObservationRemote,
	"commit": workObservationRemote, "verified": workObservationRemote,
	"verified_at": workObservationRemote, "snapshot": workObservationRemote,
	"snapshot_observed_at": workObservationRemote, "scope": workObservationRemote,

	// This machine: the tree, and what had not left it.
	"working_tree": workObservationLocal, "working_tree_clean": workObservationLocal,
	"dirty": workObservationLocal, "uncommitted": workObservationLocal,
	"uncommitted_files": workObservationLocal, "unstaged": workObservationLocal,
	"untracked": workObservationLocal, "unpushed": workObservationLocal,
	"unpushed_commit": workObservationLocal, "unpushed_commits": workObservationLocal,
	"unpushed_branch": workObservationLocal, "local_branch": workObservationLocal,
	"local_changes": workObservationLocal, "local_commit": workObservationLocal,
	"local_head": workObservationLocal, "local_only": workObservationLocal,
	"local_only_results": workObservationLocal, "local_source_changes": workObservationLocal,
	"local_uncommitted_files": workObservationLocal, "historical_local": workObservationLocal,
	"historical": workObservationLocal, "current": workObservationLocal,
	"worktrees": workObservationLocal, "workspace_copy": workObservationLocal,
	"conflicts_resolved": workObservationLocal, "inflight": workObservationLocal,

	// Things kept: a path, a ref, a digest, a copy.
	"path": workObservationArtifact, "patch_path": workObservationArtifact,
	"patch_sha256": workObservationArtifact, "report_hash": workObservationArtifact,
	"backup_ref": workObservationArtifact, "cleanup_ref": workObservationArtifact,
	"artifacts": workObservationArtifact, "raw_bytes": workObservationArtifact,
	"raw_files": workObservationArtifact, "sources": workObservationArtifact,
	"source_turns": workObservationArtifact, "required_extra_files": workObservationArtifact,
	"session_storage": workObservationArtifact, "toolchain": workObservationArtifact,
	"nextOffset": workObservationArtifact, "seq": workObservationArtifact,
	"turn_id": workObservationArtifact, "final_turn": workObservationArtifact,

	// The end of the work: cleanup, counts, final marks.
	"cleanup": workObservationClosing, "session_cleanup": workObservationClosing,
	"branch_deleted": workObservationClosing, "processes": workObservationClosing,
	"background_pollers": workObservationClosing, "background_processes": workObservationClosing,
	"running_builds_or_pollers": workObservationClosing, "pending_prompt": workObservationClosing,
	"temporary_r_stub_present": workObservationClosing, "final_and_end": workObservationClosing,
	"final_cursor": workObservationClosing, "final_seq": workObservationClosing,
	"session": workObservationClosing,
}

// workObservationCredentialFields are the fields whose subject is a credential.
// Only the fact that a cleanup, deletion or revocation was observed is carried;
// the stated value is never read, so no credential string can reach a row, a
// refusal or a log.
var workObservationCredentialFields = map[string]bool{
	"credentials": true, "credential_file_removed": true, "credential_files_removed": true,
	"credential_cleanup": true, "temporary_credentials": true, "token": true,
	"tokens": true, "token_file_deleted": true, "token_revocation": true,
	"token_revoke": true, "token_revoked": true,
}

// workObservationRecorded is the one thing a credential field contributes: that
// the record noted it was dealt with. It replaces the stated value entirely.
const workObservationRecorded = "recorded"

// workPreservedObservation is one observed field as a reader gets it.
type workPreservedObservation struct {
	Task       string `json:"task_id"`
	Seq        int64  `json:"seq"`
	Category   string `json:"category"`
	Field      string `json:"field"`
	SourcePath string `json:"source_path"`
	ValueKind  string `json:"value_kind"`
	Text       string `json:"text,omitempty"`
	Bool       *bool  `json:"bool,omitempty"`
	Int        *int64 `json:"int,omitempty"`
	RecordedAt string `json:"recorded_at"`
}

// readPreservedObservations answers what one task's record observed.
func readPreservedObservations(ctx context.Context, tx *sql.Tx, taskID string) ([]workPreservedObservation, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,category,field,source_path,value_kind,
		        coalesce(text_value,''),bool_value,int_value,recorded_at
		   FROM sp_work_preserved_observation WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workPreservedObservation
	for rows.Next() {
		var one workPreservedObservation
		var flag, number sql.NullInt64
		if err := rows.Scan(&one.Task, &one.Seq, &one.Category, &one.Field, &one.SourcePath,
			&one.ValueKind, &one.Text, &flag, &number, &one.RecordedAt); err != nil {
			return nil, err
		}
		if flag.Valid {
			stated := flag.Int64 != 0
			one.Bool = &stated
		}
		if number.Valid {
			stated := number.Int64
			one.Int = &stated
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

// statedObservationsOf reads every observed field of one record and names the
// ones this image cannot place. A field it cannot place is neither dropped nor
// filed as "other": it is refused by name, because a category called "other" is
// the memo ledger wearing a hat.
func statedObservationsOf(taskID string, preservation any, skip func(string) bool) ([]workPreservedObservation, []string) {
	record, ok := preservation.(map[string]any)
	if !ok {
		return nil, nil
	}
	names := make([]string, 0, len(record))
	for name := range record {
		names = append(names, name)
	}
	sort.Strings(names)

	var out []workPreservedObservation
	var unplaceable []string
	for _, field := range names {
		if skip(field) {
			continue
		}
		category, placed := workObservationCategories[field]
		credential := workObservationCredentialFields[field]
		if !placed && !credential {
			unplaceable = append(unplaceable, field)
			continue
		}
		one := workPreservedObservation{
			Task: taskID, Field: field, SourcePath: "preservation." + field,
		}
		if credential {
			// The subject is a credential, so only the observation travels.
			one.Category = workObservationClosing
			one.ValueKind = workObservationText
			one.Text = workObservationRecorded
			out = append(out, one)
			continue
		}
		one.Category = category
		switch stated := record[field].(type) {
		case bool:
			one.ValueKind = workObservationBool
			flag := stated
			one.Bool = &flag
		case float64:
			one.ValueKind = workObservationInt
			number := int64(stated)
			one.Int = &number
		case string:
			one.ValueKind = workObservationText
			one.Text = stated
		case []any, map[string]any:
			encoded, err := json.Marshal(stated)
			if err != nil {
				unplaceable = append(unplaceable, field)
				continue
			}
			one.ValueKind = workObservationList
			one.Text = string(encoded)
		default:
			unplaceable = append(unplaceable, field)
			continue
		}
		out = append(out, one)
	}
	return out, unplaceable
}

// workObservationSecretShaped is a last guard: a field whose name says
// credential but which this image has not classified must never have its value
// read. It is refused rather than carried.
func workObservationSecretShaped(field string) bool {
	lowered := strings.ToLower(field)
	for _, mark := range []string{"token", "credential", "secret", "password"} {
		if strings.Contains(lowered, mark) {
			return true
		}
	}
	return false
}
