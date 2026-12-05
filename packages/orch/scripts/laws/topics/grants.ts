/** Facts about consent: one grant request per order of approve, spend and deny, driven through
 *  src/store/grant-rows.ts in a fresh store, and the state `grant_states` reads back. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { eq } from "drizzle-orm";
import { grantStates } from "../../../src/db/schema.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { ensureHost } from "../../../src/store/agent-rows.ts";
import { closeAllStores, orm } from "../../../src/store/connection.ts";
import { approveGrantRequest, denyGrantRequest, recordGrantRequest, spendGrant } from "../../../src/store/grant-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { GrantAction } from "../../../src/types/store.ts";
import { bendBool, bendDef, bendList, type FactsFile } from "../bend.ts";

const STATE_TERMS: Readonly<Record<string, string>> = {
  pending: "Grants.GrantPending{}",
  approved: "Grants.GrantApproved{}",
  denied: "Grants.GrantDenied{}",
  spent: "Grants.GrantSpent{}",
};

interface GrantInput { approve: boolean; spend: boolean; deny: boolean }

/** Every input, in the order Grants.domain() lists them. */
function domain(): GrantInput[] {
  return [false, true].flatMap((approve) => [false, true].flatMap((spend) => [false, true].map((deny) => ({ approve, spend, deny }))));
}

function stateTerm(dir: OrchDir, requestId: string): string {
  const state = orm(dir).select({ state: grantStates.state }).from(grantStates).where(eq(grantStates.requestId, requestId)).get()?.state;
  const term = state === undefined ? undefined : STATE_TERMS[state];
  if (term === undefined) throw new Error(`grant_states reads ${String(state)} for ${requestId}`);
  return term;
}

/** Drive one request: approve, then spend, then deny, as the input asks. Each request has its
 *  own action, so a spend can only meet its own approval. */
function outcome(dir: OrchDir, index: number, input: GrantInput): string {
  const action: GrantAction = { kind: "command.run", params: { probe: String(index) } };
  const request = recordGrantRequest(dir, action, null);
  if (input.approve) approveGrantRequest(dir, request.id, hostIdentity().id);
  const refused = input.spend && !spendGrant(dir, action, null);
  if (input.deny) denyGrantRequest(dir, request.id);
  return refused ? "Grants.GrantRefused{}" : `Grants.GrantIn{${stateTerm(dir, request.id)}}`;
}

export function facts(): FactsFile {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-grants-")));
  try {
    ensureHost(dir, hostIdentity(), 1);
    const rows = domain().map((input, index) => {
      const fields = [bendBool(input.approve), bendBool(input.spend), bendBool(input.deny), outcome(dir, index, input)];
      return `Grants.GrantRow{${fields.join(", ")}}`;
    });
    return { topic: "Grants", defs: [bendDef("Every order of approve, spend and deny, and what came of it.", "grant_rows", "List<Grants.GrantRow>", bendList(rows))] };
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}
