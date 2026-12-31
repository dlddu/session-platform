package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// A person answers an open review with a question of their own. The monitor
// explains it, and the decision the review asked for is still theirs. These run
// through the doors that carry it in a pod: the app's review answer route and
// task page, and the monitor lane's MCP address.

const askedWhatItIs = "#552가 뭐야?"

type returnFixture struct {
	t       *testing.T
	s       *managerWorkDB
	h       http.Handler
	monitor workCaller
	id      string
	asked   int64
}

func newReturnFixture(t *testing.T, id string) returnFixture {
	t.Helper()
	s, _, monitor := newLaneTestDB(t)
	f := returnFixture{t: t, s: s, h: workViewHandler(t, s), monitor: monitor, id: id}
	newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
	f.asked = int64(openOneReview(t, s, id, "ask", repoApproval())["review"].(map[string]any)["turn_id"].(float64))
	return f
}

func (f returnFixture) read() map[string]any {
	f.t.Helper()
	return mustWork(f.t, f.s, "task_get", map[string]any{"id": f.id})
}

func (f returnFixture) lane(name string, args map[string]any) (map[string]any, string) {
	f.t.Helper()
	fillWorkCASArgs(f.t, f.s, name, args)
	reply, refused := laneTool(f.t, f.s, f.monitor, name, args)
	if refused != "" {
		f.t.Fatalf("%s did not reach the tool: %s", name, refused)
	}
	code, _ := reply["code"].(string)
	return reply, code
}

// submit answers the review the way the app does and returns the stored turn.
func (f returnFixture) submit(key, text string, choice *int64) int64 {
	f.t.Helper()
	if code := submitReviewAnswer(f.t, f.h, key, f.id, text, choice); code != http.StatusCreated {
		f.t.Fatalf("submitting %q = %d", text, code)
	}
	if got := taskStatusOf(f.t, f.s, f.id); got != workStatusPlanned {
		f.t.Fatalf("a submitted answer left the task at %q", got)
	}
	return workRow(f.t, f.s, "SELECT max(id) AS n FROM sp_work_turns WHERE task_id=?", f.id)["n"].(int64)
}

// explain hands the person's question to a worker and collects the answer.
func (f returnFixture) explain(tag string, turn int64) {
	f.t.Helper()
	answerWorkTurn(f.t, f.s, f.id, tag, turn, takeTaskTurn(f.t, f.s, f.id, tag, turn, "사용자의 물음에 답한다"))
}

func (f returnFixture) returnArgs(key string, inquiry int64) map[string]any {
	f.t.Helper()
	state := f.read()
	return map[string]any{"task_id": f.id, "request_id": key, "inquiry_turn_id": inquiry,
		"undecided":        "읽기 권한을 더할지. 사용자는 #552가 무엇인지만 물었다",
		"expected_version": state["task"].(map[string]any)["version"], "expected_turn_version": state["turn_version"],
		"expected_book_version": state["book_version"]}
}

// card is what the app's task page shows for this task.
func (f returnFixture) card() (status string, turn int64, question string, choices int) {
	f.t.Helper()
	var page struct {
		Tasks []struct {
			Task       struct{ ID, Status string }
			LatestTurn struct {
				ID       int64
				Question *string
				Choices  []workChoice
			} `json:"latest_turn"`
		}
	}
	if err := json.Unmarshal(workViewGet(f.t, f.h, managerWorkDBWorkTasksPath, "limit=100").Body.Bytes(), &page); err != nil {
		f.t.Fatal(err)
	}
	for _, row := range page.Tasks {
		if row.Task.ID == f.id {
			if row.LatestTurn.Question != nil {
				question = *row.LatestTurn.Question
			}
			return row.Task.Status, row.LatestTurn.ID, question, len(row.LatestTurn.Choices)
		}
	}
	f.t.Fatalf("task %s is not on the page", f.id)
	return
}

func (f returnFixture) wantShown(when string) {
	f.t.Helper()
	status, turn, question, choices := f.card()
	if status != workStatusReview || turn != f.asked || question != repoApproval()["question"] || choices != 2 {
		f.t.Fatalf("%s: the app shows status=%s turn=%d question=%q choices=%d, want the review asked on turn %d", when, status, turn, question, choices, f.asked)
	}
}

