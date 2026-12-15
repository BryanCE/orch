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
| C1. `panic: close of nil channel` | `TestProjectSettingsWithoutAgentRow` in `internal/daemon/server`, `TestCheckExtensionStalenessParity` in `server/doctor`, `TestCleanParity` in `server/handlers`, `TestProcessPlaceParity` in `internal/processplace` | Each test closes the store that `storetest.Handle` closes again when the test ends. The helper owns the close: each test drops its own `Close`. |
| C2. `panic: nil pointer dereference` | Package `internal/daemon/server/orchd`, `TestProjectFileReadPaths` in `internal/settings`, `TestRunInlineRedrawsInPlaceAndLeavesTheAnswer` in `internal/tui` | Where each nil value is built |
| C3. `TestAfterReplyRunsWhenItsRecordRuns` | `internal/daemon/server/rpc_test.go:44`: after `record.run()`, `record.written()` is not nil. C1 hides this test. | `afterReplyRecord` clears its work when it runs |
| C4. `TestHeldCapacityParity` | `internal/daemon/server`: TypeScript counts `membersBySpace.lead.null = 1`, Go returns an empty `membersBySpace`. C1 hides this test. | The presence book that the capacity cache reads, `NewBook` |
| C5. A value differs, cause not read | The 14 tests below | Read each one first. Each cause found becomes its own line in this table. |
| T1. Lint | `packages/orch/scripts/parity/process-place.ts:48`: `localPlace` has no use | That line |
| T2. `bridge-client.test.ts` | Two tests: orchd answers `attach` with a key `ok` that the result schema refuses, at `packages/orch/src/protocol/methods.ts:559` | The `attach` answer or its schema, whichever the protocol source states |

C5 members: `TestClaudeVersionWithFakeRunner` (`internal/adapters`), `TestTwoAgentsOneReachedAndOneNotCountsTheOne` (`commands/spawn/index`), `TestFormatHostsTableParity` (`commands/verbs`), `TestPromptParity` (`internal/council`), `TestReachParity` (`daemon/client`), `TestProbeNotifiersParity` (`daemon/server`), `TestBinaryAndInstallPathHelpers` (`server/doctor`), `TestGarmIndexParity` (`grants/garm`), `TestAuthorizeParity` and `TestSshParity` (`internal/hosts`), `TestDaemonServicesOfParity` (`internal/services`), `TestTaskRowsParity` (`internal/store`), `TestWorktreeProviderParity` and `TestWorktrunkWorktreesParity` (`internal/worktrees`).

- [x] No Go test panics.
- [ ] Each Go test that still fails is a member of a stage 2 cause.
- [x] `check:orch` prints no lint error.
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
| C1 | `internal/daemon/server/project-settings_test.go`, `internal/daemon/server/doctor/extensions_test.go`, `internal/daemon/server/handlers/clean_test.go`, `internal/processplace/process-place_test.go` | 96 tests, 35 packages, 7 panics | | test files only |
| O1 | `internal/daemon/server/status-report_test.go` | 7 tests fail; stores leak and queued writes fail | | test file only |
| T1 | `packages/orch/scripts/parity/process-place.ts` | 1 lint error | | script only |
| C2 | `internal/settings/project_test.go`, `internal/tui/prompt_test.go`, `internal/daemon/server/rpc.go`, `internal/daemon/server/rpc_test.go` | 3 nil pointer panics | | `rpc.go`: reviewer says right, no defect |
| O7 | `internal/tui/prompt_test.go` | `TestInputEditsAndRefuses` panics: the test passes `nil` as the refusal | | test file only. An agent put a nil check in `prompt.go`; that edit is gone. |
| O8 | `internal/daemon/server/doctor/runner_test.go` | nil pointer panic in `checkBackendVersions`: the test gives no backend registry | | test file only |
| T2 | `packages/orch/test/bridge-client.test.ts` | 2 tests | | test file only |
| O10 | `packages/orch-go/internal/daemon/server/servertest/servertest.go` | `TestStatusAnywhereParity` panics: IdleState omits StatusCache | | |
| O11 | `packages/orch-go/internal/daemon/server/handlers/lease.go` | ReapOwnership union decoders accept the wrong discriminator, classifying all candidates held | | |
| C5-spawn-index | `internal/commands/spawn/index/report.go` | `TestTwoAgentsOneReachedAndOneNotCountsTheOne`: confirmation skips every harness | | |

## Open


