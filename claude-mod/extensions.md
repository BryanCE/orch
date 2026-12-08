# Claude extensions: mod, hooks, ACP

Each Claude agent connects to orch through one extension: the mod (the default), the classic
hooks, or ACP. The user picks it in settings, and orch keeps the code for all three.

## Decisions (Bryan, 2026-11-30)
- Nobody asked to remove the hooks. Commit 50483e99 removed them; they come back from `main`.
- The mod is the default. Users pick.
- ACP is the third extension. It is already a form (`--form acp`); Claude's adapter has `acp = null`.

## Decision (Bryan, 2026-12-07): the installed Claude Code picks the extension
- Spawn takes no flag. With no `defaults.extensions` entry, a Claude agent runs the first extension its
  installed Claude Code is new enough for, in this order: the mod, then ACP, then the hooks.
- A Claude Code older than the hooks need is not supported: the spawn is refused and says which version to update to.
- A `defaults.extensions` entry that names an extension the installed Claude Code is too old for is refused the same way.
- Each extension states its own floor, as a plexer does (`VersionRole` in `src/types/backend.ts`). Core holds no version.
- Built 2026-12-07 for the mod and the hooks: `ExtensionRole.supported`, `AgentAdapter.version`, `spawnExtension` in
  `src/shared/harness.ts`. Floors are in `extensions/claude/vocabulary.ts`: mod `>=2.1.339`, hooks `>=2.1.145`.
- Open: ACP is no extension yet, so it has no place in the order. Doctor does not yet say which extension the
  installed Claude Code runs. The mod's floor is the version it was run on, not the oldest that works.

## Gap
- Claude ACP needs an ACP agent program for Claude; orch has none, and Claude Code does not speak
  ACP by itself. Research the current program, then bring Bryan its name and install command.
  The binding is the `acp` role on the Claude adapter, argv only (Rule 9: wire format stays in `src/acp/`).

## The extension axis
- `AgentAdapter.extensions`: the extensions a harness offers, by id, the first one the default.
  Each is `{ bridge: BridgeRole | null; hooks: HookReportRole | null }` plus its launch argv.
  Claude: `mod` (bridge, `--plugin-dir`), `hooks` (hooks role, worker settings with hook entries).
  pi, omp, codex, opencode: one entry each, holding today's `bridge` / `hooks` values.
- `AgentAdapter.bridge` and `.hooks` go. Every reader asks one accessor for the agent's extension:
  `control/dispatch.ts` (takesLinkAction), `shared/harness.ts` (takesModel, echoesPrompts),
  `daemon/server/rpc.ts:138`, `daemon/server/handlers/restart-form.ts:147`, `daemon/server/spawn/index.ts:62`.
- Setting `defaults.extensions` (partial record by adapter id, like `defaults.forms`). Spawn takes no flag
  for it and reads the setting. A value the harness does not offer is refused with the ids it offers.
- Store: `agent_extensions` (schema.ts), written with the spawn and never changed, like `agent_lanes`.
  A restart keeps it (law 5: a restart changes the form only). Needs `bun db:gen` (Bryan).
- Setup installs every extension: the plugin and the hook entries both. Doctor checks both.
  A worker settings file loads the hook entries only for a `hooks` launch; the mod loads only through
  `--plugin-dir` for a `mod` launch, so no session runs both.

## Restore from main
- `extensions/claude/index.ts` (hook shim) as `extensions/claude/hooks.ts`; the mod moves to
  `extensions/claude/mod.ts`. The shim's PreToolUse asks orchd's `tool-gate` RPC (one ruling place,
  Rule 21), not the old local `preToolUse`.
- `extensions/claude/transcript-usage.ts`, `src/adapters/claude-hooks.ts`, `src/control/echo.ts`,
  `HookReport` / `HookReportRole` in `types/adapter.ts`, `ControlAck "echo"`, the echo ack and retype
  in `control/dispatch.ts`, `build:hooks` in `packages/orch/package.json` and `build:dist`,
  the `claude-hooks` literal in `scripts/check-bridge.ts`.
- Tests: `claude-hooks.test.ts`, `claude-transcript-usage.test.ts`, `doctor-claude-hooks.test.ts`,
  and the hook cases of `claude-adapter.test.ts`.
- The restored Stop hook takes the background-work fix: its input carries `background_tasks` and
  `session_crons`; a Stop with work in flight reports `working`, not `done`.

## Events (built 2026-12-07, not yet run in a live session)
- The mod's one `*` hook reports the events in `REPORTED_EVENTS` (`extensions/claude/vocabulary.ts`) to orchd in
  batches: `report-harness-event` with the key and, per event, its name, time and a capped summary.
- orchd publishes each as a `harness` event on its event log. `orch events --agent <name>` shows it, and
  `--only harness` or `--hide harness` filters it. It reaches no monitor and no notifier.
- The hooks extension sends one such event per hook it runs, named `classic.<HookEvent>` as the mod names it.
- Settings: `daemon.harness_event_batch_ms`, `daemon.harness_event_chars`.

## Order
1. Schema (`agent_extensions`, renamed from `agent_integrations` on 2026-12-07) -> Bryan runs `bun db:gen`.  <- waits on Bryan
2. Extension axis: types, settings, store row, the one accessor, the five readers.
3. Restore the hooks extension and its tests.
4. Events.  <- built, needs a live check after `bun run build:orch:dev`
5. ACP research for Claude.

## Done in this session
- Live checks on the rebuilt mod: report, steer, abort, model, tool gate, questions all pass.
- Fixed: a turn that stopped with background work reported `done` early (mod `classic.Stop`).
