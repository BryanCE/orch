import { call, printCalls } from "../calls.ts";
import { councilDirectory, memberDirectory, roundFilePath } from "../../../src/council/layout.ts";

const calls = [
  call("councilDirectory", councilDirectory, "/repo", ".orch/councils", "review"),
  call("councilDirectory", councilDirectory, "/repo", "/tmp/councils", "review"),
  call("memberDirectory", memberDirectory, "/tmp/council", "member"),
  call("roundFilePath", roundFilePath, "/tmp/council", "member", 2),
  call("roundFilePath", roundFilePath, "/tmp/council/", "名", 0),
];
printCalls(calls);
