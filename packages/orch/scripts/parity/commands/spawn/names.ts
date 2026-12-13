import { resolveSpawnNames } from "../../../../src/commands/spawn/names.ts";
import { commandSpec } from "../../../../src/commands/registry.ts";
import type { CommandAt } from "../../../../src/cli/usage.ts";
import { call, printCalls } from "../../calls.ts";

const command = commandSpec("spawn");
if (!command) throw new Error("spawn command is absent");
const at: CommandAt = { command, path: ["spawn"] };
const cases = [[], ["alpha"], ["2"], ["alpha", "alpha"], ["Alpha"], ["alpha", "9"]];
printCalls(cases.map((names) => call("resolveSpawnNames", resolveSpawnNames, at, names)));
