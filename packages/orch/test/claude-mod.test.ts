import { describe, expect, test } from "bun:test";
import { register } from "../extensions/claude/index.ts";
import type { Engine, HttpInit, HttpResponse, On, PromptSubmitResult, ToolCallInput, TurnCompleteInput, Events, Hooks, TurnStepInput } from "../extensions/claude/mod-api.ts";
import type { BridgeDelivery } from "../src/shared/bridge-message.ts";
import type { ResultOf } from "../src/daemon/client/protocol.ts";
import { isRecord } from "../src/json.ts";

interface RequestLine { method: string; params: Record<string, unknown> }
function requests(body: string | undefined): RequestLine[] {
  return (body ?? "").split("\n").filter(Boolean).map((line) => {
    const value: unknown = JSON.parse(line);
    if (!isRecord(value) || typeof value.method !== "string" || !isRecord(value.params)) throw new Error("bad request");
    return { method: value.method, params: value.params };
  });
}
function fixture(key: string | null = "k") {
  const hooks: Partial<Hooks> = {};
  const catches: Partial<Hooks> = {};
  const on: On = (name, hook) => {
    hooks[name] = hook;
    return { catch: (handler) => { catches[name] = handler; } };
  };
  const calls: { url: string; init: HttpInit | undefined }[] = [];
  const submitted: { text: string; asUser?: true; wait?: boolean }[] = [];
  const waits: PromiseLike<unknown>[] = [];
  const deliveries: BridgeDelivery[] = [];
  const aborted: { turnId: string }[] = [];
  let receive: ((text: string) => void) | undefined;
  const sleeps: number[] = [];
  const env: Record<string, string> = key === null ? {} : { ORCH_AGENT_ID: key };
  const control: { ruling: ResultOf<"tool-gate">; entered?: PromptSubmitResult; reject: boolean; reportFailures: number; reportRefusals: number } = { ruling: { ruling: "run" }, reject: false, reportFailures: 0, reportRefusals: 0 };
  const engine: Engine = {
    env: { get: (name) => Promise.resolve(env[name]) },
    process: { hookEnv: () => Promise.resolve({ CLAUDE_PID: "123" }) },
    fs: { read: () => Promise.resolve(undefined) },
    clock: { sleep: (ms) => { sleeps.push(ms); return Promise.resolve(undefined); } },
    http: { fetch: async (url, init): Promise<HttpResponse> => {
      calls.push({ url, init });
      if (control.reject) throw new Error("offline");
      const lines = requests(init?.body);
      if (url.endsWith("/next")) {
        const delivery = deliveries.shift();
        const text = delivery === undefined ? await new Promise<string>((resolve) => { receive = resolve; }) : JSON.stringify({ delivery });
        receive = undefined;
        return { ok: true, status: 200, text: `${text}\n` };
      }
      if (control.reportFailures > 0) { control.reportFailures--; throw new Error("offline once"); }
      if (control.reportRefusals > 0) { control.reportRefusals--; return { ok: true, status: 200, text: '{"id":1,"error":{"message":"refused"}}\n' }; }
      return { ok: true, status: 200, text: lines.map((line, i) => JSON.stringify({ id: i + 1, result: line.method === "tool-gate" ? control.ruling : { ok: true } })).join("\n") };
    } },
    turn: { abort: (input) => { aborted.push(input); return Promise.resolve(); } },
    prompt: { submit: (input) => { submitted.push(input); return Promise.resolve(control.entered ?? { text: input.text }); } },
    session: { id: () => Promise.resolve("s1"), cwd: () => Promise.resolve("/w"), model: () => Promise.resolve("claude-test"), info: () => Promise.resolve({ transcriptPath: "/t/s1.jsonl" }), waitUntil: (work) => { waits.push(work); } },
  };
  register(on, { socket: "/o/orchd.sock", port_file: "/o/orchd.port", token_file: "/o/orchd.token", retry_ms: 5, report_timeout_ms: 500 });
  async function invoke<K extends keyof Events>(name: K, event: Events[K][0], next: (event: Events[K][0]) => Promise<Events[K][1]>) {
    const hook = hooks[name];
    if (hook === undefined) throw new Error(`missing ${name}`);
    const tracked = Object.assign((input: Events[K][0]) => { tracked.called = true; return next(input); }, { called: false });
    try {
      return await hook(engine, event, tracked);
    } catch (error) {
      const handler = catches[name];
      if (handler === undefined) throw error;
      return handler(engine, event, tracked);
    }
  }
  const all = () => calls.flatMap((call) => requests(call.init?.body));
  const by = (method: string) => all().filter((line) => line.method === method).map((line) => line.params);
  const start = () => invoke("session.start", { cwd: "/w", isInteractive: true }, () => Promise.resolve(undefined));
  const turn = (event: TurnCompleteInput) => invoke("turn.complete", event, () => Promise.resolve(undefined));
  async function step(event: TurnStepInput): Promise<TurnStepInput[]> {
    const seen: TurnStepInput[] = [];
    const hook = hooks["turn.step"];
    if (hook === undefined) throw new Error("missing turn.step");
    const stream = hook(engine, event, async function* (input) { seen.push(input); yield input; });
    for await (const chunk of stream) expect(chunk).toBe(seen[0]);
    return seen;
  }
  const deliver = (delivery: BridgeDelivery) => {
    if (receive === undefined) throw new Error("no pending attach");
    receive(JSON.stringify({ delivery }));
  };
  const monitor = (seq: number, line: string) => {
    if (receive === undefined) throw new Error("no pending watch");
    receive(JSON.stringify({ monitor: { seq, line } }));
  };
  return { invoke, start, turn, step, all, by, calls, submitted, waits, deliveries, env, control, aborted, deliver, monitor, sleeps, engine };
}
async function until(predicate: () => boolean): Promise<void> {
  const deadline = Date.now() + 1000;
  while (!predicate()) {
    if (Date.now() >= deadline) throw new Error("timed out waiting for reports");
    await new Promise((resolve) => setTimeout(resolve, 1));
  }
}
const usage = { input_tokens: 1, output_tokens: 2, cache_read_input_tokens: 3, cache_creation_input_tokens: 4 };
const delivery = (action: "dispatch" | "steer", id = "d1"): BridgeDelivery => ({ id, message: { action, text: "do it" } });

