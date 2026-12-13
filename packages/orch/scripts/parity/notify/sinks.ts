import { call, printCalls } from "../calls.ts";
import { commandArgv, stringArray } from "../../../src/notify/sinks.ts";

const values: unknown[] = [
  ["notify-send", "title"],
  [],
  ["notify-send", 3],
  "notify-send",
  null,
];

printCalls([
  ...values.map((value) => call("stringArray", stringArray, value)),
  call("commandArgv", commandArgv, "notify-send --help"),
  call("commandArgv", commandArgv, ["notify-send", "--help"]),
]);
