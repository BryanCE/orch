Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/types/services.go L60-72. Goal: P3.2: no Go command reads the environment except through the services its root built. Run Go commands from packages/orch-go.
The contract, the same in every task. Other tasks change other files at the same time and build against exactly this shape:
1. `types.Services` and `types.DaemonClient` gain `Getenv func(string) string` and `Environ func() []string` (json:"-"), set from `facts` by `services.CreateServices` and copied by `commands.DaemonClientOf`.
2. In a command, each `os.Getenv` becomes `services.Getenv` (or `client.Getenv` on a DaemonClient), each `os.Environ()` becomes `services.Environ()`, each `os.LookupEnv(k)` becomes a `services.Getenv(k)` read. A helper without services takes `getenv func(string) string` from its caller.
3. Any signature change this needs is approved. In a file of another task, edit only that one line. Do not ask.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.

## G2 The command package environment
Apply contract 2 to packages/orch-go/internal/commands: daemon.go, attach.go, doctor.go, lock.go, orchs.go, resolve.go, self.go, runs.go, signer.go, update.go, whoami.go, agent-read.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## G3 The command subpackages environment
Apply contract 2 to packages/orch-go/internal/commands/control, lifecycle, lifecycle/close, status, spawn and spawn/index, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
