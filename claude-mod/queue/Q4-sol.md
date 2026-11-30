Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 A prompt report names a real delivery, and the tool gate names a real agent
Two defects from `claude-mod/findings/server-review.md` (entries 2 and 6). Do not edit `src/daemon/server/rpc.ts`,
`src/daemon/client/protocol.ts`, a file under `extensions/` or `src/adapters/`.
- `src/daemon/server/status-report.ts`, `acceptPromptReport`: when `delivery` is not null, load the outbox row with
  `selectOutboxMessage(directory, delivery.id)` (`src/store/outbox-rows.ts:91`). Throw
  `delivery <id> is not a <action> for <key>` when the row is absent, when its target is not `key`, or when its
  payload's `action` is not `delivery.action`. A row that is already acked is accepted: the mod acks before it reports.
  For a `dispatch`, also throw when a run with that dispatch id exists under another agent key.
- `src/daemon/server/handlers/tool-gate.ts`, `gateToolCall`: when `agentView(directory, request.key)` is null, return
  `{ ruling: "refuse", reason: "agent <key> does not exist" }` before every other ruling.
- Tests: in `test/daemon-events.test.ts` (it has the `report-prompt` cases): an unknown delivery id is refused with that
  message and changes no status; a delivery id whose row targets another agent is refused; a steer row reported as
  `dispatch` is refused; the existing cases pass with real outbox rows. In `test/tool-gate-rpc.test.ts`: a `Write`
  for an unknown key with `ORCH_READ_ONLY` set gives the `refuse` ruling with that reason.
Run the two test files once.
Verify: src/daemon/server/status-report.ts src/daemon/server/handlers/tool-gate.ts test/daemon-events.test.ts test/tool-gate-rpc.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Every Claude session of the user loads orch's plugin
Today only a session orch launches loads the plugin (`--plugin-dir`). A lead is a Claude session the user starts,
and orchd will push monitor lines to it through the mod, so that session needs the plugin too.
Claude Code loads a plugin with no flag when the user's settings (`~/.claude/settings.json`) list a local
marketplace directory and turn the plugin on. Such a plugin loads in place, from the directory, at each session start:
`{"extraKnownMarketplaces":{"orch":{"source":{"source":"directory","path":"<dir>"}}},"enabledPlugins":{"orch@orch":true}}`.
The marketplace directory holds `.claude-plugin/marketplace.json` with `name`, `owner: { name }` and
`plugins: [{ name, source }]`, where `source` is a path that starts with `./`.
A worker must load the mod one time, so its settings file turns the marketplace copy off and keeps `--plugin-dir`.
Do not edit a file under `extensions/` or `src/daemon/`.
- `src/adapters/claude-plugin.ts`: export `CLAUDE_MARKETPLACE_NAME = "orch"`, `CLAUDE_PLUGIN_ID` (`"orch@orch"`, built from
  the two names), `claudeMarketplaceDir(orchDir)` (`<orchDir>/claude`, the parent of `claudePluginDir`),
  `claudeMarketplaceFile(orchDir)` (`<orchDir>/claude/.claude-plugin/marketplace.json`), `claudeMarketplaceText()`
  (`{ name: "orch", owner: { name: "orch" }, plugins: [{ name: "orch", source: "./plugin" }] }` as 2-space JSON with a
  final newline), `claudeUserSettingsPath()` (`expandHome("~/.claude/settings.json")`, `src/shared/home.ts`), and
  `withLeadPlugin(userSettings, orchDir)`: the given settings object with `extraKnownMarketplaces.orch` and
  `enabledPlugins["orch@orch"]: true` set and every other key and entry kept.
- `src/adapters/claude.ts`: `installClaudePlugin` also writes the marketplace file, and writes the user's settings file
  as `withLeadPlugin` gives it when the file differs (a missing file is `{}`; a file that does not parse is left as it is
  with one warning line that names it). The worker settings (`withOrchKeys`) gain
  `enabledPlugins: { ...<the keys already there>, "orch@orch": false }`. `diagnoseClaudeShim` is also stale when the
  marketplace file differs or when the user's settings differ from `withLeadPlugin` of themselves; its detail names
  the file that is stale. A user settings file that does not parse gives `fail` with no fix, as the worker file does.
  Use the write helpers the file already has (`throughTemporary`, `settingsText`, `installSettingsOrEmpty`).
- Tests. `test/preload.ts` moves `HOME` to a sandbox, so `claudeUserSettingsPath()` is safe to write in a test.
  `test/claude-plugin.test.ts`: the new paths, the marketplace text, and `withLeadPlugin` keeps another marketplace
  and another enabled plugin. `test/doctor-claude-plugin.test.ts`: after an install the check is `ok`; a user settings
  file without the keys warns and the fix writes them and keeps the user's other keys; a malformed user settings
  file fails with no fix; a missing marketplace file warns. `test/claude-adapter.test.ts`: the worker settings hold
  `enabledPlugins["orch@orch"] === false`; an install writes the two user keys.
Run the three test files once.
Verify: src/adapters/claude-plugin.ts src/adapters/claude.ts test/claude-plugin.test.ts test/doctor-claude-plugin.test.ts test/claude-adapter.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