describe("Claude mod", () => {
  test("monitor lines enter a turn as plugin text and advance the next watch cursor", async () => {
    const f = fixture(null); await f.start();
    f.monitor(42, "worker done");
    await until(() => f.by("watch").length === 2);
    expect(f.submitted).toEqual([{ text: "worker done", wait: false }]);
    expect(f.by("watch")[0]).not.toHaveProperty("since");
    expect(f.by("watch")[1]).toMatchObject({ since: 42, caller: { launch: null } });
    expect(f.all().every((request) => request.method === "watch")).toBe(true);
  });
  test("unreachable reports retry the same batch before the next report", async () => {
    const f = fixture(); await f.start();
    await until(() => f.by("report-status").length === 1);
    f.control.reportFailures = 1;
    for (const text of ["first", "second"]) {
      await f.invoke("prompt.submit", { text, origin: { kind: "composer" } }, () => Promise.resolve({ text }));
    }
    await until(() => f.by("report-prompt").length === 3);
    expect(f.by("report-prompt").map((request) => request.prompt)).toEqual(["first", "first", "second"]);
    expect(f.sleeps).toEqual([5]);
  });
  test("a refused report is not retried and does not block the next report", async () => {
    const f = fixture(); await f.start();
    await until(() => f.by("report-status").length === 1);
    f.control.reportRefusals = 1;
    for (const text of ["first", "second"]) {
      await f.invoke("prompt.submit", { text, origin: { kind: "composer" } }, () => Promise.resolve({ text }));
    }
    await until(() => f.by("report-prompt").length === 2);
    expect(f.by("report-prompt").map((request) => request.prompt)).toEqual(["first", "second"]);
    expect(f.sleeps).toEqual([]);
  });
  test("1: unowned sessions watch but make no reports or tool gate calls", async () => {
    const f = fixture(null);
    await f.start();
    let next = 0;
    await f.invoke("tool.call", { tool: "Bash", command: "ls" }, () => { next++; return Promise.resolve(undefined); });
    await f.invoke("turn.complete", { answer: "done", reason: "answer" }, () => { next++; return Promise.resolve(undefined); });
    expect(next).toBe(2);
    expect(f.calls).toHaveLength(1);
    expect(f.calls[0]?.url).toBe("http://orchd/next");
    expect(f.all()).toEqual([{ method: "watch", params: { caller: { launch: null, session: { harnessId: "claude", sessionId: "s1", pid: 123 }, pid: 123 } } }]);
  });
  test("2: start reports identity and attaches", async () => {
    const f = fixture(); await f.start();
    await until(() => f.by("report-status").length === 1);
    expect(f.by("report-status")[0]).toMatchObject({ key: "k", status: { state: "idle", model: { provider: "anthropic", id: "claude-test" }, sessionId: "s1", sessionPath: "/t/s1.jsonl" } });
    const body = f.calls.find((call) => call.url.endsWith("/next"))?.init?.body;
    expect(requests(body).map((request) => request.method)).toEqual(["watch", "attach"]);
    expect(body).toContain('"params":{"key":"k"}');
  });
  for (const action of ["dispatch", "steer"] satisfies ("dispatch" | "steer")[]) {
    test(`${action === "dispatch" ? 3 : 4}: ${action} delivery`, async () => {
      const f = fixture(); f.deliveries.push(delivery(action)); await f.start();
      await until(() => f.by("report-prompt").length === 1);
      expect(f.by("ack")).toEqual([{ id: "d1" }]);
      expect(f.submitted).toEqual([action === "steer" ? { text: "do it", asUser: true, wait: false } : { text: "do it", asUser: true }]);
      expect(f.by("report-prompt")).toEqual([{ key: "k", prompt: "do it", delivery: { id: "d1", action } }]);
      expect(f.all().map((line) => line.method).indexOf("ack")).toBeLessThan(f.all().map((line) => line.method).indexOf("report-prompt"));
    });
    test(`5: dropped ${action}`, async () => {
      const f = fixture(); f.control.entered = { drop: "stopped" }; f.deliveries.push(delivery(action)); await f.start();
      await until(() => f.by("report-status").length === 2);
      const status = f.by("report-status")[1]?.status;
      expect(status).toMatchObject({ lastError: `Claude did not take the ${action}: stopped` });
      if (!isRecord(status)) throw new Error("missing status");
      expect(status.state).toBe(action === "dispatch" ? "error" : undefined);
      expect(f.by("report-prompt")).toEqual([]);
    });
  }
  test("6: duplicate delivery is acknowledged twice, submitted once", async () => {
    const f = fixture(); f.deliveries.push(delivery("dispatch"), delivery("dispatch")); await f.start();
    await until(() => f.by("ack").length === 2 && f.by("report-prompt").length === 1);
    expect(f.submitted).toHaveLength(1);
  });
  test("abort targets the main turn without an ack", async () => {
    const f = fixture(); await f.start();
    await f.invoke("turn.start", { text: "work", turnId: "main" }, () => Promise.resolve(undefined));
    await f.invoke("turn.start", { text: "subtask", turnId: "sub", agentId: "child" }, () => Promise.resolve(undefined));
    f.deliver({ id: "abort1", message: { action: "abort" } });
    await until(() => f.aborted.length === 1);
    expect(f.aborted).toEqual([{ turnId: "main" }]);
    expect(f.by("ack")).toEqual([]);
  });
  test("abort with no running turn does nothing", async () => {
    const f = fixture(); f.deliveries.push({ id: "abort1", message: { action: "abort" } });
    await f.start();
    await until(() => f.calls.filter((call) => call.url.endsWith("/next")).length === 2);
    expect(f.aborted).toEqual([]);
    expect(f.by("ack")).toEqual([]);
  });
  test("waiting reports asking and busy clears it", async () => {
    const f = fixture(); await f.start();
    await f.invoke("session.state", { status: "waiting", waitingFor: "permission prompt" }, (event) => {
      expect(event).toEqual({ status: "waiting", waitingFor: "permission prompt" });
      return Promise.resolve(undefined);
    });
    await f.invoke("session.state", { status: "busy" }, () => Promise.resolve(undefined));
    await until(() => f.by("report-status").length === 3);
    expect(f.by("report-status").slice(1)).toMatchObject([
      { status: { state: "asking", blockedMessage: "Claude waits for: permission prompt" } },
      { status: { state: "working", blockedMessage: null } },
    ]);
  });
  test("waiting then idle leaves reporting to turn completion", async () => {
    const f = fixture(); await f.start();
    await f.invoke("session.state", { status: "waiting", waitingFor: "permission prompt" }, () => Promise.resolve(undefined));
    await f.invoke("session.state", { status: "idle" }, () => Promise.resolve(undefined));
    await until(() => f.by("report-status").length === 2);
    expect(f.by("report-status").slice(1)).toMatchObject([
      { status: { state: "asking", blockedMessage: "Claude waits for: permission prompt" } },
    ]);
  });
  test("7: completion reports result and cumulative usage", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "All done.", reason: "answer", usage });
    await until(() => f.by("report-result").length === 1);
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "done", lastText: "All done.", tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 }, turns: 1 } });
    expect(f.by("report-result")[0]).toMatchObject({ key: "k", result: { text: "All done.", sessionPath: "/t/s1.jsonl" } });
    expect(f.waits).toHaveLength(1);
    await f.turn({ answer: "Again.", reason: "answer", usage });
    await until(() => f.by("report-result").length === 2);
    expect(f.by("report-status")[2]).toMatchObject({ status: { turns: 2, tokens: { input: 2, output: 4, cacheRead: 6, cacheWrite: 8 } } });
    const methods = f.all().map((line) => line.method);
    expect(methods.indexOf("report-result")).toBeGreaterThan(methods.lastIndexOf("report-status", methods.indexOf("report-result")));
  });
  test("8: question waits instead of reporting a result", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "Which file?", reason: "answer" });
    await until(() => f.by("question").length === 1);
    expect(f.by("question")[0]).toMatchObject({ agentId: "k", question: "Which file?" });
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "asking" } });
    expect(f.by("report-result")).toEqual([]);
    expect(f.all().map((line) => line.method).slice(-2)).toEqual(["question", "report-status"]);
  });
  test("9: aborted, error and refusal", async () => {
    const f = fixture(); await f.start();
    await f.turn({ answer: "", reason: "aborted" });
    await f.turn({ answer: "", reason: "error" });
    await f.turn({ answer: "", reason: "refusal", refusal: { category: "c", explanation: "e" } });
    await until(() => f.by("report-status").length === 4);
    expect(f.by("report-status")[1]).toMatchObject({ status: { state: "aborted" } });
    expect(f.by("report-status")[2]).toMatchObject({ status: { state: "error", lastError: "Claude ended the turn on an API error" } });
    expect(f.by("report-status")[3]).toMatchObject({ status: { state: "error", lastError: "Claude refused the turn: e" } });
  });
  test("10: subagent completion is ignored", async () => {
    const f = fixture(); await f.start(); await until(() => f.by("report-status").length === 1);
    const before = f.calls.length;
    await f.turn({ agentId: "sub", answer: "Done.", reason: "answer" });
    expect(f.calls).toHaveLength(before);
  });
  test("11: only outside non-command prompts are reported", async () => {
    const f = fixture(); await f.start();
    await f.invoke("prompt.submit", { text: "hello", origin: { kind: "composer" } }, (event) => Promise.resolve({ text: event.text }));
    await until(() => f.by("report-prompt").length === 1);
    await f.invoke("prompt.submit", { text: "plugin", origin: { kind: "plugin" } }, (event) => Promise.resolve({ text: event.text }));
    await f.invoke("prompt.submit", { text: "/clear", command: { name: "clear", args: "" }, origin: { kind: "composer" } }, (event) => Promise.resolve({ text: event.text }));
    expect(f.by("report-prompt")).toEqual([{ key: "k", prompt: "hello", delivery: null }]);
  });
  test("12: clear resets turns; other session ends do nothing", async () => {
    const f = fixture(); await f.start(); await f.turn({ answer: "Done.", reason: "answer", usage });
    await until(() => f.by("report-result").length === 1);
    await f.invoke("session.end", { reason: "clear", sessionId: "s1" }, () => Promise.resolve(undefined));
    await until(() => f.by("report-status").length === 3);
    expect(f.by("report-status")[2]).toMatchObject({ status: { state: "idle" } });
    await f.turn({ answer: "Done.", reason: "answer", usage });
    await until(() => f.by("report-status").length === 4);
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
    await until(() => f.by("control-outcome").length === 1);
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
    await until(() => f.by("control-outcome").length === 1);
    expect(f.by("control-outcome")[0]?.applied).toEqual({ model: "bare-model" });
    expect(f.by("ack")).toEqual([]);
    const event = { turnId: "t", index: 0, model: "old", effort: 3, messageCount: 1 };
    expect(await f.step(event)).toEqual([{ ...event, model: "bare-model" }]);
  });
  test("13: tool rulings rewrite, refuse, bypass and fail closed", async () => {
    const f = fixture(); await f.start(); await until(() => f.by("report-status").length === 1);
    f.control.ruling = { ruling: "lock", command: "L", lockWaitMs: 1000 };
    const call = { tool: "Bash", command: "bun test" };
    const next: ToolCallInput[] = [];
    await f.invoke("tool.call", call, (event) => { next.push(event); return Promise.resolve(undefined); });
    expect(f.by("tool-gate")).toEqual([{ key: "k", cwd: "/w", tool: "Bash", input: call, command: "bun test", env: {} }]);
    expect(next).toEqual([{ tool: "Bash", command: "L", timeout: 121000 }]);
    f.control.ruling = { ruling: "refuse", reason: "no" };
    expect(await f.invoke("tool.call", call, (event) => { next.push(event); return Promise.resolve(undefined); })).toEqual({ deny: "no" });
    expect(next).toHaveLength(1);
    const before = f.calls.length;
    await f.invoke("tool.call", { tool: "Read" }, () => Promise.resolve(undefined));
    expect(f.calls).toHaveLength(before);
    f.control.reject = true;
    const denied = await f.invoke("tool.call", call, () => Promise.reject(new Error("must not run")));
    if (!isRecord(denied) || typeof denied.deny !== "string") throw new Error("missing denial");
    expect(denied.deny.startsWith("orch could not rule on this tool call")).toBe(true);
  });
});
