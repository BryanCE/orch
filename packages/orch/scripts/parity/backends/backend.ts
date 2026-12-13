import { homeLabel, launchProgram } from "../../../src/backends/backend.ts";
import { resolveAdapter } from "../../../src/adapters/registry.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { call, printCalls } from "../calls.ts";
import type { BackendSpawnOpts } from "../../../src/types/backend.ts";

const adapter = resolveAdapter("pi");
const launchAdapter = {
  ...adapter,
  workerLaunch: null,
  interactiveArgv: () => ["pi", "--print", "π"],
  launchArgv: ["pi", "--print", "π"],
};
const opts: BackendSpawnOpts = { form: "tui", orchDir: orchDirAt("/orch"), project: "/project" };
const workerAdapter = {
  ...adapter,
  workerLaunch: { restrictedInteractiveArgv: () => ["worker", "--restricted"], restrictedArgvData: ["worker", "--restricted"], restrictedHeadlessCmd: () => [] },
  interactiveArgv: () => ["pi", "--print", "π"],
  launchArgv: ["pi", "--print", "π"],
};
const programOpts: BackendSpawnOpts = { ...opts, program: ["custom", "--flag"] };
const emptyOpts: BackendSpawnOpts = { ...opts, program: [] };
const requested = "Named Home";
printCalls([
  call("homeLabel", homeLabel, { kind: "space", id: "A π: B" }, undefined),
  call("homeLabel", homeLabel, { kind: "pack", id: "---" }, requested),
  call("launchProgram", launchProgram, launchAdapter, opts),
  call("launchProgram", launchProgram, workerAdapter, opts),
  call("launchProgram", launchProgram, launchAdapter, programOpts),
  call("launchProgram", launchProgram, { ...launchAdapter, interactiveArgv: () => [], launchArgv: [] }, opts),
  call("launchProgram", launchProgram, { ...launchAdapter, interactiveArgv: () => [], launchArgv: [] }, emptyOpts),
]);
