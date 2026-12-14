import { call, printCalls } from "../calls.ts";
import { requiredWord } from "../../../src/commands/panes.ts";
import { parseCommand } from "../../../src/commands/registry.ts";

const invocations = [
  parseCommand("keys", ["agent", "C-c"]),
  parseCommand("keys", []),
  parseCommand("keys", [""]),
  parseCommand("keys", ["模型"]),
];

printCalls([
  call("requiredWord", requiredWord, invocations[0], 0),
  call("requiredWord", requiredWord, invocations[1], 0),
  call("requiredWord", requiredWord, invocations[2], 0),
  call("requiredWord", requiredWord, invocations[3], 0),
  call("requiredWord", requiredWord, invocations[0], 1),
]);
