# X1: why the Go port is longer than the TypeScript it ports

Scope: the 30 `parity.tsv` rows with the largest excess (Go non-blank lines minus TypeScript non-blank lines).

## Method

- Rows used: 516 `parity.tsv` rows have both columns set. The 21 rows whose Go column holds only `*.gen.go` files are dropped. In the 6 mixed rows the `*.gen.go` paths are removed from the Go sum and the other Go files count. 495 rows are measured and ranked.
- Line counts: non-blank lines, counted with `grep -c -v '^[[:space:]]*$'` for totals and with awk for causes.
- Causes are measured as raw Go lines inside each construct, not as net excess. TypeScript also writes `if`s, loops and types, so the cause totals overstate what is due to the port style. The `unaccounted` column is excess minus the sum of the other columns; a negative value means the causes exceed the excess.
- `ERR`: every block opened by `if … err != nil {`, all its lines. Single-return blocks are 3 lines, multi-line error bodies are counted in full.
- `PTR`: every `if … == nil` or `!= nil` block that is not an error check, all its lines.
- `LOOP`: every `for` block, all its lines.
- `STRUCT`: every `type … struct {` block, all its lines.
- `JSON`: every line that calls `json.`, outside the blocks above.
- `DOC`: Go comment lines minus TypeScript comment lines (`//`, `/*`, leading `*`), floored at 0 per row.
- `IMPORT`: Go import block lines minus TypeScript import lines, floored at 0 per row.
- Comment and import lines are excluded from the block causes, so a line counts under one cause only.
- The TypeScript side was counted with awk, not by parsing the TypeScript. Multi-line TypeScript imports are counted from `import` to the line with `from` or `;`.

## Per-row table (30 rows, largest excess first)

