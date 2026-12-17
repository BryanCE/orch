import { writeFileSync } from "node:fs";
import { isAgentState, type AgentState } from "../../agent-state.ts";
import { linuxTtyOf } from "../../process-identity.ts";
import type { OrchDir } from "../../types/core.ts";
import type { BridgeNotifyEvent, PaneStatusSnapshot } from "../../types/plexer.ts";
import type { PaneLabels } from "../../protocol/shapes/fleet.ts";
import { hudPaneRoles, resolveHudPane, type PaneHudProvider } from "../shared-hud.ts";
import { orcaBackend } from "./index.ts";
import type { Here } from "../../protocol/shapes/host.ts";

const OSC_AGENT_STATUS_PREFIX = "\x1b]9999;";
const OSC_TERMINATOR = "\x07";
/** orch's states as Orca's four. Absent means Orca hears nothing. */
const ORCA_STATE: Readonly<Partial<Record<AgentState, "working" | "blocked" | "waiting" | "done">>> = {
  working: "working",
  waiting: "waiting",
  blocked: "blocked",
  asking: "waiting",
  idle: "done",
  done: "done",
  error: "done",
  aborted: "done",
  exited: "done",
};

function frameFor(snapshot: PaneStatusSnapshot): string | null {
  if (!isAgentState(snapshot.state)) return null;
  const state = ORCA_STATE[snapshot.state];
  if (state === undefined) return null;
  return `${OSC_AGENT_STATUS_PREFIX}${JSON.stringify({ state, prompt: snapshot.task ?? "" })}${OSC_TERMINATOR}`;
}

function createPaneStatusReporterInternal(here: Here, 
  deps: OrcaHudDeps,
  id: string | null,
  paneId: string | null,
  orchDir: OrchDir,
): (snapshot: PaneStatusSnapshot) => void {
  let lastFrame: string | undefined;
  let tty: string | undefined;
  let written: Promise<void> = Promise.resolve();

  function reportablePane(): string | null {
    return paneId !== null && paneId === resolveHudPane(here, id, orchDir, "orca") ? paneId : null;
  }

  async function resolveTty(pane: string): Promise<string | null> {
    if (tty !== undefined) return tty;
    try {
      const shellPid = await deps.shellPidOf(pane);
      const found = shellPid === null ? null : deps.ttyOf(shellPid);
      if (found !== null) tty = found;
      return found;
    } catch {
      return null;
    }
  }

  async function writeFrame(pane: string, frame: string): Promise<void> {
    if (frame === lastFrame) return;
    const target = await resolveTty(pane);
    if (target === null) return;
    try {
      deps.writeTty(target, frame);
      lastFrame = frame;
    } catch {
      tty = undefined;
    }
  }

  return (snapshot: PaneStatusSnapshot): void => {
    const pane = reportablePane();
    if (pane === null) return;
    const frame = frameFor(snapshot);
    if (frame === null) return;
    // One frame at a time, in the order the states came.
    written = written.then(() => writeFrame(pane, frame));
  };
}

export interface OrcaHud extends PaneHudProvider {
  notify: (event: BridgeNotifyEvent) => void;
  readLabels: (apply: (labels: PaneLabels) => void) => Promise<boolean>;
}

export interface OrcaHudDeps {
  readonly shellPidOf: (paneId: string) => Promise<number | null>;
  readonly ttyOf: (pid: number) => string | null;
  readonly writeTty: (tty: string, frame: string) => void;
}

export function createOrcaHud(deps: OrcaHudDeps): OrcaHud {
  return {
    ...hudPaneRoles("orca"),
    createPaneStatusReporter: (here, id, paneId, orchDir) => createPaneStatusReporterInternal(here, deps, id, paneId, orchDir),
    notify: () => { /* Orca has no notification verb. */ },
    readLabels: () => Promise.resolve(false),
  };
}

export const orcaHud = createOrcaHud({
  shellPidOf: async (paneId) => (await orcaBackend.foreground.read(paneId)).shellPid,
  ttyOf: linuxTtyOf,
  writeTty: (tty, frame) => writeFileSync(tty, frame),
});
