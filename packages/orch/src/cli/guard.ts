// orch-guard is orch's grant system. Only the human's terminal can ask for the PIN, so the CLI
// starts orch's own orch-guard here: stdin and stdout carry orch's data, and orch-guard asks for
// the PIN on the terminal and writes what it shows to stderr. This is the one process the CLI
// starts for itself (HUMAN_TERMINAL in scripts/check-layers.ts).
import { spawnSync } from "node:child_process";
import { guardBinary, guardEnv } from "../guard-binary.ts";
import type { OrchDir } from "../types/core.ts";
import type { SignerKind } from "../types/store.ts";

/** orch-guard's exit when the human did not sign: CANCELLED_EXIT in packages/guard/src/lib.rs. */
const GUARD_CANCELLED = 3;

/** The signer orch-guard acts as: its kind and the name its key lives under. */
export interface GuardSigner {
  readonly kind: SignerKind;
  readonly keyName: string;
}

/** Run orch-guard's `verb` as `signer`, `input` on its stdin, and return what it prints. Throws
 *  when it cannot run, when the human did not sign, or when it refused: its reason is on the
 *  terminal already. */
export function runGuard(orchDir: OrchDir, verb: "enroll" | "sign" | "forget", signer: GuardSigner, input = ""): string {
  const binary = guardBinary();
  const run = spawnSync(binary, [verb, "--signer", signer.kind, "--key-name", signer.keyName], { input, encoding: "utf8", stdio: ["pipe", "pipe", "inherit"], env: guardEnv(orchDir) });
  if (run.error !== undefined) throw new Error(`orch cannot run its orch-guard at ${binary}: ${run.error.message}`);
  if (run.status === GUARD_CANCELLED) throw new Error("not approved: you did not sign.");
  if (run.status !== 0) throw new Error("orch-guard refused: its reason is above.");
  return run.stdout.trim();
}
