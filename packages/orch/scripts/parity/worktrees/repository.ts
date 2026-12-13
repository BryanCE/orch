import { call, printCalls } from "../calls.ts";
import { linkedWorktrees } from "../../../src/worktrees/repository.ts";
const exec = (_file: string, _args: readonly string[]): string => "worktree /repo\nHEAD abc\nbranch refs/heads/main\n\nworktree /repo/linked\nHEAD def\ndetached\n";
printCalls([call("linkedWorktrees", linkedWorktrees, "/repo", exec)]);
