| file:line | name | parameters → return type | verdict |
|---|---|---|---|
| `packages/orch/src/grants/registry.ts:16` | `guardOf` | `(orchDir: OrchDir, settings: GrantSettings, now: () => number = Date.now) → Guard` | not pure — store rows grants |
| `packages/orch/src/grants/registry.ts:44` | `guardFor` | `(orchDir: OrchDir, settings: GrantSettings, agent: string, now: () => number = Date.now) → Guard` | not pure — store rows grants |
| `packages/orch/src/grants/store.ts:11` | `storeGrants` | `(orchDir: OrchDir, now: () => number) → Pick<GrantLayerGuard, "request" \| "gate" \| "spend">` | not pure — store rows transactions |
| `packages/orch/src/hosts/link.ts` | — | — | no exported functions (exports classes/types) |
| `packages/orch/src/notify/monitor.ts:13` | `inWatcherScope` | `(event: NotifyEvent, scope: ResolvedCallerScope, callerSpace: string \| null) → boolean` | pure |
| `packages/orch/src/notify/monitor.ts:33` | `onMonitor` | `(on: readonly AgentState[]) → (event: NotifyEvent) => boolean` | pure |
| `packages/orch/src/notify/monitor.ts:44` | `renderEventLine` | `(event: NotifyEvent, coordinate: string \| null, summaryChars: number) → string` | pure |
| `packages/orch/src/notify/router.ts:103` | `createNotifierRegistry` | `(orchDir: OrchDir, settings: GlobalSettings, notifiers: readonly Notifier[] = createBuiltinNotifiers(), options: { warn?: (message: string) => void; logger?: Logger } = {}) → NotifierRegistry` | not pure — notifier service callbacks |
| `packages/orch/src/notify/router.ts:107` | `deliver` | `(orchDir: OrchDir, settings: GlobalSettings, entry: NotifyEntry, event: NotifyEvent, logger?: Logger) → Promise<boolean>` | not pure — notifier settings delivery |
| `packages/orch/src/notify/router.ts:111` | `notify` | `(orchDir: OrchDir, settings: GlobalSettings, entries: readonly NotifyEntry[], event: NotifyEvent, logger?: Logger) → void` | not pure — notifier queue microtask |
| `packages/orch/src/protocol/lane.ts` | — | — | no exported functions (exports schema/type) |
| `packages/orch/src/pty/node-pty.ts:10` | `nodePtyProvider` | `() → PtyProvider` | not pure — native process spawn |
| `packages/orch/src/services.ts:33` | `createServices` | `(options: ServicesOptions = {}) → Services` | not pure — environment settings logger |
| `packages/orch/src/services.ts:44` | `daemonServicesOf` | `(client: Services, models: ModelCatalogue) → DaemonServices` | not pure — settings handler catalogue |
| `packages/orch/src/shared/host-authorize.ts:15` | `authorizedIn` | `(output: string) → boolean` | pure |
| `packages/orch/src/shared/host-authorize.ts:20` | `reportedOrch` | `(output: string) → string \| null` | pure |
| `packages/orch/src/shared/lookup.ts:6` | `viewForKey` | `(views: ReadonlyMap<string, AgentView>, key: string) → AgentView \| undefined` | pure |
| `packages/orch/src/shared/lookup.ts:13` | `addressOf` | `(view: AgentView, presenceById: ReadonlyMap<string, PresenceEntry>) → string` | pure |
| `packages/orch/src/shared/lookup.ts:17` | `indexPresenceById` | `(presence: Iterable<PresenceEntry>) → Map<string, PresenceEntry>` | pure |

| module | paired Go file(s) | parity script |
|---|---|---|
| `src/grants/registry.ts` | `internal/grants/registry/registry.go` | no |
| `src/grants/store.ts` | `internal/grants/store.go` | no |
| `src/hosts/link.ts` | `internal/hosts/link/link.go` | no |
| `src/notify/monitor.ts` | `internal/notify/monitor.go` | no |
| `src/notify/router.ts` | `internal/notify/sinks/router.go` | no |
| `src/protocol/lane.ts` | `internal/protocol/lane.go`, `internal/types/protocol-lane.go` | no |
| `src/pty/node-pty.ts` | `internal/pty/node-pty.go`, `internal/pty/environment.go`, `internal/pty/node-pty_windows.go`, `internal/pty/pty_darwin.go`, `internal/pty/pty_linux.go`, `internal/pty/pty_unix.go` | no |
| `src/services.ts` | `internal/services/services.go` | no |
| `src/shared/host-authorize.ts` | `internal/shared/host-authorize.go` | no |
| `src/shared/lookup.ts` | `internal/shared/lookup.go` | no |
