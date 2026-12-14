# TD-C: go-port/todo.md lines 104 to 149, settled against the code

| todo line | verdict | evidence, or the remaining change |
|---|---|---|
| 104, section 3 | PARTIAL | The baseline holds 3 `no Go func` entries: `Orm`, `OrmForRead` (`src/store/connection.ts`) and `ParamsObject` (`src/protocol/routes.ts`). All three are TypeScript-only: the drizzle handle, and a zod helper the protocol exporter reads. The check has no column that says so. |
| 108, section 4 | DONE | The baseline holds no `no Go test runs it` entry. |
| 114, section 5 | OPEN | 58 Go-only rows. Still unattached to the module they port: `internal/store/write-queue.go`, `store/presence-rows.go`, `store/doctor-rows.go`, `internal/grants/grants.go`, `daemon/server/guard.go`, `daemon/server/notifier-options.go`, `daemon/server/state-functions.go`. Give each its TypeScript module in `parity.tsv`. |
| 115, section 5 | PARTIAL | `internal/settings/fileschema/fileschema_test.go` exists. `apigen`, `internal/schema` and `internal/parity` have their own tests; none holds them to what zod reports. |
| 119, section 6 | PARTIAL | `cmd/orch-claude-hook`, `internal/extensions/claude/*` and their tests exist. `extensions/claude/hooks.ts` has no parity test. |
| 120, section 6 | PARTIAL | `cmd/orch-codex-notify` and `internal/extensions/codex/index.go` exist. `extensions/codex/index.ts` has no parity test. |
| 122, section 7 | OPEN | 97 `no parity test` entries in the baseline. |
| 126 | OPEN | No orchd harness: nothing answers `NOT_PORTED`. |
| 127 | PARTIAL | The per-method fake orchd and `scripts/parity/commands/against-fake.ts` are the verb harness for functions; nothing compares the two binaries' stdout and exit codes. |
| 128 | OPEN | The 97 entries above. |
| 129 | OPEN | Follows 126 and 127. |
| 139 | BRYAN | `next_attempt_at` is still in `src/db/schema.ts`. Removing it needs `bun db:gen`. |
| 140 | OPEN | `docs/effect-v4.md` still maps the outbox drain, the liveness tick and `watchSettings` to `Schedule.spaced`. |
| 141 | OPEN | `subsystems.settingsWatch` is still the key in `src/protocol/methods.ts` and `handlers/table.ts`. |
| 143 to 149 | not verified | orch behaviors found while using orch-go: the lock wrap names the TypeScript CLI, the gate matches a substring, the verify step ignores language, a Go edit cannot be compiled by its agent, a lock wait reports blocked, a down orchd refuses edits, an exited agent reports done again. |
