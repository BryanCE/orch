packages/orch/src/notify/format.ts:13 | 34 | unit | ANSI_FG_BLUE | ANSI blue foreground for one space color
packages/orch/src/notify/format.ts:19 | 16777619 | unit | FNV_32_PRIME | FNV-1a 32-bit hash prime
packages/orch/src/daemon/server/loop-watchdog.ts:16 | 1e6 | unit | NS_PER_MS | Nanoseconds per millisecond for histogram max
packages/orch/src/daemon/server/loop-watchdog.ts:27 | 1e6 | unit | NS_PER_MS | Nanoseconds per millisecond for histogram mean
packages/orch/src/daemon/server/loop-watchdog.ts:28 | 99 | format | P99_PERCENTILE | Percentile in the p99DelayMs log field
packages/orch/src/daemon/server/loop-watchdog.ts:28 | 1e6 | unit | NS_PER_MS | Nanoseconds per millisecond for histogram p99
packages/orch/src/daemon/server/handlers/relaunch.ts:41 | 1000 | unit | MS_PER_SECOND | Milliseconds per second for the ready wait
packages/orch/src/hosts/identity.ts:37 | 32 | unit | HOST_ID_HEX_LENGTH | Hex characters in the published host id
packages/orch/src/daemon/server/outbox.ts:35 | 30_000 | setting | new: daemon.outbox_retry_cap_ms = 30000 | Longest wait between outbox write retries
packages/orch/src/daemon/server/outbox.ts:35 | 500 | setting | new: daemon.outbox_retry_base_ms = 500 | First wait before an outbox write retry
packages/orch/src/daemon/server/outbox.ts:35 | 6 | setting | new: daemon.outbox_retry_doublings = 6 | Most doublings of the outbox retry wait
packages/orch/src/shared/render-view-entry.ts:8 | 8 | format | CLOCK_TIME_LENGTH | Length of the hh:mm:ss clock text
packages/orch/src/shared/render-view-entry.ts:16 | 200 | setting | new: results.text_chars = 200 | Characters of a user turn kept in a row
packages/orch/src/shared/render-view-entry.ts:20 | 200 | setting | new: results.text_chars = 200 | Characters of an assistant turn kept in a row
packages/orch/src/shared/render-view-entry.ts:22 | 60 | setting | new: results.tool_arg_chars = 60 | Characters of a tool argument kept in a row
packages/orch/src/shared/render-view-entry.ts:28 | 120 | setting | new: results.tool_result_chars = 120 | Characters of a tool result kept in a row
packages/orch/src/protocol/discovery.ts:41 | 65535 | unit | TCP_PORT_MAX | Largest TCP port number
packages/orch/src/setup/skills.ts:103 | 12 | other | Hex characters kept of a skill content digest | Shortens the digest used for comparison
packages/orch/src/daemon/server/update.ts:54 | -4000 | setting | new: update.output_chars = 4000 | Characters of install output kept for errors
packages/orch/src/tui/screen.ts:1 | 27 | unit | ASCII_ESC | ASCII escape byte that starts terminal sequences
packages/orch/src/tui/screen.ts:5 | 3 | unit | ASCII_ETX | ASCII end-of-text byte, the Ctrl-C key
packages/orch/src/commands/daemon.ts:42 | 5000 | setting | daemon.request_timeout_ms | Wait for the daemon-status answer
packages/orch/src/commands/daemon.ts:47 | 5000 | setting | new: timeouts.daemon_wait_ms = 5000 | Total wait for orchd to come back
packages/orch/src/commands/daemon.ts:53 | 300 | setting | new: timeouts.daemon_wait_try_ms = 300 | Limit on one status probe in that wait
packages/orch/src/commands/daemon.ts:147 | 3000 | setting | new: timeouts.daemon_stop_grace_ms = 3000 | Wait after SIGTERM for a wedged orchd
packages/orch/src/commands/daemon.ts:199 | 5000 | setting | new: timeouts.daemon_stop_grace_ms = 5000 (line 147 uses 3000 for this key) | Wait after SIGTERM when stopping orchd
packages/orch/src/cli/detach-key.ts:11 | 0x1f | unit | CTRL_CHAR_MASK | Maps a letter to its control byte
packages/orch/src/daemon/server/events.ts:59 | 1_000 | setting | new: daemon.transition_memory_entries = 1000 | Transitions kept before old ones are pruned
packages/orch/src/settings/view.ts:15 | 27 | unit | ASCII_ESC | ASCII escape byte that starts terminal sequences
packages/orch/src/settings/view.ts:22 | 27 | unit | ASCII_ESC | ASCII escape byte in the SGR pattern
packages/orch/src/settings/view.ts:81 | 3 | format | ELLIPSIS_LENGTH | Length of the ellipsis that marks cut text
packages/orch/src/settings/view.ts:115 | 3 | format | FOCUS_PREFIX_WIDTH | Width of the focus marker before each row
packages/orch/src/settings/view.ts:252 | 3 | other | Minimum list rows kept in the repair screen | Floor on the list window's row budget
packages/orch/src/settings/view.ts:258 | 24 | format | REPAIR_HEADER_WIDTH | Width of fixed header text before the file name
packages/orch/src/settings/view.ts:315 | 3 | other | Minimum list rows kept in the settings screen | Floor on the list window's row budget
packages/orch/src/settings/view.ts:321 | 17 | format | SETTINGS_HEADER_WIDTH | Width of fixed header text before the file name
packages/orch/src/hosts/link.ts:654 | 0.5 | other | Lowest share of the retry ceiling a wait takes | Random retry wait: half to full ceiling
packages/orch/src/setup/composition.ts:285 | 11 | format | MODEL_LABEL_PAD | Column that aligns the model value text
packages/orch/src/daemon/server/held-ending.ts:37 | 10 | setting | new: daemon.restart_handoff_ms = 10 | Delay before orchd hands over to new code
packages/orch/extensions/pi/seat/ui/takeover.ts:180 | 3 | format | LABEL_CHROME_WIDTH | Columns of spaces and rule beside a title
packages/orch/extensions/pi/seat/ui/takeover.ts:192 | 30 | other | Terminal row count when none is reported | Fallback row count for the overlay
packages/orch/extensions/pi/seat/ui/takeover.ts:195 | 6 | other | Smallest overlay body height, in rows | Floor on the overlay body height
packages/orch/extensions/pi/seat/ui/takeover.ts:195 | 5 | other | Rows the overlay frame takes beside its body | Frame chrome rows around the body
packages/orch/extensions/pi/seat/ui/takeover.ts:201 | 4 | format | HEADER_EDGE_WIDTH | Spaces around the header line, two per side
packages/orch/extensions/pi/seat/ui/takeover.ts:339 | 50 | setting | new: timeouts.repaint_ms = 50 | Minimum gap between two repaints
packages/orch/extensions/pi/seat/ui/takeover.ts:393 | 30 | other | Terminal row count when none is reported | Fallback row count for the view
packages/orch/extensions/pi/seat/ui/takeover.ts:396 | 6 | other | Smallest viewport height, in rows | Floor on the viewport height
packages/orch/extensions/pi/seat/ui/takeover.ts:396 | 8 | other | Rows the view leaves for chrome and overlay | Seven chrome rows plus one overlay row
packages/orch/src/policy/model.ts:63 | 5 | setting | new: models.nearest_listed = 5 | Models named in a refusal, nearest first
packages/orch/src/settings/storage.ts:79 | 4 | unit | INT32_BYTES | Bytes in one 32-bit integer
packages/orch/src/commands/host.ts:40 | 1_000 | unit | MS_PER_SECOND | Milliseconds per second for the connect timeout
packages/orch/src/commands/host.ts:73 | 1_000 | unit | MS_PER_SECOND | Milliseconds per second, shown as seconds
