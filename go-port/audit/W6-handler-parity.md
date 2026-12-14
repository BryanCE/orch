# W6: parity tests for orchd's handlers

`packages/orch-go/parity-baseline.json` lists 71 modules of `src/daemon/server` with no parity test.
Most are request handlers and what they call: they read and write the store. A handler parity test
runs the TypeScript handler and the Go handler on the same store and compares their answers. No orchd
starts and no socket opens.

You follow `go-port/audit/AGENT-RULES.md`: no build, test, lint or git command. You write new files
only: one parity script and one Go test per module. You change no source file on either side.

## The shape of one test

Copy the model pair: `packages/orch/scripts/parity/daemon/server/handlers/owned.ts` with
`packages/orch-go/internal/daemon/server/handlers/owned_parity_test.go`. Read both, and
`scripts/parity/daemon/server/parity-state.ts`, before you write anything.

Script, `packages/orch/scripts/parity/daemon/server/<module path>.ts`:
1. `const { state, orchDir } = seededState();` from `scripts/parity/daemon/server/parity-state.ts`. It seeds
   the store in the directory the Go test passes, with `storeFixture`, and returns an idle daemon state
   over it with default settings. Read `scripts/parity/store/fixture.ts` to see which agents, hosts and
   rows exist. Add rows of your own with the store's writers when the module needs more, with fixed
   ids and fixed times.
2. Import depth: a script in `scripts/parity/daemon/server/` imports `../../calls.ts`, `./parity-state.ts`
   and `../../../../src/...`. One in `scripts/parity/daemon/server/handlers/` or another directory
   one level down imports `../../../calls.ts`, `../parity-state.ts` and `../../../../../src/...`.
3. Record each call with `call`, or `callAsync` for a function that returns a promise, and print with
   `printCalls`, all from `scripts/parity/calls.ts`. `callAsync` is awaited: `await callAsync(...)`
   inside the list. Type each params argument as `ParamsOf<"method">` from `src/protocol/methods.ts`,
   so no cast is needed. A `now` parameter gets a fixed number.
4. The caller is `launched("<agent id>")` from `parity-state.ts`, for an agent the fixture seeds: a launch
   credential, whose identity is the id and which reads no process. Never `operatorCaller`.
5. Reads go first. A write is recorded together with the read that shows its effect.
6. Scripts whose calls write use `scratchState()`, which seeds the Go directory and returns a state over an isolated copy so Go reads the unmodified seed.
7. A value that differs from run to run, such as a generated id, a pid or a clock time, is replaced
   in the recorded result by the text `<id>`, `<pid>` or `<time>`, by one small function at the top
   of the script that maps the result before it is recorded. The Go test applies the same mapping to
   its own result. Write it only when a recorded result holds such a value.

Live processes: the fixture records one process, for `worker-a`: the process that ran the script,
which is the Go test. It is alive on both sides, so `worker-a` is a live agent in the script and in
the Go test, and a call whose answer depends on it is recorded. Every other seeded agent has no
process row. A process row you add yourself holds `process.ppid` with `processStartToken(process.ppid)`
for a live one, or pid 999999 with no start token for a dead one. Never `process.pid`: the script
has exited when the Go test reads the store.

Go test, `<go file name without .go>_parity_test.go` beside the Go file the module's row in
`packages/orch-go/parity.tsv` names. It is `package handlers` for a file in
`internal/daemon/server/handlers`, the file's own package elsewhere under `handlers/`, and
`package server_test` for a file in `internal/daemon/server`, and `package <name>_test` for a file in
`internal/daemon/server/spawn/` or any other package that `internal/daemon/server` imports: an
in-package test there cannot import `servertest`.
1. `dir := t.TempDir()`, then `calls := parity.Calls(t, "scripts/parity/daemon/server/<module path>.ts", dir)`.
   This comes first: the script seeds the store, and the store must not open before it.
2. `ctx, state := servertest.IdleState(t, dir)` from `internal/daemon/server/servertest`.
3. For each call: decode the params with `parity.Arg[wire.<Method>Params](t, call, 0)`, run the Go
   function, and compare with `parity.SameResult(t, call, got, err)`. An unknown `call.Fn` fails the
   test with `t.Fatalf`.

Left out: a function that needs a terminal, a plexer, a socket peer or another host:
`SKIP: <function> <what it needs>`. A module where every function is skipped is one line:
`SKIP: <module> <what every export needs>`. If the Go answer differs from the TypeScript by your
reading of both, keep the call and report `bug: <function>: <args> -> ts <x>, go <y>`.

A skipped module gets no file: no script and no Go test. A script records one call or more, and a
Go test runs it. A script that prints an empty list is a defect.

The shared file is `parity-state.ts`. A module's own script is named for the module, so the script
of `src/daemon/server/state.ts` is `scripts/parity/daemon/server/state.ts`. Do not write into
`scripts/parity/calls.ts`: report `MOVE:` if a fixture is missing there. A request context is
`localRequest()` or `linkedRequest("<host>")` from `parity-state.ts`, never `{}`.

