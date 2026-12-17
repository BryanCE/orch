# TypeScript backend registry callers

`packages/orch/integration` does not exist; the integration table is empty.

## Table 1 — production uses

`none` rows include a caller chain after the semicolon. `DaemonContext`/`DoctorContext` are not among the requested holder types, so they are listed as `none`.

| site | symbol | enclosing function | holder in scope |
|---|---|---|---|
| src/control/close-attempt.ts:158 | getBackend | closeTargetOf | none; RPC/session close-target path → daemon server |
| src/control/dispatch.ts:54 | getBackend | resolveTargetRoute | none; deliverControl → daemon control handler |
| src/control/dispatch.ts:205 | getBackend | resolveBackendHandle | none; deliverControl → daemon control handler |
| src/entities/census.ts:19 | allBackends | enabledBackends | none; heldCensus → daemon work loop |
| src/entities/close-targets.ts:78 | getBackend | closeTargetAt | none; closeTargetOfAgent / namedCloseTargets → RPC session close path |
| src/entities/close-targets.ts:109 | getBackend | namedCloseTargets | none; closeTargetsFor → daemon work loop |
| src/daemon/server/retention.ts:42 | allBackends | removeExpiredLogs | none; sweepExpiredRows → retention loop (DaemonState not in scope) |
| src/daemon/server/session-registry.ts:70 | getBackend | plexerRegistrationWarning | none; registerSession → session RPC (DaemonState not in scope) |
| src/daemon/server/setup.ts:128 | getBackend | probeBackends | none; probePrerequisites → setupPrerequisites → src/commands/index.ts |
| src/daemon/server/setup.ts:307 | getBackendOffering | smokeBlocker | none; setupIntegrate → daemon setup handler |
| src/daemon/server/doctor/backends.ts:140 | detectBackends | checkBackendVersions | none; runDoctor → doctor RPC handler |
| src/daemon/server/doctor/backends.ts:141 | allBackends | checkBackendVersions | none; runDoctor → doctor RPC handler |
| src/daemon/server/doctor/backends.ts:152 | allBackends | describeBackendEnvironments (default argument) | none; runDoctor → doctor RPC handler |
| src/daemon/server/doctor/backends.ts:156 | allBackends | describeBackendEnvironments | none; runDoctor → doctor RPC handler |
| src/daemon/server/doctor/declared-vs-reality.ts:43 | getBackend | defaultInventory | none; checkDeclaredVsReality → runDoctor → doctor RPC handler |
| src/daemon/server/doctor/notify.ts:15 | allBackends | checkNotifications | none; checkNotifiers → runDoctor → doctor RPC handler |
| src/daemon/server/doctor/runner.ts:71 | getBackend | checkLiveFleetPairs | none; runDoctor → doctor RPC handler |
| src/daemon/server/handlers/adopt.ts:13 | getBackend | adoptAgent | state: DaemonState |
| src/daemon/server/handlers/lifecycle.ts:114 | heldBackend | spawnForm | none; spawnHeadless → machine RPC handler |
| src/daemon/server/handlers/lifecycle.ts:128 | headlessBackend | spawnDetached | none; spawnHeadless → machine RPC handler |
| src/daemon/server/handlers/lifecycle.ts:130 | headlessBackend | spawnDetached | none; spawnHeadless → machine RPC handler |
| src/daemon/server/handlers/lifecycle.ts:131 | headlessBackend | spawnDetached | none; spawnHeadless → machine RPC handler |
| src/daemon/server/handlers/lifecycle.ts:151 | heldBackend | spawnHeldLaunch | none; spawnHeadless → machine RPC handler |
| src/daemon/server/handlers/machine.ts:73 | allBackends | machineHandlers callback | state: DaemonState |
| src/daemon/server/handlers/machine.ts:74 | allBackends | machineHandlers callback | state: DaemonState |
| src/daemon/server/handlers/restart-form.ts:113 | getBackend | planSwitch | state: DaemonState |
| src/daemon/server/spawn/index.ts:473 | heldBackend | tileAgent | state: DaemonState |
| src/daemon/server/spawn/placement.ts:298 | resolveBackend | spawnBackend | none; spawnOneIntoTab/placeAgent → spawnAgents → daemon RPC handler |
| src/daemon/server/spawn/placement.ts:311 | headlessBackend | spawnBackend | none; spawnOneIntoTab/placeAgent → spawnAgents → daemon RPC handler |
| src/daemon/server/spawn/plan.ts:71 | resolveBackend | selectBackend | none; planSpawn → spawn RPC handler |
| src/daemon/server/spawn/plan.ts:96 | heldBackend | plexerRequest | none; planSpawn → spawn RPC handler |
| src/daemon/server/spawn/plan.ts:124 | heldBackend | planSpawn | none; spawn RPC handler |
| src/daemon/server/spawn/viewers.ts:56 | getBackend | viewerRoles | none; planViewers → spawnAgents → daemon RPC handler |
| src/backends/headless/index.ts:167 | headlessBackend | HeadlessBackend.spawn | none; called via backend interface from spawn/launch flows |
| src/backends/held/index.ts:108 | heldBackend | HeldBackend.relaunch | none; called via backend interface from restart flow |
| src/backends/held/index.ts:183 | heldBackend | launchedHere | none; recordHeldAgent → startHeldAgent → spawn/launch flows |
| src/backends/held/index.ts:191 | heldBackend | recordHeldAgent | none; startHeldAgent / recordHeld → spawn/launch flows |
| src/backends/herdr/hud.ts:185 | herdrBackend | module initialization | none; import chain from herdr backend / HUD consumers |
| src/backends/herdr/index.ts:451 | herdrBackend | module initialization | none; registry import → daemon startup or command root |
| src/backends/orca/hud.ts:101 | orcaBackend | HUD shellPidOf callback | none; module initialization → Orca HUD consumers |

