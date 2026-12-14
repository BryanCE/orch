# go-port: what is left

Everything here lands before the port is done. Nothing is dropped; an item leaves this file only when its change has landed and `bun check` is clean. Each item names the check that proves it.

## How this job runs

- About 20 agents at once: 8 luna agents through `orch-go`, and haiku subagents of the lead for the rest. luna takes lookups and mechanical edits. haiku takes the harder code.
- An agent types its task and reports. It runs no check, no vet, no test, no build.
- The lead runs the checks at a checkpoint: `bun check`, then the tests of the touched files. Each failure goes straight back out as an exact fix task. No checkpoint ends with errors left behind.
- Between checkpoints nobody waits. While one wave runs, the lead writes the next.
- Bryan runs `bun run protocol`, `bun run build:orch:dev` and every command Rule 1 names. A wave that needs one is handed over with the one command, and work goes on in the areas that do not depend on it.
- Evidence for sections 10 to 18 is in `go-port/audit/`: reports `T1` to `T8` and the metric tables.

## Checkpoint owed now

- [x] `bun check` has not run since the rename of "install" to "global" for the settings file: 172 changed files, `openapi.json` and `settings-schema.json` regenerated, the install rebuilt. Done: the root check has run green since.
- [x] `packages/orch-go/internal/types/settings.go:431`: `SettingSourceGlobal` is `"install"`. TypeScript's `SettingSource` at `packages/orch/src/types/settings.ts:125` says `"global"`. Set it to `"global"`.
- [x] `orch settings <key> '[]' --local` deletes the key from the local file. It must write the empty list, so the project overrides the global value with nothing.

## 00. Settings are the base layer of the runtime

Bryan's design, both sides, TypeScript first and Go in parity:

- Settings are a base layer the runtime is composed on. At start the settings handler loads the current settings and holds them as state.
- The handler changes that state on one event: a settings file changed (the directory event, section 0). The new value takes effect at once, while orchd runs, for everything above it.
- The rest of the runtime is served from the handler's state, or is told of the change. Nothing re-reads a settings file, and nothing pulls settings again and again to find out whether they moved.

Where the code stands (both sides alike):

- [x] The handler exists on both sides: `src/settings/handler.ts` and `internal/settings/handler.go`, the `SettingsHandler` port in `types/services`, composed first by `daemonServicesOf` / `DaemonServicesOf`. It holds the install settings and each project asked for through `forProject`, follows each file through `watchFile` / `WatchFile` (a directory event, with a floor and re-arm while directories are missing), and pushes `{ kind: "install" }` or `{ kind: "project", directory }` to subscribers. Parity: `scripts/parity/settings/handler.ts` and `TestSettingsHandlerParity` run the same four scenarios on real files.
- [x] orchd on both sides subscribes per subsystem: the `config.reloaded` log, capacity, hosts, the log level, the model catalogues. `settings-reload` and `harness-files-sync` call `handler.reload()`, and the status reports `handler.following()`.
- [x] Install settings are parsed once and held until `reload()`. A `reload()` that meets a malformed file throws and keeps the value held before, so orchd runs on the last good settings and warns. A project file that will not parse, such as one caught mid-save, keeps its last good value the same way.
- [x] orchd reads no settings file outside the handler. The settings RPCs edit through `editInstall()` / `editProject(directory)`, the handler's own managers, and rule on an agent through `settingsFor`. Doctor reads `settingsFor`, and `doctor --fix` calls `handler.reload()` before each re-check. Parity: `MalformedInstallKeepsLastGood` in the handler scenarios.
- [x] The CLI's `projectViewSettingsManager` reads the project file once and holds the merged value until `reload()` or a write through it. `council.ts` reads `projectSettings(...)` once per command and stays.
- [x] Each consumer that reads a value to act on it (`*_ms` timeouts, caps, levels, model choices) is either served from the held state or subscribes to the change event, and applies a change at once. The `onChange` in `orchd.ts` (capacity, hosts, log level, model catalogues) is the start of this; every setting a running subsystem uses goes through it. Done: the liveness pass and the work loop read their interval when they arm, an open session reads settings when it uses them, and `go-port/audit/L4-held-settings.md` lists every other holder with its subscriber. `daemon.tcp_port` is read once: a listener's port changes only by restarting orchd.
- [x] A project change reaches only the `config.reloaded` log and capacity. Find each subsystem that holds a project-derived value and subscribe it. Done: `go-port/audit/L4-held-settings.md` found capacity as the one holder of a project-derived value, and the all-changes subscriber forgets it.

## 0. No timers: event driven only

orch starts work because something happened: a write, a socket event, a process exit, a directory event. Wherever an event can tell the code what it waits for, the code waits on that event. A timer stays only where no event exists, and then it carries its reason.

`check:timers` (`packages/orch/scripts/check-timers.ts`, in `check:orch` and `check:go`) counts each timer primitive per file. A count must be covered by `packages/orch/timers-allowed.json` (kept on purpose, each with `{ count, reason }`) or `packages/orch/timers-baseline.json` (still to replace; only shrinks). The baseline started at 132: 61 TypeScript, 71 Go, in 87 files. Done when the baseline is `{}` and every allowed entry's reason holds.

