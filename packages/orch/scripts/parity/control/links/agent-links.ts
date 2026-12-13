import { call, printCalls } from "../../calls.ts";
import { closedLinkError, isLinkDetached, LinkDetachedError } from "../../../../src/control/agent-links.ts";
import type { BridgeDelivery } from "../../../../src/protocol/bridge.ts";

const delivery: BridgeDelivery = { id: "delivery", message: { action: "abort" } };
const detached = new LinkDetachedError("agent");
printCalls([
  call("closedLinkError", (link: string, item: BridgeDelivery) => {
    const error = closedLinkError(link, item);
    return { message: error.message, name: error.name };
  }, "bridge", delivery),
  call("isLinkDetached", isLinkDetached, detached),
  call("isLinkDetached", isLinkDetached, new Error("other")),
  call("isLinkDetached", isLinkDetached, null),
  call("detachedMessage", (error: LinkDetachedError) => error.message, detached),
]);
