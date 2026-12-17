import { agentProjectSettings, agentSettings } from "../project-settings.ts";
import type { OrchDir, LogContext, Logger } from "../../../types/core.ts";
import { errorMessage } from "../../../util.ts";
import { randomUUID } from "node:crypto";
import { withTransaction } from "../../../store/connection.ts";
import { currentLease } from "../../../store/lease-rows.ts";
import { insertOutboxMessage, outboxMessageState } from "../../../store/outbox-rows.ts";
import { echoAwaited } from "../../../control/echo.ts";
import type { DeliveryAck, WriteAck } from "../../../types/control.ts";
import { operatorControls, passWall } from "../../../policy/space.ts";
import { publishFromOrchd } from "../events.ts";
import { deliverOutboxMessage } from "../outbox.ts";
import { leadOf, messageLanding, peerEdge, type MessageEdge } from "../mail.ts";
import { isWorkerAgent } from "../../../store/worker-rows.ts";
import { isLeadingOrch } from "../peer-orchs.ts";
import { agentById } from "../../../store/agent-rows.ts";
import { normalizeControlTarget } from "../../../control/normalize-target.ts";
import { deliverControl, resolveTargetAdapter, resolveTargetRoute } from "../../../control/dispatch.ts";
import { isAgentGone } from "../../../control/agent-gone.ts";
import { linkAttached } from "../../../control/agent-links.ts";
import { OUTBOX_PAYLOAD, type MessageRow, type OutboxPayload } from "../../../protocol/bridge.ts";
import { agentView } from "../../../store/agent-view.ts";
import { leaseHolderIsAlive } from "../state.ts";
import type { DaemonState } from "../state.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { Governance } from "../../../protocol/shapes/caller.ts";
import type { NotifyEvent, NotifyMail } from "../../../protocol/notify.ts";
import type { OutboxDelivery, OutboxDeps } from "../../../types/daemon.ts";
import { pendingQuestion, questionOptionsOf, settleQuestion } from "../../../store/question-rows.ts";
import { questionWaiters, wakeOutbox } from "../waiters.ts";
import { hereIsLive, hostOfPlace, placeAgentIfAny } from "../../../process-place.ts";
import type { HereAgent } from "../../../types/agent-place.ts";
import { atAgentHost, driveOnHost } from "./host.ts";
import { workerText } from "../worker-header.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

/** Build the event carrying mail for a live session with no bridge route. */
function sessionMessageEvent(here: Here, directory: OrchDir, agent: HereAgent, id: string, mail: SessionMail, now: () => number): NotifyEvent {
  const key = agent.id;
  const view = agentView(directory, key);
  const holder = currentLease(directory, key)?.orchId;
  return {
    type: "message",
    key,
    host: here.host,
    space: view?.environment.space ?? undefined,
    agent: view?.name ?? null,
    name: view?.name ?? null,
    tab: null,
    model: null,
    ...(holder === undefined ? {} : { holder }),
    newState: "message",
    dispatchId: id,
    ts: new Date(now()).toISOString(),
    mail: { id, ...mail },
  };
}

type SessionMail = Omit<NotifyMail, "id">;

/** Publish one write as a `message` event on a live target's stream. The target's input is
 *  never touched; a dead target has no stream, so the write is gone. */
function deliverToSessionStream(state: DaemonState, agent: HereAgent, action: string, id: string, mail: SessionMail, log: Logger): OutboxDelivery {
  const directory = state.directory;
  if (!hereIsLive(state.services.here, directory, agent)) {
    log.warn("dispatch.gone", { target: agent.id, reason: "no delivery route" });
    return "gone";
  }
  const event = sessionMessageEvent(state.services.here, directory, agent, id, mail, state.services.machine.now);
  publishFromOrchd(state, event);
  log.info("dispatch.delivered", { target: agent.id, action, reason: "session-stream" });
  return "acked";
}

/** Deliver one outbox write to the agent it names, where it runs. Only an agent here has a
 *  delivery route on this machine; a write recorded for one on another host is that host's
 *  orchd's to deliver (writes to it go over its link), so it is gone from here. */
