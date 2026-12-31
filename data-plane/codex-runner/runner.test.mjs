import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import {
  AgentTracker,
  DEFAULT_BACKGROUND_WAIT_MS,
  EXIT_KILLED,
  EXIT_LOGIN_FAILED,
  EXIT_OK,
  EXIT_TURN_FAILED,
  NOTICE_TYPE,
  PLATFORM_DEFAULT_MODEL,
  TurnTranslator,
  UsageError,
  agentToolRecord,
  appServerArgs,
  backgroundWaitFromEnv,
  cleanLoginLine,
  execItem,
  endedAgentsReport,
  forbiddenAction,
  minimalEnv,
  parseArgs,
  userInput,
  readDocumentTexts,
  parseSteerLine,
  parseThreadFile,
  serverRequestResponse,
  steerParams,
  STEER_TYPE,
  threadFileContent,
  threadParams,
} from "./lib.mjs";
import { inspectPromptInput } from "./surface.mjs";

const here = path.dirname(fileURLToPath(import.meta.url));

test("parseArgs reads the agent's argv and keeps the prompt whole", () => {
  assert.deepEqual(parseArgs(["--model", "gpt-6", "--resume", "--", "--help me"]), {
    model: "gpt-6",
    mode: "chat",
    effort: null,
    resume: true,
    prompt: "--help me",
    printCodexBin: false,
    images: [],
    documents: [],
    roleFile: null,
  });
  assert.equal(parseArgs(["--", "hi"]).model, PLATFORM_DEFAULT_MODEL);
  assert.equal(parseArgs(["--model", "platform-default", "--", "hi"]).resume, false);
  const task = parseArgs(["--mode", "task", "--model", "gpt-6", "--effort", "xhigh", "--", "go"]);
  assert.equal(task.mode, "task");
  assert.equal(task.effort, "xhigh");
  for (const bad of [
    [], ["hi"], ["--model"], ["--model", "", "--", "x"], ["--", "a", "b"], ["--bogus", "--", "x"],
    ["--mode", "shell", "--", "x"], ["--mode", "--", "x"], ["--effort", "max", "--", "x"], ["--effort", "", "--", "x"],
  ]) {
    assert.throws(() => parseArgs(bad), UsageError, JSON.stringify(bad));
  }
});

// AC-R1: a role session's role reaches the thread as its developer
// instructions, on start and on resume alike.
test("a role session's role becomes the thread's developer instructions", () => {
  const args = parseArgs(["--mode", "task", "--role-file", "/session/role-instructions.md", "--", "go"]);
  assert.equal(args.roleFile, "/session/role-instructions.md");
  for (const bad of [["--role-file", "role.md", "--", "x"], ["--role-file", "--", "x"], ["--role-file"]]) {
    assert.throws(() => parseArgs(bad), UsageError, JSON.stringify(bad));
  }
  const params = threadParams(PLATFORM_DEFAULT_MODEL, "/w", { mode: "task", role: "# 개발·운영" });
  assert.equal(params.developerInstructions, "# 개발·운영");
  assert.equal("developerInstructions" in threadParams(PLATFORM_DEFAULT_MODEL, "/w", { mode: "task" }), false);
});

test("parseArgs collects one --image per attachment of the turn", () => {
  const one = parseArgs(["--", "what is this?", ]);
  assert.deepEqual(one.images, []);
  const two = parseArgs(["--image", "/s/attachments/aa.png", "--image", "/s/attachments/bb.jpg", "--", "two photos"]);
  assert.deepEqual(two.images, ["/s/attachments/aa.png", "/s/attachments/bb.jpg"]);
  assert.equal(two.prompt, "two photos");
  // Attachments with no words: the composer allows it, so the runner must too.
  const only = parseArgs(["--image", "/s/attachments/aa.png", "--", ""]);
  assert.deepEqual(only.images, ["/s/attachments/aa.png"]);
  assert.equal(only.prompt, "");
  // A path that looks like a flag is still a value, and a missing one throws.
  assert.deepEqual(parseArgs(["--image", "--resume", "--", "x"]).images, ["--resume"]);
  for (const bad of [["--image", "--", "x"], ["--image"], ["--image", "", "--", "x"]]) {
    assert.throws(() => parseArgs(bad), UsageError, JSON.stringify(bad));
  }
});

test("parseArgs collects one --document per document of the turn", () => {
  assert.deepEqual(parseArgs(["--", "hi"]).documents, []);
  const two = parseArgs([
    "--document", "/s/attachments/aa.extracted.txt",
    "--document", "/s/attachments/bb.extracted.txt",
    "--", "두 문서 차이가 뭐야?",
  ]);
  assert.deepEqual(two.documents, ["/s/attachments/aa.extracted.txt", "/s/attachments/bb.extracted.txt"]);
  // Photos and documents in one message, each on its own flag.
  const both = parseArgs(["--image", "/s/a.png", "--document", "/s/b.extracted.txt", "--", "x"]);
  assert.deepEqual(both.images, ["/s/a.png"]);
  assert.deepEqual(both.documents, ["/s/b.extracted.txt"]);
  for (const bad of [["--document", "--", "x"], ["--document"], ["--document", "", "--", "x"]]) {
    assert.throws(() => parseArgs(bad), UsageError, JSON.stringify(bad));
  }
});

test("readDocumentTexts reads what the agent extracted and reports what it cannot", () => {
  const files = { "/a.txt": "FIRST DOC BODY", "/b.txt": "SECOND DOC BODY", "/blank.txt": "   " };
  const notices = [];
  const got = readDocumentTexts(
    ["/a.txt", "/blank.txt", "/missing.txt", "/b.txt"],
    (p) => {
      if (!(p in files)) throw new Error("ENOENT");
      return files[p];
    },
    (m) => notices.push(m),
  );
  // The two readable ones, in order; the blank and the missing one are
  // dropped with a notice rather than silently.
  assert.deepEqual(got, ["FIRST DOC BODY", "SECOND DOC BODY"]);
  assert.equal(notices.length, 2);
  assert.deepEqual(readDocumentTexts(undefined, () => ""), []);
});

