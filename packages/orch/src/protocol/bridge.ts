import { z } from "zod";
import { QUESTION_OPTION_KIND } from "./enums.ts";

export const QUESTION_OPTION = z.object({
  id: z.string().describe("The id that names this option in an answer."),
  label: z.string().describe("The text shown for the option."),
  kind: QUESTION_OPTION_KIND,
}).readonly().meta({ id: "QuestionOption", description: "One choice an agent offered with a question." });
export type QuestionOption = z.infer<typeof QUESTION_OPTION>;

/**
 * The one shape every orch → agent message has on the wire and in the outbox row.
 *
 * A leaf module: the daemon pushes it down a bridge link and the bridge applies it,
 * so both sides import this and neither knows the other's wire format.
 */
export const BRIDGE_MESSAGE = z.discriminatedUnion("action", [
  z.object({ action: z.literal("dispatch").describe("Dispatches a new task to the agent."), text: z.string().describe("The task text the agent receives.") }).strict().readonly(),
  z.object({ action: z.literal("steer").describe("Steers the agent's current run with new text."), text: z.string().describe("The text that steers the agent.") }).strict().readonly(),
  z.object({ action: z.literal("answer").describe("Answers a question the agent asked."), text: z.string().describe("The answer text."), questionId: z.string().describe("The id of the question being answered."), optionId: z.string().nullable().describe("The id of the chosen option, or null when none was chosen.") }).strict().readonly(),
  z.object({ action: z.literal("model").describe("Switches the agent to another model."), model: z.string().describe("The id of the model the agent switches to.") }).strict().readonly(),
  z.object({ action: z.literal("abort").describe("Aborts the agent's current run.") }).strict().readonly(),
]);
export type BridgeMessage = z.infer<typeof BRIDGE_MESSAGE>;
export type BridgeAction = BridgeMessage["action"];

/** Mail from one agent to another, queued as an outbox row. It never reaches a bridge as
 * itself: at delivery the daemon reads the `mail` setting for its direction (`from` against
 * the recipient) and either steers the recipient's prompt with the text or publishes it as
 * a `message` event on the recipient's stream. */
export const MAIL_MESSAGE = z.object({
  action: z.literal("mail").describe("Delivers mail from another agent."),
  from: z.string().describe("The name of the agent that sent the mail."),
  text: z.string().describe("The mail text."),
}).strict().readonly();
export type MailMessage = z.infer<typeof MAIL_MESSAGE>;

/** Everything an outbox row may carry: a bridge message, or mail awaiting its route. */
export const OUTBOX_PAYLOAD = z.union([BRIDGE_MESSAGE, MAIL_MESSAGE]);
export type OutboxPayload = z.infer<typeof OUTBOX_PAYLOAD>;

/** The reverse of BridgeMessage: the agent publishes over its live link instead of writing a file the daemon has to watch. */
export const AGENT_NOTICE = z.object({
  notice: z.literal("question").describe("The notice kind: a question the agent asks."),
  agentId: z.string().describe("The id of the agent asking."),
  questionId: z.string().describe("The id of the question, which an answer names."),
  question: z.string().describe("The question text."),
  askedAt: z.number().describe("When the question was asked, in epoch milliseconds."),
  options: z.array(QUESTION_OPTION).readonly().describe("The choices the agent offered with the question."),
}).readonly().meta({ id: "AgentNotice", description: "A notice an agent sends the daemon, currently only a question it asks." });
export type AgentNotice = z.infer<typeof AGENT_NOTICE>;

export const BRIDGE_DELIVERY = z.object({
  id: z.string().describe("The outbox row id, which the bridge acknowledges."),
  message: BRIDGE_MESSAGE.describe("The bridge message the row carries."),
}).strict().readonly().meta({ id: "BridgeDelivery", description: "One outbox row on its way down a link; the bridge acknowledges it by its row id." });
export type BridgeDelivery = z.infer<typeof BRIDGE_DELIVERY>;
