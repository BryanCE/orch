# Parity check coverage

## Not covered

- `whoami` text and `whoami --json` | `packages/orch/src/commands/registry.ts:65`
- `orchs` text and `orchs --json` | `packages/orch/src/commands/registry.ts:67`
- `events` text and `events --json` | `packages/orch/src/commands/registry.ts:74`
- `questions --json` | `packages/orch/src/commands/registry.ts:76`
- `runs` text | `packages/orch/src/commands/registry.ts:81`
- `logs` text and `logs --json` | `packages/orch/src/commands/registry.ts:86`
- `result` text | `packages/orch/src/commands/registry.ts:137`
- `tail` text and `tail --json` | `packages/orch/src/commands/registry.ts:141`
- `peek` text and `peek --json` | `packages/orch/src/commands/registry.ts:142`
- `session` text and `session --json` | `packages/orch/src/commands/registry.ts:144`
- `queue list` text | `packages/orch/src/commands/registry.ts:176`
- `queue history` text and `queue history --json` | `packages/orch/src/commands/registry.ts:177`
- `review list` text | `packages/orch/src/commands/registry.ts:202`
- `message read` text and `message read --json` | `packages/orch/src/commands/registry.ts:117`
- `council scores` text and `council scores --json` | `packages/orch/src/commands/registry.ts:273`
- `grant list` text and `grant list --json` | `packages/orch/src/commands/registry.ts:316`
- `pane list --json` | `packages/orch/src/commands/registry.ts:343`
- `tab list --json` | `packages/orch/src/commands/registry.ts:353`
- `space list --json` | `packages/orch/src/commands/registry.ts:373`
- `daemon status` text and `daemon status --json` | `packages/orch/src/commands/registry.ts:394`
- `host list` text and `host list --json` | `packages/orch/src/commands/registry.ts:403`
- `settings --json` | `packages/orch/src/commands/registry.ts:461`
- `settings notify list` text and `settings notify list --json` | `packages/orch/src/commands/registry.ts:501`
- `settings prompt list` text and `settings prompt list --json` | `packages/orch/src/commands/registry.ts:516`
- `models` text and `models --json` | `packages/orch/src/commands/registry.ts:527`
- `version` text | `packages/orch/src/commands/registry.ts:547`
- `status --capacity`, `status --human`, and `status --live` output forms | `packages/orch/src/commands/registry.ts:52`
- `events --once` output form | `packages/orch/src/commands/registry.ts:74`
- `help <command>` topic output | `packages/orch/src/commands/registry.ts:548`

## help sources

- TypeScript map: `packages/orch/src/cli/help.ts:43` renders from the `COMMANDS` value in `packages/orch/src/commands/registry.ts:552`; it reads no file. Topic help uses that renderer and reads `help/<command>.md` from the installed `packages/orch` directory via `packages/orch/src/cli/doc.ts:6-16` (for example, `packages/orch/help/help.md`). There is no `packages/orch/src/commands/help.ts`; the renderer is `src/cli/help.ts`.
- Go map: `packages/orch-go/internal/commands/index/index.go:39-44` renders the CLI catalogue; that catalogue is generated from the TypeScript registry into `packages/orch-go/internal/orchd/constants.gen.go:83`. Topic help calls `ReadHelpDoc` in `packages/orch-go/internal/cli/doc.go:19-25`, which reads `help/<command>.md` from the supplied `fs.FS`; `packages/orch-go/internal/assets/assets.gen.go:9` embeds the docs copied from `packages/orch/help/*.md` by `packages/orch-go/internal/apigen/assets.go:30-71`.
- Thus the map comes from runtime TypeScript registry data in the TS build, but from generated Go catalogue data in the Go build. Topic doctrine has the same source Markdown files, loaded from disk by TS and embedded `fs.FS` by Go. `registry.ts:44-48` declares global `--json` and help flags; they are not help doctrine sources.