## Table 2 — tests and integration uses

| site | symbol | enclosing function | holder in scope |
|---|---|---|---|
| test/check-bridge.test.ts:204 | resolveBackend | test (inline source fixture) | none |
| test/cli-backends-herdr-headless.test.ts:61 | allBackends | test body | none |
| test/cli-backends-herdr-headless.test.ts:63 | getBackend | test body | none |
| test/cli-backends-herdr-headless.test.ts:67 | resolveBackend | test body | none |
| test/cli-backends-herdr-headless.test.ts:72 | resolveBackend | test body | none |
| test/cli-backends-herdr-headless.test.ts:86 | allBackends | test body | none |
| test/cli-backends-herdr-headless.test.ts:97 | getBackend | test body | none |
| test/cli-backends-herdr-headless.test.ts:99 | resolveBackend | test body | none |
| test/cli-backends-herdr-headless.test.ts:116 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:24 | allBackends | test body | none |
| test/cli-backends-tmux.test.ts:25 | getBackend | test body | none |
| test/cli-backends-tmux.test.ts:33 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:85 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:89 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:107 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:121 | resolveBackend | test body | none |
| test/cli-backends-tmux.test.ts:139 | resolveBackend | test body | none |
| test/commands-lease.test.ts:171 | headlessBackend | test body | none |
| test/commands-spawn.test.ts:53 | heldBackend | test body | none |
| test/commands-spawn.test.ts:54 | headlessBackend | test body | none |
| test/commands-spawn.test.ts:54 | heldBackend | test body | none |
| test/commands-spawn.test.ts:59 | heldBackend | test body | none |
| test/commands-spawn.test.ts:60 | heldBackend | test body | none |
| test/commands-spawn.test.ts:65 | heldBackend | test body | none |
| test/commands-spawn.test.ts:66 | heldBackend | test body | none |
| test/commands-spawn.test.ts:72 | heldBackend | test body | none |
| test/commands-spawn.test.ts:112 | headlessBackend | test body | none |
| test/control-dispatch.test.ts:112 | getBackend | test body | none |
| test/control-dispatch.test.ts:122 | registerBackend | test body | none |
| test/control-dispatch.test.ts:126 | registerBackend | test body | none |
| test/control-dispatch.test.ts:345 | getBackend | test body | none |
| test/control-dispatch.test.ts:355 | registerBackend | test body | none |
| test/control-dispatch.test.ts:361 | registerBackend | test body | none |
| test/control-dispatch.test.ts:375 | getBackend | test body | none |
| test/control-dispatch.test.ts:385 | registerBackend | test body | none |
| test/control-dispatch.test.ts:391 | registerBackend | test body | none |
| test/control-dispatch.test.ts:412 | getBackend | test body | none |
| test/control-dispatch.test.ts:422 | registerBackend | test body | none |
| test/control-dispatch.test.ts:431 | registerBackend | test body | none |
| test/form.test.ts:24 | herdrBackend | test body | none |
| test/form.test.ts:25 | tmuxBackend | test body | none |
| test/form.test.ts:26 | orcaBackend | test body | none |
| test/form.test.ts:27 | headlessBackend | test body | none |
| test/form.test.ts:28 | heldBackend | test body | none |
| test/held-pty.test.ts:215 | heldBackend | test body | none |
| test/held-pty.test.ts:216 | heldBackend | test body | none |
| test/held-pty.test.ts:218 | heldBackend | test body | none |
| test/held-spawn.test.ts:61 | heldBackend | test body | none |
| test/held-spawn.test.ts:90 | heldBackend | test body | none |
| test/held-spawn.test.ts:93 | heldBackend | test body | none |
| test/prerequisites.test.ts:165 | allBackends | test body | none |
| test/spawn-policy.test.ts:222 | headlessBackend | test body | none |
| test/spawn-policy.test.ts:224 | headlessBackend | test body | none |
| test/spawn-policy.test.ts:228 | headlessBackend | test body | none |
| test/spawn-policy.test.ts:248 | headlessBackend | test body | none |
| test/spawn-viewers.test.ts:211 | heldBackend | test body | none |
| test/spawn-viewers.test.ts:213 | heldBackend | test body | none |
| test/spawn-viewers.test.ts:223 | heldBackend | test body | none |
| test/helpers/backend.ts:142 | registerBackend | installBackend / fixture helper | none |
| test/helpers/backend.ts:146 | registerBackend | installBackend / fixture helper | none |
| test/helpers/backend.ts:154 | registerBackend | installBackend / fixture helper | none |
| test/helpers/backend.ts:158 | registerBackend | installBackend / fixture helper | none |
| test/helpers/backend.ts:163 | getBackend | installBackend / fixture helper | none |

