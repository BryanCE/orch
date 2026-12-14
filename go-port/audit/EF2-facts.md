# EF2 facts

## 1. Startup signals

- TypeScript: `startupSignal` (`packages/orch/src/commands/spawn/report.ts:34`) is called by `confirmAgentsCameUp` at `report.ts:90`; that function is called by `confirmFleetCameUp` at `report.ts:112`. `confirmFleetCameUp` is called from the spawn reporting path at `report.ts:...` (within this module). `awaitAgentsUp` (`report.ts:45`) is called only from `confirmAgentsCameUp` (`report.ts:91`). It reads `timeouts.spawn_attach_ms` for its deadline and `timeouts.spawn_attach_poll_ms` for retry sleep (`report.ts:50,73`); RPC requests use `requestTimeoutMs` supplied by the caller. The settings defaults/schema are `packages/orch/src/settings/schema.ts:106,290-291`.
- Go: `startupSignal` (`packages/orch-go/internal/commands/spawn/index/report.go:44`) is called by `confirmAgentsCameUp` (`:142`); that is called by `confirmFleetCameUp` (`:...`). `awaitAgentsUp` (`:72`) is called by `confirmAgentsCameUp` (`:144`). Its timeout inputs are `timeouts.SpawnAttachMS` and `SpawnAttachPollMS` (`:84,105`), with `requestTimeoutMs` also passed through.
- The startup predicate reads only `StatusWireRow.bridgeAttached` for startup `bridge`, or `StatusWireRow.stateFallback` (negated) for startup `start`: TypeScript `report.ts:35-36`; Go `report.go:49-52`.

## 2. Status rows and bridge attachment

- TypeScript rows are built by `buildFleetStatus` (`packages/orch/src/daemon/server/fleet-status.ts`; called by `fleetStatus`, `packages/orch/src/daemon/server/state.ts:51-64`). `liveFacts` fills `stateFallback` from `deriveState` (`fleet-rows.ts:67-75,228-233`); base row initializes `bridgeAttached: null` (`fleet-rows.ts:204`), and `fleetStatus` overlays `linkAttached(row.key)` (`state.ts:64`).
- Go builds rows in `BuildFleetStatus` (`packages/orch-go/internal/daemon/server/fleet-rows.go`, called by `daemon/server/fleet-status.go:...`). It sets `StateFallback` from `deriveState` (`fleet-rows.go:109-119,402,417`). The status builder sets `BridgeAttached` from `links.LinkAttached(row.Key)` (`fleet-status.go:123`); remote host facts may replace it from the remote row (`daemon/server/handlers/status.go:29-43`).
- A bridge attaches through TypeScript `attachLink` (`packages/orch/src/control/agent-links.ts:39-45`), called by bridge/connection handling; detaches through `detachLink` (`agent-links.ts:48-61`), called on RPC connection cleanup (`packages/orch/src/daemon/server/rpc.ts:113,320`) and held-session teardown (`packages/orch/src/daemon/server/session-agents.ts:214,281`). `dropLinks` also clears all links on teardown (`agent-links.ts:88-93`). Go's attach callback is wired by `orchd` (`packages/orch-go/internal/daemon/server/orchd/orchd.go:380`) and invoked on attach handling in `rpc.go:577-578,857-858`; connection teardown is in `rpc.go:1037-1086`.

## 3. Harness traits

- CLI spawn resolves traits by harness id in its spawn result: TypeScript `confirmFleetCameUp` finds `spawned.harnesses.find(harness => harness.id === id)` (`packages/orch/src/commands/spawn/report.ts:109-110`); traits are constructed from the adapter, form, and extension by `harnessTraits` (`packages/orch/src/commands/spawn/index.ts:68-...`).
- Go `confirmFleetCameUp` searches `spawned.Harnesses` for matching `Id` (`packages/orch-go/internal/commands/spawn/index/report.go:...`); spawn computes traits using `HarnessTraits` (`packages/orch-go/internal/commands/spawn/index/index.go:129-147,240`). Traits are carried in the spawn reply, not looked up by an agent id in orchd.

## 4. Setup smoke

