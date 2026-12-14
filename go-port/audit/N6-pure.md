# N6 pure-function audit

| TypeScript function `file:line` | Name | Parameters → return type | Verdict |
|---|---|---|---|
| `packages/orch/src/settings/auto-repair.ts:19` | automaticSettingsRepair | `(settings: SettingsManager) → AutomaticSettingsRepair \| null` | not pure — settings file reads |
| `packages/orch/src/settings/defects.ts:30` | settingsDefectsIn | `(text: string \| null) → readonly SettingsDefect[]` | pure |
| `packages/orch/src/settings/defects.ts:48` | settingsDefects | `(file: string) → readonly SettingsDefect[]` | not pure — settings file reads |
| `packages/orch/src/settings/defects.ts:53` | ignoredSettingsKeys | `(file: string) → string[]` | not pure — settings file reads |
| `packages/orch/src/settings/edits.ts:48` | settingsEdits | `(file: string, base: string \| null, next: string) → SettingsEdit[]` | pure |
| `packages/orch/src/settings/edits.ts:57` | editedKey | `(path: string) → string` | pure |
| `packages/orch/src/settings/edits.ts:65` | editedKeys | `(edits: readonly SettingsEdit[]) → string[]` | pure |
| `packages/orch/src/settings/schema-tree.ts:60` | jsonSchemaNode | `(candidate: unknown) → JsonSchemaNode \| null` | pure |
| `packages/orch/src/settings/schema-tree.ts:83` | schemaNode | `(key: string) → JsonSchemaNode` | pure |
| `packages/orch/src/settings/schema-tree.ts:91` | schemaKeyPaths | `() → readonly string[]` | pure |
| `packages/orch/src/settings/schema-tree.ts:104` | pinnedSchemaValue | `(key: string) → unknown` | pure |
| `packages/orch/src/settings/shell/ask.ts:9` | promptFrame | `(session: Session, overlay: readonly string[] \| undefined, keybar: string) → string` | not pure — terminal dimensions read |
| `packages/orch/src/settings/shell/ask.ts:22` | askChoice | `(session: Session, choices: readonly string[], initial: string \| undefined, notes?: Readonly<Record<string, string>>) → Promise<string \| null>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/ask.ts:41` | askMulti | `(session: Session, choices: readonly string[], initial: readonly string[]) → Promise<string[] \| null>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/ask.ts:70` | askValue | `(session: Session, label: string, initial: string, example: string \| undefined, refusal?: (value: string) → string \| undefined) → Promise<string \| null>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/compaction.ts:48` | editCompaction | `(session: Session, offers: HarnessOffers, editing: EditingState) → Promise<void>` | not pure — service callback used |
| `packages/orch/src/settings/shell/edit.ts:80` | browseOnce | `(session: Session) → Promise<BrowseOutcome>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/edit.ts:187` | editFocused | `(session: Session, offers: HarnessOffers) → Promise<void>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/index.ts:9` | runSettingsEditor | `(layers: SettingsLayers, save: SaveMode, offers: HarnessOffers) → Promise<void>` | not pure — settings files written |
| `packages/orch/src/settings/shell/lineup.ts:9` | editLineup | `(session: Session, offers: HarnessOffers, editing: EditingState) → Promise<void>` | not pure — service callback used |
| `packages/orch/src/settings/shell/models.ts:9` | editModels | `(session: Session, offers: HarnessOffers, editing: EditingState) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/prompt.ts:32` | editPrompt | `(session: Session) → Promise<void>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/repair-screen.ts:37` | repairSettingsFile | `(layers: SettingsLayers) → Promise<boolean>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/save.ts:6` | commitAndFlush | `(session: Session, editing: EditingState, value: unknown) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/save.ts:18` | commitPick | `(session: Session, editing: EditingState, picked: unknown) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/signer.ts:20` | editSigner | `(session: Session) → Promise<void>` | not pure — service callback used |
| `packages/orch/src/settings/shell/sinks.ts:184` | editSinks | `(session: Session, editing: EditingState, kind: SinksKind) → Promise<void>` | not pure — terminal prompts input |
| `packages/orch/src/settings/shell/state.ts:37` | loadEntries | `(layers: SettingsLayers) → EditorSetting[]` | not pure — settings file reads |
| `packages/orch/src/settings/shell/state.ts:80` | editTarget | `(session: Session) → SettingsManager` | pure |
| `packages/orch/src/settings/shell/state.ts:84` | localRefusal | `(session: Session, spec: SettingSpec) → string \| undefined` | pure |
| `packages/orch/src/settings/shell/state.ts:88` | asBrowsing | `(state: EditorState) → BrowsingState` | pure |
| `packages/orch/src/settings/shell/state.ts:108` | stepFocus | `(state: BrowsingState, filter: string, direction: "up" \| "down") → BrowsingState` | pure |
| `packages/orch/src/settings/shell/state.ts:117` | refocusVisible | `(session: Session) → void` | pure |
| `packages/orch/src/settings/shell/state.ts:124` | screenOf | `(session: Session) → SettingsScreen` | not pure — settings file reads |
| `packages/orch/src/settings/shell/state.ts:140` | reloadRows | `(session: Session, focusKey: string) → void` | not pure — settings file reads |
| `packages/orch/src/settings/shell/state.ts:167` | resetFocused | `(session: Session) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/state.ts:179` | applyWrite | `(session: Session, key: string, write: () → void, status: string) → Promise<void>` | not pure — service callback used |
| `packages/orch/src/settings/shell/state.ts:190` | applyPrompts | `(session: Session, change: PromptChange, status: (listed: ResultOf<"prompt-entries">) → string) → Promise<void>` | not pure — service callback used |
| `packages/orch/src/settings/shell/state.ts:201` | toggleAgentWritable | `(session: Session) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/shell/state.ts:218` | cancelEdit | `(session: Session, editing: EditingState, status?: string) → void` | pure |
| `packages/orch/src/settings/shell/state.ts:225` | writeCommitted | `(session: Session, committed: BrowsingState, key: string) → Promise<void>` | not pure — settings file writes |
| `packages/orch/src/settings/storage.ts:25` | fileSettingsStorage | `(orchDir: OrchDir) → SettingsStorage` | not pure — settings file reads |
| `packages/orch/src/settings/storage.ts:30` | projectSettingsStorage | `(file: SettingsFilePath) → SettingsStorage` | not pure — settings file reads |
| `packages/orch/src/settings/storage.ts:95` | inMemorySettingsStorage | `(text: string \| null, file: SettingsFilePath) → HeldSettingsStorage` | pure |
| `packages/orch/src/settings/unknown-keys.ts:48` | withKeys | `(root: unknown, keys: readonly UnknownKey[]) → unknown` | pure |
| `packages/orch/src/settings/unknown-keys.ts:76` | checkSettingsKeys | `(raw: unknown) → SettingsKeyCheck` | pure |
| `packages/orch/src/settings/watch.ts:35` | watchFile | `<T>(file: string, opts: FileWatchOptions<T>) → SettingsWatch` | not pure — filesystem events watched |
| `packages/orch/src/settings/watch.ts:101` | watchSettings | `<T extends GlobalSettings>(settings: Pick<SettingsManager, "file">, opts: SettingsWatchOptions<T>) → SettingsWatch` | not pure — filesystem events watched |
| `packages/orch/src/settings/watch.ts:119` | deepestDirectory | `(start: string, floor: string) → string \| null` | not pure — filesystem paths checked |
| `packages/orch/src/settings/write.ts:26` | writeSettingsAllowedModels | `(settings: SettingsManager, allowed: Partial<Record<AdapterId, string[]>>) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:31` | writeSettingsPreferredModels | `(settings: SettingsManager, preferred: Partial<Record<AdapterId, string[]>>) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:117` | writeSettingsValue | `(settings: SettingsManager, key: string, value: unknown) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:195` | applySettingsRepairs | `(settings: Pick<SettingsManager, "file" \| "scope" \| "update">, repairs: readonly SettingsRepair[]) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:241` | clearSettingsValue | `(settings: SettingsManager, key: string) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:249` | writeSettingsRuntime | `(settings: SettingsManager, runtime: OrchRuntime) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:254` | writeSettingsDefault | `(settings: SettingsManager, key: "adapter", value: AdapterId) → void; (settings: SettingsManager, key: "backend", value: BackendId) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:260` | writeSettingsModels | `(settings: SettingsManager, models: Partial<Record<AdapterId, string>>) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:273` | writeSettingsThinking | `(settings: SettingsManager, update: { thinking?: ThinkingLevel; byHarness?: Partial<Record<AdapterId, ThinkingLevel \| null>> }) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:299` | writeSettingsSkills | `(settings: SettingsManager, skills: { install: boolean; store?: string; link?: readonly string[] }) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:315` | writeSettingsEnabled | `(settings: SettingsManager, enabled: { adapters: readonly AdapterId[]; backends: readonly BackendId[] }) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:320` | writeSettingsFullTree | `(settings: SettingsManager) → void` | not pure — settings file writes |
| `packages/orch/src/settings/write.ts:339` | writeSettingsNotify | `(settings: SettingsManager, entries: readonly NotifyEntry[]) → void` | not pure — settings file writes |
| `packages/orch/src/setup/composition.ts:23` | resolveProviderSet | `<Id extends string>(kind: string, flagName: string, flag: string \| undefined, ids: readonly Id[], interactive: boolean, pick: (options: readonly Id[]) → Promise<Id[] \| null>) → Promise<Id[] \| null>` | not pure — callback prompts input |
| `packages/orch/src/setup/composition.ts:47` | resolveActiveDefault | `<Id extends string>(selected: readonly Id[], flagProvided: boolean, interactive: boolean, pick: (options: readonly Id[]) → Promise<Id \| null>) → Promise<Id \| null>` | not pure — callback prompts input |
| `packages/orch/src/setup/composition.ts:58` | resolveModelAssignments | `(flags: readonly string[], harnesses: readonly AdapterId[]) → Map<AdapterId, string>` | pure |
| `packages/orch/src/setup/composition.ts:90` | resolveHarnessModels | `(settings: OrchSettings \| null, offers: HarnessOffers, flags: readonly string[] \| string \| undefined, harnesses: readonly AdapterId[], interactive: boolean) → Promise<(HarnessModelChoices & { readonly offers: Readonly<Record<string, HarnessOffer>> }) \| null>` | not pure — service callback used |
| `packages/orch/src/setup/composition.ts:132` | resolveCouncilModels | `(settings: OrchSettings, offers: HarnessOffers, harnesses: readonly AdapterId[], pick: CouncilPickers = …) → Promise<OrchSettings["council"]["models"] \| null>` | not pure — service callback used |
| `packages/orch/src/setup/composition.ts:198` | readHarnessCatalogue | `(harnessId: AdapterId, offers: HarnessOffers, interactive: boolean) → Promise<HarnessOffer>` | not pure — service callback used |
| `packages/orch/src/setup/composition.ts:245` | recordHarnessModels | `(settings: SettingsManager, current: OrchSettings, chosen: HarnessModelChoices) → void` | not pure — settings file writes |
| `packages/orch/src/setup/composition.ts:252` | resolveRuntime | `(flag: string \| undefined, interactive: boolean, pick: () → Promise<OrchRuntime \| null> = …) → Promise<OrchRuntime \| null>` | not pure — callback prompts input |
| `packages/orch/src/setup/composition.ts:272` | recordComposition | `(settings: SettingsManager, runtime: OrchRuntime, adapters: AdapterId[], defaultAdapter: AdapterId, backends: BackendId[], defaultBackend: BackendId, models: HarnessModelChoices) → void` | not pure — settings file writes |
| `packages/orch/src/setup/composition.ts:331` | resolveSetupComposition | `(settings: OrchSettings \| null, probes: SetupProbes, options: SetupOptions) → Promise<SetupComposition \| null>` | not pure — service callback used |
| `packages/orch/src/setup/composition.ts:356` | compositionUnrecorded | `(settings: OrchSettings \| null) → boolean` | pure |
| `packages/orch/src/setup/doctor-wizard.ts:11` | renderDoctorResults | `(results: readonly CheckFinding[]) → void` | not pure — terminal output writes |
| `packages/orch/src/setup/doctor-wizard.ts:18` | pickFixes | `(fixable: readonly { id: string; label: string; description: string; destructive?: boolean }[]) → Promise<string[] \| null>` | not pure — terminal prompts input |
| `packages/orch/src/setup/smoke.ts:45` | runSetupSmoke | `(services: Services, cwd: string, steps: Partial<SmokeSteps> = {}) → Promise<boolean>` | not pure — service callback used |
| `packages/orch/src/backends/detect.ts:9` | detectPlexer | `(env: PlexerEnv) → DetectedPlexer \| undefined` | pure |
| `packages/orch/src/backends/headless/index.ts:48` | logPathOf | `(directory: string, key: string) → string` | pure |
| `packages/orch/src/backends/held/index.ts:39` | bindHeldPtys | `(ptys: HeldPtysByPid) → void` | not pure — process state changes |
| `packages/orch/src/backends/held/index.ts:169` | heldKeyOf | `(adapter: AgentAdapter, opts: BackendSpawnOpts) → string` | pure |
| `packages/orch/src/backends/held/index.ts:176` | heldCwd | `(opts: BackendSpawnOpts) → string` | not pure — process directory reads |
| `packages/orch/src/backends/held/index.ts:181` | heldLaunchEnv | `(opts: BackendSpawnOpts, extra: Readonly<Record<string, string>> = {}) → Record<string, string>` | not pure — environment variables read |
| `packages/orch/src/backends/held/index.ts:187` | heldAgentEnv | `(opts: BackendSpawnOpts) → Record<string, string>` | not pure — environment variables read |
| `packages/orch/src/backends/held/index.ts:198` | recordHeldAgent | `(adapter: AgentAdapter, opts: BackendSpawnOpts, key: string, pid: number) → LaunchedAgent` | not pure — store writes |
| `packages/orch/src/backends/held/index.ts:206` | recordHeldProcess | `(opts: BackendSpawnOpts, key: string, pid: number) → LaunchedAgent` | not pure — store writes |
| `packages/orch/src/backends/held/index.ts:223` | recordHeld | `(recording: HeldRecording, adapter: AgentAdapter, opts: BackendSpawnOpts, key: string, pid: number) → LaunchedAgent` | not pure — store writes |
| `packages/orch/src/backends/held/index.ts:241` | startHeldAgent | `(holder: PtyHolder, adapter: AgentAdapter, opts: BackendSpawnOpts, recording: HeldRecording, program: HeldProgram = …) → Promise<LaunchedAgent>` | not pure — process starts |
| `packages/orch/src/backends/herdr/wire.ts:85` | herdrReply | `<S extends z.ZodType>(schema: S) → z.ZodType<z.output<S>>` | pure |
| `packages/orch/src/backends/herdr/wire.ts:93` | readNotificationAnswer | `(output: string) → z.output<typeof herdrNotificationAnswerSchema> \| null` | pure |
| `packages/orch/src/backends/hud.ts:48` | activePaneHud | `(id: string \| null, orchDir: OrchDir) → PaneHud` | not pure — service callback used |
| `packages/orch/src/backends/orca/hud.ts:45` | createOrcaHud | `(deps: OrcaHudDeps) → OrcaHud` | not pure — service callback used |
| `packages/orch/src/backends/orca/index.ts: (class)` | OrcaBackend methods | Class methods are instance methods, not exported module functions. | — |
| `packages/orch/src/backends/registry.ts:17` | registerBackend | `(backend: Backend) → void` | not pure — process state changes |
| `packages/orch/src/backends/registry.ts:22` | getBackend | `(id: string) → Backend \| undefined` | not pure — process state reads |
| `packages/orch/src/backends/registry.ts:27` | allBackends | `() → Backend[]` | not pure — process state reads |
| `packages/orch/src/backends/registry.ts:32` | detectBackends | `() → ReadonlyMap<string, { detected: boolean; insideSession: boolean }>` | not pure — service object used |
| `packages/orch/src/backends/registry.ts:47` | resolveBackend | `(opts: { explicit?: string \| null; configured?: string \| null }) → Backend` | not pure — process state reads |
| `packages/orch/src/backends/tmux/index.ts: (class)` | TmuxBackend methods | Class methods are instance methods, not exported module functions. | — |
| `packages/orch/src/adapters/claude.ts: (class)` | ClaudeAdapter methods | Class methods are instance methods, not exported module functions. | — |
| `packages/orch/src/adapters/codex.ts: (class)` | CodexAdapter methods | Class methods are instance methods, not exported module functions. | — |
| `packages/orch/src/adapters/model-catalogue.ts:48` | createModelCatalogue | `(orchDir: OrchDir, logger: Logger) → ModelCatalogue` | not pure — store and process started |
| `packages/orch/src/adapters/opencode-driver.ts:16` | opencodeDriver | `(owner: OpencodeServerOwner) → HeldSessionDriver` | not pure — service object used |
| `packages/orch/src/adapters/opencode-session.ts:112` | openSessionOn | `(server: OpencodeServer, open: SessionOpen, launch: SessionLaunch, context: SessionOpenContext) → Promise<string>` | not pure — socket request made |
| `packages/orch/src/adapters/opencode-session.ts:135` | driveSession | `(server: OpencodeServer, openedId: string, cwd: string, launch: SessionLaunch, follow: TerminalFollow \| null, events: SessionLinkEvents, context: SessionOpenContext) → HeldSession` | not pure — socket request made |
| `packages/orch/src/adapters/registry.ts:15` | allAdapters | `() → readonly AgentAdapter[]` | not pure — process state reads |
| `packages/orch/src/adapters/registry.ts:21` | warmAdapterCatalogues | `(catalogue: ModelCatalogue) → void` | not pure — process started |
| `packages/orch/src/adapters/registry.ts:28` | refreshAdapterCatalogues | `(catalogue: ModelCatalogue) → Promise<void>` | not pure — store and process started |
| `packages/orch/src/adapters/registry.ts:34` | syncAdapterSettingsFiles | `(orchDir: OrchDir, settings: OrchSettings) → string[]` | not pure — settings file writes |
| `packages/orch/src/adapters/registry.ts:42` | getAdapter | `(id: string) → AgentAdapter \| undefined` | not pure — process state reads |
| `packages/orch/src/adapters/registry.ts:47` | resolveAdapter | `(id: string) → AgentAdapter` | not pure — process state reads |

