import { call, printCalls } from "../calls.ts";
import { isWorktreeProviderId } from "../../../src/types/worktree.ts";

printCalls([
  call("isWorktreeProviderId", isWorktreeProviderId, "git"),
  call("isWorktreeProviderId", isWorktreeProviderId, "worktrunk"),
  call("isWorktreeProviderId", isWorktreeProviderId, "other"),
]);
