#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdFrom } from "../../src/host.ts";
import { hostIdentity } from "../../src/hosts/identity.ts";
import { orchDirAt } from "../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../src/store/connection.ts";
import { ensureHarness, insertAgent } from "../../src/store/agent-rows.ts";
import { bindHostName, linkedHosts } from "../../src/store/host-rows.ts";
import { recordProcess } from "../../src/store/interval-rows.ts";
import {
  hereAgentIfAny, hereAgents, hereIsLive, hereOrNull, hostOfPlace, placeAgent, placeAgentIfAny,
  placeHere, placeLocation, placeProcess, processIsLiveNow, processLiveness, recordedProcessIsLive,
  agentLiveness, placedLiveness,
} from "../../src/process-place.ts";
import type { OrchDir } from "../../src/types/core.ts";
import type { HostIdentity } from "../../src/protocol/shapes/host.ts";
import { printCalls, type ParityCall } from "./calls.ts";

const HERE = hostIdentity();
const HOST_B: HostIdentity = { id: hostIdFrom("host-b"), name: "beta", os: "linux" };
const HOST_Z: HostIdentity = { id: hostIdFrom("host-z"), name: "zeta", os: "linux" };
const DEAD_PID = 2147483646;

async function records(dir: OrchDir, seed: boolean): Promise<ParityCall[]> {
  if (seed) {
    ensureHarness(dir, "claude", "claude");
    insertAgent(dir, { id: "agent-here", harnessId: "claude", host: HERE, cwd: "/work/here", name: "here", createdAt: 1 });
    insertAgent(dir, { id: "agent-b", harnessId: "claude", host: HOST_B, cwd: "/work/b", name: "b", createdAt: 2 });
    insertAgent(dir, { id: "agent-z", harnessId: "claude", host: HOST_Z, cwd: "/work/z", name: "z", createdAt: 3 });
    bindHostName(dir, "beta", HOST_B, 4);
    recordProcess(dir, placeHere(dir, "agent-here"), 5, { pid: DEAD_PID, startToken: null });
  }
  const calls: ParityCall[] = [];
  const attempt = async (fn: string, args: unknown[], run: () => unknown): Promise<void> => {
    try {
      const result = await run();
      calls.push({ fn, args, result: result === undefined ? null : result });
    } catch (error) {
      calls.push({ fn, args, result: { error: error instanceof Error ? error.message : String(error) } });
    }
  };
  const localProcess = { host: HERE.id, pid: DEAD_PID, startToken: null };
  const linkedProcess = { host: hostIdFrom("host-b"), pid: 77, startToken: "tok-b" };
  const unreachableProcess = { host: hostIdFrom("host-z"), pid: 78, startToken: null };
  const herePlace = placeAgent(dir, "agent-here");
  const linkedPlace = placeAgent(dir, "agent-b");
  const unreachablePlace = placeAgent(dir, "agent-z");
  const localPlace = placeProcess(dir, localProcess);

  await attempt("placeProcess", [localProcess], () => placeProcess(dir, localProcess));
  await attempt("placeProcess", [linkedProcess], () => placeProcess(dir, linkedProcess));
  await attempt("placeProcess", [unreachableProcess], () => placeProcess(dir, unreachableProcess));
  await attempt("processLiveness", [localProcess], () => processLiveness(dir, localProcess));
  await attempt("processLiveness", [linkedProcess], () => processLiveness(dir, linkedProcess));
  await attempt("processLiveness", [unreachableProcess], () => processLiveness(dir, unreachableProcess));
  await attempt("placeAgent", ["agent-here"], () => placeAgent(dir, "agent-here"));
  await attempt("placeAgent", ["agent-b"], () => placeAgent(dir, "agent-b"));
  await attempt("placeAgent", ["agent-z"], () => placeAgent(dir, "agent-z"));
  await attempt("placeAgent", ["agent-missing"], () => placeAgent(dir, "agent-missing"));
  await attempt("placeAgentIfAny", ["agent-missing"], () => placeAgentIfAny(dir, "agent-missing"));
  await attempt("placeAgentIfAny", ["agent-here"], () => placeAgentIfAny(dir, "agent-here"));
  await attempt("hereAgentIfAny", ["agent-here"], () => hereAgentIfAny(dir, "agent-here"));
  await attempt("hereAgentIfAny", ["agent-b"], () => hereAgentIfAny(dir, "agent-b"));
  await attempt("hereAgents", [["agent-here", "agent-b", "agent-missing"]], () => hereAgents(dir, ["agent-here", "agent-b", "agent-missing"]));
  await attempt("placeHere", ["agent-here"], () => placeHere(dir, "agent-here"));
  await attempt("placeHere", ["agent-b"], () => placeHere(dir, "agent-b"));
  await attempt("recordedProcessIsLive", ["agent-here"], () => recordedProcessIsLive(dir, "agent-here"));
  await attempt("recordedProcessIsLive", ["agent-b"], () => recordedProcessIsLive(dir, "agent-b"));
  await attempt("recordedProcessIsLive", ["agent-missing"], () => recordedProcessIsLive(dir, "agent-missing"));
  await attempt("hereIsLive", [placeHere(dir, "agent-here")], () => hereIsLive(dir, placeHere(dir, "agent-here")));
  await attempt("agentLiveness", [herePlace], () => agentLiveness(dir, herePlace));
  await attempt("agentLiveness", [linkedPlace], () => agentLiveness(dir, linkedPlace));
  await attempt("agentLiveness", [unreachablePlace], () => agentLiveness(dir, unreachablePlace));
  await attempt("placedLiveness", [herePlace, null], () => placedLiveness(dir, herePlace, undefined));
  await attempt("placedLiveness", [unreachablePlace, null], () => placedLiveness(dir, unreachablePlace, undefined));
  await attempt("hereOrNull", [herePlace], () => hereOrNull(herePlace));
  await attempt("hereOrNull", [linkedPlace], () => hereOrNull(linkedPlace));
  await attempt("hostOfPlace", [herePlace], () => hostOfPlace(herePlace));
  await attempt("hostOfPlace", [linkedPlace], () => hostOfPlace(linkedPlace));
  await attempt("placeLocation", ["agent-b", { host: HOST_B.id, cwd: "/work/b", since: 2 }], () => placeLocation("agent-b", { host: HOST_B.id, cwd: "/work/b", since: 2 }, linkedHosts(dir)));
  await attempt("processIsLiveNow", [localPlace], () => processIsLiveNow(localPlace));
  await attempt("processIsLiveNow", [placeProcess(dir, linkedProcess)], () => processIsLiveNow(placeProcess(dir, linkedProcess)));
  await attempt("processIsLiveNow", [placeProcess(dir, unreachableProcess)], () => processIsLiveNow(placeProcess(dir, unreachableProcess)));
  return calls;
}

const arg = process.argv[2];
if (arg === undefined) {
  console.error("usage: scripts/parity/process-place.ts <orch-dir> [--read-only]");
  process.exit(1);
}
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  await records(dir, true);
} else {
  if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
}
const calls = await records(dir, false);
closeAllStores();
printCalls(calls);
