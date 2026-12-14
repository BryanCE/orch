# Wave 15: parity cases are committed files

Read `go-port/audit/AGENT-RULES.md` first. A parity script under `packages/orch/scripts/parity/` prints
`{"calls":[{fn,args,result}]}` (`scripts/parity/calls.ts`). Today each Go test starts `bun <script>` to
get them (`packages/orch-go/internal/parity/parity.go:27`). End state: the output of every script that
takes no argument is a committed file, a port in any language reads the file, and a check holds each
file to its script.

The case file of `scripts/parity/<path>.ts` is `packages/orch/parity-cases/<path>.json`: the script's
stdout, byte for byte.

## PC1: the writer and the check (TypeScript)

Create `packages/orch/scripts/parity-cases.ts`, build tooling run with `bun`:
- `casedScripts()`: every `scripts/parity/**/*.ts` file whose text contains `printCalls(` and does not
  read `process.argv` (grep the text for `process.argv`). Sorted. Paths relative to `packages/orch`.
- `runScript(script)`: starts `process.execPath` with the script as its one argument, cwd
  `packages/orch`, through `execFile` of `node:child_process` promisified, and resolves its stdout. A
  non-zero exit rejects with the script's name and its stderr.
- A pool that runs `runScript` over the list, at most `PARITY_CASES_JOBS` at a time (an environment
  variable, read once; its default is the number of CPUs from `node:os`).
- With `--write`: writes each stdout to its case file, creating directories, and deletes every
  `*.json` under `parity-cases/` that no listed script owns. Prints `parity-cases: wrote N files`.
- With no flag (the check): compares each stdout with its case file. Prints one line per difference,
  `parity-cases FAIL <script>: its case file is missing` or `… differs from what the script prints. Run
  bun run parity:cases`, and one line per case file no script owns. Exits 1 on any, else prints
  `parity-cases ok: N files`.
No `as`, no `any`, no `!`. Reuse a helper that already lists source files if `scripts/` has one
(`sourceFilesUnder`): grep before you write a walk.
In `packages/orch/package.json` add the scripts `"parity:cases": "bun scripts/parity-cases.ts --write"`
and `"check:parity-cases": "bun scripts/parity-cases.ts"`, and add `check:parity-cases` to the `check`
script's list after `check:parity`. In the root `package.json` add
`"parity:cases": "bun --cwd=packages/orch run parity:cases"` beside `parity:stamp`.
You run nothing: the lead runs the writer.

## PC2: Go reads the case file

In `packages/orch-go/internal/parity/parity.go`:
- `Calls(t, script, args...)` with no args reads the case file instead of starting bun: the file at
  `<module root>/../orch/parity-cases/<script without the leading "scripts/parity/" and with ".json" in
  place of ".ts">`. A missing file fails the test with `no case file for <script>: run bun run
  parity:cases`. Bad JSON and an empty list fail as they do now.
- With args it starts `bun` as it does now: those scripts take a path or a pid of this machine.
- One decode function serves both paths. Update the package comment and the doc comment of `Calls` to
  say which scripts are read from a file and why the others are run.
- In `packages/orch-go/internal/parity/parity_test.go`, if a test relies on `Calls` starting bun with no
  args, give it a case: read the test first and keep what it proves.
You run nothing.

## Every task ends with
Do only this. If something does not fit, report it in one line and stop.
Report: RESULT: done | partial | blocked. FILES: each file you changed. PARITY ROWS: rows the lead must
change. NEEDS: what the lead must run. OPEN: what you found and left.

## X1: a report from a process that has exited changes nothing (both sides)

After `orch close` of a `done` agent the monitor printed `EXITED x done→exited`, `DONE x exited→done`,
`EXITED` again. The cause is in `go-port/audit/L3-exited-done.md`: `acceptStatusReport`
(`packages/orch/src/daemon/server/status-report.ts:105`, Go `AcceptStatusReport` in
`packages/orch-go/internal/daemon/server/status-report.go:238`) writes a late report from the harness
over a row orchd already marked `exited`.
1. First read how a new session takes an exited agent's row: registration in
   `packages/orch/src/daemon/server/session-registry.ts` and `reclaimAgent`. Answer in your report: which
   call moves an `exited` row back to a live state, and to which state.
2. If such a call exists (a row leaves `exited` through registration or a reclaim, never through a status
   report): in `acceptStatusReport`, before `writeAgentStatus`, read the row's current status
   (`selectAgentStatus`); when its state is `exited`, write nothing, publish nothing, log at trace level
   the event `status.report-after-exit` with the key and the reported state, and return `{ ok: true }`.
   Go the same in `AcceptStatusReport`, with the same event name and fields, returning what it returns
   for an accepted report with no change.
