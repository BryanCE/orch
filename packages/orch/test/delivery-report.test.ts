import { describe, expect, test } from "bun:test";
import { deliveryLine, writeDelivery, type Delivery } from "../src/commands/delivery.ts";
import { captureCommand } from "./helpers/stdout.ts";

const sent: Delivery = {
  target: "agent-key",
  name: "api-types",
  action: "dispatch",
  id: "dispatch-id",
  ack: "sent",
};

const queued: Delivery = { ...sent, ack: "queued" };
describe("delivery report", () => {
  test("formats queued delivery", () => {
    expect(deliveryLine(queued)).toBe("Queued for api-types (dispatch dispatch-id): api-types takes it from its outbox; orch monitor shows it start");
  });

  test("formats a write no reader confirms", () => {
    expect(deliveryLine(sent)).toBe("Sent to api-types (dispatch dispatch-id): api-types sends no receipt, so orch cannot confirm it read it");
  });

  test("appends a suffix", () => {
    expect(deliveryLine(sent, " from source")).toBe("Sent to api-types (dispatch dispatch-id): api-types sends no receipt, so orch cannot confirm it read it from source");
  });

  test("writes a message delivery record", async () => {
    const { text } = await captureCommand(() => Promise.resolve().then(() => {
      writeDelivery({ ...sent, action: "message" }, { json: false });
    }));
    expect(text).toBe("Sent to api-types (message dispatch-id): api-types sends no receipt, so orch cannot confirm it read it\n");
  });

  test("writes one json line", async () => {
    const { text } = await captureCommand(() => Promise.resolve().then(() => {
      writeDelivery(sent, { json: true });
    }));
    expect(text).toBe('{"target":"agent-key","name":"api-types","action":"dispatch","id":"dispatch-id","ack":"sent"}\n');
  });
});
