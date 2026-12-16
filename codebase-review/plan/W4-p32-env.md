Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/daemon/server/state.go L25-70. Goal: P3.2 slice 2: orchd reads its environment, host name and clock only from the `machine.Facts` that cmd/orchd builds. Run Go commands from packages/orch-go.

The contract, the same in every task. Other tasks change other files at the same time and build against exactly this shape:
1. `orchd.StartDaemon(ctx context.Context, facts machine.Facts, reg *settings.Registry, asMain bool, exit func(int))`.
2. `server.DaemonState` gains three fields, set by StartDaemon from facts: `Getenv func(string) string`, `Environ func() []string`, `Hostname func() (string, error)`. Its `Clock` is `facts.Now`.
3. `server.NewDaemonOwner(probe processidentity.InstanceProbe, facts machine.Facts) daemonOwner`.
4. `registry.NewRegistry(ctx, getenv func(string) string, environ func() []string, now func() time.Time, ...the rest unchanged)`.
5. No `os.Getenv`, `os.LookupEnv`, `os.Environ`, `os.Hostname` or `time.Now` stays in a file you edit, except in internal/machine/machine.go. A function that read one takes the narrow function it needs as a parameter, or reads it from the `*DaemonState` it already has.
Do not edit a file of another task. Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.

## E1 The orchd root
Edit packages/orch-go/cmd/orchd/main.go: `orchd.StartDaemon(context.Background(), machine.FromOS(), reg, true, os.Exit)`.
Edit packages/orch-go/internal/daemon/server/orchd/orchd.go:
- `StartDaemon` takes `facts machine.Facts` after ctx (contract 1). L252 `clock := time.Now` becomes `clock := facts.Now`.
- L72, L197, L307, L324: `os.Getenv` becomes `facts.Getenv`; a helper that read it takes `getenv func(string) string`, and its caller passes `facts.Getenv`.
- L373: `registry.NewRegistry(ctx, facts.Getenv, facts.Environ, clock, ...)` (contract 4).
- L64 and L165: `server.NewDaemonOwner(probe, facts)` and `server.NewDaemonOwner(state.Probe, facts)`; a function there that lacks facts takes it from its caller.
- The `server.DaemonState{...}` literal (L376) sets `Getenv: facts.Getenv, Environ: facts.Environ, Hostname: facts.Hostname`.
Edit packages/orch-go/internal/daemon/server/state.go: add the three fields of contract 2 to `DaemonState`, each with a one-line comment.
Edit packages/orch-go/internal/daemon/server/orchd/lifecycle_test.go L90: `orchd.StartDaemon(ctx, machine.FromOS(), reg, false, stay)`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## E2 The daemon's own environment reads
Edit packages/orch-go/internal/daemon/server/guard.go L17: pass `state.Getenv, state.Environ()` in place of `os.Getenv, os.Environ()`.
Edit packages/orch-go/internal/daemon/server/rpc.go L1281: `client.EndpointPaths(state.Getenv, runtime.GOOS, os.TempDir(), state.Getenv("HOME"), orchDir)`.
Edit packages/orch-go/internal/daemon/server/ownership.go: `NewDaemonOwner(probe, facts machine.Facts)` (contract 3): `Getenv: facts.Getenv`, `Home: shared.HomeDir(facts.Getenv)`, `Environment: facts.Environ()`. Update ownership_test.go L38: `server.NewDaemonOwner(testprobe.Process{}, machine.FromOS())`.
Edit packages/orch-go/internal/daemon/server/handlers/table/table.go L311 and L641: `server.NewDaemonOwner(state.Probe, machine.Facts{Getenv: state.Getenv, Environ: state.Environ, Now: state.Clock, Hostname: state.Hostname})`.
Edit packages/orch-go/internal/daemon/server/handlers/tool-gate.go L94: `state.Getenv, state.Environ()`.
Edit packages/orch-go/internal/daemon/server/handlers/host-add.go: `environOf(environ []string)` ranges over its argument; `hostName(hostname func() (string, error))` calls its argument; each caller passes `state.Environ()` and `state.Hostname`.
Edit packages/orch-go/internal/daemon/server/doctor: `DoctorContext` gains `Environ func() []string`; its builder (context.go L41) sets `Getenv` and `Environ` from the `*DaemonState` or the values it is built from, never from `os`; runner.go L376 passes `services.Environ()`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## E3 The backends' environment
Edit packages/orch-go/internal/backends/registry/registry.go: `NewRegistry` takes `environ func() []string` after `getenv` (contract 4) and hands it to each backend it builds that reads the environment.
Edit the backends that read it, so each takes `environ func() []string` from its constructor and calls it where it called `os.Environ()`:
- packages/orch-go/internal/backends/process.go L126 `mergedEnvironment` (and `SystemOS` if it builds the env)
- packages/orch-go/internal/backends/headless/index.go L267 `environmentWith`
- packages/orch-go/internal/backends/held/index.go L295 `processEnvironment`
- packages/orch-go/internal/backends/herdr/hud.go L85 `NewHerdrHud`
Update the tests of these packages to pass `os.Environ` or a fake `func() []string { return []string{...} }`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
