#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../calls.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { recordControlOutcome } from "../../../../src/daemon/server/control-outcomes.ts";
import { closeAllStores } from "../../../../src/store/connection.ts";
import type { ControlOutcomeReport } from "../../../../src/types/agent.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: control-outcomes.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const report: ControlOutcomeReport = {
  id: "control-a",
  key: "agent-a",
  command: "model",
  requested: { model: "provider/model" },
  applied: { model: "provider/model" },
};
const recorded = call("RecordControlOutcome", (value: ControlOutcomeReport) => {
  recordControlOutcome(directory, value);
  return null;
}, report);
closeAllStores();
printCalls([recorded]);
