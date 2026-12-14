import { call, printCalls } from "../calls.ts";
import { QUESTION_OPTION_KINDS } from "../../../src/types/question.ts";

const calls = [
  call("QUESTION_OPTION_KINDS", () => QUESTION_OPTION_KINDS),
];

printCalls(calls);
