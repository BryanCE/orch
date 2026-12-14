# go-port: what is left

Everything here lands before the port is done. Nothing is dropped; an item leaves this file only when its change has landed and `bun check` is clean. Each item names the check that proves it.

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
- [ ] Each consumer that reads a value to act on it (`*_ms` timeouts, caps, levels, model choices) is either served from the held state or subscribes to the change event, and applies a change at once. The `onChange` in `orchd.ts` (capacity, hosts, log level, model catalogues) is the start of this; every setting a running subsystem uses goes through it.
- [ ] A project change reaches only the `config.reloaded` log and capacity. Find each subsystem that holds a project-derived value and subscribe it.

## 0. No timers: event driven only

orch starts work because something happened: a write, a socket event, a process exit, a directory event. Wherever an event can tell the code what it waits for, the code waits on that event. A timer stays only where no event exists, and then it carries its reason.

`check:timers` (`packages/orch/scripts/check-timers.ts`, in `check:orch` and `check:go`) counts each timer primitive per file. A count must be covered by `packages/orch/timers-allowed.json` (kept on purpose, each with `{ count, reason }`) or `packages/orch/timers-baseline.json` (still to replace; only shrinks). The baseline started at 132: 61 TypeScript, 71 Go, in 87 files. Done when the baseline is `{}` and every allowed entry's reason holds.

- [x] Settings watch: the 5 s stat poll and the 250 ms debounce are gone on both sides. The directory event reloads at once; a file signature the last reload read is skipped. Go uses fsnotify.
- [ ] Outbox drain interval (`orchd.ts`, `orchd.go`): drain on the outbox write and on the event that makes a held row deliverable.
- [ ] Liveness tick (`status-report.ts`, `status-report.go`): exit events from the processes orchd holds, the harness link closing, the plexer's pane events. The reaping it does runs on the agent's end.
- [ ] Loop watchdog (`loop-watchdog.ts`, `loop-watchdog.go`): remove it, with its settings.
- [ ] `orch lock` poll: orchd answers the lock RPC when the lock frees.
- [ ] `wait`, reset, relaunch and clear polls (`handlers/wait`, `handlers/lifecycle`, `terminal-relaunch`): resolve on the agent's state event.
- [ ] Spawn attach poll (`commands/spawn/report`), opencode attach poll (`adapters/opencode-session`): resolve on the registration event.
- [ ] Socket and reach connect polls (`daemon/client/socket`, `reach`, `process`): orchd signals ready on the socket it opens.
- [ ] tmux status poll (`backends/tmux/index`): tmux hooks or control mode.
- [ ] Setup smoke poll (`setup/smoke`): the result event.
- [ ] Link ping and reconnect (`hosts/link`): socket close and error events.
- [ ] Daemon-client reconnect (`agent/daemon-client`, `daemon/client/rpc`): reconnect on orchd's ready event.
- [ ] Tools re-notify interval (`agent/tools`): notify on the event.
- [ ] Retry with delay (`retry.ts`, `retry.go` and every caller: daemon start, spawn models, model control, model catalogue, settings storage lock): replace each with the event the retry waits for.
- [ ] One-shot deadlines: RPC reply timeouts, ACP probe, opencode listen wait, silence and idle timers, notify and fetch timeouts, question waiters, wake, rpc `waitMs`, held ending, session close, abort gap, `outcome.ts`.
- [ ] Extensions: Claude mod retry and batch sleeps, pi live-render ticker, pi takeover render timer, pi monitor batch and timeout timers.
- [ ] Setup spinner (`setup/io.go`) and the clack spinner on the TypeScript side.
- [ ] Settings that only fed a timer go with it: `liveness_poll_ms`, `outbox_drain_ms`, `stall_ms`, `stall_poll_ms`, `lock_poll_ms`, `reset_poll_ms`, `spawn_attach_poll_ms`, `ping_interval_ms`, `retry_floor_ms` and the rest. Removing them changes the settings shape: Bryan runs `bun run protocol`.

## 1. Go cleanups and test fixes