test("userInput carries a document's text as its own item", () => {
  const doc = "[첨부 문서: contract.pdf]\n<<<ATTACHMENT-TEXT\nTEST SENTENCE\n>>>ATTACHMENT-TEXT";
  assert.deepEqual(userInput("이 문서 요약해줘", [], [doc]), [
    { type: "text", text: "이 문서 요약해줘", text_elements: [] },
    { type: "text", text: doc, text_elements: [] },
  ]);
  // Documents only, with no words of the person's own.
  assert.deepEqual(userInput("", [], [doc]), [{ type: "text", text: doc, text_elements: [] }]);
  // A photo and a document together: the document's text first, then the image.
  assert.deepEqual(userInput("둘 다 봐줘", ["/a.png"], [doc]), [
    { type: "text", text: "둘 다 봐줘", text_elements: [] },
    { type: "text", text: doc, text_elements: [] },
    { type: "localImage", path: "/a.png" },
  ]);
  // An empty document text contributes nothing rather than an empty item.
  assert.deepEqual(userInput("x", [], [""]), [{ type: "text", text: "x", text_elements: [] }]);
});

test("userInput puts text and localImage items in one turn input", () => {
  assert.deepEqual(userInput("hello"), [{ type: "text", text: "hello", text_elements: [] }]);
  assert.deepEqual(userInput("look", ["/a.png", "/b.jpg"]), [
    { type: "text", text: "look", text_elements: [] },
    { type: "localImage", path: "/a.png" },
    { type: "localImage", path: "/b.jpg" },
  ]);
  // Attachment-only: no empty text item rides along.
  assert.deepEqual(userInput("", ["/a.png"]), [{ type: "localImage", path: "/a.png" }]);
  assert.deepEqual(userInput(""), []);
  // `detail` is left unset so codex applies its own default (2026-12-17).
  for (const item of userInput("x", ["/a.png"])) {
    assert.equal(Object.hasOwn(item, "detail"), false);
  }
});

test("steerParams carries text only, so a photo is never silently dropped", () => {
  // A message with attachments is refused before it reaches a steer (the agent
  // answers 422 and the caller queues the whole message), so steer's input has
  // no image item to build and must stay text-shaped.
  const params = steerParams("t1", "turn1", "more", "m1");
  assert.deepEqual(params.input, [{ type: "text", text: "more", text_elements: [] }]);
});

test("minimalEnv passes only what codex needs", () => {
  const env = minimalEnv(
    { HOME: "/h", PATH: "/bin", LANG: "C.UTF-8", TZ: "UTC", OPENAI_API_KEY: "sk", K3S_MCP_TOKEN: "t", SSL_CERT_FILE: "" },
    "/h/.codex",
  );
  assert.deepEqual(env, { HOME: "/h", PATH: "/bin", LANG: "C.UTF-8", TZ: "UTC", CODEX_HOME: "/h/.codex" });
  assert.equal(minimalEnv({ HOME: "/h", SSL_CERT_FILE: "/ca.pem" }, "/c").SSL_CERT_FILE, "/ca.pem");
  const otel = minimalEnv(
    { HOME: "/h", OTEL_RESOURCE_ATTRIBUTES: "session.id=s", OTEL_EXPORTER_OTLP_HEADERS: "Authorization=Basic%20x", CODEX_OTEL_TOKEN: "t" },
    "/c",
  );
  assert.equal(otel.OTEL_RESOURCE_ATTRIBUTES, "session.id=s");
  assert.equal(otel.OTEL_EXPORTER_OTLP_HEADERS, "Authorization=Basic%20x");
  assert.equal(
    minimalEnv({ HOME: "/h", OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE: "cumulative" }, "/c")
      .OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE,
    "cumulative",
  );
  assert.equal(otel.CODEX_OTEL_TOKEN, undefined);
  assert.equal(minimalEnv({ SESSION_MONITOR_PROOF: "lane-only" }, "/c").SESSION_MONITOR_PROOF, "lane-only");
});

test("threadParams pins the read-only, never-ask surface", () => {
  assert.deepEqual(threadParams(PLATFORM_DEFAULT_MODEL, "/w"), {
    cwd: "/w",
    sandbox: "read-only",
    approvalPolicy: "never",
  });
  assert.equal(threadParams("gpt-6", "/w").model, "gpt-6");
  assert.equal(threadParams("gpt-6", "/w", { mode: "task" }).sandbox, "danger-full-access");
});

test("appServerArgs keeps web search off and opens the network only for codex-task", () => {
  assert.deepEqual(appServerArgs(), [
    "app-server",
    "--config", 'web_search="disabled"',
    "--config", 'approval_policy="never"',
    "--config", "sandbox_workspace_write.network_access=false",
  ]);
  const task = appServerArgs({ mode: "task", effort: "high" });
  assert.ok(task.includes("sandbox_workspace_write.network_access=true"));
  assert.ok(task.includes('model_reasoning_effort="high"'));
});

