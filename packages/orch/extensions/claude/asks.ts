import { isRecord } from "orch/core/json.ts";
import { truncate } from "orch/core/text.ts";
import type { QuestionOption } from "orch/core/protocol/bridge.ts";
import type { PermissionRequestInput, PermissionDecision } from "./mod-api.ts";

export interface Ask {
  readonly question: string;
  readonly options: readonly QuestionOption[];
  resultOf(text: string): { questions: readonly Question[]; answers: Record<string, string> };
}
interface Question {
  question: string;
  options: { label: string }[];
  multiSelect?: boolean;
}
function isQuestion(value: unknown): value is Question {
  return isRecord(value) && typeof value.question === "string"
    && Array.isArray(value.options) && value.options.every((option: unknown) => isRecord(option) && typeof option.label === "string")
    && (value.multiSelect === undefined || typeof value.multiSelect === "boolean");
}
export function askOfQuestions(questions: unknown): Ask | undefined {
  if (!Array.isArray(questions) || !questions.every(isQuestion)) return undefined;
  const [first, ...others] = questions;
  if (first === undefined) return undefined;
  const single = others.length === 0 && first.multiSelect !== true;
  return {
    question: single ? first.question : questions.flatMap((question) => [question.question, ...question.options.map((option) => option.label)]).join("\n"),
    options: single ? first.options.map((option, index) => ({ id: String(index), label: option.label, kind: "choice" })) : [],
    resultOf: (text) => ({ questions, answers: Object.fromEntries(questions.map((question) => [question.question, text])) }),
  };
}
export interface PermissionAsk {
  readonly question: string;
  readonly options: readonly QuestionOption[];
  decisionOf(optionId: string | null): PermissionDecision;
}
/** One choice of a permission prompt with the decision it stands for, so no option exists without one. */
interface PermissionChoice { readonly option: QuestionOption; readonly decision: PermissionDecision }

const REJECTED: PermissionDecision = { behavior: "deny", message: "The lead of this orch agent rejected the call" };

function permissionChoices(suggestions: readonly unknown[]): PermissionChoice[] {
  const always: PermissionChoice[] = suggestions.length === 0 ? [] : [{ option: { id: "always", label: "Allow always", kind: "allow-always" }, decision: { behavior: "allow", updatedPermissions: suggestions } }];
  return [
    { option: { id: "allow", label: "Allow", kind: "allow-once" }, decision: { behavior: "allow" } },
    ...always,
    { option: { id: "reject", label: "Reject", kind: "reject-once" }, decision: REJECTED },
  ];
}

/** The permission prompt's question, with the tool input cut to `maxChars`. */
export function askOfPermission(event: PermissionRequestInput, maxChars: number): PermissionAsk {
  const choices = permissionChoices(event.permission_suggestions ?? []);
  return {
    question: `Claude asks to use ${event.tool_name}: ${truncate(String(JSON.stringify(event.tool_input)).replace(/\s+/g, " "), maxChars)}`,
    options: choices.map((choice) => choice.option),
    decisionOf: (optionId) => choices.find((choice) => choice.option.id === optionId)?.decision ?? REJECTED,
  };
}
