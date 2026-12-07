// The grant signer's row as the settings editor holds it. orchd holds the signer, not a settings
// file, so the row reads and sets it through `SignerRow`.
import { SIGNER_KINDS, type SigningChoice } from "../../types/store.ts";
import type { EditorSetting, SettingSpec } from "../../types/settings.ts";

export const GRANT_SIGNER_KEY = "grants.signer";

/** orch's own grants, level 1. */
export const ORCH = "orch";
export type SignerChoice = SigningChoice;

/** What the row shows before the human chooses: no grant is approved until then. */
export const UNCHOSEN = "not chosen";

/** The grant signer as the editor shows and sets it. */
export interface SignerRow {
  /** How grants are approved now: orch's own, a garm signer, or not chosen. */
  shown: SignerChoice | typeof UNCHOSEN;
  /** Set the signer to `to`, on this terminal. Returns what changed. */
  readonly set: (to: SignerChoice) => Promise<string>;
}

/** Why the signer row takes no reset and is never agent-writable. */
export const SIGNER_FIXED = `${GRANT_SIGNER_KEY} changes only with enter, and only with your signature: no agent ever sets it`;

export function isSignerChoice(value: string): value is SignerChoice {
  return value === ORCH || SIGNER_KINDS.some((kind) => kind === value);
}

const SIGNER_SPEC: SettingSpec = {
  key: GRANT_SIGNER_KEY,
  group: "grants",
  help: "How you approve a grant. Until you choose, no grant is approved. orch is level 1: orch's own grants, approved by your answer in your own terminal. tpm, pin and hello are level 2, recommended: garm, a separate program, holds every grant and your key, and only your signature approves. Enter picks one and asks for its PIN here. Once a garm signer is set, changing it or going back to orch's own grants takes its signature first.",
  type: { kind: "signer" },
  scope: "install",
  read: () => undefined,
  write: () => {
    throw new Error(SIGNER_FIXED);
  },
};

/** `rows` with the signer's row first among the grants rows. */
export function withSignerRow(rows: readonly EditorSetting[], signer: SignerRow): EditorSetting[] {
  const row: EditorSetting = { spec: SIGNER_SPEC, value: signer.shown, source: signer.shown === UNCHOSEN ? { kind: "default" } : { kind: "orchd" }, agentWritable: false };
  const at = rows.findIndex((entry) => entry.spec.key.startsWith("grants."));
  return at < 0 ? [...rows, row] : [...rows.slice(0, at), row, ...rows.slice(at)];
}

