## I-settings-1 settings.json has exactly one accepted schema stamp and a required declared runtime
Statement: `SettingsFile.schemaVersion` must equal `SETTINGS_SCHEMA` (1), and `runtime` must be one of `ORCH_RUNTIMES`; runtime is never inferred on read.
Kind: data
Enforced at: `packages/orch/src/settings/schema.ts:159-164`, `packages/orch/src/settings/read.ts:69-83`
Relied on at: `packages/orch/src/settings/read.ts:122-123`
Tested by: none
Strength: enforced
Domain: `schemaVersion = 1`; runtime = `node | deno | bun`

## I-settings-2 install-level defaults must select enabled providers
Statement: A defined `defaults.adapter` must occur in `enabled.adapters`, and a defined `defaults.backend` must occur in `enabled.backends`; absent `enabled` is treated as empty lists.
Kind: decision
Enforced at: `packages/orch/src/settings/read.ts:122-131`, `packages/orch/src/settings/write.ts:54-58`
Relied on at: `packages/orch/src/settings/read.ts:323`
Tested by: none
Strength: enforced
Domain: adapter/backend defaults; enabled lists
Model: enabled = `root.enabled ?? { adapters: [], backends: [] }`; adapter undefined or included: allow, otherwise refuse; backend undefined or included: allow, otherwise refuse.

## I-settings-3 project files cannot set install-only keys
Statement: `parseProjectSettingsRoot` refuses project roots containing any key in `INSTALL_ONLY_KEYS`.
Kind: decision
Enforced at: `packages/orch/src/settings/project.ts:33-49`
Relied on at: `packages/orch/src/settings/write.ts:62-63`
Tested by: none
Strength: enforced
Domain: keys in `INSTALL_ONLY_KEYS`

## I-settings-4 project settings replace install values by registry key, while omitted keys inherit
Statement: `mergeProjectSettings` gives project values precedence over install values; omitted project keys retain install values, and project `defaults.adapter`/`defaults.backend` still must be enabled.
Kind: structural
Enforced at: `packages/orch/src/settings/project.ts:68-74`
Relied on at: `packages/orch/src/daemon/server/project-settings.ts:23-28`
Tested by: none
Strength: enforced

## I-settings-5 accepted settings roots are strict objects and provider ids come from closed vocabularies
Statement: `SETTINGS_FILE_SCHEMA` rejects unknown keys at its strict-object boundaries and validates provider ids against `ADAPTER_IDS` and `BACKEND_IDS`.
Kind: data
Enforced at: `packages/orch/src/settings/schema.ts:159-170`
Relied on at: `packages/orch/src/settings/read.ts:69-80`
Tested by: none
Strength: enforced
Domain: adapter ids = `ADAPTER_IDS`; backend ids = `BACKEND_IDS`

## Questions
- Exact settings test files were not inspected.
