import { call, printCalls } from "../calls.ts";
import {
  appendOutcome,
  appendScore,
  appendStatusHistory,
  ensurePresenceAgentDir,
  flushPresenceHistory,
  presenceAgentDir,
  presenceRoot,
  reportHistoryFailures,
  writeResult,
} from "../../../src/presence/history.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { PresenceRecord } from "../../../src/types/presence.ts";

const root = process.argv[2];
if (root === undefined) throw new Error("expected a temporary root argument");
const orchDir = orchDirAt(root);
const record: PresenceRecord = { status: "working", text: "parity" };
const calls = [
  call("presenceRoot", presenceRoot, orchDir),
  call("presenceAgentDir", presenceAgentDir, "agent", orchDir),
  call("ensurePresenceAgentDir", ensurePresenceAgentDir, "agent", orchDir),
  call("reportHistoryFailures", reportHistoryFailures, () => undefined),
  call("writeResult", writeResult, "agent", orchDir, record),
  call("appendOutcome", appendOutcome, "agent", orchDir, record),
  call("appendStatusHistory", appendStatusHistory, "agent", orchDir, record),
  call("appendScore", appendScore, "agent", orchDir, record),
  call("flushPresenceHistory", flushPresenceHistory),
];
printCalls(calls);