- **Count rule.** Each panic that goes away lets the tests behind it run for the first time, so the raw count of failed tests rises while no passed test fails. 11 tests failed for the first time after C1 and C2. Rule 6 of "How work runs" needs a ruling: count a test that a panic hid as new work, not as a fix that failed.
- **Hosts table clock (C5, `TestFormatHostsTableParity`).** The LAST SEEN cell reads the wall clock and `formatHostsTable` ignores its `now`. The age formatter at `packages/orch/src/format.ts:18` takes no instant, so the fix changes that signature in TypeScript and in Go, and the case file is recorded again.
- **Garm challenge (C5, `TestGarmIndexParity`).** Go `garmGuard.Challenge` returns `orchd.GrantChallengeResult` with `Id`; the TypeScript port type `GuardChallenge` has no id and the handler adds it. No Go type holds the four fields. `todo.md` item 1c names `GuardChallenge`.
- **Task rows (C5, `TestTaskRowsParity`).** `Store.AttemptsOf` returns `orchd.TaskAttempt`, which has no `taskId`; TypeScript returns `AttemptRow` with it. No Go type holds the attempt with its task id.
- **Settings watch (`TestWatchSettingsKeepsLastGoodOnLoadError`).** On Windows the watcher warns one more time for one broken write. The cause is not confirmed. An agent changed the warn rule in `watch.go`; the reviewer found that it no longer matched `packages/orch/src/settings/watch.ts:56-60`, and the file is back at its committed state. A second test of the same watcher, `TestWatchSettingsReloadsOnTheDirectoryEvent`, fails too; an agent reports that Windows refuses the rename onto the settings file at `internal/settings/watch_test.go:24`. Both tests write through that helper.
- **`TestOrchdRunsAHeadlessAgent`.** It failed in two runs. The second run printed `exec: "pi": executable file not found in %PATH%`.
- **Changes above the 5-file limit (stage 3).** Each one is a known shape that needs more than 5 files, so no agent made it. Twins, alias of the generated type: `internal/types.BackendSplit` (`internal/types/backend.go:325`), `internal/types.CallerKind` (`internal/types/policy.go:54`), `internal/types.LogProc` (`internal/types/core.go:25`), `internal/types.WorktreeProviderId` (`internal/types/worktree.go:7`), `internal/host.HostOs` (`internal/host/host.go:18`). Required retry function: the nil check at `internal/retry/retry.go:54` and each `types.RetryPolicy` literal with no `Retryable`, 9 files (guard `nilfunc`, `internal/backends/tool-exec.go`). One-implementation interfaces `orcaCli` and `OrcaHud`, 6 files (`internal/backends/orca/index.go:71`). `BinaryPath` return shape for `internal/util` `TestParity`, more than five callers (`internal/util/util.go:190`). Recommendation: allow these as one task each, with one writer and the reviewer.
- **Changes that need a new type (stage 3).** `formRole.Stdio` is wider than the two kinds that `formRoleOf` builds, so guard `sumswitch` asks for a case that cannot happen (`internal/daemon/server/handlers/restart-form.go:24`). `internal/adapters.sessionData` holds fields that the generated `SessionOutput` lacks (`internal/adapters/session.go:14`). The council store row and its wire shape need a decided number mapping (`internal/daemon/server/council/council.go:485`, guard `forwarder`).
- **Host facts through signatures (stage 3, same decision as W2 and W3).** `internal/daemon/server/launch/setup.go:45` and `:53` read the host OS and the NixOS fact; guard `getter` flags them, and the fix is the exported signatures of `SetupPrerequisites`, `SetupInstall` and `SetupIntegrate`.
- **Interfaces with one implementation that stay (stage 3).** `wakeSignal` (`internal/types/daemon-wake.go:7`): the work loop uses it and cannot import its implementation, and its tests have no fake to fill it (`internal/daemon/server/work-loop_test.go:119`). `herdrCli` (`internal/backends/herdr/cli.go:42`): the CLI of the HUD can be absent (`internal/backends/herdr/hud.go:46`), so the concrete type is not safe there. `heldPtys` (`internal/daemon/server/state.go:20`) and `PtyScreens` (`internal/types/pty.go:95`): `DaemonState` literals leave `Held` unset (`internal/daemon/server/state.go:38`), so the concrete pointer becomes a typed nil. The three adapter roles `harnessVersionRole`, `settingsFileRole` and `workspaceTrustRole` (`internal/types/adapter.go:241`, `:157`, `:146`) and `HarnessUi` (`internal/types/agent.go:36`) are ports with one adapter today; no task touched them.
- **Guard findings with no fit.** `internal/testprobe.Process` is a test helper that tests of many packages use; guard `exported` counts it as test-only (`internal/testprobe/process.go:4`). `randomBase36` in `internal/backends/herdr/hud.go:180` is a `getter` finding; a package variable would fix one random value for the process. The duplicate guard reports 10 pairs between five functions that hold different lists of string literals and do different jobs: `isInitialism` (`internal/apigen/names.go:58`), `governanceOf` (`internal/daemon/server/handlers/table/table.go:632`), `rollTabLabel` (`internal/daemon/server/spawn/project/tab-label.go:14`), `isRPCMethodName` (`internal/protocol/wire/codec.go:139`), `declareSettings` (`internal/settings/help.go:25`). Lint is above its baseline in the frozen tools: `tools/check` `errcheck` 10, `tools/habits` `exhaustive` 1.
