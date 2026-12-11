import { WORKTREE_LANDING, WORKTREE_PROVIDER } from "../enums.ts";
import { z } from "zod";

/** What review reads off an agent's branch: how far it is ahead of its base, its last subject, and the diff. */
const WORKTREE_REVIEW = z.object({ summary: z.string(), diff: z.string(), commitsAhead: z.number().int().nonnegative() }).meta({ id: "WorktreeReview" });

/** One finished agent's branch waiting for review. `key` is the address the agent answers to;
 *  `host` names the linked host its worktree is on, null when it is on this one. */
export const REVIEW_ITEM = WORKTREE_REVIEW.extend({
  target: z.string(),
  key: z.string(),
  branch: z.string(),
  worktree: z.string(),
  base: z.string(),
  state: z.literal("done"),
  task: z.string(),
  adapter: z.string(),
  provider: WORKTREE_PROVIDER,
  /** The agent has ended: its work stands, and there is nobody left to send feedback to. */
  ended: z.boolean(),
  host: z.string().nullable(),
}).meta({ id: "ReviewItem" });

/** What orchd did with an agent's worktree, on the host the worktree is on. */
export const WORKTREE_ACTED = z.discriminatedUnion("action", [
  z.object({ action: z.literal("review"), review: WORKTREE_REVIEW }),
  z.object({ action: z.literal("land"), strategy: WORKTREE_LANDING }),
  z.object({ action: z.literal("remove") }),
]).meta({ id: "WorktreeActed" });

export type WorktreeActed = z.infer<typeof WORKTREE_ACTED>;

export type WorktreeAction = WorktreeActed["action"];

/** One orphan worktree `orch clean --worktrees` looked at, and what it did with it. `reason` says
 *  what work a kept or discarded one held, or why it failed; null when it was removed clean. */
const WORKTREE_CLEANED = z.object({
  path: z.string(),
  branch: z.string().nullable(),
  outcome: z.enum(["removed", "kept", "discarded", "failed"]),
  reason: z.string().nullable(),
}).meta({ id: "WorktreeCleaned" });

/** The orphan worktrees of one repository: how many orch made there, and each one cleaned. A
 *  directory outside a repository is refused with why. */
export const WORKTREES_CLEANED = z.union([
  z.object({ refused: z.string() }),
  z.object({ found: z.number().int().nonnegative(), cleaned: z.array(WORKTREE_CLEANED) }),
]).meta({ id: "WorktreesCleaned" });
