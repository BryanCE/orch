import { call, printCalls } from "../../calls.ts";
import { eventHost, heldAgentHost, harnessEventFromReport } from "../../../../src/daemon/server/status-events.ts";

const missingDirectory = "/tmp/orch-status-events-parity-missing";

printCalls([
  call("eventHost", eventHost, missingDirectory, "missing-agent"),
  call("heldAgentHost", heldAgentHost, missingDirectory, "missing-agent"),
  call("harnessEventFromReport", harnessEventFromReport, missingDirectory, "missing-agent", {
    event: "event",
    at: 0,
    summary: "summary",
  }, 80),
]);
