# N4a pure-function lookup

| TypeScript `file:line` | Exported function | Parameters and return type as written | Classification |
|---|---|---|---|
| `src/daemon/server/handlers/lifecycle.ts:56` | `enqueue` | `(state: DaemonState, params: ParamsOf<"enqueue">): ResultOf<"enqueue">` | not pure — state, queue, wake |
| `src/daemon/server/handlers/lifecycle.ts:64` | `spawnHeadless` | `(state: DaemonState, params: ParamsOf<"spawn-headless">, peer?: HostId): Promise<ResultOf<"spawn-headless">>` | not pure — state, process, store |
| `src/daemon/server/handlers/lifecycle.ts:140` | `spawnHeldLaunch` | `(state: DaemonState, adapter: AgentAdapter, opts: BackendSpawnOpts & { readonly key: string; readonly firstPrompt: string | null }): Promise<ResultOf<"spawn-headless">>` | not pure — process, store, state |
| `src/daemon/server/handlers/lifecycle.ts:175` | `setModel` | `(state: DaemonState, params: ParamsOf<"set-model">): Promise<{ ok: true; applied: string }>` | not pure — state, store, control |
| `src/daemon/server/handlers/lifecycle.ts:188` | `applyModel` | `(state: DaemonState, agent: HereAgent, model: string): Promise<{ ok: true; applied: string }>` | not pure — state, store, control |
| `src/daemon/server/handlers/lifecycle.ts:202` | `closeAgent` | `(state: DaemonState, params: ParamsOf<"agent-closed">): { ok: true }` | not pure — store, clock, events |
| `src/daemon/server/handlers/lifecycle.ts:236` | `clearSession` | `(state: DaemonState, params: ParamsOf<"clear-session">): Promise<ResultOf<"clear-session">>` | not pure — state, store, control |
| `src/daemon/server/handlers/lifecycle.ts:256` | `clearHere` | `(state: DaemonState, agent: HereAgent): Promise<ResultOf<"clear-session">>` | not pure — state, store, control |
| `src/daemon/server/handlers/lifecycle.ts:283` | `applyVerb` | `(state: DaemonState, agent: HereAgent, verb: LifecycleVerb): Promise<{ ok: true; verb: LifecycleVerb }>` | not pure — state, store, control |
| `src/daemon/server/handlers/lifecycle.ts:291` | `reclaim` | `(directory: OrchDir, params: ParamsOf<"reclaim">): { ok: true }` | not pure — store, clock, writes |
| `src/daemon/server/handlers/lifecycle.ts:305` | `moveHandle` | `(directory: OrchDir, params: ParamsOf<"set-handle">): { ok: true }` | not pure — store, clock, writes |
| `src/daemon/server/handlers/lifecycle.ts:319` | `recordAgentQuestion` | `(directory: OrchDir, params: ParamsOf<"question">): { ok: true }` | not pure — store, clock, writes |
| `src/daemon/server/handlers/lifecycle.ts:325` | `dropAgentQuestion` | `(directory: OrchDir, params: ParamsOf<"drop-question">): { ok: true }` | not pure — store, clock, writes |
| `src/daemon/server/handlers/lifecycle.ts:330` | `awaitAnswer` | `(directory: OrchDir, params: ParamsOf<"await-answer">): Promise<ResultOf<"await-answer">>` | not pure — store, waiters, clock |
| `src/daemon/server/handlers/lifecycle.ts:355` | `questionView` | `(directory: OrchDir, row: ReturnType<typeof pendingQuestions>[number]): PendingQuestionView` | not pure — store, lookup, state |
| `src/daemon/server/handlers/lifecycle.ts:386` | `askLinkedHosts` | `(state: DaemonState, ask: (host: LinkedHost) => Promise<T>): Promise<LinkedAnswers<T>>` | not pure — callback, state, network |
| `src/daemon/server/handlers/lifecycle.ts:406` | `listPendingQuestions` | `(state: DaemonState, params: ParamsOf<"questions">): Promise<{ questions: PendingQuestionView[] }>` | not pure — state, store, network |
| `src/daemon/server/handlers/machine.ts:18` | `doctorRun` | `(state: DaemonState, params: ParamsOf<"doctor">): Promise<ResultOf<"doctor">>` | not pure — state, files, process |
| `src/daemon/server/handlers/machine.ts:38` | `notifyTest` | `(state: DaemonState, params: ParamsOf<"notify-test">): Promise<ResultOf<"notify-test">>` | not pure — state, clock, network |
| `src/daemon/server/handlers/machine.ts:60` | `machineHandlers` | `(state: DaemonState): { readonly [M in MachineMethod]: RpcHandler<M> }` | not pure — state, callbacks, services |
| `src/daemon/server/handlers/owned.ts:11` | `ownedAgents` | `(state: DaemonState, params: ParamsOf<"owned-agents">): ResultOf<"owned-agents">` | not pure — state, store, settings |
| `src/daemon/server/handlers/pane.ts:87` | `paneHere` | `(state: DaemonState, agent: HereAgent, action: PaneAction): PaneOutcome` | not pure — state, plexer, store |
| `src/daemon/server/handlers/pane.ts:110` | `paneAnywhere` | `(state: DaemonState, params: ParamsOf<"agent-pane">): Promise<PaneOutcome>` | not pure — state, network, plexer |
| `src/daemon/server/handlers/peer.ts:22` | `requirePeer` | `(context: RpcRequestContext): HostId` | not pure — service object, peer context |
| `src/daemon/server/handlers/peer.ts:28` | `requireOriginPeer` | `(directory: OrchDir, context: RpcRequestContext, key: string): HostId` | not pure — store, peer context |
| `src/daemon/server/handlers/peer.ts:44` | `peerHandlers` | `(here: () => HostIdentity, reader: AgentReader): { readonly "peer-alive": RpcHandler<"peer-alive">; readonly "peer-read": RpcHandler<"peer-read">; readonly "peer-questions": RpcHandler<"peer-questions"> }` | not pure — callbacks, store, process |
| `src/daemon/server/handlers/relaunch.ts:246` | `lifecycleHere` | `(state: DaemonState, agent: HereAgent, request: LifecycleRequest): Promise<LifecycleOutcome>` | not pure — state, process, store |
| `src/daemon/server/handlers/relaunch.ts:261` | `applyLifecycle` | `(state: DaemonState, params: ParamsOf<"lifecycle">): Promise<LifecycleOutcome>` | not pure — state, network, process |
| `src/daemon/server/handlers/resolve.ts:19` | `resolveTargetEntity` | `(state: DaemonState, params: ParamsOf<"resolve-target">): ResultOf<"resolve-target">` | not pure — state, store, settings |
| `src/daemon/server/handlers/resolve.ts:51` | `resolveLifecycleEntity` | `(state: DaemonState, params: ParamsOf<"resolve-lifecycle">): ResultOf<"resolve-lifecycle">` | not pure — state, store, settings |
| `src/daemon/server/handlers/restart-form.ts:93` | `restartPipes` | `(state: DaemonState, agent: HereAgent, adapter: AgentAdapter): Promise<FormRestart>` | not pure — state, process, store |
| `src/daemon/server/handlers/restart-form.ts:129` | `switchForm` | `(state: DaemonState, agent: HereAgent, adapter: AgentAdapter, form: FormId): Promise<FormRestart>` | not pure — state, process, store |
| `src/daemon/server/handlers/review.ts:28` | `actOnWorktreeHere` | `(directory: OrchDir, config: WorktreeConfig, agent: HereAgent, action: WorktreeAction): WorktreeActed` | not pure — filesystem, process, store |
| `src/daemon/server/handlers/review.ts:56` | `removeEmptyWorktreeHere` | `(directory: OrchDir, config: WorktreeConfig, agent: HereAgent): "removed" | "kept" | "none"` | not pure — filesystem, process, store |
| `src/daemon/server/handlers/review.ts:85` | `reviewsOf` | `(state: DaemonState): Promise<ResultOf<"reviews">>` | not pure — state, filesystem, network |
| `src/daemon/server/handlers/review.ts:130` | `agentWorktree` | `(state: DaemonState, params: ParamsOf<"agent-worktree">): Promise<ResultOf<"agent-worktree">>` | not pure — state, filesystem, network |
| `src/daemon/server/handlers/review.ts:135` | `peerWorktreeHandler` | `(state: DaemonState): RpcHandler<"peer-worktree">` | not pure — state, callbacks, filesystem |
| `src/daemon/server/handlers/role-cover.ts:7` | `coversAgent` | `(directory: OrchDir, appliesTo: readonly Role[], agent: string): boolean` | not pure — store, lookup, role |
| `src/daemon/server/handlers/screen.ts:31` | `attachHeld` | `(holder: ScreenHolder, screens: ScreenConnection, terminal: HeldTerminal, size: { cols: number; rows: number }, queueBytes: number, ending?: HeldScreenEnding): void` | not pure — service object, stream, terminal |
| `src/daemon/server/handlers/screen.ts:58` | `heldScreenHandlers` | `(directory: OrchDir, holder: () => ScreenHolder, queueBytes: () => number): { readonly [M in Exclude<ScreenMethod, "attach-screen">]: RpcHandler<M> }` | not pure — callbacks, store, stream |
| `src/daemon/server/handlers/screen.ts:82` | `screenHandlers` | `(state: DaemonState, holder: () => ScreenHolder): { readonly [M in ScreenMethod]: RpcHandler<M> }` | not pure — state, callbacks, stream |
| `src/daemon/server/handlers/settings.ts:45` | `readSettings` | `(state: DaemonState, params: ParamsOf<"settings-read">, context: RpcRequestContext): Promise<ResultOf<"settings-read">>` | not pure — state, files, network |
| `src/daemon/server/handlers/settings.ts:87` | `installSkillsOn` | `(state: DaemonState, params: ParamsOf<"skills-install">, context: RpcRequestContext): Promise<ResultOf<"skills-install">>` | not pure — state, files, network |
| `src/daemon/server/handlers/settings.ts:94` | `changePromptEntriesOn` | `(state: DaemonState, params: ParamsOf<"prompt-entries">, context: RpcRequestContext): Promise<ResultOf<"prompt-entries">>` | not pure — state, files, network |
| `src/daemon/server/handlers/settings.ts:117` | `writeSettings` | `(state: DaemonState, params: ParamsOf<"settings-write">, context: RpcRequestContext): Promise<ResultOf<"settings-write">>` | not pure — state, files, network |
| `src/daemon/server/handlers/space.ts:23` | `spaceListing` | `(directory: OrchDir, params: { readonly target: string; readonly plexerId: string }): SpaceListing` | not pure — store, lookup, state |
| `src/daemon/server/handlers/space.ts:39` | `spaceListings` | `(state: DaemonState): ResultOf<"spaces">` | not pure — state, store, settings |
| `src/daemon/server/handlers/space.ts:46` | `createSpace` | `(state: DaemonState, params: ParamsOf<"space-create">): ResultOf<"space-create">` | not pure — state, store, clock |
| `src/daemon/server/handlers/space.ts:59` | `renameSpace` | `(state: DaemonState, params: ParamsOf<"space-rename">): ResultOf<"space-rename">` | not pure — state, store, plexer |
| `src/daemon/server/handlers/space.ts:72` | `deleteSpace` | `(state: DaemonState, params: ParamsOf<"space-delete">): ResultOf<"space-delete">` | not pure — state, store, plexer |
| `src/daemon/server/handlers/space.ts:86` | `focusSpace` | `(state: DaemonState, params: ParamsOf<"space-focus">): ResultOf<"space-focus">` | not pure — state, store, plexer |

