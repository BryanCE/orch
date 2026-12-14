# W4: waits wake on the change, not on a clock

orch is event driven. Code that waits for something orch's own code does is woken by the code that
does it. Today six places re-read a state on a timer instead. This file is the design that replaces
them. TypeScript is `packages/orch/src/`, Go is `packages/orch-go/internal/`. Every change lands on
both sides with the same names: camelCase in TypeScript, PascalCase in Go.

## The one mechanism: `Waiters`

orchd has two hand-written waiter mechanisms, `daemon/server/question-waiters` and
`daemon/server/wake`. The waits below would add four more. They all use one module instead.

TypeScript, `src/daemon/server/waiters.ts`:

```ts
/** Requests held open until something changes, by key. */
export interface Waiters {
  /** Resumes every waiter on `key`. */
  changed(key: string): void;
  /** Waits until `settled()` holds. `settled` is read at once, then after each change of any of
   *  `keys`. Resolves true when it holds, false when `waitMs` passes first. */
  settledWithin(keys: readonly string[], waitMs: number, settled: () => boolean): Promise<boolean>;
}

export function createWaiters(): Waiters;

/** What orchd's requests wait on. */
export const questionWaiters: Waiters; // key: agent id. Changed when a question of the agent is asked, answered or dropped.
export const statusWaiters: Waiters;   // key: agent id. Changed when the agent's status row is written or its bridge attaches or detaches.
export const agentWaiters: Waiters;    // key: agent id. Changed when the agent's row is created.
export const lockWaiters: Waiters;     // key: lock pattern. Changed when a command lock on the pattern is released.
```

Go, `internal/daemon/server/waiters.go`, the same module:

```go
// Waiters holds requests open until something changes, by key.
type Waiters struct { /* unexported */ }

func CreateWaiters() *Waiters

// Changed resumes every waiter on key.
func (w *Waiters) Changed(key string)

// SettledWithin waits until settled holds. settled is read at once, then after each change of any
// of keys. It returns true when settled holds and false when wait passes or ctx ends first.
func (w *Waiters) SettledWithin(ctx context.Context, keys []string, wait time.Duration, settled func() (bool, error)) (bool, error)
```

In Go the four instances are package variables of `internal/daemon/server`, as the TypeScript has
module constants: `QuestionWaiters`, `StatusWaiters`, `AgentWaiters`, `LockWaiters`. No function
takes a waiters parameter: a signature reads the same on both sides.

The only timer in the module is the deadline of a wait. `question-waiters` is deleted on both
sides; `wake` stays, since the work loop is a different thing: one loop woken by many writers.

A change between a read of `settled` and the wait that follows it is never lost. In TypeScript
nothing runs between the two. In Go another goroutine can, so `SettledWithin` registers the waiter,
reads `settled` once more, and only then blocks, and it removes the registration on every return.

The Go constructor is `CreateWaiters`, the TypeScript export's name.

## EV1: the module, questions and status

1. Write `waiters` on both sides as above, with tests: a change resumes every waiter on the key and
   none on another key; a wait over two keys resumes on either; the deadline resumes; a change
   between two `settledWithin` reads is not lost; no registration is left after a wait ends.
2. Delete `question-waiters` and its test and parity script. `questionsChanged(id)` becomes
   `questionWaiters.changed(id)` at every caller. `awaitAnswer` in `handlers/lifecycle` keeps its
   own result logic and waits with `questionWaiters.settledWithin([agentId], waitMs, settled)`, where
   `settled` reads the question, stores the result it reads, and returns true once the question is
   answered or dropped.
3. One function writes an agent's status in orchd. Today six places call the store's
   `recordAgentStatus` or `recordAgentState` straight: `status-report` (three), `held-ending`,
   `host-events`, `handlers/command-lock`. Add to `status-report` two functions with the store
   functions' own signatures and results, `writeAgentStatus` and `writeAgentState`, each of which
   calls the store function and then `statusWaiters.changed(<agent id>)`. Every one of the six
   calls goes through them. Nothing else in `daemon/server` calls the store functions.
4. `waitHere` in `handlers/wait` becomes
   `settledWithin(statusWaiters, [key], timeoutMs, () => reportedState(state, key) === status)`.
   Its `retrying` call and its read of `timeouts.reset_poll_ms` go.
