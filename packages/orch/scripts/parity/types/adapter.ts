import { call, printCalls } from "../calls.ts";
import { ADAPTER_IDS, LIFECYCLE_VERBS } from "../../../src/types/adapter.ts";

const calls = [
  call("ADAPTER_IDS", () => ADAPTER_IDS),
  call("LIFECYCLE_VERBS", () => LIFECYCLE_VERBS),
];

printCalls(calls);
