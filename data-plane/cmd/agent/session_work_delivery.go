package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Separate from task and turn rows so old records and their receipts stay intact.
// A v13 verdict is history, never a certificate for a new transition.
const workSchemaVersionDelivery = 14

const deliveryDDL = `
CREATE TABLE IF NOT EXISTS sp_work_delivery (
 task_id TEXT PRIMARY KEY, plan TEXT NOT NULL, original_request TEXT NOT NULL,
 assessment TEXT, task_version INTEGER, turn_version INTEGER, book_version INTEGER
);`

type deliveryPlan struct {
	Kinds   []string `json:"kinds"`
	Targets []string `json:"targets,omitempty"`
}
type deliveryCheck struct {
	Item        string `json:"item"`
	State       string `json:"state"`
	TurnID      int64  `json:"turn_id"`
	Reference   string `json:"reference"`
	Observation string `json:"observation"`
}

var deliveryItems = map[string][]string{
	"service":        {"runtime_revision", "production_behavior"},
	"platform":       {"runtime_revision", "production_behavior"},
	"infrastructure": {"runtime_revision", "production_behavior"},
	"app":            {"released_build", "feature"},
	"skill":          {"published"},
	"defect":         {"reproduction", "regression", "symptom_resolved"},
	"investigation":  {"result", "acceptance"},
	"design":         {"result", "acceptance"},
	"document":       {"published_document", "read_document"},
}

func (p deliveryPlan) required() ([]string, error) {
	items := map[string]bool{}
	seen := map[string]bool{}
	for _, k := range p.Kinds {
		if seen[k] || deliveryItems[k] == nil {
			return nil, workFail("invalid_argument", "unknown or duplicate delivery kind")
		}
		seen[k] = true
		for _, i := range deliveryItems[k] {
			items[i] = true
		}
	}
	if len(items) == 0 || len(p.Targets) > 32 || seen["skill"] != (len(p.Targets) > 0) {
		return nil, workFail("invalid_argument", "delivery needs kinds and skill needs installation targets")
	}
	for _, t := range p.Targets {
		if !workID.MatchString(t) || items["installed."+t] {
			return nil, workFail("invalid_argument", "invalid or duplicate delivery target")
		}
		items["installed."+t], items["executed."+t] = true, true
	}
	var out []string
	for i := range items {
		out = append(out, i)
	}
	sort.Strings(out)
	return out, nil
}

type deliveryRecord struct {
	Plan        deliveryPlan           `json:"plan"`
	Request     string                 `json:"original_request"`
	Required    []string               `json:"required"`
	Assessment  *workCompletionVerdict `json:"assessment,omitempty"`
	TaskVersion int64                  `json:"task_version,omitempty"`
	TurnVersion int64                  `json:"turn_version,omitempty"`
	BookVersion int64                  `json:"book_version,omitempty"`
}

func readDelivery(ctx context.Context, tx *sql.Tx, id string) (*deliveryRecord, error) {
	var r deliveryRecord
	var plan, assessment string
	err := tx.QueryRowContext(ctx, `SELECT plan,original_request,coalesce(assessment,'null'),coalesce(task_version,0),coalesce(turn_version,0),coalesce(book_version,0) FROM sp_work_delivery WHERE task_id=?`, id).Scan(&plan, &r.Request, &assessment, &r.TaskVersion, &r.TurnVersion, &r.BookVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(plan), &r.Plan); err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(assessment), &r.Assessment); err != nil {
		return nil, err
	}
	r.Required, err = r.Plan.required()
	return &r, err
}

