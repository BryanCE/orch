import type { ModelCatalogue } from "../src/types/adapter.ts";
import { placeHere } from "../src/process-place.ts";
import type { OrchDir } from "../src/types/core.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { deliverControl as daemonDeliverControl, resolveTargetAdapter } from "../src/control/dispatch.ts";
import { AgentGoneError } from "../src/control/agent-gone.ts";
import {
  attachLink as daemonAttachBridge,
  LinkDetachedError,
  detachLink as daemonDetachBridge,
  type AgentLink,
} from "../src/control/agent-links.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import { settleControlOutcome } from "../src/control/outcome.ts";
import { getBackend, registerBackend } from "../src/backends/registry.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedAgent, seedLiveProcess, setAgentKind } from "./helpers/agent.ts";
import { abortAnywhere } from "../src/daemon/server/handlers/drive.ts";
import { currentLease } from "../src/store/lease-rows.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { currentTuning, endProcess } from "../src/store/interval-rows.ts";
import { recordQuestion } from "../src/store/question-rows.ts";
import type { AdapterId } from "../src/types/adapter.ts";
import { FakePanedBackend } from "./helpers/backend.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { testDaemonServices } from "./helpers/services.ts";
import { setExtension } from "../src/store/extension-rows.ts";
import { echoAwaited } from "../src/control/echo.ts";
import { selectAgentStatus } from "../src/store/status-rows.ts";
import type { AgentState } from "../src/agent-state.ts";
import { rejection } from "./helpers/rejection.ts";
import { answering } from "./helpers/answering.ts";
import { TEST_HERE } from "./helpers/host.ts";

const originalOrchDir: OrchDir | undefined = process.env.ORCH_DIR === undefined ? undefined : orchDirAt(process.env.ORCH_DIR);
const tempDirs: OrchDir[] = [];
const links: { readonly key: string; readonly link: AgentLink }[] = [];

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-control-dispatch-");
  tempDirs.push(dir);
  return dir;
}

function target(): string {
  return mintAgentId();
}

function requiredOrchDir(): OrchDir {
  const orchDir = process.env.ORCH_DIR;
  if (!orchDir) throw new Error("ORCH_DIR is required");
  return orchDirAt(orchDir);
}

function attachLink(key: string, link: AgentLink): void {
  daemonAttachBridge(TEST_HERE, requiredOrchDir(), key, link);
}

function detachLink(key: string, link: AgentLink): void {
  daemonDetachBridge(TEST_HERE, requiredOrchDir(), key, link);
}

/** pi's model listing, so no test here runs the installed pi. */
const PI_MODELS: ModelCatalogue = {
  read: () => "provider model context max-out thinking images\nprovider model 400K 128K yes yes\n",
  warm: () => Promise.resolve(),
  forget: () => undefined,
};

function deliverControl(targetKey: string, action: Parameters<typeof daemonDeliverControl>[6]): ReturnType<typeof daemonDeliverControl> {
  const orchDir = requiredOrchDir();
  const services = testDaemonServices({ orchDir, settings: {}, models: PI_MODELS });
  return daemonDeliverControl(TEST_HERE, orchDir, Date.now(), services.settingsFor(null).settings, services.models, placeHere(TEST_HERE, orchDir, targetKey), action, services.machine.getenv);
}

/** A live agent: registered with this runner as its process, plus its status. */
function presence(directory: OrchDir, key: string, agent: AdapterId, extra: Record<string, unknown> = {}): void {
  seedAgent(key, { adapter: agent }, directory);
  seedLiveProcess(directory, key);
  seedStatus(directory, key, { agent, ...extra });
}

function captureBridge(key: string, onPush?: (delivery: BridgeDelivery) => void): BridgeDelivery[] {
  const deliveries: BridgeDelivery[] = [];
  const link: AgentLink = {
    takes: resolveTargetAdapter(requiredOrchDir(), placeHere(TEST_HERE, requiredOrchDir(), key).id)?.extensions[0].bridge?.takes ?? [],
    abort: null, reset: null,
    push(delivery): void {
      deliveries.push(delivery);
      onPush?.(delivery);
    },
    close: () => undefined,
  };
  attachLink(key, link);
  links.push({ key, link });
  return deliveries;
}

