package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// parentCheckPod is a manager pod whose two lanes are the real agent routes and
// whose slot database is a real file. Only the model is scripted: each lane
// calls the tools at its own MCP address, as its turn would.
type parentCheckPod struct {
	t   *testing.T
	dir string
	db  *managerWorkDB

	mu              sync.Mutex
	parent, monitor func(prompt string)
	prompts         map[string][]string
	close           func()
}

func newParentCheckPod(t *testing.T) *parentCheckPod {
	t.Helper()
	p := &parentCheckPod{t: t, dir: t.TempDir(), prompts: map[string][]string{}}
	p.start()
	t.Cleanup(func() { p.close() })
	return p
}

func (p *parentCheckPod) start() {
	p.t.Helper()
	parent, monitor, srv := newLanePairTestServer(p.t, commandRunnerFunc(func(_ context.Context, argv []string, opts runnerOptions) error {
		lane, prompt := laneParent, argv[len(argv)-1]
		if strings.Contains(opts.Dir, "-monitor") {
			lane = laneMonitor
		}
		p.mu.Lock()
		p.prompts[lane] = append(p.prompts[lane], prompt)
		turn := p.parent
		if lane == laneMonitor {
			turn = p.monitor
		}
		p.mu.Unlock()
		if turn != nil {
			turn(prompt)
		}
		return nil
	}))
	db, err := newManagerWorkDB(p.dir, false, testLogger())
	if err != nil {
		p.t.Fatal(err)
	}
	if db.parentAgent, err = newAgentLoopbackClient(srv.URL, false); err != nil {
		p.t.Fatal(err)
	}
	db.monitorLane = newMonitorLaneClient(srv.URL + managerLanePathPrefix + "/write")
	db.directChanged = make(chan struct{}, 1)
	p.db = db
	p.close = func() {
		srv.Close()
		parent.Close()
		monitor.Close()
		db.Close()
	}
}

// recreate is a new pod on the same slot: empty queues and receipts, and only
// the database file left.
func (p *parentCheckPod) recreate() {
	p.t.Helper()
	p.close()
	agentEpoch += "r"
	p.start()
}

func (p *parentCheckPod) script(parent, monitor func(string)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.parent, p.monitor = parent, monitor
}

func (p *parentCheckPod) told(lane string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.prompts[lane])
}

func (p *parentCheckPod) call(lane, tool string, args map[string]any) (map[string]any, string) {
	p.t.Helper()
	out, refusal := laneTool(p.t, p.db, laneCaller(lane, lane+"-run"), tool, args)
	if refusal != "" {
		return nil, refusal
	}
	if message, failed := out["error"].(string); failed {
		return out, fmt.Sprint(out["code"], ": ", message)
	}
	return out, ""
}

func (p *parentCheckPod) must(lane, tool string, args map[string]any) map[string]any {
	p.t.Helper()
	out, refusal := p.call(lane, tool, args)
	if refusal != "" {
		p.t.Fatalf("%s as %s: %s", tool, lane, refusal)
	}
	return out
}

func (p *parentCheckPod) refused(lane, tool string, args map[string]any, want string) {
	p.t.Helper()
	if _, refusal := p.call(lane, tool, args); !strings.Contains(refusal, want) {
		p.t.Fatalf("%s as %s = %q, want a refusal with %q", tool, lane, refusal, want)
	}
}

func (p *parentCheckPod) cycle() {
	p.t.Helper()
	if err := p.db.parentCheckCycle(context.Background()); err != nil {
		p.t.Fatal(err)
	}
}

func (p *parentCheckPod) until(what string, done func() bool) {
	p.t.Helper()
	for limit := time.Now().Add(10 * time.Second); time.Now().Before(limit); time.Sleep(2 * time.Millisecond) {
		p.cycle()
		if done() {
			return
		}
	}
	p.t.Fatalf("never happened: %s (%v)", what, p.list("task"))
}