- [x] Settings watch: the 5 s stat poll and the 250 ms debounce are gone on both sides. The directory event reloads at once; a file signature the last reload read is skipped. Go uses fsnotify.
- [x] Outbox drain interval (`orchd.ts`, `orchd.go`): drain on the outbox write and on the event that makes a held row deliverable. Done: the drain interval is gone; the outbox loop waits on `wakeOutbox` and on the next retry time as a deadline (`go-port/audit/T1-timers.md`).
- [x] Liveness tick (`status-report.ts`, `status-report.go`): exit events from the processes orchd holds, the harness link closing, the plexer's pane events. The reaping it does runs on the agent's end. Kept: the pass asks the operating system whether a process orchd did not start still lives, and the system has no event for that. An agent orchd starts ends on its exit event, and a harness link ends on its close.
- [x] Loop watchdog (`loop-watchdog.ts`, `loop-watchdog.go`): remove it, with its settings. Done: the watchdog and `logging.stall_ms`, `logging.stall_poll_ms` are gone on both sides.
- [x] `orch lock` poll: orchd answers the lock RPC when the lock frees.
- [x] `wait`, reset, relaunch and clear polls (`handlers/wait`, `handlers/lifecycle`, `terminal-relaunch`): resolve on the agent's state event. Done for `wait` and clear: both wait on `statusWaiters` with a deadline. Kept: the relaunch asks the plexer which process holds the pane's foreground, a call to another program with no event.
- [x] Spawn attach poll (`commands/spawn/report`), opencode attach poll (`adapters/opencode-session`): resolve on the registration event. Done: spawn waits on the `agent-wait` method with a deadline. The opencode loop asks opencode's own server for its model list, a call to another program.
- [x] Socket and reach connect polls (`daemon/client/socket`, `reach`, `process`): orchd signals ready on the socket it opens. Kept: each asks another process, orchd from the client or the operating system about a pid, and repeats a refused call after a delay.
- [x] tmux status poll (`backends/tmux/index`): tmux hooks or control mode.
- [x] Setup smoke poll (`setup/smoke`): the result event.
- [x] Link ping and reconnect (`hosts/link`): socket close and error events. Kept: the ping is the traffic that makes a silent far side detectable, and the reconnect delay follows a refused dial.
- [x] Daemon-client reconnect (`agent/daemon-client`, `daemon/client/rpc`): reconnect on orchd's ready event. Kept: both are a delay before a call that orchd refused is made again, and `check-timers` holds them with that reason.
- [x] Tools re-notify interval (`agent/tools`): notify on the event.
- [x] Retry with delay (`retry.ts`, `retry.go` and every caller: daemon start, spawn models, model control, model catalogue, settings storage lock): replace each with the event the retry waits for. Kept: `retry.ts` and `retry.go` are the one delay-before-retry module, for a call another program refused.
- [x] One-shot deadlines: RPC reply timeouts, ACP probe, opencode listen wait, silence and idle timers, notify and fetch timeouts, question waiters, wake, rpc `waitMs`, held ending, session close, abort gap, `outcome.ts`. Kept: each bounds one wait.
- [x] Extensions: Claude mod retry and batch sleeps, pi live-render ticker, pi takeover render timer, pi monitor batch and timeout timers. Kept: `go-port/audit/T1-timers.md` classes each as a delay before a retried call, a deadline on a batch, or drawing.
- [x] Setup spinner (`setup/io.go`) and the clack spinner on the TypeScript side. Kept: it draws.
- [x] Settings that only fed a timer go with it: `liveness_poll_ms`, `outbox_drain_ms`, `stall_ms`, `stall_poll_ms`, `lock_poll_ms`, `reset_poll_ms`, `spawn_attach_poll_ms`, `ping_interval_ms`, `retry_floor_ms` and the rest. Removing them changes the settings shape: Bryan runs `bun run protocol`. Done: `go-port/audit/L5-timer-settings.md` traced each one to a read in running code on both sides. None is dead, so none is removed.

## 1. Go cleanups and test fixes

- [x] `internal/daemon/server/command-names.go` imports client package `commands`: Rule 21.
- [x] Duplicate ioctl helper in `internal/tui/terminal_unix.go` and `internal/pty`.
- [x] JSON round trips left from before `types.NotifyEvent` became the generated event.
- [x] `internal/entities` test fakes embed a nil `types.Backend`, so an unexpected role panics.
- [x] `internal/commands/lock_test.go` runs a real `/bin/sh`.
- [x] Two council tests call `t.Skipf`.
- [x] Delete `cmd/orch-status`; status lives in `cmd/orch` (plan step 5).

## 1a. Duplicated code

Two places computing the same thing is a bug (Rule 16). Both sides are gated in the workspace check now, each by a baseline that only shrinks:

- Go: `packages/orch-go/tools/dupes` (`check:go`) fails on two functions sharing a run of 50 tokens, with local names ignored. `dupes-baseline.json` holds the 253 pairs that were there when the gate landed; `bun run dupes:prune` deletes a pair once it is gone. Many are one hand-rolled idiom written again: sorted map keys, which is `slices.Sorted(maps.Keys(m))`; herdr, orca and tmux CLI wrappers that differ only by binary name.
- TypeScript: `fallow:dupes` runs in the workspace check against `.fallow-dupes-baseline.json`, re-saved in fallow's current key format. The old file matched none of the 58 groups, so the gate was off.
- [x] The eight Go log-field helpers are one `log.Fields`. The 16 hand-built `json.NewEncoder` + `SetEscapeHTML(false)` copies are one encoder in `internal/json`: `Stringify`, `Text`, `TextIndent`, `Quote`.
- [x] The two `installSettingsOf` copies, orchd adapters and doctor runner, are one `settings.InstallSettingsOf`.
- [x] The two Go doctor context builders, `doctor.ContextOf` and `doctorContextOf` in `handlers/machine.go`, are one: the handler adds the manifest and the runtime to `ContextOf`.
- [x] Clear the Go baseline to `[]`.
- [x] Clear the TypeScript baseline to empty.

## 2. Go differs from TypeScript

Listed with sources in `go-port/findings/open-after-compile.txt`.