async function deliverOutboxWrite(state: DaemonState, target: string, payload: unknown, id: string): Promise<OutboxDelivery> {
  const directory = state.directory;
  const canonicalTarget = normalizeControlTarget(state.services.here, directory, target);
  const log = state.services.logger.forCorrelation(id);
  const place = placeAgentIfAny(state.services.here, directory, canonicalTarget);
  if (place === null) {
    log.warn("dispatch.gone", { target: canonicalTarget, reason: "no agent row" });
    return "gone";
  }
  switch (place.kind) {
    case "here":
      return deliverWrite(state, place.agent, payload, id);
    case "linked":
    case "unreachable":
      log.warn("dispatch.gone", { target: canonicalTarget, reason: `runs on host ${hostOfPlace(place)}, whose orchd delivers its writes` });
      return "gone";
    default: {
      const exhaustive: never = place;
      throw new Error(`unknown agent place ${String(exhaustive)}`);
    }
  }
}

/** An outbox write that carries text: a task or a message. */
type TextPayload = Extract<OutboxPayload, { action: "dispatch" | "message" }>;

/** Send one outbox write into the text channel of an agent this orchd runs. A task and a
 *  message differ only in the action kind; both go through the one control dispatcher. A
 *  message lands as its edge's `mail` setting says: in the prompt, or as a stream event. */
function textWriteOf(payload: unknown): TextPayload | undefined {
  const parsed = OUTBOX_PAYLOAD.safeParse(payload);
  if (!parsed.success || (parsed.data.action !== "dispatch" && parsed.data.action !== "message")) return undefined;
  return parsed.data;
}

export async function deliverWrite(state: DaemonState, agent: HereAgent, payload: unknown, id: string): Promise<OutboxDelivery> {
  const directory = state.directory;
  const canonicalTarget = agent.id;
  const log = state.services.logger.forCorrelation(id);
  const write = textWriteOf(payload);
  if (write === undefined) {
    log.warn("dispatch.malformed", { target: canonicalTarget });
    return "gone";
  }
  const watched = state.server?.watching(canonicalTarget) ?? false;
  const { stream, text } = writeForms(directory, write, canonicalTarget, watched, state.services.settings.effective().fleet.worker_peer_tools);
  if (write.action === "message" && await messageLanding(directory, state.services.settings.current().mail, write.from, agent, watched) === "events") {
    return deliverToSessionStream(state, agent, write.action, id, stream, log);
  }
  const kind = write.action === "dispatch" ? "run" : "message";
  const route = resolveTargetRoute(directory, agent);
  // A raw session registered itself; orch launched none of it, so nothing composes a bridge for
  // it and its event stream is its channel. The row's kind says so, never its spawner: an agent
  // a linked host asked for has no spawner here and is still orch's launch, bridge and all.
  const caller = agentView(directory, canonicalTarget)?.kind;
  if (usesSessionStream(caller, canonicalTarget, route)) {
    return deliverToSessionStream(state, agent, write.action, id, stream, log);
  }
  if (!resolveTargetAdapter(directory, canonicalTarget)) {
    if (!route?.backend.agentInput) {
      log.warn("dispatch.gone", { target: canonicalTarget, reason: "no delivery route" });
      return "gone";
    }
    await route.backend.agentInput.submit(String(route.handle), text);
    return "acked";
  }
  return deliverControlledWrite(state, agent, kind, text, id, log);
}

/** A registered raw session without another input route receives stream mail. */
function usesSessionStream(caller: string | undefined, key: string, route: ReturnType<typeof resolveTargetRoute>): boolean {
  return caller !== undefined && caller !== "agent" && !linkAttached(key) && !route?.backend.agentInput;
}

/** Deliver through the control boundary and translate its outcome for the outbox. */
async function deliverControlledWrite(state: DaemonState, agent: HereAgent, kind: "run" | "message", text: string, id: string, log: Logger): Promise<OutboxDelivery> {
  const directory = state.directory;
  const canonicalTarget = agent.id;
  try {
    const outcome = await deliverControl(state.services.here, directory, state.services.machine.now(), agentSettings(state, agent.id), state.services.models, agent, { kind, text, id }, state.services.machine.getenv);
    if (outcome.outcome === "answer") {
      const agentId = canonicalTarget;
      state.services.logger.forCorrelation(id).forAgent(agentId).debug("boundary.answer", {
        target: canonicalTarget,
        reason: outcome.reason,
      });
      log.warn("dispatch.refused", { target: canonicalTarget, reason: outcome.reason, text: outcome.text });
      return "acked";
    }
    return outcome.ack === "expected" ? "queued" : "acked";
  } catch (error) {
    if (isAgentGone(error)) {
      log.warn("dispatch.gone", { target: canonicalTarget, reason: errorMessage(error) });
      return "gone";
    }
    log.error("dispatch.failed", { target: canonicalTarget, error: errorMessage(error) });
    return "failed";
  }
}

