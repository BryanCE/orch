# Go adapter registry callers

## Table 1 — non-test callers

| site | function called | enclosing function | the packageRoot and book arguments, as written | holder in scope (name and type) |
|---|---|---|---|---|
| internal/agent/read.go:80 | GetAdapter | subjectOf | packageRoot, book | none: params only; chain: subjectOf → AgentReader read entry point → handler/root |
| internal/control/dispatch/dispatch.go:52 | ResolveAdapter | ResolveTargetAdapter | packageRoot, book | none: params only; chain: ResolveTargetAdapter → daemon handler (state: *server.DaemonState) |
| internal/daemon/server/doctor/models.go:16 | ResolveAdapter | checkModelsOfHarness | packageRoot, book | none: params only; chain: doctor model-check setup → doctor runner (services: types.Services) |
| internal/daemon/server/doctor/runner.go:150 | ResolveAdapter | checkLivePair | packageRoot, book | none: params only; chain: checkLivePair → doctor fleet-pair check → doctor runner (services: types.Services) |
| internal/daemon/server/doctor/runner.go:365 | ResolveAdapter | command-locks settings check closure | services.PackageRoot, services.Presence | services: types.Services |
| internal/daemon/server/doctor/runner.go:449 | ResolveAdapter | diagnoseAdapterShim | services.PackageRoot, services.Presence | services: types.Services |
| internal/daemon/server/doctor/runner.go:474 | ResolveAdapter | startAdapterProbes | services.PackageRoot, services.Presence | services: types.Services |
| internal/daemon/server/doctor/runner.go:598 | ResolveAdapter | refreshShim | packageRoot, book | none: params only; chain: refreshShim → doctor runner (services: types.Services) |
| internal/daemon/server/fleet-rows.go:381 | GetAdapter | liveFacts | packageRoot, book | none: params only; chain: liveFacts → status-row builder → daemon handler (state: *server.DaemonState) |
| internal/daemon/server/handlers/harness.go:41 | ResolveAdapter | HarnessCatalogues | id, state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/handlers/harness.go:87 | RefreshAdapterCatalogues | RefreshCatalogues | state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/handlers/harness.go:103 | SyncAdapterSettingsFiles | SyncHarnessFiles | state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/handlers/lifecycle.go:89 | ResolveAdapter | SpawnHeadless | state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/handlers/relaunch.go:149 | GetAdapter | recordedAdapter | state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/launch/setup.go:283 | ResolveAdapter | probePrerequisites | packageRoot, book | none: params only; chain: probePrerequisites → SetupPrerequisites → setup RPC handler (state: *server.DaemonState) |
| internal/daemon/server/launch/setup.go:312 | ResolveAdapter | SetupPrerequisites | packageRoot, book | none: params only; chain: SetupPrerequisites → setup RPC handler (state: *server.DaemonState) |
| internal/daemon/server/launch/setup.go:401 | ResolveAdapter | installAdapterShims | packageRoot, book | none: params only; chain: installAdapterShims → setup orchestration → setup RPC handler (state: *server.DaemonState) |
| internal/daemon/server/launch/setup.go:510 | ResolveAdapter | diagnoseAdapters | packageRoot, book | none: params only; chain: diagnoseAdapters → setup orchestration → setup RPC handler (state: *server.DaemonState) |
| internal/daemon/server/orchd/orchd.go:559 | WarmAdapterCatalogues | startDaemonLoops | state.Root, state.Presence | state: *server.DaemonState |
| internal/daemon/server/orchd/orchd.go:684 | RefreshAdapterCatalogues | refreshModelCatalogues | state.Root, state.Presence | state: *server.DaemonState |
| internal/daemon/server/spawn/admission/models.go:25 | ResolveAdapter | OfferedModels | packageRoot, book | none: params only; chain: OfferedModels → spawn admission → daemon spawn handler (state: *server.DaemonState) |
| internal/daemon/server/spawn/admission/models.go:40 | ResolveAdapter | ResolveAdapterOrDie | packageRoot, book | none: params only; chain: ResolveAdapterOrDie → spawn admission → daemon spawn handler (state: *server.DaemonState) |
| internal/daemon/server/work-loop.go:193 | GetAdapter | agentExtensionFor | state.PackageRoot(), state.Presence | state: *server.DaemonState |
| internal/daemon/server/worker-header.go:17 | GetAdapter | WorkerText | state.PackageRoot(), state.Presence | state: *server.DaemonState |

## Table 2 — test callers

| site | function called | enclosing function | the packageRoot and book arguments, as written | holder in scope (name and type) |
|---|---|---|---|---|
| internal/adapters/registry_test.go:12 | AllAdapters (test export of allAdapters) | TestRegistryOrder | "", nil | none: params only |
| internal/adapters/registry_test.go:21 | GetAdapter | TestRegistryOrder | "", nil | none: params only |
| internal/adapters/registry_test.go:26 | GetAdapter | TestRegistryOrder | "", nil | none: params only |
| internal/adapters/registry_test.go:49 | ResolveAdapter | TestUnknownAdapter | "", nil | none: params only |

## Table 3 — package-internal adapter constructors/registry functions

| site | caller | callee |
|---|---|---|
| internal/adapters/registry.go:17 | allAdapters | newPiAdapter |
| internal/adapters/registry.go:18 | allAdapters | newOmpAdapter |
| internal/adapters/registry.go:19 | allAdapters | codexAdapterValue |
| internal/adapters/registry.go:20 | allAdapters | newClaudeAdapter |
| internal/adapters/registry.go:21 | allAdapters | opencodeAdapterValue |
| internal/adapters/registry.go:28 | WarmAdapterCatalogues | allAdapters |
| internal/adapters/registry.go:45 | RefreshAdapterCatalogues | allAdapters |
| internal/adapters/registry.go:55 | SyncAdapterSettingsFiles | GetAdapter |
| internal/adapters/registry.go:88 | GetAdapter | allAdapters |
| internal/adapters/registry.go:98 | ResolveAdapter | GetAdapter |
| internal/adapters/registry.go:102 | ResolveAdapter | allAdapters |
| internal/adapters/codex.go:174 | codexAdapter.(*codexAdapter).InteractiveArgv | codexAdapterValue |
| internal/adapters/codex.go:181 | codexAdapter.(*codexAdapter).HeadlessCmd | codexAdapterValue |
| internal/adapters/opencode.go:45 | opencodeAdapterValue | opencodeServerDriver |
| internal/adapters/opencode.go:173 | opencodeACP.Install | opencodeAdapterValue |

Counts: Table 1: 24 rows; Table 2: 4 rows; Table 3: 15 rows.
