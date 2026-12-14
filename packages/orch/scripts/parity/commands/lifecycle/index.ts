import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { ownedAgentKeys } from "../../../../src/commands/lifecycle/index.ts";

const calls: ParityCall[] = [];
for (const [keys, refused] of [[["agent-a", "agent-b"], false], [[], false], [[], true]] as const) {
  const run = await againstFake(refused ? {} : { "owned-agents": { keys } }, async (services) => ownedAgentKeys(services));
  calls.push({ fn: "ownedAgentKeys", args: [keys, refused], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
