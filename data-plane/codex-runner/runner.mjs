// codex-runner: one Codex turn per invocation, for the codex-manager
// (docs/prd/codex-workload.md, AC-J2/J3/J5/J8) and codex-task
// (docs/prd/codex-task-workload.md, AC-M1/M2/M4) workloads. The agent runs
//
//   codex-runner [--mode chat|task] --model <model|platform-default>
//                [--effort <effort>] [--resume] -- <prompt>
//
// in the session workspace with HOME set to the session HOME, and projects the
// JSON lines written here (data-plane/cmd/agent/codex_stream.go). The runner
// drives `codex app-server` rather than `codex exec`, because exec shuts codex
// down when the main thread's turn ends and takes the sub-agents that turn
// started with it (AC-J8). The main thread's notifications are written as the
// event lines exec printed; the runner's own messages are
// {"type":"session_platform.notice","text":...} lines.
import { spawn } from "node:child_process";
import { mkdirSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import path from "node:path";
import readline from "node:readline";
import {
  AgentTracker,
  EXIT_KILLED,
  EXIT_LOGIN_FAILED,
  EXIT_OK,
  EXIT_TURN_FAILED,
  EXIT_USAGE,
  THREAD_FILE,
  TurnTranslator,
  UsageError,
  agentToolRecord,
  appServerArgs,
  backgroundWaitFromEnv,
  cleanLoginLine,
  codexHomeFor,
  endedAgentsReport,
  minimalEnv,
  noticeLine,
  parseArgs,
  parseThreadFile,
  forbiddenAction,
  resolveCodexBin,
  serverRequestResponse,
  parseSteerLine,
  steerParams,
  steerResultLine,
  STEER_APPLIED,
  STEER_REJECTED,
  threadFileContent,
  threadParams,
  userInput,
  readDocumentTexts,
} from "./lib.mjs";

// A device code is valid for about fifteen minutes; the wait outlasts it so
// codex, not this timer, reports an expired code.
const LOGIN_TIMEOUT_MS = 20 * 60 * 1000;

function emit(line) {
  return new Promise((resolve) => {
    if (!process.stdout.write(line)) {
      process.stdout.once("drain", resolve);
    } else {
      resolve();
    }
  });
}

const notice = (text) => emit(noticeLine(text));

function run(bin, args, env, { onLine, timeoutMs } = {}) {
  return new Promise((resolve) => {
    const child = spawn(bin, args, { env, stdio: ["ignore", "pipe", "pipe"] });
    const lines = [];
    const pending = [];
    for (const stream of [child.stdout, child.stderr]) {
      const rl = readline.createInterface({ input: stream, crlfDelay: Infinity });
      pending.push(
        (async () => {
          for await (const line of rl) {
            lines.push(line);
            if (onLine) {
              await onLine(line);
            }
          }
        })(),
      );
    }
    const timer = timeoutMs ? setTimeout(() => child.kill("SIGKILL"), timeoutMs) : null;
    child.once("error", (err) => {
      if (timer) clearTimeout(timer);
      resolve({ code: null, error: err, lines });
    });
    child.once("close", async (code) => {
      if (timer) clearTimeout(timer);
      await Promise.allSettled(pending);
      resolve({ code, lines });
    });
  });
}

// ensureLogin signs the session in to ChatGPT with a device code when it is
// not signed in yet (AC-J3). The login is written to $CODEX_HOME/auth.json,
// which the session archive keeps, so this happens once per session rather
// than once per pod.
async function ensureLogin(bin, env) {
  const status = await run(bin, ["login", "status"], env);
  if (status.code === 0) {
    return true;
  }
  await notice("This Codex session is not signed in to ChatGPT yet.");
  await notice("Sign-in uses the device code below: the link and the one-time code. The prompt runs once sign-in completes.");
  const login = await run(bin, ["login", "--device-auth"], env, {
    timeoutMs: LOGIN_TIMEOUT_MS,
    onLine: async (line) => {
      const text = cleanLoginLine(line);
      if (text !== null) {
        await notice(text);
      }
    },
  });
  if (login.code !== 0) {
    await notice(`ChatGPT sign-in did not complete${login.error ? ` (${login.error.message})` : ""}; the prompt did not run.`);
    return false;
  }
  await notice("Signed in to ChatGPT.");
  return true;
}

function readThreadId(codexHome) {
  try {
    return parseThreadFile(readFileSync(path.join(codexHome, THREAD_FILE), "utf8"));
  } catch {
    return null;
  }
}

function writeThreadId(codexHome, threadId) {
  mkdirSync(codexHome, { recursive: true, mode: 0o700 });
  const target = path.join(codexHome, THREAD_FILE);
  const tmp = `${target}.${process.pid}.tmp`;
  writeFileSync(tmp, threadFileContent(threadId), { mode: 0o600 });
  renameSync(tmp, target);
}

// The app server keeps the originator the SDK gave codex exec, so the ChatGPT
// backend sees the same client as before the switch.
const CLIENT_NAME = "codex_sdk_ts";
const CLIENT_VERSION = "1.0.0";
const STOP_GRACE_MS = 30 * 1000;
const EXIT_GRACE_MS = 5 * 1000;
const STDERR_TAIL_BYTES = 4096;

class KillSwitch extends Error {}

// AppServer is a JSON-RPC client of `codex app-server` over stdio: one JSON
// object per line, requests matched by id, every notification handed to
// onNotification in arrival order.
class AppServer {
  #child;
  #nextId = 1;
  #pending = new Map();
  #stderr = "";
  #exited = null;

  constructor(bin, args, env, { onNotification, onServerRequest }) {
    this.#child = spawn(bin, args, { env, stdio: ["pipe", "pipe", "pipe"] });
    this.closed = new Promise((resolve) => {
      this.#child.once("error", (err) => {
        this.#exited = err.message;
        resolve();
      });
      this.#child.once("exit", (code, signal) => {
        this.#exited = signal ? `signal ${signal}` : `code ${code}`;
        resolve();
      });
    });
    this.closed.then(() => {
      const reason = new Error(`codex app-server exited (${this.#exited})${this.#stderr ? `: ${this.#stderr.trim()}` : ""}`);
      for (const { reject } of this.#pending.values()) {
        reject(reason);
      }
      this.#pending.clear();
    });
    this.#child.stdin.on("error", () => {});
    this.#child.stderr.on("data", (chunk) => {
      this.#stderr = (this.#stderr + chunk.toString("utf8")).slice(-STDERR_TAIL_BYTES);
    });
    const rl = readline.createInterface({ input: this.#child.stdout, crlfDelay: Infinity });
    rl.on("line", (line) => {
      let message;
      try {
        message = JSON.parse(line);
      } catch {
        return;
      }
      if (!message || typeof message !== "object") {
        return;
      }
      if (message.method && message.id !== undefined) {
        const answer = onServerRequest(message.method, message.params);
        this.#send({ id: message.id, ...answer });
      } else if (message.method) {
        onNotification(message.method, message.params || {});
      } else if (this.#pending.has(message.id)) {
        const { resolve, reject } = this.#pending.get(message.id);
        this.#pending.delete(message.id);
        if (message.error) {
          reject(new Error(message.error.message || JSON.stringify(message.error)));
        } else {
          resolve(message.result);
        }
      }
    });
  }

  get exitReason() {
    return this.#exited;
  }

  #send(message) {
    if (this.#exited === null) {
      this.#child.stdin.write(JSON.stringify(message) + "\n");
    }
  }

  request(method, params) {
    if (this.#exited !== null) {
      return Promise.reject(new Error(`codex app-server exited (${this.#exited})`));
    }
    const id = this.#nextId++;
    return new Promise((resolve, reject) => {
      this.#pending.set(id, { resolve, reject });
      this.#send({ id, method, params });
    });
  }

  notify(method, params) {
    this.#send(params === undefined ? { method } : { method, params });
  }

  kill() {
    if (this.#exited === null) {
      this.#child.kill("SIGKILL");
    }
    return this.closed;
  }

  // close ends the connection, which ends the app server and every
  // sub-agent still in it.
  async close() {
    this.#child.stdin.end();
    const timer = setTimeout(() => this.kill(), EXIT_GRACE_MS);
    await this.closed;
    clearTimeout(timer);
  }
}

