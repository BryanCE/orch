Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/services/services.go L17-70. Goal: P3.2: the CLI and orchd build their services from the machine.Facts their main builds; nothing fills a missing fact from os or time. Run Go commands from packages/orch-go. Other agents edit other files now: in a file of another task, edit only the one call or signature line you must.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.

## R1 CreateServices takes the machine facts
Edit packages/orch-go/internal/services/services.go:
- `func CreateServices(reg *settings.Registry, facts machine.Facts, options ...ServicesOptions) (types.Services, error)`. Delete the `Now` field of `ServicesOptions`; `Services.Now` is `facts.Now`.
- L36 and L56: `os.Getenv` becomes `facts.Getenv`. L63: `facts.Getenv("WSL_DISTRO_NAME")`. Delete the `time.Now` default (L42-45).
Edit packages/orch-go/internal/commands/index/index.go: `CommandLine` replaces its field `Getenv func(string) string` with `Machine machine.Facts`; each `c.Getenv` becomes `c.Machine.Getenv`; the CreateServices call passes `c.Machine` after reg.
Edit packages/orch-go/cmd/orch/main.go: pass `Machine: machine.FromOS()` in place of `Getenv: os.Getenv`.
Callers, one line each: packages/orch-go/internal/daemon/server/orchd/orchd.go passes `facts`; packages/orch-go/internal/daemon/server/servertest/servertest.go and packages/orch-go/internal/daemon/server/orchd/lifecycle_test.go pass `machine.FromOS()`; packages/orch-go/internal/services/services_test.go passes a `machine.Facts` whose Getenv answers from a map and whose Now returns a fixed time. A test that built `CommandLine{Getenv: ...}` builds `CommandLine{Machine: machine.Facts{Getenv: ..., Environ: os.Environ, Now: time.Now, Hostname: os.Hostname}}`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
