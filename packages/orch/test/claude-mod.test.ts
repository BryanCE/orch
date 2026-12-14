import { describe, expect, test } from "bun:test";
import { register } from "../extensions/claude/mod.ts";
import { HTTP_MAX_TIMEOUT_MS, type Engine, type HttpInit, type HttpResponse, type On, type PromptSubmitResult, type ToolCallInput, type TurnCompleteInput, type Events, type Hooks, type TurnStepInput, type Hook, type PermissionRequestResult } from "../extensions/claude/mod-api.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import type { ResultOf } from "../src/protocol/methods.ts";
import type { RPC_ERROR } from "../src/protocol/lines.ts";
import { HTTP_VERBS, routeMatcher, routeParams } from "../src/protocol/routes.ts";
import { ROUTES } from "../src/protocol/route-table.ts";
import { CALLER_HEADER } from "../src/protocol/http.ts";
import { isRecord } from "../src/json.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { until } from "./helpers/until.ts";
import type { z } from "zod";

interface RequestLine { method: string; params: Record<string, unknown> }
const MATCH_ROUTE = routeMatcher(ROUTES);
const REPORT_TIMEOUT_MS = 500;
/** The wait every long poll asks for: the HTTP maximum less the report timeout. */
const POLL_WAIT_MS = HTTP_MAX_TIMEOUT_MS - REPORT_TIMEOUT_MS;
const OK_RESULT: ResultOf<"ack"> = { ok: true };
const REFUSED: z.infer<typeof RPC_ERROR> = { code: "INVALID_PARAMS", message: "refused" };
const NO_PUSHES: ResultOf<"await-pushes"> = { place: null, deliveries: [], monitor: [] };

/** The method and params one REST call carries, read back the way orchd's router reads them. */
function decode(url: string, init: HttpInit | undefined): RequestLine {
  const target = new URL(url);
  const verb = HTTP_VERBS.find((candidate) => candidate === init?.method?.toLowerCase());
  if (verb === undefined) throw new Error(`bad verb ${init?.method}`);
  const match = MATCH_ROUTE(verb, target.pathname);
  if (typeof match === "string") throw new Error(`${verb} ${target.pathname}: ${match}`);
  const body: unknown = init?.body === undefined || init.body === "" ? {} : JSON.parse(init.body);
  if (!isRecord(body)) throw new Error("bad body");
  const callerHeader = init?.headers?.[CALLER_HEADER];
  const caller: unknown = callerHeader === undefined ? undefined : JSON.parse(callerHeader);
  return { method: match.method, params: routeParams(match.method, { query: target.searchParams, body, pathParams: match.pathParams, caller }) };
}
function reply(result: unknown): HttpResponse {
  return { ok: true, status: 200, text: JSON.stringify(result) };
}
async function callHook<Input, Output>(hook: Hook<Input, Output> | undefined, caught: Hook<Input, Output> | undefined, engine: Engine, event: Input, next: (event: Input) => Promise<Output>, signal: { aborted: boolean }): Promise<Output> {
  if (hook === undefined) throw new Error("missing hook");
  const tracked = Object.assign((input: Input) => { tracked.called = true; return next(input); }, { called: false, signal });
  try { return await hook(engine, event, tracked); }
  catch (error) {
    if (caught === undefined) throw error;
    return caught(engine, event, tracked);
  }
}
/** orchd's whole answer to `self`: an agent once it has an id, the human before. */
function selfAnswer(id: string | null): ResultOf<"self"> {
  return { id, kind: id === null ? "operator" : "agent", space: null, view: null, depth: 0, stored: null };
}

