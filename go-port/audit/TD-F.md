| todo.md line | verdict | evidence |
|---:|---|---|
| 247 | GONE | `packages/orch-go/internal/config/` is absent; no `PlexerTimeouts` declaration remains under `internal/`. Backend package layout is present under `internal/backends/`. |
| 248 | PARTIAL | The standalone `internal/sessionview` package is gone; `internal/shared/session-view.go:6-7` now defines `SessionViewValue`, but it lives in `internal/shared`, not `internal/agent`. |
| 249 | DONE | `packages/orch-go/internal/text/table.go:11` defines `RenderTable` in `internal/text`. |
| 250 | DONE | `packages/orch-go/internal/adapters/bridge-bundles.go:10-11` holds extension bundle metadata in `internal/adapters`. |
| 251 | PARTIAL | `IsStreamMethod` now lives in `packages/orch-go/internal/protocol/wire/lines.go:15`; the former `protocol/lines` and `protocol/shapes` packages are absent, but `IsJsonValue` instead lives in `internal/json/json-value.go:5-6`, not `protocol/wire`. |
| 252 | OPEN | `internal/processidentity`, `internal/processplace`, and `internal/localprocess` still exist as separate packages. Consolidate the process locality, identity, and liveness decision chain into one owner. |
| 253 | OPEN | `internal/extensions/pi/vocabulary.go` and `internal/extensions/claude/vocabulary.go` remain separate packages; settle each against the hook commands required by section 6. |
| 254 | OPEN | Backend role wrapper methods remain in `packages/orch-go/internal/backends/herdr/index.go:732-828`, `orca/index.go:173-260`, and `tmux/index.go:135-219`; replace the repeated per-backend wrappers with one role adapter. |
| 255 | OPEN | Nullable-pointer conversions remain in `packages/orch-go/internal/backends/orca/index.go:173-180`, `herdr/index.go:61`, and `packages/orch-go/internal/adapters/claude.go`; extract one shared helper and use it at these sites. |
| 256 | PARTIAL | `packages/orch/scripts/check-parity.ts:5-16` still defines a two-sided TypeScript/Go map and `:28-36` fixes both roots. Go may list multiple files per TypeScript row, but the case-file/multi-implementation map and package-merging follow-up are not implemented. |
| 245 | PARTIAL | `go-port/audit/go-packages.tsv` inventories packages and `go-port/audit/T6-go-shallow.md` reviews selected shallow packages, but T6 explicitly leaves many qualifying packages unchecked; review every package under 150 lines or with one importer and rule on each. |
| 246 | PARTIAL | `go-port/audit/T7-go-bulk.md` contains 15 pairs and labels excess causes rough estimates; the line asks for 30 pairs with measured line counts. Measure and report the other 15 and replace estimates with counts. |
| 262 | OPEN | `packages/orch-go/internal/parity/parity.go:22-46` still executes `bun <script>`; scripts produce runtime call records rather than committed JSON cases. Commit reusable cases and run them without Bun or the TypeScript tree. |
| 263 | OPEN | `packages/orch-go/internal/parity/parity.go:22-46` starts Bun and runs a script. Change the parity reader to load the committed case file. |
| 264 | OPEN | `packages/orch/scripts/check-parity.ts:28-36` fixes the TypeScript and Go roots; `:165-198` enforces Go function names and `:220-263` enforces Go tests. Replace this with one row per case and implementation columns. |
| 265 | OPEN | `packages/orch/scripts/check-parity.ts:62-89` hashes sources and `:238-253` stamps the hashes without comparing behavior. Require a case file and passing implementations for a pair to count as matched. |
| 266 | OPEN | `packages/orch/scripts/check-parity.ts:17-21` and `packages/orch-go/parity-baseline.json` retain the parity-gap ratchet; the baseline is not empty. Close its remaining entries rather than accepting them. |
| 272 | OPEN | `packages/orch/src/setup/notifiers.ts:77` selects via `PLEXER_IDS`; `packages/orch-go/internal/setup/notifiers.go:~72` handles `herdr`, `tmux`, and `orca` by identity. Select by notification capability instead. |
| 273 | OPEN | `packages/orch/src/setup/smoke.ts:16` requests backend `headless`; `packages/orch-go/internal/setup/smoke/smoke.go:42` passes `--plexer headless`. Select a backend by the smoke form's required capability. |
| 274 | OPEN | `packages/orch/src/daemon/server/setup.ts:317-320` checks `resolveBackend({ configured: "headless" }).isAvailable()`; add the capability-based check and its Go counterpart. |
| 275 | OPEN | `packages/orch-go/internal/settings/schema.go:38` hard-codes `NOTIFY_IDS`, including `herdr`, `tmux`, and `orca`. Derive these from the generated backend registry. |

RESULT: partial
FILES: go-port/audit/TD-F.md
PARITY ROWS: none
NEEDS: none
OPEN: go-port/audit/TD-F.md:245-275 several lines remain open or partial as detailed above
