import * as fs from "node:fs";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { selfIdentityOf, spaceOfAgent } from "../src/identity/self.ts";
import { databasePath } from "../src/store/connection.ts";
import { callerCredential } from "../src/identity/credential.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE } from "./helpers/host.ts";
beforeEach(() => isolateOrchEnv());
afterEach(() => restoreOrchEnv());

const directories: OrchDir[] = [];
afterEach(() => { while (directories.length) removeTempDir(directories.pop()!); });

describe("selfIdentityOf", () => {
  test("returns the launch id without touching the store", () => {
    const id = mintAgentId();
    process.env[LAUNCH_ENV] = id;

    const orchDir: OrchDir = tempOrchDir("orch-identity-self-");
    directories.push(orchDir);
    expect(selfIdentityOf(TEST_HERE, orchDir, callerCredential((name: string) => process.env[name]))).toEqual({ id });
  });
});

describe("spaceOfAgent", () => {
  test("does not turn a failed store read into an unscoped answer", () => {
    const orchDir = tempOrchDir("orch-space-read-");
    directories.push(orchDir);
    fs.writeFileSync(databasePath(orchDir), "not a sqlite database");

    expect(() => spaceOfAgent(orchDir, "agent-id")).toThrow();
  });
});
