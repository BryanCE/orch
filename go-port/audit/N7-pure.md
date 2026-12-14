| file:line | function | parameter types and return type as written | verdict |
|---|---|---|---|
| `packages/orch/src/acp/entries.ts:12` | `acpEntryBuilder` | `(): AcpEntryBuilder` | pure |
| `packages/orch/src/acp/entries.ts:83` | `outcomeOf` | `(stop: StopReason): TurnOutcome` | pure |
| `packages/orch/src/acp/link.ts:22` | `openAcpLink` | `(streams: AcpStreams, open: AcpOpen, info: AcpClientInfo, events: SessionLinkEvents): Promise<AcpLink>` | not pure — connects ACP session |
| `packages/orch/src/acp/session.ts:131` | `probeAcpAgent` | `(streams: AcpStreams, info: AcpClientInfo): Promise<AcpAgentProbe>` | not pure — connects ACP agent |
| `packages/orch/src/acp/session.ts:151` | `openAcpSession` | `(streams: AcpStreams, open: AcpOpen, handlers: AcpSessionHandlers, info: AcpClientInfo): Promise<AcpSession>` | not pure — connects ACP session |
| `packages/orch/src/agent/compaction.ts:18` | `registerCompaction` | `(harness: HarnessApi, identity: HarnessIdentity, settings: SettingsManager): void` | not pure — registers event handler |
| `packages/orch/src/agent/daemon-client.ts:29` | `createDaemonLink` | `(orchDir: OrchDir, settings: SettingsManager): DaemonLink` | not pure — requests daemon socket |
| `packages/orch/src/agent/drive-state.ts:47` | `storeLeaseFacts` | `(directory: OrchDir): LeaseFacts` | not pure — reads store process |
| `packages/orch/src/agent/drive-state.ts:56` | `fleetLeaseFacts` | `(directory: OrchDir, views: ReadonlyMap<string, AgentView>): LeaseFacts` | not pure — reads store process |
| `packages/orch/src/agent/drive-state.ts:76` | `deriveDriveState` | `(agentId: string, options: DriveStateInput): DriveState` | not pure — reads store process |
| `packages/orch/src/agent/drive-state.ts:91` | `fleetDriveStates` | `(directory: OrchDir, views: ReadonlyMap<string, AgentView>, currentOrchId: string | null | undefined): (agentId: string) => DriveState` | not pure — reads store process |
| `packages/orch/src/agent/harness-bridge.ts:26` | `hashExtensionFile` | `(file: string): string` | not pure — reads extension file |
| `packages/orch/src/agent/harness-bridge.ts:31` | `registerHarnessBridge` | `(harness: HarnessApi, identity: HarnessIdentity, extensionHash: string, options: { orchDir: OrchDir; settings: SettingsManager }): HarnessBridge` | not pure — registers harness handlers |
| `packages/orch/src/agent/read.ts:36` | `agentLogger` | `(logger: Logger, key: string): Logger` | not pure — uses logger service object |
| `packages/orch/src/agent/read.ts:135` | `readAgentResult` | `(orchDir: OrchDir, agent: HereAgent, logger: Logger): ResultLookup` | not pure — reads store session |
| `packages/orch/src/agent/read.ts:152` | `readAgentTail` | `(orchDir: OrchDir, agent: HereAgent, lines: number, logger: Logger): TailLookup` | not pure — reads store session |
| `packages/orch/src/agent/read.ts:190` | `readAgent` | `(reader: AgentReader, agent: HereAgent, read: AgentRead): AgentReading` | not pure — reads store session |
| `packages/orch/src/agent/tools.ts:121` | `registerAgentTools` | `(harness: HarnessApi, options: AgentToolsOptions, settings: SettingsManager): { onBlockedChange: (active: boolean, label: string | undefined) => void; }` | not pure — registers tools handlers |
| `packages/orch/src/control/close-attempt.ts:129` | `attemptClose` | `(target: CloseTarget): CloseAttempt` | not pure — signals process backend |
| `packages/orch/src/control/close-attempt.ts:147` | `closeTargetOf` | `(wire: CloseTargetWire): CloseTarget` | not pure — reads host backend |

| module | paired Go file | parity script exists |
|---|---|---|
| `src/acp/entries.ts` | `internal/acp/entries.go` | no |
| `src/acp/link.ts` | `internal/acp/link.go` | no |
| `src/acp/session.ts` | `internal/acp/session.go` | no |
| `src/agent/compaction.ts` | `internal/agent/compaction.go` | no |
| `src/agent/daemon-client.ts` | `internal/agent/daemon-client.go` | no |
| `src/agent/drive-state.ts` | `internal/agent/drive-state.go` | no |
| `src/agent/harness-bridge.ts` | `internal/agent/harness-bridge.go` | no |
| `src/agent/read.ts` | `internal/agent/read.go` | no |
| `src/agent/tools.ts` | `internal/agent/tools.go` | no |
| `src/control/close-attempt.ts` | `internal/control/links/close-attempt.go` | no |

Not checked: none.
