# N2 — command modules, second half

| file:line | function | parameters and return type as written | verdict |
|---|---|---|---|
| `packages/orch/src/commands/prompt-file.ts:14` | `contextReference` | `(source: string): ContextReference` | not pure — reads file metadata |
| `packages/orch/src/commands/prompt-file.ts:31` | `readPromptFile` | `(source: string): string` | not pure — reads file or stdin |
| `packages/orch/src/commands/queue.ts:22` | `renderQueueTasks` | `(tasks: TaskRec[]): void` | not pure — writes stdout |
| `packages/orch/src/commands/queue.ts:73` | `scopeFromFlags` | `(services: DaemonClient, flags: QueueScopeFlags): Promise<TaskScopeSelection>` | not pure — calls daemon and resolves target |
| `packages/orch/src/commands/queue.ts:221` | `cmdQueue` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/registry.ts:555` | `commandSpec` | `(word: string): CommandSpec \| undefined` | pure |
| `packages/orch/src/commands/registry.ts:560` | `parseCommandWithoutPositionals` | `(name: string, args: readonly string[]): Invocation` | pure |
| `packages/orch/src/commands/registry.ts:567` | `parseCommand` | `(name: string, args: string[]): Invocation` | pure |
| `packages/orch/src/commands/registry.ts:574` | `twoWords` | `(invocation: Invocation): [string, string]` | pure |
| `packages/orch/src/commands/registry.ts:581` | `parseCommandJson` | `(name: string, args: string[]): { invocation: Invocation; json: boolean }` | pure |
| `packages/orch/src/commands/registry.ts:587` | `firstPositional` | `(invocation: Invocation): string` | pure |
| `packages/orch/src/commands/resolve.ts:13` | `displayName` | `(name: string \| null \| undefined, key: string): string` | pure |
| `packages/orch/src/commands/resolve.ts:18` | `targetName` | `(resolved: { readonly view?: { readonly name: string \| null } \| null; readonly entity: { readonly name?: string \| null; readonly key: string } }): string` | pure |
| `packages/orch/src/commands/resolve.ts:24` | `resolveLifecycle` | `(services: DaemonClient, target: string): Promise<ResolvedLifecycle>` | not pure — calls daemon RPC |
| `packages/orch/src/commands/resolve.ts:29` | `placeLabel` | `(resolved: Pick<ResolvedLifecycle, "place" \| "key">): string` | pure |
| `packages/orch/src/commands/resolve.ts:38` | `refuseForeignHolder` | `(self: CallerSelf, target: string, resolved: Pick<ResolvedTarget, "holder" \| "callerOwns">, override = false): void` | pure |
| `packages/orch/src/commands/resolve.ts:51` | `resolveEntity` | `(services: DaemonClient, target: string, options: ResolveOptions = {}): Promise<ResolvedTarget>` | not pure — calls daemon RPC |
| `packages/orch/src/commands/resolve.ts:62` | `resolveOwnedTarget` | `(services: DaemonClient, self: CallerSelf, target: string, options: ResolveOptions & { readonly override?: boolean } = {}): Promise<ResolvedTarget>` | not pure — calls daemon RPC |
| `packages/orch/src/commands/results.ts:66` | `humanResult` | `(payload: unknown): string` | pure |
| `packages/orch/src/commands/results.ts:106` | `cmdResult` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and session read |
| `packages/orch/src/commands/results.ts:118` | `cmdQuestions` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/results.ts:210` | `cmdTail` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and session read |
| `packages/orch/src/commands/results.ts:249` | `cmdSession` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and session read |
| `packages/orch/src/commands/review.ts:16` | `cmdReview` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and worktree operations |
| `packages/orch/src/commands/runs.ts:28` | `formatCost` | `(cost: number \| undefined): string` | pure |
| `packages/orch/src/commands/runs.ts:38` | `renderRuns` | `(runs: readonly RunRecord[]): string` | pure |
| `packages/orch/src/commands/runs.ts:54` | `cmdRuns` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/self.ts:13` | `whoAmI` | `(services: DaemonClient, caller: CallerCredential = callerCredential()): Promise<CallerSelf>` | not pure — daemon RPC and environment |
| `packages/orch/src/commands/self.ts:19` | `registerCaller` | `(services: Pick<Services, "orchDir" \| "logger"> & DaemonClient): Promise<void>` | not pure — registers caller and stdout |
| `packages/orch/src/commands/self.ts:28` | `registeredId` | `(self: Pick<CallerSelf, "id">): string` | pure |
| `packages/orch/src/commands/self.ts:33` | `callerId` | `(services: DaemonClient): Promise<string>` | not pure — daemon RPC |
| `packages/orch/src/commands/self.ts:38` | `refuseNonOperatorOverride` | `(self: Pick<CallerSelf, "kind">, flag: string): void` | pure |
| `packages/orch/src/commands/settings-session.ts:28` | `projectDirectoryOf` | `(settings: SettingsManager): string \| null` | pure |
| `packages/orch/src/commands/settings-session.ts:62` | `openSettingsSession` | `(services: DaemonClient, host: string \| null, project: string \| null): Promise<SettingsSession>` | not pure — daemon reads and writes |
| `packages/orch/src/commands/settings.ts:100` | `settingsEditorMode` | `(args: readonly string[], isTTY = process.stdin.isTTY === true): SaveMode["kind"] \| null` | not pure — reads terminal state |
| `packages/orch/src/commands/settings.ts:612` | `cmdSettings` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon, settings and files |
| `packages/orch/src/commands/setup.ts:201` | `cmdSetup` | `(services: Services, args: string[])` | not pure — daemon, settings and files |
| `packages/orch/src/commands/setup.ts:252` | `setupRequiredMessage` | `(orchDir: OrchDir): string` | pure |
| `packages/orch/src/commands/setup.ts:262` | `runFirstTimeSetup` | `(services: Services, argv: string[], dispatch: (argv: string[]) => void): Promise<void>` | not pure — takes callback and writes stdout |
| `packages/orch/src/commands/signer.ts:14` | `currentSigning` | `(services: DaemonClient): Promise<SigningView \| null>` | not pure — daemon RPC |
| `packages/orch/src/commands/signer.ts:33` | `signGrant` | `(services: DaemonClient, id: string): Promise<number>` | not pure — daemon and process |
| `packages/orch/src/commands/signer.ts:42` | `setSigner` | `(services: DaemonClient, to: SigningChoice): Promise<string>` | not pure — daemon and process |
| `packages/orch/src/commands/space.ts:71` | `runSpace` | `(services: DaemonClient, args: string[]): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/space.ts:84` | `cmdSpace` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/spawn/flags.ts:65` | `worktreeFlags` | `(flags: Pick<ReturnType<typeof parseCommand>["flags"], "has" \| "value">): WorktreeFlags` | pure |
| `packages/orch/src/commands/spawn/flags.ts:71` | `resolveWorktreeIntent` | `(at: CommandAt, flags: WorktreeFlags, settings: OrchSettings): { readonly provider: WorktreeProviderId } \| null` | pure |
| `packages/orch/src/commands/spawn/flags.ts:79` | `formFlag` | `(invocation: Invocation): FormId \| null` | pure |
| `packages/orch/src/commands/spawn/flags.ts:94` | `parseSpawnFlags` | `(args: string[]): SpawnFlags` | not pure — reads process cwd |
| `packages/orch/src/commands/spawn/flags.ts:100` | `spawnFlagsOf` | `(invocation: Invocation): SpawnFlags` | not pure — reads process cwd |
| `packages/orch/src/commands/spawn/flags.ts:190` | `resolveLaunchAgent` | `(flags: AgentFlags, settings: OrchSettings): { harness: AdapterId; model: string; thinking: ThinkingLevel }` | pure |
| `packages/orch/src/commands/spawn/flags.ts:215` | `resolveSpawnSettings` | `(flags: SpawnFlags, settings: OrchSettings): SpawnRequest` | not pure — reads files and cwd |
| `packages/orch/src/commands/spawn/models.ts:17` | `admitModel` | `(services: DaemonClient, harness: AdapterId, model: string, agent: string \| null): Promise<AdmittedModel>` | not pure — daemon RPC |
| `packages/orch/src/commands/spawn/models.ts:49` | `pinModels` | `(services: Pick<Services, "orchDir" \| "settings" \| "logger">, logger: Logger, created: readonly { key: string; handle: string; name: string; model: string; thinking: ThinkingLevel }[]): Promise<string[]>` | not pure — daemon and stdout |
| `packages/orch/src/commands/spawn/models.ts:80` | `refuseModelChange` | `(harness: AdapterId, admitted: Pick<AdmittedModel, "takesModel">, launched: string \| null \| undefined, model: string): void` | pure |
| `packages/orch/src/commands/spawn/index.ts:18` | `answerNoEnvironmentRole` | `(json: boolean, text: string): void` | not pure — writes stdout |
| `packages/orch/src/commands/spawn/index.ts:25` | `launchBudgetMs` | `(settings: OrchSettings, agents: number, worktree: boolean): number` | pure |
| `packages/orch/src/commands/spawn/index.ts:30` | `reportSpawned` | `(services: Services, request: SpawnRequest, spawned: Spawned): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/spawn/index.ts:44` | `cmdSpawn` | `(services: Services, args: string[])` | not pure — daemon and process |
| `packages/orch/src/commands/spawn/index.ts:70` | `cmdTile` | `(services: Services, args: string[])` | not pure — daemon and process |
| `packages/orch/src/commands/spawn/report.ts:121` | `writeNotes` | `(notes: readonly string[]): void` | not pure — writes stdout |
| `packages/orch/src/commands/spawn/report.ts:177` | `reportSpawnResults` | `(services: Pick<Services, "orchDir" \| "settings" \| "logger">, self: CallerSelf, request: SpawnRequest, spawned: Spawned): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/spawn/report.ts:210` | `reportHeadlessSpawn` | `(services: Pick<Services, "orchDir" \| "logger" \| "settings">, request: SpawnRequest, spawned: Spawned): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/status/fetch.ts:28` | `normalizeStatusRow` | `(row: StatusRow): StatusRow` | pure |
| `packages/orch/src/commands/status/fetch.ts:40` | `rowCounts` | `(rows: readonly StatusRow[], callerId: string \| null): { alive: number; otherLive: number; roots: RootTally; backendAnswered: boolean }` | pure |
| `packages/orch/src/commands/status/fetch.ts:62` | `resolveStatusAgent` | `(services: DaemonClient, options: StatusOptions): Promise<string \| undefined>` | not pure — daemon RPC |
| `packages/orch/src/commands/status/fetch.ts:84` | `readStatusResult` | `(services: DaemonClient, options: StatusOptions, caller: CallerScope, agentKey?: string): Promise<StatusResult>` | not pure — daemon RPC |
| `packages/orch/src/commands/status/index.ts:60` | `cmdStatus` | `(services: Services, options: StatusOptions): Promise<void>` | not pure — daemon and stdout |
| `packages/orch/src/commands/status/live.ts:36` | `createRefreshController` | `(read: () => Promise<void>): RefreshController` | not pure — takes callback |
| `packages/orch/src/commands/status/live.ts:79` | `renderLiveStatus` | `(fleet: FleetStatus, options: StatusTableOptions, date = new Date(), error?: string): string` | not pure — reads clock |
| `packages/orch/src/commands/status/live.ts:91` | `cmdStatusLive` | `(services: Services, options: StatusOptions): Promise<void>` | not pure — daemon, terminal and clock |
| `packages/orch/src/commands/status/options.ts:13` | `formatSpace` | `(id: string \| null \| undefined, name: string \| null \| undefined): string` | pure |
| `packages/orch/src/commands/status/options.ts:18` | `displaySpace` | `(id: string \| null \| undefined, resolver: OrchSettings["spaces"]): string` | pure |
| `packages/orch/src/commands/status/options.ts:30` | `callerScope` | `(self: CallerSelf): CallerScope` | pure |
| `packages/orch/src/commands/status/options.ts:79` | `scopeFleetRows` | `(rows: readonly StatusRow[], opts: FleetScope): StatusRow[]` | pure |
| `packages/orch/src/commands/status/options.ts:85` | `ownsLiveWorker` | `(rows: readonly StatusRow[], callerId: string \| null): boolean` | pure |
| `packages/orch/src/commands/status/options.ts:89` | `callerNameLabel` | `(name: string, row: StatusRow, callerId: string \| null, ownsOthers: boolean): string` | pure |
| `packages/orch/src/commands/status/options.ts:113` | `formatNoRowsMessage` | `(info: { otherLive: number; roots: RootTally }): string` | pure |
| `packages/orch/src/commands/status/options.ts:126` | `displayStatusState` | `(row: Pick<StatusRow, "state" \| "alive" \| "exited">): string` | pure |
| `packages/orch/src/commands/status/options.ts:132` | `readNameList` | `(invocation: CommandAt, flag: string, list: string \| undefined): readonly string[] \| null` | pure |
| `packages/orch/src/commands/status/options.ts:177` | `filterRowKeys` | `(row: StatusRow, columns: ReadonlySet<string>): Partial<StatusRow>` | pure |
| `packages/orch/src/commands/status/options.ts:209` | `parseStatusOptions` | `(args: readonly string[]): StatusOptions` | pure |
| `packages/orch/src/commands/status/verb.ts:8` | `cmdStatusVerb` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and terminal |
| `packages/orch/src/commands/update.ts:16` | `cmdUpdate` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and process |
| `packages/orch/src/commands/whoami.ts:83` | `cmdWhoami` | `(services: Services, args: string[]): Promise<void>` | not pure — daemon and stdout |

