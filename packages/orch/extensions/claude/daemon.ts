// The mod's link to orchd: request lines in an HTTP body and answer lines back, over the daemon's
// socket, else over its loopback port. A mod has no socket of its own, only Claude's `$.http`.
import type { ParamsOf, ResultOf, RpcMethod } from "../../src/protocol/methods.ts";
import { daemonResult } from "../../src/protocol/methods.ts";
import { decodeLine, encodeRequest } from "orch/core/protocol/codec.ts";
import type { RpcLine } from "orch/core/protocol/lines.ts";
import type { BridgeDelivery } from "orch/core/protocol/bridge.ts";
import type { EventLogPlace } from "orch/core/protocol/event-log-place.ts";
import { HTTP_PATHS, type HttpPath } from "orch/core/protocol/http.ts";
import { LOOPBACK_HOST } from "orch/core/protocol/discovery.ts";
import { HTTP_MAX_TIMEOUT_MS, type Engine, type HttpResponse, type PluginOptions } from "./mod-api.ts";

/** Where orchd listens and how the mod paces itself: the plugin's options, which `orch setup` writes. */
export interface DaemonOptions {
  readonly socket: string;
  readonly portFile: string;
  readonly tokenFile: string;
  readonly retryMs: number;
  readonly reportTimeoutMs: number;
  readonly requestTimeoutMs: number;
  /** How long the session's events gather before one report carries them. */
  readonly eventBatchMs: number;
  /** How much of one event's summary a report carries. */
  readonly eventChars: number;
}

function textOption(options: PluginOptions, name: string): string {
  const option = options[name];
  if (typeof option !== "string" || option === "") throw new Error(`orch plugin option ${name} is not set; run orch setup`);
  return option;
}

function numberOption(options: PluginOptions, name: string): number {
  const option = options[name];
  if (typeof option !== "number") throw new Error(`orch plugin option ${name} is not set; run orch setup`);
  return option;
}

export function daemonOptions(options: PluginOptions): DaemonOptions {
  return {
    socket: textOption(options, "socket"),
    portFile: textOption(options, "port_file"),
    tokenFile: textOption(options, "token_file"),
    retryMs: numberOption(options, "retry_ms"),
    reportTimeoutMs: numberOption(options, "report_timeout_ms"),
    requestTimeoutMs: numberOption(options, "request_timeout_ms"),
    eventBatchMs: numberOption(options, "event_batch_ms"),
    eventChars: numberOption(options, "event_chars"),
  };
}

/** One request line. */
export type Request = { [Method in RpcMethod]: { readonly method: Method; readonly params: ParamsOf<Method> } }[RpcMethod];

async function trimmedFile($: Engine, path: string): Promise<string | undefined> {
  try {
    const text = await $.fs.read(path);
    return typeof text === "string" && text.trim() !== "" ? text.trim() : undefined;
  } catch {
    return undefined;
  }
}

/** POST over the daemon socket. Where that fails and orchd advertises a loopback port, POST there with its token. */
async function post($: Engine, options: DaemonOptions, path: HttpPath, body: string, timeoutMs: number | undefined): Promise<HttpResponse> {
  const init = { method: "POST", body, ...(timeoutMs === undefined ? {} : { timeoutMs }) };
  try {
    return await $.http.fetch(`http://orchd${path}`, { ...init, socketPath: options.socket });
  } catch (socketError: unknown) {
    const port = await trimmedFile($, options.portFile);
    if (port === undefined) throw socketError;
    const token = await trimmedFile($, options.tokenFile);
    return $.http.fetch(`http://${LOOPBACK_HOST}:${port}${path}`, { ...init, headers: { authorization: `Bearer ${token ?? ""}` } });
  }
}

/** Send request lines and resolve with every line orchd answered. Rejects when orchd did not take the exchange. */
async function exchange($: Engine, options: DaemonOptions, path: HttpPath, requests: readonly Request[], timeoutMs: number | undefined): Promise<RpcLine[]> {
  const body = requests.map((request, index) => encodeRequest(index + 1, request.method, request.params)).join("");
  const response = await post($, options, path, body, timeoutMs);
  if (!response.ok) throw new Error(`orchd refused the exchange: HTTP ${response.status}`);
  return response.text.split("\n").flatMap((line): RpcLine[] => {
    const parsed = decodeLine(line);
    return parsed === null ? [] : [parsed];
  });
}

