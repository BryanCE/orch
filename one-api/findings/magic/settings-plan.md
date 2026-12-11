# Settings plan for every tunable number (L12)

Every tunable meaning gets one key in `SETTINGS_DEFAULTS`. Every fixed internal gets one named constant, outside settings.

Notes:
- Paths are relative to `packages/orch/`.
- Lines classed `unit` or `format` are not in this plan.
- Reused existing key: `daemon.request_timeout_ms`. Its help line already matches.
- Same-meaning merges: the 50 ms daemon-state polls share `timeouts.daemon_poll_ms`. The 5000 ms daemon start and restart waits share `timeouts.daemon_ready_ms`. The 3000 ms wedged-daemon grace shares `timeouts.wedged_grace_ms`.
- Different-meaning, same-name clashes resolved: `timeouts.daemon_probe_ms` (existing, 10000) keeps its meaning. The 200 ms liveness probe is `timeouts.liveness_probe_ms`. The agent question re-notify (60000) is `questions.notice_repeat_ms`, so the existing `questions.renag_ms` (120000) keeps the daemon meaning.
- Factor-only lines (`24 * 60 * 60 * 1000` split into four `unit` lines) are one setting line, listed once.
- New sections, and why none existing fits:
  - `retries`: 27 retry knobs sit in 13 modules, and no section holds them.
  - `ui`: pi extension UI knobs; no section names the seat or UI.
  - `presence`: text caps for reported presence; no section names it.
  - `results`, `peers`, `steer`, `grant`: printed text caps of one command each, named for the command.
  - `status`, `runs`, `review`, `tabs`, `host_list`, `notify_table`: table widths, named for the command. `hosts` is a record keyed by host name and `notify` is the sink array, so those two names cannot hold a table.
  - `models`: exists in `SETTINGS_FILE_SCHEMA` only. Add it to `SETTINGS_DEFAULTS` too.
- Constants: each name is one constant in its own module, shared by every line that lists it.

## Table 1: settings

