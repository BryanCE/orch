import { durationInstant, durationSpan } from "../../../src/cli/duration.ts";
import { call, printCalls } from "../calls.ts";
const cases = ["42", "30s", "10m", "2h", "1d", "2024-01-02T03:04:05.000Z", "", "nope"];
printCalls(cases.flatMap((text) => [call("durationInstant", durationInstant, text, 100000), call("durationSpan", durationSpan, text, 100000)]));
