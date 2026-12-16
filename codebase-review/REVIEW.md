# Codebase review: orch (TypeScript) and orch-go (Go port)

2026-12-16. Yardstick: the `quality` skill (SKILL.md, LANGUAGES.md, GUARDS.md, DEEPENING.md,
DESIGN-IT-TWICE.md), the `injection` skill (SKILL.md, MECHANISMS.md, LIFETIMES.md, LANGUAGES.md),
`principle-type-system-discipline`, `codebase-design` and `typescript-best-practices`.
Every bug is one task in [BUGS.md](BUGS.md) (B1 to B34). The ordered work is in "The task list" below.

## Verdict

The Go port works on the surface, but its proof of correctness is gone from the working tree. At
13:29 today the full check failed with 95 failing Go tests and 32 failing parity cases. At 13:30
the parity gate, the parity corpus and 1,374 files left the tree. 74 of the 95 failing tests no
longer exist. Nothing in the tree now shows that the Go port matches the TypeScript.

The Go code itself is a careful port, not idiomatic Go. It is twice the size of what it ports
(110,230 lines against 57,935). It keeps the TypeScript shapes (a central `types` package "one Go
file per TypeScript file", `Optional[T]` in about 1,600 places, `Id` casing, callback bags), and it
copies TypeScript bugs on purpose (B18). The quality and injection rules fail in the same
places in both builds: goroutine and promise lifetimes, errors turned into normal answers, the clock
and environment read inside logic, and flag-plus-optional-field records.

**Was it worth it?** The port gives a working second binary with identical help for all 53
commands, identical output on 10 of 12 read-only commands that I ran, and the same content on an
11th (`status --json`). That is real. But the
port does not yet earn its cost: it doubles the code, it carries every design fault of the
TypeScript plus Go-specific ones, and the green check came from deleting the tests that failed.
Before more feature work, restore a parity gate (section 3) and fix the eight Go causes in
section 4. Without that gate, nobody can say whether the Go port is right.

## The task list

Work top to bottom. Each task is small. A task names its cause, where it lives, and when it is
done. Detail for each cause is in the section it names (G1 to G10, T1 to T7, S1 to S3). Bugs are
in [BUGS.md](BUGS.md).

Rules for every task (repo `CLAUDE.md`, `quality`, `injection`, GUARDS.md):
- One cause, every place it lives, in one change. When both builds have the cause, fix both.
  Tasks marked "one change" are typed in parallel and land together.
- Fix at the owner. No shims, aliases, re-exports or `// removed` comments.
- Test first, at the module's interface. Tests build the subject with fakes through its
  constructor. No global patching.
- Each cause gets a guard in its change: red on a planted case, green with no baseline entry.
- Go is written as Go: errors returned, `context.Context` as the first parameter, sealed
  interfaces for variants, small interfaces owned by the consumer, `ID` casing, no `util`.
  Go matches TypeScript at the outside (CLI output, RPC protocol), never its inner structure.
- The worker runs the linter on the touched files and the tests of the touched packages. Bryan
  runs `bun check`, builds, installs and daemon restarts, and makes the commits.

### Phase 0: ground truth (nothing after this is provable without it)

- **P0.1 Restore the deleted tests and parity cases** (S1, S2). Bryan, from Windows:
  `git restore -- (git ls-files -d -- packages)`. Leave `go-port/factory` deleted. Decide the
  deleted `.claude` hooks. Done when: `git status` shows no deleted file under `packages/`.
- **P0.2 Put the parity check back in the gate.** `tools/check/main.go`: the `pairing` check
  (`bun ../orch/scripts/parity-cases.ts`) removed at 13:30; root `package.json`: `parity:cases`.
  Done when: the Go gate runs `parity-cases`.
- **P0.3 B1** short socket path for test daemons (130 failures).
- **P0.4 B2 and B5** parity cases per host OS through `machineValues`.
- **P0.5 B3 and B4** (wrong TOML expectation, real-clock test).
- **P0.6 Add `-race`** to the test step of `tools/check`; then prove or close **B34**.
- **P0.7 Bryan runs `bun check`.** Each failure left becomes a new entry in BUGS.md or a fix at
  its owner. A test is deleted only when its subject is gone. Done when: the check is green.
- **P0.8 Bryan commits.**

### Phase 1: bugs that are their own cause

One change each, in this order: **B6** (with the `floatverb` guard fix), **B7**, **B18**, **B19**,
**B20**, **B21**, **B22**, **B23**, **B13**, **B8**, **B9**, **B10**, **B11**, **B12**, **B14**,
**B30**, **B31**, **B32**, **B33**. The other bugs belong to a shared cause and go with it in
Phase 3 (B15 to B17 and B25 to B29 with P3.1; B24 with P3.3).
Done when: each bug has a test that failed before the fix.

### Phase 2: parity at the outside (the gap that keeps Go a copy)

The deleted per-function parity tests pinned every Go function to its TypeScript name, arguments
and output shape. That forced a line-by-line copy. Gap: "orch-go needs a parity check at the CLI
and RPC seam; it does not exist."

- **P2.1 CLI parity.** Seed one `ORCH_DIR` (start from `packages/orch/test/smoke-seed.ts`), run
  every read-only command and every `--json` form with `orch` and `orch-go`, diff, per host OS.
  Wire it into the gate. Done when: it goes red on B6 planted back, and green without it.
- **P2.2 RPC parity.** For each route in the generated route table, one recorded request and
  answer from TS orchd, replayed against Go orchd. Done when: every route has a case.
- **P2.3 The swap rule.** From here, a Go package's `*_parity_test.go` files are deleted in the
  change that rewrites that package, once P2.1 and P2.2 cover its behaviour.

### Phase 3: shared causes, both builds, each with its guard

**P3.1 Swallowed errors** (G2, T2). One change:
- P3.1a Go store, identity, doctor: B15, B16, B17.
- P3.1b Go daemon server and handlers: B25, B26, B27, B28; `fleet-rows.go:382`,
  `pane-painter.go:42-51`, `events.go:172-176`, `screens.go:83-87`, `peer-orchs.go:218-226`,
  `retention.go:58, 64`, `handlers/host.go:153-158`.
- P3.1c Go commands and the rest: B29; `commands/agent-read.go:42-53`, `commands/signer.go:36-49`,
  `settings/display.go:59-62`, `store/write-queue.go:236-244`, `util/util.go:306-311`.
- P3.1d TS twins: `identity/self.ts`, `store/connection.ts`, `doctor/presence.ts`,
  `doctor/unrunnable-tasks.ts`, `pane-painter.ts`, `status-report.ts:131, 220`.
- P3.1e TS: every other bare `catch {` (179): return or log the error with its cause, or keep it
  with a one-line reason why absence is a real answer. By file: `store/connection.ts`,
  `daemon/server/rpc.ts`, `agent/presence.ts`, `util.ts`, `backends/herdr/hud.ts`,
  `adapters/pi.ts`, then the rest (`grep -rn 'catch {' packages/orch/src`).
- P3.1f Guards: `tools/habits` refuses `if err != nil { return ..., nil }` and `x, _ :=` on a call
  that returns an error; TS refuses an empty or bare `catch`.

**P3.2 Machine facts at the root** (G3, T4). Design first (repo rule: the design and a
recommendation in the same turn), then one change:
- P3.2a Design one machine-facts set built in `cmd/orch` and `cmd/orchd` (env lookup, clock,
  output writer, command runner, host identity), and the same at `bin/orch.ts` and `orchd.ts`.
- P3.2b Delete `commands.Stdout` and `commands.ExitCode`: `Run` takes a writer and returns an
  exit code. Fix the 20 test patches. Rewrite the `seams` guard.
- P3.2c Environment: the 26 `os.Getenv`/`os.Environ`/`os.Hostname` sites in handlers and logic
  (list in G3); TS `acp-driver.ts:14`, `host-add.ts:54`, `worktrees/worktrunk.ts:30`.
- P3.2d Clock and sleep: 20 Go `time.Now()` in logic, `retry.go`, `agent/model-control.go`; TS
  `Date.now()` in store rows, handlers and `queue.ts` (T4).
- P3.2e Processes and files: 16 `exec.Command` in logic, `doctor/notify.go`,
  `work-loop.go:274-283` (`os.Stdout`); TS `control/dispatch.ts:63-70`,
  `daemon/server/setup.ts`; split `packages/orch/src/util.ts` into its owners.
- P3.2f Contexts: the 66 `context.Background()` below `main` take the caller's context; the 17
  stored `context.Context` fields become parameters.
- P3.2g Guards: Go refuses `os.Getenv`, `os.Environ`, `time.Now`, `os.Stdout`, `exec.Command`
  and `context.Background` outside `cmd/` and named shell files; TS refuses `Date.now` and
  `process.env` outside the roots.

**P3.3 Lifetimes** (G1, T1, T3). One change:
- P3.3a orchd lifecycle owner: one cancel plus `errgroup`/`WaitGroup`; build in order, tear
  down in reverse; join the outbox loop; `signal.Stop`; fixes B24.
- P3.3b RPC server `Close` joins the accept, read and write goroutines.
- P3.3c The other owners: `daemon/client/wire.go`, `serve.go`; adapter warmups, catalogue,
  opencode server and session; agent peer tools and presence; `commands/attach.go`,
  `commands/status/live.go`; `settings/watch.go`; `notify/sinks/router.go`; `pty/node-pipes.go`;
  `status-report.go` tick `Stop`; `handlers/drive.go:171`.
- P3.3d TS: the `void` promises in `orchd.ts`, `held-ending.ts`; module-level state in
  `events.ts`, `capacity.ts`, `session-agents.ts`, `status-report.ts`, `waiters.ts`,
  `handlers/status.ts` moves into `DaemonState`.
- P3.3e Guards: Go refuses a `go` statement whose work is not handed to an owner; TS refuses a
  floating promise.

### Phase 4: make orch-go Go (G5, G4, G10)

One package per task. After each task run P2.1 and P2.2, delete that package's per-function
parity tests (P2.3), and write the new Go/TS line ratio into section 2.

- **P4.1 Names** (one change): `...Id` to `...ID` (30 types, 2,062 uses); `GetAdapter`,
  `GetBackend`, `GetBackendOffering`, `GetSessionFile`, `GetSessionID`, `GetContextUsage` lose
  `Get`; `APPEND_SYSTEM_KEY`, `SETTINGS_SCHEMA`, `NOTIFY_DEFAULT_ON`, `NOTIFY_IDS`,
  `notify_sink_field`, `orch_log_max_bytes`, `last_text_max` to MixedCaps. Guard in `habits`.
- **P4.2 Mutable globals**: each `gochecknoglobals` entry in `lint-baseline.json` to zero, one
  package per task (adapters, backends/orca, buildstamp, commands, commands/status,
  extensions/omp, notify, notify/sinks, policy, protocol/wire, schema, settings, shared/session,
  store, util). The `apigen` generator stops emitting exported maps and slices.
- **P4.3 Files**: the 14 `index.go` files get the package's name; file names lose hyphens.
- **P4.4 Split `internal/util`** into the packages that own each job; delete `util`.
- **P4.5 Split `internal/shared`** the same way; delete `shared`.
- **P4.6 Dissolve `internal/types`**, one file group per task. Each type moves to the package
  that owns it; interfaces move to their consumer. A flag-plus-optional record becomes a sealed
  interface in the same move: `queue.go` (`TaskScope`, `TaskScopeSelection`), `settings.go`
  (`SettingsRepair`, `RepairAction`, `SettingKind`, `EditorState`), `settings-schema.go`
  (`NotifyEntry`, `NotifyCommand`), `store.go` (`ClaimResult`, `GrantSigning`), `policy.go`
  (`CloseAuthority`), `services.go` (`SettingsChange`), `daemon.go` (`WorkOptions.Signal`),
  `agent.go`, `agent-records.go`, `pty.go`, `worktree.go`, then the rest. Done when: the package
  is gone.
- **P4.7 The other variant records** (G4), one each: `schema/value.go` `Value`,
  `handlers/restart-form.go` `formRole`, `handlers/grant-linked.go` `waiting`,
  `http-envelope.go` `callResponse`, `launch/setup.go` `shimPlan`, `control/control.go`
  `messageOutcome`, `commands/attach.go` `screenPiece`/`screenEnd`, `commands/lock.go`
  `lockVerdict`, `verbs/panes.go` `tabView`/`tabAction`, `spawn/index/report.go` confirmation,
  `control/links/close-attempt.go` `closeRoute`, `adapters/claude.go` `workerSettingsRead`,
  `adapters/codex-notify.go` `codexNotifyEdit`, `settings/parse.go` and `unknown-keys.go` results,
  `agentstate/agent-state.go` (one classification table). Guard: `sumswitch` refuses a
  `Kind`/`Type`/`Mode string` field beside optional fields.
- **P4.8 `Optional` stays at the wire**: convert at the handler or command boundary, one package
  per task: daemon, types (done in P4.6), commands, backends, settings, agent, adapters, store,
  policy.
- **P4.9 Callback bags** become constructors with required dependencies or small consumer
  interfaces: `handlers/machine.go` `machineHandlerSet`, `presence/records.go`,
  `agent/presence.go` `presenceOptions`, `doctor/context.go` `DoctorContext`,
  `daemon/server/ownership.go` `daemonOwner`, `work-loop.go` `reaskQuestionsOptions`,
  `outbox.go` `Outbox`, `settings/manager.go`.
- **P4.10 Copied TypeScript faults**: read each of the 110 non-test comments that name
  TypeScript (`grep -rniE 'typescript|\.ts\b' --include=*.go packages/orch-go/internal`). Each
  copied fault becomes a BUGS.md entry or a fix.
- **P4.11 CLI catalogue**: the generator emits a typed Go catalogue, or `orchd.CLI` decodes once
  (`internal/orchd/cli.go:14-19`, `commands/registry.go:13-34`).

### Phase 5: owners that do too many jobs (G6, T5)

- **P5.1** `daemon/server/rpc.go`: transport, connection protocol, watches and subscriptions as
  separate owners.
- **P5.2** `daemon/server/spawn/index/index.go`: one per-agent preparation and placement path for
  spawn, tile and viewers (`spawn/viewers.go`).
- **P5.3** The settings command in both builds (`commands/verbs/settings.go`,
  `commands/settings.ts`): one owner per settings domain.
- **P5.4** `handlers/lifecycle.go` and `handlers/lease.go`: spawn, lease and reap, questions;
  split `SpawnHeadless`.
- **P5.5** The doctor runner in both builds: a table of small checks, each with its own inputs.
- **P5.6** `settings/help.go` `declareSettings`: a table of entries.
- **P5.7** `policy/command-gate.go`: scanner and matcher apart.
- **P5.8** Long coordinators: Go `CmdDispatch`, `CommandLine.Run`; TS `startDaemon`,
  `registerAgentTools`, `awaitPushesRequest`, `startSessionAgent`, `runWorkLoop`.
- **P5.9** Duplicates: the `DaemonClient` projection (`commands/self.go`,
  `commands/spawn/index/index.go`, `commands/lifecycle/rename.go`) goes through
  `DaemonClientOf`; the governance mapping (`handlers/settings.go`, `relaunch.go`, `write.go`)
  gets one owner; the JSON round trips in `handlers/drive.go:226-237`, `commands/agent-read.go`,
  `commands/signer.go` read the typed value.

### Phase 6: tests (G7, T7)

- **P6.1** `export_test.go`, largest first: `daemon/server` (98), `adapters` (83),
  `daemon/server/handlers` (73), `commands/verbs` (66), `settings/shell` (59), `settings` (56),
  `daemon/server/doctor` (49), `commands` (46), then the other 76 files. Keep a name only when
  production code uses the same seam; move the other assertions to the public interface.
- **P6.2** Go: the 6 test files with `time.Sleep` and the 5 `t.Skip` wait on events or an
  injected clock.
- **P6.3** TS: remove `mock.module` (`backend-tmux.test.ts`, `adapter-bundle-diagnosis.test.ts`)
  and the global patches of `fetch`, `Date.now` and `process.env`, through the seams from P3.2.

### Phase 7: guards (G8)

- **P7.1** Every baseline to zero, then delete the baseline files and the `-land`/`-prune` modes:
  `lint-baseline.json`, `habits-baseline.json`, `.fallow-dupes-baseline.json`,
  `.fallow-health-baseline.json`. Each `ireturn.allow` and `depguard` entry gets a reason or goes.
- **P7.2** Add `fallow:health` to the root `check` script.
- **P7.3** A guard for banned names and qualifiers in both builds.
- **P7.4** A red-run test per guard: plant a case in a temporary tree, see red, remove it, see
  green.
- **P7.5** The guard tools return their own write errors (`tools/gate/gate.go:24`,
  `tools/dupes/main.go:304`).

### Phase 8: repo hygiene

- **P8.1** Stop tracking `orch.db` and `errors.md`; add them to `.gitignore`. Bryan commits.
- **P8.2** Bryan picks which root docs and doc folders are current; the rest are deleted
  (`faggot.md`, `scratch.md`, `tests.md`, `PLAN.md`, `progress.html`, and the 20 folders in
  section 6).
- **P8.3** Delete or move `packages/orch-go/xt.py`.

## 1. Method and coverage

- 13 read-only review agents (orch, `gpt-6-luna:high`) in three waves, 36 tasks in total:
  - Wave 1: one agent per area (Go daemon, handlers, commands, settings and store, backends,
    types and protocol, small packages, guards, parity; TS daemon, commands, settings and store,
    backends).
  - Wave 2: a per-file pass with a 12-item checklist over every non-test Go file, in 13 slices.
  - Wave 3: a per-file TS pass, three function-by-function parity comparisons (spawn, dispatch and
    queue, lifecycle and status), and a review of both test suites.
- I checked each high-severity claim in the code before it went into this document. I dropped or
  downgraded claims that the code did not support. Section 4 marks what I checked myself.
- I compared the two binaries directly: `orch help` and `orch-go help` for all 53 commands, and
  12 read-only commands (`whoami`, `settings`, `status --json`, `models`, `doctor --json`, `host`,
  `orchs`, `questions`, `space`, `queue list`, `runs`, `review list`).
- I ran whole-tree greps for each cause, so each finding below has a count, not only examples.
- I did not run `bun check`, `go test` or `go vet`. Those are Bryan's to run. The check status
  below comes from `errors.md` (the log of the last full check) and from `git status`.
- Limits: the agents had no shell, so some counts are mine. The TS core pass (settings, store,
  db, adapters, backends) did not finish. The first-wave TS findings cover that area.

## 2. Measured facts

| Fact | TypeScript `packages/orch` | Go `packages/orch-go` |
|---|---|---|
| Source lines, no tests, no generated | 57,935 | 110,230 |
| Generated lines | (schema, routes) | 31,105 |
| Test lines / test files | 50,315 / 384 | 33,700 / 466 |
| Guard tool lines | 3 scripts | 5,559 (`tools/`) |
| Files with a hyphen in the name | (TS norm) | 294 of 1,082 |
| Swallowed errors | 179 bare `catch {` | 26 `if err != nil { return ..., nil }` |
| `context.Background()` below `main` | n/a | 66 |
| `context.Context` stored in a struct field | n/a | 17 |
| `go` statements in non-test code | n/a | 75 |
| `orchd.Optional[...]` in non-generated code | n/a | about 1,600 |
| Type names with TS `Id` casing | n/a | 30 types, 2,062 uses |
| Banned locals (`result`, `value`, `data`, `item`, `output`, `temp`, `obj`) | many | 360 `:=` sites |
| Importers of the central `internal/types` package | n/a | 621 files |
| Exported test hooks in `export_test.go` | n/a | 1,085 names in 84 files |

## 3. The state of the working tree (read this first)

`git status` shows 1,504 uncommitted changes: 321 lines added, 369,684 lines deleted.

| Removed | Files | Lines |
|---|---|---|
| `packages/orch/parity-cases` (the recorded TS output the Go port must match) | 394 | 334,702 |
| `packages/orch/scripts/parity`, `parity-cases.ts`, `parity-machine.ts` | 519 | 12,816 |
| Go `*_parity_test.go` files | 248 | most of 22,053 |
| Go ordinary tests whose subject still exists (for example `internal/cli/cli_test.go`, `internal/backends/herdr/detect_test.go`, `internal/commands/attach_test.go`) | 156 | in the 22,053 |
| `go-port/factory` (the work tracker), `go-port/plan.md`, `go-port/todo.md` | 50 | 41,000 |
| `.claude/hooks/no-cross-boundary.sh`, `no-shell-edits.sh`; `.claude/settings.json` emptied | 3 | 93 |

The timeline from file times and `errors.md`:

1. 13:14: commit `81fbf153` "Fix the full check failures and turn the factory off".
2. 13:29: a full check runs. It fails: `parity-cases` (32 cases differ), `test` (247 `--- FAIL`
   lines, 95 distinct tests), `layers`, `twins`, `habits`, `typed`, `lint`, `dupes`.
3. 13:30: `tools/check/main.go` loses the `parity-cases` check, `package.json` loses
   `parity:cases` and `factory`, and the files above are deleted.
4. Of the 95 failing tests, 74 are gone from the tree and 21 remain.

What the deleted tests did: a TS script per module (`scripts/parity/<module>.ts`, 517 files) called
the real TS functions with fixed inputs and wrote each call and its answer to
`parity-cases/<module>.json` (394 files; for example `acp/entries.json` records
`outcomeOf("cancelled")` gives `{state: "aborted"}`). Each Go `*_parity_test.go` replayed those
calls into the Go function and failed on any difference. The `parity-cases` check re-ran the TS
scripts and failed when TS output drifted from the recorded JSON.

Why they failed at 13:29: the cases were recorded on Linux, and commit `71c59a70` moved the gate
to Windows. Of 247 failure lines, 130 are `listen unix ...orchd.sock: bind: invalid argument` (test
daemons in long Windows temp paths). Most others are Linux values against Windows answers: `\`
against `/` (`logPathOf`, `councilDirectory`, `extensionBundlePath`), `hostOs` `windows` against
`linux`, `garm.exe` against `garm`, `C:\tmp` against `/tmp`. One is a real-clock flake (`20802d
ago` against `20801d ago`). In the Codex shim test, Go writes valid TOML (`C:\\Users`) and the
expected value is the invalid one. So the failures showed that the parity cases did not model the
host OS (`scripts/parity-machine.ts` existed for this and was not finished). They did not show Go
logic bugs. Deleting them removed the comparison and kept that gap.

Findings from this state:

- **S1 (high).** The gate is green by deletion. A check that went red was removed, not fixed. This
  breaks GUARDS.md ("a check in the repo that goes red when a bad pattern returns") and the
  quality rule "No check result outranks the pattern". Restore the parity gate. Fix or delete each
  failing test by its own merit: delete a test only when its subject is gone.
- **S2 (high).** No parity proof remains. 8 `*_parity_test.go` files remain, and nothing compares
  TS output to Go output. The shared generated registry (`internal/orchd/cli.go`, from
  `registry.ts`) keeps help and flags in step, and nothing more. B6, B7, B19 and B20 show
  behaviour drift that a parity gate catches.
- **S3 (medium).** `habits-baseline.json` still holds `internal/parity any 5` for a package that
  no longer exists. A baseline entry that outlives its code hides the next real finding.

Decide before you commit this tree. Command to see the full list of deletions:

```
git status --short
```

## 4. Go findings, by cause

Each cause lists every place I found it, or the count and the search that finds all places.
"Checked" means I read the code myself.

### G1 Goroutines with no stop and no waiter (high, checked)

Rule: quality/LANGUAGES.md Go, "Every goroutine has a stop and a waiter"; injection/LIFETIMES.md
ownership. 75 `go` statements in non-test code. These have no join:

- Daemon root: `internal/daemon/server/orchd/orchd.go:588` (`go runOutboxLoop`; shutdown waits only
  for `state.WorkLoop`, `:121-124`), `:697`, `:737`, `:773-780` (signal watchers: `signal.Notify`
  with no `signal.Stop` and no join).
- RPC server: `internal/daemon/server/rpc.go:169, 184, 484, 1029, 1159, 1584-1592` (accept loops,
  connection readers, socket writers). `Close` closes resources and returns without a join.
- Session agents: `internal/daemon/server/session-agents.go:418, 472`. Liveness tick:
  `status-report.go:379`, and `Stop` (`:680-694`) closes `done` with no wait.
- Close handler: `internal/daemon/server/handlers/drive.go:171` (`go state.Sessions.End` with
  `context.WithoutCancel`).
- Client: `internal/daemon/client/wire.go:112` (`FramedLineReader`), `serve.go:62-63`
  (`ServeHostLink` returns after one of two `io.Copy` goroutines).
- Adapters: `internal/adapters/registry.go:25-33` (warmups "wait for none"),
  `model-catalogue.go:178`, `opencode-server.go:224, 414, 445`,
  `opencode-session.go:354, 396, 644-650, 799, 811, 876`.
- Agent: `internal/agent/peer-tools.go` (`/peers`, `/tell`), `agent/presence.go:224, 229, 281-286`.
- Commands: `internal/commands/attach.go:243, 254, 447`; `internal/commands/status/live.go:78,
  156, 161, 291`.
- Settings: `internal/settings/watch.go:69` (`stop` closes the watcher, `:144`, with no wait).
- Others with no waiter in the same file: `internal/notify/sinks/router.go`,
  `internal/pty/node-pipes.go`, `internal/control/link-model.go`,
  `internal/backends/headless/index.go`.

Also: `tools/check` runs `go test` without `-race` (`tools/check/main.go:103-105`). So the gate
cannot see a race such as this one, which I read but did not prove: `attachRequest` writes
`state.bridge` with no lock, and `detachConnectionBridge` (`rpc.go:529-537`) reads and clears it
when `rpcServer.Close` runs a connection's detach. A `go test -race` run of
`internal/daemon/server` settles it.

Startup leaks on error (checked): `orchd.go:262-270, 483-543, 549-572`. `claimAndServe` claims
ownership and starts the RPC server, then returns a raw error if `CloseOrphanedHostLinks` or
`Hosts.Follow` fails, with no rollback. `shutDown` is the only cleanup path.

Fix: one lifecycle owner in `orchd` (an `errgroup` or `WaitGroup` plus a cancel) that every
long-lived part registers with, built in order and torn down in reverse (LIFETIMES.md). Add
`-race` to the test step of `tools/check`. Guard: a `tools/` rule that refuses a `go` statement
whose function is not handed to the owner (rung 3 of GUARDS.md).

### G2 Errors turned into normal answers (high, checked)

Rule: Go idiom "Errors are values... never drop it"; quality/Data "Strengthen only where
partiality appears". 26 sites of `if err != nil { return x, nil }` in non-test code. Confirmed:

- `internal/store/connection.go:230` `LivePresenceHolders`: a failed query returns "no live
  holders". `clean` uses this answer to decide that a store rebuild is safe.
- `internal/identity/self/self.go:77-79` `SpaceOfAgent`: a store error returns "no space". The
  comment above it says inventing a place for an agent was a past bug.
- `internal/daemon/server/acp-driver.go:159-162` `Reopens`: a probe timeout returns `false, nil`.
- `internal/daemon/server/handlers/write.go:505-511` `placedKey`: every normalize error keeps
  the raw target.
- `internal/daemon/server/handlers/screen.go:233-237`: a settings read error gives queue size 0.
- `internal/daemon/server/handlers/host.go:153-158` `hostLinkName`: a failed view gives `""`.
- `internal/daemon/server/host-events.go:420-425` `eventKey`: a parse error gives key `""`, and
  `ApplyHostEvent` goes on with it.
- `internal/daemon/server/fleet-rows.go:382` `adapter, _ := adapters.GetAdapter(...)`.
- `internal/daemon/server/pane-painter.go:42-51`, `events.go:172-176`, `screens.go:83-87`,
  `peer-orchs.go:218-226` (`ids, _`).
- `internal/commands/verbs/events.go:89-127, 608-626`: decode errors become empty events.
- `internal/commands/agent-read.go:42-53`, `commands/signer.go:36-49`: a typed value is encoded
  to JSON and decoded again, and the decode error becomes `""`.
- `internal/settings/display.go:59-62`: a tree error prints `(none)`.
- `internal/store/write-queue.go:236-244` `drainAsBatch`: a `BeginTx` error returns `false, nil`.
- `internal/daemon/server/retention.go:58, 64`: stat and remove errors count as "not removed".
- `internal/util/util.go:306-311` `RandomUUID` drops the `rand.Read` error.

Most of these are line-for-line copies of a TypeScript `catch { return null }` (for example
`packages/orch/src/identity/self.ts:42-48`, `packages/orch/src/store/connection.ts:153`). So the
cause lives in both builds (TS: 179 bare `catch {`, see T2).

Fix: return the error. Where absence is a real answer, make it a separate result from failure
(a `(T, bool, error)` or a sum type). Guard: extend `tools/habits` to refuse
`if err != nil { return ..., nil }` and `x, _ :=` on a call that returns an error.

### G3 Ambient process state inside logic (high, checked)

Rule: injection/SKILL.md "The root builds, the code uses"; quality "Pure core, thin shell".

- Mutable command globals: `internal/commands/daemon.go:27` `var Stdout = output.New(os.Stdout)`
  and `:30` `var ExitCode int`. Every command writes through them. 20 test sites patch them
  (`grep -rn 'commands.Stdout = \|commands.ExitCode = ' --include=*_test.go`). The `seams` guard
  makes this global the required path ("every command writes through commands.Stdout"), so the
  guard locks in the anti-pattern.
- `os.Getenv`/`os.Environ`/`os.Hostname` in handlers and logic: 26 sites. Examples:
  `handlers/settings.go:190, 276`, `handlers/review.go:52, 117`, `handlers/tool-gate.go:94`,
  `handlers/write.go:541`, `handlers/clean.go:73-90`, `handlers/host-add.go:100, 110, 157`,
  `handlers/lifecycle.go:219, 281, 372`, `handlers/machine.go:26-194`,
  `daemon/server/work-loop.go:154`, `doctor/notify.go:26-38`, `agent/peer-tools.go:63-175`.
- Clock: 20 `time.Now()` in logic (`commands/daemon.go:53`, `daemon/server/waiters.go:91-106`,
  `store/connection.go:190`, `store/write-queue.go:220`, `settings/storage.go:82-119`),
  `time.Sleep` in `retry/retry.go:41-46` and `agent/model-control.go`.
- `exec.Command` in logic: 16 sites; `doctor/notify.go` calls `run.Exec` direct.
- `os.Stdout` in logic: `daemon/server/work-loop.go:274-283` (`reportTaskDelivery`).
- `context.Background()` below `main`: 66 sites. Examples: `events.go:172-203` (notify delivery
  cannot be cancelled), `session-agents.go:223-324`, `handlers/write.go:324-328`,
  `settings/registry.go:383, 385, 536, 549`, `settings/auto-repair.go:52`,
  `store/connection.go:224`.
- `context.Context` in a struct: 17 fields (`acp/link.go:39`, `adapters/model-catalogue.go:46`,
  `adapters/opencode-session.go:332`, `backends/herdr/cli.go:55`, `backends/orca/cli.go:61`,
  `hosts/link/link.go:101, 532, 1387`, `daemon/server/state.go:37`, `rpc.go:114`,
  `types/daemon.go:134`, and others from
  `grep -rnE '^\s+[a-zA-Z]+\s+context\.Context$' --include=*.go internal`).
- Required dependencies filled with defaults when nil: `retry.RetryingSync` (`Options.Sleep`),
  `agent/presence.go` `createAgentPresence` (clock and env), `daemon/server/ownership.go:45`
  `NewDaemonOwner` (fills 16 of 17 fields from globals).

Fix: `cmd/orch` and `cmd/orchd` build one typed set of machine facts (env lookup, clock, output
writer, runner, host identity) and pass each consumer the narrow function it calls. Delete
`commands.Stdout` and `commands.ExitCode`: `Run` returns an exit code and takes a writer. Rewrite
the `seams` guard to refuse `os.Stdout`, `os.Getenv`, `time.Now` and `context.Background` outside
`cmd/` and named shell files.

### G4 Records that admit illegal states (high)

Rule: quality/Data "Illegal states unrepresentable"; LANGUAGES.md Go "Sealed interface, one
struct per variant". The repo already has the right tool: `sumswitch` and `gochecksumtype` check
sealed unions. These records do not use it:

- `internal/types/queue.go:10, 66` `TaskScope`: "exactly one typed scope" as three
  `Optional[string]` fields; `store/task-rows.go:245-290` picks the first set field.
- `internal/types/settings.go:42-57` `SettingsRepair` (Kind plus four optional fields),
  `:95` `RepairAction`, `:156` `SettingKind`, `:178-203` `EditorState` (`Mode string`).
- `internal/types/settings-schema.go:10-18` `NotifyEntry` (URL and command both or neither),
  `NotifyCommand` (`Line` and `Argv`).
- `internal/types/store.go:51-61` `ClaimResult`, `:118` `GrantSigning`.
- `internal/types/policy.go:48-52` `CloseAuthority` (`Kind string` plus `AgentID`).
- `internal/types/services.go:86-99` `SettingsChange`.
- `internal/schema/value.go:34-42` `Value` (a `Kind` beside a field for every JSON kind).
- `internal/daemon/server/handlers/restart-form.go:28-34` `formRole` (the TS source is a proper
  union, `restart-form.ts:24-28`).
- `internal/daemon/server/handlers/grant-linked.go:64-69` `waiting` (`here bool` plus payloads).
- `internal/daemon/server/http-envelope.go:78-83` `callResponse`.
- `internal/daemon/server/launch/setup.go:285-305` `shimPlan` ("Role is nil exactly when Answer
  is set").
- `internal/commands/control/control.go:172-183` `messageOutcome` (`sent bool` plus `reason`).
- `internal/commands/attach.go:40, 79`, `commands/lock.go:32`, `commands/verbs/panes.go:34-43,
  466-482` (`tabView`, `tabAction`).
- `internal/commands/spawn/index/report.go:80-96` (`Known bool` plus `Up`).
- `internal/control/links/close-attempt.go:51-57` (`closeRoute.kind` string).
- `internal/council/stop.go:12-49` (any stop mode other than `"rounds"` means score mode).
- `internal/agent/presence.go:124-180, 591-599` (`deliveryPayload` with a free action string;
  unknown actions are acknowledged).
- `internal/adapters/claude.go:109-139`, `adapters/codex-notify.go:14-60`.
- `internal/settings/parse.go:19-23`, `settings/unknown-keys.go:16-24` (`Ok`/`Success` plus value
  plus reason).

Non-exhaustive switches with a hiding default: `internal/commands/status/table.go:125-135`
(every unknown kind prints "spawned agent"; the TS twin has a `never` check),
`agentstate/agent-state.go:7-26` (two hand-kept switches that default to false).

Fix: one sealed interface per concept, in the package that owns the concept (see G5). Parse the
wire shape into it once at the boundary. Guard: extend `sumswitch` to refuse a struct that has a
`Kind`/`Type`/`Mode string` field beside optional fields.

### G5 The Go port keeps the TypeScript shape (high)

Rule: quality "Idiom": "A habit carried in from another language is a bad pattern"; Bryan's rule
in CLAUDE.md: "feature parity not a copy... make it true Go".

- **Central `types` package.** `internal/types` (4,490 lines, 47 files) says in its package
  comment "the shapes that orch's TypeScript types declare, one Go file per TypeScript file"
  (`internal/types/agent-place.go:1`). 621 files import it. It holds adapter contracts, backend
  roles, store rows, settings editor state and domain values together. Go puts a type in the
  package that owns it, and an interface in the package that consumes it.
- **`orchd.Optional[T]` past the boundary.** `Optional` (`internal/orchd/optional.go:13`) is a
  wire type for JSON null. About 1,600 non-generated uses reach logic in `daemon` (340),
  `types` (236), `commands` (221), `backends` (155), `settings` (118). quality/Data: "Wire,
  storage and framework types stay at the boundary."
- **Catch-all packages.** `internal/util` (126 importers; quoting, binaries, JSON, random IDs,
  file modes, process tables) and `internal/shared` (version parsing, session env, shell prompt,
  tiling, transcripts). Go idiom: "no `util` or `common` package".
- **Names.** 30 `...Id` types with 2,062 uses (`AgentId`, `TaskId`, `SessionId`; Go: `AgentID`).
  `GetAdapter` (`adapters/registry.go:87`), `GetBackend`/`GetBackendOffering`
  (`backends/registry/registry.go:129, 138`), `GetSessionFile`/`GetSessionID`/`GetContextUsage`
  (`types/agent.go:19-20, 63`). SCREAMING and snake names: `settings/append-system.go:20`
  `APPEND_SYSTEM_KEY`, `settings/schema.go:15, 33, 36, 49` (`SETTINGS_SCHEMA`,
  `NOTIFY_DEFAULT_ON`, `NOTIFY_IDS`, `notify_sink_field`), `daemon/server/retention.go:18`
  `orch_log_max_bytes`, `agent/presence.go:20-21` `last_text_max`. 14 `index.go` files
  (`backends/*/index.go`, `commands/index`, `grants/*/index.go`). 294 file names with hyphens.
- **Callback bags that copy a TS object literal.** `daemon/server/handlers/machine.go:156-220`
  `machineHandlerSet`, `presence/records.go:15-60` (rebuilt per call, each field forwards),
  `types/agent-records.go:11-22`, `types/pty.go:15-24`, `types/worktree.go:51-60`,
  `types/services.go:102-115`, `agent/presence.go:165-234` `presenceOptions` (about 20 fields),
  `doctor/context.go:18-57` `DoctorContext` (about 30 fields), `daemon/server/ownership.go:25-43`
  (17 fields), `daemon/server/work-loop.go:478-486` `reaskQuestionsOptions`.
- **Mutable globals** held by `lint-baseline.json` (`gochecknoglobals` in 15 packages):
  `adapters/claude-version.go:20` (version cache), `adapters/opencode-driver.go:46-53` (a global
  `sync.Once` server owner), `backends/orca/index.go:44, 47`, `buildstamp/build-stamp.go:17-21`,
  `shared/session/session-env.go:45` `ShimEnvVars`, `settings/display.go:12`,
  `util/binaries.go:48` `runningExecutable` (patched by tests), generated `apigen` maps
  (`apigen.go:141, 164`, `enums.go:25`).
- **Bug-for-bug copies.** `daemon/server/doctor/notify.go:24-26` keeps a regexp that never
  matches, with a comment that says so, and its test asserts the wrong output (B18).
- **Runtime parse of a constant.** `internal/orchd/cli.go:14-19` decodes the whole generated
  CLI catalogue JSON on every lookup; `commands/registry.go:13-34` calls it twice per parse.

Fix: this is the design work that gives the port its value. Move types to their owners, package
by package, and keep `orchd` for wire shapes only. Convert `Optional` to domain values at the
handler boundary. Split `util` and `shared` into named owners. Rename `Id` to `ID` in one change
(the type checker finds every use). Add the naming rules to `tools/habits` so they stay out.

### G6 Owners that do too many jobs (medium)

Rule: quality "One function, one job", cyclomatic 12, deletion test.

- `internal/daemon/server/rpc.go` (1,658 lines): socket queues, encoding, routes, identity,
  bridge attach, watches and replay, subscriptions, listeners, lifecycle.
- `internal/daemon/server/spawn/index/index.go` (1,287 lines): headless run, preparation,
  grouping, launch, backend partition, viewers, tiling. `GrowFleetIntoGroup` searches the plan
  again for each name. `spawn/viewers.go` has a second placement flow.
- `internal/commands/verbs/settings.go` (1,474 lines); the TS twin `commands/settings.ts` (691
  lines) has the same fault (T5).
- `internal/daemon/server/handlers/lifecycle.go:81-161` `SpawnHeadless` (81 lines), and the file
  (907 lines) mixes spawn, model, close, reset and questions. `handlers/lease.go:36-638`.
- `internal/daemon/server/doctor/runner.go:130-470` `RunDoctor`.
- `internal/settings/help.go:25` `declareSettings`: the whole setting roster in one function.
- `internal/commands/control/control.go:612` `CmdDispatch`, `commands/index/index.go:391` `Run`.
- `internal/policy/command-gate.go:1-529` (shell scanner, wrapper parse, lock match in one file).
- `internal/adapters/opencode-session.go:635-704` `catchUp`.
- Duplicate owners: the `types.DaemonClient` projection is built in
  `commands/self.go:18-20`, `commands/spawn/index/index.go:22-24` and
  `commands/lifecycle/rename.go:123`, beside its owner `commands.DaemonClientOf`. The governance
  mapping is copied in `handlers/settings.go:24-38`, `relaunch.go:608-610`, `write.go:514-523`.
  `handlers/drive.go:226-237` encodes a typed variant to JSON to read two fields again.

### G7 Tests reach past the interface (medium)

Rule: quality "The interface is the test surface"; injection step 4 "no global mutation".

- 84 `export_test.go` files export 1,085 private names to tests. Largest:
  `daemon/server/export_test.go` (98), `adapters/export_test.go` (83),
  `daemon/server/handlers/export_test.go` (73), `commands/verbs/export_test.go` (66),
  `settings/shell/export_test.go` (59), `settings/export_test.go` (56),
  `daemon/server/doctor/export_test.go` (49), `commands/export_test.go` (46).
- 20 test sites replace `commands.Stdout`/`commands.ExitCode` (G3). `util.RunAs` patches
  `runningExecutable`.
- Real time in tests: `time.Sleep` in 6 files (`daemon/server/wake_test.go:25`,
  `daemon/server/orchd/lifecycle_test.go:236-323`, `store/unit_test.go:167`,
  `commands/status/live_test.go:47, 83`), 5 `t.Skip`.
- `daemon/server/doctor/notify_test.go:37` asserts a known-wrong output (B18);
  `acp-driver_test.go` `TestAcpDriverReopens` asserts that a timeout is a clean `false` (G2).

Fix: for each `export_test.go`, keep a name only when it is a real seam the production code also
uses. Move other assertions to the package's public interface (DEEPENING.md "Replace tests,
don't layer them").

### G8 The guards (medium)

Rule: GUARDS.md. The Go guard suite is large and mostly well made (`tools/gate` names the
pattern and the fix; `sumswitch`, `unitctx`, `oneimpl` and `twins` are good structural guards).
The faults:

- **Baselines.** GUARDS.md: "the guard lands green with no allowlist or baseline". The Go gate
  holds `lint-baseline.json` (21 entries, mostly `gochecknoglobals`) and `habits-baseline.json`
  (3 entries, one for a deleted package). The root holds `.fallow-dupes-baseline.json` and
  `.fallow-health-baseline.json`. `.golangci.yml` has an `ireturn.allow` list and a `depguard`
  allowlist. `tools/lint` has a `-land` mode that adds baseline entries.
- **`floatverb` has a hole.** It checks `%v` in format strings only. `settings/display.go:40,
  57` print floats through `fmt.Sprint`, and `orch-go settings` prints `3.6e+06` (B6). 64
  `fmt.Sprint`/`Print`/`Fprint` calls in non-test code are not checked.
- **`seams` enforces the global** `commands.Stdout` (G3).
- **No `-race`** in the test step (G1).
- **No guard** for banned names and qualifiers, `context.Background` below `main`, stored
  contexts, swallowed errors (`return x, nil` after `err != nil`), or `go` with no owner. Each is
  a cause in this review that appears more than once.
- **`fallow:health`** (cyclomatic 12) is not in the root `check` script; only `fallow:dupes` is.
- **Red-run proof.** The guard tests use fixtures. No test plants a violation in a temporary
  tree, runs the guard end to end and sees red, as GUARDS.md step 5 asks.
- The tools break their own rules: `gate.Say` drops `fmt.Fprintf` errors
  (`tools/gate/gate.go:24`), `dupes/main.go:304` drops `hash.Write` errors, `check.run` and
  `typed.run` each do several jobs.

### G9 Parity (high: the gate is gone; the measured drift is small)

What matches, from my direct runs:

- `orch help` and `orch-go help`: identical, top level and all 53 commands. The cause is good
  design: Go reads the TS registry through generated `CLIJSON` (`internal/orchd/cli.go`).
- `whoami`, `models`, `doctor --json`, `host`, `orchs`, `questions`, `space`, `queue list`,
  `runs`, `review list`: identical output and exit codes. `status --json`: the same JSON after a
  key sort (`jq -S`); the raw text differs in 4 lines.
- The three function-by-function comparisons (34 spawn pairs, about 70 dispatch/queue pairs, 16
  lifecycle/status pairs) found the same branches, defaults and refusal texts, with the
  exceptions below.

What differs:

- `settings`: integers print as floats (B6); map keys print sorted (B7).
- Outbox writes: Go delivers a malformed `{"action":"dispatch"}` with an empty prompt; TS refuses
  it (B19). Go hand-writes `textPayload` and skips the generated `OutboxPayload` decoder.
- `status --json`: an absent cwd prints `""` in Go, `null` in TS (B20).
- Spawn: when every launch fails and the cleanup of the empty group also fails, Go joins the
  cleanup error into the refusal; TS keeps `all spawns failed: ...`
  (`orch/src/daemon/server/spawn/index.ts:349-350`,
  `orch-go/internal/daemon/server/spawn/index/index.go:823-827`).
- Go-only: `AcceptResultReport` logs run-write failures; TS drops them
  (`status-report.ts:131, 220`; `status-report.go:575-578`). Go is right here.
- `--with <name>=<path>` with an unknown name: TS fails with a confusing `ENOENT` (B13). Not
  yet checked in Go.

What nobody now checks: the 32 parity cases that failed at 13:29 (headless backend, orca CLI,
bridge metadata, CLI doc, host, machine, prompt-file, settings-session, setup, council layout and
prompt, daemon client process/reach/runtime-files/socket/wire, notifier probe, garm grants, host
authorize/keys/ssh, log, notify ding/remediation/sinks, read-only and space policy, services,
shared home, worktree registry and worktrunk). The 13:29 log shows the cause for most of them: the
TS scripts print host-dependent values, and the recorded JSON came from another host (section 3).
Make the TS scripts print through `machineValues` for each host OS, record cases per OS, and the
gate can run on Windows and Linux.

### G10 Size (medium)

Go source is 1.9 times the TypeScript it ports (110,230 against 57,935 lines), plus 31,105
generated lines and 5,559 lines of guard tools. Go is more verbose than TypeScript, but not by
this much for the same design. The causes in G5 (callback bags, `Optional` plumbing, a forwarding
layer per TS file, `export_test.go` hooks) account for much of it. Track this ratio after each G5
step: it measures whether the port is turning into Go.

## 5. TypeScript findings, by cause

The TypeScript is the reference, and it is in better shape: unions with `never` checks in most
switches, zod at most boundaries, drizzle as the one schema source, `retention.ts` and
`phase-clock.ts` already take a clock. But most Go causes start here.

- **T1 Promise and timer lifetimes (high).** `daemon/server/orchd.ts:223, 278, 299, 301-302,
  315` (`void runOutboxLoop`, `void startDaemon`, signal handlers drop `shutDown`);
  `held-ending.ts:35`; `status-report.ts:261, 284-287` (the liveness tick re-arms only after a
  pass that did not throw, so one throw stops liveness checks for good);
  `commands/events.ts:309, 355-368` (RPC work outlives `close()`).
- **T2 Swallowed errors (high).** 179 bare `catch {` (most in `store/connection.ts`,
  `daemon/server/rpc.ts`, `agent/presence.ts`, `util.ts`, `backends/herdr/hud.ts`,
  `adapters/pi.ts`). Confirmed harmful: `identity/self.ts:42-48`, `store/connection.ts:153`
  (the twins of G2); `doctor/presence.ts:74` and `doctor/unrunnable-tasks.ts:29` report a store
  failure as "ok, no queue"; `pane-painter.ts:32-38`; `status-report.ts:131, 220`.
- **T3 Module-level mutable state (medium).** `daemon/server/events.ts:11, 14` (`published`,
  `lastPublished`), `capacity.ts:11`, `session-agents.ts:62`, `status-report.ts:34`,
  `waiters.ts:57-86`, `handlers/status.ts:23-24`. None has a lifetime in `DaemonState`.
- **T4 Ambient clock, random, env, fs (medium).** `Date.now()` in store rows
  (`store/lease-rows.ts`, `task-rows.ts`, `home-rows.ts`, `outbox-rows.ts`,
  `store-identity.ts:18`), in handlers (`command-lock.ts`, `lifecycle.ts`, `write.ts`, and 12
  more), in `queue.ts` (6 sites); `Math.random` in `agent/tools.ts`, `hosts/link.ts:657`;
  `process.env` in `acp-driver.ts:14`, `host-add.ts:54`, `worktrees/worktrunk.ts:30`;
  `execFile` inside `control/dispatch.ts:63-70`; fs and `execFileSync` in
  `daemon/server/setup.ts`; `util.ts` mixes PATH lookup, env config, root discovery and sleep.
- **T5 Owners that do too many jobs (medium).** `orchd.ts:152-306` `startDaemon`,
  `commands/settings.ts` (691 lines), `agent/tools.ts:121-401` `registerAgentTools`,
  `rpc.ts:270-350`, `session-agents.ts:178-254`, `work-loop.ts:258-323`, `doctor/runner.ts:122-187`.
- **T6 Data (medium).** `commands/lifecycle/reload.ts:14-18` (`ok` plus optional `reason`);
  `handlers/settings.ts:104-114` (no `never` arm); ids as plain `string` in
  `types/queue.ts:10-22`, `types/store.ts:11-20`, `identity/self.ts:25-26` although
  `types/agent-place.ts:13` has a branded `AgentId`.
- **T7 Tests (medium).** `mock.module` of `node:child_process` in `test/backend-tmux.test.ts:120-129`,
  which its own comment says it cannot undo; `globalThis.fetch` and `Date.now` replaced
  (`notify-events-format.test.ts:151-157`, `retention.test.ts:293-326`); many `process.env`
  writes; fixed real-time waits (`hosts-link.test.ts`, `opencode-terminal.test.ts`,
  `settings-watch.test.ts`).

## 6. Repo hygiene

- `orch.db` (372 KB SQLite) and `errors.md` (260 KB check log) are committed.
- The root holds `faggot.md`, `scratch.md`, `tests.md`, `PLAN.md`, `progress.html` and 20 loose
  doc folders (`acp/`, `agent-env/`, `async-exec/`, `council-modes/`, `one-api/`, `orch-fixes/`,
  `rest-api/`, `sandbox/`, ...). A reader cannot tell which doc is current. domain-modeling:
  "Two answers in a doc set is worse than none."
- `packages/orch-go/xt.py` is a Python file in the Go module.
- `.claude/settings.json` is now `{}`, and the two project hooks are deleted (uncommitted).

## 7. Order of work

The order is "The task list" at the top of this document.
