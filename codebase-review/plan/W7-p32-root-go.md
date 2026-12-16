Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/services/services.go L17-70. Goal: P3.2: the CLI and orchd build their services from the machine.Facts their main builds; nothing fills a missing fact from os or time. Run Go commands from packages/orch-go. Other agents edit other files now: in a file of another task, edit only the one call or signature line you must.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task is `pending`.

## R2 The command clock
Edit packages/orch-go/internal/commands/daemon.go: each `time.Now` and `time.Since` reads `services.Now` (`time.Since(t)` becomes `services.Now().Sub(t)`); a function without services takes `now func() time.Time` from its caller.
Edit packages/orch-go/internal/setup/smoke/smoke.go: the same for its `time.Now`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