| TypeScript file | Go file(s) | TS lines | Go lines | excess | ERR | PTR | JSON | LOOP | STRUCT | DOC | IMPORT | sum of causes | unaccounted |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| src/daemon/server/rpc.ts | internal/daemon/server/rpc.go | 676 | 1494 | 818 | 155 | 189 | 9 | 97 | 102 | 84 | 0 | 636 | 182 |
| src/commands/settings.ts | internal/commands/verbs/settings.go | 629 | 1407 | 778 | 191 | 183 | 8 | 180 | 26 | 8 | 0 | 596 | 182 |
| src/hosts/link.ts | internal/hosts/link/link.go | 680 | 1457 | 777 | 179 | 168 | 7 | 89 | 106 | 39 | 3 | 591 | 186 |
| src/daemon/server/spawn/index.ts | internal/daemon/server/spawn/index/index.go | 472 | 1150 | 678 | 313 | 152 | 0 | 132 | 54 | 30 | 0 | 681 | -3 |
| src/backends/herdr/index.ts | internal/backends/herdr/index.go | 433 | 932 | 499 | 119 | 109 | 4 | 68 | 12 | 63 | 1 | 376 | 123 |
| src/backends/orca/index.ts | internal/backends/orca/index.go | 280 | 774 | 494 | 150 | 42 | 8 | 55 | 22 | 95 | 4 | 376 | 118 |
| src/daemon/server/handlers/lifecycle.ts | internal/daemon/server/handlers/lifecycle.go | 386 | 866 | 480 | 249 | 112 | 2 | 36 | 16 | 18 | 0 | 433 | 47 |
| src/adapters/claude.ts | internal/adapters/claude.go | 512 | 988 | 476 | 172 | 144 | 2 | 57 | 18 | 12 | 2 | 407 | 69 |
| src/commands/panes.ts | internal/commands/verbs/panes.go | 254 | 717 | 463 | 138 | 43 | 10 | 36 | 51 | 19 | 0 | 297 | 166 |
| extensions/claude/hooks.ts | internal/extensions/claude/hooks.go + internal/extensions/claude/record.go + cmd/orch-claude-hook/main.go | 174 | 631 | 457 | 49 | 85 | 0 | 50 | 15 | 28 | 16 | 243 | 214 |
| src/daemon/server/council.ts | internal/daemon/server/council/council.go | 254 | 707 | 453 | 208 | 52 | 7 | 108 | 31 | 11 | 0 | 417 | 36 |
| src/settings/write.ts | internal/settings/write.go | 293 | 742 | 449 | 123 | 52 | 12 | 153 | 21 | 28 | 0 | 389 | 60 |
| src/pty/node-pty.ts | internal/pty/node-pty.go + internal/pty/environment.go + internal/pty/node-pty_windows.go + internal/pty/pty_darwin.go + internal/pty/pty_linux.go + internal/pty/pty_unix.go | 31 | 475 | 444 | 60 | 15 | 0 | 54 | 32 | 19 | 39 | 219 | 225 |
| src/store/agent-view.ts | internal/store/agent-view.go | 315 | 756 | 441 | 114 | 36 | 0 | 93 | 44 | 44 | 0 | 331 | 110 |
| src/presence/store.ts | internal/presence/store.go | 387 | 812 | 425 | 192 | 78 | 0 | 155 | 17 | 0 | 0 | 442 | -17 |
| src/daemon/server/orchd.ts | internal/daemon/server/orchd/orchd.go + cmd/orchd/main.go | 299 | 706 | 407 | 169 | 45 | 2 | 11 | 7 | 18 | 0 | 252 | 155 |
| src/backends/tmux/index.ts | internal/backends/tmux/index.go | 327 | 723 | 396 | 45 | 74 | 0 | 53 | 10 | 79 | 2 | 263 | 133 |
| src/daemon/server/work-loop.ts | internal/daemon/server/work-loop.go | 304 | 689 | 385 | 157 | 149 | 0 | 126 | 26 | 8 | 0 | 466 | -81 |
| src/acp/session.ts | internal/acp/session.go | 314 | 698 | 384 | 50 | 16 | 6 | 48 | 64 | 83 | 0 | 267 | 117 |
| src/adapters/opencode-session.ts | internal/adapters/opencode-session.go | 374 | 750 | 376 | 51 | 107 | 6 | 136 | 35 | 0 | 2 | 337 | 39 |
| src/daemon/server/status-report.ts | internal/daemon/server/status-report.go | 256 | 628 | 372 | 141 | 127 | 8 | 37 | 11 | 22 | 0 | 346 | 26 |
| src/commands/events.ts | internal/commands/verbs/events.go | 343 | 709 | 366 | 91 | 62 | 5 | 70 | 36 | 11 | 1 | 276 | 90 |
| src/tui/screen.ts | internal/tui/screen.go + internal/tui/terminal.go + internal/tui/terminal_darwin.go + internal/tui/terminal_linux.go + internal/tui/terminal_unix.go + internal/tui/terminal_windows.go | 13 | 374 | 361 | 27 | 0 | 0 | 24 | 25 | 37 | 27 | 140 | 221 |
| src/store/agent-rows.ts | internal/store/agent-rows.go | 348 | 703 | 355 | 159 | 62 | 0 | 15 | 14 | 10 | 0 | 260 | 95 |
| src/daemon/server/handlers/write.ts | internal/daemon/server/handlers/write.go | 388 | 742 | 354 | 176 | 88 | 5 | 0 | 15 | 17 | 0 | 301 | 53 |
| src/commands/control.ts | internal/commands/control/control.go | 333 | 686 | 353 | 168 | 70 | 0 | 33 | 64 | 10 | 0 | 345 | 8 |
| src/daemon/server/handlers/lease.ts | internal/daemon/server/handlers/lease.go | 300 | 650 | 350 | 195 | 90 | 0 | 71 | 15 | 7 | 0 | 378 | -28 |
| src/setup/io.ts | internal/setup/io.go | 123 | 468 | 345 | 13 | 16 | 0 | 62 | 7 | 20 | 10 | 128 | 217 |
| src/daemon/server/handlers/table.ts | internal/daemon/server/handlers/table/table.go | 278 | 619 | 341 | 88 | 32 | 0 | 14 | 0 | 18 | 0 | 152 | 189 |
| src/daemon/server/doctor/runner.ts | internal/daemon/server/doctor/runner.go | 234 | 565 | 331 | 70 | 85 | 2 | 96 | 43 | 25 | 0 | 321 | 10 |