5. Parity: a script `scripts/parity/daemon/server/waiters.ts` records, for a fresh `createWaiters()`,
   the boolean results of the test cases of step 1 that need no real time: a `waitMs` of 0, and a
   change made before the wait. The Go test runs it.

## EV2: a backend does not wait on orch's status

`AgentStatusRole.wait` in `types/backend` and its implementations in `backends/tmux` (`awaitStatus`,
a loop over the store with a sleep) and `backends/herdr` wait for a row only orchd writes. That is
not a plexer's job, and nothing calls the role. Delete the role from the port, from every backend
(`tmux`, `herdr`, `orca`, `held`, `headless`), from the doctor's listing of roles and from every
fake backend in tests, on both sides. Delete `PLEXER_TIMEOUTS.statusPollMs` when nothing else reads
it. If something does call the role, stop and report the caller: it should call `waitHere`.

## EV3: `orch lock` waits in one request

Today the CLI asks `command-lock` again every `timeouts.lock_poll_ms`.

- Protocol: `command-lock` params gain `hold: boolean`, "true: the reply comes when the command may
  run or the wait limit has passed". A reply to a held request is `run` or `gave-up`, never `wait`.
- orchd: `lockCommand` is async. With `hold` true and a live holder, it waits with
  `lockWaiters.settledWithin([blocking.pattern], limitMs - waitedMs, ...)`, ruling again at each change, until `run` or
  `gave-up`. `unlockCommand` and every other release of a command lock call
  `lockWaiters.changed(pattern)` for each pattern released: the store's release function returns
  the patterns it released.
- A holder that died without unlocking sends no event. `startLivenessTick` in `status-report`
  already samples process liveness every `daemon.liveness_poll_ms`. That pass also reads the
  command lock rows, releases those whose holder's process is dead by the same `processLiveness`
  test `lockCommand` uses, and calls `lockWaiters.changed` for each pattern released.
- CLI: `awaitLock` sends one request with `hold: false`. On `wait` it prints the line it prints
  today, then sends one request with `hold: true` and a request timeout of the wait limit plus the
  normal request timeout. No sleep. `timeouts.lock_poll_ms` is deleted from the settings schema,
  the defaults, the help line and the type.

## EV4: `agent-wait` is the one held wait on an agent

Spawn, setup's smoke test and a session's first report each re-ask orchd on a timer. They, and
`orch wait`, all hold one request until something about one agent is true. That is one RPC.

- Protocol, in `src/protocol/shapes/`: a shared schema `WAIT_UNTIL`, a union discriminated on `kind`:
  - `{ kind: "state", status }`: the agent reports `status`. This is today's wait.
  - `{ kind: "up", startup }`: the agent came up. `startup` is the harness's startup trait, `bridge`
    or `start`, which the spawn reply already carries.
  - `{ kind: "result" }`: a result of the agent is stored.
  - `{ kind: "registered" }`: the agent's row exists.
  `agent-wait` and the host link's drive action `wait` each take `until: WAIT_UNTIL` in place of
  `status`. The result stays `{ reached, state }`.
- `startupSignal` moves from `commands/spawn/report` to `shared/startup` and takes the startup trait.
- orchd, `handlers/wait`: `waitHere(state, key, until, timeoutMs)` is
  `settledWithin(<waiters>, [key], timeoutMs, () => <until holds now>)`. `registered` waits on
  `agentWaiters`, the rest on `statusWaiters`. What holds now: `state` reads the reported state;
  `up` applies the startup signal to the row `status` builds for the agent; `result` reads the stored
  result the way `agent-read` does; `registered` reads the agent's view.
- `registered` is answered by this orchd without finding the agent's host, since the agent may not
  exist yet. Its caller check is the one `report-status` runs for that key.
- Wakes. `acceptResultReport` calls `statusWaiters.changed(key)` after it stores the result.
  `attachLink` and `detachLink` live in `control/agent-links`, which does not import `daemon/server`:
  each caller of them in `daemon/server` calls `statusWaiters.changed(key)` right after. Each place
  in `daemon/server` that registers an agent calls `agentWaiters.changed(id)` once the row is
  written: `spawn/placement`, `handlers/adopt`, `handlers/lifecycle`.

