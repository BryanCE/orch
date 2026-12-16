# Duplicates: one owner per job

The check `go run ./tools/dupes` (from packages/orch-go) lists pairs of functions that hold the same code. Each pair below must go.
The fix is "One owner": one function holds the shared code, and each place calls it. Not a fix: a changed token, a renamed
local, a reordered line or a comment that hides the copy. Prefer a small typed function in the same package (a generic function
`func f[V any](...)` with method values when only a type differs). Never change behaviour. Never edit a `*.gen.go` file. No `//nolint`.

Check your pairs: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch-go; go run ./tools/dupes -show"`
(it prints each pair left; yours must be gone and no new pair may appear in your files), then
`bash go-port/factory/programs/named-ids/errs.sh <your dirs>` must print 0 errors. Keep each file gofmt clean.

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, pairs gone, errors 0", or "blocked: <exact error>".

## D1 backend Roles
Your files: the Roles method of each backend below, and a new owner in internal/backends (the package every backend imports).
- internal/backends/headless/index.go:headlessBackend.Roles L505-515 = internal/backends/held/index.go:heldBackend.Roles L450-460
- internal/backends/headless/index.go:headlessBackend.Roles L508-515 = internal/backends/herdr/index.go:herdrBackend.Roles L1057-1064
- internal/backends/headless/index.go:headlessBackend.Roles L505-515 = internal/backends/orca/index.go:orcaBackend.Roles L797-807
- internal/backends/headless/index.go:headlessBackend.Roles L505-515 = internal/backends/registry/erased.go:registered.Roles L561-571
- internal/backends/headless/index.go:headlessBackend.Roles L505-515 = internal/backends/tmux/index.go:tmuxBackend.Roles L766-776
- internal/backends/held/index.go:heldBackend.Roles L458-460 = internal/backends/herdr/index.go:herdrBackend.Roles L1062-1064
- internal/backends/held/index.go:heldBackend.Roles L447-460 = internal/backends/orca/index.go:orcaBackend.Roles L794-807
- internal/backends/held/index.go:heldBackend.Roles L448-460 = internal/backends/registry/erased.go:registered.Roles L559-571
- internal/backends/held/index.go:heldBackend.Roles L447-460 = internal/backends/tmux/index.go:tmuxBackend.Roles L763-776
- internal/backends/herdr/index.go:herdrBackend.Roles L1057-1064 = internal/backends/orca/index.go:orcaBackend.Roles L800-807
- internal/backends/herdr/index.go:herdrBackend.Roles L1057-1064 = internal/backends/registry/erased.go:registered.Roles L564-571
- internal/backends/herdr/index.go:herdrBackend.Roles L1061-1064 = internal/backends/tmux/index.go:tmuxBackend.Roles L773-776
- internal/backends/orca/index.go:orcaBackend.Roles L795-807 = internal/backends/registry/erased.go:registered.Roles L559-571
- internal/backends/orca/index.go:orcaBackend.Roles L794-807 = internal/backends/tmux/index.go:tmuxBackend.Roles L763-776
- internal/backends/registry/erased.go:registered.Roles L559-571 = internal/backends/tmux/index.go:tmuxBackend.Roles L764-776

## D2 relay events
Your file: internal/daemon/server/host-events.go
- internal/daemon/server/host-events.go:relayAskingEvent L243-244 = internal/daemon/server/host-events.go:relayClosedEvent L269-270
- internal/daemon/server/host-events.go:relayAskingEvent L243-244 = internal/daemon/server/host-events.go:relayHarnessEvent L282-283
- internal/daemon/server/host-events.go:relayAskingEvent L243-244 = internal/daemon/server/host-events.go:relayMessageEvent L256-257
- internal/daemon/server/host-events.go:relayAskingEvent L243-244 = internal/daemon/server/host-events.go:relayTaskEvent L295-296
- internal/daemon/server/host-events.go:relayAskingEvent L243-244 = internal/daemon/server/host-events.go:relayTransitionEvent L230-231
- internal/daemon/server/host-events.go:relayClosedEvent L269-270 = internal/daemon/server/host-events.go:relayHarnessEvent L282-283
- internal/daemon/server/host-events.go:relayClosedEvent L269-270 = internal/daemon/server/host-events.go:relayMessageEvent L256-257
- internal/daemon/server/host-events.go:relayClosedEvent L269-270 = internal/daemon/server/host-events.go:relayTaskEvent L295-296
- internal/daemon/server/host-events.go:relayClosedEvent L269-270 = internal/daemon/server/host-events.go:relayTransitionEvent L230-231
- internal/daemon/server/host-events.go:relayHarnessEvent L282-283 = internal/daemon/server/host-events.go:relayMessageEvent L256-257
- internal/daemon/server/host-events.go:relayHarnessEvent L282-283 = internal/daemon/server/host-events.go:relayTaskEvent L295-296
- internal/daemon/server/host-events.go:relayHarnessEvent L282-283 = internal/daemon/server/host-events.go:relayTransitionEvent L230-231
- internal/daemon/server/host-events.go:relayMessageEvent L256-257 = internal/daemon/server/host-events.go:relayTaskEvent L295-296
- internal/daemon/server/host-events.go:relayMessageEvent L256-257 = internal/daemon/server/host-events.go:relayTransitionEvent L230-231
- internal/daemon/server/host-events.go:relayTaskEvent L295-296 = internal/daemon/server/host-events.go:relayTransitionEvent L230-231

