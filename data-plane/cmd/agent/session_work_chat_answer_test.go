package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The words of the case this path was written for: the second choice, with the
// part of it that holds deliveries back replaced.
const (
	chatAnswerCorrection = "2번. 차라리 중복 발송 허용하는 걸로. 알림 중복 전송한다고 문제가 생기진 않으니까"
	chatAnswerHeldChoice = "현행 권한을 유지하고, 발송 이력을 알 수 없으면 발송을 보류해 주세요"
	chatAnswerQuestion   = "알림 권한과 이력 불명 시 발송을 어떻게 할까요?"
)

// chatSlot is a manager pod: the real database behind the real sidecar, the
// real lane pair behind the real agent routes, and a stub monitor lane that
// only counts what it was told.
type chatSlot struct {
	t       *testing.T
	db      *managerWorkDB
	sidecar *httptest.Server
	lane    *stubLane
	parent  *claudeWorkload
	runner  *lanePairRunner
	agent   *httptest.Server
	mcp     string
}

const testOutsideHeader = "X-Test-Outside"

func newChatSlot(t *testing.T) *chatSlot {
	t.Helper()
	db, sidecar, lane := newNoticeTestSlot(t)
	runner := &lanePairRunner{}
	parent, monitor, _ := newLanePairTestServer(t, runner)
	runner.monitorDir = monitor.stateDir
	parent.now = time.Now
	inner := routes(testLogger(), &agent{claude: parent, monitor: monitor})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(testOutsideHeader) != "" {
			// The control plane is another pod; a test client is not.
			r.RemoteAddr = "203.0.113.7:4000"
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	client, err := newAgentLoopbackClient(srv.URL, true)
	if err != nil {
		t.Fatal(err)
	}
	db.parentAgent = client
	mcp, err := managerWorkDBLaneMCPURL(sidecar.URL+managerWorkDBMCPPath, laneParent, "parent-run-1")
	if err != nil {
		t.Fatal(err)
	}
	return &chatSlot{t: t, db: db, sidecar: sidecar, lane: lane, parent: parent, runner: runner, agent: srv, mcp: mcp}
}

// Who a write to the parent lane is from, as the headers it arrives with.
var (
	fromPersonsApp   = []string{testOutsideHeader, personMessageHeader}
	fromOtherSession = []string{testOutsideHeader}
	fromInsidePod    = []string{}
	forgedInThisPod  = []string{personMessageHeader}
)

func chatWrite(url, text string, from []string) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, url+"/write", strings.NewReader(text))
	for _, header := range from {
		req.Header.Set(header, "true")
	}
	return req
}

// write puts one prompt into the parent lane and waits for the turn it started.
func (c *chatSlot) write(text string, from []string) {
	c.t.Helper()
	req := chatWrite(c.agent.URL, text, from)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		c.t.Fatalf("write = %d", resp.StatusCode)
	}
	waitForIdleLane(c.t, c.parent)
}

func (c *chatSlot) say(text string) { c.t.Helper(); c.write(text, fromPersonsApp) }

// review opens the case's review on one task and returns the arguments a parent
// reads off task_get to answer it.
func (c *chatSlot) review(id string) map[string]any {
	c.t.Helper()
	noticeTestTask(c.t, c.db, id, workStatusRunning)
	monitor := laneCaller(laneMonitor, "monitor-run-1")
	snap, _ := laneTool(c.t, c.db, monitor, "task_get", map[string]any{"id": id})
	version, turnVersion, bookVersion := noticeCursors(c.t, c.db, id)
	opened, refusal := laneTool(c.t, c.db, monitor, taskReviewOpenTool, map[string]any{
		"task_id": id, "request_id": "ask-" + id, "turn_id": snap["latest_turn"].(map[string]any)["id"],
		"expected_version": version, "expected_turn_version": turnVersion, "expected_book_version": bookVersion,
		"review": map[string]any{
			// An accept names the result turn it accepts.
			"target": workResultTarget(id, int64(snap["latest_turn"].(map[string]any)["id"].(float64))), "scope": "이 작업 하나", "route": "review/manual-approval",
			"question": chatAnswerQuestion, "basis": "사용자 결정이 필요합니다",
			"choices": []any{
				map[string]any{"label": "권한 확대", "request_text": "권한을 넓혀 주세요"},
				map[string]any{"label": "현행 유지", "request_text": chatAnswerHeldChoice, "action": workDecisionAccept},
			},
		},
	})
	if refusal != "" || opened["error"] != nil {
		c.t.Fatalf("open review: %s %v", refusal, opened)
	}
	got := mcpCall(c.t, c.mcp, "task_get", map[string]any{"id": id})
	turn := got["latest_turn"].(map[string]any)
	return map[string]any{"task_id": id, "review_turn_id": turn["id"], "question": turn["question"]}
}

