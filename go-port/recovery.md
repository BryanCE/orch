# Go port: the run to a clean tree that runs

Goal: `bun check` passes on Windows, the Go orch runs, and `todo.md` states the tree. Then Chunk 1 and Chunk 2 in `todo.md` run.

Every item runs by "How work runs" in `go-port/todo.md`. Read it before the first edit of each item.

`bun check` is the one check. Run it through PowerShell 7, as Rule 0.1 in `CLAUDE.md` says. Its Go part ends with a line that starts `check NEXT:`, and that line names the check to work.

The stage to work is the first one below with an open box. Tick a box when the check prints what the box says.

## Rules of this run

- **Caller follows callee.** The signature a function has now is the truth. Change the code that calls it.
- **A test follows the code, except on behaviour.** A test that fails on a renamed name or a changed constructor changes to fit the code. A test that fails on an assertion keeps its assertion, and the code changes. A parity test and its case file are the truth.
- **Frozen files.** `*.gen.go`, `.golangci.yml` and `tools/` stay as they are. A `*-baseline.json` changes only through a command that `bun check` prints, and the two land commands in stage 3. A parity case file changes only in stage 2, through Bryan's `bun run parity:cases`.
- **A pattern that says a line stays means the line stays.** When such a line is a new finding, give it the shape it has at `1f6ebd3a` (`git show 1f6ebd3a:<path>`).
- **The code carries** no `//nolint`, no new `any`, no new type assertion, no `t.Skip`, no new pointer field.
- **Other sessions edit this tree.** Read a file again before each edit.
- `TestOrchdRunsAHeadlessAgent` fails at random. Run `bun check` one more time. A second failure goes under Open.

## Stage 1. Panics, and failures with no known cause

96 Go tests fail in 35 packages. This stage holds 20 of them, the tests the two panics hide, and the TypeScript failures.

| Cause | Members | Point of the fix |
|---|---|---|
| C1. `panic: close of nil channel` | `TestProjectSettingsWithoutAgentRow` in `internal/daemon/server`, `TestCheckExtensionStalenessParity` in `server/doctor`, `TestCleanParity` in `server/handlers`, `TestProcessPlaceParity` in `internal/processplace` | The constructor that leaves the channel unset |
| C2. `panic: nil pointer dereference` | Package `internal/daemon/server/orchd`, `TestProjectFileReadPaths` in `internal/settings`, `TestRunInlineRedrawsInPlaceAndLeavesTheAnswer` in `internal/tui` | Where each nil value is built |
| C3. `TestAfterReplyRunsWhenItsRecordRuns` | `internal/daemon/server/rpc_test.go:44`: after `record.run()`, `record.written()` is not nil. C1 hides this test. | `afterReplyRecord` clears its work when it runs |
| C4. `TestHeldCapacityParity` | `internal/daemon/server`: TypeScript counts `membersBySpace.lead.null = 1`, Go returns an empty `membersBySpace`. C1 hides this test. | The presence book that the capacity cache reads, `NewBook` |
| C5. A value differs, cause not read | The 14 tests below | Read each one first. Each cause found becomes its own line in this table. |
| T1. Lint | `packages/orch/scripts/parity/process-place.ts:48`: `localPlace` has no use | That line |
| T2. `bridge-client.test.ts` | Two tests: orchd answers `attach` with a key `ok` that the result schema refuses, at `packages/orch/src/protocol/methods.ts:559` | The `attach` answer or its schema, whichever the protocol source states |

C5 members: `TestClaudeVersionWithFakeRunner` (`internal/adapters`), `TestTwoAgentsOneReachedAndOneNotCountsTheOne` (`commands/spawn/index`), `TestFormatHostsTableParity` (`commands/verbs`), `TestPromptParity` (`internal/council`), `TestReachParity` (`daemon/client`), `TestProbeNotifiersParity` (`daemon/server`), `TestBinaryAndInstallPathHelpers` (`server/doctor`), `TestGarmIndexParity` (`grants/garm`), `TestAuthorizeParity` and `TestSshParity` (`internal/hosts`), `TestDaemonServicesOfParity` (`internal/services`), `TestTaskRowsParity` (`internal/store`), `TestWorktreeProviderParity` and `TestWorktrunkWorktreesParity` (`internal/worktrees`).

- [ ] No Go test panics.
- [ ] Each Go test that still fails is a member of a stage 2 cause.
- [ ] `check:orch` prints no lint error.
- [ ] Bryan pastes a full `bun test` run in `tests.md`. Each failure in it is a cause in this table, and each cause is fixed.

## Stage 2. Windows

About 76 Go tests fail only on Windows, from four causes. The 32 parity case files that differ come from the same causes on the TypeScript side.

This stage opens with one message to Bryan that gives one shape for each cause. No edit comes before his answer.

| Cause | Members |
|---|---|
| W1. The stub orchd cannot open its socket: `orchd.sock: bind: invalid argument` | 39 tests in `internal/commands` and the packages below it |
| W2. Go prints `\` and the case file holds `/` | About 22 parity tests |
| W3. A host fact differs: `garm.exe`, `hostOs` is `windows`, `powershell.exe`, `cmd.exe`, `orca` | About 8 parity tests |
| W4. A test needs `sleep`, `/bin/sh`, `/dev/null`, a symlink, or a delete of an open file | 7 tests |
| W5. 32 parity case files differ from what their scripts print | `check:parity-cases` lists them. Name the cause of each file before Bryan runs `bun run parity:cases`. |

- [ ] Bryan answers the shape of each cause.
- [ ] `check NEXT:` no longer names `test`.
- [ ] `check:parity-cases` passes.

## Stage 3. Guards

Six guards hold new findings: `lint` 260 lines, `typed` 197, `habits` 44, `twins` 41, `dupes` 18, `layers` 4. Work the guard that `check NEXT:` names. An item is one guard in one package.

- A guard line that says `run <command>` gives the exact command to run. Run it.
- Two linters hold no baseline line: `cyclop` and `depguard`. When the lint guard names them, run `go -C packages/orch-go run ./tools/lint -land cyclop` and `go -C packages/orch-go run ./tools/lint -land depguard`, one time each.

- [ ] `bun check` passes.

## Stage 4. The Go orch runs

- [ ] Bryan runs `bun run build:orch:dev`, and it ends with orchd started on the new code.
- [ ] Bryan names the commands that prove the Go orch runs and pastes their output. Each failure in it is a cause, and each cause is fixed.

## Stage 5. `todo.md` states the tree

- [ ] The "Left now" column holds the numbers the last `bun check` printed.
- [ ] Chunk 1 lists the twins in `twins-baseline.json` and nothing else. The lists "Stays hand-written" and "Waits for another chunk" name only types that exist in `internal/types`.
- [ ] "Not discussed yet" holds these open items, each with its count: functions that hold a table (a `switch` lookup, a visitor, a zero-argument return); `DaemonState` and its field count; test names that `export_test.go` hands out.
- [ ] Every line under Open below is an item in `todo.md`.
- [ ] `go-port/W1-lint.md` to `go-port/W6-oneimpl.md`, `go-port/getters.txt` and this file are deleted with `rm`.

Then Chunk 1 and Chunk 2 in `todo.md` run by the same loop. Chunk 3 waits for Bryan's pattern.

## Ledger

One line per item, written before its first edit.

| Item | Files | Failures before | Failures after | Reviewer |
|---|---|---|---|---|

## Open

