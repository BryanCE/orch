import { call, printCalls } from "../calls.ts";
import { placedShellPid } from "../../../src/backends/process.ts";

printCalls([
  call("placedShellPid", () => placedShellPid(() => ({ read: () => ({ shellPid: 42, foregroundPid: null, processes: [] }) }))({})),
]);