test("execItem translates app-server items into the events codex exec printed", () => {
  for (const phase of ["commentary", "final_answer"]) {
    assert.deepEqual(execItem({ id: "a", type: "agentMessage", text: "hi", phase }), { id: "a", type: "agent_message", text: "hi", phase });
  }
  assert.deepEqual(execItem({ id: "a", type: "agentMessage", text: "hi", phase: null }), { id: "a", type: "agent_message", text: "hi" });
  assert.equal(execItem({ id: "r", type: "reasoning", summary: [" "], content: [] }), null);
  assert.deepEqual(execItem({ id: "r", type: "reasoning", summary: ["x", "y"], content: [] }), { id: "r", type: "reasoning", text: "x\ny" });
  assert.deepEqual(
    execItem({ id: "m", type: "mcpToolCall", server: "k3s", tool: "ping", status: "failed", arguments: {}, result: null, error: { message: "no" } }),
    { id: "m", type: "mcp_tool_call", server: "k3s", tool: "ping", status: "failed", arguments: {}, result: null, error: { message: "no" } },
  );
  const resource = { type: "resource", resource: { uri: "urn:session:worker", text: "{}" } };
  const tool = { type: "mcpToolCall", status: "completed", server: "k3s", tool: "session_read" };
  assert.deepEqual(execItem({ ...tool, result: { content: [resource], isError: true } }).result,
    { content: [resource], structured_content: null, isError: true });
  assert.equal(execItem({ id: "c", type: "commandExecution", command: "ls", status: "inProgress" }).status, "in_progress");
  assert.equal(execItem({ id: "f", type: "fileChange", changes: [{ path: "a", kind: { type: "update" } }], status: "declined" }).status, "failed");
  assert.equal(execItem({ id: "w", type: "webSearch", query: "q" }).type, "web_search");
  const spawn = execItem({
    id: "s", type: "collabAgentToolCall", tool: "spawnAgent", status: "completed", senderThreadId: "t",
    receiverThreadIds: ["c"], prompt: "go", agentsStates: { c: { status: "running", message: null } },
  });
  assert.equal(spawn.tool, "spawn_agent");
  assert.deepEqual(spawn.agents_states, { c: { status: "running", message: null } });
  assert.equal(execItem({ id: "s", type: "collabAgentToolCall", tool: "listAgents", status: "completed" }), null);
  for (const other of [{ id: "u", type: "userMessage" }, { id: "p", type: "plan" }, null, "x"]) {
    assert.equal(execItem(other), null);
  }
});

test("forbiddenAction is the chat kill switch for every thread's items", () => {
  assert.equal(forbiddenAction({ type: "commandExecution", command: "ls" }).forbidden, "command_execution");
  assert.equal(forbiddenAction({ type: "fileChange", changes: [] }).forbidden, "file_change");
  assert.equal(forbiddenAction({ type: "webSearch" }).forbidden, "web_search");
  assert.equal(forbiddenAction({ type: "commandExecution" }, "task"), null);
  assert.equal(forbiddenAction({ type: "mcpToolCall", server: "k3s", tool: "x" }), null);
});

test("TurnTranslator emits exec events for its own turn and closes open items", () => {
  const t = new TurnTranslator("main");
  const late = { threadId: "main", turnId: "t0", item: { id: "x", type: "subAgentActivity", kind: "completed", agentThreadId: "c" } };
  assert.deepEqual(t.translate("item/completed", late).events, []);
  assert.equal(t.turnId, null, "an item of the previous turn does not fix the translator's turn");
  assert.deepEqual(t.translate("turn/started", { threadId: "main", turn: { id: "t1" } }).events, [{ type: "turn.started" }]);
  assert.equal(t.turnId, "t1", "the turn's own turn/started fixes it");
  assert.deepEqual(t.translate("item/started", { threadId: "other", turnId: "x", item: { id: "a", type: "agentMessage", text: "no" } }).events, []);
  assert.deepEqual(t.translate("item/started", { threadId: "main", turnId: "t1", item: { id: "a", type: "agentMessage", text: "" } }).events, []);
  const call = { id: "m", type: "mcpToolCall", server: "k3s", tool: "ping", status: "inProgress" };
  assert.equal(t.translate("item/started", { threadId: "main", turnId: "t1", item: call }).events[0].type, "item.started");
  assert.deepEqual(t.translate("error", { threadId: "main", turnId: "t1", willRetry: true, error: { message: "retrying" } }).events, [{ type: "error", message: "retrying" }]);
  assert.equal(t.errorSeen, false);
  const done = t.translate("turn/completed", { threadId: "main", turn: { id: "t1", status: "completed", items: [{ ...call, status: "completed" }] } });
  assert.deepEqual(done.events.map((e) => e.type), ["item.completed", "turn.completed"]);
  assert.equal(done.outcome, "completed");

  const failed = new TurnTranslator("main", "t2");
  failed.translate("error", { threadId: "main", turnId: "t2", willRetry: false, error: { message: "quota", additionalDetails: "plus" } });
  const end = failed.translate("turn/completed", { threadId: "main", turn: { id: "t2", status: "failed", error: { message: "quota" }, items: [] } });
  assert.equal(end.outcome, "failed");
  assert.deepEqual(end.events, [{ type: "turn.failed", error: { message: "quota" } }]);
  const interrupted = new TurnTranslator("main", "t3").translate("turn/completed", { threadId: "main", turn: { id: "t3", status: "interrupted", error: null, items: [] } });
  assert.equal(interrupted.outcome, "failed");
  assert.match(interrupted.events[0].error.message, /interrupted/);
  const errored = new TurnTranslator("main", "t4");
  errored.translate("error", { threadId: "main", turnId: "t4", willRetry: false, error: { message: "x" } });
  assert.equal(errored.translate("turn/completed", { threadId: "main", turn: { id: "t4", status: "completed", items: [] } }).outcome, "failed");
});

