packages/orch/src/commands/status/table.ts:203 | 20 | setting | new: status.human_branch_chars = 20 | human-view BRANCH cell text cap
packages/orch/src/commands/status/table.ts:203 | 32 | setting | new: status.owner_chars = 32 | OWNER cell text cap
packages/orch/src/commands/status/table.ts:203 | 12 | setting | new: status.human_state_chars = 12 | human-view STATE cell text cap
packages/orch/src/commands/status/table.ts:208 | 12 | setting | new: status.id_chars = 12 | ID cell text cap
packages/orch/src/commands/status/table.ts:208 | 10 | setting | new: status.env_chars = 10 | ENV cell text cap
packages/orch/src/commands/status/table.ts:208 | 32 | setting | new: status.name_chars = 32 | NAME cell text cap
packages/orch/src/commands/status/table.ts:208 | 8 | setting | new: status.tab_chars = 8 | TAB cell text cap
packages/orch/src/commands/status/table.ts:208 | 6 | setting | new: status.agent_chars = 6 | AGENT cell text cap
packages/orch/src/commands/status/table.ts:208 | 20 | setting | new: status.model_chars = 20 | MODEL cell text cap
packages/orch/src/commands/status/table.ts:208 | 10 | setting | new: status.state_chars = 10 | machine-view STATE cell text cap
packages/orch/src/commands/status/table.ts:208 | 6 | setting | new: status.cost_chars = 6 | COST cell text cap
packages/orch/src/commands/status/table.ts:208 | 4 | setting | new: status.ctx_chars = 4 | CTX cell text cap
packages/orch/src/commands/status/table.ts:208 | 24 | setting | new: status.task_chars = 24 | TASK cell text cap
packages/orch/src/commands/status/table.ts:208 | 34 | setting | new: status.last_chars = 34 | LAST cell text cap
packages/orch/src/daemon/server/retention.ts:16 | 24 | unit | HOURS_PER_DAY | hours per day in the day length
packages/orch/src/daemon/server/retention.ts:16 | 60 | unit | MINUTES_PER_HOUR | minutes per hour in the day length
packages/orch/src/daemon/server/retention.ts:16 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute in the day length
packages/orch/src/daemon/server/retention.ts:16 | 1000 | unit | MS_PER_SECOND | milliseconds per second in the day length
packages/orch/src/daemon/server/retention.ts:18 | 10 | setting | new: retention.logs_max_mib = 10 | log file size cap, in MiB
packages/orch/src/daemon/server/retention.ts:18 | 1024 | unit | BYTES_PER_KIB | bytes per KiB in the log size cap
packages/orch/src/daemon/server/retention.ts:18 | 1024 | unit | KIB_PER_MIB | KiB per MiB in the log size cap
packages/orch/src/adapters/model-catalogue.ts:16 | 32 | setting | new: catalogue.output_max_mib = 32 | harness listing output cap, in MiB
packages/orch/src/adapters/model-catalogue.ts:16 | 1024 | unit | BYTES_PER_KIB | bytes per KiB in the listing cap
packages/orch/src/adapters/model-catalogue.ts:16 | 1024 | unit | KIB_PER_MIB | KiB per MiB in the listing cap
packages/orch/src/adapters/model-catalogue.ts:23 | 24 | unit | HOURS_PER_DAY | hours per day in the refresh window
packages/orch/src/adapters/model-catalogue.ts:23 | 60 | unit | MINUTES_PER_HOUR | minutes per hour in the refresh window
packages/orch/src/adapters/model-catalogue.ts:23 | 60 | unit | SECONDS_PER_MINUTE | seconds per minute in the refresh window
packages/orch/src/adapters/model-catalogue.ts:23 | 1000 | unit | MS_PER_SECOND | milliseconds per second in the refresh window
packages/orch/extensions/claude/asks.ts:54 | 400 | setting | new: questions.question_chars = 400 | permission question text kept length
packages/orch/src/setup/doctor-wizard.ts:14 | 5 | format | STATUS_WORD_WIDTH | pads the status word column
packages/orch/src/setup/doctor-wizard.ts:14 | 24 | format | CHECK_LABEL_WIDTH | pads the check label column
packages/orch/src/agent/harness-bridge.ts:24 | 12 | unit | HASH_LENGTH | digest hex length; exists unexported in daemon/client/process.ts
packages/orch/extensions/pi/monitor/ui.ts:214 | 3 | format | MIN_OUTPUT_BOX_ROWS | minimum rows in the output box
packages/orch/extensions/pi/monitor/ui.ts:214 | 30 | other | Terminal row count assumed when none is reported | fallback height of the monitor panel
packages/orch/extensions/pi/monitor/ui.ts:243 | 4 | format | BOX_CHROME_COLUMNS | border and padding columns around box text
packages/orch/src/commands/spawn/index.ts:65 | 4 | format | MIN_COLUMN_WIDTH | minimum width of the handle column
packages/orch/src/commands/spawn/index.ts:66 | 4 | format | MIN_COLUMN_WIDTH | minimum width of the name column
packages/orch/src/commands/results.ts:206 | 4 | format | COST_DECIMAL_PLACES | decimal places of the printed cost
packages/orch/src/commands/results.ts:242 | 4 | format | COST_DECIMAL_PLACES | decimal places of the printed cost
packages/orch/src/commands/council.ts:133 | 30 | setting | new: council.member_chars = 30 | MEMBER column text cap
packages/orch/src/commands/council.ts:133 | 40 | setting | new: council.model_chars = 40 | MODEL column text cap
packages/orch/src/commands/council.ts:133 | 8 | setting | new: council.round_chars = 8 | round score column text cap
packages/orch/src/commands/council.ts:133 | 10 | setting | new: council.cost_chars = 10 | COST column text cap
packages/orch/src/commands/models.ts:92 | 4 | setting | new: models.index_chars = 4 | index column text cap
packages/orch/src/commands/models.ts:92 | 48 | setting | new: models.spec_chars = 48 | MODEL column text cap
packages/orch/src/commands/models.ts:92 | 40 | setting | new: models.label_chars = 40 | LABEL column text cap
packages/orch/src/commands/models.ts:92 | 14 | setting | new: models.marks_chars = 14 | MARKS column text cap
packages/orch/src/commands/doctor.ts:73 | 8 | setting | new: doctor.status_chars = 8 | STATUS column text cap
packages/orch/src/commands/doctor.ts:73 | 24 | setting | new: doctor.check_chars = 24 | CHECK column text cap
packages/orch/src/commands/settings.ts:86 | 20 | format | MODEL_ROW_LABEL_WIDTH | pads the model list row label
packages/orch/src/commands/settings.ts:90 | 3 | setting | new: settings_file.suggestion_count = 3 | how many key suggestions show
packages/orch/src/commands/settings.ts:331 | 8 | format | NOTIFY_ID_WIDTH | pads the notify sink id column
