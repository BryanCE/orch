import type { OrchDir } from "../types/core.ts";
import type { SessionAgentInput } from "../types/store.ts";
import { placeAgent, hereOrNull } from "../process-place.ts";
import { environmentOf, paneOf } from "./agent-view.ts";
import { setAgentPlexer, setHandle, setSpace } from "./interval-rows.ts";
import type { Here } from "../protocol/shapes/host.ts";

/** Place the session's environment after its identity transaction commits. */
export function placeSession(here: Here, orchDir: OrchDir, agentId: string, input: SessionAgentInput): void {
  const agent = hereOrNull(placeAgent(here, orchDir, agentId));
  if (agent !== null) {
    const pane = paneOf(orchDir, agent);
    if (input.plexerId != null && pane.plexer === null) setAgentPlexer(orchDir, agent, input.plexerId);
    if (input.handle != null && pane.handle !== input.handle) setHandle(orchDir, agent, input.now, input.handle);
  }
  if (input.space != null && environmentOf(orchDir, agentId).space !== input.space) {
    setSpace(orchDir, agentId, input.now, input.space);
  }
}
