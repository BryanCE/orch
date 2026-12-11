import type { OrchDir } from "../types/core.ts";
import type { SessionAgentInput } from "../types/store.ts";
import { placeAgent, hereOrNull } from "../process-place.ts";
import { environmentOf, paneOf } from "./agent-view.ts";
import { setAgentPlexer, setHandle, setSpace } from "./interval-rows.ts";

/** Place the session's environment after its identity transaction commits. */
export function placeSession(orchDir: OrchDir, agentId: string, input: SessionAgentInput): void {
  const here = hereOrNull(placeAgent(orchDir, agentId));
  if (here !== null) {
    const pane = paneOf(orchDir, here);
    if (input.plexerId != null && pane.plexer === null) setAgentPlexer(orchDir, here, input.plexerId);
    if (input.handle != null && pane.handle !== input.handle) setHandle(orchDir, here, input.now, input.handle);
  }
  if (input.space != null && environmentOf(orchDir, agentId).space !== input.space) {
    setSpace(orchDir, agentId, input.now, input.space);
  }
}
