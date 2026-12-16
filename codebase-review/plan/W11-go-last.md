Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/run/run.go. Goal: P3.2, the last Go sites: below cmd/, only internal/machine reads the environment, the host name or the clock, and only internal/run and internal/pty start a process. Run Go commands from packages/orch-go.

The contract, the same in every task:
1. Environment, host name, clock: a function takes `getenv func(string) string`, `environ func() []string`, `hostname func() (string, error)` or `now func() time.Time` from its caller or its constructor; a caller with `types.Services` passes `services.Getenv`, `services.Environ` or `services.Now`; inside orchd, `state.Getenv`, `state.Environ`, `state.Hostname` or `state.Clock`. A constructor never fills a missing one with `os` or `time`: the field is required. `time.Since(t)` becomes `now().Sub(t)`.
2. Processes: a function that starts a process takes the runner it needs from its caller: `run.Runner` (internal/run) for a command whose output it reads, or a `func(ctx context.Context, name string, args ...string) *exec.Cmd` starter for a process it supervises. Only internal/run, internal/pty and a cmd/ main call exec.Command. The root (cmd/orch, cmd/orchd via StartDaemon) passes `run.Exec` or `exec.CommandContext`.
3. Any signature change this needs is approved, in any file; in a file of another task, edit only that one line. Do not ask.
Verify: `gofmt -l` on your files, then `go build ./...`, then `go vet` and `go test` on your packages.

## X1 Processes in the daemon client, backends and ownership
Apply contract 2 to every exec.Command and exec.CommandContext in packages/orch-go/internal/daemon/client/process.go, internal/backends/process.go, internal/backends/headless/index.go, internal/daemon/server/ownership.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## X2 Host identity and the other processes
Apply contracts 1 and 2 to packages/orch-go/internal/hosts/identity.go (`HostIdentity` takes `getenv`, `hostname` and a `run.Runner`; its callers pass them, inside orchd from `state`, in the CLI from services), internal/hosts/ssh.go, internal/util/link-dir.go, internal/util/start-token_unix.go, internal/adapters/claude-version.go, internal/notify/sinks/ding.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## X3 The last environment and clock reads
Apply contract 1 to every os.Getenv, os.Environ, os.LookupEnv, os.Hostname, time.Now and time.Since in packages/orch-go/internal/adapters/opencode-server.go, internal/adapters/opencode-session.go, internal/daemon/client/reach.go, internal/daemon/client/registration.go, internal/extensions/claude/hooks.go, internal/notify/sinks/remediation.go, internal/agent/presence.go (L211: `now` becomes required), internal/daemon/server/rpc.go (L449: `state.Clock()`), internal/settings/storage.go, internal/store/connection.go, internal/store/write-queue.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
