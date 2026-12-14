# TD-B: todo.md lines 63 to 102, settled against the code

Source: `go-port/todo.md` lines 63 to 102, the `- [ ]` lines only. Checked lines 79 to 81 and 89 were already `[x]` and are not rows here. Read-only: no build, test or git command was run.

Counts: 12 DONE, 7 OPEN, 1 PARTIAL, 1 BRYAN, 1 GONE. 22 rows.

## OPEN and PARTIAL

| todo | verdict | evidence | exact remaining change |
|---|---|---|---|
| 67 | OPEN | `packages/orch-go/internal/commands/verbs/events.go:89-95` `eventObject` round-trips `orchd.NotifyEvent` through `orchjson.Reshape[map[string]any]`; it feeds `events.go:154` and `notify.RenderEventLine`. `events.go:470-471` `renderEventJSON` does `json.Marshal(event)` and then re-reads the bytes with a decoder. | Pass the typed `orchd.NotifyEvent` to `notify.RenderEventLine` (make it take the typed event, or a typed view of it), and build the JSON line from the typed value in `renderEventJSON`. Remove `eventObject` and both round trips. |
| 90 | PARTIAL | `packages/orch-go/internal/commands/status/ordered.go:10-39` `orderedObject` and `statusJSONText` write keys in listed order, and `ordered_test.go` asserts it. | `status --json` is done. Not verified: the other JSON verbs. `internal/commands/verbs/settings.go` `printSettingsJSON` (line 1175) and the 12 files under `internal/commands` that use `map[string]any` still need a check against TypeScript's key order. |
| 91 | OPEN | `packages/orch-go/internal/daemon/server/ownership.go:68-76` `Start` builds `exec.Command` with no `SysProcAttr`, then `Process.Release()`. No `Setsid` or `Setpgid` exists anywhere under `internal/daemon/server`. The detach helpers exist elsewhere: `internal/backends/process_unix.go:13` (`Setsid`), `internal/backends/process_windows.go:13` (`CREATE_NEW_PROCESS_GROUP`), `internal/daemon/client/process.go:314` (`Setsid`). | Set the same detach attribute on the replacement command in `Start`, by calling the existing helper (do not write a third copy). |
| 92 | OPEN | `packages/orch-go/internal/store/connection.go:197` `s.opened = recordOpenedFile(s.orchDir)` runs only inside `Open` (`connection.go:169-200`). `OpenReadOnly` (`internal/store/open.go:41-50`) calls `newStore(db, false)` and never records the file, so `StoreReplaced` (`connection.go:87-95`) returns false for a read-only store. | Record the opened file identity in `OpenReadOnly` too, or state in `StoreReplaced`'s doc comment why read-only stores are exempt and whether the TypeScript side checks them. |
| 95 | OPEN | `packages/orch-go/internal/setup/io.go:137-142` `checkedByDefault` treats an unset `Checked` as checked, which matches TypeScript `packages/orch/src/setup/io.ts:93-104` (`checked !== false`). `packages/orch-go/internal/settings/shell/models.go:68-76` `checkedOptions` counts only `Checked != nil && *Checked` and passes the result to `AskMulti` at `models.go:102`. The two are copies of one rule that disagree. | In `models.go`, start the checked set from `checkedByDefault` (or move that one function to a shared place and call it from both). Delete `checkedOptions`. |
| 96 | OPEN | `packages/orch-go/internal/tui/terminal_windows.go:9-18`: `SetRawMode` and `TerminalSize` return `ErrWindowsTerminal`, `OnResize` returns a no-op stop func. | Implement the three on Windows with the console API, or state in the todo that they stay unsupported. |
| 97 | OPEN | `packages/orch-go/internal/types/pty.go:25` `PtyProcess` declares `Pid() int64`. `packages/orch-go/internal/pty/node-pty_windows.go:63` `Spawn` returns a `*windowsPtyProcess` as `types.PtyProcess`, and no `Pid` method exists in any `_windows.go` file under `internal/pty` (the only `Pid()` is `pty_unix.go:98`). | Add `func (p *windowsPtyProcess) Pid() int64` returning the child's process id. This is probably a compile error on Windows today. Confirming it needs a Windows build, which is BRYAN's. |
| 99 | OPEN | `packages/orch-go/internal/commands/verbs/settings.go:154-165` `SettingsEditorMode` takes the print path for a non-TTY stdin, and `util.IsTerminal` (`internal/util/ioctl_unix.go:27-35`) checks the file mode before any ioctl. No Go string produces "inappropriate ioctl". The failing call is not in the code I read. | Find the failing call by running `orch-go settings` with stdin and stdout not a terminal (BRYAN). Fix the call it names. |

