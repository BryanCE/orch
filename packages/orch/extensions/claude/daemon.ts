// The mod's link to orchd: request lines in an HTTP body and answer lines back, over the daemon's
// socket, else over its loopback port. A mod has no socket of its own, only Claude's `$.http`.
import { isRecord } from "orch/core/json.ts";
import { isBridgeDelivery, type BridgeDelivery } from "orch/core/shared/bridge-message.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "orch/core/daemon/client/protocol.ts";
import { HTTP_MAX_TIMEOUT_MS, type Engine, type HttpResponse, type PluginOptions } from "./mod-api.ts";

/** Where orchd listens and how the mod paces itself: the plugin's options, which `orch setup` writes. */
export interface DaemonOptions {
  readonly socket: string;
  readonly portFile: string;
  readonly tokenFile: string;
  readonly retryMs: number;
  readonly reportTimeoutMs: number;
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
async function post($: Engine, options: DaemonOptions, path: string, body: string, timeoutMs: number | undefined): Promise<HttpResponse> {
  const init = { method: "POST", body, ...(timeoutMs === undefined ? {} : { timeoutMs }) };
  try {
    return await $.http.fetch(`http://orchd${path}`, { ...init, socketPath: options.socket });
  } catch (socketError: unknown) {
    const port = await trimmedFile($, options.portFile);
    if (port === undefined) throw socketError;
    const token = await trimmedFile($, options.tokenFile);
    return $.http.fetch(`http://127.0.0.1:${port}${path}`, { ...init, headers: { authorization: `Bearer ${token ?? ""}` } });
  }
}

/** Send request lines and resolve with every line orchd answered. Rejects when orchd did not take the exchange. */
async function exchange($: Engine, options: DaemonOptions, path: string, requests: readonly Request[], timeoutMs: number | undefined): Promise<unknown[]> {
  const body = requests.map((request, index) => `${JSON.stringify({ id: index + 1, ...request })}\n`).join("");
  const response = await post($, options, path, body, timeoutMs);
  if (!response.ok) throw new Error(`orchd refused the exchange: HTTP ${response.status}`);
  return response.text.split("\n").filter((line) => line.trim() !== "").map((line): unknown => JSON.parse(line));
}

/** Distinguish an explicit refusal from an exchange that can be retried. */
export async function report($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<"accepted" | "refused" | "unreachable"> {
  try {
    const answers = await exchange($, options, "/rpc", requests, options.reportTimeoutMs);
    return answers.length === requests.length && answers.every((answer) => isRecord(answer) && "result" in answer) ? "accepted" : "refused";
  } catch {
    return "unreachable";
  }
}

/** Ask orchd to rule on one tool call. Rejects when it gives no ruling. */
export async function toolRuling($: Engine, options: DaemonOptions, params: ParamsOf<"tool-gate">): Promise<ResultOf<"tool-gate">> {
  const [answer] = await exchange($, options, "/rpc", [{ method: "tool-gate", params }], undefined);
  const ruling = isRecord(answer) ? answer.result : undefined;
  if (isGateRuling(ruling)) return ruling;
  throw new Error("orchd gave no ruling on the tool call");
}

function isGateRuling(ruling: unknown): ruling is ResultOf<"tool-gate"> {
  if (!isRecord(ruling)) return false;
  if (ruling.ruling === "run") return true;
  if (ruling.ruling === "refuse") return typeof ruling.reason === "string";
  return ruling.ruling === "lock" && typeof ruling.command === "string" && typeof ruling.lockWaitMs === "number";
}

export interface Pushes {
  readonly deliveries: BridgeDelivery[];
  readonly monitor: { seq: number; line: string }[];
}

/** Wait for the next delivery or rendered monitor line on this session's watch. */
export async function nextPushes($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<Pushes> {
  const lines = await exchange($, options, "/next", requests, HTTP_MAX_TIMEOUT_MS);
  const deliveries = lines.flatMap((line) => (isRecord(line) && isBridgeDelivery(line.delivery) ? [line.delivery] : []));
  const monitor = lines.flatMap((line) => {
    const value = isRecord(line) ? line.monitor : undefined;
    return isRecord(value) && typeof value.seq === "number" && Number.isInteger(value.seq) && typeof value.line === "string" ? [{ seq: value.seq, line: value.line }] : [];
  });
  if (deliveries.length === 0 && monitor.length === 0) throw new Error("orchd sent no pushes");
  return { deliveries, monitor };
}
