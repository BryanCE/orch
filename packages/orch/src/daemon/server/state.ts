import { globalSettings } from "./project-settings.ts";
import type { OrchDir } from "../../types/core.ts";
import { rpcCall } from "../client/rpc.ts";
import { agentViewIndex } from "../../store/agent-view.ts";
import { fleetLeaseFacts } from "../../agent/drive-state.ts";
import { linkAttached } from "../../control/agent-links.ts";
import { buildFleetStatus } from "./fleet-status.ts";
import type { RpcServer } from "../../types/daemon.ts";
import type { FleetStatus } from "../../protocol/shapes/fleet.ts";
import type { HeldPtysByPid, PtyHolder, PtyScreens } from "../../types/pty.ts";
import type { PipesProvider } from "../../types/pipes.ts";
import type { DaemonServices } from "../../types/services.ts";
import type { WakeSignal } from "./wake.ts";
import { phaseClock } from "./phase-clock.ts";
import type { HostLinks } from "../../hosts/link.ts";
import type { Receipts } from "./receipts.ts";
import { recordedProcessIsLive } from "../../process-place.ts";
import type { Here } from "../../protocol/shapes/host.ts";
import type { Machine } from "../../machine.ts";
import type { BootRecord } from "./boot.ts";

/** The one spelling of "is this lease's holder still running". A start token
 *  proves the pid is the SAME process instance, not a recycled number. */
/** Whether the orchestrator holding a lease is still alive. Rule 11: a dead
 *  holder is not a collision, so its lease must never gate a driving verb. */
export function leaseHolderIsAlive(here: Here, directory: OrchDir, holderId: string): boolean {
  return recordedProcessIsLive(here, directory, holderId);
}

export interface DaemonState {
  readonly services: DaemonServices;
  /** The file this orchd runs and its hash, read once at the root. */
  readonly boot: BootRecord;
  /** When this orchd started, read once from the root's clock. */
  readonly startedAt: Date;
  readonly directory: OrchDir;
  readonly workController: AbortController;
  readonly wake: WakeSignal;
  server: RpcServer | undefined;
  workLoop: Promise<void> | undefined;
  workLoopRunning: boolean;
  /** Ends the outbox loop at shutdown. */
  readonly outboxController: AbortController;
  /** Runs a liveness pass now, for a death orchd sees itself; the interval runs the same pass. */
  livenessTick?: { pass(): void; stop(): void };
  /** The SSH links to every host settings names. */
  readonly hosts: HostLinks;
  /** What this orchd answered to requests linked hosts sent to be done once. */
  readonly receipts: Receipts;
  /** The PTY of every agent this orchd runs as an interactive session. */
  readonly held: PtyHolder & HeldPtysByPid & PtyScreens;
  /** Starts the programs orchd runs on pipes: an agent in the `acp` form, and the doctor's probes. */
  readonly pipes: PipesProvider;
  fatalLogged: boolean;
}

/** The fleet as the daemon sees it, in orch's one status-row shape. Serving a reduced
 *  second shape here is what left the method unusable and every client reading files. */
export async function fleetStatus(state: DaemonState, caller: string | null): Promise<FleetStatus> {
  const directory = state.directory;
  const clock = phaseClock();
  const facts = fleetLeaseFacts(state.services.here, directory, agentViewIndex(directory));
  clock.lap("leases");
  const fleet = await buildFleetStatus(state.services.here, globalSettings(state), { directory, leaseFacts: facts, caller, onPhase: (phase) => { clock.lap(phase); } }, state.services.machine.getenv);
  state.services.logger.trace("status.phases", clock.phases());
  return { names: fleet.names, rows: fleet.rows.map((row) => ({ ...row, bridgeAttached: linkAttached(row.key) })) };
}

export async function socketAnswers(directory: OrchDir, getenv: Machine["getenv"]): Promise<boolean> {
  try {
    await rpcCall(directory, "daemon-status", undefined, 200, getenv);
    return true;
  } catch {
    return false;
  }
}
