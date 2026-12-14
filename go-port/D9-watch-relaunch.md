# D9: one watch registration and replay in rpc.go, one bridge wait after a relaunch

TypeScript paths are under `packages/orch/`, Go paths under `packages/orch-go/`. Find each site by its function name when a line has moved.

Verify a TypeScript file with `bunx oxlint <files>` and `bunx tsc --noEmit -p packages/orch` from the repo root, a Go file with `gofmt -l <files>` printing nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. When oxlint is given only Go files it says `No files found to lint`: that is not a block.

## T1 rpc.go: start a watch, read what a place missed
Edit `internal/daemon/server/rpc.go`:
- Add, before `watchRequest` (L628):
```go
// startWatch makes watch the connection's watch and registers it with the server, so pushes reach it.
func (s *rpcServer) startWatch(w *socketWriter, state *connectionState, watch *watchState) {
	state.mu.Lock()
	state.watch = watch
	state.mu.Unlock()
	s.shared.mu.Lock()
	s.shared.watches[w] = watch
	s.shared.mu.Unlock()
}

// missedSince is the buffered events after place, from origin's view (nil for this host's own). ok
// is false when there is nothing to replay: the read failed and is logged, or place is older than
// the buffer and the connection has been told to take a snapshot.
func (s *rpcServer) missedSince(w *socketWriter, place orchd.EventLogPlace, origin *types.HostId) ([]types.BufferedEvent, bool) {
	missed, ok, err := s.shared.replayBuffer.Resume(s.ctx, place, origin)
	if err != nil {
		s.logger.Warn("rpc.replay-failed", map[string]types.LogValue{"error": logValue(util.ErrorMessage(err))}, nil)
		return nil, false
	}
	if !ok {
		w.Line(orchd.SnapshotRequiredLine{Kind: "snapshot-required"})
		return nil, false
	}
	return missed, true
}
```
- `watchRequest`: the six lines that set `state.watch` and `s.shared.watches[w]` become `s.startWatch(w, state, watch)`. Its `Resume` call and the two checks after it become `replay, ok := s.missedSince(w, *params.Place, nil)` and `if !ok { return }`; the push loop stays.
- `awaitPushesRequest` (L760): the same six lines for `watcher` become `s.startWatch(w, state, watcher)`. Its `onSettle` cleanup stays.
- `replaySubscription` (L854): its `Resume` call and the two checks become `missed, ok := s.missedSince(w, *params.Place, state.peerHost())` and `if !ok { return }`; the line loop stays.
Verify: internal/daemon/server/rpc.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 one bridge wait after a relaunch, both languages
The restart in a form waits for the bridge the way a relaunch does, with no command and no relaunch to report. Both go through one function, which also logs the timeout for a restart in a form.
Edit `src/daemon/server/handlers/relaunch.ts`:
- `awaitRelaunchedBridge` (L128): `command: string` becomes `command: string | null`, `relaunch: Relaunch` becomes `relaunch: Relaunch | null`, and its doc says a restart in a form passes null for both.
- `restartInForm` (L194): its last two lines become `return awaitRelaunchedBridge(state, agent, wasUpdatedAt, null, null);`.
Edit `internal/daemon/server/handlers/relaunch.go`:
- `awaitRelaunchedBridge` (L270): `command string` becomes `command *string`, `relaunch orchd.Relaunch` becomes `relaunch *orchd.Relaunch`, and the outcomes set `Command: command, Relaunched: relaunch`. The doc says a restart in a form passes nil for both.
- Its callers (L328, L519) pass `&planned.command, &planned.relaunch`.
- `restartInForm`: from its `pollBridge` call (L427) to its end becomes `return awaitRelaunchedBridge(ctx, state, agent, wasUpdatedAt, nil, nil)`.
Verify: src/daemon/server/handlers/relaunch.ts internal/daemon/server/handlers/relaunch.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
