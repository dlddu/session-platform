package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The two Codex workloads run codex's app server through a small Node runner,
// codex-runner (data-plane/codex-runner), on the claude-code runner
// (AC-E2~E5): queue, bounds, cursor, archive and resume flag are
// claudeWorkload's. This file is the CLI-specific half; the managed config is
// codex_config.go's, the plugin skills codex_skills.go's, the skills MCP
// codex_skills_mcp.go's and the output projection codex_stream.go's.
//
// codex-manager (docs/prd/codex-workload.md, AC-J1~J8) is the long-lived chat
// session: no shell, a ChatGPT login made through a device code the runner
// forwards (AC-J3) and kept in the pool slot this pod mounts, and a session
// database the sidecar serves from the same slot (AC-N6). codex-task (docs/prd/codex-task-workload.md,
// AC-M1~M4) is the coding session: claude-code's tool level, and a login that
// lives in the pool slot this pod mounts (AC-M2, docs/prd/agent-auth-pool.md).
// In both, the only platform secret in the pod is the K3s MCP token, and it
// stays in the loopback k3s-mcp-proxy sidecar (AC-J6).
const (
	workloadCodexManager = "codex-manager"
	workloadCodexTask    = "codex-task"
	// legacyWorkloadCodexChat is codex-manager's name before the 2026-11-17
	// rename. A pod written by a control plane older than the rename carries it
	// in DATA_PLANE_WORKLOAD, so the switch in main still accepts it; the agent
	// reports the current name either way (AC-J1).
	legacyWorkloadCodexChat = "codex-chat"

	// Keep in sync with control-plane/internal/adapter/k8s (CodexModelEnvVar).
	codexModelEnv                = "CODEX_MODEL"
	codexReasoningEffortEnv      = "CODEX_REASONING_EFFORT"
	codexRunnerBinaryEnv         = "CODEX_RUNNER_BIN"
	managerMonitorCodexModelEnv  = "MANAGER_MONITOR_CODEX_MODEL"
	managerMonitorCodexEffortEnv = "MANAGER_MONITOR_CODEX_EFFORT"
	// codex's telemetry goes straight to Grafana Cloud's OTLP gateway. The
	// endpoint is the gateway's base URL (…grafana.net/otlp); username is the
	// stack's numeric instance id and token an access policy token with
	// logs/metrics/traces:write. Unset endpoint exports nothing. Keep in sync
	// with control-plane/internal/adapter/k8s (CodexOTel*EnvVar).
	codexOTelEndpointEnv = "CODEX_OTEL_ENDPOINT"
	codexOTelUsernameEnv = "CODEX_OTEL_USERNAME"
	codexOTelTokenEnv    = "CODEX_OTEL_TOKEN"
	// The variables codex's OpenTelemetry SDK reads itself. The runner passes
	// exactly these through to codex (codex-runner/lib.mjs, minimalEnv), so
	// the token reaches the exporter without ever being written into the
	// managed config.toml, which is archived with HOME.
	otelHeadersEnv            = "OTEL_EXPORTER_OTLP_HEADERS"
	otelResourceAttributesEnv = "OTEL_RESOURCE_ATTRIBUTES"
	// codex exports metrics as delta, which Grafana Cloud (Mimir) drops: only
	// target_info arrived. Cumulative is what it ingests.
	otelMetricsTemporalityEnv = "OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE"
	defaultCodexRunnerBinary  = "/usr/local/bin/codex-runner"

	// codexSkillsDirEnv tells the skills MCP which directory it serves.
	codexSkillsDirEnv = "CODEX_SKILLS_DIR"
	// codexAgentURLEnv tells the skills MCP where the agent listens on
	// loopback, for refresh_skills (AC-J7).
	codexAgentURLEnv = "SESSION_PLATFORM_AGENT_URL"
	// The agent binary doubles as two helpers, selected by its first argument
	// (runAgentSubcommand): the stdio skills MCP that codex spawns, and the
	// config renderer the image build runs its surface check against.
	codexSkillsMCPCommand    = "skills-mcp"
	codexRenderConfigCommand = "codex-render-config"
	defaultCodexAgentBinary  = "/agent"

	codexK3SServerName    = "k3s"
	codexSkillsServerName = "skills"
	// codexManagerWorkDBServerName is the sidecar's manager work DB MCP (AC-N6).
	codexManagerWorkDBServerName = "db"
	// codexSchedulerServerName is the sidecar's scheduler MCP (AC-P1).
	codexSchedulerServerName = "scheduler"
	// codexPlatformToolsServerName is the sidecar's platform tools MCP (AC-J10).
	// Keep in sync with claude-runner/monitor.mjs (MONITOR_SERVERS).
	codexPlatformToolsServerName = "platform"

	// The slot login file of both codex types and its HOME place (AC-M2,
	// AC-N6).
	codexAuthFile    = "auth.json"
	codexAuthHomeRel = codexConfigDirName + "/" + codexAuthFile

	// The sidecar starts with this container, not before it, and its
	// marketplace clone may still be running; the wait covers both. Past it
	// the session runs without what the sidecar did not deliver (AC-J5).
	codexSidecarWait = 90 * time.Second
)

