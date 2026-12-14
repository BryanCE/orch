# D8: spawn reads the caller's project once, verbs read two required words once

Paths are under `packages/orch-go/`. Find each site by its function name when a line has moved.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 the caller's project in spawn
Edit `internal/daemon/server/spawn/index/index.go`:
- Add, near the top after the imports' first helper:
```go
// callerProject is the directory the caller spawns into from cwd, and that project's settings.
func callerProject(ctx context.Context, state *server.DaemonState, caller *string, cwd string) (string, types.ProjectSettings, error) {
	directory, err := project.ProjectDirectory(ctx, state.Store.Get(), caller, cwd)
	if err != nil {
		return "", types.ProjectSettings{}, err
	}
	settings, err := state.Services.SettingsFor(&directory)
	return directory, settings, err
}
```
- Each pair of `directory, err := project.ProjectDirectory(ctx, db, caller.Id, <cwd>)` and `<name>, err := <services>.SettingsFor(&directory)` with their two error returns becomes `directory, <name>, err := callerProject(ctx, state, caller.Id, <cwd>)` and one error return, the same zero value as now: `executeHeadlessSpawn` (L317, `<name>` is `project0`), `placeSpawn` (L669), `SpawnAgents` (L815), and the tile handler (L1081).
- In `executeHeadlessSpawn` the loop's `projectDir, err := project.ProjectDirectory(ctx, db, caller.Id, settings.Cwd)` (L361) and its error return go; the loop reads `directory` where it read `projectDir`. In the tile handler the same for `projectDir` (L1142). Both repeat the call the function made at its top with the same arguments.
- Where `directory` is not read after the change, write `_` in its place.
Verify: internal/daemon/server/spawn/index/index.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 two required words
Edit `internal/commands/registry.go`, after `ParseCommand` (L500):
```go
// TwoWords is an invocation's first two positionals, both required and non-empty, else its usage error.
func TwoWords(invocation cli.Invocation) (string, string, error) {
	positional := invocation.Positional
	if len(positional) < 2 || positional[0] == "" || positional[1] == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return positional[0], positional[1], nil
}
```
Then the check and the assignment after it become one `TwoWords` call, keeping the names each uses:
- `internal/commands/control/control.go` `CmdPipe` (L95): `src, dst, err := commands.TwoWords(invocation)` and `if err != nil { return err }`. `positional[2:]` on the next line stays, so `positional` stays declared.
- `internal/commands/control/control.go` `CmdModel` (L366): `target, modelArg, err := commands.TwoWords(invocation)`.
- `internal/commands/lifecycle/rename.go` `CmdRename` (L119): `target, name, err := commands.TwoWords(invocation)`.
Drop `positional` from `flags, positional := invocation.Flags, invocation.Positional` where nothing else reads it, leaving `flags := invocation.Flags`. Drop the `cli` import where nothing else uses it.
Verify: internal/commands/registry.go internal/commands/control/control.go internal/commands/lifecycle/rename.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
