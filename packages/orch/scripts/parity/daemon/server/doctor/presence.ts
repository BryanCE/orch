#!/usr/bin/env bun
import { mkdirSync } from "node:fs";
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import {
  checkDeadAgents,
  checkMalformedPresenceRecords,
  checkUnscopedTasks,
} from "../../../../../src/daemon/server/doctor/presence.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: presence.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const now = Date.now();
const malformed = `${directory}/agents/not-an-agent`;
mkdirSync(malformed, { recursive: true });
const deadResult = await checkDeadAgents(directory);
try {
  printCalls([
    call("CheckMalformedPresenceRecords", checkMalformedPresenceRecords, directory),
    call("CheckUnscopedTasks", (at: number) => {
      const original = Date.now;
      Date.now = () => at;
      try { return checkUnscopedTasks(directory); } finally { Date.now = original; }
    }, now),
    { fn: "CheckDeadAgents", args: [now], result: deadResult },
  ]);
} finally {
  closeAllStores();
}
