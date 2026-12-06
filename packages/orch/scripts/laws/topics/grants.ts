/** Facts about consent: for every grant state and every event, one request driven to that state by
 *  the writers in src/store/grant-rows.ts, then the event, in a fresh store. Each row records the
 *  state `grant_states` reads after the event, or that the writer refused it. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { eq } from "drizzle-orm";
import { grantStates } from "../../../src/db/schema.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { ensureHost } from "../../../src/store/agent-rows.ts";
import { closeAllStores, orm } from "../../../src/store/connection.ts";
import { approveGrantRequest, denyGrantRequest, mintGrantProof, recordGrantRequest, spendGrant } from "../../../src/store/grant-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { GrantAction } from "../../../src/types/store.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";

const STATES = ["pending", "approved", "denied", "spent"] as const;
type State = (typeof STATES)[number];
const EVENTS = ["approve", "deny", "spend"] as const;
type Event = (typeof EVENTS)[number];

const STATE_TERMS: Record<State, string> = {
  pending: "Grants.GrantPending{}",
  approved: "Grants.GrantApproved{}",
  denied: "Grants.GrantDenied{}",
  spent: "Grants.GrantSpent{}",
};
const EVENT_TERMS: Record<Event, string> = { approve: "Grants.GrantApprove{}", deny: "Grants.GrantDeny{}", spend: "Grants.GrantSpend{}" };

function isState(value: string | undefined): value is State {
  return STATES.some((state) => state === value);
}

function stateOf(dir: OrchDir, requestId: string): State {
  const state = orm(dir).select({ state: grantStates.state }).from(grantStates).where(eq(grantStates.requestId, requestId)).get()?.state;
  if (!isState(state)) throw new Error(`grant_states reads ${String(state)} for ${requestId}`);
  return state;
}

/** Apply one event through its writer. False when the writer refused it. */
function apply(dir: OrchDir, requestId: string, action: GrantAction, event: Event): boolean {
  if (event === "spend") return spendGrant(dir, action, null, mintGrantProof(() => true));
  try {
    if (event === "approve") approveGrantRequest(dir, requestId, hostIdentity().id, SETTINGS_DEFAULTS.grants.approval_ttl_ms);
    else denyGrantRequest(dir, requestId);
    return true;
  } catch {
    return false;
  }
}

/** The events that take a fresh request to `state`. */
const PATHS: Record<State, readonly Event[]> = { pending: [], approved: ["approve"], denied: ["deny"], spent: ["approve", "spend"] };

function row(dir: OrchDir, index: number, from: State, event: Event): string {
  const action: GrantAction = { kind: "command.run", params: { probe: String(index) } };
  const request = recordGrantRequest(dir, action, null);
  for (const step of PATHS[from]) {
    if (!apply(dir, request.id, action, step)) throw new Error(`the writers refused ${step} on the way to ${from}`);
  }
  if (stateOf(dir, request.id) !== from) throw new Error(`request ${index} did not reach ${from}`);
  const moved = apply(dir, request.id, action, event);
  const step = moved ? `Grants.GrantMoved{${STATE_TERMS[stateOf(dir, request.id)]}}` : "Grants.GrantRefused{}";
  return `Grants.GrantRow{${STATE_TERMS[from]}, ${EVENT_TERMS[event]}, ${step}}`;
}

export function facts(): FactsFile {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-grants-")));
  try {
    ensureHost(dir, hostIdentity(), 1);
    const pairs = STATES.flatMap((from) => EVENTS.map((event) => ({ from, event })));
    const rows = pairs.map(({ from, event }, index) => row(dir, index, from, event));
    return { topic: "Grants", defs: [bendDef("Every grant state met by every event, and what the writers did.", "grant_rows", "List<Grants.GrantRow>", bendList(rows))] };
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}
