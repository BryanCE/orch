// Messages: the edges a message may travel, how one lands, and its outbox row.
import type { Logger, OrchDir } from "../../types/core.ts";
import type { CallerCredential } from "../../protocol/shapes/caller.ts";
import { randomUUID } from "node:crypto";
import { checkWall } from "../../policy/space.ts";
import { insertOutboxMessage, selectOutboxByIdPrefix } from "../../store/outbox-rows.ts";
import { currentLease } from "../../store/lease-rows.ts";
import { selfIdentityOf } from "../../identity/self.ts";
import { agentView } from "../../store/agent-view.ts";
import { resolveTargetRoute } from "../../control/dispatch.ts";
import { joinsLeadingOrchs, requirePaired } from "./peer-orchs.ts";
import { wakeOutbox } from "./waiters.ts";
import type { MailDelivery, OrchSettings } from "../../types/settings.ts";
import type { HereAgent } from "../../types/agent-place.ts";
import type { MessageRow } from "../../protocol/bridge.ts";

/** An agent's lead: the holder of its lease, else the agent that spawned it. */
export function leadOf(directory: OrchDir, id: string): string | null {
  return currentLease(directory, id)?.orchId ?? agentView(directory, id)?.spawnedBy ?? null;
}

/** The edge a message travels. `across` joins two leading orchs, `up` goes to the sender's
 *  lead, `down` is every other message, ruled by the drive gate as dispatch is. */
export type MessageEdge = "across" | "up" | "down";

/** The edge a message travels when it is `across` or `up`, ruled on here: two leading orchs
 *  pass only when the human paired them, and a message up passes the space wall. Null for a
 *  message down, which the drive gate rules on. */
export function peerEdge(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, from: string, target: string): Exclude<MessageEdge, "down"> | null {
  if (joinsLeadingOrchs(directory, from, target)) {
    requirePaired(directory, from, target);
    return "across";
  }
  if (leadOf(directory, from) !== target) return null;
  const wall = checkWall(directory, from, target, { crossSpace: fleet.cross_space });
  if (!wall.allowed) throw new Error(wall.reason ?? "space wall denied the message");
  return "up";
}

/** The landing setting one message follows: `to_orch` across, `to_spawner` up, `to_worker` down. */
function landingSetting(directory: OrchDir, mail: OrchSettings["mail"], from: string, target: HereAgent): MailDelivery {
  if (joinsLeadingOrchs(directory, from, target.id)) return mail.to_orch;
  return leadOf(directory, from) === target.id ? mail.to_spawner : mail.to_worker;
}

/** The landing one message gets. `prompt-unless-focused` resolves here: the stream while the
 *  human is in the recipient's pane and the recipient watches it, because keys typed there go
 *  out with whatever the human types. With no watch open, the stream reaches no one, so the
 *  input does. */
export function messageLanding(directory: OrchDir, mail: OrchSettings["mail"], from: string, target: HereAgent, watched: boolean): Exclude<MailDelivery, "prompt-unless-focused"> {
  const setting = landingSetting(directory, mail, from, target);
  if (setting !== "prompt-unless-focused") return setting;
  return watched && targetPaneFocused(directory, target) ? "events" : "prompt";
}

/** Whether the human is in the target's pane now, as the plexer reports it. */
function targetPaneFocused(directory: OrchDir, target: HereAgent): boolean {
  const route = resolveTargetRoute(directory, target);
  const inventory = route?.backend.placementInventory;
  if (route === undefined || !inventory) return false;
  const handle = String(route.handle);
  return inventory.list().some((pane) => String(pane.handle) === handle && pane.focused);
}

/** The full text of one message the caller sent or received, named by its id or the start of it. */
export function readMail(directory: OrchDir, credential: CallerCredential, code: string): { id: string; text: string } {
  const caller = selfIdentityOf(directory, credential)?.id;
  if (caller === undefined) throw new Error("only a registered caller has messages");
  const mine = selectOutboxByIdPrefix(directory, code).flatMap((row) =>
    row.payload.action === "message" && (row.target === caller || row.payload.from === caller) ? [{ id: row.id, text: row.payload.text }] : []);
  const [mail] = mine;
  if (mine.length > 1) throw new Error(`${code} names several messages; give more of the id: ${mine.map((each) => each.id).join(", ")}`);
  if (mail === undefined) throw new Error(`no message ${code} to or from you; messages are kept for retention.outbox_days`);
  return mail;
}

/** Queue a message orchd sends on an agent's behalf: a settled task's result to its enqueuer.
 *  The task was ruled on when it was queued, so only the space wall rules here. The outbox drain
 *  delivers the row, and `messageLanding` picks its route then. */
export function queueMessage(directory: OrchDir, fleet: Pick<OrchSettings["fleet"], "cross_space">, target: string, row: Omit<MessageRow, "action">, logger?: Logger): { id: string } {
  const wall = checkWall(directory, row.from, target, { crossSpace: fleet.cross_space });
  if (!wall.allowed) throw new Error(wall.reason ?? "space wall denied the message");
  const id = randomUUID();
  insertOutboxMessage(directory, { id, target, payload: { action: "message", ...row } });
  wakeOutbox();
  logger?.forCorrelation(id).info("message.accepted", { from: row.from, target });
  return { id };
}