// codexReasoningEfforts is AC-M4's list.
var codexReasoningEfforts = []string{"minimal", "low", "medium", "high", "xhigh"}

// codexCLI is the agentCLI for codex-runner. It takes no provider address and
// no key: the runner's codex child signs in with a ChatGPT account — the
// session's own (AC-J3) or its slot's (AC-M2).
type codexCLI struct {
	monitorAuth bool
	// task selects codex-task's surface (AC-M1) over codex-manager's (AC-J5).
	task bool
	// effort is the session's reasoning effort (AC-M4) or the type's
	// ConfigMap default (AC-J1), empty for the model's default.
	effort string
	// k3sProxyURL is the loopback k3s-mcp-proxy sidecar (AC-J6).
	k3sProxyURL string
	// agentBinary is what codex spawns as the skills MCP.
	agentBinary string
	// agentURL is this agent on loopback, which the skills MCP's
	// refresh_skills calls (AC-J7); empty offers no refresh tool. On a paired
	// manager it carries the lane's own prefix, for the reason the database and
	// scheduler addresses do: the in-turn refresh may only run under a running
	// turn, and the turn it means is the caller's (manager_lane.go).
	agentURL string
	// managerWorkDBURL is the sidecar's manager work DB MCP (AC-N6), codex-manager only;
	// empty registers no `db` server.
	managerWorkDBURL string
	// schedulerURL is the sidecar's scheduler MCP (AC-P1); empty registers no
	// `scheduler` server.
	schedulerURL string
	// platformToolsURL is the sidecar's platform tools MCP (AC-J10),
	// codex-manager only; empty registers no `platform` server.
	platformToolsURL string
	// otelEndpoint is the OTLP/HTTP base URL (codexOTelEndpointEnv); empty
	// renders no [otel] table.
	otelEndpoint string
	// lane is this workload's manager lane, empty for a single-lane manager or
	// codex-task; it names the telemetry's environment and the lane this
	// workload reaches the K3s MCP as (AC-N11).
	lane string
	// laneIncarnation is this run of that lane. It goes into the lane's K3s MCP
	// address beside the role, so the sidecar can tell this run from an earlier
	// one — the same reason the work database and the scheduler carry it.
	laneIncarnation string
	// probeSidecar reads what the sidecar offers; a field so tests need no
	// server. It reports what it learned even when it also returns an error.
	probeSidecar func(proxyURL string) (codexSidecar, error)
	// refreshSidecar asks the sidecar to clone the marketplace again (AC-J7);
	// a field for the same reason.
	refreshSidecar func(proxyURL string) (miniMaxRefreshResult, error)
	logger         *slog.Logger
}

func newCodexCLI(k3sProxyURL string, logger *slog.Logger) codexCLI {
	return codexCLI{k3sProxyURL: k3sProxyURL, agentBinary: agentExecutable(), logger: logger}
}

