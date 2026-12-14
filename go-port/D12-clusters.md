# D12 Clusters: the remaining duplicate pairs, one cluster per task

Rules for every task:
- Each listed pair is the same code written twice. Go pairs come from packages/orch-go/tools/dupes: two function bodies sharing a run of 50 tokens, with local names and literals ignored. TS groups come from fallow. When your task is done, none of your listed pairs or groups may still share that run.
- Fix it with one deep module: write the shared code once, in the lower of the packages involved, name it for what it computes, and make every copy call it. Delete the copies. Never silence the gate: no ignore entries, no baseline edits, no splitting one copy into odd pieces just to dodge the token count.
- A command or help table that only lists data inside a Go function becomes a package-level `var` (the Go gate reads function bodies only). Package-level vars may reference each other; Go orders their init.
- Keep behaviour, messages and output byte for byte.
- When you delete or rename a function, grep the whole package (and packages/orch-go/internal for exported names) for every caller and fix each one. Keep imports exact: remove an import you emptied, add one you need. You cannot compile; this is the one check you own.
- Go and TS: no `as` casts, no `any`, no back-compat aliases.
- Run no checks at all: no go vet, go test, go build, gofmt, tsc, oxlint, lint, typecheck or test run. The lead runs every check after the wave lands.
- Paths below: Go under packages/orch-go/, TS under packages/orch/ unless the path already starts with packages/.

## T1 Store rows
Go, packages/orch-go/internal/store and store/registration:
- In agent-view.go, beside queryRecord, add:
  ```go
  // agentRecord reads the one row of table that agentID holds, narrowed by where (appended after `WHERE agent_id = ?`, may be ""), through scan and convert; nil when it holds none.
  func agentRecord[T, R any](ctx context.Context, q queryer, table, columns, where, agentID string, scan func(func(dest ...any) error) (T, error), convert func(T) (R, error)) (*R, error) {
  	return queryRecord(ctx, q, "SELECT "+columns+" FROM "+table+" WHERE agent_id = ?"+where, []any{agentID}, scan, convert)
  }

  // scanInto is a scan for a T whose columns fields names, in select order.
  func scanInto[T any](fields func(row *T) []any) func(scan func(dest ...any) error) (T, error) {
  	return func(scan func(dest ...any) error) (T, error) {
  		var row T
  		err := scan(fields(&row)...)
  		return row, err
  	}
  }
  ```
