import type { LifecycleVerb } from "./adapter.ts";
/** Control effect requested for one live agent. */
export type ControlAction =
  | { readonly kind: "run"; readonly text: string; readonly id: string }
  | { readonly kind: "steer"; readonly text: string; readonly id: string }
  | { readonly kind: "answer"; readonly text: string; readonly optionId: string | null; readonly id: string }
  | { readonly kind: "model"; readonly model: string; readonly id: string }
  | { readonly kind: "lifecycle"; readonly verb: LifecycleVerb }
  | { readonly kind: "abort" };

/**
 * Route prompt text into a live agent through the mechanism its adapter declares.
 * New work and a mid-run steer travel the same way — a bridge link carries them
 * when the adapter takes that action. The keystroke path is the sole point where
 * a backend is touched when no bridge takes the action.
 */
/**
 * Whether the caller should wait for the agent to acknowledge this write.
 * `expected` means the text was pushed down the bridge link and the bridge will
 * ack it when it applies it, and an abort link reports the turn it ended; `echo` means the text was typed into the harness's input
 * and the harness's prompt report acks it; `none` means the channel has no reader that will ack.
 * The outbox needs this to tell a handoff apart from a delivery (L7).
 */
export type ControlAck = "expected" | "echo" | "none";

/** What one delivery attempt left for the caller to wait on: a channel's ack, or no channel took it yet. */
export type WriteAck = ControlAck | "queued";

/** What the sender of one write learns. `acknowledged`: the agent's reader confirmed it. `sent`: a
 *  channel took it and has no reader that confirms. `queued`: orchd holds it and delivers it later. */
export const DELIVERY_ACKS = ["acknowledged", "sent", "queued"] as const;
export type DeliveryAck = (typeof DELIVERY_ACKS)[number];

/** What waiting on one write came to: its ack, or `timed-out` when a reader that acks did not within the wait. */
export type DeliveryWait = DeliveryAck | "timed-out";

export type ControlBoundaryOutcome =
  | { readonly outcome: "invoke"; readonly ack: ControlAck }
  | { readonly outcome: "answer"; readonly text: string; readonly reason: "not-placed" | "no-pane" | "no-environment-role" | "not-asking" };
