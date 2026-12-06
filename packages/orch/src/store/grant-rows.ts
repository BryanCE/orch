import type { OrchDir } from "../types/core.ts";
import { createHash, randomBytes } from "node:crypto";
import { and, desc, eq, gt, inArray, notInArray, or, type SQL } from "drizzle-orm";
import { orm, withTransaction } from "./connection.ts";
import { grantApprovals, grantChallenges, grantDenials, grantRequestParams, grantRequests, grantSignatures, grantSpends, grantStates } from "../db/schema.ts";
import type { GrantAction, GrantRequest } from "../types/store.ts";
import { isGrantKind } from "../policy/grant-sentence.ts";
import type { HostId } from "../types/host.ts";

/**
 * Human consent for actions an agent may not take on its own.
 *
 * An agent writes its own narration, so a human approving "what the agent says
 * it will do" is approving text. Two properties close that, and everything here
 * depends on both:
 *
 *  - The approval text is rendered from the recorded params and NOTHING else.
 *    No caller passes a description; there is no column for one.
 *  - A grant is bound to the hash of those params. Execution recomputes the hash
 *    and refuses on mismatch, so approval earned for a small action can never be
 *    spent on a larger one.
 *
 * Proving a human answered: with no signer set, `orch grant` in a terminal. With one set in
 * `grant_signers`, a signature orch-guard made with the human's key over a challenge orchd issued for the
 * request: its nonce and the action's digest. The signature is kept in `grant_signatures`, and a
 * spend checks it again through the `GrantProof` the server passes.
 */

/** Characters in a request id: unambiguous to read aloud and to retype. */
const ID_ALPHABET = "0123456789abcdefghijklmnopqrstuvwxyz";
const ID_LENGTH = 8;

/** The action as JSON: the kind, then its params as `[name, value]` pairs sorted by name. JSON keeps
 *  every value whole, so no two actions share it. These are the exact bytes the digest covers, and
 *  orch-guard reads the action back from them to show the human what they sign. */
export function canonicalAction(action: GrantAction): string {
  const fields = Object.keys(action.params).sort().map((name) => [name, action.params[name]]);
  return JSON.stringify([action.kind, fields]);
}

/** The SHA-256 of the canonical action, hex: what a human's signature covers. */
export function actionDigest(action: GrantAction): string {
  return createHash("sha256").update(canonicalAction(action)).digest("hex");
}

function actionHash(action: GrantAction): string {
  return actionDigest(action).slice(0, 16);
}

function mintRequestId(): string {
  let id = "";
  for (const byte of randomBytes(ID_LENGTH)) id += ID_ALPHABET[byte % ID_ALPHABET.length];
  return id;
}

function paramsOf(orchDir: OrchDir, requestId: string): Record<string, string> {
  const rows = orm(orchDir)
    .select({ name: grantRequestParams.name, value: grantRequestParams.value })
    .from(grantRequestParams)
    .where(eq(grantRequestParams.requestId, requestId))
    .orderBy(grantRequestParams.name)
    .all();
  return Object.fromEntries(rows.map((row) => [row.name, row.value]));
}

/** A stored row read back as a request. An unknown kind has no sentence to
 *  render and is not a request any human could answer, so it reads as absent. */
function hydrate(orchDir: OrchDir, row: typeof grantRequests.$inferSelect): GrantRequest | null {
  if (!isGrantKind(row.kind)) return null;
  return {
    id: row.id,
    actionHash: row.actionHash,
    kind: row.kind,
    params: paramsOf(orchDir, row.id),
    requestedBy: row.requestedBy,
    requestedAt: row.requestedAt,
  };
}

/** Record a refused action and mint the id a human quotes back to approve it. */
export function recordGrantRequest(orchDir: OrchDir, action: GrantAction, requestedBy: string | null): GrantRequest {
  const id = mintRequestId();
  const hash = actionHash(action);
  const requestedAt = Date.now();
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    db.insert(grantRequests).values({ id, actionHash: hash, kind: action.kind, requestedBy, requestedAt }).run();
    const params = Object.entries(action.params).map(([name, value]) => ({ requestId: id, name, value }));
    if (params.length) db.insert(grantRequestParams).values(params).run();
  });
  return { id, actionHash: hash, kind: action.kind, params: { ...action.params }, requestedBy, requestedAt };
}

/** Requests in the `pending` state, narrowed by one further condition when the
 *  caller wants a single one. The state comes from the derived view, so what
 *  counts as pending is decided in exactly one place. */