// agentExecutable is this binary's path, for the CLIs that spawn it back as a
// stdio MCP server.
func agentExecutable() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		return exe
	}
	return defaultCodexAgentBinary
}

func (c codexCLI) workloadName() string {
	if c.task {
		return workloadCodexTask
	}
	return workloadCodexManager
}

// argv is one runner invocation (AC-J2). The model is always passed, the
// platform-default sentinel included, so the runner — not this side — decides
// what an unset model means. The prompt follows "--", so a prompt that starts
// with "--" can never change a platform-controlled flag. --resume follows
// AC-E4: only after the first successful run. codex-manager's argv carries no
// mode, so the runner's default is the narrow surface.
func (c codexCLI) argv(binary, model, prompt string, resume bool) []string {
	if model == "" {
		model = platformDefaultModel
	}
	argv := []string{binary}
	if c.task {
		argv = append(argv, "--mode", "task")
	}
	argv = append(argv, "--model", model)
	if c.effort != "" {
		argv = append(argv, "--effort", c.effort)
	}
	// The monitor lane starts every turn on a fresh conversation (AC-N11 11).
	// Where it stands is in the slot's records, which every round reads again;
	// carrying the run's earlier turns only grows the context each round pays
	// for and lets a stale turn's account stand in for what the records say.
	if resume && c.lane != laneMonitor {
		argv = append(argv, "--resume")
	}
	return append(argv, "--", prompt)
}

// argvWithAttachments is argv plus this turn's attachments (AC-J5).
//
// Each `--image` is a path this agent minted in the session's own attachment
// directory, so the runner builds `{"type":"localImage","path":…}` input items
// from paths the model never chose and cannot substitute — the reason this is
// an input path and not a restored `view_image` tool.
//
// Each `--document` is a path to text this agent already extracted, which the
// runner turns into one more `text` input item. A document takes that route
// because the model has no way to read a PDF itself and giving it one would be
// the surface change this whole design avoids (codex_documents.go).
func (c codexCLI) argvWithAttachments(binary, model, prompt string, resume bool, attachments []resolvedAttachment) []string {
	argv := c.argv(binary, model, prompt, resume)
	// The prompt is the single positional after `--`, so the attachments go in
	// front of it rather than being appended.
	cut := len(argv) - 2
	flags := make([]string, 0, len(attachments)*2)
	for _, a := range attachments {
		if a.IsDocument() {
			// A document reaches the model as text, so the runner is handed the
			// file holding that text rather than the document itself. The agent
			// wrote it; the runner only reads it and makes it an input item,
			// which is why this adds no tool to the model's surface.
			flags = append(flags, "--document", a.TextPath)
			continue
		}
		flags = append(flags, "--image", a.Path)
	}
	return append(append(append([]string{}, argv[:cut]...), flags...), argv[cut:]...)
}

func (c codexCLI) schedulerStateURL() string {
	return schedulerStateURLFor(c.schedulerURL)
}

// managerWorkDBMCPURL makes this workload the relay's workReporter
// (session_work_records.go). Without it no type in this package implements that
// interface, so the relay's capability check fails on every slot and every work
// read answers 501 — "this session keeps no work records" about a slot that
// keeps them. codex-task leaves managerWorkDBURL empty, which is the real 501.
func (c codexCLI) managerWorkDBMCPURL() string {
	return c.managerWorkDBURL
}

func (codexCLI) newProjector(dst io.Writer) io.WriteCloser {
	return newCodexStreamProjector(dst)
}

