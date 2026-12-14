# W20: every command, whole, against the fake orchd

Read `go-port/audit/AGENT-RULES.md`. New files only: per command module one parity script
`packages/orch/scripts/parity/commands/<path>-command.ts` and one Go test `<module>_parity_test.go`
beside the Go command. Change no source file. Run nothing.

## K rule
The model pair is `packages/orch/scripts/parity/commands/grant.ts` with
`packages/orch-go/internal/commands/grant_parity_test.go`, and the kit is
`packages/orch/scripts/parity/commands/against-fake.ts` (TypeScript) with `clienttest.ServeAnswers` and
`CaptureStdout` (Go). Read all four before you write. A second model, for a command in a sub-package:
`scripts/parity/commands/status/index-command.ts` with `internal/commands/status/index_parity_test.go`.

For each command function, record these cases, each as: the arguments, what the command printed, what
it sent to orchd, and its error text when it failed.
1. The plain form with the answers it needs from orchd, text output.
2. The same with `--json`, when the command takes `--json`.
3. One refusal from orchd (the fake refuses the command's first method).
4. Each argument error the command reports before it asks orchd (a missing name, an unknown flag).

An answer the fake gives must satisfy that method's result schema in
`packages/orch/src/protocol/methods.ts`: read it and build the smallest valid value. Fixed values only:
no clock, no random, no path of this machine.

Safety, binding: the command runs in-process against the fake orchd and nothing else. No case may reach
code that starts a process, opens a terminal prompt, reads a key, opens an editor, runs ssh, or reaches
a plexer. Read the command's body first. For a command that does any of that after it parses its
arguments, record only the argument errors of point 4, and say so in your report. If even those are not
reachable safely, answer `none: <function>: <file:line of what it does>`.

Find the Go twin of a command by its name in PascalCase under `packages/orch-go/internal/commands/`
(`cmdClose` is `CmdClose`). The Go test is in that function's package.

Report: one line per command function: `done: <function> <script> <go test> <n cases>`,
`args-only: <function> <why>`, or `none: ...`. Then any `bug: <file:line> <what differs>` you can see
by reading both sides.

## K1
`cmdOrchs` (`src/commands/orchs.ts`), `cmdRuns` (`src/commands/runs.ts`), `cmdResult`, `cmdQuestions`,
`cmdTail`, `cmdSession` (`src/commands/results.ts`). `cmdLogs` (`src/commands/logs.ts`): argument errors only.

## K2
`cmdDetach`, `cmdReap` (`src/commands/lease.ts`), `cmdWait` (`src/commands/lifecycle/index.ts`),
`cmdRestart` (`lifecycle/reload.ts`), `cmdNew` (`lifecycle/reset.ts`), `cmdClose`, `cmdAbort`
(`lifecycle/close.ts`), `cmdRename` (`lifecycle/rename.ts`).

## K3
`cmdPipe`, `cmdMessage`, `cmdModel`, `cmdDispatch` (`src/commands/control.ts`), `cmdQueue`
(`src/commands/queue.ts`), `cmdSpace` (`src/commands/space.ts`).

## K4
`cmdPane`, `cmdKeys`, `cmdPeek`, `cmdTab`, `cmdFocus`, `cmdZoom`, `cmdMove` (`src/commands/panes.ts`).

## K5
`cmdModels` (`src/commands/models.ts`), `cmdCouncil` (`src/commands/council.ts`), `cmdNotify`
(`src/commands/events.ts`), `cmdSettings` (`src/commands/settings.ts`): only the forms that name a key
or a value on the command line; the form with no arguments opens the settings shell and is left out.
`cmdEvents`, `cmdMonitor` (`src/commands/events.ts`): they hold a subscription open; argument errors only.

## K6
`cmdSpawn`, `cmdTile` (`src/commands/spawn/index.ts`): the forms the fake can answer; a form that waits
on a pane or a terminal is left out.
Argument errors only: `cmdDoctor` (`src/commands/doctor.ts`), `cmdDaemon`, `cmdWork`
(`src/commands/daemon.ts`), `cmdHost` (`src/commands/host.ts`), `cmdSetup` (`src/commands/setup.ts`),
`cmdAttach` (`src/commands/attach.ts`), `cmdStatusLive` (`src/commands/status/live.ts`).

# One command each

Each section below is ONE command function. The K rule and its safety paragraph bind. Write exactly two files:
the script and the Go test the section names. The script is short: copy the shape of
`packages/orch/scripts/parity/commands/grant.ts` (a `cases` list of `{ args, answers }`, one `againstFake` run per case).
The Go test copies the shape of `packages/orch-go/internal/commands/grant_parity_test.go`.
Three to five cases: one success in text, one success with `--json` if the command takes it, one where the fake has no answer (`answers: {}`), and one argument error.
A command that talks to orchd is safe here: the orchd is the fake, and the fake reaches nothing.

## M1 cmdOrchs
- TypeScript: `cmdOrchs` in `packages/orch/src/commands/orchs.ts`. Script: `packages/orch/scripts/parity/commands/orchs-command.ts`.
- Go: `CmdOrchs` in `packages/orch-go/internal/commands/orchs.go`. Test: `packages/orch-go/internal/commands/orchs_command_parity_test.go`.

## M2 cmdRuns
- TypeScript: `cmdRuns` in `packages/orch/src/commands/runs.ts`. Script: `packages/orch/scripts/parity/commands/runs-command.ts`.
- Go: `CmdRuns` in `packages/orch-go/internal/commands/runs.go`. Test: `packages/orch-go/internal/commands/runs_command_parity_test.go`.

## M3 cmdResult
- TypeScript: `cmdResult` in `packages/orch/src/commands/results.ts`. Script: `packages/orch/scripts/parity/commands/result-command.ts`.
- Go: `CmdResult` in `packages/orch-go/internal/commands/verbs/results.go`. Test: `packages/orch-go/internal/commands/verbs/result_command_parity_test.go`.

## M4 cmdQuestions
- TypeScript: `cmdQuestions` in `packages/orch/src/commands/results.ts`. Script: `packages/orch/scripts/parity/commands/questions-command.ts`.
- Go: `CmdQuestions` in `packages/orch-go/internal/commands/verbs/results.go`. Test: `packages/orch-go/internal/commands/verbs/questions_command_parity_test.go`.

## M5 cmdTail
- TypeScript: `cmdTail` in `packages/orch/src/commands/results.ts`. Script: `packages/orch/scripts/parity/commands/tail-command.ts`.
- Go: `CmdTail` in `packages/orch-go/internal/commands/verbs/results.go`. Test: `packages/orch-go/internal/commands/verbs/tail_command_parity_test.go`.

## M6 cmdWait
- TypeScript: `cmdWait` in `packages/orch/src/commands/lifecycle/index.ts`. Script: `packages/orch/scripts/parity/commands/wait-command.ts`.
- Go: `CmdWait` in `packages/orch-go/internal/commands/lifecycle/index.go`. Test: `packages/orch-go/internal/commands/lifecycle/wait_command_parity_test.go`.

## M7 cmdRestart
- TypeScript: `cmdRestart` in `packages/orch/src/commands/lifecycle/reload.ts`. Script: `packages/orch/scripts/parity/commands/restart-command.ts`.
- Go: `CmdRestart` in `packages/orch-go/internal/commands/lifecycle/reload.go`. Test: `packages/orch-go/internal/commands/lifecycle/restart_command_parity_test.go`.

## M8 cmdNew
- TypeScript: `cmdNew` in `packages/orch/src/commands/lifecycle/reset.ts`. Script: `packages/orch/scripts/parity/commands/new-command.ts`.
- Go: `CmdNew` in `packages/orch-go/internal/commands/lifecycle/reset.go`. Test: `packages/orch-go/internal/commands/lifecycle/new_command_parity_test.go`.

## M9 cmdClose
- TypeScript: `cmdClose` in `packages/orch/src/commands/lifecycle/close.ts`. Script: `packages/orch/scripts/parity/commands/close-command.ts`.
- Go: `CmdClose` in `packages/orch-go/internal/commands/lifecycle/close/close.go`. Test: `packages/orch-go/internal/commands/lifecycle/close/close_command_parity_test.go`.

## M10 cmdAbort
- TypeScript: `cmdAbort` in `packages/orch/src/commands/lifecycle/close.ts`. Script: `packages/orch/scripts/parity/commands/abort-command.ts`.
- Go: `CmdAbort` in `packages/orch-go/internal/commands/lifecycle/close/close.go`. Test: `packages/orch-go/internal/commands/lifecycle/close/abort_command_parity_test.go`.

## M11 cmdRename
- TypeScript: `cmdRename` in `packages/orch/src/commands/lifecycle/rename.ts`. Script: `packages/orch/scripts/parity/commands/rename-command.ts`.
- Go: `CmdRename` in `packages/orch-go/internal/commands/lifecycle/rename.go`. Test: `packages/orch-go/internal/commands/lifecycle/rename_command_parity_test.go`.

## M12 cmdPipe
- TypeScript: `cmdPipe` in `packages/orch/src/commands/control.ts`. Script: `packages/orch/scripts/parity/commands/pipe-command.ts`.
- Go: `CmdPipe` in `packages/orch-go/internal/commands/control/control.go`. Test: `packages/orch-go/internal/commands/control/pipe_command_parity_test.go`.

## M13 cmdMessage
- TypeScript: `cmdMessage` in `packages/orch/src/commands/control.ts`. Script: `packages/orch/scripts/parity/commands/message-command.ts`.
- Go: `CmdMessage` in `packages/orch-go/internal/commands/control/control.go`. Test: `packages/orch-go/internal/commands/control/message_command_parity_test.go`.

## M14 cmdModel
- TypeScript: `cmdModel` in `packages/orch/src/commands/control.ts`. Script: `packages/orch/scripts/parity/commands/model-command.ts`.
- Go: `CmdModel` in `packages/orch-go/internal/commands/control/control.go`. Test: `packages/orch-go/internal/commands/control/model_command_parity_test.go`.

## M15 cmdDispatch
- TypeScript: `cmdDispatch` in `packages/orch/src/commands/control.ts`. Script: `packages/orch/scripts/parity/commands/dispatch-command.ts`.
- Go: `CmdDispatch` in `packages/orch-go/internal/commands/control/control.go`. Test: `packages/orch-go/internal/commands/control/dispatch_command_parity_test.go`.

## M16 cmdQueue
- TypeScript: `cmdQueue` in `packages/orch/src/commands/queue.ts`. Script: `packages/orch/scripts/parity/commands/queue-command.ts`.
- Go: `CmdQueue` in `packages/orch-go/internal/commands/queue.go`. Test: `packages/orch-go/internal/commands/queue_command_parity_test.go`.

## M17 cmdSpace
- TypeScript: `cmdSpace` in `packages/orch/src/commands/space.ts`. Script: `packages/orch/scripts/parity/commands/space-command.ts`.
- Go: `CmdSpace` in `packages/orch-go/internal/commands/verbs/space.go`. Test: `packages/orch-go/internal/commands/verbs/space_command_parity_test.go`.

## M18 cmdDetach
- TypeScript: `cmdDetach` in `packages/orch/src/commands/lease.ts`. Script: `packages/orch/scripts/parity/commands/detach-command.ts`.
- Go: `CmdDetach` in `packages/orch-go/internal/commands/lease.go`. Test: `packages/orch-go/internal/commands/detach_command_parity_test.go`.

## M19 cmdReap
- TypeScript: `cmdReap` in `packages/orch/src/commands/lease.ts`. Script: `packages/orch/scripts/parity/commands/reap-command.ts`.
- Go: `CmdReap` in `packages/orch-go/internal/commands/lease.go`. Test: `packages/orch-go/internal/commands/reap_command_parity_test.go`.

## M20 cmdSession
- TypeScript: `cmdSession` in `packages/orch/src/commands/results.ts`. Script: `packages/orch/scripts/parity/commands/session-command.ts`.
- Go: `CmdSession` in `packages/orch-go/internal/commands/verbs/results.go`. Test: `packages/orch-go/internal/commands/verbs/session_command_parity_test.go`.

Go note for every M section: read the Go command's signature before you write its test. Some commands
take `types.Services` and some take `types.DaemonClient`; build the value the signature names. Both are
struct literals with `OrchDir` and `Settings` (`clienttest.DefaultSettings(dir)`).

Go note: every Go command writes through `commands.Stdout`; capture it with `commands.CaptureStdout(func() { ... })` (inside package `commands`: `CaptureStdout`).
A pane command asks orchd, and here orchd is the fake: the whole command is safe to run, not only its argument errors.

## M21 cmdModels
- TypeScript: `cmdModels` in `packages/orch/src/commands/models.ts`. Script: `packages/orch/scripts/parity/commands/models-command.ts`.
- Go: `CmdModels` in `packages/orch-go/internal/commands/verbs/models.go`. Test: `packages/orch-go/internal/commands/verbs/models_command_parity_test.go`.

## M22 cmdNotify
- TypeScript: `cmdNotify` in `packages/orch/src/commands/events.ts`. Script: `packages/orch/scripts/parity/commands/notify-command.ts`.
- Go: `CmdNotify` in `packages/orch-go/internal/commands/verbs/events.go`. Test: `packages/orch-go/internal/commands/verbs/notify_command_parity_test.go`.

## M23 cmdCouncil
- TypeScript: `cmdCouncil` in `packages/orch/src/commands/council.ts`. Script: `packages/orch/scripts/parity/commands/council-command.ts`. Cover `round`, `message`, `scores` and `close`. Leave out `convene`.
- Go: `CmdCouncil` in `packages/orch-go/internal/commands/index/council.go`. Test: `packages/orch-go/internal/commands/index/council_command_parity_test.go`.

## M24 cmdSettings
- TypeScript: `cmdSettings` in `packages/orch/src/commands/settings.ts`. Script: `packages/orch/scripts/parity/commands/settings-command.ts`. Only forms that name a key or a value on the command line and open no prompt: read one key, set one key at the root scope, the `--json` list. Never the form with no arguments.
- Go: `CmdSettings` in `packages/orch-go/internal/commands/verbs/settings.go`. Test: `packages/orch-go/internal/commands/verbs/settings_command_parity_test.go`.

## M25 cmdPeek
- TypeScript: `cmdPeek` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/peek-command.ts`.
- Go: `CmdPeek` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/peek_command_parity_test.go`.

## M26 cmdKeys
- TypeScript: `cmdKeys` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/keys-command.ts`.
- Go: `CmdKeys` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/keys_command_parity_test.go`.

## M27 cmdTab
- TypeScript: `cmdTab` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/tab-command.ts`.
- Go: `CmdTab` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/tab_command_parity_test.go`.

## M28 cmdFocus
- TypeScript: `cmdFocus` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/focus-command.ts`.
- Go: `CmdFocus` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/focus_command_parity_test.go`.

## M29 cmdZoom
- TypeScript: `cmdZoom` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/zoom-command.ts`.
- Go: `CmdZoom` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/zoom_command_parity_test.go`.

## M30 cmdMove
- TypeScript: `cmdMove` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/move-command.ts`.
- Go: `CmdMove` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/move_command_parity_test.go`.

## M31 cmdPane
- TypeScript: `cmdPane` in `packages/orch/src/commands/panes.ts`. Script: `packages/orch/scripts/parity/commands/pane-command.ts`.
- Go: `CmdPane` in `packages/orch-go/internal/commands/verbs/panes.go`. Test: `packages/orch-go/internal/commands/verbs/pane_command_parity_test.go`.

# Argument errors only

The commands below start a process, open a terminal, run ssh or stop orchd once their arguments are accepted.
Record ONLY argument errors: an unknown flag, and a missing or extra argument where the command checks one.
Before you write a case, read the command's body on both sides and confirm the case fails in argument parsing, before the command asks orchd or touches the machine.
If the command does anything before it parses its arguments, write no files and answer `none: <function>: <file:line>`.
Never write a case with valid arguments for these commands.

## M32 cmdLogs (argument errors only)
- TypeScript: `cmdLogs` in `packages/orch/src/commands/logs.ts`. Script: `packages/orch/scripts/parity/commands/logs-command.ts`.
- Go: `CmdLogs` in `packages/orch-go/internal/commands/logs.go`. Test: `packages/orch-go/internal/commands/logs_command_parity_test.go`.

## M33 cmdDoctor (argument errors only)
- TypeScript: `cmdDoctor` in `packages/orch/src/commands/doctor.ts`. Script: `packages/orch/scripts/parity/commands/doctor-command.ts`.
- Go: `CmdDoctor` in `packages/orch-go/internal/commands/doctor.go`. Test: `packages/orch-go/internal/commands/doctor_command_parity_test.go`.

## M34 cmdDaemon (argument errors only)
- TypeScript: `cmdDaemon` in `packages/orch/src/commands/daemon.ts`. Script: `packages/orch/scripts/parity/commands/daemon-command.ts`.
- Go: `CmdDaemon` in `packages/orch-go/internal/commands/daemon.go`. Test: `packages/orch-go/internal/commands/daemon_command_parity_test.go`.

## M35 cmdWork (argument errors only)
- TypeScript: `cmdWork` in `packages/orch/src/commands/daemon.ts`. Script: `packages/orch/scripts/parity/commands/work-command.ts`.
- Go: `CmdWork` in `packages/orch-go/internal/commands/daemon.go`. Test: `packages/orch-go/internal/commands/work_command_parity_test.go`.

## M36 cmdHost (argument errors only)
- TypeScript: `cmdHost` in `packages/orch/src/commands/host.ts`. Script: `packages/orch/scripts/parity/commands/host-command.ts`.
- Go: `CmdHost` in `packages/orch-go/internal/commands/verbs/host.go`. Test: `packages/orch-go/internal/commands/verbs/host_command_parity_test.go`.

## M37 cmdSetup (argument errors only)
- TypeScript: `cmdSetup` in `packages/orch/src/commands/setup.ts`. Script: `packages/orch/scripts/parity/commands/setup-command.ts`.
- Go: `CmdSetup` in `packages/orch-go/internal/commands/index/setup.go`. Test: `packages/orch-go/internal/commands/index/setup_command_parity_test.go`.

## M38 cmdAttach (argument errors only)
- TypeScript: `cmdAttach` in `packages/orch/src/commands/attach.ts`. Script: `packages/orch/scripts/parity/commands/attach-command.ts`.
- Go: `CmdAttach` in `packages/orch-go/internal/commands/attach.go`. Test: `packages/orch-go/internal/commands/attach_command_parity_test.go`.

## M39 cmdStatusLive (argument errors only)
- TypeScript: `cmdStatusLive` in `packages/orch/src/commands/status/live.ts`. Script: `packages/orch/scripts/parity/commands/status-live-command.ts`.
- Go: `CmdStatusLive` in `packages/orch-go/internal/commands/status/live.go`. Test: `packages/orch-go/internal/commands/status/status_live_command_parity_test.go`.

## M40 cmdRestart (the script must exit)
- TypeScript: `cmdRestart` in `packages/orch/src/commands/lifecycle/reload.ts`. Script: `packages/orch/scripts/parity/commands/restart-command.ts`.
- Go: `CmdRestart` in `packages/orch-go/internal/commands/lifecycle/reload.go`. Test: `packages/orch-go/internal/commands/lifecycle/restart_command_parity_test.go`.
- An earlier script for this command printed its cases and then never exited: something it started stayed open. Read every call `cmdRestart` makes (`resolveLifecycle`, `writeRpc` with `lifecycleWaitMs`, any watch or subscription) and give the fake an answer for each, so no request waits. The script must end on its own with nothing left open: no timer, no socket, no subscription. If the command keeps a handle open by design after it returns, record argument errors only and say which handle, file:line.
