# D2: the plexer CLIs run on the shared tool pieces

`packages/orch-go/internal/backends` now holds, in `tool-exec.go`:

```go
type PlexerExecutor func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error)
func RunnerExec(ctx context.Context, runner run.Runner) ToolExecFunc          // runs through runner, stopped after the "timeout" option's ms
func RunnerPlexerExecutor(runner run.Runner, now func() time.Time) PlexerExecutor // RunTool through RunnerExec, DefaultToolRetry when policy.Attempts == 0
func ToolErrorRecord(err error) map[string]any                               // {message, status, stderr}: what ToolErrorDetail reads
```

and, in `shared-cli.go`, the list cache TypeScript's CLIs already share:

```go
type CliCacheEntry struct { At float64; Value any }
func FindFreshCacheEntry(now float64, cache map[string]CliCacheEntry, args []string, ttlMs float64) CliCacheLookup // Kind "hit" (Key, Value) or "miss" (Key)
```

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet` or any other go command: Rule 1 does not allow it.
Do not run `bun check`, `bun test` or `go test`: the lead runs them.

## T1 herdr, orca and tmux CLIs onto the shared pieces
Edit `packages/orch-go/internal/backends/herdr/cli.go`:
- L42: `type HerdrExecutor = backends.PlexerExecutor` in place of the func type. Keep its doc comment.
- `cli` struct (L71-76): the field `cache map[string]backends.CliCacheEntry`. Delete the `cacheEntry` type (L78-81).
- `CreateHerdrCli` (L84): the body becomes `if now == nil { now = time.Now }` then `return &cli{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now), now: now, cache: map[string]backends.CliCacheEntry{}}`.
- `NewHerdrCli` (L115): `cache: map[string]backends.CliCacheEntry{}`.
- `cli.herdr` (L122): replace the cache check with
  `lookup := backends.FindFreshCacheEntry(float64(c.now().UnixMilli()), c.cache, args, float64(config.PlexerTimeouts.ListCacheMs))`
  `if lookup.Kind == "hit" { cached, _ := lookup.Value.(json.RawMessage); return cached, nil }`
  and the store (L135) with `c.cache[lookup.Key] = backends.CliCacheEntry{At: float64(c.now().UnixMilli()), Value: value}`. Delete the `key :=` line.
- `clear(c.cache)` (L140, L187) stays.
- Every `errorRecord(err)` (L129, L147, L194, L294) becomes `backends.ToolErrorRecord(err)`. Delete `func errorRecord` (L328).
- Delete the imports the file no longer uses (`os/exec`, `run` if unused).
Edit `packages/orch-go/internal/backends/orca/cli.go` the same way:
- L50: `type OrcaExecutor = backends.PlexerExecutor`, doc comment kept.
- `cli` struct (L66-71): `cache map[string]backends.CliCacheEntry`; delete `cacheEntry` (L72-75).
- `CreateOrcaCli` (L108): body `if now == nil { now = time.Now }` then `return &cli{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now), now: now, cache: map[string]backends.CliCacheEntry{}}`.
- `NewOrcaCli` (L125): `cache: map[string]backends.CliCacheEntry{}`.
- `cli.read` (L167): the same `FindFreshCacheEntry` lookup and store as in herdr, storing `result`.
- Every `errorRecord(err)` (L174, L195, L269) becomes `backends.ToolErrorRecord(err)`. Delete `func errorRecord` (L280). Delete unused imports.
Edit `packages/orch-go/internal/backends/tmux/cli.go`:
- `executeTmux` (L50): the `RunTool` call's executor argument, the func literal over `runner` (L56-59), becomes `backends.RunnerExec(ctx, runner)`. Nothing else in the function changes.
Verify: packages/orch-go/internal/backends/herdr/cli.go packages/orch-go/internal/backends/orca/cli.go packages/orch-go/internal/backends/tmux/cli.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
