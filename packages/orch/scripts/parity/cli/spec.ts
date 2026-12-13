import { UsageError } from "../../../src/cli/spec.ts";
import { call, printCalls } from "../calls.ts";
printCalls([call("UsageError", (message: string) => { throw new UsageError(message); }, "bad usage")]);
