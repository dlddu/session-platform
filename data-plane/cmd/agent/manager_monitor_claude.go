// The monitor lane on Claude Code (AC-N11, AC-J5). The deployment chooses the
// monitor's runner; the parent lane stays Codex either way. Everything about
// the lane but its CLI is unchanged: the same MCP servers at the same lane
// addresses, the same plugin skills under the same names, a new conversation
// every turn, mid-turn messages, and the same record of what a turn did.
package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// The monitor lane's runner, from the codex ConfigMap. Unset is Codex.
	// Keep these in sync with control-plane/internal/adapter/k8s
	// (ManagerMonitor*EnvVar).
	managerMonitorRunnerEnv       = "MANAGER_MONITOR_RUNNER"
	managerMonitorClaudeModelEnv  = "MANAGER_MONITOR_CLAUDE_MODEL"
	managerMonitorClaudeEffortEnv = "MANAGER_MONITOR_CLAUDE_EFFORT"
	// The claude-code type's subscription token under a name no CLI reads, so
	// the Codex lane's refusal of CLAUDE_CODE_OAUTH_TOKEN
	// (validateCodexClientEnv) still means what it says.
	managerMonitorClaudeTokenEnv = "MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN"

	// The lane's runner is claude-runner's code on its own, newer CLI
	// (data-plane/claude-monitor-runner), so the model the lane needs does not
	// decide which CLI the claude-code sessions run.
	claudeMonitorRunnerBinaryEnv     = "CLAUDE_MONITOR_RUNNER_BIN"
	defaultClaudeMonitorRunnerBinary = "/usr/local/bin/claude-monitor-runner"

	managerMonitorRunnerCodex  = "codex"
	managerMonitorRunnerClaude = "claude"
)

// takeManagerMonitorClaudeToken reads the token and removes it from this
// process's environment, which every runner otherwise inherits.
func takeManagerMonitorClaudeToken() string {
	token := os.Getenv(managerMonitorClaudeTokenEnv)
	_ = os.Unsetenv(managerMonitorClaudeTokenEnv)
	return token
}

// newManagerMonitorFromEnv builds the monitor lane on the runner the deployment
// chose. An unknown value is an error, as the pair's own opt-in is: read as the
// default, a misspelling would look like a switch that did nothing.
func newManagerMonitorFromEnv(workload string, logger *slog.Logger, claudeToken string, lane managerLane) (*claudeWorkload, error) {
	switch raw := strings.TrimSpace(os.Getenv(managerMonitorRunnerEnv)); raw {
	case "", managerMonitorRunnerCodex:
		// Never in restore mode: see main.
		return newCodexWorkloadFromEnv(workload, logger, false, lane)
	case managerMonitorRunnerClaude:
		cfg, err := claudeMonitorConfigFromEnv(workload, logger, claudeToken, lane)
		if err != nil {
			return nil, err
		}
		return newClaudeWorkload(cfg)
	default:
		return nil, fmt.Errorf("%s must be unset, %q or %q, not %q",
			managerMonitorRunnerEnv, managerMonitorRunnerCodex, managerMonitorRunnerClaude, raw)
	}
}

// claudeMonitorCLI runs the Claude runner's monitor mode. It embeds the Codex CLI
// for what is the lane's rather than the CLI's: its sidecar, its MCP addresses,
// the marketplace fetch, the record routes and steering.
type claudeMonitorCLI struct {
	codexCLI
	// k3sMCPURL and skillsAgentURL are set once the sidecar said it holds a
	// token (ensureHome), which is before the lane takes its first prompt.
	k3sMCPURL      string
	skillsAgentURL string
}

var (
	_ agentCLI        = (*claudeMonitorCLI)(nil)
	_ steerable       = (*claudeMonitorCLI)(nil)
	_ pluginRefresher = (*claudeMonitorCLI)(nil)
	_ workReporter    = (*claudeMonitorCLI)(nil)
)

// claudeMonitorSkillsDir is where Claude Code looks for a user's own skills.
// Keep in sync with claude-runner/monitor.mjs (MONITOR_SKILLS_DIR).
func claudeMonitorSkillsDir(homeDir string) string {
	return filepath.Join(homeDir, claudeSettingsDir, "skills")
}

// argv is one monitor turn. There is no --resume whatever the caller says: the
// lane starts every turn on a fresh conversation (AC-N11 11).
func (c *claudeMonitorCLI) argv(binary, model, prompt string, _ bool) []string {
	argv := []string{binary, "--mode", "monitor"}
	for _, flag := range [][2]string{
		{"--model", model}, {"--effort", c.effort},
		{"--k3s-mcp-url", c.k3sMCPURL},
		{"--db-mcp-url", c.managerWorkDBURL},
		{"--scheduler-mcp-url", c.schedulerURL},
		{"--platform-mcp-url", c.platformToolsURL},
		{"--skills-agent", c.agentBinary},
		{"--skills-agent-url", c.skillsAgentURL},
	} {
		if flag[1] != "" {
			argv = append(argv, flag[0], flag[1])
		}
	}
	return append(argv, "--", prompt)
}

