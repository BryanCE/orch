# W2: parity tests for pure functions

Each section names TypeScript modules that have pure exported functions and no parity test. For each
module you write two new files and edit nothing else.

## What a parity test is
A parity script calls the TypeScript functions with fixed arguments and prints every call with its
result. A Go test runs the script and checks that the Go port returns the same result for each call.

Read this pair first and copy its form exactly:
- script: `packages/orch/scripts/parity/policy/thinking.ts`
- Go test: `packages/orch-go/internal/policy/thinking_test.go`
- helpers: `packages/orch/scripts/parity/calls.ts` and `packages/orch-go/internal/parity/parity.go`

## For each module in your section
1. Read the TypeScript module and the Go file paired with it. Find the Go function for each listed
   TypeScript function. It has the same name in PascalCase, or a close one.
2. Write the script at `packages/orch/scripts/parity/<the module's path under src/, same file name>`.
   If that file exists, add your calls to it. Import the functions from the module.
   Count the import depth: a script at `scripts/parity/a/x.ts` imports `../calls.ts` and
   `../../../src/a/x.ts`; one at `scripts/parity/a/b/x.ts` imports `../../calls.ts` and
   `../../../../src/a/b/x.ts`. Pass each parameter its real type: a branded type such as `HostId`
   or `OrchDir` is built with its constructor from `src/`, and a fixture has every required field.
   Call each listed
   function 4 to 10 times with arguments that cover its branches: the plain case, each early return,
   an empty value, a non-ASCII string where it takes text. Arguments and results must be JSON values:
   no functions, no class instances, no `undefined` inside an array.
3. Write the Go test as a new file `<go file name without .go>_parity_test.go` beside the Go file,
   in the same package. It loops over `parity.Calls(t, "scripts/parity/<path>.ts")`, switches on
   `call.Fn`, decodes the arguments into the Go function's parameter types, calls the Go function,
   and compares with the helper the model test uses. An unknown `call.Fn` fails the test.
4. If a listed function turns out not to be pure, or has no Go function, leave it out and say so.
5. If the Go function returns a different result for a call by your reading of both, keep the call in
   the script and report it: that is a port bug, and the lead fixes it. Do not change either function.

Rules: no `as` cast and no `any` in the script. Run nothing: no build, no test, no git. Touch no file
other than the new script and the new Go test.

Do only your section. If something does not fit, report it in one line and stop.
Report: one line per module. "done: <script>, <go test>", or "blocked: <exact reason>", then any port bug as "bug: <function>: <args> -> ts <x>, go <y>".


## PT1
- `packages/orch/src/commands/agent-read.ts` with Go `packages/orch-go/internal/commands/agent-read.go`: `hostLine` (L21)
- `packages/orch/src/commands/control.ts` with Go `packages/orch-go/internal/commands/control/control.go`: `pipedText` (L68), `dispatchFlags` (L323)

## PT2
- `packages/orch/src/commands/council.ts` with Go `packages/orch-go/internal/commands/index/council.go`: `renderScores` (L128)
- `packages/orch/src/commands/daemon.ts` with Go `packages/orch-go/internal/commands/daemon.go`: `governanceFlags` (L67)

## PT3
- `packages/orch/src/commands/events.ts` with Go `packages/orch-go/internal/commands/verbs/events.go`: `eventAcceptor` (L57), `passesStates` (L78), `parseEventsOptions` (L217), `renderEvent` (L260)
- `packages/orch/src/commands/host.ts` with Go `packages/orch-go/internal/commands/verbs/host.go`: `formatHostsTable` (L80)

## PT4
- `packages/orch/src/commands/lifecycle/rename.ts` with Go `packages/orch-go/internal/commands/lifecycle/rename.go`: `renamedLine` (L15)
- `packages/orch/src/commands/models.ts` with Go `packages/orch-go/internal/commands/verbs/models.go`: `buildSections` (L72), `renderSections` (L87), `pickedSpec` (L98)

## PT5
- `packages/orch/src/commands/panes.ts` with Go `packages/orch-go/internal/commands/verbs/panes.go`: `requiredWord` (L194)
- `packages/orch/src/commands/registry.ts` with Go `packages/orch-go/internal/commands/registry.go`: `commandSpec` (L555), `parseCommandWithoutPositionals` (L560), `parseCommand` (L567), `twoWords` (L574), `parseCommandJson` (L581), `firstPositional` (L587)