function pendingRows(orchDir: OrchDir, only?: SQL) {
  const pending = eq(grantStates.state, "pending");
  return orm(orchDir)
    .select({ request: grantRequests })
    .from(grantRequests)
    .innerJoin(grantStates, eq(grantStates.requestId, grantRequests.id))
    .where(only ? and(pending, only) : pending);
}

/** Every request still awaiting an answer, newest first. */
export function pendingGrantRequests(orchDir: OrchDir): GrantRequest[] {
  const rows = pendingRows(orchDir).orderBy(desc(grantRequests.requestedAt)).all();
  return rows.map((row) => hydrate(orchDir, row.request)).filter((request): request is GrantRequest => request !== null);
}

export function pendingGrantRequest(orchDir: OrchDir, id: string): GrantRequest | null {
  const row = pendingRows(orchDir, eq(grantRequests.id, id)).get();
  return row ? hydrate(orchDir, row.request) : null;
}

/** A human decides a request once: approving or denying one that is no longer pending is refused,
 *  so an approved, denied or spent request can never be decided again. */
function requirePending(orchDir: OrchDir, requestId: string): void {
  if (pendingRows(orchDir, eq(grantRequests.id, requestId)).get() === undefined) {
    throw new Error(`grant request ${requestId} is not pending: a request is decided once.`);
  }
}

/** Approve one exact action, spendable for `ttlMs`. `hostId` records where the human answered,
 *  which is the machine that must have had a terminal for the approval to exist at all. */
export function approveGrantRequest(orchDir: OrchDir, requestId: string, hostId: HostId, ttlMs: number): number {
  return withTransaction(orchDir, () => insertApproval(orchDir, requestId, hostId, ttlMs));
}

function insertApproval(orchDir: OrchDir, requestId: string, hostId: HostId, ttlMs: number): number {
  requirePending(orchDir, requestId);
  const approvedAt = Date.now();
  const expiresAt = approvedAt + ttlMs;
  orm(orchDir).insert(grantApprovals).values({ requestId, approvedAt, expiresAt, hostId }).run();
  return expiresAt;
}

/** A challenge orchd issued for one request. */
export interface GrantChallenge {
  readonly nonce: string;
  readonly requestId: string;
  readonly digest: string;
  readonly expiresAt: number;
}

/** Issue a challenge for a pending request, good for `ttlMs`: a fresh random nonce and the
 *  digest of the request's action. */
export function issueGrantChallenge(orchDir: OrchDir, request: GrantRequest, ttlMs: number): GrantChallenge {
  return withTransaction(orchDir, () => {
    requirePending(orchDir, request.id);
    const issuedAt = Date.now();
    const challenge = { nonce: randomBytes(32).toString("hex"), requestId: request.id, digest: actionDigest(request), expiresAt: issuedAt + ttlMs };
    orm(orchDir).insert(grantChallenges).values({ ...challenge, issuedAt }).run();
    return challenge;
  });
}

/** The challenge orchd issued under this nonce, or null when it issued none. */
export function grantChallenge(orchDir: OrchDir, nonce: string): GrantChallenge | null {
  const row = orm(orchDir).select().from(grantChallenges).where(eq(grantChallenges.nonce, nonce)).get();
  return row === undefined ? null : { nonce: row.nonce, requestId: row.requestId, digest: row.digest, expiresAt: row.expiresAt };
}

/** Whether an approval has spent this nonce already. */
export function nonceSpent(orchDir: OrchDir, nonce: string): boolean {
  return orm(orchDir).select({ nonce: grantSignatures.nonce }).from(grantSignatures).where(eq(grantSignatures.nonce, nonce)).get() !== undefined;
}

/** Approve a request with the human's signature over its challenge. The approval and the
 *  signature that spends the nonce are written together; the nonce's unique key refuses a second. */
export function approveSignedGrant(orchDir: OrchDir, requestId: string, hostId: HostId, ttlMs: number, proof: GrantSignature): number {
  return withTransaction(orchDir, () => {
    const expiresAt = insertApproval(orchDir, requestId, hostId, ttlMs);
    orm(orchDir).insert(grantSignatures).values({ requestId, nonce: proof.nonce, signature: proof.signature }).run();
    return expiresAt;
  });
}

/** The human's signature on an approval: the challenge nonce it spent, and the signature, hex. */
export interface GrantSignature {
  readonly nonce: string;
  readonly signature: string;
}

/** An unexpired, unspent approval of one exact action, and the signature it carries if any. */
export interface ApprovedGrant {
  readonly requestId: string;
  readonly expiresAt: number;
  readonly proof: GrantSignature | null;
}

