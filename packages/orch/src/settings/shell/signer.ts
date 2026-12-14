// The grant signer's picker: setting the signer hands this terminal to garm, which asks for
// your PIN, so the pick runs off the editor's screen.
import { createInterface } from "node:readline";
import { ENTER_ALT_SCREEN, EXIT_ALT_SCREEN } from "../../tui/screen.ts";
import { errorMessage } from "../../util.ts";
import { SIGNER_KINDS } from "../../types/store.ts";
import { askChoice } from "./ask.ts";
import { GRANT_SIGNER_KEY, isSignerChoice, ORCH, type SignerChoice } from "./signer-row.ts";
import { reloadRows, type Session, type ShellTerminal } from "./state.ts";

const CHOICE_NOTES: Readonly<Record<SignerChoice, string>> = {
  orch: "level 1: orch's own grants, approved by your answer in your own terminal",
  tpm: "level 2, recommended: garm with a key in this machine's TPM, unlocked with your PIN; Windows or WSL",
  pin: "level 2: garm with its own key, sealed with your PIN; any machine",
  hello: "level 2: garm with Windows Hello: face, fingerprint or PIN; Windows or WSL",
};

/** Pick the signer; a new pick runs on the plain terminal, where garm asks for the PIN. */
export async function editSigner(session: Session): Promise<void> {
  const signer = session.layers.signer;
  if (signer === null) {
    session.status = "orchd did not answer, so the signer cannot be read or set";
    return reloadRows(session, GRANT_SIGNER_KEY);
  }
  const picked = await askChoice(session, [ORCH, ...SIGNER_KINDS], signer.shown, CHOICE_NOTES);
  if (picked === null || picked === signer.shown || !isSignerChoice(picked)) return reloadRows(session, GRANT_SIGNER_KEY);
  session.terminal.output.write(EXIT_ALT_SCREEN);
  try {
    session.status = await signer.set(picked);
    await shown(session.terminal, `\n✓ ${session.status}\n`);
  } catch (error: unknown) {
    session.status = `${GRANT_SIGNER_KEY}: ${errorMessage(error)}`;
    await shown(session.terminal, `\n✗ ${session.status}\n`);
  } finally {
    session.terminal.output.write(ENTER_ALT_SCREEN);
  }
  reloadRows(session, GRANT_SIGNER_KEY);
}

/** Leave the outcome on the plain terminal, beside garm's prompt, until the human goes back. */
async function shown(terminal: ShellTerminal, outcome: string): Promise<void> {
  terminal.output.write(outcome);
  const line = createInterface(terminal);
  await new Promise<void>((resolve) => line.question("Press enter to go back to orch settings. ", () => resolve()));
  line.close();
}
