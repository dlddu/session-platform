package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The shape this file is about, taken from the field: plugin-marketplace #169
// merged as 9e03db50da8c, adding references/workload-pods.md to the monitoring
// skill and rewriting the rule body beside it. The parent's refresh answered
// with that revision while the monitor lane — the lane those rules are for —
// was still reading the previous body and had no workload-pods.md at all. A
// refresh that reports a revision the pod does not wholly hold is the defect;
// these tests read each lane's own installed files to tell.
const (
	monitorSkill    = "p--task-monitoring-lifecycle"
	ruleBodyPath    = "SKILL.md"
	workloadPodPath = "references/workload-pods.md"
)

// monitoringSeed is the monitoring skill at one revision: the rule body, and
// the reference file that only exists from #169 onwards.
func monitoringSeed(ruleBody, workloadPods string) []miniMaxSeedPlugin {
	files := map[string]string{
		".claude-plugin/plugin.json":                       `{"name":"p","skills":["./skills/task-monitoring-lifecycle"]}`,
		"skills/task-monitoring-lifecycle/" + ruleBodyPath: ruleBody,
	}
	if workloadPods != "" {
		files["skills/task-monitoring-lifecycle/"+workloadPodPath] = workloadPods
	}
	return []miniMaxSeedPlugin{seedPlugin("p", files)}
}

// laneRefreshPair is a manager pod running both lanes, each with its own HOME
// and its own codex CLI onto one sidecar — the shape a refresh has to cross.
type laneRefreshPair struct {
	parent  *claudeWorkload
	monitor *claudeWorkload
	sidecar *refreshableCodexCLI
	srv     *httptest.Server
	runner  *fakeClaudeRunner
}

func newLaneRefreshPair(t *testing.T, monitorRestoreMode bool) *laneRefreshPair {
	t.Helper()
	root := t.TempDir()
	sidecar := &refreshableCodexCLI{}
	runner := newFakeClaudeRunner()
	pair := &laneRefreshPair{sidecar: sidecar, runner: runner}
	build := func(stateDir string, restoreMode bool, lane string) *claudeWorkload {
		cli := sidecar.cli(t)
		cli.lane = lane
		// A lane that names a role names a run of it too: the lane's managed
		// config carries both in the addresses it renders (k3s_mcp_lane.go), so
		// a role without an incarnation is not a lane a pod could have started.
		// One per role rather than one shared, because that is what a paired pod
		// mints (main.go) and what lets the sidecar tell the two apart.
		cli.laneIncarnation = lane + "run1"
		cli.agentURL = loopbackAgentURL(defaultAddr)
		if lane == laneMonitor {
			cli.agentURL += managerLanePathPrefix
		}
		c, err := newClaudeWorkload(claudeConfig{
			StateDir:    stateDir,
			Model:       platformDefaultModel,
			Binary:      defaultCodexRunnerBinary,
			RestoreMode: restoreMode,
			Runner:      runner,
			Logger:      testLogger(),
			CLI:         cli,
		})
		if err != nil {
			t.Fatalf("new %s lane at %s: %v", lane, stateDir, err)
		}
		return c
	}
	parentState := filepath.Join(root, "state")
	pair.parent = build(parentState, false, laneParent)
	pair.monitor = build(managerMonitorStateDir(parentState), monitorRestoreMode, laneMonitor)
	pairManagerLanes(pair.parent, pair.monitor)
	pair.srv = httptest.NewServer(routes(testLogger(), &agent{claude: pair.parent, monitor: pair.monitor}))
	t.Cleanup(func() {
		pair.srv.Close()
		pair.parent.Close()
		pair.monitor.Close()
	})
	return pair
}

// seedBothLanes installs a revision the way a boot does, so a later refresh has
// something to change rather than everything to add.
func (p *laneRefreshPair) seedBothLanes(t *testing.T) {
	t.Helper()
	for _, lane := range []*claudeWorkload{p.parent, p.monitor} {
		if !lane.isReady() {
			continue
		}
		if err := lane.cli.(codexCLI).ensureHome(lane.homeDir, toolSurface{}); err != nil {
			t.Fatalf("seed %s: %v", lane.laneRole, err)
		}
	}
}