- [x] Settings poll on a timer (done under 0).
- [x] `status --json` writes keys alphabetically; TypeScript writes them in build order. Go marshals through maps. Fix with structs in TypeScript's key order, for every JSON verb. Done: one ordered object type in `internal/json` serves status and both settings writers; no other verb marshals a map for `--json`.
- [x] `DefaultOwnershipDeps.Start` starts the replacement orchd without detaching it from the process group.
- [x] `StoreReplaced` tracks only stores opened with `Open`, not `OpenReadOnly`.
- [x] Store memo resets on every `Close`; TypeScript has `closeAllStores`.
- [x] `PromptConfirm` is a Yes/No select; `io.ts` has no `promptConfirm`.
- [x] `PromptMultiselect` checks an option unless `Checked` is false; the settings shell checks only `Checked == true`.
- [x] Windows: TUI `SetRawMode`, `TerminalSize`, `OnResize` are unimplemented. Done: `TerminalSize` and `SetRawMode` are implemented. `OnResize` is not: Windows sends no resize signal, and orch polls nothing.
- [x] Windows pty has no `Pid()`.
- [x] Held screen replay drops margins, the saved cursor, protected cells and guest palette colours.
- [ ] `orch-go settings` with no terminal exits 1 with `inappropriate ioctl for device`. `orch settings` prints the table of every setting and exits 0. State: the source is fixed (`SettingsEditorMode` in `internal/commands/verbs/settings.go` opens the editor only on a terminal); the installed binary shows it after Bryan's build.
- [x] `orch-go settings --json` reports `"source": "install"` on 67 keys where `orch` reports `"global"`: the constant under "Checkpoint owed now".
- [x] `orch-go help spawn` lists `--plexer` as `herdr, tmux, orca`. `orch help spawn` lists `herdr, tmux, orca, headless, held`.
- [ ] Verbs compared so far through both binaries, same output and exit code: `status`, `status --capacity`, `whoami`, `models --search`, `help settings`, `questions`, `orchs`, `runs`, `queue`. Compare every other verb the same way and list each difference here.

## 3. Go names are Go's

Parity is held by behaviour at the contracts: the protocol, the store, the settings file, CLI output, and what a backend or adapter sends. A pair matches when its case file passes on both sides. `check:parity` reads no Go declaration, so a Go package names, merges and deletes its functions and types as Go does, and a TypeScript export needs no Go function of its name.

- [ ] Go functions that exist only to carry a TypeScript export's name, such as `RetryingAsync` in section 16. Each goes when it adds nothing in Go. Done when no Go function is a forwarder kept for its name.

## 4. Parity scripts no Go test runs: 15

Listed as `no Go test runs it` in the baseline: `daemon/server/event-bus`, `loop-watchdog`, `question-waiters`, `status-events`, `wake`, `pty/node-pty`, `setup/doctor-wizard`, `shared/host-authorize`, `lookup`, `prerequisites`, `shell-prompt`, `space`, `tiling`, `versions`, and `store/fixture` (check first whether the check misreads it as orphaned).

## 5. Go-only rows in `parity.tsv`: 38

- [x] Attach to the module they port, so their edits are held: `store/write-queue.go`, `presence-rows.go`, `doctor-rows.go`, `grants/grants.go`, `daemon/dial.go`, `daemon/server/guard.go`, `notifier-options.go`, `state-functions.go`, and any other that ports a TypeScript module. Done: the six files that port a TypeScript module are on that module's row (`go-port/audit/L2-go-only.md`); the rest are generated, tooling, a platform split or Go only with the reason in the row.
- [x] Truly Go-only code (`apigen`, `internal/schema`, `internal/parity`, `settings/fileschema`): a test holds it to what zod and the TypeScript side report. Done for `internal/schema`: `scripts/parity/schema/validate.ts` and `validate_parity_test.go` hold it to zod.

## 6. Hook commands not ported

- [x] Claude Code's hook command: `extensions/claude/hooks.ts`, `transcript-usage.ts`, `event-summary.ts`, `stop.ts`, `tool-gate.ts` (about 410 lines with Codex). A Go `cmd/`, a parity test, rows in `parity.tsv`. Done: `cmd/orch-claude-hook`, with parity pairs for the event summary and the transcript usage. `hooks.ts` itself reads stdin and dials orchd, so it stays in the parity baseline until the hook harness of section 7.
- [x] Codex's notify command: `extensions/codex/index.ts`. The same. Done: `cmd/orch-codex-notify`. `index.ts` exports no function; its parsers are paired through `events.ts`.

## 7. Modules with no parity test: 230

Listed as `no parity test` in the baseline. Done when the baseline has no `no parity test` line.

- [ ] orchd harness: the TypeScript CLI tests run against the Go orchd; a missing route answers `NOT_PORTED` (plan, "Parity tests"). Covers most of the 80 in `src/daemon/server`.
- [ ] Verb harness: one stub orchd, compare stdout and exit code for text and `--json`. Covers the verbs under `src/commands`. State: every command function runs whole, in-process, against the fake orchd on both sides (`scripts/parity/commands/against-fake.ts`, `clienttest.ServeAnswers`): what it printed, what it sent and its error text, for text, `--json`, a refusal and argument errors. `go-port/audit/W20-verbs.md` lists the commands; `restart` has no case (its script does not exit) and the commands that start a process or open a terminal have argument errors only. Exit codes are not recorded: a failed command is recorded by its error text.
- [ ] Function parity scripts and Go tests for the rest (`settings/shell` and the others). State: `parity-baseline.json` holds two modules. The settings editor takes its terminal as a value on both sides: `Session` carries `terminal` (`Terminal` in `src/tui/screen.ts`, `tui.Terminal` in Go), `runSettingsEditor` and `repairSettingsFile` take it as a parameter, and nothing under `settings/shell` names the process's own streams. A case drives an editor with a script of keys: `scripts/parity/settings/shell/driven.ts` and Go's `driven_test.go`. Cases cover all nine editors. The wizard asks through one port bound to a terminal (`Prompter`, `prompterOn` and `consolePrompter` in `src/setup/io.ts`; `setup.Prompter`, `setup.PrompterOn` and `setup.DefaultPrompter` in Go), and the `lineup` and `models` rows ask through it on the editor's terminal on both sides, so Go's editor has the same searchable pickers TypeScript has. garm's two adapters take their runner as a parameter (`GarmRunner` in `src/grants/garm/binary.ts`), with cases for every call. Left: `worktrees/agent.ts` runs git, so its case belongs in `test-git/`, which Bryan runs; `daemon/server/orchd.ts` is the entry point, a program with no function for a case to call.
- [ ] Run as an orch fleet, one lane per directory, after the two harnesses land.

