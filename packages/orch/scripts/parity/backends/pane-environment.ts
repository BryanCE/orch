import { call, printCalls } from "../calls.ts";
import { hasPaneHandle, resolvePaneHandle } from "../../../src/backends/pane-environment.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

// Only ids that are not agent ids are recorded: an agent id reads the store, and these return before it.
const orchDir = orchDirAt("/work/project/orch");
const ids: (string | null)[] = [null, "", "short", "ABCDEFGHIJ", "0123456789!", "0123456789a", "模型模型模型模型模型"];

const calls = [
  ...ids.map((id) => call("resolvePaneHandle", resolvePaneHandle, id, orchDir, "tmux")),
  ...ids.map((id) => call("hasPaneHandle", hasPaneHandle, id, orchDir, "tmux")),
];

printCalls(calls);