func (p *laneRefreshPair) post(t *testing.T, path string, wantStatus int) pluginRefresh {
	t.Helper()
	resp, err := http.Post(p.srv.URL+path, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("POST %s = %d %s, want %d", path, resp.StatusCode, body, wantStatus)
	}
	var result pluginRefresh
	if wantStatus == http.StatusOK {
		if err := json.Unmarshal(body, &result); err != nil {
			t.Fatalf("POST %s body %s: %v", path, body, err)
		}
	}
	return result
}

// installed reads one lane's own installed file, which is the only evidence
// that lane holds a revision. The reported names are the claim; this is the
// fact.
func installed(t *testing.T, lane *claudeWorkload, rel string) (string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(codexSkillsDir(lane.homeDir), monitorSkill, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return "", false
	}
	if err != nil {
		t.Fatalf("read %s's %s: %v", lane.laneRole, rel, err)
	}
	return string(data), true
}

func laneByRole(t *testing.T, lanes []laneRefresh, role string) laneRefresh {
	t.Helper()
	for _, lane := range lanes {
		if lane.Role == role {
			return lane
		}
	}
	t.Fatalf("no %s lane in %+v", role, lanes)
	return laneRefresh{}
}

// One refresh leaves the parent and its running monitor on the same revision —
// the same clone, installed into each lane's own HOME. This is the test that
// fails on the behaviour #169 ran into: the monitor kept the old rule body and
// never received workload-pods.md.
func TestOneRefreshInstallsBothLanesFromOneClone(t *testing.T) {
	pair := newLaneRefreshPair(t, false)
	pair.sidecar.set(monitoringSeed("rules v1\n", ""), "rev-168")
	pair.seedBothLanes(t)

	// Both lanes start where the boot left them: the old body, no new file.
	for _, lane := range []*claudeWorkload{pair.parent, pair.monitor} {
		if body, _ := installed(t, lane, ruleBodyPath); body != "rules v1\n" {
			t.Fatalf("%s lane seeded with %q", lane.laneRole, body)
		}
		if _, ok := installed(t, lane, workloadPodPath); ok {
			t.Fatalf("%s lane has workload-pods.md before the marketplace did", lane.laneRole)
		}
	}

	// The marketplace moves, as #169 did.
	pair.sidecar.set(monitoringSeed("rules v2 — workload pods\n", "pod rules\n"), "9e03db50da8c242b")
	result := pair.post(t, pluginRefreshPath, http.StatusOK)

	// The fact first: each lane's own installed files. This is what #169 found
	// to be wrong while the answer looked right, so it is asserted before
	// anything the refresh says about itself.
	for _, lane := range []*claudeWorkload{pair.parent, pair.monitor} {
		if body, _ := installed(t, lane, ruleBodyPath); body != "rules v2 — workload pods\n" {
			t.Errorf("%s lane's rule body = %q, want the refreshed one", lane.laneRole, body)
		}
		body, ok := installed(t, lane, workloadPodPath)
		if !ok {
			t.Errorf("%s lane never received %s — the defect #169 hit", lane.laneRole, workloadPodPath)
		} else if body != "pod rules\n" {
			t.Errorf("%s lane's %s = %q", lane.laneRole, workloadPodPath, body)
		}
	}

	// Then the claim, which has to name both lanes and the one revision.
	if result.Revision != "9e03db50da8c242b" || result.State != miniMaxSeedStateReady {
		t.Fatalf("refresh = %+v", result)
	}
	if len(result.Lanes) != 2 {
		t.Fatalf("a paired pod reported %d lanes: %+v", len(result.Lanes), result.Lanes)
	}
	for _, role := range []string{laneParent, laneMonitor} {
		lane := laneByRole(t, result.Lanes, role)
		if lane.State != miniMaxSeedStateReady || lane.Revision != "9e03db50da8c242b" {
			t.Errorf("%s lane reported %+v", role, lane)
		}
		if !strings.Contains(strings.Join(lane.Updated, ","), monitorSkill) {
			t.Errorf("%s lane did not report the skill as updated: %+v", role, lane)
		}
	}

	// One clone, not one per lane: two clones could straddle a marketplace push
	// and leave the lanes at two revisions that each looked successful.
	pair.sidecar.mu.Lock()
	clones := pair.sidecar.refreshes
	pair.sidecar.mu.Unlock()
	if clones != 1 {
		t.Errorf("sidecar clones = %d, want 1 for one refresh of both lanes", clones)
	}
}

