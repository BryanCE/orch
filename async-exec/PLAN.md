# async-exec: orchd never blocks its event loop

orchd answers every request on one event loop, so nothing in server code may block it: every
external process runs through one async runner, and every wait is a timer. A check refuses a
synchronous process call or a blocking sleep anywhere in server code.

## The cause (seen 2026-12-09)
`reviews` took 5386 ms and orchd logged `loop.stalled` (max 5398 ms). Meanwhile every other
request waited: the pi tool gate gave "orchd did not answer", `orch review approve` timed out at
its 10 s probe and said "this command did nothing" while orchd went on to merge, and agents'
commits were refused. Server code runs processes with `execFileSync`/`spawnSync` and sleeps
with `Atomics.wait`, which stop the whole daemon for as long as they run.

## Every place the cause lives
Synchronous processes in server code:
- `src/backends/tool-exec.ts:37` `realExecutor`, through `runTool`: every plexer call (herdr, tmux, orca)
- `src/worktrees/repository.ts:9`: every git call (callers: worktrees/git.ts, worktrees/agent.ts, worktrees/registry.ts, policy/space.ts)
- `src/grants/garm/index.ts:45`: every garm grant call
- `src/adapters/model-catalogue.ts:120`, `src/adapters/claude-version.ts:11`
- `src/hosts/keys.ts:36,63,69,88`, `src/hosts/identity.ts:25,30`
- `src/process-identity.ts:37`, `src/daemon/server/setup.ts:47`
Blocking sleeps (three copies of one `Atomics.wait` sleep):
- `src/retry.ts:22` `sleepBlocking`, used by `retryingSync` (tool-exec.ts:66, model-catalogue.ts:120, control/close-attempt.ts:17)
- `src/backends/shell-ready.ts:12`
- `src/backends/herdr/notify.ts:17`
Stays synchronous, with the reason:
- `src/grants/garm/terminal.ts:24`: the CLI's one human-terminal call; it must hold the terminal while the human types the PIN. It is client code, not orchd.

## The design
- One runner: `runProcess(file, args, options): Promise<ProcessOutput>` in a server module, on
  `node:child_process` `execFile`, with the timeout and the exit-status error detail
  `toolErrorDetail` builds today. Every server call site awaits it; the sync copies are deleted.
- One retry: `retrying` (async, `setTimeout` between attempts) replaces `retryingSync`;
  `sleepBlocking` and the two other `Atomics.wait` copies are deleted.
- `ToolExecutor` becomes async, so `runTool` and the plexer port methods that call it return
  promises; their callers await. This is the bulk of the change.
- The CLI's stale "this command did nothing" message after a probe timeout is wrong while a
  slow handler can still run the command: it becomes "orchd did not answer in time; the command
  may still run" (src/commands/daemon.ts message).

## The check
`scripts/check-layers.ts` refuses `execFileSync`, `execSync`, `spawnSync` and `Atomics.wait`
in every SERVER directory and in shared code; `src/grants/garm/terminal.ts` is the one named
exception, as it is today for `node:child_process`.

## Waves
1. `runProcess` and async `retrying`; repository.ts, garm/index.ts, hosts/*, process-identity,
   setup, model-catalogue, claude-version onto it.
2. `ToolExecutor` async; `runTool` and the plexer adapters (herdr, tmux, orca) await it;
   shell-ready and herdr notify sleeps become timers.
3. The check in check-layers.ts and its test; the CLI timeout message.

## Also queued: landing a worktrunk worktree leaves it behind
`orch review approve` on a worktrunk worktree runs `wkt -C <worktree> merge main --no-squash --no-remove --yes`
and then removes nothing, though its help says approve "removes the worktree". The worktree and
its branch stay (seen with orch/api-timeout, removed by hand with `wkt remove`). Fix in the
worktrunk landing in src/worktrees/: drop `--no-remove`, or remove through the provider after a
landing that succeeded, so both providers end the same way.

## Measured
orch.log, 2026-12-09: a `spawn` of 4 worktrunk worktrees held orchd for 90033 ms, a 1-worktree
spawn for 25486 ms, `agent-worktree` for 15345 ms. In those windows every agent's `tool-gate`
got no answer ("orch could not rule on this tool call: orchd did not answer"), and three agents
stopped to ask. The worktree provider's process calls (src/worktrees/repository.ts:9 and the
worktrunk provider) are in wave 1.
