package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	parentReplyDir      = "parent-replies"
	parentRepliesKept   = 256
	parentRepliesOffer  = 3
	parentRepliesParam  = "replies_for"
	parentReplyExcerpt  = 120
	collectedHandedOver = "handed_over"
)

// parentReplyRecord is one finished parent utterance and the tasks its own work
// record calls named. It lives in the state tree because the ticket book is
// empty after a restart, and a request the parent did not bind is usually
// noticed only later. Naming a task does not prove the utterance answered a
// request on it, so a record is only ever offered: turn_collect uses it once
// the writer names its ticket.
type parentReplyRecord struct {
	Ticket      string   `json:"ticket"`
	EndedAt     string   `json:"ended_at"`
	FinalAnswer string   `json:"final_answer"`
	Tasks       []string `json:"tasks"`
	BoundTask   string   `json:"bound_task,omitempty"`
	BoundTurn   int64    `json:"bound_turn,omitempty"`
}

func (r parentReplyRecord) boundElsewhere(task string, turn int64) bool {
	return r.BoundTask != "" && (r.BoundTask != task || r.BoundTurn != turn)
}

type taskNamingSource interface{ namedTasks() []string }

func (p *codexStreamProjector) namedTasks() []string { return p.tasks }

func (p *codexStreamProjector) nameTask(item codexStreamItem) {
	var args struct {
		ID     string `json:"id"`
		TaskID string `json:"task_id"`
	}
	if json.Unmarshal(item.Arguments, &args) != nil || !decodeToolResult(item, &struct{}{}) {
		return
	}
	for _, task := range []string{args.TaskID, args.ID} {
		if workID.MatchString(task) && !slices.Contains(p.tasks, task) {
			p.tasks = append(p.tasks, task)
		}
	}
}

func (c *claudeWorkload) keepParentReply(n uint64, p turnFinalSource) {
	source, ok := p.(taskNamingSource)
	if !ok || c.laneRole == laneMonitor {
		return
	}
	turn, _ := c.tickets.lookup(n)
	record := parentReplyRecord{Ticket: formatTurnTicket(n), EndedAt: turn.endedAt, FinalAnswer: turn.finalAnswer,
		Tasks: slices.Clone(source.namedTasks()), BoundTask: turn.reply.TaskID, BoundTurn: turn.reply.TurnID}
	if record.BoundTask != "" && !slices.Contains(record.Tasks, record.BoundTask) {
		record.Tasks = append(record.Tasks, record.BoundTask)
	}
	if len(record.Tasks) == 0 || strings.TrimSpace(record.FinalAnswer) == "" {
		return
	}
	dir := filepath.Join(c.stateDir, parentReplyDir)
	err := saveStateRecord(dir, filepath.Join(dir, record.Ticket+".json"), record)
	if err == nil {
		err = pruneParentReplies(dir)
	}
	if err != nil {
		c.logger.Error("keep the parent's reply", "err", c.redactString(err.Error()))
	}
}

// parentReplyFiles is newest first. Tickets are <run>-<number>, and neither half
// sorts as text once it gains a digit.
func parentReplyFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	type issued struct {
		name       string
		run, count uint64
	}
	var found []issued
	for _, entry := range entries {
		ticket, isRecord := strings.CutSuffix(entry.Name(), ".json")
		run, number, ok := strings.Cut(ticket, "-")
		started, runErr := strconv.ParseUint(run, 36, 64)
		count, countErr := strconv.ParseUint(number, 10, 64)
		if isRecord && ok && runErr == nil && countErr == nil {
			found = append(found, issued{entry.Name(), started, count})
		}
	}
	slices.SortFunc(found, func(a, b issued) int {
		if a.run != b.run {
			if a.run > b.run {
				return -1
			}
			return 1
		}
		return int(int64(b.count) - int64(a.count))
	})
	names := make([]string, 0, len(found))
	for _, f := range found {
		names = append(names, f.name)
	}
	return names, nil
}