func equalDeliveryField(a, b *string) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func planDelivery(ctx context.Context, tx *sql.Tx, a workArgs, old workTask) error {
	p := a.Task.Delivery
	creating := old.ID == ""
	finishing := *a.Task.Status == workStatusCompleted
	if creating && finishing {
		return workFail("conflict", "cannot create a completed task without a completion verdict")
	}
	if !creating && old.CompletionCriteria != nil && *old.CompletionCriteria != "" && *old.CompletionCriteria != *a.Task.CompletionCriteria {
		if finishing || !strings.HasPrefix(*a.Task.CompletionCriteria, *old.CompletionCriteria+"\n") {
			return workFail("conflict", "preserve existing completion criteria and append new requirements on separate lines")
		}
	}
	if p == nil && !creating {
		if old.Description != nil && *old.Description != *a.Task.Description && old.Status != workStatusCompleted && old.Status != workStatusCancelled {
			r, err := readDelivery(ctx, tx, a.ID)
			if err != nil {
				return err
			}
			if r == nil {
				return workFail("conflict", "register delivery before changing a legacy request")
			}
		}
		return nil
	}
	if p == nil || strings.TrimSpace(*a.Task.CompletionCriteria) == "" {
		return workFail("invalid_argument", "provide task.delivery and completion criteria")
	}
	if _, err := p.required(); err != nil {
		return err
	}
	r, err := readDelivery(ctx, tx, a.ID)
	if err != nil {
		return err
	}
	if r != nil {
		for _, k := range r.Plan.Kinds {
			if !slices.Contains(p.Kinds, k) {
				return workFail("conflict", "cannot remove delivery kind")
			}
		}
		for _, t := range r.Plan.Targets {
			if !slices.Contains(p.Targets, t) {
				return workFail("conflict", "cannot remove delivery target")
			}
		}
		if len(p.Kinds) == len(r.Plan.Kinds) && len(p.Targets) == len(r.Plan.Targets) {
			return nil
		}
	}
	if finishing || old.Status == workStatusCompleted {
		return workFail("conflict", "register delivery scope before judging")
	}
	source := *a.Task.Description
	if old.Description != nil && strings.TrimSpace(*old.Description) != "" {
		source = *old.Description
	}
	if strings.TrimSpace(source) == "" {
		return workFail("invalid_argument", "describe the original request")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_delivery(task_id,plan,original_request) VALUES (?,?,?)
 ON CONFLICT(task_id) DO UPDATE SET plan=excluded.plan,assessment=NULL`, a.ID, string(raw), source)
	return err
}

// Evidence is an exact, item-specific line in a closed result on this task.
// Authenticity of a deployment, and the fit of the declared kinds to the
// request, still need a reviewer with access to the system in question.
func checkDelivery(ctx context.Context, tx *sql.Tx, id string, r *deliveryRecord, v workCompletionVerdict) (bool, error) {
	bad := func() (bool, error) {
		return false, workFail("conflict", "completion verdict needs every delivery item with matching task evidence and current user authority")
	}
	if r == nil || len(v.Checks) == 0 || len(v.Checks) > 100 {
		return bad()
	}
	latest, _, _, err := latestRequestTurnOf(ctx, tx, id)
	if err != nil {
		return false, err
	}
	var newer int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM sp_work_turns t WHERE task_id=? AND id>? AND NOT EXISTS(SELECT 1 FROM sp_work_turn_origin o WHERE o.turn_id=t.id AND o.origin IN `+workPersonOriginsSQL+`) AND EXISTS(SELECT 1 FROM sp_work_turn_admin a WHERE a.turn_id=t.id)`, id, v.ResultTurnID).Scan(&newer); err != nil {
		return false, err
	}
	if newer != 0 {
		return bad()
	}
	result, err := loadWorkTurn(ctx, tx, id, v.ResultTurnID)
	if err != nil {
		return false, err
	}
	body := result.Response
	if body == nil {
		body = result.Explanation
	}
	if body == nil {
		return bad()
	}
	lines := map[string]bool{}
	for _, line := range strings.Split(*body, "\n") {
		lines[strings.TrimSuffix(line, "\r")] = true
	}
	var request workTurn
	if latest != 0 {
		request, err = loadWorkTurn(ctx, tx, id, latest)
		if err != nil {
			return false, err
		}
	}
	seen := map[string]bool{}
	complete := true
	met := 0
	limited := false
	prOnly := false
	artifact := ""
	for _, c := range v.Checks {
		if seen[c.Item] {
			return bad()
		}
		seen[c.Item] = true
		required := slices.Contains(r.Required, c.Item)
		if c.State == "not_applicable" {
			known := false
			for _, items := range deliveryItems {
				known = known || slices.Contains(items, c.Item)
			}
			if !known || required || c.Reference != "delivery.kinds" || c.Observation != strings.Join(r.Plan.Kinds, ",") || c.TurnID != 0 {
				return bad()
			}
			continue
		}
		if !required && c.Item != "artifact" {
			return bad()
		}
		if len(c.Reference)+len(c.Observation) > 4096 {
			return bad()
		}
		if c.State == "unmet" {
			complete = false
			continue
		}
		if c.TurnID <= 0 || strings.TrimSpace(c.Reference) == "" || strings.TrimSpace(c.Observation) == "" || strings.ContainsAny(c.Reference+c.Observation, "\r\n|") {
			return bad()
		}
		if c.State == "excluded" || c.Item == "acceptance" {
			if c.TurnID != latest || request.Request == nil || *request.Request != c.Observation || c.Reference != "user_request" || request.EndedAt == nil {
				return bad()
			}
			if c.State == "excluded" {
				if !required {
					return bad()
				}
				limited = true
				prOnly = c.Observation == "PR까지만"
				if c.Observation != "exclude "+id+" "+c.Item && c.Observation != "PR까지만" && !(c.Observation == "배포 금지" && isDeploymentItem(c.Item)) {
					return bad()
				}
				continue
			}
			decision, found, err := decisionOfTurn(ctx, tx, latest)
			if err != nil {
				return false, err
			}
			if c.State != "met" || !found || decision.Action != workDecisionAccept || decision.ChoiceTurnID != v.ResultTurnID || decision.Target != workResultTarget(id, v.ResultTurnID) {
				return bad()
			}
		} else {
			if c.State != "met" || c.TurnID != v.ResultTurnID {
				return bad()
			}
			if !lines[c.Item+" | "+c.Reference+" | "+c.Observation] {
				return bad()
			}
		}
		if c.Item == "artifact" {
			artifact = c.Reference
		}
		met++
	}
	for _, item := range r.Required {
		if !seen[item] {
			return bad()
		}
	}
	if prOnly && complete && !deliveryPR.MatchString(artifact) {
		return bad()
	}
	if limited != seen["artifact"] {
		return bad()
	}
	return complete && met > 0, nil
}

