/** Facts about signing, each probe in a fresh store:
 *  - src/daemon/server/handlers/grant-signer.ts `setSigner` over every caller, holder, approval and
 *    change: the step's answer, or that it refused, and whether the choice orchd holds changed.
 *  - src/daemon/server/guard.ts `grantProof` over every holder and approval: whether it admits.
 *  - handlers/grant.ts `decideGrant` for every holder: whether the operator's plain approval counts. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { grantProof } from "../../../src/daemon/server/guard.ts";
import { approveSignedGrantRpc, challengeGrant, decideGrant } from "../../../src/daemon/server/handlers/grant.ts";
import { setSigner, testSigner } from "../../../src/daemon/server/handlers/grant-signer.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { ensureHost } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { approveGrantRequest, approveSignedGrant, grantIsApproved, issueGrantChallenge, recordGrantRequest, spendGrant } from "../../../src/store/grant-rows.ts";
import { grantSigning, putGrantSigning } from "../../../src/store/grant-signer-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { EnrolledKey, GrantAction, GrantSigner } from "../../../src/types/store.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";

const CALLERS = ["operator", "not-operator"] as const;
const HOLDERS = ["none", "off", "set"] as const;
const APPROVALS = ["none", "unsigned"] as const;
const CHANGES = ["off", "keyed", "unkeyed"] as const;
type Caller = (typeof CALLERS)[number];
type Holder = (typeof HOLDERS)[number];
type Approval = (typeof APPROVALS)[number];
type Change = (typeof CHANGES)[number];

const CALLER_TERMS: Record<Caller, string> = { operator: "Signer.SignerOperator{}", "not-operator": "Signer.SignerNotOperator{}" };
const HOLDER_TERMS: Record<Holder, string> = { none: "Signer.SignerHolderNone{}", off: "Signer.SignerHolderOff{}", set: "Signer.SignerHolderSet{}" };
const ADMIT_APPROVALS = ["unsigned", "forged"] as const;
type AdmitApproval = (typeof ADMIT_APPROVALS)[number];
const ADMIT_TERMS: Record<AdmitApproval, string> = { unsigned: "Signer.AdmitUnsigned{}", forged: "Signer.AdmitForged{}" };
const APPROVAL_TERMS: Record<Approval, string> = { none: "Signer.SignerApprovalNone{}", unsigned: "Signer.SignerApprovalUnsigned{}" };
const CHANGE_TERMS: Record<Change, string> = { off: "Signer.SignerToOff{}", keyed: "Signer.SignerToKeyed{}", unkeyed: "Signer.SignerToUnkeyed{}" };
const STATE_TERMS = { "needs-approval": "Signer.SignerNeedsApproval{}", ready: "Signer.SignerReady{}", set: "Signer.SignerSet{}" } as const;

const OLD_KEY: EnrolledKey = { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "old", always_verified: true };
const NEW_KEY: EnrolledKey = { signer: "pin", algorithm: "ecdsa-p256-sha256", public_key: "new", always_verified: true };
const HELD: GrantSigner = { kind: "tpm", keyName: "orch-guard", key: OLD_KEY, chosenAt: 1 };
const PROBE: GrantAction = { kind: "command.run", params: { probe: "signing" } };

/** What the step asks for, as setSigner's params. */
function asked(change: Change): { readonly to: "off" | "pin"; readonly key: EnrolledKey | null } {
  if (change === "off") return { to: "off", key: null };
  return { to: "pin", key: change === "keyed" ? NEW_KEY : null };
}

/** The choice orchd holds, without when it was made. */
function held(dir: OrchDir): string {
  const signing = grantSigning(dir, hostIdentity().id);
  return JSON.stringify(signing === null ? null : signing.kind === "off" ? "off" : [signing.kind, signing.keyName, signing.key]);
}

/** A fresh store holding `holder`, given to `probe`, then removed. */
function inStore(holder: Holder, probe: (dir: OrchDir) => string): string {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-signer-")));
  try {
    ensureHost(dir, hostIdentity(), Date.now());
    if (holder === "off") putGrantSigning(dir, hostIdentity().id, { kind: "off", chosenAt: 1 });
    if (holder === "set") putGrantSigning(dir, hostIdentity().id, HELD);
    return probe(dir);
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}

function row(caller: Caller, holder: Holder, approval: Approval, change: Change): string {
  return inStore(holder, (dir) => {
    const { to, key } = asked(change);
    if (approval === "unsigned") {
      const request = recordGrantRequest(dir, { kind: "signer.change", params: { to } }, null);
      approveGrantRequest(dir, request.id, hostIdentity().id, SETTINGS_DEFAULTS.grants.approval_ttl_ms);
    }
    const before = held(dir);
    let outcome: string;
    try {
      outcome = STATE_TERMS[setSigner(dir, SETTINGS_DEFAULTS.grants, { to, key, actorIsOperator: caller === "operator" }).state];
    } catch {
      outcome = "Signer.SignerRefused{}";
    }
    const changed = held(dir) === before ? "False{}" : "True{}";
    return `Signer.SignerRow{${[CALLER_TERMS[caller], HOLDER_TERMS[holder], APPROVAL_TERMS[approval], CHANGE_TERMS[change], outcome, changed].join(", ")}}`;
  });
}

/** Whether grantProof admits an approval of the probe: one nobody signed, or one whose signature
 *  the held key never made. */
function admitRow(holder: Holder, approval: AdmitApproval): string {
  return inStore(holder, (dir) => {
    const request = recordGrantRequest(dir, PROBE, null);
    const ttl = SETTINGS_DEFAULTS.grants.approval_ttl_ms;
    if (approval === "unsigned") approveGrantRequest(dir, request.id, hostIdentity().id, ttl);
    else approveSignedGrant(dir, request.id, hostIdentity().id, ttl, { nonce: issueGrantChallenge(dir, request, ttl).nonce, signature: "00" });
    const admitted = grantIsApproved(dir, PROBE, grantProof(dir, SETTINGS_DEFAULTS.grants));
    return `Signer.AdmitRow{${HOLDER_TERMS[holder]}, ${ADMIT_TERMS[approval]}, ${admitted ? "True{}" : "False{}"}}`;
  });
}

/** Whether decideGrant takes the operator's plain approval, with no signature. */
function plainRow(holder: Holder): string {
  return inStore(holder, (dir) => {
    const request = recordGrantRequest(dir, PROBE, null);
    let accepted = true;
    try {
      decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: request.id, decision: "approve", actorIsOperator: true });
    } catch {
      accepted = false;
    }
    return `Signer.PlainRow{${HOLDER_TERMS[holder]}, ${accepted ? "True{}" : "False{}"}}`;
  });
}

