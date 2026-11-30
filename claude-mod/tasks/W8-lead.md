# W8: orchd pushes monitor lines to a lead's Claude session

Context. Today a lead (a Claude session that runs `orch spawn`) arms `orch monitor` through its Monitor tool,
which stops after 30 minutes and must be armed again. The Claude mod (see the top of
`claude-mod/tasks/W4-mod.md` and the files in `packages/orch/extensions/claude/`) already holds a long-poll
to orchd: an HTTP `POST /next` whose response ends at the first pushed line
(`packages/orch/src/daemon/server/http-envelope.ts`, and `answer` and `attachRequest` in
`packages/orch/src/daemon/server/rpc.ts`). This wave lets orchd push the same lines `orch monitor` prints
down that long-poll, so the mod can hand them to Claude. orchd does the filter and the render: the mod only
moves text. Facts about the current monitor code are in `claude-mod/findings/monitor.md`.
All paths are inside `packages/orch/`. No `as` casts, no `any`. Functions stay under cyclomatic 12.

## T1 One shared module for what a monitor line is
`src/commands/events.ts` (client layer) holds pure code that orchd now needs too: which events a watcher
sees by default and how one event becomes a line. Two copies would be a bug.
Create `src/notify/monitor.ts` (shared layer: no I/O, no import from `src/commands/`, `src/cli/` or
`src/daemon/`). Move into it, with their comments and their private helpers: `onMonitor`, `renderEventLine`,
`mailLine`, and the default-scope rule of `eventAcceptor` as its own exported function
`inWatcherScope(event, scope, callerSpace)`: the branch `eventAcceptor` takes when the caller named no
target and no `--all`. `eventAcceptor` stays in `events.ts` and calls it. Change no behavior.
Fix every importer in `src` and `test`. Add no re-export.
Run `test/commands-events.test.ts`, `test/events-scope-notice.test.ts`,
`test/events-open-with-pending-questions.test.ts` and `test/commands-logging.test.ts` once after the edits.
In your report message, give the final signature of each moved function.
Verify: src/notify/monitor.ts src/commands/events.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 The `watch` request
Build on T1's `src/notify/monitor.ts` (`onMonitor`, `renderEventLine`, `inWatcherScope`); read its report for the signatures.
- `src/daemon/client/protocol.ts`: a new method `watch`, params `{ caller: CALLER, since: z.number().int().optional() }`,
  result `{ watching: z.literal(true) }`. Add it to `src/daemon/client/wire.ts` (`parseRequest` switch), to
  `RpcLine` as `{ kind: "monitor"; seq: number; line: string }` encoded as `{"monitor":{"seq":<n>,"line":"<text>"}}`
  (`encodeLine` and the line parser), and to `test/helpers/rpc-handlers.ts`.
- `src/daemon/server/rpc.ts`: handle `watch` beside `subscribe-events`. The connection becomes a watch:
  `shared.watches: Map<Socket, Watch>`, removed on close. For each event the bus emits, and first for each
  event the replay buffer holds after `since`, orchd resolves the watcher from the caller
  (`selfIdentityOf(orchDir, caller)`, read at each event, so a session that registers later starts to match),
  keeps the event when `inWatcherScope` and `onMonitor(settings.monitor.on)` both pass, and writes the monitor
  line with the event's `seq` and `renderEventLine(event, <coordinate as events.ts builds it>, settings.monitor.summary_chars)`.
  A watch on an HTTP exchange that ends at a delivery (`state.exchange?.ends === "delivered"`) ends the
  response after the first monitor line it writes, the way `link.push` does. An exchange that holds a watch
  stays open after its answers, as one that holds a link does (see `answer`).
  The settings come through `RpcServerOptions` as a function, the way `subscriberQueueBytes` does; wire it in
  `src/daemon/server/orchd.ts` from the install settings.
- `watching(agentId)` (`makeRpcServer`) is also true for an agent that holds a watch.
- Tests in `test/orchd-rpc-http.test.ts`: a `/next` body with `watch` for a registered caller ends with the
  answer line and one `monitor` line when an event in its scope is emitted; an event outside its scope or
  outside `monitor.on` writes nothing; `since` replays the first matching event at once.
Run the test files you touched once.
Verify: src/daemon/server/rpc.ts src/daemon/client/protocol.ts src/daemon/client/wire.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 The mod hands monitor lines to Claude
Build on T2: the request `watch` and the pushed line `{"monitor":{"seq":<n>,"line":"<text>"}}`.
The source of truth for Claude's mods API is the type file
`/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`. Use nothing about that API from memory.
- `extensions/claude/mod-api.ts`: add `Engine.process.hookEnv(): Promise<Record<string, string>>` (type file: search `hookEnv`).
- `extensions/claude/daemon.ts`: `nextDeliveries` becomes `nextPushes($, options, requests)`: it posts the
  given request lines to `/next` and resolves `{ deliveries: BridgeDelivery[]; monitor: { seq: number; line: string }[] }`.
  It rejects when the body holds neither.
- `extensions/claude/index.ts`: every session with the plugin watches, an orch agent or not. The caller
  credential is `{ launch: <ORCH_AGENT_ID or null>, session: { harnessId: "claude", sessionId: <$.session.id()>, pid: <CLAUDE_PID from hookEnv> }, pid: <the same pid> }`
  (the shape of `CALLER` in `src/daemon/client/protocol.ts`). One loop per session posts `watch { caller, since }`,
  plus `attach { key }` when the session is an orch agent, in one `/next` body. For each monitor line it keeps
  `seq` as the next `since` and calls `$.prompt.submit({ text: line, wait: false })`, so the line enters a running
  turn or starts one. Deliveries go on as now. A session that is not an orch agent still makes no report and
  no tool gate call.
- Tests in `test/claude-mod.test.ts` and `test/claude-mod-daemon.test.ts`: a session with no `ORCH_AGENT_ID`
  posts only `watch` with `launch: null`; a monitor line reaches `prompt.submit` with `wait: false` and no
  `asUser`; the next post carries `since` equal to that line's `seq`; an agent session posts `attach` and
  `watch` in one body; the earlier cases still pass (case 1 changes: such a session now makes the `/next` post and nothing else).
Run the test files you touched once.
Verify: extensions/claude/index.ts extensions/claude/daemon.ts extensions/claude/mod-api.ts test/claude-mod.test.ts test/claude-mod-daemon.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
