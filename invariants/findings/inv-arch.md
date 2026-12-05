## I-arch-1 Form/backend compatibility is determined only by stdio
Statement: `offersForm(offers, form)` is true iff `offers` contains `FORM_STDIO[form]`.
Kind: decision
Enforced at: `packages/orch/src/types/form.ts:18-26`
Relied on at: `packages/orch/src/types/form.ts:18-26`
Tested by: none
Strength: enforced
Domain: forms `tui`, `oneshot`, `acp`, `server`; stdio `terminal`, `pipes`, `none`.
Model: `tui`→`terminal`; `oneshot`→`none`; `acp`→`pipes`; `server`→`pipes`. Match iff backend offers mapped stdio.

## I-arch-2 Adapter ids are closed
Statement: `AdapterId` is exactly the members of `ADAPTER_IDS`.
Kind: data
Enforced at: `packages/orch/src/types/adapter.ts:13`
Relied on at: `packages/orch/src/adapters/registry.ts:10-11`
Tested by: none
Strength: enforced
Domain: `pi`, `omp`, `claude`, `codex`, `opencode`.

## I-arch-3 Backend ids comprise plexer ids plus orch-owned backends
Statement: `BACKEND_IDS` is `PLEXER_IDS` followed by `headless` and `held`.
Kind: data
Enforced at: `packages/orch/src/types/backend.ts:267-271`
Relied on at: `packages/orch/src/backends/registry.ts:1-5`
Tested by: none
Strength: enforced
Domain: plexers `herdr`, `tmux`, `orca`; additional backends `headless`, `held`.

## I-arch-4 Adapter lookup refuses unknown ids
Statement: `resolveAdapter(id)` returns the registered adapter matching `id`, otherwise throws.
Kind: decision
Enforced at: `packages/orch/src/adapters/registry.ts:31-39`
Relied on at: `packages/orch/src/control/dispatch.ts:31-35`
Tested by: none
Strength: enforced
Domain: `pi`, `omp`, `claude`, `codex`, `opencode`, unknown strings.

## I-arch-5 Control adapter strategies have one invoker
Statement: Control delivery resolves the recorded adapter and dispatches control actions through `deliverControl`; this module is designated the sole invoker of adapter control strategies.
Kind: structural
Enforced at: `packages/orch/src/control/dispatch.ts:14-18`
Relied on at: `packages/orch/src/control/dispatch.ts:232-245`
Tested by: none
Strength: assumed

## I-arch-6 Presence history filenames have one defining module
Statement: The static bridge check permits literal presence filenames only in `src/presence`, with the names `status.json`, `results.jsonl`, and `outcomes.jsonl`.
Kind: structural
Enforced at: `packages/orch/scripts/check-bridge.ts:129-144`
Relied on at: `packages/orch/scripts/check-bridge.ts:129-144`
Tested by: none
Strength: enforced
Domain: `status.json`, `results.jsonl`, `outcomes.jsonl`.

## I-arch-7 ACP methods are confined to the ACP module
Statement: `checkAcpScopeLine` rejects ACP SDK imports or listed ACP method literals outside `src/acp/` in `src/` and `extensions/`.
Kind: structural
Enforced at: `packages/orch/scripts/check-bridge.ts:30-56`
Relied on at: `packages/orch/src/acp/`
Tested by: none
Strength: enforced
Domain: `session/new`, `session/load`, `session/resume`, `session/close`, `session/list`, `session/prompt`, `session/cancel`, `session/update`, `session/set_mode`, `session/set_config_option`, `session/request_permission`.

## I-arch-8 Backend registry replacement is keyed by stable id
Statement: `registerBackend` stores by `backend.id`; a later registration for that id replaces the earlier registration.
Kind: data
Enforced at: `packages/orch/src/backends/registry.ts:15-18`
Relied on at: `packages/orch/src/backends/registry.ts:21-27`
Tested by: none
Strength: enforced

## I-arch-9 Backend fallback selects an available group-home provider, else headless
Statement: With no explicit or configured backend, `resolveBackend` selects the first registered backend whose `groupHome` is non-null and `isAvailable()` is true, else `headlessBackend`.
Kind: decision
Enforced at: `packages/orch/src/backends/registry.ts:46-55`
Relied on at: `packages/orch/src/backends/registry.ts:46-55`
Tested by: none
Strength: enforced
Model: explicit non-null id→validate and return; else configured non-null id→validate and return; else first qualifying registered backend→return; else `headlessBackend`.

## I-arch-10 Shipped extension artifact names are independent of source directories
Statement: `EXTENSION_SOURCE_DIR` maps source directories to stable shipped bundle names, and `extensionBundlePath` resolves the artifact as `dist/extensions/<name>.js`.
Kind: structural
Enforced at: `packages/orch/src/bridge-bundles/metadata.ts:4-19`
Relied on at: `packages/orch/src/bridge-bundles/metadata.ts:4-19`
Tested by: none
Strength: enforced

## Questions
- None.
