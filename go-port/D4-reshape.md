# D4: every JSON round trip goes through orchjson.Reshape

`packages/orch-go/internal/json/json.go` now has:

```go
// Reshape is value read back as T through its JSON form.
func Reshape[T any](value any) (T, error)
```

imported everywhere as `orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"`.

## The rewrite rule

A round trip is a `json.Marshal(x)` whose bytes go only into one `json.Unmarshal(bytes, &y)`:

```go
// before
data, err := json.Marshal(event)
if err != nil {
	return nil, err
}
var fields map[string]any
if err := json.Unmarshal(data, &fields); err != nil {
	return nil, err
}

// after
fields, err := orchjson.Reshape[map[string]any](event)
if err != nil {
	return nil, err
}
```

- T is the type of the value the old code unmarshalled into. A pointer target `var y *T` becomes `Reshape[*T]`.
- Errors return exactly as the old code returned them, with the same wrapping.
- A local generic helper that is itself a round trip (`viaJSON[T]`, `viewOf[T]`, `asWire[T]`, `reshape[T]`, `reshape[R]`) is deleted, and each of its callers calls `orchjson.Reshape[T]` with the same T.
- When the marshalled bytes are also used for anything else (written out, hashed, compared, sent, decoded in parts), or the unmarshal reads bytes that came from elsewhere, leave that site as it is and name it in your report.
- Delete `encoding/json` from a file's imports only when nothing else in it uses `json.`.

Each site below is named by its function and the line of its `json.Unmarshal`. Paths are under `packages/orch-go/`.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 agent, acp, adapters, control
- `internal/acp/entries.go`: `viaJSON[T]` L80, and its callers. `internal/acp/link.go`: L226.
- `internal/control/dispatch/dispatch.go`: `bridgeDelivery` L184. `internal/control/links/agent-links.go`: `ClosedLinkError` L28.
- `internal/agent/presence.go`: `isTextBlock` L32 and L43, `IsAssistantMessageLike` L57, `ExtractText` L116, L532.
- `internal/agent/peers.go`: `peerStatus` L84. `internal/agent/read.go`: `ReadAgent` L354 and L422, `readingValue` L443.
- `internal/adapters/opencode-session.go`: L612.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 commands
- `internal/commands/signer.go`: `guardSignerOf` L63. `internal/commands/lock.go`: `decodeLockVerdict` L44. `internal/commands/daemon.go`: `governed` L109. `internal/commands/attach.go`: `pieceOf` L50.
- `internal/commands/verbs/results.go`: `HumanResult` L102, `formatViewTokens` L338. `internal/commands/verbs/panes.go`: `viewOf[T]` L41, and its callers.
- `internal/commands/verbs/settings.go`: `entryRecord` L663, `builtNotifyEntries` L735, `launchSettingsEditor` L1059.
- `internal/commands/verbs/events.go`: `eventObject` L94, `StartEventsTransport` L650.
- `internal/commands/status/index.go`: `capacityLine` L42. `internal/commands/status/options.go`: `FilterRowKeys` L299.
- `internal/commands/index/council.go`: `stopOf` L62. `internal/commands/index/setup.go`: `configureNotifiers` L496.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 settings, hosts, notify, wire, client, herdr
- `internal/settings/registry.go`: `readAt` L153, `jsonShaped` L172. `internal/settings/project.go`: `MergeProjectSettings` L171, `ProjectSettings` L237. `internal/settings/manager.go`: L246 (`Effective`). `internal/settings/read.go`: `recordOf` L245, `SettingsFromFile` L321.
- `internal/hosts/link/link.go`: `greetingOf` L807, `notifyEventOf` L1308.
- `internal/notify/sinks.go`: `eventFields` L166.
- `internal/protocol/wire/codec.go`: `ParseRpcLine` L33.
- `internal/daemon/client/rpc.go`: `SubscribeEvents` L249 and L289.
- `internal/backends/herdr/hud.go`: L150. `internal/backends/herdr/notify.go`: `Deliver` L65.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 daemon server
- `internal/daemon/server/host-events.go`: `RelayedEvent` L160 and L182, `eventAgent` L348, `eventNewState` L364.
- `internal/daemon/server/work-loop.go`: `mergedHeaderContext` L184, `buildTaskHeader` L237, `reaskEvent` L561.
- `internal/daemon/server/events.go`: `eventObject` L29, `notifyEventWithFields` L96. `internal/daemon/server/status-events.go`: `makeNotifyEvent` L190.
- `internal/daemon/server/status-report.go`: `statusRowFields` L41, `resultRecord` L452, `runFromResult` L490.
- `internal/daemon/server/replay.go`: `bufferedEvents` L34. `control-outcomes.go`: `RecordControlOutcome` L32. `held-ending.go`: `publishHeldEvent` L77.
- `internal/daemon/server/handlers/table/table.go`: `reshape[R]` L72, and its callers. `handlers/fleet.go`: `CapacityOf` L101. `handlers/drive.go`: `PeerDrive` L227. `handlers/machine.go`: `sinkFields` L50, `checkFindings` L63. `handlers/screen.go`: `asWire[T]` L38, and its callers.
- `internal/daemon/server/orchd/adapters.go`: `reshape[T]` L23, and its callers. `internal/daemon/server/council/council.go`: `reshape[T]` L46, and its callers.
- `internal/daemon/server/tabs/tabs.go`: `ResolveTabFor` L117 and L126, `tabResultOf` L350.
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
