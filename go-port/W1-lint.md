# W1 Go lint: judgment linters, one package group per agent

Module: packages/orch-go (run every command from that directory, with `go -C packages/orch-go` or the `--dir` you start in).

## Rules for every section
- Fix ONLY these linters: errcheck, gochecknoglobals, forcetypeassert, unused, unparam, exhaustive, forbidigo. Ignore testpackage and ireturn.
- Edit only the packages your section names, plus a caller in another package when YOU change a signature.
- Never add `//nolint`. Never edit `.golangci.yml`, any `*-baseline.json`, anything under `tools/`, or any `*.gen.go`.
- errcheck: return the error to the caller (wrap with fmt.Errorf("...: %w", err)) or act on it. Only a write to an io.Writer with no reader left (a report to stdout/stderr) may be `_, _ =`.
- gochecknoglobals, by kind. NEVER a zero-argument function that only returns a literal or forwards a value: that is a getter, and the habits guard fails on it.
  - a scalar: `const`.
  - a map keyed by an enum: an exhaustive `switch` method on the enum type (or a function that takes the enum), every case named, no `default`.
  - a set of strings for membership: a predicate `isX(word string) bool` with one `switch`.
  - a table keyed by a string: a lookup `xOf(key string) (V, bool)` with one `switch` that returns false for an unknown key.
  - a table keyed by the same key as another table (for example setting help next to the settings registry): merge it into that one table's entry.
  - a list or value that belongs to one adapter or backend: a field or method of that adapter's struct.
  - a list or value with one user: inline it at that use.
  - a wrapper over generated values: delete it; callers use `orchd.<Enum>Values` directly.
- forcetypeassert: use the two-value form and return an error, or change the type so no assertion is needed.
- unused: delete the code.
- unparam: delete the parameter or result that is always the same, and fix every caller.
- exhaustive: list every missing case of the enum by name. No `default:` that hides a case.
- forbidigo (panic, recover): a function that can fail returns an error; callers handle it. Delete recover.
- No `any`, no `interface{}`, no new pointer fields, no casts.
- A write to the CLI's Stdout goes through `commands.Print(text)` (`Print(text)` inside package commands). Never `_, _ = fmt.Fprint...(Stdout, ...)`.
- Skip every global that holds mutable state (a map, a mutex, a channel registry, a swappable func). Leave it unchanged and list it as file:line in your report line. The lead designs those.
- Fix every finding before you report. Do not report while the lint command still lists a finding you may fix.

