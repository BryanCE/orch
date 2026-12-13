import { OPERATOR_HARNESS_ID } from "../../../src/identity/operator.ts";
import { call, printCalls } from "../calls.ts";

printCalls([call("OPERATOR_HARNESS_ID", () => OPERATOR_HARNESS_ID)]);
