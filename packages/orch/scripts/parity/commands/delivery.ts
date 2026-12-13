import { deliveryLine, type Delivery } from "../../../src/commands/delivery.ts";
import { call, printCalls } from "../calls.ts";

const deliveries: Delivery[] = [
  { target: "agent-1", name: "alpha", action: "dispatch", id: "write-1", ack: "sent" },
  { target: "agent-2", name: "beta", action: "message", id: "write-2", ack: "queued" },
];
printCalls(deliveries.map((delivery, index) => call("deliveryLine", deliveryLine, delivery, index === 0 ? "!" : "")));
