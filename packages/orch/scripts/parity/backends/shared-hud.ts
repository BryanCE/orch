import { call, printCalls } from "../calls.ts";
import { isHudPaneActive, resolveHudPane } from "../../../src/backends/shared-hud.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

const orchDir = orchDirAt("/unused");
printCalls([
  call("resolveHudPane", resolveHudPane, null, orchDir, "tmux"),
  call("resolveHudPane", resolveHudPane, "not-an-agent", orchDir, "tmux"),
  call("isHudPaneActive", isHudPaneActive, null, orchDir, "tmux"),
  call("isHudPaneActive", isHudPaneActive, "not-an-agent", orchDir, "tmux"),
]);
