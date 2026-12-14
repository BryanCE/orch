| TypeScript function | Signature | Verdict |
|---|---|---|
| `packages/orch/src/control/dispatch.ts:42` | `resolveTargetAdapter(orchDir: OrchDir, agent: AgentId): AgentAdapter | undefined` | not pure — store, adapter registry |
| `packages/orch/src/control/dispatch.ts:49` | `resolveTargetRoute(orchDir: OrchDir, agent: HereAgent): { backend: Backend; handle: BackendHandle } | undefined` | not pure — store, backend registry |
| `packages/orch/src/control/dispatch.ts:146` | `retypeOnReady(orchDir: OrchDir, agent: HereAgent): void` | not pure — prompt cache, backend input |
| `packages/orch/src/control/dispatch.ts:265` | `deliverControl(orchDir: OrchDir, settings: OrchSettings, catalogue: ModelCatalogue, agent: HereAgent, action: ControlAction): Promise<ControlBoundaryOutcome>` | not pure — store, process, clock |
| `packages/orch/src/daemon/server/handlers/status.ts:59` | `statusAnywhere(state: DaemonState, params: ParamsOf<"status">): Promise<ResultOf<"status">>` | not pure — store, peer socket |
| `packages/orch/src/daemon/server/handlers/status.ts:77` | `peerStatus(state: DaemonState, context: RpcRequestContext): PeerFleetStatus` | not pure — store, event log |
| `packages/orch/src/daemon/server/handlers/streams.ts:10` | `endStreams(state: DaemonState): ResultOf<"end-streams">` | not pure — process signal delivery |
| `packages/orch/src/daemon/server/handlers/table.ts:88` | `rpcHandlers(state: DaemonState): RpcHandlers` | not pure — store, settings, services |
| `packages/orch/src/daemon/server/handlers/tool-gate.ts:59` | `gateToolCall(directory: OrchDir, settings: OrchSettings, request: GateRequest): Ruling` | not pure — store, grant, adapter |
| `packages/orch/src/daemon/server/handlers/wait.ts:18` | `waitHere(state: DaemonState, key: string, status: AgentState, timeoutMs: number): Promise<ResultOf<"agent-wait">>` | not pure — store, clock, retry |
| `packages/orch/src/daemon/server/handlers/wait.ts:25` | `waitAnywhere(state: DaemonState, params: ParamsOf<"agent-wait">): Promise<ResultOf<"agent-wait">>` | not pure — store, host link |
| `packages/orch/src/daemon/server/handlers/write.ts:113` | `deliverWrite(state: DaemonState, agent: HereAgent, payload: unknown, id: string): Promise<OutboxDelivery>` | not pure — store, agent control |
| `packages/orch/src/daemon/server/handlers/write.ts:178` | `outboxDeps(state: DaemonState): OutboxDeps` | not pure — settings, logger, clock |
| `packages/orch/src/daemon/server/handlers/write.ts:204` | `governWrite(state: DaemonState, target: string, params: Governance, context: LogContext = {}): void` | not pure — store, lease, logger |
| `packages/orch/src/daemon/server/handlers/write.ts:281` | `deliverTaskPrompt(state: DaemonState, key: string, text: string, id: string): Promise<DeliveryAck>` | not pure — store, agent control |
| `packages/orch/src/daemon/server/handlers/write.ts:287` | `confirmTextWrite(state: DaemonState, agent: HereAgent, payload: TextPayload, gate: WriteGate): Promise<Accepted>` | not pure — store, agent control |
| `packages/orch/src/daemon/server/handlers/write.ts:310` | `dispatch(state: DaemonState, params: ParamsOf<"dispatch">): Promise<Accepted>` | not pure — store, host link |
| `packages/orch/src/daemon/server/handlers/write.ts:365` | `message(state: DaemonState, params: ParamsOf<"message">): Promise<MessageSent>` | not pure — store, host link |
| `packages/orch/src/daemon/server/handlers/write.ts:385` | `messageHere(state: DaemonState, agent: HereAgent, row: Omit<MessageRow, "action">, down: boolean, questionId: string | null): Promise<MessageSent>` | not pure — store, agent control |
| `packages/orch/src/daemon/server/held-ending.ts:16` | `endHeldAgents(state: DaemonState, why: string): void` | not pure — store, clock, event |
| `packages/orch/src/daemon/server/held-ending.ts:33` | `restartOrchd(state: DaemonState): void` | not pure — timer, process restart |
| `packages/orch/src/daemon/server/home.ts:18` | `homeLabel(name: string): string` | pure |
| `packages/orch/src/daemon/server/home.ts:30` | `openHome(request: OpenHomeRequest): CreatedHome` | not pure — plexer, grant, store |
| `packages/orch/src/daemon/server/home.ts:40` | `listedHomeHandle(services: DaemonContext, subject: HomeSubject, plexerId: string, role: SpaceHomeRole | null): string | null` | not pure — store, plexer listing |

| Module | Paired Go file(s) | Parity script at matching path |
|---|---|---|
| `src/control/dispatch.ts` | `internal/control/dispatch/dispatch.go` | no |
| `src/daemon/server/handlers/status.ts` | `internal/daemon/server/handlers/status.go` | no |
| `src/daemon/server/handlers/streams.ts` | `internal/daemon/server/handlers/streams.go` | no |
| `src/daemon/server/handlers/table.ts` | `internal/daemon/server/handlers/table/table.go` | no |
| `src/daemon/server/handlers/tool-gate.ts` | `internal/daemon/server/handlers/tool-gate.go` | no |
| `src/daemon/server/handlers/wait.ts` | `internal/daemon/server/handlers/wait.go` | no |
| `src/daemon/server/handlers/write.ts` | `internal/daemon/server/handlers/write.go` | no |
| `src/daemon/server/held-ending.ts` | `internal/daemon/server/held-ending.go` | no |
| `src/daemon/server/held.ts` | `internal/daemon/server/held.go` | no |
| `src/daemon/server/home.ts` | `internal/daemon/server/home.go` | no |

Not checked: none.