## Table 3 — exported Backend objects

| path:line | name | construction |
|---|---|---|
| src/backends/headless/index.ts:278 | headlessBackend | class instance (`new HeadlessBackend()`) |
| src/backends/held/index.ts:156 | heldBackend | class instance (`new HeldBackend()`) |
| src/backends/herdr/index.ts:449 | herdrBackend | class instance (`new HerdrBackend()`) |
| src/backends/orca/index.ts:301 | orcaBackend | class instance (`new OrcaBackend()`) |
| src/backends/tmux/index.ts:339 | tmuxBackend | class instance (`new TmuxBackend()`) |

## Table 4 — backend functions reading environment or clock

| path:line | function | exported? | callers (path:line) |
|---|---|---|---|
| src/backends/registration.ts:13 | unplacedRegistration | yes | src/backends/headless/index.ts:167; src/backends/held/index.ts:191 |
| src/backends/process.ts:20 | startLocalProcess | no | src/backends/process.ts:44, src/backends/process.ts:56 |
| src/backends/headless/index.ts:142 | HeadlessBackend.spawn | no (method) | src/daemon/server/handlers/lifecycle.ts:128; src/daemon/server/spawn/placement.ts:136 |
| src/backends/herdr/hud.ts:46 | herdrSocketPath | no | src/backends/herdr/hud.ts:177 |
| src/backends/herdr/hud.ts:52 | sendHerdrMetadata | no | src/backends/herdr/hud.ts:78 |
| src/backends/herdr/hud.ts:73 | createPaneStatusReporterInternal | no | src/backends/herdr/hud.ts:178 |
| src/backends/herdr/hud.ts:175 | createHerdrHud | no | src/backends/herdr/hud.ts:185 |
| src/backends/held/index.ts:171 | heldLaunchEnv | yes | src/backends/held/index.ts:228 |
| src/backends/held/index.ts:196 | recordHeldProcess | yes | src/backends/held/index.ts:189, src/backends/held/index.ts:209 |
| src/backends/tmux/detect.ts:7 | insideTmux | yes | src/backends/tmux/index.ts:96, src/backends/tmux/index.ts:120 |
| src/backends/tmux/detect.ts:11 | callerTmuxPane | yes | src/backends/tmux/index.ts:126 |
| src/backends/orca/detect.ts:8 | callerOrcaPaneKey | yes | src/backends/orca/index.ts:98 |
| src/backends/orca/detect.ts:12 | currentOrcaTerminal | yes | src/backends/orca/index.ts:102 |
| src/backends/herdr/detect.ts:8 | herdrEnvironmentPresent | yes | src/backends/herdr/hud.ts:47, src/backends/herdr/index.ts:120 |
| src/backends/herdr/detect.ts:12 | callerPaneHandle | yes | src/backends/herdr/index.ts:132 |
| src/backends/herdr/detect.ts:16 | insideHerdr | yes | src/backends/herdr/index.ts:137 |

## Table 5 — side-effect-only registry imports

| path:line |
|---|
| src/daemon/server/notifier-probe.ts:5 |

Counts: table 1: 40 rows; table 2: 63 rows; table 3: 5 rows; table 4: 16 rows; table 5: 1 row.
