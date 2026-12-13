import { call, printCalls, type ParityCall } from "../calls.ts";
import { applyLinkModel, type AppliedModel } from "../../../src/control/link-model.ts";
import type { BridgeDelivery } from "../../../src/protocol/bridge.ts";
import type { SessionLinkEvents } from "../../../src/types/held-session.ts";
import type { ThinkingLevel } from "../../../src/types/policy.ts";

async function record(model: string, reject: boolean): Promise<ParityCall> {
  const done = new Promise<void>((resolve) => {
    const events: Pick<SessionLinkEvents, "onApplied" | "onOutcome" | "onError"> = {
      onApplied: () => undefined,
      onError: () => undefined,
      onOutcome: () => resolve(),
    };
    const delivery: BridgeDelivery = { id: "delivery", message: { action: "model", model } };
    const apply = (bare: string, thinking: ThinkingLevel | undefined): Promise<AppliedModel> => {
      if (reject) return Promise.reject(new Error("model rejected"));
      return Promise.resolve(thinking === undefined ? { model: bare } : { model: bare, thinking });
    };
    calls.push(call("applyLinkModel", applyLinkModel, delivery, model, apply, events));
  });
  await done;
  const recorded = calls[calls.length - 1];
  if (recorded === undefined) throw new Error("model call was not recorded");
  return recorded;
}

const calls: ParityCall[] = [];
await record("provider/model:high", false);
await record("provider/model:bogus", true);
printCalls(calls);