// quiet runs the delivery on after everything is settled.
func (p *parentCheckPod) quiet(parent, monitor int) {
	p.t.Helper()
	for range 15 {
		p.cycle()
		time.Sleep(2 * time.Millisecond)
	}
	if a, b := p.told(laneParent), p.told(laneMonitor); a != parent || b != monitor {
		p.t.Fatalf("turns started: parent %d, monitor %d; want %d and %d", a, b, parent, monitor)
	}
}

func (p *parentCheckPod) list(task string) []any {
	p.t.Helper()
	args := map[string]any{}
	if task != "" {
		args["task_id"] = task
	}
	return p.must(laneMonitor, parentCheckListTool, args)["checks"].([]any)
}

func (p *parentCheckPod) latest() map[string]any {
	p.t.Helper()
	checks := p.list("task")
	return checks[len(checks)-1].(map[string]any)
}

func (p *parentCheckPod) seed(status string) (turn any) {
	p.t.Helper()
	noticeTestTask(p.t, p.db, "task", status)
	return p.must(laneMonitor, "task_get", map[string]any{"id": "task"})["latest_turn"].(map[string]any)["id"]
}

func (p *parentCheckPod) status() string {
	p.t.Helper()
	return p.must(laneMonitor, "task_get", map[string]any{"id": "task"})["task"].(map[string]any)["status"].(string)
}

func checkItems(checks ...string) []any {
	items := []any{}
	for _, c := range checks {
		items = append(items, map[string]any{"check": c, "evidence_needed": "the observed value"})
	}
	return items
}

func confirmedItem(item int, evidence string) map[string]any {
	return map[string]any{"item": item, "outcome": parentCheckConfirmed, "evidence": evidence}
}

func resultsOf(id any, results ...any) map[string]any {
	return map[string]any{"check_id": id, "results": results}
}

func applyOf(id any) map[string]any {
	return map[string]any{"check_id": id, "conclusion": "both lanes run the merged revision", "next_action": "judge the completion criteria"}
}

// The case this exists for (turns 1081 and 1083 of
// plugin-marketplace-monitor-risk-based-review): the monitor could not see what
// the parent chat had installed and loaded, and the person had to carry it over.
// The real delivery loop runs here; nothing schedules, asks or reminds anybody.
func TestParentChecksInstalledRevisionsForTheMonitor(t *testing.T) {
	const revision = "64b0a82"
	const body = "행동별 위험으로 구분한다"
	installed := t.TempDir()
	for name, content := range map[string]string{"parent": revision, "monitor": revision, "SKILL.md": "# 작업 수명주기\n" + body} {
		if err := os.WriteFile(filepath.Join(installed, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		raw, err := os.ReadFile(filepath.Join(installed, name))
		if err != nil {
			t.Error(err)
		}
		return string(raw)
	}
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	applied := make(chan struct{})
	var received atomic.Value
	p.script(func(string) {
		open := p.list("")
		if len(open) != 1 {
			t.Errorf("the parent found %d checks", len(open))
			return
		}
		check := open[0].(map[string]any)
		received.Store(check)
		p.must(laneParent, parentCheckAnswerTool, resultsOf(check["check_id"],
			confirmedItem(1, "parent lane "+read("parent")), confirmedItem(2, "monitor lane "+read("monitor")),
			confirmedItem(3, "SKILL.md: "+strings.Split(read("SKILL.md"), "\n")[1])))
	}, func(prompt string) {
		if prompt == "round" {
			p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn,
				"items": checkItems("parent installed revision", "monitor installed revision", "parent loaded body")})
			return
		}
		check := p.latest()
		if check["state"] != parentCheckAnswered || check["unverified_items"] != float64(0) {
			t.Errorf("the monitor was told about %v", check)
		}
		for i, want := range []string{revision, revision, body} {
			if got := check["results"].([]any)[i].(map[string]any)["evidence"].(string); !strings.Contains(got, want) {
				t.Errorf("evidence %d = %q", i+1, got)
			}
		}
		if out := p.must(laneMonitor, parentCheckApplyTool, applyOf(check["check_id"])); out["replayed"] != false {
			t.Errorf("the first apply = %v", out)
		}
		close(applied)
	})
	ctx, cancel := context.WithCancel(context.Background())
	looped := make(chan struct{})
	go func() { p.db.runDirectEvents(ctx, ""); close(looped) }()
	defer func() { cancel(); <-looped }()
	if _, err := p.db.monitorLane.ask(ctx, "round"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-applied:
	case <-time.After(20 * time.Second):
		t.Fatalf("no result reached the monitor: %v", p.latest())
	}
	if check, _ := received.Load().(map[string]any); check["state"] != parentCheckRequested {
		t.Errorf("while the parent was verifying the check read %v", check)
	}
	if got := p.status(); got != workStatusRunning {
		t.Errorf("the task moved to %s", got)
	}
	p.quiet(1, 2)
}

