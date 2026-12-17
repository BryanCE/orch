import { hostIdentity } from "../src/hosts/identity.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { testServices } from "./helpers/services.ts";
import { transitionEventFromRow } from "../src/daemon/server/status-events.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { orm } from "../src/store/connection.ts";
import { ensureHarness, insertAgent } from "../src/store/agent-rows.ts";
import { setSpace } from "../src/store/interval-rows.ts";
import { deliver } from "../src/notify/router.ts";
import { notificationText, spaceColor } from "../src/notify/format.ts";
import { prepareWorkerTask, TASK_MAX, workerHeaderFor } from "../src/worker-prompt.ts";
import { removeTempDir, tempOrchDir as freshOrchDir } from "./helpers/tempdir.ts";
import { seedAgent } from "./helpers/agent.ts";
import { statusRow } from "./helpers/presence.ts";
import type { AgentState } from "../src/shared/harness.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { OrchDir } from "../src/types/core.ts";
import { sql } from "drizzle-orm";

const orchDirs: OrchDir[] = [];
const rootOrchDir = orchDirAt(".");

function tempOrchDir(): OrchDir {
  const directory = freshOrchDir("orch-notify-events-");
  orchDirs.push(directory);
  return directory;
}

afterEach(() => {
  while (orchDirs.length > 0) removeTempDir(orchDirs.pop()!);
});

const PALETTE = ["#2563eb", "#16a34a", "#d97706", "#dc2626", "#9333ea", "#0891b2", "#db2777", "#4f46e5"];

/** A1: an event's key is a minted agent id — 10 lowercase alphanumerics and
 *  nothing else. The space travels as its own field, never inside the key. */
const EVENT_KEY = "q7f3m2x9k1";

/** The presence key used for task-shaping cases. It names no registered agent;
 *  what it must never do is carry a plexer or a handle. */
const TASK_KEY = "z4b8n1p7r3";

type FetchFunction = typeof globalThis.fetch;

function fakeFetch(captureBody: (body: string) => void): FetchFunction {
  const implementation = (
    _input: Parameters<FetchFunction>[0],
    init?: Parameters<FetchFunction>[1],
  ): ReturnType<FetchFunction> => {
    const value = init?.body;
    captureBody(typeof value === "string" ? value : JSON.stringify(value ?? ""));
    return Promise.resolve(new Response(null, { status: 200 }));
  };
  return Object.assign(implementation, {
    preconnect: (
      ..._args: Parameters<typeof globalThis.fetch.preconnect>
    ): ReturnType<typeof globalThis.fetch.preconnect> => undefined,
  });
}

type TransitionEvent = Extract<NotifyEvent, { type: "transition" }>;

function event(overrides: Partial<TransitionEvent> = {}): NotifyEvent {
  const base: TransitionEvent = { host: hostIdentity(),
    key: EVENT_KEY,
    space: "w6",
    agent: "w-2",
    tab: null,
    model: null,
    type: "transition",
    oldState: "working",
    newState: "done",
    task: "build the thing",
    ts: "2026-01-01T00:00:00.000Z",
  };
  return { ...base, ...overrides };
}

type TransitionState = Exclude<AgentState, "asking">;
interface TransitionStatus {
  state?: TransitionState;
  task?: string;
  asking?: { question: string };
}

function transition(orchDir: OrchDir, key: string, status: TransitionStatus, previous: AgentState = "working"): NotifyEvent {
  const state: TransitionState = status.asking === undefined ? status.state ?? "done" : "working";
  const task = status.asking === undefined ? status.task : `Q: ${status.asking.question}`;
  return transitionEventFromRow(orchDir, statusRow({ agentId: key, state, task: task ?? null }), previous, state, new Date());
}

function eventTask(value: NotifyEvent | undefined): string | undefined {
  return value && "task" in value ? value.task : undefined;
}

