import { describe, expect, test } from "bun:test";
import { acknowledgeDelivery, confirmDelivery } from "../src/control/ack.ts";
import type { ControlAck } from "../src/types/control.ts";
import { rejection } from "./helpers/rejection.ts";

/** A send that answers immediately, without an `async` body that never awaits. */
function answers(ack: ControlAck): () => Promise<ControlAck> {
  return () => Promise.resolve(ack);
}

describe("control delivery acknowledgements", () => {
  test("waits for the matching reader acknowledgement", async () => {
    let done = false;
    const result = confirmDelivery("steer", 1000, answers("expected")).then((ack) => { done = true; return ack; });
    acknowledgeDelivery("other-request");
    await Promise.resolve();
    expect(done).toBe(false);
    acknowledgeDelivery("steer");
    expect(await result).toBe("acknowledged");
  });

  test("captures an acknowledgement arriving during delivery", async () => {
    expect(await confirmDelivery("fast", 1000, () => {
      acknowledgeDelivery("fast");
      return Promise.resolve<ControlAck>("none");
    })).toBe("acknowledged");
  });

  test("reports sent, never consumed, for a channel with no reader", async () => {
    expect(await confirmDelivery("sent", 1000, answers("none"))).toBe("sent");
  });

  test("reports queued when no channel took the write", async () => {
    expect(await confirmDelivery("queued", 1000, () => Promise.resolve("queued"))).toBe("queued");
  });

  test("reports timed-out, never cancelled, when the reader does not ack in time", async () => {
    expect(await confirmDelivery("silent", 1, answers("expected"))).toBe("timed-out");
    acknowledgeDelivery("silent");
    expect(await confirmDelivery("silent", 1, answers("expected"))).toBe("timed-out");
  });

  test("propagates a failed send and removes its waiter", async () => {
    expect((await rejection(confirmDelivery("failed", 1000, () => Promise.reject(new Error("refused"))))).message)
      .toContain("refused");
    acknowledgeDelivery("failed");
    expect(await confirmDelivery("failed", 1000, answers("none"))).toBe("sent");
  });
});
