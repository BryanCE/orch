| file:line | function | parameters and return type | verdict |
|---|---|---|---|
| `packages/orch/src/daemon/server/host-events.ts:41` | `applyHostEvent` | `(state: DaemonState, host: LinkedHost, event: NotifyEvent): void` | not pure — store and daemon state |
| `packages/orch/src/daemon/server/host-events.ts:61` | `relayedEvent` | `(directory: OrchDir, event: NotifyEvent): NotifyEvent` | not pure — agent view store |
| `packages/orch/src/daemon/server/host-events.ts:120` | `reconcileHostAgents` | `(state: DaemonState, host: LinkedHost, rows: readonly StatusRow[], askedAt: number): void` | not pure — store and daemon state |
| `packages/orch/src/daemon/server/loop-watchdog.ts:10` | `startLoopWatchdog` | `(logger: Logger, stallMs: number, intervalMs: number): LoopWatchdog` | not pure — clock timer logger |
| `packages/orch/src/daemon/server/mail.ts:17` | `leadOf` | `(directory: OrchDir, id: string): string \| null` | not pure — lease and agent store |
| `packages/orch/src/daemon/server/mail.ts:28` | `peerEdge` | `(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, from: string, target: string): Exclude<MessageEdge, "down"> \| null` | not pure — agent store policy |
| `packages/orch/src/daemon/server/mail.ts:49` | `messageLanding` | `(directory: OrchDir, mail: OrchSettings["mail"], from: string, target: HereAgent, watched: boolean): Exclude<MailDelivery, "prompt-unless-focused">` | not pure — backend inventory lookup |
| `packages/orch/src/daemon/server/mail.ts:65` | `readMail` | `(directory: OrchDir, credential: CallerCredential, code: string): { id: string; text: string }` | not pure — identity and outbox store |
| `packages/orch/src/daemon/server/mail.ts:79` | `queueMessage` | `(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, target: string, row: Omit<MessageRow, "action">, logger?: Logger): { id: string }` | not pure — outbox store random |
| `packages/orch/src/daemon/server/notifier-probe.ts:12` | `probeNotifiers` | `(settings: GlobalSettings \| null): Promise<NotifierChoice[]>` | not pure — notifier availability processes |
| `packages/orch/src/entities/census.ts:17` | `enabledBackends` | `(settings: OrchSettings): Backend[]` | not pure — backend registry lookup |
| `packages/orch/src/entities/census.ts:40` | `heldCensus` | `(settings: OrchSettings, views: ReadonlyMap<string, AgentView>): Census` | not pure — backend inventory cache |
| `packages/orch/src/entities/close-targets.ts:93` | `closeTargetOfAgent` | `(orchDir: OrchDir, agent: HereAgent, warn: CloseWarn): CloseTargetWire \| null` | not pure — store and backend inventory |
| `packages/orch/src/entities/close-targets.ts:122` | `closeTargetsFor` | `(orchDir: OrchDir, settings: OrchSettings, credential: CallerCredential, positional: readonly string[], all: boolean, warn: CloseWarn): { targets: CloseTargetWire[]; refusal: string \| null }` | not pure — store policy backend |
| `packages/orch/src/entities/inventory.ts:199` | `buildEntities` | `(root: OrchDir, settings: OrchSettings, options: { skipBackends?: boolean } = {}): Entity[]` | not pure — store and backend inventory |
| `packages/orch/src/entities/inventory.ts:216` | `sortEntities` | `(entities: Entity[]): Entity[]` | pure |
| `packages/orch/src/grants/garm/index.ts:75` | `garmOf` | `(orchDir: OrchDir, settings: GrantSettings): Garm` | not pure — starts garm process |
| `packages/orch/src/grants/garm/index.ts:110` | `heldSigner` | `(garm: Garm, chosenGarm: boolean): GrantSigner \| null` | not pure — garm service filesystem |
| `packages/orch/src/grants/garm/index.ts:117` | `garmLayer` | `(garm: Garm, signer: GrantSigner): GrantLayerGuard` | not pure — garm service object |
| `packages/orch/src/grants/garm/terminal.ts:22` | `runGuard` | `(orchDir: OrchDir, verb: "enroll" \| "sign" \| "forget", signer: GuardSigner, input = ""): string` | not pure — starts garm process |
| `packages/orch/src/grants/orch/index.ts:24` | `orchGrants` | `(orchDir: OrchDir, settings: GrantSettings, chosen: boolean, now: () => number): GrantLayerGuard` | not pure — store and clock callback |

`packages/orch/src/daemon/server/host-events.ts` — Go: `packages/orch-go/internal/daemon/server/host-events.go`; parity script: no.
`packages/orch/src/daemon/server/loop-watchdog.ts` — Go: `packages/orch-go/internal/daemon/server/loop-watchdog.go`; parity script: yes (`packages/orch/scripts/parity/daemon/server/loop-watchdog.ts`).
`packages/orch/src/daemon/server/mail.ts` — Go: `packages/orch-go/internal/daemon/server/mail.go`; parity script: no.
`packages/orch/src/daemon/server/notifier-probe.ts` — Go: `packages/orch-go/internal/daemon/server/notifier-probe.go`; parity script: no.
`packages/orch/src/entities/census.ts` — Go: `packages/orch-go/internal/entities/census.go`; parity script: no.
`packages/orch/src/entities/close-targets.ts` — Go: `packages/orch-go/internal/entities/close-targets.go`; parity script: no.
`packages/orch/src/entities/inventory.ts` — Go: `packages/orch-go/internal/entities/inventory.go`; parity script: no.
`packages/orch/src/grants/garm/index.ts` — Go: `packages/orch-go/internal/grants/garm/index.go`; parity script: no.
`packages/orch/src/grants/garm/terminal.ts` — Go: `packages/orch-go/internal/grants/garm/terminal/terminal.go`; parity script: no.
`packages/orch/src/grants/orch/index.ts` — Go: `packages/orch-go/internal/grants/orch/index.go`; parity script: no.

Not checked: none.