| Module | Paired Go file(s) | Parity script exists |
|---|---|---|
| `src/settings/auto-repair.ts` | `internal/settings/auto-repair.go` | no |
| `src/settings/defects.ts` | `internal/settings/defects.go` | no |
| `src/settings/edits.ts` | `internal/settings/edits.go` | no |
| `src/settings/schema-tree.ts` | `internal/settings/schema-tree.go` | yes |
| `src/settings/shell/ask.ts` | `internal/settings/shell/ask.go` | no |
| `src/settings/shell/compaction.ts` | `internal/settings/shell/compaction.go` | no |
| `src/settings/shell/edit.ts` | `internal/settings/shell/edit.go` | no |
| `src/settings/shell/index.ts` | `internal/settings/shell/index.go` | no |
| `src/settings/shell/lineup.ts` | `internal/settings/shell/lineup.go` | no |
| `src/settings/shell/models.ts` | `internal/settings/shell/models.go` | no |
| `src/settings/shell/prompt.ts` | `internal/settings/shell/prompt.go` | no |
| `src/settings/shell/repair-screen.ts` | `internal/settings/shell/repair-screen.go` | no |
| `src/settings/shell/save.ts` | `internal/settings/shell/save.go` | no |
| `src/settings/shell/signer.ts` | `internal/settings/shell/signer.go` | no |
| `src/settings/shell/sinks.ts` | `internal/settings/shell/sinks.go` | no |
| `src/settings/shell/state.ts` | `internal/settings/shell/state.go` | no |
| `src/settings/storage.ts` | `internal/settings/storage.go` | no |
| `src/settings/unknown-keys.ts` | `internal/settings/unknown-keys.go` | no |
| `src/settings/watch.ts` | `internal/settings/watch.go` | no |
| `src/settings/write.ts` | `internal/settings/write.go` | no |
| `src/setup/composition.ts` | `internal/setup/composition/composition.go` | no |
| `src/setup/doctor-wizard.ts` | `internal/setup/doctor-wizard.go` | yes |
| `src/setup/smoke.ts` | `internal/setup/smoke/smoke.go` | no |
| `src/backends/detect.ts` | `internal/backends/registry/detect.go` | no |
| `src/backends/headless/index.ts` | `internal/backends/headless/index.go` | no |
| `src/backends/held/index.ts` | `internal/backends/held/index.go` | no |
| `src/backends/herdr/hud.ts` | `internal/backends/herdr/hud.go` | no |
| `src/backends/herdr/index.ts` | `internal/backends/herdr/index.go` | no |
| `src/backends/herdr/wire.ts` | `internal/backends/herdr/wire.go` | yes |
| `src/backends/hud.ts` | `internal/backends/registry/hud.go` | no |
| `src/backends/orca/hud.ts` | `internal/backends/orca/hud.go` | no |
| `src/backends/orca/index.ts` | `internal/backends/orca/index.go` | no |
| `packages/orch/src/backends/pane-environment.ts:10` | herePane | `(orchDir: OrchDir, id: string, linked?: ReadonlyMap<HostId, LinkedHost>) → AgentPane \| null` | not pure — store lookups |
| `packages/orch/src/backends/pane-environment.ts:20` | herePanes | `(orchDir: OrchDir, ids: Iterable<string>) → ReadonlyMap<string, AgentPane>` | not pure — store lookups |
| `packages/orch/src/backends/pane-environment.ts:27` | resolvePaneHandle | `(id: string \| null, orchDir: OrchDir, backendId: BackendId) → string \| null` | not pure — store lookups |
| `packages/orch/src/backends/pane-environment.ts:37` | hasPaneHandle | `(id: string \| null, orchDir: OrchDir, backendId: BackendId) → boolean` | not pure — store lookups |
| `src/backends/pane-environment.ts` | `internal/backends/pane-environment.go` | no |
| `src/backends/registry.ts` | `internal/backends/registry/registry.go` | no |
| `src/backends/tmux/index.ts` | `internal/backends/tmux/index.go` | no |
| `src/adapters/claude.ts` | `internal/adapters/claude.go` | no |
| `src/adapters/codex.ts` | `internal/adapters/codex.go` | no |
| `src/adapters/model-catalogue.ts` | `internal/adapters/model-catalogue.go` | no |
| `src/adapters/opencode-driver.ts` | `internal/adapters/opencode-driver.go` | no |
| `src/adapters/opencode-session.ts` | `internal/adapters/opencode-session.go` | no |
| `src/adapters/registry.ts` | `internal/adapters/registry.go` | no |

Not checked: none.
