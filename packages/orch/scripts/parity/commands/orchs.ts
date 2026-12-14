import { call, printCalls } from "../calls.ts";
import { matchOrchs } from "../../../src/commands/orchs.ts";
import type { PeerOrch } from "../../../src/protocol/shapes/machine.ts";

const orchs: PeerOrch[] = [
  { id: "a1", name: "alpha", label: "lead", harness: "pi", space: null, host: "host-a", cwd: "/work/alpha", project: "/work/alpha" },
  { id: "b2", name: "beta", label: null, harness: "claude", space: "space", host: "host-b", cwd: "/work/beta", project: "/repos/beta" },
];

printCalls([
  call("matchOrchs", matchOrchs, orchs, "a1"),
  call("matchOrchs", matchOrchs, orchs, "alpha"),
  call("matchOrchs", matchOrchs, orchs, "lead"),
  call("matchOrchs", matchOrchs, orchs, "/work/beta"),
  call("matchOrchs", matchOrchs, orchs, "/repos/beta"),
  call("matchOrchs", matchOrchs, orchs, "beta"),
  call("matchOrchs", matchOrchs, orchs, "unknown"),
  call("matchOrchs", matchOrchs, [], ""),
  call("matchOrchs", matchOrchs, orchs, "βeta"),
]);
