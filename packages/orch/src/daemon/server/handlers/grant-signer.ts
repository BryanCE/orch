// How the human approves grants: not chosen, which approves none; orch's own grants, level 1, where
// the human's answer approves; or a garm signer, level 2, whose signature alone approves. garm keeps
// the rule that its signer changes only by spending a `garm.signing` approval it signed; orchd adds
// that only the operator chooses.
import { randomBytes } from "node:crypto";
import type { OrchDir } from "../../../types/core.ts";
import type { Machine } from "../../../machine.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import type { GrantAction, GrantSigning } from "../../../types/store.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { SigningView } from "../../../protocol/shapes/grants.ts";
import { guardOf } from "../../../grants/registry.ts";

function viewOf(signing: GrantSigning): SigningView {
  return signing.kind === "orch" ? { kind: "orch" } : { kind: signing.kind, keyName: signing.keyName };
}

export function readSigner(directory: OrchDir, settings: GrantSettings, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant-signer"> {
  const signing = guardOf(directory, settings, getenv, environ).signing();
  return { signing: signing === null ? null : viewOf(signing) };
}

/** One step of making `to` how grants are approved: the request a set signer must sign first, the
 *  key name a new signer enrolls under, or the choice made. */
export function setSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signer-set">, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant-signer-set"> {
  if (params.actorIsOperator !== true) throw new Error("only the human sets the signer: run orch settings in your own terminal, never from an agent.");
  const step = guardOf(directory, settings, getenv, environ).setSigning(params.to, params.key);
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
export function testSigner(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-test">, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant-test"> {
  if (params.actorIsOperator !== true) throw new Error("only the human tests the signer: run orch grant test in your own terminal.");
  const guard = guardOf(directory, settings, getenv, environ);
  const signing = guard.signing();
  if (signing === null) throw new Error("no signer is chosen, so there is nothing to test: choose one in orch settings, on the grants.signer row.");
  if (signing.kind === "orch") throw new Error("orch's own grants take no signature, so there is nothing to test: set a garm signer in orch settings, on the grants.signer row.");
  if (params.test === null) {
    const test = randomBytes(16).toString("hex");
    return { state: "asked", requestId: guard.request(testAction(test), null, false).id, test, signer: signing.kind };
  }
  return { state: "used", accepted: guard.spend(testAction(params.test), null) };
}
