# W6 fix: the TypeScript machine reads that wave W2 left

Read first: `packages/orch/src/machine.ts`, `packages/orch/scripts/check-machine.ts`, and the
"TypeScript contract" at the top of `codebase-review/fix/W2-p32.md`. That contract applies here.
Three more rules:
1. You own the callers too. When your new required parameter breaks a caller, fix that caller: it
   passes `services.machine.…`, `state.services.machine.…`, `machine.…` or its own parameter, and a
   caller that holds none takes the parameter from its own caller. Follow the chain up, in any file.
2. Never add a default value and never make the parameter optional.
3. Never run `git checkout`, `git restore`, `git stash` or `git reset`, and never undo an edit to get
   a clean check. If a part does not fit, keep what works and name what is left in your report.
Bun runs on Windows. Verify:
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch; bunx oxlint -c .oxlintrc.json <your files>; bunx tsc --noEmit -p .; bun scripts/check-machine.ts"`
Done means: `check-machine` counts 0 reads in each file of your task, and `tsc` prints no error in a
file you edited. Other agents edit other files at the same time: an error only in a file you did not
edit is not yours.
Report: one line. "done: <files>, <count> reads removed", or "left: <path:line> <why>" for each read that stays.

## R1 The clock in the store and the queue
Remove every read that `check-machine` counts in:
- `packages/orch/src/store/spawn-registration.ts` (`Date.now` 2)
- `packages/orch/src/store/store-identity.ts` (`Date.now` 1)
- `packages/orch/src/queue.ts` (`Date.now` 1)
- `packages/orch/src/backends/registration.ts` (`Date.now` 1: `unplacedRegistration` takes `now: () => number`; its two callers in `src/backends/headless/index.ts:167` and `src/backends/held/index.ts:191` pass the `now` their own caller gives them)
Each is a timestamp: the function takes `now: () => number` (type `Machine["now"]`) as a required parameter.
Do only this. If something does not fit, report it in one line and stop.

## R2 The environment in adapters, grants, notify and worktrees
Remove every read that `check-machine` counts in:
- `packages/orch/src/adapters/opencode-server.ts` (`process.env` 1)
- `packages/orch/src/grants/garm/binary.ts` (`process.env` 2)
- `packages/orch/src/notify/ding.ts` (`process.env` 1)
- `packages/orch/src/notify/sinks.ts` (`process.env` 1)
- `packages/orch/src/worktrees/worktrunk.ts` (`process.env` 1)
- `packages/orch/src/daemon/server/setup.ts` (L172 writes `process.env.PATH`: read that line and its
  function first; the PATH for the child processes is a value the function builds from
  `getenv("PATH")` and passes to what it starts, in place of a write to the process environment. If
  the code after it starts no child with an explicit env, report `left:` with the reason and change nothing there.)
Each function takes `getenv: Machine["getenv"]` or `environ: Machine["environ"]` as a required parameter.
Do only this. If something does not fit, report it in one line and stop.
