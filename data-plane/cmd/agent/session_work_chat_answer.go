// A review answer the person gave in the parent chat (AC-N7).
//
// It is the app's review answer with another way in: the same transaction, the
// same refusals and the same single hand-off. What this adds is the check the
// app does not need. The app sends what the person typed on one task's screen;
// here a model says which message answers which question, so the message is
// taken from what the lane received and the question has to be the one open now.
//
// What the message means is the caller's to say (choice_use). This path checks
// who said it, that it was said, and which review and choice it names; it does
// not read the words again to second-guess whether they were a decision.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	chatAnswerTool = "task_review_answer"

	// chatAnswerAuthor is the recorded author. The message is proven to come
	// from the app's chat account, which names no person, so the record says
	// where it was said.
	chatAnswerAuthor = "parent-chat"

	chatAnswerContextMax     = 4096
	chatAnswerRecentMessages = 5
	chatAnswerRecentRunes    = 500
)

// How the person's message used the choice it names.
const (
	choiceSelected  = "selected"
	choiceChanged   = "changed"
	choiceMentioned = "mentioned"
)

var choiceUses = []string{choiceSelected, choiceChanged, choiceMentioned}

// Added without a schema version, as sp_work_direct was: an image that does not
// know this table still reads the answer turn whole.
const workChatAnswerDDL = `
CREATE TABLE IF NOT EXISTS sp_work_chat_answer (
 turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL,
 review_turn_id INTEGER NOT NULL, question TEXT NOT NULL,
 choice_index INTEGER, choice_label TEXT, choice_text TEXT, decided INTEGER NOT NULL,
 context TEXT NOT NULL, message_at TEXT NOT NULL, attachments INTEGER NOT NULL,
 choice_use TEXT
);`

// addChatAnswerChoiceUseColumn leaves the answers already stored without a
// value: they keep the decided they were recorded with.
func addChatAnswerChoiceUseColumn(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_chat_answer")
	if err != nil || !present {
		return err
	}
	var has bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_table_info('sp_work_chat_answer') WHERE name='choice_use')").Scan(&has); err != nil || has {
		return err
	}
	_, err = tx.ExecContext(ctx, "ALTER TABLE sp_work_chat_answer ADD COLUMN choice_use TEXT")
	return err
}

type chatAnswerArgs struct {
	TaskID       string `json:"task_id"`
	ReviewTurnID int64  `json:"review_turn_id"`
	Question     string `json:"question"`
	Message      string `json:"message"`
	Choice       *int   `json:"choice"`
	ChoiceUse    string `json:"choice_use"`
	Context      string `json:"context"`
}

// chatAnswer is one message bound to the question it answers.
type chatAnswer struct {
	args    chatAnswerArgs
	message personMessage
}

// chatAnswerRecord is what a reader of the turn gets beside the person's words.
type chatAnswerRecord struct {
	TurnID       int64   `json:"turn_id"`
	ReviewTurnID int64   `json:"review_turn_id"`
	Question     string  `json:"question"`
	Choice       *int    `json:"choice,omitempty"`
	ChoiceLabel  *string `json:"choice_label,omitempty"`
	ChoiceText   *string `json:"choice_request_text,omitempty"`
	// ChoiceUse is the caller's reading. Absent beside a choice on an answer
	// stored before callers said it.
	ChoiceUse *string `json:"choice_use,omitempty"`
	// Decided is whether the person took that choice as offered. False beside a
	// choice means they did not: their words are the answer.
	Decided     bool   `json:"decided"`
	Context     string `json:"context,omitempty"`
	MessageAt   string `json:"message_at"`
	Attachments int    `json:"attachments,omitempty"`
}

