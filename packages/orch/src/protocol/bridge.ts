import { z } from "zod";
import { QUESTION_OPTION_KIND } from "./enums.ts";

/** One choice an agent offered with a question. */
export const QUESTION_OPTION = z.object({
  id: z.string(),
  label: z.string(),
  kind: QUESTION_OPTION_KIND,
}).readonly().meta({ id: "QuestionOption" });
export type QuestionOption = z.infer<typeof QUESTION_OPTION>;

/**
 * The one shape every orch → agent message has on the wire and in the outbox row.
 *
 * A leaf module: the daemon pushes it down a bridge link and the bridge applies it,
 * so both sides import this and neither knows the other's wire format.
 */
export const BRIDGE_MESSAGE = z.discriminatedUnion("action", [
  z.object({ action: z.literal("dispatch"), text: z.string() }).strict().readonly(),
  z.object({ action: z.literal("steer"), text: z.string() }).strict().readonly(),
  z.object({ action: z.literal("answer"), text: z.string(), questionId: z.string(), optionId: z.string().nullable() }).strict().readonly(),
  z.object({ action: z.literal("model"), model: z.string() }).strict().readonly(),
  z.object({ action: z.literal("abort") }).strict().readonly(),
]);
export type BridgeMessage = z.infer<typeof BRIDGE_MESSAGE>;
export type BridgeAction = BridgeMessage["action"];

/** Mail from one agent to another, queued as an outbox row. It never reaches a bridge as
 * itself: at delivery the daemon reads the `mail` setting for its direction (`from` against
 * the recipient) and either steers the recipient's prompt with the text or publishes it as
 * a `message` event on the recipient's stream. */
export const MAIL_MESSAGE = z.object({
  action: z.literal("mail"),
  from: z.string(),
  text: z.string(),
}).strict().readonly();
export type MailMessage = z.infer<typeof MAIL_MESSAGE>;

/** Everything an outbox row may carry: a bridge message, or mail awaiting its route. */
export const OUTBOX_PAYLOAD = z.union([BRIDGE_MESSAGE, MAIL_MESSAGE]);
export type OutboxPayload = z.infer<typeof OUTBOX_PAYLOAD>;

/** The one shape for an agent → daemon notice. The reverse of BridgeMessage: the agent
 * publishes over its live link instead of writing a file the daemon has to watch. */
export const AGENT_NOTICE = z.object({
  notice: z.literal("question"),
  agentId: z.string(),
  questionId: z.string(),
  question: z.string(),
  askedAt: z.number(),
  options: z.array(QUESTION_OPTION).readonly(),
}).readonly().meta({ id: "AgentNotice" });
export type AgentNotice = z.infer<typeof AGENT_NOTICE>;

/** One outbox row on its way down a link: the row id is what the bridge acks. */
export const BRIDGE_DELIVERY = z.object({
  id: z.string(),
  message: BRIDGE_MESSAGE,
}).strict().readonly().meta({ id: "BridgeDelivery" });
export type BridgeDelivery = z.infer<typeof BRIDGE_DELIVERY>;
