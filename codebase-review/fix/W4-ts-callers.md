# W4 fix: the TypeScript callers of the changed signatures

Wave W2 changed signatures under `packages/orch`: a function that read `process.env` or the clock now
takes `getenv`, `environ` or `now` as a required parameter. `codebase-review/fix/W2-tsc-errors.txt` is
the `tsc` output after that wave. Each error is a caller that does not pass the new argument yet.

The rule for every error:
1. The caller passes the value it holds: `services.machine.getenv`, `services.machine.environ()`,
   `services.machine.now` with a `Services` or `DaemonServices` in scope;
   `state.services.machine.…` with a `DaemonState`; `machine.…` with a `Machine`; or its own parameter.
2. A caller that holds none takes the parameter (`getenv: Machine["getenv"]`,
   `environ: Machine["environ"]`, `now: Machine["now"]`, type from `src/machine.ts`) as a required
   parameter from its own caller. Follow the chain up until a function holds one. That chain is yours
   to edit, in any file, except a file in the "not yours" list of your task: there, edit only the call line.
3. Never write `process.env`, `Date.now()`, bare `new Date()` or `machineFromProcess()` to fix an error.
   Only a root calls `machineFromProcess()`: `bin/orch.ts`, `src/commands/index.ts`,
   `src/daemon/server/orchd.ts`, an extension entry, a script under `scripts/`, a test.
4. Never add a default value and never make the parameter optional.
5. A test passes a fake (`() => undefined`, a lookup in a literal object, `() => 0`) or
   `machineFromProcess()`.
6. Do not edit `packages/orch/machine-baseline.json`.
Bun runs on Windows. Verify:
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch; bunx oxlint -c .oxlintrc.json <your files>; bunx tsc --noEmit -p ."`
Your task is done when `tsc` prints no error in your files. Then run `bun test` on the test files you changed.
An error only in a "not yours" file is `pending`.

## C1 Callers in the daemon and its command
Your files: every error in `codebase-review/fix/W2-tsc-errors.txt` whose path starts with
`src/daemon/`, `src/commands/`, `scripts/`, `test/daemon-`, plus every new error that your edits make.
Not yours: `src/notify/**`, `src/worktrees/**`, `src/adapters/**`, `src/util.ts`, `src/host.ts`, `extensions/**`, `test/notify*`, `test/pi-*`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## C2 Callers in util, adapters, setup, settings and the rest
Your files: every error in `codebase-review/fix/W2-tsc-errors.txt` whose path starts with
`src/util.ts`, `src/adapters/`, `src/setup/`, `src/settings/`, `src/runtime.ts`, `src/orch-dir.ts`,
`src/worktrees/registry.ts`, `src/notify/router.ts`, `test/tool-dir`, `test/host`, `test/prerequisites`,
`test/claude-plugin`, plus every new error that your edits make.
Also edit `packages/orch/src/host.ts`: delete the default value of the `input` parameter of `isWsl`
(L47-50), so `input` is required. Each caller that wrote `isWsl()` passes
`{ release: release(), wslDistro: getenv("WSL_DISTRO_NAME") }` with the `getenv` it holds by rule 1 or 2
(`release` from `node:os`). Leave `src/hosts/identity.ts` unchanged: its `isWsl()` call stays an error, and you name it in your report as the one caller left.
Not yours: `src/daemon/**`, `src/commands/**`, `src/notify/sinks.ts`, `src/notify/ding.ts`, `src/worktrees/worktrunk.ts`, `src/adapters/opencode-server.ts`, `src/hosts/identity.ts`, `extensions/**`, `test/notify*`, `test/pi-*`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
