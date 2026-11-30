# W5: tests for the Claude adapter and its plugin

Context. Read `claude-mod/tasks/W4-mod.md` section T1 first: it states the end state of
`packages/orch/src/adapters/claude.ts` and the new `packages/orch/src/adapters/claude-plugin.ts`,
which are done. `src/adapters/claude-hooks.ts` is deleted, and so are the hook shim, the hooks
block of Claude's settings, and `extensions/claude/transcript-usage.ts`. The mod itself has its
own tests (`test/claude-mod.test.ts`, `test/claude-mod-daemon.test.ts`): do not repeat them.
Edit only the files your task names. Do not edit a file under `src/` or `extensions/`: if a test
shows the source is wrong, put the test title and the fact in your report message.
A test never runs a build, never starts a real `claude`, and never opens a pane.
All paths are inside `packages/orch/`. No `as` casts, no `any`.

## T1 `test/claude-adapter.test.ts` and the settings helper
Edit `test/helpers/settings.ts`: the helper near L50 writes a Claude settings file that holds
orch's hooks so a launch is accepted. A launch now needs the settings file (any parsed object)
and the plugin's `hooks/register.js` under `claudePluginDir(orchDir)`. Make the helper write
both: `{}` as the settings, and a one-line `register.js`. Import from `src/adapters/claude-plugin.ts`.
Edit `test/claude-adapter.test.ts`:
- Delete each test that ran the hook shim as a process or read a Stop-hook payload ("maps Claude hook
  events to presence reports", "retries the start report until the spawn has registered the agent",
  "exits silently and writes no presence without launch env", "fails hard and writes no presence on a
  malformed launch env", "shim and adapter extract identical text from one transcript") with the
  helpers and imports only they use.
- Launch tests: the interactive and the headless argv now hold `--plugin-dir <claudePluginDir(orchDir)>`
  after `--settings <file>`. Add one test: a launch with no `hooks/register.js` throws a message that
  ends with `run orch setup`.
- Settings tests: the worker settings file holds no `hooks` key; a `hooks` key in the file is removed
  by an install; the user's other keys stay.
- Capability test: `claudeAdapter.bridge` equals `{ takes: ["dispatch", "steer", "answer"], asks: "turn" }`.
- Keep every test of the model catalogue, the session view, result extraction, compaction, read-only
  argv and the connector switch, changed only where the settings or argv shape changed.
Run `test/claude-adapter.test.ts`, `test/spawn-traits.test.ts`, `test/adapter-roles.test.ts`,
`test/adapter-model-flag.test.ts` and `test/compaction-env.test.ts` once after the edits, and fix what
your edits or the new adapter shape broke in those five files.
Verify: test/claude-adapter.test.ts test/helpers/settings.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Plugin file tests and the doctor test
Delete `test/claude-hooks.test.ts`. Create `test/claude-plugin.test.ts` for `src/adapters/claude-plugin.ts`:
- `claudeSettingsPath` is `<orchDir>/claude/settings.json`; `claudePluginDir` is `<orchDir>/claude/plugin`;
  `claudeModBundlePath(root)` is `<root>/dist/extensions/claude-mod.js`.
- `claudePluginFiles(orchDir, settings, "1.2.3", "export function register() {}")` has exactly three keys:
  `.claude-plugin/plugin.json`, `hooks/hooks.json` and `hooks/register.js`.
- The parsed `plugin.json` has `name: "orch"`, `version: "1.2.3"`, and a `userConfig` with exactly the keys
  `socket`, `port_file`, `token_file`, `retry_ms`, `report_timeout_ms`. Each field has `type`, `title`,
  `description` and `default`. `socket.default` is `<orchDir>/orchd.sock`, `retry_ms.default` equals
  `settings.daemon.bridge_reconnect_ms`, and `report_timeout_ms.default` equals `settings.daemon.report_timeout_ms`.
- The parsed `hooks/hooks.json` has `modules: ["./register.js"]`.
- The keys of `userConfig` are the option names the mod reads: assert that the text of
  `extensions/claude/daemon.ts` holds each key as a quoted string.
- The mod names orch's launch env by literal: assert that the text of `extensions/claude/index.ts` holds
  `$.env.get("<name>")` for `LAUNCH_ENV` (`src/identity/launch.ts`), and for `READ_ONLY_ENV` and
  `OUT_DIR_ENV` (`src/policy/read-only.ts`).
Rename `test/doctor-claude-hooks.test.ts` to `test/doctor-claude-plugin.test.ts` (create the new file, delete
the old) and rewrite it for `diagnoseClaudeShim` as it is now. Cases: current settings and plugin files give
`ok` with id `claude-plugin`; a missing bundle warns; a plugin file with other text warns and its fix rewrites
it; a missing settings file warns and its fix writes it; a malformed settings file fails and offers no fix;
the user's own keys in the settings file stay through a rewrite; a `hooks` key in the settings file makes it
stale and a rewrite removes it; the connector switch follows `workers.inherit_mcp` as the old test checks.
Run the two new files once after the edits.
Verify: test/claude-plugin.test.ts test/doctor-claude-plugin.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
