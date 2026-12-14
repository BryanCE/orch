# D10: one forward to a linked host, both languages; two required words in TypeScript

TypeScript paths are under `packages/orch/`, Go paths under `packages/orch-go/`. Find each site by its function name when a line has moved.

Verify a TypeScript file with `bunx oxlint <files>` from the repo root, a Go file with `gofmt -l <files>` printing nothing. Do not run `tsc`, `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. When oxlint is given only Go files it says `No files found to lint`: that is not a block.

## T1 forwardTo in TypeScript
Edit `src/daemon/server/handlers/chained.ts`, after `refuseChained`, importing `DaemonState`, `RpcMethod`, `ParamsOf` and `ResultOf` as types from where `src/hosts/link.ts` and `src/daemon/server/handlers/settings.ts` import them:
```ts
/** method's answer from host's orchd. A write forwarded from a linked host names no further host. */
export function forwardTo<M extends RpcMethod>(state: DaemonState, context: RpcRequestContext, host: string, method: M, params: ParamsOf<M>): Promise<ResultOf<M>> {
  refuseChained(context, host);
  return state.hosts.link(host).call(method, params);
}
```
Then each `refuseChained(context, host)` followed by `state.hosts.link(host).call(method, params)` becomes one `forwardTo(state, context, host, method, params)`, the rest of each line as now:
- `src/daemon/server/handlers/harness.ts` L17 and L42.
- `src/daemon/server/handlers/machine.ts` L68.
- `src/daemon/server/handlers/settings.ts`: `readSettings` (L44), `installSkillsOn` (L88), `changePromptEntriesOn` (L97), `writeSettings` (L122). Each keeps its `requireOperatorForHost(params, params.host)`, now before the forward: `requireOperatorForHost(params, params.host);` then `const answer = await forwardTo(state, context, params.host, "<method>", <params as now>);` then the return as now.
Drop `refuseChained` from a file's imports when nothing else in it uses it.
Verify: src/daemon/server/handlers/chained.ts src/daemon/server/handlers/harness.ts src/daemon/server/handlers/machine.ts src/daemon/server/handlers/settings.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 ForwardTo in Go
Edit `internal/daemon/server/handlers/chained.go`, after `RefuseChained`, importing `link` and `server` as `harness.go` imports them:
```go
// ForwardTo is method's answer from host's orchd. A write forwarded from a linked host names no
// further host.
func ForwardTo[R any](ctx context.Context, state *server.DaemonState, request types.RpcRequestContext, host string, method string, params any) (R, error) {
	var none R
	if err := RefuseChained(request, host); err != nil {
		return none, err
	}
	hostLink, err := state.Hosts.Link(host)
	if err != nil {
		return none, err
	}
	return link.Call[R](ctx, hostLink, method, params, 0)
}
```
Then each `RefuseChained` check, `state.Hosts.Link` and `link.Call[R]` with their error returns becomes `answer, err := ForwardTo[R](ctx, state, request, *params.Host, "<method>", <params as now>)` and one error return, the rest as now:
- `internal/daemon/server/handlers/harness.go` L34 and L92.
- `internal/daemon/server/handlers/machine.go` L258.
- `internal/daemon/server/handlers/settings.go`: `ReadSettings`, `InstallSkillsOn`, `ChangePromptEntriesOn`, `WriteSettings`. Each keeps its `requireOperatorForHost` check and its error return, placed just before the `ForwardTo` call. The TypeScript side does the same in T1.
Drop an import a file no longer uses.
Verify: internal/daemon/server/handlers/chained.go internal/daemon/server/handlers/harness.go internal/daemon/server/handlers/machine.go internal/daemon/server/handlers/settings.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 twoWords in TypeScript
The Go side has `TwoWords` in `internal/commands/registry.go`; this is its TypeScript twin.
Edit `src/commands/registry.ts`, after `parseCommand` (L559), importing `usageError` from `../cli/usage.ts` if it is missing:
```ts
/** An invocation's first two positionals, both required and non-empty, else its usage error. */
export function twoWords(invocation: Invocation): [string, string] {
  const [first, second] = invocation.positional;
  if (!first || !second) throw usageError(invocation);
  return [first, second];
}
```
- `src/commands/control.ts` `cmdPipe` (L85): `const [src, dst] = twoWords(invocation);` in place of its two reads and its usage check. `positional.slice(2)` stays.
- `src/commands/control.ts` the model verb (L190): `const [target, modelArg] = twoWords(invocation);` the same.
- `src/commands/lifecycle/rename.ts` (L76): `const [target, name] = twoWords(invocation);` the same.
Drop `positional` from a destructuring that no longer reads it, and `usageError` from an import nothing uses.
Verify: src/commands/registry.ts src/commands/control.ts src/commands/lifecycle/rename.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
