import { describe, expect, test } from "bun:test";
import { callerAgent, daemonOptions, nextPushes, report, toolRuling, awaitAnswer } from "../extensions/claude/daemon.ts";
import { ROUTES } from "../src/protocol/route-table.ts";
import type { ResultOf } from "../src/protocol/methods.ts";
import type { Engine, HttpInit, HttpResponse, PluginOptions } from "../extensions/claude/mod-api.ts";

const OK_RESULT: ResultOf<"ack"> = { ok: true };

interface FetchCall {
  readonly url: string;
  readonly init: HttpInit | undefined;
}

interface ReadCall { readonly path: string }
interface FakeEngine { readonly engine: Engine; readonly fetches: FetchCall[]; readonly reads: ReadCall[] }

const options: PluginOptions = {
  socket: "/o/s", port_file: "/o/p", token_file: "/o/t", retry_ms: 5,
  report_timeout_ms: 500, request_timeout_ms: 250, event_batch_ms: 7, event_chars: 40, report_text_chars: 120,
};

function response(text: string, status = 200): HttpResponse {
  return { status, ok: status >= 200 && status < 300, text };
}

async function expectRejected(promise: Promise<unknown>, message: string): Promise<void> {
  try {
    await promise;
  } catch (error: unknown) {
    if (error instanceof Error && error.message === message) return;
    throw error;
  }
  throw new Error(`expected rejection: ${message}`);
}

function fakeEngine(
  fetch: (url: string, init: HttpInit | undefined, index: number) => Promise<HttpResponse>,
  files: Readonly<Record<string, unknown>> = {},
): FakeEngine {
  const fetches: FetchCall[] = [];
  const reads: ReadCall[] = [];
  const engine: Engine = {
    env: { get: () => Promise.resolve(undefined) },
    process: { hookEnv: () => Promise.resolve({ CLAUDE_PID: "123" }) },
    fs: { read: (path) => {
      reads.push({ path });
      if (!(path in files)) return Promise.reject(new Error(`missing ${path}`));
      return Promise.resolve(files[path]);
    } },
    clock: { sleep: () => Promise.resolve() },
    http: { fetch: (url, init) => {
      const index = fetches.length;
      fetches.push({ url, init });
      return fetch(url, init, index);
    } },
    prompt: { submit: (input) => Promise.resolve({ text: input.text }) },
    turn: { abort: () => Promise.resolve() },
    session: {
      id: () => Promise.resolve("s1"), cwd: () => Promise.resolve("/w"), model: () => Promise.resolve("claude-test"),
      info: () => Promise.resolve({ transcriptPath: "/t/s1.jsonl" }), waitUntil: () => undefined,
    },
  };
  return { engine, fetches, reads };
}

const toolParams: Parameters<typeof toolRuling>[2] = {
  key: "k", cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "ls" }, command: "ls", env: {},
};

