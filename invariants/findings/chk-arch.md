## I-arch-1 Form/backend compatibility is determined only by stdio
Verdict: confirmed
Why: `offersForm` checks `offers.includes(FORM_STDIO[form])`; mapping covers every form (`packages/orch/src/types/form.ts:18-26`).
Model: `tui`→`terminal`; `oneshot`→`none`; `acp`→`pipes`; `server`→`pipes`. Match iff backend offers mapped stdio.
Pure function: `packages/orch/src/types/form.ts:offersForm`

## I-arch-2 Adapter ids are closed
Verdict: confirmed
Why: `AdapterId` is derived directly from `ADAPTER_IDS` (`packages/orch/src/types/adapter.ts:13-16`).
Model: none
Pure function: none

## I-arch-3 Backend ids comprise plexer ids plus orch-owned backends
Verdict: confirmed
Why: `BACKEND_IDS` spreads `PLEXER_IDS` then adds `headless` and `held` (`packages/orch/src/types/backend.ts:267-271`).
Model: none
Pure function: none

## I-arch-4 Adapter lookup refuses unknown ids
Verdict: confirmed
Why: `resolveAdapter` returns `getAdapter`’s match or throws for an unknown id (`packages/orch/src/adapters/registry.ts:31-39`).
Model: `pi`, `omp`, `claude`, `codex`, `opencode`→registered adapter; unknown string→throw.
Pure function: `packages/orch/src/adapters/registry.ts:resolveAdapter`

## I-arch-5 Control adapter strategies have one invoker
Verdict: confirmed
Why: Dispatcher claims sole invocation and it performs strategy calls/command execution (`packages/orch/src/control/dispatch.ts:14-18,120-122,181-182`); source search found no other adapter strategy caller.
Model: none
Pure function: none

## I-arch-6 Presence history filenames have one defining module
Verdict: confirmed
Why: Static checker’s allowlist and scope restrict literal names to `src/presence` (`packages/orch/scripts/check-bridge.ts:129-144`); its three names are exactly `status.json`, `results.jsonl`, `outcomes.jsonl`.
Model: none
Pure function: none

## I-arch-7 ACP methods are confined to the ACP module
Verdict: confirmed
Why: `checkAcpScopeLine` ignores `src/acp/`, scans `src/` and `extensions/`, and rejects SDK imports or listed literals elsewhere (`packages/orch/scripts/check-bridge.ts:30-56`).
Model: `session/new`, `session/load`, `session/resume`, `session/close`, `session/list`, `session/prompt`, `session/cancel`, `session/update`, `session/set_mode`, `session/set_config_option`, `session/request_permission`.
Pure function: `packages/orch/scripts/check-bridge.ts:checkAcpScopeLine`

## I-arch-8 Backend registry replacement is keyed by stable id
Verdict: confirmed
Why: `registerBackend` uses `Map.set(backend.id, backend)`, replacing an existing key (`packages/orch/src/backends/registry.ts:15-18`).
Model: none
Pure function: none

## I-arch-9 Backend fallback selects an available group-home provider, else headless
Verdict: confirmed
Why: `resolveBackend` validates explicit/configured choices, otherwise finds first registered backend with non-null `groupHome` and availability, falling back to headless (`packages/orch/src/backends/registry.ts:46-55`).
Model: explicit non-null id→validate and return; otherwise configured non-null id→validate and return; otherwise first qualifying registered backend→return; otherwise `headlessBackend`.
Pure function: `packages/orch/src/backends/registry.ts:resolveBackend`

## I-arch-10 Shipped extension artifact names are independent of source directories
Verdict: confirmed
Why: Explicit source-directory/name mapping and `dist/extensions/<name>.js` path are defined in metadata (`packages/orch/src/bridge-bundles/metadata.ts:4-19`).
Model: none
Pure function: `packages/orch/src/bridge-bundles/metadata.ts:extensionBundlePath
