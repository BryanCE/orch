import { WORKTREE_LANDING, WORKTREE_PROVIDER } from "../enums.ts";
import { z } from "zod";

const WORKTREE_REVIEW = z.strictObject({
  summary: z.string().describe("The subject of the agent's last commit on its branch."),
  diff: z.string().describe("The diff the agent's branch adds over its base."),
  commitsAhead: z.number().int().nonnegative().describe("How many commits the agent's branch is ahead of its base."),
}).meta({ id: "WorktreeReview", description: "What review reads off an agent's branch: how far it is ahead of its base, its last subject, and the diff." });

export const REVIEW_ITEM = WORKTREE_REVIEW.extend({
  target: z.string().describe("The name the agent is shown under in review."),
  key: z.string().describe("The address the agent answers to."),
  branch: z.string().describe("The branch the agent's work is on."),
  worktree: z.string().describe("The path of the agent's worktree."),
  base: z.string().describe("The branch the agent's branch was cut from."),
  state: z.literal("done").describe("The agent finished its work."),
  task: z.string().describe("The task the agent was given."),
  adapter: z.string().describe("The adapter the agent ran through."),
  provider: WORKTREE_PROVIDER,
  ended: z.boolean().describe("The agent has ended: its work stands, and there is nobody left to send feedback to."),
  host: z.string().nullable().describe("The linked host the worktree is on, or null when it is on this host."),
}).meta({ id: "ReviewItem", description: "One finished agent's branch waiting for review. `key` is the address the agent answers to; `host` names the linked host its worktree is on, null when it is on this one." });

export const WORKTREE_ACTED = z.discriminatedUnion("action", [
  z.strictObject({ action: z.literal("review").describe("Discriminator: orchd reviewed the worktree."), review: WORKTREE_REVIEW }).meta({ id: "WorktreeActedReview", description: "An action that reviewed the worktree." }),
  z.strictObject({ action: z.literal("land").describe("Discriminator: orchd landed the worktree's branch."), strategy: WORKTREE_LANDING }).meta({ id: "WorktreeActedLand", description: "An action that landed the worktree's branch." }),
  z.strictObject({ action: z.literal("remove").describe("Discriminator: orchd removed the worktree.") }).meta({ id: "WorktreeActedRemove", description: "An action that removed the worktree." }),
]).meta({ id: "WorktreeActed", description: "What orchd did with an agent's worktree, on the host the worktree is on." });

export type WorktreeActed = z.infer<typeof WORKTREE_ACTED>;

export type WorktreeAction = WorktreeActed["action"];

const WORKTREE_CLEANED = z.strictObject({
  path: z.string().describe("The path of the orphan worktree."),
  branch: z.string().nullable().describe("The branch the orphan worktree had checked out, or null when it had none."),
  outcome: z.enum(["removed", "kept", "discarded", "failed"]).describe("What orch did with the orphan worktree."),
  reason: z.string().nullable().describe("What work a kept or discarded worktree held, or why it failed; null when it was removed clean."),
}).meta({ id: "WorktreeCleaned", description: "One orphan worktree `orch clean --worktrees` looked at, and what it did with it. `reason` says what work a kept or discarded one held, or why it failed; null when it was removed clean." });

export const WORKTREES_CLEANED = z.discriminatedUnion("outcome", [
  z.strictObject({ outcome: z.literal("refused").describe("Discriminator: the directory was refused."), refused: z.string().describe("Why the directory was refused: it is outside a repository.") }).meta({ id: "WorktreesRefused", description: "A worktree clean that was refused: the directory is outside a repository." }),
  z.strictObject({
    outcome: z.literal("cleaned").describe("Discriminator: the orphan worktrees were looked for and handled."),
    found: z.number().int().nonnegative().describe("How many orphan worktrees orch made in the repository."),
    cleaned: z.array(WORKTREE_CLEANED).describe("Each orphan worktree that was looked at, and what was done to it."),
  }).meta({ id: "WorktreesCleanedDone", description: "A worktree clean that ran: how many orphan worktrees were found, and what was done to each." }),
]).meta({ id: "WorktreesCleaned", description: "The orphan worktrees of one repository: how many orch made there, and each one cleaned. A directory outside a repository is refused with why." });