afterEach(() => {
  for (const { key, link } of links.splice(0)) detachLink(key, link);
  if (originalOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = originalOrchDir;
  for (const dir of tempDirs.splice(0)) removeTempDir(dir);
});

type SentKeys = { readonly handle: unknown; readonly keys: readonly string[] }[];

/** Run `body` with the headless backend swapped for one that records the keys it is sent. */
async function withKeyBackend(sent: SentKeys, body: () => Promise<void>): Promise<void> {
  const backend = new FakePanedBackend();
  const previous = getBackend(backend.id);
  if (!previous) throw new Error("headless backend is not registered");
  Object.defineProperty(backend, "agentInput", {
    value: {
      shell: "posix",
      submit: answering(() => undefined),
      sendKeys: answering((handle: unknown, keys: readonly string[]): void => { sent.push({ handle, keys }); }),
      focus: answering(() => undefined),
    },
  });
  registerBackend(backend);
  try {
    await body();
  } finally {
    registerBackend(previous);
  }
}

describe("deliverControl abort", () => {
  const cases: { readonly name: string; readonly attached: boolean; readonly canAbort: boolean; readonly foreignLease: boolean }[] = [
    { name: "sends two Escapes for an adapter without a bridge", attached: false, canAbort: false, foreignLease: false },
    { name: "calls the link abort once and sends no keys", attached: true, canAbort: true, foreignLease: false },
    { name: "sends two Escapes when the attached link cannot abort", attached: true, canAbort: false, foreignLease: false },
    { name: "delivers abort past a live foreign lease", attached: true, canAbort: true, foreignLease: true },
  ];
  for (const scenario of cases) {
    test(scenario.name, async () => {
      const directory = tempDir();
      process.env.ORCH_DIR = directory;
      const key = target();
      const owner = target();
      seedAgent(key, { adapter: "claude", backend: "headless", handle: key, ...(scenario.foreignLease ? { owner } : {}) }, directory);
      seedLiveProcess(directory, key);
      if (scenario.foreignLease) seedLiveProcess(directory, owner);
      const sent: SentKeys = [];
      const deliveries: BridgeDelivery[] = [];
      let aborted = 0;
      await withKeyBackend(sent, async () => {
        if (scenario.attached) {
          const link: AgentLink = {
            takes: [],
            abort: scenario.canAbort ? () => { aborted++; } : null, reset: null,
            push: (delivery) => { deliveries.push(delivery); },
            close: () => undefined,
          };
          attachLink(key, link);
          links.push({ key, link });
        }
        if (scenario.foreignLease) {
          const services = testDaemonServices({ orchDir: directory, settings: {} });
          const state = idleDaemonState(services, directory);
          expect(await abortAnywhere(state, { target: key, actor: "someone-else" })).toEqual({ outcome: "aborted" });
          expect(currentLease(directory, key)?.orchId).toBe(owner);
        } else {
          expect(await deliverControl(key, { kind: "abort" })).toEqual({ outcome: "invoke", ack: scenario.canAbort ? "expected" : "none" });
        }
        expect(aborted).toBe(scenario.canAbort ? 1 : 0);
        expect(sent).toEqual(scenario.canAbort ? [] : [{ handle: key, keys: ["Escape"] }, { handle: key, keys: ["Escape"] }]);
        expect(deliveries).toEqual([]);
      });
    });
  }

  const turnCases: { readonly before: AgentState; readonly after: AgentState }[] = [
    { before: "working", after: "aborted" },
    { before: "blocked", after: "aborted" },
    { before: "idle", after: "idle" },
  ];
  for (const { before, after } of turnCases) {
    test(`an abort through keys leaves a ${before} agent ${after}`, async () => {
      const directory = tempDir();
      process.env.ORCH_DIR = directory;
      const key = target();
      seedAgent(key, { adapter: "claude", backend: "headless", handle: key }, directory);
      seedLiveProcess(directory, key);
      seedStatus(directory, key, { state: before });
      await withKeyBackend([], async () => {
        const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);
        expect(await abortAnywhere(state, { target: key })).toEqual({ outcome: "aborted" });
      });
      expect(selectAgentStatus(directory, key)?.state).toBe(after);
    });
  }
});

