package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeProc struct {
	pid  string
	comm string
	args []string
	home string
	kib  int64
}

func writeFakeProc(t *testing.T, procDir string, p fakeProc) {
	t.Helper()
	dir := filepath.Join(procDir, p.pid)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"comm":    p.comm + "\n",
		"cmdline": strings.Join(p.args, "\x00") + "\x00",
		"environ": "PATH=/usr/bin\x00HOME=" + p.home + "\x00",
		"status":  "Name:\t" + p.comm + "\nVmRSS:\t   " + itoa(p.kib) + " kB\nThreads:\t3\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func itoa(v int64) string { return strings.TrimSpace(string(mustJSON(v))) }

func newTestSampler(t *testing.T) (*processMemorySampler, *bytes.Buffer, string) {
	t.Helper()
	root := t.TempDir()
	procDir := filepath.Join(root, "proc")
	cgroupDir := filepath.Join(root, "cgroup")
	session := filepath.Join(root, "session")
	for _, d := range []string{procDir, cgroupDir, session} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	parent, monitor := filepath.Join(session, "state"), filepath.Join(session, "state-monitor")
	for _, p := range []fakeProc{
		{"1", "agent", []string{"/agent"}, "/root", 20 << 10},
		{"40", "node", []string{"node", "/opt/codex-runner/runner.mjs"}, parent + "/home", 80 << 10},
		{"41", "codex", []string{"codex", "app-server"}, parent + "/home", 600 << 10},
		{"42", "codex", []string{"codex", "app-server"}, parent + "/home", 100 << 10},
		{"50", "node", []string{"node", "/opt/codex-runner/runner.mjs"}, monitor + "/home", 70 << 10},
		{"51", "codex", []string{"codex", "app-server"}, monitor + "/home", 150 << 10},
		{"60", "agent", []string{"/agent", "codex-skills-mcp", "--secret=x"}, parent + "/home", 15 << 10},
	} {
		writeFakeProc(t, procDir, p)
	}
	if err := os.MkdirAll(filepath.Join(procDir, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	cg := map[string]string{
		"memory.current": "943718400\n",
		"memory.max":     "1073741824\n",
		"memory.events":  "low 0\nhigh 0\nmax 12\noom 2\noom_kill 1\noom_group_kill 0\n",
	}
	for name, body := range cg {
		if err := os.WriteFile(filepath.Join(cgroupDir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var logs bytes.Buffer
	s := newProcessMemorySampler(map[string]string{laneParent: parent, laneMonitor: monitor}, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	s.procDir, s.cgroupDir = procDir, cgroupDir
	s.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	return s, &logs, session
}

// The point of the sampler: it says which lane and which program holds the
// memory, and an agent helper is named by its subcommand, never its flags.
func TestProcessMemorySampleGroupsByLaneAndProgram(t *testing.T) {
	s, _, _ := newTestSampler(t)
	got := s.sample()

	if got.CgroupCurrent != 943718400 || got.CgroupMax != 1073741824 || got.OOMKills != 1 {
		t.Fatalf("cgroup = %d/%d oom %d", got.CgroupCurrent, got.CgroupMax, got.OOMKills)
	}
	want := map[[2]string][2]int64{
		{laneParent, "codex"}:                  {700 << 20, 2},
		{laneParent, "node"}:                   {80 << 20, 1},
		{laneMonitor, "codex"}:                 {150 << 20, 1},
		{laneMonitor, "node"}:                  {70 << 20, 1},
		{"", "agent"}:                          {20 << 20, 1},
		{laneParent, "agent codex-skills-mcp"}: {15 << 20, 1},
	}
	if len(got.Groups) != len(want) {
		t.Fatalf("groups = %+v", got.Groups)
	}
	for _, g := range got.Groups {
		w, ok := want[[2]string{g.Lane, g.Process}]
		if !ok || g.RSS != w[0] || int64(g.Count) != w[1] {
			t.Errorf("group %+v, want %v", g, w)
		}
	}
	if got.Groups[0].Process != "codex" || got.Groups[0].Lane != laneParent {
		t.Errorf("largest group first: %+v", got.Groups[0])
	}
	if len(got.Top) != processMemoryTopN || got.Top[0].PID != 41 {
		t.Errorf("top = %+v", got.Top)
	}
	if strings.Contains(string(mustJSON(got)), "secret") {
		t.Error("a process argument other than the agent subcommand leaked into the sample")
	}
}

func TestProcessMemoryGroupsFoldPastTheCap(t *testing.T) {
	var procs []processMemoryProc
	for i := 0; i < processMemoryMaxGroups+3; i++ {
		procs = append(procs, processMemoryProc{PID: i + 2, Process: "p" + itoa(int64(i)), RSS: int64(100 - i)})
	}
	groups := groupProcs(procs)
	if len(groups) != processMemoryMaxGroups {
		t.Fatalf("groups = %d, want %d", len(groups), processMemoryMaxGroups)
	}
	last := groups[len(groups)-1]
	if last.Process != "other" || last.Count != 4 {
		t.Fatalf("folded group = %+v", last)
	}
}

// The sample lands beside the state directory, and the next container of the
// same pod logs it: after an OOM kill that is the only record left.
func TestProcessMemorySampleOutlivesTheContainer(t *testing.T) {
	s, logs, session := newTestSampler(t)
	s.tick(context.Background())

	path := filepath.Join(session, processMemorySampleFile)
	if s.samplePath != path {
		t.Fatalf("sample path = %q, want %q", s.samplePath, path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "container memory near its limit") || !strings.Contains(logs.String(), "41:parent/codex=600MiB") {
		t.Fatalf("no warning with the top processes near the limit: %s", logs)
	}

	next, nextLogs, _ := newTestSampler(t)
	next.samplePath = path
	next.reportPrevious()
	if !strings.Contains(nextLogs.String(), "previous container's last memory sample") || !strings.Contains(nextLogs.String(), "41:parent/codex=600MiB") {
		t.Fatalf("previous sample not reported: %s", nextLogs)
	}
}

func TestProcessMemoryWarnsAtMostOncePerMinute(t *testing.T) {
	s, logs, _ := newTestSampler(t)
	at := time.Unix(1_800_000_000, 0)
	s.now = func() time.Time { return at }
	s.tick(context.Background())
	at = at.Add(30 * time.Second)
	s.tick(context.Background())
	if n := strings.Count(logs.String(), "container memory near its limit"); n != 1 {
		t.Fatalf("warnings = %d, want 1", n)
	}
	at = at.Add(31 * time.Second)
	s.tick(context.Background())
	if n := strings.Count(logs.String(), "container memory near its limit"); n != 2 {
		t.Fatalf("warnings = %d, want 2", n)
	}
}

func TestProcessMemoryExportIsOTLPJSON(t *testing.T) {
	var mu sync.Mutex
	var gotAuth, gotType, gotPath string
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		gotAuth, gotType, gotPath = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.URL.Path
		body, _ = io.ReadAll(r.Body)
	}))
	defer srv.Close()

	s, _, _ := newTestSampler(t)
	s.exporter = newOTLPMemoryExporter(codexOTel{endpoint: srv.URL + "/otlp", authorization: "Basic abc"}, "sess1", workloadCodexManager)
	s.tick(context.Background())

	mu.Lock()
	defer mu.Unlock()
	if gotPath != "/otlp/v1/metrics" || gotAuth != "Basic abc" || gotType != "application/json" {
		t.Fatalf("request = %s auth %q type %q", gotPath, gotAuth, gotType)
	}
	var parsed struct {
		ResourceMetrics []struct {
			Resource struct {
				Attributes []otlpAttr `json:"attributes"`
			} `json:"resource"`
			ScopeMetrics []struct {
				Metrics []struct {
					Name  string `json:"name"`
					Gauge struct {
						DataPoints []otlpPoint `json:"dataPoints"`
					} `json:"gauge"`
				} `json:"metrics"`
			} `json:"scopeMetrics"`
		} `json:"resourceMetrics"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatal(err)
	}
	names := map[string]int{}
	for _, m := range parsed.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		names[m.Name] = len(m.Gauge.DataPoints)
	}
	for name, n := range map[string]int{
		"session.process.memory.rss":         6,
		"session.process.count":              6,
		"session.container.memory.usage":     1,
		"session.container.memory.limit":     1,
		"session.container.memory.oom_kills": 1,
	} {
		if names[name] != n {
			t.Errorf("%s: %d points, want %d (all: %v)", name, names[name], n, names)
		}
	}
}

func TestProcessMemoryExporterOffWithoutDestination(t *testing.T) {
	if e := newOTLPMemoryExporter(codexOTel{}, "s", workloadCodexManager); e != nil {
		t.Fatal("exporter without an endpoint")
	}
}
