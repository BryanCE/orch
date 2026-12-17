import { afterEach, describe, expect, test } from "bun:test";
import { sql } from "drizzle-orm";
import { orchDirAt } from "../src/orch-dir.ts";
import { ancestorPids, processStartToken } from "../src/process-identity.ts";
import { readMail, messageLanding } from "../src/daemon/server/mail.ts";
import { message } from "../src/daemon/server/handlers/write.ts";
import { placeHere } from "../src/process-place.ts";
import { FakePanedBackend, fakePane, withRegisteredBackendAsync } from "./helpers/backend.ts";
import type { MailDelivery } from "../src/types/settings.ts";
import { isLeadingOrch, pairOrchs, peerOrchs, unpairOrchs } from "../src/daemon/server/peer-orchs.ts";
import { agentById, getOrCreateSessionAgent } from "../src/store/agent-rows.ts";
import { setSpace } from "../src/store/interval-rows.ts";
import { selectOutboxMessage } from "../src/store/outbox-rows.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { matchOrchs } from "../src/commands/orchs.ts";
import { DEAD_PID, operatorCaller, placeAgent, seedAgentRow, seedOperator } from "./helpers/agent.ts";
import { rejection } from "./helpers/rejection.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { testServices } from "./helpers/services.ts";
import type { PeerOrch } from "../src/protocol/shapes/machine.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { CallerCredential } from "../src/protocol/shapes/caller.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
const savedOrchDir: OrchDir | undefined = process.env.ORCH_DIR === undefined ? undefined : orchDirAt(process.env.ORCH_DIR);
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop()!);
  if (savedOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = savedOrchDir;
});

function fixture(): OrchDir {
  const directory = tempOrchDir("orch-peer-orchs-");
  dirs.push(directory);
  process.env.ORCH_DIR = directory;
  writeSettingsFixture(directory, { fleet: { cross_space: false } });
  orm(directory).run(sql`INSERT INTO spaces(id,name,created_at) VALUES (${"web"},${"web"},1),(${"api"},${"api"},1)`);
  return directory;
}

/** The daemon a test sends messages from, with cross-space writes off as the fixture sets them. */
function stateOf(directory: OrchDir) {
  return idleDaemonState(testServices({ orchDir: directory, settings: { fleet: { cross_space: false } } }), directory);
}

/** One message from `actor` to `target`, as orchd takes it: the caller is the actor. */
function send(directory: OrchDir, actor: string, target: string, text: string) {
  return message(stateOf(directory), { actor, target, text });
}

/** Pair two leads the way `orch orchs pair` does: as the human. */
function pair(directory: OrchDir, one: string, other: string): void {
  pairOrchs(TEST_HERE, directory, Date.now(), { caller: operatorCaller(directory), orchs: [one, other] });
}

/** A live process above the runner's parent: a lead runs there, so the runner and its parent,
 *  where `seedOperator` files the human, stay the human's. */
function leadPid(): number {
  const pid = ancestorPids(process.pid)[1];
  if (pid === undefined) throw new Error("the test runner has no grandparent process to seed leads on");
  return pid;
}

/** A harness session the way `register-session` files one, live unless given a dead pid. */
function seedSession(directory: OrchDir, harnessId: string, sessionToken: string, options: { cwd?: string; spawnedBy?: string; pid?: number } = {}): string {
  const pid = options.pid ?? leadPid();
  return getOrCreateSessionAgent(directory, {
    pid, startToken: (pid === DEAD_PID ? undefined : processStartToken(pid)) ?? "dead", sessionToken, harnessId,
    cwd: options.cwd ?? process.cwd(), label: `${harnessId} session`, host: TEST_HOST, now: Date.now(),
    ...(options.spawnedBy === undefined ? {} : { spawnedBy: options.spawnedBy }),
  }).id;
}

function credentialOf(harnessId: string, sessionToken: string): CallerCredential {
  return { launch: null, session: { harnessId, sessionId: sessionToken, pid: process.pid }, pid: process.pid };
}

function rowOf(directory: OrchDir, id: string) {
  const row = agentById(directory, id);
  if (row === null) throw new Error(`no row for ${id}`);
  return row;
}

