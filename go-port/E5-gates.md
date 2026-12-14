# E5 Gate fixes after D12

Rules: keep behaviour and output byte for byte. No `as` casts, no `any`. When you delete or rename a function, fix every caller in the package and keep imports exact. Run no checks; the lead runs them.
Go is packages/orch-go/internal, TS is packages/orch/src unless a path says otherwise.

## T1 One hud pane helper, out of the import cycle
- TS: move `hudPaneRoles` from src/backends/hud.ts to src/backends/shared-hud.ts, beside resolveHudPane and isHudPaneActive (shared-hud.ts already has the PaneHudProvider type it uses). src/backends/herdr/hud.ts and src/backends/orca/hud.ts import it from ../shared-hud.ts. Remove it and any import it alone used from hud.ts. herdr/hud.ts, orca/hud.ts and hud.ts form an import cycle today; after this none of the two plexer huds imports backends/hud.ts.
- Go: port it as `HudPaneRoles` in internal/backends/shared-hud.go, the Go pair of shared-hud.ts: it returns the two pane roles (pane handle and hud-active) for a plexer, as the Go herdr and orca huds build them now. Go herdr/hud.go and orca/hud.go use it in place of building the two themselves.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T2 Go ports of the new command helpers
Parity requires every exported TS function of a paired module to have a Go func of the same name in the paired Go file.
- internal/commands/registry.go (pair of src/commands/registry.ts): move `ParseFlagsOnly` from internal/commands/subcommands.go into registry.go and rename it `ParseCommandWithoutPositionals` (same signature); fix every caller. Add `func ParseCommandJson(name string, args []string) (cli.Invocation, bool, error)` (ParseCommand, then whether --json is set) and `func FirstPositional(invocation cli.Invocation) (string, error)` (the first positional, else the invocation's usage error, as TS firstPositional). Use ParseCommandJson and FirstPositional in the Go ports of the TS verbs that now use them: host and space (parseCommandJson), lease adopt and close abort (parseCommandJson, firstPositional), wherever the Go port does the same steps by hand.
- internal/commands/lifecycle/index.go (pair of src/commands/lifecycle/index.ts): split RequireLifecycleTargets as TS did: `LifecycleCall(ctx, services, verb, args)` returns the invocation, the caller, the targets, all, json, steal and the agent flags, refusing with the usage error when neither --all nor a target is given; RequireLifecycleTargets calls it and keeps its "you own no agents" refusal for --all. The Go reload verb (internal/commands/lifecycle/reload.go) uses LifecycleCall in place of its own parse, caller lookup, targets and usage check.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T3 Parity tests for the three data modules
Each new data module needs a parity script that imports it, run by a Go test in its Go package.
- packages/orch/scripts/parity/settings/registry.ts: import SETTINGS_HELP from ../../../src/settings/help.ts and add `call("settingsHelp", () => Object.entries(SETTINGS_HELP))` to the printed calls. internal/settings/registry_test.go (the test that reads scripts/parity/settings/registry.ts): add `case "settingsHelp":` comparing with parity.Same against the Go help list (internal/settings/help.go settingHelps) as a [][2]string of key and help text, in order.
- packages/orch/scripts/parity/council/prompt.ts: import CHECKS from ../../../src/council/checks.ts and add `call("checks", () => CHECKS)`. internal/council/prompt_test.go: add `case "checks":` comparing with parity.Same against councilChecks as a slice of {"id": ..., "test": ...} maps, in order.
- packages/orch/scripts/parity/daemon/server/spawn/tab-label.ts: import TAB_FIRST_WORDS and TAB_SECOND_WORDS from the new src/daemon/server/spawn/tab-words.ts and add `call("tabWords", () => ({ first: TAB_FIRST_WORDS, second: TAB_SECOND_WORDS }))`. internal/daemon/server/spawn/project/tab-label_test.go: add `case "tabWords":` comparing with parity.Same against `map[string][]string{"first": TabFirstWords, "second": TabSecondWords}`.
Read how parity.Same and the existing cases compare before you write each case.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".
