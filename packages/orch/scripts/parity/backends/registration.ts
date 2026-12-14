// parity: live
import { printCalls, call } from "../calls.ts";
import { headlessBackend } from "../../../src/backends/registry.ts";
import { unplacedRegistration } from "../../../src/backends/registration.ts";
import type { BackendSpawnOpts } from "../../../src/types/backend.ts";
import type { HostedProcess } from "../../../src/protocol/shapes/caller.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { FORM_IDS } from "../../../src/types/form.ts";
import { hostIdFrom } from "../../../src/host.ts";

const opts: BackendSpawnOpts = {
  form: FORM_IDS[0],
  extension: "ext",
  prompt: undefined,
  key: "key",
  cwd: "/tmp/work",
  model: "model",
  thinking: undefined,
  preferredModels: [],
  orchDir: orchDirAt("/tmp/orch"),
  project: "/tmp/project",
  env: {},
  spawner: "parent",
  origin: undefined,
  worktree: undefined,
  lane: undefined,
  worker: true,
  tools: undefined,
  workers: undefined,
  program: [],
  name: "named",
  workspace: undefined,
  group: undefined,
  split: undefined,
  targetHandle: undefined,
  intoHandle: undefined,
};
const process: HostedProcess = { host: hostIdFrom("local"), pid: 12, startToken: "token" };
const launched = { handle: "handle", process };
const cases = [
  call("UnplacedRegistration", unplacedRegistration, headlessBackend, "harness", "key", opts, launched),
];
printCalls(cases);
