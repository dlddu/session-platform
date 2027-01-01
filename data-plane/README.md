# data-plane

The data plane is where actual session workloads run — one dedicated workload
pod per session, plus any session-scoped auxiliary pods the workload type
needs (AC-A2). The control plane provisions and reclaims these pods via the
`PodOrchestrator` port.

The runtime image includes `git`, `gh`, `curl`, `jq`, and `kubectl` for use by
interactive shell and Claude Code workloads.

## Status: shell, claude-code, minimax-code, codex-manager, codex-task, mcp, credential-proxy, and k3s-mcp-proxy agents built


`DATA_PLANE_WORKLOAD` selects one of these modes across a session's pods:

- `shell` (default) launches one PTY-attached interactive shell
  (`DATA_PLANE_SHELL`, default `/bin/bash`) in its home directory
  `$SHELL_STATE_DIR/home` (default `/session/state/home`), with `HOME` pointing
  there. Write is shell stdin and read is accumulated PTY output. A snapshot
  archives the home directory and the scrollback; a restore starts a fresh
  shell in the restored home with the scrollback preloaded. Running processes,
  environment, cwd and shell variables/functions/aliases are not carried over.
- `claude-code` launches no resident shell. Write asynchronously queues a
  prompt for one serial worker; each job executes
  `claude-runner [--model MODEL] [--effort EFFORT] [--resume] -- PROMPT`
  (`CLAUDE_RUNNER_BIN`, default `/usr/local/bin/claude-runner`). The runner
  ([`claude-runner/`](claude-runner/)) runs one Claude Agent SDK `query()`
  that drives the pinned Claude Code CLI (`CLAUDE_CODE_BIN`, default `claude`
  on `PATH`) with Claude Code's own system prompt, all setting sources,
  partial messages and `permissionMode: auto` for every turn (no write can
  choose another mode; `toolApprovals` is the one turn-level choice a write
  has, below). Tool requests
  that would ask a person go to the SDK's `canUseTool` callback, which allows the
  platform's built-in tools and the session's own plugin MCP tools and denies
  the rest with a `[session-platform: denied …]` line in the output.
  `AskUserQuestion` is not denied: the agent passes its own loopback address
  as `--questions-url`, the runner posts the questions to the loopback-only
  `POST /questions/ask` and polls `GET /questions/ask/{id}` while the turn
  keeps running, and a person answers through the control plane
  (`GET /questions`, `POST /questions/{id}/answer` — refused from inside the
  pod, so the model cannot answer itself). The answers go back as the tool's
  input `answers`. A question nobody answers within
  `CLAUDE_RUNNER_QUESTION_WAIT_MS` (default 20 minutes), one a checkpoint
  closes, or one the agent refuses is denied with a note to decide alone; a
  question lives only as long as its turn.
  A write may also ask for the turn's tool calls to wait for the **session
  owner** (`POST /write?toolApprovals=true`, AC-E2). Only that turn gets
  `--approvals-url` and a `PreToolUse` hook, and that hook only ever returns
  `ask` — for a call `decideTool` already allows — so the call reaches
  `canUseTool` instead of being settled by the auto classifier. It never
  returns `allow` (that would route around the settings' deny rules) and never
  `deny` (a policy refusal belongs in `canUseTool`, where it leaves a line in
  the output). A turn that did not ask for approvals gets no `hooks` at all.
  Only calls `decideTool` already allows reach the desk: the
  runner puts one call on the loopback-only `POST /approvals/ask` with a
  `sha256` over the tool and its arguments, polls `GET /approvals/ask/{id}`
  while the turn keeps running, and allows the call unchanged on an approval
  whose tool and hash match. The owner reads `GET /approvals` and decides
  through the control plane (`POST /approvals/{id}/decide` — refused from
  inside the pod, so the model cannot approve its own call), naming the call
  by id, `argsHash` and the run's `epoch`; any other combination is refused
  rather than applied, a restore rotates the epoch, and a decided call takes
  no second decision. The tools the policy decides itself (`AskUserQuestion`
  and the plan-mode pair) are refused by the desk, so a standing denial never
  becomes a decision for a person. A call nobody decides within
  `CLAUDE_RUNNER_APPROVAL_WAIT_MS` (default 20 minutes), one past the desk's
  own 30-minute window, one a checkpoint closes, or one whose turn ended is
  denied with what happened; a call lives only as long as its turn.
  The turn's input stays open after its result while background tasks it
  started are still running, so they finish inside the turn and the model sees
  their completion. The runner sets no wait of its own and writes nothing
  after the prompt: a turn whose work keeps running ends when that work ends,
  when the user interrupts it, when the agent shuts down, or — only where a
  deployment configured one — at `CLAUDE_CODE_RUN_TIMEOUT`.
  Closing earlier would kill the task
  and make the next resumed turn open with a "stopped" notice glued to its
  prompt.
  `CLAUDE_CODE_EFFORT` (`low`, `medium`, `high`, `xhigh` or `max`, AC-E8) adds
  `--effort`; empty leaves the CLI default and any other value refuses start.
  The runner writes every SDK message as one JSONL line; the agent projects
  ordered `text_delta` values and the runner's notices, while diagnostic stderr
  is retained as text. Both are incrementally redacted and appended through the
  same offset cursor contract while the invocation is still running.
  `--resume` starts only after the first successful invocation; a failed or
  timed-out first run still starts a new conversation next time. The runner
  records the SDK session id in `$HOME/.claude/session-platform-session.json`
  and resumes exactly that conversation; an archive without the record
  continues the most recent one, and a record whose transcript is gone starts
  over with a notice. A non-empty concrete
  `CLAUDE_CODE_MODEL` adds `--model` with that value as one argv element;
  an empty value or the `platform-default` sentinel omits the model flag. An
  invocation carries no wall-clock limit by default — a healthy turn runs
  until its own work finishes, until the user interrupts it, or until the
  agent shuts down. Set `CLAUDE_CODE_RUN_TIMEOUT` to a positive Go duration to
  cap one; the capped turn is killed and reported `status=timeout`. Unset or
  empty means no cap; a zero, negative or unparsable value refuses to start
  rather than quietly installing a cap of its own. One
  prompt is limited to 1 MiB; an oversized write is not queued and returns 413.
  The pending queue is bounded to 64 prompts and 8 MiB; a new write that would
  exceed either bound returns 429 while already accepted prompts keep draining.
  `CLAUDE_CODE_AUTH_MODE` picks the provider auth (AC-E7). Unset or `gateway`
  is the loopback credential proxy above. `subscription` signs the CLI in to a
  Claude subscription with the platform's long-lived OAuth token (the one
  `claude setup-token` prints), which the control plane projects from the
  `oauth-token` key of `claude-code-credentials` as `CLAUDE_CODE_OAUTH_TOKEN`.
  The agent refuses to start if that variable is empty or holds whitespace, or
  if `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN` or `ANTHROPIC_API_KEY` is
  set. There is no sign-in step and no auth slot; the token is redacted from
  session output like every other credential.

