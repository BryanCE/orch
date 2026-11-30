# `orch monitor` path and orchd move facts

## Call chain and function behavior

Runtime sequence is `cmdMonitor → streamEvents → startEventsTransport`; for each live/replayed event, the callback runs `eventAcceptor` then `eventWriter → renderEvent → renderEventLine → mailLine` (mail) or `notificationText` (non-mail). `onMonitor` and `passesStates` are composed into the writer predicate.

- `packages/orch/src/commands/events.ts:113` — `cmdMonitor(services: Services, args: string[])`. Reads `services.settings.current().monitor.on`; parses args. No direct RPC or I/O; builds predicates and delegates. The settings read is local config.
- `packages/orch/src/commands/events.ts:119` — `streamEvents(services, verb, options, shows)`. Ensures daemon; RPCs `self`, `fleet` (`skipBackends: true`), and, once per `--agent`, `resolve-target` (via `resolveEntity`). Reads the caller credential; reads `monitor.summary_chars`; installs SIGINT/SIGTERM handlers and writes notices/events to stdout. I/O.
- `packages/orch/src/commands/events.ts:369` — `startEventsTransport(context, services: Pick<Services, "orchDir" | "logger">): EventsTransport`. RPC `questions` with caller credential; opens `subscribe-events` with `{ since, stream: process.pid, caller }`; consumes notifications, checks and emits them; handles replay gaps; reports gap to logger/stdout. I/O.
- `packages/orch/src/commands/events.ts:62` — `eventAcceptor(options, items, scope, callerSpace): (event) => boolean`. Reads only event fields and captured scope/target inputs. Pure. Own-address messages pass; otherwise applies target/space filtering and lease/spawner ownership.
- `packages/orch/src/commands/events.ts:94` — `onMonitor(on: readonly AgentState[]): (event) => boolean`. Reads event type/state and configured states. Pure; messages always pass, waiting transitions pass when waiting is configured, otherwise `eventState` is compared against the configured states.
- `packages/orch/src/commands/events.ts:87` — `passesStates(options: Pick<EventsOptions, "only" | "hide">): (event) => boolean`. Reads only event `newState` and captured sets. Pure.
- `packages/orch/src/commands/events.ts:285` — `renderEvent(event, json, streamSeq, summaryChars, space = event.space ?? null): string`. Reads event and formatting arguments; JSON-stringifies or calls text renderer. Pure.
- `packages/orch/src/commands/events.ts:300` — `renderEventLine(event, coordinate, summaryChars): string`. Reads event; calls `mailLine` for messages or `notificationText` plus `eventStateChange` otherwise. Pure.
- `packages/orch/src/commands/events.ts:315` — `mailLine(mail, summaryChars): string`. Reads mail id/sender/text; uses `mailCode`, `oneLine`, and `truncate`. Pure.
- `packages/orch/src/commands/events.ts:335` — `eventWriter(options, shows, summaryChars): (event, streamSeq) => boolean`. Applies the predicate, renders, and writes stdout. I/O; returns whether a line was emitted.

## Scope, RPC facts, and live additions

- `packages/orch/src/commands/events.ts:121` and `packages/orch/src/commands/self.ts:13-15` — `whoAmI` sends RPC `self` with `{ caller: callerCredential() }`; `CallerSelf` is `ResultOf<"self">`. `self.id`, `kind`, and `space` establish the caller's address, authority, and space.
- `packages/orch/src/commands/events.ts:123` and `packages/orch/src/commands/fleet.ts:7-9` — `readFleet(services, true)` sends `fleet` with `{ skipBackends: true }`; result is `ResultOf<"fleet">` (`FleetSnapshot`, including views and presence). Used for the initial target key set and owned-agent banner count. No `owned-agents` RPC is sent.
- `packages/orch/src/commands/events.ts:272` and `packages/orch/src/commands/resolve.ts:58-66` — each explicit target sends `resolve-target` with `{ caller, target, all: false }`; result is `ResolvedTarget`. Its presence key enters `items`, or the command refuses a target without a presence.
- `packages/orch/src/commands/events.ts:385-386` — transport additionally sends `questions` with `{ caller }` and subscribes using `{ since, stream: process.pid, caller }`.
- `packages/orch/src/commands/events.ts:62-81` — without explicit targets, `items` is not used to require membership: acceptance uses event id plus `withinSpaceCeiling`, then `agentInScope` (space-wide override, current lease owner, or immutable `spawnedBy`). Thus future spawn/dispatch events enter the live scope without another fleet RPC. A renamed agent keeps its id/key; incoming events carry the current event name/agent fields and render them. Explicit `--agent` scope is the initial resolved key set and does not automatically add other keys.

## Imports, layers, and node builtins

