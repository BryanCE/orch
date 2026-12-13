import { call, printCalls } from "../calls.ts";
import { formatPeerLines, toolResult } from "../../../src/agent/peers.ts";
import type { PeerSummary } from "../../../src/types/agent.ts";

const driven: PeerSummary = {
  key: "alpha", name: "Alpha", harness: "pi", space: "work", state: "working",
  drive: { kind: "leased", owner: "Orch", mine: true }, isSpawner: true,
  branch: "main", model: "provider/model", task: "ship it", lastText: "hello", cost: 1.5, updatedAt: "now",
};
const unleased: PeerSummary = {
  key: "βeta", space: null, state: "idle", drive: { kind: "unleased", owner: "unleased", mine: false },
  lastText: "", task: "", 
};

printCalls([
  call("formatPeerLines", formatPeerLines, []),
  call("formatPeerLines", formatPeerLines, [driven, unleased]),
  call("toolResult", toolResult, "hello"),
  call("toolResult", toolResult, ""),
]);
