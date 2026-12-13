import { call, printCalls } from "./calls.ts";
import { ORCH_RUNTIMES, DEFAULT_RUNTIME } from "../../src/runtimes.ts";
printCalls([call("ORCH_RUNTIMES", () => ORCH_RUNTIMES), call("DEFAULT_RUNTIME", () => DEFAULT_RUNTIME)]);