var deliveryPR = regexp.MustCompile(`^https://github[.]com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/pull/[1-9][0-9]*$`)

func isDeploymentItem(i string) bool {
	return slices.Contains([]string{"runtime_revision", "production_behavior", "released_build", "feature", "published", "symptom_resolved"}, i) || strings.HasPrefix(i, "installed.") || strings.HasPrefix(i, "executed.")
}

func recordDelivery(ctx context.Context, tx *sql.Tx, id string, v workCompletionVerdict, positiveOnly bool) error {
	if err := requireJudgeableResult(ctx, tx, id, v); err != nil {
		return err
	}
	r, err := readDelivery(ctx, tx, id)
	if err != nil {
		return err
	}
	complete, err := checkDelivery(ctx, tx, id, r, v)
	if err != nil {
		return err
	}
	turn, book, err := workGuards(ctx, tx, id)
	if err != nil {
		return err
	}
	task, err := loadWorkTask(ctx, tx, id)
	if err != nil {
		return err
	}
	if task.Version != v.TaskVersion || turn != v.TurnVersion || task.Status == workStatusCompleted || task.Status == workStatusCancelled {
		return workFail("conflict", "read the current active task and turn versions before judging")
	}
	if !complete && positiveOnly {
		return workFail("conflict", "criteria_met cannot coexist with unmet items")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE sp_work_delivery SET assessment=?,task_version=?,turn_version=?,book_version=? WHERE task_id=?`, string(raw), task.Version, turn, book, id)
	if err != nil {
		return err
	}
	if !complete {
		_, err = tx.ExecContext(ctx, "DELETE FROM sp_work_completion_verdict WHERE task_id=?", id)
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_completion_verdict(task_id,result_turn_id,criteria,evidence) VALUES (?,?,?,?)
 ON CONFLICT(task_id) DO UPDATE SET result_turn_id=excluded.result_turn_id,criteria=excluded.criteria,evidence=excluded.evidence`,
		id, v.ResultTurnID, v.Criteria, v.Evidence)
	return err
}

func requireDelivery(ctx context.Context, tx *sql.Tx, id string) error {
	r, err := readDelivery(ctx, tx, id)
	if err != nil {
		return err
	}
	task, err := loadWorkTask(ctx, tx, id)
	if err != nil {
		return err
	}
	turn, book, err := workGuards(ctx, tx, id)
	if err != nil {
		return err
	}
	open, err := taskOpenRequestCount(ctx, tx, id)
	if err != nil {
		return err
	}
	if open != 0 {
		return workFail("conflict", "close outstanding requests before completion")
	}
	if r == nil || r.Assessment == nil || r.TaskVersion != task.Version || r.TurnVersion != turn || r.BookVersion != book {
		return workFail("conflict", "missing or stale completion verdict: register delivery and judge again")
	}
	if err = requireJudgeableResult(ctx, tx, id, *r.Assessment); err != nil {
		return err
	}
	ok, err := checkDelivery(ctx, tx, id, r, *r.Assessment)
	if err != nil {
		return err
	}
	if !ok {
		return workFail("conflict", "delivery items remain unmet")
	}
	return nil
}

func deliveryPlanSchema() map[string]any {
	var kinds []string
	for k := range deliveryItems {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return map[string]any{"type": "object", "description": "Required on create and before judging legacy tasks. Select all applicable kinds. Only additions are allowed. For skill list every installation target.", "properties": map[string]any{
		"kinds":   map[string]any{"type": "array", "minItems": 1, "uniqueItems": true, "items": map[string]any{"type": "string", "enum": kinds}},
		"targets": map[string]any{"type": "array", "maxItems": 32, "uniqueItems": true, "items": map[string]any{"type": "string"}},
	}, "required": []string{"kinds"}, "additionalProperties": false}
}
func deliveryChecksSchema() map[string]any {
	str := map[string]any{"type": "string"}
	return map[string]any{"type": "array", "minItems": 1, "maxItems": 100, "description": "Cover task_get.delivery.required. For met cite a collected line exactly: item | reference | observation. Acceptance and exclusion require the latest actual user_request. Unmet blocks completion. Only non-required items may be not_applicable.", "items": map[string]any{
		"type": "object", "properties": map[string]any{"item": str, "state": map[string]any{"type": "string", "enum": []string{"met", "unmet", "excluded", "not_applicable"}}, "turn_id": map[string]any{"type": "integer", "minimum": 0}, "reference": str, "observation": str}, "required": []string{"item", "state", "turn_id", "reference", "observation"}, "additionalProperties": false}}
}