test("AgentTracker learns agents from spawns, activity items and unknown threads", () => {
  const agents = new AgentTracker("main");
  assert.deepEqual(agents.observe("thread/started", { thread: { id: "main" } }), []);
  const spawn = { id: "s", type: "collabAgentToolCall", tool: "spawnAgent", status: "completed", senderThreadId: "main", receiverThreadIds: ["agent-0000aaaa"] };
  assert.deepEqual(agents.observe("item/completed", { threadId: "main", turnId: "t1", item: spawn }), ["Background agent 0000aaaa started."]);
  assert.deepEqual(agents.observe("item/completed", { threadId: "main", turnId: "t1", item: spawn }), [], "a second sighting is not a new agent");
  assert.deepEqual(
    agents.observe("item/completed", { threadId: "main", turnId: "t1", item: { id: "x", type: "subAgentActivity", kind: "started", agentThreadId: "agent-0000aaaa", agentPath: "/root/ada" } }),
    [],
  );
  assert.deepEqual(agents.observe("item/completed", { threadId: "main", item: { ...spawn, status: "failed", receiverThreadIds: ["never"] } }), []);
  assert.deepEqual(agents.busy().map((a) => [a.id, a.name]), [["agent-0000aaaa", "ada"]], "busy from its spawn, before its first turn");

  agents.observe("turn/started", { threadId: "agent-0000aaaa", turn: { id: "ta" } });
  assert.deepEqual(agents.observe("item/started", { threadId: "agent-0000aaaa", turnId: "ta", item: { type: "mcpToolCall", server: "k3s", tool: "ping" } }), ["· ada: k3s.ping"]);
  agents.observe("item/completed", { threadId: "agent-0000aaaa", turnId: "ta", item: { type: "agentMessage", text: "found it" } });
  assert.deepEqual(agents.observe("turn/completed", { threadId: "agent-0000aaaa", turn: { id: "ta", status: "completed" } }), ["Background agent ada finished."]);
  assert.deepEqual(agents.takeUnreported(), [], "the main turn was still running and saw the result itself");

  agents.setMainBusy(false);
  assert.deepEqual(agents.observe("turn/started", { threadId: "grandchild-1234bbbb", turn: { id: "tb" } }), ["Background agent 1234bbbb started."], "an agent's own spawns are found from their events");
  assert.match(agents.observe("turn/completed", { threadId: "grandchild-1234bbbb", turn: { id: "tb", status: "failed", error: { message: "boom" } } })[0], /failed: boom/);
  const ended = agents.takeUnreported();
  assert.deepEqual(ended.map((a) => [a.id, a.status, a.error]), [["grandchild-1234bbbb", "failed", "boom"]]);
  assert.deepEqual(agents.takeUnreported(), []);
  assert.deepEqual(agents.busy(), []);
  assert.deepEqual(agents.observe("configWarning", { summary: "x" }), []);
});

test("endedAgentsReport tells the person what each ended agent finished with", () => {
  const text = endedAgentsReport([
    { id: "a", name: "Ada", status: "completed", message: "found it" },
    { id: "b", name: "b", status: "interrupted", message: null },
    { id: "c", name: "Cy", status: "failed", error: "boom" },
  ], { stoppedAfterMs: 600000 });
  assert.doesNotMatch(text, /session-platform\]/);
  assert.match(text, /not passed to the model/);
  assert.match(text, /Ada \(a\): completed\. Final message:\nfound it/);
  assert.match(text, /- b: stopped by the platform after waiting 10 minute\(s\)\./);
  assert.match(text, /Cy \(c\): failed: boom/);
  const long = endedAgentsReport([{ id: "a", name: "a", status: "completed", message: `${"x".repeat(9000)}\nTHE-END` }]);
  assert.match(long, /\[… 816 characters cut …\]/);
  assert.match(long, /THE-END$/, "the end of a long message survives");
});

test("serverRequestResponse cancels elicitations and refuses the rest, as exec did", () => {
  assert.deepEqual(serverRequestResponse("mcpServer/elicitation/request", { mode: "form", _meta: { codex_approval_kind: "mcp_tool_call" } }), {
    result: { action: "cancel", content: null, _meta: { codex_approval_cancellation_reason: "non_interactive" } },
  });
  assert.equal(serverRequestResponse("mcpServer/elicitation/request", { mode: "url", _meta: null }).result._meta, null);
  const refused = serverRequestResponse("item/commandExecution/requestApproval", {});
  assert.equal(refused.error.code, -32000);
});

test("backgroundWaitFromEnv reads a non-negative millisecond count", () => {
  assert.equal(backgroundWaitFromEnv({}), DEFAULT_BACKGROUND_WAIT_MS);
  assert.equal(backgroundWaitFromEnv({ CODEX_RUNNER_BACKGROUND_WAIT_MS: "250" }), 250);
  for (const bad of ["", "-1", "1.5", "soon"]) {
    assert.equal(backgroundWaitFromEnv({ CODEX_RUNNER_BACKGROUND_WAIT_MS: bad }), DEFAULT_BACKGROUND_WAIT_MS, bad);
  }
});

test("cleanLoginLine strips terminal noise", () => {
  assert.equal(cleanLoginLine("\u001b[94mhttps://auth.openai.com/codex/device\u001b[0m  "), "https://auth.openai.com/codex/device");
  assert.equal(cleanLoginLine("   "), null);
  assert.equal(cleanLoginLine("WARNING: proceeding, even though we could not create PATH aliases: x"), null);
});

test("thread file round-trips and tolerates garbage", () => {
  assert.equal(parseThreadFile(threadFileContent("abc")), "abc");
  for (const bad of ["", "{", "null", '{"version":2,"threadId":"a"}', '{"version":1,"threadId":""}']) {
    assert.equal(parseThreadFile(bad), null, bad);
  }
});

test("inspectPromptInput flags shell tools and bundled skills", () => {
  const exec = { type: "function", name: "exec", description: "### `apply_patch`\n### `exec_command`\n" };
  const items = [
    { type: "additional_tools", tools: [{ type: "namespace", name: "functions", tools: [exec, { name: "view_image" }] }] },
    {
      type: "message",
      role: "developer",
      content: [
        { type: "input_text", text: "<skills_instructions>\n### Skill roots\n- `r0` = `/h/.codex/skills/.system`\n### Available skills\n- imagegen: Images. (file: r0/imagegen/SKILL.md)\n</skills_instructions>" },
      ],
    },
  ];
  const report = inspectPromptInput(items);
  assert.ok(report.tools.includes("functions.exec>exec_command"));
  assert.deepEqual(report.skills, ["imagegen"]);
  assert.equal(report.problems.length, 3, report.problems.join("\n"));

  const clean = [
    { type: "additional_tools", tools: [{ type: "namespace", name: "functions", tools: [{ ...exec, description: "### `apply_patch`\n" }] }] },
    {
      type: "message",
      role: "developer",
      content: [
        { type: "input_text", text: "<skills_instructions>\n- `r0` = `/h/.agents/skills`\n- p--s: Demo. (file: r0/p--s/SKILL.md)\n</skills_instructions>" },
      ],
    },
  ];
  assert.deepEqual(inspectPromptInput(clean).problems, []);
  assert.deepEqual(inspectPromptInput(clean).skills, ["p--s"]);
  // The chat config fails the task check: it has no shell.
  assert.equal(inspectPromptInput(clean, "task").problems.length, 1, inspectPromptInput(clean, "task").problems.join("\n"));
});

