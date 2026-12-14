import { call, printCalls } from "../../../calls.ts";
import { reapCandidates } from "../../../../../src/daemon/server/handlers/lease.ts";
import type { ReapCandidateInput } from "../../../../../src/types/command.ts";

const cases: ReapCandidateInput[][] = [
  [],
  [{ id: "a", name: "worker", harnessId: "pi", createdAt: 5, ownership: { kind: "leased", holder: "orch-1" }, processLive: true }],
  [{ id: "b", name: "idle", harnessId: "claude", createdAt: 6, ownership: { kind: "unleased", reason: "none" }, processLive: true }],
  [{ id: "c", name: "dead", harnessId: "codex", createdAt: 7, ownership: { kind: "unleased", reason: "holder-gone" }, processLive: false }],
  [
    { id: "d", name: "naïve-worker", harnessId: "pi", createdAt: 8, ownership: { kind: "unleased", reason: "none" }, processLive: false },
    { id: "e", name: "held-worker", harnessId: "claude", createdAt: 9, ownership: { kind: "leased", holder: "orch-2" }, processLive: false },
  ],
];

printCalls([
  ...cases.map((rows) => call("reapCandidates", reapCandidates, rows)),
]);
