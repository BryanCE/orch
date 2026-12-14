import { call, printCalls } from "../../calls.ts";
import { HERDR_BLOCKED_EVENT } from "../../../../src/backends/herdr/index.ts";

printCalls([
  call("HERDR_BLOCKED_EVENT", () => HERDR_BLOCKED_EVENT),
]);