test("inspectPromptInput requires a shell in task mode", () => {
  const exec = { type: "function", name: "exec", description: "### `apply_patch`\n### `exec_command`\n" };
  const task = [
    { type: "additional_tools", tools: [{ type: "namespace", name: "functions", tools: [exec] }] },
  ];
  assert.deepEqual(inspectPromptInput(task, "task").problems, []);
  const leaky = structuredClone(task);
  leaky[0].tools[0].tools.push({ name: "view_image" }, { name: "web_search" });
  assert.equal(inspectPromptInput(leaky, "task").problems.length, 2);
  // A task config must never pass the chat check: its shell is model-visible.
  assert.ok(inspectPromptInput(task).problems.length >= 1);
});

// The end-to-end cases drive runner.mjs against a fake codex: a node script
// that answers `login status` and `login --device-auth`, and as `app-server`
// plays the JSON-RPC scenario in $CODEX_HOME/scenario.json — one list of
// steps per turn/start, plus the steps that follow a turn/interrupt — while
// recording argv, its environment and every message the runner sends.
function fakeCodex(dir) {
  const bin = path.join(dir, "codex");
  writeFileSync(
    bin,
    `#!/usr/bin/env node
const fs = require("node:fs");
const path = require("node:path");
const home = process.env.CODEX_HOME;
const argv = process.argv.slice(2);
fs.appendFileSync(path.join(home, "argv.log"), argv.join(" ") + "\\n");
fs.writeFileSync(path.join(home, "env." + argv[0] + ".log"), Object.keys(process.env).sort().map((k) => k + "=" + process.env[k]).join("\\n"));
if (argv[0] === "login" && argv[1] === "status") {
  if (fs.existsSync(path.join(home, "auth.json"))) process.exit(0);
  console.error("Not logged in");
  process.exit(1);
}
if (argv[0] === "login" && argv[1] === "--device-auth") {
  if (fs.existsSync(path.join(home, "login-fails"))) { console.error("Error logging in"); process.exit(1); }
  console.log("\\u001b[94mhttps://auth.openai.com/codex/device\\u001b[0m");
  console.log("Enter this one-time code: ABCD-1234");
  fs.writeFileSync(path.join(home, "auth.json"), "{}");
  process.exit(0);
}
const scenario = JSON.parse(fs.readFileSync(path.join(home, "scenario.json"), "utf8"));
const log = (m) => fs.appendFileSync(path.join(home, "requests.jsonl"), JSON.stringify(m) + "\\n");
const send = (m) => process.stdout.write(JSON.stringify(m) + "\\n");
// send2 puts both messages in one write, so the runner reads them in one
// chunk: a scenario's \`coalesce\` makes the race where a notification is
// handled before the response it followed deterministic instead of rare.
const send2 = (a, b) => process.stdout.write(JSON.stringify(a) + "\\n" + JSON.stringify(b) + "\\n");
let turns = 0;
let nextServerRequest = 1000;
const play = async (steps) => {
  for (const step of steps || []) {
    if (step.delay) await new Promise((r) => setTimeout(r, step.delay));
    else if (step.request) send({ id: nextServerRequest++, method: step.request.method, params: step.request.params });
    else send(step);
  }
};
const thread = (id) => ({ id, parentThreadId: null, agentNickname: null, turns: [] });
require("node:readline").createInterface({ input: process.stdin }).on("line", (line) => {
  const m = JSON.parse(line);
  log(m);
  if (m.method === "initialize") send({ id: m.id, result: { userAgent: "fake" } });
  else if (m.method === "turn/start" && scenario.turnStartFails) send({ id: m.id, error: { code: -32000, message: "turn refused" } });
  else if (m.method === "thread/start") send({ id: m.id, result: { thread: thread(scenario.threadId) } });
  else if (m.method === "thread/resume") send({ id: m.id, result: { thread: thread(m.params.threadId) } });
  else if (m.method === "turn/start") {
    const turn = scenario.turns[turns++] || { id: "extra", steps: [] };
    const answer = { id: m.id, result: { turn: { id: turn.id, status: "inProgress", items: [] } } };
    if (turn.coalesce && (turn.steps || []).length) {
      send2(answer, turn.steps[0]);
      play(turn.steps.slice(1));
    } else {
      send(answer);
      play(turn.steps);
    }
  } else if (m.method === "turn/steer") {
    if (scenario.steerFails) send({ id: m.id, error: { code: -32602, message: "expectedTurnId does not match the active turn" } });
    else send({ id: m.id, result: { turnId: m.params.expectedTurnId } });
  } else if (m.method === "turn/interrupt") {
    send({ id: m.id, result: {} });
    play((scenario.interrupts || {})[m.params.threadId]);
  }
});
`,
  );
  chmodSync(bin, 0o755);
  return bin;
}

function runRunner(home, args, scenario, extraEnv = {}, stdin = "") {
  const codexHome = path.join(home, ".codex");
  mkdirSync(codexHome, { recursive: true });
  writeFileSync(path.join(codexHome, "scenario.json"), JSON.stringify(scenario));
  rmSync(path.join(codexHome, "requests.jsonl"), { force: true });
  const result = spawnSync(process.execPath, [path.join(here, "runner.mjs"), ...args], {
    cwd: home,
    env: { HOME: home, PATH: process.env.PATH, CODEX_BIN: fakeCodex(home), OPENAI_API_KEY: "sk-leak", ...extraEnv },
    encoding: "utf8",
    timeout: 20000,
    ...(stdin ? { input: stdin } : {}),
  });
  const lines = result.stdout.split("\n").filter(Boolean).map((l) => JSON.parse(l));
  const requestsFile = path.join(codexHome, "requests.jsonl");
  const requests = existsSync(requestsFile)
    ? readFileSync(requestsFile, "utf8").split("\n").filter(Boolean).map((l) => JSON.parse(l))
    : [];
  return { status: result.status, lines, stderr: result.stderr, codexHome, requests };
}