// wantRefused checks a refusal moved nothing a reader or a writer holds.
func (f returnFixture) wantRefused(why string, args map[string]any) {
	f.t.Helper()
	snapshot := func() []any {
		return []any{f.read(), apiTurnsFor(f.t, f.h, f.id), workRow(f.t, f.s, "SELECT count(*) AS n FROM sp_work_review_return"),
			workRow(f.t, f.s, "SELECT count(*) AS n FROM sp_work_write_replies")}
	}
	before := snapshot()
	reply, code := f.lane("task_review_return", args)
	if code != "conflict" || !strings.Contains(reply["error"].(string), why) || !reflect.DeepEqual(before, snapshot()) {
		f.t.Fatalf("want a conflict about %q that writes nothing, got %q %v", why, code, reply)
	}
}

func TestAReviewAnsweredWithAQuestionIsShownAgain(t *testing.T) {
	f := newReturnFixture(t, "task-552")
	inquiry := f.submit("q", askedWhatItIs, nil)
	f.explain("explain", inquiry)

	// Where this used to end: every call that names the review leaves it off
	// the card, and the first of them reads like success.
	tv, bv := taskGuardsOf(t, f.s, f.id)
	reopened, code := f.lane(taskReviewOpenTool, map[string]any{"task_id": f.id, "request_id": "again", "turn_id": inquiry,
		"expected_version": taskVersionOf(t, f.s, f.id), "expected_turn_version": tv, "expected_book_version": bv, "review": repoApproval()})
	if status, _, question, _ := f.card(); code != "" || reopened["already_open"] != true || status != workStatusPlanned || question != "" {
		t.Fatalf("reopening the same subject: %q %v, card %s %q", code, reopened, status, question)
	}
	if note, _ := reopened["not_shown"].(string); !strings.Contains(note, "task_review_return") {
		t.Errorf("already_open does not say the person is not being shown it: %v", reopened)
	}

	turns := apiTurnsFor(t, f.h, f.id).Turns
	opened := reviewDetailsOf(t, f.s, f.id)[workReviewKey]
	args := f.returnArgs("return", inquiry)
	first, code := f.lane("task_review_return", args)
	if code != "" || first["already_shown"] != false {
		t.Fatalf("returning the review: %q %v", code, first)
	}
	f.wantShown("after the explanation")
	if got := apiTurnsFor(t, f.h, f.id).Turns; !reflect.DeepEqual(got, turns) {
		t.Fatalf("the exchange changed: %+v", got)
	}
	if got := reviewDetailsOf(t, f.s, f.id)[workReviewKey]; !reflect.DeepEqual(got, opened) {
		t.Fatalf("the review record changed: %v, was %v", got, opened)
	}
	if n := workRow(t, f.s, "SELECT count(*) AS n FROM sp_work_review_subject WHERE task_id=?", f.id)["n"]; n != int64(1) {
		t.Fatalf("%v reviews are recorded, want the one", n)
	}

	// The same event again, retried and re-sent, is not another showing.
	version := taskVersionOf(t, f.s, f.id)
	if replay, code := f.lane("task_review_return", args); code != "" || !reflect.DeepEqual(replay, first) {
		t.Fatalf("replay = %q %v", code, replay)
	}
	if again, code := f.lane("task_review_return", f.returnArgs("return-2", inquiry)); code != "" || again["already_shown"] != true {
		t.Fatalf("a second event = %q %v", code, again)
	}
	if got := taskVersionOf(t, f.s, f.id); got != version {
		t.Fatalf("a repeated event moved the task to version %v from %v", got, version)
	}

	// The person decides, on the choices they were first offered.
	text := repoApproval()["choices"].([]any)[0].(map[string]any)["request_text"].(string)
	decided := f.submit("decide", text, &f.asked)
	f.wantRefused("newest message", f.returnArgs("late", inquiry))
	if replay, code := f.lane("task_review_return", args); code != "" || !reflect.DeepEqual(replay, first) || taskStatusOf(t, f.s, f.id) != workStatusPlanned {
		t.Fatalf("a replay after the decision brought the review back: %q", code)
	}
	f.explain("decided", decided)
	_, bv = taskGuardsOf(t, f.s, f.id)
	if _, code := f.lane(taskReviewResumeTool, map[string]any{"task_id": f.id, "request_id": "resume", "expected_version": taskVersionOf(t, f.s, f.id),
		"expected_book_version": bv, "outcome": map[string]any{"evidence": "권한이 응답한다", "remaining": "대조"}}); code != "" {
		t.Fatalf("the decision could not be acted on: %q", code)
	}
	f.wantRefused("no open review", f.returnArgs("settled", decided))
}