## PT6
- `packages/orch/src/commands/resolve.ts` with Go `packages/orch-go/internal/commands/resolve.go`: `displayName` (L13), `targetName` (L18), `placeLabel` (L29), `refuseForeignHolder` (L38)
- `packages/orch/src/commands/results.ts` with Go `packages/orch-go/internal/commands/verbs/results.go`: `humanResult` (L66)

## PT7
- `packages/orch/src/commands/runs.ts` with Go `packages/orch-go/internal/commands/runs.go`: `formatCost` (L28), `renderRuns` (L38)
- `packages/orch/src/commands/self.ts` with Go `packages/orch-go/internal/commands/self.go`: `registeredId` (L28), `refuseNonOperatorOverride` (L38)

## PT8
- `packages/orch/src/commands/settings-session.ts` with Go `packages/orch-go/internal/commands/settings-session.go`: `projectDirectoryOf` (L28)
- `packages/orch/src/commands/setup.ts` with Go `packages/orch-go/internal/commands/index/setup.go`: `setupRequiredMessage` (L252)

## PT9
- `packages/orch/src/commands/spawn/flags.ts` with Go `packages/orch-go/internal/commands/spawn/flags.go`: `worktreeFlags` (L65), `resolveWorktreeIntent` (L71), `formFlag` (L79), `resolveLaunchAgent` (L190)
- `packages/orch/src/commands/spawn/models.ts` with Go `packages/orch-go/internal/commands/spawn/models.go`: `refuseModelChange` (L80)

## PT10
- `packages/orch/src/commands/spawn/index.ts` with Go `packages/orch-go/internal/commands/spawn/index/index.go`: `launchBudgetMs` (L25)
- `packages/orch/src/commands/status/fetch.ts` with Go `packages/orch-go/internal/commands/status/fetch.go`: `normalizeStatusRow` (L28), `rowCounts` (L40)

## PT11
- `packages/orch/src/commands/status/options.ts` with Go `packages/orch-go/internal/commands/status/options.go`: `formatSpace` (L13), `displaySpace` (L18), `callerScope` (L30), `scopeFleetRows` (L79), `ownsLiveWorker` (L85), `callerNameLabel` (L89), `formatNoRowsMessage` (L113), `displayStatusState` (L126), `readNameList` (L132), `filterRowKeys` (L177), `parseStatusOptions` (L209)
- `packages/orch/src/daemon/server/fleet-rows.ts` with Go `packages/orch-go/internal/daemon/server/fleet-rows.go`: `fleetNames` (L132)

## PT12
- `packages/orch/src/daemon/server/handlers/grant.ts` with Go `packages/orch-go/internal/daemon/server/handlers/grant.go`: `notTheHuman` (L23)
- `packages/orch/src/daemon/server/handlers/lease.ts` with Go `packages/orch-go/internal/daemon/server/handlers/lease.go`: `reapCandidates` (L178)

## PT13
- `packages/orch/src/settings/defects.ts` with Go `packages/orch-go/internal/settings/defects.go`: `settingsDefectsIn` (L30)
- `packages/orch/src/settings/edits.ts` with Go `packages/orch-go/internal/settings/edits.go`: `settingsEdits` (L48), `editedKey` (L57), `editedKeys` (L65)

## PT14
- `packages/orch/src/settings/schema-tree.ts` with Go `packages/orch-go/internal/settings/schema-tree.go`: `jsonSchemaNode` (L60), `schemaNode` (L83), `schemaKeyPaths` (L91), `pinnedSchemaValue` (L104)
- `packages/orch/src/settings/shell/state.ts` with Go `packages/orch-go/internal/settings/shell/state.go`: `editTarget` (L80), `localRefusal` (L84), `asBrowsing` (L88), `stepFocus` (L108), `refocusVisible` (L117), `cancelEdit` (L218)

## PT15
- `packages/orch/src/settings/storage.ts` with Go `packages/orch-go/internal/settings/storage.go`: `inMemorySettingsStorage` (L95)
- `packages/orch/src/settings/unknown-keys.ts` with Go `packages/orch-go/internal/settings/unknown-keys.go`: `withKeys` (L48), `checkSettingsKeys` (L76)

## PT16
- `packages/orch/src/setup/composition.ts` with Go `packages/orch-go/internal/setup/composition/composition.go`: `resolveModelAssignments` (L58), `compositionUnrecorded` (L356)
- `packages/orch/src/backends/detect.ts` with Go `packages/orch-go/internal/backends/registry/detect.go`: `detectPlexer` (L9)

