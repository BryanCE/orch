import { z } from "zod";
import { call, printCalls } from "../calls.ts";
import { buildCommandFailure, findFreshCacheEntry, parseCliJson } from "../../../src/backends/shared-cli.ts";

const schema = z.object({ value: z.string() });
const cases = [
  call("FindFreshCacheEntry", findFreshCacheEntry, new Map([["a b", { at: 100, value: { ok: true } }]]), ["a", "b"], 50),
  call("FindFreshCacheEntry", findFreshCacheEntry, new Map([["a b", { at: 0, value: 1 }]]), ["a", "b"], 50),
  call("FindFreshCacheEntry", findFreshCacheEntry, new Map(), [], 0),
  call("BuildCommandFailure", buildCommandFailure, "tool", ["one", "two"], "bad"),
  call("ParseCliJson", parseCliJson, { value: "ok" }, schema, "tool", (message) => new Error(message)),
  call("ParseCliJson", parseCliJson, { value: 3 }, schema, "tool", (message) => new Error(message)),
];
printCalls(cases);
