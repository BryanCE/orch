import { readCount } from "../../../src/cli/count.ts";
import type { CommandSpec } from "../../../src/protocol/cli.ts";
import type { Invocation } from "../../../src/cli/spec.ts";
import { call, printCalls } from "../calls.ts";
const command: CommandSpec = { name: "tail", summary: "tail", flags: [{ name: "-n", arity: "one", placeholder: "<count>", help: "count" }] };
function invocation(value: string | undefined): Invocation {
 const values = new Map<string, string>(value === undefined ? [] : [["-n", value]]);
 return { command, path: ["tail"], positional: [], undeclared: new Map(), flags: { has: () => false, value: (name) => values.get(name), values: () => [] } };
}
printCalls([null, "3", "0", "2.5", "9007199254740992", "x"].map((value) => call("readCount", (given: string | null) => readCount(invocation(given ?? undefined)), value)));