func (c *claudeMonitorCLI) newProjector(dst io.Writer) io.WriteCloser {
	return newClaudeMonitorProjector(dst)
}

// ensureHome installs the plugin skills the sidecar seeds and notes what it
// offers. There is no managed config to write: the runner's argv is the tool
// surface.
func (c *claudeMonitorCLI) ensureHome(homeDir string, _ toolSurface) error {
	sidecar := c.sidecar()
	if _, err := syncCodexSkills(claudeMonitorSkillsDir(homeDir), codexSkillsFromSeed(sidecar.plugins, c.log()), c.log()); err != nil {
		return err
	}
	c.k3sMCPURL, c.skillsAgentURL = "", ""
	if !sidecar.configured {
		return nil
	}
	// The lane's own K3s MCP address, not the pod's — this runner is the
	// monitor lane too, so the approval-gated tools are off its surface for the
	// same reason they are off Codex's (k3s_mcp_lane.go, AC-J6 monitor
	// exception). The embedded codexCLI derives it, so the two runners cannot
	// disagree about what the monitor may call.
	mcpURL, err := c.laneK3SMCPURL()
	if err != nil {
		return err
	}
	c.k3sMCPURL, c.skillsAgentURL = mcpURL, c.agentURL
	return nil
}

func (c *claudeMonitorCLI) installPluginSeed(homeDir string, seed pluginSeed) (pluginRefresh, error) {
	return installSkillsSeed(claudeMonitorSkillsDir(homeDir), seed, c.log())
}

// claudeMonitorConfigFromEnv configures the Claude monitor lane. It takes no auth
// slot: the slot holds the Codex login, and this lane signs in with the
// platform's Claude token.
func claudeMonitorConfigFromEnv(workload string, logger *slog.Logger, token string, lane managerLane) (claudeConfig, error) {
	if lane.role != laneMonitor {
		return claudeConfig{}, errors.New("only the monitor lane runs on Claude Code")
	}
	if token == "" {
		return claudeConfig{}, fmt.Errorf("%s=%s needs %s", managerMonitorRunnerEnv, managerMonitorRunnerClaude, managerMonitorClaudeTokenEnv)
	}
	if strings.ContainsAny(token, " \t\r\n") {
		return claudeConfig{}, errors.New(managerMonitorClaudeTokenEnv + " must be a single token without whitespace")
	}
	effort := strings.TrimSpace(os.Getenv(managerMonitorClaudeEffortEnv))
	if effort != "" && !slices.Contains(claudeEfforts, effort) {
		return claudeConfig{}, fmt.Errorf("%s must be one of %s, got %q", managerMonitorClaudeEffortEnv, strings.Join(claudeEfforts, ", "), effort)
	}
	base, err := codexLaneCLIFromEnv(workload, logger, lane)
	if err != nil {
		return claudeConfig{}, err
	}
	base.effort = effort
	runTimeout, err := claudeRunTimeoutFromEnv()
	if err != nil {
		return claudeConfig{}, err
	}
	otel, err := codexOTelFromEnv()
	if errors.Is(err, errOTelIncomplete) {
		logger.Warn("monitor lane telemetry is off: its credential is incomplete", "err", err)
	} else if err != nil {
		return claudeConfig{}, err
	}
	runEnv := []string{claudeOAuthTokenEnv + "=" + token}
	if telemetry := otel.claudeRunEnvAs(os.Getenv(sessionIDEnv), base.workloadName(), lane.role); telemetry != nil {
		// Metrics stay off in a manager pod, as they are for Codex
		// (codex_config.go): every round is a new conversation, so each would
		// add its own series.
		runEnv = append(append(runEnv, telemetry...), "OTEL_METRICS_EXPORTER=none")
	}
	redact := append(codexRedactionLiterals(), token)
	proof, err := monitorProofFromEnv(lane)
	if err != nil {
		return claudeConfig{}, err
	}
	if proof != "" {
		runEnv = append(runEnv, monitorProofEnv+"="+proof)
		redact = append(redact, proof)
	}
	return claudeConfig{
		StateDir:       lane.stateDir,
		Model:          env(managerMonitorClaudeModelEnv, platformDefaultModel),
		Binary:         env(claudeMonitorRunnerBinaryEnv, defaultClaudeMonitorRunnerBinary),
		Runner:         execCommandRunner{},
		Logger:         logger,
		Redact:         normaliseRedactionLiterals(redact),
		RunTimeout:     runTimeout,
		CLI:            &claudeMonitorCLI{codexCLI: base},
		RunEnv:         runEnv,
		ScrollbackFile: scrollbackMirrorPath(lane.stateDir),
	}, nil
}
