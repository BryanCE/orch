# ID1 facts

1. **Plexer notifier selection**
   - TypeScript: `src/setup/notifiers.ts:76-79` tests `PLEXER_IDS` for the selected notifier ID; `packages/orch/src/types/backend.ts:266` defines that list as `herdr`, `tmux`, `orca`. It needs to accept IDs for native plexer notification sinks. No backend capability or harness trait in `types/backend.ts` names this sink: `none`.
   - Go: `packages/orch-go/internal/setup/notifiers.go:72` accepts the same three IDs in a switch. It needs the same native plexer notifier selection; no capability or trait names it: `none`.

2. **Headless smoke spawn**
   - TypeScript: `packages/orch/src/setup/smoke.ts:16` requests `--plexer headless`. It needs a backend that can launch a detached smoke agent, plus a harness command for that launch. `Backend.spawn` and `Backend.offers` (`packages/orch/src/types/backend.ts:429,436`) describe backend launch/stdio, and `AgentAdapter.headlessCmd` (`packages/orch/src/types/adapter.ts:328`) describes the harness command; none names a headless backend capability.
   - Go: `packages/orch-go/internal/setup/smoke/smoke.go:46` requests the same ID. Same need and traits; no trait names the headless backend.

3. **Setup smoke availability check**
   - TypeScript: `packages/orch/src/daemon/server/setup.ts:317` resolves the configured backend as `headless`, then checks `isAvailable()`. It needs the smoke backend's availability; `Backend.isAvailable()` (`packages/orch/src/types/backend.ts:433`) names availability generally, but no capability selects a headless smoke backend.
   - Go twin exists: `packages/orch-go/internal/daemon/server/launch/setup.go:554-561` resolves `BackendIdHeadless` and checks availability.

4. **Other literal ID comparisons**
   - No other matches found in `packages/orch/src/` for the requested `===`/`!==` comparisons against `tmux`, `herdr`, `orca`, `headless`, `held`, `pi`, `claude`, `codex`, or `opencode`, outside the excluded backend/harness-specific directories and registries.

Not checked: Go comparisons for item 4; the section asks for that sweep in `packages/orch/src/` only.
