import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import {
  closeOutboxForDeadTargets,
  endDeadAgents,
  loadPresence,
  malformedPresenceDirs,
  presenceDir,
  presenceEntry,
  presenceRootFault,
  reapDeadAgentRecords,
  runIsSettled,
  spawnedRecords,
} from "../../../src/presence/store.ts";

// The Go test seeds a presence root with one malformed directory and opens the same store after this script
// returns. Every call here only reads: the reapers that remove files are tested in Go against their own temp dirs.
const root = process.argv[2];
if (root === undefined) throw new Error("expected a temporary root argument");
const orchDir = orchDirAt(root);
const calls = [
  call("presenceDir", presenceDir, orchDir),
  call("presenceRootFault", presenceRootFault, orchDir),
  call("malformedPresenceDirs", malformedPresenceDirs, orchDir),
  call("spawnedRecords", (dir: typeof orchDir) => Object.fromEntries(spawnedRecords(dir)), orchDir),
  call("loadPresence", (dir: typeof orchDir) => Object.fromEntries(loadPresence(dir)), orchDir),
  call("presenceEntry", presenceEntry, orchDir, "not-an-agent"),
  call("endDeadAgents", endDeadAgents, orchDir, 1000),
  call("reapDeadAgentRecords", reapDeadAgentRecords, orchDir, 60000, 1000),
  call("closeOutboxForDeadTargets", closeOutboxForDeadTargets, orchDir),
  call("runIsSettled", runIsSettled, orchDir, "dispatch-parity"),
];
printCalls(calls);
