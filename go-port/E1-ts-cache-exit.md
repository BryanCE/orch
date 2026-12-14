# E1: one cached plexer read and one exit state, in TypeScript and Go

TypeScript paths are under `packages/orch/`, Go paths under `packages/orch-go/`.

Verify a TypeScript file with `bunx oxlint <files>` and `bunx tsc --noEmit -p packages/orch` from the repo root, a Go file with `gofmt -l <files>` printing nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. When oxlint is given only Go files it says `No files found to lint`: that is not a block.

## T1 cachedRead in TypeScript
The Go side already has `CachedRead` in `internal/backends/shared-cli.go`; this is its TypeScript twin.
Edit `src/backends/shared-cli.ts`, after `findFreshCacheEntry`, importing `PLEXER_TIMEOUTS` from `../config.ts`:
```ts
/** args' cached value while it is younger than the plexer list cache, else what read gives, cached. A throw from read caches nothing. */
export function cachedRead(cache: Map<string, CliCacheEntry>, args: readonly string[], read: () => unknown): unknown {
  const cached = findFreshCacheEntry(cache, args, PLEXER_TIMEOUTS.listCacheMs);
  if (cached.kind === "hit") return cached.value;
  const value = read();
  cache.set(cached.key, { at: Date.now(), value });
  return value;
}
```
Edit `src/backends/herdr/cli.ts`, `createHerdrCli` (L100):
- `listCache` becomes `new Map<string, CliCacheEntry>()`, importing the type from `../shared-cli.ts`.
- `herdr` becomes `(args: string[], policy?: RetryPolicy): unknown => cachedRead(listCache, args, () => { try { … return JSON.parse(output) as now … } catch … })`, the try and catch as they are now less the cache lines.
Edit `src/backends/orca/cli.ts`, `createOrcaCli` (L144): `listCache` and `read` the same way, `read`'s closure returning `unwrapEnvelope(output)`.
Drop `findFreshCacheEntry` from either file's imports when nothing else in it uses it.
Verify: src/backends/shared-cli.ts src/backends/herdr/cli.ts src/backends/orca/cli.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 exitedState, both languages
Edit `src/shared/harness.ts`, after the `AgentState` export (L87):
```ts
/** How a process's exit reads as a state: a signal or a failing code is error, code 0 is done, null while it has not exited. */
export function exitedState(input: { readonly exitCode?: number; readonly signal?: string }): AgentState | null {
  if (input.signal || (input.exitCode !== undefined && input.exitCode !== 0)) return "error";
  if (input.exitCode === 0) return "done";
  return null;
}
```
importing `AgentState` as a type from `../agent-state.ts` if the file only re-exports it now.
- `src/adapters/claude.ts` `detectState` (L527): its last three lines become `return exitedState(input) ?? "unknown";`.
- `src/adapters/opencode.ts` `detectState` (L95): its body becomes `return exitedState(input) ?? "working";`.
Edit `internal/shared/harness.go`, the Go twin:
```go
// ExitedState is how a process's exit reads as a state: a signal or a failing code is error, code 0
// is done. ok is false while the process has not exited.
func ExitedState(exitCode *int, signal *string) (state orchd.AgentState, ok bool) {
	if (signal != nil && *signal != "") || (exitCode != nil && *exitCode != 0) {
		return orchd.AgentStateError, true
	}
	if exitCode != nil && *exitCode == 0 {
		return orchd.AgentStateDone, true
	}
	return "", false
}
```
importing `orchd` the way the other files of `internal/shared/` do (grep `internal/orchd"` there).
- `internal/adapters/claude.go` `DetectState` (L950): its last three statements become `if state, ok := shared.ExitedState(input.ExitCode, input.Signal); ok { return state, nil }` and `return orchd.AgentStateUnknown, nil`.
- `internal/adapters/opencode.go` `DetectState` (L74): the same, ending `return orchd.AgentStateWorking, nil`.
`extensions/codex/events.ts` and `internal/extensions/codex/events.go` test the exit between other checks: leave both.
Verify: src/shared/harness.ts src/adapters/claude.ts src/adapters/opencode.ts internal/shared/harness.go internal/adapters/claude.go internal/adapters/opencode.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
