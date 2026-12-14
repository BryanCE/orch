file:line	function	parameters -> return	purity
packages/orch/src/daemon/server/orchd.ts:107	startDaemon	() -> Promise<DaemonState>	not pure: daemon startup orchestration
packages/orch/src/daemon/server/outbox.ts:21	ackOutboxRow	(state: DaemonState, id: string) -> { ok: true }	not pure: store mutation
packages/orch/src/daemon/server/outbox.ts:113	deliverOutboxMessage	(orchDir: OrchDir, id: string, deps: OutboxDeps) -> Promise<void>	not pure: socket and store
packages/orch/src/daemon/server/outbox.ts:120	redeliverOpenRows	(orchDir: OrchDir, target: string, deps: OutboxDeps) -> Promise<void>	not pure: socket and store
packages/orch/src/daemon/server/outbox.ts:130	drainOutbox	(parameters as declared in source) -> Promise<void>	not pure: socket and store
packages/orch/src/daemon/server/ownership.ts:51	acquireDaemonRegistration	(orchDir: OrchDir) -> DaemonRegistrationResult	not pure: filesystem and process
packages/orch/src/daemon/server/ownership.ts:80	releaseDaemonRegistration	() -> void	not pure: filesystem and process
packages/orch/src/daemon/server/ownership.ts:109	acquireDaemonLock	(orchDir: OrchDir, socketProbe: SocketProbe = () => false) -> boolean	not pure: filesystem and socket
packages/orch/src/daemon/server/ownership.ts:124	releaseDaemonLock	(orchDir: OrchDir) -> void	not pure: filesystem and process
packages/orch/src/daemon/server/ownership.ts:133	reexecSelf	(parameters as declared in source) -> void	not pure: process and filesystem
packages/orch/src/daemon/server/pane-painter.ts	createPanePainter(orchDir: OrchDir) -> (agentId: string, snapshot: PaneStatusSnapshot) => void	not pure: store and plexer
packages/orch/src/daemon/server/phase-clock.ts:8	phaseClock	(now: () => number = () => performance.now()) -> PhaseClock	not pure: clock and callback
packages/orch/src/daemon/server/project-settings.ts:13	agentProjectDirectory	(orchDir: OrchDir, agentId: string) -> string | null	not pure: store and filesystem
packages/orch/src/daemon/server/project-settings.ts:21	agentProjectSettings	(state: DaemonState, agentId: string) -> ProjectSettings	not pure: settings service
packages/orch/src/daemon/server/project-settings.ts:26	agentSettings	(state: DaemonState, agentId: string) -> OrchSettings	not pure: settings service
packages/orch/src/daemon/server/project-settings.ts:31	globalSettings	(state: DaemonState) -> OrchSettings	not pure: settings service
packages/orch/src/daemon/server/project-settings.ts:36	lockRulingSettings	(state: DaemonState, agent: string | null, cwd: string) -> OrchSettings	not pure: settings service
packages/orch/src/daemon/server/question-waiters.ts:4	questionsChanged	(agentId: string) -> void	not pure: process event state
packages/orch/src/daemon/server/question-waiters.ts:9	nextQuestionChange	(agentId: string, waitMs: number) -> Promise<void>	not pure: process event state
packages/orch/src/daemon/server/replay.ts:15	eventLogId	(orchDir: OrchDir) -> string	not pure: filesystem state
packages/orch/src/daemon/server/replay.ts:31	ReplayBuffer	(class; constructor and methods as declared in source)	not pure: mutable buffer state
packages/orch/src/daemon/server/result-delivery.ts:21	deliverTaskResult	(orchDir: OrchDir, settings: GlobalSettings | null, taskId: string, logger?: Logger) -> void	not pure: store and filesystem
packages/orch/src/daemon/server/retention.ts:64	sweepExpiredRows	(orchDir: OrchDir, settings: Pick<OrchSettings, "retention">, now: Date, logger?: Logger) -> SweepCounts	not pure: store and filesystem
packages/orch/src/daemon/server/session-registry.ts:90	registerSession	(orchDir: OrchDir, params: ParamsOf<"register-session">, daemonToken: string, logger?: Logger) -> RegisterSessionResponse	not pure: store and identity
packages/orch/src/daemon/server/session-registry.ts:113	claimIdentity	(orchDir: OrchDir, params: ParamsOf<"claim-identity">, daemonToken: string) -> ClaimIdentityResponse	not pure: store and identity
packages/orch/src/daemon/server/spawn/admission.ts:33	liveFleet	(directory: OrchDir) -> LiveFleet	not pure: store and settings
packages/orch/src/daemon/server/spawn/admission.ts:66	spawnPolicyError	(parameters as declared in source) -> Error	pure
packages/orch/src/daemon/server/spawn/admission.ts:92	assertSpawnPolicy	(parameters as declared in source) -> void	not pure: service object callback
packages/orch/src/daemon/server/spawn/admission.ts:107	assertTabCapacity	(settings: Pick<OrchSettings, "fleet">, tab: string, occupied: number, requested: number) -> void	pure
packages/orch/src/daemon/server/spawn/admission.ts:115	assertSpaceCapacity	(parameters as declared in source) -> void	pure
packages/orch/src/daemon/server/spawn/admission.ts:132	assertHostCapacity	(parameters as declared in source) -> void	pure
packages/orch/src/daemon/server/spawn/admission.ts:152	assertSpawnCapacity	(parameters as declared in source) -> void	pure
packages/orch/src/daemon/server/spawn/admission.ts:166	assertHostAdmits	(directory: OrchDir, settings: Pick<OrchSettings, "fleet">, requested: number) -> void	not pure: store capacity state
packages/orch/src/daemon/server/spawn/admission.ts:185	assertNewSpaceGranted	(directory: OrchDir, actor: string | null, settings: SpawnSettings, backend: Backend, guard: Guard) -> GrantAction	not pure: store and grant service
packages/orch/src/daemon/server/spawn/admission.ts:197	admitSpawnModels	(params: ParamsOf<"spawn">, settingsFile: OrchSettings, catalogue: ModelCatalogue) -> ParamsOf<"spawn">	pure
packages/orch/src/daemon/server/spawn/admission.ts:205	admitSpawn	(settings: SpawnSettings) -> void	pure
packages/orch/src/daemon/server/spawn/admission.ts:218	claimSpawnNames	(parameters as declared in source) -> (as declared in source)	not pure: store and identity
packages/orch/src/daemon/server/spawn/index.ts:68	harnessTraits	(adapter: AgentAdapter, form: FormId | null, extension: ExtensionRole) -> HarnessTraits	pure
packages/orch/src/daemon/server/spawn/index.ts:352	spawnAgents	(state: DaemonState, params: ParamsOf<"spawn">) -> Promise<SpawnResult>	not pure: store and process
packages/orch/src/daemon/server/spawn/index.ts:386	joinSpawned	(results: readonly SpawnedFleet[], notes: readonly string[]) -> SpawnedFleet	pure
packages/orch/src/daemon/server/spawn/index.ts:443	tileAgent	(state: DaemonState, params: ParamsOf<"tile">) -> Promise<ResultOf<"tile">>	not pure: plexer and process
packages/orch/src/daemon/server/spawn/models.ts:23	offeredModels	(catalogue: ModelCatalogue) -> OfferedModels	pure
packages/orch/src/daemon/server/spawn/models.ts:27	resolveAdapterOrDie	(id: string) -> AgentAdapter	not pure: adapter registry
packages/orch/src/daemon/server/spawn/models.ts:37	launchArgv	(parameters as declared in source) -> (as declared in source)	pure
packages/orch/src/daemon/server/spawn/models.ts:49	admitLaunchModel	(settings: OrchSettings, adapterId: AdapterId, catalogue: ModelCatalogue, model: string) -> string	pure
packages/orch/src/daemon/server/spawn/models.ts:77	admitAgentModel	(settings: OrchSettings, adapterId: AdapterId, catalogue: ModelCatalogue, model: string, name: string) -> string	pure
packages/orch/src/daemon/server/spawn/models.ts:92	admitModelFor	(state: DaemonState, params: ParamsOf<"admit-model">) -> ResultOf<"admit-model">	not pure: store and model state
packages/orch/src/daemon/server/spawn/placement.ts:60	resolveSpawnPlacement	(request: SpawnPlacementRequest) -> SpawnPlacement	pure
packages/orch/src/daemon/server/spawn/placement.ts:100	openFleetHome	(request: OpenFleetHomeRequest) -> CreatedHome	not pure: plexer and filesystem
packages/orch/src/daemon/server/spawn/placement.ts:117	spawnEnv	(orchDir: OrchDir, key: string, adapter: AgentAdapter, form: FormId | null, launch: LaunchPolicy) -> Record<string, string>	not pure: environment reads
packages/orch/src/daemon/server/spawn/placement.ts:177	spawnOneIntoTab	(services: DaemonContext, spec: TabSpawnSpec) -> Promise<CreatedAgent>	not pure: process and store
packages/orch/src/daemon/server/spawn/placement.ts:216	prepareWorkspace	(from: string, intent: WorktreeIntent | null, name: string, adapter: AgentAdapter) -> AgentWorkspace	not pure: filesystem and process
packages/orch/src/daemon/server/spawn/placement.ts:223	discardUnusedWorkspace	(logger: Logger, intent: WorktreeIntent | null, worktree: AgentWorktree | undefined) -> void	not pure: filesystem and logger
packages/orch/src/daemon/server/spawn/placement.ts:264	growFleetIntoGroup	(parameters as declared in source) -> Promise<CreatedAgent[]>	not pure: plexer and process
packages/orch/src/daemon/server/spawn/placement.ts:289	findGroupInSpace	(backend: Backend, workspace: string | undefined, target: string) -> BackendGroup | undefined	not pure: backend service
packages/orch/src/daemon/server/spawn/placement.ts:301	spawnBackend	(logger: Logger, settings: Pick<SpawnSettings, "backend" | "space" | "backendChosen">, callerPlexer: string | null, notes: SpawnNotes) -> Backend	not pure: backend registry
packages/orch/src/daemon/server/spawn/plan.ts:69	selectBackend	(explicit: string | null, settings: OrchSettings) -> Backend	not pure: backend registry
packages/orch/src/daemon/server/spawn/plan.ts:78	selectSpawnForm	(requested: FormId | null, defaults: OrchSettings["defaults"]["forms"], adapter: AgentAdapter, backend: Backend, held: Backend) -> { form: FormId; backend: Backend }	pure
packages/orch/src/daemon/server/spawn/plan.ts:94	plexerRequest	(params: Pick<ParamsOf<"spawn">, "plexer" | "host">, settings: OrchSettings) -> { backend: Backend; backendChosen: boolean }	pure
packages/orch/src/daemon/server/spawn/plan.ts:102	localAgentPlan	(plan: SpawnAgentPlan) -> LocalSpawnAgentPlan	pure
packages/orch/src/daemon/server/spawn/plan.ts:108	worktreeIntent	(requested: ParamsOf<"spawn">["worktree"], settings: OrchSettings) -> WorktreeIntent | null	pure
packages/orch/src/daemon/server/spawn/plan.ts:114	planSpawn	(params: ParamsOf<"spawn">, settings: OrchSettings, maySpawn: boolean, chosen?: Backend) -> SpawnSettings	not pure: backend service
packages/orch/src/daemon/server/spawn/project.ts:8	recordedProject	(orchDir: OrchDir, agentId: string) -> string | null	not pure: store and filesystem
packages/orch/src/daemon/server/spawn/project.ts:18	projectDirectory	(orchDir: OrchDir, agent: string | null, fallback: string) -> string	not pure: store and filesystem
packages/orch/src/daemon/server/spawn/viewers.ts:64	viewerHost	(settings: Pick<SpawnSettings, "host">) -> string	pure
packages/orch/src/daemon/server/spawn/viewers.ts:71	needsViewer	(plan: SpawnAgentPlan) -> boolean	pure
packages/orch/src/daemon/server/spawn/viewers.ts:79	planViewers	(request: ViewerPlanRequest) -> ViewerPlan | null	pure
packages/orch/src/daemon/server/spawn/viewers.ts:115	attachCommand	(key: string) -> readonly string[]	pure
packages/orch/src/daemon/server/spawn/viewers.ts:122	openViewers	(plan: ViewerPlan, context: { orchDir: OrchDir; logger: Logger; cwd: string; notes: SpawnNotes }, host: string, agents: readonly CreatedAgent[]) -> ReadonlyMap<string, string>	not pure: process and plexer
packages/orch/src/daemon/server/state.ts:22	leaseHolderIsAlive	(directory: OrchDir, holderId: string) -> boolean	not pure: process identity
packages/orch/src/daemon/server/state.ts:47	fleetStatus	(state: DaemonState, caller: string | null) -> FleetStatus	not pure: store and logger
packages/orch/src/daemon/server/state.ts:57	socketAnswers	(directory: OrchDir) -> Promise<boolean>	not pure: socket and clock
packages/orch/src/daemon/server/status-events.ts:20	eventHost	(orchDir: OrchDir, key: string) -> HostIdentity | null	not pure: store lookup
packages/orch/src/daemon/server/status-events.ts:25	heldAgentHost	(orchDir: OrchDir, key: string) -> HostIdentity	not pure: store lookup
packages/orch/src/daemon/server/status-events.ts:75	transitionEventFromRow	(orchDir: OrchDir, row: AgentStatusRow, previous: AgentState, state: Exclude<AgentState, "asking">, now = new Date()) -> TransitionEvent	not pure: store and clock
packages/orch/src/daemon/server/status-events.ts:89	askingEventFromRow	(orchDir: OrchDir, row: AgentStatusRow, previous: AgentState, askCount: number, gaveUp: boolean, now = new Date()) -> AskingEvent	not pure: store and clock
packages/orch/src/daemon/server/status-events.ts:113	harnessEventFromReport	(orchDir: OrchDir, key: string, reported: ReportedHarnessEvent, summaryChars: number) -> HarnessEvent	not pure: store lookup
packages/orch/src/daemon/server/wake.ts:25	createWakeSignal	() -> WakeSignal	not pure: timer and event state
packages/orch/src/daemon/server/tabs.ts:39	resolveTabFor	(state: DaemonState, backend: Backend, home: GroupHomeRole, caller: CallerCredential | undefined, target: string) -> BackendGroup	not pure: backend and store
packages/orch/src/daemon/server/tabs.ts:99	tabVerb	(state: DaemonState, params: ParamsOf<"tab">) -> TabResult	not pure: plexer and store
packages/orch/src/daemon/server/terminal-relaunch.ts:23	inputPane	(state: DaemonState, agent: HereAgent) -> InputPane | null	not pure: plexer state
packages/orch/src/daemon/server/terminal-relaunch.ts:30	pollReady	(state: DaemonState, label: string, probe: () => boolean) -> Promise<boolean>	not pure: clock and callback
packages/orch/src/daemon/server/terminal-relaunch.ts:36	clearPrompt	(state: DaemonState, pane: InputPane) -> Promise<void>	not pure: plexer and process
packages/orch/src/daemon/server/terminal-relaunch.ts:43	relaunchPlace	(state: DaemonState, agent: HereAgent, place: { readonly role: RelaunchRole; readonly handle: BackendHandle }, argv: readonly string[], opts: BackendSpawnOpts) -> Promise<void>	not pure: plexer and process
packages/orch/src/daemon/server/terminal-relaunch.ts:54	quitToShell	(state: DaemonState, pane: InputPane, quitText: string) -> Promise<boolean>	not pure: plexer and process
packages/orch/src/daemon/server/terminal-relaunch.ts:65	relaunchTerminal	(state: DaemonState, agent: HereAgent, quitText: string, argv: readonly string[], opts: BackendSpawnOpts) -> Promise<void>	not pure: plexer and process
packages/orch/src/daemon/server/work-loop.ts:80	statusSpeaksForTask	(status: { dispatchId?: string | null; updatedAt?: number } | null, task: TaskRec) -> boolean	pure
packages/orch/src/daemon/server/work-loop.ts:202	reaskQuestions	(options: ReaskQuestionsOptions) -> void	not pure: store and socket
packages/orch/src/daemon/server/work-loop.ts:258	runWorkLoop	(options: WorkOptions) -> Promise<void>	not pure: store and process
packages/orch/src/daemon/server/worker-header.ts:16	workerText	(state: DaemonState, agentId: string, project: ProjectSettings, text: string, worker: WorkerRequest, extra: Pick<WorkerHeaderContext, "readOnly"> = {}, launching?: ExtensionRole) -> string	pure
packages/orch/src/daemon/client/reach.ts:38	daemonLockPid	(directory: OrchDir) -> number | undefined	not pure: filesystem process state
packages/orch/src/daemon/client/reach.ts:57	probeDaemon	(directory: OrchDir, timeoutMs = probeBudgetMs(directory)) -> Promise<DaemonProbe>	not pure: socket and clock
packages/orch/src/daemon/client/reach.ts:74	awaitDaemonProbe	(directory: OrchDir, deadline: number) -> Promise<DaemonProbe>	not pure: socket and clock
packages/orch/src/daemon/client/reach.ts:84	probeSilence	(directory: OrchDir) -> DaemonSilence	not pure: settings and filesystem
packages/orch/src/daemon/client/reach.ts:95	starvedDaemonRefusal	(directory: OrchDir, lockPid: number | undefined, silence: DaemonSilence) -> string	pure
packages/orch/src/daemon/client/reach.ts:111	lastDaemonEvent	(directory: OrchDir) -> string | null	not pure: filesystem and history
packages/orch/src/daemon/client/reach.ts:150	liveDaemonPid	(directory: OrchDir) -> number | undefined	not pure: filesystem process state
packages/orch/src/daemon/client/reach.ts:156	unreachableRefusal	(directory: OrchDir, silence: DaemonSilence) -> string	pure
packages/orch/src/daemon/client/reach.ts:164	daemonOutage	(directory: OrchDir) -> Promise<string | null>	not pure: socket and clock
packages/orch/src/daemon/client/reach.ts:174	terminateWedgedDaemon	(directory: OrchDir, logger: Logger, lockPid: number, graceMs: number) -> Promise<void>	not pure: process and clock
packages/orch/src/daemon/client/reach.ts:185	ensureDaemon	(directory: OrchDir, logger: Logger) -> Promise<void>	not pure: process and socket
packages/orch/src/daemon/client/reach.ts:212	ensureDaemonOrWarn	(directory: OrchDir, logger: Logger) -> Promise<void>	not pure: process and socket
packages/orch/src/daemon/client/reach.ts:223	translateDaemonError	(directory: OrchDir, error: unknown) -> unknown	pure
packages/orch/src/daemon/client/reach.ts:230	rpcRegisterSession	(orchDir: OrchDir, logger: Logger, timeoutMs: number, label?: string) -> Promise<RegisterSessionResponse>	not pure: socket and store
packages/orch/src/daemon/client/report-session.ts:13	presenceSession	() -> PresenceSession	not pure: environment and process
packages/orch/src/daemon/client/rpc.ts:104	connectDaemon	(orchDir: OrchDir, timeoutMs: number) -> Promise<Socket>	not pure: socket and clock
packages/orch/src/daemon/client/rpc.ts:139	rpcCall	<M extends RpcMethod>(parameters as declared in source) -> Promise<ResultOf<M>>	not pure: socket and process
packages/orch/src/daemon/client/rpc.ts:168	subscribeEvents	(parameters as declared in source) -> (as declared in source)	not pure: socket and process
packages/orch/src/daemon/client/serve.ts:32	serveHostLink	(input: Readable, output: Writable, options: ServeOptions) -> Promise<void>	not pure: socket and stream

