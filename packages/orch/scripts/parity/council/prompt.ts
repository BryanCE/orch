import { call, printCalls } from "../calls.ts";
import { memberPrompt } from "../../../src/council/prompt.ts";
import { CHECKS } from "../../../src/council/checks.ts";
import type { MemberRound } from "../../../src/council/prompt.ts";

const cases: MemberRound[] = [
  { council: "/tmp/council", member: "alpha", others: [], round: 1, context: "keep", scale: 10, subject: "Improve the system." },
  { council: "/tmp/council", member: "beta", others: ["alpha", "gamma"], round: 2, context: "keep", scale: 5, subject: "Fix the issue." },
  { council: "/tmp/council", member: "fresh", others: ["alpha"], round: 3, context: "fresh", scale: 3, subject: "Review café." },
];
printCalls([
  ...cases.map((round) => call("memberPrompt", memberPrompt, round)),
  call("checks", () => CHECKS),
]);
