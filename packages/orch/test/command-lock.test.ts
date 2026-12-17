import { afterEach, describe, expect, test } from "bun:test";
import { lockCommand, unlockCommand, type LockRequest } from "../src/daemon/server/handlers/command-lock.ts";
import { releaseDeadHolders } from "../src/daemon/server/command-lock-holders.ts";
import { acceptStatusReport } from "../src/daemon/server/status-report.ts";
import { processStartToken } from "../src/process-identity.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { selectAgentStatus } from "../src/store/status-rows.ts";
import { selectCommandLocks, takeCommandLocks } from "../src/store/command-lock-rows.ts";
import { seedAgent, seedOrch } from "./helpers/agent.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { Role } from "../src/types/policy.ts";
import type { ResultOf } from "../src/protocol/methods.ts";
import { hosted } from "./helpers/host.ts";
import { TEST_HERE } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
const DENIED: Role[] = ["slave"];
const EVERY_AGENT: Role[] = ["orch", "slave"];
const SETTINGS = { locked_commands: { commands: ["bun test"], applies_to: EVERY_AGENT }, timeouts: { lock_wait_ms: 180_000 } };
const LIVE = hosted(process.pid, processStartToken(process.pid) ?? null);

afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-command-lock-");
  dirs.push(dir);
  return dir;
}

function request(command: string, pid: number, startToken: string | null = "caller", held: string[] = []): LockRequest {
  return { command, cwd: "/repo", process: hosted(pid, startToken), agent: null, held, waitingSince: Date.now(), hold: false, now: () => Date.now() };
}

function lock(dir: OrchDir, params: LockRequest, events: NotifyEvent[] = []): Promise<ResultOf<"command-lock">> {
  return lockCommand(TEST_HERE, dir, SETTINGS, params, (event) => events.push(event));
}

/** A working agent whose next locked command waits on the live runner's lock. */
async function waitingAgent(dir: OrchDir): Promise<string> {
  const agent = mintAgentId();
  seedAgent(agent, { name: "waiter" }, dir);
  await acceptStatusReport(TEST_HERE, dir, agent, { state: "working" }, () => undefined, Date.now());
  await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
  return agent;
}

