import { call, printCalls } from "../calls.ts";
import { humanResult } from "../../../src/commands/results.ts";

printCalls([
  call("humanResult", humanResult, "plain result"),
  call("humanResult", humanResult, { text: "reported text" }),
  call("humanResult", humanResult, { text: 7, value: true }),
  call("humanResult", humanResult, { value: "模型" }),
  call("humanResult", humanResult, null),
  call("humanResult", humanResult, ["first", "second"]),
]);
