import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { call, printCalls, type ParityCall } from "../../calls.ts";
import { callAsync, scrubCall, serveOrchd, type FakeMode, type FakeOrchd, type FakeTransport } from "./fake-orchd.ts";
import {
  daemonEndpoints,
  openJsonLineLink,
  readPortFile,
  reportOnce,
  reportUntilAccepted,
  requestJsonLine,
  requestOnce,
  requestOutcome,
} from "../../../../src/daemon/client/socket.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { ParamsOf } from "../../../../src/protocol/methods.ts";
import type { RpcLine } from "../../../../src/protocol/lines.ts";

/** One case's orch dir: the files it starts with, and the fake orchd it serves, if any. */
interface Scenario {
  dir: string;
  serve: FakeMode | null;
  transport: FakeTransport;
  files: Record<string, string>;
}

function scenario(base: string, name: string, files: Record<string, string>, serve: FakeMode | null = null, transport: FakeTransport = "unix"): Scenario {
  return { dir: join(base, name), serve, transport, files };
}

/** Makes the case's orch dir with its files. */
function prepare(s: Scenario): void {
  mkdirSync(s.dir, { recursive: true });
  for (const [file, content] of Object.entries(s.files)) writeFileSync(join(s.dir, file), content);
}

/** Prepares the case, then runs `run` against the fake the case serves. */
async function withFake<R>(s: Scenario, run: () => Promise<R>): Promise<{ value: R; sent: string[] }> {
  prepare(s);
  const fake: FakeOrchd | null = s.serve === null ? null : await serveOrchd(s.dir, s.serve, s.transport);
  try {
    const value = await run();
    return { value, sent: fake?.sent() ?? [] };
  } finally {
    await fake?.close();
  }
}

/** Polls until `ready` holds, so a reply that arrives on its own time is recorded once it lands. */
async function waitFor(ready: () => boolean): Promise<void> {
  const deadline = Date.now() + 2000;
  while (!ready() && Date.now() < deadline) await new Promise((resolve) => setTimeout(resolve, 5));
}

const report: ParamsOf<"report-status"> = { key: "agent-one", status: { state: "working" } };
/** How long a case waits on a fake that answers: long enough for a machine under load, so the
 *  recorded result never depends on how busy the machine was. */
const ANSWERED_MS = 5000;
/** How long a case waits on a fake that never answers: only as long as it takes to show the timeout. */
const SILENT_MS = 100;
const waitOn = (serve: FakeMode | null): number => (serve === "silent" ? SILENT_MS : ANSWERED_MS);
const timing = { timeoutMs: ANSWERED_MS, waitMs: 0, pollMs: 5 };

