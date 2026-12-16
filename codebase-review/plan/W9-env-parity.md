Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/types/services.go L60-72. Goal: P3.2: no Go command reads the environment except through the services its root built. Run Go commands from packages/orch-go.
The contract, the same in every task. Other tasks change other files at the same time and build against exactly this shape:
1. `types.Services` and `types.DaemonClient` gain `Getenv func(string) string` and `Environ func() []string` (json:"-"), set from `facts` by `services.CreateServices` and copied by `commands.DaemonClientOf`.
2. In a command, each `os.Getenv` becomes `services.Getenv` (or `client.Getenv` on a DaemonClient), each `os.Environ()` becomes `services.Environ()`, each `os.LookupEnv(k)` becomes a `services.Getenv(k)` read. A helper without services takes `getenv func(string) string` from its caller.
3. Any signature change this needs is approved. In a file of another task, edit only that one line. Do not ask.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.

## G1 Services carries the environment
Edit packages/orch-go/internal/types/services.go and packages/orch-go/internal/services/services.go by contract 1, and `DaemonClientOf` in packages/orch-go/internal/commands (find it with grep). Edit packages/orch-go/internal/daemon/client/serve.go, registration.go and reach.go: each os.Getenv and os.Environ becomes a getenv or environ parameter that its caller passes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
