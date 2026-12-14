import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdSettings } from "../../../src/commands/settings.ts";

const calls: ParityCall[] = [];
const settingsText = '{\n  "schemaVersion": 1,\n  "runtime": "node"\n}\n';
const read = { host: null, global: { file: "/fixed/settings.json", text: settingsText }, project: null };
const written = { host: null, file: "/fixed/settings.json", text: settingsText, rewrote: ["defaults.thinking"] };
const cases = [
  { args: ["runtime"], answers: { "settings-read": read } },
  { args: ["defaults.thinking", "high"], answers: { "settings-read": read, "settings-write": written } },
  { args: ["--json"], answers: { "settings-read": read } },
  { args: ["runtime", "extra", "unexpected"], answers: { "settings-read": read } },
  { args: ["runtime"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdSettings(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdSettings", args: [item.args, index], result });
}
printCalls(calls);