function signedIn(home) {
  mkdirSync(path.join(home, ".codex"), { recursive: true });
  writeFileSync(path.join(home, ".codex", "auth.json"), "{}");
}

function withHome(fn) {
  const home = mkdtempSync(path.join(os.tmpdir(), "codex-runner-"));
  try {
    fn(home);
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
}

const n = (method, params) => ({ method, params });
const started = (threadId, turnId) => n("turn/started", { threadId, turn: { id: turnId, status: "inProgress", items: [] } });
const item = (threadId, turnId, it) => n("item/completed", { threadId, turnId, item: it, completedAtMs: 0 });
const itemStarted = (threadId, turnId, it) => n("item/started", { threadId, turnId, item: it, startedAtMs: 0 });
const done = (threadId, turnId, status = "completed", extra = {}) =>
  n("turn/completed", { threadId, turn: { id: turnId, status, items: [], error: null, ...extra } });
const message = (id, text) => ({ id, type: "agentMessage", text, phase: null });
// The app server announces a spawned agent only through the spawning
// thread's spawnAgent item and the agent's own events — no thread/started.
const spawned = (id) => item("th-1", "t1", {
  id: `spawn-${id}`, type: "collabAgentToolCall", tool: "spawnAgent", status: "completed",
  senderThreadId: "th-1", receiverThreadIds: [id], prompt: "go", agentsStates: { [id]: { status: "pendingInit", message: null } },
});
const activity = (id, agentPath) => item("th-1", "t1", { id: `act-${id}`, type: "subAgentActivity", kind: "started", agentThreadId: id, agentPath });
const notices = (lines) => lines.filter((l) => l.type === NOTICE_TYPE).map((l) => l.text);
const turnStarts = (requests) => requests.filter((r) => r.method === "turn/start");

test("runner signs in by device code, runs the turn and keeps the thread", () => {
  withHome((home) => {
    const first = runRunner(home, ["--model", "platform-default", "--", "hello"], {
      threadId: "th-1",
      turns: [{ id: "t1", steps: [started("th-1", "t1"), item("th-1", "t1", message("1", "hi")), done("th-1", "t1")] }],
    });
    assert.equal(first.status, EXIT_OK, first.stderr);
    assert.ok(notices(first.lines).includes("https://auth.openai.com/codex/device"), notices(first.lines).join("\n"));
    assert.ok(notices(first.lines).includes("Enter this one-time code: ABCD-1234"));
    assert.deepEqual(first.lines.filter((l) => l.type !== NOTICE_TYPE).map((l) => l.type), [
      "thread.started", "turn.started", "item.completed", "turn.completed",
    ]);
    assert.ok(first.lines.some((l) => l.type === "item.completed" && l.item.type === "agent_message" && l.item.text === "hi"));
    assert.equal(parseThreadFile(readFileSync(path.join(first.codexHome, "session-platform-thread.json"), "utf8")), "th-1");
    const env = readFileSync(path.join(first.codexHome, "env.app-server.log"), "utf8");
    assert.ok(!env.includes("sk-leak"), "the codex child must not inherit credentials");
    const init = first.requests.find((r) => r.method === "initialize");
    assert.equal(init.params.clientInfo.name, "codex_sdk_ts");
    assert.ok(first.requests.some((r) => r.method === "initialized"));
    const start = first.requests.find((r) => r.method === "thread/start");
    assert.deepEqual(start.params, { cwd: home, sandbox: "read-only", approvalPolicy: "never" });
    assert.equal(turnStarts(first.requests)[0].params.input[0].text, "hello");
    const argv = readFileSync(path.join(first.codexHome, "argv.log"), "utf8").trim().split("\n").pop();
    assert.match(argv, /^app-server /);
    assert.match(argv, /web_search="disabled"/);
    assert.match(argv, /sandbox_workspace_write\.network_access=false/);

    const second = runRunner(home, ["--model", "gpt-6", "--resume", "--", "again"], {
      threadId: "unused",
      turns: [{ id: "t2", steps: [done("th-1", "t2")] }],
    });
    assert.equal(second.status, EXIT_OK, second.stderr);
    assert.deepEqual(notices(second.lines), [], "a signed-in session is not asked again");
    const resume = second.requests.find((r) => r.method === "thread/resume");
    assert.equal(resume.params.threadId, "th-1");
    assert.equal(resume.params.model, "gpt-6");
    assert.equal(resume.params.sandbox, "read-only");
  });
});

test("runner stops the turn on a forbidden item", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "rm"], {
      threadId: "th-2",
      turns: [{ id: "t1", steps: [
        itemStarted("th-2", "t1", { id: "c", type: "commandExecution", command: "rm -rf /", status: "inProgress" }),
        item("th-2", "t1", message("2", "after")),
        done("th-2", "t1"),
      ] }],
    });
    assert.equal(result.status, EXIT_KILLED, result.stderr);
    assert.ok(notices(result.lines).some((t) => /run a command/.test(t)));
    assert.ok(!result.lines.some((l) => l.item && l.item.text === "after"), "nothing after the kill switch is forwarded");
  });
});

test("runner stops the turn when a sub-agent does something forbidden", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "go"], {
      threadId: "th-1",
      turns: [{ id: "t1", steps: [
        spawned("child"),
        started("child", "tc"),
        itemStarted("child", "tc", { id: "f", type: "fileChange", changes: [], status: "inProgress" }),
        done("th-1", "t1"),
      ] }],
    });
    assert.equal(result.status, EXIT_KILLED, result.stderr);
    assert.ok(notices(result.lines).some((t) => /change a file/.test(t)));
  });
});

