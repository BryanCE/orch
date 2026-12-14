// The mod calls orchd's REST routes over its socket, else its loopback port.
import type { ParamsOf, ResultOf, RpcMethod } from "../../src/protocol/methods.ts";
import { daemonResult } from "../../src/protocol/methods.ts";
import { restRequest } from "orch/core/protocol/rest-request.ts";
import { RPC_ERROR } from "orch/core/protocol/lines.ts";
import type { BridgeDelivery } from "orch/core/protocol/bridge.ts";
import type { EventLogPlace } from "orch/core/protocol/event-log-place.ts";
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
  /** How much of a report's text or a question a report carries. */
  readonly reportTextChars: number;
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
    reportTextChars: numberOption(options, "report_text_chars"),
  };
}

/** One request accepted by `report`. */
export type Request = { [Method in RpcMethod]: { readonly method: Method; readonly params: ParamsOf<Method> } }[RpcMethod];

class RefusedError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "RefusedError";
  }
}

async function trimmedFile($: Engine, path: string): Promise<string | undefined> {
  try {
    const text = await $.fs.read(path);
    return typeof text === "string" && text.trim() !== "" ? text.trim() : undefined;
  } catch {
    return undefined;
  }
}

/** Send one REST call over the daemon socket, else its loopback port. */
async function send<M extends RpcMethod>(
  $: Engine,
  options: DaemonOptions,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number | undefined,
): Promise<HttpResponse> {
  const request = restRequest(method, params);
  const init = {
    method: request.verb.toUpperCase(),
    headers: request.headers,
    ...(request.body === undefined ? {} : { body: request.body }),
    ...(timeoutMs === undefined ? {} : { timeoutMs }),
  };
  try {
    return await $.http.fetch(`http://orchd${request.target}`, { ...init, socketPath: options.socket });
  } catch (socketError: unknown) {
    const port = await trimmedFile($, options.portFile);
    if (port === undefined) throw socketError;
    const token = await trimmedFile($, options.tokenFile);
    return $.http.fetch(`http://${LOOPBACK_HOST}:${port}${request.target}`, {
      ...init,
      headers: { ...request.headers, authorization: `Bearer ${token ?? ""}` },
    });
  }
}

function refusal(response: HttpResponse): RefusedError {
  let message = `HTTP ${response.status}`;
  try {
    const parsed: unknown = JSON.parse(response.text);
    const error = RPC_ERROR.safeParse(parsed);
    if (error.success) message = `${error.data.code}: ${error.data.message}`;
  } catch { /* A non-JSON refusal still names its HTTP status. */ }
  return new RefusedError(message);
}

async function call<M extends RpcMethod>(
  $: Engine,
  options: DaemonOptions,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number | undefined,
): Promise<ResultOf<M>> {
  const response = await send($, options, method, params, timeoutMs);
  if (!response.ok) throw refusal(response);
  return daemonResult(method, JSON.parse(response.text));
}

/** Send a batch in order, as orchd must apply it; distinguish an explicit refusal from an exchange that can be retried. */
export async function report($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<"accepted" | "refused" | "unreachable"> {
  for (const request of requests) {
    try {
      await call($, options, request.method, request.params, options.reportTimeoutMs);
    } catch (error: unknown) {
      return error instanceof RefusedError ? "refused" : "unreachable";
    }
  }
  return "accepted";
}

/** The agent orchd knows `caller` as, or null for a session orchd never registered. Rejects when orchd gives no answer. */
export async function callerAgent($: Engine, options: DaemonOptions, caller: ParamsOf<"self">["caller"]): Promise<string | null> {
  return (await call($, options, "self", { caller }, options.requestTimeoutMs)).id;
}

/** orchd's answer to one ask for a tool ruling: a ruling, a refusal of the caller, or no answer at all. */
export type ToolRulingAnswer =
  | { readonly kind: "ruled"; readonly ruling: ResultOf<"tool-gate"> }
  | { readonly kind: "refused" }
  | { readonly kind: "unreached" };

/** Ask orchd to rule on one tool call. A ruling and an HTTP refusal are answers; a request orchd never received is unreached. */
export async function toolRuling($: Engine, options: DaemonOptions, params: ParamsOf<"tool-gate">): Promise<ToolRulingAnswer> {
  let response: HttpResponse;
  try {
    response = await send($, options, "tool-gate", params, options.requestTimeoutMs);
  } catch {
    return { kind: "unreached" };
  }
  if (!response.ok) return { kind: "refused" };
  return { kind: "ruled", ruling: daemonResult("tool-gate", JSON.parse(response.text)) };
}

type AnswerState = ResultOf<"await-answer">;
export type Answer = Omit<Extract<AnswerState, { state: "answered" }>, "state">;
/** The question an answer is for: the two ids by name, so neither can take the other's place. */
export type AskedQuestion = Pick<ParamsOf<"await-answer">, "agentId" | "questionId">;

/** One `await-answer` call: the state orchd gave, or undefined when it gave none. */
async function askedState($: Engine, options: DaemonOptions, question: AskedQuestion): Promise<AnswerState | undefined> {
  try {
    return await call($, options, "await-answer", { ...question, waitMs: HTTP_MAX_TIMEOUT_MS - options.reportTimeoutMs }, HTTP_MAX_TIMEOUT_MS);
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
      // No state: orchd did not answer. A daemon that restarts is not a dropped question.
      case undefined: await $.clock.sleep(options.retryMs); break;
      default: return asked satisfies never;
    }
  }
  return undefined;
}

type MonitorLine = ResultOf<"await-pushes">["monitor"][number];

export interface Pushes {
  readonly place: EventLogPlace | undefined;
  readonly deliveries: BridgeDelivery[];
  readonly monitor: MonitorLine[];
}

/** Wait for the next delivery or rendered monitor line on this session's watch. */
export async function nextPushes($: Engine, options: DaemonOptions, params: ParamsOf<"await-pushes">): Promise<Pushes> {
  const result = await call($, options, "await-pushes", params, HTTP_MAX_TIMEOUT_MS);
  return { place: result.place ?? undefined, deliveries: result.deliveries, monitor: result.monitor };
}