// ensureHome makes the platform-owned parts of HOME match this pod: the
// plugin skills the sidecar seeds, and a config.toml naming exactly the tool
// surface AC-J5 allows. Both are redone on every boot and restore, so an
// archive can never bring back a previous pod's skills or MCP servers. What
// the sidecar cannot deliver in time is left out rather than failing the pod.
func (c codexCLI) ensureHome(homeDir string, _ toolSurface) error {
	sidecar := c.sidecar()
	skillsDir := codexSkillsDir(homeDir)
	skills := codexSkillsFromSeed(sidecar.plugins, c.log())
	if _, err := syncCodexSkills(skillsDir, skills, c.log()); err != nil {
		return err
	}
	cfg := codexConfig{
		monitorAuth:      c.monitorAuth,
		task:             c.task,
		agentBinary:      c.agentBinary,
		home:             homeDir,
		skillsDir:        skillsDir,
		managerWorkDBURL: c.managerWorkDBURL,
		schedulerURL:     c.schedulerURL,
		platformToolsURL: c.platformToolsURL,
		otelEndpoint:     c.otelEndpoint,
	}
	if cfg.otelEndpoint != "" {
		cfg.otelEnvironment = c.workloadName()
		if c.lane != "" {
			cfg.otelEnvironment += "/" + c.lane
		}
	}
	if sidecar.configured {
		mcpURL, err := c.laneK3SMCPURL()
		if err != nil {
			return err
		}
		cfg.k3sMCPURL = mcpURL
		// Only a sidecar holding a token has a marketplace to refresh.
		cfg.agentURL = c.agentURL
	}
	return writeCodexConfig(filepath.Join(homeDir, codexConfigDirName, codexConfigFileName), renderCodexConfig(cfg))
}

// sidecar asks the K3s MCP proxy what it has. No proxy means no K3s MCP and
// no plugin skills, which is a session, not a failure (AC-J5, AC-J6).
func (c codexCLI) sidecar() codexSidecar {
	if c.k3sProxyURL == "" {
		return codexSidecar{}
	}
	probe := c.probeSidecar
	if probe == nil {
		probe = func(proxyURL string) (codexSidecar, error) {
			return fetchCodexSidecar(proxyURL, codexSidecarWait)
		}
	}
	sidecar, err := probe(c.k3sProxyURL)
	if err != nil {
		c.log().Warn("codex K3s MCP sidecar did not deliver everything; running without it",
			"configured", sidecar.configured, "plugins", len(sidecar.plugins), "err", err)
	}
	return sidecar
}

func (c codexCLI) log() *slog.Logger {
	if c.logger == nil {
		return slog.Default()
	}
	return c.logger
}

// validateState is the type-neutral integrity check (AC-E5), after dropping
// codex's per-process helper links. codex links its own binary into
// $CODEX_HOME/tmp/arg0-linux on start and removes the links on exit, but a run
// the agent killed (timeout, kill switch) leaves them behind, and they are
// absolute links the archive refuses. This is the one hook between a drained
// run and the archive; on the restore path the archive's own symlink check has
// already run, so there is nothing for it to drop.
func (codexCLI) validateState(root string) error {
	if err := os.RemoveAll(filepath.Join(root, "home", codexConfigDirName, "tmp", "arg0-linux")); err != nil {
		return fmt.Errorf("drop codex helper links: %w", err)
	}
	return validateRestoredAgentState(root)
}

// codexCredentialEnv is every credential variable codex (0.166.0), the Claude
// CLI in the same image, or any CLI the platform ships could pick up on its
// own. The control plane injects none of them; refusing to start on any is
// defence in depth, and the runner hands its codex child a fixed minimal
// environment besides (AC-J3). The same list feeds output redaction.
var codexCredentialEnv = append([]string{
	"ANTHROPIC_AUTH_TOKEN",
	"CODEX_API_KEY", "CODEX_ACCESS_TOKEN", "CODEX_GITHUB_PERSONAL_ACCESS_TOKEN",
	"AZURE_OPENAI_API_KEY", "GITHUB_TOKEN", "GH_TOKEN",
}, miniMaxCredentialEnv...)

// validateCodexClientEnv is AC-J6's placement rule: the K3s MCP proxy is a
// sidecar in this pod, so its address must be loopback on its own port, and
// the workload container holds no credential under any name a CLI would read.
func validateCodexClientEnv() (string, error) {
	proxy := os.Getenv(k3sMCPProxyURLEnv)
	if err := validateLoopbackSidecarEndpoint(proxy, k3sMCPProxyPort); err != nil {
		return "", fmt.Errorf("codex K3s MCP proxy endpoint: %w", err)
	}
	for _, name := range codexCredentialEnv {
		if os.Getenv(name) != "" {
			return "", fmt.Errorf("codex container must not receive %s", name)
		}
	}
	return proxy, nil
}

