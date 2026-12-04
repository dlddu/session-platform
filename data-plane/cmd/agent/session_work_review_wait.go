// Why a task at `review` is waiting, whose turn it is, and — when it is the
// person's — the question they can answer on the spot.
//
// What this fixes. `review` is the one status a person's judgement puts a task
// in (AC-N13, session_work_review.go), and the classification beside it
// explains exactly one kind of row: a legacy `blocked` byte, resolved from
// evidence, with `stored_status`/`status_basis` travelling alongside so nobody
// takes the resolution on trust.
//
// A row this image wrote as `review` got none of that. `resolveWorkStatus`
// returns early for it — its status *is* the answer — so the answer carries no
// basis. For a task that also has no open `details.review` and no question on
// an open turn, that leaves a detail screen showing the word `review` and
// nothing else: no question, no reason it is parked, no indication whose move
// is next. The person cannot tell "you have a decision to make" from "a machine
// is still running" from "this stopped and nobody noticed", and those three want
// three different things from them.
//
// The second half of the problem is why a bare `review` row cannot simply be
// asked a question the ordinary way. The official ask puts the question on a
// turn, and it refuses a turn that has ended; `turn_append` refuses a new turn
// on a task in review (session_work_review.go, session_work_tools.go). A task
// whose last exchange is closed therefore has nowhere to put a question — the
// product could record that a decision was needed, but not present one. So the
// question lives on the record instead, beside the reason, and the screen reads
// it from there.
//
// What this is not. It is a projection, not a transition. The status byte is
// untouched and the way out of review is unchanged: the person's own submitted
// request, which arrives on the request route rather than through a tool. The
// choices are what choices have always been — sentences offered, which fill the
// request box and become the person's request only when they send one (AC-N8).
// Free text is never taken away, and nothing here writes words on their behalf.
// An answer that said `running` on a row somebody put at `review` would be this
// code overturning a recorded judgement, which is the opposite of explaining it.
//
// That is also why `details.review_wait` is read for display and never for the
// status, while `details.technical_wait` keeps its existing meaning exactly:
// `technical_wait` is the one statement that resolves a *legacy* `blocked` byte
// to `running`, because that byte was ambiguous and something had to decide it.
// A `review` byte is not ambiguous — a judgement put it there — so the same
// statement beside it explains the wait without moving the task. The asymmetry
// is deliberate and is stated here rather than discovered later.
//
// Nothing is interpreted. A record that is not an object, or that does not name
// what its kind has to name, is reported rather than guessed at — the rule the
// cancellation backfill and the technical-wait reader already follow, for the
// same reason: this reads work a person already has.
package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

const (
	// workReviewWaitKey is where a recorded wait on a task at `review` lives,
	// inside the parent's own `details` beside the task. The agreed task gains
	// no column (session_work_parent.go).
	//
	// A key of its own rather than a second meaning for workTechnicalWaitKey:
	// the two say different things, and overloading one would have changed what
	// an existing reader of technical_wait sees on rows it already reads.
	workReviewWaitKey = "review_wait"

	// What a row at `review` can be. Named for what the reader has to do about
	// it rather than for the field that said so.
	//
	// workWaitDecision: the person has a question and can answer it now. The
	// record carries that question and the sentences they may send.
	// workWaitTechnical: something that is not a person is still working, so
	// there is nothing for them to do but wait. Offering a question here would
	// be inventing a decision nobody has to make.
	// workWaitUnexplained: nothing recorded explains it — the honest answer, and
	// the one that sends somebody to look.
	workWaitDecision    = "decision"
	workWaitTechnical   = "technical"
	workWaitUnexplained = "unexplained"

	// workWaitOwnerPerson is the next owner when the next move is the person's.
	// A fixed marker rather than prose so a reader can branch on it; the words a
	// screen shows are the screen's business.
	workWaitOwnerPerson = "person"
)

