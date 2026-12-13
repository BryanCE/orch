import { paneBoundary } from "../../../src/control/pane-boundary.ts";
import { call, printCalls } from "../calls.ts";

printCalls([
  call("paneBoundary", paneBoundary, "agent", "send", "role", true),
  call("paneBoundary", paneBoundary, "agent", "send", "role", false),
  call("paneBoundary", paneBoundary, "agent", "send", null, true),
  call("paneBoundary", paneBoundary, "agent", "send", null, false),
]);