// Session drives one invocation: the main thread's turn, then, while
// sub-agents it started are still running, a wait whose outcome goes to the
// session output only (AC-J8).
class Session {
  #server;
  #mode;
  // #images are this turn's attachment paths, handed to the runner as argv by
  // the agent that stored them (AC-J5). The model is not given a tool that
  // names a path, so this list is the whole of what a turn can show it.
  #images;
  // #documents are the files holding this turn's document text, written by the
  // agent that extracted it. Read here and turned into text items; the model
  // never gets a path to one (AC-J5).
  #documents;
  #threadId = null;
  #translator = null;
  #turnDone = null;
  #agents = null;
  #agentChanged = () => {};
  #killed = null;
  // #turnStart is the in-flight turn/start request. A notification may not be
  // translated while it is pending: the response names the turn, and the
  // translator drops a completion it cannot match (see TurnTranslator).
  #turnStart = null;
  #queue = Promise.resolve();
  // The turn steering targets: its id once turn/start answered, and a
  // promise so a steer line that beat the answer waits instead of missing.
  #activeTurn = null;
  #activeTurnReady;
  #publishTurn;
  #turnOver = false;

  constructor(bin, env, args) {
    this.#mode = args.mode;
    this.#images = args.images ?? [];
    this.#documents = args.documents ?? [];
    this.#activeTurnReady = new Promise((resolve) => {
      this.#publishTurn = resolve;
    });
    this.#server = new AppServer(bin, appServerArgs({ mode: args.mode, effort: args.effort }), env, {
      onNotification: (method, params) => {
        this.#queue = this.#queue.then(() => this.#onNotification(method, params));
      },
      onServerRequest: (method, params) => serverRequestResponse(method, params),
    });
  }

  async #onNotification(method, params) {
    if (this.#killed) {
      return;
    }
    if ((method === "item/started" || method === "item/completed") && params.item) {
      const verdict = forbiddenAction(params.item, this.#mode);
      if (verdict) {
        this.#killed = verdict;
        await notice(`Codex tried to ${verdict.action} (${verdict.forbidden}), which this session does not allow; the turn was stopped.`);
        await this.#server.kill();
        this.#turnDone?.reject(new KillSwitch());
        this.#agentChanged();
        return;
      }
    }
    if (this.#agents) {
      for (const text of this.#agents.observe(method, params)) {
        await notice(text);
      }
      this.#agentChanged();
      const record = agentToolRecord(method, params, this.#threadId);
      if (record) {
        await emit(JSON.stringify(record) + "\n");
      }
    }
    // A turn/completed can overtake the turn/start response that names the
    // turn — both land in one read, and the response's continuation is a
    // microtask behind this queue. The translator drops a completion whose
    // turn it cannot match, and the turn would then never end: the runner
    // would wait for a resolve that can no longer come. Let the pending
    // response land first; the server dying resolves the wait too.
    if (this.#turnStart) {
      await Promise.race([this.#turnStart, this.#server.closed]).catch(() => {});
    }
    if (this.#translator && params.threadId === this.#threadId) {
      const { events, outcome } = this.#translator.translate(method, params);
      for (const event of events) {
        await emit(JSON.stringify(event) + "\n");
      }
      if (outcome) {
        this.#agents?.setMainBusy(false);
        this.#turnDone?.resolve(outcome);
      }
    }
  }

  async open(model, resumeId, codexHome, role = null) {
    await this.#server.request("initialize", {
      clientInfo: { name: CLIENT_NAME, title: null, version: CLIENT_VERSION },
      capabilities: null,
    });
    this.#server.notify("initialized");
    const params = threadParams(model, process.cwd(), { mode: this.#mode, role });
    const response = resumeId
      ? await this.#server.request("thread/resume", { threadId: resumeId, ...params, excludeTurns: true })
      : await this.#server.request("thread/start", params);
    this.#threadId = response.thread.id;
    writeThreadId(codexHome, this.#threadId);
    this.#agents = new AgentTracker(this.#threadId);
    await emit(JSON.stringify({ type: "thread.started", thread_id: this.#threadId }) + "\n");
  }

  // #documentTexts is this turn's document text, read from the files the agent
  // wrote. A notice goes to the session output for one that cannot be read, so
  // a dropped attachment is visible rather than silent.
  #documentTexts() {
    return readDocumentTexts(
      this.#documents,
      (path) => readFileSync(path, "utf8"),
      (message) => {
        void emit(noticeLine(message));
      },
    );
  }

  async #turn(text) {
    this.#translator = new TurnTranslator(this.#threadId);
    this.#agents.setMainBusy(true);
    this.#activeTurn = null;
    const done = new Promise((resolve, reject) => {
      this.#turnDone = { resolve, reject };
    });
    const exited = this.#server.closed.then(() => {
      throw new Error(`codex app-server exited (${this.#server.exitReason})`);
    });
    // The in-flight request is kept so a turn/completed notification that
    // overtakes its reply can still wait for the turn id (#onNotification).
    this.#turnStart = this.#server.request("turn/start", {
      threadId: this.#threadId,
      input: userInput(text, this.#images, this.#documentTexts()),
    });
    let response;
    try {
      response = await Promise.race([this.#turnStart, exited]);
    } catch (err) {
      // A turn that never started has nothing to steer into; release the
      // waiting steer lines so they are answered instead of hanging.
      this.#endSteerWindow();
      throw err;
    } finally {
      this.#turnStart = null;
    }
    if (response && response.turn && this.#translator.turnId === null) {
      this.#translator.turnId = response.turn.id;
    }
    this.#activeTurn = (response && response.turn && response.turn.id) || this.#translator.turnId;
    this.#publishTurn();
    try {
      return await Promise.race([done, exited]);
    } finally {
      // Nothing can be steered into a turn that is over: from here a steer
      // line is rejected rather than sent for codex to refuse.
      this.#endSteerWindow();
    }
  }

  // endSteerWindow closes steering and releases whatever waits on the turn
  // id, so no steer line is left hanging on a turn that will not come.
  #endSteerWindow() {
    this.#turnOver = true;
    this.#activeTurn = null;
    this.#publishTurn();
  }

  // steer hands one agent-written message to the turn in progress (AC-J9).
  // The reply says applied only when codex took it into the turn that was
  // named — expectedTurnId makes codex refuse anything else, so a message
  // that arrives as the turn ends is rejected here and the platform can put
  // it back in the queue instead of losing it.
  async steer({ id, text }) {
    if (!this.#turnOver && this.#activeTurnReady) {
      await this.#activeTurnReady;
    }
    const turnId = this.#activeTurn;
    if (this.#killed || this.#turnOver || !turnId) {
      return { id, status: STEER_REJECTED, reason: "no turn is running" };
    }
    try {
      const response = await this.#server.request("turn/steer", steerParams(this.#threadId, turnId, text, id));
      return { id, status: STEER_APPLIED, turnId: (response && response.turnId) || turnId };
    } catch (err) {
      return { id, status: STEER_REJECTED, reason: err && err.message ? err.message : String(err) };
    }
  }

  // #waitForAgents resolves true once no sub-agent is busy, false at the
  // deadline.
  #waitForAgents(ms) {
    return new Promise((resolve) => {
      const check = () => {
        if (this.#killed || this.#agents.busy().length === 0) {
          clearTimeout(timer);
          this.#agentChanged = () => {};
          resolve(true);
        }
      };
      const timer = setTimeout(() => {
        this.#agentChanged = () => {};
        resolve(false);
      }, ms);
      this.#agentChanged = check;
      check();
    });
  }

  async #stopAgents(agents) {
    for (const agent of agents) {
      if (agent.turnId) {
        await this.#server.request("turn/interrupt", { threadId: agent.id, turnId: agent.turnId }).catch(() => {});
      }
    }
    await this.#waitForAgents(STOP_GRACE_MS);
    for (const agent of this.#agents.busy()) {
      agent.busy = false;
      agent.status = "interrupted";
      agent.unreported = true;
    }
  }

  // run is one turn: the prompt and nothing the platform writes after it.
  // Sub-agents the main thread left running get waitMs to finish so their
  // work is not cut short; then they are stopped, and what they ended with
  // goes to the session output only (AC-J8, 2026-11-14).
  async run(prompt, waitMs) {
    const outcome = await this.#turn(prompt);
    if (outcome !== "completed" || this.#agents.busy().length === 0) {
      return outcome;
    }
    const busy = this.#agents.busy();
    await notice(`Waiting for ${busy.length} background agent(s) before this turn ends: ${busy.map((a) => a.name).join(", ")}.`);
    let stoppedAfterMs = null;
    if (!(await this.#waitForAgents(waitMs))) {
      const left = this.#agents.busy();
      await notice(`Background agent(s) still running after ${Math.round(waitMs / 60000)} minute(s), which is as long as a turn waits; stopping ${left.map((a) => a.name).join(", ")}.`);
      await this.#stopAgents(left);
      stoppedAfterMs = waitMs;
    }
    if (this.#killed) {
      return outcome;
    }
    const ended = this.#agents.takeUnreported();
    if (ended.length > 0) {
      await notice(endedAgentsReport(ended, { stoppedAfterMs }));
    }
    return outcome;
  }

  get killed() {
    return this.#killed !== null;
  }

  close() {
    this.#endSteerWindow();
    return this.#server.close();
  }
}

async function main(argv) {
  let args;
  try {
    args = parseArgs(argv);
  } catch (err) {
    if (err instanceof UsageError) {
      process.stderr.write(`codex-runner: ${err.message}\n`);
      return EXIT_USAGE;
    }
    throw err;
  }
  const bin = resolveCodexBin(process.env);
  if (args.printCodexBin) {
    await emit(bin + "\n");
    return EXIT_OK;
  }
  let role = null;
  if (args.roleFile) {
    try {
      role = readFileSync(args.roleFile, "utf8");
    } catch (err) {
      await emit(JSON.stringify({ type: "error", message: `the turn did not start because the role could not be read: ${err.message}` }) + "\n");
      return EXIT_TURN_FAILED;
    }
  }
  const codexHome = codexHomeFor(process.env);
  const env = minimalEnv(process.env, codexHome);

  if (!(await ensureLogin(bin, env))) {
    return EXIT_LOGIN_FAILED;
  }

  const session = new Session(bin, env, args);
  // Steering arrives on stdin, one JSON line per message, while the turn
  // runs (AC-J9). The channel opens only after the device-code login, which
  // has stdin of its own, and closes on every exit so the reader never keeps
  // the runner alive. Replies are serialized: two messages cannot interleave
  // into the same turn, and the reader never holds the turn up.
  let steering = Promise.resolve();
  const steerInput = readline.createInterface({ input: process.stdin });
  steerInput.on("line", (line) => {
    const request = parseSteerLine(line);
    if (!request) {
      return;
    }
    steering = steering
      .then(() => session.steer(request))
      .then((result) => emit(steerResultLine(result)))
      .catch(() => {});
  });
  try {
    await session.open(args.model, args.resume ? readThreadId(codexHome) : null, codexHome, role);
    const outcome = await session.run(args.prompt, backgroundWaitFromEnv(process.env));
    if (session.killed) {
      return EXIT_KILLED;
    }
    return outcome === "completed" ? EXIT_OK : EXIT_TURN_FAILED;
  } catch (err) {
    if (session.killed || err instanceof KillSwitch) {
      return EXIT_KILLED;
    }
    await emit(JSON.stringify({ type: "error", message: err && err.message ? err.message : String(err) }) + "\n");
    return EXIT_TURN_FAILED;
  } finally {
    steerInput.close();
    await steering.catch(() => {});
    await session.close();
  }
}

main(process.argv.slice(2)).then(
  (code) => {
    process.exitCode = code;
  },
  async (err) => {
    process.stderr.write(`codex-runner: ${err && err.stack ? err.stack : err}\n`);
    process.exitCode = EXIT_TURN_FAILED;
  },
);
