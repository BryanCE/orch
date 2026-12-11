packages/orch/src/commands/host.ts:81 | 16 | setting | new: hosts.name_width = 16 | Width of the NAME column.
packages/orch/src/commands/host.ts:81 | 32 | setting | new: hosts.dest_width = 32 | Width of the DEST column.
packages/orch/src/commands/host.ts:81 | 14 | setting | new: hosts.link_width = 14 | Width of the LINK column.
packages/orch/src/commands/host.ts:81 | 24 | setting | new: hosts.host_width = 24 | Width of the HOST column.
packages/orch/src/commands/host.ts:81 | 12 | setting | new: hosts.last_seen_width = 12 | Width of the LAST SEEN column.
packages/orch/src/commands/host.ts:81 | 80 | setting | new: hosts.reason_width = 80 | Width of the REASON column.
packages/orch/src/adapters/pi.ts:93 | 6 | unit | PI_MODEL_ROW_COLUMNS | Fewest columns a pi model row has.
packages/orch/src/policy/grant-sentence.ts:21 | 10 | format | GRANT_FIELD_LABEL_WIDTH | Pads each parameter name to one width.
packages/orch/extensions/pi/seat/domain.ts:27 | 1000 | unit | MS_PER_SECOND | Converts elapsed milliseconds to seconds.
packages/orch/extensions/pi/seat/domain.ts:28 | 60 | unit | SECONDS_PER_MINUTE | Converts seconds into whole minutes.
packages/orch/extensions/pi/seat/domain.ts:29 | 60 | unit | SECONDS_PER_MINUTE | Keeps seconds left after whole minutes.
packages/orch/src/format.ts:6 | 16 | format | MINUTE_STAMP_CHARS | Keeps the minute-precision timestamp prefix.
packages/orch/src/format.ts:6 | 19 | format | SECOND_STAMP_CHARS | Keeps the second-precision timestamp prefix.
packages/orch/src/format.ts:21 | 1000 | unit | MS_PER_SECOND | Converts elapsed milliseconds to seconds.
packages/orch/src/format.ts:22 | 60 | unit | SECONDS_PER_MINUTE | Ends the seconds-only age range.
packages/orch/src/format.ts:23 | 3600 | unit | SECONDS_PER_HOUR | Ends the minutes-only age range.
packages/orch/src/format.ts:23 | 60 | unit | SECONDS_PER_MINUTE | Converts seconds into whole minutes.
packages/orch/src/format.ts:24 | 86400 | unit | SECONDS_PER_DAY | Ends the hours-only age range.
packages/orch/src/format.ts:24 | 3600 | unit | SECONDS_PER_HOUR | Converts seconds into whole hours.
packages/orch/src/format.ts:25 | 86400 | unit | SECONDS_PER_DAY | Converts seconds into whole days.
packages/orch/src/backends/herdr/hud.ts:84 | 36 | unit | BASE36_RADIX | Radix for a random id suffix.
packages/orch/src/backends/herdr/hud.ts:205 | 1000 | other | Epoch milliseconds scaled to seed a sequence | Scales the start time so sequence numbers rise.
packages/orch/src/daemon/client/reach.ts:69 | 50 | setting | new: timeouts.probe_floor_ms = 50 | Minimum budget for one daemon probe.
packages/orch/src/daemon/client/reach.ts:77 | 50 | setting | new: timeouts.daemon_probe_poll_ms = 50 | Pause between daemon probes while waiting.
packages/orch/src/daemon/client/reach.ts:199 | 3000 | setting | new: timeouts.wedged_grace_ms = 3000 | Grace before killing a wedged daemon.
packages/orch/src/backends/orca/index.ts:76 | 96 | unit | CONTROL_CODE_OFFSET | Maps C-a through C-z to bytes 1-26.
packages/orch/src/backends/herdr/notify.ts:16 | 4 | unit | INT32_BYTES | Byte size of the wait cell.
packages/orch/src/backends/herdr/index.ts:80 | 32 | unit | HERDR_PANE_NAME_MAX | Pane name length, fixed by herdr's grammar.
packages/orch/src/commands/panes.ts:158 | 12 | setting | new: tabs.with_home_id_width = 12 | Width of the TAB column, with HOME.
packages/orch/src/commands/panes.ts:158 | 20 | setting | new: tabs.with_home_label_width = 20 | Width of the LABEL column, with HOME.
packages/orch/src/commands/panes.ts:158 | 4 | setting | new: tabs.with_home_num_width = 4 | Width of the NUM column, with HOME.
packages/orch/src/commands/panes.ts:158 | 5 | setting | new: tabs.with_home_panes_width = 5 | Width of the PANES column, with HOME.
packages/orch/src/commands/panes.ts:158 | 10 | setting | new: tabs.with_home_status_width = 10 | Width of the STATUS column, with HOME.
packages/orch/src/commands/panes.ts:158 | 12 | setting | new: tabs.with_home_home_width = 12 | Width of the HOME column.
packages/orch/src/commands/panes.ts:158 | 12 | setting | new: tabs.without_home_id_width = 12 | Width of the TAB column, without HOME.
packages/orch/src/commands/panes.ts:158 | 20 | setting | new: tabs.without_home_label_width = 20 | Width of the LABEL column, without HOME.
packages/orch/src/commands/panes.ts:158 | 4 | setting | new: tabs.without_home_num_width = 4 | Width of the NUM column, without HOME.
packages/orch/src/commands/panes.ts:158 | 5 | setting | new: tabs.without_home_panes_width = 5 | Width of the PANES column, without HOME.
packages/orch/src/commands/panes.ts:158 | 10 | setting | new: tabs.without_home_status_width = 10 | Width of the STATUS column, without HOME.
packages/orch/src/adapters/opencode-server.ts:194 | 300 | setting | new: servers.error_chars = 300 | Characters of an error body kept.
packages/orch/src/adapters/opencode-server.ts:257 | 32 | other | Random bytes in the opencode server password | Byte count of the server password entropy.
packages/orch/src/commands/status/table.ts:142 | 50 | setting | new: status.last_cell_chars = 50 | Length of the LAST cell text.
packages/orch/src/commands/status/table.ts:155 | 30 | setting | new: status.human_cwd_cell_chars = 30 | Length of the human CWD cell text.
packages/orch/src/commands/status/table.ts:155 | 24 | setting | new: status.human_worktree_cell_chars = 24 | Length of the human WORKTREE cell text.
packages/orch/src/commands/status/table.ts:156 | 20 | setting | new: status.human_branch_cell_chars = 20 | Length of the human BRANCH cell text.
packages/orch/src/commands/status/table.ts:167 | 40 | setting | new: status.task_cell_chars = 40 | Length of the TASK cell text.
packages/orch/src/commands/status/table.ts:194 | 32 | setting | new: status.standard_owner_cap_chars = 32 | Cap on the OWNER column, standard table.
packages/orch/src/commands/status/table.ts:195 | 24 | setting | new: status.standard_branch_cap_chars = 24 | Cap on the BRANCH column, standard table.
packages/orch/src/commands/status/table.ts:203 | 32 | setting | new: status.human_name_cap_chars = 32 | Cap on the NAME column, human table.
packages/orch/src/commands/status/table.ts:203 | 10 | setting | new: status.human_harness_cap_chars = 10 | Cap on the HARNESS column, human table.
packages/orch/src/commands/status/table.ts:203 | 30 | setting | new: status.human_cwd_cap_chars = 30 | Cap on the CWD column, human table.
packages/orch/src/commands/status/table.ts:203 | 24 | setting | new: status.human_worktree_cap_chars = 24 | Cap on the WORKTREE column, human table.
