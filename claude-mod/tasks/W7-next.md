# W7: abort over the link, waiting state, and facts for the lead

Context. Read the top of `claude-mod/tasks/W4-mod.md`, then the four files in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`).
The source of truth for Claude's mods API is the type file
`/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`
and the notes in `claude-mod/findings/mods-next.md`. Use nothing about that API from memory.
All paths are inside `packages/orch/`. No `as` casts, no `any`. Functions stay under cyclomatic 12.

## T1 Abort and the waiting state, in the mod and the link
Part A, abort over the link. Today `orch abort` on a Claude agent sends Escape two times.
- `src/shared/bridge-message.ts`: `BridgeMessage` gains `| { readonly action: "abort" }`, and `isBridgeMessage` accepts it.
- `src/daemon/server/rpc.ts`, `attachRequest`: the link's `abort` becomes a function when the adapter's
  `takes` holds `"abort"`, else null. The function pushes `{ id: randomUUID(), message: { action: "abort" } }`
  through the same `push` the link has. An abort is no outbox row, so nothing acks it.
- `src/adapters/claude.ts`: `takes` becomes `["dispatch", "steer", "answer", "abort"]`.
- Every other reader of `BridgeMessage` that switches on `action` (search `src/` for `.action ===` and
  `case "model"`): an abort that reaches a bridge which does not take it is ignored with no ack.
- `extensions/claude/mod-api.ts`: add the event `turn.start` (`{ text: string; turnId: string; agentId?: string }`)
  and `Engine.turn.abort(input: { turnId: string }): Promise<void>`.
- `extensions/claude/index.ts`: the session keeps the id of the running turn of the main conversation: set
  from `turn.start` when `agentId` is absent, cleared in `turn.complete`. `takeDelivery` handles an abort
  before the ack: it calls `$.turn.abort({ turnId })` when a turn runs, ignores a rejection, sends no ack and
  returns. With no turn running it does nothing.
Part B, the waiting state. The old `Notification` hook reported `asking` when Claude waited on a person. The
mod has no such report now.
- Read the event `session.state` in the type file (`SessionState`, near L17973): `status` is
  `busy | waiting | idle`, and `waitingFor` is set while `status` is `waiting`.
- `mod-api.ts`: add the event `session.state` with that input.
- `index.ts`: a `session.state` hook passes the event on. When `status` becomes `waiting`, it sends
  `report-status` `{ state: "asking", blockedMessage: "Claude waits for: <waitingFor>" }`. When `status` leaves
  `waiting` for `busy`, it sends `{ state: "working", blockedMessage: null }`. A change from `waiting` to
  `idle` sends nothing: the turn's end reports it. Keep the last status in the session to see the change.
Tests: extend `test/claude-mod.test.ts` (it has the fake engine) with: an abort delivery while a turn runs
calls `turn.abort` with that turn's id and sends no `ack`; an abort with no turn running calls nothing; a
`session.state` of `waiting` with `waitingFor: "permission prompt"` sends `asking` with
`blockedMessage: "Claude waits for: permission prompt"`; then `busy` sends `working`; `waiting` then `idle` sends only the `asking`.
Extend `test/orchd-rpc-http.test.ts` or `test/bridge-link-server.test.ts`: a link attached for a `claude`
agent has an `abort` that writes `{"delivery":{"id":...,"message":{"action":"abort"}}}` to its socket.
Run the test files you touched once.
Verify: src/shared/bridge-message.ts src/daemon/server/rpc.ts extensions/claude/index.ts extensions/claude/mod-api.ts test/claude-mod.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Lookup: what `orch monitor` computes, to move it into orchd
Change no file outside `claude-mod/findings/`. Run no `orch` verb, no build, no test, no git command.
Goal of the reader: a lead's Claude session will get its monitor lines pushed by orchd, with no `orch monitor`
process. Write `claude-mod/findings/monitor.md`, each fact as `path:line` with the code:
1. `packages/orch/src/commands/events.ts`: each function from the subscription to the printed line, in call
   order (`cmdMonitor`, `streamEvents`, `startEventsTransport`, `eventAcceptor`, `onMonitor`, `passesStates`,
   `renderEvent`, `renderEventLine`, `mailLine`, `eventWriter`). For each: its signature, what it reads
   (settings keys, RPCs, env), and whether it does I/O or is pure.
2. How the caller's scope is found: which RPCs `eventAcceptor` or its callers send (`owned-agents`, `self`, others),
   their params and results, and how a renamed or newly spawned agent enters the scope while the stream runs.
3. Every import of `events.ts` and of the modules its pure functions need, marked with each `node:` import
   they reach and with their layer in `scripts/check-layers.ts` (client, server, shared).
4. Where orchd already knows a watcher (`shared.streams`, `watching(agentId)`), and every reader of `watching`.
5. How a `since` sequence resumes a stream (`ReplayBuffer`), and what a client does on `gap`.
6. The settings `monitor.on` and `monitor.summary_chars`: schema, defaults, registry help lines.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Check the mod against Claude's type file
Change no file but your report, `claude-mod/findings/mod-review.md`. Nobody can run this mod before it
ships, so the type file is the only proof.
Read `packages/orch/extensions/claude/index.ts`, `daemon.ts`, `tool-gate.ts` and `mod-api.ts`. For each
thing the mod uses, find its declaration in the type file and compare:
- Each event name passed to `on(...)`: it exists, the hook's argument order is `($, event, next)`, the fields
  the mod reads exist with those types, and what the hook returns is allowed (a `tool.call` hook that returns
  `{ deny }`, or `next` with a changed `command` and `timeout`; each other hook returns what `next` gave).
- Each `$` call: the name, the argument shape and the result shape (`$.env.get`, `$.fs.read`, `$.clock.sleep`,
  `$.http.fetch` with `method`, `body`, `headers`, `socketPath`, `timeoutMs`, `$.prompt.submit` with `asUser`
  and `wait`, `$.session.id`, `cwd`, `model`, `info().transcriptPath`, `waitUntil`).
- What the type file says about code that runs after a hook returned (the delivery loop the mod starts in
  `session.start` and does not await): may it call `$`, and what ends it.
- The globals the mod uses: `crypto.randomUUID`, `Date.now`, `JSON`, `Promise`, `Set`.
- A plain `.ts` bundle loaded as `hooks/register.js`: anything the type file says a module file must be or must not hold.
Write one line per item: `ok`, or `wrong: <what the mod does> / <what the type file says, with its line>`.
End with the list of wrong items only, most serious first.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Model and effort changes while Claude runs
Do this after T1 of this file is in the tree (the mod has `turn.start` and the abort delivery).
Today `orch model <agent>` is refused for Claude. The mod makes it work: it sets the model and effort of
each request of the main conversation.
- `extensions/claude/vocabulary.ts`: move `CLAUDE_EFFORT_LEVELS` here from `src/adapters/claude.ts`, exported,
  with its type; the adapter imports it from here. Check `src/policy/thinking.ts` (`splitThinkingSuffix`,
  `isThinkingLevel`): the mod may import it only if `bun scripts/check-bridge.ts` stays clean.
- `extensions/claude/mod-api.ts`: add the streaming event `turn.step`. Its hook is an async generator:
  `async function* ($, event, next) { return yield* next(event); }` passes a step through, and
  `next({ ...event, model, effort })` rewrites it (type file L18849 and `TurnStepInput` L21579: `model: string`,
  `effort?: 'low' | 'medium' | 'high' | 'xhigh' | 'max' | number`, `agentId?: string`). Type `next` as a
  function that returns an `AsyncGenerator<unknown, unknown>`.
- `extensions/claude/index.ts`: the session keeps the pinned model: `{ model: string; effort: string | undefined }`,
  absent at start. A delivery `{ action: "model", model }` is acked like the others, then the mod splits the
  thinking suffix off the model, stores the pin, and sends `control-outcome`
  `{ id: <delivery id>, key, command: "model", requested: { model }, applied: { model: <bare model>, thinking: <level or absent> } }`.
  The `turn.step` hook passes each step of a subagent (`agentId` set) and each step with no pin through
  unchanged; with a pin it passes `{ ...event, model: pin.model }` plus `effort` when the pin has one.
- `src/adapters/claude.ts`: `takes` gains `"model"`. Update the `thinking` comment: a running session takes
  a new effort through the mod.
- Read `deliverModel` in `src/control/dispatch.ts` to confirm what `applied` must hold for the pin to be accepted.
Tests in `test/claude-mod.test.ts`: a model delivery `provider-less-model:high` stores the pin, sends the ack
and the `control-outcome` with `applied: { model: "provider-less-model", thinking: "high" }`; the next
`turn.step` reaches `next` with that model and the mapped effort; a step with `agentId` is unchanged; with no pin the event is unchanged.
Run the test file once.
Verify: extensions/claude/index.ts extensions/claude/mod-api.ts extensions/claude/vocabulary.ts src/adapters/claude.ts test/claude-mod.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