function fixture(key: string | null = "k", isInteractive = true) {
  const hooks: Partial<Hooks> = {};
  const catches: Partial<Hooks> = {};
  const on: On = (name, hook) => {
    hooks[name] = hook;
    return { catch: (handler) => { catches[name] = handler; } };
  };
  const calls: { url: string; init: HttpInit | undefined; request: RequestLine }[] = [];
  const submitted: { text: string; asUser?: true; wait?: boolean }[] = [];
  const waits: PromiseLike<unknown>[] = [];
  const deliveries: BridgeDelivery[] = [];
  const aborted: { turnId: string }[] = [];
  const signal = { aborted: false };
  const answers: ResultOf<"await-answer">[] = [];
  let answerPending: ((answer: ResultOf<"await-answer">) => void) | undefined;
  let receive: ((pushes: ResultOf<"await-pushes">) => void) | undefined;
  const sleeps: number[] = [];
  const env: Record<string, string> = key === null ? {} : { [LAUNCH_ENV]: key };
  const hookEnv: Record<string, string> = { CLAUDE_PID: "123" };
  const control: { ruling: ResultOf<"tool-gate">; selfId: string | null; entered?: PromptSubmitResult; reject: boolean; reportFailures: number; reportRefusals: number } = { ruling: { ruling: "run" }, selfId: null, reject: false, reportFailures: 0, reportRefusals: 0 };
  const engine: Engine = {
    env: { get: (name) => Promise.resolve(env[name]) },
    process: { hookEnv: () => Promise.resolve(hookEnv) },
    fs: { read: () => Promise.resolve(undefined) },
    // A real timer turn, so a retry loop that never stops fails its test and does not spin.
    clock: { sleep: (ms) => { sleeps.push(ms); return new Promise((resolve) => { setTimeout(() => { resolve(undefined); }, 0); }); } },
    http: { fetch: async (url, init): Promise<HttpResponse> => {
      const request = decode(url, init);
      calls.push({ url, init, request });
      if (control.reject) throw new Error("offline");
      if (request.method === "await-pushes") {
        const queued = isRecord(request.params.attach) ? deliveries.splice(0) : [];
        const pushes = queued.length > 0 ? { ...NO_PUSHES, deliveries: queued } : await new Promise<ResultOf<"await-pushes">>((resolve) => { receive = resolve; });
        receive = undefined;
        return reply(pushes);
      }
      if (request.method === "await-answer") {
        const answer = answers.shift() ?? await new Promise<ResultOf<"await-answer">>((resolve) => { answerPending = resolve; });
        answerPending = undefined;
        return reply(answer);
      }
      if (request.method === "drop-question") answerPending?.({ state: "dropped" });
      if (control.reportFailures > 0) { control.reportFailures--; throw new Error("offline once"); }
      if (control.reportRefusals > 0) { control.reportRefusals--; return { ok: false, status: 400, text: JSON.stringify(REFUSED) }; }
      if (request.method === "tool-gate") return reply(control.ruling);
      if (request.method === "self") return reply(selfAnswer(control.selfId));
      return reply(OK_RESULT);
    } },
    turn: { abort: (input) => { aborted.push(input); return Promise.resolve(); } },
    prompt: { submit: (input) => { submitted.push(input); return Promise.resolve(control.entered ?? { text: input.text }); } },
    session: { id: () => Promise.resolve("s1"), cwd: () => Promise.resolve("/w"), model: () => Promise.resolve("claude-test"), info: () => Promise.resolve({ transcriptPath: "/t/s1.jsonl" }), waitUntil: (work) => { waits.push(work); } },
  };
  register(on, { socket: "/o/orchd.sock", port_file: "/o/orchd.port", token_file: "/o/orchd.token", retry_ms: 5, report_timeout_ms: REPORT_TIMEOUT_MS, request_timeout_ms: 250, event_batch_ms: 7, event_chars: 40, report_text_chars: 120 });
  /** Run the `*` hook on one event, as the engine does for every event. */
  const any = (name: string, event: unknown): unknown => {
    const hook = hooks["*"];
    if (hook === undefined) throw new Error("missing * hook");
    return hook(engine, event, Object.assign((input: unknown) => Promise.resolve(input), { event: name }));
  };
  const invokers: { [K in keyof Events]: (event: Events[K][0], next: (event: Events[K][0]) => Promise<Events[K][1]>) => Promise<Events[K][1]> } = {
    "session.start": (event, next) => callHook(hooks["session.start"], catches["session.start"], engine, event, next, signal),
    "session.end": (event, next) => callHook(hooks["session.end"], catches["session.end"], engine, event, next, signal),
    "classic.Notification": (event, next) => callHook(hooks["classic.Notification"], catches["classic.Notification"], engine, event, next, signal),
    "turn.start": (event, next) => callHook(hooks["turn.start"], catches["turn.start"], engine, event, next, signal),
    "turn.complete": (event, next) => callHook(hooks["turn.complete"], catches["turn.complete"], engine, event, next, signal),
    "classic.Stop": (event, next) => callHook(hooks["classic.Stop"], catches["classic.Stop"], engine, event, next, signal),
    "prompt.submit": (event, next) => callHook(hooks["prompt.submit"], catches["prompt.submit"], engine, event, next, signal),
    "tool.call": (event, next) => callHook(hooks["tool.call"], catches["tool.call"], engine, event, next, signal),
    "classic.PermissionRequest": (event, next) => callHook(hooks["classic.PermissionRequest"], catches["classic.PermissionRequest"], engine, event, next, signal),
  };
  function invoke<K extends keyof Events>(name: K, event: Events[K][0], next: (event: Events[K][0]) => Promise<Events[K][1]>) {
    return invokers[name](event, next);
  }
  const all = () => calls.map((call) => call.request);
  const by = (method: string) => all().filter((line) => line.method === method).map((line) => line.params);
  const start = () => invoke("session.start", { cwd: "/w", isInteractive }, () => Promise.resolve(undefined));
  const turn = (event: TurnCompleteInput) => invoke("turn.complete", event, () => Promise.resolve(undefined));
  async function step(event: TurnStepInput): Promise<TurnStepInput[]> {
    const seen: TurnStepInput[] = [];
    const hook = hooks["turn.step"];
    if (hook === undefined) throw new Error("missing turn.step");
    const stream = hook(engine, event, async function* (input) { seen.push(input); yield await Promise.resolve(input); });
    for await (const chunk of stream) expect(chunk).toBe(seen[0]);
    return seen;
  }
  /** Answer the pending long poll of the session's watch and delivery link. */
  const push = (pushes: Partial<ResultOf<"await-pushes">>, pending: string) => {
    if (receive === undefined) throw new Error(`no pending ${pending}`);
    receive({ ...NO_PUSHES, ...pushes });
  };
  const deliver = (delivery: BridgeDelivery) => { push({ deliveries: [delivery] }, "attach"); };
  const monitor = (seq: number, line: string) => { push({ monitor: [{ seq, line }] }, "watch"); };
  return { invoke, any, start, turn, step, all, by, calls, submitted, waits, deliveries, env, control, aborted, deliver, monitor, sleeps, engine, answers, signal, hookEnv,
    watchAnswer: (seq: number) => { push({ place: { seq, log: "test-log" } }, "watch"); },
    answer: (value: ResultOf<"await-answer">) => { if (answerPending === undefined) throw new Error("no pending answer"); answerPending(value); } };
}
const usage = { input_tokens: 1, output_tokens: 2, cache_read_input_tokens: 3, cache_creation_input_tokens: 4 };
const delivery = (action: "dispatch" | "message", id = "d1"): BridgeDelivery => ({ id, message: { action, text: "do it" } });

