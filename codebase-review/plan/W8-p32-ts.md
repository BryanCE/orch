Read first: packages/orch/src/machine.ts, packages/orch/src/services.ts, packages/orch/src/types/services.ts L39-46. Goal: P3.2 in TypeScript: nothing under packages/orch/src reads process.env, the host name or the clock except through the Machine its root builds. Run commands from packages/orch.

The contract, the same in every task. Other tasks change other files at the same time and build against exactly this shape:
1. `Services` (src/types/services.ts) gains `readonly machine: Machine` (import type from src/machine.ts). `createServices(options: ServicesOptions)` takes the required option `machine: Machine` and puts it on the Services it returns.
2. The roots call `machineFromProcess()` once: src/commands/index.ts at its createServices call, and src/daemon/server/orchd.ts at its createServices call. Nothing else calls it, except a test.
3. A function that read `process.env.X` or `process.env[...]` takes `getenv: (name: string) => string | undefined` (or `environ: () => Readonly<Record<string, string | undefined>>` for the whole environment) as a parameter, or reads `services.machine.getenv` from the Services it already has. Its caller passes `services.machine.getenv` or its own parameter. `os.hostname()` becomes `machine.hostname()` the same way.
4. In a file of another task, edit only the signature or call line you must. Do not ask: any signature change this contract needs is approved.
Verify: bunx oxlint -c .oxlintrc.json <your files>, then bunx tsc --noEmit -p . and report only errors in your files. Then bun test on the test files that import your files.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## TS1 Services carries the machine
Edit packages/orch/src/types/services.ts and packages/orch/src/services.ts by contract 1. In createServices, `envOrchDir()` becomes `envOrchDir(options.machine.getenv)`.
Edit packages/orch/src/orch-dir.ts: `envOrchDir(getenv: (name: string) => string | undefined)` reads `getenv(ORCH_HOME.env)`; change each caller.
Edit packages/orch/src/commands/index.ts and packages/orch/src/daemon/server/orchd.ts by contract 2.
Every test caller of createServices (grep -rn "createServices(" test) passes `machine: machineFromProcess()`; test/helpers/services.ts takes an optional `machine` and passes it, defaulting to machineFromProcess().
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## TS2 The daemon's environment
Apply contract 3 to every process.env read in packages/orch/src/daemon/client/runtime-files.ts, packages/orch/src/daemon/client/registration.ts, packages/orch/src/daemon/client/process.ts, packages/orch/src/daemon/server/setup.ts, packages/orch/src/daemon/server/ownership.ts, packages/orch/src/daemon/server/handlers/host-add.ts, packages/orch/src/daemon/server/acp-probe.ts, packages/orch/src/daemon/server/acp-driver.ts, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## TS3 The backends' environment
Apply contract 3 to every process.env read in packages/orch/src/backends/herdr/detect.ts, packages/orch/src/backends/herdr/hud.ts, packages/orch/src/backends/tmux/detect.ts, packages/orch/src/backends/orca/detect.ts, packages/orch/src/backends/process.ts, packages/orch/src/backends/held/index.ts, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## TS4 The shared environment readers
Apply contract 3 to every process.env read in packages/orch/src/util.ts, packages/orch/src/shared/session-env.ts, packages/orch/src/shared/home.ts, packages/orch/src/shared/environment.ts, packages/orch/src/host.ts, packages/orch/src/settings/read.ts, packages/orch/src/identity/launch.ts, packages/orch/src/policy/spawner.ts, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## TS5 The commands, grants, bridge, worktrees and notify
Apply contract 3 to every process.env read in packages/orch/src/commands/lock.ts, packages/orch/src/grants/garm/binary.ts, packages/orch/src/agent/harness-bridge.ts, packages/orch/src/worktrees/worktrunk.ts, packages/orch/src/worker-prompt.ts, packages/orch/src/notify/sinks.ts, packages/orch/src/notify/ding.ts, and their tests. A read in a process that is its own root (the harness bridge runs inside the harness) builds `machineFromProcess()` once at that root's entry and passes it down.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
