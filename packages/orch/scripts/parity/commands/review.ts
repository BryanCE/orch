import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdReview } from "../../../src/commands/review.ts";
import type { ResultOf } from "../../../src/protocol/methods.ts";

const empty: ResultOf<"reviews"> = { reviews: [] };
const cases = [
  { args: ["list"], answers: { reviews: empty } },
  { args: ["list", "--json"], answers: { reviews: empty } },
  { args: ["list", "extra"], answers: {} },
  { args: ["list"], answers: {} },
];
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdReview(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdReview", args: [item.args, index], result });
}
printCalls(calls);