func with(args map[string]any, more ...any) map[string]any {
	out := map[string]any{}
	for k, v := range args {
		out[k] = v
	}
	for i := 0; i < len(more); i += 2 {
		out[more[i].(string)] = more[i+1]
	}
	return out
}

func (c *chatSlot) decisions(id string) int {
	c.t.Helper()
	var n int
	if err := c.db.db.QueryRow(`SELECT count(*) FROM sp_work_review_answer_decision d
	 JOIN sp_work_turns t ON t.id=d.choice_turn_id WHERE t.task_id=?`, id).Scan(&n); err != nil {
		c.t.Fatal(err)
	}
	return n
}

func (c *chatSlot) wantUntouched(id string, turns int64) {
	c.t.Helper()
	if status, _ := taskStatusAndVersion(c.t, c.db, id); status != workStatusReview {
		c.t.Errorf("the task moved to %q on a refused answer", status)
	}
	if got := taskTurnCount(c.t, c.db, id); got != turns {
		c.t.Errorf("a refused answer left %d turns, want %d", got, turns)
	}
	if told := c.lane.took(); len(told) != 0 {
		c.t.Errorf("a refused answer told the monitor: %v", told)
	}
}

// The parent calls the tool from inside the turn the person's message started,
// and what is stored is that message — not the choice it corrects.
func TestACorrectedChoiceSaidInTheParentChatIsSubmittedAsSaid(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1067"), "message", chatAnswerCorrection, "choice", 2, "choice_use", choiceChanged,
		"context", "2번은 현행 권한 유지. 이력 불명 시 보류 부분만 중복 발송 허용으로 바꿨다")
	before := taskTurnCount(t, c.db, "task-1067")
	answers := make(chan map[string]any, 1)
	c.runner.onParent = func(runnerOptions) { answers <- mcpCall(t, c.mcp, chatAnswerTool, args) }
	c.say(chatAnswerCorrection)
	got := <-answers
	c.runner.onParent = nil

	turn, _ := got["turn"].(map[string]any)
	if turn["request"] != chatAnswerCorrection || got["status"] != workStatusPlanned ||
		got["replayed"] != false || got["handoff"] != answerHandoffMonitor {
		t.Fatalf("submitted answer = %v", got)
	}
	record := got["answer"].(map[string]any)
	if record["decided"] != false || record["choice"] != float64(2) || record["choice_request_text"] != chatAnswerHeldChoice ||
		record["question"] != chatAnswerQuestion || record["context"] != args["context"] {
		t.Errorf("the answer's record = %v", record)
	}
	if n := c.decisions("task-1067"); n != 0 {
		t.Errorf("a corrected choice was recorded as %d decision(s) to accept it", n)
	}
	// Whoever continues reads the same context beside the words.
	seen, _ := laneTool(t, c.db, laneCaller(laneMonitor, "monitor-run-1"), "task_get", map[string]any{"id": "task-1067"})
	if kept, _ := seen["chat_answers"].([]any); len(kept) != 1 || kept[0].(map[string]any)["context"] != args["context"] {
		t.Errorf("the monitor reads chat_answers = %v", seen["chat_answers"])
	}

	again := mcpCall(t, c.mcp, chatAnswerTool, args)
	if again["replayed"] != true || again["handoff"] != answerHandoffEarlier || again["turn"].(map[string]any)["id"] != turn["id"] {
		t.Errorf("a repeated call = %v, want the first answer back", again)
	}
	if n := taskTurnCount(t, c.db, "task-1067"); n != before+1 {
		t.Errorf("two calls left %d turns, want %d", n, before+1)
	}
	if told := c.lane.took(); len(told) != 1 {
		t.Errorf("the monitor was told %d times, want once", len(told))
	}
}

