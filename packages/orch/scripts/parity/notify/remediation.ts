import { call, printCalls } from "../calls.ts";
import { notifierRemediation } from "../../../src/notify/remediation.ts";

printCalls([
  call("notifierRemediation", notifierRemediation, "unknown"),
  call("notifierRemediation", notifierRemediation, "desktop"),
  call("notifierRemediation", notifierRemediation, "sound"),
  call("notifierRemediation", notifierRemediation, "command", { command: ["missing-tool", "arg"] }),
  call("notifierRemediation", notifierRemediation, "command", { command: [] }),
  call("notifierRemediation", notifierRemediation, "desktop", {}, "declared fix"),
]);
