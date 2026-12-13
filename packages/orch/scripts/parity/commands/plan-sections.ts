import { planSections } from "../../../src/commands/plan-sections.ts";
import { call, printCalls } from "../calls.ts";

const bodies = [
  "",
  "preamble only",
  "lead\n\n## One\ntext\n## Two\nmore",
  "## Empty\n~~~ts\n## not a section\n~~~\n## Next",
  "## Unicode é\r\ncontent\r\n",
];
printCalls(bodies.map((body) => call("planSections", planSections, body)));
