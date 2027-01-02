package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// AC-A5 (docs/prd/architecture.md): the platform writes nothing into the
// model's input. Behaviour tests elsewhere pin each path that used to — the
// codex config's developer_instructions, the scheduler's run header, the
// skill-change notice, the runners' platform messages and follow-up turns.
// This tripwire covers the doors those tests do not: a new instructions key,
// an appended system prompt, a CLAUDE.md or AGENTS.md written by the image.
// Finding one of these means the change needs the AC amended first.
//
// roleDoors are the one line per runner that AC-A5 완료 조건 7 admits: a role
// session's role, written and approved by the owner, passed on unchanged. Each
// must appear exactly once and is taken out before the scan, so any other use
// of the same keys still fails.
var roleDoors = map[string]string{
	"../../claude-runner/lib.mjs": "options.systemPrompt = { ...options.systemPrompt, append: role };",
	"../../codex-runner/lib.mjs":  "params.developerInstructions = role;",
}

func TestNoPromptHarnessInPlatformSources(t *testing.T) {
	forbidden := []string{
		`"instructions"`,         // MCP initialize instructions, codex config key
		"developer_instructions", // codex config
		"base_instructions",      // codex config
		"developerInstructions",  // codex app-server thread params
		"baseInstructions",       // codex app-server thread params
		"appendSystemPrompt",     // Agent SDK option
		"append-system-prompt",   // Claude Code flag
		"--system-prompt",        // Claude Code flag
		"CLAUDE.md",              // memory files the agent would load
		"AGENTS.md",
	}
	roots := []struct{ dir, ext, testSuffix string }{
		{".", ".go", "_test.go"},
		{"../../claude-runner", ".mjs", ".test.mjs"},
		{"../../codex-runner", ".mjs", ".test.mjs"},
		{"../..", ".sh", ""},
		{"../..", "Dockerfile", ""},
	}
	checked := 0
	doorsSeen := 0
	for _, root := range roots {
		entries, err := os.ReadDir(root.dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, root.ext) || (root.testSuffix != "" && strings.HasSuffix(name, root.testSuffix)) {
				continue
			}
			path := filepath.Join(root.dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			checked++
			text := string(data)
			if door, ok := roleDoors[path]; ok {
				doorsSeen++
				if n := strings.Count(text, door); n != 1 {
					t.Errorf("%s has the role door %q %d times, want once (AC-A5 완료 조건 7)", path, door, n)
				}
				text = strings.Replace(text, door, "", 1)
			}
			for _, word := range forbidden {
				if strings.Contains(text, word) {
					t.Errorf("%s contains %q: the platform must not shape the model's input with prompts (AC-A5)", path, word)
				}
			}
		}
	}
	if doorsSeen != len(roleDoors) {
		t.Fatalf("found %d of %d role door files: the guard is not looking where the runners are", doorsSeen, len(roleDoors))
	}
	if checked < 10 {
		t.Fatalf("scanned only %d files: the guard is not looking where the code is", checked)
	}

	// The claude-code system prompt is the CLI's own preset, nothing added.
	lib, err := os.ReadFile("../../claude-runner/lib.mjs")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lib), `systemPrompt: { type: "preset", preset: "claude_code" },`) {
		t.Error(`claude-runner must pass the plain claude_code preset as its system prompt (AC-A5)`)
	}
}

// AC-A5's boundary for tool definitions: a description says what the tool does,
// how it is called and how its result reads — never when to use it or what to
// do with the answer. The phrases below are the directive shapes the
// descriptions used to carry ("tell the user that time", "use it when …",
// "read it again before following it").
func TestToolDescriptionsStateFunctionOnly(t *testing.T) {
	directives := []string{"tell the user", "use it when", "before following", "you should", "you must", "remember to", "make sure", "always "}
	var walk func(where string, v any)
	walk = func(where string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for key, child := range v {
				if text, ok := child.(string); ok && key == "description" {
					lower := strings.ToLower(text)
					for _, d := range directives {
						if strings.Contains(lower, d) {
							t.Errorf("%s: description %q directs the model (%q) — state function and constraints only (AC-A5)", where, text, d)
						}
					}
					continue
				}
				walk(where, child)
			}
		case []any:
			for _, child := range v {
				walk(where, child)
			}
		case []map[string]any:
			for _, child := range v {
				walk(where, child)
			}
		}
	}
	session := sessionMCPConfig{gateway: &approvalGateway{}, repoAccess: &repoAccessClient{}, drop: newDropClient("http://drop.example", "")}
	walk("session MCP", session.toolDefinitions())
	walk("skills MCP", codexSkillsToolDefinitions(true))
	walk("scheduler MCP", schedulerToolDefinitions())
	walk("platform tools MCP", (&platformTools{sessions: &platformAPI{}, pocketAide: &platformAPI{}}).definitions())
	walk("manager work DB MCP", managerWorkDBToolDefinitions(true, workCaller{}))
}