// The monitor lane refreshes from its own running turn. Addressed at the pod,
// its refresh_skills asks the parent's gate — refused whenever the person's
// chat is idle, which is most of the time a monitor round runs.
func TestMonitorLaneRefreshesFromItsOwnTurn(t *testing.T) {
	pair := newLaneRefreshPair(t, false)
	pair.sidecar.set(monitoringSeed("rules v1\n", ""), "rev-168")
	pair.seedBothLanes(t)

	// A turn on the monitor only; the person's chat is idle.
	pair.runner.release = make(chan struct{})
	laneWrite(t, pair.srv, managerLanePathPrefix, "round")
	receiveClaudeRun(t, pair.runner.started)

	// The pod's address is the parent's gate, and the parent has no turn.
	pair.post(t, pluginRefreshTurnPath, http.StatusConflict)

	pair.sidecar.set(monitoringSeed("rules v2 — workload pods\n", "pod rules\n"), "9e03db50da8c242b")
	result := pair.post(t, managerLanePathPrefix+pluginRefreshTurnPath, http.StatusOK)
	if result.Revision != "9e03db50da8c242b" {
		t.Fatalf("the monitor's own in-turn refresh = %+v", result)
	}
	// The lane that asked is named first, and it is the monitor.
	if len(result.Lanes) != 2 || result.Lanes[0].Role != laneMonitor {
		t.Fatalf("lanes = %+v, want the asking monitor first", result.Lanes)
	}
	for _, lane := range []*claudeWorkload{pair.parent, pair.monitor} {
		if body, _ := installed(t, lane, workloadPodPath); body != "pod rules\n" {
			t.Errorf("%s lane's %s = %q after the monitor's refresh", lane.laneRole, workloadPodPath, body)
		}
	}

	// Its one refresh per turn is its own, and it does not spend the parent's.
	pair.post(t, managerLanePathPrefix+pluginRefreshTurnPath, http.StatusTooManyRequests)

	// The line about the monitor's files waits for the monitor's turn to end,
	// because a platform line inside a turn's output reads as the model's own.
	if payload, _ := pair.monitor.out.Since(0); strings.Contains(string(payload), "plugin skills refreshed") {
		t.Errorf("the monitor's refresh line must follow its turn's end marker: %q", payload)
	}
	// The person's chat is told too, and told about its own files: the parent's
	// installed skills changed under a conversation that may have read them
	// already, and that is the one thing AC-J7's transcript line is for. What it
	// is not told is anything about the monitor's round.
	parentPayload, _ := pair.parent.out.Since(0)
	if !strings.Contains(string(parentPayload), "plugin skills refreshed at 9e03db50da8c") {
		t.Errorf("the person's chat was not told its own skills changed: %q", parentPayload)
	}
	if strings.Contains(string(parentPayload), "round") || strings.Contains(string(parentPayload), "monitor lane") {
		t.Errorf("the monitor's round surfaced in the person's chat: %q", parentPayload)
	}
	close(pair.runner.release)
	waitClaudeIdle(t, pair.monitor)
	payload, _ := pair.monitor.out.Since(0)
	if !strings.Contains(string(payload), "plugin skills refreshed at 9e03db50da8c") {
		t.Errorf("the monitor's transcript lacks its refresh line: %q", payload)
	}
	if !strings.Contains(string(payload), "the parent lane:") {
		t.Errorf("the monitor was not told what became of the other lane: %q", payload)
	}
}

