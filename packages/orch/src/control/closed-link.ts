import { closedLinkError } from "./agent-links.ts";
import type { BridgeDelivery } from "../protocol/bridge.ts";

type BridgeMessage = BridgeDelivery["message"];

/** A link's push: refuses on a closed link, ignores an abort, and hands every other delivery to its action's handler. */
export function pushByAction(
  closed: () => boolean,
  protocol: string,
  reportError: (error: unknown) => void,
  on: { readonly [A in Exclude<BridgeMessage["action"], "abort">]: (delivery: BridgeDelivery, message: Extract<BridgeMessage, { action: A }>) => void },
): (delivery: BridgeDelivery) => void {
  return (delivery) => {
    if (closed()) {
      reportError(closedLinkError(protocol, delivery));
      return;
    }
    const { message } = delivery;
    switch (message.action) {
      case "abort": return;
      case "dispatch": return on.dispatch(delivery, message);
      case "message": return on.message(delivery, message);
      case "answer": return on.answer(delivery, message);
      case "model": return on.model(delivery, message);
      default: {
        const exhaustive: never = message;
        return exhaustive;
      }
    }
  };
}
