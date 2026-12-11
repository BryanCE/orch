packages/orch/src/daemon/client/process.ts:24 | 12 | daemon code-hash digest length | new: daemon.code_hash_length
packages/orch/src/daemon/client/process.ts:150 | 50 | process-exit polling delay and grace-period attempt divisor | new: timeouts.daemon_exit_poll_ms
packages/orch/src/daemon/client/process.ts:157 | 50 | process-exit retry delay | new: timeouts.daemon_exit_poll_ms
packages/orch/src/agent/peers.ts:156 | 120 | truncate peer status last-text display | new: counts.peer_last_text
packages/orch/src/agent/peers.ts:210 | 40 | truncate peer task display | new: counts.peer_task_text
packages/orch/src/daemon/server/held-ending.ts:37 | 10 | delayed held-screen ending callback | new: timeouts.held_ending_ms
packages/orch/src/daemon/server/replay.ts:29 | 1_000 | maximum replay event window | new: daemon.replay_window
packages/orch/src/daemon/server/events.ts:14 | 120_000 | repeated-event suppression window | new: daemon.repeat_window_ms
packages/orch/src/daemon/server/events.ts:59 | 1_000 | recent-transition map size threshold | new: daemon.recent_transition_limit
packages/orch/src/daemon/server/update.ts:54 | 4000 | cap captured install-command output | new: update.output_chars
packages/orch/src/daemon/server/outbox.ts:35 | 30_000 | maximum retry delay | new: daemon.outbox_retry_cap_ms
packages/orch/src/daemon/server/outbox.ts:35 | 500 | base outbox retry delay | new: daemon.outbox_retry_base_ms
packages/orch/src/daemon/server/outbox.ts:35 | 6 | maximum exponential retry exponent | new: daemon.outbox_retry_exponent_cap
packages/orch/src/daemon/server/state.ts:71 | 200 | daemon-status RPC timeout | timeouts.daemon_probe_ms
packages/orch/src/daemon/server/retention.ts:18 | 10 * 1024 * 1024 | maximum orch-owned JSONL log size | new: retention.log_max_bytes
packages/orch/src/daemon/server/spawn/tab-label.ts:24 | 99 | largest generated tab-label suffix | new: fleet.tab_label_number_max
packages/orch/src/daemon/server/spawn/tab-label.ts:27 | 100 | maximum tab-label generation attempts | new: fleet.tab_label_attempts
packages/orch/src/daemon/server/doctor/shared.ts:6 | 64 * 1024 * 1024 | maximum captured stdout/stderr buffer | new: doctor.command_output_bytes
packages/orch/src/daemon/server/doctor/runtime.ts:31 | 256 | bytes read to inspect an executable shebang | new: doctor.shebang_read_bytes
packages/orch/src/daemon/server/doctor/runtime.ts:32 | 256 | bytes read to inspect an executable shebang | new: doctor.shebang_read_bytes
packages/orch/src/daemon/server/loop-watchdog.ts:11 | 20 | event-loop delay histogram resolution | new: logging.event_loop_resolution_ms
packages/orch/src/agent/model-control.ts:20 | 8 | default model-registry retry attempts | new: daemon.model_registry_retry_attempts
packages/orch/src/agent/model-control.ts:20 | 250 | default model-registry retry delay | new: daemon.model_registry_retry_ms
packages/orch/src/commands/spawn/models.ts:30 | 5 | model-pin retry attempts | new: daemon.model_pin_retry_attempts
packages/orch/src/commands/spawn/models.ts:30 | 200 | model-pin retry delay | new: daemon.model_pin_retry_ms
packages/orch/src/commands/status/table.ts:142 | 50 | maximum last-text cell display length | new: counts.status_last_text
packages/orch/src/commands/status/table.ts:155 | 30 | maximum displayed cwd length | new: counts.status_cwd
packages/orch/src/commands/status/table.ts:155 | 24 | maximum displayed worktree length | new: counts.status_worktree
packages/orch/src/commands/status/table.ts:156 | 20 | maximum displayed branch length | new: counts.status_branch
packages/orch/src/commands/status/table.ts:167 | 40 | maximum displayed task length | new: counts.status_task
packages/orch/src/commands/status/table.ts:194 | 32 | owner column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:195 | 24 | branch column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 32 | name column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 10 | harness column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 30 | cwd column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 24 | worktree column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 20 | branch column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 32 | owner column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:203 | 12 | state column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 12 | ID column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 10 | ENV column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 32 | name column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 8 | TAB column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 6 | AGENT column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 20 | MODEL column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 10 | STATE column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 6 | COST column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 4 | CTX column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 24 | TASK column width cap | new: counts.status_column_width
packages/orch/src/commands/status/table.ts:208 | 34 | LAST column width cap | new: counts.status_column_width
