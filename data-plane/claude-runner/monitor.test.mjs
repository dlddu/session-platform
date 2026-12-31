import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, realpathSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { TurnInput, UsageError, parseArgs } from "./lib.mjs";
import {
  MONITOR_BUILTIN_TOOLS,
  decideMonitorTool,
  monitorOptions,
  monitorReadHook,
  parseSteerLine,
  readableByMonitor,
  steerResultLine,
} from "./monitor.mjs";

const ARGV = [
  "--mode", "monitor", "--model", "claude-opus-5-6", "--effort", "high",
  "--k3s-mcp-url", "http://127.0.0.1:8093/mcp",
  "--db-mcp-url", "http://127.0.0.1:8093/manager-work-db/mcp/lane/monitor/m1",
  "--scheduler-mcp-url", "http://127.0.0.1:8093/scheduler/mcp/lane/monitor/m1",
  "--platform-mcp-url", "http://127.0.0.1:8093/platform-tools/mcp",
  "--skills-agent", "/agent", "--skills-agent-url", "http://127.0.0.1:8090/monitor",
  "--", "--mode",
];

const withHome = async (fn) => {
  const home = realpathSync(mkdtempSync(path.join(os.tmpdir(), "monitor-home-")));
  try {
    return await fn(home);
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
};

test("an ordinary turn's arguments are unchanged by the monitor mode", () => {
  assert.equal("monitor" in parseArgs(["--", "p"]), false);
});

test("monitor mode refuses what the lane does not have", () => {
  for (const argv of [
    ["--db-mcp-url", "http://127.0.0.1:1/x", "--", "p"],
    ["--mode", "chat", "--", "p"],
    ["--mode", "monitor", "--", "p"],
    ["--mode", "monitor", "--skills-agent", "agent", "--", "p"],
    ["--mode", "monitor", "--skills-agent", "/agent", "--db-mcp-url", "http://db.example/x", "--", "p"],
    ["--mode", "monitor", "--skills-agent", "/agent", "--resume", "--", "p"],
    ["--mode", "monitor", "--skills-agent", "/agent", "--questions-url", "http://127.0.0.1:1", "--", "p"],
    ["--mode", "monitor", "--skills-agent", "/agent", "--approvals-url", "http://127.0.0.1:1", "--", "p"],
  ]) {
    assert.throws(() => parseArgs(argv), UsageError, argv.join(" "));
  }
});

test("a monitor turn gets the pod's servers, no shell, and no stored conversation", () => {
  const args = parseArgs(ARGV);
  assert.equal(args.prompt, "--mode");
  const options = monitorOptions({
    args, env: { HOME: "/h", SESSION_MONITOR_PROOF: "proof-value", CLAUDE_CODE_OAUTH_TOKEN: "tok" },
    cwd: "/w", claudeBin: "/claude", canUseTool: () => {}, stderr: () => {},
  });
  assert.deepEqual(Object.keys(options.mcpServers).sort(), ["db", "k3s", "platform", "scheduler", "skills"]);
  assert.deepEqual(options.tools, ["Skill", "Read", "ToolSearch"]);
  assert.equal(options.strictMcpConfig, true);
  assert.equal(options.persistSession, false);
  assert.equal(options.permissionMode, "default");
  assert.equal(options.settings.disableSkillShellExecution, true);
  assert.equal(options.model, "claude-opus-5-6");
  assert.equal(options.effort, "high");
  assert.equal("resume" in options || "continue" in options, false);
  // The proof and the token stay in the environment: the SDK puts this
  // configuration on the CLI's command line.
  assert.equal(options.mcpServers.db.headers.Authorization, "Bearer ${SESSION_MONITOR_PROOF}");
  assert.doesNotMatch(JSON.stringify(options), /proof-value|"tok"/);
  assert.equal(options.mcpServers.skills.env.CODEX_SKILLS_DIR, "/h/.claude/skills");

  const bare = monitorOptions({
    args: parseArgs(["--mode", "monitor", "--skills-agent", "/agent", "--", "p"]),
    env: { HOME: "/h" }, cwd: "/w", claudeBin: "/claude", canUseTool: () => {}, stderr: () => {},
  });
  assert.deepEqual(Object.keys(bare.mcpServers), ["skills"]);
  assert.equal("model" in bare, false);
});

test("the monitor's policy allows its servers and skills and denies the rest", () => {
  const policy = { servers: ["k3s", "db"], home: "/nowhere" };
  for (const name of ["mcp__k3s__session_write", "mcp__db__turn_dispatch", "Skill", "ToolSearch"]) {
    assert.equal(decideMonitorTool(name, {}, policy).allow, true, name);
  }
  for (const name of ["Bash", "Write", "Edit", "WebFetch", "Agent", "AskUserQuestion", "mcp__github__x", "mcp__k3sx__y"]) {
    assert.equal(decideMonitorTool(name, {}, policy).allow, false, name);
    assert.equal(MONITOR_BUILTIN_TOOLS.includes(name), false, name);
  }
});

test("Read is confined to the skills and the saved tool results", async () => {
  await withHome(async (home) => {
    const skill = path.join(home, ".claude", "skills", "codex-session--task-lifecycle");
    const results = path.join(home, ".claude", "projects", "-w", "id", "tool-results");
    mkdirSync(skill, { recursive: true });
    mkdirSync(results, { recursive: true });
    writeFileSync(path.join(skill, "r.md"), "r");
    writeFileSync(path.join(results, "t.json"), "{}");
    writeFileSync(path.join(home, ".claude", "projects", "-w", "transcript.jsonl"), "{}");
    writeFileSync(path.join(home, ".claude.json"), "{}");
    symlinkSync("/proc/self/environ", path.join(skill, "link"));

    assert.equal(readableByMonitor(path.join(skill, "r.md"), home), true);
    assert.equal(readableByMonitor(path.join(results, "t.json"), home), true);
    const refused = [
      "/proc/self/environ",
      path.join(skill, "link"),
      path.join(skill, "..", "..", "..", ".claude.json"),
      path.join(home, ".claude", "projects", "-w", "transcript.jsonl"),
      path.join(skill, "missing.md"),
      "relative.md",
      undefined,
    ];
    const hook = monitorReadHook({ servers: [], home });
    for (const file of refused) {
      assert.equal(readableByMonitor(file, home), false, String(file));
      const verdict = await hook({ tool_input: { file_path: file } });
      assert.equal(verdict.hookSpecificOutput.permissionDecision, "deny", String(file));
    }
    assert.deepEqual(await hook({ tool_input: { file_path: path.join(skill, "r.md") } }), { continue: true });
    const broken = await monitorReadHook(null)({ tool_input: {} });
    assert.equal(broken.hookSpecificOutput.permissionDecision, "deny");
  });
});

test("a steered message is taken while the turn is open and refused after it", async () => {
  let fire = () => {};
  const input = new TurnInput({
    prompt: "go",
    setTimer: (fn) => ((fire = fn), 1),
    clearTimer: () => (fire = () => {}),
  });
  const messages = input.messages();
  assert.equal((await messages.next()).value.message.content, "go");
  const waiting = messages.next();
  assert.equal(input.steer("stop after this one"), true);
  assert.equal((await waiting).value.message.content, "stop after this one");

  // The result may be the one the model was already writing: the turn waits
  // for the answer to the message, and its late progress line changes nothing.
  input.observe({ type: "result", subtype: "success" });
  input.observe({ type: "command_lifecycle", state: "completed" });
  assert.equal(input.closed, false);
  input.observe({ type: "system", subtype: "init" });
  fire();
  assert.equal(input.closed, false);
  input.observe({ type: "result", subtype: "success" });
  input.observe({ type: "command_lifecycle", state: "completed" });
  fire();
  assert.equal(input.closed, true);
  assert.equal(input.steer("too late"), false);
  assert.equal((await messages.next()).done, true);
});

test("steer lines speak the Codex runner's format", () => {
  assert.deepEqual(parseSteerLine('{"type":"steer","id":"steer-1","text":"hi"}'), { id: "steer-1", text: "hi" });
  for (const line of ["", "nope", '{"type":"x","id":"1","text":"a"}', '{"type":"steer","id":"1","text":""}']) {
    assert.equal(parseSteerLine(line), null, line);
  }
  assert.equal(steerResultLine("steer-1", true), '{"type":"session_platform.steer","id":"steer-1","status":"applied"}\n');
  assert.equal(JSON.parse(steerResultLine("steer-1", false)).status, "rejected");
});
