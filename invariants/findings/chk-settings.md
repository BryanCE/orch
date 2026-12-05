## I-settings-1 settings.json has exactly one accepted schema stamp and a required declared runtime
Verdict: confirmed
Why: `SETTINGS_FILE_SCHEMA` requires `schemaVersion: z.literal(SETTINGS_SCHEMA)` and `runtime: z.enum(ORCH_RUNTIMES)`; parsing uses this schema and does not supply a runtime (`packages/orch/src/settings/schema.ts:159-164`, `packages/orch/src/settings/read.ts:69-83`).
Model: schemaVersion = 1; runtime = node | deno | bun.
Pure function: none

## I-settings-2 install-level defaults must select enabled providers
Verdict: confirmed
Why: `requireEnabledComposition` treats missing enabled sets as empty and rejects defaults not included; the install reader and serializer call it (`packages/orch/src/settings/read.ts:122-131,323`, `packages/orch/src/settings/write.ts:54-58`).
Model: enabled = `root.enabled ?? { adapters: [], backends: [] }`; adapter undefined/included: allow, otherwise refuse; backend undefined/included: allow, otherwise refuse.
Pure function: `packages/orch/src/settings/read.ts:requireEnabledComposition`

## I-settings-3 project files cannot set install-only keys
Verdict: confirmed
Why: Project roots are checked for install-only keys before schema parsing; both project text reads and writes pass through `parseProjectSettingsRoot` (`packages/orch/src/settings/project.ts:33-49`, `packages/orch/src/settings/write.ts:62-63`).
Pure function: `packages/orch/src/settings/project.ts:parseProjectSettingsRoot`

## I-settings-4 project settings replace install values by registry key, while omitted keys inherit
Verdict: confirmed
Why: Project maps overlay install maps, omitted values inherit, and `gated_commands` uses project value or install fallback; list-like `gated_commands` is replaced whole. Project defaults are validated against the install enabled sets (`packages/orch/src/settings/project.ts:68-87`).
Pure function: `packages/orch/src/settings/project.ts:mergeProjectSettings`

## I-settings-5 accepted settings roots are strict objects and provider ids come from closed vocabularies
Verdict: confirmed
Why: The schema uses strict objects at its root and nested settings sections, and provider fields use enums from the closed ID arrays (`packages/orch/src/settings/schema.ts:159-180`).
Pure function: none

## I-commands-1 A declared flag is accepted only with its declared arity, and a one-value flag occurs at most once
Verdict: corrected
Why: `none` forbids assignments, `one` rejects repeats, and `many` accumulates. However, declared flags consume the next token even if it looks like another flag; undeclared open flags do not consume a flag-looking next token (`packages/orch/src/cli/parse.ts:23-29,34-96`).
Corrected statement: `readFlags` rejects unknown flags unless `CommandSpec.openFlags` is true; declared flag arity controls assignment and storage, `one` flags are single-use, and `many` flags accumulate. A required value can be a flag-looking token.
Model: none: assignment refuses, otherwise records true; one: requires assignment or next token and refuses repeated occurrence; many: requires assignment or next token and appends values; undeclared: refuses unless `openFlags`, then records assignment, next non-flag token, or true.
Pure function: `packages/orch/src/cli/parse.ts:parseInvocation`

## I-commands-2 Command parsing and help usage derive from the shared command specification
Verdict: confirmed
Why: Invocation routing/flag parsing consume `CommandSpec`; synopsis and displayed flags are also derived from it (`packages/orch/src/cli/parse.ts:101-126`, `packages/orch/src/cli/usage.ts:17-43`).
Pure function: `packages/orch/src/cli/parse.ts:parseInvocation`

## I-commands-3 Client and shared modules may not introduce direct runtime imports of server modules beyond the recorded baseline
Verdict: confirmed
Why: The checker computes direct non-server-to-server loads, ratchets them against the baseline, and fails on added or stale entries (`packages/orch/scripts/check-layers.ts:126-143,201-240`).
Pure function: `packages/orch/scripts/check-layers.ts:violations`

## I-commands-4 Every command handler is invoked through the CLI command boundary and caller registration, except commands in the registration exemption set
Verdict: confirmed
Why: CLI dispatch wraps handler invocation in `runAsCaller`, registering unless `REGISTRATION_EXEMPT` contains the command (`packages/orch/src/commands/index.ts:65-75,230`).
Model: exempt = setup, doctor, settings, daemon, logs, models, status, host, help, -h, --help, version, -V, --version: invoke without registration; every other dispatched command: register caller then invoke handler.
Pure function: none