func chatAnswerDefinition() map[string]any {
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	return map[string]any{
		"name": chatAnswerTool,
		"description": "Submits a message the person already sent in this chat as their answer to one task's open review, exactly as if they had sent it on the review screen: " +
			"their words become the task's next turn and the task moves from review to planned in one transaction. It works on any task in review and needs no selection (" + directClaimTool + "). " +
			"Call it only when the person has clearly answered that question and the task is named or is the only one they can mean. " +
			"Do not call it for a question back to you, a draft they are still weighing, words quoted from someone else, or when two reviews could be meant — ask them instead. You never answer for them. " +
			"The platform stores its own copy of the whole message, not your text, and refuses a message it did not receive, one it cannot prove the person sent (sender_not_proven: ask them to answer on the review screen), one sent before the review opened, and a review that has been answered or replaced. " +
			"It is not an approval: merges, tool approvals and commit statuses keep their own procedures. " +
			"handoff says who continues, once: " + answerHandoffDirect + " (you hold this task — end this reply, and the platform's direct event brings the answer back to you), " +
			answerHandoffMonitor + " (the monitor was told; do not also " + laneAskTool + "), or " + answerHandoffRound + " (the monitor's next round reads it). " +
			"Calling it again for the same message and review returns the same turn with replayed true.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id":        str("The task in review."),
			"review_turn_id": map[string]any{"type": "integer", "minimum": 1, "description": "latest_turn.id from task_get: the turn whose question they answered."},
			"question":       str("That turn's question, verbatim. A review replaced since you read it is refused."),
			"message":        str("The person's whole message, verbatim. Do not shorten it to the part you consider the answer — a correction after a choice is part of the answer."),
			"choice": map[string]any{"type": "integer", "minimum": 1, "maximum": workChoiceMax,
				"description": "The offered choice their message refers to, counted from 1 in the order of latest_turn.choices. Needs choice_use. Omit both when they answered in their own words and referred to none."},
			"choice_use": map[string]any{"type": "string", "enum": choiceUses,
				"description": "What their message did with that choice. You judge it from the conversation; the platform records it as given and does not check it against their wording. " +
					choiceSelected + ": they took the choice exactly as offered, however they put it (\"1\", \"1번으로 해줘\", its full text, or a plain yes to the one choice you had just put to them) — recorded as their decision, with the choice's own action if it declares one. " +
					choiceChanged + ": they took it with a condition, an exception or a correction, in words or in an attachment. " +
					choiceMentioned + ": they referred to it without taking it. " +
					"The last two record no decision and their words stand. If you cannot tell whether they took it as offered, ask them before submitting."},
			"context": str(fmt.Sprintf("What a reader who did not see this chat needs in order to understand the message, such as what \"that\" refers to (at most %d characters). Kept beside their words as your note, never as theirs.", chatAnswerContextMax)),
		}, "required": []string{"task_id", "review_turn_id", "question", "message"}, "additionalProperties": false},
	}
}

func (a chatAnswerArgs) validate() error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	switch {
	case !workID.MatchString(a.TaskID):
		return bad("task_id must be 1..128 letters, digits, _ or -")
	case a.ReviewTurnID < 1 || a.ReviewTurnID > requestSafeInt:
		return bad("review_turn_id must be the turn that asks the question")
	case strings.TrimSpace(a.Question) == "":
		return bad("question must repeat the open review's question")
	case strings.TrimSpace(a.Message) == "":
		return bad("message must be the person's whole message")
	case a.Choice != nil && *a.Choice < 1:
		return bad("choice is counted from 1")
	case a.Choice != nil && !slices.Contains(choiceUses, a.ChoiceUse):
		return bad("choice needs choice_use, one of " + strings.Join(choiceUses, ", ") +
			": a choice number alone does not say whether the person took it as offered. Nothing was stored — call again with it")
	case a.Choice == nil && a.ChoiceUse != "":
		return bad("choice_use needs the choice it is about")
	case len(a.Context) > chatAnswerContextMax:
		return bad(fmt.Sprintf("context must be at most %d characters", chatAnswerContextMax))
	}
	return nil
}

