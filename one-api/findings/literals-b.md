src/settings/watch.ts:28 | 250 | default settings-file debounce (ms) | new: settings_file.debounce_ms
src/settings/watch.ts:29 | 5_000 | default settings-file polling interval (ms) | new: settings_file.poll_ms
src/config.ts:7 | 5_000 | plexer command timeout (ms) | new: timeouts.plexer_command_ms
src/config.ts:9 | 3_000 | plexer list timeout (ms) | new: timeouts.plexer_list_ms
src/config.ts:11 | 2_000 | plexer HUD read timeout (ms) | new: timeouts.plexer_hud_ms
src/config.ts:13 | 500 | plexer HUD socket-write timeout (ms) | new: timeouts.plexer_hud_socket_ms
src/config.ts:15 | 30_000 | plexer agent-start timeout (ms) | new: timeouts.plexer_agent_start_ms
src/config.ts:17 | 1_500 | plexer list-cache lifetime (ms) | new: timeouts.plexer_list_cache_ms
src/config.ts:19 | 250 | plexer status polling interval (ms) | new: timeouts.plexer_status_poll_ms
src/backends/tool-exec.ts:16 | 4 | default tool-execution retry attempts | new: retries.tool_exec_attempts
src/backends/tool-exec.ts:16 | 250 | default tool-execution retry delay (ms) | new: retries.tool_exec_delay_ms
src/backends/tool-exec.ts:16 | 2 | default tool-execution retry backoff multiplier | new: retries.tool_exec_backoff
src/control/close-attempt.ts:20 | 40 | attempts to confirm a closed process | new: retries.close_attempts
src/control/close-attempt.ts:20 | 50 | close-confirmation retry delay (ms) | new: retries.close_delay_ms
src/retry.ts:4 | 3 | default retry attempts | new: retries.default_attempts
src/retry.ts:4 | 250 | default retry delay (ms) | new: retries.default_delay_ms
src/retry.ts:4 | 3 | default retry backoff multiplier | new: retries.default_backoff
src/queue.ts:36 | 24 * 60 * 60 * 1000 | stale-task age threshold (ms) | new: queue.stale_task_age_ms
src/agent/tools.ts:153 | 60 * 1000 | interval to re-notify a blocked agent (ms) | new: questions.renag_ms
src/adapters/model-catalogue.ts:13 | 60_000 | model-catalogue command timeout (ms) | new: timeouts.model_catalogue_ms
src/adapters/model-catalogue.ts:16 | 32 * 1024 * 1024 | maximum model-catalogue output bytes | new: limits.model_catalogue_bytes
src/adapters/model-catalogue.ts:19 | 2 | model-catalogue retry attempts | new: retries.model_catalogue_attempts
src/adapters/model-catalogue.ts:19 | 500 | model-catalogue retry delay (ms) | new: retries.model_catalogue_delay_ms
src/adapters/model-catalogue.ts:19 | 2 | model-catalogue retry backoff multiplier | new: retries.model_catalogue_backoff
src/adapters/model-catalogue.ts:23 | 24 * 60 * 60 * 1000 | model-catalogue refresh interval (ms) | new: catalogue.refresh_ms
src/adapters/model-catalogue.ts:27 | 60_000 | retry delay after catalogue refresh failure (ms) | new: catalogue.retry_ms
src/daemon/server/events.ts:14 | 120_000 | duplicate-transition suppression window (ms) | new: daemon.event_repeat_window_ms
src/daemon/server/events.ts:59 | 1_000 | maximum remembered recent transitions | new: limits.recent_transitions
src/daemon/server/retention.ts:18 | 10 * 1024 * 1024 | maximum orch log size (bytes) | new: retention.log_max_bytes
src/daemon/server/spawn/tab-label.ts:24 | 99 | highest random tab-label number | new: spawn.tab_number_max
src/daemon/server/spawn/tab-label.ts:27 | 100 | tab-label generation attempts | new: spawn.tab_label_attempts
src/daemon/server/doctor/shared.ts:6 | 64 * 1024 * 1024 | maximum captured output bytes for doctor commands | new: limits.doctor_output_bytes
src/commands/daemon.ts:42 | 5000 | default daemon-status RPC timeout (ms) | new: timeouts.daemon_status_ms
src/commands/daemon.ts:47 | 5000 | daemon-ready wait deadline (ms) | new: timeouts.daemon_ready_ms
src/commands/daemon.ts:58 | 100 | daemon-ready polling attempt limit | new: retries.daemon_ready_attempts
src/commands/daemon.ts:59 | 50 | daemon-ready polling delay (ms) | new: timeouts.daemon_ready_poll_ms
src/daemon/client/reach.ts:48 | 1_000 | grace period for a daemon to bind after start (ms) | new: timeouts.daemon_bind_grace_ms
src/daemon/client/reach.ts:49 | 5_000 | grace period for a started daemon to become reachable (ms) | new: timeouts.daemon_start_grace_ms
src/daemon/client/reach.ts:77 | 50 | daemon-start probe polling delay (ms) | new: timeouts.daemon_probe_poll_ms
src/daemon/client/process.ts:157 | 50 | process-exit polling delay (ms) | new: timeouts.process_exit_poll_ms
src/daemon/server/ownership.ts:43 | 2 | attempts to acquire ownership lock | new: retries.ownership_attempts
src/daemon/server/terminal-relaunch.ts:32 | 1 | retry backoff multiplier for terminal relaunch probe | new: retries.terminal_relaunch_backoff
src/daemon/server/handlers/wait.ts:20 | 1 | retry backoff multiplier while waiting for agent state | new: retries.agent_wait_backoff
src/daemon/server/handlers/lifecycle.ts:273 | 1 | retry backoff multiplier while awaiting idle after reset | new: retries.reset_idle_backoff
src/process-identity.ts:11 | 5_000 | process identity field-read timeout (ms) | new: timeouts.process_identity_read_ms
src/agent/model-control.ts:20 | 8 | model-registry retry attempts | new: retries.model_registry_attempts
src/agent/model-control.ts:20 | 250 | model-registry retry delay (ms) | new: retries.model_registry_delay_ms
src/agent/model-control.ts:20 | 1 | model-registry retry backoff multiplier | new: retries.model_registry_backoff
src/backends/herdr/cli.ts:68 | 5 | herdr busy-command retry attempts | new: retries.herdr_busy_attempts
src/backends/herdr/cli.ts:69 | 500 | herdr busy-command retry delay (ms) | new: retries.herdr_busy_delay_ms
src/backends/herdr/cli.ts:70 | 2 | herdr busy-command retry backoff multiplier | new: retries.herdr_busy_backoff
src/backends/herdr/notify.ts:41 | 4 | notification busy retry count | new: retries.herdr_notify_attempts
src/backends/herdr/notify.ts:46 | 2500 | notification busy retry wait (ms) | new: retries.herdr_notify_delay_ms
src/commands/spawn/models.ts:30 | 5 | model-pin retry attempts | new: retries.model_pin_attempts
src/commands/spawn/models.ts:30 | 200 | model-pin retry delay (ms) | new: retries.model_pin_delay_ms
src/commands/spawn/models.ts:30 | 2 | model-pin retry backoff multiplier | new: retries.model_pin_backoff
src/agent/presence.ts:19 | 400 | maximum presence last-text characters | new: presence.last_text_chars
src/worker-prompt.ts:174 | 200 | maximum worker-task prompt characters | new: workers.task_max_chars
extensions/claude/mod-api.ts:6 | 600_000 | maximum Claude extension HTTP timeout (ms) | new: timeouts.http_max_ms
extensions/claude/tool-gate.ts:11 | 120_000 | default Claude shell-tool timeout (ms) | new: timeouts.shell_default_ms
extensions/claude/tool-gate.ts:12 | 600_000 | maximum Claude shell-tool timeout (ms) | new: timeouts.shell_max_ms
extensions/claude/hooks.ts:33 | 400 | maximum text sent by Claude hooks (characters) | new: presence.last_text_chars
extensions/claude/mod.ts:26 | 400 | maximum Claude text reported to orch (characters) | new: presence.last_text_chars
extensions/codex/index.ts:23 | 400 | maximum Codex text reported to orch (characters) | new: presence.last_text_chars
extensions/pi/ui/live-render.ts:3 | 1000 | live UI redraw interval (ms) | new: ui.live_render_interval_ms
extensions/pi/seat/ui/transcript.ts:72 | 1_000 | transcript read-cache lifetime (ms) | new: ui.transcript_read_ttl_ms
extensions/pi/seat/manager.ts:18 | 128 | maximum tracked seats | new: limits.tracked_seats
extensions/pi/seat/manager.ts:19 | 4_096 | maximum seat task-text length (characters) | new: limits.seat_task_chars
extensions/pi/seat/manager.ts:33 | 1_000 | seat enrichment cache lifetime (ms) | new: ui.seat_enrich_ttl_ms
extensions/pi/monitor/watch.ts:39 | 60_000 | milliseconds per minute used for monitor rate accounting | new: monitor.minute_ms
src/backends/herdr/hud.ts:26 | 32 | maximum herdr HUD task-status characters | new: limits.herdr_status_chars
src/setup/wizard.ts:12 | 15 | maximum model-picker items before search mode | new: settings.model_picker_max_items
src/setup/smoke.ts:82 | 500 | pause between setup smoke steps (ms) | new: timeouts.setup_smoke_delay_ms
src/hosts/keys.ts:76 | 22 | default SSH port | new: hosts.default_port
