package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	processMemoryInterval  = 15 * time.Second
	processMemoryWarnRatio = 0.8
	processMemoryWarnEvery = time.Minute
	processMemoryTopN      = 5
	// Past this many groups the smallest fold into "other": a codex-task turn
	// can start arbitrary commands, and each distinct name would be a series.
	processMemoryMaxGroups   = 8
	processMemorySampleFile  = ".memory-sample.json"
	processMemoryExportEvery = 10 * time.Minute
)

// processMemorySampler records what each process in this container holds in
// memory. The container's own usage says that the limit was reached, not which
// lane or which program reached it.
type processMemorySampler struct {
	procDir    string
	cgroupDir  string
	lanes      []processLane
	samplePath string
	exporter   *otlpMemoryExporter
	logger     *slog.Logger
	now        func() time.Time

	lastWarn      time.Time
	lastExportErr time.Time
}

type processLane struct {
	name string
	home string
}

type memorySample struct {
	At            time.Time            `json:"at"`
	CgroupCurrent int64                `json:"cgroupCurrentBytes"`
	CgroupMax     int64                `json:"cgroupMaxBytes,omitempty"`
	OOMKills      int64                `json:"oomKills"`
	Groups        []processMemoryGroup `json:"groups"`
	Top           []processMemoryProc  `json:"top"`
}

type processMemoryGroup struct {
	Lane    string `json:"lane,omitempty"`
	Process string `json:"process"`
	RSS     int64  `json:"rssBytes"`
	Count   int    `json:"count"`
}

type processMemoryProc struct {
	PID     int    `json:"pid"`
	Lane    string `json:"lane,omitempty"`
	Process string `json:"process"`
	RSS     int64  `json:"rssBytes"`
}

func newProcessMemorySampler(stateDirs map[string]string, exporter *otlpMemoryExporter, logger *slog.Logger) *processMemorySampler {
	s := &processMemorySampler{
		procDir:   "/proc",
		cgroupDir: "/sys/fs/cgroup",
		exporter:  exporter,
		logger:    logger,
		now:       time.Now,
	}
	for name, dir := range stateDirs {
		s.lanes = append(s.lanes, processLane{name: name, home: filepath.Join(filepath.Clean(dir), "home")})
		if s.samplePath == "" || name == laneParent || name == "" {
			// Beside the state directory, on the pod's emptyDir: it outlives an
			// OOM-killed container, which is when it is read.
			s.samplePath = filepath.Join(filepath.Dir(filepath.Clean(dir)), processMemorySampleFile)
		}
	}
	return s
}

// startProcessMemorySampler runs the sampler for a codex pod's lanes. Metrics
// go where codex's own telemetry goes; without that destination the sampler
// still keeps its last sample and warns near the limit.
func startProcessMemorySampler(workload, parentRole, parentStateDir string, monitor *claudeWorkload, logger *slog.Logger) {
	lanes := map[string]string{parentRole: parentStateDir}
	if monitor != nil {
		lanes[laneMonitor] = monitor.stateDir
	}
	if workload == legacyWorkloadCodexChat {
		workload = workloadCodexManager
	}
	otel, err := codexOTelFromEnv()
	if err != nil {
		otel = codexOTel{}
	}
	sampler := newProcessMemorySampler(lanes, newOTLPMemoryExporter(otel, os.Getenv(sessionIDEnv), workload), logger)
	go sampler.run(context.Background())
}

