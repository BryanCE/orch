import { GUARD_REFUSAL_CODES, GuardRefusal } from "../../../src/grants/refusal.ts";
import { call, printCalls } from "../calls.ts";

printCalls([
  call("guardRefusalCodes", () => GUARD_REFUSAL_CODES),
  ...GUARD_REFUSAL_CODES.map((code) => call("guardRefusal", (value, message) => new GuardRefusal(value, message), code, `refused: ${code}`)),
]);
