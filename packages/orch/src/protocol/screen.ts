import { z } from "zod";
import { variant } from "./shapes/text.ts";

/**
 *  `snapshot` is the whole screen and its scrollback, serialized: a viewer resets its terminal
 *  and draws it. `data` is the agent's output since the last piece. `end` means nothing more
 *  comes, and says why.
 *
 *  Output travels as the string the holder hands over, as is. node-pty decodes the agent's
 *  UTF-8 with a streaming decoder, so a chunk never splits a character, and JSON carries any
 *  string. */
export const SCREEN_CHUNK = z.discriminatedUnion("kind", [
  variant("snapshot", "Discriminator: the piece contains a full screen snapshot and scrollback.", {
    data: z.string().describe("The serialized screen snapshot and scrollback."),
  }).strict().readonly().meta({ id: "ScreenChunkSnapshot", description: "The piece contains a full screen snapshot and scrollback." }),
  variant("data", "Discriminator: the piece contains screen output since the previous piece.", {
    data: z.string().describe("The agent's screen output since the previous piece."),
  }).strict().readonly().meta({ id: "ScreenChunkData", description: "The piece contains screen output since the previous piece." }),
  variant("end", "Discriminator: the piece marks the end of the screen stream.", {
    reason: z.string().describe("Why the screen stream ended."),
  }).strict().readonly().meta({ id: "ScreenChunkEnd", description: "The screen stream ended." }),
]).meta({ id: "ScreenChunk", description: "One piece of an agent's screen as it reaches a viewer." });
export type ScreenChunk = z.infer<typeof SCREEN_CHUNK>;
