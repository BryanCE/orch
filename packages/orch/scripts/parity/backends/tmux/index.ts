import { call, printCalls } from "../../calls.ts";
import { TmuxBackend, tmuxBackend } from "../../../../src/backends/tmux/index.ts";
import type { CreateHomeRequest, HomeSubject } from "../../../../src/types/backend.ts";

// A backend whose home commands answer `reply`, or throw `failure` when it is set. Every argv it is asked to run goes into `argv`.
function backendWith(reply: string, failure: string | null, argv: string[][]): TmuxBackend {
  return new TmuxBackend({
    homeExec: (args) => {
      argv.push(args);
      if (failure !== null) throw new Error(failure);
      return reply;
    },
  });
}

function createHome(reply: string, failure: string | null, subject: HomeSubject, request: CreateHomeRequest) {
  const argv: string[][] = [];
  const home = backendWith(reply, failure, argv).spaceHome.create(subject, request);
  return { home, argv };
}

function listHomes(reply: string, failure: string | null) {
  const argv: string[][] = [];
  const homes = backendWith(reply, failure, argv).spaceHome.list();
  return { homes, argv };
}

function renameHome(failure: string | null, coordinate: string, label: string) {
  const argv: string[][] = [];
  backendWith("", failure, argv).spaceHome.rename(coordinate, label);
  return { argv };
}

function closeHome(failure: string | null, coordinate: string) {
  const argv: string[][] = [];
  backendWith("", failure, argv).spaceHome.close(coordinate);
  return { argv };
}

function focusHome(failure: string | null, coordinate: string) {
  const argv: string[][] = [];
  backendWith("", failure, argv).spaceHome.focus(coordinate);
  return { argv };
}

const space: HomeSubject = { kind: "space", id: "Alpha Team" };
const cwd = "/work/project";

const calls = [
  call("tmuxBackend.id", () => tmuxBackend.id),
  call("tmuxBackend.offers", () => tmuxBackend.offers),
  call("tmuxBackend.install", () => tmuxBackend.install),
  call("createHome", createHome, "orch-space-alpha-team\t@3\t%4\n", null, space, { cwd }),
  call("createHome", createHome, "orch-pack-ops-lab\t@7\t%9", null, { kind: "pack", id: "Ops/Lab!" }, { cwd, label: "Ops Room" }),
  call("createHome", createHome, "orch-space-alpha-team\t@3\t%4", null, space, { cwd, label: "" }),
  call("createHome", createHome, "orch-space-space\t@1\t%2", null, { kind: "space", id: "***" }, { cwd, label: null }),
  call("createHome", createHome, "orch-space-space\t@1\t%2", null, { kind: "space", id: "模型" }, { cwd }),
  call("createHome", createHome, "x\t@1\t%2", null, { kind: "space", id: "" }, { cwd, env: { ALPHA: "1", ZED: "2" } }),
  call("createHome", createHome, "", null, space, { cwd }),
  call("createHome", createHome, "only-session\t@1\t", null, space, { cwd }),
  call("createHome", createHome, "", "no server running on /work/tmux", space, { cwd }),
  call("listHomes", listHomes, "alpha\n\nbeta\n", null),
  call("listHomes", listHomes, "", null),
  call("listHomes", listHomes, "", "no server running on /work/tmux"),
  call("listHomes", listHomes, "", "error connecting to /work/tmux.sock"),
  call("listHomes", listHomes, "", "permission denied"),
  call("renameHome", renameHome, null, "orch-space-alpha", "Ops Room"),
  call("renameHome", renameHome, "can't find session: gone", "gone", "Ops Room"),
  call("closeHome", closeHome, null, "orch-space-alpha"),
  call("focusHome", focusHome, null, "orch-space-alpha"),
  call("focusHome", focusHome, "can't find session: gone", "gone"),
];

printCalls(calls);
