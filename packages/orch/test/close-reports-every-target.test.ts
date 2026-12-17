import { placeHere } from "../src/process-place.ts";
import type { OrchDir } from "../src/types/core.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { cmdClose } from "../src/commands/lifecycle/close.ts";
import { PRESENCE_SCHEMA } from "../src/presence/schema.ts";
import { spawnedRecords } from "../src/presence/store.ts";
import { orm } from "../src/store/connection.ts";
import { isRecord } from "../src/util.ts";
import { answering } from "./helpers/answering.ts";
import { FakePanedBackend, fakePane, withRegisteredBackendAsync } from "./helpers/backend.ts";
import { seedSpace } from "./helpers/space.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { seedAgent, seedOperator } from "./helpers/agent.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { endProcess } from "../src/store/interval-rows.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import { captureCommand } from "./helpers/stdout.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { TEST_HERE } from "./helpers/host.ts";

/**
 * `orch close --all` left rows it had just failed to
 * close, said so only in prose, and exited success:
 *
 *     Could not close w7:p2B; process or pane remains registered.
 *
 * Multi-target commands: a multi-target command
 * records `outcome: "done" | "error"` PER TARGET plus the real error text. A
 * caller parsing `--json` could not see any of this — the payload carried only
 * the successes — so a script could not tell a full sweep from a half one.
 *
 * The second half of the bug was U1's: the rows that "failed" had panes the
 * plexer no longer had, so orch asked a dead handle to close, took the throw as
 * a failure, and kept a row alive that nothing could ever close.
 */

const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];
const oldDir: OrchDir | undefined = process.env.ORCH_DIR === undefined ? undefined : orchDirAt(process.env.ORCH_DIR);
const oldKey = process.env[LAUNCH_ENV];
const SETTINGS = {
  enabled: { adapters: ["pi"], backends: ["headless"] },
  defaults: { adapter: "pi", backend: "headless" },
};

let operator = "";

afterEach(async () => {
  restoreOrchEnv();
  while (servers.length) await servers.pop()!.close();
  if (oldDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldDir;
  if (oldKey === undefined) delete process.env[LAUNCH_ENV]; else process.env[LAUNCH_ENV] = oldKey;
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-close-report-");
  dirs.push(dir);
  writeSettingsFixture(dir, SETTINGS);
  // The runner is the operator, and `close --all` sweeps only what it owns (Rule 19).
  isolateOrchEnv();
  process.env.ORCH_DIR = dir;
  delete process.env[LAUNCH_ENV];
  orm(dir);
  operator = seedOperator(dir);
  seedSpace(dir, "space00001");
  return dir;
}

/** `orch close --all --json` in-process against `backend`, its writes served by orchd on `dir`. */
async function closeAll(dir: OrchDir, backend: FakePanedBackend): Promise<Record<string, unknown>> {
  const services = await servedServices({ orchDir: dir, settings: SETTINGS }, servers);
  const { text, payload } = await captureCommand(() => withRegisteredBackendAsync(backend, () => cmdClose(services, ["--all", "--json"])));
  if (Object.keys(payload).length === 0) throw new Error(`expected a JSON object, got ${text}`);
  return payload;
}

/** An agent whose process already ended, so close has only its pane and row to settle. */
function seedAgentWithStatus(dir: OrchDir, key: string, handle: string): void {
  seedAgent(key, { adapter: "pi", backend: "headless", space: "space00001", handle, owner: operator }, dir);
  endProcess(dir, placeHere(TEST_HERE, dir, key), Date.now());
  const agentDir = join(dir, "agents", key);
  mkdirSync(agentDir, { recursive: true });
  writeFileSync(join(agentDir, "status.json"), JSON.stringify({
    schema: PRESENCE_SCHEMA, key, agent: "pi", state: "working",
  }));
}

describe("close reports an outcome for every target it was given (U2)", () => {
  test("--json carries a per-target outcome, not just the successes", async () => {
    const dir = fixture();
    seedAgentWithStatus(dir, "closeagt01", "w7:p2A");
    seedAgentWithStatus(dir, "closeagt02", "w7:p2B");
    const backend = new FakePanedBackend({ id: "headless", panes: [fakePane("w7:p2A"), fakePane("w7:p2B")] });

    const payload = await closeAll(dir, backend);

    const results = payload.results;
    expect(Array.isArray(results)).toBe(true);
    // Every target it was handed appears, each saying what happened to it -
    // that is the whole difference between a full sweep and a half one.
    const outcomes = Array.isArray(results)
      ? results.flatMap((row): { target: string; outcome: string }[] =>
        isRecord(row) && typeof row.target === "string" && typeof row.outcome === "string"
          ? [{ target: row.target, outcome: row.outcome }]
          : [])
      : [];
    expect(outcomes.map((row) => row.outcome)).toEqual(["done", "done"]);
    expect(outcomes.map((row) => row.target).sort()).toEqual(["closeagt01", "closeagt02"]);
  });

  test("a failed target reports outcome error WITH the real error text", async () => {
    const dir = fixture();
    seedAgentWithStatus(dir, "stuckagt01", "w7:p2C");
    // A plexer that lists the pane and refuses to close it: the close is asked
    // for, fails, and the row survives - exactly the reported case.
    const backend = new FakePanedBackend({ id: "headless", panes: [fakePane("w7:p2C")] });
    backend.placement.close = answering((): never => { throw new Error("herdr refused: pane is busy"); });

    const payload = await closeAll(dir, backend);

    const results: unknown[] = Array.isArray(payload.results) ? payload.results : [];
    const first: unknown = results[0];
    expect(isRecord(first) && first.outcome).toBe("error");
    // Prose outside the JSON payload is not something a caller can act on. The
    // reason travels with the outcome.
    expect(isRecord(first) && typeof first.error === "string" && first.error).toContain("herdr refused: pane is busy");
    expect(spawnedRecords(dir).has("stuckagt01")).toBe(true);
  });

  test("a pane the plexer no longer has is CLOSED, not failed", async () => {
    const dir = fixture();
    seedAgentWithStatus(dir, "goneagt001", "w7:p2D");
    // U1's root cause reaching close: the recorded handle names no pane. There
    // is nothing to close, so asking the plexer to close it and calling the
    // throw a failure leaves a row nothing can ever close.
    const backend = new FakePanedBackend({ id: "headless", panes: [] });

    const payload = await closeAll(dir, backend);

    const results: unknown[] = Array.isArray(payload.results) ? payload.results : [];
    expect(results.map((row: unknown) => (isRecord(row) ? row.outcome : null))).toEqual(["done"]);
    expect(spawnedRecords(dir).has("goneagt001")).toBe(false);
  });

  test("the exit code still reflects whether every target closed", async () => {
    const dir = fixture();
    seedAgentWithStatus(dir, "closeagt01", "w7:p2A");
    const backend = new FakePanedBackend({ id: "headless", panes: [fakePane("w7:p2A")] });

    const payload = await closeAll(dir, backend);

    expect(payload).toMatchObject({ requested: 1, ok: 1 });
  });
});