/** Every handler that decides a grant or the signer, each asked by a caller that is not the
 *  operator, with a signer set so each reaches its own check. */
const HANDLERS = ["approve", "deny", "challenge", "signed", "set-signer", "test"] as const;
type Handler = (typeof HANDLERS)[number];
const HANDLER_TERMS: Record<Handler, string> = {
  approve: "Signer.HandleApprove{}", deny: "Signer.HandleDeny{}", challenge: "Signer.HandleChallenge{}",
  signed: "Signer.HandleSigned{}", "set-signer": "Signer.HandleSetSigner{}", test: "Signer.HandleTest{}",
};

function ask(dir: OrchDir, handler: Handler, target: string): void {
  const grants = SETTINGS_DEFAULTS.grants;
  switch (handler) {
    case "approve": decideGrant(dir, grants, { target, decision: "approve" }); return;
    case "deny": decideGrant(dir, grants, { target, decision: "deny" }); return;
    case "challenge": challengeGrant(dir, grants, { target }); return;
    case "signed": {
      const request = recordGrantRequest(dir, PROBE, null);
      approveSignedGrantRpc(dir, grants, { target: request.id, nonce: issueGrantChallenge(dir, request, grants.challenge_ttl_ms).nonce, signature: "00" });
      return;
    }
    case "set-signer": setSigner(dir, grants, { to: "pin", key: NEW_KEY }); return;
    case "test": testSigner(dir, grants, { test: null }); return;
  }
}

/** Whether `handler` served a caller that is not the operator. */
function operatorRow(handler: Handler): string {
  return inStore("set", (dir) => {
    const target = recordGrantRequest(dir, PROBE, null).id;
    let served = true;
    try {
      ask(dir, handler, target);
    } catch {
      served = false;
    }
    return `Signer.OperatorRow{${HANDLER_TERMS[handler]}, ${served ? "True{}" : "False{}"}}`;
  });
}

/** An approval of one action, asked of the same action or another, by admission or by spending. */
const BINDINGS = [
  { same: true, use: "admit" }, { same: true, use: "spend" },
  { same: false, use: "admit" }, { same: false, use: "spend" },
] as const;

function bindRow(same: boolean, use: "admit" | "spend"): string {
  return inStore("off", (dir) => {
    const request = recordGrantRequest(dir, PROBE, null);
    approveGrantRequest(dir, request.id, hostIdentity().id, SETTINGS_DEFAULTS.grants.approval_ttl_ms);
    const asked: GrantAction = same ? PROBE : { kind: "command.run", params: { probe: "another" } };
    const proof = grantProof(dir, SETTINGS_DEFAULTS.grants);
    const result = use === "admit" ? grantIsApproved(dir, asked, proof) : spendGrant(dir, asked, null, proof);
    return `Signer.BindRow{${same ? "True{}" : "False{}"}, ${use === "admit" ? "Signer.UseAdmit{}" : "Signer.UseSpend{}"}, ${result ? "True{}" : "False{}"}}`;
  });
}

/** The rows in Signer.domain()'s order: caller, holder, approval, change. */
export function facts(): FactsFile {
  const rows = CALLERS.flatMap((caller) => HOLDERS.flatMap((holder) => APPROVALS.flatMap((approval) => CHANGES.map((change) => row(caller, holder, approval, change)))));
  const admits = HOLDERS.flatMap((holder) => ADMIT_APPROVALS.map((approval) => admitRow(holder, approval)));
  const plains = HOLDERS.map(plainRow);
  return {
    topic: "Signer",
    defs: [
      bendDef("Every step of setting the signer, what setSigner answered, and whether the choice changed.", "signer_rows", "List<Signer.SignerRow>", bendList(rows)),
      bendDef("Every holder with every approval, and whether grantProof admitted it.", "admit_rows", "List<Signer.AdmitRow>", bendList(admits)),
      bendDef("Every holder, and whether decideGrant took the operator's plain approval.", "plain_rows", "List<Signer.PlainRow>", bendList(plains)),
      bendDef("Every grant and signer handler asked by a caller that is not the operator, and whether it served it.", "operator_rows", "List<Signer.OperatorRow>", bendList(HANDLERS.map(operatorRow))),
      bendDef("An approval of one action, asked of the same action or another, by admission or spending.", "bind_rows", "List<Signer.BindRow>", bendList(BINDINGS.map(({ same, use }) => bindRow(same, use)))),
    ],
  };
}
