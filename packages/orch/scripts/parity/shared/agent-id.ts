import { isAgentId } from "../../../src/shared/agent-id.ts";
import { call, printCalls } from "../calls.ts";

const cases: unknown[] = [
  "0123456789",
  "abcdefghijklmnopqrstuvwxyz",
  "0000000000",
  "abcdefghij",
  "",
  "012345678",
  "01234567890",
  "ABCDEFGHIJ",
  "abcdefgh!j",
  3,
  null,
];

printCalls(cases.map((value) => call("isAgentId", isAgentId, value)));
