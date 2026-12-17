/** Facts about who decides: every grant and signer handler, asked by a caller that is not the
 *  operator, in a fresh orch dir whose garm has a signer set and a request pending. Each row
 *  records whether the handler served the caller. */
import { guardOf } from "../../../src/grants/registry.ts";
import { approveSignedGrantRpc, challengeGrant, decideGrant } from "../../../src/daemon/server/handlers/grant.ts";
import { setSigner, testSigner } from "../../../src/daemon/server/handlers/grant-signer.ts";
import { updateOrch, type Fetcher } from "../../../src/daemon/server/update.ts";
import { peerGrant } from "../../../src/daemon/server/handlers/grant-linked.ts";
import { originGrants } from "../../../src/grants/origin.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { localContext, peerContext } from "../../../test/helpers/rpc-context.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { GrantAction } from "../../../src/types/store.ts";
import type { EnrolledKey } from "../../../src/protocol/shapes/grants.ts";
import { useDevGarm } from "../../garm-dev.ts";
import { removeTempDir, tempOrchDir } from "../../../test/helpers/tempdir.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";

const HANDLERS = ["approve", "deny", "challenge", "signed", "set-signer", "test", "update", "peer-decide"] as const;
type Handler = (typeof HANDLERS)[number];
const HANDLER_TERMS: Record<Handler, string> = {
  approve: "Operator.HandleApprove{}", deny: "Operator.HandleDeny{}", challenge: "Operator.HandleChallenge{}",
  signed: "Operator.HandleSigned{}", "set-signer": "Operator.HandleSetSigner{}", test: "Operator.HandleTest{}",
  update: "Operator.HandleUpdate{}", "peer-decide": "Operator.HandlePeerDecide{}",
};

/** A key garm holds as the signer. The handlers never reach a signature check here: a caller
 *  that is not the operator is refused first, or the law fails. */
const KEY: EnrolledKey = { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true };
const PROBE: GrantAction = { kind: "command.run", params: { probe: "operator" } };

/** A registry with a newer orch out, so an update that served the caller would install it. */
const NEWER: Fetcher = () => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ "dist-tags": { beta: "99.0.0" } }) });

/** Ask `handler` for request `target` as a caller that is not the operator. */
async function ask(dir: OrchDir, handler: Handler, target: string): Promise<void> {
  const grants = SETTINGS_DEFAULTS.grants;
  switch (handler) {
    case "approve": decideGrant(dir, grants, { target, decision: "approve" }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "deny": decideGrant(dir, grants, { target, decision: "deny" }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "challenge": challengeGrant(dir, grants, { target }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "signed": approveSignedGrantRpc(dir, grants, { target, nonce: "00".repeat(32), signature: "00" }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "set-signer": setSigner(dir, grants, { to: "orch", key: null }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "test": testSigner(dir, grants, { test: null }, (name) => process.env[name], () => ({ ...process.env })); return;
    case "update": {
      const installed: string[] = [];
      await updateOrch({ settings: SETTINGS_DEFAULTS.update, installed: { name: "@bryance/orch", version: "0.0.1" }, fetcher: NEWER, install: (spec) => { installed.push(spec); return Promise.resolve(); }, restart: () => undefined }, { version: "99.0.0" });
      return;
    }
    case "peer-decide": return;
  }
}

async function operatorRow(handler: Handler): Promise<string> {
  const dir = tempOrchDir("orch-laws-operator-");
  try {
    const guard = guardOf(dir, SETTINGS_DEFAULTS.grants, (name) => process.env[name], () => ({ ...process.env }));
    guard.setSigning("tpm", KEY);
    const target = guard.request(PROBE, null, false).id;
    let served = true;
    try {
      await ask(dir, handler, target);
    } catch {
      served = false;
    }
    return `Operator.OperatorRow{${HANDLER_TERMS[handler]}, ${served ? "True{}" : "False{}"}}`;
  } finally {
    removeTempDir(dir);
  }
}

/** A request held for host `host0001` to decide, asked to decide by a caller on this machine and by a
 *  linked host that did not ask: the row is served when either decides it. */
function peerDecideRow(): string {
  const dir = tempOrchDir("orch-laws-operator-");
  try {
    const id = originGrants(dir, hostIdFrom("host0001"), Date.now).request(PROBE, null, false).id;
    let served = false;
    try {
      peerGrant(dir, { id, decided: { decision: "deny" } }, localContext(), Date.now);
      served = true;
    } catch { /* refused: this machine's caller is no linked host */ }
    try {
      peerGrant(dir, { id, decided: { decision: "deny" } }, peerContext("host0002"), Date.now);
      served = true;
    } catch { /* refused: host0002 did not ask */ }
    return `Operator.OperatorRow{${HANDLER_TERMS["peer-decide"]}, ${served ? "True{}" : "False{}"}}`;
  } finally {
    removeTempDir(dir);
  }
}

export async function facts(): Promise<FactsFile> {
  useDevGarm();
  const rows: string[] = [];
  for (const handler of HANDLERS) rows.push(handler === "peer-decide" ? peerDecideRow() : await operatorRow(handler));
  return {
    topic: "Operator",
    defs: [
      bendDef("Every grant and signer handler asked by a caller that is not the operator, and whether it served it.", "operator_rows", "List<Operator.OperatorRow>", bendList(rows)),
    ],
  };
}
