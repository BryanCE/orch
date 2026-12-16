# Go clock and context sites

Scope: non-test Go under `packages/orch-go/internal`; generated files and tools excluded. The function and receiver columns describe lexical scope at each site. Caller paths are traced only where established below; otherwise marked `untraced` rather than guessed.

## `acp`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/acp/link.go:39` | `package scope` | `ctx     context.Context` | struct field | untraced |

## `adapters`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/adapters/claude-version.go:35` | `contextWithTimeout` | `return context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)` | field/closure or nothing | untraced |

## `adapters`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/adapters/claude.go:753` | `claudeRefusal` | `ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)` | field/closure or nothing | untraced |

## `adapters`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/adapters/model-catalogue.go:46` | `package scope` | `ctx    context.Context` | struct field | untraced |
| `orch-go/internal/adapters/model-catalogue.go:61` | `CreateModelCatalogue` | `timer := time.NewTimer(delay)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `adapters`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/adapters/opencode-server.go:223` | `Listen` | `ctx, cancel := context.WithCancel(context.Background())` | field/closure or nothing | untraced |
| `orch-go/internal/adapters/opencode-server.go:249` | `follow` | `case <-time.After(s.reconnect):` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/adapters/opencode-server.go:417` | `start` | `timer := time.NewTimer(time.Duration(readyMs) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `adapters`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/adapters/opencode-session.go:223` | `launchModel` | `deadline := time.Now().Add(wait)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/adapters/opencode-session.go:234` | `launchModel` | `if !time.Now().Before(deadline) {` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/adapters/opencode-session.go:241` | `launchModel` | `timer := time.NewTimer(poll)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/adapters/opencode-session.go:332` | `followNothing` | `ctx                   context.Context` | struct field | untraced |
| `orch-go/internal/adapters/opencode-session.go:349` | `driveSession` | `ctx, cancel := context.WithCancel(context.Background())` | field/closure or nothing | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/daemon-client.go:49` | `package scope` | `attachCtx    context.Context` | struct field | untraced |
| `orch-go/internal/agent/daemon-client.go:174` | `Attach` | `ctx, cancel := context.WithCancel(context.Background())` | field/closure or nothing | untraced |
| `orch-go/internal/agent/daemon-client.go:287` | `scheduleRetry` | `timer := time.NewTimer(time.Duration(settings) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/model-control.go:60` | `resolveRegistryModel` | `time.Sleep(time.Duration(wait) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/peer-tools.go:58` | `registerPeerTools` | `ctx := context.Background()` | field/closure or nothing | untraced |
| `orch-go/internal/agent/peer-tools.go:77` | `registerPeerTools` | `ctx := context.Background()` | field/closure or nothing | untraced |
| `orch-go/internal/agent/peer-tools.go:94` | `registerPeersCommand` | `ctx := context.Background()` | field/closure or nothing | untraced |
| `orch-go/internal/agent/peer-tools.go:118` | `registerTellCommand` | `ctx := context.Background()` | field/closure or nothing | untraced |
| `orch-go/internal/agent/peer-tools.go:170` | `readPeerAgent` | `ctx := context.Background()` | field/closure or nothing | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/presence.go:224` | `createAgentPresence` | `_, err := options.daemon.PostControlOutcome(context.Background(), types.ControlOutcomeReport{ControlOutcomeBody: outcome, Key: presence.State.Key})` | field/closure or nothing | untraced |
| `orch-go/internal/agent/presence.go:229` | `createAgentPresence` | `presence.report("presence.status-write-failed", presence.writeStatusLocked(context.Background()))` | field/closure or nothing | untraced |
| `orch-go/internal/agent/presence.go:281` | `initPresence` | `p.report("presence.delivery-failed", p.routeDelivery(context.Background(), delivery))` | ctx in scope | untraced |
| `orch-go/internal/agent/presence.go:282` | `initPresence` | `}, func() { p.report("presence.forget-key-failed", p.forgetKey(context.Background())) })` | ctx in scope | untraced |
| `orch-go/internal/agent/presence.go:286` | `initPresence` | `go func() { p.report("presence.load-name-failed", p.loadName(context.Background())) }()` | ctx in scope | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/read.go:41` | `package scope` | `ctx         context.Context` | struct field | untraced |

## `agent`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/agent/tools.go:107` | `Execute` | `key, err := presence.OwnPresenceKey(context.Background(), harnessCtx)` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:120` | `Execute` | `if err := tool.daemon.PostQuestion(context.Background(), types.AgentNotice{` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:141` | `Execute` | `_, answer, err := presence.waitAnswer(context.Background(), questionID)` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:188` | `registerAgentTools` | `presence.report("presence.init-failed", presence.initPresence(context.Background(), harnessCtx))` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:205` | `registerAgentTools` | `presence.report("presence.init-failed", presence.initPresence(context.Background(), harnessCtx))` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:404` | `publishStatus` | `presence.report("presence.status-write-failed", presence.writeStatus(context.Background()))` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:573` | `recordFailedAgentRun` | `presence.report("presence.result-write-failed", presence.writeResult(context.Background(), finalText))` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:598` | `completeSettledAgentRun` | `if err := presence.writeResult(context.Background(), finalText); err != nil {` | field/closure or nothing | untraced |
| `orch-go/internal/agent/tools.go:694` | `askToolGate` | `response, err := options.Daemon.Ask(context.Background(), types.RpcMethod("tool-gate"), params)` | field/closure or nothing | untraced |

## `backends`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/backends/process.go:85` | `Signal` | `foreground, err := readForeground(context.Background(), handle)` | field/closure or nothing | untraced |

## `commands`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/commands/daemon.go:53` | `waitForDaemon` | `status, err := client.RequestUntilAnswered(ctx, orchDir, wire.DaemonStatusCall(), time.Now().UnixMilli()+timeouts.DaemonStartGraceMS, timeouts.DaemonStartAttemptMS, timeouts.DaemonConnectPollMS,` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/commands/daemon.go:218` | `probeStartingDaemon` | `verdict, err := client.AwaitDaemonProbe(ctx, source, os.Getenv, directory, time.Now().UnixMilli()+timeouts.DaemonBindGraceMS)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `control`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/control/outcome.go:37` | `AwaitControlOutcome` | `timer := time.NewTimer(time.Duration(timeoutMs * float64(time.Millisecond)))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `grants`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/grants/origin.go:56` | `OriginGrants` | `ctx    context.Context` | struct field | untraced |

## `presence`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/presence/store.go:541` | `heldPresenceOf` | `if err := book.refreshProcess(context.Background(), db, agentID); err != nil {` | ctx in scope | untraced |
| `orch-go/internal/presence/store.go:546` | `heldPresenceOf` | `if err := book.applyRun(context.Background(), s, run); err != nil {` | ctx in scope | untraced |

## `retry`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/retry/retry.go:44` | `exhausted` | `time.Sleep(time.Duration(ms * float64(time.Millisecond)))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `settings`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/settings/auto-repair.go:52` | `AutomaticSettingsRepair` | `return ApplySettingsRepairs(reg, context.Background(), manager, repairs)` | field/closure or nothing | untraced |

## `settings`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/settings/registry.go:383` | `buildSettingRow` | `return writeSettingValue(context.Background(), manager, writer, value)` | ctx in scope | untraced |
| `orch-go/internal/settings/registry.go:385` | `buildSettingRow` | `row.spec.Clear = func(manager types.SettingsManager) error { return clearer(context.Background(), manager) }` | ctx in scope | untraced |
| `orch-go/internal/settings/registry.go:536` | `WriteRegisteredSetting` | `return writeSettingValue(context.Background(), manager, row.write, value)` | field/closure or nothing | untraced |
| `orch-go/internal/settings/registry.go:549` | `ClearRegisteredSetting` | `return row.clear(context.Background(), manager)` | field/closure or nothing | untraced |

## `settings`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/settings/storage.go:118` | `acquireLock` | `time.Sleep(time.Duration(policy.IntervalMs) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/settings/storage.go:125` | `clearStaleLock` | `if statErr == nil && time.Since(info.ModTime()) > time.Duration(policy.StaleMs)*time.Millisecond {` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `setup`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/setup/io.go:324` | `PromptText` | `return tui.Input(context.Background(), screen, "", tui.AcceptAll, func(phase tui.Phase, line string, cursor int, _ orchd.Optional[string]) string {` | field/closure or nothing | untraced |
| `orch-go/internal/setup/io.go:344` | `PromptSelect` | `return tui.Select(context.Background(), screen, values, initial, func(phase tui.Phase, cursor int) string {` | field/closure or nothing | untraced |
| `orch-go/internal/setup/io.go:370` | `PromptMultiselect` | `return tui.MultiSelect(context.Background(), screen, values, disabled, initial, func(phase tui.Phase, cursor int, selected []string) string {` | field/closure or nothing | untraced |
| `orch-go/internal/setup/io.go:466` | `PromptAutocomplete` | `return tui.Autocomplete(context.Background(), screen, searchOptions(options), initial, autocompleteRender(message, options, maxItems, false))` | field/closure or nothing | untraced |
| `orch-go/internal/setup/io.go:473` | `PromptAutocompleteMultiselect` | `return tui.AutocompleteMulti(context.Background(), screen, searchOptions(options), initial, autocompleteRender(message, options, maxItems, true))` | field/closure or nothing | untraced |
| `orch-go/internal/setup/io.go:508` | `startSpinner` | `ticker := time.NewTicker(spinnerInterval)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `shared`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/shared/sleep.go:11` | `SleepWithin` | `timer := time.NewTimer(time.Duration(milliseconds) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `store`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/connection.go:190` | `migrate` | `appliedAt := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/store/connection.go:224` | `LivePresenceHolders` | `rows, err := queryRows(context.Background(), direct{db}, stmt("SELECT p.agent_id, h.host_id, p.pid, p.start_token, a.kind FROM agent_processes p JOIN agents a ON a.id = p.agent_id JOIN agent_hosts h ON h.agent_id = p.agent_id AND h.until IS NULL WHERE p.until IS NULL"), func(scan scanRow) (presenceRow, error) {` | field/closure or nothing | untraced |

## `store`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/inspect.go:31` | `InspectStoreFile` | `ctx := context.Background()` | field/closure or nothing | untraced |

## `store`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/open.go:62` | `release` | `s.DrainWrites(context.Background())` | field/closure or nothing | untraced |

## `store`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/unit.go:190` | `waitFor` | `timer := time.NewTimer(s.busyTimeout)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `store`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/write-queue.go:187` | `drainLoop` | `s.DrainWrites(context.Background())` | field/closure or nothing | untraced |
| `orch-go/internal/store/write-queue.go:219` | `DrainWrites` | `startedAt := time.Now()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/store/write-queue.go:229` | `DrainWrites` | `drained(DrainRecord{Rows: len(queued), Batched: batched, ElapsedMs: float64(time.Since(startedAt).Microseconds()) / 1000})` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `util`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/util/rename-posix_windows.go:36` | `renamePosix` | `time.Sleep(delay)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `util`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/util/start-token_unix.go:20` | `PsField` | `ctx, cancel := context.WithTimeout(context.Background(), psFieldTimeout)` | field/closure or nothing | untraced |

## `util`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/util/util.go:246` | `Sleep` | `time.Sleep(time.Duration(ms * float64(time.Millisecond)))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `worktrees`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/worktrees/repository.go:46` | `RunWorktreeCommand` | `ctx := context.Background()` | field/closure or nothing | untraced |

## `store/storetest`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/store/storetest/handle.go:15` | `Handle` | `handle, err := store.OpenHandle(context.Background(), dir, time.Second)` | field/closure or nothing | untraced |

## `hosts/link`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/hosts/link/link.go:101` | `Error` | `ctx   context.Context` | struct field | untraced |
| `orch-go/internal/hosts/link/link.go:448` | `sleep` | `timer := time.NewTimer(wait)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/hosts/link/link.go:493` | `request` | `timer := time.NewTimer(ms(timeoutMs))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/hosts/link/link.go:532` | `settlePending` | `ctx      context.Context` | struct field | untraced |
| `orch-go/internal/hosts/link/link.go:1246` | `startPinging` | `ticker := time.NewTicker(ms(links.PingIntervalMS))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/hosts/link/link.go:1387` | `redialAfter` | `ctx context.Context` | struct field | untraced |

## `extensions/claude`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/extensions/claude/hooks.go:134` | `modelOf` | `ctx      context.Context` | struct field | untraced |
| `orch-go/internal/extensions/claude/hooks.go:303` | `gateToolCall` | `deadline := time.Now().Add(time.Duration(h.settings.Daemon.RequestTimeoutMS) * time.Millisecond).UnixMilli()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/client`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/client/reach.go:116` | `probeBudget` | `return max(timeouts.DaemonProbeFloorMS, min(timeouts.DaemonProbeMS, deadline-time.Now().UnixMilli())), nil` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/client/reach.go:384` | `settleLiveDaemon` | `graced, err := AwaitDaemonProbe(ctx, source, getenv, directory, time.Now().UnixMilli()+timeouts.DaemonBindGraceMS)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/client/reach.go:410` | `startDaemon` | `started, err := AwaitDaemonProbe(ctx, source, getenv, directory, time.Now().UnixMilli()+timeouts.DaemonStartGraceMS)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/client`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/client/rpc.go:295` | `IgnoreRefusal` | `ctx       context.Context` | struct field | untraced |

## `daemon/client`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/client/socket.go:97` | `DaemonEndpoints` | `deadline := time.Now().Add(time.Duration(timing.WaitMs) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/client/socket.go:247` | `orchdAnswered` | `if reached(outcome) \|\| !time.Now().Before(deadline) {` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/events.go:203` | `deliverEvent` | `sinks.Notify(context.Background(), *orchDir, configured, entries, canonical, NotifierOptions(logger))` | field/closure or nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/held-ending.go:77` | `Restart` | `if err := EndHeldAgents(context.Background(), state, "restarted", time.Now); err != nil {` | field/closure or nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/rpc.go:114` | `onClose` | `ctx                 context.Context` | struct field | untraced |
| `orch-go/internal/daemon/server/rpc.go:449` | `logRpc` | `orchlog.Int("elapsedMs", time.Since(startedAt).Milliseconds()),` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/rpc.go:479` | `dispatchRequest` | `startedAt := time.Now()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/rpc.go:587` | `attachRequest` | `startedAt := time.Now()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/rpc.go:1028` | `identityRequest` | `startedAt := time.Now()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/session-agents.go:223` | `report` | `_, err := AcceptStatusReport(events.state, context.Background(), events.state.Directory, events.state.Store.Get(), events.state.Control, events.key, patch, publishTo(events.state), events.state.Clock().UnixMilli())` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:267` | `OnTurnEnded` | `_, err := AcceptResultReport(events.state, context.Background(), events.state.Directory, events.state.Store.Get(), events.key, types.ResultReport{Text: text, DispatchId: events.dispatchID.PatchOrKeep(), FinishedAt: finished}, events.state.Clock().UnixMilli())` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:278` | `OnAsk` | `if err := events.state.Store.Get().RecordQuestion(context.Background(), store.QuestionInput{` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:305` | `OnAskDropped` | `if err := events.state.Store.Get().DropQuestion(context.Background(), string(questionID), events.state.Clock().UnixMilli()); err != nil {` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:316` | `OnApplied` | `_, err := AckOutboxRow(context.Background(), events.state, deliveryID)` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:324` | `OnOutcome` | `return RecordControlOutcome(context.Background(), types.ControlOutcomeReport{ControlOutcomeBody: outcome, Key: events.key}, events.state.Store.Get(), events.state.Presence, events.state.Control, events.state.Clock)` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/session-agents.go:438` | `StartSessionAgent` | `background context.Context` | struct field | untraced |
| `orch-go/internal/daemon/server/session-agents.go:481` | `closeSession` | `case <-time.After(time.Duration(e.settings().Timeouts.SessionCloseMS) * time.Millisecond):` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/state.go:37` | `package scope` | `Work     context.Context` | struct field | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/status-report.go:699` | `runLivenessLoop` | `timer := time.NewTimer(time.Duration(intervalMs()) * time.Millisecond)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/status-report.go:731` | `livenessPass` | `startedAt := time.Now().UnixMilli()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/status-report.go:768` | `livenessPass` | `logger.Trace("tick.liveness", orchlog.Int("exited", int64(exited)), orchlog.Int("ended", int64(len(ended))), orchlog.Int("reaped", int64(len(reaped))), orchlog.Int("elapsedMs", time.Now().UnixMilli()-startedAt))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/waiters.go:92` | `SettledWithin` | `deadline := time.Now().Add(wait)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/wake.go:11` | `waitForSignal` | `timer := time.NewTimer(timeout)` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/work-loop.go:617` | `RunWorkLoop` | `passStartedAt := time.Now()` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |
| `orch-go/internal/daemon/server/work-loop.go:637` | `RunWorkLoop` | `options.Logger.Trace("tick.work", orchlog.Int("idle", int64(pass.idle)), orchlog.Int("claimed", int64(pass.assigned)), orchlog.Int("open", int64(len(pass.tasks))), orchlog.Int("elapsedMs", time.Since(passStartedAt).Milliseconds()))` | ctx/field only if function signature or receiver provides it; otherwise nothing | untraced |

## `daemon/server/doctor`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/doctor/notify.go:32` | `checkNotifications` | `available, err := backend.IsAvailable(context.Background())` | field/closure or nothing | untraced |

## `daemon/server/handlers`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/handlers/host.go:154` | `hostLinkName` | `view, err := hostLink.View(context.Background())` | field/closure or nothing | untraced |

## `daemon/server/handlers`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/handlers/write.go:327` | `Outbox` | `return deliverOutboxWrite(context.Background(), state, target, payload, types.DeliveryId(id))` | field/closure or nothing | untraced |

## `daemon/server/orchd`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/orchd/orchd.go:284` | `StartDaemon` | `workCtx        context.Context` | struct field | untraced |
| `orch-go/internal/daemon/server/orchd/orchd.go:317` | `openDaemonRuntime` | `workCtx, stopWork := context.WithCancel(context.Background())` | ctx in scope | untraced |

## `daemon/server/servertest`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/servertest/servertest.go:35` | `IdleState` | `ctx := context.Background()` | field/closure or nothing | untraced |

## `daemon/server/spawn`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/spawn/placement.go:518` | `SpawnBackend` | `backendValue, err := backends.ResolveBackend(context.Background(), registry.ResolveBackendOptions{Configured: orchd.Some(settings.Backend)})` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/spawn/placement.go:522` | `SpawnBackend` | `backend, err := registry.AgentBackend(context.Background(), backendValue)` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/spawn/placement.go:548` | `SpawnBackend` | `return registry.AgentBackend(context.Background(), headless)` | field/closure or nothing | untraced |

## `daemon/server/spawn`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/daemon/server/spawn/plan.go:38` | `SelectBackend` | `backend, err := backends.ResolveBackend(context.Background(), registry.ResolveBackendOptions{Explicit: explicit, Configured: configured})` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/spawn/plan.go:42` | `SelectBackend` | `return registry.AgentBackend(context.Background(), backend)` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/spawn/plan.go:110` | `PlexerRequest` | `backend, err = registry.AgentBackend(context.Background(), held)` | field/closure or nothing | untraced |
| `orch-go/internal/daemon/server/spawn/plan.go:233` | `selectAgentForm` | `heldBackend, err := registry.AgentBackend(context.Background(), held)` | field/closure or nothing | untraced |

## `backends/herdr`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/backends/herdr/cli.go:55` | `Error` | `ctx      context.Context` | struct field | untraced |

## `backends/herdr`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/backends/herdr/hud.go:93` | `NewHerdrHud` | `return createHerdrHud(createHerdrCli(context.Background(), run.Exec, now, observe), environment, now, request, random, logger)` | ctx in scope | untraced |

## `backends/orca`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/backends/orca/cli.go:61` | `Error` | `ctx      context.Context` | struct field | untraced |

## `backends/orca`

| file:line | enclosing function | fact read | receives toward root | nearest caller holding `types.Services` or `cmd` main |
|---|---|---|---|---|
| `orch-go/internal/backends/orca/index.go:70` | `orcaBackendOf` | `return &orcaBackend{getenv: getenv, cli: newOrcaCli(context.Background(), executor, now)}` | field/closure or nothing | untraced |

## Package counts

- `acp`: 1 sites
- `adapters`: 12 sites
- `agent`: 24 sites
- `backends`: 1 sites
- `backends/herdr`: 2 sites
- `backends/orca`: 2 sites
- `commands`: 2 sites
- `control`: 1 sites
- `daemon/client`: 6 sites
- `daemon/server`: 23 sites
- `daemon/server/doctor`: 1 sites
- `daemon/server/handlers`: 2 sites
- `daemon/server/orchd`: 2 sites
- `daemon/server/servertest`: 1 sites
- `daemon/server/spawn`: 7 sites
- `extensions/claude`: 2 sites
- `grants`: 1 sites
- `hosts/link`: 6 sites
- `presence`: 2 sites
- `retry`: 1 sites
- `settings`: 7 sites
- `setup`: 6 sites
- `shared`: 1 sites
- `store`: 8 sites
- `store/storetest`: 1 sites
- `util`: 3 sites
- `worktrees`: 1 sites

Total: 126 sites.
