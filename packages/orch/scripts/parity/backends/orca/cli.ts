import { call, printCalls } from "../../calls.ts";
import { GONE_HANDLE_CODES, ORCA_INPUT_RETRY, orcaBinary } from "../../../../src/backends/orca/cli.ts";

printCalls([
  call("orcaBinary", () => orcaBinary()),
  call("GONE_HANDLE_CODES", () => GONE_HANDLE_CODES),
  call("ORCA_INPUT_RETRY", () => ORCA_INPUT_RETRY),
]);