- `minimax-code` runs the MiniMax Code CLI on the same one-shot runner as
  `claude-code` — queue, bounds, cursor, resume flag and archive are shared
  (AC-G2/G4). Each job executes
  `mcode exec --config CONFIG --model custom_provider:session-platform/MODEL
  --permission full --effort xhigh --output-format stream-json [--continue] --
  PROMPT`, and
  the agent projects only the `contentDelta` text of `agent_message` items;
  reasoning, tool-call and lifecycle records are dropped, and a failed turn is
  reported through mcode's own stderr diagnostics. `CONFIG` is a platform-managed
  file written at startup *beside* the state tree (so it is never archived): it
  declares one Anthropic-messages provider at the helper pod's credential proxy
  (`ANTHROPIC_BASE_URL`, `http://<helper-ip>:8091`) with the
  non-secret placeholder key and the session's model (with the effort levels
  mcode needs to accept `--effort`, and the 512k/128k token limits for
  `MiniMax-M3.1-Flash`), and turns data
  contribution and self-update off; the agent also sets
  `MCODE_DISABLE_EVAL_CAPTURE=1` so no run uploads step reports. `MINIMAX_CODE_MODEL` selects the model; `platform-default`
  or empty runs `MiniMax-M3.1-Flash`, because mcode, unlike Claude Code, has no
  installation default to fall back to. The container gets no Claude bootstrap
  and refuses to start if any provider key (`ANTHROPIC_API_KEY`,
  `MINIMAX_API_KEY`, `MCODE_PROVIDER_API_KEY`, …) or `K3S_MCP_TOKEN` is set
  (AC-G3). As a type behind the approval gate (`docs/prd/approval-gate.md`), the pod has no sidecar and its egress reaches
  only its session's helper pod (AC-G6), so every address it gets is a helper
  pod address that must not be loopback: the provider proxy (`:8091`), the
  session MCP (`SESSION_MCP_URL`, `:8092`) and the K3s MCP proxy
  (`K3S_MCP_PROXY_URL`, `:8093`). The helper's provider proxy is the
  gate's helper proxy (AC-F6) pointed at the `minimax-code-credentials` Secret and
  `minimax-code-config` ConfigMap: the ConfigMap's `base-url` is MiniMax's
  Anthropic-compatible endpoint (for example
  `https://api.minimax.io/anthropic`) and the Secret's `auth-token` may be a Token Plan
  subscription key: MiniMax accepts it as `Authorization: Bearer`, which is
  exactly what the proxy injects. On every start and restore the agent stages
  Claude-format plugins beside the managed config and copies them into
  `~/.minimax/plugins/`, removing only plugins it marked as its own: its own
  `session-platform-session-mcp`, registering the session MCP (its external
  tools pass the approval gate and the agent tails the MCP's notices into the
  output, AC-F3), plus every plugin of the K3s MCP proxy's `/plugin-seed` bundle.
  In that bundle only MCP servers change: the one whose URL is `K3S_MCP_URL` is
  re-pointed at the proxy with its OAuth field and `Authorization` header
  removed, and any other server is dropped with a warning, since the pod cannot
  reach it. The K3s MCP tools are not behind the session gate because the K3s
  MCP gates its own writes.
