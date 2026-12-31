// The manager's monitor lane on Claude Code (docs/prd/manager-work-system.md
// AC-N11, docs/prd/codex-workload.md AC-J5): pure helpers of claude-runner's
// --mode monitor.
//
// A claude-code session has a shell and the person's workspace. The monitor
// lane has neither: it gets what the Codex monitor gets — the plugin skills and
// the pod's own MCP servers — and no built-in tool that runs a command, writes
// a file or reaches the network. That is also what keeps the OAuth token this
// process signs in with away from the model: nothing the turn can call reads
// the environment, and Read is confined to two directories that never hold it.
import { realpathSync } from "node:fs";
import path from "node:path";
import { PLATFORM_DEFAULT_MODEL, UsageError, loopbackHttpUrl } from "./lib.mjs";

export const MODE_MONITOR = "monitor";

// The per-run secret that tells the manager work database this caller is the
// monitor lane. The CLI expands the variable in the header itself, so the value
// is in neither argv nor a file.
export const MONITOR_PROOF_ENV = "SESSION_MONITOR_PROOF";

// The same names Codex's managed config registers the servers under
// (codex_config.go), so the tools have the same names in either runner.
export const MONITOR_SERVERS = { k3s: "k3s", db: "db", scheduler: "scheduler", platform: "platform", skills: "skills" };

// Skill loads a plugin skill, Read its files and the tool results the CLI
// parked on disk for being too long to show, and ToolSearch the definition of
// a deferred MCP tool.
export const MONITOR_BUILTIN_TOOLS = ["Skill", "Read", "ToolSearch"];

export const MONITOR_SKILLS_DIR = path.join(".claude", "skills");
const PROJECTS_DIR = path.join(".claude", "projects");
const TOOL_RESULTS_SEGMENT = "tool-results";

const SKILLS_MCP_COMMAND = "skills-mcp";

// A K3s MCP write waits for a person's approval on the K3s MCP's side, and
// refresh_skills for a marketplace clone. Keep in sync with codex_config.go.
const K3S_TOOL_TIMEOUT_MS = 15 * 60 * 1000;
const PLATFORM_TOOL_TIMEOUT_MS = 315 * 1000;

const MONITOR_URL_FLAGS = {
  "--db-mcp-url": "dbMcpUrl",
  "--scheduler-mcp-url": "schedulerMcpUrl",
  "--platform-mcp-url": "platformMcpUrl",
  "--skills-agent-url": "skillsAgentUrl",
};

export function newMonitorArgs() {
  return { mode: null, dbMcpUrl: null, schedulerMcpUrl: null, platformMcpUrl: null, skillsAgent: null, skillsAgentUrl: null };
}

export function takeMonitorFlag(state, arg, value) {
  if (arg === "--mode") {
    const mode = value();
    if (mode !== MODE_MONITOR) {
      throw new UsageError(`unknown mode ${JSON.stringify(mode)}`);
    }
    state.mode = mode;
    return true;
  }
  if (arg === "--skills-agent") {
    const agent = value();
    if (!path.isAbsolute(agent)) {
      throw new UsageError(`--skills-agent must be an absolute path, got ${JSON.stringify(agent)}`);
    }
    state.skillsAgent = agent;
    return true;
  }
  const field = MONITOR_URL_FLAGS[arg];
  if (field) {
    state[field] = loopbackHttpUrl(value(), arg);
    return true;
  }
  return false;
}

// finishMonitorArgs returns the monitor lane's arguments, or null for an
// ordinary claude-code turn. A flag of one mode given to the other is refused:
// it would be a turn with a surface nobody asked for.
export function finishMonitorArgs(state, args) {
  const { mode, ...lane } = state;
  if (mode === null) {
    if (Object.values(lane).some((v) => v !== null)) {
      throw new UsageError("the monitor lane's flags need --mode monitor");
    }
    return null;
  }
  if (args.githubAgent || args.questionsUrl || args.approvalsUrl || args.resume) {
    throw new UsageError(
      "--mode monitor takes no GitHub credentials, questions, approvals or --resume: the lane has no shell, nobody to ask, and starts every turn fresh",
    );
  }
  if (!lane.skillsAgent) {
    throw new UsageError("--mode monitor needs --skills-agent");
  }
  return lane;
}

// monitorMcpServers are the pod's own servers and nothing else. alwaysLoad
// makes the CLI wait for a server before the first request, so a round never
// opens without the work records.
export function monitorMcpServers({ k3sMcpUrl, monitor }, env) {
  const servers = {};
  if (k3sMcpUrl) {
    servers[MONITOR_SERVERS.k3s] = { type: "http", url: k3sMcpUrl, timeout: K3S_TOOL_TIMEOUT_MS };
  }
  if (monitor.dbMcpUrl) {
    servers[MONITOR_SERVERS.db] = { type: "http", url: monitor.dbMcpUrl, alwaysLoad: true };
    if (env[MONITOR_PROOF_ENV]) {
      servers[MONITOR_SERVERS.db].headers = { Authorization: `Bearer \${${MONITOR_PROOF_ENV}}` };
    }
  }
  if (monitor.schedulerMcpUrl) {
    servers[MONITOR_SERVERS.scheduler] = { type: "http", url: monitor.schedulerMcpUrl, alwaysLoad: true };
  }
  if (monitor.platformMcpUrl) {
    servers[MONITOR_SERVERS.platform] = { type: "http", url: monitor.platformMcpUrl, timeout: PLATFORM_TOOL_TIMEOUT_MS };
  }
  const skillsEnv = { CODEX_SKILLS_DIR: path.join(env.HOME, MONITOR_SKILLS_DIR) };
  if (monitor.skillsAgentUrl) {
    skillsEnv.SESSION_PLATFORM_AGENT_URL = monitor.skillsAgentUrl;
  }
  servers[MONITOR_SERVERS.skills] = {
    type: "stdio",
    command: monitor.skillsAgent,
    args: [SKILLS_MCP_COMMAND],
    env: skillsEnv,
    alwaysLoad: true,
  };
  return servers;
}

