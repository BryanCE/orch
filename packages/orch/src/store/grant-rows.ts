// orch's own grants: level 1, for a human who approves grants without garm. A request records one
// exact action; the human's answer in their own terminal approves it once, for a while, and only
// that action; using it spends it. Which layer approves grants at all is the one-row grant_choice.
import { createHash, randomBytes } from "node:crypto";
import { and, desc, eq, gt, isNull, type SQL } from "drizzle-orm";
import type { OrchDir } from "../types/core.ts";
import { grantChoice, grantDecisions, grantRequestParams, grantRequests, grantSpends } from "../db/schema.ts";
import { isGrantKind } from "../policy/grant-sentence.ts";
import type { GrantAction, GrantLayer } from "../types/store.ts";
import type { GrantRequest } from "../protocol/shapes/grants.ts";
import { orm, withTransaction } from "./connection.ts";

/** The action as JSON: the kind, then its params as `[name, value]` pairs sorted by name. JSON keeps
 *  every value whole, so no two actions share it. garm writes the same bytes. */
function canonicalAction(action: GrantAction): string {
  const fields = Object.keys(action.params).sort().map((name) => [name, action.params[name]]);
  return JSON.stringify([action.kind, fields]);
}

function digestOf(action: GrantAction): string {
  return createHash("sha256").update(canonicalAction(action)).digest("hex");
}

/** Characters in a request id: unambiguous to read aloud and to retype. */
const ID_ALPHABET = "0123456789abcdefghijklmnopqrstuvwxyz";
const ID_LENGTH = 8;

function mintRequestId(): string {
  let id = "";
  for (const byte of randomBytes(ID_LENGTH)) id += ID_ALPHABET[byte % ID_ALPHABET.length];
  return id;
}

/** Which layer approves grants on this machine, or null until the human chooses. */
export function selectGrantLayer(orchDir: OrchDir): GrantLayer | null {
  const row = orm(orchDir).select({ layer: grantChoice.layer }).from(grantChoice).get();
  if (row === undefined) return null;
  if (row.layer === "orch" || row.layer === "garm") return row.layer;
  throw new Error(`grant_choice holds '${row.layer}', which is no layer orch knows`);
}

export function chooseGrantLayer(orchDir: OrchDir, layer: GrantLayer, now: number): void {
  orm(orchDir).insert(grantChoice).values({ id: 1, layer, chosenAt: now }).onConflictDoUpdate({ target: grantChoice.id, set: { layer, chosenAt: now } }).run();
}

function requestOf(orchDir: OrchDir, row: typeof grantRequests.$inferSelect): GrantRequest | null {
  if (!isGrantKind(row.kind)) return null;
  const params = orm(orchDir).select({ name: grantRequestParams.name, value: grantRequestParams.value }).from(grantRequestParams).where(eq(grantRequestParams.requestId, row.id)).all();
  return { id: row.id, kind: row.kind, params: Object.fromEntries(params.map((param) => [param.name, param.value])), requestedBy: row.requestedBy, requestedAt: row.requestedAt };
}

/** Requests no one has decided, newest first, narrowed by `only`. */
function undecided(orchDir: OrchDir, only?: SQL) {
  const pending = isNull(grantDecisions.requestId);
  return orm(orchDir).select({ request: grantRequests }).from(grantRequests)
    .leftJoin(grantDecisions, eq(grantDecisions.requestId, grantRequests.id))
    .where(only === undefined ? pending : and(pending, only))
    .orderBy(desc(grantRequests.requestedAt));
}

export function pendingGrantRequests(orchDir: OrchDir): GrantRequest[] {
  return undecided(orchDir).all().map((row) => requestOf(orchDir, row.request)).filter((request) => request !== null);
}

/** The pending request for exactly `action`, if one waits. */
export function pendingGrantFor(orchDir: OrchDir, action: GrantAction): GrantRequest | null {
  const row = undecided(orchDir, eq(grantRequests.digest, digestOf(action))).get();
  return row === undefined ? null : requestOf(orchDir, row.request);
}

export function recordGrantRequest(orchDir: OrchDir, action: GrantAction, requestedBy: string | null, now: number): GrantRequest {
  const id = mintRequestId();
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    db.insert(grantRequests).values({ id, digest: digestOf(action), kind: action.kind, requestedBy, requestedAt: now }).run();
    const params = Object.entries(action.params).map(([name, value]) => ({ requestId: id, name, value }));
    if (params.length > 0) db.insert(grantRequestParams).values(params).run();
  });
  return { id, kind: action.kind, params: { ...action.params }, requestedBy, requestedAt: now };
}

/** Whether request `id` exists, and whether it is still undecided. */
export function grantRequestState(orchDir: OrchDir, id: string): "unknown" | "pending" | "decided" {
  const row = orm(orchDir).select({ decided: grantDecisions.requestId }).from(grantRequests)
    .leftJoin(grantDecisions, eq(grantDecisions.requestId, grantRequests.id))
    .where(eq(grantRequests.id, id)).get();
  if (row === undefined) return "unknown";
  return row.decided === null ? "pending" : "decided";
}

/** Decide pending request `id`. The caller checked it is pending; the primary key refuses a second
 *  decision regardless. */
export function decideGrantRequest(orchDir: OrchDir, id: string, decision: "approve" | "deny", now: number, expiresAt: number | null): void {
  orm(orchDir).insert(grantDecisions).values({ requestId: id, decision, decidedAt: now, expiresAt }).run();
}

/** The unspent, unexpired approval of exactly `action`, oldest first, or null. */
export function admissibleGrant(orchDir: OrchDir, action: GrantAction, now: number): string | null {
  const row = orm(orchDir).select({ id: grantRequests.id }).from(grantRequests)
    .innerJoin(grantDecisions, eq(grantDecisions.requestId, grantRequests.id))
    .leftJoin(grantSpends, eq(grantSpends.requestId, grantRequests.id))
    .where(and(eq(grantRequests.digest, digestOf(action)), eq(grantDecisions.decision, "approve"), gt(grantDecisions.expiresAt, now), isNull(grantSpends.requestId)))
    .orderBy(grantDecisions.decidedAt)
    .get();
  return row?.id ?? null;
}

/** Spend approval `id` once. The primary key refuses a second spend. */
export function spendGrant(orchDir: OrchDir, id: string, spentBy: string | null, now: number): void {
  orm(orchDir).insert(grantSpends).values({ requestId: id, spentBy, spentAt: now }).run();
}