// validateLoopbackSidecarEndpoint is validateHelperEndpoint's mirror image: a
// sidecar is reached on loopback, and a pod-network address would mean the
// token holder had been moved out of this pod, where anything on the network
// could reach it.
func validateLoopbackSidecarEndpoint(raw string, wantPort int) error {
	if raw == "" {
		return errors.New("must be set")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return errors.New("must be a URL")
	}
	if parsed.Scheme != "http" || parsed.User != nil {
		return errors.New("must be a plain http URL")
	}
	host, portText, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		return errors.New("must include a host and port")
	}
	if port, err := strconv.Atoi(portText); err != nil || port != wantPort {
		return fmt.Errorf("must use port %d", wantPort)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return errors.New("must be a loopback IP; the proxy is a sidecar in this pod")
	}
	if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New("must be a bare host and port; its clients append their own paths")
	}
	return nil
}

// codexLaneCLIFromEnv is what a lane is told about its pod: the sidecar, the
// agent and the MCP addresses, each the lane's own. Whichever CLI runs the lane
// takes these from here, so a lane cannot be addressed two ways.
func codexLaneCLIFromEnv(workload string, logger *slog.Logger, lane managerLane) (codexCLI, error) {
	proxy, err := validateCodexClientEnv()
	if err != nil {
		return codexCLI{}, err
	}
	cli := newCodexCLI(proxy, logger)
	cli.lane = lane.role
	cli.laneIncarnation = lane.incarnation
	cli.agentURL = loopbackAgentURL(env("DATA_PLANE_AGENT_ADDR", defaultAddr))
	if cli.schedulerURL, err = schedulerMCPURLFromEnv(os.Getenv); err != nil {
		return codexCLI{}, err
	}
	// The monitor lane's refresh_skills calls its own conversation's route. The
	// refresh is the pod's — one clone, installed into both lanes — but the
	// in-turn gate is the *caller's* running turn, so a monitor that asked at
	// the pod's address would be asking whether the person's chat is mid-turn
	// (manager_lane.go, managerLanePaths).
	if lane.role == laneMonitor {
		cli.agentURL += managerLanePathPrefix
	}
	// A lane registers the scheduler as itself, for the reason it calls the
	// database as itself: the address is what says which conversation a round
	// runs in, so a lane cannot register a schedule that fires in the other
	// one — and the monitor's watching never surfaces in the person's chat
	// (AC-P4).
	if cli.schedulerURL != "" && lane.role != "" {
		if cli.schedulerURL, err = schedulerLaneMCPURL(cli.schedulerURL, lane.role, lane.incarnation); err != nil {
			return codexCLI{}, err
		}
	}
	if workload == workloadCodexTask {
		cli.task = true
	} else {
		if cli.managerWorkDBURL, err = managerWorkDBMCPURLFromEnv(); err != nil {
			return codexCLI{}, err
		}
		if cli.platformToolsURL, err = platformToolsMCPURLFromEnv(os.Getenv); err != nil {
			return codexCLI{}, err
		}
		// A lane calls the database as itself. Deriving the address here rather
		// than taking one from the environment keeps the lane's identity tied to
		// the workload the platform started as that lane (AC-N11).
		if cli.managerWorkDBURL != "" && lane.role != "" {
			if cli.managerWorkDBURL, err = managerWorkDBLaneMCPURL(cli.managerWorkDBURL, lane.role, lane.incarnation); err != nil {
				return codexCLI{}, err
			}
		}
	}
	return cli, nil
}

// monitorProofEnv carries the monitor lane's per-run proof to its runner.
const monitorProofEnv = "SESSION_MONITOR_PROOF"