// The monitor lane's skills MCP has to be pointed at the lane's own route, or
// the fix above is unreachable from the thing that actually calls it.
func TestMonitorLaneSkillsMCPCallsItsOwnRefreshRoute(t *testing.T) {
	for _, name := range codexCredentialEnv {
		t.Setenv(name, "")
	}
	t.Setenv("DATA_PLANE_AGENT_ADDR", "127.0.0.1:8090")
	t.Setenv("CLAUDE_CODE_STATE_DIR", filepath.Join(t.TempDir(), "state"))
	t.Setenv(k3sMCPProxyURLEnv, "http://127.0.0.1:8093")
	t.Setenv(authSlotDirEnv, t.TempDir())
	t.Setenv(codexModelEnv, "gpt-6")
	t.Setenv(codexReasoningEffortEnv, "")
	t.Setenv(managerWorkDBMCPURLEnv, "")
	for _, tc := range []struct {
		lane managerLane
		want string
	}{
		{managerLane{}, "http://127.0.0.1:8090"},
		{managerLane{role: laneParent, incarnation: "abc"}, "http://127.0.0.1:8090"},
		{managerLane{role: laneMonitor, incarnation: "abc"}, "http://127.0.0.1:8090/monitor"},
	} {
		// Restore mode: a boot would wait out codexSidecarWait for the absent proxy.
		c, err := newCodexWorkloadFromEnv(workloadCodexManager, testLogger(), true, tc.lane)
		if err != nil {
			t.Fatalf("lane %q: %v", tc.lane.role, err)
		}
		got := c.cli.(codexCLI).agentURL
		c.Close()
		if got != tc.want {
			t.Errorf("lane %q agent URL = %q, want %q", tc.lane.role, got, tc.want)
		}
		if got+pluginRefreshTurnPath != tc.want+pluginRefreshTurnPath {
			t.Errorf("lane %q refresh route = %q", tc.lane.role, got+pluginRefreshTurnPath)
		}
	}
}