The `unaccounted` column is not described per row. Each row's remainder was measured, not read line by line.

## Totals per cause over the 30 rows (largest first)

| Cause | Go lines |
|---|---:|
| ERR | 4012 |
| PTR | 2483 |
| LOOP | 2159 |
| STRUCT | 939 |
| DOC | 863 |
| IMPORT | 107 |
| JSON | 103 |
| unaccounted | 2942 |

Totals: TS lines 10010, Go lines 23618, excess 13608, sum of causes 10666.

The three largest causes are ERR, PTR and LOOP.

## Duplicated helpers

Each name is a function defined in more than one Go file under `internal/` or `cmd/`, found by a repo-wide grep for `^func name(`. Name matches only: I did not compare the bodies. Test files are marked `[test]`. Only `main` and `init` are excluded.

- `aborted`
  - internal/daemon/server/work-loop.go:526
  - internal/schema/issue.go:81
- `agentName`
  - internal/processplace/process-place_test.go:349 [test]
  - internal/commands/status/table.go:103
- `answer`
  - internal/control/dispatch/dispatch.go:197
  - internal/daemon/server/rpc.go:404
- `assistantText`
  - internal/extensions/codex/events.go:154
  - internal/adapters/opencode-session.go:94
- `callerCoordinate`
  - internal/daemon/server/tabs/tabs.go:52
  - internal/daemon/server/spawn/placement.go:122
- `captureOut`
  - internal/commands/verbs/space_test.go:11 [test]
  - internal/commands/lifecycle/reload_test.go:14 [test]
- `contains`
  - internal/commands/verbs/models.go:93
  - internal/notify/sinks/router.go:57
  - internal/daemon/server/handlers/table/table_test.go:93 [test]
  - internal/processidentity/process-identity.go:226
  - internal/commands/index/setup.go:268
  - internal/presence/store.go:306
  - internal/settings/editor.go:175
  - internal/settings/shell/sinks.go:296
  - internal/policy/read-only.go:65
- `containsKey`
  - internal/commands/status/ordered_test.go:49 [test]
  - internal/daemon/server/peer-view.go:100
- `containsString`
  - internal/daemon/server/launch/setup.go:67
  - internal/daemon/server/handlers/command-lock.go:167
- `count`
  - internal/extensions/claude/transcript-usage.go:74
  - internal/commands/spawn/flags.go:216
- `cyan`
  - internal/settings/view.go:74
  - internal/setup/io.go:177
- `dbOf`
  - internal/daemon/server/council/council.go:99
  - internal/daemon/server/handlers/write.go:33
- `decodeValue`
  - internal/schema/value.go:61
  - internal/parity/parity.go:135
- `deliveryOf`
  - internal/commands/index/council.go:80
  - internal/acp/link_test.go:99 [test]
- `environMap`
  - internal/commands/lock.go:172
  - internal/daemon/server/acp-probe.go:30
- `environment`
  - internal/commands/status/table.go:109
  - internal/pty/node-pipes.go:97
- `eventAgent`
  - internal/notify/format.go:81
  - internal/daemon/server/host-events.go:387
- `fieldsOf`
  - internal/commands/status/ordered_test.go:39 [test]
  - internal/apigen/routes.go:157
- `floatPtr`
  - internal/commands/runs_test.go:10 [test]
  - internal/commands/index/council_test.go:24 [test]
  - internal/store/run-rows.go:58
- `formatTokens`
  - internal/commands/runs.go:68
  - internal/adapters/codex.go:46
- `freeMemoryMb`
  - internal/policy/memory-free_darwin.go:7
  - internal/policy/memory-free_windows.go:24
  - internal/policy/memory-free_linux.go:7