export function outboxDeps(state: DaemonState): OutboxDeps {
  return {
    deliver: (target, payload, id) => deliverOutboxWrite(state, target, payload, id),
    now: () => state.services.machine.now(),
    maxAttempts: state.services.settings.current().daemon.outbox_max_attempts,
    logger: state.services.logger,
  };
}

/** Enforce the space wall, then lease authority, before a write is accepted.
 *
 * A1: ownership IS the lease. There is no second `ownership` id space beside
 * `agent_leases` for this gate to consult, so the whole rule is stated once, on
 * the one lease. An open lease is mutual exclusion for every driving verb, but
 * ONLY while its holder is alive: Rule 11 - a dead holder is not a collision, it
 * is a stale row, and gating on one strands a whole fleet with nothing able to
 * drive it. Exclusion is never authorization: `abort`/`close`/`reap` do not come
 * through here at all.
 *
 * Across hosts the gate runs once, here, on the host the caller typed the verb on; a
 * target on a linked host is then driven by that host's orchd, which takes this ruling
 * and never gates again. Only the HOLDER's liveness is read, never the target's, so a
 * far target whose host is offline cannot make a write refuse here: the link refuses it,
 * by name, after the gate. A holder that itself runs on a linked host reads as alive
 * while its liveness is unknown (unknown is never dead), so a foreign live-or-unknown
 * holder still excludes, exactly as a local live one does. */
export function governWrite(state: DaemonState, target: string, params: Governance, context: LogContext = {}): void {
  const directory = state.directory;
  const actor = params.actor && params.actor.length > 0 ? params.actor : null;
  passWall(state.services.here, directory, actor, target, { crossSpace: crossesSpaces(state, params) });
  const lease = currentLease(directory, target);
  const holderAlive = lease !== null && leaseHolderIsAlive(state.services.here, directory, lease.orchId);
  const log = { ...context, agentId: target };
  if (lease !== null && holderAlive && lease.orchId !== actor) refuseLiveHolder(state, target, params, actor, lease.orchId, log);
  // Every allowed lease is part of the decision trail, not just the interesting ones: a
  // dispatch whose lease step left no record cannot be told apart from one that
  // never reached the lease step at all.
  state.services.logger.debug("lease.allowed", { target, holderId: lease?.orchId ?? null, holderAlive }, log);
}

/** Whether this write may cross a space wall: the caller asked, or the settings say so. */
function crossesSpaces(state: DaemonState, params: Governance): boolean {
  return params.crossSpace === true || state.services.settings.effective().fleet.cross_space;
}

/** Refuse a write to an agent another live orch holds, unless the space's operator makes it. */
function refuseLiveHolder(state: DaemonState, target: string, params: Governance, actor: string | null, holderId: string, log: LogContext): void {
  // The space's human operator keeps control of every fleet keyed into their
  // space, whichever orch holds it; a spawned agent's actor token is its own
  // id, never `operator`, so this lane gives an agent no control.
  if (operatorControls(state.directory, actor, target, params.actorSpace ?? null, params.actorIsOperator === true)) return;
  const steal = params.steal === true;
  state.services.logger.debug("lease.refused", { target, holderId, holderAlive: true, steal }, log);
  // C4: taking an agent from a LIVE orch is deliberate and has its own verb.
  // A driving verb must never transfer a holding as a side effect, so the
  // refusal names the verb that does it instead of doing it here.
  throw new Error(steal
    ? `agent is leased by ${holderId}; take it deliberately with 'orch adopt ${target} --steal', then drive it`
    : `agent is leased by ${holderId}; only its lease holder may drive it`);
}

/** What the caller of one write waits on, read from the row its delivery attempt left. */
function writeAck(state: DaemonState, id: string, target: string, action: string): WriteAck {
  const log = state.services.logger.forCorrelation(id);
  const deliveryState = outboxMessageState(state.directory, id);
  if (deliveryState === "undeliverable") throw new Error(`write ${id}: agent ${target} is gone`);
  if (deliveryState === "pending") {
    log.info("dispatch.queued", { target, action, reason: "bridge-detached" });
    return "queued";
  }
  if (deliveryState === "awaiting") return "expected";
  if (deliveryState === "delivered") log.info("dispatch.delivered", { target, action });
  return echoAwaited(id) ? "echo" : "none";
}

interface Accepted { accepted: true; id: string; ack: DeliveryAck }
type MessageSent = ResultOf<"message">;