describe("notification and presence event formatting", () => {
  test("spaceColor is stable and returns a palette hex", () => {
    const first = spaceColor("w6");
    expect(spaceColor("w6")).toBe(first);
    expect(PALETTE).toContain(first);
    expect(first).toMatch(/^#[0-9a-f]{6}$/);
  });

  test("nameless events use an identity-derived agent label", () => {
    const after = notificationText(event({ agent: null }), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars }).title;
    expect(after).toContain(EVENT_KEY);
    expect(after).toContain(`w6/agent-${EVENT_KEY}`);
    expect(after).toContain("[w6]");
  });

  test("named events prefer the human name over the harness id", () => {
    expect(notificationText(event({ agent: "pi", name: "ident-hello-1" }), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars }).title)
      .toBe("DONE [w6] ident-hello-1: build the thing");
  });

  test("notificationText pins the canonical done, error, and blocked golden vectors", () => {
    expect(notificationText(event({ lastText: "reported result" }), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars })).toEqual({
      title: "DONE [w6] w-2: reported result",
      body: "DONE [w6] w-2: reported result\nSpace: w6 (#2563eb)\nTask: build the thing",
    });
    expect(notificationText(event(), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars }).title).toBe("DONE [w6] w-2: build the thing");
    expect(notificationText(event({ newState: "error", task: "old task", lastError: "build exploded" }), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars })).toEqual({
      title: "ERROR [w6] w-2: build exploded",
      body: "ERROR [w6] w-2: build exploded\nSpace: w6 (#2563eb)\nTask: old task",
    });
    expect(notificationText(event({ newState: "blocked", task: "Q: need approval" }), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars })).toEqual({
      title: "BLOCKED [w6] w-2: need approval",
      body: "BLOCKED [w6] w-2: need approval\nSpace: w6 (#2563eb)",
    });
  });

  test("message notification titles contain delivered mail text", () => {
    const title = notificationText({ host: hostIdentity(),
      key: EVENT_KEY,
      space: "w6",
      agent: "w-2",
      tab: null,
      model: null,
      type: "message",
      newState: "message",
      dispatchId: "dispatch-1",
      mail: { id: "mail-1", from: "worker", text: "hello orchestrator" },
      ts: "2026-01-01T00:00:00.000Z",
    }, { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars }).title;
    expect(title).toContain("worker: hello orchestrator");
  });

  test("webhook payload includes space and spaceColor", async () => {
    let body = "";
    const originalFetch = globalThis.fetch;
    globalThis.fetch = fakeFetch((value) => { body = value; });
    try {
      const delivered = await deliver(rootOrchDir, testServices({ orchDir: rootOrchDir, settings: {} }).settings.current(), { id: "webhook", on: ["done"], url: "https://example.test/hook" }, event());
      expect(delivered).toBe(true);
    } finally {
      globalThis.fetch = originalFetch;
    }
    expect(JSON.parse(body)).toEqual({
      title: "DONE [w6] w-2: build the thing",
      body: "DONE [w6] w-2: build the thing\nSpace: w6 (#2563eb)\nTask: build the thing",
      space: "w6",
      spaceColor: spaceColor("w6"),
      // Every event names the host its agent runs on.
      host: hostIdentity().name,
      key: EVENT_KEY,
      agent: "w-2",
      name: null,
      tab: null,
      model: null,
      oldState: "working",
      newState: "done",
      task: "build the thing",
      cost: null,
      ts: "2026-01-01T00:00:00.000Z",
      lastError: null,
      // (key, seq) is the event's identity for dedup; direct sink deliveries
      // outside the daemon carry no ordinal.
      seq: null,
    });
  });

  test("presence eventTask strips worker preamble, truncates plain tasks, and formats questions", () => {
    const orchDir = tempOrchDir();
    seedAgent(TASK_KEY, { name: "worker" }, orchDir);
    const dispatched = `${workerHeaderFor(undefined)}\n\nbuild the real thing`;
    expect(eventTask(transition(orchDir, TASK_KEY, { state: "done", task: dispatched }))).toBe("build the real thing");

    const longTask = "x".repeat(100);
    expect(eventTask(transition(orchDir, TASK_KEY, { state: "done", task: longTask }))).toBe(`${"x".repeat(77)}...`);
    const longDispatched = `${workerHeaderFor(undefined)}\n\n${"x".repeat(TASK_MAX + 20)}`;
    expect(prepareWorkerTask(longDispatched)).toBe(`${"x".repeat(TASK_MAX - 3)}...`);
    expect(eventTask(transition(orchDir, TASK_KEY, { state: "done", task: longDispatched }))).toBe(`${"x".repeat(77)}...`);
    expect(eventTask(transition(orchDir, TASK_KEY, { state: "working", asking: { question: "  Need   approval?  " } }))).toBe("Q: Need approval?");
  });

  // A1: the event's space is COMPOSED from the agent's own environment satellite,
  // never parsed out of the presence key.
  test("transitionEventFromRow composes the space from the agent's environment", () => {
    const orchDir = tempOrchDir();
    const registeredKey = "spacedagn1";
    ensureHarness(orchDir, "pi", "pi");
    insertAgent(orchDir, { host: hostIdentity(), id: registeredKey, spawnedBy: null, harnessId: "pi", cwd: orchDir, name: "spaced", createdAt: 1 });
    orm(orchDir).run(sql`INSERT OR IGNORE INTO spaces (id, name, created_at) VALUES (${"registry-space"}, ${"registry-space"}, ${1})`);
    setSpace(orchDir, registeredKey, 1, "registry-space");
    const withSpace = transition(orchDir, registeredKey, { state: "done" });
    expect(withSpace?.space).toBe("registry-space");
    // Not an identity key: a status row always references its agent, so a row for a key the
    // store holds no agent for names no host and is refused.
    expect(() => transition(orchDir, "p3", { state: "done" })).toThrow("p3 names no agent the store holds");
  });
});
