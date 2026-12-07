// orch's own grants, level 1: held in orchd's store, with no other program. The human's answer in
// their own terminal approves one exact action; the approval passes only that action, expires, and
// is spent once. Until the human chooses orch's own grants, a request is recorded and none is
// approved. Who may answer, only the operator, is the handlers' check (laws/Operator.bend).
import type { OrchDir } from "../../types/core.ts";
import type { GrantSettings } from "../../types/settings.ts";
import type { GrantAction, GrantRequest } from "../../types/store.ts";
import { withTransaction } from "../../store/connection.ts";
import { admissibleGrant, decideGrantRequest, grantRequestState, pendingGrantFor, pendingGrantRequests, recordGrantRequest, spendGrant } from "../../store/grant-rows.ts";
import type { GrantLayerGuard } from "../../types/grants.ts";
import { GuardRefusal } from "../refusal.ts";

/** Request `id`, refused unless it waits for a decision. */
function requirePending(orchDir: OrchDir, id: string): void {
  const state = grantRequestState(orchDir, id);
  if (state === "unknown") throw new GuardRefusal("unknown", `no grant request ${id}`);
  if (state === "decided") throw new GuardRefusal("decided", `grant request ${id} is decided already: a request is decided once`);
}

const NO_SIGNATURE = "orch's own grants take no signature: your answer in your own terminal approves a grant";

/** orch's own grants for `orchDir`. `chosen` is whether the human chose them; until then no
 *  request is approved. */
export function orchGrants(orchDir: OrchDir, settings: GrantSettings, chosen: boolean, now: () => number): GrantLayerGuard {
  const request = (action: GrantAction, by: string | null, reuse: boolean): GrantRequest =>
    (reuse ? pendingGrantFor(orchDir, action) : null) ?? recordGrantRequest(orchDir, action, by, now());
  return {
    signing: () => chosen ? { kind: "orch" } : null,
    signer: () => null,
    pending: () => pendingGrantRequests(orchDir),
    request,
    gate: (action, by) => admissibleGrant(orchDir, action, now()) !== null ? { granted: true } : { granted: false, requestId: request(action, by, true).id },
    spend: (action, by) => withTransaction(orchDir, () => {
      const at = now();
      const id = admissibleGrant(orchDir, action, at);
      if (id === null) return false;
      spendGrant(orchDir, id, by, at);
      return true;
    }),
    approve: (id) => withTransaction(orchDir, () => {
      if (!chosen) throw new GuardRefusal("not-chosen", "no way of approving grants is chosen, so none is approved: choose one in orch settings, on the grants.signer row");
      requirePending(orchDir, id);
      const at = now();
      const expires = at + settings.approval_ttl_ms;
      decideGrantRequest(orchDir, id, "approve", at, expires);
      return expires;
    }),
    deny: (id) => withTransaction(orchDir, () => {
      requirePending(orchDir, id);
      decideGrantRequest(orchDir, id, "deny", now(), null);
    }),
    challenge: () => {
      throw new GuardRefusal("signing-off", NO_SIGNATURE);
    },
    approveSigned: () => {
      throw new GuardRefusal("signing-off", NO_SIGNATURE);
    },
  };
}
