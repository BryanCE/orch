# D5: a map's sorted keys are slices.Sorted(maps.Keys(m))

Go's standard library already gives a map's keys in order: `slices.Sorted(maps.Keys(m))`. orch-go writes the same thing by hand 20 times: make a slice, range over the map appending each key, sort. Each one becomes the one call, and the two local generic copies (`sortedNames[V]`, `sortedKeys[V]`) go.

## The rewrite rule

```go
// before
names := make([]string, 0, len(request.Params))
for name := range request.Params {
	names = append(names, name)
}
sort.Strings(names)

// after
names := slices.Sorted(maps.Keys(request.Params))
```

- Only a loop that appends every key of a map, unfiltered and unchanged, then sorts the slice ascending. A loop that filters, converts (`string(key)`), appends values, ranges over a slice, or sorts with a custom order stays as it is: name it in your report.
- A key type that is not `string` works the same: `slices.Sorted` takes any ordered type.
- `sortedNames[V]` (`internal/hosts/link/link.go` L1475) and `sortedKeys[V]` (`internal/apigen/apigen.go` L142) are deleted; each caller becomes `slices.Sorted(maps.Keys(m))`.
- Add `"maps"` and `"slices"` to the imports where they are missing; delete `"sort"` when nothing else in the file uses it.

Paths are under `packages/orch-go/`. Each site is named by the line of its `for`.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 sorted key lists in apigen, entities, backends, doctor, adapters, store, policy
- `internal/apigen/apigen.go`: `sortedKeys[V]` L142 and its callers. `cmd/apigen/main.go`: `run` L64.
- `internal/entities/inventory.go`: `entitiesFromBackend` L187, `BuildEntities` L342.
- `internal/settings/shell/compaction.go`: `pickModel` L157.
- `internal/backends/orca/index.go`: `launchLine` L482. `internal/backends/tmux/index.go`: `tmuxEnvArgs` L845. `internal/backends/herdr/index.go`: `paneEnvFlags` L199.
- `internal/daemon/server/doctor/settings-file.go`: `CheckSpawnLimits` L27. `internal/daemon/server/doctor/runner.go`: `checkLiveFleetPairs` L105.
- `internal/adapters/claude.go`: `sortedRelativePaths` L530.
- `internal/store/grant-rows.go`: `grantDigest` L24, and the loop in `grantRequest`.
- `internal/policy/capacity.go`: `FleetCapacityOf` L174. `internal/policy/grant-sentence.go`: `RenderGrantRequest` L28.
Line numbers are from before the D1 to D4 waves landed: find each loop by its function name.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 sorted key lists in link and the settings verb
- `internal/hosts/link/link.go`: `sortedNames[V]` L1475 and its callers.
- `internal/commands/verbs/settings.go`: `printThinking` L1435.
Line numbers are from before the D1 to D4 waves landed: find each loop by its function name.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 sorted key lists in the work loop, status report and fleet
- `internal/daemon/server/work-loop.go`: `sortedPresence` L70. `internal/daemon/server/status-report.go`: `StartLivenessTick` L547. `internal/daemon/server/handlers/fleet.go`: `FleetSnapshot` L40.
Line numbers are from before the D1 to D4 waves landed: find each loop by its function name.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