func TestParentCheckSurvivesABusyParentAndRecreatedManagers(t *testing.T) {
	epoch := agentEpoch
	t.Cleanup(func() { agentEpoch = epoch })
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	talking := make(chan struct{})
	p.script(func(string) { <-talking }, nil)
	laneWriteTo(t, p, laneParent, "a person's long turn")
	p.until("the person's turn started", func() bool { return p.told(laneParent) == 1 })
	id := p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("a")})["check"].(map[string]any)["check_id"]
	p.quiet(1, 0)
	if notice := p.latest()["notice"].(map[string]any); notice["state"] != "waiting" {
		t.Fatalf("a busy parent took the notice: %v", notice)
	}

	// The pod goes before the parent hears of it, and again after.
	close(talking)
	p.recreate()
	stuck := make(chan struct{})
	p.script(func(string) { <-stuck }, nil)
	p.until("the request reached the new parent", func() bool { return p.told(laneParent) == 2 })
	p.until("the receipt was kept", func() bool { return p.latest()["notice"].(map[string]any)["state"] == "delivered" })
	if got := p.latest()["state"]; got != parentCheckRequested {
		t.Fatalf("a delivered request reads as %v", got)
	}
	p.refused(laneMonitor, parentCheckApplyTool, applyOf(id), "has no answer yet")
	close(stuck)
	p.recreate()
	p.script(func(string) { p.must(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "seen"))) }, func(string) {})
	p.until("the lost request was answered", func() bool { return p.latest()["state"] == parentCheckAnswered })

	// The answer is there, but the manager goes before the monitor applies it.
	p.until("the monitor was told", func() bool { return p.told(laneMonitor) == 1 })
	p.recreate()
	p.script(nil, func(string) { p.must(laneMonitor, parentCheckApplyTool, applyOf(id)) })
	p.until("the unapplied answer was applied", func() bool { return p.latest()["state"] == parentCheckApplied })
	p.quiet(3, 2)
}

func laneWriteTo(t *testing.T, p *parentCheckPod, lane, prompt string) {
	t.Helper()
	if _, err := p.db.parentAgent.write(context.Background(), lane, prompt); err != nil {
		t.Fatal(err)
	}
}

