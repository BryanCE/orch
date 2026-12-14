# W2 Go runtime: every piece of runtime state is a field of an owner the composition root builds

Module: packages/orch-go. The composition root is `internal/daemon/server/orchd/orchd.go` (it builds `server.DaemonState`, see L325-345). `server.DaemonState` is in `internal/daemon/server/state.go`.

## The pattern, for every section
- Make one owner struct in the section's package. Its unexported fields are the former package globals (maps, mutexes, observers, hooks). Give it one constructor `New<Owner>(<what it needs>) *<Owner>`.
- Every function that reads or writes one of those globals becomes a method on the owner.
- The composition root builds the owner once, in orchd.go before `state = &server.DaemonState{`, and puts it in one new field of `DaemonState` (add the field after `Capacity`, with a one-line comment). A backend or other component that needs it gets it as a constructor argument, not by a package setter.
- Callers get the owner from `state.<Field>` (handlers already hold `state`), or as a parameter. Fix every caller in every package.
- Delete the globals and the package setter (`Bind*`, `Register*`, `Report*`, `Set*`). No package-level default instance, no `init()`, no fallback global.
- Tests build their own owner with the constructor.
- `state.go` and `orchd.go` are shared by every section: read the file again just before each edit, and change only your own lines.
- No `any`, no `interface{}`, no casts, no `//nolint`. Do not edit `.golangci.yml`, any `*-baseline.json`, `tools/`, or `*.gen.go`.
- Verify: `go build ./...` and `go vet` on your packages. A compile error only in a package outside your section is another agent's work in progress; report it as pending, do not fix it.

## D1 presence.Book
Package internal/presence. Globals: `history.go` `historyMu`, `pending`, `historyFailureReporter`; `store.go` `heldMu`, `held`, `swapping`.
- Owner `presence.Book`, built with `presence.NewBook(reportFailure func(error))`. The maps keyed by `*store.Store` stay keyed the same way inside the Book.
- Delete `ReportHistoryFailures`; its caller passes the reporter to `NewBook` in orchd.go.
- `DaemonState` field: `Presence *presence.Book`. `DaemonState.Records()` and `presence.AgentRecords` get the Book they need.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D2 control.Prompts
Package internal/control. Globals: `echo.go` `typed`; `outcome.go` `outcomesMu`, `outcomesPending`.
- Owner `control.Prompts`, built with `control.NewPrompts()`. `SettleControlOutcome` and every function over `typed` or `outcomesPending` become methods.
- `DaemonState` field: `Control *control.Prompts`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D3 backends.Registry
Packages internal/backends/registry, internal/backends/held, internal/backends/headless, internal/backends (tool-exec.go), internal/backends/orca (hud.go).
Globals: `registry.go` `mu`, `backends`; `held/index.go` `heldPtysMutex` and the ptys it guards; `headless/index.go` `headlessExitMutex`, `headlessExit`; `tool-exec.go` `toolExecObserver`; `orca/hud.go` `defaultOrcaBackend` (reads the environment when the package loads).
- Owner `registry.Registry`, built with `registry.NewRegistry(ctx, getenv, records, held types.HeldPtysByPid, headlessExit func(), observeToolExec func(types.ToolExecRecord))`. It builds every backend and passes each one what it needs through that backend's constructor.
- Delete `RegisterBackend`, `RegisterDefaultBackends`, `BindHeldPtys`, `BindHeadlessExit` and the tool-exec observer setter. The held, headless and orca backends take their hook as a constructor argument and keep it in a field. orca builds its backend from the `getenv` the registry passes, never at package load.
- Every lookup that read the `backends` map becomes a method on `*registry.Registry`.
- `DaemonState` field: `Backends *registry.Registry`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D4 server events and status log
Package internal/daemon/server. Globals: `events.go` `eventPublishMu`, `published`, `lastPublished`; `status-report.go` `loggedRowsMu`, `loggedRows`; `waiters.go` `outboxWakes`.
- Owner `server.Events` (published, lastPublished and their mutex) and owner `server.StatusLog` (loggedRows and its mutex), each with a `New...()` constructor. `outboxWakes` becomes an `atomic.Uint64` field of `WakeSignal` (state.Wake), which already exists.
- `DaemonState` fields: `Events *Events`, `StatusLog *StatusLog`. Functions that used the globals take `state` (most already do) and use the field.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D5 notifiers, linked-process probe, memo reset
Packages internal/notify/sinks (`sinks.go` `notifierMu`, `registeredNotifiers`, setter `RegisterNotifier`), internal/processplace (`SetLinkedProcessProbe` and the global it sets), internal/store (`connection.go` `RegisterMemoReset` and the globals at L21-28 it sets).
- Owner `sinks.Notifiers` built with `sinks.NewNotifiers(notifiers ...types.Notifier)`; delete `RegisterNotifier`.
- processplace: the probe becomes a constructor argument of the owner that runs placement (make `processplace.Placer` with `NewPlacer(probe)` if no owner exists); delete `SetLinkedProcessProbe`.
- store: the memo reset becomes a field of the store handle, passed when orchd opens the store; delete `RegisterMemoReset` and its globals.
- `DaemonState` fields as needed: `Notifiers *sinks.Notifiers`, `Placer *processplace.Placer`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## Q1 One request path: every daemon request goes through wire.Call[R]
Package internal/daemon/client, `socket.go`. The typed owner exists: `RpcCall[R](ctx, orchDir, call wire.Call[R], timeoutMs)` (rpc.go:77, 118 callers). The untyped path beside it is a second way to do the same job, and it lets a method name travel with the wrong params.
- `RequestOutcome(ctx, orchDir, method string, params any, timeoutMs)` becomes `requestOutcome[R any](ctx, orchDir, call wire.Call[R], timeoutMs)` (unexported); it sends `call.Method()` and `call.Params()`.
- `RequestUntilAnswered[T any](ctx, orchDir, method string, params any, …, accept func(T) bool)` becomes `RequestUntilAnswered[R any](ctx, orchDir, call wire.Call[R], deadline, timeoutMs, pollMs int64, accept func(R) bool) (*R, error)`.
- `ReportOnce` and `ReportUntilAccepted` take `call wire.Call[R]` (type parameter R) in place of `method ReportMethod, params any`. Delete `ReportMethod`, its five constants and `Valid()`.
- In `ReportUntilAccepted`, delete the anonymous `waitParams` struct (a twin of the generated type): build `wire.AgentWaitCall(wire.AgentWaitParams{…})`, filled from `reporter` and `timing`.
- `RequestOnce(ctx, orchDir, method string, params any, timeoutMs)` has one caller, the harness-bridge relay at `internal/agent/daemon-client.go:89`, which forwards a raw line. Rename it `RelayOnce(ctx, orchDir, method types.RpcMethod, params json.RawMessage, timeoutMs int64) (json.RawMessage, error)`.
- Callers: `internal/extensions/claude/hooks.go:280` and `:336` build `wire.ReportStatusCall(…)` (or the call for their method) from typed params; `internal/commands/daemon.go:55` passes `wire.DaemonStatusCall()`; `internal/agent/daemon-client.go:89` calls `RelayOnce`. Tests `report-until-accepted_test.go` and `socket_test.go` build `wire.ReportStatusParams`, never `map[string]any`.
Verify: `go build ./...` and `go vet ./internal/daemon/client ./internal/extensions/claude ./internal/agent ./internal/commands`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
