import { call, printCalls } from "../calls.ts";
import { GRANT_KINDS, GRANT_LAYERS, KEY_ALGORITHMS, SIGNER_KINDS } from "../../../src/types/store.ts";

const calls = [
  call("GRANT_KINDS", () => GRANT_KINDS),
  call("SIGNER_KINDS", () => SIGNER_KINDS),
  call("KEY_ALGORITHMS", () => KEY_ALGORITHMS),
  call("GRANT_LAYERS", () => GRANT_LAYERS),
];

printCalls(calls);
