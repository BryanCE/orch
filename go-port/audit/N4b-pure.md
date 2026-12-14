| TypeScript function `file:line` | Name | Parameters → return type | Verdict |
|---|---|---|---|
| `packages/orch/src/daemon/server/handlers/status.ts:59` | `statusAnywhere` | `(state: DaemonState, params: ParamsOf<"status">) → Promise<ResultOf<"status">>` | not pure — store, hosts, logger |
| `packages/orch/src/daemon/server/handlers/status.ts:77` | `peerStatus` | `(state: DaemonState, context: RpcRequestContext) → PeerFleetStatus` | not pure — store, peer, events |
| `packages/orch/src/daemon/server/handlers/streams.ts:10` | `endStreams` | `(state: DaemonState) → ResultOf<"end-streams">` | not pure — process signals, logger |
| `packages/orch/src/daemon/server/handlers/table.ts:88` | `rpcHandlers` | `(state: DaemonState) → RpcHandlers` | not pure — store, process, services |
| `packages/orch/src/daemon/server/handlers/tool-gate.ts:59` | `gateToolCall` | `(directory: OrchDir, settings: OrchSettings, request: GateRequest) → Ruling` | not pure — store, grants, adapter |
| `packages/orch/src/daemon/server/handlers/wait.ts:18` | `waitHere` | `(state: DaemonState, key: string, status: AgentState, timeoutMs: number) → Promise<ResultOf<"agent-wait">>` | not pure — store, settings, clock |
| `packages/orch/src/daemon/server/handlers/wait.ts:25` | `waitAnywhere` | `(state: DaemonState, params: ParamsOf<"agent-wait">) → Promise<ResultOf<"agent-wait">>` | not pure — store, hosts, retry |
| `packages/orch/src/daemon/server/handlers/write.ts:113` | `deliverWrite` | `(state: DaemonState, agent: HereAgent, payload: unknown, id: string) → Promise<OutboxDelivery>` | not pure — store, control, logger |
| `packages/orch/src/daemon/server/handlers/write.ts:178` | `outboxDeps` | `(state: DaemonState) → OutboxDeps` | not pure — settings, logger, clock |
| `packages/orch/src/daemon/server/handlers/write.ts:204` | `governWrite` | `(state: DaemonState, target: string, params: Governance, context: LogContext = {}) → void` | not pure — store, policy, logger |
| `packages/orch/src/daemon/server/handlers/write.ts:281` | `deliverTaskPrompt` | `(state: DaemonState, key: string, text: string, id: string) → Promise<DeliveryAck>` | not pure — store, delivery, logger |
| `packages/orch/src/daemon/server/handlers/write.ts:287` | `confirmTextWrite` | `(state: DaemonState, agent: HereAgent, payload: TextPayload, gate: WriteGate) → Promise<Accepted>` | not pure — store, delivery, callback |
| `packages/orch/src/daemon/server/handlers/write.ts:310` | `dispatch` | `(state: DaemonState, params: ParamsOf<"dispatch">) → Promise<Accepted>` | not pure — store, delivery, services |
| `packages/orch/src/daemon/server/handlers/write.ts:365` | `message` | `(state: DaemonState, params: ParamsOf<"message">) → Promise<MessageSent>` | not pure — store, delivery, services |
| `packages/orch/src/daemon/server/handlers/write.ts:385` | `messageHere` | `(state: DaemonState, agent: HereAgent, row: Omit<MessageRow, "action">, down: boolean, questionId: string | null) → Promise<MessageSent>` | not pure — store, delivery, services |
| `packages/orch/src/daemon/server/held-ending.ts:16` | `endHeldAgents` | `(state: DaemonState, why: string) → void` | not pure — store, clock, events |
| `packages/orch/src/daemon/server/held-ending.ts:33` | `restartOrchd` | `(state: DaemonState) → void` | not pure — timer, process, store |
| `packages/orch/src/daemon/server/host-events.ts:41` | `applyHostEvent` | `(state: DaemonState, host: LinkedHost, event: NotifyEvent) → void` | not pure — store, clock, events |
| `packages/orch/src/daemon/server/host-events.ts:61` | `relayedEvent` | `(directory: OrchDir, event: NotifyEvent) → NotifyEvent` | not pure — store, agent view |
| `packages/orch/src/daemon/server/host-events.ts:120` | `reconcileHostAgents` | `(state: DaemonState, host: LinkedHost, rows: readonly StatusRow[], askedAt: number) → void` | not pure — store, clock, logger |
| `packages/orch/src/daemon/server/loop-watchdog.ts:10` | `startLoopWatchdog` | `(logger: Logger, stallMs: number, intervalMs: number) → LoopWatchdog` | not pure — clock, timer, logger |
| `packages/orch/src/daemon/server/mail.ts:17` | `leadOf` | `(directory: OrchDir, id: string) → string | null` | not pure — store, lease, agent |
| `packages/orch/src/daemon/server/mail.ts:28` | `peerEdge` | `(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, from: string, target: string) → Exclude<MessageEdge, "down"> | null` | not pure — store, policy, peer |
| `packages/orch/src/daemon/server/mail.ts:49` | `messageLanding` | `(directory: OrchDir, mail: OrchSettings["mail"], from: string, target: HereAgent, watched: boolean) → Exclude<MailDelivery, "prompt-unless-focused">` | not pure — store, plexer, agent |
| `packages/orch/src/daemon/server/mail.ts:65` | `readMail` | `(directory: OrchDir, credential: CallerCredential, code: string) → { id: string; text: string }` | not pure — store, identity, mail |
| `packages/orch/src/daemon/server/mail.ts:79` | `queueMessage` | `(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, target: string, row: Omit<MessageRow, "action">, logger?: Logger) → { id: string }` | not pure — store, clock, logger |
| `packages/orch/src/daemon/server/home.ts:18` | `homeLabel` | `(name: string) → string` | pure |
| `packages/orch/src/daemon/server/home.ts:30` | `openHome` | `(request: OpenHomeRequest) → CreatedHome` | not pure — plexer, store, grants |
| `packages/orch/src/daemon/server/home.ts:40` | `listedHomeHandle` | `(services: DaemonContext, subject: HomeSubject, plexerId: string, role: SpaceHomeRole | null) → string | null` | not pure — store, plexer, service |
| `packages/orch/src/daemon/server/notifier-probe.ts:12` | `probeNotifiers` | `(settings: GlobalSettings | null) → Promise<NotifierChoice[]>` | not pure — processes, notifier, settings |
| `packages/orch/src/daemon/server/orchd.ts:107` | `startDaemon` | `() → Promise<DaemonState>` | not pure — process, store, services |

