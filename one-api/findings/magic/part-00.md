packages/orch/src/daemon/server/http-envelope.ts:85 | 10 | unit | LINE_FEED_BYTE | newline byte code at body boundary
packages/orch/src/daemon/server/http-envelope.ts:118 | 10 | unit | LINE_FEED_BYTE | newline byte code finds line end
packages/orch/src/retry.ts:22 | 4 | unit | INT32_BYTES | bytes in one Int32 cell for sleep
packages/orch/src/daemon/client/process.ts:150 | 50 | setting | new: timeouts.daemon_exit_poll_ms = 50 | milliseconds between checks for daemon exit
packages/orch/src/daemon/server/handlers/grant-signer.ts:47 | 16 | other | Random test token size in bytes; fixed | random bytes in signer test token
packages/orch/src/store/agent-rows.ts:366 | 8 | format | AGENT_NAME_ID_CHARS | id characters in a printed agent name
packages/orch/src/daemon/server/status-events.ts:58 | 80 | setting | new: monitor.task_chars = 80 | characters of a question in an event line
packages/orch/src/daemon/server/status-events.ts:60 | 80 | setting | new: monitor.task_chars = 80 | characters of a task in an event line
packages/orch/src/daemon/server/doctor/unclaimed-agents.ts:28 | 60_000 | unit | MS_PER_MINUTE | milliseconds per minute for age text
packages/orch/src/backends/shell-ready.ts:12 | 4 | unit | INT32_BYTES | bytes in one Int32 cell for sleep
packages/orch/src/daemon/server/doctor/presence.ts:15 | 1000 | unit | MS_PER_SECOND | milliseconds per second for age text
packages/orch/src/daemon/server/doctor/presence.ts:16 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute for age text
packages/orch/src/daemon/server/doctor/presence.ts:17 | 60 | unit | SECONDS_PER_MINUTE | minutes from seconds for age text
packages/orch/src/daemon/server/doctor/presence.ts:18 | 60 | unit | MINUTES_PER_HOUR | minutes per hour for age text
packages/orch/src/daemon/server/doctor/presence.ts:19 | 60 | unit | MINUTES_PER_HOUR | hours from minutes for age text
packages/orch/src/daemon/server/doctor/presence.ts:20 | 24 | unit | HOURS_PER_DAY | hours per day for age text
packages/orch/src/daemon/server/doctor/presence.ts:21 | 24 | unit | HOURS_PER_DAY | days from hours for age text
packages/orch/src/daemon/server/doctor/presence.ts:61 | 60 | setting | new: doctor.task_chars = 60 | characters of a task text in a doctor line
packages/orch/src/daemon/server/doctor/unrunnable-tasks.ts:37 | 86_400_000 | unit | MS_PER_DAY | milliseconds per day for task age
packages/orch/src/daemon/server/doctor/unrunnable-tasks.ts:42 | 60 | setting | new: doctor.task_chars = 60 | characters of a task text in a doctor line
packages/orch/src/daemon/server/doctor/shared.ts:6 | 64 | setting | new: doctor.command_output_mib = 64 | output buffer cap of a doctor command, MiB
packages/orch/src/daemon/server/doctor/shared.ts:6 | 1024 | unit | BYTES_PER_KIB | bytes per KiB in output buffer cap
packages/orch/src/daemon/server/doctor/shared.ts:6 | 1024 | unit | KIB_PER_MIB | KiB per MiB in output buffer cap
packages/orch/src/queue.ts:36 | 24 | setting | new: queue.stale_task_age_ms = 86_400_000 | hours factor of the stale task age default
packages/orch/src/queue.ts:36 | 60 | setting | new: queue.stale_task_age_ms = 86_400_000 | minutes factor of the stale task age default
packages/orch/src/queue.ts:36 | 60 | setting | new: queue.stale_task_age_ms = 86_400_000 | seconds factor of the stale task age default
packages/orch/src/queue.ts:36 | 1000 | setting | new: queue.stale_task_age_ms = 86_400_000 | milliseconds factor of the stale task age default
packages/orch/src/daemon/server/doctor/runtime.ts:18 | 0o755 | unit | EXECUTABLE_FILE_MODE | file mode of a rewritten entrypoint
packages/orch/src/daemon/server/doctor/runtime.ts:31 | 256 | other | Internal shebang read buffer; not tunable | bytes read to find a shebang line
packages/orch/src/daemon/server/doctor/runtime.ts:32 | 256 | other | Internal shebang read buffer; not tunable | bytes read from the file head
packages/orch/src/daemon/server/handlers/lifecycle.ts:276 | 1000 | unit | MS_PER_SECOND | milliseconds per second in reset error
packages/orch/extensions/pi/seat/ui/transcript.ts:34 | 10 | setting | new: transcript.min_wrap_cols = 10 | least columns a wrapped line keeps
packages/orch/extensions/pi/seat/ui/transcript.ts:52 | 200 | setting | new: transcript.tool_arg_chars = 200 | characters of a tool argument shown
packages/orch/src/daemon/server/handlers/table.ts:95 | 1000 | unit | MS_PER_SECOND | milliseconds per second in daemon uptime
packages/orch/src/util.ts:29 | 16 | other | Internal walk-up bound for an orch root; not tunable | directories searched above a file
packages/orch/src/util.ts:281 | 0o600 | unit | PRIVATE_FILE_MODE | default file mode of an exclusive file
packages/orch/src/util.ts:284 | 6 | other | Random staging-name suffix size in bytes; internal | random bytes in a staging file name
packages/orch/src/util.ts:326 | 0o777 | unit | MODE_BITS_MASK | permission bits mask of a directory
packages/orch/src/util.ts:326 | 0o700 | unit | PRIVATE_DIR_MODE | owner-only directory mode
packages/orch/src/util.ts:326 | 0o700 | unit | PRIVATE_DIR_MODE | owner-only directory mode
packages/orch/src/daemon/server/handlers/command-lock.ts:36 | 1000 | unit | MS_PER_SECOND | milliseconds per second in lock wait text
packages/orch/src/daemon/server/state.ts:71 | 200 | setting | new: timeouts.socket_answer_ms = 200 | milliseconds a liveness probe waits for orchd
packages/orch/src/policy/memory.ts:5 | 1024 | unit | BYTES_PER_KIB | bytes per KiB in memory size
packages/orch/src/policy/memory.ts:5 | 1024 | unit | KIB_PER_MIB | KiB per MiB in memory size
packages/orch/src/hosts/keys.ts:27 | 0o700 | unit | PRIVATE_DIR_MODE | owner-only directory mode for ssh keys
packages/orch/src/notify/format.ts:13 | 34 | unit | ANSI_FG_BLUE | ANSI foreground code for blue space color
packages/orch/src/notify/format.ts:13 | 32 | unit | ANSI_FG_GREEN | ANSI foreground code for green space color
packages/orch/src/notify/format.ts:13 | 33 | unit | ANSI_FG_YELLOW | ANSI foreground code for yellow space color
packages/orch/src/notify/format.ts:13 | 31 | unit | ANSI_FG_RED | ANSI foreground code for red space color
packages/orch/src/notify/format.ts:13 | 35 | unit | ANSI_FG_MAGENTA | ANSI foreground code for magenta space color
packages/orch/src/notify/format.ts:13 | 36 | unit | ANSI_FG_CYAN | ANSI foreground code for cyan space color
packages/orch/src/notify/format.ts:13 | 35 | unit | ANSI_FG_MAGENTA | ANSI foreground code for magenta space color