## Module pairs and parity scripts

| TypeScript module | paired Go file(s) | script at `packages/orch/scripts/parity/commands/<module path>` |
|---|---|---|
| `src/commands/prompt-file.ts` | `internal/commands/prompt-file.go` | no |
| `src/commands/queue.ts` | `internal/commands/queue.go` | no |
| `src/commands/registry.ts` | `internal/commands/registry.go` | no |
| `src/commands/resolve.ts` | `internal/commands/resolve.go` | no |
| `src/commands/results.ts` | `internal/commands/verbs/results.go` | no |
| `src/commands/review.ts` | `internal/commands/index/review.go` | no |
| `src/commands/runs.ts` | `internal/commands/runs.go` | no |
| `src/commands/self.ts` | `internal/commands/self.go` | no |
| `src/commands/settings-session.ts` | `internal/commands/settings-session.go` | no |
| `src/commands/settings.ts` | `internal/commands/verbs/settings.go` | no |
| `src/commands/setup.ts` | `internal/commands/index/setup.go` | no |
| `src/commands/signer.ts` | `internal/commands/signer.go` | no |
| `src/commands/space.ts` | `internal/commands/verbs/space.go` | no |
| `src/commands/spawn/flags.ts` | `internal/commands/spawn/flags.go` | no |
| `src/commands/spawn/index.ts` | `internal/commands/spawn/index/index.go` | no |
| `src/commands/spawn/models.ts` | `internal/commands/spawn/models.go` | no |
| `src/commands/spawn/report.ts` | `internal/commands/spawn/index/report.go` | no |
| `src/commands/status/fetch.ts` | `internal/commands/status/fetch.go` | no |
| `src/commands/status/index.ts` | `internal/commands/status/index.go`, `internal/commands/status/ordered.go` | no |
| `src/commands/status/live.ts` | `internal/commands/status/live.go` | no |
| `src/commands/status/options.ts` | `internal/commands/status/options.go` | no |
| `src/commands/status/verb.ts` | `internal/commands/status/verb.go` | no |
| `src/commands/update.ts` | `internal/commands/update.go` | no |
| `src/commands/whoami.ts` | `internal/commands/whoami.go` | no |

Not checked: none.
