import { once } from "node:events";
import { PassThrough, type Readable } from "node:stream";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { call, printCalls, type ParityCall } from "../../calls.ts";
import { callAsync, scrubCall } from "./fake-orchd.ts";
import {
  DaemonAbsentError,
  DaemonUnreachableError,
  RpcError,
  endpointPaths,
  framedLineReader,
  readRpcLines,
  responseError,
  type DaemonSilence,
} from "../../../../src/daemon/client/wire.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { RpcLine } from "../../../../src/protocol/lines.ts";
import type { RpcErrorCode } from "../../../../src/protocol/enums.ts";

/** Writes each chunk into a stream the reader is already attached to, then waits for the stream to end. */
async function feed(chunks: readonly string[], attach: (stream: Readable) => void): Promise<void> {
  const stream = new PassThrough();
  attach(stream);
  const ended = once(stream, "end");
  for (const chunk of chunks) stream.write(chunk);
  stream.end();
  await ended;
}

const base = mkdtempSync(join(tmpdir(), "orch-parity-wire-"));
try {
  const badParams: Extract<RpcLine, { kind: "error" }> = { kind: "error", id: 1, error: { code: "INVALID_PARAMS", message: "bad params" } };
  const absentDir = join(base, "orch");
  const discoveryDir = join(base, "discovery");
  const calls: ParityCall[] = [
    call("endpointPaths", (orch: string, discovery: string) => {
      process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
      return endpointPaths(orchDirAt(orch));
    }, absentDir, discoveryDir),
    call("responseError", (line: Extract<RpcLine, { kind: "error" }>) => {
      const error = responseError(line);
      return { name: error.name, code: error.code, message: error.message };
    }, badParams),
    call("DaemonAbsentError", (orch: string, lastEvent: string | null) => {
      const error = new DaemonAbsentError(orchDirAt(orch), lastEvent);
      return { name: error.name, code: error.code, message: error.message, lastEvent: error.lastEvent };
    }, absentDir, null),
    call("DaemonAbsentError", (orch: string, lastEvent: string | null) => {
      const error = new DaemonAbsentError(orchDirAt(orch), lastEvent);
      return { name: error.name, code: error.code, message: error.message, lastEvent: error.lastEvent };
    }, absentDir, "2026-12-13 pid 4242 exited"),
    call("DaemonUnreachableError", (silence: DaemonSilence) => {
      const error = new DaemonUnreachableError(silence);
      return { name: error.name, code: error.code, message: error.message, silence: error.silence };
    }, { stage: "connect", timeoutMs: 50 }),
    call("DaemonUnreachableError", (silence: DaemonSilence) => {
      const error = new DaemonUnreachableError(silence);
      return { name: error.name, code: error.code, message: error.message, silence: error.silence };
    }, { stage: "response", timeoutMs: 1000 }),
    call("RpcError", (code: RpcErrorCode, message: string) => {
      const error = new RpcError(code, message);
      return { name: error.name, code: error.code, message: error.message };
    }, "INVALID_REQUEST", "Malformed JSON request"),
  ];
  const chunkSets: string[][] = [
    ['{"kind":"reply","id":1,"result":{"ok":true}}\n', '{"kind":"error","id":2,"error":{"code":"INVALID_PARAMS","message":"bad"}}\n'],
    ['{"kind":"reply","id":1,', '"result":{"ok":true}}\n'],
    ["\n", "not json\n", '{"kind":"reply","id":3,"result":null}\n', '{"kind":"reply","id":4'],
    ["héllo wörld\n", "日本\r\n", "tail"],
    [],
  ];
  for (const chunks of chunkSets) {
    calls.push(await callAsync("framedLineReader", async (parts: string[]) => {
      const lines: string[] = [];
      await feed(parts, (stream) => framedLineReader(stream, (line) => lines.push(line)));
      return lines;
    }, chunks));
    calls.push(await callAsync("readRpcLines", async (parts: string[]) => {
      const lines: RpcLine[] = [];
      await feed(parts, (stream) => readRpcLines(stream, (line) => lines.push(line)));
      return lines;
    }, chunks));
  }
  printCalls(calls.map((recorded) => scrubCall(recorded, base)));
} finally {
  rmSync(base, { recursive: true, force: true });
}