| key | type | default | help | finds (file:line, ...) |
|---|---|---|---|---|
| daemon.outbox_retry_base_ms | positive int | 500 | First wait before an outbox write retry, in milliseconds. | src/daemon/server/outbox.ts:35 |
| daemon.outbox_retry_cap_ms | positive int | 30000 | Longest wait between outbox write retries, in milliseconds. | src/daemon/server/outbox.ts:35 |
| daemon.outbox_retry_doublings | non-negative int | 6 | Most times the outbox retry wait doubles. | src/daemon/server/outbox.ts:35 |
| daemon.replay_window | positive int | 1000 | Most events a replay reaches back over. | src/daemon/server/replay.ts:29 |
| daemon.event_repeat_window_ms | positive int | 120000 | How long an identical transition is suppressed, in milliseconds. | src/daemon/server/events.ts:14 |
| daemon.transition_memory_entries | positive int | 1000 | Recent transitions kept before the oldest are pruned. | src/daemon/server/events.ts:59 |
| daemon.restart_handoff_ms | positive int | 10 | Delay before orchd hands over to newly installed code, in milliseconds. | src/daemon/server/held-ending.ts:37 |
| daemon.request_timeout_ms | positive int | 5000 | Longest wait for orchd to answer a status request, in milliseconds. | src/commands/daemon.ts:42 |
| timeouts.daemon_poll_ms | positive int | 50 | Pause between checks while orchd starts, stops, or answers, in milliseconds. | src/daemon/client/process.ts:150, src/daemon/client/process.ts:157, src/daemon/client/reach.ts:77, src/commands/daemon.ts:59 |
| timeouts.daemon_ready_ms | positive int | 5000 | Longest wait for orchd to answer after a start or restart, in milliseconds. | src/commands/daemon.ts:47, src/daemon/client/reach.ts:49 |
| timeouts.daemon_ready_probe_ms | positive int | 300 | Longest wait for one status probe while orchd comes back, in milliseconds. | src/commands/daemon.ts:53 |
| timeouts.daemon_bind_grace_ms | positive int | 1000 | Grace for a new orchd to bind its socket, in milliseconds. | src/daemon/client/reach.ts:48 |
| timeouts.daemon_stop_grace_ms | positive int | 5000 | Wait after SIGTERM when orch stops orchd, in milliseconds. | src/commands/daemon.ts:199 |
| timeouts.wedged_grace_ms | positive int | 3000 | Wait after SIGTERM before a wedged orchd is killed, in milliseconds. | src/commands/daemon.ts:147, src/daemon/client/reach.ts:199 |
| timeouts.liveness_probe_ms | positive int | 200 | Longest wait for a liveness probe to get an answer from orchd, in milliseconds. | src/daemon/server/state.ts:71 |
| timeouts.probe_floor_ms | positive int | 50 | Least time one daemon probe gets, in milliseconds. | src/daemon/client/reach.ts:69 |
| timeouts.process_identity_read_ms | positive int | 5000 | Longest wait for one process field read, in milliseconds. | src/process-identity.ts:11 |
| timeouts.smoke_poll_ms | positive int | 500 | Pause between setup smoke result polls, in milliseconds. | src/setup/smoke.ts:82 |
| timeouts.model_catalogue_ms | positive int | 60000 | Longest wait for one model catalogue command, in milliseconds. | src/adapters/model-catalogue.ts:13 |
| timeouts.http_max_ms | positive int | 600000 | Longest wait for one Claude extension HTTP request, in milliseconds. | extensions/claude/mod-api.ts:6 |
| timeouts.shell_default_ms | positive int | 120000 | Default timeout for a shell command a Claude tool runs, in milliseconds. | extensions/claude/tool-gate.ts:11 |
| timeouts.shell_max_ms | positive int | 600000 | Longest timeout a Claude shell tool command may ask for, in milliseconds. | extensions/claude/tool-gate.ts:12 |
| timeouts.plexer_command_ms | positive int | 5000 | Longest wait for one plexer command, in milliseconds. | src/config.ts:7 |
| timeouts.plexer_list_ms | positive int | 3000 | Longest wait for a plexer list command, in milliseconds. | src/config.ts:9 |
| timeouts.plexer_hud_ms | positive int | 2000 | Longest wait for a plexer HUD read, in milliseconds. | src/config.ts:11 |
| timeouts.plexer_hud_socket_ms | positive int | 500 | Longest wait for a plexer HUD socket write, in milliseconds. | src/config.ts:13 |
| timeouts.plexer_agent_start_ms | positive int | 30000 | Longest wait for a plexer to start an agent, in milliseconds. | src/config.ts:15 |
| timeouts.plexer_list_cache_ms | positive int | 1500 | How long a plexer list answer stays cached, in milliseconds. | src/config.ts:17 |
| timeouts.plexer_status_poll_ms | positive int | 250 | Pause between plexer status polls, in milliseconds. | src/config.ts:19 |
| retries.tool_exec_attempts | positive int | 4 | Tries a tool execution makes before it fails. | src/backends/tool-exec.ts:16 |
| retries.tool_exec_delay_ms | positive int | 250 | First wait between tool execution tries, in milliseconds. | src/backends/tool-exec.ts:16 |
| retries.tool_exec_backoff | positive int | 2 | Factor each tool execution wait grows by. | src/backends/tool-exec.ts:16 |
| retries.close_attempts | positive int | 40 | Checks made to confirm a process closed. | src/control/close-attempt.ts:20 |
| retries.close_delay_ms | positive int | 50 | Wait between close confirmation checks, in milliseconds. | src/control/close-attempt.ts:20 |
| retries.default_attempts | positive int | 3 | Tries a retried call makes by default. | src/retry.ts:4 |
| retries.default_delay_ms | positive int | 250 | First wait between default retries, in milliseconds. | src/retry.ts:4 |
| retries.default_backoff | positive int | 3 | Factor each default retry wait grows by. | src/retry.ts:4 |
| retries.model_catalogue_attempts | positive int | 2 | Tries a model catalogue command makes. | src/adapters/model-catalogue.ts:19 |
| retries.model_catalogue_delay_ms | positive int | 500 | First wait between model catalogue tries, in milliseconds. | src/adapters/model-catalogue.ts:19 |
| retries.model_catalogue_backoff | positive int | 2 | Factor each model catalogue wait grows by. | src/adapters/model-catalogue.ts:19 |
| retries.daemon_ready_attempts | positive int | 100 | Checks made while waiting for orchd to be ready. | src/commands/daemon.ts:58 |
| retries.ownership_attempts | positive int | 2 | Tries to take the orchd ownership lock. | src/daemon/server/ownership.ts:43 |
| retries.terminal_relaunch_backoff | positive int | 1 | Factor each terminal relaunch probe wait grows by. | src/daemon/server/terminal-relaunch.ts:32 |
| retries.agent_wait_backoff | positive int | 1 | Factor each agent state wait grows by. | src/daemon/server/handlers/wait.ts:20 |
| retries.reset_idle_backoff | positive int | 1 | Factor each idle wait after a reset grows by. | src/daemon/server/handlers/lifecycle.ts:273 |
| retries.model_registry_attempts | positive int | 8 | Tries a model registry read makes. | src/agent/model-control.ts:20 |
| retries.model_registry_delay_ms | positive int | 250 | First wait between model registry tries, in milliseconds. | src/agent/model-control.ts:20 |
| retries.model_registry_backoff | positive int | 1 | Factor each model registry wait grows by. | src/agent/model-control.ts:20 |
| retries.herdr_busy_attempts | positive int | 5 | Tries a herdr command makes while herdr is busy. | src/backends/herdr/cli.ts:68 |
| retries.herdr_busy_delay_ms | positive int | 500 | First wait while herdr is busy, in milliseconds. | src/backends/herdr/cli.ts:69 |
| retries.herdr_busy_backoff | positive int | 2 | Factor each herdr busy wait grows by. | src/backends/herdr/cli.ts:70 |
| retries.herdr_notify_attempts | positive int | 4 | Tries a herdr notification makes while herdr is busy. | src/backends/herdr/notify.ts:41 |
| retries.herdr_notify_delay_ms | positive int | 2500 | Wait between herdr notification tries, in milliseconds. | src/backends/herdr/notify.ts:46 |
| retries.model_pin_attempts | positive int | 5 | Tries a model pin makes. | src/commands/spawn/models.ts:30 |
| retries.model_pin_delay_ms | positive int | 200 | First wait between model pin tries, in milliseconds. | src/commands/spawn/models.ts:30 |
| retries.model_pin_backoff | positive int | 2 | Factor each model pin wait grows by. | src/commands/spawn/models.ts:30 |
| fleet.tab_label_number_max | positive int | 99 | Highest number in a generated tab label. | src/daemon/server/spawn/tab-label.ts:24 |
| fleet.tab_label_attempts | positive int | 100 | Tries to find a free tab label. | src/daemon/server/spawn/tab-label.ts:27 |
| doctor.task_chars | positive int | 60 | Characters of a task text in a doctor line. | src/daemon/server/doctor/presence.ts:61, src/daemon/server/doctor/unrunnable-tasks.ts:42 |
| doctor.command_output_mib | positive int | 64 | Most output a doctor command may capture, in MiB. | src/daemon/server/doctor/shared.ts:6 |
| doctor.columns | record of positive ints | { status: 8, check: 24 } | Column text caps of the doctor table. | src/commands/doctor.ts:73 |
| queue.stale_task_age_ms | positive int | 86400000 | Age after which a queued task counts as stale, in milliseconds. | src/queue.ts:36 |
| queue.columns | record of positive ints | { state: 10, lane: 16, attempts: 8, agent: 16, task: 60, error: 40 } | Column text caps of the queue table. | src/commands/queue.ts:28 |
| update.output_chars | positive int | 4000 | Characters of install output kept for errors. | src/daemon/server/update.ts:54 |
| servers.error_chars | positive int | 300 | Characters of an error body kept. | src/adapters/opencode-server.ts:194 |
| monitor.task_chars | positive int | 80 | Characters of a task in an event line. | src/daemon/server/status-events.ts:60 |
| monitor.question_chars | positive int | 80 | Characters of a question in an event line. | src/daemon/server/status-events.ts:58 |
| retention.logs_max_mib | positive int | 10 | Largest orch log file kept, in MiB. | src/daemon/server/retention.ts:18 |
| models.catalogue_output_max_mib | positive int | 32 | Largest model catalogue output read, in MiB. | src/adapters/model-catalogue.ts:16 |
| models.catalogue_refresh_ms | positive int | 86400000 | How often the model catalogue refreshes, in milliseconds. | src/adapters/model-catalogue.ts:23 |
| models.catalogue_retry_ms | positive int | 60000 | Wait before a failed catalogue refresh is retried, in milliseconds. | src/adapters/model-catalogue.ts:27 |
| models.nearest_listed | positive int | 5 | Models a refusal names, nearest first. | src/policy/model.ts:63 |
| models.picker_max_items | positive int | 15 | Most model picker items shown before search mode starts. | src/setup/wizard.ts:12 |
| models.columns | record of positive ints | { index: 4, spec: 48, label: 40, marks: 14 } | Column text caps of the models table. | src/commands/models.ts:92 |
| council.columns | record of positive ints | { member: 30, model: 40, round: 8, cost: 10 } | Column text caps of the council table. | src/commands/council.ts:133 |
| status.human_columns | record of positive ints | { name: 32, harness: 10, owner: 32, state: 12, cwd: 30, worktree: 24, branch: 20 } | Column widths of the human status table. | src/commands/status/table.ts:155, src/commands/status/table.ts:156, src/commands/status/table.ts:203 |
| status.standard_columns | record of positive ints | { owner: 32, branch: 24 } | Column widths of the standard status table. | src/commands/status/table.ts:194, src/commands/status/table.ts:195 |
| status.machine_columns | record of positive ints | { id: 12, env: 10, name: 32, tab: 8, agent: 6, model: 20, state: 10, cost: 6, ctx: 4, task: 24, last: 34 } | Column widths of the machine status table. | src/commands/status/table.ts:208 |
| status.last_text_chars | positive int | 50 | Characters of a last text kept before the column cap. | src/commands/status/table.ts:142 |
| status.task_text_chars | positive int | 40 | Characters of a task kept before the column cap. | src/commands/status/table.ts:167 |
| tabs.columns | record of positive ints | { id: 12, label: 20, num: 4, panes: 5, status: 10, home: 12 } | Column widths of the tabs table. The home column shows only with HOME. | src/commands/panes.ts:158 |
| host_list.columns | record of positive ints | { name: 16, dest: 32, link: 14, host: 24, last_seen: 12, reason: 80 } | Column widths of the host table. | src/commands/host.ts:81 |
| notify_table.columns | record of positive ints | { sink: 8, on: 26 } | Column widths of the notify table. | src/commands/settings.ts:331, src/commands/settings.ts:345 |
| review.columns | record of positive ints | { target: 20, branch: 24, ahead: 5, task: 40, summary: 60 } | Column widths of the review table. | src/commands/review.ts:41 |
| runs.columns | record of positive ints | { task: 60, duration: 10, agent: 30, model: 28, state: 12, cost: 10, tokens: 14 } | Column widths of the runs table. | src/commands/runs.ts:47, src/commands/runs.ts:49 |
| results.text_chars | positive int | 200 | Characters of a user or assistant turn kept in a row. | src/shared/render-view-entry.ts:16, src/shared/render-view-entry.ts:20 |
| results.tool_arg_chars | positive int | 60 | Characters of a tool argument kept in a row. | src/shared/render-view-entry.ts:22 |
| results.tool_result_chars | positive int | 120 | Characters of a tool result kept in a row. | src/shared/render-view-entry.ts:28 |
| questions.notice_repeat_ms | positive int | 60000 | Wait before an agent's pending question notice repeats, in milliseconds. | src/agent/tools.ts:153 |
| questions.text_chars | positive int | 200 | Characters of question text sent to the daemon. | src/agent/tools.ts:132 |
| questions.permission_chars | positive int | 400 | Characters of a permission question kept. | extensions/claude/asks.ts:54 |
| presence.last_text_chars | positive int | 400 | Characters of last text reported to orch. | src/agent/presence.ts:19, extensions/claude/hooks.ts:33, extensions/claude/mod.ts:26, extensions/codex/index.ts:23 |
| workers.task_max_chars | positive int | 200 | Characters of a worker task prompt kept. | src/worker-prompt.ts:174 |
| peers.last_text_chars | positive int | 120 | Characters of last text in a peer status line. | src/agent/peers.ts:156 |
| peers.task_chars | positive int | 40 | Characters of a task in a peer line. | src/agent/peers.ts:210 |
| steer.echo_chars | positive int | 60 | Characters of steer text in the reported echo. | src/commands/control.ts:94 |
| grant.label_width | positive int | 10 | Width of the on-host label column in a grant. | src/commands/grant.ts:34 |
| ui.min_wrap_cols | positive int | 10 | Fewest columns a wrapped transcript line keeps. | extensions/pi/seat/ui/transcript.ts:34 |
| ui.transcript_tool_arg_chars | positive int | 200 | Characters of a tool argument shown in the transcript. | extensions/pi/seat/ui/transcript.ts:52 |
| ui.transcript_read_ttl_ms | positive int | 1000 | How long a transcript read stays cached, in milliseconds. | extensions/pi/seat/ui/transcript.ts:72 |
| ui.seat_enrich_ttl_ms | positive int | 1000 | How long seat enrichment stays cached, in milliseconds. | extensions/pi/seat/manager.ts:33 |
| ui.seat_task_chars | positive int | 4096 | Characters of a seat task text kept. | extensions/pi/seat/manager.ts:19 |
| ui.max_tracked_seats | positive int | 128 | Most seats tracked at once. | extensions/pi/seat/manager.ts:18 |
| ui.live_render_interval_ms | positive int | 1000 | Pause between live UI redraws, in milliseconds. | extensions/pi/ui/live-render.ts:3 |
| ui.repaint_gap_ms | positive int | 50 | Shortest gap between two repaints, in milliseconds. | extensions/pi/seat/ui/takeover.ts:339 |
| ui.hud_status_chars | positive int | 32 | Characters of a HUD task status kept. | src/backends/herdr/hud.ts:26 |
| settings_file.debounce_ms | positive int | 250 | Wait after a settings file change before it is read, in milliseconds. | src/settings/watch.ts:28 |
| settings_file.poll_ms | positive int | 5000 | Poll interval for the settings file, in milliseconds. | src/settings/watch.ts:29 |
| settings_file.suggestion_count | positive int | 3 | Key suggestions shown for an unknown key. | src/commands/settings.ts:90 |
| links.default_ssh_port | positive int | 22 | SSH port used when a host names none. | src/hosts/keys.ts:76 |