describe("a leading orch", () => {
  test("is a harness session with no spawner, or one a raw terminal started", () => {
    const directory = fixture();
    const alone = seedSession(directory, "claude", "tok-alone");
    const operator = seedOperator(directory);
    const typed = seedSession(directory, "codex", "tok-typed", { spawnedBy: operator });

    expect(isLeadingOrch(directory, rowOf(directory, alone))).toBe(true);
    expect(isLeadingOrch(directory, rowOf(directory, typed))).toBe(true);
    expect(isLeadingOrch(directory, rowOf(directory, operator))).toBe(false);
  });

  test("is never a spawned agent, nor a session started inside one", () => {
    const directory = fixture();
    const orch = seedSession(directory, "claude", "tok-orch");
    seedAgentRow(directory, { id: "worker", spawnedBy: orch });
    const nested = seedSession(directory, "codex", "tok-nested", { spawnedBy: "worker" });

    expect(isLeadingOrch(directory, rowOf(directory, "worker"))).toBe(false);
    expect(isLeadingOrch(directory, rowOf(directory, nested))).toBe(false);
  });
});

describe("messages between two leading orchs", () => {
  function twoOrchs(directory: OrchDir): { web: string; api: string } {
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");
    setSpace(directory, web, 10, "web");
    setSpace(directory, api, 10, "api");
    return { web, api };
  }

  test("is refused until the human pairs them, then accepted with answered false", async () => {
    const directory = fixture();
    const { web, api } = twoOrchs(directory);

    expect((await rejection(send(directory, web, api, "hello"))).message)
      .toContain("is not paired with you. The human pairs two orchs from their own terminal with: orch orchs pair <orch> <orch>");

    pair(directory, api, web);
    const accepted = await send(directory, web, api, "hello");

    expect(accepted).toMatchObject({ accepted: true, answered: false });
    expect(selectOutboxMessage(directory, accepted.id)?.payload).toMatchObject({ action: "message", from: web, text: "hello" });
  });

  test("to another orch's worker still obeys the space wall", async () => {
    const directory = fixture();
    const { web, api } = twoOrchs(directory);
    seedAgentRow(directory, { id: "apiworker", spawnedBy: api });
    setSpace(directory, "apiworker", 10, "api");
    pair(directory, web, api);

    expect((await rejection(send(directory, web, "apiworker", "hello"))).message)
      .toContain("space wall: actor space web cannot write to target space api (apiworker)");
  });
});

describe("where messages between two leading orchs land", () => {
  const mail = (to_orch: MailDelivery) => ({ to_spawner: "prompt" as const, to_worker: "prompt" as const, to_orch });

  function orchInPane(directory: OrchDir, focused: boolean): { web: string; api: string; backend: FakePanedBackend } {
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");
    placeAgent(api, { backend: "headless", handle: "pane-api" }, directory);
    return { web, api, backend: new FakePanedBackend({ panes: [fakePane("pane-api", { focused })] }) };
  }

  test("follows mail.to_orch, never mail.to_worker", async () => {
    const directory = fixture();
    const { web, api } = orchInPane(directory, false);

    expect(await messageLanding(directory, mail("events"), web, placeHere(TEST_HERE, directory, api), true)).toBe("events");
  });

  test("goes to the monitor while the human is in the other orch's pane and it watches", async () => {
    const directory = fixture();
    const { web, api, backend } = orchInPane(directory, true);

    const landing = await withRegisteredBackendAsync(backend, () => messageLanding(directory, mail("prompt-unless-focused"), web, placeHere(TEST_HERE, directory, api), true));

    expect(landing).toBe("events");
  });

  test("types into the other orch's input while the human is in its pane and it watches nothing", async () => {
    const directory = fixture();
    const { web, api, backend } = orchInPane(directory, true);

    const landing = await withRegisteredBackendAsync(backend, () => messageLanding(directory, mail("prompt-unless-focused"), web, placeHere(TEST_HERE, directory, api), false));

    expect(landing).toBe("prompt");
  });

  test("types into the other orch's input while its pane is not in view", async () => {
    const directory = fixture();
    const { web, api, backend } = orchInPane(directory, false);

    const landing = await withRegisteredBackendAsync(backend, () => messageLanding(directory, mail("prompt-unless-focused"), web, placeHere(TEST_HERE, directory, api), true));

    expect(landing).toBe("prompt");
  });
});