## BRYAN

| todo | verdict | evidence | what Bryan does |
|---|---|---|---|
| 102 | BRYAN | A running list of verbs compared through both binaries. Source cannot settle it. | Run the remaining verbs through both binaries and paste the differences. |

## GONE

| todo | verdict | evidence |
|---|---|---|
| 94 | GONE | No Go function named `PromptConfirm` exists. `internal/setup/io.go` and `internal/tui/` and `internal/settings/shell/` have no yes/no select under that name. The only Go confirm is `internal/commands/grant.go:43-54` (`ConfirmFunc`, `ConfirmOnTerminal`), which is a separate prompt. Not verified: whether TypeScript's `packages/orch/src/commands/setup.ts:31` `promptConfirm` (used at line 79 for "Reap N now?") has a Go counterpart. |

## DONE

| todo | verdict | evidence |
|---|---|---|
| 65 | DONE | `packages/orch-go/internal/daemon/server/command-names.go` imports only `internal/orchd`. |
| 66 | DONE | One ioctl helper, `internal/util/ioctl_unix.go:18` `Ioctl`. `internal/tui/terminal_unix.go:17,22,52` and `internal/pty/pty_unix.go:35` all call it. No other `func ioctl` exists. |
| 68 | DONE | `internal/entities/backend_fake_test.go:10-18` `unexpectedBackend` holds a `*testing.T` and calls `t.Fatalf`. No test struct embeds a nil `types.Backend`. |
| 69 | DONE | `internal/commands/lock_test.go:42-48` re-runs the test binary itself (`os.Args[0]`) as the helper process. No `/bin/sh` appears in the file. It still starts a child process, but not a shell. |
| 70 | DONE | No `Skip` or `Skipf` in `internal/commands/index/council_parity_test.go`, `internal/council/*_test.go`, `internal/daemon/server/council/council_test.go` or `internal/store/council-rows_test.go`. The remaining skips are elsewhere, for example `internal/store/doctor-rows_test.go:100,127`. |
| 71 | DONE | `packages/orch-go/cmd/` holds `apigen`, `orch`, `orch-claude-hook`, `orch-codex-notify`, `orch-ding`, `orchd`. No `orch-status`. |
| 82 | DONE | `packages/orch-go/dupes-baseline.json` is `[]`. |
| 83 | DONE | `.fallow-dupes-baseline.json` at the root has empty `clone_groups`, `clone_fingerprints` and `normalized_clone_fingerprints`. `package.json:39` `fallow:dupes` gates on it. |
| 93 | DONE | `internal/store/connection.go:52-62` `forgetStore` removes one store and its file identity and does not reset the memo. `connection.go:65-81` `CloseAllStores` closes every writable store and calls `resetMemos()`. |
| 98 | DONE | `internal/pty/held-screen.go:78-86` `Serialize` calls `snapshot.Capture` and `snapshot.Replay` from `tuios.dev/vt v0.3.3` (`go.mod:11`). That library's `snapshot/capture.go:74` (margins), `:83-84` (protected cells), `:94` (saved cursor) and `:107-110` (guest colours) capture the state, and `apply.go:126-158` restores it. Not checked: the TypeScript replay side. |
| 100 | DONE | `internal/commands/verbs/settings.go:1147-1155` assigns only `project`, `global` or `default` as a row's source. No Go literal `"install"` exists outside struct tags. Confirming the 67 keys is BRYAN's run of `orch-go settings --json`. |
| 101 | DONE | `packages/orch-go/internal/orchd/constants.gen.go` (generated CLI JSON) says `Plexer id: herdr, tmux, orca, headless, held.`, matching `packages/orch/src/types/backend.ts:270` `BACKEND_IDS`. Confirming the help output is BRYAN's run of a rebuilt `orch-go help spawn`. |

## NEEDS

None for the generated files. No parity rows.

RESULT: done
FILES: go-port/audit/TD-B.md
PARITY ROWS: none
NEEDS: none
OPEN: 67 events.go:89, 90 status-or-verbs JSON order not verified for the other verbs, 91 ownership.go:68, 92 connection.go:197, 95 models.go:68, 96 terminal_windows.go:9, 97 node-pty_windows.go:35, 99 verbs/settings.go:154 (failing ioctl call not located), 102 BRYAN run needed