// monitorProofFromEnv mints the proof that lets the manager work database tell
// the monitor lane from any other loopback caller, empty for a lane or a pod
// that has none.
func monitorProofFromEnv(lane managerLane) (string, error) {
	path := os.Getenv("MONITOR_LANE_PROOF_FILE")
	if lane.role != laneMonitor || path == "" {
		return "", nil
	}
	return newMonitorProof(path)
}

// newCodexWorkloadFromEnv builds a codex agent from the pod environment the
// control plane injects (AC-J1, AC-J6; AC-M1, AC-M2, AC-M4).
//
// lane is which lane of a manager pair this workload is (AC-N11,
// manager_lane.go). The zero lane is a workload that is the only one in its pod,
// which is every type but a paired manager and every manager created before the
// pair.
func newCodexWorkloadFromEnv(workload string, logger *slog.Logger, restoreMode bool, lane managerLane) (*claudeWorkload, error) {
	cli, err := codexLaneCLIFromEnv(workload, logger, lane)
	if err != nil {
		return nil, err
	}
	runTimeout, err := claudeRunTimeoutFromEnv()
	if err != nil {
		return nil, err
	}
	model := env(codexModelEnv, platformDefaultModel)
	effortKey := codexReasoningEffortEnv
	if lane.role == laneMonitor && !cli.task {
		model = env(managerMonitorCodexModelEnv, model)
		if os.Getenv(managerMonitorCodexEffortEnv) != "" {
			effortKey = managerMonitorCodexEffortEnv
		}
	}
	effort := os.Getenv(effortKey)
	// Both types keep their ChatGPT login in a pool slot (AC-M2, AC-N6). A
	// manager's two lanes share one slot object: the login is one file, and one
	// process's lock is what keeps their copies from racing (auth_slot.go).
	slot := lane.slot
	if slot == nil {
		slot, err = newAuthSlotFromEnv(codexAuthFile, codexAuthHomeRel, logger)
		if err != nil {
			return nil, err
		}
	}
	// codex-manager's effort is only ever the ConfigMap default (AC-J1).
	if effort != "" && !slices.Contains(codexReasoningEfforts, effort) {
		return nil, fmt.Errorf("%s must be one of %s, got %q", effortKey, strings.Join(codexReasoningEfforts, ", "), effort)
	}
	cli.effort = effort
	otel, err := codexOTelFromEnv()
	if errors.Is(err, errOTelIncomplete) {
		logger.Warn("codex telemetry is off: its credential is incomplete", "err", err)
	} else if err != nil {
		return nil, err
	}
	cli.otelEndpoint = otel.endpoint
	stateDir := env("CLAUDE_CODE_STATE_DIR", defaultClaudeStateDir)
	if lane.stateDir != "" {
		stateDir = lane.stateDir
	}
	redact := codexRedactionLiterals()
	runEnv := otel.runEnv(os.Getenv(sessionIDEnv), cli.workloadName(), lane.role)
	proof, err := monitorProofFromEnv(lane)
	if path := os.Getenv("MONITOR_LANE_PROOF_FILE"); lane.role == laneParent && path != "" {
		proof, err = newMonitorProof(path + ".parent")
	}
	if err != nil {
		return nil, err
	}
	if proof != "" {
		runEnv = append(runEnv, monitorProofEnv+"="+proof)
		redact = append(redact, proof)
		cli.monitorAuth = true
	}
	var role *roleInstructions
	if cli.task && lane.role == "" {
		// codex-task is the one codex type a role session runs on (AC-R1).
		var mcpURL string
		if cli.k3sProxyURL != "" {
			if mcpURL, err = k3sProxyMCPURL(cli.k3sProxyURL); err != nil {
				return nil, err
			}
		}
		role = roleSessionFromEnv(func() string { return mcpURL }, stateDir)
	}
	return newClaudeWorkload(claudeConfig{
		Role:        role,
		StateDir:    stateDir,
		Model:       model,
		Binary:      env(codexRunnerBinaryEnv, defaultCodexRunnerBinary),
		RestoreMode: restoreMode,
		Runner:      execCommandRunner{},
		Logger:      logger,
		Redact:      redact,
		RunTimeout:  runTimeout,
		CLI:         cli,
		AuthSlot:    slot,
		RunEnv:      runEnv,
		// Each lane has its own state directory, so each keeps its own.
		ScrollbackFile: scrollbackMirrorPath(stateDir),
	})
}

