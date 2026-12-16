# Bugs

Every known bug in orch (TypeScript, `packages/orch`) and orch-go (Go, `packages/orch-go`), one
small task each. The order of work is in [REVIEW.md](REVIEW.md), section "The task list".

How to fix each bug (repo rules and the `quality`/`tdd` skills):
1. Write the failing test first, at the module's interface.
2. Fix the cause at its owner. Search for every other place the same cause lives and fix those
   in the same change.
3. When both builds have the bug, fix both in one change.
4. Run the linter on the touched files and the tests of the touched packages. Bryan runs the full
   check (`bun check`).

Columns: **Build** is where the bug lives. **Found** is how it was found: `run` (seen in a real
run), `code` (read in the code and checked), `log` (in the 13:29 check log, `errors.md`).

---

## A. Test-data bugs (fix these first: they block the check)

### B1 Test daemons cannot open their socket on Windows
Build: Go tests. Found: log (130 of 247 failure lines).
Symptom: `listen unix C:\Users\Bryan\AppData\Local\Temp\TestCmdAbortParity91_10_32_...\001\orchd.sock: bind: invalid argument`.
Cause: tests put the daemon socket under `t.TempDir()`, whose Windows path is longer than the
AF_UNIX path limit (108 bytes).
Fix: the one helper that starts a test orchd makes a short socket directory
(`os.MkdirTemp("", "o")`). Find it: `grep -rn 'orchd.sock' --include=*_test.go packages/orch-go`
and `packages/orch-go/internal/testenv`.
Done when: no test fails with `bind: invalid argument` on Windows.

### B2 Parity cases are recorded on Linux only
Build: TS scripts, Go tests. Found: log.
Symptom: Windows answers fail against Linux values: `\orch\logs\agent123456.log` against
`/orch/logs/agent123456.log` (`logPathOf`), `councilDirectory`, `extensionBundlePath`, `hostOs`
`windows` against `linux`, `garm.exe` against `garm`, `C:\tmp` against `/tmp`, `orca` against
`orca-ide`, `daemonDiscoveryFiles`, `endpointPaths`, `worktreeProvider`, `readOnlyGate`.
Cause: the TS scripts in `packages/orch/scripts/parity/` print host-dependent values, and the
cases were saved on one host. `packages/orch/scripts/parity-machine.ts` (`machineValues`) exists
for this and is not used everywhere.
Fix: every host-dependent value goes through `machineValues`; save one case file per host OS; the
Go test reads the file for `runtime.GOOS`.
Done when: the parity cases pass on Windows and on Linux.

### B3 Codex shim test expects invalid TOML
Build: Go test. Found: log.
Symptom: `codex_shim_test.go:58, 76` want `notify = ["C:\Users\..."]`; Go writes
`notify = ["C:\\Users\\..."]`.
Cause: the test is wrong. `\U` is not a valid TOML escape. Go is right, and TypeScript is right
too (`codex-notify.ts:92` uses `JSON.stringify`).
Fix: build the expected line with the same escaping (`strconv.Quote` or a JSON encode of the
path).
Done when: the test passes on Windows and Linux.

### B4 Host table test reads the real clock
Build: Go test. Found: log.
Symptom: `formatHostsTable` got `20802d ago`, want `20801d ago`.
Cause: the test compares against a value computed from the real clock.
Fix: pass a fixed `now` into `formatHostsTable` (G3 in REVIEW.md).
Done when: the test gives the same answer on any date.

### B5 Worktrunk "unavailable" answers differ by host
Build: Go test. Found: log.
Symptom: `worktrunk_test.go:24` (14 lines): Go returns
`could not find worktrunk: tried /bin/sh -c ...`; the case wants no message.
Cause: the fixture names `/bin/sh -c`, which exists on Linux and not on Windows.
Fix: part of B2: the fixture names a command through `machineValues`.
Done when: the test passes on Windows and Linux.

---

## B. Wrong behaviour seen in a run

### B6 `orch-go settings` prints integer settings as floats
Build: Go. Found: run.
Symptom: `retention.sweep_interval_ms 3.6e+06` (TS: `3600000`). Also
`retention.ended_agent_rows_ms`, `links.resume_max_age_ms`, `daemon.subscriber_queue_bytes`,
`attach.queue_bytes`.
Cause: `fmt.Sprint(float64(held))` at `packages/orch-go/internal/settings/display.go:57` and
`fmt.Sprint(tree.Num)` at `:40`. The `floatverb` guard checks only `%v` in format strings.
Fix: first extend `tools/floatverb` to also flag `fmt.Sprint`, `Sprintln`, `Print`, `Fprint` of a
float, and see it go red on these two lines (64 such calls to check). Then print numbers through
one formatter.
Done when: both builds print `3600000`; `floatverb` is green with no baseline entry.