Module pairing and parity-script checks (paired Go file; script exists?)
packages/orch/src/daemon/server/orchd.ts — internal/daemon/server/orchd/orchd.go, cmd/orchd/main.go; no
packages/orch/src/daemon/server/outbox.ts — internal/daemon/server/outbox.go; no
packages/orch/src/daemon/server/ownership.ts — internal/daemon/server/ownership.go; no
packages/orch/src/daemon/server/pane-painter.ts — internal/daemon/server/pane-painter.go; no
packages/orch/src/daemon/server/phase-clock.ts — internal/daemon/server/phase-clock.go; yes
packages/orch/src/daemon/server/project-settings.ts — internal/daemon/server/project-settings.go; no
packages/orch/src/daemon/server/question-waiters.ts — internal/daemon/server/question-waiters.go; yes
packages/orch/src/daemon/server/receipts.ts — internal/daemon/server/receipts.go; no
packages/orch/src/daemon/server/replay.ts — internal/daemon/server/replay.go; no
packages/orch/src/daemon/server/result-delivery.ts — internal/daemon/server/result-delivery.go; no
packages/orch/src/daemon/server/retention.ts — internal/daemon/server/retention.go; no
packages/orch/src/daemon/server/session-registry.ts — internal/daemon/server/session-registry.go; no
packages/orch/src/daemon/server/spawn/admission.ts — internal/daemon/server/spawn/admission/admission.go; no
packages/orch/src/daemon/server/spawn/index.ts — internal/daemon/server/spawn/index/index.go; no
packages/orch/src/daemon/server/spawn/models.ts — internal/daemon/server/spawn/admission/models.go; no
packages/orch/src/daemon/server/spawn/placement.ts — internal/daemon/server/spawn/placement.go; no
packages/orch/src/daemon/server/spawn/plan.ts — internal/daemon/server/spawn/plan.go and internal/types/spawn-plan.go; no
packages/orch/src/daemon/server/spawn/project.ts — internal/daemon/server/spawn/project/project.go; no
packages/orch/src/daemon/server/spawn/viewers.ts — internal/daemon/server/spawn/viewers.go; no
packages/orch/src/daemon/server/state.ts — internal/daemon/server/state.go; no
packages/orch/src/daemon/server/status-events.ts — internal/daemon/server/status-events.go; yes
packages/orch/src/daemon/server/status-report.ts — internal/daemon/server/status-report.go; no
packages/orch/src/daemon/server/store-recovery.ts — internal/daemon/server/store-recovery.go; no
packages/orch/src/daemon/server/tabs.ts — internal/daemon/server/tabs/tabs.go; no
packages/orch/src/daemon/server/terminal-relaunch.ts — internal/daemon/server/terminal-relaunch.go; no
packages/orch/src/daemon/server/wake.ts — internal/daemon/server/wake.go and internal/types/daemon-wake.go; yes
packages/orch/src/daemon/server/work-loop.ts — internal/daemon/server/work-loop.go; no
packages/orch/src/daemon/server/worker-header.ts — internal/daemon/server/worker-header.go; no
packages/orch/src/daemon/client/reach.ts — internal/daemon/client/reach.go; no
packages/orch/src/daemon/client/report-session.ts — internal/daemon/client/report-session.go; no
packages/orch/src/daemon/client/rpc.ts — internal/daemon/client/rpc.go; no
packages/orch/src/daemon/client/serve.ts — internal/daemon/client/serve.go; no
