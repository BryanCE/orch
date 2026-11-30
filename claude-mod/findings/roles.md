# T2 — Claude hook role and prompt echo

## 1. Claude hook exports and named symbols

- `packages/orch/src/adapters/claude-hooks.ts:13` — `export const CLAUDE_HOOK_EVENTS = ["SessionStart", "UserPromptSubmit", "Stop", "StopFailure", "Notification", "PreToolUse"] as const;`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:100` — `CLAUDE_HOOK_EVENTS.map(...)`; `:153` — checked for in settings.
  - `packages/orch/test/claude-adapter.test.ts:29` — imported; `:364` — fixture built from events; `:454` — checks each event.
  - `packages/orch/test/doctor-claude-hooks.test.ts:6` — imported; `:48` — iterates events.
  - `packages/orch/test/helpers/settings.ts:1` — imported; `:56` — builds hooks from events.
- `packages/orch/src/adapters/claude-hooks.ts:18` — `export const CLAUDE_HOOK_MATCHERS: Readonly<Partial<Record<(typeof CLAUDE_HOOK_EVENTS)[number], string>>> = {`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:101` — matcher lookup.
  - `packages/orch/test/doctor-claude-hooks.test.ts:6` — imported; `:49` — matcher lookup.
- `packages/orch/src/adapters/claude-hooks.ts:24` — `export function claudeHookShimPath(root: string): string {`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:98` — resolves shim; `:253` and `:273` — resolves shim for installation/diagnosis.
  - `packages/orch/test/doctor-claude-hooks.test.ts:6` — imported; `:60` — current shim path.
- `packages/orch/src/adapters/claude-hooks.ts:29` — `export function claudeSettingsPath(orchDir: OrchDir): string {`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:175`, `:233`, `:241`, `:250`, `:262` — launch/settings/diagnosis uses.
  - `packages/orch/test/claude-hooks.test.ts:6` — imported; `:12` — path assertion.
  - `packages/orch/test/claude-adapter.test.ts:29` — imported; `:201`, `:212`, `:373`, `:393`, `:414`, `:416`, `:426`, `:428`, `:429`, `:440`, `:452`, `:453` — settings-path uses.
  - `packages/orch/test/doctor-claude-hooks.test.ts:6` — imported; `:35`, `:73` — settings-path uses.
  - `packages/orch/test/helpers/settings.ts:1` — imported; `:54` — settings path.
- `packages/orch/src/adapters/claude-hooks.ts:35` — `export function claudeWorkerSettingsPath(orchDir: OrchDir, digest: string): string {`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:234` — builds worker settings path.
- `packages/orch/src/adapters/claude-hooks.ts:53` — `export function claudeHookCommand(shim: string, event: string, runtime: OrchRuntime, orchDir: OrchDir): string {`
  - `packages/orch/src/adapters/claude.ts:10` — imported; `:102` — generates hook command.
  - `packages/orch/test/claude-hooks.test.ts:6` — imported; `:16` — command assertion.
  - `packages/orch/test/doctor-claude-hooks.test.ts:6` — imported; `:46`, `:119`, `:131` — command construction.
- `installClaudeHooks` is internal: `packages/orch/src/adapters/claude.ts:249` — declaration; `:267` — diagnosis fix calls it; `:406` — install call.
- `diagnoseClaudeShim` is exported from `packages/orch/src/adapters/claude.ts:261`; references: `:411` and `packages/orch/test/doctor-claude-hooks.test.ts:5`, `:82`, `:92`, `:98`, `:110`, `:121`, `:133`, `:143`, `:155`, `:165`, `:174`, `:186`, `:198`, `:201`.
- `claudeHooks` is internal: `packages/orch/src/adapters/claude.ts:97` — declaration; `:193`, `:279` — calls.

## 2. Hook report role and prompt echo

- `packages/orch/src/types/adapter.ts:296` — `export interface HookReportRole {`; `:336` — `readonly hooks: HookReportRole | null;`.
- `packages/orch/src/adapters/claude.ts:16` — imports `HookReportRole`; `:328` — `readonly hooks: HookReportRole = { reports: ["start", "prompt"] };`.
- `packages/orch/src/shared/harness.ts:33` — `export function echoesPrompts(adapter: AgentAdapter): boolean {`; `:34` — `return adapter.hooks?.reports.includes("prompt") === true;`.
- `packages/orch/src/worker-prompt.ts:8` — imports `echoesPrompts`; `:80` — checks adapter to choose the worker header clause.
- `packages/orch/src/control/dispatch.ts:4` — imports `echoesPrompts`; `:129` — checks whether adapter echoes prompts; `:146` — non-bridged/non-echo behavior.
- `packages/orch/src/control/echo.ts:21` — `export function expectEcho(target: string, prompt: TypedPrompt): void {`; `packages/orch/src/control/dispatch.ts:17` imports it; `:130` calls it.
- `packages/orch/src/control/echo.ts:26` — `export function takeEcho(target: string, submitted: string): TypedPrompt | undefined {`; `packages/orch/src/daemon/server/status-report.ts:21` imports it; `:139` calls it.
- `packages/orch/src/daemon/server/status-report.ts:4` — imports `echoesPrompts`; `:134` checks it and calls `expectEcho`.
- `packages/orch/src/daemon/server/status-report.ts:138` — `export function acceptPromptReport(orchDir: OrchDir, key: string, prompt: string, publish: (event: NotifyEvent) => void, now = Date.now()): { ok: true } {`.
- `packages/orch/src/daemon/server/handlers/table.ts:39` — imports `acceptPromptReport`; `:127` — `"report-prompt": waking(state, (params) => acceptPromptReport(directory, params.key, params.prompt, publish)),`.
- `packages/orch/src/daemon/client/protocol.ts:660` — `"report-prompt": z.object({ key: nonBlank, prompt: z.string() }),`; `:908` — `"report-prompt": OK,`.
- `packages/orch/src/daemon/client/wire.ts:296` — parses `report-prompt` using `RPC_PARAMS`.
- `packages/orch/src/daemon/client/socket.ts:24` — `type ReportMethod = "report-status" | "report-result" | "report-prompt" | "question";`.
- `packages/orch/extensions/claude/index.ts:80` — `function report(method: "report-status" | "report-result" | "report-prompt" | "question", params: unknown): Promise<boolean> {`; `:156` — reports `"report-prompt"` with `{ key, prompt }`.
- `packages/orch/src/types/adapter.ts:292` — documentation names `report-prompt` as the prompt report.
- `packages/orch/src/control/echo.ts:3` — comment describes `report-prompt` as delivery acknowledgement.
- Test references: `packages/orch/test/claude-adapter.test.ts:55` (`PromptReportParams`); `:83` (`report-prompt` test handler); `packages/orch/test/daemon-events.test.ts:9`, `:13`, `:209`, `:281-283`, `:298-299`, `:307-308`, `:319` exercise/report prompt echo; `packages/orch/test/helpers/rpc-handlers.ts:110` — `"report-prompt": notStubbed,`.

## 3. `claude-hooks` and `build:hooks` names

- `packages/orch/package.json:24` — `build:dist` runs `bun run build:hooks`.
- `packages/orch/package.json:26` — `"build:hooks": "bun build extensions/claude/index.ts --target=node --format=esm --outfile dist/scripts/claude-hooks.js",`
- `packages/orch/scripts/reset.ts:31` — `const CLAUDE_HOOK_SHIM = "claude-hooks";`
- `packages/orch/scripts/check-bridge.ts:196` — `{ owner: "claude", literal: "claude-hooks" },`
- `packages/orch/src/adapters/claude-hooks.ts:25` — shim path ends in `dist/scripts/claude-hooks.js`.
- `packages/orch/src/adapters/claude.ts:263` — doctor check id `"claude-hooks"`.
- `packages/orch/extensions/claude/index.ts:4` — comment says it is bundled by `bun run build:hooks` into `dist/scripts/claude-hooks.js`.
- `packages/orch/test/claude-hooks.test.ts:16` — shim path string in test; `:19` — reads `src/adapters/claude-hooks.ts`.
- `packages/orch/test/claude-adapter.test.ts:278` — test key `"claude-hooks"`.
- `packages/orch/test/doctor-claude-hooks.test.ts:15`, `:29`, `:84`, `:123`, `:135`, `:145`, `:152`, `:157`, `:163`, `:167`, `:176`, `:188` — hook-related test paths, shim names, or diagnosis ids.
- `packages/orch/test/helpers/settings.ts:1` — imports `src/adapters/claude-hooks.ts`.
- `packages/orch/test/check-bridge.test.ts:550` — passes `src/adapters/claude-hooks.ts` to `checkIntegrationNameLine`.
- `docs/presence-durability-tasks.md:113` — mentions `test/claude-hooks-shim.test.ts`; `:166-167` — mentions `dist/scripts/claude-hooks.js` and that test.
- `packages/web/src/`: not found: `claude-hooks` or `build:hooks`.
- `CLAUDE.md`: not found: `claude-hooks` or `build:hooks`.

## 4. Adapter role types

`packages/orch/src/types/adapter.ts:219-222`:
```ts
export interface ShimRole {
  installShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, opts?: ShimInstallOpts): void | Promise<void>;
  diagnoseShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger): CheckResult | Promise<CheckResult>;
}
```

`packages/orch/src/types/adapter.ts:247-249`:
```ts
export interface BridgeRole {
  readonly takes: readonly BridgeAction[];
}
```

`packages/orch/src/types/adapter.ts:290-297`:
```ts
export type HookReport = "start" | "prompt";

/** The harness reports presence from hooks it runs inside the session. */
export interface HookReportRole {
  readonly reports: readonly HookReport[];
}
```

## 5. Test titles covering hooks, hook shim, or prompt echo

- `packages/orch/test/claude-hooks.test.ts:9-19` — `describe("Claude hook command")`; tests: `"stores session settings under ORCH_DIR"` (`:10`), `"runs for every Claude session and lets the shim self-gate"` (`:14`).
- `packages/orch/test/claude-adapter.test.ts:167` — `"loads no MCP server unless the worker policy inherits MCP"` (launch hook settings).
- `packages/orch/test/claude-adapter.test.ts:211` — `"loads orch-owned settings in interactive and headless launches"`.
- `packages/orch/test/claude-adapter.test.ts:217` — `"pins headless print mode to the hook-driven presence path"`.
- `packages/orch/test/claude-adapter.test.ts:241` — `"reads the final assistant text from a Stop-hook transcript"`.
- `packages/orch/test/claude-adapter.test.ts:254` — `"shim and adapter extract identical text from one transcript (empty-string parts)"`.
- `packages/orch/test/claude-adapter.test.ts:277` — `"maps Claude hook events to presence reports"`.
- `packages/orch/test/claude-adapter.test.ts:306` — `"retries the start report until the spawn has registered the agent"`.
- `packages/orch/test/claude-adapter.test.ts:326` — `"exits silently and writes no presence without launch env (a non-orch session)"`.
- `packages/orch/test/claude-adapter.test.ts:343` — `"fails hard and writes no presence on a malformed launch env"`.
- `packages/orch/test/doctor-claude-hooks.test.ts:77-78` — `describe("doctor Claude hooks shim check")`; tests: `"accepts orch hooks pointing at the current shim"` (`:78`), `"turns the claude.ai connectors off by default, and drops the switch when workers inherit MCP"` (`:89`), `"reports a compaction point in the file as stale, and a rewrite drops it"` (`:107`), `"warns when orch hooks are missing with setup fix hint"` (`:139`), `"warns on the legacy ungated bun command form"` (`:150`), `"warns when hooks point at a stale shim"` (`:161`), `"warns when orch's settings file is missing and offers a rewrite"` (`:171`), `"fails on malformed settings and offers no rewrite that would lose the user's keys"` (`:182`), `"the user's own keys never make the hooks stale, and a rewrite keeps them"` (`:193`).
- `packages/orch/test/daemon-events.test.ts:203` — `"a harness that echoes its launch prompt binds the echo to the launch's run"`.
- `packages/orch/test/daemon-events.test.ts:274` — `"a prompt report acks the typed dispatch and binds the run to it"`.
- `packages/orch/test/daemon-events.test.ts:294` — `"the task is the text orchd typed, not the wrapper a harness echoes it in"`.
- `packages/orch/test/daemon-events.test.ts:314` — `"a prompt orch never typed opens a run that is no dispatch of orch's"`.
- `packages/orch/test/claude-hooks-shim.test.ts`: not found: test file (docs mention it at `docs/presence-durability-tasks.md:113`, `:167`).