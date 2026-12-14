// A session's first report waits for its agent's row in one held request, then sends the report once.
// These run a fake orchd on a real unix socket in a temp orch dir.
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { createServer, type Server, type Socket } from "node:net";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { reportUntilAccepted } from "../src/daemon/client/socket.ts";
import { isRecord } from "../src/json.ts";
import type { ParamsOf } from "../src/protocol/methods.ts";
import { removeTempDir, tempOrchDir as mintTempOrchDir } from "./helpers/tempdir.ts";

/** What the fake orchd answers one method with: an ok reply, or an error line. */
type Answer = { readonly kind: "reply"; readonly result: Record<string, unknown> } | { readonly kind: "error" };

const directories: OrchDir[] = [];
const servers: Server[] = [];
const sockets: Socket[] = [];
const requested: string[] = [];
const caller = { launch: null, session: null, pid: 1 };
const reporter = { key: "agent-one", caller };
const report: ParamsOf<"report-status"> = { key: "agent-one", status: { state: "idle" } };
const LONG_POLL_MS = 60_000;

function tempOrchDir(): OrchDir {
  const directory = mintTempOrchDir("orch-report-until-");
  directories.push(directory);
  return directory;
}

/** Listen on the orch dir's unix socket, answering each request by its method. */
async function serve(directory: OrchDir, answer: (method: string) => Answer): Promise<void> {
  const server = createServer((socket) => {
    sockets.push(socket);
    socket.setEncoding("utf8");
    let buffer = "";
    socket.on("data", (chunk: string) => {
      buffer += chunk;
      let newline = buffer.indexOf("\n");
      while (newline >= 0) {
        const parsed: unknown = JSON.parse(buffer.slice(0, newline));
        buffer = buffer.slice(newline + 1);
        newline = buffer.indexOf("\n");
        if (!isRecord(parsed) || typeof parsed.id !== "number" || typeof parsed.method !== "string") continue;
        requested.push(parsed.method);
        const reply = answer(parsed.method);
        const line = reply.kind === "reply"
          ? { kind: "reply", id: parsed.id, result: reply.result }
          : { kind: "error", id: parsed.id, error: { code: "UNKNOWN_AGENT", message: "refused" } };
        socket.write(`${JSON.stringify(line)}\n`);
      }
    });
  });
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(daemonRuntimeFiles(directory).socket, resolve);
  });
  servers.push(server);
}

/** An orchd whose agent is registered, and which accepts or refuses the report. */
function registeredAnd(reportAnswer: Answer): (method: string) => Answer {
  return (method) => (method === "agent-wait" ? { kind: "reply", result: { reached: true, state: null } } : reportAnswer);
}

afterEach(async () => {
  for (const socket of sockets.splice(0)) socket.destroy();
  for (const server of servers.splice(0)) await new Promise<void>((resolve) => server.close(() => resolve()));
  requested.length = 0;
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("reportUntilAccepted", () => {
  test("registered then accepted is true, with no sleep between the wait and the report", async () => {
    const directory = tempOrchDir();
    await serve(directory, registeredAnd({ kind: "reply", result: { ok: true } }));
    const accepted = await reportUntilAccepted(directory, reporter, "report-status", report, { timeoutMs: 1_000, waitMs: 5_000, pollMs: LONG_POLL_MS });
    expect(accepted).toBe(true);
    expect(requested).toEqual(["agent-wait", "report-status"]);
  });

  test("an agent not registered in time is false, and the report is never sent", async () => {
    const directory = tempOrchDir();
    await serve(directory, () => ({ kind: "reply", result: { reached: false, state: null } }));
    const accepted = await reportUntilAccepted(directory, reporter, "report-status", report, { timeoutMs: 1_000, waitMs: 50, pollMs: LONG_POLL_MS });
    expect(accepted).toBe(false);
    expect(requested).toEqual(["agent-wait"]);
  });

  test("a refused report is false at once", async () => {
    const directory = tempOrchDir();
    await serve(directory, registeredAnd({ kind: "error" }));
    const accepted = await reportUntilAccepted(directory, reporter, "report-status", report, { timeoutMs: 1_000, waitMs: 5_000, pollMs: LONG_POLL_MS });
    expect(accepted).toBe(false);
    expect(requested).toEqual(["agent-wait", "report-status"]);
  });

  test("an unreachable orchd is tried again after one poll and then succeeds", async () => {
    const directory = tempOrchDir();
    const started = new Promise<void>((resolve) => setTimeout(resolve, 5)).then(() => serve(directory, registeredAnd({ kind: "reply", result: { ok: true } })));
    const accepted = await reportUntilAccepted(directory, reporter, "report-status", report, { timeoutMs: 1_000, waitMs: 5_000, pollMs: 30 });
    await started;
    expect(accepted).toBe(true);
    expect(requested).toEqual(["agent-wait", "report-status"]);
  });
});