// codexOTel is where codex's telemetry goes and how it signs in there.
type codexOTel struct {
	endpoint string
	// authorization is the HTTP Authorization value, empty when the
	// endpoint needs none.
	authorization string
}

// errOTelIncomplete is a username without its token or the reverse: the
// Secret and the ConfigMap arrive separately, so the session runs without
// telemetry rather than failing to start over it.
var errOTelIncomplete = errors.New("telemetry username and token must be set together")

// codexOTelFromEnv reads codex's telemetry destination (CODEX_OTEL_*).
func codexOTelFromEnv() (codexOTel, error) {
	return otelFromEnv(codexOTelEndpointEnv, codexOTelUsernameEnv, codexOTelTokenEnv)
}

// otelFromEnv reads a telemetry destination from the three variables a
// workload's pod carries. The endpoint is a base URL: each signal's /v1/...
// path goes after it. Username and token come as a pair, and a credential is
// only ever sent over https.
func otelFromEnv(endpointEnv, usernameEnv, tokenEnv string) (codexOTel, error) {
	raw := strings.TrimSpace(os.Getenv(endpointEnv))
	user := strings.TrimSpace(os.Getenv(usernameEnv))
	token := strings.TrimSpace(os.Getenv(tokenEnv))
	if raw == "" {
		return codexOTel{}, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return codexOTel{}, fmt.Errorf("%s must be an http(s) URL, got %q", endpointEnv, raw)
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return codexOTel{}, fmt.Errorf("%s must be a bare base URL without credentials, query or fragment", endpointEnv)
	}
	if (user == "") != (token == "") {
		return codexOTel{}, fmt.Errorf("%s and %s: %w", usernameEnv, tokenEnv, errOTelIncomplete)
	}
	out := codexOTel{endpoint: strings.TrimRight(raw, "/")}
	if token != "" {
		if parsed.Scheme != "https" {
			return codexOTel{}, fmt.Errorf("%s must be https when a token is set", endpointEnv)
		}
		out.authorization = "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+token))
	}
	return out, nil
}

// runEnv is what one codex workload's runner is given for telemetry: the
// credential as an OTLP header, and a resource identity naming the session
// and lane, which Grafana Cloud turns into the job and instance labels. Each
// lane gets its own, so the pod's two agents are two instances.
func (o codexOTel) runEnv(sessionID, workload, lane string) []string {
	if o.endpoint == "" {
		return nil
	}
	instance := sessionID
	if instance == "" {
		instance = "unknown"
	}
	name := workload
	if lane != "" {
		instance += "/" + lane
		name += "/" + lane
	}
	attrs := []string{
		"service.namespace=session-platform",
		"service.instance.id=" + otelResourceValue(instance),
		"session.id=" + otelResourceValue(sessionID),
		"session.workload=" + otelResourceValue(name),
	}
	env := []string{
		otelResourceAttributesEnv + "=" + strings.Join(attrs, ","),
		otelMetricsTemporalityEnv + "=cumulative",
	}
	if o.authorization != "" {
		// The header list is W3C-baggage encoded: the space is %20.
		env = append(env, otelHeadersEnv+"=Authorization="+url.PathEscape(o.authorization))
	}
	return env
}

// otelResourceValue keeps a value from breaking the OTEL_RESOURCE_ATTRIBUTES
// list. codex's SDK does not percent-decode values, so the list's separators
// are replaced rather than escaped; the values are the platform's own (a hex
// session id, fixed workload and lane names), so nothing real is lost.
var otelResourceUnsafe = strings.NewReplacer(",", "_", "=", "_", " ", "_", "%", "_")

