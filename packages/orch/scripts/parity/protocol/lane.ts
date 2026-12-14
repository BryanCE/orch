import { call, printCalls } from "../calls.ts";
import { LANE } from "../../../src/protocol/lane.ts";

/** The lane `text` parses to, or ok false. */
function parseLane(text: string): { ok: boolean; lane?: string } {
  const parsed = LANE.safeParse(text);
  return parsed.success ? { ok: true, lane: parsed.data } : { ok: false };
}

const texts = ["build", "two words", "a", "x-y_z", "", " ", " lead", "trail ", "a\nb", "\tx", "a\rb", "a b", " x", "x ", "a b"];
printCalls(texts.map((text) => call("parseLane", parseLane, text)));
