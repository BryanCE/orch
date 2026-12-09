import { z } from "zod";

/** A queue lane name, as people choose it: non-blank, no space at either end. */
export const LANE = z.string().regex(/^\S(?:.*\S)?$/).brand<"Lane">();
export type Lane = z.infer<typeof LANE>;
