3.no unchecked items in section | —
4.no unchecked items in section | —
5.Attach to the module they port, so their edits are held | NOT DONE | packages/orch-go/parity.tsv:574-576 (the cited store rows still have `-`)
5.Truly Go-only code (`apigen`, `internal/schema` | NOT DONE | packages/orch-go/parity.tsv:538-554,569-572 (rows remain Go-only; no holding test is identified there)
6.Claude Code's hook command: `extensions/claude/hooks.ts` | PART | packages/orch-go/parity.tsv:7 (Go hook files and command mapped); packages/orch-go/cmd/orch-claude-hook/main.go exists; parity-baseline's no-parity-test row remains at packages/orch-go/parity-baseline.json:4
6.Codex's notify command: `extensions/codex/index.ts` | PART | packages/orch-go/parity.tsv:16 (Go notify files and command mapped); packages/orch-go/cmd/orch-codex-notify/main.go exists; parity-baseline's no-parity-test row remains at packages/orch-go/parity-baseline.json:5
7.orchd harness: the TypeScript CLI tests run against the Go orchd | NOT DONE | go-port/audit/T4-js-needs.md:1 (Go CLI defaults to the TypeScript daemon); packages/orch-go/parity-baseline.json: no-parity-test entries remain
7.Verb harness: one stub orchd, compare stdout and exit code | NOT DONE | packages/orch-go/parity-baseline.json:2-3 (CLI modules remain listed without parity tests)
7.Function parity scripts and Go tests for the rest | NOT DONE | packages/orch-go/parity-baseline.json:2 (no-parity-test entries remain)
7.Run as an orch fleet, one lane per directory | NOT DONE | go-port/todo.md:129 (item remains unchecked; no execution evidence in the cited tree)
8.no unchecked items in section | —
9.The outbox's `next_attempt_at` column and `retryDelay`/`retryAt` | BRYAN | go-port/todo.md:140 (`bun db:gen` is explicitly Bryan's)
9.`docs/effect-v4.md` phase 2 maps the outbox drain | NOT DONE | go-port/todo.md:141 (phase 2 rewrite remains requested)
9.The `daemon status` protocol reports `subsystems.settingsWatch` | BRYAN | go-port/todo.md:142 (`bun run protocol` is explicitly Bryan's)
9.The ruling still wraps a bare gated command in the TypeScript `orch lock` | NOT DONE | packages/orch-go/internal/policy/command-gate.go:99-101 (still names the TypeScript CLI path)
9.The ruling matches gated text anywhere in a command | PART | packages/orch-go/internal/policy/command-gate.go:19 (command words are tokenized); packages/orch-go/internal/policy/command-gate.go:102-104 (patterns loaded); no matching implementation verified
9.A worker's verify step runs `workers.verify_commands` over the files it edited | NOT DONE | go-port/todo.md:145 (issue remains described; implementation not verified)
9.An agent that edits Go cannot compile it | NOT DONE | go-port/todo.md:146 (verify-command issue remains described; implementation not verified)
9.Two agents running `bunx tsc` at once queue on the lock | NOT DONE | go-port/todo.md:147 (lock-wait reporting issue remains described; implementation not verified)
9.While orchd is down, the Claude hook refuses every tool call | NOT DONE | go-port/todo.md:148 (hook availability issue remains described; implementation not verified)
9.After `orch-go close` of a done agent, the monitor printed `EXITED` | NOT DONE | go-port/todo.md:149 (duplicate done transition remains described; implementation not verified)
10.`build:go` in `packages/orch/package.json:32` also builds `./cmd/orchd` | NOT DONE | packages/orch/package.json:32 (build:go builds only the orch CLI); go-port/audit/T4-js-needs.md:2
10.`DaemonEntrypoint` in `internal/daemon/client/process.go:25-30` returns `dist/bin/orchd-go` | NOT DONE | packages/orch-go/internal/daemon/client/process.go:25-30 (default is sibling orchd binary; T4 confirms current Go install selects `orchd.js`)
10.Rewrite `go-port/plan.md` "Open: what a Go orch runs under" | NOT DONE | go-port/audit/T4-js-needs.md:1 (the current daemon entrypoint still selects JS; no rewritten ruling found)
10.`DefaultOwnershipDeps.Start` detaches the replacement orchd | NOT CHECKED | go-port/todo.md:158
10.First boot, Bryan's to run: a scratch `ORCH_DIR` | BRYAN | go-port/todo.md:159 (explicitly Bryan's to run)
10.The orchd harness of section 7 | NOT DONE | go-port/audit/T4-js-needs.md:1 (Go CLI still starts the TypeScript daemon)
10.The interchange test (plan, spec 7) | BRYAN | go-port/todo.md:161 (requires stopping and starting daemons; no evidence of execution)
10.`orchd.lock` holds: a second orchd of either language refuses | NOT CHECKED | go-port/todo.md:162
11.Help text: `cmd/orch/main.go:31-35` and `internal/cli/doc.go:18-25` | NOT DONE | go-port/audit/T4-js-needs.md:4 (help read from package tree, not embedded)
11.Skills: `internal/setup/skills.go:37-50,116-128` | NOT DONE | go-port/audit/T4-js-needs.md:4 (skills read and copied from package tree)
11.Package identity and version: `internal/util/util.go:133-146` | NOT DONE | go-port/audit/T4-js-needs.md:4 (package.json is read at runtime)
11.Bridge bundles: `internal/bridge-bundles/metadata.go:16-18` | NOT DONE | go-port/audit/T4-js-needs.md:5 (bundles are package assets, not embedded)
11.Hook shims: `internal/adapters/claude-hooks.go:26-34` and `codex-notify.go:20-28` | PART | packages/orch-go/parity.tsv:7,16 (Go commands are mapped); go-port/audit/T4-js-needs.md:5 (adapters still point to JavaScript shims)
11.`orch lock`: `internal/util/util.go:128-129` and `internal/policy/command-gate.go:99-101` | NOT DONE | packages/orch-go/internal/policy/command-gate.go:99-101 (still names dist/bin/orch.js)
11.`scripts/wsl-toast.ps1`: `internal/notify/sinks.go:80-104` | NOT DONE | go-port/audit/T4-js-needs.md:6 (asset resolved from package tree, not embedded)
11.Install: the only install path is `npm pack` and `npm install -g` | NOT DONE | packages/orch/package.json:42,76-77; go-port/audit/T4-js-needs.md:3
11.Parity tests start `bun` | NOT DONE | go-port/audit/T4-js-needs.md:7 (parity harness explicitly runs Bun)

Not checked: section 9 implementation status for verify/lock/hook/monitor items beyond the current todo statements; section 10 DefaultOwnershipDeps.Start and orchd.lock behavior.