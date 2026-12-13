#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { ensureHarness, insertAgent } from "../../../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { getAdapter } from "../../../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../../../src/host.ts";
import { checkProvenanceDepth } from "../../../../../src/daemon/server/doctor/provenance-depth.ts";
import { settingsFixtureValue } from "../../../../../test/helpers/settings.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: provenance-depth.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const adapter = getAdapter("pi");
if (adapter === undefined) throw new Error("missing pi adapter");
const host = { id: hostIdFrom("host-a"), name: "local", os: "linux" as const };
ensureHarness(directory, adapter.id, adapter.id, 1);
insertAgent(directory, { id: "root", harnessId: adapter.id, host, cwd: "/tmp", name: "root", createdAt: 1 });
insertAgent(directory, { id: "child", spawnedBy: "root", harnessId: adapter.id, host, cwd: "/tmp", name: "child", createdAt: 2 });
insertAgent(directory, { id: "grandchild", spawnedBy: "child", harnessId: adapter.id, host, cwd: "/tmp", name: "grandchild", createdAt: 3 });
const base: OrchSettings = settingsFixtureValue();
const limited = { ...base, fleet: { ...base.fleet, max_depth: 1 } };
const permissive = { ...base, fleet: { ...base.fleet, max_depth: 3 } };
printCalls([
  call("CheckProvenanceDepth", (settings: OrchSettings | null) => checkProvenanceDepth(directory, settings), null),
  call("CheckProvenanceDepth", (settings: OrchSettings | null) => checkProvenanceDepth(directory, settings), limited),
  call("CheckProvenanceDepth", (settings: OrchSettings | null) => checkProvenanceDepth(directory, settings), permissive),
]);
closeAllStores();
