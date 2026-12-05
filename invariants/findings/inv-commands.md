## I-commands-1 A declared flag is accepted only with its declared arity, and a one-value flag occurs at most once
Statement: `readFlags` rejects unknown flags unless `CommandSpec.openFlags` is true; declared `FlagSpec.arity` controls whether a value is forbidden, required, single-use, or accumulated.
Kind: decision
Enforced at: `packages/orch/src/cli/parse.ts:34-51`, `packages/orch/src/cli/parse.ts:78-96`
Relied on at: `packages/orch/src/commands/registry.ts:1-2`
Tested by: none
Strength: enforced
Domain: `FlagArity = none | one | many`; declared or undeclared flag; `openFlags` absent or true.
Model: none: assignment refuses, otherwise records true; one: requires assignment or next token and refuses repeated occurrence; many: requires assignment or next token and appends values; undeclared: refuses unless `openFlags`, then records assignment, next non-flag token, or true.

## I-commands-2 Command parsing and help usage derive from the shared command specification
Statement: `parseInvocation` routes subcommands and parses flags from `CommandSpec`; usage generation derives synopsis and displayed flags from that same spec.
Kind: structural
Enforced at: `packages/orch/src/cli/parse.ts:110-126`, `packages/orch/src/cli/usage.ts:17-43`
Relied on at: `packages/orch/src/commands/registry.ts:1-2`
Tested by: none
Strength: enforced

## I-commands-3 Client and shared modules may not introduce direct runtime imports of server modules beyond the recorded baseline
Statement: `check-layers` computes direct client/shared-to-server loads and fails for added loads or baseline entries that no longer exist; `layers-baseline.json` records four allowed loads.
Kind: structural
Enforced at: `packages/orch/scripts/check-layers.ts:29-69`, `packages/orch/scripts/check-layers.ts:126-143`, `packages/orch/scripts/check-layers.ts:201-240`
Relied on at: `docs/rules/layers.md:1-8`
Tested by: none
Strength: enforced

## I-commands-4 Every command handler is invoked through the CLI command boundary and caller registration, except commands in the registration exemption set
Statement: `runAsCaller` registers the caller before invoking a handler unless its command is in `REGISTRATION_EXEMPT`.
Kind: structural
Enforced at: `packages/orch/src/commands/index.ts:68-75`
Relied on at: `packages/orch/src/commands/index.ts:145-180`
Tested by: none
Strength: enforced
Domain: command name; registration-exempt set: `setup`, `doctor`, `settings`, `daemon`, `logs`, `models`, `status`, `host`, `help`, `-h`, `--help`, `version`, `-V`, `--version`.

## Questions
- None.