- `codex-manager` (named `codex-chat` before 2026-11-17 and `codex` before
  2026-11-07; both older names are still accepted as `DATA_PLANE_WORKLOAD`)
  runs Codex on the same one-shot runner as `claude-code`
  (AC-J1/J2): queue, bounds, cursor, resume flag and archive are shared. Each
  job executes `codex-runner --model MODEL [--resume] -- PROMPT`
  (`CODEX_RUNNER_BIN`, default `/usr/local/bin/codex-runner`, a shim for
  `node /opt/codex-runner/runner.mjs`). `MODEL` is `CODEX_MODEL` or
  `platform-default`, which lets codex pick its own default. A manager's
  monitor lane never passes `--resume`: it starts every turn on a fresh
  conversation (AC-N11 11). The runner
  (`codex-runner/`, the `@openai/codex` binary pinned to 0.166.0 by its
  lockfile) first checks `codex login status`. If the session is not signed in, it runs
  `codex login --device-auth` and forwards the ChatGPT verification URL and
  one-time code as notice lines, then runs the turn once sign-in completes. A
  failed sign-in exits 2 (AC-J3). It then starts `codex app-server` on stdio
  with web search off, `approval_policy = "never"` and sandbox network off,
  and, as client `codex_sdk_ts` (the originator the SDK gave `codex exec`),
  starts a thread, or resumes the one recorded in
  `$CODEX_HOME/session-platform-thread.json`, with `sandbox: read-only`. It
  writes the main thread's notifications as the JSON event lines `codex exec`
  printed (`thread.started`, `turn.started`, `item.*`, `turn.completed`,
  `turn.failed`, `error`) and exits 0 when the last main-thread turn completes
  and 1 when it fails. It answers the app server's own requests as `codex
  exec` did: an MCP elicitation is cancelled as non-interactive and any
  approval or user-input request is refused. Its codex child gets only `HOME`,
  `CODEX_HOME`, `PATH`, `LANG`, `TZ` and `SSL_CERT_FILE`. A
  `command_execution`, `file_change` or `web_search` item of any thread,
  sub-agents included, trips a kill switch: the runner writes a notice, kills
  the app server and exits 3.
  The runner uses the app server rather than `codex exec` because exec shuts
  codex down as soon as the main thread's turn ends, which kills the
  sub-agents that turn started (AC-J8). The runner follows every sub-agent
  thread the app server attaches and writes its start, its K3s MCP and skills
  calls and its end as notice lines (never as assistant messages). When the
  main thread's turn ends with sub-agents still running, the runner waits for
  them so their work is not cut short, then writes one notice line naming
  each agent and its final message (8 KiB at most each, keeping its
  beginning and end) — to the session output only. The platform opens no
  turn of its own: the model sees those results only if a later prompt asks
  for them. The wait is `CODEX_RUNNER_BACKGROUND_WAIT_MS` (default 10
  minutes); agents still running then are interrupted and reported as
  stopped.
  All of it is one job, so the whole invocation, waits included, runs under
  whatever `CLAUDE_CODE_RUN_TIMEOUT` the deployment set — by default none —
  and the next prompt waits in the queue.
  The agent projects notices, finished `agent_message` text, a
  `· server.tool` line per MCP call (plus an `error:` line if it fails) and
  `error:` lines for failed turns, and drops everything else, including
  reasoning and tool output. Records are capped at 8 MiB per line.
  On every start and restore the agent rewrites the platform-owned
  `$HOME/.codex/config.toml`. It pins approval, sandbox, web search, file-based
  ChatGPT login (`cli_auth_credentials_store = "file"`,
  `forced_login_method = "chatgpt"`) and no update check. It turns off the
  shell, `unified_exec`, `view_image`, image generation, apps, plugins, browser
  and computer use, memories, hooks and the other side-channel features, and
  the bundled system skills. It sets no `developer_instructions`: the
  platform adds no text of its own to the model's input, and the MCP servers'
  tool descriptions are what tell the model how to use them. It registers two
  MCP servers:
  `skills` (`/agent skills-mcp`, a stdio MCP serving `list_skills` and
  `read_skill{name, file?}` from `CODEX_SKILLS_DIR`, with regular files only,
  no symlinks, nothing outside the directory and a 256 KiB cap per file, plus
  `refresh_skills` when the sidecar has a marketplace and
  `SESSION_PLATFORM_AGENT_URL` names this agent on loopback) and,
  only when the sidecar's `/healthz` reports `configured: true`, `k3s` at
  `K3S_MCP_PROXY_URL/mcp`. Codex is left with conversation, plugin skills and
  the K3s MCP (AC-J5). `apply_patch` and the collaboration (sub-agent) tools
  stay model-visible because the remote model catalog forces code mode and
  multi-agent on. The read-only sandbox and the kill switch are what stop
  `apply_patch`; sub-agents are allowed and run under the same config,
  sandbox and kill switch (AC-J8). Plugin skills come
  from the sidecar's `/plugin-seed` bundle (the `minimax-code` format). Each
  `skills/<name>/` directory a seeded plugin names is installed as
  `$HOME/.agents/skills/<plugin>--<name>/` with the managed marker; stale
  managed skills are removed and skills the user installed are left alone.
  The agent waits up to 90 s for the sidecar and its seed. After that it
  starts without skills, or without the K3s MCP, rather than failing the pod.
  `POST /plugins/refresh` (AC-J7) fetches them again mid-session: only
  between turns (409 while a turn runs or waits, a checkpoint or another
  refresh is under way), it asks the sidecar's `POST /plugin-seed/refresh` to
  clone the marketplace once more, re-syncs the managed skills from the new
  bundle and answers `{state, revision, added, updated, removed}`. A refresh
  that cannot fetch or read the new bundle answers 502 and leaves the skills as
  they were. Nothing is written into the conversation: the next turn's prompt
  is the user's own, and the refresh leaves only a transcript line. Nothing
  refreshes on its own. The model's `refresh_skills` posts to the loopback-only
  `POST /plugins/refresh/turn`, which does the same refresh from inside the
  running turn: once per turn (429 after), 409 outside a turn or while a
  checkpoint waits, 403 from anything but loopback. The tool result names the
  changes; the transcript line is written after that turn's end marker.
  Both codex types also get `scheduler` at `SESSION_SCHEDULER_MCP_URL`
  (the sidecar's `/scheduler/mcp`, docs/prd/session-scheduler.md AC-P1~P3):
  `schedule_once`, `loop_create` (fixed `interval`, or self-paced with
  `fallback_interval`), `loop_next`, `schedule_list` and `schedule_cancel`.
  Times are ISO 8601 durations or RFC 3339 times only; limits are 20
  schedules, 16 KiB prompts, 1 minute to 24 hours between runs and 7 days of
  life. The sidecar (enabled by `SESSION_SCHEDULER_AGENT_URL`, this agent on
  loopback) keeps the schedules in memory and, when the loopback-only
  `GET /queue` reports the agent idle, puts one run at a time on the queue
  with `POST /write` — the registered prompt as it is, with nothing added.
  `GET /scheduler` relays the sidecar's schedule count; the control plane's
  idle reaper holds a codex session while it is above zero (AC-P3).
  On a paired manager (`MANAGER_MONITOR_LANE=1`), the Codex monitor reads
  `MANAGER_MONITOR_CODEX_MODEL` and `MANAGER_MONITOR_CODEX_EFFORT` (AC-N11).
  Each unset or empty value inherits the corresponding chat setting.
  To run Claude Code on the monitor, set `MANAGER_MONITOR_RUNNER=claude` with
  `MANAGER_MONITOR_CLAUDE_MODEL`, `MANAGER_MONITOR_CLAUDE_EFFORT` and
  `MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN`. Each turn is
  `claude-monitor-runner --mode monitor ... -- PROMPT` (`CLAUDE_MONITOR_RUNNER_BIN`),
  always a new conversation. It runs `claude-runner`'s code with the Agent
  SDK and bundled CLI pinned independently in `claude-monitor-runner/`. Both
  runners support Claude Opus 5.6. The monitor
  gets the same MCP servers at the same lane addresses and the same plugin
  skills, installed as `$HOME/.claude/skills/<plugin>--<name>/`; its only
  built-in tools are `Skill`, `ToolSearch` and a `Read` confined to those skills
  and to tool results the CLI saved for being too long. The agent removes the
  token from its own environment at start, so only that lane's runner has it.
  The parent lane is Codex either way.
  Apart from that token the pod has no provider credential: `K3S_MCP_PROXY_URL` must be
  `http://<loopback IP>:8093` (the `k3s-mcp-proxy` sidecar, AC-J6), and the
  agent refuses to start if `OPENAI_API_KEY`, `CODEX_API_KEY`,
  `CODEX_ACCESS_TOKEN`, `K3S_MCP_TOKEN`, any `ANTHROPIC_*` key, `GITHUB_TOKEN`
  or another credential a bundled CLI reads is set. The ChatGPT login
  (`$HOME/.codex/auth.json`) and codex's own thread history are part of HOME,
  so the archive carries them and a restored session stays signed in. The
  control plane only offers the archive when `CODEX_ARCHIVE_ENABLED` is set
  (AC-J4). Before archiving, the agent drops the absolute helper links codex
  leaves in `$CODEX_HOME/tmp/arg0-linux` when a run is killed. The image build
  installs the runner with `npm ci`, runs its `node --test` suite, renders the
  managed config with the hidden `/agent codex-render-config <home>` (widest
  surface, K3s MCP included) and runs `codex-runner/surface-check.mjs` against
  it. The check runs `codex debug prompt-input` and fails the build if
  `exec_command`, `write_stdin`, `view_image` or another shell, image or web
  tool is model-visible or if bundled system skills are listed (which would
  mean codex did not load the managed config). That rendering does not include MCP
  tools, because codex does not wait for MCP servers there, so the check
  covers what the config removes.
