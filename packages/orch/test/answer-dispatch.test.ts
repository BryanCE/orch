import { placeHere } from "../src/process-place.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { messageHere } from "../src/daemon/server/handlers/write.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { deliverControl } from "../src/control/dispatch.ts";
import { AgentGoneError } from "../src/control/agent-gone.ts";
import {
  attachLink,
  LinkDetachedError,
  detachLink,
  type AgentLink,
} from "../src/control/agent-links.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedAgent, seedLiveProcess, seedOperator } from "./helpers/agent.ts";
import { pendingQuestion, recordQuestion } from "../src/store/question-rows.ts";
import type { QuestionOption } from "../src/protocol/bridge.ts";
import { awaitAnswer, dropAgentQuestion, listPendingQuestions, recordAgentQuestion } from "../src/daemon/server/handlers/lifecycle.ts";
import { parseRequest } from "../src/protocol/codec.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { testDaemonServices } from "./helpers/services.ts";
import { rejection } from "./helpers/rejection.ts";
import { TEST_HERE } from "./helpers/host.ts";

const originalOrchDir = process.env.ORCH_DIR;
const tempDirs: OrchDir[] = [];
const links: { readonly directory: OrchDir; readonly key: string; readonly link: AgentLink }[] = [];
const DEAD_PID = 0x7fffffff;

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-answer-dispatch-");
  tempDirs.push(dir);
  return dir;
}

function target(): string {
  return mintAgentId();
}

/** The row a message down to an agent carries: who sent it and its text. */
function messageRow(text: string): { from: string; sender: string; text: string } {
  return { from: mintAgentId(), sender: "operator", text };
}

function attach(directory: OrchDir, key: string): BridgeDelivery[] {
  const deliveries: BridgeDelivery[] = [];
  const link: AgentLink = { takes: ["dispatch", "message", "answer", "model"], abort: null, reset: null, push: (delivery): void => { deliveries.push(delivery); }, close: () => undefined };
  attachLink(TEST_HERE, directory, key, link);
  links.push({ directory, key, link });
  return deliveries;
}

/**
 * An asking agent, seeded the way one now exists: the DAEMON owns the pending
 * question, so the answerable record is a `questions` row. The presence `asking`
 * block is still written because presence keeps reporting the agent's STATE, but
 * it is no longer what an answer correlates against.
 */
function settingsFor(directory: OrchDir) {
  return testDaemonServices({ orchDir: directory, settings: {} }).settingsFor(null).settings;
}

function answerStatus(directory: OrchDir, key: string, asking?: { readonly id: string }): void {
  seedAgent(key, { adapter: "pi" }, directory);
  seedLiveProcess(directory, key);
  seedStatus(directory, key, {
    agent: "pi",
    ...(asking === undefined ? {} : { asking: { id: asking.id, question: "question", ts: "now" } }),
  });
  if (asking !== undefined) {
    recordQuestion(directory, { id: asking.id, agentId: key, question: "question", askedAt: Date.now(), options: [], supersede: true });
  }
}