describe("deliverControl bridge dispatch", () => {
  test("pushes run and message with their action ids", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const runTarget = target();
    presence(directory, runTarget, "pi");
    const run = captureBridge(runTarget);

    await deliverControl(runTarget, { kind: "run", text: "start", id: "run-1" });
    expect(run).toEqual([{ id: "run-1", message: { action: "dispatch", text: "start" } }]);

    const messageTarget = target();
    presence(directory, messageTarget, "pi");
    const message = captureBridge(messageTarget);
    await deliverControl(messageTarget, { kind: "message", text: "adjust", id: "message-1" });
    expect(message).toEqual([{ id: "message-1", message: { action: "message", text: "adjust" } }]);
  });

  test("messages through a link when the adapter has no bridge", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "claude");
    const deliveries: BridgeDelivery[] = [];
    const link: AgentLink = { takes: ["message"], abort: null, reset: null, push: (delivery) => { deliveries.push(delivery); }, close: () => undefined };
    attachLink(key, link);
    links.push({ key, link });

    expect(await deliverControl(key, { kind: "message", text: "adjust", id: "message-link" })).toEqual({ outcome: "invoke", ack: "expected" });
    expect(deliveries).toEqual([{ id: "message-link", message: { action: "message", text: "adjust" } }]);
  });

  test("queues dispatch for a detached adapter bridge", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi");

    expect(await rejection(deliverControl(key, { kind: "run", text: "queued", id: "run-detached" }))).toBeInstanceOf(LinkDetachedError);
  });

  test("reports a detached bridge for a live agent", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi");

    expect(await rejection(deliverControl(key, { kind: "message", text: "lost", id: "message-1" })))
      .toBeInstanceOf(LinkDetachedError);
  });

  test("reports a gone agent before pushing to its link", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi");
    endProcess(directory, placeHere(TEST_HERE, directory, key), Date.now());
    const deliveries = captureBridge(key);

    expect(await rejection(deliverControl(key, { kind: "message", text: "lost", id: "message-1" })))
      .toBeInstanceOf(AgentGoneError);
    expect(deliveries).toHaveLength(0);
  });

  test("answers only when status has no pending question", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi");
    const deliveries = captureBridge(key);

    expect(await deliverControl(key, { kind: "answer", text: "yes", optionId: null, id: "answer-1" }))
      .toEqual({ outcome: "answer", reason: "not-asking", text: `${key} is not asking a question` });
    expect(deliveries).toHaveLength(0);
  });

  test("pushes an answer with the asking question id", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi", { asking: { id: "question-1", question: "ship?", ts: "now" } });
    // The daemon owns the pending question now, so the answerable record is the
    // `questions` row; presence still reports the STATE but no longer carries the
    // id an answer correlates against.
    recordQuestion(directory, { id: "question-1", agentId: key, question: "ship?", askedAt: Date.now(), options: [], supersede: true });
    const deliveries = captureBridge(key);

    await deliverControl(key, { kind: "answer", text: "yes", optionId: null, id: "answer-1" });
    expect(deliveries).toEqual([{
      id: "answer-1",
      message: { action: "answer", text: "yes", questionId: "question-1", optionId: null },
    }]);
  });

  test("pushes model changes and waits for the control outcome", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi", { model: { provider: "provider", id: "model" }, thinking: "high" });
    const deliveries = captureBridge(key, (delivery) => {
      const message = delivery.message;
      if (message.action !== "model") return;
      const model = message.model;
      queueMicrotask(() => settleControlOutcome({
        key,
        id: delivery.id,
        command: "model",
        requested: { model },
        applied: { model: "provider/model", thinking: "high" },
      }));
    });

    await deliverControl(key, { kind: "model", model: "provider/model:high", id: "model-1" });
    expect(deliveries).toEqual([{ id: "model-1", message: { action: "model", model: "provider/model:high" } }]);
    expect(currentTuning(directory, key)).toMatchObject({ model: "provider/model", thinking: "high" });
  });

  test("rejects an outcome whose applied pin differs from the request", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    presence(directory, key, "pi");
    captureBridge(key, (delivery) => {
      if (delivery.message.action !== "model") return;
      const requestedModel = delivery.message.model;
      queueMicrotask(() => settleControlOutcome({
        key,
        id: delivery.id,
        command: "model",
        requested: { model: requestedModel },
        applied: { model: "provider/other", thinking: "high" },
      }));
    });

    expect(await rejection(deliverControl(key, { kind: "model", model: "provider/model:high", id: "model-2" })))
      .toEqual(new Error("pinned provider/model:high, agent reports provider/other:high"));
    expect(currentTuning(directory, key)?.model).toBe("");
  });

  test("uses the backend input path when the adapter bridge takes no messages", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    seedAgent(key, { adapter: "opencode", backend: "headless", handle: key }, directory);
    seedLiveProcess(directory, key);
    seedStatus(directory, key, { agent: "opencode" });
    const submitted: { handle: unknown; text: string }[] = [];
    const backend = new FakePanedBackend();
    const previous = getBackend("headless");
    if (!previous) throw new Error("headless backend is not registered");
    Object.defineProperty(backend, "agentInput", {
      value: {
        shell: "posix",
        submit: answering((handle: unknown, text: string): void => { submitted.push({ handle, text }); }),
        sendKeys: answering(() => undefined),
        focus: answering(() => undefined),
      },
    });
    registerBackend(backend);
    try {
      const outcome = await deliverControl(key, { kind: "message", text: "hello", id: "message-1" });
      expect(submitted).toEqual([{ handle: key, text: "hello" }]);
      expect(outcome).toEqual({ outcome: "invoke", ack: "none" });
    } finally {
      registerBackend(previous);
    }
  });

  test("a claude agent on the hooks gets typed text that its prompt report acks; one on the mod gets its link", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const hooked = target();
    seedAgent(hooked, { adapter: "claude", backend: "headless", handle: hooked }, directory);
    setExtension(directory, hooked, Date.now(), "hooks");
    seedLiveProcess(directory, hooked);
    seedStatus(directory, hooked, { agent: "claude" });
    const submitted: { handle: unknown; text: string }[] = [];
    const backend = new FakePanedBackend();
    const previous = getBackend("headless");
    if (!previous) throw new Error("headless backend is not registered");
    Object.defineProperty(backend, "agentInput", {
      value: {
        shell: "posix",
        submit: answering((handle: unknown, text: string): void => { submitted.push({ handle, text }); }),
        sendKeys: answering(() => undefined),
        focus: answering(() => undefined),
      },
    });
    registerBackend(backend);
    try {
      expect(await deliverControl(hooked, { kind: "message", text: "typed", id: "message-hooks" })).toEqual({ outcome: "invoke", ack: "echo" });
      expect(submitted).toEqual([{ handle: hooked, text: "typed" }]);
      expect(echoAwaited("message-hooks")).toBe(true);
    } finally {
      registerBackend(previous);
    }

    const modded = target();
    presence(directory, modded, "claude");
    setExtension(directory, modded, Date.now(), "mod");
    const deliveries = captureBridge(modded);
    expect(await deliverControl(modded, { kind: "message", text: "linked", id: "message-mod" })).toEqual({ outcome: "invoke", ack: "expected" });
    expect(deliveries).toEqual([{ id: "message-mod", message: { action: "message", text: "linked" } }]);
  });

  test("a session the human started gets typed text with no link, and its link when it holds one", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    seedAgent(key, { adapter: "claude", backend: "headless", handle: key }, directory);
    setAgentKind(directory, key, "session");
    seedLiveProcess(directory, key);
    seedStatus(directory, key, { agent: "claude" });
    const submitted: { handle: unknown; text: string }[] = [];
    const backend = new FakePanedBackend();
    const previous = getBackend("headless");
    if (!previous) throw new Error("headless backend is not registered");
    Object.defineProperty(backend, "agentInput", {
      value: {
        shell: "posix",
        submit: answering((handle: unknown, text: string): void => { submitted.push({ handle, text }); }),
        sendKeys: answering(() => undefined),
        focus: answering(() => undefined),
      },
    });
    registerBackend(backend);
    try {
      expect(await deliverControl(key, { kind: "message", text: "typed", id: "message-session" })).toEqual({ outcome: "invoke", ack: "none" });
      expect(submitted).toEqual([{ handle: key, text: "typed" }]);
      const deliveries = captureBridge(key);
      expect(await deliverControl(key, { kind: "message", text: "linked", id: "message-session-link" })).toEqual({ outcome: "invoke", ack: "expected" });
      expect(deliveries).toEqual([{ id: "message-session-link", message: { action: "message", text: "linked" } }]);
      expect(submitted).toHaveLength(1);
    } finally {
      registerBackend(previous);
    }
  });
});

