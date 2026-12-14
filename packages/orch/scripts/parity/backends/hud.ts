import { callAsync, printCalls } from "../calls.ts";
import { activePaneHud } from "../../../src/backends/hud.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

printCalls([
  await callAsync("activePaneHud", async () => {
    const hud = activePaneHud(null, orchDirAt("/work/project"));
    hud.statusReporter(null)({ state: "working", task: "fixture", cost: 0 });
    return { labels: await hud.readLabels(() => undefined) };
  }),
]);
