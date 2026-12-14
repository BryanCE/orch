import { z } from "zod";
import { QUESTION_OPTION } from "../bridge.ts";
import { RESULT_SOURCE, WORKTREE_LANDING } from "../enums.ts";
import { JSON_VALUE } from "../shapes/json.ts";
import { SESSION_VIEW_ENTRY } from "../shapes/session.ts";
import { REVIEW_ITEM } from "../shapes/worktree.ts";

export const RESULT_FOUND_OUTPUT = z.strictObject({
  target: z.string().describe("The target the result belongs to."),
  host: z.string().nullable().describe("The host the result came from, or null when it came from this host."),
  source: RESULT_SOURCE.describe("Where the result came from."),
  result: JSON_VALUE.describe("The result payload."),
}).meta({ id: "ResultFoundOutput", description: "A found result for one target." });

export const RESULT_MISSING_OUTPUT = z.strictObject({
  target: z.string().describe("The target the result belongs to."),
  host: z.string().nullable().describe("The host the lookup used, or null when it used this host."),
  error: z.string().describe("Why the result could not be found."),
}).meta({ id: "ResultMissingOutput", description: "A missing result for one target." });

export const RESULT_OUTPUT = z.array(z.union([RESULT_FOUND_OUTPUT, RESULT_MISSING_OUTPUT])).meta({
  id: "ResultOutput",
  description: "The result lookup for each requested target, in target order.",
});

export const QUESTIONS_ROW_OUTPUT = z.strictObject({
  key: z.string().describe("The key of the agent that asked the question."),
  name: z.string().nullable().describe("The name of the agent, or null when it has none."),
  age: z.string().describe("How long ago the question was asked."),
  id: z.string().describe("The question id."),
  question: z.string().describe("The question text."),
  options: z.array(QUESTION_OPTION).describe("The answer options offered by the agent."),
  ts: z.string().describe("When the question was asked, as an ISO timestamp."),
  space: z.string().describe("The space where the question was asked, or a dash when none."),
}).meta({ id: "QuestionsRowOutput", description: "One pending question as printed by the questions command." });

export const QUESTIONS_OUTPUT = z.array(QUESTIONS_ROW_OUTPUT).meta({
  id: "QuestionsOutput",
  description: "The pending questions, in display order.",
});

function sessionModelFields(model: string, provider: string, thinking: string) {
  return {
    model: z.unknown().describe(model),
    provider: z.unknown().describe(provider),
    thinking: z.unknown().describe(thinking),
  };
}

export const TAIL_OUTPUT = z.strictObject({
  target: z.string().describe("The target whose session was read."),
  host: z.string().nullable().describe("The host the session came from, or null when it came from this host."),
  sessionPath: z.string().nullable().describe("The path of the session file, or null when none was recorded."),
  ...sessionModelFields(
    "The model in the session view, or null when absent.",
    "The provider in the session view, or null when absent.",
    "The thinking level in the session view, or null when absent.",
  ),
  cost: z.unknown().describe("The cost in the session view, or null when absent."),
  tokens: z.unknown().describe("The token totals in the session view, or null when absent."),
  turns: z.unknown().describe("The turn count in the session view, or null when absent."),
  task: z.unknown().describe("The task in the session view, or null when absent."),
  lastText: z.unknown().describe("The last assistant text in the session view, or null when absent."),
  entries: z.array(SESSION_VIEW_ENTRY).readonly().nullable().describe("The session entries, or null when absent."),
}).meta({ id: "TailOutput", description: "A session view and its source for the tail command." });

export const SESSION_OUTPUT = z.strictObject({
  host: z.string().nullable().describe("The host the session came from, or null when it came from this host."),
  path: z.string().describe("The session file path."),
  exists: z.boolean().describe("Whether a session view exists."),
  entries: z.number().describe("The number of entries in the session view."),
  turns: z.number().describe("The number of turns, or zero when absent."),
  cost: z.number().describe("The session cost, or zero when absent."),
  tokens: z.unknown().describe("The token totals, or null when absent."),
  ...sessionModelFields(
    "The model, or null when absent.",
    "The provider, or null when absent.",
    "The thinking level, or null when absent.",
  ),
}).meta({ id: "SessionOutput", description: "The session file and summary fields reported by the session command." });

export const REVIEW_LIST_OUTPUT = z.array(REVIEW_ITEM).meta({
  id: "ReviewListOutput",
  description: "The worktree reviews waiting for a decision.",
});

export const REVIEW_APPROVE_OUTPUT = z.strictObject({
  target: z.string().describe("The approved review target."),
  approved: z.literal(true).describe("Whether the review was approved."),
  strategy: WORKTREE_LANDING.describe("The strategy used to land the branch."),
}).meta({ id: "ReviewApproveOutput", description: "The result of approving a worktree review." });

export const REVIEW_REJECT_OUTPUT = z.strictObject({
  target: z.string().describe("The rejected review target."),
  rejected: z.literal(true).describe("Whether the review was rejected."),
}).meta({ id: "ReviewRejectOutput", description: "The result of rejecting a worktree review." });
