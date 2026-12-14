import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { cmdTile } from "../../../../src/commands/spawn/index.ts";

const answer = { outcome: "answer", reason: "no-environment-role", text: "No environment role." };
const cases = [
  { args: ["tab-a", "agent-a"], answers: { tile: answer } },
  { args: ["--json", "tab-a", "agent-a"], answers: { tile: answer } },
  { args: ["tab-a", "agent-a"], answers: {} },
  { args: ["tab-a"], answers: {} },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdTile(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdTile", args: [item.args, index], result });
}
printCalls(calls);
