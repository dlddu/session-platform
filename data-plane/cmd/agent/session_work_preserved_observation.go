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
	"fmt"
	"regexp"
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
	"snapshot_observation": workObservationRemote, "at": workObservationRemote,
	"state": workObservationRemote, "evidence": workObservationRemote,
	"initiated_by_parent":        workObservationRemote,
	"local_tmp_commit_preserved": workObservationLocal,
	"branch_head":                workObservationRemote, "merge_on_main": workObservationRemote,
	"pr": workObservationRemote, "app": workObservationRemote,
	"platform": workObservationRemote, "skills": workObservationRemote,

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

// workPreservationObligations are the fields that state a *present* duty rather
// than an observation of the time. A duty is not a sighting: it binds the
// target it is written against until somebody decides otherwise, so it is
// carried into its own relation and enforced on the acts it forbids.
var workPreservationObligations = map[string]string{
	"do_not_archive_or_delete": "archive_or_delete",
	"do_not_delete":            "delete",
	"preserve":                 "archive_or_delete",
}

const workPreservedObligationDDL = `
CREATE TABLE IF NOT EXISTS sp_work_preserved_obligation (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	forbids TEXT NOT NULL,
	field TEXT NOT NULL,
	target TEXT NOT NULL,
	basis TEXT NOT NULL,
	source_path TEXT NOT NULL,
	derived_from TEXT NOT NULL DEFAULT '',
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);
`

// workPreservedObligation is one duty as a reader gets it. It grants nothing;
// it withholds.
type workPreservedObligation struct {
	Task       string `json:"task_id"`
	Seq        int64  `json:"seq"`
	Forbids    string `json:"forbids"`
	Field      string `json:"field"`
	Target     string `json:"target,omitempty"`
	Basis      string `json:"basis,omitempty"`
	SourcePath string `json:"source_path"`
	RecordedAt string `json:"recorded_at"`
}