// workReviewWait is why a task shown at `review` is waiting, as a reader
// outside the session gets it.
//
// Kind and Basis are always present: a projection that could not say which kind
// it found, or what decided, would be back to the bare word this exists to
// replace. Everything else is present when it was recorded and absent when it
// was not — an invented owner or deadline is worse than none, which is the rule
// readTechnicalWait already follows.
type workReviewWait struct {
	Kind string `json:"kind"`
	// Basis names the field that decided, so a reader can go and read the same
	// field. Same discipline as StatusBasis beside it.
	Basis string `json:"basis"`
	// Reason is the recorded reason, verbatim — for a decision, the preserved
	// evidence the question is asked against. Nothing here rewrites it.
	Reason string `json:"reason,omitempty"`
	// Question and Choices are the card the person answers on, present only for
	// workWaitDecision. Choices are a draft that fills the request box; the
	// submission is the ordinary request route.
	Question string       `json:"question,omitempty"`
	Choices  []workChoice `json:"choices,omitempty"`
	// NextOwner is whose move is next: workWaitOwnerPerson, or what was named.
	NextOwner string `json:"next_owner,omitempty"`
	// Route is the official way this is settled or approved. A wait without one
	// leaves the person to find the door themselves, which is the reason
	// workReviewInput requires it.
	Route string `json:"route,omitempty"`
	// Release is the stated condition that ends the wait. It is what tells a
	// wait that is progressing from one that has hung — the job `due` does for a
	// technical wait — and it is required instead of a date, because a condition
	// is a fact the recorder has and a deadline usually is not. A fabricated
	// date would read as authoritative.
	Release string `json:"release,omitempty"`
	// Due is a stated deadline, carried when there is one.
	Due string `json:"due,omitempty"`
}

// reviewWaitStatement is what one task's `details.review_wait` says: whether it
// says anything, whether what it says is the shape its kind has to be, and why
// not when it is not.
type reviewWaitStatement struct {
	present bool
	stated  bool
	why     string
	wait    workReviewWait
}

// readReviewWaitRecord reads the recorded wait beside a task.
//
// Both kinds must say why they are waiting, whose move is next, and what ends
// the wait — without those three a wait cannot be told from work that quietly
// stopped. A decision must additionally carry a question and at least one real
// sentence to send, for the reason validateReviewInput requires the same: a
// question that offers nothing leaves the person only the box they already had.
// A technical wait carrying a question is refused rather than shown, because
// "wait, there is nothing for you to do" and "answer this" cannot both be true.
func readReviewWaitRecord(details map[string]any) reviewWaitStatement {
	raw, named := details[workReviewWaitKey]
	if !named {
		return reviewWaitStatement{}
	}
	stated, isObject := raw.(map[string]any)
	if !isObject {
		return reviewWaitStatement{present: true,
			why: "is not a JSON object, so the bookkeeping states nothing either way"}
	}
	refuse := func(why string) reviewWaitStatement {
		return reviewWaitStatement{present: true, why: why}
	}
	text := func(field string) string {
		value, _ := stated[field].(string)
		return strings.TrimSpace(value)
	}
	kind := text("kind")
	switch kind {
	case workWaitDecision, workWaitTechnical:
	case "":
		return refuse("names no kind, so it cannot be told from work that stopped")
	default:
		return refuse("names a kind this image does not read (" + kind + "), so nothing acts on it")
	}
	missing := []string{}
	for _, field := range []string{"reason", "next_owner", "release"} {
		if text(field) == "" {
			missing = append(missing, field)
		}
	}
	if len(missing) != 0 {
		return refuse("names no " + strings.Join(missing, ", ") +
			", so it cannot be told from work that stopped")
	}
	wait := workReviewWait{
		Kind: kind, Reason: text("reason"), NextOwner: text("next_owner"),
		Release: text("release"), Route: text("route"), Due: text("due"),
	}
	offered, offeredAny := stated["choices"]
	question := text("question")
	if kind == workWaitTechnical {
		if question != "" || offeredAny {
			return refuse("is a technical wait that also offers the person something to answer, " +
				"and those cannot both be true")
		}
		return reviewWaitStatement{present: true, stated: true, wait: wait}
	}
	if question == "" {
		return refuse("is a decision that asks nothing, so there is nothing for the person to answer")
	}
	if isFreeInputPlaceholder(question) {
		return refuse("asks a placeholder rather than a question, so it is a question dressed as one")
	}
	if text("route") == "" {
		return refuse("is a decision that names no route, so the person is left to find the door themselves")
	}
	choices, why := decodeReviewWaitChoices(offered)
	if why != "" {
		return refuse(why)
	}
	wait.Question = question
	wait.Choices = choices
	return reviewWaitStatement{present: true, stated: true, wait: wait}
}