## D3 agent view facts
Your file: internal/store/agent-view.go. Also: check:habits reports one panic above the baseline in internal/store: find the new panic( in the internal/store diff (git diff -- packages/orch-go/internal/store | grep panic) and return an error in its place.
- internal/store/agent-view.go:Store.refreshEndingFact L880-881 = internal/store/agent-view.go:Store.refreshFormFact L865-866
- internal/store/agent-view.go:Store.refreshEndingFact L880-881 = internal/store/agent-view.go:Store.refreshLeaseFact L803-804
- internal/store/agent-view.go:Store.refreshEndingFact L880-881 = internal/store/agent-view.go:Store.refreshTuningFact L850-851
- internal/store/agent-view.go:Store.refreshFormFact L865-866 = internal/store/agent-view.go:Store.refreshLeaseFact L803-804
- internal/store/agent-view.go:Store.refreshFormFact L865-866 = internal/store/agent-view.go:Store.refreshTuningFact L850-851
- internal/store/agent-view.go:Store.refreshLeaseFact L803-804 = internal/store/agent-view.go:Store.refreshTuningFact L850-851

## D4 lifecycle resolution
Your files: internal/commands/control/control.go internal/daemon/server/status-report.go internal/entities/lifecycle.go internal/daemon/server/work-loop.go internal/daemon/server/spawn/index/index.go
- internal/commands/control/control.go:resolveDispatchSettings L726-726 = internal/daemon/server/status-report.go:AcceptStatusReport L333-333
- internal/commands/control/control.go:resolveDispatchSettings L726-726 = internal/entities/lifecycle.go:LifecycleResolutionFor L248-248
- internal/daemon/server/spawn/index/index.go:SpawnAgents L949-950 = internal/daemon/server/status-report.go:AcceptPromptReport L531-532
- internal/daemon/server/spawn/index/index.go:executeHeadlessSpawn L347-349 = internal/daemon/server/spawn/index/index.go:spawnPartition L1028-1030
- internal/daemon/server/spawn/index/index.go:spawnedResult L232-233 = internal/daemon/server/status-report.go:AcceptStatusReport L329-330
- internal/daemon/server/spawn/index/index.go:spawnedResult L232-233 = internal/daemon/server/work-loop.go:runOnePass L727-728
- internal/daemon/server/spawn/index/index.go:spawnedResult L232-233 = internal/entities/lifecycle.go:LifecycleResolutionFor L227-245
- internal/daemon/server/status-report.go:AcceptStatusReport L329-331 = internal/daemon/server/work-loop.go:runOnePass L727-729
- internal/daemon/server/status-report.go:AcceptStatusReport L329-333 = internal/entities/lifecycle.go:LifecycleResolutionFor L227-248

## D5 small pairs A
Your files: internal/adapters/opencode-server.go internal/notify/webhook.go internal/agent/read.go internal/commands/status/live.go internal/commands/verbs/events.go internal/commands/verbs/settings.go
- internal/adapters/opencode-server.go:runningOpencodeServer.Call L181-182 = internal/notify/webhook.go:PostWebhook L22-23
- internal/agent/read.go:readResultReading L408-409 = internal/agent/read.go:readSessionReading L430-431
- internal/commands/status/live.go:cmdStatusLive L160-160 = internal/commands/verbs/events.go:streamEvents L261-261
- internal/commands/verbs/settings.go:linkRoots L458-458 = internal/commands/verbs/settings.go:readNotifyStates L607-607

## D6 small pairs B
Your files: internal/daemon/server/council/council.go internal/daemon/server/handlers/pane.go internal/daemon/server/orchd/orchd.go internal/daemon/server/tabs/tabs.go internal/settings/shell/edit.go internal/settings/shell/save.go
- internal/daemon/server/council/council.go:CloseCouncilNamed L616-617 = internal/daemon/server/council/council.go:ConveneCouncil L236-237
- internal/daemon/server/handlers/pane.go:PaneHere L254-254 = internal/daemon/server/handlers/pane.go:paneKeys L277-277
- internal/daemon/server/orchd/orchd.go:readAskingPresence L259-261 = internal/daemon/server/orchd/orchd.go:readTransitionPresence L250-252
- internal/daemon/server/tabs/tabs.go:runListTabs L306-307 = internal/daemon/server/tabs/tabs.go:runNewTab L319-320
- internal/settings/shell/edit.go:editFocused L370-370 = internal/settings/shell/save.go:commitPick L35-35

## D7 new pairs after the error-check fold
The dupes tool now folds each `if err != nil { return ... }` into one token, so a chain of error checks no longer matches. These pairs remain:
- internal/commands/control/control.go:CmdModel L378-381 = internal/commands/control/control.go:resolveDispatchSettings L727-730
- internal/daemon/server/spawn/index/index.go:growExistingTab L1061-1065 = internal/daemon/server/spawn/index/index.go:prepareAgents L521-525

## D8 new pairs after the error-check fold
- internal/daemon/server/handlers/review.go:ReviewsOf L181-182 = internal/daemon/server/peer-orchs.go:PeerOrchs L139-140
- internal/store/connection.go:LivePresenceHolders L200-200 = internal/store/inspect.go:InspectStoreFile L23-23
(A window is 50 tokens: read about 15 lines from each start line to see the whole shared run.)
