# D1: every store read goes through queryRows and queryRow

The store package has one query module, in `packages/orch-go/internal/store/agent-view.go`:

```go
// q is a store connection (s.db) or a transaction (tx): both satisfy queryer (lease-rows.go).
func queryRows[T any](ctx context.Context, q queryer, query string, args []any, scan func(func(dest ...any) error) (T, error)) ([]T, error) // no rows: []T{}, never nil
func queryRow[T any](ctx context.Context, q queryer, query string, args []any, scan func(func(dest ...any) error) (T, error)) (T, bool, error) // bool: a row came back; sql.ErrNoRows is (zero, false, nil)
func scanValue[T any](scan func(dest ...any) error) (T, error) // the scan for a query that selects one column
```

Each task below rewrites the hand-written reads in its files onto that module. Behaviour stays exactly the same: the same query text, the same arguments, the same result for every input, the same error messages.

## The rewrite rules

Rule A, many rows. A `QueryContext` call followed by `defer rows.Close()`, a `for rows.Next()` loop that scans each row, and `rows.Err()`:

```go
// before
rows, err := s.db.QueryContext(ctx, "SELECT agent_id, path FROM agent_projects WHERE x = ?", x)
if err != nil {
	return nil, err
}
defer rows.Close()
out := []ProjectRow{}
for rows.Next() {
	var row ProjectRow
	if err := rows.Scan(&row.AgentID, &row.Path); err != nil {
		return nil, err
	}
	out = append(out, row)
}
return out, rows.Err()

// after
return queryRows(ctx, s.db, "SELECT agent_id, path FROM agent_projects WHERE x = ?", []any{x}, func(scan func(dest ...any) error) (ProjectRow, error) {
	var row ProjectRow
	err := scan(&row.AgentID, &row.Path)
	return row, err
})
```

- The scan: when the query selects `<Table>Columns`, pass the generated `Scan<Table>` from `schema.gen.go` (it already has this signature). When it selects one column, pass `scanValue[T]` with T the type the loop scanned into. Otherwise write the func literal as above.
- A loop that builds a map or skips rows: call `queryRows` for the slice, then range over it to build the map or filter. The map's type and contents stay the same.
- A loop that keeps a `nil` slice when nothing matched becomes `[]T{}`: that is intended.
- Inside a transaction, pass `tx`; through a `q queryer` parameter, pass `q`.

Rule B, one row. A `QueryRowContext(...).Scan(...)` whose error is checked with `errors.Is(err, sql.ErrNoRows)`:

```go
// before
var state string
err := s.db.QueryRowContext(ctx, "SELECT state FROM tasks WHERE id = ?", id).Scan(&state)
if errors.Is(err, sql.ErrNoRows) {
	return nil, nil
}
if err != nil {
	return nil, err
}
return &state, nil

// after
state, found, err := queryRow(ctx, s.db, "SELECT state FROM tasks WHERE id = ?", []any{id}, scanValue[string])
if err != nil || !found {
	return nil, err
}
return &state, nil
```

- What the old code did on `sql.ErrNoRows` it now does on `!found`, whatever it was: return nil, return false, return a named error, insert a row.
- A `QueryRowContext` whose error is never checked against `sql.ErrNoRows` (a `COUNT(*)`, `EXISTS`, `MAX` that always returns a row) stays as it is.
- After the rewrite, delete any `errors` or `database/sql` import the file no longer uses.

Leave alone: `queryRows`, `queryRow` and `scanValue` themselves, `write-queue.go`, every `ExecContext`, and every `_test.go` file. Do not change a function's name, parameters or results, except where a task says so.

Verify (from the repo root):
- `gofmt -l <your files>` prints nothing.
- Read each rewrite back against the rules above. Do not run `go vet` or any other go command: Rule 1 does not allow it.

