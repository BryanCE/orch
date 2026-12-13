import { call, printCalls } from "../calls.ts";
import { NO_RULING } from "../../../src/policy/tool-gate-text.ts";
printCalls([call("noRuling", () => NO_RULING)]);