func pruneParentReplies(dir string) error {
	names, err := parentReplyFiles(dir)
	if err != nil || len(names) <= parentRepliesKept {
		return err
	}
	for _, name := range names[parentRepliesKept:] {
		err = errors.Join(err, os.Remove(filepath.Join(dir, name)))
	}
	return err
}

func (c *claudeWorkload) parentRepliesFor(task string) ([]parentReplyRecord, error) {
	dir := filepath.Join(c.stateDir, parentReplyDir)
	names, err := parentReplyFiles(dir)
	if err != nil {
		return nil, err
	}
	replies := []parentReplyRecord{}
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var record parentReplyRecord
		if err := json.Unmarshal(raw, &record); err != nil || record.Ticket+".json" != name {
			return nil, fmt.Errorf("parent reply %s is unreadable", name)
		}
		if slices.Contains(record.Tasks, task) {
			replies = append(replies, record)
		}
	}
	return replies, nil
}

func serveParentReplies(w http.ResponseWriter, c *claudeWorkload, task string) {
	if !workID.MatchString(task) {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	replies, err := c.parentRepliesFor(task)
	if err != nil {
		http.Error(w, "the parent's replies could not be read", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(replies)
}

func (s *managerWorkDB) readParentReplies(ctx context.Context, task string) ([]parentReplyRecord, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.parentAgent.base+agentTurnPath+"?"+url.Values{parentRepliesParam: {task}}.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.parentAgent.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the parent's agent answered %d", resp.StatusCode)
	}
	var replies []parentReplyRecord
	return replies, json.NewDecoder(io.LimitReader(resp.Body, parentRepliesKept*workTurnTextMax*8)).Decode(&replies)
}

type openRequest struct {
	TaskID      string
	TurnID      int64
	RequestedAt string
}

// couldAnswer leaves the judgement of what the reply says to the writer. It
// only rules out a reply that cannot be this request's.
func (q openRequest) couldAnswer(r parentReplyRecord) bool {
	asked, askedErr := time.Parse(time.RFC3339, q.RequestedAt)
	ended, endedErr := time.Parse(time.RFC3339, r.EndedAt)
	return askedErr == nil && endedErr == nil && !ended.Before(asked) && !r.boundElsewhere(q.TaskID, q.TurnID)
}

func (s *managerWorkDB) namedReplyEvidence(ctx context.Context, q openRequest, ticket string) collectEvidence {
	replies, err := s.readParentReplies(ctx, q.TaskID)
	if err != nil {
		return collectEvidence{reason: "the parent's replies could not be read: " + err.Error()}
	}
	for _, r := range replies {
		if r.Ticket != ticket {
			continue
		}
		if !q.couldAnswer(r) {
			return collectEvidence{reason: "reply " + ticket + " ended before this request was made, or answered a different one"}
		}
		return collectEvidence{parent: &turnTicketAnswer{Ticket: r.Ticket, EndedAt: r.EndedAt, FinalAnswer: r.FinalAnswer}, named: true}
	}
	return collectEvidence{reason: "no kept parent reply " + ticket + " names this task"}
}

func (s *managerWorkDB) offerParentReplies(ctx context.Context, q openRequest) string {
	other := "; if a later turn took this request to a worker, name that turn as carried_by_turn_id"
	replies, err := s.readParentReplies(ctx, q.TaskID)
	if err != nil {
		return other
	}
	var offered []string
	for _, r := range replies {
		if !q.couldAnswer(r) {
			continue
		}
		text := oneLine(r.FinalAnswer)
		if len(text) > parentReplyExcerpt {
			text = text[:validUTF8PrefixAtMost([]byte(text), parentReplyExcerpt)] + "…"
		}
		offered = append(offered, fmt.Sprintf("%s (ended %s: %q)", r.Ticket, r.EndedAt, text))
		if len(offered) == parentRepliesOffer {
			break
		}
	}
	if len(offered) == 0 {
		return other
	}
	return ". The parent worked on this task in " + strings.Join(offered, ", ") +
		" — if one of these is the answer to this request, collect again with its reply_ticket" + other
}

func recordNamedReply(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, answer turnTicketAnswer, now time.Time) (any, error) {
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return nil, err
	}
	if turn.EndedAt == nil && turn.Explanation != nil && strings.TrimSpace(*turn.Explanation) != "" && *turn.Explanation != answer.FinalAnswer {
		return nil, workFail("conflict", "this request already carries an explanation, and the reply would replace it — "+
			"keep what it says elsewhere and clear it with turn_patch first, or close the request with carried_by_turn_id")
	}
	return recordParentReply(ctx, tx, taskID, turnID, answer, now)
}

func namesTurn(instruction string, turnID int64) bool {
	return regexp.MustCompile(`(^|[^0-9A-Za-z_#])` + strconv.FormatInt(turnID, 10) + `([^0-9A-Za-z_]|$)`).MatchString(instruction)
}

// closeCarriedRequest closes a request whose answer is another turn's collected
// result. The instruction that went out has to name the request: a later result
// on the same task is otherwise no evidence that the request was dealt with.
func closeCarriedRequest(ctx context.Context, tx *sql.Tx, taskID string, turnID, carrierID int64, now time.Time) (any, error) {
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return nil, err
	}
	var assigned bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=?)", turnID).Scan(&assigned); err != nil {
		return nil, err
	}
	if assigned || turn.Request == nil || turn.SessionSeq != nil || turn.Response != nil {
		return nil, workFail("conflict", "only a request turn nobody was handed is closed by the turn that carried it")
	}
	var ticket, instruction, response, end string
	err = tx.QueryRowContext(ctx, `SELECT a.ticket,coalesce(t.instruction,''),t.response,t.ended_at
	 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
	 WHERE t.task_id=? AND t.id=? AND t.id>? AND a.ticket IS NOT NULL AND t.response IS NOT NULL AND t.ended_at IS NOT NULL`,
		taskID, carrierID, turnID).Scan(&ticket, &instruction, &response, &end)
	if errors.Is(err, sql.ErrNoRows) || err == nil && strings.TrimSpace(response) == "" {
		return nil, workFail("conflict", fmt.Sprintf("turn %d is not a later turn of this task with a collected and closed result", carrierID))
	}
	if err != nil {
		return nil, err
	}
	if !namesTurn(instruction, turnID) {
		return nil, workFail("conflict", fmt.Sprintf("the instruction turn %d sent does not name turn %d, so its result is no evidence for this request", carrierID, turnID))
	}
	if turn.EndedAt != nil && *turn.EndedAt != end {
		return nil, workFail("conflict", "this request was already closed at "+*turn.EndedAt+", not with that turn's end "+end)
	}
	if turn.Explanation == nil || strings.TrimSpace(*turn.Explanation) == "" {
		return nil, workFail("conflict", "write in explanation what became of this request before closing it with another turn's result")
	}
	if turn.EndedAt == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET ended_at=? WHERE task_id=? AND id=?", end, taskID, turnID); err != nil {
			return nil, err
		}
	}
	result, err := finishCollection(ctx, tx, taskID, turnID, turn.EndedAt == nil, collectedHandedOver, ticket, now)
	if fields, ok := result.(map[string]any); ok {
		fields["carried_by_turn_id"] = carrierID
	}
	return result, err
}

// carrierOf is the turn closeCarriedRequest closed this request with, or zero.
// Such a request looks like one the parent answered, but its explanation was
// typed by the writer, so nothing may be judged complete on it.
func carrierOf(ctx context.Context, tx *sql.Tx, turn workTurn) (int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT t.id,coalesce(t.instruction,'') FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
	 WHERE t.task_id=? AND t.id>? AND t.ended_at=? AND a.ticket IS NOT NULL AND t.response IS NOT NULL ORDER BY t.id`, turn.TaskID, turn.ID, turn.EndedAt)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var instruction string
		if err := rows.Scan(&id, &instruction); err != nil {
			return 0, err
		}
		if namesTurn(instruction, turn.ID) {
			return id, nil
		}
	}
	return 0, rows.Err()
}