afterEach(() => {
  for (const { directory, key, link } of links.splice(0)) detachLink(TEST_HERE, directory, key, link);
  if (originalOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = originalOrchDir;
  for (const dir of tempDirs.splice(0)) removeTempDir(dir);
});

describe("answer over the bridge", () => {
  test("question choices retain order and deliver the selected id and label", async () => {
    const directory = tempDir();
    const key = target();
    seedOperator(directory);
    answerStatus(directory, key);
    const options: QuestionOption[] = [
      { id: "first", label: "First file", kind: "choice" },
      { id: "second", label: "Second file", kind: "choice" },
    ];
    const request = parseRequest(JSON.stringify({ id: 1, method: "question", params: {
      notice: "question", agentId: key, questionId: "choices", question: "Which file?", askedAt: 1, options,
    } }));
    if ("kind" in request || request.method !== "question") throw new Error("question request refused");
    expect(recordAgentQuestion(directory, request.params)).toEqual({ ok: true });
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);
    const listed = await listPendingQuestions(state, { caller: { launch: null, session: null, pid: process.ppid } });
    expect(listed.questions.map((question) => question.options)).toEqual([options]);
    const deliveries = attach(directory, key);
    const requestWait = parseRequest(JSON.stringify({ id: 2, method: "await-answer", params: { agentId: key, questionId: "choices", waitMs: 1000 } }));
    if ("kind" in requestWait || requestWait.method !== "await-answer") throw new Error("await-answer request refused");
    const waiting = awaitAnswer(directory, requestWait.params);
    const accepted = await messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("2"), true, null);
    expect(await waiting).toEqual({ state: "answered", answer: "Second file", optionId: "second" });
    expect(await awaitAnswer(directory, requestWait.params)).toEqual({ state: "answered", answer: "Second file", optionId: "second" });
    expect(deliveries).toEqual([{ id: accepted.id, message: {
      action: "answer", questionId: "choices", optionId: "second", text: "Second file",
    } }]);
  });

  test("dropping a question prevents an answer", async () => {
    const directory = tempDir();
    const key = target();
    answerStatus(directory, key, { id: "dropped" });
    const request = parseRequest(JSON.stringify({ id: 1, method: "drop-question", params: { agentId: key, questionId: "dropped" } }));
    if ("kind" in request || request.method !== "drop-question") throw new Error("drop-question request refused");
    const waiting = awaitAnswer(directory, { agentId: key, questionId: "dropped", waitMs: 1000 });
    expect(dropAgentQuestion(directory, request.params, () => Date.now())).toEqual({ ok: true });
    expect(await waiting).toEqual({ state: "dropped" });
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);
    expect(await rejection(messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("yes"), true, "dropped")))
      .toEqual(new Error(`${key} is not asking question dropped`));
    expect(() => dropAgentQuestion(directory, { agentId: "missing", questionId: "dropped" }, () => Date.now()))
      .toThrow("question agent missing does not exist");
  });

  test("await-answer returns pending after its wait elapses", async () => {
    const directory = tempDir();
    const key = target();
    answerStatus(directory, key, { id: "pending" });
    const started = Date.now();
    expect(await awaitAnswer(directory, { agentId: key, questionId: "pending", waitMs: 20 })).toEqual({ state: "pending" });
    expect(Date.now() - started).toBeGreaterThanOrEqual(20);
  });

  test("await-answer refuses unknown and foreign question ids", async () => {
    const directory = tempDir();
    const key = target();
    answerStatus(directory, key, { id: "owned" });
    expect(await rejection(awaitAnswer(directory, { agentId: key, questionId: "unknown", waitMs: 20 }))).toEqual(new Error(`question unknown is not a question of ${key}`));
    const other = target();
    expect(await rejection(awaitAnswer(directory, { agentId: other, questionId: "owned", waitMs: 20 }))).toEqual(new Error(`question owned is not a question of ${other}`));
  });

  test("superseding a question wakes every waiter of the old question", async () => {
    const directory = tempDir();
    const key = target();
    answerStatus(directory, key, { id: "old" });
    const params = { agentId: key, questionId: "old", waitMs: 1000 };
    const waiting = [awaitAnswer(directory, params), awaitAnswer(directory, params)];
    recordAgentQuestion(directory, { notice: "question", agentId: key, questionId: "new", question: "Next?", askedAt: Date.now(), options: [] });
    expect(await Promise.all(waiting)).toEqual([{ state: "dropped" }, { state: "dropped" }]);
  });

  test("a question notice refuses unknown option kinds", () => {
    const request = parseRequest(JSON.stringify({ id: 1, method: "question", params: {
      notice: "question", agentId: "agent", questionId: "invalid", question: "Which?", askedAt: 1,
      options: [{ id: "first", label: "First", kind: "unknown" }],
    } }));
    expect("kind" in request && request.kind).toBe("error");
  });

  for (const text of ["2", "3", "yes"]) {
    test(`option question answered with ${text}`, async () => {
      const directory = tempDir();
      process.env.ORCH_DIR = directory;
      const key = target();
      answerStatus(directory, key, { id: "oldest" });
      recordQuestion(directory, { id: "newer", agentId: key, question: "choose", askedAt: Date.now() + 1, options: [], supersede: false });
      recordQuestion(directory, { id: "options", agentId: key, question: "choose", askedAt: 0, options: [
        { id: "first", label: "Allow once", kind: "allow-once" },
        { id: "second", label: "Reject once", kind: "reject-once" },
      ], supersede: false });
      const deliveries = attach(directory, key);
      const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);
      const result = messageHere(state, placeHere(TEST_HERE, directory, key), messageRow(text), true, null);
      if (text !== "2") {
        expect(await rejection(result)).toEqual(new Error("answer with a number from 1 to 2"));
        expect(deliveries).toEqual([]);
        return;
      }
      const accepted = await result;
      expect(accepted).toMatchObject({ accepted: true, ack: "queued" });
      expect(deliveries).toEqual([{ id: accepted.id, message: { action: "answer", questionId: "options", optionId: "second", text: "Reject once" } }]);
    });
  }

  test("free-text question is delivered with no option", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key, { id: "free-text" });
    const deliveries = attach(directory, key);
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);

    const waiting = awaitAnswer(directory, { agentId: key, questionId: "free-text", waitMs: 1000 });
    const accepted = await messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("yes"), true, null);
    expect(await waiting).toEqual({ state: "answered", answer: "yes", optionId: null });
    expect(accepted).toMatchObject({ accepted: true, ack: "queued", answered: true });
    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "answer", questionId: "free-text", optionId: null, text: "yes" } }]);
  });

  test("a message down to an asking agent answers it: answered, an answer delivery, the question settled", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key, { id: "asked" });
    const deliveries = attach(directory, key);
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);

    const accepted = await messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("yes"), true, null);
    expect(accepted).toMatchObject({ accepted: true, answered: true });
    expect(deliveries).toEqual([{ id: accepted.id, message: { action: "answer", questionId: "asked", optionId: null, text: "yes" } }]);
    expect(pendingQuestion(directory, key)).toBeUndefined();
  });

  test("a message with a question id that is not the pending one is refused", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key, { id: "pending-q" });
    const deliveries = attach(directory, key);
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);

    expect(await rejection(messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("yes"), true, "other-q")))
      .toEqual(new Error(`question other-q is not pending for ${key}`));
    expect(deliveries).toEqual([]);
    expect(pendingQuestion(directory, key)?.id).toBe("pending-q");
  });

  test("a message with a question id to an agent that is not asking is refused", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key);
    const deliveries = attach(directory, key);
    const state = idleDaemonState(testDaemonServices({ orchDir: directory, settings: {} }), directory);

    expect(await rejection(messageHere(state, placeHere(TEST_HERE, directory, key), messageRow("yes"), true, "q-1")))
      .toEqual(new Error(`${key} is not asking question q-1`));
    expect(deliveries).toEqual([]);
  });

  test("pushes the answer and its question id", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key, { id: "question-1" });
    const deliveries = attach(directory, key);

    expect(await deliverControl(TEST_HERE, directory, Date.now(), settingsFor(directory), testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, key), { kind: "answer", text: "yes", optionId: null, id: "answer-1" }, (name) => process.env[name]))
      .toEqual({ outcome: "invoke", ack: "expected" });
    expect(deliveries).toEqual([{
      id: "answer-1",
      message: { action: "answer", text: "yes", questionId: "question-1", optionId: null },
    }]);
  });

  test("returns not-asking without pushing", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key);
    const deliveries = attach(directory, key);

    expect(await deliverControl(TEST_HERE, directory, Date.now(), settingsFor(directory), testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, key), { kind: "answer", text: "yes", optionId: null, id: "answer-2" }, (name) => process.env[name]))
      .toEqual({ outcome: "answer", reason: "not-asking", text: `${key} is not asking a question` });
    expect(deliveries).toHaveLength(0);
  });

  test("reports a detached bridge for a live asking agent", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    answerStatus(directory, key, { id: "question-3" });
    expect(await rejection(deliverControl(TEST_HERE, directory, Date.now(), settingsFor(directory), testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, key), { kind: "answer", text: "yes", optionId: null, id: "answer-3" }, (name) => process.env[name])))
      .toBeInstanceOf(LinkDetachedError);
  });

  test("reports a gone asking agent", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    seedStatus(directory, key, {
      agent: "pi",
      pid: DEAD_PID,
      asking: { id: "question-4", question: "question", ts: "now" },
    });
    attach(directory, key);

    expect(await rejection(deliverControl(TEST_HERE, directory, Date.now(), settingsFor(directory), testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, key), { kind: "answer", text: "yes", optionId: null, id: "answer-4" }, (name) => process.env[name])))
      .toBeInstanceOf(AgentGoneError);
  });

  test("answers with a clear absence when the adapter takes no answers", async () => {
    const directory = tempDir();
    process.env.ORCH_DIR = directory;
    const key = target();
    // codex has no bridge that takes answers and does not report prompts, so nothing can carry one.
    // claude reports prompts: its question ends its turn and the answer is typed as the next prompt.
    seedAgent(key, { adapter: "codex" }, directory);
    seedLiveProcess(directory, key);
    seedStatus(directory, key, { agent: "codex" });

    expect(await deliverControl(TEST_HERE, directory, Date.now(), settingsFor(directory), testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, key), { kind: "answer", text: "yes", optionId: null, id: "answer-5" }, (name) => process.env[name])).toEqual({
      outcome: "answer",
      reason: "no-environment-role",
      text: `cannot answer ${key}: adapter codex takes no answers`,
    });
  });
});
