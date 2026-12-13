import { call, printCalls } from "../calls.ts";
import type { WorktreeConfig, WorktreeProviderId } from "../../../src/types/worktree.ts";
import { worktreeProvider } from "../../../src/worktrees/registry.ts";
import type { Ran } from "./fixtures.ts";
import { gitConfig, recording, worktrunkConfig } from "./fixtures.ts";

/** What the registry's provider says about itself, and what its create returned and ran. */
function describeProvider(id: WorktreeProviderId, config: WorktreeConfig, reply: string, name: string) {
  const ran: Ran[] = [];
  const provider = worktreeProvider(id, config, recording(reply, ran));
  const path = provider.create({ from: "/repo/checkout", root: "/repo", name, branch: `orch/${name}`, base: "main" });
  return { id: provider.id, repositoryDirectory: provider.repositoryDirectory, unavailable: provider.unavailable(), path, commands: ran };
}

printCalls([
  call("worktreeProvider", describeProvider, "git", gitConfig(), "", "agent-a"),
  call("worktreeProvider", describeProvider, "git", gitConfig(), "", "agént"),
  call("worktreeProvider", describeProvider, "git", gitConfig(), "", ".."),
  call("worktreeProvider", describeProvider, "git", gitConfig(), "", "a/b"),
  call("worktreeProvider", describeProvider, "git", gitConfig(), "", ""),
  call("worktreeProvider", describeProvider, "git", gitConfig(), "THROW", "agent-a"),
  call("worktreeProvider", describeProvider, "worktrunk", worktrunkConfig(["/bin/sh -c"]), '{"path":"/work/agent-a"}', "agent-a"),
  call("worktreeProvider", describeProvider, "worktrunk", worktrunkConfig(["orch-no-such-worktrunk"]), "", "agent-a"),
]);
