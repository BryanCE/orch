import { call, printCalls } from "../../calls.ts";
import { GONE_HANDLE_CODES, HERDR_INPUT_RETRY } from "../../../../src/backends/herdr/cli.ts";

printCalls([
  call("GONE_HANDLE_CODES", () => GONE_HANDLE_CODES),
  call("HERDR_INPUT_RETRY", () => HERDR_INPUT_RETRY),
]);