### B7 `orch-go settings` sorts map keys
Build: Go. Found: run.
Symptom: `defaults.models`, `models.allowed`, `models.preferred`, `council.models` print
`{"claude":...,"pi":...}` in Go and `{"pi":...,"claude":...}` in TS.
Cause: the Go path turns the object into a Go map; `encoding/json` sorts map keys.
Fix: keep the settings tree ordered (`schema.Value` has ordered `Keys`) through to the print.
Done when: both builds print the same line.

### B8 Parallel `dispatch --rename` fails on half the agents and keeps the rename
Build: TS (check Go). Found: run.
Symptom: ten parallel `orch dispatch <a> --rename <b> ...` to idle agents: five print
`Reset <b> failed: it did not become ready within 75s; its last state is idle. Run orch abort...`.
The five agents keep the new name and the old task. The same five, sent one at a time, work.
Cause: resets wait behind each other and the 75 s budget counts the wait. Rename and dispatch are
two writes.
Fix: the budget starts when this agent's reset starts; rename and task land in one write, or a
refused dispatch changes nothing.
Done when: ten parallel dispatches to idle agents all land, and a failed dispatch leaves the name.

### B9 Dispatch timeout text names no cause
Build: TS (check Go). Found: run (2026-10-16 and again 2026-12-16).
Symptom: `did not become ready within 75s` for a busy agent and for an idle one. The advice
(`orch abort`) is wrong for an idle agent.
Fix: the refusal names the cause it saw (busy in a turn, waiting on another reset, bridge gone)
and the step for that cause.
Done when: each cause has its own text, with a test per cause.

### B10 `spawn` prints `all spawns failed` with no reason
Build: TS (check Go). Found: run (2026-10-16, not re-checked).
Fix: the failure line carries each agent's cause (cap, tab, bridge).

### B11 `dispatch --model` across harnesses gives no hint
Build: TS (check Go). Found: run (2026-10-16, not re-checked).
Symptom: `orch dispatch <pi agent> --model claude/haiku` refuses with the pi model list.
Fix: the refusal says a harness change needs `orch close` and `orch spawn --harness claude`.

### B12 `workers.verify_commands` runs on agents that edited nothing
Build: TS (check Go). Found: run (2026-10-16, not re-checked).
Symptom: a read-only agent ran `bunx oxlint`, it failed, and the agent reported `blocked`.
Fix: verify runs only when the agent edited files, and only over those files.

### B13 `spawn --with <name>=<path>` with an unknown name fails as a missing file
Build: TS (check Go). Found: run.
Symptom: `--with rules=/tmp/x` gives `ENOENT ... stat '/mnt/c/dev/personal/orch/rules=/tmp/x'`.
Cause: `referencesByAgent` (`packages/orch/src/commands/spawn/flags.ts:176`) treats an unknown
agent name as part of the path. The help says only `--with [<name>=]<path>`.
Fix: refuse `--with rules=...: rules is not an agent of this spawn (a, b, c)`; the help says
`<name>` is an agent name.

### B14 `dispatch` to a connected agent prints `Queued`
Build: TS (check Go). Found: run.
Symptom: every dispatch to an idle, connected agent printed `Queued ... takes it from its
outbox`. `orch help dispatch` says `Queued` means the bridge is not connected.
Fix: print `Delivered` when the bridge takes it, or correct the help.

---

## C. Wrong behaviour found in the code

### B15 A failed store read tells `clean` that no agent is live
Build: both. Found: code.
Where: `packages/orch-go/internal/store/connection.go:230` (`LivePresenceHolders`),
`packages/orch/src/store/connection.ts:153`.
Effect: `clean` decides a store rebuild is safe while workers run.
Fix: return the error; `clean` refuses the rebuild when it cannot read.

### B16 A failed store read gives "no space"
Build: both. Found: code.
Where: `packages/orch-go/internal/identity/self/self.go:77-79` (`SpaceOfAgent`),
`packages/orch/src/identity/self.ts:42-48`.
Effect: governance treats the agent as unscoped. The comment above the Go function says this
exact mistake once produced a fictional "local" space.
Fix: return the error; absence and failure are two answers.

### B17 `orch doctor` reports a failed queue read as "ok, no queue"
Build: both. Found: code.
Where: `packages/orch-go/internal/daemon/server/doctor/presence.go:83-85`,
`packages/orch/src/daemon/server/doctor/presence.ts:74`,
`packages/orch/src/daemon/server/doctor/unrunnable-tasks.ts:29` (and its Go twin).
Fix: a failed read is a failed check with the error text.

### B18 `orch doctor` never names the missing notify field
Build: both. Found: code.
Where: `/requires (\\w+)$/` at `packages/orch/src/daemon/server/doctor/notify.ts:45`,
`` `requires (\\w+)$` `` at `packages/orch-go/internal/daemon/server/doctor/notify.go:26`. The
pattern wants a literal backslash, so it never matches. The Go comment says it copies the bug on
purpose; `notify_test.go:37` asserts the wrong text.
Fix: `requires (\w+)$` in both; both tests expect `add url = "..."`.

