import { call, printCalls } from "../calls.ts";
import { DEAD_HOLDER_DRIVER, NO_ORCH_DRIVER } from "../../../src/shared/drive-state.ts";
const calls = [call("NO_ORCH_DRIVER", () => NO_ORCH_DRIVER), call("DEAD_HOLDER_DRIVER", () => DEAD_HOLDER_DRIVER)];
printCalls(calls);
