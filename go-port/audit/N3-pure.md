# N3 — pure-function audit

| TypeScript `file:line` | Function | Parameters and return type as written | Verdict |
|---|---|---|---|
| `packages/orch/src/daemon/server/acp-driver.ts:9` | `acpDriver` | `(acp: AcpRole): HeldSessionDriver` | not pure — starts child process |
| `packages/orch/src/daemon/server/acp-probe.ts:8` | `probeBinding` | `(pipes: PipesProvider, acp: AcpRole, timeoutMs: number): Promise<AcpAgentProbe>` | not pure — process environment clock |
| `packages/orch/src/daemon/server/capacity.ts:16` | `heldCapacity` | `(orchDir: OrchDir, settings: OrchSettings): HeldCapacity` | not pure — store presence host |
| `packages/orch/src/daemon/server/capacity.ts:24` | `forgetCapacity` | `(orchDir: OrchDir): void` | not pure — clears memoized state |
| `packages/orch/src/daemon/server/council.ts:126` | `conveneCouncil` | `(state: DaemonState, params: ParamsOf<"council-convene">): Promise<ResultOf<"council-convene">>` | not pure — store files processes |
| `packages/orch/src/daemon/server/council.ts:177` | `councilRound` | `(state: DaemonState, params: ParamsOf<"council-round">): Promise<ResultOf<"council-round">>` | not pure — store agent dispatch |
| `packages/orch/src/daemon/server/council.ts:215` | `councilMessage` | `(state: DaemonState, params: ParamsOf<"council-message">): Promise<ResultOf<"council-message">>` | not pure — store agent dispatch |
| `packages/orch/src/daemon/server/council.ts:227` | `councilScores` | `(state: DaemonState, params: ParamsOf<"council-scores">): ResultOf<"council-scores">` | not pure — reads store records |
| `packages/orch/src/daemon/server/council.ts:242` | `closeCouncilNamed` | `(state: DaemonState, params: ParamsOf<"council-close">): Promise<ResultOf<"council-close">>` | not pure — closes agents store |
| `packages/orch/src/daemon/server/council.ts:267` | `scoreFinishedRun` | `(directory: OrchDir, run: RunRecord, now = Date.now()): void` | not pure — reads files store |
| `packages/orch/src/daemon/server/doctor/daemon.ts:10` | `checkDaemonRegistration` | `(): CheckResult` | not pure — reads files process |
| `packages/orch/src/daemon/server/doctor/daemon.ts:47` | `checkOsExecutors` | `(): CheckResult` | not pure — process host environment |
| `packages/orch/src/daemon/server/doctor/daemon.ts:80` | `checkDaemonPresence` | `(orchDir: OrchDir): Promise<CheckResult>` | not pure — reads files process |
| `packages/orch/src/daemon/server/doctor/daemon.ts:108` | `checkDaemonStaleness` | `(orchDir: OrchDir): Promise<CheckResult>` | not pure — reads files process |
| `packages/orch/src/daemon/server/doctor/daemon.ts:143` | `checkDaemonLock` | `(orchDir: OrchDir): Promise<CheckResult>` | not pure — reads files process |
| `packages/orch/src/daemon/server/doctor/daemon.ts:158` | `checkDaemonSocket` | `(transport: string | null): CheckResult` | not pure — reads process identity |
| `packages/orch/src/daemon/server/doctor/declared-vs-reality.ts:103` | `checkDeclaredVsReality` | `(orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies = DEFAULT_DEPENDENCIES): CheckResult` | not pure — store process backend |
| `packages/orch/src/daemon/server/doctor/grant-signing.ts:12` | `checkGrantSigning` | `(orchDir: OrchDir, grants: GrantSettings | null): CheckResult` | not pure — reads grant store |
| `packages/orch/src/daemon/server/doctor/help-docs.ts:7` | `checkHelpDocs` | `(): CheckResult` | not pure — reads filesystem paths |
| `packages/orch/src/daemon/server/doctor/notify.ts:14` | `checkNotifications` | `(_bins: BinaryStatus): CheckResult` | not pure — probes backend environment |
| `packages/orch/src/daemon/server/doctor/notify.ts:26` | `checkNotifiers` | `(orchDir: OrchDir, settings: OrchSettings | null, logger?: Logger, notifiers?: readonly Notifier[]): Promise<CheckResult>` | not pure — notifier process network |
| `packages/orch/src/daemon/server/doctor/notify.ts:66` | `checkNotifySinks` | `(settings: OrchSettings | null, bins: BinaryStatus): CheckResult` | not pure — probes desktop environment |
| `packages/orch/src/daemon/server/doctor/runner.ts:123` | `runDoctor` | `(services: DoctorContext): Promise<CheckResult[]>` | not pure — services files processes |
| `packages/orch/src/daemon/server/doctor/runner.ts:196` | `applyFixes` | `(results: CheckResult[]): { applied: string[] }` | not pure — invokes fix callbacks |
| `packages/orch/src/daemon/server/doctor/runner.ts:208` | `applyFixesUntilSettled` | `(initial: CheckResult[], rerun: () => Promise<CheckResult[]>): Promise<{ results: CheckResult[]; applied: string[] }>` | not pure — callback applies fixes |
| `packages/orch/src/daemon/server/doctor/runner.ts:226` | `refreshStaleShims` | `(orchDir: OrchDir, logger: Logger, harnesses: readonly string[], settings: OrchSettings | null): Promise<string[]>` | not pure — shim files process |
| `packages/orch/src/daemon/server/doctor/skills.ts:24` | `checkSkillLinks` | `(settings: OrchSettings | null, pkgRoot: string = packageRoot()): CheckResult` | not pure — reads and writes files |
| `packages/orch/src/daemon/server/event-bus.ts:5` | `EventBus` | interface (not a function) | — |
| `packages/orch/src/daemon/server/event-bus.ts:10` | `createEventBus` | `(logger?: Logger): EventBus` | not pure — accepts callback handler |
| `packages/orch/src/daemon/server/fleet-rows.ts:31` | `leasePayloadFrom` | `(key: string, facts: LeaseFacts): LeaseStatusPayload` | not pure — calls supplied service methods |
| `packages/orch/src/daemon/server/fleet-rows.ts:132` | `fleetNames` | `(rows: readonly StatusRow[], views: ReadonlyMap<string, AgentView>, spaces: OrchSettings["spaces"]): FleetNames` | pure |
| `packages/orch/src/daemon/server/fleet-rows.ts:171` | `statusRowFromEntity` | `(entity: Entity, views: ReadonlyMap<string, AgentView>, leaseFacts: LeaseFacts, questionOf: (agentId: string) => string | undefined, processOf: (agentId: string) => RowProcess | undefined, askedByOf: (agentId: string) => string | null, orchDir: OrchDir, caller: string | null): StatusRow` | not pure — callbacks and store |
| `packages/orch/src/daemon/server/fleet-status.ts:39` | `buildFleetStatus` | `(settings: OrchSettings, options: FleetStatusOptions): FleetStatus` | not pure — store callback services |
| `packages/orch/src/daemon/server/governance.ts:27` | `stampGovernance` | `<P extends Governance>(state: DaemonState, params: P): P` | not pure — reads identity store |
| `packages/orch/src/daemon/server/governance.ts:47` | `governedParams` | `<P extends Governance>(state: DaemonState, params: P, peer: HostId | undefined): P` | not pure — reads identity store |
| `packages/orch/src/daemon/server/governance.ts:53` | `governed` | `<M extends GovernedMethod>(state: DaemonState, handler: RpcHandler<M>): RpcHandler<M>` | not pure — accepts handler callback |
| `packages/orch/src/daemon/server/governance.ts:58` | `governedOrPeer` | `<M extends GovernedMethod>(state: DaemonState, handler: RpcHandler<M>): RpcHandler<M>` | not pure — accepts handler callback |
| `packages/orch/src/daemon/server/handlers/adopt.ts:12` | `adoptAgent` | `(state: DaemonState, params: ParamsOf<"adopt-agent">): ResultOf<"adopt-agent">` | not pure — process store registration |
| `packages/orch/src/daemon/server/handlers/close.ts:6` | `closeTargets` | `(state: DaemonState, params: ParamsOf<"close-targets">): ResultOf<"close-targets">` | not pure — store and logger callback |
| `packages/orch/src/daemon/server/handlers/command-lock.ts:71` | `lockCommand` | `(directory: OrchDir, settings: LockSettings, params: LockParams, publish: Publish): ResultOf<"command-lock">` | not pure — store clock callback |
| `packages/orch/src/daemon/server/handlers/command-lock.ts:89` | `unlockCommand` | `(directory: OrchDir, process: HostedProcess): ResultOf<"command-unlock">` | not pure — writes lock store |
| `packages/orch/src/daemon/server/handlers/drive.ts:52` | `abortAnywhere` | `(state: DaemonState, params: ParamsOf<"abort">): Promise<ResultOf<"abort">>` | not pure — agent process dispatch |
| `packages/orch/src/daemon/server/handlers/drive.ts:97` | `closeAnywhere` | `(state: DaemonState, params: ParamsOf<"agent-closed">): Promise<ResultOf<"agent-closed">>` | not pure — closes process store |
| `packages/orch/src/daemon/server/handlers/drive.ts:111` | `peerDrive` | `(state: DaemonState, params: ParamsOf<"peer-drive">, context: RpcRequestContext): Promise<PeerDriveResult>` | not pure — process link store |
| `packages/orch/src/daemon/server/handlers/fleet.ts:20` | `fleetSnapshot` | `(state: DaemonState, params: ParamsOf<"fleet">): ResultOf<"fleet">` | not pure — reads store presence |
| `packages/orch/src/daemon/server/handlers/fleet.ts:41` | `capacityOf` | `(state: DaemonState, params: ParamsOf<"capacity">): ResultOf<"capacity">` | not pure — reads capacity store |
| `packages/orch/src/daemon/server/handlers/fleet.ts:45` | `runsOf` | `(state: DaemonState, params: ParamsOf<"runs">): ResultOf<"runs">` | not pure — reads run store |
| `packages/orch/src/daemon/server/handlers/fleet.ts:54` | `runOf` | `(directory: OrchDir, params: ParamsOf<"run">): ResultOf<"run">` | not pure — reads run store |
| `packages/orch/src/daemon/server/handlers/fleet.ts:58` | `agentStatusOf` | `(directory: OrchDir, params: ParamsOf<"agent-status">): ResultOf<"agent-status">` | not pure — reads status store |
| `packages/orch/src/daemon/server/handlers/fleet.ts:62` | `processLive` | `(directory: OrchDir, params: ParamsOf<"process-live">): ResultOf<"process-live">` | not pure — checks process liveness |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:61` | `listGrantsEverywhere` | `(state: DaemonState, settings: GrantSettings): Promise<ResultOf<"grants">>` | not pure — store and host sockets |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:75` | `decideGrantAnywhere` | `(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant">): Promise<ResultOf<"grant">>` | not pure — grant store host socket |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:86` | `challengeGrantAnywhere` | `(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant-challenge">): Promise<ResultOf<"grant-challenge">>` | not pure — grant store host socket |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:91` | `approveSignedAnywhere` | `(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant-signed">): Promise<ResultOf<"grant-signed">>` | not pure — grant store host socket |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:97` | `peerGrants` | `(orchDir: OrchDir, context: RpcRequestContext): ResultOf<"peer-grants">` | not pure — reads peer grant store |
| `packages/orch/src/daemon/server/handlers/grant-linked.ts:102` | `peerGrant` | `(orchDir: OrchDir, params: ParamsOf<"peer-grant">, context: RpcRequestContext, now: number = Date.now()): ResultOf<"peer-grant">` | not pure — updates grant store |
| `packages/orch/src/daemon/server/handlers/grant-signer.ts:17` | `readSigner` | `(directory: OrchDir, settings: GrantSettings): ResultOf<"grant-signer">` | not pure — reads grant store |
| `packages/orch/src/daemon/server/handlers/grant-signer.ts:24` | `setSigner` | `(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signer-set">): ResultOf<"grant-signer-set">` | not pure — updates grant store |
| `packages/orch/src/daemon/server/handlers/grant-signer.ts:40` | `testSigner` | `(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-test">): ResultOf<"grant-test">` | not pure — random grant store |
| `packages/orch/src/daemon/server/handlers/grant.ts:13` | `listGrants` | `(directory: OrchDir, settings: GrantSettings): GrantRequest[]` | not pure — reads grant store |
| `packages/orch/src/daemon/server/handlers/grant.ts:23` | `notTheHuman` | `(id: string): Error` | pure |
| `packages/orch/src/daemon/server/handlers/grant.ts:44` | `decideGrant` | `(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant">): ResultOf<"grant">` | not pure — updates grant store |
| `packages/orch/src/daemon/server/handlers/grant.ts:66` | `approveFor` | `(guard: Guard, id: string, shown: string): number` | not pure — guard service state |
| `packages/orch/src/daemon/server/handlers/grant.ts:78` | `challengeFor` | `(guard: Guard, id: string, shown: string): ResultOf<"grant-challenge">` | not pure — guard service state |
| `packages/orch/src/daemon/server/handlers/grant.ts:88` | `approveSignedFor` | `(guard: Guard, id: string, shown: string, nonce: string, signature: string): number` | not pure — guard service state |
| `packages/orch/src/daemon/server/handlers/grant.ts:98` | `challengeGrant` | `(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-challenge">): ResultOf<"grant-challenge">` | not pure — grant store |
| `packages/orch/src/daemon/server/handlers/grant.ts:105` | `approveSignedGrantRpc` | `(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signed">): ResultOf<"grant-signed">` | not pure — grant store |
| `packages/orch/src/daemon/server/handlers/harness.ts:15` | `harnessCatalogues` | `(state: DaemonState, params: ParamsOf<"harness-catalogues">, context: RpcRequestContext): Promise<ResultOf<"harness-catalogues">>` | not pure — harness process network |
| `packages/orch/src/daemon/server/handlers/harness.ts:39` | `refreshCatalogues` | `(state: DaemonState, params: ParamsOf<"catalogue-refresh">, context: RpcRequestContext): Promise<ResultOf<"catalogue-refresh">>` | not pure — refreshes harness catalogue |
| `packages/orch/src/daemon/server/handlers/harness.ts:49` | `syncHarnessFiles` | `(state: DaemonState): ResultOf<"harness-files-sync">` | not pure — writes settings files |
| `packages/orch/src/daemon/server/handlers/host-add.ts:19` | `scanHost` | `(state: DaemonState, params: ParamsOf<"host-scan">): ResultOf<"host-scan">` | not pure — scans host processes |
| `packages/orch/src/daemon/server/handlers/host-add.ts:25` | `trustHost` | `(state: DaemonState, params: ParamsOf<"host-trust">): ResultOf<"host-trust">` | not pure — writes host trust store |
| `packages/orch/src/daemon/server/handlers/host-add.ts:31` | `hostKey` | `(state: DaemonState, params: ParamsOf<"host-key">): ResultOf<"host-key">` | not pure — host identity store |
| `packages/orch/src/daemon/server/handlers/host-add.ts:41` | `authorizeHostHandler` | `(state: DaemonState): RpcHandler<"host-authorize">` | not pure — starts login process |
| `packages/orch/src/daemon/server/handlers/host.ts:17` | `checkHost` | `(state: DaemonState, params: ParamsOf<"host-check">): Promise<ResultOf<"host-check">>` | not pure — host link network |
| `packages/orch/src/daemon/server/handlers/host.ts:35` | `atAgentHost` | `<T>(state: DaemonState, key: string, act: AtAgentHost<T>): Promise<T>` | not pure — callback and host link |
| `packages/orch/src/daemon/server/handlers/host.ts:85` | `driveOnHost` | `<A extends PeerDrive["action"]>(state: DaemonState, link: HostLink, request: Extract<PeerDrive, { action: A }>): Promise<Extract<PeerDriveResult, { action: A }>>` | not pure — sends host socket |
| `packages/orch/src/daemon/server/handlers/host.ts:96` | `agentReaderOf` | `(state: DaemonState): AgentReader` | not pure — service object accessor |
| `packages/orch/src/daemon/server/handlers/host.ts:102` | `readAgentAnywhere` | `(state: DaemonState, params: ParamsOf<"agent-read">): Promise<ResultOf<"agent-read">>` | not pure — reads logs host socket |
| `packages/orch/src/daemon/server/handlers/host.ts:112` | `forgetHost` | `(state: DaemonState, params: ParamsOf<"host-forget">): ResultOf<"host-forget">` | not pure — closes link updates store |
| `packages/orch/src/daemon/server/handlers/lease.ts:39` | `resolveTarget` | `(directory: OrchDir, target: string): AgentRow` | not pure — reads agent store |
| `packages/orch/src/daemon/server/handlers/lease.ts:94` | `detachAgent` | `(directory: OrchDir, target: string, orchId: string, opts: LeaseOptions = {}): ResultOf<"detach">` | not pure — reads and writes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:112` | `adoptAgent` | `(directory: OrchDir, target: string, orchId: string, opts: LeaseOptions = {}): ResultOf<"adopt">["results"][number]` | not pure — reads and writes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:128` | `renameTarget` | `(directory: OrchDir, target: string, callerId: string | undefined, name: string): Omit<ResultOf<"rename">, keyof ChromeOutcome>` | not pure — reads and writes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:141` | `leasedAgents` | `(directory: OrchDir, orchId: string): AgentRow[]` | not pure — reads lease store |
| `packages/orch/src/daemon/server/handlers/lease.ts:153` | `reapAgent` | `(directory: OrchDir, target: string): Reaped` | not pure — reads and deletes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:178` | `reapCandidates` | `(rows: readonly ReapCandidateInput[]): ReapCandidate[]` | pure |
| `packages/orch/src/daemon/server/handlers/lease.ts:225` | `detach` | `(state: DaemonState, params: ParamsOf<"detach">): ResultOf<"detach">` | not pure — reads and writes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:231` | `adopt` | `(state: DaemonState, params: ParamsOf<"adopt">): ResultOf<"adopt">` | not pure — reads and writes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:246` | `orphans` | `(state: DaemonState): ResultOf<"orphans">` | not pure — reads agent store |
| `packages/orch/src/daemon/server/handlers/lease.ts:253` | `rename` | `(state: DaemonState, params: ParamsOf<"rename">): Promise<ResultOf<"rename">>` | not pure — store and backend processes |
| `packages/orch/src/daemon/server/handlers/lease.ts:266` | `renameHere` | `(state: DaemonState, agent: HereAgent, name: string): ChromeOutcome` | not pure — store backend process |
| `packages/orch/src/daemon/server/handlers/lease.ts:290` | `reapCandidateList` | `(state: DaemonState, params: ParamsOf<"reap-candidates">): ResultOf<"reap-candidates">` | not pure — reads process store |
| `packages/orch/src/daemon/server/handlers/lease.ts:312` | `reapForPeer` | `(directory: OrchDir, key: string): Reaped[]` | not pure — reads and deletes store |
| `packages/orch/src/daemon/server/handlers/lease.ts:316` | `reap` | `(state: DaemonState, params: ParamsOf<"reap">): Promise<ResultOf<"reap">>` | not pure — process and store writes |

