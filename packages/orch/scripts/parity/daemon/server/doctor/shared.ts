// parity: live
import { call, printCalls } from "../../../calls.ts";
import { commandOutput } from "../../../../../src/daemon/server/doctor/shared.ts";
import { execPath } from "node:process";

printCalls([
  call("CommandOutput", commandOutput, execPath, ["-e", "process.stdout.write(' parity output \\n')"]),
]);
