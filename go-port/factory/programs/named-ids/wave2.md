# Named ids of outside systems

An id of an outside system (herdr, tmux, orca, garm) is a plain `string` in a struct field or a parameter. Each one gets
a named type that its own package declares, unexported, next to the wire structs. A pane id that orch places is already
`types.PlacedHandle` (packages/orch-go/internal/types/backend.go:305): use it for each pane id.

After the edits, make your dirs type check: `bash go-port/factory/programs/named-ids/errs.sh <your dirs>` from the repo
root (about 20 seconds). Fix each error in your dirs the same way: the named type travels through locals, parameters,
results and map keys of your package; convert with `string(x)` only at a text edge (fmt text, exec arguments, a JSON
body that another package builds). Run it again until it prints `errors in these dirs: 0`. Then run
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch-go; go test ./<dir>/"` for each dir, and it must pass.

Never: edit a file outside your dirs, edit a `*.gen.go` file, add an alias, add a conversion helper, add `//nolint`, or
change behaviour. Keep each file gofmt clean. Each new type has a one-line doc comment: `// tabID is a herdr tab id.`

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <dirs>, errors 0, tests pass", or "blocked: <exact error>".

## T8 herdr and tmux
Your dirs: internal/backends/herdr internal/backends/tmux
Edit internal/backends/herdr/wire.go:
- Add `type tabID string`, `type workspaceID string` and `type requestID string` after the imports.
- `herdrTab.TabID` -> `tabID`; `herdrTab.WorkspaceID` -> `orchd.Optional[workspaceID]`; `herdrWorkspace.WorkspaceID` -> `workspaceID`;
  `layout.TabID` -> `tabID`; in `snapshot`: `Workspaces[].WorkspaceID` -> `workspaceID`, `ActiveTabID` -> `orchd.Optional[tabID]`, `Layouts[].TabID` -> `tabID`.
Edit internal/backends/herdr/hud.go:
- `herdrMetadataRequest.ID` (L39) -> `requestID`.
- `sendMetadata` parameter `paneID` (L184): split it from the shared `socket, paneID, status string` so it is `paneID types.PlacedHandle`.
Edit internal/backends/tmux/cli.go:
- Add `type windowID string` after the imports.
- `tmuxPane.PaneID` and `tmuxPaneRect.PaneID` -> `types.PlacedHandle`; `tmuxPane.WindowID` -> `windowID`.
Edit internal/backends/tmux/index.go:
- `groupFromWindowPanes` parameter `windowID` (L640): type `windowID`; rename the parameter to `window` so it does not shadow the type.
Then fix the type errors in both dirs as above.

## T9 orca and garm
Your dirs: internal/backends/orca internal/grants/garm
Edit internal/backends/orca/cli.go:
- Add `type worktreeID string`, `type tabID string` and `type leafID string` after the imports.
- `orcaTerminal.WorktreeID` -> `worktreeID`; `orcaTerminal.TabID` -> `tabID`; `orcaTerminal.LeafID` -> `leafID`.
Edit internal/backends/orca/index.go:
- `createdTerminal.TabID` (L305) -> `tabID`.
Edit internal/backends/orca/hud.go:
- `NewOrcaHud` parameter `paneID` (L121) -> `types.PlacedHandle` (split it from a shared `string` list if it shares one).
Edit internal/grants/garm/index.go:
- Add `type requestID string` with doc `// requestID is the id garm gives a grant request.` after the imports.
- The `ID string` field of `wireRequest`, `decidedReply`, `deniedReply`, `challengeReply`, `approveRequest`, `denyRequest`,
  `challengeRequest` and `approveSignedRequest` -> `requestID`.
Then fix the type errors in both dirs as above.
