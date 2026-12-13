#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { normalizeControlTarget } from "../../../src/control/normalize-target.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import { call, printCalls } from "../calls.ts";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: scripts/parity/control/normalize-target.ts <orch-dir>");
const dir: OrchDir = orchDirAt(resolve(arg));
ensureHarness(dir, "claude", "claude");
insertAgent(dir, { id: "agent-local", harnessId: "claude", host: hostIdentity(), cwd: "/tmp", name: "local", createdAt: 1 });
const calls = [
  call("normalizeControlTarget", normalizeControlTarget, dir, "agent-local"),
  call("normalizeControlTarget", normalizeControlTarget, dir, "local"),
  call("normalizeControlTarget", normalizeControlTarget, dir, "missing"),
  call("normalizeControlTarget", normalizeControlTarget, dir, ""),
  call("normalizeControlTarget", normalizeControlTarget, dir, "  "),
];
closeAllStores();
printCalls(calls);
