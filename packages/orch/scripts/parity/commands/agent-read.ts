import { call, printCalls } from "../calls.ts";
import { hostLine } from "../../../src/commands/agent-read.ts";

printCalls([
  call("hostLine", hostLine, null),
  call("hostLine", hostLine, "local"),
  call("hostLine", hostLine, "remote-host"),
  call("hostLine", hostLine, ""),
  call("hostLine", hostLine, "東京"),
]);
