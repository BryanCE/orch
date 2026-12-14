import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdCouncil } from "../../../src/commands/council.ts";

const cases = [
  { args: ["round", "review", "subject"], answers: { "council-round": { round: 1, stop: { stop: "rounds", rounds: 1 }, deliveries: [], refused: [] } } },
  { args: ["round", "review", "subject", "--json"], answers: { "council-round": { round: 1, stop: { stop: "rounds", rounds: 1 }, deliveries: [], refused: [] } } },
  { args: ["round", "review", "subject"], answers: {} },
  { args: ["round"], answers: {} },
  { args: ["message", "review", "note"], answers: { "council-message": { round: 1, deliveries: [], refused: [], finished: [] } } },
  { args: ["message", "review", "note", "--json"], answers: { "council-message": { round: 1, deliveries: [], refused: [], finished: [] } } },
  { args: ["message", "review", "note"], answers: {} },
  { args: ["message"], answers: {} },
  { args: ["scores", "review"], answers: { "council-scores": { name: "review", directory: "dir", scale: 10, stop: { stop: "rounds", rounds: 1 }, stopped: null, closedAt: null, members: [], reviews: [] } } },
  { args: ["scores", "review", "--json"], answers: { "council-scores": { name: "review", directory: "dir", scale: 10, stop: { stop: "rounds", rounds: 1 }, stopped: null, closedAt: null, members: [], reviews: [] } } },
  { args: ["scores", "review"], answers: {} },
  { args: ["scores"], answers: {} },
  { args: ["close", "review"], answers: { "council-close": { closed: [] } } },
  { args: ["close", "review", "--json"], answers: { "council-close": { closed: [] } } },
  { args: ["close", "review"], answers: {} },
  { args: ["close"], answers: {} },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdCouncil(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdCouncil", args: [item.args, index], result });
}
printCalls(calls);