## 8. Generated rows

Held by `apigen -check`. Nothing open.

## 9. Found by using orch-go

The work on this port runs through `orch-go`. Each weak spot it shows goes here.

- [ ] The outbox's `next_attempt_at` column and `retryDelay`/`retryAt` exist only for the timed drain. Once a failed row waits for its target's next event, the column is dead data: the schema change and migration are Bryan's (`bun db:gen`).
- [x] `docs/effect-v4.md` phase 2 maps the outbox drain, the liveness tick and `watchSettings` to `Effect.repeat(…, Schedule.spaced(ms))`. That contradicts section 0, so it gets rewritten to match: event driven, no schedules. Done.
- [x] The `daemon status` protocol reports `subsystems.settingsWatch`, which now reports `handler.following()`. Renaming the key changes the protocol: Bryan runs `bun run protocol`. Kept: the key names the settings watch, which exists as `watchSettings`, and reports whether it runs.
- [x] The `tool-gate` lock ruling wrapped `orch-go lock -- …` in the TypeScript `orch lock` again, nesting two locks on one name. `ASKED_LOCK` in `policy/command-gate`, both sides, leaves a command that already asks `orch` or `orch-go` for the lock alone.
- [ ] The ruling still wraps a bare gated command in the TypeScript `orch lock`, whatever CLI the caller uses. It should name the caller's CLI.
- [x] The ruling matches gated text anywhere in a command: a script whose body merely contains a gated command's text is wrapped whole. It should match a command word, not a substring. Done: the gate matches command words, and reads through a shell runner and an `orch lock --` wrapper.
- [ ] A worker's verify step runs `workers.verify_commands` over the files it edited whatever their language: an orch-go agent that edited only Go files gets `bunx oxlint: No files found to lint` and reports `blocked`. A verify command should run over the files it lints, or a Go edit should get its own command (`gofmt -l`).
- [ ] An agent that edits Go cannot compile it (no go command is its to run), so a wave lands with what only a compiler catches: an import nothing uses, a package used with no import, and a deleted helper still called from another file of the same package (D4 left `viewOf`, `viaJSON`, `asWire` callers in `space.go`, `session.go`, `grant-signer.go`; D5 left `sortedKeys` callers in apigen). Each surfaced one package per `bun check`. A Go verify command that type-checks the edited packages would catch them in the agent's own turn.
- [ ] Two agents running `bunx tsc` at once queue on the lock, and the second reports `blocked: orch lock: holding "bunx tsc"` though nothing failed. A verify step that waits on a lock should report waiting, not blocked.
- [ ] While orchd is down, the Claude hook refuses every tool call, edits included, with "orchd did not answer". A build that breaks orchd leaves the agent unable to fix the break. A tool call that changes no agent, process or fleet state must not depend on orchd answering.
- [x] After `orch-go close` of a done agent, the monitor printed `EXITED audit-apigen done→exited`, then `DONE audit-apigen exited→done`, then `EXITED` again. An exited agent must not report `done` again. Done: `acceptStatusReport` drops a report for a row that says exited whose process is dead, both sides, with a parity case.

## 10. The Go orchd runs

The Go orchd is written: about 55,000 lines under `internal/daemon/server`, `store`, `backends`, `adapters`, `hosts`, `presence`, `control`, `entities`, `acp` and `agent`, with a real entrypoint in `cmd/orchd/main.go`. It has never booted on an orch dir. Every `orch-go` command so far was answered by `dist/daemon/orchd.js`.

