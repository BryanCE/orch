import { describeHandle, isBackendId } from "../../../src/shared/plexer.ts";
import { call, printCalls } from "../calls.ts";
printCalls([
  call("describeHandle", describeHandle, "pane-1"),
  ...["herdr", "tmux", "orca", "headless", "held", "bad"].map((id) => call("isBackendId", isBackendId, id)),
]);
