import { subscribeEvents, rpcCall } from "@orch/daemon/client/rpc.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "@orch/daemon/client/protocol.ts";
import { services } from "./services.ts";
import { DAEMON_EVENT_SCHEMA, DAEMON_GAP_SCHEMA, DAEMON_LINK_SCHEMA } from "@/lib/daemon-events";

export interface DaemonDown { daemon: "down"; reason: string }

export function down(error: unknown): DaemonDown {
  return { daemon: "down", reason: error instanceof Error ? error.message : "daemon unavailable" };
}

/** Typed client call. The result is checked by the daemon protocol codec. */
export async function daemonRpc<M extends RpcMethod>(method: M, params: ParamsOf<M>): Promise<ResultOf<M>> {
  return rpcCall(services.orchDir, method, params, services.settings.current().daemon.request_timeout_ms);
}

interface DaemonEventStream {
  stream: ReadableStream<Uint8Array>;
  close: () => void;
}

/** Bridge the client's reconnecting daemon subscription to an SSE body. */
function daemonEventStream(since: number): DaemonEventStream {
  const encoder = new TextEncoder();
  let closed = false;
  let connected = false;
  let controller: ReadableStreamDefaultController<Uint8Array> | undefined;
  let subscription: ReturnType<typeof subscribeEvents> | undefined;

  const send = (value: string) => {
    try { controller?.enqueue(encoder.encode(value)); } catch { close(); }
  };
  const sendLink = (isConnected: boolean, reason?: string) => {
    connected = isConnected;
    const link = DAEMON_LINK_SCHEMA.parse({ connected, endpoint: services.orchDir, ...(reason ? { reason } : {}) });
    send(`event: daemon\ndata: ${JSON.stringify(link)}\n\n`);
  };
  const close = () => {
    if (closed) return;
    closed = true;
    subscription?.close();
  };

  const stream = new ReadableStream<Uint8Array>({
    start(next) {
      controller = next;
      sendLink(false, "connecting");
      subscription = subscribeEvents(
        services.orchDir,
        { since, timeoutMs: services.settings.current().daemon.request_timeout_ms },
        (event, seq) => {
          if (!connected) sendLink(true);
          const safeEvent = DAEMON_EVENT_SCHEMA.parse(event);
          send(`id: ${seq}\ndata: ${JSON.stringify(safeEvent)}\n\n`);
        },
        (oldestSeq) => {
          const gap = DAEMON_GAP_SCHEMA.parse({ oldestSeq });
          send(`event: gap\ndata: ${JSON.stringify(gap)}\n\n`);
        },
        (reason) => sendLink(false, reason),
      );
    },
    cancel: close,
  });
  return { stream, close };
}

/** Handler used by the web route for GET /api/events. */
export function eventsResponse(request: Request): Response {
  const querySince = new URL(request.url).searchParams.get("since");
  const headerSince = request.headers.get("Last-Event-ID");
  const rawSince = Number(querySince ?? headerSince ?? 0);
  const since = Number.isInteger(rawSince) && rawSince >= 0 ? rawSince : 0;
  const bridge = daemonEventStream(since);
  return new Response(bridge.stream, {
    headers: {
      "Cache-Control": "no-cache, no-transform",
      Connection: "keep-alive",
      "Content-Type": "text/event-stream",
      "X-Accel-Buffering": "no",
    },
  });
}