## Module pairs and parity scripts

| TypeScript module | Paired Go file(s) | Script at matching path? |
|---|---|---|
| `src/daemon/server/acp-driver.ts` | `internal/daemon/server/acp-driver.go` | no |
| `src/daemon/server/acp-probe.ts` | `internal/daemon/server/acp-probe.go` | no |
| `src/daemon/server/capacity.ts` | `internal/daemon/server/capacity.go` | no |
| `src/daemon/server/council.ts` | `internal/daemon/server/council/council.go` | no |
| `src/daemon/server/doctor/daemon.ts` | `internal/daemon/server/doctor/daemon.go` | no |
| `src/daemon/server/doctor/declared-vs-reality.ts` | `internal/daemon/server/doctor/declared-vs-reality.go` | no |
| `src/daemon/server/doctor/grant-signing.ts` | `internal/daemon/server/doctor/grant-signing.go` | no |
| `src/daemon/server/doctor/help-docs.ts` | `internal/daemon/server/doctor/help-docs.go` | no |
| `src/daemon/server/doctor/notify.ts` | `internal/daemon/server/doctor/notify.go` | no |
| `src/daemon/server/doctor/runner.ts` | `internal/daemon/server/doctor/runner.go` | no |
| `src/daemon/server/doctor/skills.ts` | `internal/daemon/server/doctor/skills.go` | no |
| `src/daemon/server/event-bus.ts` | `internal/daemon/server/event-bus.go` | yes |
| `src/daemon/server/fleet-rows.ts` | `internal/daemon/server/fleet-rows.go` | no |
| `src/daemon/server/fleet-status.ts` | `internal/daemon/server/fleet-status.go` | no |
| `src/daemon/server/governance.ts` | `internal/daemon/server/governance.go` | no |
| `src/daemon/server/handlers/adopt.ts` | `internal/daemon/server/handlers/adopt.go` | no |
| `src/daemon/server/handlers/close.ts` | `internal/daemon/server/handlers/close.go` | no |
| `src/daemon/server/handlers/command-lock.ts` | `internal/daemon/server/handlers/command-lock.go` | no |
| `src/daemon/server/handlers/drive.ts` | `internal/daemon/server/handlers/drive.go` | no |
| `src/daemon/server/handlers/fleet.ts` | `internal/daemon/server/handlers/fleet.go` | no |
| `src/daemon/server/handlers/grant-linked.ts` | `internal/daemon/server/handlers/grant-linked.go` | no |
| `src/daemon/server/handlers/grant-signer.ts` | `internal/daemon/server/handlers/grant-signer.go` | no |
| `src/daemon/server/handlers/grant.ts` | `internal/daemon/server/handlers/grant.go` | no |
| `src/daemon/server/handlers/harness.ts` | `internal/daemon/server/handlers/harness.go` | no |
| `src/daemon/server/handlers/host-add.ts` | `internal/daemon/server/handlers/host-add.go` | no |
| `src/daemon/server/handlers/host.ts` | `internal/daemon/server/handlers/host.go` | no |
| `src/daemon/server/handlers/lease.ts` | `internal/daemon/server/handlers/lease.go` | no |

Not checked: modules after the first 27 `src/daemon/server/` entries; script content and Go function parity.
