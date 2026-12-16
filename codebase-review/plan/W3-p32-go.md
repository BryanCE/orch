Read first: packages/orch-go/internal/commands/exit.go, packages/orch-go/internal/output/output.go, packages/orch-go/internal/commands/daemon.go L26-30. Goal: P3.2, machine facts at the root, slice 1: no Go command writes through the global `commands.Stdout` or sets the global `commands.ExitCode`. Run Go commands from packages/orch-go.

The contract, the same in every task. Other tasks change other packages at the same time and build against exactly this shape:
1. Output: every `Cmd*` function, and every function under it that prints, takes `out *output.Output` (package `internal/output`) as the parameter right after `ctx` (first when there is no ctx). Example: `func CmdSettings(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, args []string, runner run.Runner, prompter setup.Prompter) error`. Each `commands.Stdout.Print(x)` / `Stdout.Print(x)` becomes `out.Print(x)`; each `commands.Stdout` passed as a writer becomes `out`.
2. Exit code: each `commands.ExitCode = orchd.ExitCodeFailure` (`ExitCode = ...` inside package commands) after a printed message becomes `return commands.ExitStatus(orchd.ExitCodeFailure)` (`ExitStatus(...)` inside package commands). A function that returns no error and sets it gains an `error` result, and its caller returns that error. A line that sets `ExitCodeSuccess` is deleted. A command whose result is a code (`CmdLock`) returns `ExitStatus(code)` when the code is not zero.
3. Tests: a test that assigns `commands.Stdout` builds `out := output.New(&buf)` and passes it. A test that reads `commands.ExitCode` checks the returned error: `var status commands.ExitStatus; errors.As(err, &status)`.
4. Do not delete `var Stdout` and `var ExitCode` in internal/commands/daemon.go: the last task deletes them. Do not edit a file of another task.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T1 internal/commands, files a to g
Apply the contract to these files of packages/orch-go/internal/commands and their `_test.go` files: agent-read.go, attach.go, clean.go, daemon.go, doctor.go, fleet.go, grant.go.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 internal/commands, files l to w
Apply the contract to these files of packages/orch-go/internal/commands and their `_test.go` files: lease.go, lock.go, logs.go, machine.go, orchs.go, plan-sections.go, prompt-file.go, queue.go, registry.go, resolve.go, runs.go, selection.go, self.go, settings-session.go, signals.go, signer.go, subcommands.go, target.go, update.go, whoami.go.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
