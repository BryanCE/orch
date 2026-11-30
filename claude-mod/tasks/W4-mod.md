# W4: the Claude mod replaces the Claude hooks

Context for every task. Claude Code now loads "mods": a plugin directory with a hooks module.
orch's Claude integration is now a mod, in `packages/orch/extensions/claude/`:
- `index.ts` exports `register(on, options)`. It reports the session to orchd and applies deliveries.
- `daemon.ts` is its HTTP link to orchd (`report`, `toolRuling`, `nextDeliveries`, `daemonOptions`).
- `tool-gate.ts` maps orchd's ruling on a tool call to Claude's terms (`isGatedTool`, `gateRequest`, `ruledCall`).
- `mod-api.ts` types the part of Claude's mods API the mod uses.
Read those four files before your task. They are final for this wave: do not edit them. If one
of them is wrong for your task, report it in one line and stop.
The old hook shim, the hooks block in Claude's settings, and `report-prompt` echo are gone.
Eight tasks run at once. Edit only the files your task names. A check error that names only
another task's files is that task's: report `pending`. All paths are inside `packages/orch/`.

## T1 The Claude adapter installs and loads the plugin
Files: `src/adapters/claude.ts`, `src/adapters/claude-hooks.ts` (delete), `src/adapters/claude-plugin.ts` (new).
End state of `src/adapters/claude-plugin.ts` (the plugin's file format lives here; it imports no adapter):
- Keep `claudeSettingsPath` and `claudeWorkerSettingsPath` as they are, moved from `claude-hooks.ts`.
- `export const CLAUDE_PLUGIN_NAME = "orch";`
- `claudePluginDir(orchDir)`: `path.join(orchDir, "claude", "plugin")`. Comment: the directory `--plugin-dir` names.
- `claudeModBundlePath(root)`: `path.join(root, "dist", "extensions", "claude-mod.js")`. Comment: the built mod inside a package root (source: extensions/claude/index.ts).
- `export const CLAUDE_MOD_FILE = "hooks/register.js";`
- `claudePluginFiles(orchDir, settings, version, mod)`: a `Readonly<Record<string, string>>` from each
  file's path inside the plugin directory (forward slashes) to its text. Three entries:
  - `.claude-plugin/plugin.json`: `{ name: CLAUDE_PLUGIN_NAME, version, description: "Reports this session to orch and applies what orch delivers", userConfig }`.
    `userConfig` has five fields, each `{ type, title, description, default }`:
    `socket` (string, default `daemonRuntimeFiles(orchDir).socket`), `port_file` (string, default `.port` of the same),
    `token_file` (string, default `.token` of the same), `retry_ms` (number, default `settings.daemon.bridge_reconnect_ms`),
    `report_timeout_ms` (number, default `settings.daemon.report_timeout_ms`). Write a plain title and a one-line description for each.
  - `hooks/hooks.json`: `{ description: "orch's hooks module", modules: ["./register.js"] }`.
  - `CLAUDE_MOD_FILE`: `mod`, the text of the built bundle.
  JSON text is `JSON.stringify(value, null, 2)` plus a newline.
  `daemonRuntimeFiles` is in `src/daemon/client/runtime-files.ts`.
Delete `claude-hooks.ts` with `CLAUDE_HOOK_EVENTS`, `CLAUDE_HOOK_MATCHERS`, `claudeHookShimPath` and `claudeHookCommand`.
End state of `src/adapters/claude.ts`:
- L9: `textValue` now comes from `../text.ts`.
- The worker settings file holds no hooks. `withOrchKeys(current, settings)` returns
  `withConnectorSwitch(rest, workerPolicyFrom(settings))` where `rest` is `current` without its `hooks` key
  (orch owns that key, and its value is now nothing). Delete `claudeHooks`.
- `installSettingsForLaunch` no longer checks hooks: the file is present and parsed, or it throws as now.
- A launch loads the plugin: `pluginArgv(opts)` returns `[]` with no `opts.orchDir`, else
  `["--plugin-dir", claudePluginDir(opts.orchDir)]`. It throws `no <path>; run orch setup` when
  `<plugin dir>/hooks/register.js` is not there. `interactiveArgv` and `headlessCmd` add it after `settingsArgv(opts)`.
- Install (`installShim`): write the worker settings file as now, then write every entry of
  `claudePluginFiles(orchDir, settings, packageManifest().version, <text of claudeModBundlePath(pkgRoot)>)` under
  `claudePluginDir(orchDir)`, each file whole through a temporary file and a rename (reuse `throughTemporary`).
  When the bundle is missing, write nothing of the plugin and warn as the missing shim does now
  (log id `claude.mod-missing`). The stdout line becomes `Claude Code plugin: wrote <plugin dir>`.
- `settingsFile.sync` also rewrites a plugin file whose text differs from the expected one, and
  returns the worker settings path when it wrote anything, else null.
- Doctor (`diagnoseClaudeShim`): id `claude-plugin`, label `Claude plugin`. A settings file orch cannot parse
  fails as now. A missing bundle warns. A settings file or a plugin file that differs from the expected one
  warns with the rewrite fix. Else ok, detail `orch's Claude plugin is current (<plugin dir>)`.
- The adapter: delete `hooks` and the `HookReportRole` import.
  `readonly bridge: BridgeRole = { takes: ["dispatch", "steer", "answer"], asks: "turn" };` with the comment
  `/** The mod takes each delivery as a prompt. An agent asks by ending its turn on a question. */`.
  Rewrite the class comment: presence comes from the mod (`idle` at session start and after `/clear`, `working`
  on each prompt, `asking` on a turn that ends on a question, `done`, `aborted` and `error` at the turn's end);
  orchd rules on Bash, Edit and Write calls through the `tool-gate` RPC.
  The `lifecycleControl` comment: `/clear` starts a fresh conversation; the mod then reports it idle.
- Keep functions under cyclomatic 12, one thing each. No `as` casts, no `any`.
Verify: src/adapters/claude.ts src/adapters/claude-plugin.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 The build makes the mod bundle
Read `docs/rules/scripts.md` (repo root) first. Never run a build.
Edit `package.json`:
- Replace the script `build:hooks` with
  `"build:mod": "bun build extensions/claude/index.ts --target=browser --format=esm --outfile dist/extensions/claude-mod.js",`.
- In `build:dist`, `bun run build:hooks` becomes `bun run build:mod`.
- If a `files` list or another script names `dist/scripts/claude-hooks.js` or `build:hooks`, change it the same way.
Edit `scripts/reset.ts`: read how `CLAUDE_HOOK_SHIM` (L31) is used. Rename it and its value so it names the
new bundle `claude-mod` under `dist/extensions/`, with the same behavior for the new path.
Search the repo (not `node_modules`, not `dist`, not `claude-mod/`, not `learnings/`) for `claude-hooks.js`,
`build:hooks` and `dist/scripts/claude-hooks`. Fix each hit in a script, a config file or a skill file. List
each hit in a doc file under `docs/` as `path:line` in your report message and leave it.
Verify: scripts/reset.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 `check-bridge` guards the mod
File: `scripts/check-bridge.ts` and `test/check-bridge.test.ts`.
1. L196: the literal owned by claude becomes `"claude-mod"` in place of `"claude-hooks"`.
2. The launch env rule (near L332): `extensions/claude/index.ts` may also name it. A mod has no process env:
   it reads the name through Claude's `$.env.get`, which takes a string literal. Update the message to name both files.
3. New rule: a mod has no Node API. `export const MOD_ENTRIES = ["extensions/claude/index.ts"] as const;`
   Each entry, followed through its value imports (skip `import type` and a named import whose every name is
   `type`), reaches no `node:` module and no package: only relative files and the `orch/core/*` alias
   (`orch/core/x.ts` is `src/x.ts`). Reuse the import walker the store-reach rule already has (near L829).
   Export a pure function a test can call with a fake file reader; it returns one message per breach,
   for example `extensions/claude/index.ts reaches node:fs through src/util.ts: a mod has no Node API`.
   Call it from the script's main run so a breach fails the check.
4. Tests in `test/check-bridge.test.ts`: a clean graph gives no message; a `node:` import two files deep gives
   one message that names the entry, the module and the file; a type-only import of a file that imports
   `node:fs` gives none; a package import gives one message.
Run the script once with `bun scripts/check-bridge.ts` after your edits. If it reports a breach in
`extensions/claude/`, put the exact output in your report message and change nothing there.
Verify: scripts/check-bridge.ts test/check-bridge.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Tests for the tool gate, both sides
Rewrite `test/claude-tool-gate.test.ts` for `extensions/claude/tool-gate.ts` as it is now:
- `isGatedTool`: true for `Bash`, `Edit`, `Write`; false for `Read`.
- `gateRequest("k", "/w", { ORCH_READ_ONLY: "1" }, { tool: "Bash", command: "bun test" })` equals
  `{ key: "k", cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "bun test" }, command: "bun test", env: { ORCH_READ_ONLY: "1" } }`.
  For `{ tool: "Edit", file_path: "a.ts" }` the `command` is null.
- `ruledCall(call, { ruling: "run" })` is `{ kind: "runs", call }`.
- `ruledCall(call, { ruling: "refuse", reason: "no" })` is `{ kind: "refused", reason: "no" }`.
- `ruledCall({ tool: "Bash", command: "bun test" }, { ruling: "lock", command: "orch lock -- 'bun test'", lockWaitMs: 180000 })`
  runs `{ tool: "Bash", command: "orch lock -- 'bun test'", timeout: 300000 }` (120000 default plus the wait).
  With `timeout: 500000` on the call the timeout is 600000 (the cap).
Create `test/tool-gate-rpc.test.ts` for `gateToolCall(directory, settings, request)` in
`src/daemon/server/handlers/tool-gate.ts`. Seed an agent on harness `claude` the way
`test/bridge-link-server.test.ts` does (`mintAgentId`, `seedStatus(directory, key, { agent: "claude", pid: process.pid, state: "working" })`).
Build `settings` from the test helpers other tests use for `OrchSettings` (search `test/helpers/` for the settings factory). Cases:
- No read-only env, command `ls`: `{ ruling: "run" }`.
- `locked_commands.commands` holds `bun test`, command `bun test a.test.ts`: ruling `lock`, `lockWaitMs` equals
  `settings.timeouts.lock_wait_ms`, and `command` ends with `lock -- 'bun test a.test.ts'`.
- env `{ ORCH_READ_ONLY: "1" }`, tool `Bash`: ruling `refuse`, reason `orch refused this tool: this agent is read-only.`
- env `{ ORCH_READ_ONLY: "1", ORCH_OUT_DIR: "/out" }`, cwd `/w`, tool `Write`, input `{ tool: "Write", file_path: "/out/a.md" }`: `{ ruling: "run" }`.
- Same env, input `{ tool: "Write", file_path: "/w/a.md" }`: ruling `refuse`.
- env `{ ORCH_READ_ONLY: "1" }`, tool `Read`: `{ ruling: "run" }`.
Run both files once after the edits.
Verify: test/claude-tool-gate.test.ts test/tool-gate-rpc.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T5 Tests for the mod
Create `test/claude-mod.test.ts` for `register` in `extensions/claude/index.ts`.
Build one typed fake `Engine` (from `extensions/claude/mod-api.ts`) and one fake `on` that keeps each hook by
event name, so a test calls a hook with an event and a `next`. No `as`, no `any`.
The fake `http.fetch(url, init)` records each call and answers by path:
- `/rpc`: one answer line per request line of the body. `{"id":<n>,"result":{"ok":true}}` by default; for the
  method `tool-gate`, `{"id":<n>,"result":<the ruling the test set>}`.
- `/next`: resolves with the reply line `{"id":1,"result":{"attached":true,"open":0}}` plus one line
  `{"delivery":...}` for the next delivery the test queued; with none queued it never resolves.
The fake `env.get` reads a record the test sets. `prompt.submit` records its input and resolves
`{ text: input.text }`, or what the test set. `session.id` gives `"s1"`, `info` gives `{ transcriptPath: "/t/s1.jsonl" }`,
`model` gives `"claude-test"`, `cwd` gives `"/w"`. `clock.sleep` resolves at once. `waitUntil` records its promise.
Options for `register`: `{ socket: "/o/orchd.sock", port_file: "/o/orchd.port", token_file: "/o/orchd.token", retry_ms: 5, report_timeout_ms: 500 }`.
Parse each recorded body into its request lines to assert on `method` and `params`. Cases:
1. No `ORCH_AGENT_ID`: after `session.start`, no fetch is made; `tool.call` on Bash and `turn.complete` call `next` and make no fetch.
2. With `ORCH_AGENT_ID=k`: `session.start` sends `report-status` with `key: "k"`, `state: "idle"`,
   `model: { provider: "anthropic", id: "claude-test" }`, `sessionId: "s1"`, `sessionPath: "/t/s1.jsonl"`, and opens `/next` with `attach` `{ key: "k" }`.
3. A queued delivery `{ id: "d1", message: { action: "dispatch", text: "do it" } }`: an `ack` `{ id: "d1" }` goes out,
   `prompt.submit` gets `{ text: "do it", asUser: true }`, then `report-prompt` `{ key: "k", prompt: "do it", delivery: { id: "d1", action: "dispatch" } }`.
4. A `steer` delivery: `prompt.submit` gets `{ text, asUser: true, wait: false }`, and the report names action `steer`.
5. `prompt.submit` answers `{ drop: "stopped" }` for a dispatch: a `report-status` with `state: "error"` and
   `lastError: "Claude did not take the dispatch: stopped"`, and no `report-prompt`. For a steer: `lastError` with no `state`.
6. The same delivery id two times: one `prompt.submit`, two `ack`.
7. `turn.complete` with `{ answer: "All done.", reason: "answer", usage: { input_tokens: 1, output_tokens: 2, cache_read_input_tokens: 3, cache_creation_input_tokens: 4 } }`:
   `report-status` `state: "done"`, `lastText: "All done."`, `tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 }`, `turns: 1`,
   then `report-result` with `text: "All done."` and `sessionPath: "/t/s1.jsonl"`. `waitUntil` got a promise. A second turn adds its usage: `turns: 2`.
8. `answer: "Which file?"`: a `question` request with `agentId: "k"` and `question: "Which file?"`, then `report-status` `state: "asking"`, and no `report-result`.
9. `reason: "aborted"`: `state: "aborted"`. `reason: "error"`: `state: "error"`, `lastError: "Claude ended the turn on an API error"`.
   `reason: "refusal"` with `refusal: { category: "c", explanation: "e" }`: `lastError: "Claude refused the turn: e"`.
10. A `turn.complete` with `agentId: "sub"` sends nothing.
11. `prompt.submit` hook, origin `{ kind: "composer" }`, text `hello`: `report-prompt` `{ key: "k", prompt: "hello", delivery: null }`.
    Origin `{ kind: "plugin" }`: nothing. A prompt with `command: { name: "clear", args: "" }`: nothing.
12. `session.end` with reason `clear`: `report-status` `state: "idle"`; the next turn reports `turns: 1`. Reason `other`: nothing.
13. `tool.call` `{ tool: "Bash", command: "bun test" }` with ruling `{ ruling: "lock", command: "L", lockWaitMs: 1000 }`: the
    `tool-gate` params are `{ key: "k", cwd: "/w", tool: "Bash", input: <the call>, command: "bun test", env: {} }`, and `next` gets
    `{ tool: "Bash", command: "L", timeout: 121000 }`. Ruling `refuse` with reason `no`: the hook answers `{ deny: "no" }` and `next` is not called.
    `tool.call` `{ tool: "Read" }`: no fetch. A fetch that rejects: the hook answers a `deny` that starts with `orch could not rule on this tool call`.
A report goes out after the ones before it, so await the hook, then wait until the recorded calls hold the request you expect (poll with a short timeout).
Run the file once after the edits. For each case that fails because the mod does something else, put the case
number and what the mod did in your report message. Do not change the mod.
Verify: test/claude-mod.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T6 Tests for the mod's link, and the dead transcript reader
Delete `extensions/claude/transcript-usage.ts` and `test/claude-transcript-usage.test.ts`: the mod reads usage
from each turn's end. Search `src`, `extensions`, `test` and `scripts` for `transcript-usage` and `transcriptUsage`
and report each other hit as `path:line`.
Create `test/claude-mod-daemon.test.ts` for `extensions/claude/daemon.ts`, with a typed fake `Engine` whose
`http.fetch` and `fs.read` are scripted and recorded. No `as`, no `any`. Cases:
- `daemonOptions({ socket: "/o/s", port_file: "/o/p", token_file: "/o/t", retry_ms: 5, report_timeout_ms: 500 })` gives the camel-case
  fields. A missing `socket` throws `orch plugin option socket is not set; run orch setup`.
- `report` posts to `http://orchd/rpc` with `method: "POST"`, `socketPath: "/o/s"`, `timeoutMs: 500`, and a body of one line per
  request, ids 1 and 2, each ending in a newline. It resolves true when every answer line has `result`.
- `report` resolves false when one answer line has `error`, when the status is 401, and when the fetch rejects with no port file.
- Socket fetch rejects, `fs.read("/o/p")` gives `"3716\n"`, `fs.read("/o/t")` gives `"tok\n"`: the second fetch goes to
  `http://127.0.0.1:3716/rpc` with header `authorization: "Bearer tok"` and no `socketPath`.
- `toolRuling` resolves the `result` of the answer line for each of the three rulings, and rejects with
  `orchd gave no ruling on the tool call` for an `error` line and for a result with no `ruling`.
- `nextDeliveries` posts `attach` `{ key }` to `/next` with `timeoutMs: 600000`, and resolves the deliveries of the
  `{"delivery":...}` lines. It rejects with `orchd attached no link` when the body holds only an `error` line.
Run the file once after the edits.
Verify: test/claude-mod-daemon.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T7 Lookup: the mods API for the next steps
The one source is the type file
`/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Search it with grep and read what you need. Use nothing from memory. Change no file outside `claude-mod/findings/`.
Write `claude-mod/findings/mods-next.md`. Copy each type and signature in full with its line number, and the
doc sentences that state a limit, a wait or a refusal:
1. `turn.step`: the full hook contract (a plain hook or a generator, what `next(e)` gives, how a hook passes a
   step through unchanged while it rewrites `model` and `effort`), the types of `model` and `effort`, and a complete example from the comments.
2. `turn.start` and `$.turn.abort`: the input of each, what abort does to running tools, and when abort rejects.
3. `tool.check`: its input type, each thing a hook may return (allow, ask, deny), and how it differs from `tool.call`.
4. The `AskUserQuestion` tool: its input shape (questions, options), its result shape, and how a `tool.call` hook
   answers it with its own result in place of the dialog. Search `AskUserQuestion` and `BuiltinToolResults`.
5. `$.tool.register`: `ToolSpec` in full, and how a `tool.call` hook serves a registered tool (its full name, how it returns a result).
6. `$.ui.status` and `$.ui.toast` signatures.
7. `session.receive` and `$.session.send`: types, and what a hook may do with a received message.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T8 Lookup: what orchd has for questions, abort, model and the lead
Change no file outside `claude-mod/findings/`. Run no `orch` verb, no build, no test, no git command.
Write `claude-mod/findings/server-next.md`, each fact as `path:line` from the repo root with the line of code:
1. Questions: the question row (`src/store/question-rows.ts`), how a question with options is recorded and answered
   (`recordAgentQuestion`, the `question` and `questions` RPC params, the `answer` handler in
   `src/daemon/server/handlers/write.ts`), what `optionId` is, and what marks a question answered.
2. Abort: every implementation of `AgentLink.abort` and `AgentLink.reset` (`src/control/agent-links.ts`), what each
   does, and the `abort` RPC path from the CLI to `deliverAbort`.
3. Model: `awaitControlOutcome`, `recordControlOutcome`, the `control-outcome` params, and exactly what
   `src/agent/model-control.ts` sends after it applies a model, with the fields of `applied`.
4. The lead: how a session that a human started registers (`register-session`, `sessionClaim`, `callerSession`), what
   `subscribe-events` needs to follow only that lead's agents, where `orch monitor` filters events (`monitor.on`),
   how `renderEventLine` and `mailLine` make a line, and how mail picks `events` or `prompt` (`mailDelivery`).
5. Every place that reads `row.bridgeAttached` or calls `linkAttached`, and what it decides from it.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