## EV5: the three callers wait with `agent-wait`

- `orch wait`, `commands/lifecycle/index`: passes `until: { kind: "state", status }`.
- `orch spawn`, `commands/spawn/report`: `awaitAgentsUp` sends one `agent-wait` per agent that has a
  startup signal, all at once, each with `until: { kind: "up", startup }` and the attach limit as its
  timeout, and prints each agent as its request answers. Its loop, its sleep and
  `timeouts.spawn_attach_poll_ms` in this function go.
- Setup, `setup/smoke`: `runSetupSmoke` sends one `agent-wait` with `until: { kind: "result" }` and
  the time it has left, then reads the result once. Its `sleep` step and its loop go.
- A session's first report, `daemon/client/socket`: `reportUntilAccepted` sends one `agent-wait` with
  `until: { kind: "registered" }` and its wait limit, then sends the report once. A request orchd
  answered with an error returns false at once. Only an orchd that could not be reached is tried
  again after the poll interval: that timer stays, as a retry of a refused connection.
- A request that holds has a request timeout of its wait plus the normal request timeout.

## EV6: Go after the protocol is regenerated

EV3, EV4 and EV5 change request shapes, so their Go halves wait for `bun run protocol`. Until then the
Go keeps today's behavior. After it, each Go twin changes the same way: `handlers/wait.go`,
`handlers/drive.go`, `handlers/command-lock.go`, `store/command-lock-rows.go`, the liveness pass,
`commands/lock.go`, `commands/lifecycle`, `commands/spawn/index/report.go`, `setup/smoke/smoke.go`,
`daemon/client/socket.go`, and the three wakes of EV4.

## EV7: orchd restarts when its reply has left

`restartOrchd` in `held-ending` restarted orchd a fixed 10 ms after it was called, assuming the
reload or update reply had left by then. The work belongs to the one request whose reply it waits
for: other requests are answered at the same time, and their replies must not start it.

- A handler may ask of the request it answers: `afterReply(work)`, which runs `work` once that
  request's reply has been written to its socket. In TypeScript the dispatcher passes each handler
  a `RequestHooks` as its second parameter. In Go the dispatcher puts the request's record in the
  handler's `ctx`, and `server.AfterReply(ctx, work)` appends to it.
- The reply writer reports when the bytes have left: `socket.write`'s callback in TypeScript, and in
  Go a `written` function on the queued item, called by the goroutine that drains the queue.
- `restartOrchd` holds no timer and runs at once. The reload handler and the update handler's
  restart callback call it through `afterReply`.

## Timers that stay, each with its reason in `timers-allowed.json`

The lead writes these. A fixed pause after a key sent to a terminal program, which reports nothing
when it has read the key. A wait for a process orch did not start to exit. A retry while another
process holds the settings write lock. The idle shutdown of a shared server. The sleep primitives
themselves. The spinner's frame.

## EV9: `daemon.report_text_chars` in Go, after the protocol is regenerated

TypeScript reads the cap on a report's text and a question from the setting `daemon.report_text_chars`.
Go still holds the literal. After `bun run protocol`:
- `internal/extensions/claude/hooks.go:23` `maxText` and `internal/extensions/codex/index.go:10`
  `notifyMaxText` go. Each use reads `settings.Daemon.ReportTextChars` from the presence session the
  file already loads.
- `internal/adapters/claude-plugin.go:99` writes the plugin option `report_text_chars` beside
  `event_chars`, and the Go mod reads it as the TypeScript `extensions/claude/daemon.ts` does.
- `internal/types/settings.go` and `internal/settings/help.go` gain the field and its help line.
- The Go function that builds a permission question takes the number, as `askOfPermission(event, maxChars)` does.

## EV10: the `result` wait in Go, after the protocol is regenerated

A result is stored when its run is written. TypeScript's `acceptResultReport` writes the run and then
calls `statusWaiters.changed(key)`, and the `result` kind of `agent-wait` reads
`presenceEntry(dir, key).result`. Go's `AcceptResultReport` in
`internal/daemon/server/status-report.go` has no wake: add `StatusWaiters.Changed(key)` after
`db.UpsertRun`, and make the `result` kind in `handlers/wait.go` read the presence entry's result.
