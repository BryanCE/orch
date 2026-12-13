import { isLogLevel, logFile, readLogRecords } from "../../src/log.ts";
import { call, printCalls } from "./calls.ts";
import { orchDirAt } from "../../src/orch-dir.ts";

const dir = orchDirAt("/tmp/orch-parity-log-missing");
printCalls([
  ...["error", "warn", "info", "debug", "trace", "nope", 3, null].map((value) => call("isLogLevel", isLogLevel, value)),
  call("logFile", logFile, dir),
  call("readLogRecords", readLogRecords, dir, {}),
]);
