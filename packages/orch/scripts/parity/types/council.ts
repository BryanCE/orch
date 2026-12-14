import { call, printCalls } from "../calls.ts";
import { COUNCIL_CONTEXTS, COUNCIL_NAME } from "../../../src/types/council.ts";

// A RegExp is not JSON, so the pattern's source is recorded in its place.
const calls = [
  call("COUNCIL_NAME", () => COUNCIL_NAME.source),
  call("COUNCIL_CONTEXTS", () => COUNCIL_CONTEXTS),
];

printCalls(calls);
