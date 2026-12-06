/** Facts about who decides: every grant and signer handler, asked by a caller that is not the
 *  operator, in a fresh orch dir whose orch-guard has a signer set and a request pending. Each row
 *  records whether the handler served the caller. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { guardOf } from "../../../src/daemon/server/guard.ts";
import { approveSignedGrantRpc, challengeGrant, decideGrant } from "../../../src/daemon/server/handlers/grant.ts";
import { setSigner, testSigner } from "../../../src/daemon/server/handlers/grant-signer.ts";
import { updateOrch, type Fetcher } from "../../../src/daemon/server/update.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { EnrolledKey, GrantAction } from "../../../src/types/store.ts";
import { useDevGuard } from "../../guard-dev.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";

const HANDLERS = ["approve", "deny", "challenge", "signed", "set-signer", "test", "update"] as const;
type Handler = (typeof HANDLERS)[number];
const HANDLER_TERMS: Record<Handler, string> = {
  approve: "Operator.HandleApprove{}", deny: "Operator.HandleDeny{}", challenge: "Operator.HandleChallenge{}",
  signed: "Operator.HandleSigned{}", "set-signer": "Operator.HandleSetSigner{}", test: "Operator.HandleTest{}",
  update: "Operator.HandleUpdate{}",
};

/** A key orch-guard holds as the signer. The handlers never reach a signature check here: a caller
 *  that is not the operator is refused first, or the law fails. */
const KEY: EnrolledKey = { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true };
const PROBE: GrantAction = { kind: "command.run", params: { probe: "operator" } };

/** A registry with a newer orch out, so an update that served the caller would install it. */
const NEWER: Fetcher = () => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ "dist-tags": { beta: "99.0.0" } }) });

/** Ask `handler` for request `target` as a caller that is not the operator. */
async function ask(dir: OrchDir, handler: Handler, target: string): Promise<void> {
  const grants = SETTINGS_DEFAULTS.grants;
  switch (handler) {
    case "approve": decideGrant(dir, grants, { target, decision: "approve" }); return;
    case "deny": decideGrant(dir, grants, { target, decision: "deny" }); return;
    case "challenge": challengeGrant(dir, grants, { target }); return;
    case "signed": approveSignedGrantRpc(dir, grants, { target, nonce: "00".repeat(32), signature: "00" }); return;
    case "set-signer": setSigner(dir, grants, { to: "off", key: null }); return;
    case "test": testSigner(dir, grants, { test: null }); return;
    case "update": {
      const installed: string[] = [];
      await updateOrch({ settings: SETTINGS_DEFAULTS.update, installed: { name: "@bryance/orch", version: "0.0.1" }, fetcher: NEWER, install: (spec) => { installed.push(spec); return Promise.resolve(); }, restart: () => undefined }, { version: "99.0.0" });
      return;
    }
  }
}

async function operatorRow(handler: Handler): Promise<string> {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-operator-")));
  try {
    const guard = guardOf(dir, SETTINGS_DEFAULTS.grants);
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
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}

export async function facts(): Promise<FactsFile> {
  useDevGuard();
  const rows: string[] = [];
  for (const handler of HANDLERS) rows.push(await operatorRow(handler));
  return {
    topic: "Operator",
    defs: [
      bendDef("Every grant and signer handler asked by a caller that is not the operator, and whether it served it.", "operator_rows", "List<Operator.OperatorRow>", bendList(rows)),
    ],
  };
}
