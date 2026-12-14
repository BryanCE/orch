CAST | packages/orch/src/orch-dir.ts:10 | `path as OrchDir` | validated OrchDir constructor or branded input type
CAST | packages/orch/src/settings/schema.ts:510 | `path.join(...) as SettingsFilePath` | SettingsFilePath constructor
CAST | packages/orch/src/settings/schema.ts:515 | `file as SettingsFilePath` | validated SettingsFilePath constructor
CAST | packages/orch/src/settings/schema.ts:520 | `file as SettingsFilePath` | validated SettingsFilePath constructor
CAST | packages/orch/src/settings/append-system.ts:23 | `lines.join(...).trim() as PromptEntry` | PromptEntry constructor validating the blank-line invariant
CAST | packages/orch/src/settings/append-system.ts:31 | `path.resolve(...) as PromptPath` | PromptPath constructor
CAST | packages/orch/src/backends/herdr/index.ts:237 | `panes[0]!.pane_id` | non-empty panes tuple
CAST | packages/orch/src/backends/orca/index.ts:80 | `control[1]!.charCodeAt(0)` | validated control-character match type
CAST | packages/orch/src/adapters/codex-notify.ts:47 | `lines[index]!.trim()` | checked indexed line or iterator
CAST | packages/orch/src/adapters/codex-notify.ts:55 | `match[1]!.trim()` | non-empty regex capture type
CAST | packages/orch/src/policy/command-paths.ts:21 | `mount[1]!.toUpperCase()` | validated mount capture type
CAST | packages/orch/src/policy/command-paths.ts:21 | `mount[2] ??` preceded by `mount[1]!` | validated mount capture type
CAST | packages/orch/extensions/pi/monitor/ui.ts:145 | `list[0]!.id` | non-empty list tuple

COUNTS: CAST 13, SWITCH 0, PAIR 0, PRIM 0, COPY 0, SHALLOW 0

Not checked: exhaustive SWITCH, PAIR, PRIM, COPY and SHALLOW review; exported signatures and implementations outside the assertion-bearing files; all remaining source and extension files not sampled. The zero counts for those kinds mean no findings were confirmed in the sample, not that the full scope was cleared.
