#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { listQueued, cancelQueued, editQueued, takeOnQueued, reapQueued, intakeQueued } from "../../../../../src/daemon/server/handlers/queue.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: queue.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
printCalls([
  call("ListQueued", listQueued, directory, { history: false }),
  call("CancelQueued", cancelQueued, directory, { target: "unknown", by: "actor" }),
  call("EditQueued", editQueued, directory, { target: "unknown", by: "actor", text: "edited" }),
  call("TakeOnQueued", takeOnQueued, directory, { target: "unknown", taker: "actor" }),
  call("ReapQueued", reapQueued, directory, { target: "unknown", by: "actor" }),
  call("IntakeQueued", intakeQueued, directory, { by: "actor", close: false }),
]);
closeAllStores();