// readPreservedObligations answers the duties standing against one task.
func readPreservedObligations(ctx context.Context, tx *sql.Tx, taskID string) ([]workPreservedObligation, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,forbids,field,target,basis,source_path,recorded_at
		   FROM sp_work_preserved_obligation WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workPreservedObligation
	for rows.Next() {
		var one workPreservedObligation
		if err := rows.Scan(&one.Task, &one.Seq, &one.Forbids, &one.Field,
			&one.Target, &one.Basis, &one.SourcePath, &one.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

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
		if _, duty := workPreservationObligations[field]; duty {
			continue // carried as an obligation, not as a sighting
		}
		category, placed := workObservationCategories[field]
		if !placed {
			if !workObservationCredentialFields[field] && !workObservationSecretShaped(field) {
				unplaceable = append(unplaceable, field)
				continue
			}
			category = workObservationClosing
		}
		kept, lost := flattenObservation(taskID, category, field, "preservation."+field, record[field])
		out = append(out, kept...)
		unplaceable = append(unplaceable, lost...)
	}
	return out, unplaceable
}

// flattenObservation turns one stated value into the individual facts it
// contains. A container is never written whole into a text column: an object
// becomes one row per child and an array one row per element, each at its own
// path. Marshalling the container instead was how a credential sibling rode
// along inside somebody else's value.
func flattenObservation(taskID, category, field, path string, stated any) ([]workPreservedObservation, []string) {
	// A credential subject contributes its observation and never its value, at
	// any depth.
	if workObservationCredentialFields[field] || workObservationSecretShaped(field) {
		return []workPreservedObservation{{
			Task: taskID, Category: workObservationClosing, Field: field,
			SourcePath: path, ValueKind: workObservationText,
			Text: cleanupStateOf(stated),
		}}, nil
	}
	one := workPreservedObservation{
		Task: taskID, Category: category, Field: field, SourcePath: path,
	}
	switch value := stated.(type) {
	case nil:
		// Stated as null: written, and deliberately empty. It is not absence
		// and it is not false.
		one.ValueKind = workObservationText
		one.Text = workObservationStatedNull
		return []workPreservedObservation{one}, nil
	case bool:
		one.ValueKind = workObservationBool
		flag := value
		one.Bool = &flag
		return []workPreservedObservation{one}, nil
	case float64:
		one.ValueKind = workObservationInt
		number := int64(value)
		one.Int = &number
		return []workPreservedObservation{one}, nil
	case string:
		one.ValueKind = workObservationText
		one.Text = value
		return []workPreservedObservation{one}, nil
	case []any:
		if len(value) == 0 {
			one.ValueKind = workObservationList
			one.Text = workObservationEmptyList
			return []workPreservedObservation{one}, nil
		}
		var out []workPreservedObservation
		var lost []string
		for i, item := range value {
			kept, missed := flattenObservation(taskID, category, field,
				fmt.Sprintf("%s[%d]", path, i), item)
			out = append(out, kept...)
			lost = append(lost, missed...)
		}
		return out, lost
	case map[string]any:
		children := make([]string, 0, len(value))
		for name := range value {
			children = append(children, name)
		}
		sort.Strings(children)
		var out []workPreservedObservation
		var lost []string
		for _, child := range children {
			// The child's own category when it has one, otherwise the
			// container's: a head nested under `latest` is still about the
			// remote, and a credential under `merge_handoff` is still a
			// credential.
			childCategory := category
			if known, placed := workObservationCategories[child]; placed {
				childCategory = known
			}
			kept, missed := flattenObservation(taskID, childCategory, child,
				path+"."+child, value[child])
			out = append(out, kept...)
			lost = append(lost, missed...)
		}
		return out, lost
	}
	return nil, []string{field}
}

// workObservationStatedNull and workObservationEmptyList name the two "written
// but empty" states, so neither reads as absence.
const (
	workObservationStatedNull = "stated_null"
	workObservationEmptyList  = "[]"
)

// Cleanup states. Only what the record actually said: that it was done, or that
// it explicitly was not. Silence stays silence.
const (
	workCleanupRecorded    = "recorded"
	workCleanupNotRecorded = "recorded_not_done"
	workCleanupUnstated    = "not_stated"
)

// cleanupStateOf normalises a credential-subject field to the observation it
// makes, without reading its value as a value. Negative phrasing is read as the
// negative it is; anything unrecognised stays "not stated" rather than being
// guessed either way, and nothing here grants an act or lifts a prohibition.
func cleanupStateOf(stated any) string {
	switch value := stated.(type) {
	case nil:
		return workCleanupUnstated
	case bool:
		if value {
			return workCleanupRecorded
		}
		return workCleanupNotRecorded
	case float64:
		if value > 0 {
			return workCleanupRecorded
		}
		return workCleanupNotRecorded
	case string:
		lowered := strings.ToLower(value)
		for _, negative := range []string{
			"not ", "no ", "없", "안 ", "않", "미정리", "미삭제", "남아", "실패", "pending", "none",
		} {
			if strings.Contains(lowered, negative) {
				return workCleanupNotRecorded
			}
		}
		if strings.TrimSpace(value) == "" {
			return workCleanupUnstated
		}
		return workCleanupRecorded
	}
	return workCleanupUnstated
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

// Read all three sources from the same snapshot. A later assignment cannot
// identify which worker an earlier targetless preservation decision concerned.
const workDutyInputsSQL = `WITH commit_values AS (
 SELECT DISTINCT lower(j.atom) AS hash FROM sp_work_task_book books,
 json_tree(CASE WHEN json_valid(books.details) THEN books.details END,'$.preservation') j
 WHERE j.type='text' AND length(j.atom) IN (40,64) AND lower(j.atom) NOT GLOB '*[^0-9a-f]*'
 UNION
 SELECT lower(text_value) FROM sp_work_preserved_observation
 WHERE length(text_value) IN (40,64) AND lower(text_value) NOT GLOB '*[^0-9a-f]*'
 ), history AS (
 SELECT t.task_id,count(a.turn_id) AS assignments,
        count(*) FILTER (WHERE length(trim(t.ended_at))>0) AS ended,
        count(t.session_seq) AS sequenced,
        count(*) FILTER (WHERE a.operation_target IN (k.session_id,'session/'||k.session_id)
                         AND a.dispatch_state='dispatched' AND t.session_seq>0) AS bound_seq,
        count(*) FILTER (WHERE a.operation_target IN (k.session_id,'session/'||k.session_id)
                         AND a.dispatch_state='dispatched' AND length(trim(a.ticket))>0) AS receipts,
        count(*) FILTER (WHERE a.turn_id IS NOT NULL AND
                         a.operation_target NOT IN (k.session_id,'session/'||k.session_id)) AS foreign_targets
 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
 LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id GROUP BY t.task_id
 )
 SELECT b.task_id,b.details,b.sessions,coalesce(k.session_id,''),k.status,
        coalesce(h.assignments,0),coalesce(h.ended,0),coalesce(h.sequenced,0),
        coalesce(h.bound_seq,0),coalesce(h.receipts,0),coalesce(h.foreign_targets,0),
        EXISTS(SELECT 1 FROM sp_work_preserved_obligation d WHERE d.task_id=k.id
          AND d.derived_from<>'legacy_book' AND d.source_path='preservation.'||d.field
          AND json_extract(b.details,'$.preservation.'||d.field)=1
          AND d.target NOT IN ('',k.session_id,'session/'||k.session_id))
        OR EXISTS(SELECT 1 FROM sp_work_preserved_observation o WHERE o.task_id=k.id
          AND o.derived_from<>'legacy_book' AND o.source_path='preservation.'||o.field
          AND o.field IN ('unpushed_branch','unpushed_commit','path','commit')
          AND json_type(b.details,'$.preservation.'||o.field)='text'
          AND o.text_value IS NOT json_extract(b.details,'$.preservation.'||o.field)),
        CASE WHEN json_type(b.details,'$.preservation.unpushed_commit')='text' THEN
          (SELECT group_concat(hash) FROM commit_values
           WHERE substr(hash,1,4)=lower(substr(b.details->>'$.preservation.unpushed_commit',1,4))
           AND hash<>lower(b.details->>'$.preservation.unpushed_commit')) END
 FROM sp_work_task_book b JOIN sp_work_tasks k ON k.id=b.task_id
 LEFT JOIN history h ON h.task_id=k.id
 WHERE json_valid(b.details) AND json_type(b.details,'$.preservation') IS NOT NULL
 ORDER BY b.task_id`

type preservationInput struct {
	id              string
	record          any
	worker, grounds string
	historicalField string
}

func readPreservationInput(rows *sql.Rows) (preservationInput, error) {
	var in preservationInput
	var details, sessions, sid, status string
	var assignments, ended, sequenced, boundSeq, receipts, foreign int
	var conflict bool
	var competing sql.NullString
	if err := rows.Scan(&in.id, &details, &sessions, &sid, &status, &assignments, &ended, &sequenced, &boundSeq, &receipts, &foreign, &conflict, &competing); err != nil {
		return in, err
	}
	var book map[string]any
	if err := json.Unmarshal([]byte(details), &book); err != nil {
		return in, err
	}
	in.record = book["preservation"]
	var relations []workBookSession
	if sid == "" || conflict || foreign != 0 || json.Unmarshal([]byte(sessions), &relations) != nil {
		return in, nil
	}
	record, _ := in.record.(map[string]any)
	var owner *workBookSession
	for i := range relations {
		rel := &relations[i]
		if rel.ID != sid && rel.ID != "" && rel.Ownership == "reused" {
			// A reused worker can have unrelated retained work of its own.
			// A second claim on this very artifact leaves the subject unresolved.
			if rel.Cleanup == "retained" || rel.Cleanup == "snapshot" {
				for _, key := range []string{"commit", "unpushed_commit", "path", "unpushed_branch"} {
					artifact := workRestrictionText(record[key])
					if artifact != "" && containsString(preservationRefs.FindAllString(rel.Reason, -1), artifact) {
						return in, nil
					}
				}
			}
			continue
		}
		if rel.ID != sid || rel.Ownership != "owned" || owner != nil {
			return in, nil
		}
		owner = rel
	}
	if owner == nil {
		return in, nil
	}
	if receipts > 0 {
		in.worker = sid
		in.grounds = "task.session_id, dispatched worker receipt, book.sessions.ownership=owned"
		if owner.Reason != "" {
			in.grounds += "; book.sessions.reason: " + owner.Reason
		}
		return in, nil
	}
	if status != workStatusCompleted || owner.Seq == nil || owner.EndSeq == nil || *owner.Seq <= 0 || *owner.Seq != *owner.EndSeq || owner.NextOffset <= 0 {
		return in, nil
	}
	switch {
	case assignments > 0 && boundSeq == assignments && boundSeq == sequenced && owner.Cleanup == "snapshot" && branchPreservationMatches(record, owner.Reason, competing.String):
		in.historicalField = "preserve"
		in.grounds = "task.session_id, turn_admin.operation_target/dispatched, turns.session_seq"
	case assignments == 0 && sequenced == 0 && ended > 0 && owner.Cleanup == "retained" && snapshotPreservationMatches(record, *owner):
		in.historicalField = "do_not_archive_or_delete"
		in.grounds = "task.session_id, turns.ended_at"
	default:
		return in, nil
	}
	in.worker = sid
	in.grounds += fmt.Sprintf("; book.sessions.ownership=owned, cleanup=%s, seq=end_seq=%d, nextOffset=%d; book.sessions.reason: %s", owner.Cleanup, *owner.Seq, owner.NextOffset, owner.Reason)
	if owner.NextAction != "" {
		in.grounds += "; book.sessions.next_action: " + owner.NextAction
	}
	return in, nil
}

var preservationRefs = regexp.MustCompile(`[\pL\pN_./+-]+`)
var preservationHex = regexp.MustCompile(`^[0-9a-fA-F]{4,64}$`)

func branchPreservationMatches(record map[string]any, reason, competing string) bool {
	branch := workRestrictionText(record["unpushed_branch"])
	commit := strings.ToLower(workRestrictionText(record["unpushed_commit"]))
	if record["preserve"] != true || branch == "" || !preservationHex.MatchString(commit) {
		return false
	}
	exactOnly := false
	if len(commit) != 40 && len(commit) != 64 {
		recorded := commit
		exactOnly = true
		for _, hash := range strings.Split(competing, ",") {
			if strings.HasPrefix(hash, recorded) {
				if !exactOnly {
					return false
				}
				commit = hash
				exactOnly = false
			}
		}
	}
	branchSeen, commitSeen := false, false
	for _, word := range preservationRefs.FindAllString(reason, -1) {
		word = strings.TrimRight(word, ".")
		if word == branch || word == "refs/heads/"+branch {
			branchSeen = true
			continue
		}
		if preservationHex.MatchString(word) {
			if !strings.HasPrefix(commit, strings.ToLower(word)) {
				if len(word) < 7 {
					continue
				}
				return false
			}
			unique := true
			for _, other := range strings.Split(competing, ",") {
				if other != commit && strings.HasPrefix(other, strings.ToLower(word)) {
					unique = false
					break
				}
			}
			commitSeen = commitSeen || unique && (!exactOnly || strings.EqualFold(word, commit))
		}
	}
	return branchSeen && commitSeen
}

func snapshotPreservationMatches(record map[string]any, owner workBookSession) bool {
	observation, _ := record["snapshot_observation"].(map[string]any)
	if record["do_not_archive_or_delete"] != true || workRestrictionText(record["state"]) == "" || workRestrictionText(record["path"]) == "" || workRestrictionText(record["commit"]) == "" || workRestrictionText(observation["evidence"]) == "" || workRestrictionText(observation["state"]) == "" {
		return false
	}
	mentionsSnapshot := func(text string) bool {
		return strings.Contains(text, "snapshot") || strings.Contains(text, "스냅샷") || strings.Contains(text, "스냅숏")
	}
	reason, next := strings.ToLower(owner.Reason), strings.ToLower(owner.NextAction)
	if !mentionsSnapshot(reason) {
		return false
	}
	for _, text := range []string{reason, next} {
		for _, word := range preservationRefs.FindAllString(text, -1) {
			if len(word) >= 7 && preservationHex.MatchString(word) && !strings.HasPrefix(strings.ToLower(workRestrictionText(record["commit"])), strings.ToLower(word)) {
				return false
			}
		}
		for _, negative := range []string{"do not keep", "do not retain", "do not preserve", "not preserved", "not retained", "discard", "another snapshot", "different snapshot", "다른 스냅", "폐기", "보존하지", "유지하지"} {
			if strings.Contains(text, negative) {
				return false
			}
		}
	}
	for _, keep := range []string{"keep", "retain", "preserve", "maintain", "유지", "보존", "보관"} {
		if next == keep || mentionsSnapshot(next) && strings.Contains(next, keep) {
			return true
		}
	}
	return false
}

// statedObligationsOf reads the present duties one record states. A duty is
// carried only when the record says it plainly — `true` — and it keeps the
// target it was written against. A duty whose target this image cannot name is
// not guessed at: the caller refuses the slot instead.
func (in preservationInput) obligations() ([]workPreservedObligation, []string) {
	record, ok := in.record.(map[string]any)
	if !ok {
		return nil, nil
	}
	statedTarget, _ := record["target"].(string)
	statedBasis, _ := record["basis"].(string)
	if statedBasis == "" {
		statedBasis, _ = record["state"].(string)
	}
	names := make([]string, 0, len(record))
	for name := range record {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []workPreservedObligation
	var ambiguous []string
	for _, field := range names {
		target, basis := statedTarget, statedBasis
		forbids, duty := workPreservationObligations[field]
		if !duty {
			continue
		}
		stated, isBool := record[field].(bool)
		if !isBool || !stated {
			// Anything other than a plain yes is not a duty this code acts on.
			continue
		}
		if target == "" && (in.worker == "" || in.historicalField != "" && field != in.historicalField) {
			// A duty with nothing naming what it is about or why. Refused by
			// path rather than attached to a target somebody guessed.
			ambiguous = append(ambiguous, "preservation."+field)
			continue
		}
		if target == "" {
			target = in.worker
			if basis != "" {
				basis += "; "
			}
			basis += in.grounds
			for _, key := range []string{"unpushed_branch", "unpushed_commit", "commit", "path", "snapshot_observation"} {
				if _, stated := record[key]; stated {
					basis += ", preservation." + key
				}
			}
		}
		out = append(out, workPreservedObligation{
			Task: in.id, Forbids: forbids, Field: field,
			Target: target, Basis: basis, SourcePath: "preservation." + field,
		})
	}
	return out, ambiguous
}

// carryPreservedObligations and its reconcile twin follow the other carries:
// idempotent, and a re-derivation replaces only rows it wrote.
func carryPreservedObligations(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	var carried int
	if err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_preserved_obligation").Scan(&carried); err != nil {
		return err
	}
	if carried > 0 {
		return nil
	}
	return writePreservedObligations(ctx, tx, false)
}

func reconcilePreservedObligations(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	return writePreservedObligations(ctx, tx, true)
}

func writePreservedObligations(ctx context.Context, tx *sql.Tx, replace bool) error {
	rows, err := tx.QueryContext(ctx, workDutyInputsSQL)
	if err != nil {
		return err
	}
	type carriedTask struct {
		id    string
		found []workPreservedObligation
	}
	var tasks []carriedTask
	for rows.Next() {
		in, err := readPreservationInput(rows)
		if err != nil {
			rows.Close()
			return err
		}
		id := in.id
		found, ambiguous := in.obligations()
		if len(ambiguous) > 0 {
			if !replace {
				continue
			} // Leave unresolved duties in the book for the owner preflight.
			rows.Close()
			return fmt.Errorf("%w: task %s states a duty with nothing naming its target (%v)",
				errBookNotReady, id, ambiguous)
		}
		tasks = append(tasks, carriedTask{id: id, found: found})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, task := range tasks {
		if replace {
			if _, err := tx.ExecContext(ctx,
				"DELETE FROM sp_work_preserved_obligation WHERE task_id=? AND derived_from=?",
				task.id, workDerivedFromBook); err != nil {
				return err
			}
		}
		var next int64
		if err := tx.QueryRowContext(ctx,
			"SELECT coalesce(max(seq),0) FROM sp_work_preserved_obligation WHERE task_id=?",
			task.id).Scan(&next); err != nil {
			return err
		}
		for _, one := range task.found {
			next++
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_preserved_obligation
 (task_id,seq,forbids,field,target,basis,source_path,derived_from,recorded_at)
 VALUES (?,?,?,?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now'))`,
				task.id, next, one.Forbids, one.Field, one.Target, one.Basis,
				one.SourcePath, workDerivedFromBook); err != nil {
				return err
			}
		}
	}
	return nil
}

// workReclaimForbidden reports the duty standing against reclaiming this task's
// work, if any. Reclaim archives and deletes, so a duty forbidding either one
// forbids it.
func workReclaimForbidden(ctx context.Context, tx *sql.Tx, taskID, sid string) (workPreservedObligation, bool, error) {
	present, err := workTableExists(ctx, tx, "sp_work_preserved_obligation")
	if err != nil || !present {
		return workPreservedObligation{}, false, err
	}
	duties, err := readPreservedObligations(ctx, tx, taskID)
	if err != nil {
		return workPreservedObligation{}, false, err
	}
	for _, one := range duties {
		if (one.Target == sid || one.Target == "session/"+sid || one.Target == "") && (one.Forbids == "archive_or_delete" || one.Forbids == "delete") {
			return one, true, nil
		}
	}
	return workPreservedObligation{}, false, nil
}