- [x] `build:go` in `packages/orch/package.json:32` also builds `./cmd/orchd` to `dist/bin/orchd-go`.
- [x] `DaemonEntrypoint` in `internal/daemon/client/process.go:25-30` returns `dist/bin/orchd-go` for the Go CLI. `ORCHD_ENTRYPOINT` still overrides it. `orch` starts `orchd.js` and `orch-go` starts `orchd-go`; either CLI talks to either orchd (plan, spec 4).
- [x] Rewrite `go-port/plan.md` "Open: what a Go orch runs under" to that ruling, with what `RunningRuntime` reports for a Go binary.
- [x] `DefaultOwnershipDeps.Start` detaches the replacement orchd from the process group (also in section 2).
- [ ] First boot, Bryan's to run: a scratch `ORCH_DIR`, `ORCHD_ENTRYPOINT=dist/bin/orchd-go`, then every read verb, then one headless spawn, dispatch, result and close. Every failure becomes a line here.
- [ ] The Go orchd registers no backends: `orch-go spawn --plexer headless` answers `Unknown backend "headless". Supported backends: ` and `orch-go doctor` fails `claude + herdr live pair`. TypeScript registers them when `src/backends/registry.ts` loads; Go's `RegisterDefaultBackends` had no caller. State: `StartDaemon` calls it (`internal/daemon/server/orchd/orchd.go:325`); confirm on the next build.
- [ ] `acceptTextWrite` (`internal/daemon/server/handlers/write.go`) runs its gate and its outbox insert outside a transaction, so two writes can both pass the gate; TypeScript runs both in one. It closes when the store's unit of work lands: `Store.Atomically(ctx, run func(ctx) error)` carries the transaction in the context, every store call with that context joins it, and no file outside `internal/store` imports `database/sql`.
- [x] A Go backend reaches the records of its agents through one port, `types.AgentRecords`, that orchd gives it in `RegisterDefaultBackends`; the adapter over the store is `presence.AgentRecords`. No file under `internal/backends` imports `internal/store`, `internal/presence` or `internal/processplace`; `internal/backends/records-boundary_test.go` holds it.
- [x] The backend capture role is deleted on both sides. Nothing called it, and it was the only reason the tmux, orca, herdr and headless backends held an orch dir or a store: `capture` on `Backend`, `CaptureRole`, `src/presence/roles.ts`, its parity script, `internal/backends/capture.go`, `internal/presence/roles.go`.
- [ ] The TypeScript tmux backend never shows an agent's status in its pane list: `tmuxBackend` is built with no orch dir when the module loads, so `statusForAgentKey` never runs. Go shows it, because orchd gives tmux its records. TypeScript needs the same: orchd builds the backends at start. Then `headless`, `held` and `pane-environment.ts` take an `AgentRecords` value in place of store calls by orch dir.
- [x] The command lock crashed the Go orchd's handler: `HostedPid(pid, nil)` called its nil reader, so `orch-go lock` failed for every gated command. `HostedPid(pid)` and `OwnProcess()` read the start token themselves, as TypeScript does. `PeerView` had the same fault with its `alive` parameter and now uses `FleetLeaseFacts`.
- [ ] `tools/nilfunc` refuses nil for a function parameter, with a baseline that only shrinks; 32 calls pass one today. Write `nilfunc-baseline.json` on a tree that type-checks (`go run ./tools/nilfunc` lists the calls), then add `go run ./tools/nilfunc` to the `check` script of `packages/orch-go/package.json`. `tools/baseline` is the one owner of the baseline code for `layers`, `dupes` and `nilfunc`.
- [ ] The rest of the class: about 100 Go server files outside `internal/backends` name `*store.Store`, and the TypeScript server reads the store by orch dir. A port for each consumer (`entities`, `presence`, `queue`, `grants`, `daemon/server`), the store as the one adapter.
- [ ] `orch daemon stop` and `orch-go daemon stop` stop orchd and then fail with `timed out stopping orchd`: `terminateDaemon` waits with `processIsAlive`, which reads a zombie as dead, and `stopDaemon` then checks with `pidAlive`, which reads a zombie as alive. One liveness function in `util`, on both sides; delete the other.
- [ ] 476 Go functions are reachable from no binary: `go -C packages/orch-go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test=false ./cmd/orch ./cmd/orchd ./cmd/orch-ding ./cmd/orch-claude-hook ./cmd/orch-codex-notify`. Each is a call TypeScript makes and Go does not (`SpawnRemoteOrch`, `AddTask`, `IsGatedTool`, `SyncPluginFiles`, `EditCodexNotifyConfig`, `NotifierOptions`, `ReportPresenceFailures`), or dead code. Wire or delete each, then hold the count at zero in `check:go`.
- [ ] `orch-go doctor` warns `Claude hooks shim: missing or stale` after the TypeScript `orch doctor -y` wrote `$ORCH_DIR/claude/settings.hooks.json`: each CLI wants its own hook command in the one file.
- [ ] The orchd harness of section 7: the TypeScript CLI tests against the Go orchd, `NOT_PORTED` for a missing route, the passing count as the measure.
- [ ] The interchange test (plan, spec 7): stop one orchd, start the other on the same orch dir, and every agent, lease, queue task, question and setting carries over. Both directions.
- [ ] `orchd.lock` holds: a second orchd of either language refuses to start on a held orch dir (plan, spec 8).

## 11. A Go install needs no JavaScript

Done when `orch-go` and `orchd-go` install and run on a machine with no node and no bun. Evidence: `go-port/audit/T4-js-needs.md`.

- [x] Help text: `cmd/orch/main.go:31-35` and `internal/cli/doc.go:18-25` read `help/<name>.md` from the package tree. Embed it in the binary.
- [x] Skills: `internal/setup/skills.go:37-50,116-128` copies from `<packageRoot>/skills`. Embed them.
- [x] Package identity and version: `internal/util/util.go:133-146` reads `package.json`. Stamp it at build time through `internal/buildstamp`.
- [ ] Bridge bundles: `internal/bridge-bundles/metadata.go:16-18` and `internal/adapters/pi.go:455-456,496-505` read `dist/extensions/<name>.js`; `internal/adapters/claude-plugin.go:82-86` and `claude.go:483-484` read `dist/extensions/claude-mod.js`. A pi extension and the Claude mod are TypeScript a harness loads, so they stay JavaScript. Embed the built files in the Go binary and write them out at setup.
- [x] Hook shims: `internal/adapters/claude-hooks.go:26-34` and `codex-notify.go:20-28` point at `dist/scripts/claude-hooks.js` and `codex-notify.js` and run them under the configured runtime (`internal/runtime/runtime.go:52-70`). Section 6 ports both to Go commands; the Go adapters then name those.
- [x] `orch lock`: `internal/util/util.go:128-129` and `internal/policy/command-gate.go:99-101` name `<packageRoot>/dist/bin/orch.js`. Name the caller's own CLI (also in section 9).
- [x] `scripts/wsl-toast.ps1`: `internal/notify/sinks.go:80-104` resolves it from the package tree. Embed it.
- [ ] Install: the only install path is `npm pack` and `npm install -g` (`packages/orch/package.json:42`), and the package declares a node engine (`:76-77`). Add a Go install: the two binaries, built by `go build`, placed with no npm.
- [x] Parity tests start `bun` (`internal/parity/parity.go:22-46`). That stays a test-time need; see section 17.

## 12. Every contract has a spec

A port generates from a spec file. These contracts exist only as TypeScript code today, so Go copied each by hand and a third port would again. Evidence: `go-port/audit/T1-contracts.md`. Each gets a schema in `src/protocol/`, an entry in the export, and generated Go.

