# D7: a named placement, one layout builder, one shell process role, one launch command

Paths are under `packages/orch-go/`. Find each site by its function name when a line has moved.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 a named placement and one layout builder
Edit `internal/types/backend.go`, at `BackendGroupLayout` (L402):
```go
// BackendPlacement is one handle's cell in a group layout.
type BackendPlacement[Handle BackendHandle] struct {
	Handle Handle      `json:"handle"`
	Rect   BackendRect `json:"rect"`
}

// BackendGroupLayout is a group and the cell of each handle in it.
type BackendGroupLayout[Handle BackendHandle] struct {
	Group      string                     `json:"group"`
	Placements []BackendPlacement[Handle] `json:"placements"`
}

// LayoutOf is group's layout with one placement for each item, in order, as place gives it.
func LayoutOf[Handle BackendHandle, Item any](group string, items []Item, place func(index int, item Item) BackendPlacement[Handle]) BackendGroupLayout[Handle] {
	placements := make([]BackendPlacement[Handle], 0, len(items))
	for index, item := range items {
		placements = append(placements, place(index, item))
	}
	return BackendGroupLayout[Handle]{Group: group, Placements: placements}
}
```
Keep the doc comment `BackendGroupLayout` has now if it has one, in place of the one above.
Then each `placements := make([]struct{ Handle …; Rect … }, …)` plus its append loop plus the `return types.BackendGroupLayout[…]{Group: …, Placements: placements}, nil` becomes `return types.LayoutOf(<group>, <items>, func(index int, <item> <ItemType>) types.BackendPlacement[<handle>] { return types.BackendPlacement[<handle>]{Handle: …, Rect: …} }), nil`, Handle and Rect as each loop builds them now, `_` for an unused index:
- `internal/backends/herdr/index.go`: `herdrGroupLayout.Read` (L613, items `panes`, group `coordinate`) and `HerdrBackend.tabLayoutOf` (L1093, items `layout.Panes`, group `layout.TabID`).
- `internal/backends/orca/index.go`: `orcaGroupLayout.Read` (L917, items `rows`, group `group`, Y is `float64(index)`).
- `internal/backends/tmux/index.go`: `tmuxGroupLayout.Read` (L717, items `panes`, group `coordinate`).
- `internal/backends/registry/erased.go` (L506): the loop that copies `layout.Placements` into `erased` becomes `erased := types.LayoutOf(layout.Group, layout.Placements, func(_ int, placement types.BackendPlacement[H]) types.BackendPlacement[types.BackendHandle] { … })`, H being that function's handle type parameter, keeping what the loop sets each field to.
- `internal/backends/tiling_test.go` (L26): the `[]struct{…}` literal becomes `[]types.BackendPlacement[types.BackendHandle]{…}`, same elements.
Verify: internal/types/backend.go internal/backends/herdr/index.go internal/backends/orca/index.go internal/backends/tmux/index.go internal/backends/registry/erased.go internal/backends/tiling_test.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 one shell process role and one launch command
Runs after T1, on the same files.
Edit `internal/backends/process.go`, after `NewLocalProcessRole` (L48):
```go
// ShellProcessRole is the process role of a backend whose pane process is the pane's own shell: the
// shell pid its foreground read gives. A failed read reports no pid, so the role answers that the
// environment reports no process for the handle.
func ShellProcessRole[Handle comparable](readForeground func(context.Context, Handle) (types.ForegroundProcesses, error)) *LocalProcessRole[Handle] {
	return NewLocalProcessRole(func(handle Handle) *int64 {
		foreground, err := readForeground(context.Background(), handle)
		if err != nil {
			return nil
		}
		return foreground.ShellPID
	}, LocalProcessDeps{})
}
```
- `NewHerdrBackend` (`internal/backends/herdr/index.go` L700): `b.process = backends.ShellProcessRole(b.readForeground)`, deleting the comment and closure above it.
- `NewTmuxBackend` (`internal/backends/tmux/index.go` L80): `b.process = backends.ShellProcessRole(b.readForeground)`, the same.
- `NewOrcaBackend` (`internal/backends/orca/index.go` L112): it reads `b.foreground.Read`, set later in the constructor, so it stays a closure: `b.process = backends.ShellProcessRole(func(ctx context.Context, handle orcaHandle) (types.ForegroundProcesses, error) { return b.foreground.Read(ctx, handle) })`, deleting the comment and the old closure.
Edit the file that holds `LaunchProgram` in `internal/backends/` (grep `func LaunchProgram`), after it:
```go
// LaunchCommand is the adapter's launch argv as one POSIX shell command line.
func LaunchCommand(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (string, error) {
	argv, err := LaunchProgram(adapter, opts)
	if err != nil {
		return "", err
	}
	return session.ShellCommand(types.ShellDialectPosix, argv), nil
}
```
importing `session` the way `internal/backends/orca/index.go` imports it.
- Each `argv, err := backends.LaunchProgram(adapter, opts)` whose `argv` is used only by the `session.ShellCommand(types.ShellDialectPosix, argv)` on the next lines becomes `command, err := backends.LaunchCommand(adapter, opts)`: `OrcaBackend.Spawn` (orca/index.go L174), `TmuxBackend.Spawn` (tmux/index.go L146), and any other in `internal/backends/` (grep `ShellCommand(types.ShellDialectPosix, argv)`). Where `argv` is used for anything else, leave that site and name it in your report.
Verify: internal/backends/process.go, the LaunchProgram file, internal/backends/herdr/index.go internal/backends/orca/index.go internal/backends/tmux/index.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