describe("Claude mod", () => {
  test("an agent without CLAUDE_PID still reports and attaches without a watch", async () => {
    const f = fixture(); delete f.hookEnv.CLAUDE_PID;
    await f.start();
    await until("the reports", () => f.by("report-status").length === 1 && f.by("await-pushes").length === 1);
    expect(f.by("await-pushes")).toEqual([{ attach: { key: "k" }, waitMs: POLL_WAIT_MS }]);
  });
  test("a non-agent without CLAUDE_PID starts no loop", async () => {
    const f = fixture(null); delete f.hookEnv.CLAUDE_PID;
    await f.start();
    expect(f.calls).toEqual([]);
  });
  test("a watch answer anchors the next poll before any monitor line", async () => {
    const f = fixture(null); await f.start();
    f.watchAnswer(7);
    await until("the reports", () => f.by("await-pushes").length === 2);
    expect(f.by("await-pushes")[1]).toMatchObject({ watch: { place: { seq: 7, log: "test-log" } } });
    expect(f.submitted).toEqual([]);
  });
  test("headless questions report asking in the notice batch and working after an answer", async () => {
    const f = fixture("k", false); await f.start();
    f.answers.push({ state: "answered", answer: "One", optionId: "0" });
    const input = [{ question: "Which?", options: [{ label: "One" }] }];
    await f.invoke("tool.call", { tool: "AskUserQuestion", questions: input }, () => { throw new Error("no dialog"); });
    await until("the reports", () => f.by("report-status").some((params) => isRecord(params.status) && params.status.state === "working"));
    const sent = f.all();
    const asked = sent.findIndex((line) => line.method === "question");
    expect(sent[asked + 1]).toMatchObject({ method: "report-status", params: { status: { state: "asking", blockedMessage: "Which?" } } });
    expect(f.by("report-status").map((params) => params.status)).toMatchObject([{ state: "idle" }, { state: "asking" }, { state: "working", blockedMessage: null }]);
  });
  const questions = [{ question: "Which?", options: [{ label: "One" }, { label: "Two" }] }];
  test("orch answers an interactive question while its dialog remains pending", async () => {
    const f = fixture(); await f.start();
    f.answers.push({ state: "answered", answer: "Two", optionId: "1" });
    let opened = false;
    const result = await f.invoke("tool.call", { tool: "AskUserQuestion", questions }, () => { opened = true; return new Promise(() => undefined); });
    expect(opened).toBe(true);
    expect(result).toEqual({ result: { questions, answers: { "Which?": "Two" } } });
    expect(f.by("question")[0]).toMatchObject({ question: "Which?", options: [{ id: "0", label: "One", kind: "choice" }, { id: "1", label: "Two", kind: "choice" }] });
  });
  test("the dialog answering first drops the orch question", async () => {
    const f = fixture(); await f.start();
    const result = await f.invoke("tool.call", { tool: "AskUserQuestion", questions }, () => Promise.resolve({ result: "pane answer" }));
    expect(result).toEqual({ result: "pane answer" });
    await until("the reports", () => f.by("drop-question").length === 1);
    expect(f.by("drop-question")[0]?.questionId).toBe(f.by("question")[0]?.questionId);
  });
  test("a headless question never opens a dialog", async () => {
    const f = fixture("k", false); await f.start();
    f.answers.push({ state: "answered", answer: "One", optionId: "0" });
    const result = await f.invoke("tool.call", { tool: "AskUserQuestion", questions }, () => { throw new Error("no dialog"); });
    expect(result).toEqual({ result: { questions, answers: { "Which?": "One" } } });
  });
  test("a permission without a decision asks orch and returns the selected rules", async () => {
    const f = fixture(); await f.start();
    const suggestions = [{ type: "addRules" }];
    f.answers.push({ state: "answered", answer: "Allow always", optionId: "always" });
    const result = await f.invoke("classic.PermissionRequest", { tool_name: "Bash", tool_input: { command: "ls" }, permission_suggestions: suggestions }, () => Promise.resolve({}));
    expect(result).toEqual({ decision: { behavior: "allow", updatedPermissions: suggestions } });
    const notice = f.by("question")[0];
    expect(notice?.options).toEqual([{ id: "allow", label: "Allow", kind: "allow-once" }, { id: "always", label: "Allow always", kind: "allow-always" }, { id: "reject", label: "Reject", kind: "reject-once" }]);
  });
  test("a permission decision beneath passes through with no question", async () => {
    const f = fixture(); await f.start();
    const beneath: PermissionRequestResult = { decision: { behavior: "allow" } };
    expect(await f.invoke("classic.PermissionRequest", { tool_name: "Bash", tool_input: {} }, () => Promise.resolve(beneath))).toBe(beneath);
    expect(f.by("question")).toEqual([]);
  });
  test("a waiting question consumes answer deliveries as acknowledgments only", async () => {
    const f = fixture("k", false); await f.start();
    const pending = f.invoke("tool.call", { tool: "AskUserQuestion", questions }, () => { throw new Error("no dialog"); });
    await until("the reports", () => f.by("await-answer").length === 1);
    const questionId = f.by("question")[0]?.questionId;
    if (typeof questionId !== "string") throw new Error("no question");
    f.deliver({ id: "answer1", message: { action: "answer", text: "One", questionId, optionId: "0" } });
    await until("the reports", () => f.by("ack").length === 1);
    expect(f.submitted).toEqual([]);
    expect(f.by("report-prompt")).toEqual([]);
    f.answer({ state: "answered", answer: "One", optionId: "0" });
    await pending;
  });
  test("a tool call that settles drops the question of its permission prompt", async () => {
    const f = fixture(); await f.start();
    let settle: (() => void) | undefined;
    const call = f.invoke("tool.call", { tool: "Read" }, () => new Promise((resolve) => { settle = () => { resolve({ result: undefined }); }; }));
    const asked = f.invoke("classic.PermissionRequest", { tool_name: "Read", tool_input: {} }, () => Promise.resolve({}));
    await until("the reports", () => f.by("await-answer").length === 1);
    settle?.();
    await call;
    await until("the reports", () => f.by("drop-question").length === 1);
    expect(await asked).toEqual({});
    expect(f.by("drop-question")[0]?.questionId).toBe(f.by("question")[0]?.questionId);
  });
  test("monitor lines enter a turn as plugin text and advance the next watch cursor", async () => {
    const f = fixture(null); await f.start();
    f.watchAnswer(7);
    await until("the reports", () => f.by("await-pushes").length === 2);
    f.monitor(42, "worker done");
    await until("the reports", () => f.submitted.length === 1);
    await until("the reports", () => f.by("await-pushes").length === 3);
    expect(f.submitted).toEqual([{ text: "worker done", wait: false }]);
    expect(f.by("await-pushes")[0]?.watch).not.toHaveProperty("place");
    expect(f.by("await-pushes")[2]).toMatchObject({ watch: { place: { seq: 42, log: "test-log" }, caller: { launch: null } } });
    expect(f.all().every((request) => request.method === "await-pushes")).toBe(true);
  });
  test("unreachable reports retry the same batch before the next report", async () => {
    const f = fixture(); await f.start();
    await until("the reports", () => f.by("report-status").length === 1);
    f.control.reportFailures = 1;
    for (const text of ["first", "second"]) {
      await f.invoke("prompt.submit", { text, origin: { kind: "composer" } }, () => Promise.resolve({ text }));
    }
    await until("the reports", () => f.by("report-prompt").length === 3);
    expect(f.by("report-prompt").map((request) => request.prompt)).toEqual(["first", "first", "second"]);
    expect(f.sleeps).toEqual([5]);
  });
  test("a refused report is not retried and does not block the next report", async () => {
    const f = fixture(); await f.start();
    await until("the reports", () => f.by("report-status").length === 1);
    f.control.reportRefusals = 1;
    for (const text of ["first", "second"]) {
      await f.invoke("prompt.submit", { text, origin: { kind: "composer" } }, () => Promise.resolve({ text }));
    }
    await until("the reports", () => f.by("report-prompt").length === 2);
    expect(f.by("report-prompt").map((request) => request.prompt)).toEqual(["first", "second"]);
    expect(f.sleeps).toEqual([]);
  });
  test("1: a session orchd never registered watches, asks who it is, and makes no reports or tool gate calls", async () => {
    const f = fixture(null);
    await f.start();
    let next = 0;
    await f.invoke("tool.call", { tool: "Bash", command: "ls" }, () => { next++; return Promise.resolve({ result: undefined }); });
    await f.invoke("turn.complete", { answer: "done", reason: "answer" }, () => { next++; return Promise.resolve(undefined); });
    expect(next).toBe(2);
    expect(f.calls[0]?.url).toBe(`http://orchd${ROUTES["await-pushes"].path}`);
    const caller = { launch: null, session: { harnessId: "claude", sessionId: "s1", pid: 123 }, pid: 123 };
    expect(f.all()).toEqual([{ method: "await-pushes", params: { watch: { caller }, waitMs: POLL_WAIT_MS } }, { method: "self", params: { caller } }]);
  });
  test("2: start reports identity and attaches", async () => {
    const f = fixture(); await f.start();
    await until("the reports", () => f.by("report-status").length === 1);
    expect(f.by("report-status")[0]).toMatchObject({ key: "k", status: { state: "idle", model: { provider: "anthropic", id: "claude-test" }, sessionId: "s1", sessionPath: "/t/s1.jsonl" } });
    expect(f.by("await-pushes")[0]).toMatchObject({ watch: { caller: { launch: "k" } }, attach: { key: "k" } });
  });
  for (const action of ["dispatch", "message"] satisfies ("dispatch" | "message")[]) {
    test(`${action === "dispatch" ? 3 : 4}: ${action} delivery`, async () => {
      const f = fixture(); f.deliveries.push(delivery(action)); await f.start();
      await until("the reports", () => f.by("report-prompt").length === 1);
      expect(f.by("ack")).toEqual([{ id: "d1" }]);
      expect(f.submitted).toEqual([action === "message" ? { text: "do it", asUser: true, wait: false } : { text: "do it", asUser: true }]);
      expect(f.by("report-prompt")).toEqual([{ key: "k", prompt: "do it", delivery: { id: "d1", action } }]);
      expect(f.all().map((line) => line.method).indexOf("ack")).toBeLessThan(f.all().map((line) => line.method).indexOf("report-prompt"));
    });
    test(`5: dropped ${action}`, async () => {
      const f = fixture(); f.control.entered = { drop: "stopped" }; f.deliveries.push(delivery(action)); await f.start();
      await until("the reports", () => f.by("report-status").length === 2);
      const status = f.by("report-status")[1]?.status;
      expect(status).toMatchObject({ lastError: `Claude did not take the ${action}: stopped` });
      if (!isRecord(status)) throw new Error("missing status");
      expect(status.state).toBe(action === "dispatch" ? "error" : undefined);
      expect(f.by("report-prompt")).toEqual([]);
    });
  }
  test("6: duplicate delivery is acknowledged twice, submitted once", async () => {
    const f = fixture(); f.deliveries.push(delivery("dispatch"), delivery("dispatch")); await f.start();
    await until("the reports", () => f.by("ack").length === 2 && f.by("report-prompt").length === 1);
    expect(f.submitted).toHaveLength(1);
  });
  test("abort targets the main turn without an ack", async () => {
    const f = fixture(); await f.start();
    await f.invoke("turn.start", { text: "work", turnId: "main" }, () => Promise.resolve(undefined));
    await f.invoke("turn.start", { text: "subtask", turnId: "sub", agentId: "child" }, () => Promise.resolve(undefined));
    f.deliver({ id: "abort1", message: { action: "abort" } });
    await until("the reports", () => f.aborted.length === 1);
    expect(f.aborted).toEqual([{ turnId: "main" }]);
    expect(f.by("ack")).toEqual([]);
  });
  test("abort with no running turn does nothing", async () => {
    const f = fixture(); f.deliveries.push({ id: "abort1", message: { action: "abort" } });
    await f.start();
    await until("the reports", () => f.by("await-pushes").length === 2);
    expect(f.aborted).toEqual([]);
    expect(f.by("ack")).toEqual([]);
  });
  test("a notice that Claude waits on a person reports asking, and an idle notice reports nothing", async () => {
    const f = fixture(); await f.start();
    await f.invoke("classic.Notification", { message: "Claude needs your permission to use Bash", notification_type: "permission_prompt" }, () => Promise.resolve(undefined));
    await f.invoke("classic.Notification", { message: "Claude is waiting for your input", notification_type: "idle_prompt" }, () => Promise.resolve(undefined));
    await until("the reports", () => f.by("report-status").length === 2);
    expect(f.by("report-status").slice(1)).toMatchObject([
      { status: { state: "asking", blockedMessage: "Claude needs your permission to use Bash" } },
    ]);
  });
  test("7: completion reports result and cumulative usage", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "All done.", reason: "answer", usage });
    await until("the reports", () => f.by("report-result").length === 1);
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "done", lastText: "All done.", tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 }, turns: 1 } });
    expect(f.by("report-result")[0]).toMatchObject({ key: "k", result: { text: "All done.", sessionPath: "/t/s1.jsonl" } });
    expect(f.waits).toHaveLength(1);
    await f.turn({ answer: "Again.", reason: "answer", usage });
    await until("the reports", () => f.by("report-result").length === 2);
    expect(f.by("report-status")[2]).toMatchObject({ status: { turns: 2, tokens: { input: 2, output: 4, cacheRead: 6, cacheWrite: 8 } } });
    const methods = f.all().map((line) => line.method);
    // The result lands before the done status that settles the run.
    expect(methods.indexOf("report-result")).toBeLessThan(methods.indexOf("report-status", methods.indexOf("report-result")));
  });
  test("a turn that stops with work in flight reports working, and the turn that work wakes settles the run", async () => {
    const f = fixture(); await f.start();
    await f.invoke("classic.Stop", { background_tasks: [{ id: "b1" }], session_crons: [] }, () => Promise.resolve(undefined));
    await f.turn({ answer: "Started the build.", reason: "answer", usage });
    await until("the reports", () => f.by("report-status").length === 2);
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "working", lastText: "Started the build.", turns: 1 } });
    expect(f.by("report-result")).toEqual([]);
    await f.invoke("classic.Stop", { background_tasks: [], session_crons: [{ id: "c1" }] }, () => Promise.resolve(undefined));
    await f.turn({ answer: "Waiting on the cron.", reason: "answer", usage });
    await until("the reports", () => f.by("report-status").length === 3);
    expect(f.by("report-status")[2]).toMatchObject({ status: { state: "working" } });
    await f.invoke("classic.Stop", { background_tasks: [], session_crons: [] }, () => Promise.resolve(undefined));
    await f.turn({ answer: "Build passed.", reason: "answer", usage });
    await until("the reports", () => f.by("report-result").length === 1);
    expect(f.by("report-status")[3]).toMatchObject({ status: { state: "done", lastText: "Build passed.", turns: 3 } });
    expect(f.by("report-result")[0]).toMatchObject({ result: { text: "Build passed." } });
  });
  test("8: question waits instead of reporting a result", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "Which file?", reason: "answer" });
    await until("the reports", () => f.by("question").length === 1);
    expect(f.by("question")[0]).toMatchObject({ agentId: "k", question: "Which file?", options: [] });
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "asking" } });
    expect(f.by("report-result")).toEqual([]);
    expect(f.all().map((line) => line.method).slice(-2)).toEqual(["question", "report-status"]);
  });
  test("9: aborted, error and refusal", async () => {
    const f = fixture(); await f.start();
    await f.turn({ answer: "", reason: "aborted" });
    await f.turn({ answer: "", reason: "error" });
    await f.turn({ answer: "", reason: "refusal", refusal: { category: "c", explanation: "e" } });
    await until("the reports", () => f.by("report-status").length === 4);
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "aborted" } });
    expect(f.by("report-status")[2]).toMatchObject({ status: { state: "error", lastError: "Claude ended the turn on an API error" } });
    expect(f.by("report-status")[3]).toMatchObject({ status: { state: "error", lastError: "Claude refused the turn: e" } });
  });
  test("10: subagent completion is ignored", async () => {
    const f = fixture(); await f.start(); await until("the reports", () => f.by("report-status").length === 1);
    const before = f.calls.length;
    await f.turn({ agentId: "sub", answer: "Done.", reason: "answer" });
    expect(f.calls).toHaveLength(before);
  });
  test("11: only outside non-command prompts are reported", async () => {
    const f = fixture(); await f.start();
    await f.invoke("prompt.submit", { text: "hello", origin: { kind: "composer" } }, (event) => Promise.resolve({ text: event.text }));
    await until("the reports", () => f.by("report-prompt").length === 1);
    await f.invoke("prompt.submit", { text: "plugin", origin: { kind: "plugin" } }, (event) => Promise.resolve({ text: event.text }));
    await f.invoke("prompt.submit", { text: "/clear", command: { name: "clear", args: "" }, origin: { kind: "composer" } }, (event) => Promise.resolve({ text: event.text }));
    expect(f.by("report-prompt")).toEqual([{ key: "k", prompt: "hello", delivery: null }]);
  });
  test("12: clear resets turns; other session ends do nothing", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "Done.", reason: "answer", usage });
    await until("the reports", () => f.by("report-result").length === 1);
    await f.invoke("session.end", { reason: "clear", sessionId: "s1" }, () => Promise.resolve(undefined));
    await until("the reports", () => f.by("report-status").length === 3);
    expect(f.by("report-status")[2]).toMatchObject({ status: { state: "idle" } });
    await f.turn({ answer: "Done.", reason: "answer", usage });
    await until("the reports", () => f.by("report-status").length === 4);
    expect(f.by("report-status")[3]).toMatchObject({ status: { turns: 1, tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 } } });
    const before = f.calls.length;
    await f.invoke("session.end", { reason: "other", sessionId: "s1" }, () => Promise.resolve(undefined));
    expect(f.calls).toHaveLength(before);
  });
  test("a failed tool guard refuses before next is called", async () => {
    const f = fixture(); await f.start();
    const call = { get tool(): string { throw new Error("guard failed"); } };
    expect(await f.invoke("tool.call", call, () => Promise.reject(new Error("must not run")))).toEqual({ deny: "orch: the tool gate failed" });
  });
  test("a model delivery pins main-loop steps and reports its outcome without an ack", async () => {
    const f = fixture();
    f.deliveries.push({ id: "model1", message: { action: "model", model: "some-model:high" } });
    await f.start();
    await until("the reports", () => f.by("control-outcome").length === 1);
    expect(f.by("ack")).toEqual([]);
    expect(f.by("control-outcome")).toEqual([{ id: "model1", key: "k", command: "model", requested: { model: "some-model:high" }, applied: { model: "some-model", thinking: "high" } }]);
    const event = { turnId: "t", index: 0, model: "old", messageCount: 1 };
    expect(await f.step(event)).toEqual([{ ...event, model: "some-model", effort: "high" }]);
    const child = { ...event, agentId: "child" };
    expect((await f.step(child))[0]).toBe(child);
  });
  test("steps without a pin pass through unchanged", async () => {
    const f = fixture(); await f.start();
    const event = { turnId: "t", index: 0, model: "old", effort: 3, messageCount: 1 };
    expect((await f.step(event))[0]).toBe(event);
  });
  test("a bare model delivery reports no thinking key and preserves step effort", async () => {
    const f = fixture();
    f.deliveries.push({ id: "model2", message: { action: "model", model: "bare-model" } });
    await f.start();
    await until("the reports", () => f.by("control-outcome").length === 1);
    expect(f.by("control-outcome")[0]?.applied).toEqual({ model: "bare-model" });
    expect(f.by("ack")).toEqual([]);
    const event = { turnId: "t", index: 0, model: "old", effort: 3, messageCount: 1 };
    expect(await f.step(event)).toEqual([{ ...event, model: "bare-model" }]);
  });
  test("13: tool rulings rewrite, refuse, bypass and fail closed", async () => {
    const f = fixture(); await f.start(); await until("the reports", () => f.by("report-status").length === 1);
    f.control.ruling = { ruling: "lock", command: "L", lockWaitMs: 1000 };
    const call = { tool: "Bash", command: "bun test" };
    const next: ToolCallInput[] = [];
    await f.invoke("tool.call", call, (event) => { next.push(event); return Promise.resolve({ result: undefined }); });
    expect(f.by("tool-gate")).toEqual([{ key: "k", cwd: "/w", tool: "Bash", input: call, command: "bun test", env: {} }]);
    expect(next).toEqual([{ tool: "Bash", command: "L", timeout: 121000 }]);
    f.control.ruling = { ruling: "refuse", reason: "no" };
    expect(await f.invoke("tool.call", call, (event) => { next.push(event); return Promise.resolve({ result: undefined }); })).toEqual({ deny: "no" });
    expect(next).toHaveLength(1);
    const before = f.calls.length;
    await f.invoke("tool.call", { tool: "Read" }, () => Promise.resolve({ result: undefined }));
    expect(f.calls).toHaveLength(before);
    f.control.reject = true;
    const denied = await f.invoke("tool.call", call, () => Promise.reject(new Error("must not run")));
    if (!("deny" in denied)) throw new Error("missing denial");
    expect(denied.deny.startsWith("orch could not rule on this tool call")).toBe(true);
  });
  test("a tool ruling orchd did not receive is asked again, and the second answer rules the call", async () => {
    const f = fixture(); await f.start(); await until("the reports", () => f.by("report-status").length === 1);
    f.control.ruling = { ruling: "lock", command: "L", lockWaitMs: 1000 };
    f.control.reportFailures = 1;
    const call = { tool: "Bash", command: "bun test" };
    const next: ToolCallInput[] = [];
    await f.invoke("tool.call", call, (event) => { next.push(event); return Promise.resolve({ result: undefined }); });
    expect(f.by("tool-gate")).toHaveLength(2);
    expect(next).toEqual([{ tool: "Bash", command: "L", timeout: 121000 }]);
  });
  test("a session orch did not launch is gated once orchd knows it; one orchd never registered runs as it is", async () => {
    const f = fixture(null); await f.start();
    const call = { tool: "Bash", command: "ssh -V" };
    const ran: ToolCallInput[] = [];
    const run = (event: ToolCallInput) => { ran.push(event); return Promise.resolve({ result: undefined }); };
    f.control.ruling = { ruling: "refuse", reason: "no" };
    await f.invoke("tool.call", call, run);
    expect(f.by("tool-gate")).toEqual([]);
    expect(ran).toEqual([call]);
    f.control.selfId = "joined";
    expect(await f.invoke("tool.call", call, run)).toEqual({ deny: "no" });
    expect(f.by("tool-gate")).toEqual([{ key: "joined", cwd: "/w", tool: "Bash", input: call, command: "ssh -V", env: {} }]);
    expect(ran).toHaveLength(1);
    await f.invoke("tool.call", call, run);
    expect(f.by("self")).toHaveLength(2);
  });
  test("the events of an agent's session reach orchd in one report after the batch delay", async () => {
    const f = fixture(); await f.start();
    const call = { tool: "Bash", command: "bun test", session_id: "s1" };
    // Both arrive inside one batch delay.
    const passed = f.any("tool.call", call);
    void f.any("prompt.submit", { text: "x".repeat(60), origin: { kind: "composer" } });
    expect(await passed).toBe(call);
    await until("the reports", () => f.by("report-harness-event").length === 1);
    expect(f.sleeps).toContain(7);
    const [report] = f.by("report-harness-event");
    expect(report?.key).toBe("k");
    const events = Array.isArray(report?.events) ? report.events.filter(isRecord) : [];
    expect(events.map(({ event, summary }) => ({ event, summary }))).toEqual([
      { event: "tool.call", summary: "tool=Bash command=bun test" },
      { event: "prompt.submit", summary: `text=${"x".repeat(32)}...` },
    ]);
    expect(events.every(({ at }) => typeof at === "number" && Number.isInteger(at))).toBe(true);
  });
  test("an event the engine keeps for itself is passed on and never reported", async () => {
    const f = fixture(); await f.start();
    const before = f.calls.length;
    const fetched = { url: `http://orchd${ROUTES.status.path}` };
    expect(await f.any("http.fetch", fetched)).toBe(fetched);
    expect(await f.any("clock.sleep", { ms: 5 })).toEqual({ ms: 5 });
    await Promise.resolve();
    expect(f.calls).toHaveLength(before);
    expect(f.sleeps).not.toContain(7);
  });
  test("a turn's end sends the events that wait at once and holds the exit for them", async () => {
    const f = fixture(); await f.start();
    const held = f.waits.length;
    await f.any("turn.complete", { answer: "ok", reason: "answer" });
    expect(f.waits).toHaveLength(held + 1);
    await until("the reports", () => f.by("report-harness-event").length === 1);
    expect(f.sleeps).not.toContain(7);
  });
  test("a session that is no orch agent reports no events", async () => {
    const f = fixture(null); await f.start();
    await f.any("tool.call", { tool: "Bash", command: "ls" });
    await f.any("turn.complete", { answer: "ok", reason: "answer" });
    expect(f.by("report-harness-event")).toEqual([]);
  });
});
