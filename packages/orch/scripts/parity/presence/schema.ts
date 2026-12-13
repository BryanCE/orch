import { call, printCalls } from "../calls.ts";
import { OUTCOMES_FILE, PRESENCE_SCHEMA, RESULTS_FILE, SCORES_FILE, STATUS_LOG_FILE } from "../../../src/presence/schema.ts";

printCalls([
  call("PRESENCE_SCHEMA", () => PRESENCE_SCHEMA),
  call("STATUS_LOG_FILE", () => STATUS_LOG_FILE),
  call("RESULTS_FILE", () => RESULTS_FILE),
  call("OUTCOMES_FILE", () => OUTCOMES_FILE),
  call("SCORES_FILE", () => SCORES_FILE),
]);
