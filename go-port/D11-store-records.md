# D11: store reads that end in a map or a record go through one helper each

`packages/orch-go/internal/store/agent-view.go` now has, beside `queryRows` and `queryRow`:

```go
// queryMap reads query's rows through q into a map, each row giving one entry by entry.
func queryMap[T any, K comparable, V any](ctx context.Context, q queryer, query string, args []any, scan func(func(dest ...any) error) (T, error), entry func(T) (K, V)) (map[K]V, error)

// queryRecords reads query's rows through q and makes each a record by convert, in order.
func queryRecords[T, R any](ctx context.Context, q queryer, query string, args []any, scan func(func(dest ...any) error) (T, error), convert func(T) (R, error)) ([]R, error)

// queryRecord reads the one row of query through q and makes it a record by convert: nil when the
// query returns no row.
func queryRecord[T, R any](ctx context.Context, q queryer, query string, args []any, scan func(func(dest ...any) error) (T, error), convert func(T) (R, error)) (*R, error)
```

Paths are under `packages/orch-go/`. Find each site by its function name.

The rewrite: a `queryRows` call whose rows only fill a map, one entry per row, becomes one `queryMap` call, its entry func returning the key and value the loop sets. A `queryRows` call whose rows are only converted one by one into a slice becomes `queryRecords` with the converter. A `queryRow` call followed by `if err != nil || !found { return nil, err }`, one conversion, and `return &record, nil` becomes `return queryRecord(...)`. A body that does more than that (filters rows, reads more, keeps a row unconverted) stays, and you name it in your report. Errors return as they do now.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 maps
- `internal/store/agent-view.go`: `satelliteAxis` (its `fleet` func: `return queryMap(ctx, s.db, fleetQuery, nil, scan, pair)`), `currentTunings`, `currentForms`, `readLocations`.
- `internal/store/catalogue-rows.go`: `ReadCatalogues`.
- `internal/store/interval-rows.go`: `AgentLocations`, `openProcesses`.
- Any other function in these three files with the same map shape.
Verify: internal/store/agent-view.go internal/store/catalogue-rows.go internal/store/interval-rows.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 records
- `internal/store/lease-rows.go`: `LeaseHistory` and `LeasesByOrch` become `return queryRecords(ctx, s.db, <query>, <args>, ScanAgentLeases, leaseOf)`; delete `leasesOf` when nothing else calls it.
- `internal/store/run-rows.go`: `SelectRuns` (queryRecords), `SelectRun` (queryRecord).
- `internal/store/outbox-rows.go`: `selectOutbox` (queryRecords), `SelectOutboxMessage` (queryRecord).
- `internal/store/task-rows.go`: `TaskByID` (queryRecord with `taskRecord`).
- `internal/store/council-rows.go`: `WaitingReview`. `internal/store/host-rows.go`: `LatestHostLink`.
- Any other function in these six files with one of the two record shapes.
Verify: internal/store/lease-rows.go internal/store/run-rows.go internal/store/outbox-rows.go internal/store/task-rows.go internal/store/council-rows.go internal/store/host-rows.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 a verb's caller and invocation, and a peer drive's head
Edit `internal/commands/self.go`, after `WhoAmI` (L78):
```go
// CallerInvocation is who the caller is and name's parse of args: the two reads a verb that acts
// for its caller does first.
func CallerInvocation(ctx context.Context, services types.DaemonClient, name string, args []string) (CallerSelf, cli.Invocation, error) {
	self, err := WhoAmI(ctx, services)
	if err != nil {
		return CallerSelf{}, cli.Invocation{}, err
	}
	invocation, err := ParseCommand(name, args)
	return self, invocation, err
}
```
- Each `self, err := commands.WhoAmI(ctx, services)` directly followed by `invocation, err := commands.ParseCommand("<name>", args)`, with their error returns, becomes `self, invocation, err := commands.CallerInvocation(ctx, services, "<name>", args)` and one error return: in `internal/commands/control/control.go` `CmdPipe`, `CmdModel`, `CmdDispatch`, and any other in `internal/commands/`.
Edit `internal/daemon/server/handlers/drive.go`:
- Add after `peerDriveHead` (L207):
```go
// peerDriveHeadOf is a peer drive's agent and actor, and the kind of drive it asks for.
func peerDriveHeadOf(params wire.PeerDriveParams) (peerDriveHead, orchd.PeerDriveKind, error) {
	head, err := orchjson.Reshape[peerDriveHead](params)
	if err != nil {
		return peerDriveHead{}, "", err
	}
	kind, err := params.Kind()
	return head, kind, err
}
```
  using the type `params.Kind()` returns in place of `orchd.PeerDriveKind` if that is another name.
- `PeerDrive` (L224): its `Reshape` and `Kind` reads become `head, kind, err := peerDriveHeadOf(params)` and one error return.
Verify: internal/commands/self.go internal/commands/control/control.go internal/daemon/server/handlers/drive.go, and any other file you changed
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