- `codex-task` (`docs/prd/codex-task-workload.md`) is `codex-manager`'s pod and
  runner with claude-code's tool level (AC-M1). Each job executes
  `codex-runner --mode task --model MODEL [--effort EFFORT] [--resume] --
  PROMPT`; `CODEX_REASONING_EFFORT` (`minimal`, `low`, `medium`, `high` or
  `xhigh`, AC-M4) sets codex's `model_reasoning_effort`. Both types take it:
  `codex-task` from the session or `codex-task-config`'s `reasoning-effort`,
  `codex-manager` only from `codex-config`'s (AC-J1); any other value refuses start. Task mode runs with sandbox
  `danger-full-access`, approval policy `never`, sandbox network on and web
  search off, and has no kill switch; it waits for its sub-agents the same
  way (AC-J8). Its managed `config.toml` leaves the
  shell and `unified_exec` on, opens the sandbox, keeps every other
  `codex-manager` switch; like it, it sets no developer instructions. The ChatGPT login is the auth
  slot's `auth.json` (`AGENT_AUTH_SLOT_DIR`), kept in sync with
  `$HOME/.codex/auth.json` — copied into HOME before every turn (HOME's copy
  removed when the slot has none), back every second while the runner works
  and once more after it exits (a file removed in HOME empties the slot),
  always by atomic 0600 replace rather than a symlink — and left out of the
  archive (AC-M2, AC-M3, `docs/prd/agent-auth-pool.md` AC-N4;
  `GET /auth-slot` answers `{"signedIn": bool}` for a workload with a slot and
  404 otherwise); an empty slot gets the same in-turn device-code sign-in as
  `codex-manager`, and the end-of-turn copy keeps it for the next session. The
  image build renders both modes (`/agent codex-render-config <home>
  chat|task`) and runs `surface-check.mjs --mode chat|task`: task mode must
  show a shell tool, and no image or web tool or bundled skill.