Report one line per module: `done: <script>, <go test>, <n> calls`, `SKIP: ...` or
`blocked: <exact error>`, then the bug lines.

## Sections

### HP1
- `src/daemon/server/handlers/owned.ts`
- `src/daemon/server/handlers/resolve.ts`

### HP2
- `src/daemon/server/acp-driver.ts`
- `src/daemon/server/acp-probe.ts`
- `src/daemon/server/capacity.ts`
- `src/daemon/server/council.ts`
- `src/daemon/server/doctor/daemon.ts`
- `src/daemon/server/doctor/declared-vs-reality.ts`

### HP3
- `src/daemon/server/doctor/grant-signing.ts`
- `src/daemon/server/doctor/help-docs.ts`
- `src/daemon/server/doctor/notify.ts`
- `src/daemon/server/doctor/runner.ts`
- `src/daemon/server/doctor/skills.ts`
- `src/daemon/server/fleet-status.ts`

### HP4
- `src/daemon/server/governance.ts`
- `src/daemon/server/handlers/adopt.ts`
- `src/daemon/server/handlers/close.ts`
- `src/daemon/server/handlers/command-lock.ts`
- `src/daemon/server/handlers/drive.ts`
- `src/daemon/server/handlers/fleet.ts`

### HP5
- `src/daemon/server/handlers/grant-linked.ts`
- `src/daemon/server/handlers/grant-signer.ts`
- `src/daemon/server/handlers/harness.ts`
- `src/daemon/server/handlers/host-add.ts`
- `src/daemon/server/handlers/host.ts`
- `src/daemon/server/handlers/lifecycle.ts`

### HP6
- `src/daemon/server/handlers/machine.ts`
- `src/daemon/server/handlers/pane.ts`
- `src/daemon/server/handlers/peer.ts`
- `src/daemon/server/handlers/relaunch.ts`
- `src/daemon/server/handlers/restart-form.ts`
- `src/daemon/server/handlers/review.ts`

### HP7
- `src/daemon/server/handlers/role-cover.ts`
- `src/daemon/server/handlers/screen.ts`
- `src/daemon/server/handlers/settings.ts`
- `src/daemon/server/handlers/space.ts`
- `src/daemon/server/handlers/status.ts`
- `src/daemon/server/handlers/streams.ts`

### HP8
- `src/daemon/server/handlers/tool-gate.ts`
- `src/daemon/server/handlers/wait.ts`
- `src/daemon/server/handlers/write.ts`
- `src/daemon/server/held-ending.ts`
- `src/daemon/server/held.ts`
- `src/daemon/server/host-events.ts`

### HP9
- `src/daemon/server/mail.ts`
- `src/daemon/server/notifier-probe.ts`
- `src/daemon/server/outbox.ts`
- `src/daemon/server/ownership.ts`
- `src/daemon/server/pane-painter.ts`
- `src/daemon/server/project-settings.ts`

### HP10
- `src/daemon/server/receipts.ts`
- `src/daemon/server/replay.ts`
- `src/daemon/server/result-delivery.ts`
- `src/daemon/server/retention.ts`
- `src/daemon/server/session-registry.ts`
- `src/daemon/server/spawn/admission.ts`

### HP11
- `src/daemon/server/spawn/index.ts`
- `src/daemon/server/spawn/models.ts`
- `src/daemon/server/spawn/placement.ts`
- `src/daemon/server/spawn/plan.ts`
- `src/daemon/server/spawn/project.ts`
- `src/daemon/server/spawn/viewers.ts`

### HP12
- `src/daemon/server/state.ts`
- `src/daemon/server/status-report.ts`
- `src/daemon/server/store-recovery.ts`
- `src/daemon/server/tabs.ts`
- `src/daemon/server/terminal-relaunch.ts`
- `src/daemon/server/work-loop.ts`

### HP13
- `src/daemon/server/worker-header.ts`

## The live pass

The first pairs were written when the fixture's process was dead in the Go test, so they left out
every call that needs a live agent. `worker-a` is now live on both sides: read "Live processes"
above. For each pair your section names, read the module again and add the calls that were left
out for that reason: a call on `worker-a` as target, as caller, and as the owner of what is asked.
Add the Go case for each. Keep every call the pair already records. A call that still needs a
terminal, a plexer, a socket peer or another host stays out. Report one line per pair:
`added: <script> <n> calls` or `none: <script> <why nothing more can be recorded>`.

### HL1
`handlers/owned.ts`, `handlers/resolve.ts`, `handlers/close.ts`, `handlers/drive.ts`, `handlers/fleet.ts`.

### HL2
`handlers/peer.ts`, `handlers/harness.ts`, `handlers/host.ts`, `handlers/lifecycle.ts`,
`handlers/command-lock.ts`, `handlers/role-cover.ts`, `handlers/tool-gate.ts`.
