import { machineFromProcess } from "../src/machine.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { getOrCreateSessionAgent } from "../src/store/agent-rows.ts";
import { placeSession } from "../src/store/session-placement.ts";
import { agentView } from "../src/store/agent-view.ts";
import { endpointPaths } from "../src/daemon/client/wire.ts";
import { sessionClaim } from "../src/daemon/client/registration.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { seedSpace } from "./helpers/space.ts";
import { sql } from "drizzle-orm";

import { row } from "./helpers/rows.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
/**
 * `hello` is also where the ENVIRONMENT is recorded in full — harness, plexer,
 * directory, space, OS side. It is NOT filled in later or inferred at use,
 * because it is what dictates everything that agent can do.
 *
 * A16/E17 put the plexer on its own satellite and the OS side on `hosts`. This
 * is about WHEN they are written: registration, once, from what the caller states.
 */

const dirs: OrchDir[] = [];

beforeEach(() => {
  isolateOrchEnv();
});

afterEach(() => {
  closeAllStores();
  restoreOrchEnv();
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function storeDir(): OrchDir {
  const directory = tempOrchDir("orch-hello-env-");
  dirs.push(directory);
  const db = orm(directory);
  db.run(sql`INSERT INTO harnesses (id, name) VALUES ('claude', 'claude') ON CONFLICT DO NOTHING`);
  db.run(sql`INSERT INTO plexers (id, name) VALUES ('herdr', 'herdr') ON CONFLICT DO NOTHING`);
  return directory;
}

function register(directory: OrchDir, extra: { space?: string | null; plexerId?: string | null; handle?: string | null; now?: number } = {}) {
  const input = {
    pid: 4242, startToken: "tok", sessionToken: "sess-1", harnessId: "claude",
    // A session on this host: only a session placed here gets a plexer and a handle here.
    cwd: "/w", label: "claude session", host: TEST_HOST,
    plexerId: extra.plexerId ?? null, plexerVersion: extra.plexerId ? "1.0" : null,
    handle: extra.handle ?? null, space: extra.space ?? null, now: extra.now ?? 1,
  };
  const identity = getOrCreateSessionAgent(directory, input);
  placeSession(TEST_HERE, directory, identity.id, input);
  return identity;
}

describe("hello records the environment in full", () => {
  test("the plexer the caller registered in is on the agent, not only on the host", () => {
    const directory = storeDir();
    const session = register(directory, { plexerId: "herdr" });

    // host_plexers says "herdr is installed on this machine" (E17). It does not
    // say where THIS agent is, and B9 is about the agent's own environment.
    expect(agentView(directory, session.id)?.environment.plexer).toBe("herdr");
  });

  // Bug 7: with no handle on the driving session, a spawn had to sniff the
  // plexer for where the caller sat, and a `--tab` landed in the workspace the
  // human happened to have focused. The place is recorded at hello, like the
  // plexer, and a spawn reads it from the store.
  test("the place the caller occupies in its plexer is recorded at hello", () => {
    const directory = storeDir();
    const session = register(directory, { plexerId: "herdr", handle: "wF:p1" });

    expect(agentView(directory, session.id)?.environment.handle).toBe("wF:p1");
  });

  test("a session that moved to another place re-registers with the new one, and one row stays open", () => {
    const directory = storeDir();
    const first = register(directory, { plexerId: "herdr", handle: "wF:p1" });
    const second = register(directory, { plexerId: "herdr", handle: "wF:p4", now: 2 });

    expect(second.id).toBe(first.id);
    expect(agentView(directory, first.id)?.environment.handle).toBe("wF:p4");
    const open = row(orm(directory), sql`SELECT COUNT(*) AS n FROM agent_handles WHERE agent_id = ${first.id} AND until IS NULL`);
    expect(open).toEqual({ n: 1 });
  });

  test("the space the caller registered in is recorded at hello, not inferred later", () => {
    const directory = storeDir();
    seedSpace(directory, "server");
    const session = register(directory, { space: "server" });

    expect(agentView(directory, session.id)?.environment.space).toBe("server");
  });

  test("a session in no space and no plexer records neither, and that is an answer", () => {
    const directory = storeDir();
    const session = register(directory);

    // A7: a space is optional. A capless environment is one with no shortcut,
    // not one orch cannot talk to — absence is the answer, never "local".
    expect(agentView(directory, session.id)?.environment.space).toBeNull();
    expect(agentView(directory, session.id)?.environment.plexer).toBeNull();
  });

  test("re-registering the same session does not re-root or re-place it", () => {
    const directory = storeDir();
    seedSpace(directory, "server");
    const first = register(directory, { space: "server", plexerId: "herdr" });
    const second = register(directory, { space: "server", plexerId: "herdr" });

    expect(second.id).toBe(first.id);
    const view = agentView(directory, first.id)!;
    expect(view.environment.plexer).toBe("herdr");
    expect(view.environment.space).toBe("server");
    // One open interval per axis: a second hello must not open a second row.
    const open = row(orm(directory), sql`SELECT COUNT(*) AS n FROM agent_spaces WHERE agent_id = ${first.id} AND until IS NULL`);
    expect(open).toEqual({ n: 1 });
  });

  test("the claim carries every environment fact hello has to record", () => {
    const directory = storeDir();
    process.env.ORCH_DIR = directory;
    process.env.ORCH_SPACE = "server";
    const token = endpointPaths(directory, (name) => process.env[name]).token;
    mkdirSync(dirname(token), { recursive: true });
    writeFileSync(token, "test-token", { mode: 0o600 });

    // The daemon cannot read the caller's environment: it runs in its own process.
    // Every fact only the caller knows travels in the claim, the plexer markers raw;
    // orchd detects the plexer from them.
    const claim = sessionClaim(machineFromProcess(), directory);
    for (const field of ["harness", "cwd", "space", "plexerEnv"]) {
      expect(Object.keys(claim)).toContain(field);
    }
    expect(claim.space).toBe("server");
    expect(claim.cwd).toBe(process.cwd());
  });
});
