import { call, printCalls } from "../calls.ts";
import type { WorktreeConfig, WorktreeCreateRequest, WorktreeLandRequest, WorktreeProvider, WorktreeProvisionRequest, WorktreeRemoveRequest } from "../../../src/types/worktree.ts";
import { worktrunkWorktrees } from "../../../src/worktrees/worktrunk.ts";
import type { Ran } from "./fixtures.ts";
import { recording, worktrunkConfig } from "./fixtures.ts";

/** Runs `act` on the worktrunk provider with WORKTRUNK_BIN set to `override`, or unset when it is null, and
 *  returns what `act` returned with the commands the provider ran. */
function attempt<R>(config: WorktreeConfig, override: string | null, reply: string, act: (provider: WorktreeProvider) => R): { value: R; commands: Ran[] } {
  const ran: Ran[] = [];
  const saved = process.env.WORKTRUNK_BIN;
  if (override === null) delete process.env.WORKTRUNK_BIN;
  else process.env.WORKTRUNK_BIN = override;
  try {
    const value = act(worktrunkWorktrees(config, recording(reply, ran)));
    return { value, commands: ran };
  } finally {
    if (saved === undefined) delete process.env.WORKTRUNK_BIN;
    else process.env.WORKTRUNK_BIN = saved;
  }
}

const SHELL = "/bin/sh -c";
const MISSING = "orch-no-such-worktrunk";
const CREATE: WorktreeCreateRequest = { from: "/repo/checkout", root: "/repo", name: "agent-a", branch: "orch/café-a", base: "main" };
const PROVISION: WorktreeProvisionRequest = { source: "/repo/checkout", worktree: "/work/orch-a", base: "main" };
const LAND: WorktreeLandRequest = { root: "/repo", worktree: "/work/orch-a", branch: "orch/café-a", base: "main" };
const REMOVE: WorktreeRemoveRequest = { root: "/repo", worktree: "/work/orch-a", branch: "orch/a", discard: false };
const DISCARD: WorktreeRemoveRequest = { ...REMOVE, discard: true };

const unavailable = (config: WorktreeConfig, override: string | null, reply: string) => attempt(config, override, reply, (provider) => provider.unavailable());
const create = (config: WorktreeConfig, override: string | null, reply: string, request: WorktreeCreateRequest) => attempt(config, override, reply, (provider) => provider.create(request));
const provision = (config: WorktreeConfig, override: string | null, reply: string, request: WorktreeProvisionRequest) => attempt(config, override, reply, (provider) => provider.provision(request));
const land = (config: WorktreeConfig, override: string | null, reply: string, request: WorktreeLandRequest) => attempt(config, override, reply, (provider) => provider.land(request));
const remove = (config: WorktreeConfig, override: string | null, reply: string, request: WorktreeRemoveRequest) => attempt(config, override, reply, (provider) => provider.remove(request));

printCalls([
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([SHELL]), null, ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([MISSING]), null, ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([MISSING]), "/bin/sh", ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([MISSING]), "", ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig(["/no/such/worktrunk", SHELL]), null, ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig(["orch-no-such worktrunk"]), null, ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([" /bin/sh -c "]), null, ""),
  call("worktrunkWorktrees.unavailable", unavailable, worktrunkConfig([" "]), null, ""),
  call("worktrunkWorktrees.create", create, worktrunkConfig([SHELL]), null, '{"path":"/work/orch-a"}', CREATE),
  call("worktrunkWorktrees.create", create, worktrunkConfig([SHELL]), null, "THROW", CREATE),
  call("worktrunkWorktrees.create", create, worktrunkConfig([MISSING]), null, "", CREATE),
  call("worktrunkWorktrees.provision", provision, worktrunkConfig([SHELL]), null, "", PROVISION),
  call("worktrunkWorktrees.provision", provision, worktrunkConfig([SHELL]), null, "THROW", PROVISION),
  call("worktrunkWorktrees.land", land, worktrunkConfig([SHELL]), null, '{"rebased":true}', LAND),
  call("worktrunkWorktrees.land", land, worktrunkConfig([SHELL]), null, '{"rebased":false}', LAND),
  call("worktrunkWorktrees.land", land, worktrunkConfig([SHELL]), null, "THROW", LAND),
  call("worktrunkWorktrees.remove", remove, worktrunkConfig([SHELL]), null, "", REMOVE),
  call("worktrunkWorktrees.remove", remove, worktrunkConfig([SHELL]), null, "", DISCARD),
]);
