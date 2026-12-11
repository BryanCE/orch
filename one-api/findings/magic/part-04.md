packages/orch/src/commands/settings.ts:331 | 26 | setting | new: output.notify_on_width = 26 | "on" column width, notify rows
packages/orch/src/commands/settings.ts:345 | 8 | setting | new: output.notify_sink_width = 8 | "sink" column width, notify header
packages/orch/src/commands/settings.ts:345 | 26 | setting | new: output.notify_on_width = 26 | "on" column width, notify header
packages/orch/src/commands/review.ts:41 | 20 | setting | new: output.review_target_width = 20 | TARGET column width
packages/orch/src/commands/review.ts:41 | 24 | setting | new: output.review_branch_width = 24 | BRANCH column width
packages/orch/src/commands/review.ts:41 | 5 | setting | new: output.review_ahead_width = 5 | AHEAD column width
packages/orch/src/commands/review.ts:41 | 40 | setting | new: output.review_task_width = 40 | TASK column width
packages/orch/src/commands/review.ts:41 | 60 | setting | new: output.review_summary_width = 60 | SUMMARY column width
packages/orch/src/commands/control.ts:94 | 60 | setting | new: output.steer_echo_chars = 60 | steer text length in reported echo
packages/orch/src/commands/grant.ts:34 | 10 | setting | new: output.grant_label_width = 10 | "on host" label column width
packages/orch/src/commands/grant.ts:61 | 60_000 | unit | MS_PER_MINUTE | ms per minute, to minutes
packages/orch/src/commands/lock.ts:24 | 1000 | unit | MS_PER_SECOND | ms per second, in wait message
packages/orch/src/commands/lock.ts:43 | 127 | unit | EXIT_COMMAND_NOT_FOUND | exit code when command cannot start
packages/orch/src/commands/lock.ts:44 | 128 | unit | EXIT_SIGNAL_BASE | exit code when a signal ends the child
packages/orch/src/settings/watch.ts:28 | 250 | setting | new: settings_file.debounce_ms = 250 | wait after a change before reading
packages/orch/src/settings/watch.ts:29 | 5_000 | setting | new: settings_file.poll_ms = 5_000 | poll interval for the settings file
packages/orch/src/commands/queue.ts:28 | 36 | format | UUID_CHARS | width of a random UUID task id
packages/orch/src/commands/queue.ts:28 | 10 | setting | new: output.queue_state_width = 10 | STATE column width
packages/orch/src/commands/queue.ts:28 | 16 | setting | new: output.queue_lane_width = 16 | LANE column width
packages/orch/src/commands/queue.ts:28 | 8 | setting | new: output.queue_attempts_width = 8 | ATTEMPTS column width
packages/orch/src/commands/queue.ts:28 | 16 | setting | new: output.queue_agent_width = 16 | AGENT column width
packages/orch/src/commands/queue.ts:28 | 60 | setting | new: output.queue_task_width = 60 | TASK column width
packages/orch/src/commands/queue.ts:28 | 40 | setting | new: output.queue_error_width = 40 | ERROR column width
packages/orch/src/setup/smoke.ts:82 | 500 | setting | new: timeouts.smoke_poll_ms = 500 | pause between smoke result polls
packages/orch/src/setup/smoke.ts:88 | 1000 | unit | MS_PER_SECOND | ms per second, in timeout message
packages/orch/src/agent/tools.ts:129 | 36 | unit | RADIX_BASE36 | radix for the random question id
packages/orch/src/agent/tools.ts:129 | 10 | other | slice end; the question id is 8 characters | end index of the random question id
packages/orch/src/agent/tools.ts:132 | 200 | setting | new: questions.text_chars = 200 | question text length sent to the daemon
packages/orch/src/agent/tools.ts:153 | 60 | setting | new: questions.notice_repeat_ms = 60_000 | repeat interval of a pending question notice
packages/orch/src/agent/tools.ts:153 | 1000 | unit | MS_PER_SECOND | ms per second, in repeat interval
packages/orch/src/agent/tools.ts:315 | 1000 | unit | MS_PER_SECOND | ms per second, in shell timeout lock wait
packages/orch/src/commands/runs.ts:19 | 1000 | unit | MS_PER_SECOND | ms per second, to run seconds
packages/orch/src/commands/runs.ts:20 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute, minute cutoff
packages/orch/src/commands/runs.ts:20 | 10 | format | DECIMAL_SECONDS_LIMIT | below this, duration prints one decimal
packages/orch/src/commands/runs.ts:21 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute, to minutes
packages/orch/src/commands/runs.ts:22 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute, remainder seconds
packages/orch/src/commands/runs.ts:47 | 60 | setting | new: output.task_chars = 60 | task text length in runs rows
packages/orch/src/commands/runs.ts:49 | 19 | format | TIMESTAMP_SECOND_WIDTH | width of a second-precision timestamp
packages/orch/src/commands/runs.ts:49 | 10 | setting | new: output.runs_duration_width = 10 | DURATION column width
packages/orch/src/commands/runs.ts:49 | 30 | setting | new: output.runs_agent_width = 30 | AGENT column width
packages/orch/src/commands/runs.ts:49 | 28 | setting | new: output.runs_model_width = 28 | MODEL column width
packages/orch/src/commands/runs.ts:49 | 12 | setting | new: output.runs_state_width = 12 | STATE column width
packages/orch/src/commands/runs.ts:49 | 10 | setting | new: output.runs_cost_width = 10 | COST column width
packages/orch/src/commands/runs.ts:49 | 14 | setting | new: output.runs_tokens_width = 14 | TOKENS column width
packages/orch/src/commands/runs.ts:49 | 60 | setting | new: output.task_chars = 60 | TASK column width, same key as runs.ts:47
packages/orch/src/agent/peers.ts:156 | 120 | setting | new: output.peer_last_text_chars = 120 | last-text length in peer status
packages/orch/src/agent/peers.ts:210 | 40 | setting | new: output.peer_task_chars = 40 | task text length in peer line
packages/orch/src/daemon/server/rpc.ts:380 | 32 | unit | TOKEN_BYTES | random bytes in the daemon token
packages/orch/src/daemon/server/rpc.ts:382 | 0o600 | unit | OWNER_ONLY_FILE_MODE | file mode, owner read and write only
