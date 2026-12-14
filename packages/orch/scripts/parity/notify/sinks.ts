import { call, printCalls } from "../calls.ts";
import { commandArgv } from "../../../src/notify/sinks.ts";

printCalls([
  call("commandArgv", commandArgv, "notify-send --help"),
  call("commandArgv", commandArgv, ["notify-send", "--help"]),
]);
