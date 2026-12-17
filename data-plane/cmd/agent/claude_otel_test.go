package main

import (
	"io"
	"log/slog"
	"reflect"
	"slices"
	"testing"
)

func TestClaudeRunEnv(t *testing.T) {
	otel := codexOTel{endpoint: "https://g/otlp", authorization: "Basic MTIzOnRvaw=="}
	want := []string{
		"CLAUDE_CODE_ENABLE_TELEMETRY=1",
		"OTEL_METRICS_EXPORTER=otlp",
		"OTEL_LOGS_EXPORTER=otlp",
		"OTEL_TRACES_EXPORTER=otlp",
		"CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1",
		"OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf",
		"OTEL_EXPORTER_OTLP_ENDPOINT=https://g/otlp",
		"OTEL_LOG_USER_PROMPTS=1",
		"OTEL_LOG_ASSISTANT_RESPONSES=1",
		"OTEL_LOG_TOOL_DETAILS=1",
		"OTEL_LOG_TOOL_CONTENT=1",
		"OTEL_RESOURCE_ATTRIBUTES=service.namespace=session-platform,service.instance.id=9f2e," +
			"session.id=9f2e,session.workload=claude-code",
		"OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE=cumulative",
		"OTEL_EXPORTER_OTLP_HEADERS=Authorization=Basic MTIzOnRvaw==",
	}
	if got := otel.claudeRunEnv("9f2e"); !reflect.DeepEqual(got, want) {
		t.Errorf("claudeRunEnv = %q, want %q", got, want)
	}
	if got := (codexOTel{}).claudeRunEnv("9f2e"); got != nil {
		t.Errorf("no telemetry = %q, want nothing", got)
	}
	for _, e := range otel.claudeRunEnv("9f2e") {
		if e == "OTEL_LOG_RAW_API_BODIES=1" {
			t.Error("raw API bodies are beyond what the person chose to send")
		}
	}
}

// A half-delivered credential is telemetry off, never a failed pod.
func TestClaudeOTelFromEnv(t *testing.T) {
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	t.Setenv(claudeOTelEndpointEnv, "https://g/otlp")
	t.Setenv(claudeOTelUsernameEnv, "123")
	t.Setenv(claudeOTelTokenEnv, "")
	if got, err := claudeOTelFromEnv(quiet); err != nil || got != (codexOTel{}) {
		t.Errorf("incomplete = %+v, %v; want telemetry off", got, err)
	}
	t.Setenv(claudeOTelTokenEnv, "tok")
	got, err := claudeOTelFromEnv(quiet)
	if err != nil || got.endpoint != "https://g/otlp" || got.authorization == "" {
		t.Fatalf("complete = %+v, %v", got, err)
	}
	literals := claudeOTelRedactionLiterals(got)
	for _, want := range []string{"tok", got.authorization, got.authorization[len("Basic "):]} {
		if !slices.Contains(literals, want) {
			t.Errorf("redaction misses %q", want)
		}
	}
	t.Setenv(claudeOTelEndpointEnv, "http://g/otlp")
	if _, err := claudeOTelFromEnv(quiet); err == nil {
		t.Error("a token over plain http must be refused")
	}
}
