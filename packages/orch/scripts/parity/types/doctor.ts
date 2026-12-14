import { call, printCalls } from "../calls.ts";
import { CHECK_STATUSES } from "../../../src/types/doctor.ts";

const calls = [
  call("CHECK_STATUSES", () => CHECK_STATUSES),
];

printCalls(calls);