Module pairings and matching parity scripts:
- `src/daemon/server/handlers/status.ts` → `internal/daemon/server/handlers/status.go`; script: absent.
- `src/daemon/server/handlers/streams.ts` → `internal/daemon/server/handlers/streams.go`; script: absent.
- `src/daemon/server/handlers/table.ts` → `internal/daemon/server/handlers/table/table.go`; script: absent.
- `src/daemon/server/handlers/tool-gate.ts` → `internal/daemon/server/handlers/tool-gate.go`; script: absent.
- `src/daemon/server/handlers/wait.ts` → `internal/daemon/server/handlers/wait.go`; script: absent.
- `src/daemon/server/handlers/write.ts` → `internal/daemon/server/handlers/write.go`; script: absent.
- `src/daemon/server/held-ending.ts` → `internal/daemon/server/held-ending.go`; script: absent.
- `src/daemon/server/held.ts` → `internal/daemon/server/held.go`; script: absent. No exported functions.
- `src/daemon/server/home.ts` → `internal/daemon/server/home.go`; script: absent.
- `src/daemon/server/host-events.ts` → `internal/daemon/server/host-events.go`; script: absent.
- `src/daemon/server/loop-watchdog.ts` → `internal/daemon/server/loop-watchdog.go`; script: exists.
- `src/daemon/server/mail.ts` → `internal/daemon/server/mail.go`; script: absent.
- `src/daemon/server/notifier-probe.ts` → `internal/daemon/server/notifier-probe.go`; script: absent.
- `src/daemon/server/orchd.ts` → `internal/daemon/server/orchd/orchd.go cmd/orchd/main.go`; script: absent.

Not checked: exported constants, types, interfaces, and classes as functions; unexported functions; module implementation beyond exported function purity.