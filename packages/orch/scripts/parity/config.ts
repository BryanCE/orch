import { call, printCalls } from "./calls.ts";
import { PLEXER_TIMEOUTS } from "../../src/config.ts";
printCalls([call("PLEXER_TIMEOUTS", () => PLEXER_TIMEOUTS)]);
