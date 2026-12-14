import { call, printCalls } from "../calls.ts";
import { resultText, die } from "../../../src/commands/target.ts";

printCalls([
  call("resultText", resultText, { text: "value" }),
  call("resultText", resultText, { text: 3 }),
  call("resultText", resultText, null),
  call("die", die, "refused"),
]);
