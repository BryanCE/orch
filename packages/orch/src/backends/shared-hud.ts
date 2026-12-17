import { hasPaneHandle, resolvePaneHandle } from "./pane-environment.ts";
import type { OrchDir } from "../types/core.ts";
import type { PaneStatusSnapshot } from "../types/plexer.ts";
import type { BackendId } from "../types/backend.ts";
import type { Here } from "../protocol/shapes/host.ts";

export interface PaneHudProvider {
  paneHandle: (here: Here, id: string | null, orchDir: OrchDir) => string | null;
  hudActive: (here: Here, id: string | null, orchDir: OrchDir) => boolean;
  createPaneStatusReporter: (here: Here, id: string | null, paneId: string | null, orchDir: OrchDir) => (snapshot: PaneStatusSnapshot) => void;
}

export function resolveHudPane(here: Here, id: string | null, orchDir: OrchDir, plexer: BackendId): string | null {
  return resolvePaneHandle(here, id, orchDir, plexer);
}

export function isHudPaneActive(here: Here, id: string | null, orchDir: OrchDir, plexer: BackendId): boolean {
  return hasPaneHandle(here, id, orchDir, plexer);
}

export function hudPaneRoles(plexer: BackendId): Pick<PaneHudProvider, "paneHandle" | "hudActive"> {
  return {
    paneHandle: (here, id, orchDir) => resolveHudPane(here, id, orchDir, plexer),
    hudActive: (here, id, orchDir) => isHudPaneActive(here, id, orchDir, plexer),
  };
}