describe("command-lock", () => {
  test("a free pattern runs and holds the lock until unlock", async () => {
    const dir = tempDir();
    expect(await lock(dir, request("bun test a.ts", LIVE.pid, LIVE.startToken))).toEqual({ verdict: "run", patterns: ["bun test"] });
    expect(selectCommandLocks(dir, ["bun test"])).toHaveLength(1);
    unlockCommand(dir, LIVE);
    expect(selectCommandLocks(dir, ["bun test"])).toHaveLength(0);
  });

  test("a second process waits while a live process holds the pattern", async () => {
    const dir = tempDir();
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    expect(await lock(dir, request("cd x && bun test", 2))).toMatchObject({ verdict: "wait", pattern: "bun test", holder: `pid ${LIVE.pid}` });
  });

  test("a lock whose holder is gone is replaced", async () => {
    const dir = tempDir();
    takeCommandLocks(dir, [{ pattern: "bun test", hostId: LIVE.host, pid: 999_999, startToken: "gone", agentId: null, command: "bun test", acquiredAt: 1 }], []);
    expect(await lock(dir, request("bun test", 2))).toEqual({ verdict: "run", patterns: ["bun test"] });
    expect(selectCommandLocks(dir, ["bun test"])[0]?.pid).toBe(2);
  });

  test("a pattern an ancestor holds never waits", async () => {
    const dir = tempDir();
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    expect(await lock(dir, request("bun test", 2, "caller", ["bun test"]))).toEqual({ verdict: "run", patterns: [] });
  });

  test("a lock only keeps holders apart: a gated or denied command is the tool gate's to rule", async () => {
    const dir = tempDir();
    expect(await lock(dir, request("git push", 2))).toEqual({ verdict: "run", patterns: [] });
    expect(await lock(dir, request("bun check", 2))).toEqual({ verdict: "run", patterns: [] });
  });

  test("locked_commands.applies_to picks who waits; the human's own orch lock always does", async () => {
    const dir = tempDir();
    const orchestrator = mintAgentId();
    seedOrch(dir, orchestrator);
    const workersOnly = { ...SETTINGS, locked_commands: { commands: ["bun test"], applies_to: DENIED } };
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    expect(await lockCommand(TEST_HERE, dir, workersOnly, { ...request("bun test", 2), agent: orchestrator }, () => undefined)).toEqual({ verdict: "run", patterns: [] });
    expect(await lockCommand(TEST_HERE, dir, workersOnly, request("bun test", 2), () => undefined)).toMatchObject({ verdict: "wait", pattern: "bun test" });
  });

  test("a waiting agent is marked waiting once, with the holder named", async () => {
    const dir = tempDir();
    const agent = await waitingAgent(dir);
    const events: NotifyEvent[] = [];
    await lock(dir, { ...request("bun test", 2), agent }, events);
    await lock(dir, { ...request("bun test", 2), agent }, events);
    expect(selectAgentStatus(dir, agent)?.state).toBe("waiting");
    expect(events).toHaveLength(1);
    expect(events[0]).toMatchObject({ oldState: "working", newState: "waiting", reason: `waiting for "bun test", held by pid ${LIVE.pid}` });
  });

  test("a harness report of working keeps waiting; any other state replaces it", async () => {
    const dir = tempDir();
    const agent = await waitingAgent(dir);
    await lock(dir, { ...request("bun test", 2), agent });
    await acceptStatusReport(TEST_HERE, dir, agent, { state: "working" }, () => undefined, Date.now());
    expect(selectAgentStatus(dir, agent)?.state).toBe("waiting");
    await acceptStatusReport(TEST_HERE, dir, agent, { state: "aborted" }, () => undefined, Date.now());
    expect(selectAgentStatus(dir, agent)?.state).toBe("aborted");
  });

  test("the agent goes back to working when it gets the lock", async () => {
    const dir = tempDir();
    const agent = await waitingAgent(dir);
    await lock(dir, { ...request("bun test", 2), agent });
    unlockCommand(dir, LIVE);
    const events: NotifyEvent[] = [];
    expect((await lock(dir, { ...request("bun test", 2), agent }, events)).verdict).toBe("run");
    expect(selectAgentStatus(dir, agent)?.state).toBe("working");
    expect(events[0]).toMatchObject({ oldState: "waiting", newState: "working" });
    expect(events[0]?.type === "transition" ? events[0].reason : undefined).toStartWith('got "bun test" after');
  });

  test("a wait past timeouts.lock_wait_ms gives up, runs nothing, and says so", async () => {
    const dir = tempDir();
    const agent = await waitingAgent(dir);
    await lock(dir, { ...request("bun test", 2), agent });
    const events: NotifyEvent[] = [];
    const verdict = await lock(dir, { ...request("bun test", 2), agent, waitingSince: Date.now() - 200_000 }, events);
    expect(verdict).toMatchObject({ verdict: "gave-up", pattern: "bun test", holder: `pid ${LIVE.pid}` });
    expect(selectCommandLocks(dir, ["bun test"])[0]?.pid).toBe(LIVE.pid);
    expect(selectAgentStatus(dir, agent)?.state).toBe("working");
    expect(events[0]).toMatchObject({ oldState: "waiting", newState: "working" });
    expect(events[0]?.type === "transition" ? events[0].reason : undefined).toStartWith('gave up on "bun test" after 200s');
  });

  test("a held request runs when the holder unlocks", async () => {
    const dir = tempDir();
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    const held = lockCommand(TEST_HERE, dir, SETTINGS, { ...request("bun test", 2), hold: true }, () => undefined);
    unlockCommand(dir, LIVE);
    expect(await held).toEqual({ verdict: "run", patterns: ["bun test"] });
  });

  test("a held request whose blocking lock changes to another pattern runs once both are released", async () => {
    const dir = tempDir();
    const both = { ...SETTINGS, locked_commands: { commands: ["bun test", "bun lint"], applies_to: EVERY_AGENT } };
    const parent = request("bun lint", process.ppid, processStartToken(process.ppid) ?? null);
    await lockCommand(TEST_HERE, dir, both, parent, () => undefined);
    await lockCommand(TEST_HERE, dir, both, request("bun test", LIVE.pid, LIVE.startToken), () => undefined);
    const held = lockCommand(TEST_HERE, dir, both, { ...request("bun test && bun lint", 2), hold: true }, () => undefined);
    unlockCommand(dir, parent.process);
    unlockCommand(dir, LIVE);
    expect(await held).toEqual({ verdict: "run", patterns: ["bun test", "bun lint"] });
  });

  test("a held request gives up at a small wait limit and runs nothing", async () => {
    const dir = tempDir();
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    const shortLimit = { ...SETTINGS, timeouts: { lock_wait_ms: 20 } };
    const verdict = await lockCommand(TEST_HERE, dir, shortLimit, { ...request("bun test", 2), hold: true }, () => undefined);
    expect(verdict).toMatchObject({ verdict: "gave-up", pattern: "bun test", holder: `pid ${LIVE.pid}` });
    expect(selectCommandLocks(dir, ["bun test"])[0]?.pid).toBe(LIVE.pid);
  });

  test("a holder that dies without unlocking wakes the held request", async () => {
    const dir = tempDir();
    await lock(dir, request("bun test", LIVE.pid, LIVE.startToken));
    const held = lockCommand(TEST_HERE, dir, SETTINGS, { ...request("bun test", 2), hold: true }, () => undefined);
    releaseDeadHolders(TEST_HERE, dir);
    expect(selectCommandLocks(dir, ["bun test"])[0]?.pid).toBe(LIVE.pid);
    // The holder dies with its row still held: its row now names a process that is gone.
    takeCommandLocks(dir, [{ pattern: "bun test", hostId: LIVE.host, pid: 999_999, startToken: "gone", agentId: null, command: "bun test", acquiredAt: 1 }], ["bun test"]);
    releaseDeadHolders(TEST_HERE, dir);
    expect(await held).toEqual({ verdict: "run", patterns: ["bun test"] });
  });
});
