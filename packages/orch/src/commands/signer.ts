// The human's side of signing: approving a grant with a signature, and choosing how grants are
// approved: orch's own grants, or a garm signer. orchd decides and records; garm, on this
// terminal, holds the key.
// Each step throws its refusal, so the settings editor can show it and stay open.
import { ENROLLED_KEY, type SigningView } from "../protocol/shapes/grants.ts";
import { runGuard, type GuardSigner } from "../grants/garm/terminal.ts";
import type { DaemonClient } from "../types/services.ts";
import type { SigningChoice } from "../types/store.ts";
import { errorMessage } from "../util.ts";
import { askDaemon, callDaemon } from "./daemon.ts";
import { registerCaller } from "./self.ts";

/** How this machine's orchd approves grants, or null when the human has not chosen. */
export async function currentSigning(services: DaemonClient): Promise<SigningView | null> {
  return (await askDaemon(services, "grant-signer", undefined)).signing;
}

function keyed(signing: SigningView | null): GuardSigner | null {
  return signing === null || signing.kind === "orch" ? null : signing;
}

function forgetReplaced(services: DaemonClient, before: GuardSigner | null, after: GuardSigner | null): void {
  if (before !== null && (after === null || after.kind !== before.kind || after.keyName !== before.keyName)) {
    try {
      runGuard(services.orchDir, "forget", before, services.machine.getenv, services.machine.environ);
    } catch (error: unknown) {
      services.logger.warn("signer.old-key-retained", { kind: before.kind, keyName: before.keyName, error: errorMessage(error) });
    }
  }
}

/** Approve grant `id` with the signer's signature over orchd's challenge. Returns when it expires. */
export async function signGrant(services: DaemonClient, id: string): Promise<number> {
  const challenge = await callDaemon(services, "grant-challenge", { target: id });
  const signature = runGuard(services.orchDir, "sign", challenge.signer, services.machine.getenv, services.machine.environ, JSON.stringify({ nonce: challenge.nonce, action: challenge.action }));
  return (await callDaemon(services, "grant-signed", { target: id, nonce: challenge.nonce, signature })).expiresAt;
}

/** Make `to` how grants are approved. A signer already set signs the change first; a new one enrolls
 *  its key on this terminal. The old key is deleted once orchd holds the new choice. Returns what
 *  changed. */
export async function setSigner(services: DaemonClient, to: SigningChoice): Promise<string> {
  // orch settings skips registration, and orchd knows the human's terminal as the operator only
  // once it has a row.
  await registerCaller(services);
  const before = keyed(await currentSigning(services));
  let step = await callDaemon(services, "grant-signer-set", { to, key: null });
  if (step.state === "needs-approval") {
    process.stdout.write(`\nChanging the signer takes your current ${before?.kind ?? "signer"}'s signature.\n`);
    await signGrant(services, step.requestId);
    step = await callDaemon(services, "grant-signer-set", { to, key: null });
  }
  if (step.state === "ready" && to !== "orch") {
    process.stdout.write(`\nSetting up the ${to} signer.\n`);
    const key = ENROLLED_KEY.parse(JSON.parse(runGuard(services.orchDir, "enroll", { kind: to, keyName: step.keyName }, services.machine.getenv, services.machine.environ)));
    step = await callDaemon(services, "grant-signer-set", { to, key });
  }
  if (step.state !== "set") throw new Error("orchd did not set the signer: run it again.");
  const after = keyed(step.signing);
  forgetReplaced(services, before, after);
  return after === null ? "orch's own grants: approving a grant is answering orch grant in your own terminal" : `garm signer ${after.kind}: approving a grant takes your PIN`;
}
