// The grant signer's picker: setting the signer hands this terminal to orch-guard, which asks for
// your PIN, so the pick runs off the editor's screen.
import { createInterface } from "node:readline";
import { ENTER_ALT_SCREEN, EXIT_ALT_SCREEN } from "../../tui/screen.ts";
import { errorMessage } from "../../util.ts";
import { SIGNER_KINDS } from "../../types/store.ts";
import { askChoice } from "./ask.ts";
import { GRANT_SIGNER_KEY, isSignerChoice, OFF, type SignerChoice } from "./signer-row.ts";
import { reloadRows, type Session } from "./state.ts";

const CHOICE_NOTES: Readonly<Record<SignerChoice, string>> = {
  off: "no signature: approve a grant by answering orch grant in a terminal",
  tpm: "a key in this machine's TPM, unlocked with your PIN; Windows or WSL",
  pin: "orch-guard's own key, sealed with your PIN; any machine",
  hello: "Windows Hello: face, fingerprint or PIN; Windows or WSL",
};

/** Pick the signer; a new pick runs on the plain terminal, where orch-guard asks for the PIN. */
export async function editSigner(session: Session): Promise<void> {
  const signer = session.layers.signer;
  if (signer === null) {
    session.status = "orchd did not answer, so the signer cannot be read or set";
    return reloadRows(session, GRANT_SIGNER_KEY);
  }
  const picked = await askChoice(session, [OFF, ...SIGNER_KINDS], signer.shown, CHOICE_NOTES);
  if (picked === null || picked === signer.shown || !isSignerChoice(picked)) return reloadRows(session, GRANT_SIGNER_KEY);
  process.stdout.write(EXIT_ALT_SCREEN);
  try {
    session.status = await signer.set(picked);
    await shown(`\n✓ ${session.status}\n`);
  } catch (error: unknown) {
    session.status = `${GRANT_SIGNER_KEY}: ${errorMessage(error)}`;
    await shown(`\n✗ ${session.status}\n`);
  } finally {
    process.stdout.write(ENTER_ALT_SCREEN);
  }
  reloadRows(session, GRANT_SIGNER_KEY);
}

/** Leave the outcome on the plain terminal, beside orch-guard's prompt, until the human goes back. */
async function shown(outcome: string): Promise<void> {
  process.stdout.write(outcome);
  const line = createInterface({ input: process.stdin, output: process.stdout });
  await new Promise<void>((resolve) => line.question("Press enter to go back to orch settings. ", () => resolve()));
  line.close();
}