/** What the sender learns from one delivery attempt: a channel that will take the prompt later
 *  holds it queued; one that took it already sent it. */
function deliveryAck(ack: WriteAck): DeliveryAck {
  return ack === "queued" || ack === "expected" ? "queued" : "sent";
}

/** Rules on one write inside the transaction that records it, by its correlation id. */
type WriteGate = (correlationId: string) => void;

async function acceptTextWrite(state: DaemonState, target: string, payload: TextPayload, id: string, gate: WriteGate): Promise<WriteAck> {
  const directory = state.directory;
  withTransaction(directory, () => {
    gate(id);
    insertOutboxMessage(directory, { id, target, payload, createdAt: state.services.machine.now() });
  });
  wakeOutbox();
  state.services.logger.forCorrelation(id).info("dispatch.accepted", { target, action: payload.action });
  await deliverOutboxMessage(directory, id, outboxDeps(state));
  return writeAck(state, id, target, payload.action);
}

/** Record a queued task's prompt as a dispatch in its agent's outbox, under the dispatch id its
 *  attempt holds, and deliver it as any dispatch goes: the agent's bridge acks the row, and the
 *  prompt it reports binds the run to that id. The task was ruled on when it was queued, so its
 *  gate rules on nothing here. */
export async function deliverTaskPrompt(state: DaemonState, key: string, text: string, id: string): Promise<DeliveryAck> {
  return deliveryAck(await acceptTextWrite(state, key, { action: "dispatch", text }, id, () => undefined));
}

/** Record one text write to an agent this orchd runs and deliver it. A write a linked host asked
 *  for was ruled on there, so its gate rules on nothing here. */
export async function confirmTextWrite(state: DaemonState, agent: HereAgent, payload: TextPayload, gate: WriteGate): Promise<Accepted> {
  const id = randomUUID();
  return confirmWrite(id, () => acceptTextWrite(state, agent.id, payload, id, gate));
}

/** Deliver one outbox write and answer at once with where it sits. */
async function confirmWrite(id: string, send: () => Promise<WriteAck>): Promise<Accepted> {
  return { accepted: true, id, ack: deliveryAck(await send()) };
}

/** The agent a write names, for placing it. A target that names no agent stays as written,
 *  and this host's delivery answers for it as it always has. */
function placedKey(here: Here, directory: OrchDir, target: string): string {
  try {
    return normalizeControlTarget(here, directory, target);
  } catch {
    return target;
  }
}

/** Work for an agent, ruled on here and delivered where the agent runs: by this orchd, or by
 *  its host's orchd over the link, which delivers it with its own code and answers for the ack.
 *  A worker header uses its project's rules on the host where it runs. */
export async function dispatch(state: DaemonState, params: ParamsOf<"dispatch">): Promise<Accepted> {
  const { target, text, worker } = params;
  const key = placedKey(state.services.here, state.directory, target);
  const here = (agent: HereAgent): Promise<Accepted> => confirmTextWrite(state, agent, { action: "dispatch", text: worker === undefined ? text : workerText(state, agent.id, agentProjectSettings(state, agent.id), text, worker) }, (id) => { governWrite(state, target, params, { correlationId: id }); });
  return atAgentHost(state, key, {
    here,
    there: async (link) => {
      governWrite(state, target, params);
      const { accepted, id, ack } = await driveOnHost(state, link, worker === undefined ? { action: "dispatch", key, text, actor: params.actor ?? null } : { action: "dispatch", key, text, actor: params.actor ?? null, worker });
      return { accepted, id, ack };
    },
  });
}

function senderName(directory: OrchDir, from: string): string {
  return agentView(directory, from)?.name ?? from;
}

/** A write as a stream shows it, sender apart, and as a prompt types it, sender in front. */
function writeForms(directory: OrchDir, payload: TextPayload, target: string, watched: boolean, peerTools: boolean): { stream: SessionMail; text: string } {
  if (payload.action !== "message") return { stream: { from: null, text: payload.text }, text: payload.text };
  return {
    stream: { from: payload.sender, text: payload.text },
    text: messageHeader(directory, payload, target, watched, peerTools) + payload.text,
  };
}

/** The header a message opens with: who sent it and how this recipient answers. A worker runs
 *  no orch verb, so it is told the way it has: `orch_send` when `fleet.worker_peer_tools` gives it
 *  the peer tools, else its final reply when the sender is its lead, else nothing. */
