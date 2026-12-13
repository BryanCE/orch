import { call, printCalls } from "../calls.ts";
import { firstNonEmptyText, resultText, die } from "../../../src/commands/target.ts";

printCalls([
  call("firstNonEmptyText", firstNonEmptyText),
  call("firstNonEmptyText", firstNonEmptyText, "", null, "hello", "later"),
  call("resultText", resultText, { text: "value" }),
  call("resultText", resultText, { text: 3 }),
  call("resultText", resultText, null),
  call("die", die, "refused"),
]);
