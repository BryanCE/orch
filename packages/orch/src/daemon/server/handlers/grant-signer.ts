// How the human approves grants: not chosen, which approves none; off, by the human's choice; or a
// signer, the key whose signature alone approves a grant. Choosing takes the operator; once a
// signer is set, changing it or turning signing off also takes a `signer.change` grant that signer
// signed, so nothing but the human's own key retires it.
import { randomBytes } from "node:crypto";
import { putGrantSigning } from "../../../store/grant-signer-rows.ts";
import { recordGrantRequest, spendGrant } from "../../../store/grant-rows.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import type { GrantAction, GrantSigning } from "../../../types/store.ts";
import type { ParamsOf, ResultOf, SigningView } from "../../client/protocol.ts";
import { grantProof, hereSigner, hereSigning } from "../guard.ts";
import { admitHome, hereHost } from "./grant.ts";

function viewOf(signing: GrantSigning): SigningView {
  return signing.kind === "off" ? { kind: "off" } : { kind: signing.kind, keyName: signing.keyName };
}

export function readSigner(directory: OrchDir): ResultOf<"grant-signer"> {
  const signing = hereSigning(directory);
  return { signing: signing === null ? null : viewOf(signing) };
}

/**
 * One step of setting how grants are approved to `to`. With a signer set and no approval it signed
 * for this change, the step records the request it must sign. Otherwise a new signer with no key
 * yet gets the name to enroll its key under, and with the key, or for `off`, the step spends any
 * approval and makes the change.
 */
export function setSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signer-set">): ResultOf<"grant-signer-set"> {
  if (params.actorIsOperator !== true) throw new Error("only the human sets the signer: run orch settings in your own terminal, never from an agent.");
  const current = hereSigner(directory);
  const action: GrantAction = { kind: "signer.change", params: { to: params.to } };
  const proof = grantProof(directory, settings);
  if (current !== null) {
    const admitted = admitHome(directory, action, null, proof);
    if (!admitted.granted) return { state: "needs-approval", requestId: admitted.requestId };
  }
  if (params.to !== "off" && params.key === null) return { state: "ready", keyName: settings.key_name };
  if (current !== null && !spendGrant(directory, action, null, proof)) {
    throw new Error("the signed approval to change the signer is spent or expired: set the signer again.");
  }
  const chosenAt = Date.now();
  const signing: GrantSigning = params.to === "off" || params.key === null
    ? { kind: "off", chosenAt }
    : { kind: params.to, keyName: settings.key_name, key: params.key, chosenAt };
  putGrantSigning(directory, hereHost(directory), signing);
  return { state: "set", signing: viewOf(signing) };
}

/** The action `orch grant test` has the human sign: it approves nothing. */
function testAction(test: string): GrantAction {
  return { kind: "signer.test", params: { test } };
}

/**
 * `orch grant test`, in two steps around the human's signature. First, record a request for an
 * action that approves nothing, for the human to sign as `orch grant` signs a real one. Then use
 * its approval once, through the same proof a real grant passes, and say whether it was accepted.
 */
export function testSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-test">): ResultOf<"grant-test"> {
  if (params.actorIsOperator !== true) throw new Error("only the human tests the signer: run orch grant test in your own terminal.");
  const signer = hereSigner(directory);
  if (signer === null) {
    throw new Error(hereSigning(directory) === null
      ? "no signer is chosen, so there is nothing to test: choose one in orch settings, on the grants.signer row."
      : "signing is off, so there is no signature to test: set a signer in orch settings, on the grants.signer row.");
  }
  if (params.test === null) {
    const test = randomBytes(16).toString("hex");
    return { state: "asked", requestId: recordGrantRequest(directory, testAction(test), null).id, test, signer: signer.kind };
  }
  return { state: "used", accepted: spendGrant(directory, testAction(params.test), null, grantProof(directory, settings)) };
}
