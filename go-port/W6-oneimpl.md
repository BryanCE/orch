# W6 oneimpl: an interface needs two adapters

Module: packages/orch-go.

## O1 One adapter is no seam
For each line `<interface> <- <the one type>`:
- First search `*_test.go` files for a second type that implements the interface. If a test fake implements it, the seam is real: leave it, and note "real seam: <interface>, fake <file:line>" in your final report. Go on with the next line.
- Otherwise delete the interface. Every parameter, field and return of that interface type takes the one concrete type (or a pointer to it, as the methods need). Delete any `var _ Interface = ...` check.
- When the type is unexported and the interface was the only exported name, export the type under the interface's name and delete the interface.
- No `any`, no casts, no `//nolint`. Do not edit `.golangci.yml`, any `*-baseline.json`, or `tools/`.
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

Lines:
- `internal/acp.AcpEntryBuilder <- internal/acp.entryBuilder`
- `internal/acp.AcpSession <- internal/acp.acpSession`
- `internal/acp.AcpSessionHandlers <- internal/acp.linkHandlers`
- `internal/adapters.OpencodeServer <- internal/adapters.runningOpencodeServer`
- `internal/adapters.ServerBorrower <- internal/adapters.OpencodeServerOwner`
- `internal/adapters.ServerListener <- internal/adapters.sessionListener`
- `internal/agent.AgentReadHeld <- internal/daemon/server.PtyHold`
- `internal/agent.HarnessAPI <- internal/agent.compactionHarness`
- `internal/agent.HarnessContext <- internal/agent.compactionContext`
- `internal/agent.Settings <- internal/agent.compactionSettings`
- `internal/agent.peerToolsPresence <- internal/agent.AgentPresence`
- `internal/backends/herdr.HerdrCli <- internal/backends/herdr.cli`
- `internal/backends/orca.OrcaCli <- internal/backends/orca.cli`
- `internal/backends/orca.OrcaHud <- internal/backends/orca.orcaHud`
- `internal/commands/status.RefreshController <- internal/commands/status.refreshController`
- `internal/commands/verbs.EventsTransport <- internal/commands/verbs.eventsTransport`
- `internal/control.LinkModelEvents <- internal/daemon/server.sessionLinkEvents`
- `internal/daemon/client.JsonLineLink <- internal/daemon/client.jsonLineLink`
- `internal/daemon/server.ExchangeSocket <- internal/daemon/server.socketWriter`
- `internal/daemon/server.HeldPtys <- internal/daemon/server.PtyHold`
- `internal/daemon/server.ScreenOutput <- internal/daemon/server.socketWriter`
- `internal/daemon/server/doctor.BindingProbe <- internal/daemon/server/doctor.pipesBindingProbe`
- `internal/daemon/server/doctor.ServerProbe <- internal/daemon/server/doctor.driverProbe`
- `internal/hosts/link.LinkProcess <- internal/hosts/link.sshProcess`
- `internal/protocol/wire.Schemas <- internal/schema.Document`
- `internal/settings.HeldSettingsStorage <- internal/settings.memoryStorage`
- `internal/setup.Prompter <- internal/setup.terminalPrompter`
- `internal/store.rowScanner <- internal/store.failedRow`
- `internal/tui.Terminal <- internal/tui.consoleTerminal`
- `internal/types.AgentPresence <- internal/agent.AgentPresence`
- `internal/types.AgentRecords <- internal/presence.storeRecords`

Do only this. Note a real seam in your final report and go on; it is not a stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## O2 One adapter is no seam
For each line `<interface> <- <the one type>`:
- First search `*_test.go` files for a second type that implements the interface. If a test fake implements it, the seam is real: leave it, and note "real seam: <interface>, fake <file:line>" in your final report. Go on with the next line.
- Otherwise delete the interface. Every parameter, field and return of that interface type takes the one concrete type (or a pointer to it, as the methods need). Delete any `var _ Interface = ...` check.
- When the type is unexported and the interface was the only exported name, export the type under the interface's name and delete the interface.
- No `any`, no casts, no `//nolint`. Do not edit `.golangci.yml`, any `*-baseline.json`, or `tools/`.
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

Lines:
- `internal/types.CompactionRole <- internal/shared.compactionRole`
- `internal/types.DaemonLink <- internal/agent.DaemonLink`
- `internal/types.EventSubscription <- internal/daemon/client.subscription`
- `internal/types.GlobalSettingsManager <- internal/settings.globalSettingsView`
- `internal/types.HarnessBridge <- internal/agent.harnessBridge`
- `internal/types.HarnessVersionRole <- internal/adapters.ClaudeAdapter`
- `internal/types.HeldPtysByPid <- internal/daemon/server.PtyHold`
- `internal/types.HeldScreen <- internal/pty.heldScreen`
- `internal/types.LogPruningRole <- internal/backends/headless.headlessLogPruning`
- `internal/types.ModelCatalogue <- internal/adapters.modelCatalogue`
- `internal/types.OsExecutor <- internal/daemon/client.localExecutor`
- `internal/types.PipesProvider <- internal/daemon/server/orchd.nodePipesProvider`
- `internal/types.PreparedTerminal <- internal/daemon/server.preparedTerminal`
- `internal/types.PtyHolder <- internal/daemon/server.PtyHold`
- `internal/types.PtyProcess <- internal/pty.process`
- `internal/types.PtyProvider <- internal/pty.unixProvider`
- `internal/types.PtyScreen <- internal/daemon/server.heldWriter`
- `internal/types.PtyScreens <- internal/daemon/server.PtyHold`
- `internal/types.RpcServer <- internal/daemon/server.rpcServer`
- `internal/types.ScreenConnection <- internal/daemon/server.screens`
- `internal/types.SessionLinkEvents <- internal/daemon/server.sessionLinkEvents`
- `internal/types.SettingsFileRole <- internal/adapters.ClaudeAdapter`
- `internal/types.SettingsHandler <- internal/settings.settingsHandler`
- `internal/types.SettingsManager <- internal/settings.settingsManager`
- `internal/types.SettingsWatch <- internal/settings.settingsWatch`
- `internal/types.TerminalAttachRole <- internal/adapters.opencodeTerminal`
- `internal/types.TerminalControl <- internal/daemon/server.terminalControl`
- `internal/types.TerminalSession <- internal/adapters.opencodeTerminalSession`
- `internal/types.WakeSignal <- internal/daemon/server/orchd.wakeSignal`
- `internal/types.WorkspaceTrustRole <- internal/adapters.PiAdapter`

Do only this. Note a real seam in your final report and go on; it is not a stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

