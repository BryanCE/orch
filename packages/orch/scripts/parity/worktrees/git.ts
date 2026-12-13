import { call, printCalls } from "../calls.ts";
import { includedIgnored } from "../../../src/worktrees/git.ts";
printCalls([
  call("includedIgnored", includedIgnored, ["pkg/", "single.txt", "overlap/child"], ["pkg/generated.ts", "single.txt", "overlap/"]),
  call("includedIgnored", includedIgnored, [], []),
  call("includedIgnored", includedIgnored, ["café/"], ["café/file"]),
]);
