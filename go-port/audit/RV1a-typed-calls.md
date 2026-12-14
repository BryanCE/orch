# RV1a typed-call review

Compared Go generated call fields and entry points with the TypeScript calls. TypeScript keys are listed in wire/protocol spelling. All listed values and keys match unless noted. I could not inspect `git diff HEAD` with the available read-only file tools, so the former map payloads could not be independently checked; this review compares the current typed calls directly against their TypeScript twins.

| Go site | Method | TypeScript keys | Go fields | Finding |
|---|---|---|---|---|
| `internal/commands/verbs/host.go:143` | Hosts | none | none | same |
| `internal/commands/verbs/host.go:163` | HostCheck | name | Name | same |
| `internal/commands/verbs/host.go:187` | HostForget | name | Name | same |
| `internal/commands/verbs/host.go:260` | HostScan | caller, host | Caller, Host | same |
| `internal/commands/verbs/host.go:420` | HostTrust | caller, host, keys | Caller, Host, Keys | same |
| `internal/commands/verbs/host.go:436` | HostKey | host | Host | same |
| `internal/commands/verbs/host.go:465` | HostKey | host | Host | same |
| `internal/commands/verbs/settings.go:417` | CatalogueRefresh | host | Host | same |
| `internal/commands/verbs/settings.go:567` | SkillsInstall | host, store, link | Host, Store, Link | same |
| `internal/commands/verbs/settings.go:744` | NotifierProbe | host | Host | same |
| `internal/commands/verbs/settings.go:922` | PromptEntries | host, project, change | Host, Project, Change | same |
| `internal/commands/verbs/settings.go:1083` | PromptEntries | host, project, change | Host, Project, Change | same |
| `internal/commands/verbs/space.go:42` | Spaces | none | none | same |
| `internal/commands/verbs/space.go:80` | SpaceCreate | name, cwd | Name, Cwd | same |
| `internal/commands/verbs/space.go:92` | SpaceRename | target, name | Target, Name | same |
| `internal/commands/verbs/space.go:106` | SpaceDelete | target | Target | same |
| `internal/commands/verbs/space.go:119` | SpaceFocus | target | Target | same |
| `internal/commands/verbs/results.go:66` | Runs | caller, target, limit | Caller, Target, Limit | same |
| `internal/commands/verbs/results.go:259` | Questions | caller, all | Caller, All | same |
| `internal/commands/verbs/panes.go:243` | AgentPane | target, action | Target, Action | same |
| `internal/commands/verbs/panes.go:380` | Tab | action | Action | same |
| `internal/commands/verbs/models.go:55` | HarnessCatalogues | harnesses, host | Harnesses, Host | same |
| `internal/commands/verbs/events.go:236` | NotifyTest | state | State | same |
| `internal/commands/verbs/events.go:598` | Questions | caller | Caller | same |
| `internal/commands/verbs/events.go:642` | SubscribeEvents | none | none | same |
| `internal/commands/control/control.go:132` | Message | target, text | Target, Text | same |
| `internal/commands/control/control.go:144` | MailText | caller, code | Caller, Code | same |
| `internal/commands/control/control.go:238` | Message | target, text | Target, Text | same |
| `internal/commands/control/control.go:422` | AgentStatus | target | Target | same |
| `internal/commands/control/control.go:442` | SetModel | target, model | Target, Model | same |
| `internal/commands/control/control.go:478` | Dispatch | target, text, worker when not raw | fields in `params` | same |
| `internal/commands/control/control.go:514` | AdoptAgent | form, key, harnessId, backendId, handle, optional space, cwd, name, model, thinking, spawner, optional owner | fields in `params` | same |
| `internal/commands/lifecycle/close/close.go:44` | AgentClosed | key | Key | same |
| `internal/commands/lifecycle/close/close.go:123` | EndStreams | none | none | same |
| `internal/commands/lifecycle/close/close.go:155` | CloseTargets | caller, targets, all | Caller, Targets, All | same |
| `internal/commands/lifecycle/close/close.go:187` | CloseTargets | caller, targets, all | Caller, Targets, All | same |
| `internal/commands/lifecycle/close/close.go:221` | Abort | target | Target | same |
| `internal/commands/lifecycle/rename.go:48` | Rename | target, name | Target, Name | same |
| `internal/commands/lifecycle/rename.go:97` | AgentPane | target, action | Target, Action | same |
| `internal/commands/lifecycle/reload.go:64` | Lifecycle | target, request | Target, Request | same |
| `internal/commands/lifecycle/reload.go:142` | SettingsReload | none | none | same |
| `internal/commands/lifecycle/reset.go:44` | ClearSession | target | Target | same |
| `internal/commands/lifecycle/index.go:73` | AgentWait | caller, target, until, timeoutMs | Caller, Target, Until, TimeoutMs | same |

## Handoff
RESULT: done
FILES: go-port/audit/RV1a-typed-calls.md
PARITY ROWS: none
NEEDS: none
OPEN: `git diff HEAD -- <file>` unavailable via the provided read-only tools; prior map payloads were not verified