const base = mkdtempSync(join(tmpdir(), "orch-parity-socket-"));
try {
  const calls: ParityCall[] = [];

  // The sync exports read the orch dir's files.
  const portCases: [string, Record<string, string>][] = [
    ["port-none", {}],
    ["port-number", { "orchd.port": "1234\n" }],
    ["port-range", { "orchd.port": "70000" }],
  ];
  for (const [name, files] of portCases) {
    const s = scenario(base, name, files);
    prepare(s);
    calls.push(call("readPortFile", (recorded: Scenario) => readPortFile(orchDirAt(recorded.dir)), s));
  }
  const endpointCases: [string, Record<string, string>][] = [
    ["endpoints-socket-and-port", { "orchd.sock": "", "orchd.port": "4321" }],
    ["endpoints-port-only", { "orchd.port": "4321" }],
    ["endpoints-none", {}],
  ];
  for (const [name, files] of endpointCases) {
    const s = scenario(base, name, files);
    prepare(s);
    calls.push(call("daemonEndpoints", (recorded: Scenario) => daemonEndpoints(orchDirAt(recorded.dir)), s));
  }

  // The one-shot line over the unix socket.
  const payload = { id: 1, method: "daemon-status" };
  for (const [name, serve] of [["line-accept", "accept"], ["line-silent", "silent"], ["line-no-server", null]] as const) {
    const s = scenario(base, name, {}, serve);
    calls.push(await callAsync("requestJsonLine", (recorded: Scenario, endpoint: string, timeoutMs: number) =>
      withFake(recorded, () => requestJsonLine(endpoint, payload, timeoutMs)), s, join(s.dir, "orchd.sock"), waitOn(serve)));
  }

  // The one request the daemon answers, found through its files.
  const requestCases: [string, Scenario][] = [
    ["request-accept", scenario(base, "request-accept", {}, "accept")],
    ["request-refuse", scenario(base, "request-refuse", {}, "refuse")],
    ["request-close", scenario(base, "request-close", {}, "close")],
    ["request-silent", scenario(base, "request-silent", {}, "silent")],
    ["request-tcp", scenario(base, "request-tcp", {}, "accept", "tcp")],
    ["request-no-endpoints", scenario(base, "request-no-endpoints", {})],
  ];
  for (const [, s] of requestCases) {
    calls.push(await callAsync("requestOnce", (recorded: Scenario, params: ParamsOf<"report-status">, timeoutMs: number) =>
      withFake(recorded, () => requestOnce(orchDirAt(recorded.dir), "report-status", params, timeoutMs)), s, report, waitOn(s.serve)));
  }

  // The outcome of one request: its result, a refusal, or no endpoint answering.
  const outcomeCases: [string, Scenario][] = [
    ["outcome-accept", scenario(base, "outcome-accept", {}, "accept")],
    ["outcome-refuse", scenario(base, "outcome-refuse", {}, "refuse")],
    ["outcome-no-endpoints", scenario(base, "outcome-no-endpoints", {})],
  ];
  for (const [, s] of outcomeCases) {
    calls.push(await callAsync("requestOutcome", (recorded: Scenario, params: ParamsOf<"report-status">, timeoutMs: number) =>
      withFake(recorded, () => requestOutcome(orchDirAt(recorded.dir), "report-status", params, timeoutMs)), s, report, waitOn(s.serve)));
  }

  // The report helpers, one attempt each.
  for (const [name, serve] of [["report-accept", "accept"], ["report-refuse", "refuse"]] as const) {
    const s = scenario(base, name, {}, serve);
    calls.push(await callAsync("reportOnce", (recorded: Scenario, params: ParamsOf<"report-status">, timeoutMs: number) =>
      withFake(recorded, () => reportOnce(orchDirAt(recorded.dir), "report-status", params, timeoutMs)), s, report, waitOn(serve)));
  }
  for (const [name, serve] of [["until-accept", "accept"], ["until-refuse", "refuse"]] as const) {
    const s = scenario(base, name, {}, serve);
    calls.push(await callAsync("reportUntilAccepted", (recorded: Scenario, params: ParamsOf<"report-status">, waits: typeof timing) =>
      withFake(recorded, () => reportUntilAccepted(orchDirAt(recorded.dir), { key: params.key, caller: { launch: null, session: null, pid: 1 } }, "report-status", params, waits)), s, report, timing));
  }

  // The long-lived link: one request, its reply handed to the handler, then closed by the client.
  const linkCases: [string, Scenario][] = [
    ["link-accept", scenario(base, "link-accept", {}, "accept")],
    ["link-no-server", scenario(base, "link-no-server", {})],
  ];
  for (const [, s] of linkCases) {
    calls.push(await callAsync("openJsonLineLink", (recorded: Scenario, endpoint: string) => withFake(recorded, async () => {
      const received: RpcLine[] = [];
      let closes = 0;
      const link = await openJsonLineLink(endpoint, {
        onLine: (line) => {
          received.push(line);
        },
        onClose: () => {
          closes += 1;
        },
      });
      if (link === undefined) return { opened: false, requested: false, received, closes };
      const requested = link.request(1, "daemon-status", undefined);
      await waitFor(() => received.length >= 1);
      link.close();
      return { opened: true, requested, received, closes };
    }), s, join(s.dir, "orchd.sock")));
  }

  printCalls(calls.map((recorded) => scrubCall(recorded, base)));
} finally {
  rmSync(base, { recursive: true, force: true });
}
