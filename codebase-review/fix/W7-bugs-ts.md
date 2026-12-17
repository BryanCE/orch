# W7 fix: TypeScript bugs from codebase-review/BUGS.md

Each bug has a section in `codebase-review/BUGS.md` with `Where` (file and line), `Effect` and `Fix`.
The `Fix` line is the end state. For each bug:
1. Read the bug's section and the code at `Where`. Fix only the TypeScript build (`packages/orch`).
2. Make the edit that `Fix` names. An error is thrown or returned to the caller, never swallowed; a
   closed set of kinds ends in a `never` check; no cast, no `any`, no non-null `!`.
3. Add one test in the matching file under `packages/orch/test` that fails on the old code and
   passes on the new code. The test calls the exported function, not a private helper.
4. Change each caller that the new signature breaks.
Other agents edit the machine-facts code (`getenv`, `environ`, `now` parameters) in this package at
the same time, and `tsc` has errors from that work. Do not revert a line you did not write. Never run
`git checkout`, `git restore`, `git stash` or `git reset`.
Bun runs on Windows. Verify:
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch; bunx oxlint -c .oxlintrc.json <your files>; bunx tsc --noEmit -p .; bun test <your test files>"`
Report only the `tsc` errors in files you edited.
Report: one line per bug. "B<n> done: <files>, test <file> passes", or "B<n> left: <the exact reason>".

## BT1 Bugs B10, B11, B20, B27
Fix B10 (`src/commands/spawn/flags.ts:176-185`), B11 (`src/shared/delivery.ts:14-20`), B20
(`src/daemon/server/status-report.ts:281-287`) and B27 (`src/commands/events.ts:323-333,352-368`).
Do only this. If something does not fit, report it in one line and stop.

## BT2 Bugs B13, B14, B15 (TypeScript parts) and B8
Fix the TypeScript part of B13 (`src/identity/self.ts:42-48`), of B14
(`src/daemon/server/doctor/unrunnable-tasks.ts:29`) and of B15
(`src/daemon/server/doctor/notify.ts:44-46`), and B8 (`src/commands/control.ts:302-311`).
Do only this. If something does not fit, report it in one line and stop.

## BT3 Bugs B12 (TypeScript part), B7 and B9
- B12, TypeScript part (`src/store/connection.ts:153`): fix it as its `Fix` line says, with a test.
- B7 and B9 were found in a run in October and were not checked again. For each one, first find the
  code that owns the behaviour (B7: the line `all spawns failed` and the per-agent failure it prints;
  B9: where `workers.verify_commands` reaches the worker and what decides that it runs).
  If the code already does what `Fix` says, change no source, add one test that proves it, and
  report "B<n> done: already fixed at <path:line>, test <file> passes".
  If it does not, make the fix at that owner, with a test.
Do only this. If something does not fit, report it in one line and stop.