// A peer lane that cannot take the seed is reported as that, not folded into a
// success. The asking lane's own refresh still stands: its files did change.
func TestPeerLaneInstallFailureIsReported(t *testing.T) {
	pair := newLaneRefreshPair(t, false)
	pair.sidecar.set(monitoringSeed("rules v1\n", ""), "rev-168")
	pair.seedBothLanes(t)

	// The monitor's skills directory is replaced by a file, so its sync fails
	// where the parent's succeeds.
	skills := codexSkillsDir(pair.monitor.homeDir)
	if err := os.RemoveAll(skills); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skills, []byte("not a directory\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	pair.sidecar.set(monitoringSeed("rules v2 — workload pods\n", "pod rules\n"), "9e03db50da8c242b")
	result := pair.post(t, pluginRefreshPath, http.StatusOK)

	parent := laneByRole(t, result.Lanes, laneParent)
	if parent.State != miniMaxSeedStateReady || parent.Revision != "9e03db50da8c242b" {
		t.Errorf("the asking lane = %+v, want its own install to stand", parent)
	}
	monitor := laneByRole(t, result.Lanes, laneMonitor)
	if monitor.State != laneRefreshFailed {
		t.Errorf("the monitor lane = %+v, want %q", monitor, laneRefreshFailed)
	}
	if monitor.Error == "" {
		t.Error("a failed lane must say why")
	}
	if monitor.Revision != "" {
		t.Errorf("a lane that did not install reported revision %q", monitor.Revision)
	}
	// The parent's own files did change, so the top-level answer is not a lie
	// either way round — which is exactly why the lanes have to be separate.
	if body, _ := installed(t, pair.parent, workloadPodPath); body != "pod rules\n" {
		t.Errorf("the asking lane's %s = %q", workloadPodPath, body)
	}
	if payload, _ := pair.parent.out.Since(0); !strings.Contains(string(payload), "the monitor lane could not take it") {
		t.Errorf("the transcript does not say the monitor missed it: %q", payload)
	}
	// What the model is told names the lane and says not to trust it as current.
	told := renderCodexRefreshResult(result)
	if !strings.Contains(told, "monitor — not installed") ||
		!strings.Contains(told, "still on its previous skill files") {
		t.Errorf("refresh_skills result = %q", told)
	}
}

// A lane awaiting its restore is skipped rather than failed: its restore
// installs the marketplace itself, so it is a lane that will catch up.
func TestLaneAwaitingRestoreIsSkipped(t *testing.T) {
	pair := newLaneRefreshPair(t, true)
	if pair.monitor.isReady() {
		t.Fatal("the monitor lane was built ready; this test needs one awaiting restore")
	}
	pair.sidecar.set(monitoringSeed("rules v2 — workload pods\n", "pod rules\n"), "9e03db50da8c242b")
	result := pair.post(t, pluginRefreshPath, http.StatusOK)

	monitor := laneByRole(t, result.Lanes, laneMonitor)
	if monitor.State != laneRefreshSkipped {
		t.Errorf("a lane awaiting restore = %+v, want %q", monitor, laneRefreshSkipped)
	}
	if monitor.Revision != "" {
		t.Errorf("a skipped lane reported revision %q", monitor.Revision)
	}
	if laneByRole(t, result.Lanes, laneParent).State != miniMaxSeedStateReady {
		t.Error("the asking lane's refresh did not stand")
	}

	// A restart is how it catches up: the lane boots and seeds its own HOME
	// from the marketplace as it is then (ensureHome), with no refresh involved.
	restarted := managerMonitorStateDir(pair.parent.stateDir)
	cli := pair.sidecar.cli(t)
	if err := cli.ensureHome(filepath.Join(restarted, "home"), toolSurface{}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(codexSkillsDir(filepath.Join(restarted, "home")), monitorSkill, filepath.FromSlash(workloadPodPath)))
	if err != nil || string(body) != "pod rules\n" {
		t.Errorf("a restarted lane did not seed the current revision: %q, %v", body, err)
	}
}

// A pod with one conversation answers exactly as it did before lanes existed:
// no lane list, and the top-level fields are the whole of it.
func TestUnpairedPodReportsNoLanes(t *testing.T) {
	sidecar := &refreshableCodexCLI{}
	sidecar.set(monitoringSeed("rules v1\n", ""), "rev-168")
	runner := newFakeClaudeRunner()
	c, srv := newCodexTestServer(t, runner, platformDefaultModel, false, filepath.Join(t.TempDir(), "state"), sidecar.cli(t))
	if err := c.cli.(codexCLI).ensureHome(c.homeDir, toolSurface{}); err != nil {
		t.Fatal(err)
	}

	sidecar.set(monitoringSeed("rules v2 — workload pods\n", "pod rules\n"), "9e03db50da8c242b")
	resp, err := http.Post(srv.URL+pluginRefreshPath, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result pluginRefresh
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if result.Lanes != nil {
		t.Errorf("an unpaired pod reported lanes: %+v", result.Lanes)
	}
	if !strings.Contains(string(body), `"state":"ready"`) || strings.Contains(string(body), `"lanes"`) {
		t.Errorf("unpaired refresh body = %s", body)
	}
	// Its one notice says nothing about a lane it does not have.
	if payload, _ := c.out.Since(0); strings.Contains(string(payload), "lane") {
		t.Errorf("an unpaired pod's transcript mentions a lane: %q", payload)
	}
	if told := renderCodexRefreshResult(result); strings.Contains(told, "conversations") {
		t.Errorf("an unpaired pod's refresh_skills result mentions lanes: %q", told)
	}
}

// The monitor lane's own routes stay what they were otherwise: a pod-level path
// under /monitor is still refused by name rather than answered from the
// monitor's conversation.
func TestMonitorLaneStillRefusesPodLevelRefresh(t *testing.T) {
	pair := newLaneRefreshPair(t, false)
	resp, err := http.Post(pair.srv.URL+managerLanePathPrefix+pluginRefreshPath, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("the operator's refresh under /monitor = %d %s, want 404", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), managerLanePathPrefix+pluginRefreshTurnPath) {
		t.Errorf("the refusal does not name the lane's own refresh route: %s", body)
	}
}