- Rewrite ProjectOf, originOf, openLocationOf, CurrentHandle, CurrentSpace, CurrentTuning (where " AND until IS NULL"), PendingQuestion (table "questions", where " AND answered_at IS NULL ORDER BY asked_at ASC, id ASC LIMIT 1"), SelectAgentStatus (table "agent_status", where " LIMIT 1") as one `return agentRecord(...)` each, with a convert func that returns the value the function built before. Where the old converter returns a pointer (questionRow, statusRecord), dereference it inside the convert func.
- agentByIDIn, hostByID, QuestionByID: one `return queryRecord(...)` each. hostByID's convert func keeps its unknown-os error. Delete the stray second `if err != nil` block in agentByIDIn.
- doctor-rows.go OpenEnvironmentRows and OpenOrphanRows: replace the inline scanners with scanInto.
- host-rows.go OpenHostLink, CloseHostLink, CloseOrphanedHostLinks: run through Store.WithTransaction (registration already uses it) in place of the hand-written BeginTx / defer rollback / Commit.
- task-rows.go: add `func (s *Store) execOne(ctx context.Context, statement string, args []any, refusal string) error` (exec, RowsAffected, `errors.New(refusal)` unless exactly 1) and `func (s *Store) changeUnrunnable(ctx context.Context, statement string, args ...any) error` (load the unrunnable ids, refuse "task is not unrunnable" when none, append the ids, run statement+placeholders(len(ids))+")" through execOne). RescopeTask and DeleteUnrunnableTask call changeUnrunnable (DeleteUnrunnableTask returns `err == nil, err`); UpdateTask and SettleAttempt end with execOne.
- connection.go Open and open.go OpenReadOnly: one `openSQLite(ctx context.Context, path string, busyTimeout time.Duration, extra url.Values) (*sql.DB, error)` builds the file URL with the foreign_keys and busy_timeout pragmas plus extra, opens, pings, closes on a failed ping, and wraps errors as `open store %s: %w`. Each caller passes its own extra (mode=ro; _txlock=immediate) and keeps the rest of its setup.
- registration/spawn-registration.go RegisterHostedAgent and writeSpawnedAgent: one function builds the spawnRow from the input and inserts it; both call it.
TS, packages/orch/src/store: task-rows.ts gets the same changeUnrunnable/execOne pair; agent-rows.ts, interval-rows.ts and daemon/server/doctor/declared-vs-reality.ts share one helper for each listed group.
Go pairs:
```
internal/store/agent-rows.go:Store.ProjectOf L513-514 = internal/store/interval-rows.go:Store.CurrentHandle L343-344
internal/store/agent-rows.go:Store.ProjectOf L513-514 = internal/store/interval-rows.go:Store.CurrentSpace L352-353
internal/store/agent-rows.go:Store.ProjectOf L513-514 = internal/store/interval-rows.go:Store.CurrentTuning L361-362
internal/store/agent-rows.go:agentByIDIn L79-79 = internal/store/interval-rows.go:openLocationOf L103-103
internal/store/agent-rows.go:hostByID L780-781 = internal/store/agent-rows.go:originOf L448-449
internal/store/agent-rows.go:hostByID L780-781 = internal/store/interval-rows.go:openLocationOf L102-103
internal/store/agent-rows.go:originOf L448-449 = internal/store/interval-rows.go:openLocationOf L102-103
internal/store/connection.go:Open L117-117 = internal/store/open.go:OpenReadOnly L41-41
internal/store/doctor-rows.go:Store.OpenEnvironmentRows L35-35 = internal/store/doctor-rows.go:Store.OpenOrphanRows L49-49
internal/store/host-rows.go:Store.CloseHostLink L165-166 = internal/store/host-rows.go:Store.OpenHostLink L135-136
internal/store/interval-rows.go:Store.CurrentHandle L343-344 = internal/store/interval-rows.go:Store.CurrentSpace L352-353
internal/store/interval-rows.go:Store.CurrentHandle L343-344 = internal/store/interval-rows.go:Store.CurrentTuning L361-362
internal/store/interval-rows.go:Store.CurrentSpace L352-353 = internal/store/interval-rows.go:Store.CurrentTuning L361-362
internal/store/question-rows.go:Store.PendingQuestion L104-105 = internal/store/question-rows.go:Store.QuestionByID L95-96
internal/store/question-rows.go:Store.PendingQuestion L104-105 = internal/store/status-rows.go:Store.SelectAgentStatus L12-13
internal/store/question-rows.go:Store.QuestionByID L95-96 = internal/store/status-rows.go:Store.SelectAgentStatus L12-13
internal/store/registration/spawn-registration.go:RegisterHostedAgent L56-57 = internal/store/registration/spawn-registration.go:writeSpawnedAgent L113-114
internal/store/task-rows.go:Store.DeleteUnrunnableTask L165-166 = internal/store/task-rows.go:Store.RescopeTask L138-139
internal/store/task-rows.go:Store.RescopeTask L142-142 = internal/store/task-rows.go:Store.SettleAttempt L209-209
internal/store/task-rows.go:Store.RescopeTask L142-142 = internal/store/task-rows.go:Store.UpdateTask L113-113
internal/store/task-rows.go:Store.SettleAttempt L209-209 = internal/store/task-rows.go:Store.UpdateTask L113-113
```
TS groups:
```
packages/orch/src/store/task-rows.ts:99-102 + packages/orch/src/store/task-rows.ts:107-110
packages/orch/src/daemon/server/doctor/declared-vs-reality.ts:76-79 + packages/orch/src/store/agent-rows.ts:228-230
packages/orch/src/store/agent-rows.ts:242-244 + packages/orch/src/store/interval-rows.ts:175-178
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T2 Doctor checks
Go, packages/orch-go/internal/daemon/server/doctor:
- Add doctor/verdict.go:
  ```go
  // check names one doctor check.
  type check struct{ id, label string }

  // skip is the check skipped, for detail.
  func (c check) skip(detail string) types.CheckResult

  // verdict is ok with okDetail when findings is empty, else warn with the findings joined by "\n    ".
  func (c check) verdict(findings []string, okDetail string) types.CheckResult
  ```
  Convert CheckProvenanceDepth, CheckUnclaimedAgents, CheckDeclaredVsReality, and every other check in the package that builds the same skip/ok/warn results, to declare `c := check{"<id>", "<label>"}` and return through it.
- Move PostWebhook from daemon/server/events.go to a new internal/notify/webhook.go as notify.PostWebhook (same body, applies the timeout only when > 0). events.go and notifier-options.go call notify.PostWebhook; leave handlers/machine.go to the handlers task. Delete doctor/notify.go notifyPost; its Fetch is notify.PostWebhook.
- The listed presence.go, settings-file.go and backends.go pairs: one helper each inside doctor.
- commands/clean.go CmdClean and commands/doctor.go CmdDoctor: the shared block becomes one function in package commands; both call it.
TS: commands/clean.ts and commands/doctor.ts, the same shared block, one function both call.
Go pairs:
```
internal/commands/clean.go:CmdClean L151-155 = internal/commands/doctor.go:CmdDoctor L115-119
internal/daemon/server/doctor/backends.go:BackendCapabilitiesVerdict L79-81 = internal/daemon/server/doctor/backends.go:BackendVersionsVerdict L182-184
internal/daemon/server/doctor/declared-vs-reality.go:CheckDeclaredVsReality L229-230 = internal/daemon/server/doctor/provenance-depth.go:CheckProvenanceDepth L32-33
internal/daemon/server/doctor/declared-vs-reality.go:CheckDeclaredVsReality L229-230 = internal/daemon/server/doctor/unclaimed-agents.go:CheckUnclaimedAgents L29-30
internal/daemon/server/doctor/notify.go:notifyPost L36-41 = internal/daemon/server/events.go:PostWebhook L150-155
internal/daemon/server/doctor/presence.go:CheckDeadAgents L166-168 = internal/daemon/server/doctor/presence.go:CheckUnscopedTasks L115-117
internal/daemon/server/doctor/provenance-depth.go:CheckProvenanceDepth L14-34 = internal/daemon/server/doctor/unclaimed-agents.go:CheckUnclaimedAgents L15-31
internal/daemon/server/doctor/settings-file.go:CheckOrchDirLocation L143-143 = internal/daemon/server/doctor/settings-file.go:CheckSpawnLimits L35-35
internal/daemon/server/doctor/settings-file.go:CheckWorktreeGitignore L169-170 = internal/daemon/server/doctor/settings-file.go:CheckWorktreeProvider L153-154
```
TS groups:
```
packages/orch/src/commands/clean.ts:78-82 + packages/orch/src/commands/doctor.ts:51-55
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T3 Command registry and parsing
Go, packages/orch-go/internal/commands and internal/cli:
- registry.go: every `func xxxCommands() []orchd.CommandSpec` that only returns a table becomes `var xxxCommands = inSection(...)`. Fix each caller (drop the `()`).
- cli/parse.go findFlag and commands/registry.go CommandSpec: one lookup in package cli that both use.
- commands/daemon.go AskDaemon and CallDaemon: one shared body; the other is a call to it.
- commands/self.go JsNumber and protocol/wire/routes.go queryValue: keep the one in wire; JsNumber calls it, or delete JsNumber and fix its callers.
Go pairs:
```
internal/cli/parse.go:findFlag L22-24 = internal/commands/registry.go:CommandSpec L482-484
internal/commands/daemon.go:AskDaemon L175-183 = internal/commands/daemon.go:CallDaemon L147-155
internal/commands/registry.go:agentCommands L293-295 = internal/commands/registry.go:tabCommands L352-354
internal/commands/registry.go:collectCommands L201-202 = internal/commands/registry.go:observeCommands L161-162
internal/commands/registry.go:maintenanceCommands L382-383 = internal/commands/registry.go:queueCommands L227-229
internal/commands/registry.go:maintenanceCommands L383-384 = internal/commands/registry.go:reviewCommands L245-246
internal/commands/registry.go:maintenanceCommands L373-382 = internal/commands/registry.go:tabCommands L355-359
internal/commands/registry.go:queueCommands L227-228 = internal/commands/registry.go:tabCommands L358-359
internal/commands/self.go:JsNumber L31-37 = internal/protocol/wire/routes.go:queryValue L189-195
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T4 Command verbs
Go, packages/orch-go/internal/commands/verbs and commands/index/setup.go. Leave verbs/results.go CmdResult alone; another task owns it.
- panes.go CmdFocus, CmdKeys, CmdZoom, CmdPeek and results.go CmdTail: one helper per shared block.
- settings.go addNotifyEntry and removeNotifyEntry, and index/setup.go configureNotifiers: one notify-entry edit helper in verbs that setup calls.
- settings.go clearThinkingOverride and setThinking: one function for the shared write.
- space.go createSpace and renameSpace: one helper.
- status/options.go ParseStatusOptions and verbs/events.go ParseEventsOptions: the shared parse step becomes one function in package cli, and both call it.
- events.go readStates vs presence/store.go spawnerIDs, and events.go streamEvents vs panes.go listPanes: one helper each, in the lower package.
Go pairs:
```
internal/commands/status/options.go:ParseStatusOptions L345-348 = internal/commands/verbs/events.go:ParseEventsOptions L405-408
internal/commands/index/setup.go:configureNotifiers L456-459 = internal/commands/verbs/settings.go:addNotifyEntry L792-796
internal/commands/verbs/events.go:readStates L376-377 = internal/presence/store.go:spawnerIDs L148-149
internal/commands/verbs/events.go:streamEvents L167-167 = internal/commands/verbs/panes.go:listPanes L138-138
internal/commands/verbs/panes.go:CmdFocus L561-563 = internal/commands/verbs/panes.go:CmdZoom L602-608
internal/commands/verbs/panes.go:CmdKeys L267-269 = internal/commands/verbs/panes.go:CmdZoom L613-615
internal/commands/verbs/panes.go:CmdPeek L286-291 = internal/commands/verbs/results.go:CmdTail L458-463
internal/commands/verbs/settings.go:addNotifyEntry L825-827 = internal/commands/verbs/settings.go:removeNotifyEntry L868-870
internal/commands/verbs/settings.go:clearThinkingOverride L1378-1389 = internal/commands/verbs/settings.go:setThinking L1435-1452
internal/commands/verbs/space.go:createSpace L76-76 = internal/commands/verbs/space.go:renameSpace L88-88
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T5 Lifecycle commands and council
Go, packages/orch-go/internal/commands: lifecycle/reload.go, lifecycle/reset.go, lifecycle/close/close.go, lifecycle/index.go, lease.go, index/council.go, index/review.go, control/control.go, spawn/index/index.go.
- index/council.go message, round and sendRound: one function that builds and sends a round's request; message and round call it.
- CmdCouncil and CmdReview: one shared step.
- reload.go relaunch, reset.go ClearSession and CmdNew: one helper for the shared call.
- The other listed pairs: one helper each.
TS, packages/orch/src/commands: council.ts (the same message/round shape), lifecycle/index.ts + lifecycle/reload.ts, lease.ts + lifecycle/close.ts, host.ts + space.ts: one helper per group.
Go pairs:
```
internal/commands/control/control.go:heldTargets L211-211 = internal/commands/lifecycle/index.go:OwnedAgentKeys L99-99
internal/commands/index/council.go:CmdCouncil L432-435 = internal/commands/index/review.go:CmdReview L25-28
internal/commands/index/council.go:message L206-208 = internal/commands/index/council.go:round L189-191
internal/commands/index/council.go:message L219-219 = internal/commands/index/council.go:sendRound L71-71
internal/commands/lease.go:CmdReap L227-227 = internal/commands/lease.go:reapInteractive L194-194
internal/commands/lifecycle/close/close.go:CmdAbort L205-206 = internal/commands/lifecycle/index.go:CmdWait L51-52
internal/commands/lifecycle/reload.go:relaunch L54-56 = internal/commands/lifecycle/reset.go:ClearSession L30-32
internal/commands/lifecycle/reload.go:relaunch L55-56 = internal/commands/lifecycle/reset.go:CmdNew L116-117
internal/commands/lifecycle/reset.go:ClearSession L31-32 = internal/commands/lifecycle/reset.go:CmdNew L116-117
internal/commands/spawn/index/index.go:CmdTile L208-209 = internal/commands/spawn/index/index.go:executeSpawn L82-83
```
TS groups:
```
packages/orch/src/commands/council.ts:39-43 + packages/orch/src/commands/council.ts:93-97
packages/orch/src/commands/lifecycle/index.ts:60-63 + packages/orch/src/commands/lifecycle/reload.ts:64-69
packages/orch/src/commands/lease.ts:37-41 + packages/orch/src/commands/lifecycle/close.ts:118-122
packages/orch/src/commands/host.ts:250-254 + packages/orch/src/commands/space.ts:71-75
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T6 Daemon handlers
Go, packages/orch-go/internal/daemon/server/handlers plus the one far side each pair names. Leave handlers/lifecycle.go AskLinkedHosts, handlers/fleet.go FleetSnapshot, handlers/review.go ReviewsOf and handlers/lease.go leaseLogFields alone; other tasks own them.
- relaunch.go relaunchInPlace and restartHere; restart-form.go RestartPipes and SwitchForm; queue.go CancelQueued and EditQueued; lifecycle.go ClearSession and SetModel; write.go Dispatch and Message with lease.go Rename; grant-linked.go DecideGrantAnywhere and approveLinked: one helper per pair inside handlers.
- grant-linked.go guardHere: call server.GuardOf and delete guardHere.
- host.go hostSettingsOf: export the hosts/link one as HostSettingsOf, call it, and delete the handlers copy.
- machine.go: call notify.PostWebhook in place of server.PostWebhook (the doctor task moves it to internal/notify/webhook.go, same signature).
- machine.go currentInstall: use settings.InstallSettingsOf, or the part of it that is the same, and delete the copy.
- pane.go destinationGroup: call the shared part of tabs.ResolveTabFor; pane.go placementBesides: call the shared part of backends.NextTilePlacement. Edit only the handlers side unless the shared part must be exported.
TS, packages/orch/src/daemon/server/handlers: the grant.ts and relaunch.ts groups, one helper each.
Go pairs:
```
internal/backends/tiling.go:NextTilePlacement L22-22 = internal/daemon/server/handlers/pane.go:placementBesides L222-222
internal/daemon/server/guard.go:GuardOf L17-19 = internal/daemon/server/handlers/grant-linked.go:guardHere L78-80
internal/daemon/server/handlers/grant-linked.go:DecideGrantAnywhere L204-204 = internal/daemon/server/handlers/grant-linked.go:approveLinked L151-151
internal/daemon/server/handlers/host.go:hostSettingsOf L206-207 = internal/hosts/link/link.go:hostSettingsOf L1016-1017
internal/daemon/server/handlers/lease.go:Rename L549-549 = internal/daemon/server/handlers/write.go:Dispatch L558-558
internal/daemon/server/handlers/lease.go:Rename L549-549 = internal/daemon/server/handlers/write.go:Message L691-691
internal/daemon/server/handlers/lifecycle.go:ClearSession L473-474 = internal/daemon/server/handlers/lifecycle.go:SetModel L355-356
internal/daemon/server/handlers/machine.go:currentInstall L217-228 = internal/settings/manager.go:InstallSettingsOf L275-304
internal/daemon/server/handlers/pane.go:destinationGroup L155-156 = internal/daemon/server/tabs/tabs.go:ResolveTabFor L84-85
internal/daemon/server/handlers/queue.go:CancelQueued L51-53 = internal/daemon/server/handlers/queue.go:EditQueued L63-65
internal/daemon/server/handlers/relaunch.go:relaunchInPlace L305-310 = internal/daemon/server/handlers/relaunch.go:restartHere L481-486
internal/daemon/server/handlers/restart-form.go:RestartPipes L164-168 = internal/daemon/server/handlers/restart-form.go:SwitchForm L261-265
internal/daemon/server/handlers/write.go:Dispatch L558-558 = internal/daemon/server/handlers/write.go:Message L691-691
```
TS groups:
```
packages/orch/src/daemon/server/handlers/grant.ts:93-96 + packages/orch/src/daemon/server/handlers/grant.ts:101-104
packages/orch/src/daemon/server/handlers/relaunch.ts:140-142 + packages/orch/src/daemon/server/handlers/relaunch.ts:224-227
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T7 Backends (Go)
Go, packages/orch-go/internal/backends (herdr, orca, tmux, registry). This is one cluster on purpose; work through it pair by pair.
- herdr herdrJSON and orca jsonOf: one function in package backends.
- herdr and orca reportGoneHandle: one in package backends.
- GroupHome.Create and GroupLayout.Read across herdr/orca/tmux, the NewXBackend constructors, and Spawn: put the shared part in package backends (or types) and call it.
- orca Focus/Rename and the List pair; tmux placeInGroup/placeInNewWindow; orca cli read/mutation; herdr/orca CreateCli and cli reads: one helper each.
- registry erased.go placementInventoryRole.List and registry.go registered.Inventory: one function.
- Do not touch backends/tiling.go NextTilePlacement; the handlers task may call it.
Go pairs:
```
internal/backends/herdr/cli.go:CreateHerdrCli L79-79 = internal/backends/orca/cli.go:CreateOrcaCli L103-103
internal/backends/herdr/cli.go:cli.herdr L96-96 = internal/backends/orca/cli.go:cli.read L155-155
internal/backends/herdr/index.go:HerdrBackend.tabLayoutOf L1077-1079 = internal/backends/herdr/index.go:herdrGroupLayout.Read L612-614
internal/backends/herdr/index.go:NewHerdrBackend L706-708 = internal/backends/tmux/index.go:NewTmuxBackend L90-92
internal/backends/herdr/index.go:herdrGroupHome.Create L509-510 = internal/backends/tmux/index.go:tmuxGroupHome.Create L634-635
internal/backends/herdr/index.go:herdrGroupLayout.Read L610-612 = internal/backends/tmux/index.go:tmuxGroupLayout.Read L705-707
internal/backends/herdr/index.go:herdrJSON L186-187 = internal/backends/orca/index.go:jsonOf L381-382
internal/backends/herdr/index.go:paneEnvFlags L198-199 = internal/backends/tmux/index.go:tmuxEnvArgs L827-828
internal/backends/herdr/index.go:reportGoneHandle L76-77 = internal/backends/orca/index.go:reportGoneHandle L463-464
internal/backends/orca/cli.go:cli.mutation L176-176 = internal/backends/orca/cli.go:cli.read L155-155
internal/backends/orca/index.go:NewOrcaBackend L116-119 = internal/backends/tmux/index.go:NewTmuxBackend L84-87
internal/backends/orca/index.go:OrcaBackend.Spawn L169-172 = internal/backends/tmux/index.go:TmuxBackend.Spawn L139-142
internal/backends/orca/index.go:orcaGroupHome.Focus L877-879 = internal/backends/orca/index.go:orcaGroupHome.Rename L857-859
internal/backends/orca/index.go:orcaGroupHome.List L805-805 = internal/backends/orca/index.go:orcaPlacementInventory.List L723-723
internal/backends/orca/index.go:orcaGroupLayout.Read L902-907 = internal/backends/tmux/index.go:tmuxGroupLayout.Read L700-705
internal/backends/registry/erased.go:placementInventoryRole.List L328-333 = internal/backends/registry/registry.go:registered.Inventory L60-65
internal/backends/tmux/index.go:TmuxBackend.placeInGroup L368-368 = internal/backends/tmux/index.go:TmuxBackend.placeInNewWindow L376-376
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T8 Protocol shapes (TS)
TS, packages/orch/src/protocol: shapes/*.ts, methods.ts, notify.ts, screen.ts.
The generated protocol document must not change by one byte: keep every field, its order, optionality, describe() text and meta() id/description exactly. Only how the zod is written changes.
- Add to shapes/text.ts:
  ```ts
  /** One arm of a kind-discriminated union: `kind` is the literal, described, then the arm's own fields. */
  export function variant<K extends string, S extends z.ZodRawShape>(kind: K, description: string, shape: S) {
    return z.object({ kind: z.literal(kind).describe(description), ...shape });
  }
  ```
  and a form for an arm with no fields (an optional shape defaulting to {} is fine if the types hold). Use it in session.ts AGENT_READ and AGENT_READING, reports.ts PROMPT_CHANGE, pane.ts PANE_ACTION and PANE_ANSWER, and every listed group of that shape.
- session.ts AGENT_READING: the four `lookup: z.discriminatedUnion("kind", [<found arm>, READ_MISSING]).describe(...)` fields share one `lookupOf(foundDescription, foundShape, description)` helper.
- The fleet.ts + spawn.ts + machine.ts, methods.ts, notify.ts and screen.ts groups: one shared shape or helper each.
- Do not touch protocol/route-table.ts or anything generated.
TS groups:
```
packages/orch/src/protocol/shapes/session.ts:70-74 + packages/orch/src/protocol/shapes/session.ts:81-85 + packages/orch/src/protocol/shapes/session.ts:92-96 + packages/orch/src/protocol/shapes/session.ts:103-107
packages/orch/src/protocol/shapes/pane.ts:43-45 + packages/orch/src/protocol/shapes/reports.ts:9-11 + packages/orch/src/protocol/shapes/session.ts:52-56
packages/orch/src/protocol/shapes/fleet.ts:219-223 + packages/orch/src/protocol/shapes/fleet.ts:229-240 + packages/orch/src/protocol/shapes/spawn.ts:64-76
packages/orch/src/protocol/shapes/session.ts:76-85 + packages/orch/src/protocol/shapes/session.ts:98-107
packages/orch/src/protocol/shapes/reports.ts:9-11 + packages/orch/src/protocol/shapes/session.ts:52-56
packages/orch/src/protocol/methods.ts:72-75 + packages/orch/src/protocol/methods.ts:76-77
packages/orch/src/protocol/notify.ts:57-62 + packages/orch/src/protocol/notify.ts:70-75
packages/orch/src/protocol/shapes/reports.ts:6-8 + packages/orch/src/protocol/shapes/session.ts:48-51
packages/orch/src/protocol/methods.ts:79-84 + packages/orch/src/protocol/methods.ts:95-99
packages/orch/src/protocol/shapes/fleet.ts:229-240 + packages/orch/src/protocol/shapes/spawn.ts:64-76
packages/orch/src/protocol/shapes/fleet.ts:79-82 + packages/orch/src/protocol/shapes/machine.ts:59-62
packages/orch/src/protocol/methods.ts:412-412 + packages/orch/src/protocol/shapes/spawn.ts:112-115
packages/orch/src/protocol/shapes/fleet.ts:304-307 + packages/orch/src/protocol/shapes/fleet.ts:309-312
packages/orch/src/protocol/screen.ts:14-17 + packages/orch/src/protocol/screen.ts:18-21
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T9 Daemon server, spawn, council, entities
Go, packages/orch-go/internal/daemon/server (spawn/, council/ except sendToEach, status-report.go, work-loop.go, events.go, held.go, question-waiters.go, wake.go, rpc.go, peer-view.go, launch/setup.go), internal/entities, internal/agent/drive-state.go, internal/worktrees/git.go, and the handlers functions FleetSnapshot (fleet.go), ReviewsOf (review.go) and leaseLogFields (lease.go).
- spawn/index SpawnAgents and executeHeadlessSpawn share LiveFleetOf + AssertSpawnPolicy: one admission step both call; the other index.go pairs one helper each.
- leaseLogFields and spawnLogFields: one function in the lower package.
- admission LiveFleetOf, entities LifecycleResolutionFor and review.go ReviewsOf: one function in entities.
- FleetSnapshot, PeerView, agent/drive-state.go FleetLeaseFacts and entities BuildEntities: one function in entities.
- events.go PublishFromOrchd and PublishRelayed: one emit-closure builder.
- launch/setup.go copyTree and worktrees/git.go copyPath: one function in a package both may import.
- council.go CouncilMessage and CouncilRound; held.go Snapshot and Text; question-waiters NextQuestionChange and wake Next; rpc.go awaitPushesRequest and watchRequest; status-report AcceptResultReport and AcceptStatusReport; work-loop settleClaimedTasks and settleError; entities ResolveAgentView and directEntity: one helper each.
- Do not touch council.go sendToEach; another task owns it.
Go pairs:
```
internal/agent/drive-state.go:FleetLeaseFacts L72-73 = internal/daemon/server/peer-view.go:PeerView L67-68
internal/daemon/server/council/council.go:CouncilMessage L524-525 = internal/daemon/server/council/council.go:CouncilRound L414-415
internal/daemon/server/events.go:PublishFromOrchd L173-181 = internal/daemon/server/events.go:PublishRelayed L190-198
internal/daemon/server/held.go:PtyHold.Snapshot L189-190 = internal/daemon/server/held.go:PtyHold.Text L199-200
internal/daemon/server/launch/setup.go:copyTree L109-116 = internal/worktrees/git.go:copyPath L116-123
internal/daemon/server/peer-view.go:PeerView L19-21 = internal/entities/inventory.go:BuildEntities L328-330
internal/daemon/server/question-waiters.go:QuestionWaiters.NextQuestionChange L49-50 = internal/daemon/server/wake.go:WakeSignal.Next L32-33
internal/daemon/server/rpc.go:rpcServer.awaitPushesRequest L785-785 = internal/daemon/server/rpc.go:rpcServer.watchRequest L661-661
internal/daemon/server/spawn/admission/admission.go:LiveFleetOf L40-45 = internal/entities/lifecycle.go:LifecycleResolutionFor L225-230
internal/daemon/server/spawn/index/index.go:SpawnAgents L835-835 = internal/daemon/server/spawn/index/index.go:executeHeadlessSpawn L340-340
internal/daemon/server/spawn/index/index.go:executeHeadlessSpawn L353-355 = internal/daemon/server/spawn/index/index.go:spawnPartition L955-957
internal/daemon/server/spawn/index/index.go:launchPrepared L632-632 = internal/daemon/server/spawn/index/index.go:placeRemainingAgents L565-565
internal/daemon/server/spawn/index/index.go:tabLayout L1032-1032 = internal/daemon/server/spawn/viewers.go:LiveTabLabelsOf L336-336
internal/daemon/server/status-report.go:AcceptResultReport L393-394 = internal/daemon/server/status-report.go:AcceptStatusReport L205-206
internal/daemon/server/work-loop.go:settleClaimedTasks L440-444 = internal/daemon/server/work-loop.go:settleError L545-551
internal/entities/lifecycle.go:ResolveAgentView L47-48 = internal/entities/lifecycle.go:directEntity L87-88
internal/daemon/server/handlers/fleet.go:FleetSnapshot L39-41 = internal/entities/inventory.go:BuildEntities L336-339
internal/daemon/server/handlers/lease.go:leaseLogFields L57-58 = internal/daemon/server/spawn/index/index.go:spawnLogFields L71-72
internal/daemon/server/handlers/review.go:ReviewsOf L168-168 = internal/daemon/server/spawn/admission/admission.go:LiveFleetOf L45-45
internal/daemon/server/handlers/review.go:ReviewsOf L168-170 = internal/entities/lifecycle.go:LifecycleResolutionFor L230-232
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T10 Concurrent fan-out
Go. Add to packages/orch-go/internal/util/util.go:
  ```go
  // Concurrently runs run over every item at once and returns each result and error at its item's index.
  func Concurrently[T, R any](items []T, run func(index int, item T) (R, error)) ([]R, []error)
  ```
  (one goroutine per item, a WaitGroup.) Rewrite the fan-out loops in commands/verbs/results.go CmdResult, daemon/server/handlers/lifecycle.go AskLinkedHosts, daemon/server/council/council.go sendToEach and daemon/server/session-agents.go EndSessionAgents to call it, and fold the results after it returns, keeping each one's output order and messages.
Go pairs:
```
internal/commands/verbs/results.go:CmdResult L202-202 = internal/daemon/server/handlers/lifecycle.go:AskLinkedHosts L822-822
internal/commands/verbs/results.go:CmdResult L201-201 = internal/daemon/server/session-agents.go:EndSessionAgents L132-132
internal/daemon/server/council/council.go:sendToEach L120-120 = internal/daemon/server/handlers/lifecycle.go:AskLinkedHosts L821-821
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T11 Go leftovers
Go, the packages the pairs below name (agent, apigen, daemon/client, extensions/codex, hosts, log, queue, schema, settings, setup, shared). Leave hosts/link/link.go hostSettingsOf alone; the handlers task exports it.
- agent/tools.go newQuestionID: call the shared part of shared.MintAgentId.
- extensions/codex parseRecords: use shared.VisitJsonlValues; transcriptResult shares its record loop.
- settings/append-system.go parsePromptEntries: use the shared part of shared.ContentText.
- setup/io.go: add `optionFrame(phase tui.Phase, message string, options []PromptOption, line func(i int, option PromptOption) string) string` (title, a bar before each line, the line, a newline, the end bar) and `checkedValues(options []PromptOption) []string`; PromptSelect, PromptMultiselect, PromptAutocomplete and PromptAutocompleteMultiselect use them. wizard.go SelectDefaultModel and pickFromCatalogue share one helper.
- The other listed pairs: one helper each, in the lower package.
Go pairs:
```
internal/agent/harness-bridge.go:HashExtensionFile L29-29 = internal/daemon/client/process.go:ComputeCodeHash L346-346
internal/agent/peer-tools.go:RegisterPeerTools L151-151 = internal/agent/peers.go:SendPeerMessage L326-326
internal/agent/peers.go:livePeers L69-69 = internal/agent/peers.go:liveSpawnerPeer L127-127
internal/agent/read.go:ReadAgentTail L248-249 = internal/agent/read.go:readAgentSession L293-294
internal/agent/tools.go:newQuestionID L456-458 = internal/shared/agent-id.go:MintAgentId L18-20
internal/apigen/method-types.go:WireFiles L29-32 = internal/apigen/settings-types.go:SettingsTypes L30-33
internal/apigen/routes.go:fieldsByMethod L54-54 = internal/apigen/unions.go:unionsSource L48-48
internal/apigen/store.go:StoreFiles L35-35 = internal/hosts/link/link.go:parseResult L476-476
internal/daemon/client/rpc.go:RpcCall L125-126 = internal/hosts/link/link.go:parseResult L475-476
internal/daemon/client/rpc.go:subscriptionFields L153-155 = internal/log/log.go:Fields L164-166
internal/daemon/client/socket.go:sleepWithin L237-238 = internal/setup/smoke/smoke.go:sleepFor L123-124
internal/extensions/codex/events.go:parseRecords L53-54 = internal/extensions/codex/events.go:transcriptResult L185-186
internal/extensions/codex/events.go:parseRecords L54-54 = internal/shared/transcript.go:VisitJsonlValues L77-77
internal/hosts/identity.go:darwinMachineID L48-48 = internal/hosts/identity.go:windowsMachineID L36-36
internal/hosts/link/link.go:screenSource.Input L587-587 = internal/hosts/link/link.go:screenSource.Resize L603-603
internal/queue/queue.go:AddTasks L304-304 = internal/setup/composition/composition.go:ResolveProviderSet L71-71
internal/schema/issue.go:writeIssue L145-147 = internal/schema/issue.go:writeIssues L117-119
internal/schema/validate.go:Load L80-80 = internal/schema/validate.go:New L102-102
internal/settings/append-system.go:parsePromptEntries L128-128 = internal/shared/transcript.go:ContentText L19-19
internal/settings/defects.go:readSettingsText L44-45 = internal/settings/project.go:readProjectFile L179-180
internal/settings/project.go:ParseProjectSettingsText L113-113 = internal/settings/read.go:ParseSettingsText L143-143
internal/settings/shell/edit.go:visibleSettingsIndices L195-198 = internal/settings/shell/state.go:viewEntries L264-267
internal/settings/shell/save.go:commitEditorValue L36-37 = internal/settings/shell/state.go:CancelEdit L479-480
internal/settings/write.go:WriteSettingsAllowedModels L159-160 = internal/settings/write.go:WriteSettingsPreferredModels L166-167
internal/setup/io.go:defaultPrompter.PromptAutocomplete L462-464 = internal/setup/io.go:defaultPrompter.PromptAutocompleteMultiselect L486-488
internal/setup/io.go:defaultPrompter.PromptAutocompleteMultiselect L479-479 = internal/setup/io.go:defaultPrompter.PromptMultiselect L357-357
internal/setup/io.go:defaultPrompter.PromptMultiselect L384-386 = internal/setup/io.go:defaultPrompter.PromptSelect L336-338
internal/setup/wizard.go:SelectDefaultModel L70-74 = internal/setup/wizard.go:pickFromCatalogue L136-140
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T12 TS data modules
TS and Go. A data table is not code; each moves into its own data module.
- packages/orch/src/settings/registry.ts: move the HELP record, its doc comment and the imports only it uses (FORM_IDS, term) to a new packages/orch/src/settings/help.ts as `export const SETTINGS_HELP`; registry.ts imports it. Mirror in Go: move the help map in packages/orch-go/internal/settings/registry.go to a new packages/orch-go/internal/settings/help.go under the same Go name.
- packages/orch/src/daemon/server/spawn/tab-label.ts: move TAB_FIRST_WORDS and TAB_SECOND_WORDS to a new spawn/tab-words.ts; every importer imports them from tab-words.ts (no re-export). Mirror in Go: the two lists move to a tab-words.go beside the Go tab-label file.
- packages/orch/src/council/prompt.ts: move CHECKS, its doc comment and its Check type when only it uses it, to a new council/checks.ts. Mirror in Go: checks.go beside the Go council prompt file.
- packages/orch/test-git/worktree.gittest.ts: each of the two listed pairs of blocks becomes one local helper.
TS groups:
```
packages/orch/src/daemon/server/spawn/tab-label.ts:8-12 + packages/orch/src/daemon/server/spawn/tab-label.ts:16-20 + packages/orch/src/protocol/methods.ts:553-556 + packages/orch/src/settings/registry.ts:209-230 + packages/orch/src/settings/registry.ts:231-252 + packages/orch/src/settings/registry.ts:288-332
packages/orch/src/settings/registry.ts:209-256 + packages/orch/src/settings/registry.ts:288-336
packages/orch/src/settings/registry.ts:209-235 + packages/orch/src/settings/registry.ts:288-314 + packages/orch/src/settings/registry.ts:315-341
packages/orch/src/daemon/server/spawn/tab-label.ts:7-13 + packages/orch/src/daemon/server/spawn/tab-label.ts:15-21
packages/orch/test-git/worktree.gittest.ts:82-88 + packages/orch/test-git/worktree.gittest.ts:91-97
packages/orch/test-git/worktree.gittest.ts:105-110 + packages/orch/test-git/worktree.gittest.ts:113-118
packages/orch/src/council/prompt.ts:82-88 + packages/orch/src/council/prompt.ts:89-95
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T13 Adapters (Go) and backend TS groups
Go, packages/orch-go/internal/adapters and daemon/server/governance.go; TS, packages/orch/src.
- adapters: claude.go Declared, pi.go Declared and codex.go CodexAdapterValue share one constructor; claude.go HeadlessCmd and interactiveArgv share one argv builder; DiagnoseClaudeHooks and DiagnoseClaudeShim share one helper; claude.go deleteField and daemon/server/governance.go withoutActor become one function in internal/util that both call.
TS: backends/herdr/hud.ts + orca/hud.ts, herdr/index.ts + orca/index.ts, adapters/codex.ts + adapters/opencode.ts, acp/link.ts + adapters/opencode-session.ts: one shared module per group.
Go pairs:
```
internal/adapters/claude.go:ClaudeAdapter.Declared L842-843 = internal/adapters/pi.go:PiAdapter.Declared L610-610
internal/adapters/claude.go:ClaudeAdapter.HeadlessCmd L930-932 = internal/adapters/claude.go:ClaudeAdapter.interactiveArgv L894-896
internal/adapters/claude.go:DiagnoseClaudeHooks L684-685 = internal/adapters/claude.go:DiagnoseClaudeShim L631-632
internal/adapters/claude.go:deleteField L229-231 = internal/daemon/server/governance.go:withoutActor L104-106
internal/adapters/codex.go:CodexAdapterValue L36-36 = internal/adapters/pi.go:PiAdapter.Declared L610-610
```
TS groups:
```
packages/orch/src/backends/herdr/hud.ts:64-97 + packages/orch/src/backends/orca/hud.ts:25-38
packages/orch/src/acp/link.ts:101-108 + packages/orch/src/adapters/opencode-session.ts:330-337
packages/orch/src/backends/herdr/index.ts:184-189 + packages/orch/src/backends/orca/index.ts:166-171
packages/orch/src/adapters/codex.ts:132-141 + packages/orch/src/adapters/opencode.ts:76-86
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T14 Backends, the pairs T7 left
Go, packages/orch-go/internal/backends and internal/types. Keep everything T7 already changed.
- types/backend.go: add `func Role[R any](role R) *R { return &role }` (doc: "Role is a role value as a backend's accessor hands it out."). In herdr/index.go, orca/index.go and tmux/index.go delete every role field of the backend struct and its line in NewHerdrBackend / NewOrcaBackend / NewTmuxBackend; each accessor builds its role on the spot, e.g. `func (b *TmuxBackend) Screen() *types.ScreenRole[tmuxHandle] { return types.Role[types.ScreenRole[tmuxHandle]](tmuxScreen{tmux: b}) }`. Roles built from a call (backends.ShellProcessRole(b.readForeground), presence.CreateBackendCaptureRole(...)) are built in their accessor the same way. Accessors that return nil stay.
- types/backend.go LayoutOf: `place` becomes `func(index int, item Item) (Handle, BackendRect)`; LayoutOf builds the BackendPlacement. Add `func NonEmptyLayout[Handle BackendHandle, Item any](group string, items []Item, empty string, place func(index int, item Item) (Handle, BackendRect)) (BackendGroupLayout[Handle], error)` that fails with `fmt.Errorf("%s %s", empty, group)` when items is empty, else LayoutOf. tmux Read ("no panes on window") and orca Read ("no terminals on tab") return through it. herdr gives its pane rect type a method returning types.BackendRect, used by both herdr call sites. registry/erased.go: its place func returns `placement.Handle, placement.Rect` (converted to the erased handle as it does now).
- process.go, beside LaunchCommand: `func LaunchIn(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (command, cwd string, err error)`: LaunchCommand, then opts.Cwd or os.Getwd(). orca and tmux Spawn call it.
- shared-cli.go: replace ReportGoneHandle with
  ```go
  // GoneHandle runs deliver and reports its failure as the agent gone when the plexer's error, read by code, carries one of the gone codes; any other failure is returned as it is.
  func GoneHandle[E error](deliver func() error, handle, plexer string, gone map[string]struct{}, code func(E) *string) error
  ```
  (errors.As into a `var target E`; message `plexer + " reports " + code`, through control.NewAgentGoneError). herdr and orca reportGoneHandle become one call each; fix herdr/index_test.go TestReportGoneHandleBecomesAgentGone if it calls the deleted helper.
- shared-cli.go: `func RunPlexer(ctx context.Context, executor PlexerExecutor, binary, label string, args []string, ms int, policy types.RetryPolicy) (string, error)` runs the executor with PlexerExecOptions(ms) and turns a failure into `errors.New(BuildCommandFailure(label, args, ToolErrorDetail(ToolErrorRecord(err))))`. herdr cli.herdr calls it; orca gets `func (c *cli) run(args []string, ms int, policy types.RetryPolicy) (json.RawMessage, error)` = RunPlexer(withJSON(args)) + envelope, used by read and mutation.
- herdr GroupHome.Create and tmux GroupHome.Create: `func LabelArgs(flag string, label *string) []string` in package backends (nil for a nil or empty label); both append it.
Go pairs:
```
internal/backends/herdr/cli.go:cli.herdr L92-92 = internal/backends/orca/cli.go:cli.read L151-151
internal/backends/herdr/index.go:HerdrBackend.tabLayoutOf L1057-1059 = internal/backends/herdr/index.go:herdrGroupLayout.Read L592-594
internal/backends/herdr/index.go:NewHerdrBackend L686-688 = internal/backends/tmux/index.go:NewTmuxBackend L88-90
internal/backends/herdr/index.go:herdrGroupHome.Create L489-490 = internal/backends/tmux/index.go:tmuxGroupHome.Create L634-635
internal/backends/herdr/index.go:herdrGroupLayout.Read L590-592 = internal/backends/tmux/index.go:tmuxGroupLayout.Read L705-707
internal/backends/herdr/index.go:reportGoneHandle L70-72 = internal/backends/orca/index.go:reportGoneHandle L456-458
internal/backends/orca/cli.go:cli.mutation L172-172 = internal/backends/orca/cli.go:cli.read L151-151
internal/backends/orca/index.go:NewOrcaBackend L116-119 = internal/backends/tmux/index.go:NewTmuxBackend L82-85
internal/backends/orca/index.go:OrcaBackend.Spawn L169-172 = internal/backends/tmux/index.go:TmuxBackend.Spawn L137-140
internal/backends/orca/index.go:orcaGroupLayout.Read L900-905 = internal/backends/tmux/index.go:tmuxGroupLayout.Read L700-705
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T15 Agent, apigen, client and link leftovers
Go, packages/orch-go/internal.
- agent/peers.go livePeers and liveSpawnerPeer: one `peerOf(item <the view's peer type>) types.Peer` builds the types.Peer both loops build; both call it.
- agent/peer-tools.go RegisterPeerTools (the message tool) and agent/peers.go SendPeerMessage: the tool calls SendPeerMessage in place of resolving and sending itself.
- agent/read.go ReadAgentTail and readAgentSession: the shared `adapter := subject.adapter; if subject.transcript == "harness" && (adapter == nil || adapter.SessionView == nil) ...` step becomes one method on the subject type both call.
- apigen: add `func readDocument(path string) (schema.Document, error)` (os.ReadFile then schema.Decode, using whatever type Decode returns); WireFiles, SettingsTypes and StoreFiles call it. routes.go fieldsByMethod and unions.go unionsSource decode the same components document: one named struct type for it, used by both.
- protocol/wire: add `func DecodeResult[T any](method string, raw json.RawMessage) (T, error)` that runs DaemonResult(method, raw, Protocol()) and decodes the checked value into T the way hosts/link/link.go parseResult does now. link.go parseResult and daemon/client/rpc.go RpcCall call it; delete parseResult if it becomes a pass-through.
- daemon/client/rpc.go subscriptionFields: delete it and call log.Fields.
Go pairs:
```
internal/agent/peer-tools.go:RegisterPeerTools L151-151 = internal/agent/peers.go:SendPeerMessage L326-326
internal/agent/peers.go:livePeers L69-69 = internal/agent/peers.go:liveSpawnerPeer L127-127
internal/agent/read.go:ReadAgentTail L248-249 = internal/agent/read.go:readAgentSession L293-294
internal/apigen/method-types.go:WireFiles L29-32 = internal/apigen/settings-types.go:SettingsTypes L30-33
internal/apigen/routes.go:fieldsByMethod L54-54 = internal/apigen/unions.go:unionsSource L48-48
internal/apigen/store.go:StoreFiles L35-35 = internal/hosts/link/link.go:parseResult L476-476
internal/daemon/client/rpc.go:RpcCall L125-126 = internal/hosts/link/link.go:parseResult L475-476
internal/daemon/client/rpc.go:subscriptionFields L153-155 = internal/log/log.go:Fields L164-166
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T16 Command leftovers
Go, packages/orch-go/internal/commands.
- commands: add `type Subcommands map[string]func(ctx context.Context, services types.Services, invocation cli.Invocation) error` and `func RunSubcommand(ctx context.Context, services types.Services, invocation cli.Invocation, table Subcommands) error` (runs table[invocation.Command.Name], else the usage error the switch's default gives now). index/council.go CmdCouncil and index/review.go CmdReview parse their invocation and hand their switch arms to it as a table.
- index/council.go message and sendRound: after sendCouncilRequest both print the result as JSON or one line per delivery; one helper takes the result value, its deliveries slice and asJSON, and both call it.
- verbs/settings.go addNotifyEntry and index/setup.go configureNotifiers: one `NotifierFields(choice) []types.NotifierConfigField` (in the package the choice type lives in, or verbs) builds the field list from choice.RequiredFields; both call it.
- status/options.go ParseStatusOptions and verbs/events.go ParseEventsOptions: if the doctor task added a Go helper for "parse a command that takes no positional" (grep CmdClean in commands/clean.go), both call it; else add `func ParseFlagsOnly(name string, args []string) (cli.Invocation, cli.Flags, error)` in package commands (ParseCommand then cli.NoPositionals, with cli.Flags being what NoPositionals returns) and both call it.
- verbs/panes.go: add `func paneInvocation(verb string, args []string) (cli.Invocation, paneOptions, error)` (parseVerbInvocation then readPaneOptions, with the types those return); CmdFocus, CmdZoom, CmdKeys, CmdPeek and every other pane verb doing that pair call it. verbs/results.go CmdTail: `sessionInvocation(verb, args)` the same way for parseVerbInvocation + requireSessionTarget, used by every verb doing that pair.
- verbs/settings.go clearThinkingOverride and setThinking: the shared read of the current by-harness thinking map becomes one helper both call.
Go pairs:
```
internal/commands/index/council.go:CmdCouncil L444-447 = internal/commands/index/review.go:CmdReview L25-28
internal/commands/index/council.go:message L227-227 = internal/commands/index/council.go:sendRound L75-75
internal/commands/index/setup.go:configureNotifiers L456-459 = internal/commands/verbs/settings.go:addNotifyEntry L792-796
internal/commands/status/options.go:ParseStatusOptions L345-347 = internal/commands/verbs/events.go:ParseEventsOptions L393-395
internal/commands/verbs/panes.go:CmdFocus L563-563 = internal/commands/verbs/panes.go:CmdZoom L606-606
internal/commands/verbs/panes.go:CmdKeys L270-272 = internal/commands/verbs/panes.go:CmdZoom L612-614
internal/commands/verbs/panes.go:CmdPeek L287-292 = internal/commands/verbs/results.go:CmdTail L458-463
internal/commands/verbs/settings.go:clearThinkingOverride L1392-1394 = internal/commands/verbs/settings.go:setThinking L1443-1445
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T17 Settings, setup, schema and queue leftovers
Go, packages/orch-go/internal.
- setup/io.go: add `optionFrame(phase tui.Phase, message string, options []PromptOption, line func(i int, option PromptOption) string) string` (title, then for each option the bar, its line and a newline, then the end bar) and `checkedValues(options []PromptOption) []string` (the Value of every option checkedByDefault). PromptSelect and PromptMultiselect build their frames with optionFrame; PromptMultiselect and PromptAutocompleteMultiselect take their initial values from checkedValues. PromptAutocomplete and PromptAutocompleteMultiselect share one `autocompleteRender(message, options, maxItems, multi)` that returns the render func both pass.
- setup/wizard.go SelectDefaultModel and pickFromCatalogue: one helper for the shared pick step.
- settings: defects.go readSettingsText and project.go readProjectFile share one read helper; project.go ParseProjectSettingsText and read.go ParseSettingsText share their parse step; shell/edit.go visibleSettingsIndices and shell/state.go viewEntries share one filter; shell/save.go commitEditorValue and shell/state.go CancelEdit share one reset of the editor state; write.go WriteSettingsAllowedModels and WriteSettingsPreferredModels become one `writeModelPatterns(key string, ...)` both call.
- settings/append-system.go parsePromptEntries: use shared.ContentText or the part of it that is the same.
- schema/issue.go writeIssue and writeIssues: writeIssues calls writeIssue for each issue. schema/validate.go Load and New: Load reads the file and calls New.
- queue/queue.go AddTasks and setup/composition/composition.go ResolveProviderSet: one helper in the lower package.
Go pairs:
```
internal/queue/queue.go:AddTasks L304-304 = internal/setup/composition/composition.go:ResolveProviderSet L71-71
internal/schema/issue.go:writeIssue L145-147 = internal/schema/issue.go:writeIssues L117-119
internal/schema/validate.go:Load L80-80 = internal/schema/validate.go:New L102-102
internal/settings/append-system.go:parsePromptEntries L128-128 = internal/shared/transcript.go:ContentText L19-19
internal/settings/defects.go:readSettingsText L44-45 = internal/settings/project.go:readProjectFile L179-180
internal/settings/project.go:ParseProjectSettingsText L113-113 = internal/settings/read.go:ParseSettingsText L143-143
internal/settings/shell/edit.go:visibleSettingsIndices L195-198 = internal/settings/shell/state.go:viewEntries L264-267
internal/settings/shell/save.go:commitEditorValue L36-37 = internal/settings/shell/state.go:CancelEdit L479-480
internal/settings/write.go:WriteSettingsAllowedModels L159-160 = internal/settings/write.go:WriteSettingsPreferredModels L166-167
internal/setup/io.go:defaultPrompter.PromptAutocomplete L462-464 = internal/setup/io.go:defaultPrompter.PromptAutocompleteMultiselect L486-488
internal/setup/io.go:defaultPrompter.PromptAutocompleteMultiselect L479-479 = internal/setup/io.go:defaultPrompter.PromptMultiselect L357-357
internal/setup/io.go:defaultPrompter.PromptMultiselect L384-386 = internal/setup/io.go:defaultPrompter.PromptSelect L336-338
internal/setup/wizard.go:SelectDefaultModel L70-74 = internal/setup/wizard.go:pickFromCatalogue L136-140
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T18 Store and doctor leftovers
Go, packages/orch-go/internal.
- store/interval-rows.go CurrentHandle, CurrentSpace, CurrentTuning: each convert func is a plain struct conversion, which Go allows across struct tags: `func(row AgentHandlesRow) (HandleRow, error) { return HandleRow(row), nil }`, likewise AgentSpaceRow(row) and TuningRow(row).
- daemon/server/doctor: provenance-depth.go and unclaimed-agents.go both skip without settings, then read s.LiveAgents. Add `func (c check) overLiveAgents(ctx context.Context, s *store.Store, settings *types.OrchSettings, unset, okDetail string, findings func(rows []<LiveAgents row type>) []string) (types.CheckResult, error)` and make both checks one call each.
- settings-file.go CheckWorktreeProvider and CheckWorktreeGitignore: one `configuredWorktreeProvider(getenv, configured, runner)` returns the provider both build; add `func (c check) fail(detail string) types.CheckResult` to verdict.go and use it where a check builds CheckStatusFail by hand.
- backends.go BackendCapabilitiesVerdict and BackendVersionsVerdict: the shared tail (reasons from fails then warns, backendVerdictStatus, detail) becomes one function both return through.
Go pairs:
```
internal/daemon/server/doctor/backends.go:BackendCapabilitiesVerdict L79-81 = internal/daemon/server/doctor/backends.go:BackendVersionsVerdict L187-189
internal/daemon/server/doctor/provenance-depth.go:CheckProvenanceDepth L13-14 = internal/daemon/server/doctor/unclaimed-agents.go:CheckUnclaimedAgents L14-15
internal/daemon/server/doctor/settings-file.go:CheckWorktreeGitignore L169-173 = internal/daemon/server/doctor/settings-file.go:CheckWorktreeProvider L152-156
internal/store/interval-rows.go:Store.CurrentHandle L337-338 = internal/store/interval-rows.go:Store.CurrentSpace L344-345
internal/store/interval-rows.go:Store.CurrentHandle L337-338 = internal/store/interval-rows.go:Store.CurrentTuning L351-352
internal/store/interval-rows.go:Store.CurrentSpace L344-345 = internal/store/interval-rows.go:Store.CurrentTuning L351-352
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T19 TS leftovers, part A
TS, packages/orch/src. Each group below still clones; the edit for each is given.
- commands/council.ts sendRound (L37) and message (L94): add above sendRound
  ```ts
  /** Print a council send: the whole answer as JSON, or one line per delivery. True when it printed JSON. */
  function printSent(sent: { readonly deliveries: readonly CouncilDelivery[] }, json: boolean, action: "dispatch" | "message"): boolean
  ```
  (CouncilDelivery = the element type of ResultOf<"council-round">["deliveries"], as a local type alias; action typed as writeDelivery's action field if that type is narrower or wider.) Body: when json, write `JSON.stringify(sent) + "\n"` and return true; else writeDelivery each delivery as now with the given action and return false. sendRound: `if (printSent(sent, json, "dispatch")) return;`. message: `if (printSent(sent, invocation.flags.has("--json"), "message")) return;`.
- backends/hud.ts: add `export function hudPaneRoles(plexer: <the type resolveHudPane takes>)` returning `{ paneHandle: (id, orchDir) => resolveHudPane(id, orchDir, plexer), hudActive: (id, orchDir) => isHudPaneActive(id, orchDir, plexer) }` with the parameter types those two fields have now. herdr/hud.ts createHerdrHud and orca/hud.ts createOrcaHud spread `...hudPaneRoles("herdr")` / `...hudPaneRoles("orca")` in place of the two fields.
- daemon/server/handlers/relaunch.ts relaunchInPlace (L147) and the restart path (L228): add `async function planPlacedRelaunch(state, agent, recorded, request)` that returns `{ ...await planRelaunch(state, agent, recorded, request), opts: placeRestartOpts(state, agent, { adapter, view, launch, relaunch }) }` (typed from those two functions' return types). Both sites destructure `{ adapter, relaunch, view, launch, argv, command, opts }` from it and drop their own placeRestartOpts call.
- shared/closed-link.ts: add
  ```ts
  /** A link's push: refuses on a closed link, then hands each delivery to its action's handler. */
  export function pushByAction(closed: () => boolean, protocol: string, reportError: (error: unknown) => void, on: { readonly [A in BridgeMessage["action"]]: (delivery: BridgeDelivery, message: Extract<BridgeMessage, { action: A }>) => void }): (delivery: BridgeDelivery) => void
  ```
  (BridgeMessage = BridgeDelivery["message"]; `closed` becomes a getter because each link flips it later.) acp/link.ts and adapters/opencode-session.ts build `push: pushByAction(() => closed, "ACP" / "opencode", reportError, { abort: () => {}, dispatch: ..., message: ..., answer: ..., model: ... })` with each switch arm's body moved into its handler unchanged. If reportClosedLink has no other caller, delete it. If the mapped type will not narrow without a cast, write one explicit handler type per action instead; never a cast.
- adapters/resume-argv.ts: add `export function resumeBy(adapter: { interactiveArgv(opts: SpawnOpts): readonly string[] }, selector: string): { readonly argv: (opts: SpawnOpts, sessionId: string) => readonly string[] }` that returns `{ argv: (opts, sessionId) => resumeArgv((o) => adapter.interactiveArgv(o), opts, selector, sessionId) }`. codex.ts: `readonly resume = resumeBy(this, "resume");` opencode.ts: `readonly resume = resumeBy(this, "--session");`. Every other adapter whose resume has that shape uses it too.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T20 TS leftovers, part B
TS, packages/orch.
- src/protocol/methods.ts: add above the methods table `function onHost<S extends z.ZodRawShape>(hostDescription: string, shape: S)` returning `GOVERNANCE.extend({ host: hostName(hostDescription, true, false), ...shape })`. "settings-write", "skills-install" and "prompt-entries" use it with their host description and the rest of their fields in the same order. Add `const PROJECT_NAME = z.string().min(1);` and use `PROJECT_NAME.optional()` / `PROJECT_NAME.nullable()` for each `project` field in that block. The generated protocol must not change by one byte.
- src/protocol/shapes/fleet.ts FLEET_CAPACITY: add `function capped(usedDescription: string, capDescription: string)` returning `{ used: z.number().describe(usedDescription), cap: z.number().nullable().describe(capDescription) }`; `spaces` items spread `...capped(...)` after name, and `total` spreads it after host, with the same texts.
- src/commands/lifecycle/index.ts: split requireLifecycleTargets: `export async function lifecycleCall(services: DaemonClient, verb: string, args: readonly string[])` returns `{ invocation, self, targets, all, json, steal, selection }` and throws the usage error when `!all && !targets.length`; requireLifecycleTargets calls it and keeps its `die` for `--all` with no agents. src/commands/lifecycle/reload.ts cmdReload uses lifecycleCall in place of its own parse, whoAmI, lifecycleTargets and usage check, keeping its comment about --all.
- src/commands/lease.ts cmdAdopt and src/commands/lifecycle/close.ts cmdAbort: start with `const { invocation, json } = parseCommandJson("<verb>", args); const { flags, positional } = invocation;` (parseCommandJson is in commands/registry.ts).
- test-git/worktree.gittest.ts: add `function worktreeOf(repo: string)` returning `createAgentWorktree({ provider, config: CONFIG }, repo, "alpha").worktree` and `function holds(worktree: <its type>, ...path: string[]): boolean` returning `existsSync(join(worktree.path, ...path))`; use them in every test of the file that has that shape.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T21 Server leftovers
Go, packages/orch-go/internal. Every edit is designed; type each one.
- presence/store.go: rename the unexported `presenceList` to exported `PresenceList` (fix its callers). In entities/inventory.go BuildEntities, handlers/fleet.go FleetSnapshot, spawn/admission/admission.go LiveFleetOf, entities/lifecycle.go LifecycleResolutionFor and handlers/review.go ReviewsOf, replace `LoadPresence` plus the loop that copies the map into a slice with one `PresenceList(ctx, db)` call. Where the code still needs the map by key, keep LoadPresence there.
- store: add in store (agent-view.go) `func ViewsByID(views []orchd.AgentView) map[string]orchd.AgentView`. daemon/server/peer-view.go PeerView and entities/inventory.go BuildEntities build their views map with it.
- shared/drive-state.go: add `func ViewLookup(views map[string]orchd.AgentView) func(agentID string) (*orchd.AgentView, error)` returning the closure both agent/drive-state.go FleetLeaseFacts and daemon/server/peer-view.go PeerView write inline as `ViewOf` now (copy the body exactly from FleetLeaseFacts). Both set `ViewOf: shared.ViewLookup(views)`.
- daemon/server/events.go: PublishFromOrchd and PublishRelayed become one-line calls to `func publishAs(state *DaemonState, event types.NotifyEvent, deliver func(emit func(types.NotifyEvent), sinks []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.InstallSettingsManager, logger types.Logger))` (deliver is EmitAndNotify or deliverEvent; use the real parameter types of those two).
- daemon/server/rpc.go watchRequest and awaitPushesRequest: add `func (s *rpcServer) replayPlace(w <writer type>, state <state type>, request <request type>) (<place type>, bool)` that runs s.shared.replayBuffer.Place(s.ctx) and, on error, answers HANDLER_ERROR as both do now and returns false. Both call it.
- daemon/server/work-loop.go settleClaimedTasks and settleError: add `func settleAndReport(ctx context.Context, db <db type>, install types.InstallSettings, taskID string, logger types.Logger, record func() (<settled type>, error)) (<settled type>, error)` (record, then DeliverTaskResult); both call it with RecordTaskDone / RecordTaskFailure in the closure.
- Copying a tree: add `internal/util/copy.go` with `func CopyTree(source, destination string) error`, the body of worktrees/git.go copyPath with the directory made by `os.MkdirAll(destination, info.Mode().Perm())`. Delete daemon/server/launch/setup.go copyTree and worktrees/git.go copyPath; their callers call util.CopyTree.
- daemon/server/council/council.go CouncilRound and CouncilMessage: the shared opening (open the council by name and cwd, and whatever check follows that both do) becomes one helper both call.
Go pairs:
```
internal/agent/drive-state.go:FleetLeaseFacts L72-73 = internal/daemon/server/peer-view.go:PeerView L67-68
internal/daemon/server/council/council.go:CouncilMessage L513-514 = internal/daemon/server/council/council.go:CouncilRound L403-404
internal/daemon/server/events.go:PublishFromOrchd L162-163 = internal/daemon/server/events.go:PublishRelayed L171-172
internal/daemon/server/handlers/fleet.go:FleetSnapshot L39-41 = internal/entities/inventory.go:BuildEntities L336-339
internal/daemon/server/handlers/review.go:ReviewsOf L168-168 = internal/daemon/server/spawn/admission/admission.go:LiveFleetOf L45-45
internal/daemon/server/handlers/review.go:ReviewsOf L168-170 = internal/entities/lifecycle.go:LifecycleResolutionFor L230-232
internal/daemon/server/launch/setup.go:copyTree L109-116 = internal/worktrees/git.go:copyPath L116-123
internal/daemon/server/peer-view.go:PeerView L19-21 = internal/entities/inventory.go:BuildEntities L328-330
internal/daemon/server/rpc.go:rpcServer.awaitPushesRequest L785-785 = internal/daemon/server/rpc.go:rpcServer.watchRequest L661-661
internal/daemon/server/spawn/admission/admission.go:LiveFleetOf L40-45 = internal/entities/lifecycle.go:LifecycleResolutionFor L225-230
internal/daemon/server/work-loop.go:settleClaimedTasks L440-444 = internal/daemon/server/work-loop.go:settleError L545-551
internal/entities/lifecycle.go:ResolveAgentView L47-48 = internal/entities/lifecycle.go:directEntity L87-88
```
(The last pair: ResolveAgentView and directEntity share a lookup step; make it one helper.)
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T22 Handler leftovers
Go, packages/orch-go/internal/daemon/server/handlers (and spawn/index/index.go spawnLogFields only). Every edit is designed; type each one.
- handlers/lease.go leaseLogFields and spawn/index/index.go spawnLogFields: delete both; callers pass a map[string]any to log.Fields (internal/log).
- Driving on another host: add in handlers `func driveThere(ctx context.Context, state *server.DaemonState, hostLink *link.HostLink, set func(drive *orchd.PeerDrive) error) (<DriveOnHost's result type>, error)` (declare a PeerDrive, run set, then DriveOnHost). lease.go Rename, write.go Dispatch and write.go Message call it with `func(d *orchd.PeerDrive) error { return d.FromPeerDriveN(...) }`.
- handlers/lifecycle.go SetModel and ClearSession: add `func governLifecycle(ctx context.Context, state *server.DaemonState, target string, caller, actor, actorSpace, operator, steal, crossSpace <the types lifecycleGovernance takes>) error` (lifecycleGovernance then GovernWrite with an empty LogContext); both call it.
- handlers/relaunch.go relaunchInPlace and restartHere: the shared run after planRelaunch (the restart opts both build from the plan) becomes one `planPlacedRelaunch` returning the plan and those opts, as the TS side does in relaunch.ts; both call it.
- handlers/restart-form.go SwitchForm and spawn/index/index.go spawnIntoNewTab: make the shared run one helper in the lower package, or, if it is only two unrelated error checks in a row, merge the two calls on the SwitchForm side into one helper that reads the view and what follows it.
- handlers/grant-linked.go approveLinked and DecideGrantAnywhere: add `func decideOnHost(ctx context.Context, state *server.DaemonState, linked <linked type>, decided map[string]any) error` (state.Hosts.Link, then link.Call "peer-grant" with id and decided); both call it.
- handlers/pane.go destinationGroup and tabs/tabs.go ResolveTabFor; pane.go placementBesides and backends/tiling.go NextTilePlacement: in each pair the handlers side calls the other side's shared part, exported if it has to be.
Go pairs:
```
internal/backends/tiling.go:NextTilePlacement L22-22 = internal/daemon/server/handlers/pane.go:placementBesides L222-222
internal/daemon/server/handlers/grant-linked.go:DecideGrantAnywhere L194-194 = internal/daemon/server/handlers/grant-linked.go:approveLinked L141-141
internal/daemon/server/handlers/lease.go:Rename L549-549 = internal/daemon/server/handlers/write.go:Dispatch L562-562
internal/daemon/server/handlers/lease.go:Rename L549-549 = internal/daemon/server/handlers/write.go:Message L695-695
internal/daemon/server/handlers/lease.go:leaseLogFields L57-58 = internal/daemon/server/spawn/index/index.go:spawnLogFields L71-72
internal/daemon/server/handlers/lifecycle.go:ClearSession L476-477 = internal/daemon/server/handlers/lifecycle.go:SetModel L358-359
internal/daemon/server/handlers/pane.go:destinationGroup L155-156 = internal/daemon/server/tabs/tabs.go:ResolveTabFor L84-85
internal/daemon/server/handlers/relaunch.go:relaunchInPlace L313-314 = internal/daemon/server/handlers/relaunch.go:restartHere L480-481
internal/daemon/server/handlers/restart-form.go:SwitchForm L266-267 = internal/daemon/server/spawn/index/index.go:spawnIntoNewTab L771-772
internal/daemon/server/handlers/write.go:Dispatch L562-562 = internal/daemon/server/handlers/write.go:Message L695-695
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T23 Spawn index leftovers
Go, packages/orch-go/internal/daemon/server/spawn (index/index.go, viewers.go). Leave spawnLogFields and spawnIntoNewTab to T22. Every edit is designed; type each one.
- index.go: add `func admit(ctx context.Context, db *store.Store, settingsFile <type>, space <type>, count int64, callerID string) (admission.LiveFleet, error)`: LiveFleetOf, then AssertSpawnPolicy. executeHeadlessSpawn and SpawnAgents call it (SpawnAgents resolves its space before the call).
- index.go: add `func claimNames(fleet admission.LiveFleet, agents <the agents slice type>, space <type>) (<ClaimSpawnNames' result>, error)` (collect each agent's Name, then ClaimSpawnNames). executeHeadlessSpawn and spawnPartition call it.
- index.go placeRemainingAgents and launchPrepared: their failure branches (log, notes.Push, append to failures) become one helper that takes the log call, the note text and the failure text.
- spawn/viewers.go: add `func InventoryTargets(ctx context.Context, backend types.Backend[types.BackendHandle]) ([]<target type>, error)` returning the PlacementInventory list, or none when the backend has no inventory. viewers.go LiveTabLabelsOf and index.go tabLayout call it.
Go pairs:
```
internal/daemon/server/spawn/index/index.go:SpawnAgents L835-835 = internal/daemon/server/spawn/index/index.go:executeHeadlessSpawn L340-340
internal/daemon/server/spawn/index/index.go:executeHeadlessSpawn L353-355 = internal/daemon/server/spawn/index/index.go:spawnPartition L955-957
internal/daemon/server/spawn/index/index.go:launchPrepared L632-632 = internal/daemon/server/spawn/index/index.go:placeRemainingAgents L565-565
internal/daemon/server/spawn/index/index.go:tabLayout L1032-1032 = internal/daemon/server/spawn/viewers.go:LiveTabLabelsOf L336-336
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T24 Small leftovers
Go, packages/orch-go/internal. Every edit is designed; type each one.
- schema/issue.go: add `func writeList[T any](out *strings.Builder, items []T, depth int, write func(out *strings.Builder, item T, depth int))` (the `[]` for none, else `[`, a comma between, indent(depth+1) before each, `write(out, item, depth+1)`, indent(depth), `]`). writeIssues becomes `writeList(out, issues, depth, writeIssue)`; the `[][]Issue` case in writeIssue uses writeList with writeIssues.
- schema/validate.go: add `func newDocument() *Document` returning the empty Document both Load and New build; both use it.
- util: add `func MapErr[T, R any](items []T, convert func(T) (R, error)) ([]R, error)`. queue/queue.go AddTasks (the RequireTask loop) and setup/composition/composition.go ResolveProviderSet (the ValidateSetupFlag loop) call it.
- agent/peers.go: add `func resolveLivePeer(ctx context.Context, daemon types.DaemonLink, target, ownKey string, allSpaces bool, getenv func(string) string) (*types.Peer, string, error)` returning the peer, or the failure text when ResolvePeer answers a PeerResolutionError. SendPeerMessage and the orch_read tool in agent/peer-tools.go call it.
- setup/io.go PromptAutocomplete and PromptAutocompleteMultiselect: the shared render func becomes one `autocompleteRender(message string, options []PromptOption, maxItems int, multi bool)` both pass.
- daemon/server/doctor/settings-file.go CheckWorktreeProvider and CheckWorktreeGitignore: one `configuredWorktreeProvider(getenv, configured, runner)` returns the provider (or the skip result) both build.
Go pairs:
```
internal/agent/peer-tools.go:RegisterPeerTools L151-151 = internal/agent/peers.go:SendPeerMessage L330-330
internal/daemon/server/doctor/settings-file.go:CheckWorktreeGitignore L173-175 = internal/daemon/server/doctor/settings-file.go:CheckWorktreeProvider L156-158
internal/queue/queue.go:AddTasks L304-304 = internal/setup/composition/composition.go:ResolveProviderSet L71-71
internal/schema/issue.go:writeIssue L145-147 = internal/schema/issue.go:writeIssues L117-119
internal/schema/validate.go:Load L80-80 = internal/schema/validate.go:New L102-102
internal/setup/io.go:defaultPrompter.PromptAutocomplete L477-477 = internal/setup/io.go:defaultPrompter.PromptAutocompleteMultiselect L491-491
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".