// What the message meant is what the caller says it meant. The wordings here are
// the point: none of them is one the platform knows, and the same words record a
// decision or not by choice_use alone.
func TestTheCallerSaysWhetherAChoiceWasTaken(t *testing.T) {
	c := newChatSlot(t)
	for i, tt := range []struct {
		message string
		choice  int
		use     string
		action  string
	}{
		{"2", 2, choiceSelected, workDecisionAccept},
		{"2번", 2, choiceSelected, workDecisionAccept},
		{"2번으로 해줘", 2, choiceSelected, workDecisionAccept},
		{chatAnswerHeldChoice, 2, choiceSelected, workDecisionAccept},
		{"응, 지금 권한 그대로 두는 걸로", 2, choiceSelected, workDecisionAccept},
		// A choice offered without an action is taken, and decides nothing.
		{"1", 1, choiceSelected, ""},
		{"2번인데 이 부분만 바꿔", 2, choiceChanged, ""},
		{"2번", 2, choiceChanged, ""},
		{"2번 말고 다른 방법으로", 2, choiceMentioned, ""},
		{"둘 다 말고 알림을 꺼 주세요", 0, "", ""},
	} {
		id := fmt.Sprintf("task-%d", i)
		args := with(c.review(id), "message", tt.message)
		if tt.choice != 0 {
			args = with(args, "choice", tt.choice, "choice_use", tt.use)
		}
		c.say(tt.message)
		got := mcpCall(t, c.mcp, chatAnswerTool, args)
		if got["status"] != workStatusPlanned || got["turn"].(map[string]any)["request"] != tt.message {
			t.Errorf("%q = %v", tt.message, got)
			continue
		}
		turn := int64(got["turn"].(map[string]any)["id"].(float64))
		kept := workRow(t, c.db, "SELECT choice_index,choice_use,decided,question FROM sp_work_chat_answer WHERE turn_id=?", turn)
		if kept["decided"] != b2i(tt.use == choiceSelected) || kept["question"] != chatAnswerQuestion ||
			(tt.choice == 0 && (kept["choice_index"] != nil || kept["choice_use"] != nil)) ||
			(tt.choice != 0 && (kept["choice_index"] != int64(tt.choice) || kept["choice_use"] != tt.use)) {
			t.Errorf("%q as %q is stored as %v", tt.message, tt.use, kept)
		}
		decision := workRow(t, c.db, "SELECT choice_turn_id,choice_index,action FROM sp_work_review_answer_decision WHERE turn_id=?", turn)
		if tt.action == "" {
			if decision != nil {
				t.Errorf("%q as %q recorded the decision %v", tt.message, tt.use, decision)
			}
		} else if decision == nil || decision["action"] != tt.action || decision["choice_index"] != int64(tt.choice-1) ||
			decision["choice_turn_id"] != int64(args["review_turn_id"].(float64)) {
			t.Errorf("%q recorded the decision %v, want %s of choice %d", tt.message, decision, tt.action, tt.choice)
		}
	}
	if told := c.lane.took(); len(told) != 10 {
		t.Errorf("ten answers told the monitor %d times", len(told))
	}
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// A number alone is not a decision, and a caller that does not know choice_use
// is told so rather than having its answer filed as undecided.
func TestAChoiceWithoutItsUseIsRefusedAndCanBeSentAgain(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", "2번")
	turns := taskTurnCount(t, c.db, "task-1")
	c.say("2번")
	for name, bad := range map[string]map[string]any{
		"no use":           with(args, "choice", 2),
		"an unknown use":   with(args, "choice", 2, "choice_use", "accept"),
		"a use, no choice": with(args, "choice_use", choiceSelected),
	} {
		if got := mcpCall(t, c.mcp, chatAnswerTool, bad); got["code"] != "invalid_argument" {
			t.Errorf("%s = %v", name, got)
		}
	}
	c.wantUntouched("task-1", turns)
	if got := mcpCall(t, c.mcp, chatAnswerTool, with(args, "choice", 2, "choice_use", choiceSelected)); got["status"] != workStatusPlanned || c.decisions("task-1") != 1 {
		t.Errorf("sent again with its use = %v", got)
	}
}

// One message can answer several reviews, each read on its own.
func TestOneMessageAnswersEachReviewItNames(t *testing.T) {
	const said = "첫 건은 2번, 둘째 건은 2번인데 다음 주부터"
	c := newChatSlot(t)
	first := with(c.review("task-1"), "message", said, "choice", 2, "choice_use", choiceSelected)
	second := with(c.review("task-2"), "message", said, "choice", 2, "choice_use", choiceChanged)
	c.say(said)
	for range 2 {
		for _, args := range []map[string]any{first, second} {
			if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["turn"].(map[string]any)["request"] != said || got["status"] != workStatusPlanned {
				t.Fatalf("%v = %v", args["task_id"], got)
			}
		}
	}
	if a, b, told := c.decisions("task-1"), c.decisions("task-2"), len(c.lane.took()); a != 1 || b != 0 || told != 2 {
		t.Errorf("decisions %d and %d, %d notices; want 1, 0 and 2", a, b, told)
	}
}

// An answer already stored keeps what it was recorded as: neither a repeated
// call nor opening the slot with this image reads it again.
func TestAStoredChatAnswerIsNotJudgedAgain(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", "2번", "choice", 2)
	c.say("2번")
	first := mcpCall(t, c.mcp, chatAnswerTool, with(args, "choice_use", choiceChanged))
	again := mcpCall(t, c.mcp, chatAnswerTool, with(args, "choice_use", choiceSelected))
	if first["status"] != workStatusPlanned || again["replayed"] != true || again["answer"].(map[string]any)["choice_use"] != choiceChanged {
		t.Fatalf("a repeated call = %v after %v", again, first)
	}
	// The table as the previous image made it, and a row as it wrote one.
	workExec(t, c.db, "ALTER TABLE sp_work_chat_answer DROP COLUMN choice_use")
	db := reopenWorkSlot(t, c.db)
	seen, refusal := laneTool(t, db, laneCaller(laneMonitor, "monitor-run-1"), "task_get", map[string]any{"id": "task-1"})
	if refusal != "" {
		t.Fatal(refusal)
	}
	kept, _ := seen["chat_answers"].([]any)
	if len(kept) != 1 {
		t.Fatalf("chat_answers = %v", seen["chat_answers"])
	}
	record := kept[0].(map[string]any)
	if _, stated := record["choice_use"]; stated || record["decided"] != false || record["choice"] != float64(2) {
		t.Errorf("an earlier image's answer reads as %v", record)
	}
	if n := workRow(t, db, "SELECT count(*) AS n FROM sp_work_review_answer_decision")["n"]; n != int64(0) {
		t.Errorf("opening the slot recorded %v decision(s)", n)
	}
	// Rolled back, that image still writes its own columns.
	workExec(t, db, `INSERT INTO sp_work_chat_answer
	 (turn_id,task_id,review_turn_id,question,choice_index,choice_label,choice_text,decided,context,message_at,attachments)
	 SELECT turn_id+1000,task_id,review_turn_id,question,choice_index,choice_label,choice_text,decided,context,message_at,attachments FROM sp_work_chat_answer`)
}

func TestAChatAnswerThatIsNotOneIsRefused(t *testing.T) {
	c := newChatSlot(t)
	review := c.review("task-1")
	turns := taskTurnCount(t, c.db, "task-1")
	c.parent.now = func() time.Time { return time.Now().Add(-time.Hour) }
	c.say("검토 전에 한 말")
	c.parent.now = time.Now
	c.say("2번은 왜 필요한가요?")
	c.say("2번")
	c.write("예약이 쓴 말", fromInsidePod)
	c.write("헤더를 꾸며 쓴 말", forgedInThisPod)
	c.write("다른 세션이 쓴 말", fromOtherSession)

	for name, tt := range map[string]struct {
		args map[string]any
		code string
	}{
		"never said":           {with(review, "message", "승인합니다"), "message_not_found"},
		"part of a question":   {with(review, "message", "2번은 왜 필요한가요"), "message_not_found"},
		"written in the pod":   {with(review, "message", "예약이 쓴 말"), "sender_not_proven"},
		"forged in the pod":    {with(review, "message", "헤더를 꾸며 쓴 말"), "sender_not_proven"},
		"another session":      {with(review, "message", "다른 세션이 쓴 말"), "sender_not_proven"},
		"before the review":    {with(review, "message", "검토 전에 한 말"), "stale_review"},
		"another question":     {with(review, "message", "2번", "question", "다른 질문?"), "stale_review"},
		"another review turn":  {with(review, "message", "2번", "review_turn_id", 9999), "stale_review"},
		"a choice not offered": {with(review, "message", "2번", "choice", 3, "choice_use", choiceSelected), "invalid_argument"},
		"an unknown task":      {with(review, "message", "2번", "task_id", "nope"), ""},
	} {
		got := mcpCall(t, c.mcp, chatAnswerTool, tt.args)
		if got["error"] == nil || (tt.code != "" && got["code"] != tt.code) {
			t.Errorf("%s: %v, want %s", name, got, tt.code)
		}
	}
	if _, refusal := laneTool(t, c.db, laneCaller(laneMonitor, "monitor-run-1"), chatAnswerTool, with(review, "message", "2번")); refusal == "" {
		t.Error("the monitor lane submitted an answer")
	}
	c.wantUntouched("task-1", turns)

	// The review the person answered elsewhere is closed to a later message.
	if code, answer := storeReviewAnswerOverHTTP(t, c.sidecar, map[string]any{
		"id": "app-1", "task_id": "task-1", "text": "앱에서 답함", "author": "user-1"}); code >= 300 {
		t.Fatalf("app answer = %d %v", code, answer)
	}
	if got := mcpCall(t, c.mcp, chatAnswerTool, with(review, "message", "2번")); got["code"] != "not_in_review" {
		t.Errorf("an answered review = %v", got)
	}
}

// A message still waiting in the queue has not been read by the model, so a
// call made now cannot be about it.
func TestAQueuedMessageIsNotYetAnAnswer(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", "2번")
	started, release := make(chan struct{}, 2), make(chan struct{})
	c.runner.onParent = func(runnerOptions) { started <- struct{}{}; <-release }
	done := make(chan struct{})
	go func() { defer close(done); c.write("먼저 온 말", fromPersonsApp) }()
	<-started
	resp, err := http.DefaultClient.Do(chatWrite(c.agent.URL, "2번", fromPersonsApp))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	queued := mcpCall(t, c.mcp, chatAnswerTool, args)
	close(release)
	<-done
	if queued["code"] != "message_not_found" {
		t.Errorf("a queued message = %v", queued)
	}
	if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["status"] != workStatusPlanned {
		t.Errorf("the same message once read = %v", got)
	}
}

// A task the parent holds itself hears about the answer through its own event,
// once, and the monitor hears nothing.
func TestAChatAnswerOnADirectTaskComesBackToTheParentOnce(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", chatAnswerCorrection, "choice", 2, "choice_use", choiceChanged)
	version, _, _ := noticeCursors(t, c.db, "task-1")
	if _, refusal := laneTool(t, c.db, laneCaller(laneParent, "parent-run-1"), directClaimTool,
		claimArgs("task-1", "claim", "selection", version)); refusal != "" {
		t.Fatal(refusal)
	}
	c.say(chatAnswerCorrection)
	if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["handoff"] != answerHandoffDirect || got["status"] != workStatusPlanned {
		t.Fatalf("a held task's answer = %v", got)
	}
	mcpCall(t, c.mcp, chatAnswerTool, args)
	for range 3 {
		if err := c.db.directCycle(context.Background(), ""); err != nil {
			t.Fatal(err)
		}
		waitForIdleLane(t, c.parent)
	}
	c.runner.mu.Lock()
	events := 0
	for _, prompt := range c.runner.seen {
		if strings.Contains(prompt, "kind=review_answer") {
			events++
		}
	}
	c.runner.mu.Unlock()
	if told := c.lane.took(); events != 1 || len(told) != 0 {
		t.Errorf("the parent was resumed %d times and the monitor told %d; want 1 and 0", events, len(told))
	}
}

func TestTheAppAndTheChatAnswerOneReviewOnce(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", "2번")
	turns := taskTurnCount(t, c.db, "task-1")
	c.say("2번")
	var wg sync.WaitGroup
	won := make(chan string, 3)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["status"] == workStatusPlanned && got["replayed"] == false {
				won <- "chat"
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if code, _ := storeReviewAnswerOverHTTP(t, c.sidecar, map[string]any{
			"id": "app-1", "task_id": "task-1", "text": "앱에서 답함", "author": "user-1"}); code < 300 {
			won <- "app"
		}
	}()
	wg.Wait()
	if n := taskTurnCount(t, c.db, "task-1"); len(won) != 1 || n != turns+1 || len(c.lane.took()) != 1 {
		t.Errorf("%d winners, %d new turns, %d notices; want one of each", len(won), n-turns, len(c.lane.took()))
	}
}

func TestAChatAnswerThatCannotBeStoredLeavesTheReviewOpen(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", "2번", "choice", 2, "choice_use", choiceSelected)
	turns := taskTurnCount(t, c.db, "task-1")
	c.say("2번")
	// The last write of the transaction fails, after the status moved.
	if _, err := c.db.db.Exec(`CREATE TRIGGER chat_answer_fails BEFORE INSERT ON sp_work_chat_answer
	 BEGIN SELECT RAISE(ABORT,'disk'); END`); err != nil {
		t.Fatal(err)
	}
	if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["code"] != "storage_error" {
		t.Errorf("a failed store = %v", got)
	}
	c.wantUntouched("task-1", turns)
	if n := c.decisions("task-1"); n != 0 {
		t.Errorf("a failed store kept %d decision(s)", n)
	}
	if _, err := c.db.db.Exec("DROP TRIGGER chat_answer_fails"); err != nil {
		t.Fatal(err)
	}
	// Stored, with the monitor lane not answering: its next round has it.
	c.lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
	if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["handoff"] != answerHandoffRound || got["status"] != workStatusPlanned {
		t.Errorf("a retry with the monitor lane down = %v", got)
	}
}

func TestOnlyAPairedParentIsOfferedTheChatAnswer(t *testing.T) {
	c := newChatSlot(t)
	if !containsString(laneNames(t, c.db, laneCaller(laneParent, "parent-run-1")), chatAnswerTool) {
		t.Error("the parent lane is not offered the chat answer")
	}
	if containsString(laneNames(t, c.db, laneCaller(laneMonitor, "monitor-run-1")), chatAnswerTool) {
		t.Error("the monitor lane is offered the chat answer")
	}
	resp, err := http.Get(c.agent.URL + agentPersonMessagesPath)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	req, _ := http.NewRequest(http.MethodGet, c.agent.URL+agentPersonMessagesPath, nil)
	req.Header.Set(testOutsideHeader, "1")
	outside, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	outside.Body.Close()
	if resp.StatusCode != http.StatusOK || outside.StatusCode != http.StatusForbidden {
		t.Errorf("received messages: loopback %d, outside %d; want 200 and 403", resp.StatusCode, outside.StatusCode)
	}
}

// The same words from somebody else never stand in for the person's, and never
// stand in their way.
func TestOnlyThePersonsOwnMessageAnswersAReview(t *testing.T) {
	c := newChatSlot(t)
	args := with(c.review("task-1"), "message", chatAnswerCorrection, "choice", 2, "choice_use", choiceChanged)
	turns := taskTurnCount(t, c.db, "task-1")
	c.write(chatAnswerCorrection, fromOtherSession)
	got := mcpCall(t, c.mcp, chatAnswerTool, args)
	if got["code"] != "sender_not_proven" || !strings.Contains(got["error"].(string), "in the app") {
		t.Errorf("another session's words = %v, want the person sent to the app", got)
	}
	// What the model is offered to send instead is the person's own only.
	miss := mcpCall(t, c.mcp, chatAnswerTool, with(args, "message", "없는 말"))
	if recent, _ := miss["recent_messages"].([]any); miss["code"] != "message_not_found" || len(recent) != 0 {
		t.Errorf("recent messages = %v, want none", miss)
	}
	c.wantUntouched("task-1", turns)

	c.say(chatAnswerCorrection)
	c.write(chatAnswerCorrection, fromOtherSession)
	for i := range personMessagesKept + 1 {
		c.parent.personMessages.add(personMessage{Text: fmt.Sprint("예약 ", i)})
	}
	if got := mcpCall(t, c.mcp, chatAnswerTool, args); got["status"] != workStatusPlanned ||
		got["turn"].(map[string]any)["request"] != chatAnswerCorrection {
		t.Errorf("the person's own words = %v", got)
	}
}

// A message delivered into a running turn carries its sender the same way.
func TestAMessageSentMidTurnKeepsItsSender(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)
	inner := claudeRoutes(testLogger(), c, nil)
	outside, person := false, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if outside {
			r.RemoteAddr = "203.0.113.7:4000"
		}
		if person {
			r.Header.Set(personMessageHeader, "true")
		}
		inner.ServeHTTP(w, r)
	}))
	defer srv.Close()
	mustEnqueue(t, c, "the running request")
	runner.awaitTurn(t)
	for _, from := range [][2]bool{{false, true}, {true, false}, {true, true}} {
		outside, person = from[0], from[1]
		if status, answer := postSteer(t, srv.URL, map[string]any{"text": fmt.Sprint(from)}); status != http.StatusOK {
			t.Fatalf("steer = %d %+v", status, answer)
		}
	}
	runner.releaseTurn()
	proven := map[string]bool{}
	for _, m := range c.readPersonMessages() {
		proven[m.Text] = m.FromPerson
	}
	if len(proven) != 3 || proven["[false true]"] || proven["[true false]"] || !proven["[true true]"] {
		t.Errorf("proven senders = %v, want only the one sent from outside by the app", proven)
	}
}

// The question is where task_get shows it, which for a review an earlier image
// opened is not the last turn.
func TestAChatAnswerReachesAReviewOnAnOlderTurn(t *testing.T) {
	c := newChatSlot(t)
	asked, latest := reviewOnOlderTurn(t, c.db, "task-1")
	c.say("2번")
	args := map[string]any{"task_id": "task-1", "question": repoApproval()["question"], "message": "2번", "choice": 2, "choice_use": choiceSelected}
	if got := mcpCall(t, c.mcp, chatAnswerTool, with(args, "review_turn_id", latest)); got["code"] != "stale_review" {
		t.Errorf("the turn that asked nothing = %v", got)
	}
	if got := mcpCall(t, c.mcp, chatAnswerTool, with(args, "review_turn_id", asked)); got["status"] != workStatusPlanned {
		t.Errorf("the turn that asks = %v", got)
	}
}
