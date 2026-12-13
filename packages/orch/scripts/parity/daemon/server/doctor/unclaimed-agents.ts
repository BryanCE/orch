#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { claimAgent, ensureHarness, insertAgent } from "../../../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { getAdapter } from "../../../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../../../src/host.ts";
import { checkUnclaimedAgents } from "../../../../../src/daemon/server/doctor/unclaimed-agents.ts";
import { settingsFixtureValue } from "../../../../../test/helpers/settings.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: unclaimed-agents.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const adapter = getAdapter("pi");
if (adapter === undefined) throw new Error("missing pi adapter");
const host = { id: hostIdFrom("host-a"), name: "local", os: "linux" as const };
ensureHarness(directory, adapter.id, adapter.id, 1);
insertAgent(directory, { id: "old", harnessId: adapter.id, host, cwd: "/tmp", name: "old", createdAt: 1 });
insertAgent(directory, { id: "recent", harnessId: adapter.id, host, cwd: "/tmp", name: "recent", createdAt: 150000 });
insertAgent(directory, { id: "claimed", harnessId: adapter.id, host, cwd: "/tmp", name: "claimed", createdAt: 1 });
claimAgent(directory, "claimed", "session", 2);
const base: OrchSettings = settingsFixtureValue();
const configured = { ...base, doctor: { ...base.doctor, unclaimed_after_ms: 60000 } };
printCalls([
  call("CheckUnclaimedAgents", (settings: OrchSettings | null, now: number) => checkUnclaimedAgents(directory, settings, now), null, 200000),
  call("CheckUnclaimedAgents", (settings: OrchSettings | null, now: number) => checkUnclaimedAgents(directory, settings, now), configured, 200000),
  call("CheckUnclaimedAgents", (settings: OrchSettings | null, now: number) => checkUnclaimedAgents(directory, settings, now), configured, 180000),
]);
closeAllStores();
