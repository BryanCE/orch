import { DELIVERY_ACK } from "../enums.ts";
import { nonBlank } from "./text.ts";
import { COUNCIL_NAME } from "../../types/council.ts";
import { z } from "zod";

/** Why a launch does not apply in the caller's environment. */
/** What sending one text to a council's members came to: who took it, and who did not and why. */
const COUNCIL_DELIVERY = z.object({ member: z.string(), key: z.string(), id: z.string(), ack: DELIVERY_ACK }).meta({ id: "CouncilDelivery" });

const COUNCIL_REFUSAL = z.object({ member: z.string(), reason: z.string() }).meta({ id: "CouncilRefusal" });

export const COUNCIL_SENT = {
  deliveries: z.array(COUNCIL_DELIVERY),
  refused: z.array(COUNCIL_REFUSAL),
};

/** A council, by the name it was convened under and the directory it was convened from. */
export const COUNCIL = { name: z.string().regex(COUNCIL_NAME, "a council's name is letters, digits, - and _"), cwd: nonBlank };

/** One member's review of one round, with what its run cost. A review still running has no score and no problem. */
export const COUNCIL_REVIEW = z.object({
  round: z.number().int().positive(),
  member: z.string(),
  score: z.number().int().nullable(),
  problem: z.string().nullable(),
  scoredAt: z.number().nullable(),
  model: z.string().nullable(),
  cost: z.number().nullable(),
}).meta({ id: "CouncilReview" });

/** When a council stops, as the `council.stop` setting gives it. */
export const COUNCIL_STOP = z.discriminatedUnion("stop", [
  z.object({ stop: z.literal("rounds"), rounds: z.number().int().positive() }),
  z.object({ stop: z.literal("score"), targetScore: z.number().positive(), patience: z.number().int().nonnegative() }),
]).meta({ id: "CouncilStop" });