## PT17
- `packages/orch/src/backends/headless/index.ts` with Go `packages/orch-go/internal/backends/headless/index.go`: `logPathOf` (L48)
- `packages/orch/src/backends/held/index.ts` with Go `packages/orch-go/internal/backends/held/index.go`: `heldKeyOf` (L169)

## PT18
- `packages/orch/src/backends/herdr/wire.ts` with Go `packages/orch-go/internal/backends/herdr/wire.go`: `herdrReply` (L85), `readNotificationAnswer` (L93)

## PT19
- `packages/orch/src/acp/entries.ts` with Go `packages/orch-go/internal/acp/entries.go`: `acpEntryBuilder`, `outcomeOf`
- `packages/orch/src/daemon/server/home.ts` with Go `packages/orch-go/internal/daemon/server/home.go`: `homeLabel`

## PT20
- `packages/orch/src/entities/inventory.ts` with Go `packages/orch-go/internal/entities/inventory.go`: `sortEntities`
- `packages/orch/src/notify/monitor.ts` with Go `packages/orch-go/internal/notify/monitor.go`: `inWatcherScope`, `onMonitor`, `renderEventLine`

## PT21
- `packages/orch/src/shared/host-authorize.ts` with Go `packages/orch-go/internal/shared/host-authorize.go`: `authorizedIn`, `reportedOrch`
- `packages/orch/src/shared/lookup.ts` with Go `packages/orch-go/internal/shared/lookup.go`: `viewForKey`, `addressOf`, `indexPresenceById`

## PT22
- `packages/orch/src/shared/prerequisites.ts` with Go `packages/orch-go/internal/shared/prerequisites.go`: `posix`, `everywhere`, `installCommand`, `repickCommand`, `signedOutFix`
- `packages/orch/src/shared/shell-prompt.ts` with Go `packages/orch-go/internal/shared/shell-prompt.go`: `atShellPrompt`

## PT23
- `packages/orch/src/shared/space.ts` with Go `packages/orch-go/internal/shared/space.go`: `spaceOfIn`, `sameSpace`, `withinSpaceCeiling`
- `packages/orch/src/shared/tiling.ts` with Go `packages/orch-go/internal/shared/tiling.go`: `planTilePlacement`, `openingPlacement`

## PT24
- `packages/orch/src/shared/versions.ts` with Go `packages/orch-go/internal/shared/versions.go`: `extractVersion`, `compareVersions`, `versionInRange`

# Scripts that exist and no Go test runs
For the sections below the parity script is already written. Read it, then write only the Go test,
as step 3 says, so that it handles every `fn` name the script records. A script that records a
method call on a value it built, such as `Next` on a wake signal, is matched by building the same
value in Go and calling the method. If the script records too little to compare, such as a function
or a promise as its result, change the script so each call records a JSON result, and say so.

## PT25
- script `packages/orch/scripts/parity/daemon/server/event-bus.ts` with Go `packages/orch-go/internal/daemon/server/event-bus.go`
- script `packages/orch/scripts/parity/daemon/server/loop-watchdog.ts` with Go `packages/orch-go/internal/daemon/server/loop-watchdog.go`

## PT26
- script `packages/orch/scripts/parity/daemon/server/question-waiters.ts` with Go `packages/orch-go/internal/daemon/server/question-waiters.go`
- script `packages/orch/scripts/parity/daemon/server/status-events.ts` with Go `packages/orch-go/internal/daemon/server/status-events.go`

## PT27
- script `packages/orch/scripts/parity/daemon/server/wake.ts` with Go `packages/orch-go/internal/daemon/server/wake.go`
- script `packages/orch/scripts/parity/setup/doctor-wizard.ts` with Go `packages/orch-go/internal/setup/doctor-wizard.go`

## PT28
- script `packages/orch/scripts/parity/pty/node-pty.ts` with Go `packages/orch-go/internal/pty/node-pty.go`

# Modules the baseline still lists with no parity test
Each section lists TypeScript modules under `packages/orch/`. For each module, follow steps 1 to 5 at the top of this file. Take every exported function that needs no orchd, no store, no socket, no process and no terminal: a function that takes values and returns a value, or one whose inputs can be built as plain fixtures. A module with no such function is skipped: say `SKIP: <module> <what every export needs>`. Report one line per module: `done: <module> <n> calls`, `SKIP: ...`, or `blocked: <exact error>`.

