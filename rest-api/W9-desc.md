Read first: rest-api/W3-haiku.md (the rules above its first section). You work in the shared checkout: touch only the files your task names.

## D16 Describe the settings sections
Edit packages/orch/src/settings/schema.ts: every section of SETTINGS_FILE_SCHEMA (the top-level keys: fleet, mail, queue, retention, lock, questions, monitor, monitor_tool, notification, and the rest) gets `.describe("<one sentence: what that group of settings controls>")` as the last call on its object schema, following rule 2 of rest-api/W3-haiku.md. A section whose value is a named schema (`.meta({ id })`) gets the description in that meta instead (rule 1): `CommandRule`'s meta needs one too.
Edit packages/orch/src/protocol/shapes/queue.ts: `TASK_OPTIONS.lane` gets a `.describe()` (or, when its value is the named LANE schema, give LANE a description in its meta in packages/orch/src/protocol/lane.ts).
Verify: src/settings/schema.ts src/protocol/shapes/queue.ts src/protocol/lane.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