func (s *processMemorySampler) run(ctx context.Context) {
	s.reportPrevious()
	ticker := time.NewTicker(processMemoryInterval)
	defer ticker.Stop()
	for {
		s.tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// reportPrevious logs the last sample a previous container of this pod wrote.
// After an OOM kill that sample is the only record of what was using memory.
func (s *processMemorySampler) reportPrevious() {
	if s.samplePath == "" {
		return
	}
	raw, err := os.ReadFile(s.samplePath)
	if err != nil {
		return
	}
	var prev memorySample
	if err := json.Unmarshal(raw, &prev); err != nil {
		return
	}
	s.logger.Info("previous container's last memory sample",
		"at", prev.At, "cgroup_current_bytes", prev.CgroupCurrent, "cgroup_max_bytes", prev.CgroupMax,
		"oom_kills", prev.OOMKills, "top", formatTopProcs(prev.Top))
}

func (s *processMemorySampler) tick(ctx context.Context) {
	sample := s.sample()
	if s.samplePath != "" {
		if err := writeFileAtomic(s.samplePath, mustJSON(sample)); err != nil {
			s.logger.Debug("memory sample not kept", "err", err)
		}
	}
	if sample.CgroupMax > 0 && float64(sample.CgroupCurrent) >= processMemoryWarnRatio*float64(sample.CgroupMax) &&
		sample.At.Sub(s.lastWarn) >= processMemoryWarnEvery {
		s.lastWarn = sample.At
		s.logger.Warn("container memory near its limit",
			"cgroup_current_bytes", sample.CgroupCurrent, "cgroup_max_bytes", sample.CgroupMax,
			"top", formatTopProcs(sample.Top))
	}
	if s.exporter == nil {
		return
	}
	if err := s.exporter.export(ctx, sample); err != nil && sample.At.Sub(s.lastExportErr) >= processMemoryExportEvery {
		s.lastExportErr = sample.At
		s.logger.Warn("process memory metrics not exported", "err", err)
	}
}

func (s *processMemorySampler) sample() memorySample {
	out := memorySample{At: s.now()}
	out.CgroupCurrent = readInt64File(filepath.Join(s.cgroupDir, "memory.current"))
	out.CgroupMax = readInt64File(filepath.Join(s.cgroupDir, "memory.max"))
	out.OOMKills = readKeyedInt64(filepath.Join(s.cgroupDir, "memory.events"), "oom_kill")

	entries, _ := os.ReadDir(s.procDir)
	var procs []processMemoryProc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		dir := filepath.Join(s.procDir, e.Name())
		rss := readStatusKiB(filepath.Join(dir, "status"), "VmRSS:") * 1024
		if rss <= 0 {
			continue
		}
		procs = append(procs, processMemoryProc{PID: pid, Lane: s.laneOf(dir), Process: processName(dir, pid), RSS: rss})
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].RSS > procs[j].RSS })
	out.Top = procs[:min(len(procs), processMemoryTopN)]
	out.Groups = groupProcs(procs)
	return out
}

func (s *processMemorySampler) laneOf(procDir string) string {
	home := environValue(filepath.Join(procDir, "environ"), "HOME")
	for _, l := range s.lanes {
		if home == l.home || strings.HasPrefix(home, l.home+"/") {
			return l.name
		}
	}
	return ""
}

// processName is the kernel's short name, except that the agent binary's own
// helpers (pid 1 is the agent) are told apart by their subcommand.
func processName(procDir string, pid int) string {
	raw, _ := os.ReadFile(filepath.Join(procDir, "comm"))
	name := sanitizeLabel(strings.TrimSpace(string(raw)))
	if name == "" {
		name = "unknown"
	}
	if name == "agent" && pid != 1 {
		args, _ := os.ReadFile(filepath.Join(procDir, "cmdline"))
		parts := bytes.Split(args, []byte{0})
		if len(parts) > 1 && len(parts[1]) > 0 {
			name = "agent " + sanitizeLabel(string(parts[1]))
		}
	}
	return name
}

func groupProcs(procs []processMemoryProc) []processMemoryGroup {
	byKey := map[[2]string]*processMemoryGroup{}
	var groups []*processMemoryGroup
	for _, p := range procs {
		k := [2]string{p.Lane, p.Process}
		g := byKey[k]
		if g == nil {
			g = &processMemoryGroup{Lane: p.Lane, Process: p.Process}
			byKey[k] = g
			groups = append(groups, g)
		}
		g.RSS += p.RSS
		g.Count++
	}
	sort.SliceStable(groups, func(i, j int) bool { return groups[i].RSS > groups[j].RSS })
	out := make([]processMemoryGroup, 0, min(len(groups), processMemoryMaxGroups))
	var other *processMemoryGroup
	for i, g := range groups {
		if i < processMemoryMaxGroups-1 || len(groups) == processMemoryMaxGroups {
			out = append(out, *g)
			continue
		}
		if other == nil {
			other = &processMemoryGroup{Process: "other"}
		}
		other.RSS += g.RSS
		other.Count += g.Count
	}
	if other != nil {
		out = append(out, *other)
	}
	return out
}

func formatTopProcs(top []processMemoryProc) string {
	parts := make([]string, 0, len(top))
	for _, p := range top {
		lane := p.Lane
		if lane == "" {
			lane = "-"
		}
		parts = append(parts, fmt.Sprintf("%d:%s/%s=%dMiB", p.PID, lane, p.Process, p.RSS>>20))
	}
	return strings.Join(parts, " ")
}

func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		}
		if b.Len() >= 32 {
			break
		}
	}
	return b.String()
}

func readInt64File(path string) int64 {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func readKeyedInt64(path, key string) int64 {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == key {
			v, _ := strconv.ParseInt(f[1], 10, 64)
			return v
		}
	}
	return 0
}