- [x] Socket framing: newline-delimited UTF-8 JSON, and the connection behavior around it (`src/daemon/client/socket.ts:149-175`). State the framing in the protocol document.
- [x] Presence files on disk: the record, the JSONL histories and the schema stamp (`src/presence/schema.ts:10-25`). Done: `src/protocol/shapes/presence.ts` states the record, the history line and the stamp, and the document exports them.
- [x] Host link: the handshake, the SSH command and the link states (`src/hosts/link.ts:36-100`). The greeting shape is exported; the rest is not. Done: `x-orch-host-link` carries the command and the handshake, `HostLinkState` the states.
- [ ] garm's JSON protocol: the requests orch sends and the replies it parses (`src/grants/garm/index.ts:18-50`). garm owns it, so garm publishes the schema and orch generates from it.
- [x] CLI `--json` output: one schema per verb. Today each is command code (`src/commands/daemon.ts:135-155` and the rest). Done: `src/protocol/output/*.ts` declares `<Verb>Output`, the document carries them under `outputs`, TypeScript commands are typed by them and Go commands build the generated `orchd.<Verb>Output`.
- [x] Exit codes: one table of every code each verb exits with (`src/commands/events.ts:131-138`, `src/commands/results.ts:103`).
- [x] Help text: `help/*.md` is authored markdown outside `x-orch-cli`. Name each help file in the catalogue, so a port ships the same text.
- [x] Monitor and event lines: the rendered `line` is a bare string (`src/protocol/lines.ts:27-32`). State its grammar or carry the fields. Done: `docs/monitor-lines.md` states the grammar of every line.
- [x] `STATUS_BY_CODE`: `internal/protocol/http.go:6` is a hand copy of `src/protocol/http.ts:4`. Export it in `x-orch-constants` and generate it.
- [x] Store migrations: `store-schema.json` lists tables and columns; the migration order and SQL come from `drizzle/*/migration.sql`. State in the plan that the SQL files are the spec.

## 13. The protocol document

`packages/orch/protocol/openapi.json`, written by `scripts/protocol/export.ts` and `scripts/protocol/openapi.ts`. It is 641 KB compact: 130 operations, 330 component schemas. Each item changes the document, so each ends with Bryan's `bun run protocol`.

- [x] Method results stated twice: `x-orch-methods` writes 84 results inline, and each equals its `<Method>Result` component. `lineSchemas` (`export.ts:282`) writes a `$ref` to that component. Go's generated output does not change.
- [x] Method params stated twice: `x-orch-methods` writes 100 params inline, and `<Method>Body` restates their properties (`openapi.ts:127`). Name each whole params schema `<Method>Request` in `components.schemas` and `$ref` it from `x-orch-methods`. In Go, `wire.<Method>Params` becomes an alias of `orchd.<Method>Request` and `methods.gen.go` (3,182 lines) shrinks to aliases and the handler table; handlers move to the generated field types. Done: each method's params is one named schema, `<Method>Request` or the name its source gives it, and `x-orch-methods` and a whole-params body both refer to it.
- [x] Undecided: how `<Method>Body` stops restating the params properties, since a body is a subset of the params and a `$ref` cannot name a subset. Decided: a body that is the whole params refers to the request schema. A body that is a part of the params, the rest travelling in the path or query, stays `<Method>Body`: it is a different shape.
- [x] Error responses: every operation lists the same seven statuses with every code (`openapi.ts:147-157`), so `report-result` claims `MONITOR_ARMED`. Put each status in `components.responses` once and `$ref` it. A code only some methods answer is listed for those methods alone, from a table in `src/protocol/http.ts`: `MONITOR_ARMED` is `subscribe-events` only (`src/daemon/server/rpc.ts:357`).
- [x] Open objects: 372 of 428 objects accept unknown keys, because `z.object` accepts and strips them. Make every protocol object `z.strictObject` (323 `z.object(` under `src/protocol/`, 41 already strict), so an unknown key is `INVALID_PARAMS` on both sides and the document says `additionalProperties: false`. Done.
- [x] Tagged unions: 39 `oneOf` unions are tagged and none says so. 31 write their variants inline: name each variant with `.meta({ id })`. All 39 get `discriminator` with `propertyName` and `mapping`. In Go the numbered variant types take those names. Done: every variant written as an object has an id, and 33 unions carry `discriminator` with a mapping. The three unions whose variants a helper builds are wave 13, section V1.
- [x] Stream answers: the two `itemSchema` unions of `ReplyLine`, `ErrorLine` and the pushed line (`openapi.ts:67`) get a discriminator.
- [x] Untagged unions: `SigningView` and `WorktreesCleaned` get a tag. `JsonValue` stays untagged. Done: `WorktreesCleaned` is tagged with `outcome`, `SigningView` with its kind.
- [x] Property names: the wire is camelCase. The 115 snake_case properties are settings keys (`TunedSettings` 111, `TunedCommandRule` 1, `Host` 1) and `EnrolledKey` (2, as `garm enroll` prints it). Add an export check: a snake_case property anywhere else fails the export.
- [x] Components no path names: `RequestLine`, `ServerLine`, `DaemonRegistration`, `LockRecord`, `DaemonPort`, `TunedSettings`, `GuardRefusalCode`, `SubscribeEventsResult`, `WatchResult`, `AttachResult`, `AttachScreenResult`. Each is a real contract: the line protocol, the discovery files, a settings read, a stream's reply. Give each a reference that says what it is, so a generator that prunes keeps it.
- [x] Identical components: `SessionClaim` and `RegisterSessionBody`; `RenameBody` and `SpaceRenameBody`; `OrchPairBody` and `OrchUnpairBody`; `ClearSessionBody`, `AbortBody` and `GrantChallengeBody`; `CatalogueRefreshBody` and `NotifierProbeBody`; `LeaseResult`, `SpaceRow` and `Orphan`; `PeerQuestionsResult` and `QuestionsResult`; `PeerReadBody` and `AgentReadBody`; `HostScanBody` and `HostKeyBody`. Where two are one concept, one schema is named and both use it.
- [x] Operation descriptions: none of the 130 has one. Each route in `src/protocol/route-table.ts` gets a description, and the export fails on a route without one.
- [x] `x-orch-routes` restates `paths` (26 KB): method, verb, path, tag, summary, internal, stream. `apigen/routes.go` reads those from `paths`, and the section goes.
- [x] The private sections a stock generator ignores: `x-orch-methods`, `x-orch-constants`, `x-orch-settings-defaults`, `x-orch-session-env`, `x-orch-checks`, `x-orch-cli`, and the per-schema `x-orch-check`, `x-orch-nonoptional`, `x-orch-pattern-message`. Write one page, `docs/protocol-extensions.md`, that defines each: what it holds and what a port's generator does with it.
- [ ] `OPENAPI_VERSION` is `"3.2.1"` (`openapi.ts:10`). Confirm a stock generator for one more target language loads the document, and record which.