describe("Claude mod daemon REST link", () => {
  test("long-polls answers through pending and unreachable replies", async () => {
    const fake = fakeEngine((_url, _init, index) => {
      if (index === 0) return Promise.reject(new Error("restarting"));
      const result = index === 1 ? { state: "pending" } : { state: "answered", answer: "Allow", optionId: "allow" };
      return Promise.resolve(response(JSON.stringify(result)));
    });
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => false)).toEqual({ answer: "Allow", optionId: "allow" });
    expect(fake.fetches).toHaveLength(3);
    expect(fake.fetches[0]?.url).toContain(ROUTES["await-answer"].path.replace("{agentId}", "k").replace("{questionId}", "q"));
    expect(fake.fetches[0]?.init?.method).toBe(ROUTES["await-answer"].verb.toUpperCase());
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(600_000);
  });

  test("dropped and stopped questions have no answer", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"state":"dropped"}')));
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => true)).toBeUndefined();
    expect(fake.fetches).toHaveLength(0);
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => false)).toBeUndefined();
  });

  test("maps options and requires the socket", () => {
    expect(daemonOptions(options)).toEqual({ socket: "/o/s", portFile: "/o/p", tokenFile: "/o/t", retryMs: 5, reportTimeoutMs: 500, requestTimeoutMs: 250, eventBatchMs: 7, eventChars: 40, reportTextChars: 120 });
    expect(() => daemonOptions({ port_file: "/o/p", token_file: "/o/t", retry_ms: 5, report_timeout_ms: 500, request_timeout_ms: 250 })).toThrow("orch plugin option socket is not set; run orch setup");
  });

  test("uses the request timeout for caller identity", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"id":"agent-1","kind":"agent","space":null,"view":null,"depth":0,"stored":null}')));
    expect(await callerAgent(fake.engine, daemonOptions(options), { launch: null, session: null, pid: 123 })).toBe("agent-1");
    expect(fake.fetches[0]?.url).toContain(ROUTES.self.path);
    expect(fake.fetches[0]?.init?.headers?.["orch-caller"]).toBeDefined();
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(250);
  });

  test("reports each request over its REST route with timeout", async () => {
    const fake = fakeEngine((_url, init) => {
      expect(init?.method).toBe(ROUTES.ack.verb.toUpperCase());
      expect(init?.body).toBe("{}");
      return Promise.resolve(response(JSON.stringify(OK_RESULT)));
    });
    const accepted = await report(fake.engine, daemonOptions(options), [
      { method: "ack", params: { id: "d1" } },
      { method: "ack", params: { id: "d2" } },
    ]);
    expect(accepted).toBe("accepted");
    expect(fake.fetches.map((fetch) => fetch.url)).toEqual(["d1", "d2"].map((id) => `http://orchd${ROUTES.ack.path.replace("{id}", id)}`));
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(500);
  });

  test("distinguishes explicit REST refusals from unreachable calls", async () => {
    const refused = fakeEngine(() => Promise.resolve(response('{"code":"UNKNOWN_AGENT","message":"no"}', 404)));
    expect(await report(refused.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("refused");
    await expectRejected(toolRuling(refused.engine, daemonOptions(options), toolParams), "UNKNOWN_AGENT: no");

    const unauthorized = fakeEngine(() => Promise.resolve(response("", 401)));
    expect(await report(unauthorized.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("refused");
    const unavailable = fakeEngine(() => Promise.reject(new Error("socket unavailable")));
    expect(await report(unavailable.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("unreachable");
    expect(unavailable.reads).toEqual([{ path: "/o/p" }]);
  });

  test("falls back to the advertised loopback port and token", async () => {
    const fake = fakeEngine((url, _init, _index) => {
      if (url.startsWith("http://orchd")) return Promise.reject(new Error("socket unavailable"));
      return Promise.resolve(response(JSON.stringify(OK_RESULT)));
    }, { "/o/p": "3716\n", "/o/t": "tok\n" });
    expect(await report(fake.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("accepted");
    expect(fake.fetches[0]?.url).toBe(`http://orchd${ROUTES.ack.path.replace("{id}", "d1")}`);
    expect(fake.fetches[1]?.url).toBe(`http://127.0.0.1:3716${ROUTES.ack.path.replace("{id}", "d1")}`);
    expect(fake.fetches[1]?.init?.headers?.authorization).toBe("Bearer tok");
    expect(fake.reads).toEqual([{ path: "/o/p" }, { path: "/o/t" }]);
  });

  test("resolves tool rulings from REST JSON", async () => {
    const rulings: ResultOf<"tool-gate">[] = [
      { ruling: "run" }, { ruling: "refuse", reason: "no" }, { ruling: "lock", command: "orch lock", lockWaitMs: 5 },
    ];
    for (const ruling of rulings) {
      const fake = fakeEngine(() => Promise.resolve(response(JSON.stringify(ruling))));
      expect(await toolRuling(fake.engine, daemonOptions(options), toolParams)).toEqual(ruling);
      expect(fake.fetches[0]?.init?.timeoutMs).toBe(250);
      expect(fake.fetches[0]?.url).toContain(ROUTES["tool-gate"].path.replace("{key}", "k"));
    }
  });

  test("long-polls deliveries and monitor lines through the await-pushes route", async () => {
    const result: ResultOf<"await-pushes"> = { place: null, deliveries: [{ id: "d1", message: { action: "dispatch", text: "go" } }], monitor: [] };
    const fake = fakeEngine(() => Promise.resolve(response(JSON.stringify(result))));
    const pushes = await nextPushes(fake.engine, daemonOptions(options), { attach: { key: "k" }, waitMs: 599_500 });
    expect(pushes).toEqual({ deliveries: result.deliveries, monitor: [], place: undefined });
    expect(fake.fetches[0]?.url).toContain(ROUTES["await-pushes"].path);
    expect(fake.fetches[0]?.init?.method).toBe(ROUTES["await-pushes"].verb.toUpperCase());
    expect(fake.fetches[0]?.init?.body ?? "").toContain('"waitMs":599500');
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(600_000);
  });

  test("returns an empty long-poll result when no pushes arrive", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"place":null,"deliveries":[],"monitor":[]}')));
    expect(await nextPushes(fake.engine, daemonOptions(options), { attach: { key: "k" }, waitMs: 599_500 })).toEqual({ place: undefined, deliveries: [], monitor: [] });
  });
});
