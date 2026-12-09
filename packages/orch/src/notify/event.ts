import { type AgentState } from "../agent-state.ts";
import type { NotifyEvent } from "../protocol/notify.ts";

export function eventState(event: NotifyEvent): AgentState | undefined {
  switch (event.type) {
    case "transition":
    case "asking":
      return event.newState;
    case "message":
    case "closed":
    case "harness":
    case "task":
      return undefined;
    default: {
      const exhaustive: never = event;
      return exhaustive;
    }
  }
}
