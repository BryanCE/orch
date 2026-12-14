#!/usr/bin/env bun
/** Records lock ownership using this process and an isolated runtime directory. */
import { acquireDaemonLock, releaseDaemonLock } from "../../../../src/daemon/server/ownership.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import { call, printCalls } from "../../calls.ts";
import { resolve } from "node:path";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: bun <parity script> <temporary orch directory>");
const orchDir: OrchDir = orchDirAt(resolve(arg));

printCalls([
  call("acquireDaemonLock", () => acquireDaemonLock(orchDir, () => false)),
  call("acquireDaemonLock", () => acquireDaemonLock(orchDir, () => false)),
  call("releaseDaemonLock", () => releaseDaemonLock(orchDir)),
]);