- `greetingOf`
  - internal/daemon/server/rpc.go:1450
  - internal/hosts/link/link.go:768
- `handleString`
  - internal/entities/inventory.go:36
  - internal/daemon/server/spawn/viewers.go:316
- `has`
  - internal/policy/placement/model.go:205
  - internal/commands/status/table.go:55
- `indent`
  - internal/schema/issue.go:111
  - internal/parity/parity.go:177
- `inverse`
  - internal/settings/view.go:72
  - internal/setup/io.go:183
- `itoa`
  - internal/hosts/authorize.go:148
  - internal/settings/schema.go:121
  - internal/daemon/server/doctor/daemon.go:106
- `jsonString`
  - internal/apigen/unions.go:250
  - internal/adapters/omp.go:58
- `jsonText`
  - internal/adapters/claude-plugin.go:136
  - internal/settings/registry.go:168
- `jsonType`
  - internal/apigen/routes.go:231
  - internal/backends/shared-cli_test.go:47 [test]
- `jsonValue`
  - internal/daemon/server/tabs/tabs.go:342
  - internal/agent/read.go:491
- `keysOf`
  - internal/tui/terminal_test.go:13 [test]
  - internal/commands/status/ordered_test.go:13 [test]
- `linkedOf`
  - internal/processplace/process-place_test.go:163 [test]
  - internal/daemon/server/handlers/write.go:41
- `listPanes`
  - internal/commands/verbs/panes.go:142
  - internal/entities/census.go:67
- `listTabs`
  - internal/commands/verbs/panes.go:456
  - internal/daemon/server/tabs/tabs.go:180
- `logString`
  - internal/daemon/server/retention.go:39
  - internal/agent/read.go:411
- `logValue`
  - internal/daemon/server/rpc.go:428
  - internal/daemon/server/handlers/streams.go:48
- `matches`
  - internal/schema/validate.go:810
  - internal/log/log.go:61
- `message`
  - internal/commands/index/council.go:244
  - internal/schema/validate_test.go:44 [test]
- `mustJSON`
  - internal/settings/view.go:433
  - internal/daemon/server/session-registry.go:271
  - internal/store/connection_test.go:138 [test]
- `named`
  - internal/settings/shell/ask_test.go:41 [test]
  - internal/tui/prompt_test.go:29 [test]
- `newTestBackend`
  - internal/backends/tmux/index_test.go:32 [test]
  - internal/backends/herdr/index_test.go:36 [test]
- `nonempty`
  - internal/shared/session/session-env.go:80
  - internal/daemon/client/registration.go:83
  - internal/adapters/session.go:137
- `notifyText`
  - internal/extensions/codex/events.go:112
  - internal/daemon/server/doctor/notify.go:157
- `nullableString`
  - internal/agent/peers.go:278
  - internal/store/connection_test.go:91 [test]
- `numberOf`
  - internal/backends/tmux/index.go:725
  - internal/worktrees/repository.go:229
- `openPty`
  - internal/pty/pty_linux.go:14
  - internal/pty/pty_darwin.go:22
- `padEnd`
  - internal/commands/spawn/index/index.go:134
  - internal/policy/grant-sentence.go:47
- `placedHandleOf`
  - internal/backends/orca/index.go:465
  - internal/backends/herdr/index.go:191
  - internal/backends/tmux/index.go:763
- `plural`
  - internal/commands/daemon.go:276
  - internal/setup/io.go:428
- `pointerMap`
  - internal/backends/headless/index.go:53
  - internal/backends/tmux/index.go:785
  - internal/backends/orca/index.go:474
  - internal/backends/herdr/index.go:173
- `ptr`
  - internal/commands/lifecycle/reset_test.go:43 [test]
  - internal/agent/model-control.go:158
  - internal/shared/prerequisites.go:50
- `question`
  - internal/commands/index/review.go:163
  - internal/daemon/server/work-loop_test.go:66 [test]
- `randomUnit`
  - internal/daemon/server/spawn/viewers.go:319
  - internal/daemon/server/spawn/index/index.go:59
