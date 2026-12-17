import type { OrchDir } from "../../../types/core.ts";
import { existsSync } from "node:fs";
import { getBackend } from "../../../backends/registry.ts";
import { placeAgentIfAny, processLiveness } from "../../../process-place.ts";
import { databasePath } from "../../../store/connection.ts";
import { currentProcess, currentTuning, recordedPanes } from "../../../store/interval-rows.ts";
import { openLeases } from "../../../store/lease-rows.ts";
import { liveAgentViews } from "../../../store/agent-view.ts";
import { openAgentProcessRows } from "../../../store/process-rows.ts";
import { modelSpec } from "../../../policy/thinking.ts";
import { selectAgentStatus } from "../../../store/status-rows.ts";
import type { CheckResult, DeclaredVsRealityDependencies, PlexerInventoryEntry } from "../../../types/doctor.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

const DEFAULT_DEPENDENCIES: DeclaredVsRealityDependencies = {
  processAlive: (here, orchDir, process) => processLiveness(here, orchDir, process) !== "dead",
  plexerInventory: defaultInventory,
  agentStatus: selectAgentStatus,
};

/** The doctor asks through injected `processAlive` so a check can be run against
 *  a stated reality, which is the whole point of comparing declared to real. */
function recordedProcessAlive(here: Here, orchDir: OrchDir, agentId: string, dependencies: DeclaredVsRealityDependencies): boolean {
  const place = placeAgentIfAny(here, orchDir, agentId);
  if (place === null) return false;
  switch (place.kind) {
    case "here": {
      const row = currentProcess(orchDir, place.agent);
      return row !== undefined && dependencies.processAlive(here, orchDir, row);
    }
    // Another host's orchd answers for its own agents' processes; from here that is unknown,
    // which is never dead.
    case "linked":
    case "unreachable":
      return true;
    default: {
      const exhaustive: never = place;
      throw new Error(`unknown agent place ${String(exhaustive)}`);
    }
  }
}

async function defaultInventory(plexerId: string): Promise<readonly PlexerInventoryEntry[]> {
  const backend = getBackend(plexerId);
  if (!backend?.placementInventory) return [];
  try {
    return (await backend.placementInventory.list()).map((target) => ({ handle: target.handle }));
  } catch {
    return [];
  }
}

function leaseFindings(here: Here, orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies): string[] {
  return openLeases(orchDir).flatMap(({ agentId, orchId: holderId }) => recordedProcessAlive(here, orchDir, holderId, dependencies) ? [] : [
    `lease row agent=${agentId} holder=${holderId}: recorded holder process is not alive; real process is absent or dead. Fix: release or adopt the lease deliberately, then renew it with a live holder`,
  ]);
}

async function environmentFindings(orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies): Promise<string[]> {
  const findings = await Promise.all(recordedPanes(orchDir).map(async ({ agentId, plexerId, handle }) => {
    const reality = await dependencies.plexerInventory(plexerId);
    // A null inventory is "this plexer could not be asked", which is not evidence
    // the handle is gone — declaring a mismatch there would invent one.
    if (reality === null || reality.some((entry) => String(entry.handle) === handle)) return [];
    return [`environment row agent=${agentId}: recorded plexer=${plexerId} handle=${handle}, but the real plexer has no such handle. Fix: inspect the plexer and record the agent's current environment or close the ended agent`];
  }));
  return findings.flat();
}

function orphanFindings(here: Here, orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies): string[] {
  const leased = new Set(openLeases(orchDir).map((lease) => lease.agentId));
  const rows = openAgentProcessRows(orchDir)
    .filter((row) => row.endingAgentId === null && row.spawnerId !== null && !leased.has(row.agentId))
    .sort((left, right) => left.agentId < right.agentId ? -1 : left.agentId > right.agentId ? 1 : 0);
  return rows.flatMap(({ agentId, spawnerId }) => {
    if (spawnerId === null) return [];
    if (!recordedProcessAlive(here, orchDir, agentId, dependencies)) return [];
    if (recordedProcessAlive(here, orchDir, spawnerId, dependencies)) return [];
    return [`orphan row agent=${agentId} spawner=${spawnerId}: recorded agent is live with no lease, but the real spawner process is not alive. Fix: adopt the agent deliberately or close it; do not wait for an automatic reap`];
  });
}

function tuningFindings(orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies): string[] {
  return liveAgentViews(orchDir).flatMap((agent) => {
    const tuning = currentTuning(orchDir, agent.id);
    const status = dependencies.agentStatus(orchDir, agent.id);
    if (tuning === undefined || status === undefined) return [];
    const declared = modelSpec(tuning.model, tuning.thinking);
    const runningModel = `${status.modelProvider}/${status.modelId}`;
    const running = modelSpec(runningModel, status.thinking);
    if (declared === running) return [];
    return [`agent ${agent.name}: declared ${declared}, running ${running}`];
  });
}

export async function checkDeclaredVsReality(here: Here, orchDir: OrchDir, dependencies: DeclaredVsRealityDependencies = DEFAULT_DEPENDENCIES): Promise<CheckResult> {
  if (!existsSync(databasePath(orchDir))) {
    return { id: "declared-vs-reality", label: "Declared vs reality", status: "ok", detail: "no store to compare" };
  }
  const findings = [...leaseFindings(here, orchDir, dependencies), ...await environmentFindings(orchDir, dependencies), ...orphanFindings(here, orchDir, dependencies), ...tuningFindings(orchDir, dependencies)];
  if (!findings.length) return { id: "declared-vs-reality", label: "Declared vs reality", status: "ok", detail: "no declared-vs-reality mismatches" };
  return { id: "declared-vs-reality", label: "Declared vs reality", status: "warn", detail: findings.join("\n    ") };
}