- [ ] `internal/daemon/server/command-names.go` imports client package `commands`: Rule 21.
- [ ] Duplicate ioctl helper in `internal/tui/terminal_unix.go` and `internal/pty`.
- [ ] JSON round trips left from before `types.NotifyEvent` became the generated event.
- [ ] `internal/entities` test fakes embed a nil `types.Backend`, so an unexpected role panics.
- [ ] `internal/commands/lock_test.go` runs a real `/bin/sh`.
- [ ] Two council tests call `t.Skipf`.
- [ ] Delete `cmd/orch-status`; status lives in `cmd/orch` (plan step 5).

## 1a. Duplicated code

Two places computing the same thing is a bug (Rule 16). Both sides are gated in the workspace check now, each by a baseline that only shrinks:

- Go: `packages/orch-go/tools/dupes` (`check:go`) fails on two functions sharing a run of 50 tokens, with local names ignored. `dupes-baseline.json` holds the 253 pairs that were there when the gate landed; `bun run dupes:prune` deletes a pair once it is gone. Many are one hand-rolled idiom written again: sorted map keys, which is `slices.Sorted(maps.Keys(m))`; herdr, orca and tmux CLI wrappers that differ only by binary name.
- TypeScript: `fallow:dupes` runs in the workspace check against `.fallow-dupes-baseline.json`, re-saved in fallow's current key format. The old file matched none of the 58 groups, so the gate was off.
- [x] The eight Go log-field helpers are one `log.Fields`. The 16 hand-built `json.NewEncoder` + `SetEscapeHTML(false)` copies are one encoder in `internal/json`: `Stringify`, `Text`, `TextIndent`, `Quote`.
- [x] The two `installSettingsOf` copies, orchd adapters and doctor runner, are one `settings.InstallSettingsOf`.
- [x] The two Go doctor context builders, `doctor.ContextOf` and `doctorContextOf` in `handlers/machine.go`, are one: the handler adds the manifest and the runtime to `ContextOf`.
- [ ] Clear the Go baseline to `[]`.
- [ ] Clear the TypeScript baseline to empty.

## 2. Go differs from TypeScript

Listed with sources in `go-port/findings/open-after-compile.txt`.

- [x] Settings poll on a timer (done under 0).
- [ ] `status --json` writes keys alphabetically; TypeScript writes them in build order. Go marshals through maps. Fix with structs in TypeScript's key order, for every JSON verb.
- [ ] `DefaultOwnershipDeps.Start` starts the replacement orchd without detaching it from the process group.
- [ ] `StoreReplaced` tracks only stores opened with `Open`, not `OpenReadOnly`.
- [ ] Store memo resets on every `Close`; TypeScript has `closeAllStores`.
- [ ] `PromptConfirm` is a Yes/No select; `io.ts` has no `promptConfirm`.
- [ ] `PromptMultiselect` checks an option unless `Checked` is false; the settings shell checks only `Checked == true`.
- [ ] Windows: TUI `SetRawMode`, `TerminalSize`, `OnResize` are unimplemented.
- [ ] Windows pty has no `Pid()`.
- [ ] Held screen replay drops margins, the saved cursor, protected cells and guest palette colours.

## 3. Exported TypeScript functions with no Go function: 53

Listed as `no Go func` in `packages/orch-go/parity-baseline.json`. Each is ported, renamed to match, or marked TypeScript only. TypeScript-only functions such as `Orm` and `OrmForRead` need an exemption column in `parity.tsv`, so they leave the baseline. Done when the baseline has no `no Go func` line.

## 4. Parity scripts no Go test runs: 15

Listed as `no Go test runs it` in the baseline: `daemon/server/event-bus`, `loop-watchdog`, `question-waiters`, `status-events`, `wake`, `pty/node-pty`, `setup/doctor-wizard`, `shared/host-authorize`, `lookup`, `prerequisites`, `shell-prompt`, `space`, `tiling`, `versions`, and `store/fixture` (check first whether the check misreads it as orphaned).

## 5. Go-only rows in `parity.tsv`: 38

