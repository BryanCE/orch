// The grant rows in orchd's own store, as a layer asks, gates and spends them. orch's own grants
// (orch/) and the grants a linked host decides for work it asked for (origin.ts) share them.
import type { OrchDir } from "../types/core.ts";
import type { GrantLayerGuard } from "../types/grants.ts";
import type { GrantAction } from "../types/store.ts";
import type { GrantRequest } from "../protocol/shapes/grants.ts";
import { withTransaction } from "../store/connection.ts";
import { admissibleGrant, pendingGrantFor, recordGrantRequest, spendGrant } from "../store/grant-rows.ts";

/** Ask, gate and spend grants in `orchDir`'s store. */
export function storeGrants(orchDir: OrchDir, now: () => number): Pick<GrantLayerGuard, "request" | "gate" | "spend"> {
  const request = (action: GrantAction, by: string | null, reuse: boolean): GrantRequest =>
    (reuse ? pendingGrantFor(orchDir, action) : null) ?? recordGrantRequest(orchDir, action, by, now());
  return {
    request,
    gate: (action, by) => admissibleGrant(orchDir, action, now()) !== null ? { granted: true } : { granted: false, requestId: request(action, by, true).id },
    spend: (action, by) => withTransaction(orchDir, () => {
      const at = now();
      const id = admissibleGrant(orchDir, action, at);
      if (id === null) return false;
      spendGrant(orchDir, id, by, at);
      return true;
    }),
  };
}