- `k3s-mcp-proxy` is the `minimax-code` helper pod's K3s MCP proxy, and the
  `claude-code`, `codex-manager` and `codex-task` pods' loopback sidecar (`DATA_PLANE_PROXY_PLACEMENT=sidecar`,
  `127.0.0.1:8093`): the
  credential-proxy implementation with the MCP Streamable HTTP header allowlist
  (`Accept`, `Content-Type`, `Mcp-Session-Id`, `Mcp-Protocol-Version`,
  `Last-Event-Id`, `User-Agent`), bound per `DATA_PLANE_PROXY_PLACEMENT` like
  the provider proxy (`:8093` in the helper pod), forwarding to the
  origin of `K3S_MCP_URL` (default `https://homelab-k3s-mcp.llkm.nl`) with
  `K3S_MCP_TOKEN` as the bearer. Without a token it still starts, reports
  `configured: false` on `/healthz`, and answers everything else with 503.
  Session traffic passes a deny filter first: a `tools/call` for any tool in
  `k3sMCPDeniedTools` (`k3s_mcp_tool_deny.go` — the writes, `resource_exec`/
  `attach`/`port_forward`/`proxy`, `opensearch_*`, `session_*`,
  `dear_baby_reset_user`, `github_commit_status_create`) is answered with an
  `isError` tool result and never forwarded, because `mcode` runs with
  `--permission full` and has no deny rules of its own.
  With a token it also bootstraps the plugin marketplace for the workload pod,
  which cannot reach GitHub: it asks the K3s MCP for a `plugin-marketplace` read
  token through its own handler in process, clones
  `PLUGIN_SEED_MARKETPLACE_URL` into `PLUGIN_SEED_MARKETPLACE_DIR` with a
  URL-scoped header, and serves the plugins named in `PLUGIN_SEED_PLUGINS`
  (the session's selection; empty or unset means none, and then nothing is
  cloned and the bundle is `ready` and empty) — manifest plus the files its `skills`, `commands`,
  `agents` and `mcpServers` fields name, never hooks — at `GET /plugin-seed`
  (503 while bootstrapping, then `ready`, `failed` or `unconfigured`).
- `mcp` is the session MCP that runs in the helper pod's other container
  (AC-F4). It serves `/healthz` and a JSON-RPC endpoint at `/mcp` that answers
  `initialize`, `ping`, `tools/list` and `tools/call`. It offers one external
  tool, `web_fetch_get`, and every call to it passes the human approval gate
  (AC-F3): the request is created on PocketAide's external approval API at
  `APPROVAL_GATEWAY_URL` under the external identifier
  `{SESSION_ID}:{requestID}`, authenticated with the helper pod's
  ServiceAccount token (audience `pocket-aide`) read from
  `APPROVAL_GATEWAY_TOKEN_FILE`, and the outbound GET happens only after an
  APPROVED decision. A rejection, expiry, poll timeout or gateway outage comes
  back as an `isError` tool result, never as a transport error, so the agent
  reads the refusal and carries on with the session still `active`. **Without
  the gateway URL or a readable token the tool list is empty** — a container that cannot ask
  a human offers nothing rather than reaching out ungated. It keeps no state —
  the helper pod is discarded on freeze and rebuilt on restore.
- `credential-proxy` holds the provider credentials outside the tool-running
  container. It reads the real
  `ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN`, pins every request to that
  configured HTTPS upstream (plain HTTP is rejected), forwards only an explicit
  Anthropic/Claude/Stainless header allowlist, rejects tunnels/upgrades, and
  injects the real token as `Authorization: Bearer …`. Provider `text/event-stream`
  bodies are forwarded incrementally up to a 64 MiB raw-upstream cap: a safe
  flushed chunk reaches Claude before upstream EOF, while a streaming literal
  redactor holds possible token suffixes across response reads so a split
  credential is never exposed transiently. This does not buffer the full
  Anthropic SSE response. Set
  `DATA_PLANE_AGENT_ADDR` to match its placement, declared by
  `DATA_PLANE_PROXY_PLACEMENT`: `sidecar` (the default when unset) is the
  `claude-code` arrangement and accepts loopback binds only, while `helper` is
  the approval gate's arrangement in the session helper pod and requires a
  pod-network bind because its client is a pod away (AC-F6). Each placement
  rejects the other's address, so opening the wider bind for the helper cannot
  reach the sidecar. What keeps the wider bind safe is AC-F2's ingress policy,
  which the control plane creates with the helper pod and which admits only that
  session's workload pod. Its `/healthz` endpoint never contacts the upstream.