## T1 Lint fixes in internal/commands/verbs, internal/backends/headless, internal/processidentity, internal/setup/smoke, internal/grants/registry
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/commands/verbs ./internal/backends/headless ./internal/processidentity ./internal/setup/smoke ./internal/grants/registry`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/commands/verbs ./internal/backends/headless ./internal/processidentity ./internal/setup/smoke ./internal/grants/registry` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Lint fixes in internal/settings, internal/schema, internal/protocol, internal/backends/tmux, internal/hosts, cmd/apigen, internal/hosts/link
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/settings ./internal/schema ./internal/protocol ./internal/backends/tmux ./internal/hosts ./cmd/apigen ./internal/hosts/link`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/settings ./internal/schema ./internal/protocol ./internal/backends/tmux ./internal/hosts ./cmd/apigen ./internal/hosts/link` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Lint fixes in internal/daemon/server, internal/apigen, internal/extensions/claude, internal/daemon/server/orchd, internal/setup, internal/buildstamp, internal/identity/self, cmd/orch-ding, internal/js
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/daemon/server ./internal/apigen ./internal/extensions/claude ./internal/daemon/server/orchd ./internal/setup ./internal/buildstamp ./internal/identity/self ./cmd/orch-ding ./internal/js`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/daemon/server ./internal/apigen ./internal/extensions/claude ./internal/daemon/server/orchd ./internal/setup ./internal/buildstamp ./internal/identity/self ./cmd/orch-ding ./internal/js` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Lint fixes in internal/commands/index, internal/backends/orca, internal/protocol/wire, internal/orchd, internal/settings/fileschema, internal/log, internal/commands/spawn, internal/policy/placement
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/commands/index ./internal/backends/orca ./internal/protocol/wire ./internal/orchd ./internal/settings/fileschema ./internal/log ./internal/commands/spawn ./internal/policy/placement`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/commands/index ./internal/backends/orca ./internal/protocol/wire ./internal/orchd ./internal/settings/fileschema ./internal/log ./internal/commands/spawn ./internal/policy/placement` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T5 Lint fixes in internal/adapters, internal/daemon/server/doctor, internal/commands/lifecycle, internal/backends, internal/entities, internal/host, internal/pty
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/adapters ./internal/daemon/server/doctor ./internal/commands/lifecycle ./internal/backends ./internal/entities ./internal/host ./internal/pty`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/adapters ./internal/daemon/server/doctor ./internal/commands/lifecycle ./internal/backends ./internal/entities ./internal/host ./internal/pty` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T6 Lint fixes in internal/commands, internal/commands/lifecycle/close, internal/settings/shell, internal/backends/held, internal/grants, internal/agent, internal/cli, internal/policy/authority, internal/control/links, internal/queue
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/commands ./internal/commands/lifecycle/close ./internal/settings/shell ./internal/backends/held ./internal/grants ./internal/agent ./internal/cli ./internal/policy/authority ./internal/control/links ./internal/queue`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/commands ./internal/commands/lifecycle/close ./internal/settings/shell ./internal/backends/held ./internal/grants ./internal/agent ./internal/cli ./internal/policy/authority ./internal/control/links ./internal/queue` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T7 Lint fixes in internal/types, internal/daemon/client, internal/daemon/client/clienttest, internal/util, internal/daemon/server/handlers/table, internal/processplace, internal/council, internal/store/storetest
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/types ./internal/daemon/client ./internal/daemon/client/clienttest ./internal/util ./internal/daemon/server/handlers/table ./internal/processplace ./internal/council ./internal/store/storetest`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/types ./internal/daemon/client ./internal/daemon/client/clienttest ./internal/util ./internal/daemon/server/handlers/table ./internal/processplace ./internal/council ./internal/store/storetest` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T8 Lint fixes in internal/acp, internal/backends/registry, internal/daemon/server/handlers, internal/tui, internal/presence, internal/extensions/codex, internal/agentstate, internal/daemon/server/spawn/project, internal/runtime, internal/daemon/server/spawn/admission, internal/worktrees
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/acp ./internal/backends/registry ./internal/daemon/server/handlers ./internal/tui ./internal/presence ./internal/extensions/codex ./internal/agentstate ./internal/daemon/server/spawn/project ./internal/runtime ./internal/daemon/server/spawn/admission ./internal/worktrees`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/acp ./internal/backends/registry ./internal/daemon/server/handlers ./internal/tui ./internal/presence ./internal/extensions/codex ./internal/agentstate ./internal/daemon/server/spawn/project ./internal/runtime ./internal/daemon/server/spawn/admission ./internal/worktrees` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T9 Lint fixes in internal/store, internal/policy, internal/backends/herdr, internal/setup/composition, internal/notify/sinks, internal/notify, internal/extensions/omp, internal/shared/session, internal/daemon/server/spawn/index
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/store ./internal/policy ./internal/backends/herdr ./internal/setup/composition ./internal/notify/sinks ./internal/notify ./internal/extensions/omp ./internal/shared/session ./internal/daemon/server/spawn/index`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/store ./internal/policy ./internal/backends/herdr ./internal/setup/composition ./internal/notify/sinks ./internal/notify ./internal/extensions/omp ./internal/shared/session ./internal/daemon/server/spawn/index` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T10 Lint fixes in internal/commands/spawn/index, internal/commands/status, internal/shared, internal/commands/control, internal/control, internal/extensions/pi, internal/grants/garm
List the findings:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --allow-parallel-runners --enable-only errcheck,gochecknoglobals,forcetypeassert,unused,unparam,exhaustive,forbidigo ./internal/commands/spawn/index ./internal/commands/status ./internal/shared ./internal/commands/control ./internal/control ./internal/extensions/pi ./internal/grants/garm`
Fix every finding it lists, by the rules above. Run the same command again until it lists nothing.
Then run `go vet ./internal/commands/spawn/index ./internal/commands/status ./internal/shared ./internal/commands/control ./internal/control ./internal/extensions/pi ./internal/grants/garm` and fix anything it reports.
Verify: the two commands above print no finding.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