## PT29
- `bin/orch-ding.ts`
- `bin/orch.ts`
- `extensions/claude/hooks.ts`
- `extensions/codex/index.ts`
- `src/acp/link.ts`
- `src/acp/session.ts`
- `src/adapters/claude.ts`
- `src/adapters/codex.ts`
- `src/adapters/model-catalogue.ts`
- `src/adapters/opencode-driver.ts`

## PT30
- `src/adapters/opencode-session.ts`
- `src/adapters/registry.ts`
- `src/agent/compaction.ts`
- `src/agent/daemon-client.ts`
- `src/agent/drive-state.ts`
- `src/agent/harness-bridge.ts`
- `src/agent/read.ts`
- `src/agent/tools.ts`
- `src/backends/detect.ts`
- `src/backends/herdr/hud.ts`

## PT31
- `src/backends/herdr/index.ts`
- `src/backends/hud.ts`
- `src/backends/orca/hud.ts`
- `src/backends/orca/index.ts`
- `src/backends/pane-environment.ts`
- `src/backends/registry.ts`
- `src/backends/tmux/index.ts`
- `src/commands/clean.ts`
- `src/commands/doctor.ts`
- `src/commands/fleet.ts`

## PT32
- `src/commands/grant.ts`
- `src/commands/index.ts`
- `src/commands/lease.ts`
- `src/commands/lifecycle/close.ts`
- `src/commands/lifecycle/index.ts`
- `src/commands/lifecycle/reload.ts`
- `src/commands/lifecycle/reset.ts`
- `src/commands/lock.ts`
- `src/commands/logs.ts`
- `src/commands/machine.ts`

## PT33
- `src/commands/orchs.ts`
- `src/commands/prompt-file.ts`
- `src/commands/queue.ts`
- `src/commands/review.ts`
- `src/commands/settings.ts`
- `src/commands/setup.ts`
- `src/commands/signer.ts`
- `src/commands/space.ts`
- `src/commands/spawn/report.ts`
- `src/commands/status/index.ts`

## PT34
- `src/commands/status/live.ts`
- `src/commands/status/verb.ts`
- `src/commands/update.ts`
- `src/commands/whoami.ts`
- `src/control/close-attempt.ts`
- `src/control/dispatch.ts`
- `src/daemon/client/reach.ts`
- `src/daemon/client/report-session.ts`
- `src/daemon/client/rpc.ts`
- `src/daemon/client/serve.ts`

## PT35
- `src/entities/census.ts`
- `src/entities/close-targets.ts`
- `src/grants/garm/index.ts`
- `src/grants/garm/terminal.ts`
- `src/grants/orch/index.ts`
- `src/grants/registry.ts`
- `src/grants/store.ts`
- `src/hosts/link.ts`
- `src/notify/router.ts`
- `src/protocol/lane.ts`

## PT36
- `src/services.ts`
- `src/settings/auto-repair.ts`
- `src/settings/shell/ask.ts`
- `src/settings/shell/compaction.ts`
- `src/settings/shell/edit.ts`
- `src/settings/shell/index.ts`
- `src/settings/shell/lineup.ts`
- `src/settings/shell/models.ts`
- `src/settings/shell/prompt.ts`
- `src/settings/shell/repair-screen.ts`

## PT37
- `src/settings/shell/save.ts`
- `src/settings/shell/signer.ts`
- `src/settings/shell/sinks.ts`
- `src/settings/storage.ts`
- `src/settings/watch.ts`
- `src/settings/write.ts`
- `src/setup/smoke.ts`
- `src/types/adapter.ts`
- `src/types/agent-place.ts`
- `src/types/agent-read.ts`

## PT38
- `src/types/agent.ts`
- `src/types/backend.ts`
- `src/types/command.ts`
- `src/types/control.ts`
- `src/types/core.ts`
- `src/types/council.ts`
- `src/types/daemon.ts`
- `src/types/doctor.ts`
- `src/types/grants.ts`
- `src/types/held-session.ts`

## PT39
- `src/types/notify.ts`
- `src/types/pipes.ts`
- `src/types/plexer.ts`
- `src/types/policy.ts`
- `src/types/process.ts`
- `src/types/question.ts`
- `src/types/queue.ts`
- `src/types/screen.ts`
- `src/types/services.ts`
- `src/types/settings.ts`

## PT40
- `src/types/store.ts`
- `src/worktrees/agent.ts`
