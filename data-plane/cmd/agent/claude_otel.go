package main

import (
	"errors"
	"log/slog"
	"os"
)

// A claude-code session's telemetry goes to the same Grafana Cloud OTLP
// gateway as codex's, configured the same way: the type ConfigMap's
// otel-endpoint and otel-username and the type Secret's otel-token, wired by
// the control plane only in subscription mode, where the CLI container already
// holds a credential (AC-E7). Keep in sync with
// control-plane/internal/adapter/k8s (ClaudeCodeOTel*EnvVar).
const (
	claudeOTelEndpointEnv = "CLAUDE_CODE_OTEL_ENDPOINT"
	claudeOTelUsernameEnv = "CLAUDE_CODE_OTEL_USERNAME"
	claudeOTelTokenEnv    = "CLAUDE_CODE_OTEL_TOKEN"
)

// claudeOTelFromEnv reads the claude-code telemetry destination. An
// incomplete credential turns telemetry off with a warning, as for codex.
func claudeOTelFromEnv(logger *slog.Logger) (codexOTel, error) {
	otel, err := otelFromEnv(claudeOTelEndpointEnv, claudeOTelUsernameEnv, claudeOTelTokenEnv)
	if errors.Is(err, errOTelIncomplete) {
		logger.Warn("claude-code telemetry is off: its credential is incomplete", "err", err)
		return codexOTel{}, nil
	}
	return otel, err
}

// claudeRunEnv is the environment the Claude Code CLI reads to export its
// metrics, events and traces (code.claude.com/docs/en/monitoring-usage). The
// identity and cumulative temporality are codex's. Content goes in too
// (2026-12-01 user decision): prompts, responses, tool arguments and tool
// output — so whatever a tool reads, a secret included, reaches Grafana
// Cloud; the output redaction does not cover telemetry. Raw API bodies stay
// out. The header differs: Claude Code's OpenTelemetry SDK does not
// percent-decode it, so `Basic%20…` would go out literally, and it takes the
// space as is.
func (o codexOTel) claudeRunEnv(sessionID string) []string {
	return o.claudeRunEnvAs(sessionID, workloadClaudeCode, "")
}

// claudeRunEnvAs is claudeRunEnv under another workload's and lane's identity,
// for the manager's monitor lane.
func (o codexOTel) claudeRunEnvAs(sessionID, workload, lane string) []string {
	if o.endpoint == "" {
		return nil
	}
	identity := (codexOTel{endpoint: o.endpoint}).runEnv(sessionID, workload, lane)
	env := []string{
		"CLAUDE_CODE_ENABLE_TELEMETRY=1",
		"OTEL_METRICS_EXPORTER=otlp",
		"OTEL_LOGS_EXPORTER=otlp",
		"OTEL_TRACES_EXPORTER=otlp",
		"CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1",
		"OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf",
		"OTEL_EXPORTER_OTLP_ENDPOINT=" + o.endpoint,
		"OTEL_LOG_USER_PROMPTS=1",
		"OTEL_LOG_ASSISTANT_RESPONSES=1",
		"OTEL_LOG_TOOL_DETAILS=1",
		"OTEL_LOG_TOOL_CONTENT=1",
	}
	env = append(env, identity...)
	if o.authorization != "" {
		env = append(env, otelHeadersEnv+"=Authorization="+o.authorization)
	}
	return env
}

// claudeOTelRedactionLiterals are the telemetry token and the header built
// from it, kept out of the person's output like the other credentials.
func claudeOTelRedactionLiterals(otel codexOTel) []string {
	literals := []string{os.Getenv(claudeOTelTokenEnv)}
	if otel.authorization != "" {
		literals = append(literals, otel.authorization, otel.authorization[len("Basic "):])
	}
	return literals
}
