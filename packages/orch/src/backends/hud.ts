import type { PaneHud } from "../types/plexer.ts";
import type { OrchDir } from "../types/core.ts";
import type { Here } from "../protocol/shapes/host.ts";
/**
 * The plexer-neutral pane-HUD port.
 *
 * orchd surfaces an agent's state in whatever pane that agent occupies, and must
 * not know WHICH plexer that is: naming `backends/herdr/` from the daemon is the
 * pair code CLAUDE.md Rule 9 forbids, and Rule 10 keeps plexer-gated behaviour
 * under `src/backends/<plexer>/`.
 *
 * So the daemon depends on this port, and providers register themselves below.
 * The active provider is chosen by capability probe — "is this agent in a pane of
 * mine?" — never by comparing a backend id. When no provider claims the agent
 * (plain terminal, CI, or tmux), the no-op HUD is returned and every call is
 * inert.
 *
 * Adding a HUD for another plexer means appending a provider here.
 */
import { herdrHud } from "./herdr/hud.ts";
import { orcaHud } from "./orca/hud.ts";

const NO_HUD: PaneHud = {
  statusReporter: () => () => { /* no pane status line */ },
  notify: () => { /* no plexer notifier */ },
  readLabels: () => Promise.resolve(false),
};

interface PaneHudProvider {
  /** True when this process is inside a live session of this provider's plexer. */
  isActive: (here: Here, id: string | null, orchDir: OrchDir) => boolean;
  hud: (here: Here, id: string | null, orchDir: OrchDir) => PaneHud;
}

const PROVIDERS: readonly PaneHudProvider[] = [
  {
    isActive: herdrHud.hudActive,
    hud: (here, id, orchDir) => ({
      statusReporter: (paneId) => herdrHud.createPaneStatusReporter(here, id, paneId, orchDir),
      notify: herdrHud.notify,
      readLabels: (apply) => herdrHud.readPaneLabels(here, id, apply, orchDir),
    }),
  },
  {
    isActive: orcaHud.hudActive,
    hud: (here, id, orchDir) => ({
      statusReporter: (paneId) => orcaHud.createPaneStatusReporter(here, id, paneId, orchDir),
      notify: orcaHud.notify,
      readLabels: orcaHud.readLabels,
    }),
  },
];

/** The HUD for the plexer this process is running under, or an inert one. */
export function activePaneHud(here: Here, id: string | null, orchDir: OrchDir): PaneHud {
  return PROVIDERS.find((provider) => provider.isActive(here, id, orchDir))?.hud(here, id, orchDir) ?? NO_HUD;
}
