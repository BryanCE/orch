/** What choosing an option does, in orch's own words. */
export const QUESTION_OPTION_KINDS = ["allow-once", "allow-always", "reject-once", "reject-always", "choice"] as const;
export type QuestionOptionKind = (typeof QUESTION_OPTION_KINDS)[number];

export function isQuestionOptionKind(value: string): value is QuestionOptionKind {
  return QUESTION_OPTION_KINDS.some((kind) => kind === value);
}
