import { describe, expect, test } from "bun:test";
import { callerAgent, daemonOptions, nextPushes, report, toolRuling, awaitAnswer } from "../extensions/claude/daemon.ts";
import type { ResultOf } from "../src/protocol/methods.ts";
import type { Engine, HttpInit, HttpResponse, PluginOptions } from "../extensions/claude/mod-api.ts";

interface FetchCall {
  readonly url: string;
  readonly init: HttpInit | undefined;
}

interface ReadCall {
  readonly path: string;
}

interface FakeEngine {
  readonly engine: Engine;
  readonly fetches: FetchCall[];
  readonly reads: ReadCall[];
}

const options: PluginOptions = {
  socket: "/o/s",
  port_file: "/o/p",
  token_file: "/o/t",
  retry_ms: 5,
  report_timeout_ms: 500,
  request_timeout_ms: 250,
  event_batch_ms: 7,
  event_chars: 40,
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
    fs: {
      read: (path) => {
        reads.push({ path });
        if (!(path in files)) return Promise.reject(new Error(`missing ${path}`));
        return Promise.resolve(files[path]);
      },
    },
    clock: { sleep: () => Promise.resolve() },
    http: {
      fetch: (url, init) => {
        const index = fetches.length;
        fetches.push({ url, init });
        return fetch(url, init, index);
      },
    },
    prompt: { submit: (input) => Promise.resolve({ text: input.text }) },
    turn: { abort: () => Promise.resolve() },
    session: {
      id: () => Promise.resolve("s1"),
      cwd: () => Promise.resolve("/w"),
      model: () => Promise.resolve("claude-test"),
      info: () => Promise.resolve({ transcriptPath: "/t/s1.jsonl" }),
      waitUntil: () => undefined,
    },
  };
  return { engine, fetches, reads };
}

const toolParams: Parameters<typeof toolRuling>[2] = {
  key: "k",
  cwd: "/w",
  tool: "Bash",
  input: { tool: "Bash", command: "ls" },
  command: "ls",
  env: {},
};

