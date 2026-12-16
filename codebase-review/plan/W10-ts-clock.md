Read first: packages/orch/src/machine.ts, packages/orch/src/types/services.ts L39-46. Goal: P3.2 in TypeScript, the clock: nothing under packages/orch/src calls Date.now() or new Date() with no argument; each reads the clock its root built. Run commands from packages/orch.

The contract, the same in every task:
1. A function with a `services` (Services or DaemonServices) in scope reads `services.machine.now()`; with a `state` (DaemonState), `state.services.machine.now()`.
2. Any other function takes `now: () => number` as a parameter, or from the object or constructor that already carries its dependencies, and its caller passes `services.machine.now` or its own `now`. `new Date()` with no argument becomes `new Date(now())`.
3. Any signature change this needs is approved. In a file of another task, edit only that one line. Do not ask.
Verify: bunx oxlint -c .oxlintrc.json <your files>, then bunx tsc --noEmit -p . and report only errors in your files, then bun test on the test files that import your files.

## D1 The clock in orchd's core
Apply the contract to every Date.now() and bare new Date() in packages/orch/src/daemon/server/*.ts (the files directly in that folder, not its subfolders), and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D2 The clock in orchd's handlers and doctor
Apply the contract to every Date.now() and bare new Date() in packages/orch/src/daemon/server/handlers and packages/orch/src/daemon/server/doctor, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D3 The clock in the store, queue, settings, format, commands and control
Apply the contract to every Date.now() and bare new Date() in packages/orch/src/store, packages/orch/src/queue.ts, packages/orch/src/settings, packages/orch/src/format.ts, packages/orch/src/commands, packages/orch/src/control, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D4 The clock in agents, adapters, backends and the daemon client
Apply the contract to every Date.now() and bare new Date() in packages/orch/src/agent, packages/orch/src/adapters, packages/orch/src/backends, packages/orch/src/daemon/client, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