// The shape the reported task was left in: the question was closed on its own
// turn, the explanation went on a later one, and an earlier image had already
// left the task at planned before this call or its table existed.
func TestAnEarlierImagesStrandedReviewIsRecovered(t *testing.T) {
	dir := t.TempDir()
	open := func() *managerWorkDB {
		s, err := newManagerWorkDB(dir, false, testLogger())
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	f := returnFixture{t: t, s: s, h: workViewHandler(t, s), monitor: laneCaller(laneMonitor, "run-1"), id: "task-1024"}
	newWorkTask(t, s, f.id, "create", map[string]any{"status": workStatusRunning})
	f.asked = int64(openOneReview(t, s, f.id, "ask", repoApproval())["review"].(map[string]any)["turn_id"].(float64))
	inquiry := f.submit("q", askedWhatItIs, nil)
	f.explain("collected", inquiry)
	note, _ := f.lane("turn_append", map[string]any{"task_id": f.id, "request_id": "note",
		"turn": map[string]any{"instruction": "설명을 정리한다", "explanation": "#552는 응답 시간 상한 테스트 PR이다"}})
	noted := int64(note["turn"].(map[string]any)["id"].(float64))
	workExec(t, s, "DROP TRIGGER sp_work_review_preserves_returned_offer")
	workExec(t, s, "DROP TABLE sp_work_review_return")
	s.Close()

	f.s = open()
	f.h, f.monitor = workViewHandler(t, f.s), laneCaller(laneMonitor, "run-2")
	state, _ := f.read()["open_review"].(map[string]any)
	if state["answered_turn_id"] != float64(inquiry) || state["turn_id"] != float64(f.asked) {
		t.Fatalf("task_get does not say which answer the open review waits behind: %v", state)
	}
	args := f.returnArgs("recover", inquiry)
	args["explanation_turn_id"] = noted
	f.wantRefused("has not ended", args)
	if _, code := f.lane("turn_patch", map[string]any{"task_id": f.id, "turn_id": noted, "request_id": "close-note",
		"turn": map[string]any{"ended_at": "2026-12-29T00:00:00Z"}}); code != "" {
		t.Fatalf("closing the note: %s", code)
	}
	args = f.returnArgs("recover-2", inquiry)
	args["explanation_turn_id"] = noted
	if reply, code := f.lane("task_review_return", args); code != "" {
		t.Fatalf("recovering: %s %v", code, reply)
	}
	f.wantShown("after recovery")
	f.s.Close()

	f.s = open()
	defer f.s.Close()
	f.h = workViewHandler(t, f.s)
	f.wantShown("after another restart")
	returns := f.read()["open_review"].(map[string]any)["returns"].([]any)
	if len(returns) != 1 || returns[0].(map[string]any)["explanation_turn_id"] != float64(noted) {
		t.Fatalf("the return is not on record: %v", returns)
	}
	// Asking again after the explanation is one more round of the same review.
	second := f.submit("q2", "그럼 상한은 얼마야?", nil)
	f.wantRefused("newest message", f.returnArgs("stale", inquiry))
	f.explain("second", second)
	if reply, code := f.lane("task_review_return", f.returnArgs("return-2", second)); code != "" {
		t.Fatalf("second round: %s %v", code, reply)
	}
	f.wantShown("after the second question")
}

func TestALateExplanationDoesNotReviveASettledReview(t *testing.T) {
	t.Run("a recorded decision", func(t *testing.T) {
		s, _, monitor := newLaneTestDB(t)
		f := returnFixture{t: t, s: s, h: workViewHandler(t, s), monitor: monitor, id: "task-pick"}
		newWorkTask(t, s, f.id, "create", map[string]any{"status": workStatusRunning})
		f.asked = openResultReview(t, s, f.id, "result")
		picked := submitResultChoice(t, s, f.id, "pick", f.asked)
		f.explain("pick", picked.ID)
		f.wantRefused("review is answered", f.returnArgs("r", picked.ID))
	})
	t.Run("a newer instruction from the chat", func(t *testing.T) {
		f := newReturnFixture(t, "task-told")
		inquiry := f.submit("q", askedWhatItIs, nil)
		f.explain("explain", inquiry)
		if _, code := f.lane("turn_append", map[string]any{"task_id": f.id, "request_id": "told",
			"turn": map[string]any{"request": "수정해줘"}}); code != "" {
			t.Fatal(code)
		}
		f.wantRefused("came after that question", f.returnArgs("r", inquiry))
	})
	t.Run("work under way", func(t *testing.T) {
		f := newReturnFixture(t, "task-busy")
		inquiry := f.submit("q", askedWhatItIs, nil)
		f.wantRefused("has not ended", f.returnArgs("open", inquiry))
		f.explain("explain", inquiry)
		if _, code := f.lane("turn_append", map[string]any{"task_id": f.id, "request_id": "work",
			"turn": map[string]any{"instruction": "이어서 확인한다"}}); code != "" {
			t.Fatal(code)
		}
		f.wantRefused("has not ended", f.returnArgs("busy", inquiry))
	})
	t.Run("no explanation written", func(t *testing.T) {
		f := newReturnFixture(t, "task-mute")
		inquiry := f.submit("q", askedWhatItIs, nil)
		workExec(t, f.s, "UPDATE sp_work_turns SET ended_at='2026-12-29T00:00:00Z' WHERE id=?", inquiry)
		f.wantRefused("no response or explanation", f.returnArgs("r", inquiry))
	})
	t.Run("nothing answered, and stale reads", func(t *testing.T) {
		f := newReturnFixture(t, "task-stale")
		f.wantRefused("already at review", f.returnArgs("early", f.asked))
		inquiry := f.submit("q", askedWhatItIs, nil)
		old := f.returnArgs("old", inquiry)
		f.explain("explain", inquiry)
		f.wantRefused("expected_turn_version", old)
	})
}

// The person can answer the moment the review is back, while the monitor
// re-sends the same event. Whichever is first, the answer stands.
func TestAnAnswerRacingTheSameReturnStands(t *testing.T) {
	f := newReturnFixture(t, "task-race")
	inquiry := f.submit("q", askedWhatItIs, nil)
	f.explain("explain", inquiry)
	if reply, code := f.lane("task_review_return", f.returnArgs("return", inquiry)); code != "" {
		t.Fatalf("%s %v", code, reply)
	}
	again := f.returnArgs("return-again", inquiry)
	start, done := make(chan struct{}), make(chan string, 1)
	go func() {
		<-start
		reply, _ := laneTool(t, f.s, f.monitor, "task_review_return", again)
		code, _ := reply["code"].(string)
		done <- code
	}()
	close(start)
	answer := submitReviewAnswer(t, f.h, "decide", f.id, "수정해줘", nil)
	if code := <-done; answer != http.StatusCreated || (code != "" && code != "conflict") || taskStatusOf(t, f.s, f.id) != workStatusPlanned {
		t.Fatalf("answer=%d return=%q status=%s", answer, code, taskStatusOf(t, f.s, f.id))
	}
}

// The choices have one copy, on the turn. They stay there while the review is
// open, answered or not.
func TestTheOpenReviewKeepsItsQuestionThroughAReturn(t *testing.T) {
	f := newReturnFixture(t, "task-keep")
	clearing := func(key string) {
		t.Helper()
		if _, code := f.lane("turn_patch", map[string]any{"task_id": f.id, "turn_id": f.asked, "request_id": key,
			"turn": map[string]any{"question": nil, "choices": []any{}}}); code != "conflict" {
			t.Fatalf("%s: clearing the open question = %q", key, code)
		}
	}
	inquiry := f.submit("q", askedWhatItIs, nil)
	clearing("answered")
	f.explain("explain", inquiry)
	if reply, code := f.lane("task_review_return", f.returnArgs("return", inquiry)); code != "" {
		t.Fatalf("%s %v", code, reply)
	}
	clearing("returned")
	db, err := f.s.handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE sp_work_turns SET choices='[]' WHERE id=?", f.asked); err == nil {
		t.Fatal("the database let the shown choices go")
	}
	f.wantShown("after the refused writes")
}

