// The wiring every pi-shaped harness gets: orch's bridge, the orchestrator seat, and the monitor
// tool. A composition root names its harness and calls this; it never copies the wiring.
import { registerHarnessBridge } from "orch/core/agent/harness-bridge.ts";
import { envOrchDir } from "orch/core/orch-dir.ts";
import { machineFromProcess } from "orch/core/machine.ts";
import { fileSettingsManager, projectViewSettingsManager } from "orch/core/settings/manager.ts";
import { projectRoot } from "orch/core/util.ts";
import { registerOrchSeat } from "./seat/index.ts";
import { registerMonitor } from "./monitor/index.ts";
import type { HarnessApi, HarnessIdentity } from "orch/core/types/agent.ts";

export function composePiShaped(harness: HarnessApi, identity: HarnessIdentity, extensionHash: string): void {
  const machine = machineFromProcess();
  const orchDir = envOrchDir(machine.getenv);
  const settings = projectViewSettingsManager(projectRoot(machine.getenv), fileSettingsManager(orchDir, machine.now));
  const bridge = registerHarnessBridge(harness, identity, extensionHash, { orchDir, settings, machine });
  // The shared bridge exposes only the common harness surface; the seat (status line,
  // /orch-view dashboard, per-agent views) and the monitor tool need the pi-shaped API.
  registerOrchSeat(harness, settings, { machine, orchDir, ownKey: bridge.ownKey });
  // The monitor watches other agents' work: a lead's tool.
  if (!bridge.worker) registerMonitor(harness, settings);
}