func otelResourceValue(v string) string { return otelResourceUnsafe.Replace(v) }

func codexRedactionLiterals() []string {
	literals := credentialLiteralsFromEnv()
	for _, name := range codexCredentialEnv {
		literals = append(literals, os.Getenv(name))
	}
	// The telemetry token is in this container on purpose; neither it nor
	// the header built from it may reach the person's output.
	literals = append(literals, os.Getenv(codexOTelTokenEnv))
	if otel, err := codexOTelFromEnv(); err == nil && otel.authorization != "" {
		literals = append(literals, otel.authorization, strings.TrimPrefix(otel.authorization, "Basic "))
	}
	return normaliseRedactionLiterals(literals)
}

// runAgentSubcommand runs the helper modes selected by the first argument and
// reports whether it handled one. Neither starts the HTTP agent.
func runAgentSubcommand(args []string, stdin io.Reader, stdout, stderr io.Writer) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case autoArchivePreStopCmd:
		return runAutoArchivePreStop(args[1:], stdout, stderr), true
	case claudeReaperCommand:
		return runClaudeReaper(args[1:], stderr), true
	case codexSkillsMCPCommand:
		logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
		if err := serveCodexSkillsMCP(stdin, stdout, os.Getenv(codexSkillsDirEnv), os.Getenv(codexAgentURLEnv), logger); err != nil {
			fmt.Fprintln(stderr, "skills-mcp:", err)
			return 1, true
		}
		return 0, true
	case githubCredentialsMCPCommand:
		return runGitHubCredentialsMCP(args[1:], stdin, stdout, stderr), true
	case codexRenderConfigCommand:
		if len(args) < 2 || len(args) > 3 || strings.TrimSpace(args[1]) == "" ||
			(len(args) == 3 && args[2] != "chat" && args[2] != "task") {
			fmt.Fprintln(stderr, "usage: agent codex-render-config <home> [chat|task]")
			return 2, true
		}
		task := len(args) == 3 && args[2] == "task"
		if err := renderCodexConfigForHome(args[1], task); err != nil {
			fmt.Fprintln(stderr, "codex-render-config:", err)
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// renderCodexConfigForHome writes the config a session of the given mode with
// a configured K3s MCP sidecar gets, for the image build's surface check: the
// widest tool surface a session of that mode can have is the one that has to
// pass it.
func renderCodexConfigForHome(home string, task bool) error {
	home, err := filepath.Abs(home)
	if err != nil {
		return err
	}
	skillsDir := codexSkillsDir(home)
	if err := os.MkdirAll(skillsDir, 0o700); err != nil {
		return err
	}
	mcpURL, err := k3sProxyMCPURL("http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(k3sMCPProxyPort)))
	if err != nil {
		return err
	}
	agentBinary := defaultCodexAgentBinary
	if exe, err := os.Executable(); err == nil && exe != "" {
		agentBinary = exe
	}
	cfg := codexConfig{task: task, k3sMCPURL: mcpURL, agentBinary: agentBinary, home: home, skillsDir: skillsDir,
		agentURL:     loopbackAgentURL(defaultAddr),
		schedulerURL: "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(k3sMCPProxyPort)) + schedulerMCPPath}
	if !task {
		cfg.managerWorkDBURL = "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(k3sMCPProxyPort)) + managerWorkDBMCPPath
		cfg.platformToolsURL = "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(k3sMCPProxyPort)) + platformToolsMCPPath
	}
	return writeCodexConfig(filepath.Join(home, codexConfigDirName, codexConfigFileName), renderCodexConfig(cfg))
}

// loopbackAgentURL is the agent's own listen address as the skills MCP reaches
// it on loopback, or "" when the agent does not listen there.
func loopbackAgentURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return ""
	}
	if host != "" {
		ip := net.ParseIP(host)
		if host != "localhost" && (ip == nil || !(ip.IsLoopback() || ip.IsUnspecified())) {
			return ""
		}
	}
	return "http://" + net.JoinHostPort("127.0.0.1", port)
}