- [ ] Attach to the module they port, so their edits are held: `store/write-queue.go`, `presence-rows.go`, `doctor-rows.go`, `grants/grants.go`, `daemon/dial.go`, `daemon/server/guard.go`, `notifier-options.go`, `state-functions.go`, and any other that ports a TypeScript module.
- [ ] Truly Go-only code (`apigen`, `internal/schema`, `internal/parity`, `settings/fileschema`): a test holds it to what zod and the TypeScript side report.

## 6. Hook commands not ported

- [ ] Claude Code's hook command: `extensions/claude/hooks.ts`, `transcript-usage.ts`, `event-summary.ts`, `stop.ts`, `tool-gate.ts` (about 410 lines with Codex). A Go `cmd/`, a parity test, rows in `parity.tsv`.
- [ ] Codex's notify command: `extensions/codex/index.ts`. The same.

## 7. Modules with no parity test: 230

Listed as `no parity test` in the baseline. Done when the baseline has no `no parity test` line.

- [ ] orchd harness: the TypeScript CLI tests run against the Go orchd; a missing route answers `NOT_PORTED` (plan, "Parity tests"). Covers most of the 80 in `src/daemon/server`.
- [ ] Verb harness: one stub orchd, compare stdout and exit code for text and `--json`. Covers the verbs under `src/commands`.
- [ ] Function parity scripts and Go tests for the rest (`settings/shell` and the others).
- [ ] Run as an orch fleet, one lane per directory, after the two harnesses land.

## 8. Generated rows

Held by `apigen -check`. Nothing open.

## 9. Found by using orch-go

The work on this port runs through `orch-go`. Each weak spot it shows goes here.

- [ ] The outbox's `next_attempt_at` column and `retryDelay`/`retryAt` exist only for the timed drain. Once a failed row waits for its target's next event, the column is dead data: the schema change and migration are Bryan's (`bun db:gen`).
- [ ] `docs/effect-v4.md` phase 2 maps the outbox drain, the liveness tick and `watchSettings` to `Effect.repeat(…, Schedule.spaced(ms))`. That contradicts section 0, so it gets rewritten to match: event driven, no schedules.
- [ ] The `daemon status` protocol reports `subsystems.settingsWatch`, which now reports `handler.following()`. Renaming the key changes the protocol: Bryan runs `bun run protocol`.
- [x] The `tool-gate` lock ruling wrapped `orch-go lock -- …` in the TypeScript `orch lock` again, nesting two locks on one name. `ASKED_LOCK` in `policy/command-gate`, both sides, leaves a command that already asks `orch` or `orch-go` for the lock alone.
- [ ] The ruling still wraps a bare gated command in the TypeScript `orch lock`, whatever CLI the caller uses. It should name the caller's CLI.
- [ ] The ruling matches gated text anywhere in a command: a script whose body merely contains a gated command's text is wrapped whole. It should match a command word, not a substring.
- [ ] A worker's verify step runs `workers.verify_commands` over the files it edited whatever their language: an orch-go agent that edited only Go files gets `bunx oxlint: No files found to lint` and reports `blocked`. A verify command should run over the files it lints, or a Go edit should get its own command (`gofmt -l`).
- [ ] An agent that edits Go cannot compile it (no go command is its to run), so a wave lands with what only a compiler catches: an import nothing uses, a package used with no import, and a deleted helper still called from another file of the same package (D4 left `viewOf`, `viaJSON`, `asWire` callers in `space.go`, `session.go`, `grant-signer.go`; D5 left `sortedKeys` callers in apigen). Each surfaced one package per `bun check`. A Go verify command that type-checks the edited packages would catch them in the agent's own turn.
- [ ] Two agents running `bunx tsc` at once queue on the lock, and the second reports `blocked: orch lock: holding "bunx tsc"` though nothing failed. A verify step that waits on a lock should report waiting, not blocked.
- [ ] While orchd is down, the Claude hook refuses every tool call, edits included, with "orchd did not answer". A build that breaks orchd leaves the agent unable to fix the break. A tool call that changes no agent, process or fleet state must not depend on orchd answering.