/** Distinguish an explicit refusal from an exchange that can be retried. */
export async function report($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<"accepted" | "refused" | "unreachable"> {
  try {
    const answers = await exchange($, options, HTTP_PATHS.rpc, requests, options.reportTimeoutMs);
    return answers.length === requests.length && answers.every((answer) => answer.kind === "reply") ? "accepted" : "refused";
  } catch {
    return "unreachable";
  }
}

/** The agent orchd knows `caller` as, or null for a session orchd never registered. Rejects when orchd gives no answer. */
export async function callerAgent($: Engine, options: DaemonOptions, caller: ParamsOf<"self">["caller"]): Promise<string | null> {
  const [line] = await exchange($, options, HTTP_PATHS.rpc, [{ method: "self", params: { caller } }], options.requestTimeoutMs);
  if (line?.kind !== "reply" || line.id !== 1) throw new Error("orchd gave no answer about this session");
  return daemonResult("self", line.result).id;
}

/** Ask orchd to rule on one tool call. Rejects when it gives no ruling. */
export async function toolRuling($: Engine, options: DaemonOptions, params: ParamsOf<"tool-gate">): Promise<ResultOf<"tool-gate">> {
  const [line] = await exchange($, options, HTTP_PATHS.rpc, [{ method: "tool-gate", params }], options.requestTimeoutMs);
  if (line?.kind === "reply" && line.id === 1) return daemonResult("tool-gate", line.result);
  throw new Error("orchd gave no ruling on the tool call");
}

type AnswerState = ResultOf<"await-answer">;
export type Answer = Omit<Extract<AnswerState, { state: "answered" }>, "state">;
/** The question an answer is for: the two ids by name, so neither can take the other's place. */
export type AskedQuestion = Pick<ParamsOf<"await-answer">, "agentId" | "questionId">;

/** One `await-answer` post: the state orchd gave, or undefined when it gave none. */
async function askedState($: Engine, options: DaemonOptions, question: AskedQuestion): Promise<AnswerState | undefined> {
  try {
    const [line] = await exchange($, options, HTTP_PATHS.rpc, [{ method: "await-answer", params: { ...question, waitMs: HTTP_MAX_TIMEOUT_MS - options.reportTimeoutMs } }], HTTP_MAX_TIMEOUT_MS);
    return line?.kind === "reply" && line.id === 1 ? daemonResult("await-answer", line.result) : undefined;
  } catch {
    return undefined;
  }
}

/** Wait through pending replies and daemon restarts; a dropped question has no answer. */
export async function awaitAnswer($: Engine, options: DaemonOptions, question: AskedQuestion, stopped: () => boolean): Promise<Answer | undefined> {
  while (!stopped()) {
    const asked = await askedState($, options, question);
    switch (asked?.state) {
      case "answered": return { answer: asked.answer, optionId: asked.optionId };
      case "dropped": return undefined;
      case "pending": break;
      // No state: orchd did not answer. A daemon that restarts is no dropped question.
      case undefined: await $.clock.sleep(options.retryMs); break;
      default: return asked satisfies never;
    }
  }
  return undefined;
}

type MonitorLine = Omit<Extract<RpcLine, { kind: "monitor" }>, "kind">;

export interface Pushes {
  readonly place: EventLogPlace | undefined;
  readonly deliveries: BridgeDelivery[];
  readonly monitor: MonitorLine[];
}

function watchPlace(lines: readonly RpcLine[], requests: readonly Request[]): EventLogPlace | undefined {
  const id = requests.findIndex((request) => request.method === "watch") + 1;
  if (id === 0) return undefined;
  for (const line of lines) {
    if (line.kind !== "reply" || line.id !== id) continue;
    const result = daemonResult("watch", line.result);
    if (result.watching) return result.place;
  }
  return undefined;
}

/** Wait for the next delivery or rendered monitor line on this session's watch. */
export async function nextPushes($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<Pushes> {
  const lines = await exchange($, options, HTTP_PATHS.next, requests, HTTP_MAX_TIMEOUT_MS);
  const deliveries = lines.flatMap((line) => line.kind === "delivery" ? [line.delivery] : []);
  const monitor = lines.flatMap((line): MonitorLine[] => line.kind === "monitor" ? [{ seq: line.seq, line: line.line }] : []);
  const place = watchPlace(lines, requests);
  if (deliveries.length === 0 && monitor.length === 0 && place === undefined) throw new Error("orchd sent no pushes");
  return { deliveries, monitor, place };
}
