import { call, printCalls } from "../calls.ts";
import { parseRoundFile, roundFileLayout, roundFileName } from "../../../src/council/round-file.ts";

const calls = [
  ...[-1, 0, 3, 12].map((round) => call("roundFileName", roundFileName, round)),
  ...[0, 10].map((scale) => call("roundFileLayout", roundFileLayout, scale)),
  ...[
    "Score: 8/10\n## Improvements\n1. fix this\n  continued\n\n## Notes\n- done",
    "\nScore: 0 / 2\n## Improvements\n- none",
    "Score: 1/3\n## Improvements\n1. x\n2. y\n#### stop\n3. ignored",
    "Score: 3/2\n## Improvements",
    "Score: 1/2\n## Checks",
    "nothing",
    "Score: 1/2\n## Improvements\n1. 你好",
  ].map((text) => call("parseRoundFile", parseRoundFile, text, 2)),
];
printCalls(calls);