Claude's cwd (`workspace/`) and HOME (`home/`) live under
`CLAUDE_CODE_STATE_DIR` (default `/session/state`). Kubernetes mounts the
session volume at `/session`, leaving the replaceable state tree one level
below the mount point so restore can atomically swap it without trying to
rename an active mount. Its checkpoint closes prompt admission, drains accepted
work, and archives that state tree plus the redacted scrollback; restore safely
installs the archive before reopening writes. When the workload mounts the
session's shared volume (`SESSION_SHARED_DIR`, a type behind the approval gate — minimax-code),
the archive also carries that volume under `shared/` and restore copies it into
the next round's freshly mounted volume; an archive with shared files refuses to
restore into a pod without one rather than dropping them (AC-F5).

A restore target keeps `DATA_PLANE_RESTORE_MODE=1` for its whole life, so a
landed restore also writes `/session/.session-restored` beside the state tree
(never inside it, so no archive carries it). An agent container that restarts
in that pod — an OOM kill, say — sees the marker and starts from the restored
state on the volume, like any other container restart (the in-memory
scrollback starts empty), instead of waiting for an archive the control plane
will not send again. Without the marker a restarted restore target waits as
before.

The shell's state tree sits at the same place (`SHELL_STATE_DIR`, default
`/session/state`, volume at `/session`). Its checkpoint closes write admission
(409) and SIGSTOPs the shell and its descendants so the home directory holds
still, archives `home/` plus the scrollback, and keeps both paused until the
control plane reclaims the pod or calls `/checkpoint/abort`, which SIGCONTs the
tree and reopens writes. A process that daemonized out of the shell's tree is
not paused.

Every workload agent also archives itself when its pod is terminated (AC-B5).
The control plane pushes an upload URL signed for the session's one archive key
(`sessions/<id>/checkpoint.tar`, which snapshots also overwrite) with
`PUT /auto-archive/target` (`{url, expiresAt, headers}`; the agent refuses any URL
whose address differs from `AUTO_ARCHIVE_URL_BASE`, set at pod creation, and any
header other than the `x-amz-meta-*` the signature covers — `x-amz-meta-writer:
pod:<name>`, sent with the upload) and takes it
back with `DELETE` before reclaiming the pod after a committed snapshot. The
pod's exec preStop hook (`/agent auto-archive-prestop /auto-archive/run`) calls
`GET /auto-archive/run` on loopback: with a valid URL the agent stops the running
turn instead of waiting for it (queued prompts are dropped and counted in the
output) or pauses the shell's tree, writes the same archive a checkpoint would,
and uploads it within 100 s of the pod's 110 s grace period. A `minimax-code`
workload uploads through its helper pod's session MCP container
(`/auto-archive/announce`, `PUT /auto-archive/relay`), whose own preStop
(`/auto-archive/hold`) keeps the helper up until an announced upload is through.
The image includes the official
`@anthropic-ai/claude-code` npm package. `entrypoint.sh` only execs the agent.
A `claude-code` agent reads its loopback `k3s-mcp-proxy` sidecar
(`K3S_MCP_PROXY_URL`, above) once per pod, on boot or after a restore: when the
sidecar holds a token and the session chose plugins (`CLAUDE_CODE_PLUGINS`;
AC-L1), it writes the sidecar's seed as a local `dlddu-plugins` marketplace
under `/tmp/session-platform-claude-plugins` — dropping each plugin's own K3s
MCP server — runs `claude plugin marketplace add <dir>` and
`claude plugin install <name>@dlddu-plugins` under a HOME of its own, and
exports the resulting `CLAUDE_CODE_PLUGIN_CACHE_DIR` to its turns; the managed
settings enable only what was installed. When the sidecar holds a token, every
turn also gets `--k3s-mcp-url http://127.0.0.1:8093/<path>`, which the runner
registers as the `k3s` MCP server and allows. What the sidecar cannot deliver is
left out with a warning rather than failing the pod.
Provider authentication credentials are not present in the Claude container or
inherited by its Bash tools. That container receives
`ANTHROPIC_BASE_URL=http://127.0.0.1:8091` and the non-secret
`ANTHROPIC_AUTH_TOKEN=session-platform-proxy`; the credential-proxy sidecar
alone receives the required ConfigMap `base-url` and Secret `auth-token` keys. The
optional Secret key `k3s-mcp-token` reaches only the `k3s-mcp-proxy` sidecar;
the agent refuses to start if the primary container receives `K3S_MCP_TOKEN`.
For a session whose immutable model metadata is `platform-default`, the primary
container also receives `CLAUDE_CODE_MODEL` from the platform ConfigMap's
optional `model` key. A missing or empty key omits `--model` and therefore delegates to the
installed Claude CLI; a concrete session model is instead injected literally
and takes precedence over the ConfigMap default. The optional model is not exposed
to the credential-proxy sidecar. Any non-empty effective model must match
`^(~[A-Za-z0-9][A-Za-z0-9._:/-]{0,126}|[A-Za-z0-9][A-Za-z0-9._:/-]{0,127})$`.
A leading `~` supports OpenRouter moving aliases. Invalid ConfigMap configuration
is rejected when the agent starts instead of being forwarded as CLI options.
Changes to that ConfigMap default are resolved
whenever a `platform-default` primary container starts, including a new pod,
a pod recreated after restore, or a container restart. They do not immediately
mutate a running container environment or a concrete session model.

