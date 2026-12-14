import { call, printCalls } from "../../calls.ts";
import { renamedLine } from "../../../../src/commands/lifecycle/rename.ts";
import type { ChromeOutcome } from "../../../../src/protocol/shapes/pane.ts";

const outcomes: ChromeOutcome[] = [
  { chrome: "renamed", chromeError: null },
  { chrome: "none", chromeError: null },
  { chrome: "failed", chromeError: "pane unavailable" },
  { chrome: "failed", chromeError: null },
];
printCalls([
  ...outcomes.map((outcome) => call("renamedLine", renamedLine, "old", "new", outcome)),
  call("renamedLine", renamedLine, "", "模型", outcomes[0]!),
]);
