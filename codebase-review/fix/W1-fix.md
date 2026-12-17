# W1 fix

## T1 Go owns its help, skills and toast script
Go keeps its own copy of the files in `packages/orch-go/internal/assets/{help,skills,scripts}`
(already present and tracked). The copy step from `packages/orch` goes away.
Edit `packages/orch-go/internal/assets/`:
- `mv assets.gen.go assets.go` (plain `mv`, never `git mv`).
- `assets.go` end state, exactly:
  ```go
  // Package assets holds the files orch-go embeds: help text, packaged skills and the WSL toast script.
  package assets

  import "embed"

  // Files holds the help text, the packaged skills and the WSL toast script.
  //
  //go:embed help skills scripts
  var Files embed.FS
  ```
Delete `packages/orch-go/internal/apigen/assets.go` and `packages/orch-go/internal/apigen/assets_test.go` (plain `rm`).
Edit `packages/orch-go/cmd/apigen/main.go`:
- Package comment (L1-6): delete "; and from packages/orch, the help text, packaged skills and WSL toast script of
  package assets". The sentence ends after "package fileschema's copy of them.".
- Delete the `orch` flag (L30) and the `assetsOut` flag (L31).
- Delete the block from `assets, err := apigen.AssetFiles(*orch)` (L46) to the end of the
  `removeStaleAssets` call (L58).
- Delete `func removeStaleAssets` and its doc comment (L98 to the end of the file).
- Delete the imports that are then unused (`io/fs`, `strings`).
Verify: "/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch-go; go build ./...; go vet ./cmd/apigen ./internal/apigen ./internal/assets; go run ./cmd/apigen -check"
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