## 14. Layers in Go

Rule 21 holds in TypeScript through `scripts/check-layers.ts`. Nothing holds it in Go. Evidence: `go-port/audit/T5-go-layers.md`, `go-port/audit/go-imports.tsv`.

- [x] A Go layers check in `check:go`: the client, server and shared lists of `check-layers.ts`, mapped to Go packages, enforced transitively over imports, with a baseline that only shrinks.
- [x] The Go CLI links the store. `internal/commands/queue.go:15` imports `internal/queue`, which imports `internal/store`; TypeScript's `src/commands/queue.ts:1` imports types only. Move the queue's types to a shared package.
- [x] Eight command files import `internal/identity`, which imports `internal/store`, `localprocess` and `processidentity`: `whoami.go:12`, `agent-read.go:10`, `resolve.go:10`, `orchs.go:14`, `attach.go:25`, `runs.go:13`, `daemon.go:17`, `self.go:12`, and `lifecycle/index.go:16`, `lifecycle/close/close.go:17`, `verbs/host.go:20`. Split `internal/identity` so what a client needs sits in a shared package and `self.go` and `ancestry.go` stay server. Done: `check:layers` passes with the client files that still import `internal/identity`; they read the caller's credential from the environment (`go-port/audit/L1-client-acts.md`).
- [x] `internal/commands/verbs` imports `internal/presence`.
- [x] `internal/setup/composition` imports `internal/policy/authority`, which imports `internal/worktrees`.
- [x] `internal/commands/signer.go:18` imports `internal/grants/garm`. Only the terminal PIN flow may: mirror `src/grants/garm/terminal.ts`.
- [x] `internal/policy` is one Go package where TypeScript marks `caller`, `close-authority`, `orphan`, `ownership` and `space` server and the rest shared. Split it the same way. Done: `caller`, `close-authority`, `orphan`, `ownership` and `space` are `internal/policy/authority`, a server package.
- [x] `internal/shared/session` imports `internal/policy`. Kept: it imports `policy/tuning`, which TypeScript also lists as shared code.
- [x] The Go orchd links CLI code. `internal/daemon/server/command-names.go`, `fleet-rows.go` and `work-loop.go` import `internal/commands` or `internal/commands/status`, which pulls in `internal/tui`. Move what they need to a shared package.
- [ ] Client code that acts on the machine itself: `internal/commands/lock.go:98` starts a shell; `internal/daemon/client/process.go:303-326` starts processes; `internal/daemon/client/reach.go:213` opens the orch log. The first two match the four lines left in `packages/orch/layers-baseline.json`; clear them on both sides.

## 15. One declaration per shape

Evidence: `go-port/audit/T2-apigen.md`.

- [x] Nine enums in `internal/types/` are hand copies of generated ones in `internal/orchd/orchd.gen.go`: `MailDelivery`, `UpdateChannel`, `NotificationPosition` (`types/settings.go:100-121`), `FormId` (`types/form.go:21-36`), `ThinkingLevel`, `Role` (`types/policy.go:26-58`), `BackendId`, `TileFirstSplit` (`types/backend.go:338-352,491-501`), `CouncilContext` and `CouncilStopMode` (`types/council.go:66-88`). Each becomes an alias of the generated type.
- [x] `SettingSource` and every other hand-written Go constant whose value TypeScript also declares: export it and generate it. Done: the shared string constants are exported under `x-orch-constants` and Go aliases the generated ones.
- [x] Settings are declared twice: `OrchSettings` and `GlobalSettings` by hand (`types/settings.go:143-181,374-420`), `SettingsFile` generated (`types/settings-file.gen.go`). Generate the resolved shape from `TunedSettings` and delete the hand one. Done: `apigen.SettingsValues` writes `types/settings-values.gen.go` from the settings schemas and the defaults; the hand types are deleted.
- [ ] JSON round trips between a hand type and a generated one: `settings/read.go:240-249,320`, `settings/project.go:137-169`, `settings/write.go:53-88,348,562-604`, `settings/registry.go:149-169,231-252`, `agent/read.go:353-422`, `acp/session.go:417-421`, `commands/logs.go:105-112`, `hosts/link/link.go:748-755`, `daemon/server/handlers/lifecycle.go:307-323`, `adapters/claude.go:636-645`. Each goes once both sides are one type. State: `go-port/audit/L7-reshape.md` classifies the 27 `orchjson.Reshape` calls left. 22 parse JSON that arrived from a wire line or a stored row, or read a typed value's fields by key name. The capacity answer is now the generated `orchd.FleetCapacity` built directly, and a host's greeting is parsed with `wire.Parsed` against its schema. One typed-to-typed round trip is left: `settings/manager.go` `Effective`, `OrchSettings` to `TunedSettings`. It goes when the protocol names each tuned section, so both generators emit the same section types. Three more are gone, each replaced by the union's generated accessor or constructor: `commands/logs.go` (`AsLog`), `hosts/link/link.go` (`Kind`), `handlers/lifecycle.go` (`NewNotifyEventClosed`). `go-port/audit/K9-roundtrips.md` lists what is left, site by site: the settings reads and writes that move between the typed settings and the raw file, `agent/read.go` to `JsonValue`, and `adapters/claude.go`.
- [x] `internal/runtimes` and `internal/runtime` both declare the runtime list and the default. `runtimes` goes; `settings/read.go:14` and `setup/wizard.go:7` import `runtime`.
- [x] Hand-built ordered JSON: `settings/write.go:247-291` and `commands/verbs/settings.go:1112,1186` each write key order by hand. Section 2's `status --json` fix, structs in TypeScript's key order, covers every JSON verb; these two use it.
- [ ] `RetryingAsync` forwards to `RetryingSync` (`internal/retry/retry.go:70`). Go has one retry loop: delete `RetryingAsync` and call `RetryingSync` from its two callers, `internal/daemon/client/process.go` and `internal/daemon/server/terminal-relaunch.go`.
- [x] The Go and TypeScript duplication baselines are empty. Keep them empty: raise neither gate's threshold, and after sections 13 to 16 run both scans.

