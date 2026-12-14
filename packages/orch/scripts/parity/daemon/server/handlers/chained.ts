import { refuseChained } from "../../../../../src/daemon/server/handlers/chained.ts";
import { call, printCalls } from "../../../calls.ts";
import { linkedRequest, localRequest } from "../parity-state.ts";

const local = localRequest();
const linked = linkedRequest("host-a");
printCalls([
  call("refuseChained", refuseChained, local, "host-b"),
  call("refuseChained", refuseChained, linked, "host-b"),
]);
