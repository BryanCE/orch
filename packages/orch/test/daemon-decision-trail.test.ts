import { placeHere } from "../src/process-place.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { acquireLease } from "../src/store/lease-rows.ts";
import { ensureHarness, insertAgent } from "../src/store/agent-rows.ts";
import { governWrite, deliverWrite } from "../src/daemon/server/handlers/write.ts";
import { LOG_RECORD } from "../src/protocol/shapes/log.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { UNBRIDGED_ADAPTER, seedAgent, seedLiveProcess, seedProcessInstance } from "./helpers/agent.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { LogRecord } from "../src/protocol/shapes/log.ts";
import { testServices } from "./helpers/services.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
const previousLogLevel = process.env.ORCH_LOG_LEVEL;
const previousOrchDir = process.env.ORCH_DIR;

afterEach(() => {
  if (previousLogLevel === undefined) delete process.env.ORCH_LOG_LEVEL;
  else process.env.ORCH_LOG_LEVEL = previousLogLevel;
  if (previousOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = previousOrchDir;
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function fixture(): OrchDir {
  const directory = tempOrchDir("orch-decision-trail-");
  dirs.push(directory);
  process.env.ORCH_LOG_LEVEL = "debug";
  process.env.ORCH_DIR = directory;
  ensureHarness(directory, "pi", "Pi");
  return directory;
}

function agent(directory: OrchDir, id: string): void {
  insertAgent(directory, { host: TEST_HOST, id, spawnedBy: null, harnessId: "pi", cwd: "/repo", name: id, createdAt: 1 });
}

function daemonState(directory: OrchDir) {
  return idleDaemonState(testServices({ orchDir: directory, settings: {}, proc: "orchd" }), directory);
}

function records(directory: OrchDir): LogRecord[] {
  const lines = readFileSync(join(directory, "orch.log"), "utf8").trim().split("\n");
  return lines.map((line) => {
    const parsed: unknown = JSON.parse(line);
    const record = LOG_RECORD.safeParse(parsed);
    expect(record.success).toBe(true);
    if (!record.success) throw new Error("invalid log record");
    return record.data;
  });
}

describe("daemon decision trail", () => {
  test("records a lease refused against a live holder", () => {
    const directory = fixture();
    agent(directory, "target");
    agent(directory, "live-holder");
    acquireLease(directory, "target", "live-holder", 2);
    seedProcessInstance(directory, "live-holder", 2);

    expect(() => governWrite(daemonState(directory), "target", { actor: "caller" })).toThrow(/leased by/);

    const [record] = records(directory);
    if (record === undefined) throw new Error("missing lease refusal record");
    expect(Number.isFinite(record.at)).toBe(true);
    expect(record).toEqual({
      proc: "orchd",
      pid: process.pid,
      at: record.at,
      level: "debug",
      event: "lease.refused",
      agentId: "target",
      // `steal` is on the record because a refusal must say whether the caller
      // even asked to take the holding: a refusal to a caller who never asked and
      // a refusal to one who did are different decisions to read back later.
      fields: { target: "target", holderId: "live-holder", holderAlive: true, steal: false },
    });
  });

  test("records a lease allowed over a dead holder", () => {
    const directory = fixture();
    agent(directory, "target");
    agent(directory, "dead-holder");
    acquireLease(directory, "target", "dead-holder", 2);

    expect(() => governWrite(daemonState(directory), "target", { actor: "caller" })).not.toThrow();

    const [record] = records(directory);
    if (record === undefined) throw new Error("missing lease grant record");
    expect(Number.isFinite(record.at)).toBe(true);
    expect(record).toEqual({
      proc: "orchd",
      pid: process.pid,
      at: record.at,
      level: "debug",
      event: "lease.allowed",
      agentId: "target",
      fields: { target: "target", holderId: "dead-holder", holderAlive: false },
    });
  });

  test("records a not-placed boundary answer with its reason", async () => {
    const directory = fixture();
    // A bare minted id: an agent with no pane is not a different KIND of
    // identity, it is the same identity with one environment axis absent (A1).
    // It has a spawner: a raw session's channel is its event stream, not a boundary.
    const target = mintAgentId();
    agent(directory, "orch1");
    seedAgent(target, { adapter: UNBRIDGED_ADAPTER, spawnedBy: "orch1" }, directory);
    seedLiveProcess(directory, target);

    // Await the promise itself rather than `.resolves`: the linter does not see
    // matcher chains as Thenable, and awaiting the call is the same assertion.
    // A boundary answer is terminal: it is a reply to a human, and no bridge
    // will ever append a marker for it, so it settles on the write (L7).
    writeSettingsFixture(directory);
    expect(await deliverWrite(daemonState(directory), placeHere(TEST_HERE, directory, target), { action: "message", from: "orch1", sender: "orch1", text: "hello" }, "dispatch-1")).toBe("acked");

    const trail = records(directory);
    const record = trail.find((candidate) => candidate.event === "boundary.answer");
    if (record === undefined) throw new Error("missing boundary answer record");
    expect(Number.isFinite(record.at)).toBe(true);
    expect(record).toEqual({
      proc: "orchd",
      pid: process.pid,
      at: record.at,
      level: "debug",
      event: "boundary.answer",
      correlationId: "dispatch-1",
      agentId: target,
      fields: { target, reason: "not-placed" },
    });
    const refusal = trail.find((candidate) => candidate.event === "dispatch.refused");
    if (refusal === undefined) throw new Error("missing dispatch refusal record");
    expect(refusal.level).toBe("warn");
    expect(refusal.correlationId).toBe("dispatch-1");
    expect(refusal.fields).toEqual({ target, reason: "not-placed", text: `${target} is placed nowhere; message does not apply.` });
  });
});
