// How the human approves grants: not chosen, which approves none; off, by the human's choice; or a
// signer, the key whose signature alone approves a grant. orch-guard holds the choice and keeps the
// rule that a set signer changes only by spending a `guard.signing` approval it signed; orchd adds
// that only the operator chooses.
import { randomBytes } from "node:crypto";
import type { OrchDir } from "../../../types/core.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import type { GrantAction, GrantSigning } from "../../../types/store.ts";
import type { ParamsOf, ResultOf, SigningView } from "../../client/protocol.ts";
import { guardOf } from "../guard.ts";

function viewOf(signing: GrantSigning): SigningView {
  return signing.kind === "off" ? { kind: "off" } : { kind: signing.kind, keyName: signing.keyName };
}

export function readSigner(directory: OrchDir, settings: GrantSettings): ResultOf<"grant-signer"> {
  const signing = guardOf(directory, settings).signing();
  return { signing: signing === null ? null : viewOf(signing) };
}

/** One step of making `to` how grants are approved: the request a set signer must sign first, the
 *  key name a new signer enrolls under, or the choice made. */
export function setSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signer-set">): ResultOf<"grant-signer-set"> {
  if (params.actorIsOperator !== true) throw new Error("only the human sets the signer: run orch settings in your own terminal, never from an agent.");
  const step = guardOf(directory, settings).setSigning(params.to, params.key);
  return step.state === "set" ? { state: "set", signing: viewOf(step.signing) } : step;
}

/** The action `orch grant test` has the human sign: it approves nothing. */
function testAction(test: string): GrantAction {
  return { kind: "signer.test", params: { test } };
}

/**
 * `orch grant test`, in two steps around the human's signature. First, ask for an action that
 * approves nothing, for the human to sign as `orch grant` signs a real one. Then use its approval
 * once, as a real grant is used, and say whether it was accepted.
 */
export function testSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-test">): ResultOf<"grant-test"> {
  if (params.actorIsOperator !== true) throw new Error("only the human tests the signer: run orch grant test in your own terminal.");
  const guard = guardOf(directory, settings);
  const signing = guard.signing();
  if (signing === null) throw new Error("no signer is chosen, so there is nothing to test: choose one in orch settings, on the grants.signer row.");
  if (signing.kind === "off") throw new Error("signing is off, so there is no signature to test: set a signer in orch settings, on the grants.signer row.");
  if (params.test === null) {
    const test = randomBytes(16).toString("hex");
    return { state: "asked", requestId: guard.request(testAction(test), null, false).id, test, signer: signing.kind };
  }
  return { state: "used", accepted: guard.spend(testAction(params.test), null) };
}
