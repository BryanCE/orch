#!/usr/bin/env bun
import { mkdirSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { ensureHarness, insertAgent } from "../../../../../src/store/agent-rows.ts";
import { hereAgentIfAny } from "../../../../../src/process-place.ts";
import { recordProcess } from "../../../../../src/store/interval-rows.ts";
import { mergeAgentStatus } from "../../../../../src/store/status-rows.ts";
import { hostIdentity } from "../../../../../src/hosts/identity.ts";
import { processStartToken } from "../../../../../src/process-identity.ts";
import { computeCodeHash } from "../../../../../src/daemon/client/process.ts";
import { checkExtensionStaleness } from "../../../../../src/daemon/server/doctor/extensions.ts";
import type { OrchDir } from "../../../../../src/types/core.ts";

const directory = process.argv[2];
if (directory === undefined) throw new Error("usage: extensions.ts <orch-dir>");
const root = resolve(directory);
const orchDir = orchDirAt(root);
const matchingBundle = join(root, "matching-bundle.js");
writeFileSync(matchingBundle, "matching bundle");
const missingBundle = join(root, "missing-bundle.js");
const badRoot = join(root, "bad-root");
mkdirSync(badRoot, { recursive: true });
writeFileSync(join(badRoot, "agents"), "not a directory");
const packageRoot = process.cwd();
ensureHarness(orchDir, "pi", "pi", 1);
insertAgent(orchDir, { id: "extension-agent", harnessId: "pi", host: hostIdentity(), cwd: process.cwd(), name: "extension-agent", createdAt: 1 });
const agent = hereAgentIfAny(orchDir, "extension-agent");
if (agent === null) throw new Error("extension-agent does not run here");
const startToken = processStartToken(process.pid);
if (startToken === undefined) throw new Error(`no start token for pid ${process.pid}`);
recordProcess(orchDir, agent, 2, { pid: process.pid, startToken });
mergeAgentStatus(orchDir, "extension-agent", undefined, { state: "working", extensionHash: "stale-hash" }, 3);
const calls = [
  call("CheckExtensionStaleness", (dir: OrchDir, bundlePath: string, _packageRoot: string) => checkExtensionStaleness(dir, bundlePath), orchDir, matchingBundle, packageRoot),
  call("CheckExtensionStaleness", (dir: OrchDir, bundlePath: string, _packageRoot: string) => checkExtensionStaleness(dir, bundlePath), orchDir, missingBundle, packageRoot),
  call("CheckExtensionStaleness", (dir: OrchDir, bundlePath: string, _packageRoot: string) => checkExtensionStaleness(dir, bundlePath), orchDirAt(badRoot), matchingBundle, packageRoot),
];
const matchingHash = computeCodeHash(matchingBundle);
mergeAgentStatus(orchDir, "extension-agent", undefined, { state: "working", extensionHash: matchingHash }, 4);
calls.push(call("CheckExtensionStaleness", (dir: OrchDir, bundlePath: string, _packageRoot: string) => checkExtensionStaleness(dir, bundlePath), orchDir, matchingBundle, packageRoot));
printCalls(calls);
closeAllStores();