## Table 2: constants

| file:line | name | value |
|---|---|---|
| src/daemon/server/handlers/grant-signer.ts:47 | TEST_TOKEN_BYTES | 16 |
| src/util.ts:29 | ORCH_ROOT_WALK_LIMIT | 16 |
| src/util.ts:284 | STAGING_SUFFIX_BYTES | 6 |
| src/daemon/server/doctor/runtime.ts:31 | SHEBANG_READ_BYTES | 256 |
| src/daemon/server/doctor/runtime.ts:32 | SHEBANG_READ_BYTES | 256 |
| src/backends/herdr/hud.ts:205 | HUD_SEQUENCE_TIME_SCALE | 1000 |
| src/adapters/opencode-server.ts:257 | OPENCODE_PASSWORD_BYTES | 32 |
| src/agent/tools.ts:129 | QUESTION_ID_SLICE_END | 10 |
| src/setup/skills.ts:103 | DIGEST_HEX_LENGTH | 12 |
| src/agent/harness-bridge.ts:24 | DIGEST_HEX_LENGTH | 12 |
| src/daemon/client/process.ts:24 | DIGEST_HEX_LENGTH | 12 |
| src/settings/view.ts:252 | MIN_LIST_ROWS | 3 |
| src/settings/view.ts:315 | MIN_LIST_ROWS | 3 |
| src/hosts/link.ts:654 | RETRY_JITTER_FLOOR | 0.5 |
| extensions/pi/monitor/ui.ts:214 | FALLBACK_TERMINAL_ROWS | 30 |
| extensions/pi/seat/ui/takeover.ts:192 | FALLBACK_TERMINAL_ROWS | 30 |
| extensions/pi/seat/ui/takeover.ts:393 | FALLBACK_TERMINAL_ROWS | 30 |
| extensions/pi/seat/ui/takeover.ts:195 | MIN_OVERLAY_BODY_ROWS | 6 |
| extensions/pi/seat/ui/takeover.ts:195 | OVERLAY_CHROME_ROWS | 5 |
| extensions/pi/seat/ui/takeover.ts:396 | MIN_VIEWPORT_ROWS | 6 |
| extensions/pi/seat/ui/takeover.ts:396 | VIEW_CHROME_ROWS | 8 |
| src/daemon/server/loop-watchdog.ts:11 | EVENT_LOOP_RESOLUTION_MS | 20 |
