/** What choosing an option does, in orch's own words. */
export const QUESTION_OPTION_KINDS = ["allow-once", "allow-always", "reject-once", "reject-always", "choice"] as const;
export type QuestionOptionKind = (typeof QUESTION_OPTION_KINDS)[number];
