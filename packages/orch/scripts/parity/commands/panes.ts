import { call, printCalls } from "../calls.ts";
import { requiredWord } from "../../../src/commands/panes.ts";
import { parseCommand } from "../../../src/commands/registry.ts";

const twoWords = parseCommand("keys", ["agent", "C-c"]);
const noWords = parseCommand("keys", []);
const emptyWord = parseCommand("keys", [""]);
const wideWord = parseCommand("keys", ["模型"]);

printCalls([
  call("requiredWord", requiredWord, twoWords, 0),
  call("requiredWord", requiredWord, noWords, 0),
  call("requiredWord", requiredWord, emptyWord, 0),
  call("requiredWord", requiredWord, wideWord, 0),
  call("requiredWord", requiredWord, twoWords, 1),
]);