The plural ConfigMap key `models` is not data-plane configuration and is never
projected into either session container. For UI presentation, the Deployment
projects the public singular `model` and plural `models` keys into the control
plane as `CLAUDE_CODE_DEFAULT_MODEL` and `CLAUDE_CODE_MODELS`. The config API
returns their validated startup snapshot; a concrete default is rendered once
as `<model> (platform default)`, while missing/empty falls back to the generic
alias. Either display change requires a control-plane rollout, but a session
pod still resolves its own `model` ConfigMapKeyRef whenever it starts. Missing,
empty, or `[]` preserves the UI's free-text input, and the catalog does not
restrict models accepted by the session API. If the config ConfigMap is
renamed, both control-plane ConfigMapKeyRef names must be patched to the same
literal name because Kubernetes does not interpolate
`CLAUDE_CODE_CONFIG_CONFIGMAP` there.

Fresh session HOME also receives a platform-managed `.claude/settings.json`
that enables only the session's chosen `<name>@dlddu-plugins` plugins (none
unless it chose some) and allows only the coding
tools `Read`, `Write`, `Edit`, `Glob`, `Grep`, and `Bash`; the agent does not use
`--dangerously-skip-permissions`. Every invocation starts Claude Code in `auto`
permission mode; the runner sets the mode as an SDK option, so neither a write
nor a prompt can change it.

Projected assistant text plus diagnostic stderr from one Claude invocation is
capped at 16 MiB after incremental redaction, including the terminal line
`[session-platform: invocation output truncated at 16 MiB]`. Cumulative Claude
scrollback is capped at 256 MiB, including
`[session-platform: session output limit reached; further prompts are disabled]`.
The cumulative cap never rewrites bytes already exposed through `nextOffset`.
The streaming writer holds incomplete UTF-8 and possible credential-match
suffixes until they are safe to expose, so every issued cursor lands on a UTF-8
code-point boundary and a credential split across runner writes is never
transiently readable.
Prompts accepted before the cap was observed still drain through the serial
worker (later output is discarded); new writes after the terminal marker return
507. Checkpoint/restore preserves the bounded bytes, terminal state, resume flag,
and every previously issued cursor.

The production archive transaction is control-plane generated and crash
recoverable. Before calling the agent, the control plane durably records a
private `preparing` transaction containing generation, owner, and source pod,
then supplies that generation in `X-Session-Checkpoint-ID`. After the archive
ref is durable it records `committing` before deleting the pod. Recovery claims
a `preparing` owner fence before aborting that exact generation and conditionally
clearing it; a `committing` transaction is never aborted and instead retries pod
reclamation and finalization. Snapshot/restore/recovery renew the default
15-second Lease every 5 seconds with a per-renewal deadline. A delayed abort can
never reopen a different active generation; repeating an already completed
abort is idempotent.

The shell and Claude modes expose `/healthz`, reachability-only `/attach`, `/write`,
`/read`, `/stream`, `/checkpoint`, `/checkpoint/abort`, and `/restore` on port
8090, with the same generation-fenced archive protocol for every type. `/read`
remains the non-consuming JSON replay/catch-up endpoint. `/stream?offset=N` is
a long-lived SSE view of the same append-only bytes. An `output` event uses
`nextOffset` as its id and JSON `{offset,payloadBase64,nextOffset}`; the decoded
byte count equals `nextOffset-offset`. Base64 preserves exact bytes and cursor
length rather than allowing Claude events to split a UTF-8 rune: every
server-issued Claude cursor and event boundary is a code-point boundary.

If the requested cursor is greater than the retained byte length, the agent
emits `event: reset` with that current length as both the id and
`data.nextOffset`. A receiver must discard partial decoder state, reconcile the
full retained history through `/read?offset=0`, and resume from that read's
cursor. `Last-Event-ID` takes precedence over the query cursor on a reconnect,
whether the agent endpoint is called directly or through the public proxy.
The SSE reset itself is passive; at the public API, the prescribed `POST /read`
reconciliation retains normal state-branched access semantics and can promote
an idle session and refresh `lastAccess`.
Comment keepalives carry no cursor or workload state, and there are no run/queue
lifecycle events. Restore-target agents report healthy while awaiting the
archive so provisioning cannot deadlock.
The credential proxy exposes only `/healthz` plus the fixed-upstream proxy on
its loopback port 8091; it never logs the token and strips/redacts it from
upstream responses.

The control plane's client-go orchestrator
(`control-plane/internal/adapter/k8s`) provisions each session pod from this
image (`DATA_PLANE_IMAGE`; published by `.github/workflows/image.yml`
as `…-data-plane`) with no command override — and refuses to mark a session
`active` until the attach stream opens. The in-code fallback image remains a
generic `alpine:3.20`, which cannot pass the shell readiness probe: real
deployments must inject `DATA_PLANE_IMAGE` (deploy/base/deployment.yaml and the e2e
overlay both do). The control plane talks to a cluster either via its in-cluster
config (as a pod) or the ambient kubeconfig (local development against a kind
cluster).