function messageHeader(directory: OrchDir, row: MessageRow, target: string, watched: boolean, peerTools: boolean): string {
  return `[from ${row.sender}${replyHint(directory, row, target, watched, peerTools)}] `;
}

function replyHint(directory: OrchDir, row: MessageRow, target: string, watched: boolean, peerTools: boolean): string {
  if (isWorkerAgent(directory, target)) {
    if (peerTools) return `; reply: orch_send to ${row.sender}`;
    return leadOf(directory, target) === row.from ? "; your final reply reaches it" : "";
  }
  const recipient = agentById(directory, target);
  const keepTalking = !watched && recipient !== null && isLeadingOrch(directory, recipient) ? "; to keep talking, arm orch monitor" : "";
  return `; reply: orch message ${row.sender} "<text>"${keepTalking}`;
}

/** The edge a message takes from its sender to its target, ruled on: across two paired leading
 *  orchs, up to the sender's lead, or down, where the drive gate rules as it does on dispatch. */
function messageEdge(state: DaemonState, from: string, target: string, params: Governance): MessageEdge {
  const edge = peerEdge(state.services.here, state.directory, state.services.settings.effective().fleet, from, target);
  if (edge !== null) return edge;
  governWrite(state, target, params);
  return "down";
}

/** `message`: text in front of an agent, from the caller, along an edge orchd rules on, and
 *  delivered where the agent runs. */
export async function message(state: DaemonState, params: ParamsOf<"message">): Promise<MessageSent> {
  const from = params.actor;
  if (from === undefined || from.length === 0) throw new Error("a message goes out as its caller, and orchd knows no caller for this one: register first");
  const key = placedKey(state.services.here, state.directory, params.target);
  const down = messageEdge(state, from, key, params) === "down";
  const sender = senderName(state.directory, from);
  const { text } = params;
  const questionId = params.questionId ?? null;
  return atAgentHost(state, key, {
    here: (agent) => messageHere(state, agent, { from, sender, text }, down, questionId),
    there: async (link) => {
      const { accepted, id, ack, answered } = await driveOnHost(state, link, { action: "message", key, text, from, sender, down, questionId, actor: from });
      return { accepted, id, ack, answered };
    },
  });
}

/** One message to an agent this orchd runs, its edge ruled on already. Down the tree to an agent
 *  that is asking, it is the answer. Anything else goes to the agent's outbox and lands as its
 *  route says. `questionId`, when given, must name the question pending. */
export async function messageHere(state: DaemonState, agent: HereAgent, row: Omit<MessageRow, "action">, down: boolean, questionId: string | null): Promise<MessageSent> {
  if (down && pendingQuestion(state.directory, agent.id) !== undefined) return { ...await answerHere(state, agent, row.text, questionId), answered: true };
  if (questionId !== null) throw new Error(`${agent.id} is not asking question ${questionId}`);
  return { ...await confirmTextWrite(state, agent, { action: "message", ...row }, () => undefined), answered: false };
}

/** Answer the question an agent this orchd runs is asking: deliver the answer, then settle
 *  the question. `questionId`, when given, must name the pending one. */
async function answerHere(state: DaemonState, agent: HereAgent, text: string, questionId: string | null): Promise<Accepted> {
  const directory = state.directory;
  const current = pendingQuestion(directory, agent.id);
  if (current === undefined || (questionId !== null && current.id !== questionId)) {
    throw new Error(questionId === null
      ? `${agent.id} is not asking a question`
      : `question ${questionId} is not pending for ${agent.id}`);
  }
  const options = questionOptionsOf(directory, current.id);
  let optionId: string | null = null;
  if (options.length > 0) {
    const position = /^\d+$/.test(text) ? Number(text) : NaN;
    const option = Number.isSafeInteger(position) ? options[position - 1] : undefined;
    if (option === undefined) throw new Error(`answer with a number from 1 to ${options.length}`);
    optionId = option.id;
    text = option.label;
  }
  const id = randomUUID();
  const outcome = await deliverControl(state.services.here, directory, state.services.machine.now(), agentSettings(state, agent.id), state.services.models, agent, { kind: "answer", text, optionId, id }, state.services.machine.getenv);
  if (outcome.outcome === "answer") throw new Error(outcome.text);
  if (!settleQuestion(directory, { id: current.id, answer: text, answeredAt: state.services.machine.now() })) {
    throw new Error(`question ${current.id} is no longer pending`);
  }
  questionWaiters.changed(agent.id);
  return { accepted: true, id, ack: deliveryAck(outcome.ack) };
}
