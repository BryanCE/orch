import { z } from "zod";

/** One piece of an agent's screen as it reaches a viewer.
 *
 *  `snapshot` is the whole screen and its scrollback, serialized: a viewer resets its terminal
 *  and draws it. `data` is the agent's output since the last piece. `end` means nothing more
 *  comes, and says why.
 *
 *  Output travels as the string the holder hands over, as is. node-pty decodes the agent's
 *  UTF-8 with a streaming decoder, so a chunk never splits a character, and JSON carries any
 *  string. */
export const SCREEN_CHUNK = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("snapshot"), data: z.string() }).strict().readonly(),
  z.object({ kind: z.literal("data"), data: z.string() }).strict().readonly(),
  z.object({ kind: z.literal("end"), reason: z.string() }).strict().readonly(),
]);
export type ScreenChunk = z.infer<typeof SCREEN_CHUNK>;

export const SCREEN_CHUNK_KEYED = z.discriminatedUnion("kind", [
  SCREEN_CHUNK.options[0].unwrap().extend({ key: z.string() }).strict().readonly(),
  SCREEN_CHUNK.options[1].unwrap().extend({ key: z.string() }).strict().readonly(),
  SCREEN_CHUNK.options[2].unwrap().extend({ key: z.string() }).strict().readonly(),
]);