func (s *managerWorkDB) callChatAnswer(ctx context.Context, caller workCaller, raw json.RawMessage) (any, *jsonRPCError) {
	if caller.lane == laneMonitor {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: chatAnswerTool +
			" is the parent lane's: it submits what the person said in their own chat, and nobody speaks to you there"}
	}
	var args chatAnswerArgs
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&args); err != nil {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: chatAnswerTool + ": " + err.Error()}
	}
	refuse := func(err error) (any, *jsonRPCError) {
		var known workError
		if !errors.As(err, &known) {
			s.logger.Info("chat review answer could not be stored", "err", err)
			known = workError{"storage_error", "the answer could not be stored; whether it committed is unknown — call again with the same arguments to find out"}
		}
		return managerWorkDBToolResult(known, true), nil
	}
	if err := args.validate(); err != nil {
		return refuse(err)
	}
	ctx, cancel := context.WithTimeout(ctx, managerWorkDBCallTimeout)
	defer cancel()
	received, err := s.parentAgent.personMessages(ctx)
	if err != nil {
		s.logger.Info("the parent lane's messages could not be read", "err", err)
		return refuse(workFail("messages_unavailable", "the messages this chat received could not be read, so nothing was stored — try again"))
	}
	message, ok := matchPersonMessage(received, args.Message)
	if ok && !message.FromPerson {
		return refuse(workFail("sender_not_proven", "this chat received that text, but not provably from the person — another session, a schedule or an unidentified caller wrote it — so nothing was stored. "+
			"Do not retry and do not treat it as their decision: ask them to answer on the task's review screen in the app"))
	}
	if !ok {
		return managerWorkDBToolResult(map[string]any{
			"code": "message_not_found",
			"error": "no message this chat received is exactly that text, so nothing was stored. Send one of recent_messages whole and unchanged. " +
				"A message from before this session restarted can no longer be confirmed: ask the person to say it again or to answer on the review screen",
			"recent_messages": recentPersonMessages(received),
		}, true), nil
	}
	outcome, err := s.storeReviewAnswerFrom(ctx, reviewAnswerBody{
		// The id is the message and the review it answers, so a repeated call
		// is a replay whatever the caller remembers of the first one.
		ID:     "chat-" + receiptDigest(args.TaskID, args.ReviewTurnID, message.ID),
		TaskID: args.TaskID, Text: message.Text, Author: chatAnswerAuthor,
	}, &chatAnswer{args: args, message: message}, workClock())
	if err != nil {
		var known workError
		if errors.As(err, &known) && known.Code == "not_in_review" {
			err = workFail("not_in_review", "this task is not waiting on a review answer now, so nothing was stored — it may already have been answered, "+
				"here or on the review screen. Read it again and tell the person what it shows")
		}
		return refuse(err)
	}
	return managerWorkDBToolResult(map[string]any{
		"turn": outcome.turn, "status": outcome.status, "replayed": outcome.replayed,
		"handoff": outcome.handoff, "answer": outcome.chat,
	}, false), nil
}