func TestParentCheckIsAskedAnsweredAndAppliedOnce(t *testing.T) {
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	request := map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("a", "b")}
	first := p.must(laneMonitor, parentCheckRequestTool, request)
	again := p.must(laneMonitor, parentCheckRequestTool, request)
	id := first["check"].(map[string]any)["check_id"]
	if again["replayed"] != true || again["check"].(map[string]any)["check_id"] != id {
		t.Fatalf("a repeated request = %v", again)
	}
	p.refused(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("c")}, "conflict")

	p.until("the parent was told", func() bool { return p.latest()["notice"].(map[string]any)["state"] == "delivered" })
	// The reply to the delivery is lost: the same attempt goes out again.
	if _, err := p.db.db.Exec("UPDATE sp_work_parent_check SET notify_receipt=''"); err != nil {
		t.Fatal(err)
	}
	p.quiet(1, 0)

	for _, bad := range []map[string]any{
		resultsOf(id, confirmedItem(1, "x")),
		resultsOf(id, confirmedItem(1, "x"), confirmedItem(1, "x")),
		resultsOf(id, confirmedItem(1, "x"), confirmedItem(3, "x")),
		resultsOf(id, confirmedItem(1, "x"), confirmedItem(2, " ")),
		resultsOf(id, confirmedItem(1, "x"), map[string]any{"item": 2, "outcome": parentCheckUnverified, "limit": "no access"}),
	} {
		p.refused(laneParent, parentCheckAnswerTool, bad, "invalid_argument")
	}
	answer := resultsOf(id, confirmedItem(1, "x"), confirmedItem(2, "y"))
	if p.must(laneParent, parentCheckAnswerTool, answer)["replayed"] != false || p.must(laneParent, parentCheckAnswerTool, answer)["replayed"] != true {
		t.Fatal("an answer was not stored once")
	}
	p.refused(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "x"), confirmedItem(2, "other")), "already has an answer")
	if p.must(laneMonitor, parentCheckApplyTool, applyOf(id))["replayed"] != false || p.must(laneMonitor, parentCheckApplyTool, applyOf(id))["replayed"] != true {
		t.Fatal("an answer was not applied once")
	}
	other := applyOf(id)
	other["next_action"] = "something else"
	p.refused(laneMonitor, parentCheckApplyTool, other, "already applied")
	if p.must(laneParent, parentCheckAnswerTool, answer)["replayed"] != true {
		t.Fatal("a late duplicate answer was not a replay")
	}
	p.quiet(1, 0)
}

func TestParentCheckAnswerToAChangedRequestIsNotApplied(t *testing.T) {
	sql := func(statement string) func(*parentCheckPod, any) {
		return func(p *parentCheckPod, _ any) {
			if _, err := p.db.db.Exec(statement); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	for name, change := range map[string]func(*parentCheckPod, any){
		"criteria":  sql("UPDATE sp_work_tasks SET completion_criteria='something else'"),
		"delivery":  sql(`UPDATE sp_work_delivery SET plan='{"kinds":["platform","defect"]}'`),
		"cancelled": sql("UPDATE sp_work_tasks SET status='cancelled'"),
		"deleted":   sql("UPDATE sp_work_parent_check SET task_id='gone'"),
		"withdrawn": func(p *parentCheckPod, id any) {
			p.must(laneMonitor, parentCheckWithdrawTool, map[string]any{"check_id": id, "reason": "no longer needed"})
		},
	} {
		for _, answered := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/answered=%v", name, answered), func(t *testing.T) {
				p := newParentCheckPod(t)
				turn := p.seed(workStatusRunning)
				id := p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("a")})["check"].(map[string]any)["check_id"]
				if answered {
					p.must(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "old")))
				}
				change(p, id)
				if answered {
					p.refused(laneMonitor, parentCheckApplyTool, applyOf(id), "conflict")
				} else {
					p.refused(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "late")), "conflict")
				}
				if open := p.list(""); len(open) != 0 {
					t.Fatalf("still outstanding: %v", open)
				}
				p.quiet(0, 0)
			})
		}
	}
}

