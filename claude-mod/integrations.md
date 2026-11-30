# Claude integrations: mod, hooks, ACP

Each Claude agent connects to orch through one integration: the mod (the default), the classic
hooks, or ACP. The user picks it in settings or per spawn, and orch keeps the code for all three.

## Decisions (Bryan, 2026-11-30)
- Nobody asked to remove the hooks. Commit 50483e99 removed them; they come back from `main`.
- The mod is the default. Users pick.
- ACP is the third integration. It is already a form (`--form acp`); Claude's adapter has `acp = null`.

## Gap
- Claude ACP needs an ACP agent program for Claude; orch has none, and Claude Code does not speak
  ACP by itself. Research the current program, then bring Bryan its name and install command.
  The binding is the `acp` role on the Claude adapter, argv only (Rule 9: wire format stays in `src/acp/`).

## The integration axis
- `AgentAdapter.integrations`: the integrations a harness offers, by id, the first one the default.
  Each is `{ bridge: BridgeRole | null; hooks: HookReportRole | null }` plus its launch argv.
  Claude: `mod` (bridge, `--plugin-dir`), `hooks` (hooks role, worker settings with hook entries).
  pi, omp, codex, opencode: one entry each, holding today's `bridge` / `hooks` values.
- `AgentAdapter.bridge` and `.hooks` go. Every reader asks one accessor for the agent's integration:
  `control/dispatch.ts` (takesLinkAction), `shared/harness.ts` (takesModel, echoesPrompts),
  `daemon/server/rpc.ts:138`, `daemon/server/handlers/restart-form.ts:147`, `daemon/server/spawn/index.ts:62`.
- Setting `defaults.integrations` (partial record by adapter id, like `defaults.forms`), and spawn flag
  `--integration <id>`. A value the harness does not offer is refused with the ids it offers.
- Store: `agent_integrations` (schema.ts), written with the spawn and never changed, like `agent_lanes`.
  A restart keeps it (law 5: a restart changes the form only). Needs `bun db:gen` (Bryan).
- Setup installs every integration: the plugin and the hook entries both. Doctor checks both.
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

## Events
- The mod adds one `*` hook that observes each Claude event and sends it to orchd in batches
  (`report-harness-event`: key, event name, time, a capped summary). orchd stores it in the events
  history; `orch events --agent <name>` shows it. The hooks integration sends what its hook events carry.

## Order
1. Schema (`agent_integrations`) -> Bryan runs `bun db:gen`.  <- done, waits on Bryan
2. Integration axis: types, settings, spawn flag, store row, the one accessor, the five readers.
3. Restore the hooks integration and its tests.
4. Events.
5. ACP research for Claude.

## Done in this session
- Live checks on the rebuilt mod: report, steer, abort, model, tool gate, questions all pass.
- Fixed: a turn that stopped with background work reported `done` early (mod `classic.Stop`).
