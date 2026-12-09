import { subscribeEvents, rpcCall } from "@orch/daemon/client/rpc.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "@orch/daemon/client/protocol.ts";
import { services } from "./services.ts";
import type { DaemonLink } from "@/lib/daemon-events";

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
function daemonEventStream(): DaemonEventStream {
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
    const link = { connected, orchDir: services.orchDir, ...(reason ? { reason } : {}) } satisfies DaemonLink;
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
        { timeoutMs: services.settings.current().daemon.request_timeout_ms },
        (event) => {
          if (!connected) sendLink(true);
          send(`data: ${JSON.stringify(event)}\n\n`);
        },
        (reason) => sendLink(false, reason),
      );
    },
    cancel: close,
  });
  return { stream, close };
}

/** Handler used by the web route for GET /api/events. */
export function eventsResponse(_request: Request): Response {
  const bridge = daemonEventStream();
  return new Response(bridge.stream, {
    headers: {
      "Cache-Control": "no-cache, no-transform",
      Connection: "keep-alive",
      "Content-Type": "text/event-stream",
      "X-Accel-Buffering": "no",
    },
  });
}
