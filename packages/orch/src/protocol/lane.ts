import { z } from "zod";

export const LANE = z.string().regex(/^\S(?:.*\S)?$/).brand<"Lane">();
export type Lane = z.infer<typeof LANE>;
