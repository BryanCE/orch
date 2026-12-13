import { isSignerChoice, withSignerRow, UNCHOSEN, type SignerRow } from "../../../../src/settings/shell/signer-row.ts";
import type { EditorSetting, SettingSpec } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";

const spec: SettingSpec = {
  key: "grants.other", group: "grants", help: "example", type: { kind: "text" }, scope: "install",
  read: () => undefined,
};
const rows: EditorSetting[] = [{ spec, value: "x", source: { kind: "default" }, agentWritable: false }];
const signer = (shown: SignerRow["shown"]): SignerRow => ({ shown, set: () => Promise.resolve("changed") });
printCalls([
  ...["orch", "tpm", "pin", "hello", "garm", ""].map((value) => call("isSignerChoice", isSignerChoice, value)),
  call("withSignerRow", withSignerRow, [], signer(UNCHOSEN)),
  call("withSignerRow", withSignerRow, rows, signer("pin")),
]);
