package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Look only at the result being reviewed and the recorded decision. Old
// discussions and instructions often mention unrelated work. The app folds
// artifacts across turns, so earlier registrations still count.
var reviewLink = regexp.MustCompile("(?i)(?:^|[\\s(<\\[\\x60\"'|])(https?://github[.]com/[^\\s<>\\[\\]()\\x60\"'|,;]+)")
var reviewPath = regexp.MustCompile(`^([a-zA-Z0-9-]+)/([a-zA-Z0-9_.-]+)/pull/([0-9]+)$`)

func reviewPRKey(ref string) string {
	u, err := url.Parse(strings.TrimSpace(ref))
	if err != nil || u.User != nil || u.Host != "github.com" || (u.Scheme != "https" && u.Scheme != "http") || u.RawPath != "" {
		return ""
	}
	parts := reviewPath.FindStringSubmatch(strings.Trim(u.Path, "/"))
	if parts == nil || parts[2] == "." || parts[2] == ".." {
		return ""
	}
	n, err := strconv.Atoi(parts[3])
	if err != nil || n <= 0 {
		return ""
	}
	return strings.ToLower(parts[1]+"/"+parts[2]) + "#" + strconv.Itoa(n)
}

const reviewPRUnchecked = "Could not check PR artifacts. Verify this task's PRs with turn_list."

func unlinkedReviewPRs(turn workTurn, record map[string]any) map[string]bool {
	missing := map[string]bool{}
	scan := func(body string) {
		for _, match := range reviewLink.FindAllStringSubmatch(body, -1) {
			ref := strings.TrimRight(match[1], ".!?:。")
			if key := reviewPRKey(ref); key != "" {
				missing[key] = true
			}
		}
	}
	for _, field := range []string{"target", "scope", "route", "question", "basis"} {
		if body, ok := record[field].(string); ok {
			scan(body)
		}
	}
	for _, body := range []*string{turn.Response, turn.Explanation} {
		if body != nil {
			scan(*body)
		}
	}
	for _, ref := range turn.Artifacts {
		delete(missing, reviewPRKey(ref))
	}
	return missing
}

func reviewPRWarning(ctx context.Context, tx *sql.Tx, turn workTurn, record map[string]any) string {
	missing := unlinkedReviewPRs(turn, record)
	if len(missing) == 0 {
		return ""
	}

	// Advisory only. Stream just artifact arrays, never copy body links (or
	// their query strings) into the reply, the review or an approval candidate.

	rows, err := tx.QueryContext(ctx, "SELECT artifacts FROM sp_work_turns WHERE task_id=? AND id<>? AND artifacts<>'[]'", turn.TaskID, turn.ID)
	if err != nil {
		return reviewPRUnchecked
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		var refs []string
		if rows.Scan(&raw) != nil || json.Unmarshal([]byte(raw), &refs) != nil {
			return reviewPRUnchecked
		}
		for _, ref := range refs {
			delete(missing, reviewPRKey(ref))
		}
		if len(missing) == 0 {
			return ""
		}
	}
	if rows.Err() != nil {
		return reviewPRUnchecked
	}
	return "PR link(s) in the result or review are missing from turn artifacts. Only registered PRs appear in review materials and manual approval candidates. Ignore references. Verify ownership, merge this task's PR URLs with existing artifacts via turn_patch and re-read with turn_list."
}