func readStatusKiB(path, key string) int64 {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, key) {
			f := strings.Fields(strings.TrimPrefix(line, key))
			if len(f) > 0 {
				v, _ := strconv.ParseInt(f[0], 10, 64)
				return v
			}
		}
	}
	return 0
}

func environValue(path, key string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	prefix := []byte(key + "=")
	for _, kv := range bytes.Split(raw, []byte{0}) {
		if bytes.HasPrefix(kv, prefix) {
			return string(kv[len(prefix):])
		}
	}
	return ""
}

func mustJSON(v any) []byte {
	raw, _ := json.Marshal(v)
	return raw
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// otlpMemoryExporter sends the samples as OTLP/HTTP JSON to the workload's
// telemetry destination. The agent has no OTel SDK; the payload is small and
// fixed, so it is written by hand rather than adding one.
type otlpMemoryExporter struct {
	url           string
	authorization string
	sessionID     string
	workload      string
	client        *http.Client
}

func newOTLPMemoryExporter(otel codexOTel, sessionID, workload string) *otlpMemoryExporter {
	if otel.endpoint == "" {
		return nil
	}
	return &otlpMemoryExporter{
		url:           otel.endpoint + "/v1/metrics",
		authorization: otel.authorization,
		sessionID:     sessionID,
		workload:      workload,
		client:        &http.Client{Timeout: 5 * time.Second},
	}
}

var errOTLPRejected = errors.New("telemetry endpoint refused the metrics")

func (e *otlpMemoryExporter) export(ctx context.Context, s memorySample) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url, bytes.NewReader(e.payload(s)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.authorization != "" {
		req.Header.Set("Authorization", e.authorization)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%w: HTTP %d", errOTLPRejected, resp.StatusCode)
	}
	return nil
}

type otlpAttr struct {
	Key   string            `json:"key"`
	Value map[string]string `json:"value"`
}

type otlpPoint struct {
	AsInt        string     `json:"asInt"`
	TimeUnixNano string     `json:"timeUnixNano"`
	Attributes   []otlpAttr `json:"attributes,omitempty"`
}

type otlpMetric struct {
	Name  string `json:"name"`
	Unit  string `json:"unit,omitempty"`
	Gauge struct {
		DataPoints []otlpPoint `json:"dataPoints"`
	} `json:"gauge"`
}

func strAttr(k, v string) otlpAttr {
	return otlpAttr{Key: k, Value: map[string]string{"stringValue": v}}
}

func (e *otlpMemoryExporter) payload(s memorySample) []byte {
	ts := strconv.FormatInt(s.At.UnixNano(), 10)
	session := strAttr("session_id", e.sessionID)
	gauge := func(name, unit string) *otlpMetric {
		return &otlpMetric{Name: name, Unit: unit}
	}
	point := func(m *otlpMetric, v int64, attrs ...otlpAttr) {
		m.Gauge.DataPoints = append(m.Gauge.DataPoints, otlpPoint{
			AsInt: strconv.FormatInt(v, 10), TimeUnixNano: ts, Attributes: append([]otlpAttr{session}, attrs...),
		})
	}
	rss := gauge("session.process.memory.rss", "By")
	count := gauge("session.process.count", "")
	for _, g := range s.Groups {
		lane := g.Lane
		if lane == "" {
			lane = "none"
		}
		point(rss, g.RSS, strAttr("lane", lane), strAttr("process", g.Process))
		point(count, int64(g.Count), strAttr("lane", lane), strAttr("process", g.Process))
	}
	usage := gauge("session.container.memory.usage", "By")
	point(usage, s.CgroupCurrent)
	ooms := gauge("session.container.memory.oom_kills", "")
	point(ooms, s.OOMKills)
	metrics := []*otlpMetric{rss, count, usage, ooms}
	if s.CgroupMax > 0 {
		limit := gauge("session.container.memory.limit", "By")
		point(limit, s.CgroupMax)
		metrics = append(metrics, limit)
	}
	body := map[string]any{"resourceMetrics": []any{map[string]any{
		"resource": map[string]any{"attributes": []otlpAttr{
			strAttr("service.name", "session-platform-agent"),
			strAttr("service.namespace", "session-platform"),
			strAttr("service.instance.id", e.sessionID),
			strAttr("session.id", e.sessionID),
			strAttr("session.workload", e.workload),
		}},
		"scopeMetrics": []any{map[string]any{
			"scope":   map[string]string{"name": "session-platform/agent/process-memory"},
			"metrics": metrics,
		}},
	}}}
	return mustJSON(body)
}