// While the parent holds the task, showing the review again is the parent's.
func TestTheHoldingLaneReturnsTheReview(t *testing.T) {
	s, parent, monitor := newLaneTestDB(t)
	f := returnFixture{t: t, s: s, h: workViewHandler(t, s), monitor: monitor, id: "task-held"}
	newWorkTask(t, s, f.id, "create", map[string]any{"status": workStatusRunning})
	f.asked = int64(openOneReview(t, s, f.id, "ask", repoApproval())["review"].(map[string]any)["turn_id"].(float64))
	inquiry := f.submit("q", askedWhatItIs, nil)
	f.explain("explain", inquiry)
	if _, code := directWork(t, s, parent, "task_review_return", f.returnArgs("unheld", inquiry)); code == "" {
		t.Fatal("a parent that holds nothing returned the review")
	}
	mustDirectWork(t, s, parent, directClaimTool, claimArgs(f.id, "claim", "sel-1", int64(taskVersionOf(t, s, f.id))))
	if _, code := directWork(t, s, monitor, "task_review_return", f.returnArgs("monitor", inquiry)); code == "" {
		t.Fatal("the monitor wrote a task the parent holds")
	}
	mustDirectWork(t, s, parent, "task_review_return", f.returnArgs("held", inquiry))
	f.wantShown("returned by the holder")
}