| Module | Paired Go file | Parity script exists? |
|---|---|---|
| `src/daemon/server/handlers/lifecycle.ts` | `packages/orch-go/internal/daemon/server/handlers/lifecycle.go` | no |
| `src/daemon/server/handlers/machine.ts` | `packages/orch-go/internal/daemon/server/handlers/machine.go` | no |
| `src/daemon/server/handlers/owned.ts` | `packages/orch-go/internal/daemon/server/handlers/owned.go` | no |
| `src/daemon/server/handlers/pane.ts` | `packages/orch-go/internal/daemon/server/handlers/pane.go` | no |
| `src/daemon/server/handlers/peer.ts` | `packages/orch-go/internal/daemon/server/handlers/peer.go` | no |
| `src/daemon/server/handlers/relaunch.ts` | `packages/orch-go/internal/daemon/server/handlers/relaunch.go` | no |
| `src/daemon/server/handlers/resolve.ts` | `packages/orch-go/internal/daemon/server/handlers/resolve.go` | no |
| `src/daemon/server/handlers/restart-form.ts` | `packages/orch-go/internal/daemon/server/handlers/restart-form.go` | no |
| `src/daemon/server/handlers/review.ts` | `packages/orch-go/internal/daemon/server/handlers/review.go` | no |
| `src/daemon/server/handlers/role-cover.ts` | `packages/orch-go/internal/daemon/server/handlers/role-cover.go` | no |
| `src/daemon/server/handlers/screen.ts` | `packages/orch-go/internal/daemon/server/handlers/screen.go` | no |
| `src/daemon/server/handlers/settings.ts` | `packages/orch-go/internal/daemon/server/handlers/settings.go` | no |
| `src/daemon/server/handlers/space.ts` | `packages/orch-go/internal/daemon/server/handlers/space.go` | no |

Not checked: none.