Do not run `bun check`, `bun test` or `go test`: the lead runs them over the whole wave. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 task-rows, worker, identity, status, space
Edit `packages/orch-go/internal/store/task-rows.go`, applying rule A or B to every query in: `taskIDsInState` (L58), `TaskState` (L243), `TaskByID` (L262), `AgentsInTaskScope` (L278), `AllTasks` (L315), `AttemptsOf` (L369), `intakeSpaces` (L390), `OpenTasksInScope` (L408, both queries), `IntakesOf` (L512).
Edit `worker-rows.go` `IsWorkerAgent` (L21), `store-identity.go` `StoreID` (L12), `status-rows.go` `SelectAgentStatus` (L12) and `SelectAgentStatuses` (L24), `space-rows.go` `ListSpaces` (L13), `SpaceNameTaken` (L56), `InsertSpace` (L68), `SpaceOccupied` (L96). All under `packages/orch-go/internal/store/`.
Verify: task-rows.go worker-rows.go store-identity.go status-rows.go space-rows.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 agents, intervals, leases, per-agent rows
Edit, under `packages/orch-go/internal/store/`, applying rule A or B to every query in:
- `agent-rows.go`: `rowExists` (L73), `agentByIDIn` (L83), `liveAgentID` (L102), `liveProcessAgentID` (L120), `InsertAgentIn` (L238), `ClaimAgent` (L284), `originOf` (L441), `hostByID` (L773).
- `interval-rows.go`: `closeOpen` (L68), `openLocationOf` (L101), `SetAgentPlexerIn` (L282), `openProcessIn` (L320).
- `lease-rows.go`: `openLeaseRow` (L67), `insertLease` (L88).
- `lane-rows.go` `LaneOf` (L24), `read-only-rows.go` `ReadOnlyOf` (L23), `extension-rows.go` `AgentExtension` (L24), `home-rows.go` `HomeHandle` (L23).
Verify: agent-rows.go interval-rows.go lease-rows.go lane-rows.go read-only-rows.go extension-rows.go home-rows.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 hosts, grants, councils, events, catalogues
Edit, under `packages/orch-go/internal/store/`, applying rule A or B to every query in:
- `host-rows.go`: `BindHostName` (L49), `HostIDOfName` (L79), `HostEventCursor` (L95), `closeOpenLink` (L116), `OpenHostLink` (L136), `CloseOrphanedHostLinks` (L180), `EnsureHostPlexer` (L230), `HostPlexers` (L265), `LatestHostLink` (L298), `linkedHostsOf` (L330).
- `grant-rows.go`: `SelectGrantLayer` (L53), `grantRequest` (L75), `grantRequests` (L100), `GrantRequestState` (L194), `AdmissibleGrantIn` (L221). In `grantRequest` and `AdmissibleGrantIn`, change the parameter `q interface { ... }` to `q queryer`; every caller passes `s.db` or a `*sql.Tx`, which satisfy it.
- `council-rows.go`: `CouncilAt` (L30), `CouncilMembersOf` (L41), `LastRound` (L65), `WaitingReview` (L98), `CouncilReviewsOf` (L127).
- `event-rows.go`: `NewestEventSeq` (L11), `SelectEventsSince` (L54), `OldestEventSeq` (L84). `catalogue-rows.go`: `ReadCatalogues` (L9).
Verify: host-rows.go grant-rows.go council-rows.go event-rows.go catalogue-rows.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 outbox, questions, runs, doctor, presence, pairs, locks, migrations
Edit, under `packages/orch-go/internal/store/`, applying rule A or B to every query in:
- `outbox-rows.go`: `SelectOpenOutboxTargets` (L112), `SelectOutboxMessage` (L130), `OutboxMessageState` (L146), `OutboxMessageUnsent` (L163), `OutboxMessageOpen` (L173), `BumpOutboxAttempt` (L213), `selectOutbox` (L235).
- `question-rows.go`: `QuestionByID` (L95), `PendingQuestion` (L107), `PendingQuestions` (L119), `QuestionOptionsOf` (L156).
- `run-rows.go`: `SelectRuns` (L67), `LatestResultTexts` (L100), `SettledDispatchIds` (L125), `SelectRun` (L143).
- `doctor-rows.go`: `OpenLeaseRows` (L25), `OpenEnvironmentRows` (L43), `OpenOrphanRows` (L65), `AgentIDsByName` (L88).
- `presence-rows.go` `SpawnerIds` (L14), `orch-pair-rows.go` `PairedOrchIDs` (L43), `command-lock-rows.go` `SelectCommandLocks` (L22).
- `connection.go`: `rejectPredatingMigrations` (L149), `migrate` (L165), `LivePresenceHolders` (L220). Pass the `*sql.DB` they hold as the queryer.
Verify: outbox-rows.go question-rows.go run-rows.go doctor-rows.go presence-rows.go orch-pair-rows.go command-lock-rows.go connection.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
