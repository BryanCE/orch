import { call, callAsync, printCalls } from "../../calls.ts";
import { createOrcaHud } from "../../../../src/backends/orca/hud.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";

const orchDir = orchDirAt("/work/project");

function hudCall(id: string | null, paneId: string | null, state: string): unknown {
  const asked: string[] = [];
  const hud = createOrcaHud({
    shellPidOf: (pane) => { asked.push(`shell:${pane}`); return 42; },
    ttyOf: (pid) => { asked.push(`tty:${pid}`); return "/dev/pts/7"; },
    writeTty: (tty, frame) => { asked.push(`write:${tty}:${frame}`); },
  });
  const report = hud.createPaneStatusReporter(id, paneId, orchDir);
  report({ state, cost: 0 });
  return { hudActive: hud.hudActive(id, orchDir), asked };
}

const calls = [
  call("inactiveWithoutId", hudCall, null, "pane-1", "working"),
  call("inactiveWithoutPane", hudCall, null, null, "working"),
  await callAsync("readLabels", async () => createOrcaHud({ shellPidOf: () => null, ttyOf: () => null, writeTty: () => undefined }).readLabels(() => undefined)),
];

printCalls(calls);
