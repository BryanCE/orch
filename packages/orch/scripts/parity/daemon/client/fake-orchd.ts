/** A fake orchd for the daemon client's parity scripts. It listens where orchd would, on the unix socket
 *  or the loopback port its files name, answers every request line from a fixed script, and keeps the
 *  request lines it was sent. The Go side's fake (internal/daemon/client/fake_orchd_test.go) answers the
 *  same way, byte for byte, so the transcripts match. */
import { createServer, type Server, type Socket } from "node:net";
import { once } from "node:events";
import { join } from "node:path";
import { writeFileSync } from "node:fs";
import type { ParityCall } from "../../calls.ts";

/** How the fake answers each request line: a reply, an error, no reply at all, or a closed connection. */
export type FakeMode = "accept" | "refuse" | "silent" | "close";

/** Where the fake listens: orchd's unix socket file in the orch dir, or a loopback port written to its port file. */
export type FakeTransport = "unix" | "tcp";

/** A running fake: the request lines it has received, and a way to stop it. */
export interface FakeOrchd {
  sent(): string[];
  close(): Promise<void>;
}

/** The one reply the fake gives a request: a reply line with a result, or an error line with a refusal. */
function answer(mode: FakeMode, id: unknown): string | null {
  if (mode === "accept") return JSON.stringify({ kind: "reply", id, result: { ok: true } });
  if (mode === "refuse") return refusal(id);
  return null;
}

function refusal(id: unknown): string {
  return JSON.stringify({ kind: "error", id, error: { code: "INVALID_PARAMS", message: "refused" } });
}

function methodOf(line: string): string | undefined {
  const value: unknown = JSON.parse(line);
  if (typeof value !== "object" || value === null || !("method" in value) || typeof value.method !== "string") return undefined;
  return value.method;
}

function idOf(line: string): unknown {
  const value: unknown = JSON.parse(line);
  return typeof value === "object" && value !== null && "id" in value ? value.id : null;
}

/** Starts a fake orchd in `orchDir`: on `orchd.sock` for "unix", on a loopback port written to `orchd.port` for "tcp". */
export async function serveOrchd(orchDir: string, mode: FakeMode, transport: FakeTransport): Promise<FakeOrchd> {
  return serve(orchDir, transport, (_line, id) => {
    if (mode === "close") return { line: null, close: true };
    const reply = answer(mode, id);
    return reply === null ? null : { line: reply, close: false };
  });
}

/** Serves method-specific results. An unlisted method gets the fake orchd's standard refusal. */
export async function serveAnswers(orchDir: string, answers: Readonly<Record<string, unknown>>, transport: FakeTransport = "unix"): Promise<FakeOrchd> {
  return serve(orchDir, transport, (_line, id) => {
    const method = methodOf(_line);
    if (method === undefined || !Object.hasOwn(answers, method)) return { line: refusal(id), close: false };
    return { line: JSON.stringify({ kind: "reply", id, result: answers[method] }), close: false };
  });
}

type FakeReply = { readonly line: string | null; readonly close: boolean } | null;

async function serve(orchDir: string, transport: FakeTransport, replyTo: (line: string, id: unknown) => FakeReply): Promise<FakeOrchd> {
  const sent: string[] = [];
  const sockets = new Set<Socket>();
  const server: Server = createServer((socket) => {
    sockets.add(socket);
    socket.on("close", () => sockets.delete(socket));
    socket.setEncoding("utf8");
    let buffer = "";
    socket.on("data", (chunk: string) => {
      buffer += chunk;
      let newline = buffer.indexOf("\n");
      while (newline >= 0) {
        const line = buffer.slice(0, newline);
        buffer = buffer.slice(newline + 1);
        sent.push(line);
        const reply = replyTo(line, idOf(line));
        if (reply?.line !== null && reply !== null) socket.write(`${reply.line}\n`);
        if (reply?.close) socket.destroy();
        newline = buffer.indexOf("\n");
      }
    });
  });
  if (transport === "unix") {
    server.listen(join(orchDir, "orchd.sock"));
    await once(server, "listening");
  } else {
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    const address = server.address();
    if (typeof address !== "object" || address === null) throw new Error("the fake orchd has no port");
    writeFileSync(join(orchDir, "orchd.port"), `${address.port}\n`);
  }
  return {
    sent: () => [...sent],
    close: async () => {
      for (const socket of sockets) socket.destroy();
      server.close();
      await once(server, "close");
    },
  };
}

/** Runs an async function and records it like `call`: a rejection becomes `{ error: <the message> }`. */
export async function callAsync<A extends unknown[], R>(fn: string, run: (...args: A) => Promise<R>, ...args: A): Promise<ParityCall> {
  try {
    return { fn, args, result: await run(...args) };
  } catch (error) {
    return { fn, args, result: { error: error instanceof Error ? error.message : String(error) } };
  }
}

/** Replaces the temporary directory's path with `<dir>` in a recorded call's arguments and result, so the
 *  transcript does not depend on the run. The Go test puts its own directory back where it reads `<dir>`. */
export function scrubCall(recorded: ParityCall, dir: string): ParityCall {
  const args = scrub(recorded.args, dir);
  if (!Array.isArray(args)) throw new Error("scrubbed arguments are not an array");
  return { fn: recorded.fn, args, result: scrub(recorded.result, dir) };
}

function scrub(value: unknown, dir: string): unknown {
  if (typeof value === "string") return value.split(dir).join("<dir>");
  if (Array.isArray(value)) return value.map((item) => scrub(item, dir));
  if (typeof value === "object" && value !== null) {
    const out: Record<string, unknown> = {};
    for (const [key, item] of Object.entries(value)) out[key] = scrub(item, dir);
    return out;
  }
  return value;
}