func (a *agentLoopbackClient) personMessages(ctx context.Context) ([]personMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base+agentPersonMessagesPath, nil)
	if err != nil {
		return nil, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agent person messages: %d", resp.StatusCode)
	}
	var page struct {
		Messages []personMessage `json:"messages"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 2*personMessagesKept*workTurnTextMax*2)).Decode(&page)
	return page.Messages, err
}

func sameWords(a, b string) bool {
	fold := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
	return fold(a) == fold(b)
}

// matchPersonMessage finds the latest message that is the given text and
// nothing else, the person's own before one that somebody else sent. Part of a message is not accepted: "2번" out of "2번은 왜
// 필요한가요?" would turn a question into an answer.
func matchPersonMessage(received []personMessage, text string) (personMessage, bool) {
	for _, fromPerson := range []bool{true, false} {
		for i := len(received) - 1; i >= 0; i-- {
			if received[i].FromPerson == fromPerson && sameWords(received[i].Text, text) {
				return received[i], true
			}
		}
	}
	return personMessage{}, false
}

func recentPersonMessages(received []personMessage) []map[string]any {
	received = slices.DeleteFunc(slices.Clone(received), func(m personMessage) bool { return !m.FromPerson })
	if len(received) > chatAnswerRecentMessages {
		received = received[len(received)-chatAnswerRecentMessages:]
	}
	recent := make([]map[string]any, 0, len(received))
	for _, m := range received {
		entry := map[string]any{"at": m.At, "text": m.Text}
		if utf8.RuneCountInString(m.Text) > chatAnswerRecentRunes {
			entry["text"], entry["truncated"] = string([]rune(m.Text)[:chatAnswerRecentRunes]), true
		}
		recent = append(recent, entry)
	}
	return recent
}

// resolveChatAnswer checks a chat answer against the review that is open in
// this transaction and says what it chose, if it chose anything.
func resolveChatAnswer(ctx context.Context, tx *sql.Tx, task workTask, chat *chatAnswer) (*chatAnswerRecord, *workChoice, error) {
	shown, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return nil, nil, err
	}
	_, current, err := workDecisionTail(ctx, tx, shown)
	if err != nil {
		return nil, nil, err
	}
	open, found, err := readOpenReviewSubject(ctx, tx, task.ID)
	if err != nil {
		return nil, nil, err
	}
	if !found || current == nil || current.Question == nil {
		return nil, nil, workFail("no_open_question", "this task is in review but shows no question, so a message cannot be matched to one — "+
			"ask the person to answer on the review screen")
	}
	if current.ID != chat.args.ReviewTurnID || !sameWords(*current.Question, chat.args.Question) {
		return nil, nil, workFail("stale_review", "the open review is not the one you named — read the task again. "+
			"If its question changed after the person answered, show them the current one instead of submitting the old answer")
	}
	if openedAt, _ := open["opened_at"].(string); chat.message.At < openedAt {
		return nil, nil, workFail("stale_review", "that message was sent before this review was opened, so it cannot be an answer to it")
	}
	record := &chatAnswerRecord{ReviewTurnID: current.ID, Question: *current.Question,
		Context: strings.TrimSpace(chat.args.Context), MessageAt: chat.message.At, Attachments: chat.message.Attachments}
	if chat.args.Choice == nil {
		return record, nil, nil
	}
	n := *chat.args.Choice
	if n > len(current.Choices) {
		return nil, nil, workFail("invalid_argument", fmt.Sprintf("the open review offers %d choices", len(current.Choices)))
	}
	offered := current.Choices[n-1]
	record.Choice, record.ChoiceLabel, record.ChoiceText = &n, &offered.Label, &offered.RequestText
	record.ChoiceUse = &chat.args.ChoiceUse
	record.Decided = chat.args.ChoiceUse == choiceSelected
	return record, &offered, nil
}

func insertChatAnswer(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, r *chatAnswerRecord) error {
	r.TurnID = turnID
	_, err := tx.ExecContext(ctx, `INSERT INTO sp_work_chat_answer
	 (turn_id,task_id,review_turn_id,question,choice_index,choice_label,choice_text,decided,context,message_at,attachments,choice_use)
	 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		turnID, taskID, r.ReviewTurnID, r.Question, r.Choice, r.ChoiceLabel, r.ChoiceText, r.Decided, r.Context, r.MessageAt, r.Attachments, r.ChoiceUse)
	return err
}

// readChatAnswers returns the chat answers among turns first..last of a task.
func readChatAnswers(ctx context.Context, tx *sql.Tx, taskID string, first, last int64) ([]chatAnswerRecord, error) {
	rows, err := tx.QueryContext(ctx, `SELECT turn_id,review_turn_id,question,choice_index,choice_label,choice_text,decided,context,message_at,attachments,choice_use
	 FROM sp_work_chat_answer WHERE task_id=? AND turn_id BETWEEN ? AND ? ORDER BY turn_id`, taskID, first, last)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []chatAnswerRecord
	for rows.Next() {
		var r chatAnswerRecord
		if err := rows.Scan(&r.TurnID, &r.ReviewTurnID, &r.Question, &r.Choice, &r.ChoiceLabel, &r.ChoiceText,
			&r.Decided, &r.Context, &r.MessageAt, &r.Attachments, &r.ChoiceUse); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}