/** The check a proof holds, under a key no other module can name: a GrantProof is made only by
 *  {@link mintGrantProof}, and laws/LAWS.bend holds that only the server's grantProof mints one. */
const CHECK: unique symbol = Symbol("grant proof check");

/** Whether an approval of `action` proves the human approved it. The server's check: with
 *  signatures required, the signature must verify again for exactly this action. */
export interface GrantProof {
  readonly [CHECK]: (grant: ApprovedGrant, action: GrantAction) => boolean;
}

/** A proof that runs `check`. In src/ only src/daemon/server/guard.ts calls this. */
export function mintGrantProof(check: (grant: ApprovedGrant, action: GrantAction) => boolean): GrantProof {
  return { [CHECK]: check };
}

export function denyGrantRequest(orchDir: OrchDir, requestId: string): void {
  withTransaction(orchDir, () => {
    requirePending(orchDir, requestId);
    orm(orchDir).insert(grantDenials).values({ requestId, deniedAt: Date.now() }).run();
  });
}

/**
 * Spend a human's approval of exactly this action. The hash is recomputed from
 * what is about to execute, so approval of one action can never be spent on
 * another, and the insert into `grant_spends` is what makes it single-use: its
 * primary key rejects a second spend rather than trusting a caller to check.
 * The approval must pass `proof` first, so a row nobody proved is never spent.
 */
export function spendGrant(orchDir: OrchDir, action: GrantAction, spentBy: string | null, proof: GrantProof): boolean {
  return withTransaction(orchDir, () => {
    const approved = provenGrant(orchDir, action, proof);
    if (approved === undefined) return false;
    orm(orchDir).insert(grantSpends).values({ requestId: approved.requestId, spentAt: Date.now(), spentBy }).run();
    return true;
  });
}

/** The newest unexpired, unspent approval of exactly this action, with its signature if any. */
function approvedGrant(orchDir: OrchDir, action: GrantAction): ApprovedGrant | undefined {
  const row = orm(orchDir)
    .select({ requestId: grantStates.requestId, expiresAt: grantStates.expiresAt, nonce: grantSignatures.nonce, signature: grantSignatures.signature })
    .from(grantStates)
    .leftJoin(grantSignatures, eq(grantSignatures.requestId, grantStates.requestId))
    .where(and(
      eq(grantStates.actionHash, actionHash(action)),
      eq(grantStates.state, "approved"),
      gt(grantStates.expiresAt, Date.now()),
    ))
    .orderBy(desc(grantStates.requestedAt))
    .limit(1)
    .get();
  if (row?.expiresAt === undefined || row.expiresAt === null) return undefined;
  const proof = row.nonce === null || row.signature === null ? null : { nonce: row.nonce, signature: row.signature };
  return { requestId: row.requestId, expiresAt: row.expiresAt, proof };
}

/** The approval of `action` when it passes `proof`. */
function provenGrant(orchDir: OrchDir, action: GrantAction, proof: GrantProof): ApprovedGrant | undefined {
  const approved = approvedGrant(orchDir, action);
  return approved !== undefined && proof[CHECK](approved, action) ? approved : undefined;
}

/** Delete a gone agent's grant rows. An unspent, unexpired approval stays: any agent can still spend it. */
export function deleteGrantsOf(orchDir: OrchDir, agentId: string): void {
  const db = orm(orchDir);
  const spendable = db.select({ id: grantStates.requestId }).from(grantStates)
    .where(and(eq(grantStates.state, "approved"), gt(grantStates.expiresAt, Date.now())));
  const touched = db.select({ id: grantRequests.id }).from(grantRequests)
    .leftJoin(grantSpends, eq(grantSpends.requestId, grantRequests.id))
    .where(or(eq(grantRequests.requestedBy, agentId), eq(grantSpends.spentBy, agentId)));
  db.delete(grantRequests)
    .where(and(inArray(grantRequests.id, touched), notInArray(grantRequests.id, spendable))).run();
}

/** Whether a human approved exactly this action, the approval is still unspent, and it passes `proof`. */
export function grantIsApproved(orchDir: OrchDir, action: GrantAction, proof: GrantProof): boolean {
  return provenGrant(orchDir, action, proof) !== undefined;
}

/** The request already awaiting a human for exactly this action, or a new one. */
export function requestGrant(orchDir: OrchDir, action: GrantAction, requestedBy: string | null): GrantRequest {
  const row = pendingRows(orchDir, eq(grantRequests.actionHash, actionHash(action))).get();
  const pending = row ? hydrate(orchDir, row.request) : null;
  return pending ?? recordGrantRequest(orchDir, action, requestedBy);
}