// A question back and the decision after it can both be said in the parent
// chat, and the review between them is the one the app shows.
func TestAReviewReturnedAfterAChatQuestionTakesTheChatDecision(t *testing.T) {
	const id, asked, decided = "task-chat", "2번이면 언제부터 적용돼?", "2번"
	c := newChatSlot(t)
	question := with(c.review(id), "message", asked)
	c.say(asked)
	stored := mcpCall(t, c.mcp, chatAnswerTool, question)
	if stored["status"] != workStatusPlanned {
		t.Fatalf("the question back = %v", stored)
	}
	inquiry := int64(stored["turn"].(map[string]any)["id"].(float64))
	f := returnFixture{t: t, s: c.db, h: workViewHandler(t, c.db), monitor: laneCaller(laneMonitor, "monitor-run-1"), id: id}
	f.explain("explain", inquiry)
	if reply, code := f.lane(taskReviewReturnTool, f.returnArgs("return", inquiry)); code != "" || reply["already_shown"] != false {
		t.Fatalf("returning after a chat question: %q %v", code, reply)
	}

	shown := mcpCall(t, c.mcp, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	if shown["id"] != question["review_turn_id"] || shown["question"] != question["question"] {
		t.Fatalf("the parent reads %v, want the review it asked about", shown)
	}
	turns := taskTurnCount(t, c.db, id)
	if again := mcpCall(t, c.mcp, chatAnswerTool, question); again["replayed"] != true || taskTurnCount(t, c.db, id) != turns ||
		taskStatusOf(t, c.db, id) != workStatusReview {
		t.Fatalf("the earlier question sent again = %v", again)
	}

	c.say(decided)
	answer := mcpCall(t, c.mcp, chatAnswerTool, with(question, "message", decided, "choice", 2))
	if answer["status"] != workStatusPlanned || answer["answer"].(map[string]any)["decided"] != true || c.decisions(id) != 1 {
		t.Fatalf("the decision = %v", answer)
	}
	decision := int64(answer["turn"].(map[string]any)["id"].(float64))
	f.explain("late", decision)
	f.wantRefused("decides", f.returnArgs("late-1", decision))
	f.wantRefused("newest message", f.returnArgs("late-2", inquiry))
}