- `rawString`
  - internal/backends/orca/cli.go:246
  - internal/backends/herdr/cli.go:299
- `recordOf`
  - internal/settings/read.go:244
  - internal/backends/orca/index.go:368
  - internal/extensions/claude/record_test.go:11 [test]
- `red`
  - internal/setup/io.go:179
  - internal/settings/view.go:75
- `replyWith`
  - internal/backends/herdr/index_test.go:43 [test]
  - internal/backends/tmux/index_test.go:39 [test]
- `reportGoneHandle`
  - internal/backends/herdr/index.go:66
  - internal/backends/orca/index.go:437
- `requestOf`
  - internal/daemon/server/rpc.go:380
  - internal/grants/garm/index.go:227
- `run`
  - cmd/apigen/main.go:77
  - cmd/orch-codex-notify/main.go:41
- `runFromRow`
  - internal/daemon/server/status-report.go:135
  - internal/store/run-rows.go:47
- `sameOrError`
  - internal/processplace/process-place_test.go:154 [test]
  - internal/store/agent-view_test.go:90 [test]
- `signalValue`
  - internal/backends/process_windows.go:9
  - internal/backends/process_unix.go:10
- `sshLinksOf`
  - internal/hosts/link/link.go:1001
  - internal/daemon/server/handlers/host-add.go:88
- `statusRowFields`
  - internal/commands/status/ordered.go:79
  - internal/daemon/server/status-report.go:39
- `stringField`
  - internal/notify/format.go:68
  - internal/adapters/pi.go:373
- `stringPointer`
  - internal/commands/control/control.go:461
  - internal/commands/spawn/names.go:39
  - internal/settings/editor.go:96
  - internal/control/links/close-attempt.go:219
  - internal/setup/wizard_test.go:107 [test]
  - internal/backends/registration.go:42
  - internal/backends/herdr/hud_test.go:54 [test]
  - internal/daemon/server/host-events.go:89
  - internal/agent/model-control.go:159
  - internal/extensions/codex/index_test.go:12 [test]
  - internal/settings/shell/edit.go:204
  - internal/policy/placement/model.go:214
  - internal/daemon/server/doctor/bins_test.go:84 [test]
- `stringPtr`
  - internal/queue/claim.go:289
  - internal/daemon/server/launch/setup.go:62
  - internal/store/registration/session-placement_test.go:15 [test]
  - internal/notify/sinks/sinks.go:308
  - internal/adapters/codex.go:173
  - internal/store/helpers_test.go:3 [test]
- `subjectOf`
  - internal/commands/index/council.go:43
  - internal/agent/read.go:70
- `terminalSize`
  - internal/commands/attach.go:224
  - internal/settings/shell/ask.go:56
- `testCaller`
  - internal/commands/whoami_test.go:11 [test]
  - internal/daemon/server/handlers/command-lock_test.go:81 [test]
- `testSettings`
  - internal/hosts/link/link_test.go:148 [test]
  - internal/commands/spawn/flags_test.go:14 [test]
- `text`
  - internal/backends/headless/index_test.go:45 [test]
  - internal/schema/issue.go:58
- `textOf`
  - internal/commands/verbs/host_test.go:25 [test]
  - internal/adapters/claude.go:122
- `typed`
  - internal/tui/prompt_test.go:31 [test]
  - internal/settings/shell/ask_test.go:43 [test]
- `usage`
  - internal/commands/index/index.go:30
  - internal/commands/spawn/flags.go:75
- `usageError`
  - internal/commands/daemon.go:47
  - internal/commands/verbs/panes.go:26
  - internal/commands/index/council.go:28
- `utf16Length`
  - internal/commands/spawn/index/index.go:141
  - internal/schema/value.go:287
  - internal/text/table.go:53
- `valueOf`
  - internal/backends/tmux/index.go:795
  - internal/backends/herdr/index.go:183
- `yellow`
  - internal/settings/view.go:73
  - internal/setup/io.go:180
