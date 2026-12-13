import { placeHere } from "../src/process-place.ts";
import { tempOrchDir as makeTempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { deliverWrite, message } from "../src/daemon/server/handlers/write.ts";
import type { DaemonState } from "../src/daemon/server/state.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { attachLink, detachLink, type AgentLink } from "../src/control/agent-links.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import { createCaptureRole } from "../src/presence/roles.ts";
import { recordAgentStatus } from "../src/presence/store.ts";
import { upsertRun } from "../src/store/run-rows.ts";
import { insertOutboxMessage, markOutboxDelivered, outboxMessageState } from "../src/store/outbox-rows.ts";
import { deliverOutboxMessage } from "../src/daemon/server/outbox.ts";
import type { OutboxDeps, RpcServer } from "../src/types/daemon.ts";
import { removeTempDir } from "./helpers/tempdir.ts";
import { seedStatus } from "./helpers/presence.ts";
import { placeAgent, seedAgent, seedLiveProcess } from "./helpers/agent.ts";
import { FakePanedBackend, fakePane, withRegisteredBackend } from "./helpers/backend.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { getOrCreateSessionAgent } from "../src/store/agent-rows.ts";
import { processStartToken } from "../src/process-identity.ts";
import { hostIdentity } from "../src/hosts/identity.ts";
import { testServices } from "./helpers/services.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { setWorker } from "../src/store/worker-rows.ts";

const dirs: OrchDir[] = [];
const links: { readonly key: string; readonly link: AgentLink }[] = [];
const saved = process.env.ORCH_DIR;

/** A server that holds a watch open for each agent named, and nothing else. */
function watchingServer(watchers: readonly string[]): RpcServer {
  return {
    close: () => Promise.resolve(),
    emit: () => undefined,
    subscriberCount: () => watchers.length,
    streamPids: () => [],
    watching: (agentId) => watchers.includes(agentId),
    attachedBridgeCount: () => 0,
    transport: "unix",
    socketPath: "",
    portFile: "",
  };
}

/** The daemon a test drives: its settings, and a server that holds a watch open for each agent named. */
function daemonState(orchDir: OrchDir, settings: Record<string, unknown> = {}, watchers: readonly string[] = []): DaemonState {
  const state = idleDaemonState(testServices({ orchDir, settings }), orchDir);
  state.server = watchingServer(watchers);
  return state;
}

function outboxDeps(orchDir: OrchDir, settings: Record<string, unknown> = {}, watchers: readonly string[] = []): OutboxDeps {
  const state = daemonState(orchDir, settings, watchers);
  return {
    deliver: (target, payload, id) => deliverWrite(state, placeHere(orchDir, target), payload, id),
    maxAttempts: 3,
    now: () => 0,
  };
}

/** Attach a bridge that takes dispatches and messages to an agent, and return what it is pushed. */
function attachMessageLink(orchDir: OrchDir, key: string): BridgeDelivery[] {
  const deliveries: BridgeDelivery[] = [];
  const link: AgentLink = { takes: ["dispatch", "message", "answer", "model"], abort: null, reset: null, push: (delivery) => deliveries.push(delivery), close: () => undefined };
  attachLink(orchDir, key, link);
  links.push({ key, link });
  return deliveries;
}

function tempOrchDir(): OrchDir {
  const dir = makeTempOrchDir("orch-port-seam-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  return dir;
}

afterEach(() => {
  for (const { key, link } of links.splice(0)) detachLink(orchDirAt(process.env.ORCH_DIR ?? "."), key, link);
  for (const dir of dirs.splice(0)) removeTempDir(dir);
  if (saved === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = saved;
});

describe("orch bridge links and capture roles", () => {
  test("headless delivery reaches the link and the ack settles its outbox row", async () => {
    const orchDir = tempOrchDir();
    const key = "workeragt1";
    seedAgent(key, { adapter: "pi" }, orchDir);
    seedLiveProcess(orchDir, key);
    seedStatus(orchDir, key, { key, agent: "pi", state: "working" });
    const deliveries = attachMessageLink(orchDir, key);
    const id = "dispatch-1";
    insertOutboxMessage(orchDir, { id, target: key, payload: { action: "dispatch", text: "hello" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir));

    expect(deliveries).toEqual([{ id, message: { action: "dispatch", text: "hello" } }]);
    expect(outboxMessageState(orchDir, id)).toBe("awaiting");
    markOutboxDelivered(orchDir, id);
    expect(outboxMessageState(orchDir, id)).toBe("delivered");
  });

  test("live session delivery settles mail without a bridge or pane route", async () => {
    const orchDir = tempOrchDir();
    writeSettingsFixture(orchDir);
    // A raw session registers itself, as a harness started outside orch does; orch composed
    // no bridge for it. The runner is its live process.
    const startToken = processStartToken(process.pid);
    if (startToken === undefined) throw new Error("no start token for the runner");
    const key = getOrCreateSessionAgent(orchDir, {
      pid: process.pid, startToken, sessionToken: "sessionagt1", harnessId: "pi", cwd: process.cwd(),
      label: "pi session", host: hostIdentity(), now: Date.now(),
    }).id;
    const id = "message-session-1";
    insertOutboxMessage(orchDir, { id, target: key, payload: { action: "message", from: "wkey", sender: "w", text: "hi" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir));

    expect(outboxMessageState(orchDir, id)).toBe("delivered");
  });

  test("a spawned agent whose bridge is detached stays queued for that bridge", async () => {
    const orchDir = tempOrchDir();
    const key = "spawnedagt1";
    writeSettingsFixture(orchDir);
    seedAgent("orch1", {}, orchDir);
    seedAgent(key, { spawnedBy: "orch1" }, orchDir);
    seedLiveProcess(orchDir, key);
    const id = "message-spawned-1";
    insertOutboxMessage(orchDir, { id, target: key, payload: { action: "message", from: "wkey", sender: "w", text: "hi" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  /** root0 spawned orch1, orch1 spawned w1. Both orch1 and w1 are live, spawned, bridge
   *  detached, so a prompt landing queues for the bridge and an events landing settles. */
  function seedMailPack(orchDir: OrchDir): void {
    writeSettingsFixture(orchDir);
    seedAgent("root0", {}, orchDir);
    seedAgent("orch1", { spawnedBy: "root0" }, orchDir);
    seedAgent("w1", { spawnedBy: "orch1" }, orchDir);
    seedLiveProcess(orchDir, "orch1");
    seedLiveProcess(orchDir, "w1");
  }

  test("worker mail to its spawner under mail.to_spawner prompt waits for the spawner's bridge", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const id = "mail-up-prompt";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt", to_worker: "events" } }));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  test("worker mail to its spawner under mail.to_spawner events settles on the spawner's stream", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const id = "mail-up-events";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "events", to_worker: "prompt" } }));

    expect(outboxMessageState(orchDir, id)).toBe("delivered");
  });

  test("worker mail to a spawner whose pane the human is in settles on the stream it watches under prompt-unless-focused", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    placeAgent("orch1", { backend: "headless", handle: "pane-orch1" }, orchDir);
    const backend = new FakePanedBackend({ panes: [fakePane("pane-orch1", { focused: true })] });
    const id = "mail-up-focused";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await withRegisteredBackend(backend, () => deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt-unless-focused", to_worker: "events" } }, ["orch1"])));

    expect(outboxMessageState(orchDir, id)).toBe("delivered");
  });

  test("worker mail to a spawner whose pane the human is in waits for the bridge when it watches nothing", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    placeAgent("orch1", { backend: "headless", handle: "pane-orch1" }, orchDir);
    const backend = new FakePanedBackend({ panes: [fakePane("pane-orch1", { focused: true })] });
    const id = "mail-up-focused-unwatched";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await withRegisteredBackend(backend, () => deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt-unless-focused", to_worker: "events" } })));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  test("a message from a worker up to its spawner lands as mail.to_spawner says, its prompt opening with the sender and how to reply", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const deliveries = attachMessageLink(orchDir, "orch1");
    const state = daemonState(orchDir, { mail: { to_spawner: "prompt", to_worker: "events" } });

    const accepted = await message(state, { actor: "w1", target: "orch1", text: "done" });

    expect(accepted).toMatchObject({ accepted: true, answered: false });
    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "message", text: '[from w1; reply: orch message w1 "<text>"] done' } }]);
  });

  /** Two leading orchs, each a registered session; `api` takes messages over the link returned. */
  function seedPeerOrchs(orchDir: OrchDir): { web: string; api: string; deliveries: BridgeDelivery[] } {
    writeSettingsFixture(orchDir);
    const startToken = processStartToken(process.pid);
    if (startToken === undefined) throw new Error("no start token for the runner");
    const session = (sessionToken: string): string => getOrCreateSessionAgent(orchDir, {
      pid: process.pid, startToken, sessionToken, harnessId: "pi", cwd: process.cwd(),
      label: "pi session", host: hostIdentity(), now: Date.now(),
    }).id;
    const web = session("tok-web");
    const api = session("tok-api");
    return { web, api, deliveries: attachMessageLink(orchDir, api) };
  }

  test("peer mail typed into an orch that watches nothing says how to keep talking", async () => {
    const orchDir = tempOrchDir();
    const { web, api, deliveries } = seedPeerOrchs(orchDir);
    insertOutboxMessage(orchDir, { id: "peer-unwatched", target: api, payload: { action: "message", from: web, sender: web, text: "hi" } });

    await deliverOutboxMessage(orchDir, "peer-unwatched", outboxDeps(orchDir, { mail: { to_orch: "prompt" } }));

    expect(JSON.stringify(deliveries)).toContain("to keep talking, arm orch monitor");
  });

  test("peer mail typed into an orch that watches says only how to reply", async () => {
    const orchDir = tempOrchDir();
    const { web, api, deliveries } = seedPeerOrchs(orchDir);
    insertOutboxMessage(orchDir, { id: "peer-watched", target: api, payload: { action: "message", from: web, sender: web, text: "hi" } });

    await deliverOutboxMessage(orchDir, "peer-watched", outboxDeps(orchDir, { mail: { to_orch: "prompt" } }, [api]));

    expect(deliveries).toHaveLength(1);
    expect(JSON.stringify(deliveries)).not.toContain("to keep talking");
  });

  test("worker mail to a spawner whose pane the human is in still waits for the bridge under prompt", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    placeAgent("orch1", { backend: "headless", handle: "pane-orch1" }, orchDir);
    const backend = new FakePanedBackend({ panes: [fakePane("pane-orch1", { focused: true })] });
    const id = "mail-up-focused-prompt";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await withRegisteredBackend(backend, () => deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt", to_worker: "events" } })));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  test("worker mail to a spawner whose pane is unfocused waits for the bridge under prompt-unless-focused", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    placeAgent("orch1", { backend: "headless", handle: "pane-orch1" }, orchDir);
    const backend = new FakePanedBackend({ panes: [fakePane("pane-orch1", { focused: false })] });
    const id = "mail-up-unfocused";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await withRegisteredBackend(backend, () => deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt-unless-focused", to_worker: "events" } })));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  test("spawner mail to its worker follows mail.to_worker, not mail.to_spawner", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const id = "mail-down-prompt";
    insertOutboxMessage(orchDir, { id, target: "w1", payload: { action: "message", from: "orch1", sender: "orch1", text: "look again" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "events", to_worker: "prompt" } }));

    expect(outboxMessageState(orchDir, id)).toBe("pending");
  });

  test("spawner mail to its worker under mail.to_worker events settles on the worker's stream", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const id = "mail-down-events";
    insertOutboxMessage(orchDir, { id, target: "w1", payload: { action: "message", from: "orch1", sender: "orch1", text: "look again" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "prompt", to_worker: "events" } }));

    expect(outboxMessageState(orchDir, id)).toBe("delivered");
  });

  test("a message from a lead to its worker lands as mail.to_worker says, its prompt opening with the sender and how to reply", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    const deliveries = attachMessageLink(orchDir, "w1");
    const state = daemonState(orchDir, { mail: { to_spawner: "events", to_worker: "prompt" } });

    const accepted = await message(state, { actor: "orch1", target: "w1", text: "look again" });

    expect(accepted).toMatchObject({ accepted: true, answered: false });
    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "message", text: '[from orch1; reply: orch message orch1 "<text>"] look again' } }]);
  });

  test("a worker without the peer tools runs no orch verb, so a message from its lead tells it the final reply reaches the lead", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    setWorker(orchDir, "w1", 0);
    const deliveries = attachMessageLink(orchDir, "w1");
    const state = daemonState(orchDir, { mail: { to_spawner: "events", to_worker: "prompt" } });

    const accepted = await message(state, { actor: "orch1", target: "w1", text: "look again" });

    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "message", text: "[from orch1; your final reply reaches it] look again" } }]);
  });

  test("a worker with the peer tools is told to reply with orch_send", async () => {
    const orchDir = tempOrchDir();
    seedMailPack(orchDir);
    setWorker(orchDir, "w1", 0);
    const deliveries = attachMessageLink(orchDir, "w1");
    const state = daemonState(orchDir, { mail: { to_spawner: "events", to_worker: "prompt" }, fleet: { worker_peer_tools: true } });

    const accepted = await message(state, { actor: "orch1", target: "w1", text: "look again" });

    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "message", text: "[from orch1; reply: orch_send to orch1] look again" } }]);
  });

  test("events mail to a dead recipient is undeliverable", async () => {
    const orchDir = tempOrchDir();
    writeSettingsFixture(orchDir);
    seedAgent("orch1", {}, orchDir);
    seedAgent("w1", { spawnedBy: "orch1" }, orchDir);
    const id = "mail-up-dead";
    insertOutboxMessage(orchDir, { id, target: "orch1", payload: { action: "message", from: "w1", sender: "w1", text: "done" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir, { mail: { to_spawner: "events", to_worker: "events" } }));

    expect(outboxMessageState(orchDir, id)).toBe("undeliverable");
  });

  test("dead session without a bridge or pane route is undeliverable", async () => {
    const orchDir = tempOrchDir();
    const key = "sessionagt2";
    writeSettingsFixture(orchDir);
    seedAgent(key, {}, orchDir);
    const id = "message-session-2";
    insertOutboxMessage(orchDir, { id, target: key, payload: { action: "message", from: "wkey", sender: "w", text: "hi" } });

    await deliverOutboxMessage(orchDir, id, outboxDeps(orchDir));

    expect(outboxMessageState(orchDir, id)).toBe("undeliverable");
  });

  test("capture reads status and result from the store", () => {
    const orchDir = tempOrchDir();
    const key = "capturedg1";
    seedAgent(key, { adapter: "codex" }, orchDir);
    recordAgentStatus(orchDir, placeHere(orchDir, key), { state: "done" }, Date.now());
    upsertRun(orchDir, { dispatchId: "run-1", agentKey: key, state: "done", startedAt: Date.now(), result: "captured result" });

    const captured = createCaptureRole(orchDir).read(key, { source: "all" });
    expect(captured.status).toMatchObject({ agentId: key, state: "done" });
    expect(captured.result).toBe("captured result");
  });
});