// readableByMonitor says whether Read may open file: a skill's file, or a tool
// result the CLI itself wrote. The real path decides, so neither ".." nor a
// link leads out, and a path that does not resolve is not readable.
export function readableByMonitor(file, home, realpath = realpathSync) {
  if (typeof file !== "string" || !path.isAbsolute(file)) {
    return false;
  }
  let real;
  let root;
  try {
    real = realpath(file);
    root = realpath(home);
  } catch {
    return false;
  }
  const within = (dir) => {
    const rel = path.relative(dir, real);
    return rel !== "" && !rel.startsWith("..") && !path.isAbsolute(rel) ? rel.split(path.sep) : null;
  };
  if (within(path.join(root, MONITOR_SKILLS_DIR))) {
    return true;
  }
  const inProjects = within(path.join(root, PROJECTS_DIR));
  return Boolean(inProjects && inProjects.slice(0, -1).includes(TOOL_RESULTS_SEGMENT));
}

// decideMonitorTool is the lane's whole permission policy: its own servers, its
// skills, and Read inside the two directories above. There is no one to ask and
// no classifier, so everything else is denied.
export function decideMonitorTool(toolName, input, { servers, home, realpath = realpathSync }) {
  if (servers.some((server) => toolName.startsWith(`mcp__${server}__`))) {
    return { allow: true };
  }
  if (toolName === "Skill" || toolName === "ToolSearch") {
    return { allow: true };
  }
  if (toolName === "Read" && readableByMonitor(input && input.file_path, home, realpath)) {
    return { allow: true };
  }
  return {
    allow: false,
    message:
      toolName === "Read"
        ? "Read opens only this lane's skills and saved tool results."
        : `${toolName} is not part of this session's tool surface.`,
  };
}

// monitorReadHook is the PreToolUse hook in front of Read. The CLI allows some
// reads without calling canUseTool — the working directory's, for one — so the
// confinement has to sit where every Read passes. It denies on any doubt, its
// own failure included, and never allows.
export function monitorReadHook(policy) {
  const deny = (reason) => ({
    continue: true,
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: reason,
    },
  });
  return async (event) => {
    try {
      const verdict = decideMonitorTool("Read", event.tool_input, policy);
      return verdict.allow ? { continue: true } : deny(verdict.message);
    } catch {
      return deny("Read could not be checked.");
    }
  };
}

// monitorOptions are the SDK options of one monitor turn. settingSources is the
// user's alone, because that is where the CLI looks for the installed skills;
// the platform owns that HOME. Nothing is persisted: the next turn starts a new
// conversation (AC-N11 11), so a transcript would only fill the pod's disk.
export function monitorOptions({ args, env, cwd, claudeBin, canUseTool, stderr }) {
  const servers = monitorMcpServers(args, env);
  const policy = { servers: Object.keys(servers), home: env.HOME };
  const options = {
    cwd,
    pathToClaudeCodeExecutable: claudeBin,
    systemPrompt: { type: "preset", preset: "claude_code" },
    settingSources: ["user"],
    // Over stdin rather than argv, which the SDK is retiring; the CLI this lane
    // is pinned to (claude-monitor-runner) reads it there.
    settingsDelivery: "initialize",
    settings: { disableBundledSkills: true, disableSkillShellExecution: true, autoMemoryEnabled: false },
    permissionMode: "default",
    includePartialMessages: true,
    persistSession: false,
    strictMcpConfig: true,
    tools: MONITOR_BUILTIN_TOOLS,
    mcpServers: servers,
    hooks: { PreToolUse: [{ matcher: "Read", hooks: [monitorReadHook(policy)] }] },
    canUseTool: (toolName, input) => canUseTool(toolName, input, policy),
    stderr,
  };
  if (args.model && args.model !== PLATFORM_DEFAULT_MODEL) {
    options.model = args.model;
  }
  if (args.effort) {
    options.effort = args.effort;
  }
  return options;
}

// monitorLeftovers are what an earlier turn's CLI left in HOME: tool results too
// long to show, and MCP logs. No later turn reads them, and a manager pod runs
// for days, so each turn clears them before it starts.
export function monitorLeftovers(home) {
  return [path.join(home, PROJECTS_DIR), path.join(home, ".cache", "claude-cli-nodejs")];
}

// Mid-turn steering (AC-J9): the agent writes one JSON line per message on
// stdin and reads the verdict back from stdout, in codex-runner's format.
export const STEER_TYPE = "session_platform.steer";

export function parseSteerLine(line) {
  let message;
  try {
    message = JSON.parse(line);
  } catch {
    return null;
  }
  if (!message || message.type !== "steer" || typeof message.id !== "string" || !message.id) {
    return null;
  }
  if (typeof message.text !== "string" || !message.text) {
    return null;
  }
  return { id: message.id, text: message.text };
}

export function steerResultLine(id, applied) {
  const result = { type: STEER_TYPE, id, status: applied ? "applied" : "rejected" };
  if (!applied) {
    result.reason = "no turn is running";
  }
  return JSON.stringify(result) + "\n";
}
