import { call, printCalls } from "../../calls.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { eventHost, heldAgentHost, harnessEventFromReport } from "../../../../src/daemon/server/status-events.ts";

const missingDirectory = orchDirAt("/tmp/orch-status-events-parity-missing");

printCalls([
  call("eventHost", eventHost, missingDirectory, "missing-agent"),
  call("heldAgentHost", heldAgentHost, missingDirectory, "missing-agent"),
  call("harnessEventFromReport", harnessEventFromReport, missingDirectory, "missing-agent", {
    event: "event",
    at: 0,
    summary: "summary",
  }, 80),
]);
