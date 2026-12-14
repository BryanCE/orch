import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdModels } from "../../../src/commands/models.ts";
import { writeSettingsEnabled } from "../../../src/settings/write.ts";

const calls: ParityCall[] = [];
const answers = {
  "harness-catalogues": {
    catalogues: [{ id: "pi", models: [{ spec: "model-a" }], suggested: null, compaction: false, signIn: null, error: null }],
  },
};
const cases = [
  { args: [], answers },
  { args: ["--json"], answers },
  { args: [], answers: {} },
  { args: ["unexpected"], answers },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => {
    writeSettingsEnabled(services.settings, { adapters: ["pi"], backends: [] });
    return cmdModels(services, [...item.args]);
  });
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdModels", args: [item.args, index], result });
}
printCalls(calls);