Layer names follow `packages/orch/scripts/check-layers.ts:5-17, 28-69`: `commands/` is client; server directories/files are server; everything else is shared. `events.ts` itself is client (`:44-51` in the layer checker). Its production importer is `packages/orch/src/commands/index.ts:20` (client). Direct module dependencies of `events.ts` are listed in `packages/orch/src/commands/events.ts:1-31`: `shared/space.ts`, `policy/scope.ts`, `shared/agent-id.ts`, `daemon/client/rpc.ts`, `identity/credential.ts`, `daemon/client/reach.ts`, `notify/event.ts`, `notify/format.ts`, `commands/target.ts`, `commands/daemon.ts`, `commands/registry.ts`, `cli/usage.ts`, `cli/spec.ts`, `commands/status/options.ts`, `commands/self.ts`, `commands/fleet.ts`, `commands/resolve.ts`, and shared type modules. Runtime ones are client: `daemon/client/rpc.ts`; shared: `space.ts`, `scope.ts`, `agent-id.ts`, `notify/event.ts`, `notify/format.ts`, `text.ts`, `util.ts`, `agent-state.ts`; `commands/*`, `cli/*`, `daemon/client/reach.ts`, `identity/credential.ts` are client. Type-only imports do not load runtime code.

Pure formatter/filter dependency closure and node builtins reached:

- `eventAcceptor`: `shared/agent-id.ts:1` reaches `node:crypto`; `policy/scope.ts` and `shared/space.ts` add no node imports. All are shared.
- `onMonitor` / `passesStates`: `notify/event.ts` and `agent-state.ts` are shared and add no node imports; `notify/event.ts` imports `zod` (not `node:`).
- `renderEvent` / `renderEventLine` / `mailLine`: shared `notify/format.ts` imports shared `util.ts` and `text.ts` (`notify/format.ts:1-5`). `util.ts:1-4` reaches `node:fs`, `node:crypto`, `node:path`, `node:url`; `text.ts` has no node imports. `eventStateChange` and `mailCode` are local pure helpers. Thus the pure formatter/filter closure reaches only those five node builtins (`node:crypto` also via agent-id).
- Moving the entire stream module is not just moving pure formatting: its transport/imports also need the client RPC socket code (`daemon/client/rpc.ts:2-3` imports `node:net`, `node:fs`), while `commands/daemon.ts:2` imports `node:path`. Keep the pure helpers separate from client transport dependencies if orchd needs to reuse them.

Direct production imports of `src/commands/events.ts`: `packages/orch/src/commands/index.ts:20`. Test imports: `packages/orch/test/commands-events.test.ts:7`, `test/commands-logging.test.ts:10`, `test/events-scope-notice.test.ts:2-3`, `test/events-open-with-pending-questions.test.ts:5,10`.

## Daemon watcher, replay, and gap

- `packages/orch/src/daemon/server/rpc.ts:53` — `ServerShared.streams: Map<Socket, CliStream>`; stream entries carry PID and watcher identity. `packages/orch/src/daemon/server/rpc.ts:~230` registers `{ pid: stream, watcher: caller ? selfIdentityOf(...).id : null }` when a `subscribe-events` request names a stream; connection teardown removes it (`rpc.ts:~450`).
- `packages/orch/src/daemon/server/rpc.ts:475-502` — server `watching(agentId)` checks whether any stream's watcher matches that agent id. `packages/orch/src/types/daemon.ts:107` declares the method.
- Only reader: `packages/orch/src/daemon/server/handlers/write.ts:111` calls `watching(canonicalTarget)`; its result affects mail delivery routing (`write.ts:112+`).
- `packages/orch/src/daemon/server/replay.ts:30-50` — `ReplayBuffer.since(seq)` returns retained rows after the cursor and flags a gap only when `seq < oldestSeq - 1`; the immediately preceding sequence is contiguous. `packages/orch/src/daemon/server/rpc.ts:227-231` sends `gap(oldestSeq)` before replay events when needed.
- `packages/orch/src/daemon/client/rpc.ts:170-220` — `subscribeEvents` initializes `last = opts.since ?? 0`; on `gap`, calls `onGap(oldestSeq)` and continues. On each event with a sequence it sets `last` to that sequence before invoking the callback. After disconnect it reconnects and sends `since: last` (initial connection uses `opts.since`). The monitor callback logs `events.replay-gap` and writes `formatEventGap(oldestSeq)` (`commands/events.ts:395-399`); it resumes at the oldest retained event, without recovering pruned events.

## Monitor settings

- `packages/orch/src/settings/schema.ts:49` — `MONITOR_DEFAULT_ON`: `asking`, `waiting`, `blocked`, `done`, `error`, `aborted`, `exited`.
- `packages/orch/src/settings/schema.ts:100` — `SETTINGS_DEFAULTS.monitor`: `on: MONITOR_DEFAULT_ON`, `summary_chars: 400`.
- `packages/orch/src/settings/schema.ts:272-276` — `monitor` schema: optional `on: NotifyOnSchema` (array of valid notify states), optional positive integer `summary_chars`.
- `packages/orch/src/settings/read.ts:200-201` — absent values resolve to these defaults.
- `packages/orch/src/settings/registry.ts:234-235` — help text: `monitor.on` describes states shown and always-included messages; `monitor.summary_chars` describes truncation for monitor/events lines and full retrieval via `orch message read`.