// decodeReviewWaitChoices reads the sentences a decision offers, under the
// bounds and the meaningfulness rule the review input already enforces. A list
// whose only offer is "write your own" offers nothing: free text is on every
// question already, so putting it in the list as the one choice is a question
// dressed as a question.
func decodeReviewWaitChoices(raw any) ([]workChoice, string) {
	listed, isList := raw.([]any)
	if !isList || len(listed) == 0 {
		return nil, "is a decision that offers no sentence the person can send, " +
			"so it leaves them only the input box they already had"
	}
	if len(listed) > workChoiceMax {
		return nil, "offers more sentences than a person picks from"
	}
	choices := make([]workChoice, 0, len(listed))
	real := 0
	for _, entry := range listed {
		fields, isObject := entry.(map[string]any)
		if !isObject {
			return nil, "offers a choice that is not a JSON object"
		}
		label, _ := fields["label"].(string)
		request, _ := fields["request_text"].(string)
		action, _ := fields["action"].(string)
		label, request = strings.TrimSpace(label), strings.TrimSpace(request)
		if label == "" || len(label) > workChoiceLabelMax {
			return nil, "offers a choice whose label is empty or too long"
		}
		if request == "" || len(request) > workChoiceTextMax {
			return nil, "offers a choice whose request_text is empty or too long"
		}
		if action != "" && !containsString(workDecisions, action) {
			return nil, "offers a choice whose action is a word nothing reads"
		}
		if !isFreeInputPlaceholder(label) && !isFreeInputPlaceholder(request) {
			real++
		}
		choices = append(choices, workChoice{Label: label, RequestText: request, Action: action})
	}
	if real == 0 {
		return nil, "offers only free input, which every question already has"
	}
	return choices, ""
}

// projectReviewWait answers why a task shown at `review` is waiting.
//
// It returns nil for anything not shown at `review`: a task that is planned,
// running, completed or cancelled is not waiting on a judgement, and attaching
// an empty wait to it would put a field on every answer that means nothing on
// most of them.
//
// The order of the cases is the judgement, and it is the order resolveWorkStatus
// uses so the two cannot drift:
//
//  1. Two recorded statements that disagree are a disagreement, not a tie to
//     break. It goes to a person.
//  2. An open review is a question the person already holds, and its own fields
//     say what they are being asked and where the door is.
//  3. A question on a turn nobody has closed is theirs to answer, whatever the
//     bookkeeping says about waits.
//  4. A recorded wait that is not the shape its kind has to be is reported as
//     unexplained, with what is wrong with it.
//  5. A recorded wait that states everything its kind needs is what it says.
//  6. A stated technical wait beside a `review` byte explains the wait without
//     moving the task (see the file comment on the asymmetry).
//  7. Silence is the ambiguous case and goes to a person. No question is
//     invented for it and nothing is resumed on the strength of a row that
//     explains nothing.
func projectReviewWait(
	ctx context.Context, tx *sql.Tx, answer workTaskAnswer,
) (*workReviewWait, error) {
	if answer.Status != workStatusReview {
		return nil, nil
	}
	unexplained := func(basis string) *workReviewWait {
		return &workReviewWait{Kind: workWaitUnexplained, Basis: basis, NextOwner: workWaitOwnerPerson}
	}
	details, err := readReviewDetails(ctx, tx, answer.ID)
	if errors.Is(err, errUnparseableBook) {
		return unexplained("details is not readable JSON, so the bookkeeping states nothing either way"), nil
	}
	if err != nil {
		return nil, err
	}
	open, reviewOpen := openReviewOf(details)
	recorded := readReviewWaitRecord(details)
	technical := readTechnicalWait(details)
	asked, err := taskHasOpenQuestion(ctx, tx, answer.ID)
	if err != nil {
		return nil, err
	}
	switch {
	case reviewOpen && (recorded.present || technical.present):
		return unexplained("details." + workReviewKey + " and a recorded wait disagree, " +
			"and a disagreement is for a person to settle"), nil
	case recorded.present && technical.present:
		return unexplained("details." + workReviewWaitKey + " and details." + workTechnicalWaitKey +
			" disagree, and a disagreement is for a person to settle"), nil
	case reviewOpen:
		field := func(name string) string {
			value, _ := open[name].(string)
			return strings.TrimSpace(value)
		}
		return &workReviewWait{Kind: workWaitDecision, Basis: "details." + workReviewKey,
			Question: field("question"), Reason: field("basis"), Route: field("route"),
			NextOwner: workWaitOwnerPerson}, nil
	case asked:
		return &workReviewWait{Kind: workWaitDecision, Basis: "a question on an open turn",
			NextOwner: workWaitOwnerPerson}, nil
	case recorded.present && !recorded.stated:
		return unexplained("details." + workReviewWaitKey + " " + recorded.why), nil
	case recorded.stated:
		wait := recorded.wait
		wait.Basis = "details." + workReviewWaitKey
		return &wait, nil
	case technical.present && !technical.stated:
		return unexplained("details." + workTechnicalWaitKey + " " + technical.why), nil
	case technical.stated:
		field := func(name string) string {
			record, _ := details[workTechnicalWaitKey].(map[string]any)
			value, _ := record[name].(string)
			return strings.TrimSpace(value)
		}
		return &workReviewWait{Kind: workWaitTechnical, Basis: "details." + workTechnicalWaitKey,
			NextOwner: field("owner"), Due: field("due")}, nil
	}
	return unexplained("no recorded basis"), nil
}