describe("Claude mod daemon link", () => {
  test("awaits an answer through pending and unreachable replies with bounded long polls", async () => {
    const fake = fakeEngine((_url, _init, index) => {
      if (index === 0) return Promise.reject(new Error("restarting"));
      const result = index === 1 ? { state: "pending" } : { state: "answered", answer: "Allow", optionId: "allow" };
      return Promise.resolve(response(JSON.stringify({ kind: "reply", id: 1, result })));
    });
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => false)).toEqual({ answer: "Allow", optionId: "allow" });
    expect(fake.fetches).toHaveLength(3);
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(600_000);
    expect(fake.fetches[0]?.init?.body).toBe('{"id":1,"method":"await-answer","params":{"agentId":"k","questionId":"q","waitMs":599500}}\n');
  });
  test("dropped and stopped questions have no answer", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"reply","id":1,"result":{"state":"dropped"}}\n')));
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => true)).toBeUndefined();
    expect(fake.fetches).toHaveLength(0);
    expect(await awaitAnswer(fake.engine, daemonOptions(options), { agentId: "k", questionId: "q" }, () => false)).toBeUndefined();
  });
  test("maps options and requires the socket", () => {
    expect(daemonOptions(options)).toEqual({ socket: "/o/s", portFile: "/o/p", tokenFile: "/o/t", retryMs: 5, reportTimeoutMs: 500, requestTimeoutMs: 250, eventBatchMs: 7, eventChars: 40 });
    expect(() => daemonOptions({ port_file: "/o/p", token_file: "/o/t", retry_ms: 5, report_timeout_ms: 500, request_timeout_ms: 250 })).toThrow("orch plugin option socket is not set; run orch setup");
  });

  test("uses the request timeout for caller identity", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"reply","id":1,"result":{"id":"agent-1","kind":"agent","space":null,"view":null,"depth":0,"stored":null}}\n')));
    expect(await callerAgent(fake.engine, daemonOptions(options), { launch: null, session: null, pid: 123 })).toBe("agent-1");
    expect(fake.fetches[0]?.init?.timeoutMs).toBe(250);
  });

  test("reports request lines over the socket with ids and timeout", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"reply","id":1,"result":true}\n{"kind":"reply","id":2,"result":true}\n')));
    const accepted = await report(fake.engine, daemonOptions(options), [
      { method: "ack", params: { id: "d1" } },
      { method: "ack", params: { id: "d2" } },
    ]);
    expect(accepted).toBe("accepted");
    expect(fake.fetches).toHaveLength(1);
    expect(fake.fetches[0]).toEqual({
      url: "http://orchd/rpc",
      init: {
        method: "POST",
        body: '{"id":1,"method":"ack","params":{"id":"d1"}}\n{"id":2,"method":"ack","params":{"id":"d2"}}\n',
        timeoutMs: 500,
        socketPath: "/o/s",
      },
    });
  });

  test("distinguishes refused answers from unreachable exchanges", async () => {
    const errorAnswer = fakeEngine(() => Promise.resolve(response('{"kind":"error","id":1,"error":{"message":"no"}}\n')));
    expect(await report(errorAnswer.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("refused");

    const unauthorized = fakeEngine(() => Promise.resolve(response("", 401)));
    expect(await report(unauthorized.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("unreachable");

    const unavailable = fakeEngine(() => Promise.reject(new Error("socket unavailable")));
    expect(await report(unavailable.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("unreachable");
    expect(unavailable.fetches).toHaveLength(1);
    expect(unavailable.reads).toEqual([{ path: "/o/p" }]);
  });

  test("falls back to the advertised loopback port and token", async () => {
    const fake = fakeEngine((url) => {
      if (url === "http://orchd/rpc") return Promise.reject(new Error("socket unavailable"));
      return Promise.resolve(response('{"kind":"reply","id":1,"result":true}\n'));
    }, { "/o/p": "3716\n", "/o/t": "tok\n" });
    expect(await report(fake.engine, daemonOptions(options), [{ method: "ack", params: { id: "d1" } }])).toBe("accepted");
    expect(fake.fetches).toEqual([
      { url: "http://orchd/rpc", init: { method: "POST", body: '{"id":1,"method":"ack","params":{"id":"d1"}}\n', timeoutMs: 500, socketPath: "/o/s" } },
      { url: "http://127.0.0.1:3716/rpc", init: { method: "POST", body: '{"id":1,"method":"ack","params":{"id":"d1"}}\n', timeoutMs: 500, headers: { authorization: "Bearer tok" } } },
    ]);
    expect(fake.reads).toEqual([{ path: "/o/p" }, { path: "/o/t" }]);
  });

  test("resolves all supported tool rulings and rejects missing rulings", async () => {
    const rulings: ResultOf<"tool-gate">[] = [
      { ruling: "run" },
      { ruling: "refuse", reason: "no" },
      { ruling: "lock", command: "orch lock", lockWaitMs: 5 },
    ];
    for (const ruling of rulings) {
      const fake = fakeEngine(() => Promise.resolve(response(`${JSON.stringify({ kind: "reply", id: 1, result: ruling })}\n`)));
      expect(await toolRuling(fake.engine, daemonOptions(options), toolParams)).toEqual(ruling);
      expect(fake.fetches[0]?.init?.timeoutMs).toBe(250);
    }

    const errorLine = fakeEngine(() => Promise.resolve(response('{"kind":"error","id":1,"error":{"message":"no"}}\n')));
    const noRuling = fakeEngine(() => Promise.resolve(response("")));
    await expectRejected(toolRuling(errorLine.engine, daemonOptions(options), toolParams), "orchd gave no ruling on the tool call");
    await expectRejected(toolRuling(noRuling.engine, daemonOptions(options), toolParams), "orchd gave no ruling on the tool call");
  });

  test("attaches and resolves delivery lines from the long poll", async () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"reply","id":1,"result":{"attached":true,"open":0}}\n{"kind":"delivery","delivery":{"id":"d1","message":{"action":"dispatch","text":"go"}}}\n')));
    expect(await nextPushes(fake.engine, daemonOptions(options), [{ method: "attach", params: { key: "k" } }])).toEqual({ deliveries: [
      { id: "d1", message: { action: "dispatch", text: "go" } },
    ], monitor: [], place: undefined });
    expect(fake.fetches).toEqual([{
      url: "http://orchd/next",
      init: { method: "POST", body: '{"id":1,"method":"attach","params":{"key":"k"}}\n', timeoutMs: 600_000, socketPath: "/o/s" },
    }]);
  });

  test("accepts monitor pushes and posts watch and attach in one body", async () => {
    const caller = { launch: "k", session: { harnessId: "claude", sessionId: "s1", pid: 123 }, pid: 123 };
    const requests = [{ method: "watch", params: { caller, place: { seq: 7, log: "test-log" } } }, { method: "attach", params: { key: "k" } }] satisfies Parameters<typeof nextPushes>[2];
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"monitor","seq":8,"line":"done"}\n{"kind":"monitor","seq":"bad","line":"ignored"}\n')));
    expect(await nextPushes(fake.engine, daemonOptions(options), requests)).toEqual({ deliveries: [], monitor: [{ seq: 8, line: "done" }], place: undefined });
    expect(fake.fetches[0]?.init?.body).toBe(requests.map((request, index) => JSON.stringify({ id: index + 1, ...request }) + "\n").join(""));
  });

  test("a watch acknowledgment supplies a cursor without a pushed line", async () => {
    const caller = { launch: "k", session: null, pid: 123 };
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"reply","id":2,"result":{"watching":true,"place":{"seq":7,"log":"test-log"}}}\n')));
    const requests = [{ method: "attach", params: { key: "k" } }, { method: "watch", params: { caller } }] satisfies Parameters<typeof nextPushes>[2];
    expect(await nextPushes(fake.engine, daemonOptions(options), requests)).toEqual({ deliveries: [], monitor: [], place: { seq: 7, log: "test-log" } });
  });

  test("rejects a long poll with no deliveries", () => {
    const fake = fakeEngine(() => Promise.resolve(response('{"kind":"error","id":1,"error":{"message":"unknown agent"}}\n')));
    return expectRejected(nextPushes(fake.engine, daemonOptions(options), [{ method: "attach", params: { key: "k" } }]), "orchd sent no pushes");
  });
});