### B19 `orch-go` delivers a malformed outbox write
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/handlers/write.go:49-56, 164-174`
(`textPayload`, `textWriteOf` check only `Action`). TS parses with `OUTBOX_PAYLOAD`
(`write.ts:107`).
Effect: `{"action":"dispatch"}` with no text delivers an empty prompt.
Fix: decode with the generated `OutboxPayload`; delete `textPayload`.

### B20 `orch-go status --json` prints an absent cwd as `""`
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/fleet-rows.go:225` `orchd.Some(cwd)`; TS
`fleet-rows.ts:127` writes `null`.
Fix: `orchd.NonEmpty(cwd)`.

### B21 `orch-go status` labels every unknown row kind "spawned agent"
Build: Go. Found: code.
Where: `packages/orch-go/internal/commands/status/table.go:125-135` (`default`); TS
`status/table.ts:83-95` ends in a `never` check.
Fix: a sealed kind, an exhaustive switch, an error for an unknown wire kind.

### B22 `orch-go` spawn: a failed cleanup replaces the launch refusal
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/spawn/index/index.go:823-827` joins
`close empty spawn group: ...` into the error; TS `spawn/index.ts:349-350` keeps
`all spawns failed: ...`.
Fix: keep the launch refusal; log the cleanup failure.

### B23 TS liveness checks stop for good after one failed pass
Build: TS. Found: code.
Where: `packages/orch/src/daemon/server/status-report.ts:261, 284-287`: `arm` runs `pass()` and
re-arms only after it returns, so one throw stops all later passes.
Fix: re-arm in `finally`, log the failure.

### B24 orchd keeps ownership and a running server when startup fails
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/orchd/orchd.go:262-270, 483-543, 549-572`.
`claimAndServe` returns a raw error after `CloseOrphanedHostLinks` or `Hosts.Follow` fails, with
the RPC server up and ownership held.
Fix: a rollback that closes in reverse build order (G1 in REVIEW.md).

### B25 ACP `Reopens` treats a probe failure as "cannot reopen"
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/acp-driver.go:159-162` returns `false, nil` on
any probe error; `acp-driver_test.go` `TestAcpDriverReopens` asserts it.
Fix: return the error, or a third answer for "unknown".

### B26 Dispatch and message to a target that fails to resolve go to the raw text
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/handlers/write.go:505-511` (`placedKey` keeps
the raw target on every error, not only "names no agent").
Fix: keep the raw target only for the "no agent" answer; return other errors.

### B27 A malformed host event goes on with key `""`
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/host-events.go:420-425` (`eventKey`),
used by `ApplyHostEvent`.
Fix: `eventKey` returns an error; `ApplyHostEvent` drops the event before store access.

### B28 A settings read error gives a screen queue of 0 bytes
Build: Go. Found: code.
Where: `packages/orch-go/internal/daemon/server/handlers/screen.go:233-237`.
Fix: read settings before attach and return the error.

### B29 `orch-go events` drops a pending question when its event fails to build
Build: Go. Found: code.
Where: `packages/orch-go/internal/commands/verbs/events.go:608, 625-626` returns
`orchd.NotifyEvent{}`; decode errors at `:89-127` also become empty events.
Fix: return `(orchd.NotifyEvent, error)` and report it at the stream.

### B30 `orch events` emits after `close()`
Build: TS. Found: code.
Where: `packages/orch/src/commands/events.ts:309, 355-368`: replay-position and pending-question
RPCs start with `void ...then(...)`; `close()` stops only the live subscription.
Fix: the transport owns those promises; `close()` cancels them and waits.

### B31 The agent acknowledges a delivery with an unknown action
Build: Go (check TS). Found: code.
Where: `packages/orch-go/internal/agent/presence.go:561-601` (`deliveryPayload.action` is a free
string; `routeDelivery` acks unknown actions).
Fix: parse into action variants; refuse an unknown action.

### B32 Council stop: any mode except `"rounds"` means score mode
Build: Go (check TS). Found: code.
Where: `packages/orch-go/internal/council/stop.go:12-49, 100-123`.
Fix: parse the mode once into a closed type; refuse an unknown mode.

### B33 `RetryingSync` with zero attempts dereferences a nil error
Build: Go. Found: code. Latent.
Where: `packages/orch-go/internal/retry/retry.go:32-33` calls `last.Error()`; with
`policy.Attempts <= 0` the loop never runs and `last` is nil.
Fix: a policy type that cannot hold fewer than one attempt.

### B34 Possible data race on a connection's bridge
Build: Go. Found: code, not proven.
Where: `packages/orch-go/internal/daemon/server/rpc.go:529-537` reads and clears `state.bridge`
without `state.mu`; `attachRequest` writes it without the lock; `rpcServer.Close` can run the
detach at the same time.
Fix: prove it first with `go test -race ./internal/daemon/server/...`; then hold the lock.

---

## D. Requests (not bugs)

- Queue scoping by `--model`/`--harness` so one queue feeds a mixed fleet (2026-10-16).
- Host exhaustion with many agents (2026-10-16): `fleet.min_free_memory_mb` and the memory field
  of `orch status --capacity` now exist. Check whether this is done.