func TestParentCheckLeavesDecisionsToThePerson(t *testing.T) {
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	ask := func(what string) any {
		return p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems(what, "deployed pod")})["check"].(map[string]any)["check_id"]
	}
	partial := func(id any) map[string]any {
		return resultsOf(id, confirmedItem(1, "64b0a82"), map[string]any{"item": 2, "outcome": parentCheckUnverified,
			"limit": "this chat may not read the cluster", "resume_when": "the person allows the read or drops the check"})
	}
	id := ask("installed revision")
	p.must(laneParent, parentCheckAnswerTool, partial(id))
	applied := p.must(laneMonitor, parentCheckApplyTool, applyOf(id))["check"].(map[string]any)
	if applied["unverified_items"] != float64(1) || p.status() != workStatusRunning {
		t.Fatalf("a partial answer = %v on a %s task", applied, p.status())
	}

	// Dropping the unverified part is the person's. The monitor asks in the
	// usual way while another check is out, and that check cannot end the review.
	id = ask("installed revision again")
	version, turnVersion, bookVersion := noticeCursors(t, p.db, "task")
	p.must(laneMonitor, taskReviewOpenTool, map[string]any{"task_id": "task", "request_id": "narrow", "turn_id": turn,
		"expected_version": version, "expected_turn_version": turnVersion, "expected_book_version": bookVersion, "review": repoApproval()})
	p.quiet(0, 0)
	p.must(laneParent, parentCheckAnswerTool, partial(id))
	p.refused(laneMonitor, parentCheckApplyTool, applyOf(id), "review")
	p.refused(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("x")}, "review")
	if p.status() != workStatusReview {
		t.Fatalf("a parent check moved the review to %s", p.status())
	}
	p.quiet(0, 0)

	// The person's own answer moves it, and what was asked before it is over.
	if code := submitReviewAnswer(t, withManagerWorkDBMCP(nil, p.db), "answer", "task", "설치 확인만으로 충분합니다", nil); code != 201 {
		t.Fatalf("the person's answer = %d", code)
	}
	p.refused(laneMonitor, parentCheckApplyTool, applyOf(id), "changed")
}

func TestUnansweredParentCheckReturnsToTheMonitor(t *testing.T) {
	var ahead atomic.Int64
	workClock = func() time.Time { return time.Now().Add(time.Duration(ahead.Load())) }
	t.Cleanup(func() { workClock = time.Now })
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	id := p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("a")})["check"].(map[string]any)["check_id"]
	p.until("the parent was told", func() bool { return p.told(laneParent) == 1 })
	p.quiet(1, 0)
	for _, lane := range []string{laneParent, laneMonitor} {
		p.until(lane+" was told three times", func() bool {
			ahead.Add(int64(time.Minute))
			return p.told(lane) == parentCheckIgnoredMax
		})
	}
	p.until("telling stopped", func() bool { return p.latest()["notice"].(map[string]any)["state"] == "stopped" })
	ahead.Add(int64(time.Hour))
	p.quiet(parentCheckIgnoredMax, parentCheckIgnoredMax)
	if open := p.list(""); len(open) != 1 || open[0].(map[string]any)["state"] != parentCheckRequested {
		t.Fatalf("a round cannot find the unanswered check: %v", open)
	}
	// An answer that comes after all is still news.
	p.must(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "late but current")))
	p.until("the monitor was told of the late answer", func() bool { return p.told(laneMonitor) == parentCheckIgnoredMax+1 })
}

func TestParentCheckToolsBelongToTheirLanes(t *testing.T) {
	p := newParentCheckPod(t)
	turn := p.seed(workStatusRunning)
	for tool, lanes := range parentCheckLanes {
		for _, lane := range []string{laneParent, laneMonitor, ""} {
			offered := containsString(laneNames(t, p.db, laneCaller(lane, "x")), tool)
			if offered != containsString(lanes, lane) {
				t.Errorf("%s offered to %q: %v", tool, lane, offered)
			}
			if !offered {
				p.refused(lane, tool, map[string]any{}, "not this lane's")
			}
		}
	}
	// A task the parent holds is verified and written by the parent.
	id := p.must(laneMonitor, parentCheckRequestTool, map[string]any{"task_id": "task", "turn_id": turn, "items": checkItems("a")})["check"].(map[string]any)["check_id"]
	version, _, _ := noticeCursors(t, p.db, "task")
	p.must(laneParent, directClaimTool, claimArgs("task", "claim", "selection", version))
	p.quiet(0, 0)
	p.must(laneParent, parentCheckAnswerTool, resultsOf(id, confirmedItem(1, "x")))
	p.refused(laneMonitor, parentCheckApplyTool, applyOf(id), "holds this task")
	p.must(laneParent, directReleaseTool, map[string]any{"task_id": "task", "request_id": "release", "expected_direct_version": 1, "reason": "done here", "next_action": "apply the check"})
	p.until("the monitor was told after the release", func() bool { return p.told(laneMonitor) == 1 })
	p.must(laneMonitor, parentCheckApplyTool, applyOf(id))
}