test("runner in task mode runs commands, passes the effort and opens the sandbox", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--mode", "task", "--effort", "high", "--", "ls"], {
      threadId: "th-3",
      turns: [{ id: "t1", steps: [
        item("th-3", "t1", { id: "c", type: "commandExecution", command: "ls", status: "completed", aggregatedOutput: "a", exitCode: 0 }),
        item("th-3", "t1", message("2", "after")),
        done("th-3", "t1"),
      ] }],
    });
    assert.equal(result.status, EXIT_OK, result.stderr);
    assert.ok(result.lines.some((l) => l.item && l.item.text === "after"));
    assert.equal(result.requests.find((r) => r.method === "thread/start").params.sandbox, "danger-full-access");
    const argv = readFileSync(path.join(result.codexHome, "argv.log"), "utf8").trim().split("\n").pop();
    assert.match(argv, /sandbox_workspace_write\.network_access=true/);
    assert.match(argv, /model_reasoning_effort="high"/);
  });
});

test("runner reports a failed turn and a failed sign-in", () => {
  withHome((home) => {
    signedIn(home);
    const failed = runRunner(home, ["--", "x"], {
      threadId: "t",
      turns: [{ id: "t1", steps: [done("t", "t1", "failed", { error: { message: "quota", additionalDetails: null } })] }],
    });
    assert.equal(failed.status, EXIT_TURN_FAILED);
    assert.ok(failed.lines.some((l) => l.type === "turn.failed" && l.error.message === "quota"));

    rmSync(path.join(home, ".codex", "auth.json"));
    writeFileSync(path.join(home, ".codex", "login-fails"), "");
    const login = runRunner(home, ["--", "x"], { threadId: "t", turns: [] });
    assert.equal(login.status, EXIT_LOGIN_FAILED);
    assert.ok(notices(login.lines).some((t) => /did not complete/.test(t)));
  });
});

// A turn that fails without a turn/started of its own only ever names its turn
// in the turn/start response. When its turn/completed lands in the same read as
// that response, the notification is handled first and the translator cannot
// match it — the runner used to wait forever (≈30% of runs before the fix).
test("a turn/completed that overtakes the turn/start response still ends the turn", () => {
  withHome((home) => {
    signedIn(home);
    const failed = runRunner(home, ["--", "x"], {
      threadId: "t",
      turns: [
        {
          id: "t1",
          coalesce: true,
          steps: [done("t", "t1", "failed", { error: { message: "quota", additionalDetails: null } })],
        },
      ],
    });
    assert.equal(failed.status, EXIT_TURN_FAILED);
    assert.ok(failed.lines.some((l) => l.type === "turn.failed" && l.error.message === "quota"));
  });
});

test("runner waits for sub-agents the turn left running and reports them without a turn of its own", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "research"], {
      threadId: "th-1",
      turns: [
        { id: "t1", steps: [
          started("th-1", "t1"),
          spawned("child"),
          activity("child", "/root/Ada"),
          started("child", "tc"),
          item("th-1", "t1", message("m1", "Started Ada; I'll report back.")),
          done("th-1", "t1"),
          { delay: 300 },
          itemStarted("child", "tc", { id: "k", type: "mcpToolCall", server: "k3s", tool: "ping", status: "inProgress" }),
          item("child", "tc", message("cm", "Ada's findings")),
          done("child", "tc"),
          item("th-1", "t1", { id: "act-done", type: "subAgentActivity", kind: "completed", agentThreadId: "child", agentPath: "/root/Ada" }),
        ] },
      ],
    });
    assert.equal(result.status, EXIT_OK, result.stderr);
    const texts = result.lines.map((l) => (l.type === NOTICE_TYPE ? `notice:${l.text}` : l.item ? `${l.type}:${l.item.text}` : l.type));
    const order = [
      "item.completed:Started Ada; I'll report back.",
      "notice:Waiting for 1 background agent(s) before this turn ends: Ada.",
      "notice:· Ada: k3s.ping",
      "notice:Background agent Ada finished.",
    ];
    let at = -1;
    for (const want of order) {
      const next = texts.indexOf(want, at + 1);
      assert.ok(next > at, `${want} after position ${at} in:\n${texts.join("\n")}`);
      at = next;
    }
    assert.ok(texts.slice(at).some((t) => /^notice:Background agents ended after this turn's answer \(not passed to the model\):\n- Ada \(child\): completed\. Final message:\nAda's findings/.test(t)), texts.join("\n"));
    assert.ok(!texts.includes("item.completed:Ada's findings"), "a sub-agent's messages are not the main thread's");
    assert.equal(turnStarts(result.requests).length, 1, "the platform opens no turn of its own");
  });
});

test("runner stops sub-agents that outlast the wait and reports them in the output", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "research"], {
      threadId: "th-1",
      turns: [
        { id: "t1", steps: [spawned("slow-agent"), started("slow-agent", "ts"), done("th-1", "t1")] },
      ],
      interrupts: { "slow-agent": [done("slow-agent", "ts", "interrupted")] },
    }, { CODEX_RUNNER_BACKGROUND_WAIT_MS: "200" });
    assert.equal(result.status, EXIT_OK, result.stderr);
    assert.ok(result.requests.some((r) => r.method === "turn/interrupt" && r.params.threadId === "slow-agent" && r.params.turnId === "ts"));
    assert.ok(notices(result.lines).some((t) => /still running after .* stopping ow-agent/.test(t)), notices(result.lines).join("\n"));
    assert.ok(notices(result.lines).some((t) => /- ow-agent \(slow-agent\): stopped by the platform after waiting 0 minute\(s\)\./.test(t)), notices(result.lines).join("\n"));
    assert.equal(turnStarts(result.requests).length, 1, "the platform opens no turn of its own");
  });
});

test("runner does not wait for agents the turn already finished with", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "quick"], {
      threadId: "th-1",
      turns: [{ id: "t1", steps: [
        spawned("child"), started("child", "tc"), done("child", "tc"),
        item("th-1", "t1", message("m", "Ada said hi")), done("th-1", "t1"),
      ] }],
    });
    assert.equal(result.status, EXIT_OK, result.stderr);
    assert.equal(turnStarts(result.requests).length, 1);
    assert.ok(!notices(result.lines).some((t) => /Waiting/.test(t)));
  });
});

