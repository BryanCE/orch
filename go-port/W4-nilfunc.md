# W4 nilfunc: no call passes nil for a function

Module: packages/orch-go. Each line names a call site and the function parameter it passes nil for: `<file> -> <callee>(<parameter>)`. The callee then hides a fallback behind `if param == nil`. That is an optional dependency nobody can see.

## N1 Every injected function is required
For each line below:
- If every caller can pass a real function, make the parameter required: delete the callee's `if <param> == nil` branch, and make each caller pass the function (the production one, or a no-op or fixed fake in a test).
- If nil is a real case of the domain (for example "no listener"), name that case: pass a named no-op such as `func(types.ToolExecRecord) {}`, defined once in the callee's package, and delete the nil check.
- Never keep a nil check on a function parameter.
- Check: `go run ./tools/typed 2>&1 | grep nilfunc` lists none of these lines.
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

Lines:
- `internal/adapters/opencode-driver.go -> DriveSession(follow)`
- `internal/apigen/settings-values.go -> g.structOf(keep)`
- `internal/commands/index/council.go -> settings.ProjectSettings(read)`
- `internal/commands/status/live.go -> client.SubscribeEvents(onRefused)`
- `internal/daemon/client/wire.go -> decodeScan(onEnd)`
- `internal/daemon/client/wire.go -> scanLines(onEnd)`
- `internal/daemon/server/rpc.go -> answerWritten(written)`
- `internal/daemon/server/rpc.go -> s.failRequest(written)`
- `internal/daemon/server/rpc.go -> w.WriteThen(written)`
- `internal/entities/close-targets.go -> CloseTargetAt(warn)`
- `internal/settings/manager.go -> mergedLoaderOf(read)`
- `internal/settings/shell/ask.go -> runObservedPrompt(observe)`
- `internal/settings/shell/prompt.go -> AskValue(refusal)`
- `internal/settings/shell/sinks.go -> AskValue(refusal)`
- `internal/setup/io.go -> tui.Input(refusal)`
- `internal/tui/prompt.go -> Run(observe)`

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
