import { DELIVERY_ACK } from "../enums.ts";
import { nonBlank } from "./text.ts";
import { COUNCIL_NAME } from "../../types/council.ts";
import { z } from "zod";

/** Why a launch does not apply in the caller's environment. */
/** What sending one text to a council's members came to: who took it, and who did not and why. */
const COUNCIL_DELIVERY = z.strictObject({
  member: z.string().describe("The name the council member was convened under."),
  key: z.string().describe("The agent id of the council member the text was sent to."),
  id: z.string().describe("The id of the accepted write that carried the text to the member."),
  ack: DELIVERY_ACK,
}).meta({ id: "CouncilDelivery", description: "One council member that took a text, and how the member acknowledged it." });

const COUNCIL_REFUSAL = z.strictObject({
  member: z.string().describe("The name of the council member the text was not sent to."),
  reason: z.string().describe("Why the text did not reach the member."),
}).meta({ id: "CouncilRefusal", description: "One council member that did not take a text, and why." });

export const COUNCIL_SENT = {
  deliveries: z.array(COUNCIL_DELIVERY).describe("The council members that took the text."),
  refused: z.array(COUNCIL_REFUSAL).describe("The council members that did not take the text, each with its reason."),
};

/** What a council name that fails its pattern is told. The schema carries it as
 *  `x-orch-pattern-message`, so a reader in another language gives the same message. */
const COUNCIL_NAME_MESSAGE = "a council's name is letters, digits, - and _";

/** A council, by the name it was convened under and the directory it was convened from. */
export const COUNCIL = {
  name: z.string().regex(COUNCIL_NAME, COUNCIL_NAME_MESSAGE).meta({ "x-orch-pattern-message": COUNCIL_NAME_MESSAGE }).describe("The name the council was convened under."),
  cwd: nonBlank.describe("The directory the council was convened from."),
};

export const COUNCIL_REVIEW = z.strictObject({
  round: z.number().int().positive().describe("The round the review scored, counted from 1."),
  member: z.string().describe("The name of the council member that ran the review."),
  score: z.number().int().nullable().describe("The whole-number score the round file gave, or null while the run is unfinished or the file carries no score."),
  problem: z.string().nullable().describe("What is wrong with the round file when no score could be read from it, or null when nothing is wrong."),
  scoredAt: z.number().nullable().describe("When the review was scored, as a Unix time in milliseconds, or null until the run finishes."),
  model: z.string().nullable().describe("The model that ran the review, or null when it is not known."),
  cost: z.number().nullable().describe("What the review's run cost, or null when it is not known."),
}).meta({ id: "CouncilReview", description: "One member's review of one round, with what its run cost. A review still running has no score and no problem." });

export const COUNCIL_STOP = z.discriminatedUnion("stop", [
  z.strictObject({
    stop: z.literal("rounds").describe("Discriminator: the council stops after a set number of rounds."),
    rounds: z.number().int().positive().describe("The number of rounds to run before the council stops."),
  }).meta({ id: "CouncilStopRounds", description: "The council stops after the stated number of rounds." }),
  z.strictObject({
    stop: z.literal("score").describe("Discriminator: the council stops once a round's mean reaches a target score."),
    targetScore: z.number().positive().describe("The mean score a round must reach for the council to stop."),
    patience: z.number().int().nonnegative().describe("How many rounds in a row the score may fail to rise before the council stops."),
  }).meta({ id: "CouncilStopScore", description: "The council stops when a round's mean reaches the target score, accounting for patience." }),
]).meta({ id: "CouncilStop", description: "When a council stops, as the `council.stop` setting gives it." });
