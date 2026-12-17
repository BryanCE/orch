# W8 fix: TypeScript providers take the environment from their caller

Pattern, already done once in the repository. Read it first:
`git diff -- packages/orch/src/worktrees packages/orch/src/daemon/server/handlers/review.ts packages/orch/src/daemon/server/handlers/clean.ts packages/orch/src/daemon/server/handlers/table.ts packages/orch/src/daemon/server/doctor/settings-file.ts packages/orch/src/daemon/server/doctor/runner.ts packages/orch/test/worktree-providers.test.ts`
What that change did, step by step:
1. The function that read `process.env` takes `getenv: Machine["getenv"]` (type from `src/machine.ts`) as a required parameter and reads `getenv("NAME")`.
2. Each function that calls it takes the same parameter, last, and passes it. Repeat for the callers of
   that function, in any file, until the caller holds a `Services`, `DaemonServices` or `DoctorContext`
   (`services.machine.getenv`) or a `DaemonState` (`state.services.machine.getenv`). A root
   (`bin/*.ts`, `src/commands/index.ts`, `src/daemon/server/orchd.ts`) holds a `Machine` from `machineFromProcess()`.
3. A module-level table or object that calls the function (a `const X = [...]` or `const x = {...}`
   at the top level of a file) becomes a function that takes `getenv` and returns the table or object;
   each user calls that function with the `getenv` it holds.
4. A test passes `() => undefined`, or a lookup in a literal object when the test needs a value.
5. No default value, no optional parameter, no `process.env`, no `machineFromProcess()` below a root.
There is no "not yours" list: every file that the chain reaches is yours for these edits.
Never run `git checkout`, `git restore`, `git stash` or `git reset`. Never undo an edit to get a clean check.
Bun runs on Windows. After each round of edits run:
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch; bunx tsc --noEmit -p . 2>&1 | Select-String -Pattern '<a word of your function names>'; bun scripts/check-machine.ts 2>&1 | Select-String -Pattern '<your file name>'"`
Each `Expected N arguments` error that names a function you changed is the next caller to fix. Repeat until none is left.
Other agents work at the same time, so `tsc` prints other errors: those are not yours.
Report: one line. "done: <files>, <count> reads removed", or "left: <path:line> <the exact reason>" for each read that stays.

## N1 Notify: the sinks and the ding
- `packages/orch/src/notify/sinks.ts` L24 `commandOnPath(command)` reads `process.env.PATH`: it takes `getenv`.
  Its users: the module-level `DESKTOP_TIERS` (L80-88) becomes `function desktopTiers(getenv): readonly DesktopTier[]`;
  `desktopTier`, `deliverDesktop`, `commandAvailable` and `createBuiltinNotifiers` take `getenv` and pass it.
- `packages/orch/src/notify/ding.ts` L73 `soundFile()` reads `process.env.ORCH_DING_SOUND`: it takes `getenv`.
  `soundAvailable` and `playDing` take `getenv` and pass it to `soundFile` and to `binaryOnPath(bin, getenv)`.
  `packages/orch/bin/orch-ding.ts` is a root: it passes the `getenv` of its `machineFromProcess()`.
- Fix the `tsc` errors in `src/notify/router.ts`, `src/notify/remediation.ts`, `src/daemon/server/notifier-probe.ts`,
  `src/daemon/server/doctor/notify.ts` and `test/notify*.test.ts` by the same pattern.
Do only this. If something does not fit, report it in one line and stop.

## N2 Garm: the binary and its environment
- `packages/orch/src/grants/garm/binary.ts` L30 `garmBinary()` reads `process.env.ORCH_GARM_BINARY`: it takes `getenv`.
- L42 `garmEnv(orchDir)` spreads `process.env`: it becomes `garmEnv(orchDir: OrchDir, environ: Machine["environ"])` and spreads `environ()`.
- Their callers are `src/grants/garm/index.ts` L47, L48, L120 and `src/grants/garm/terminal.ts` L30, L31:
  each enclosing function takes `getenv` and `environ` and passes them, and so on up the chain by the pattern.
Do only this. If something does not fit, report it in one line and stop.

## TC1 Bring `tsc` back to zero errors
Earlier waves gave many functions a required `getenv`, `environ` or `now` parameter. Some callers do not
pass it yet, and tests fail at run time for the same reason (one example: `daemonEntrypoint` in
`src/daemon/client/process.ts` L64 now needs `getenv`).
You own every file under `packages/orch` for this task. Loop:
1. Run `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch; bunx tsc --noEmit -p ."`.
2. Fix each error by the pattern at the top of this file (steps 1 to 5): the caller passes the value it
   holds, or takes the parameter, last and required, from its own caller, up to a holder or a root.
   For an `environ` parameter the value is `services.machine.environ` (a function), and for `now` it is `services.machine.now`.
   An error `Argument of type 'string[]' is not assignable to parameter of type '() => Readonly<Record<...>>'`
   means the parameter order changed: read the callee's new signature and pass each argument in its new place.
3. Repeat until `tsc` prints no error.
Leave these two errors, they belong to a later task: `src/hosts/identity.ts` L61 and L73 (`isWsl()`).
Start with the daemon client chain: `src/daemon/client/process.ts`, `reach.ts`, `runtime-files.ts`,
`src/commands/daemon.ts`, `src/daemon/server/ownership.ts`, `boot.ts`, `doctor/daemon.ts`,
`handlers/host-add.ts`, `setup.ts`, then `test/daemon-lifecycle.test.ts` and `test/daemon-registration.test.ts`.
Other agents edit `src/notify/**`, `src/grants/garm/**`, `src/store/**` and `src/queue.ts` now: leave the errors in those files to them.
Then run `bun test test/commands-spawn.test.ts test/daemon-events.test.ts test/events-open-with-pending-questions.test.ts` and report the result.
Report: one line. "done: tsc prints <n> errors (list each that stays as path:line), tests <pass>/<fail>".