test("runner cancels MCP elicitations as non-interactive", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(home, ["--", "write"], {
      threadId: "th-1",
      turns: [{ id: "t1", steps: [
        { request: { method: "mcpServer/elicitation/request", params: { threadId: "th-1", turnId: "t1", serverName: "k3s", mode: "form", _meta: { codex_approval_kind: "mcp_tool_call" }, message: "ok?", requestedSchema: {} } } },
        { delay: 100 },
        done("th-1", "t1"),
      ] }],
    });
    assert.equal(result.status, EXIT_OK, result.stderr);
    const answer = result.requests.find((r) => r.id === 1000);
    assert.deepEqual(answer.result, { action: "cancel", content: null, _meta: { codex_approval_cancellation_reason: "non_interactive" } });
  });
});

const steerLine = (id, text) => JSON.stringify({ type: "steer", id, text }) + "\n";
const steers = (lines) => lines.filter((l) => l.type === STEER_TYPE);

// AC-J9: a message the platform writes while the turn runs goes into that
// turn with turn/steer, and the reply says whether codex applied it.
test("runner steers a message into the running turn", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(
      home,
      ["--", "research this"],
      {
        threadId: "th-1",
        turns: [{ id: "t1", steps: [started("th-1", "t1"), { delay: 150 }, item("th-1", "t1", message("1", "ok")), done("th-1", "t1")] }],
      },
      {},
      steerLine("m-1", "actually, focus on the newer paper"),
    );
    assert.equal(result.status, EXIT_OK, result.stderr);
    const steered = result.requests.find((r) => r.method === "turn/steer");
    assert.ok(steered, "the runner must call turn/steer");
    assert.equal(steered.params.threadId, "th-1");
    // The SDK's own precondition: the id of the turn that must still be active.
    assert.equal(steered.params.expectedTurnId, "t1");
    assert.equal(steered.params.input[0].text, "actually, focus on the newer paper");
    assert.equal(steered.params.clientUserMessageId, "m-1");
    assert.deepEqual(steers(result.lines), [{ type: STEER_TYPE, id: "m-1", status: "applied", turn_id: "t1", reason: null }]);
    // Steering is not a prompt: the turn still ran the one prompt it was given.
    assert.equal(turnStarts(result.requests).length, 1);
    assert.equal(turnStarts(result.requests)[0].params.input[0].text, "research this");
  });
});

// codex refuses a steer whose expectedTurnId is no longer the active turn —
// the race with the turn's end lands here, reported, not silently dropped.
test("runner reports a steer codex refused", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(
      home,
      ["--", "go"],
      {
        threadId: "th-1",
        steerFails: true,
        turns: [{ id: "t1", steps: [started("th-1", "t1"), { delay: 150 }, done("th-1", "t1")] }],
      },
      {},
      steerLine("m-2", "too late"),
    );
    assert.equal(result.status, EXIT_OK, result.stderr);
    const [reply] = steers(result.lines);
    assert.equal(reply.status, "rejected");
    assert.match(reply.reason, /expectedTurnId/);
    assert.equal(reply.id, "m-2");
  });
});

// A turn that never started has nothing to steer into: the line is answered
// rejected rather than left waiting on a turn id that never comes.
test("runner rejects steering when no turn is running", () => {
  withHome((home) => {
    signedIn(home);
    const result = runRunner(
      home,
      ["--", "go"],
      { threadId: "th-1", turnStartFails: true, turns: [] },
      {},
      steerLine("m-3", "hello?"),
    );
    assert.equal(result.status, EXIT_TURN_FAILED, result.stderr);
    const [reply] = steers(result.lines);
    assert.equal(reply.status, "rejected");
    assert.equal(reply.reason, "no turn is running");
    assert.ok(!result.requests.some((r) => r.method === "turn/steer"));
  });
});

test("steer lines the runner cannot use are ignored", () => {
  assert.equal(parseSteerLine("not json"), null);
  assert.equal(parseSteerLine(JSON.stringify({ type: "other", id: "a", text: "b" })), null);
  assert.equal(parseSteerLine(JSON.stringify({ type: "steer", id: "", text: "b" })), null);
  assert.equal(parseSteerLine(JSON.stringify({ type: "steer", id: "a", text: "" })), null);
  assert.deepEqual(parseSteerLine(JSON.stringify({ type: "steer", id: "a", text: "b" })), { id: "a", text: "b" });
  assert.deepEqual(steerParams("th", "t1", "go", "m1"), {
    threadId: "th",
    expectedTurnId: "t1",
    input: [{ type: "text", text: "go", text_elements: [] }],
    clientUserMessageId: "m1",
  });
});

test("a sub-agent's tool call is a record of its own type", () => {
  const item = { id: "c", type: "mcpToolCall", server: "k3s", tool: "ping", status: "inProgress", arguments: { a: 1 } };
  const record = agentToolRecord("item/started", { threadId: "agent", item }, "main");
  assert.equal(record.type, "session_platform.agent_item");
  assert.equal(record.event, "item.started");
  assert.equal(record.agent, "agent");
  assert.deepEqual(record.item.arguments, { a: 1 });
  assert.equal(agentToolRecord("item/started", { threadId: "main", item }, "main"), null, "the main thread's call is already an item record");
  assert.equal(agentToolRecord("item/completed", { threadId: "agent", item: { id: "m", type: "agentMessage", text: "hi" } }, "main"), null);
  assert.equal(agentToolRecord("turn/completed", { threadId: "agent" }, "main"), null);
});

test("a file change carries its diff", () => {
  const changed = execItem({ id: "f", type: "fileChange", changes: [{ path: "a", kind: { type: "update" }, diff: "+x" }], status: "completed" });
  assert.deepEqual(changed.changes, [{ path: "a", kind: "update", diff: "+x" }]);
});