describe("readMail", () => {
  test("gives the sender and the recipient the full text by the start of its id, and no one else", async () => {
    const directory = fixture();
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");
    seedSession(directory, "pi", "tok-other");
    const text = "all of it ".repeat(100);
    pair(directory, web, api);
    const { id } = await send(directory, web, api, text);
    const code = id.split("-")[0] ?? id;

    expect(readMail(TEST_HERE, directory, credentialOf("codex", "tok-api"), code)).toEqual({ id, text });
    expect(readMail(TEST_HERE, directory, credentialOf("claude", "tok-web"), code).text).toBe(text);
    expect(() => readMail(TEST_HERE, directory, credentialOf("pi", "tok-other"), code)).toThrow(`no message ${code} to or from you`);
  });
});

describe("peerOrchs", () => {
  test("lists the live leading orchs paired with the caller, never an unpaired one, a dead one, or a worker", () => {
    const directory = fixture();
    const caller = seedSession(directory, "claude", "tok-caller");
    const peer = seedSession(directory, "codex", "tok-peer", { cwd: "/work/billing" });
    seedSession(directory, "codex", "tok-stranger");
    const dead = seedSession(directory, "pi", "tok-dead", { pid: DEAD_PID });
    seedAgentRow(directory, { id: "worker", spawnedBy: caller });
    pair(directory, caller, peer);
    pair(directory, caller, dead);

    const orchs = peerOrchs(TEST_HERE, directory, credentialOf("claude", "tok-caller"));

    expect(orchs.map((orch) => orch.id)).toEqual([peer]);
    expect(orchs[0]).toMatchObject({ harness: "codex", cwd: "/work/billing", host: TEST_HOST.name });
  });

  test("lists every live leading orch for the human", () => {
    const directory = fixture();
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");

    expect(peerOrchs(TEST_HERE, directory, operatorCaller(directory)).map((orch) => orch.id).sort()).toEqual([web, api].sort());
  });

  test("refuses a caller that is not a leading orch", () => {
    const directory = fixture();
    const orch = seedSession(directory, "claude", "tok-orch");
    const nested = seedSession(directory, "codex", "tok-nested", { spawnedBy: orch });

    expect(rowOf(directory, nested).kind).toBe("session");
    expect(() => peerOrchs(TEST_HERE, directory, credentialOf("codex", "tok-nested")))
      .toThrow("only a leading orch, a harness session a human started, may reach other orchs");
  });
});

describe("pairing leading orchs", () => {
  test("is the human's alone", () => {
    const directory = fixture();
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");

    expect(() => pairOrchs(TEST_HERE, directory, Date.now(), { caller: credentialOf("claude", "tok-web"), orchs: [web, api] }))
      .toThrow("orch orchs pair is the human's to run, from their own terminal.");
  });

  test("takes two different leading orchs", () => {
    const directory = fixture();
    const web = seedSession(directory, "claude", "tok-web");
    seedAgentRow(directory, { id: "worker", spawnedBy: web });

    expect(() => pair(directory, web, web)).toThrow("name two different orchs");
    expect(() => pair(directory, web, "worker")).toThrow("worker is not a leading orch");
  });

  test("ends with unpair, after which messages are refused again", async () => {
    const directory = fixture();
    const web = seedSession(directory, "claude", "tok-web");
    const api = seedSession(directory, "codex", "tok-api");
    pair(directory, web, api);

    unpairOrchs(TEST_HERE, directory, { caller: operatorCaller(directory), orchs: [api, web] });

    expect((await rejection(send(directory, web, api, "hello"))).message).toContain("is not paired with you");
    expect(() => unpairOrchs(TEST_HERE, directory, { caller: operatorCaller(directory), orchs: [web, api] })).toThrow("are not paired");
  });
});

describe("matchOrchs", () => {
  const orch = (id: string, name: string, project: string): PeerOrch => ({
    id, name, label: null, harness: "claude", space: null, host: "box", cwd: `${project}/src`, project,
  });
  const orchs = [orch("a1", "claude-a1", "/work/billing"), orch("b2", "claude-b2", "/work/web"), orch("c3", "claude-c3", "/work/web")];

  test("a name or id wins over a project", () => {
    expect(matchOrchs(orchs, "claude-b2").map((match) => match.id)).toEqual(["b2"]);
    expect(matchOrchs(orchs, "a1").map((match) => match.id)).toEqual(["a1"]);
  });

  test("a project's name or path names every orch working in it", () => {
    expect(matchOrchs(orchs, "billing").map((match) => match.id)).toEqual(["a1"]);
    expect(matchOrchs(orchs, "/work/web").map((match) => match.id)).toEqual(["b2", "c3"]);
  });

  test("an unknown target matches nothing", () => {
    expect(matchOrchs(orchs, "payroll")).toEqual([]);
  });
});