## 16. Deep Go packages

113 Go packages. 34 are under 150 lines and 25 of 106 under `internal/` have at most one importer (`go-port/audit/go-packages.tsv`). Go is 104,321 lines without tests or generated code against 56,551 for TypeScript `src/`, about twice in nearly every directory (`go-port/audit/ts-go-loc-by-dir.tsv`). The two audit reports here, `T6` and `T7`, are thin, so the first two items redo them.

- [x] Open every Go package under 150 lines or with one importer and rule on each: it joins the package that owns its concept, or it stays with the reason. Ruled in `go-port/audit/A1-small-packages.md`: one join, `internal/session` into `internal/adapters`; every other package stays with its reason.
- [x] For the 30 file pairs with the largest Go excess, name each cause with its line count, measured and not estimated. Measured in `go-port/audit/X1-go-excess.md`: over the 30 pairs, error returns 4,012 lines, nil checks 2,483, explicit loops 2,159, struct declarations 939.
- [x] `internal/config` (13 lines, `PlexerTimeouts`) joins the backend package that uses it.
- [x] `internal/sessionview` (35 lines, one getter over `orchd.SessionView`) joins `internal/agent`, its one user. Gone: the package no longer exists.
- [x] `internal/table` (54 lines, `RenderTable`) joins `internal/text`.
- [x] `internal/bridge-bundles` (19 lines) joins `internal/adapters`.
- [x] `internal/protocol/lines` (12 lines) and `internal/protocol/shapes` (32 lines) join `internal/protocol/wire`. Gone: both packages are inside `internal/protocol/wire`.
- [x] `internal/processidentity`, `internal/processplace` and `internal/localprocess` are one decision chain: where a process runs and whether it lives. One package owns it. Done as far as the import graph allows: `localprocess` is merged into `processidentity`, its second `LocalProcess` type and the `ToTypes` conversion are deleted, and `types.LocalProcess` lost its runtime `__brand` field. `processplace` stays its own package because it reads the store and the store imports `processidentity`.
- [x] `internal/extensions/pi` (10 lines) and `internal/extensions/claude` (31 lines): rule on each with section 6's hook commands. Kept: Rule 10 puts per-harness code under `extensions/<harness>/`, and each is that harness's vocabulary.
- [x] Backend role wrappers: `backends/herdr/index.go:203,455`, `backends/orca/index.go:421,529` and `backends/tmux/index.go:190,386` each wrap every role in its own type and method. One role adapter serves the three. Kept: each role type is that backend's adapter for one port, and the accessor that returns nil is how a backend says it lacks the role.
- [x] The nullable pointer idiom, unpack, copy to a local, re-address: `backends/orca/index.go:176-190`, `backends/herdr/index.go:190-201`, `adapters/claude.go:70-90`. One helper.
- [x] `parity.tsv` requires one Go file per TypeScript file, which is why Go mirrors TypeScript's file layout instead of Go's. Done: the `go` column names Go packages. `check:parity` holds that every Go package is in a row and never looks at how a package splits into files, so Go files merge, split and rename freely inside a package, and many modules may port into one package.

## 17. Parity for more than two implementations

Evidence: `go-port/audit/T3-parity.md`.

- [x] The parity cases are the reusable part: `scripts/parity/**` prints `{calls:[{fn,args,result}]}` (`scripts/parity/calls.ts:1-29`). Write that output to committed JSON case files, so a port runs them with no bun and no TypeScript tree. Done: `bun run parity:cases` writes `packages/orch/parity-cases/`, and `check:parity-cases` fails when a file differs from what its script prints. Scripts marked `// parity: live` read the clock, PATH or home and have no file.
- [x] `internal/parity/parity.go:22-46` starts `bun <script>`. It reads the case file. Done: `parity.Calls` reads the case file; `parity.LiveCalls` runs the live and the store-seeded scripts.
- [ ] `check-parity.ts` fixes two roots and looks for Go test files. A third language adds a column to `parity.tsv` beside `go`, and its own entry for where its source and tests are. State: the hashes are gone and the Go column names packages, so what is Go-specific is two things: `GO_ROOTS` and `scriptsRunIn`. They become one table of ports when a second port exists. A table with one entry is a seam nothing varies across, so it is not built now. The case files already need no change for another language: a port reads `packages/orch/parity-cases/` and proves each file is run by one of its tests.
- [x] The hash stamp records that someone declared a pair matched; it compares no behavior (`check-parity.ts:62-89`, `:238-253`). A pair counts as matched only when a case file covers it and both sides pass. Done: the stamp is gone. `parity.tsv` holds `ts`, `go` and `note`; `check:parity` no longer hashes either side, and `parity:stamp` is deleted. A pair is held by its case file and the tests on both sides.
- [ ] `parity-baseline.json` accepts the gaps of sections 4 and 7. Done when it is empty. State: two entries, `src/worktrees/agent.ts` and `src/daemon/server/orchd.ts`, each with its reason in the line on function parity scripts above.

## 18. Harness and plexer ids

Rule 9: branch on a capability, never on an id. Evidence: `go-port/audit/T8-id-branches.md`.

- [x] `src/setup/notifiers.ts:356` and `internal/setup/notifiers.go:72` pick by plexer id. Ask for the notification capability. Done: both sides accept any id in the one plexer list, and Go's `NOTIFY_IDS` is built from it.
- [x] `src/setup/smoke.ts:16` and `internal/setup/smoke/smoke.go:46` hard-code `headless`. Pick the backend by the capability the smoke form needs. Done: the smoke spawn names `--form oneshot`, the form that runs with no terminal, and orchd places it on a backend that runs that form.
- [x] `src/daemon/server/setup.ts:317` checks the `headless` backend by id, and Go has no matching line: fix the TypeScript, then port it.
- [x] `internal/settings/schema.go:41,47` lists `herdr, tmux, orca` by hand. Read the generated registry.
