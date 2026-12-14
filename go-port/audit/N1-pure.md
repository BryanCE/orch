| TypeScript function `file:line` | Function | Parameters and return type as written | Verdict |
|---|---|---|---|
| `src/commands/agent-read.ts:13` | `readAgentThroughOrchd` | `(services: DaemonClient, key: string, read: Extract<AgentRead, { kind: K }>): Promise<{ readonly host: string \| null; readonly reading: Extract<AgentReading, { kind: K }> }>` | not pure — socket RPC |
| `src/commands/agent-read.ts:21` | `hostLine` | `(host: string \| null): string` | pure |
| `src/commands/clean.ts:71` | `cmdClean` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/control.ts:68` | `pipedText` | `(sourceName: string, instruction: string, result: string): string` | pure |
| `src/commands/control.ts:80` | `cmdPipe` | `(services: Services, args: string[])` | not pure — service RPC output |
| `src/commands/control.ts:156` | `cmdMessage` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/control.ts:183` | `cmdModel` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/control.ts:219` | `dispatchToAgent` | `(services: Pick<Services, "orchDir" \| "settings" \| "logger">, logger: Services["logger"], key: string, text: string, options: DispatchToAgentOptions = {}): Promise<{ accepted: true; id: string; ack: DeliveryAck }>` | not pure — service RPC output |
| `src/commands/control.ts:299` | `cmdDispatch` | `(services: Services, args: string[])` | not pure — service RPC output |
| `src/commands/control.ts:323` | `dispatchFlags` | `({ flags, positional }: Invocation): DispatchFlags` | pure |
| `src/commands/control.ts:340` | `promptBody` | `(flags: Pick<DispatchFlags, "promptFile" \| "positional">): string` | not pure — reads file or stdin |
| `src/commands/council.ts:128` | `renderScores` | `(scores: CouncilScores): string` | pure |
| `src/commands/council.ts:164` | `cmdCouncil` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/daemon.ts:42` | `fetchDaemonStatus` | `(orchDir: OrchDir, timeoutMs = 5000): Promise<DaemonStatus>` | not pure — socket RPC |
| `src/commands/daemon.ts:46` | `waitForDaemon` | `(orchDir: OrchDir, previousStartedAt?: string): Promise<DaemonStatus>` | not pure — socket clock |
| `src/commands/daemon.ts:67` | `governanceFlags` | `(flags: ParsedFlags): WriteGovernance` | pure |
| `src/commands/daemon.ts:75` | `callDaemon` | `<M extends GovernedMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, gov: WriteGovernance = {}, timeoutMs?: number): Promise<ResultOf<M>>` | not pure — service socket settings |
| `src/commands/daemon.ts:93` | `writeRpc` | `<M extends GovernedMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, gov: WriteGovernance = {}, timeoutMs?: number): Promise<ResultOf<M>>` | not pure — service socket output |
| `src/commands/daemon.ts:103` | `askDaemon` | `<M extends RpcMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, timeoutMs?: number): Promise<ResultOf<M>>` | not pure — service socket settings |
| `src/commands/daemon.ts:115` | `readRpc` | `<M extends RpcMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, timeoutMs?: number): Promise<ResultOf<M>>` | not pure — service socket output |
| `src/commands/daemon.ts:170` | `confirmEndsHeld` | `(verb: "stop" \| "reload" \| "update", held: number \| null, confirmed: boolean): void` | not pure — process exit state |
| `src/commands/daemon.ts:230` | `cmdDaemon` | `(services: Services, args: string[]): Promise<void>` | not pure — process and socket |
| `src/commands/daemon.ts:244` | `cmdWork` | `(services: Services, args: string[])` | not pure — service RPC output |
| `src/commands/doctor.ts:20` | `askDoctor` | `(services: DaemonClient, params: ParamsOf<"doctor">): Promise<ResultOf<"doctor">>` | not pure — service socket |
| `src/commands/doctor.ts:49` | `cmdDoctor` | `(services: DaemonClient, args: string[])` | not pure — service terminal RPC |
| `src/commands/events.ts:57` | `eventAcceptor` | `(options: EventsOptions, items: ReadonlySet<string>, scope: ResolvedCallerScope, callerSpace: string \| null): EventsContext["accepts"]` | pure |
| `src/commands/events.ts:78` | `passesStates` | `(options: Pick<EventsOptions, "only" \| "hide">): (event: NotifyEvent) => boolean` | pure |
| `src/commands/events.ts:87` | `cmdEvents` | `(services: Services, args: string[])` | not pure — service stream RPC |
| `src/commands/events.ts:92` | `cmdMonitor` | `(services: Services, args: string[])` | not pure — service stream RPC |
| `src/commands/events.ts:121` | `cmdNotify` | `(services: Services, args: string[])` | not pure — service RPC output |
| `src/commands/events.ts:153` | `startEventsLiveStream` | `(options: EventsOptions, scope: ResolvedCallerScope, ports: EventsLiveStreamPorts): EventsTransport` | not pure — invokes stream callbacks |
| `src/commands/events.ts:181` | `eventsScopeNotice` | `(options: EventsOptions, scope: ResolvedCallerScope, toTerminal: boolean = process.stdout.isTTY === true): string \| null` | not pure — process terminal state |
| `src/commands/events.ts:217` | `parseEventsOptions` | `(args: string[], verb: StreamVerb = "events"): EventsOptions` | pure |
| `src/commands/events.ts:260` | `renderEvent` | `(event: NotifyEvent, json: boolean, streamSeq: number, summaryChars: number, space = event.space ?? null): string` | pure |
| `src/commands/events.ts:307` | `startEventsTransport` | `(context: EventsContext, services: Pick<Services, "orchDir" \| "logger" \| "settings">, verb: StreamVerb): EventsTransport` | not pure — service socket stream |
| `src/commands/fleet.ts:8` | `readFleet` | `(services: DaemonClient, skipBackends = false): Promise<FleetSnapshot>` | not pure — service socket |
| `src/commands/grant.ts:111` | `cmdGrant` | `(services: Services, args: string[]): Promise<void>` | not pure — service terminal RPC |
| `src/commands/host.ts:39` | `hostCallTimeoutMs` | `(services: Pick<Services, "settings">): number` | not pure — settings service |
| `src/commands/host.ts:80` | `formatHostsTable` | `(hosts: readonly HostLinkView[], local: { version: string; commit: string \| null }, now: number): string` | pure |
| `src/commands/host.ts:250` | `cmdHost` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC terminal |
| `src/commands/index.ts:52` | `helpTopic` | `(word: string): string \| null` | not pure — reads help files |
| `src/commands/index.ts:105` | `needsFirstRunSetup` | `(settings: () => OrchSettings \| null, cmd: string \| undefined): boolean` | not pure — invokes settings callback |
| `src/commands/index.ts:201` | `runCommand` | `(argv: string[]): void` | not pure — process and service |
| `src/commands/lease.ts:19` | `cmdDetach` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lease.ts:37` | `cmdAdopt` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lease.ts:83` | `cmdReap` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC prompt |
| `src/commands/lifecycle/close.ts:101` | `closeAgentQuietly` | `(services: Services, target: string): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/close.ts:109` | `cmdClose` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/close.ts:123` | `cmdAbort` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/index.ts:17` | `cmdWait` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/index.ts:38` | `ownedAgentKeys` | `(services: DaemonClient): Promise<string[]>` | not pure — service socket |
| `src/commands/lifecycle/index.ts:47` | `lifecycleTargets` | `(services: Services, self: CallerSelf, { flags, positional }: Invocation): Promise<{ targets: string[]; all: boolean }>` | not pure — service socket |
| `src/commands/lifecycle/index.ts:59` | `lifecycleCall` | `(services: DaemonClient, verb: string, args: readonly string[]): Promise<{ invocation: Invocation; self: CallerSelf; targets: string[]; all: boolean; json: boolean; steal: boolean; selection: AgentFlags }>` | not pure — service socket |
| `src/commands/lifecycle/index.ts:69` | `requireLifecycleTargets` | `(services: DaemonClient, verb: string, args: readonly string[]): Promise<{ invocation: Invocation; self: CallerSelf; targets: string[]; json: boolean; steal: boolean; selection: AgentFlags }>` | not pure — service socket |
| `src/commands/lifecycle/reload.ts:68` | `cmdReload` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/reload.ts:81` | `cmdRestart` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/rename.ts:15` | `renamedLine` | `(oldName: string, newName: string, outcome: ChromeOutcome): string` | pure |
| `src/commands/lifecycle/rename.ts:27` | `renameAgent` | `(services: Pick<Services, "orchDir" \| "settings" \| "logger">, resolved: Pick<ResolvedLifecycle, "key" \| "view">, name: string, gov: WriteGovernance = {}): Promise<ChromeOutcome \| null>` | not pure — service RPC output |
| `src/commands/lifecycle/rename.ts:76` | `cmdRename` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lifecycle/reset.ts:17` | `clearSession` | `(services: Pick<Services, "orchDir" \| "settings" \| "logger">, target: string, steal: boolean): Promise<ClearedAgent>` | not pure — service RPC output |
| `src/commands/lifecycle/reset.ts:27` | `cmdNew` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/lock.ts:55` | `cmdLock` | `(services: Services, args: string[]): Promise<void>` | not pure — process and socket |
| `src/commands/logs.ts:19` | `parseLogOptions` | `(args: string[], now = Date.now()): LogOptions` | not pure — reads system clock |
| `src/commands/logs.ts:53` | `cmdLogs` | `(services: Services, args: string[]): Promise<void>` | not pure — service log output |
| `src/commands/machine.ts:11` | `timeoutMs` | `(services: Pick<DaemonClient, "settings">, key: keyof OrchSettings["timeouts"]): number` | not pure — settings service |
| `src/commands/machine.ts:20` | `setupProbes` | `(services: DaemonClient, host: string \| null): SetupProbes` | not pure — creates RPC callbacks |
| `src/commands/models.ts:72` | `buildSections` | `(targets: readonly AdapterId[], settings: OrchSettings, filters: ModelFilters, read: CatalogueReader): HarnessSection[]` | pure |
| `src/commands/models.ts:87` | `renderSections` | `(sections: readonly HarnessSection[]): string` | pure |
| `src/commands/models.ts:98` | `pickedSpec` | `(sections: readonly HarnessSection[], pick: string): string` | pure |
| `src/commands/models.ts:126` | `cmdModels` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/orchs.ts:16` | `readOrchs` | `(services: Services): Promise<PeerOrch[]>` | not pure — service socket |
| `src/commands/orchs.ts:42` | `cmdOrchs` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/orchs.ts:63` | `matchOrchs` | `(orchs: readonly PeerOrch[], target: string): PeerOrch[]` | not pure — reads process cwd |
| `src/commands/panes.ts:31` | `writeEmptyOrJson` | `<T>(items: readonly T[], json: boolean, emptyText: string, jsonValue: unknown = items): boolean` | not pure — writes process output |
| `src/commands/panes.ts:48` | `cmdPane` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:98` | `cmdKeys` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:110` | `cmdPeek` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:194` | `requiredWord` | `(invocation: Invocation, index: number): string` | pure |
| `src/commands/panes.ts:200` | `cmdTab` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:215` | `cmdFocus` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:233` | `cmdZoom` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/panes.ts:255` | `cmdMove` | `(services: Services, args: string[]): Promise<void>` | not pure — service RPC output |
| `src/commands/prompt-file.ts:14` | `contextReference` | `(source: string): ContextReference` | not pure — reads filesystem metadata |
| `src/commands/prompt-file.ts:31` | `readPromptFile` | `(source: string): string` | not pure — reads file or stdin |

Modules and parity scripts:
- `src/commands/agent-read.ts` — Go: `internal/commands/agent-read.go`; parity script: no.
- `src/commands/clean.ts` — Go: `internal/commands/clean.go`; parity script: no.
- `src/commands/control.ts` — Go: `internal/commands/control/control.go`; parity script: no.
- `src/commands/council.ts` — Go: `internal/commands/index/council.go`; parity script: no.
- `src/commands/daemon.ts` — Go: `internal/commands/daemon.go`; parity script: no.
- `src/commands/doctor.ts` — Go: `internal/commands/doctor.go`; parity script: no.
- `src/commands/events.ts` — Go: `internal/commands/verbs/events.go`; parity script: no.
- `src/commands/fleet.ts` — Go: `internal/commands/fleet.go`; parity script: no.
- `src/commands/grant.ts` — Go: `internal/commands/grant.go`; parity script: no.
- `src/commands/host.ts` — Go: `internal/commands/verbs/host.go`; parity script: no.
- `src/commands/index.ts` — Go: `internal/commands/index/index.go`; parity script: no.
- `src/commands/lease.ts` — Go: `internal/commands/lease.go`; parity script: no.
- `src/commands/lifecycle/close.ts` — Go: `internal/commands/lifecycle/close/close.go`; parity script: no.
- `src/commands/lifecycle/index.ts` — Go: `internal/commands/lifecycle/index.go`; parity script: no.
- `src/commands/lifecycle/reload.ts` — Go: `internal/commands/lifecycle/reload.go`; parity script: no.
- `src/commands/lifecycle/rename.ts` — Go: `internal/commands/lifecycle/rename.go`; parity script: no.
- `src/commands/lifecycle/reset.ts` — Go: `internal/commands/lifecycle/reset.go`; parity script: no.
- `src/commands/lock.ts` — Go: `internal/commands/lock.go`; parity script: no.
- `src/commands/logs.ts` — Go: `internal/commands/logs.go`; parity script: no.
- `src/commands/machine.ts` — Go: `internal/commands/machine.go`; parity script: no.
- `src/commands/models.ts` — Go: `internal/commands/verbs/models.go`; parity script: no.
- `src/commands/orchs.ts` — Go: `internal/commands/orchs.go`; parity script: no.
- `src/commands/panes.ts` — Go: `internal/commands/verbs/panes.go`; parity script: no.
- `src/commands/prompt-file.ts` — Go: `internal/commands/prompt-file.go`; parity script: no.

Not checked: command modules after the first 24 `src/commands/` entries in parity-baseline file order; their functions and parity scripts.
