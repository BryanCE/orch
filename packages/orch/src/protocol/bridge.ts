import { z } from "zod";
import { union } from "./shapes/text.ts";
import { QUESTION_OPTION_KIND } from "./enums.ts";

export const QUESTION_OPTION = z.strictObject({
  id: z.string().describe("The id that names this option in an answer."),
  label: z.string().describe("The text shown for the option."),
  kind: QUESTION_OPTION_KIND,
}).readonly().meta({ id: "QuestionOption", description: "One choice an agent offered with a question." });
export type QuestionOption = z.infer<typeof QUESTION_OPTION>;

const DISPATCH = z.strictObject({ action: z.literal("dispatch").describe("Discriminator: dispatches a new task to the agent."), text: z.string().describe("The task text the agent receives.") }).strict().readonly().meta({ id: "BridgeMessageDispatch", description: "A bridge message that dispatches a new task." });
const MESSAGE = z.strictObject({ action: z.literal("message").describe("Discriminator: puts text in front of the agent: its next prompt when idle, its next tool-call boundary mid-turn."), text: z.string().describe("The text, its sender header in front.") }).strict().readonly().meta({ id: "BridgeMessageMessage", description: "A bridge message that puts text in front of the agent." });
const ANSWER = z.strictObject({ action: z.literal("answer").describe("Discriminator: answers a question the agent asked."), text: z.string().describe("The answer text."), questionId: z.string().describe("The id of the question being answered."), optionId: z.string().nullable().describe("The id of the chosen option, or null when none was chosen.") }).strict().readonly().meta({ id: "BridgeMessageAnswer", description: "A bridge message that answers a question." });
const MODEL = z.strictObject({ action: z.literal("model").describe("Discriminator: switches the agent to another model."), model: z.string().describe("The id of the model the agent switches to.") }).strict().readonly().meta({ id: "BridgeMessageModel", description: "A bridge message that switches the agent to another model." });
const ABORT = z.strictObject({ action: z.literal("abort").describe("Discriminator: aborts the agent's current run.") }).strict().readonly().meta({ id: "BridgeMessageAbort", description: "A bridge message that aborts the agent's current run." });
/**
 * The one shape every orch → agent write has on the wire.
 *
 * A leaf module: the daemon pushes it down a bridge link and the bridge applies it,
 * so both sides import this and neither knows the other's wire format.
 */
export const BRIDGE_MESSAGE = union("action", { id: "BridgeMessage", description: "A message orch sends to an agent over its bridge." }, [DISPATCH, MESSAGE, ANSWER, MODEL, ABORT]);
export type BridgeMessage = z.infer<typeof BRIDGE_MESSAGE>;
export type BridgeAction = BridgeMessage["action"];

/** A message as its outbox row holds it: who sent it and the bare text. The daemon puts the
 *  header in front at delivery, when it knows the recipient's route. */
export const MESSAGE_ROW = z.strictObject({
  action: z.literal("message").describe("Discriminator: puts text in front of the agent."),
  from: z.string().describe("The id of the agent that sent it."),
  sender: z.string().describe("The sender's name when it sent it."),
  text: z.string().describe("The text, without its header."),
}).strict().readonly().meta({ id: "OutboxMessage", description: "An outbox message with its sender and text, before its route is known." });
export type MessageRow = z.infer<typeof MESSAGE_ROW>;

/** Everything an outbox row may carry: a task, a message awaiting its route, an answer, a model change, an abort. */
export const OUTBOX_PAYLOAD = union("action", { id: "OutboxPayload", description: "A payload an outbox row may carry to an agent." }, [DISPATCH, MESSAGE_ROW, ANSWER, MODEL, ABORT]);
export type OutboxPayload = z.infer<typeof OUTBOX_PAYLOAD>;

/** The reverse of BridgeMessage: the agent publishes over its live link instead of writing a file the daemon has to watch. */
export const AGENT_NOTICE = z.strictObject({
  notice: z.literal("question").describe("The notice kind: a question the agent asks."),
  agentId: z.string().describe("The id of the agent asking."),
  questionId: z.string().describe("The id of the question, which an answer names."),
  question: z.string().describe("The question text."),
  askedAt: z.number().describe("When the question was asked, in epoch milliseconds."),
  options: z.array(QUESTION_OPTION).readonly().describe("The choices the agent offered with the question."),
}).readonly().meta({ id: "AgentNotice", description: "A notice an agent sends the daemon, currently only a question it asks." });
export type AgentNotice = z.infer<typeof AGENT_NOTICE>;

export const BRIDGE_DELIVERY = z.strictObject({
  id: z.string().describe("The outbox row id, which the bridge acknowledges."),
  message: BRIDGE_MESSAGE.describe("The bridge message the row carries."),
}).strict().readonly().meta({ id: "BridgeDelivery", description: "One outbox row on its way down a link; the bridge acknowledges it by its row id." });
export type BridgeDelivery = z.infer<typeof BRIDGE_DELIVERY>;
