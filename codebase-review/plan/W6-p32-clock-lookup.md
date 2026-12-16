Read first: packages/orch-go/internal/machine/machine.go, packages/orch-go/internal/daemon/server/state.go (Clock). Goal: P3.2 slice 4: no logic under internal/ reads the wall clock with time.Now or time.Since; it reads the clock its root hands it. Run Go commands from packages/orch-go.

The contract, the same in every task:
1. Inside orchd, a function reads `state.Clock()` from the `*DaemonState` it has, or takes `now func() time.Time` from its caller, who passes `state.Clock`.
2. Outside orchd, a function takes `now func() time.Time` from its constructor or its caller. A caller with a `types.Services` passes `services.Now`.
3. `time.Since(t)` becomes `now().Sub(t)`. Timers, tickers, `time.After` and durations stay: they measure a span, not the wall clock.
4. A caller in a file of another task: edit only that call line, adding the clock argument.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task (internal/commands is one now) is `pending`.

## K1 The clock in the daemon client
Apply the contract to every time.Now and time.Since in packages/orch-go/internal/daemon/client/reach.go and packages/orch-go/internal/daemon/client/socket.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## K2 The clock in orchd's loops, headless, the model catalogue and the Claude hooks
Apply the contract to every time.Now and time.Since in packages/orch-go/internal/daemon/server/status-report.go, packages/orch-go/internal/daemon/server/work-loop.go, packages/orch-go/internal/daemon/server/waiters.go, packages/orch-go/internal/backends/headless/index.go, packages/orch-go/internal/adapters/model-catalogue.go, packages/orch-go/internal/extensions/claude/hooks.go, and their tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
