import { isRecord } from "../json.ts";
import { isQuestionOptionKind, type QuestionOption } from "../types/question.ts";

/**
 * The one shape every orch → agent message has on the wire and in the outbox row.
 *
 * A leaf module: the daemon pushes it down a bridge link and the bridge applies it,
 * so both sides import this and neither knows the other's wire format.
 */
export type BridgeMessage =
  | { readonly action: "dispatch"; readonly text: string }
  | { readonly action: "steer"; readonly text: string }
  | { readonly action: "answer"; readonly text: string; readonly questionId: string; readonly optionId: string | null }
  | { readonly action: "model"; readonly model: string }
  | { readonly action: "abort" };

export type BridgeAction = BridgeMessage["action"];

/** Mail from one agent to another, queued as an outbox row. It never reaches a bridge as
 * itself: at delivery the daemon reads the `mail` setting for its direction (`from` against
 * the recipient) and either steers the recipient's prompt with the text or publishes it as
 * a `message` event on the recipient's stream. */
export interface MailMessage {
  readonly action: "mail";
  readonly from: string;
  readonly text: string;
}

/** Everything an outbox row may carry: a bridge message, or mail awaiting its route. */
export type OutboxPayload = BridgeMessage | MailMessage;

/** The one shape for an agent → daemon notice. The reverse of BridgeMessage: the agent
 * publishes over its live link instead of writing a file the daemon has to watch. */
export interface AgentNotice {
  readonly notice: "question";
  readonly agentId: string;
  readonly questionId: string;
  readonly question: string;
  readonly askedAt: number;
  readonly options: readonly QuestionOption[];
}

export function isAgentNotice(value: unknown): value is AgentNotice {
  return isRecord(value)
    && value.notice === "question"
    && typeof value.agentId === "string"
    && typeof value.questionId === "string"
    && typeof value.question === "string"
    && typeof value.askedAt === "number"
    && Array.isArray(value.options)
    && value.options.every(isQuestionOption);
}

function isQuestionOption(value: unknown): value is QuestionOption {
  return isRecord(value)
    && typeof value.id === "string"
    && typeof value.label === "string"
    && typeof value.kind === "string"
    && isQuestionOptionKind(value.kind);
}

/** One outbox row on its way down a link: the row id is what the bridge acks. */
export interface BridgeDelivery {
  readonly id: string;
  readonly message: BridgeMessage;
}

export function isBridgeMessage(value: unknown): value is BridgeMessage {
  if (!isRecord(value)) return false;
  switch (value.action) {
    case "dispatch":
    case "steer":
      return typeof value.text === "string";
    case "answer":
      return typeof value.text === "string" && typeof value.questionId === "string"
        && (value.optionId === null || typeof value.optionId === "string");
    case "model":
      return typeof value.model === "string";
    case "abort":
      return true;
    default:
      return false;
  }
}

export function isMailMessage(value: unknown): value is MailMessage {
  return isRecord(value) && value.action === "mail" && typeof value.from === "string" && typeof value.text === "string";
}

export function isOutboxPayload(value: unknown): value is OutboxPayload {
  return isBridgeMessage(value) || isMailMessage(value);
}

export function isBridgeDelivery(value: unknown): value is BridgeDelivery {
  return isRecord(value) && typeof value.id === "string" && isBridgeMessage(value.message);
}