- TypeScript `runSetupSmoke` (`packages/orch/src/setup/smoke.ts:69-...`) loops until its deadline, repeatedly calling `readSmokeResult` and sleeping 500 ms (`:90-95`). It reads the result through `agent-read` with `read: { kind: "result" }` and only accepts a found result sourced from presence (`:31-36`).
- Go `RunSetupSmoke` (`packages/orch-go/internal/setup/smoke/smoke.go:170-...`) uses the same timed read loop (`:189-202`), with `ReadResultText` and a 500 ms `pollMs` (`:25,190-201`). Neither implementation waits for an agent state through `agent-wait`.
- The result report itself carries no agent state: TypeScript `acceptResultReport` stores it via `writeResult` (`packages/orch/src/daemon/server/status-report.ts:230-...`); Go `AcceptResultReport` calls `presence.WriteResult` (`packages/orch-go/internal/daemon/server/status-report.go:...`). It settles the associated run as `done` (`status-report.ts` `runFromResult`; Go `runFromResult`), but does not write `done` to the agent status row. Claude reports state separately via `report-status` before `report-result` (`packages/orch/extensions/claude/hooks.ts:145-150`).

## 5. held-ending

- Restart delay is fixed at 10 ms: TypeScript `restartOrchd` (`packages/orch/src/daemon/server/held-ending.ts:31-35`); Go `restartDelay` (`packages/orch-go/internal/daemon/server/held-ending.go:18`) used by `RestartOrchd` (`:59-60`).
- The Go and TypeScript implementation say restart follows the reload/update caller's reply. The RPC reply write is TypeScript `socket.write(callAnswer(response))` in `packages/orch/src/daemon/server/rpc.ts:89`; it does not take a flush callback or return a flush-completion signal. The stated 10 ms delay is therefore a delay, not a write-completion notification. (EV7 describes the desired socket-write sequencing; no flush callback is present in this write call.)

## 6. Text caps and event summary settings

- `packages/orch/extensions/claude/hooks.ts:33` declares `MAX_TEXT=400`; it truncates the question text and `lastText` status fields (`:136-142,149`), sent in `question` and `report-status` reports to orchd.
- `packages/orch/extensions/claude/mod.ts:26` declares `MAX_TEXT=400`; the mod truncates reported final/status text and question content before daemon reports (the mod uses it in report-stop/question paths; see `reportStop`/question handling in `mod.ts`).
- `packages/orch/extensions/claude/asks.ts:54` truncates serialized, whitespace-collapsed `tool_input`; it is included in the `question` sent to orchd for the permission ask (`asks.ts:51-57`).
- `packages/orch/extensions/codex/index.ts:23` declares 400; it truncates extracted Codex result text placed in `lastText`, sent in `report-status` (`:35-46`), and sends result text in `report-result` (`:48-...`). Go Claude hook has corresponding `maxText=400` (`packages/orch-go/internal/extensions/claude/hooks.go:23`); Go Codex equivalent is `notifyMaxText=400` (`packages/orch-go/internal/extensions/codex/index.go:10`).
- `event_chars` is emitted as a Claude plugin user-config value from `settings.daemon.harness_event_chars` (`packages/orch/src/adapters/claude-plugin.ts:72`); Claude's daemon options read that configured option as `eventChars` (`packages/orch/extensions/claude/daemon.ts:46`), and the mod passes it to `eventSummary` (`extensions/claude/mod.ts`, `reportEvent`). The hook shim applies the same setting directly to `eventSummary(input, settings.daemon.harness_event_chars)` (`extensions/claude/hooks.ts:188`). orchd applies `daemon.harness_event_chars` when converting report events (`packages/orch/src/daemon/server/handlers/table.ts:137`) and `monitor.summary_chars` when rendering monitor event lines (`packages/orch/src/daemon/server/rpc.ts:217`). Defaults/schema: `packages/orch/src/settings/schema.ts:97,109,362`.

## 7. Claude shell timeout values

- `SHELL_DEFAULT_TIMEOUT_MS` and `SHELL_MAX_TIMEOUT_MS` in `packages/orch/extensions/claude/tool-gate.ts:12-13` are read by `shellTimeoutWithWait` (`:23-25`), called when a lock ruling adds lock wait to a shell tool timeout (`:67`). The comments identify them as Claude shell-tool behavior, but the 120-second default and 600-second cap are orch's chosen values; no Claude documented-limit claim is stated there.
- `HTTP_MAX_TIMEOUT_MS` (`packages/orch/extensions/claude/mod-api.ts:6`) is read by the mod's HTTP call handling (`packages/orch/extensions/claude/mod.ts`, HTTP requests); its declaration explicitly says it is the longest `$.http` call and Claude's own limit, matching Claude's API declaration file.

Not checked: exact remaining line numbers for the spawn reporting call chain, Go status-row builder file/line, Go result helper, Go socket reply write, Go bridge detach callback, and the precise mod HTTP timeout call site; the TypeScript mod references described above were confirmed by the source, but some helper-body locations were not individually enumerated.