Every workload type's archive round trip is exercised by the kind e2e overlay.
Each type has its own control-plane data-transfer gate because archives move
session files to the checkpoint store: `SHELL_ARCHIVE_ENABLED`,
`CLAUDE_CODE_ARCHIVE_ENABLED`, `MINIMAX_CODE_ARCHIVE_ENABLED` and
`CODEX_ARCHIVE_ENABLED`. Session pods need no privilege for any of them.


## AI transcript logs

The agent writes the same UTF-8 text as the session read API to stdout
as JSON records with `msg="session_transcript"`. This includes prompts,
responses and turn markers after existing redactions. Treat pod logs and
all destinations that collect them as private conversation data. Shell
PTY traffic and helper containers are excluded.

For example, to read the monitor lane in Loki, use

```logql
{namespace="session-platform"} | json | msg="session_transcript" | lane="monitor" | line_format "{{.payload}}"
```

Use `parent` for manager chats or `main` for other AI workloads. Group by
pod, `run` and `lane`. Concatenate decoded `payload` strings by byte `offset`
without adding separators. A gap between `next_offset` and the next
`offset` indicates missing text.

Each lane emits at most one chunk per second during normal operation.
Chunks respect UTF-8 boundaries and leave room for JSON escaping. The
agent allows two seconds to flush on termination. Collection is best
effort. Rate limits or abrupt shutdown may drop records. A new process
starts at byte zero, so restored history can appear again under a new run.

## AI tool call logs

The transcript shows a tool call as its name alone. The call itself goes to
stdout as separate JSON records with `msg="session_tool"`, for every AI
workload, sub-agents included. The conversation and the read API do not
change.

| Field | Meaning |
|---|---|
| `phase` | `call` when the call starts, `result` when it returns |
| `tool`, `call_id` | the tool as `server.tool`, and the id that pairs the two phases |
| `turn`, `lane`, `run` | the turn's `seq` marker, and the transcript's `lane` and `run` |
| `agent` | the sub-agent that made the call; absent for the main thread |
| `status` | `completed` or `failed`, on results |
| `payload` | arguments in full, or the first 16 KiB of the result |
| `offset`, `next_offset` | this record's place in the payload, as in the transcript |
| `total_bytes`, `truncated` | the size before the cut, and whether there was one |

A call with no `result` never returned. For example, to read the SQL a
manager ran, use

```logql
{namespace="session-platform"} | json | msg="session_tool" | phase="call" | tool="db.raw_query" | line_format "{{.payload}}"
```

Credentials the agent was started with, and tokens in the common GitHub,
Grafana, Anthropic, OpenAI and JWT formats, are masked. Nothing else is: a
secret in another format, or personal data, reaches the log as the tool
returned it. Non-text result parts are logged by kind only. The code of a
Codex code-mode cell is not logged; the tool calls it makes are.

These records are not paced, so a burst of calls can pass the collector's
rate limit and lose records. A missing `offset` range shows the loss.

## Paired parent chat replacement

A paired manager with a retained database slot and the pod-bound control
endpoint exposes `parent_chat_resume` on the authenticated parent work MCP.
There is no target argument. The sidecar verifies the parent proof separately
from the monitor proof. The control plane derives the session from the verified
workload Pod and checks the live Pod UID again before checkpointing.

1. Read `{"action":"status"}`, verify authority to interrupt both lanes and
   record outstanding task, assignment, receipt, review and schedule identities.
   The monitor conversation will restart. Its durable work remains in the slot.
2. Send `{"action":"request","key":"change_42","confirmed":true,"handoff":"…"}`
   once, then finish the calling turn. Use a unique key and a non-secret note
   of at most 8192 bytes. Reuse the exact payload after a lost acknowledgement.
   While waiting, `{"action":"cancel","key":"change_42"}` withdraws the request.
3. The slot journal fences new scheduled runs and schedule changes. Both
   queues must drain. The checkpoint closes both admissions together or
   refuses the race. Rollback reopens both. The controller records the
   generation with its snapshot transaction, reconciles every 15 seconds and
   retries restoration at most five times. A remaining snapshot retains the
   slot for an authorized ordinary restore of the same ID.
4. After the active generation matches, the sidecar delivers one keyed
   continuation behind any accepted input. Check the returned ticket and
   state. Only a proven unstarted turn can be requeued. A running turn is not
   replayed after interruption. Reconcile the ledger, worker receipts, user
   messages and external results before acting. The key deduplicates delivery,
   not third-party effects. A second replacement has a ten-minute cooldown.

The handoff carries live schedule IDs, prompts, lanes, intervals, absolute
deadlines, expiry and run counts. The standing round remains distinct from
parent reminders. Expired loops and consumed one-shots are excluded. Ordinary
manual snapshots without a handoff retain their previous scheduler behavior.
For first deployment roll out the controller before the agent. An old agent
cannot self-upgrade this way. Arrange a separately authorized same-session
transition and capture the original schedule settings before that transition.