3. Tests, one case each side, in the test file that already tests `acceptStatusReport` /
   `AcceptStatusReport`: a row written `exited`, then a report of `done`, leaves the state `exited` and
   publishes no event.
4. If no such call exists, edit nothing and say what does move a row out of `exited`.

## D1: `docs/effect-v4.md` phase 2 says what the code does

`docs/effect-v4.md` phase 2 maps the outbox drain, the liveness tick and `watchSettings` to
`Effect.repeat(…, Schedule.spaced(ms))`. The code no longer runs the first and third on a clock. Read
`packages/orch/src/daemon/server/waiters.ts` (the outbox loop waits on `wakeOutbox`, with the next retry
time as its deadline), `packages/orch/src/daemon/server/status-report.ts:240-276` (the liveness pass, an
interval over operating-system process liveness, which has no event for a process orchd did not start)
and how settings changes reach orchd now (grep `watchSettings` and `config.reloaded` under
`packages/orch/src/`). Rewrite phase 2 in place so each of the three is described as it runs today and
mapped to the Effect construct that fits that (a wait on a signal with a deadline is not a spaced
schedule). State only the current design: no account of what it used to say. Edit only that file.

## L4: lookup, settings read once and held (you edit nothing but your report)

Write `go-port/audit/L4-held-settings.md`. A setting must take effect when it changes. Find every place
under `packages/orch/src/daemon/server/` and `packages/orch-go/internal/daemon/server/` that reads a
settings value once and keeps it: a value read at orchd's start or at a module's creation and stored in
a variable, a closure or a struct field that outlives one request (an interval built from a `*_ms`
setting, a cap copied into a struct, a logger level). For each: `file:line`, the setting, what holds it,
and whether something updates the holder when settings change (name the subscriber, `file:line`) or
nothing does. Do the same for a project's settings: which holders are refreshed when a project file
changes. End with the list of holders nothing updates.

## L5: lookup, five timer settings (you edit nothing but your report)

Write `go-port/audit/L5-timer-settings.md`. For each of `timeouts.reset_poll_ms`,
`timeouts.spawn_attach_poll_ms`, `links.ping_interval_ms`, `links.retry_floor_ms` and
`daemon.liveness_poll_ms` (find the exact key in `packages/orch/src/settings/schema.ts`): every place
that reads it, on both sides, as `file:line` with the call it feeds. A setting nothing reads outside
the schema, the defaults, the help text and tests is `DEAD`. End with the list of `DEAD` settings.

## H1: the liveness pass and the work loop follow their settings (both sides)

`go-port/audit/L4-held-settings.md` lists the holders nothing updates. Two of them:
- `daemon.liveness_poll_ms`: read once at `packages/orch/src/daemon/server/orchd.ts:282` and passed to
  `startLivenessTick` (`status-report.ts`, the `setInterval` near L274). Go: `orchd/orchd.go:611` and
  `StartLivenessTick` in `status-report.go` (ticker near L649).
- `daemon.work_tick_ms`: read once at `orchd.ts:288` into `WorkOptions.tickMs`. Go: `orchd/orchd.go:627`,
  `WorkOptions.TickMs`.
End state, the same on both sides:
1. `startLivenessTick` takes `intervalMs: () => number` in place of the number, as it already takes
   the retention as a function. It arms one timeout per pass, reading the interval each time it arms, so
   a changed setting takes effect at the next pass. `stop` clears the pending timeout. Go: the ticker
   becomes a timer reset after each pass with the interval read through a `func() int64`.
   The entry of this timer in `packages/orch/timers-allowed.json` names a file and a call: if your edit
   changes the call's name (`setInterval` to `setTimeout`), update that one entry's call and keep its
   reason. Add no entry.
2. `WorkOptions.tickMs` becomes `tickMs: () => number` (Go `TickMs func() int64`), read at each wait.
3. `orchd.ts` and `orchd.go` pass `() => services.settings.current().daemon.liveness_poll_ms` and the
   same for `work_tick_ms`. Update every caller and every test that builds these options.
Report the tests you changed.

## H2: an open session reads its settings when it uses them (both sides)

`packages/orch/src/daemon/server/session-agents.ts:165-166` puts a settings snapshot in
`SessionOpenContext`; `:187` and `:224` read the PTY size and the session-close timeout from it later.
Go: `packages/orch-go/internal/daemon/server/session-agents.go:146-151`, `:380`, `:459`.
End state: `SessionOpenContext` holds `settings: () => OrchSettings` (Go: a `func() *types.OrchSettings`
of the same kind the neighbours use), and each read calls it at the moment of use, so a changed
close timeout applies to a session already open. The values that shape the session at its start (the
PTY's first size) are still read once, at the start. Update every builder of `SessionOpenContext` and
every test fixture that builds one.
