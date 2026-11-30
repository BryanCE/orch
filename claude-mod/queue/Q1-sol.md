Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.

## T1 The mod: a guard that refuses on failure, clean test types, and model changes
Part A, the registration type. Read the type file L1680-1700 (`CatchHandler`) and L14133-14158 (`Registration`).
- `extensions/claude/mod-api.ts`: export `type Hooks = { [Name in keyof Events]: Hook<Events[Name][0], Events[Name][1]> }`,
  `type Registration<F> = { readonly catch: (handler: F) => void }`, and
  `type On = <Name extends keyof Hooks>(event: Name, hook: Hooks[Name]) => Registration<Hooks[Name]>`.
  The `next` parameter of `Hook` gains `readonly called: boolean` (type file: search `next.called`).
- `extensions/claude/index.ts`: the `tool.call` registration gets
  `.catch(($, event, next) => next.called ? next(event) : { deny: "orch: the tool gate failed" })`.
- `test/claude-mod.test.ts`: the fixture keeps `const hooks: Partial<Hooks> = {}` (import `Hooks` from mod-api, delete the
  local type), its `on` stores the hook and returns a registration that stores the catch handler. This removes
  the TS2322 error at L19. Replace each `async () => undefined`, `async (event) => ...` and other `async` arrow with no
  `await` by a plain arrow that returns `Promise.resolve(...)` (lint rule `require-await`; 29 places in this file).
  New test: a `tool.call` whose hook throws before `next` gives `{ deny: "orch: the tool gate failed" }` from the catch handler.
Part B, model and effort while Claude runs. Today `orch model <agent>` is refused for Claude.
- `extensions/claude/vocabulary.ts`: move `CLAUDE_EFFORT_LEVELS` here from `src/adapters/claude.ts` (L147), exported; the
  adapter imports it from here. The mod may import `splitThinkingSuffix` from `src/policy/thinking.ts` only if
  `bun scripts/check-bridge.ts` (run it from `packages/orch`) stays clean; if it does not, report that and stop.
- `mod-api.ts`: add the streaming event `turn.step`. Its hook is an async generator (type file L18849-18872 and
  `TurnStepInput` L21579-21627): `async function* ($, event, next) { return yield* next(event); }` passes a step through,
  and `next({ ...event, model, effort })` rewrites it. Input `{ turnId: string; index: number; model: string;
  effort?: "low" | "medium" | "high" | "xhigh" | "max" | number; messageCount: number; agentId?: string }`. `next` returns an
  `AsyncGenerator<unknown, unknown>`. `Hooks` holds it as its own member, not through `Hook`.
- `index.ts`: the session keeps the pin `{ model: string; effort: string | undefined }`, absent at start. A delivery
  `{ action: "model", model }` gets no `ack` (it is no outbox row, like `abort`). The mod splits the thinking suffix
  off the model, stores the pin (`effort` is `CLAUDE_EFFORT_LEVELS[level]`), and sends the request `control-outcome`
  `{ id: <delivery id>, key, command: "model", requested: { model }, applied: { model: <bare model>, thinking: <level, key absent with no level> } }`.
  `deliverModel` (`src/control/dispatch.ts` L149-171) accepts the pin only when `applied.model` is the bare model and
  `applied.thinking` is the level. The `turn.step` hook passes a step with `agentId` set, and each step with no pin,
  through unchanged; with a pin it passes `{ ...event, model: pin.model }` plus `effort` when the pin has one.
- `src/adapters/claude.ts`: `takes` gains `"model"`. `modelControl` stays `null`.
Tests in `test/claude-mod.test.ts`: a model delivery `some-model:high` sends no `ack` and one `control-outcome` with
`applied: { model: "some-model", thinking: "high" }`; the next `turn.step` reaches `next` with that model and the effort for
`high`; a step with `agentId` is unchanged; with no pin the event is unchanged.
Run `test/claude-mod.test.ts`, `test/claude-mod-daemon.test.ts` and `test/claude-adapter.test.ts` once.
Verify: extensions/claude/index.ts extensions/claude/mod-api.ts extensions/claude/vocabulary.ts src/adapters/claude.ts test/claude-mod.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 The `watch` request: orchd pushes monitor lines
Today a lead (a Claude session that runs `orch spawn`) runs `orch monitor` as a process. orchd will push the
same lines down the mod's long-poll (`POST /next`). orchd does the filter and the render. The shared pure code is
`src/notify/monitor.ts`: `inWatcherScope(event: NotifyEvent, scope: ResolvedCallerScope, callerSpace: string | null): boolean`,
`onMonitor(on: readonly AgentState[]): (event: NotifyEvent) => boolean`,
`renderEventLine(event: NotifyEvent, coordinate: string | null, summaryChars: number): string`.
Read `src/commands/events.ts` L100-110 and L267-269 for how the client builds the scope
(`resolveCallerScopeOf("mine", self)`, `self.space`) and the coordinate (the event's space when it is a string with length, else null).
Do not edit a file under `extensions/` or `test/claude-*.test.ts`.
- `src/daemon/client/protocol.ts`: a new method `watch`, params `{ caller: CALLER, since: z.number().int().optional() }`,
  result `{ watching: z.literal(true) }`. Add it to `src/daemon/client/wire.ts` (the `parseRequest` switch), to
  `RpcLine` as `{ kind: "monitor"; seq: number; line: string }` encoded as `{"monitor":{"seq":<n>,"line":"<text>"}}`
  (`encodeLine` and the line parser), and to `test/helpers/rpc-handlers.ts`.
- `src/daemon/server/rpc.ts`: handle `watch` beside `subscribe-events` (L222). The connection becomes a watch:
  `shared.watches: Map<Socket, Watch>`, removed on close. For each event the bus emits, and first for each event the
  replay buffer holds after `since`, orchd resolves the watcher from the caller at that event (`callerSelf` in
  `src/daemon/server/handlers/self.ts` gives `id` and `space`; a caller that resolves to no agent matches nothing yet),
  keeps the event when `inWatcherScope` and `onMonitor(settings.monitor.on)` both pass, and writes the monitor line with
  the event's `seq` and `renderEventLine(event, coordinate, settings.monitor.summary_chars)`.
  A watch on an HTTP exchange that ends at a delivery (`state.exchange?.ends === "delivered"`) ends the response after
  the first monitor line it writes, the way `link.push` does. An exchange that holds a watch stays open after its
  answers, as one that holds a link does (see `answer`).
  The settings come through `RpcServerOptions` as a function `monitor: () => OrchSettings["monitor"]`, the way
  `subscriberQueueBytes` does; wire it in `src/daemon/server/orchd.ts` (L163) from `services.settings.current().monitor`.
- `watching(agentId)` (`makeRpcServer`, L504) is also true for an agent that holds a watch.
- Tests in `test/orchd-rpc-http.test.ts`: a `/next` body with `watch` for a registered caller ends with the answer line
  and one `monitor` line when an event in its scope is emitted; an event outside its scope or outside `monitor.on`
  writes nothing; `since` replays the first matching event at once.
Run `test/orchd-rpc-http.test.ts` and each other test file you touched once.
Verify: src/daemon/server/rpc.ts src/daemon/client/protocol.ts src/daemon/client/wire.ts src/daemon/server/orchd.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
