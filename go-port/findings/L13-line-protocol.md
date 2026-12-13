# L13 — The line protocol and streams

## Wire lines

A bare connection is newline-delimited UTF-8 JSON. The client request envelope is `REQUEST_LINE` (`protocol/lines.ts:11-17`): optional `id` (integer or null), required nonempty `method`, optional arbitrary `params`, optional string `once`. Method-specific params are validated against `RPC_PARAMS` (`protocol/codec.ts:44-72`, `protocol/methods.ts:35-...`). Example: `{"id":1,"method":"status","params":{"caller":null}}\n`. `encodeRequest` emits the same shape and always appends LF (`protocol/codec.ts:29-31`).

Server lines are a strict discriminated union on `kind` (`protocol/lines.ts:18-59`):
- Reply: `kind:"reply"`, `id` integer/null, `result` (method result). Example: `{"kind":"reply","id":1,"result":{"watching":true,"place":{"log":"store@build","seq":0}}}`.
- Error: `kind:"error"`, `id` integer/null, `error:{code,message}`; code is one of `INVALID_REQUEST`, `INVALID_PARAMS`, `METHOD_NOT_FOUND`, `HANDLER_ERROR`, `UNKNOWN_AGENT`, `IDENTITY_REQUIRED`, `IDENTITY_UNAVAILABLE`, `RPC_ERROR`, `MONITOR_ARMED` (`protocol/lines.ts:5-9`, `protocol/enums.ts:30-34`). Example: `{"kind":"error","id":1,"error":{"code":"METHOD_NOT_FOUND","message":"Unknown method: nope"}}`.
- Event: `kind:"event"`, `event` is a `NOTIFY_EVENT`, optional integer `seq` (`protocol/lines.ts:29-34`, `protocol/notify.ts:43-94`). Example: `{"kind":"event","seq":7,"event":{"type":"closed","key":"a","ts":"now","agent":"a","tab":null,"model":null,"host":null,"oldState":"idle","newState":"closed"}}` (other event types have their own fields in `NOTIFY_EVENT`).
- Delivery: `kind:"delivery"`, `delivery:{id,message}` (`protocol/lines.ts:35-40`, `protocol/bridge.ts:27-31,51-56`). `message` is discriminated by `action`: dispatch/message have text; answer has text, questionId, nullable optionId; model has model; abort has only action. Example: `{"kind":"delivery","delivery":{"id":"d1","message":{"action":"abort"}}}`.
- Monitor: `kind:"monitor"`, integer `seq`, rendered `line` (`protocol/lines.ts:41-46`). Example: `{"kind":"monitor","seq":7,"line":"..."}`.
- Snapshot request: exactly `{"kind":"snapshot-required"}` (`protocol/lines.ts:47-51`).
- Screen: `kind:"screen"`, `key`, and `chunk`; chunk is `{kind:"snapshot"|"data",data}` or `{kind:"end",reason}` (`protocol/lines.ts:53-58`, `protocol/screen.ts:5-24`). Example: `{"kind":"screen","key":"a","chunk":{"kind":"data","data":"hello"}}`.

`RPC_STREAMS` identifies stream methods and allowed pushed line types: `subscribe-events` → event/snapshot-required; `watch` → monitor/snapshot-required; `attach` → delivery; `attach-screen`, `host-authorize`, `peer-attach-screen` → screen (`protocol/lines.ts:61-70`). Other RPCs have one reply/error.

## Connection, authentication, matching

The client’s initial bytes on a bare JSON-lines connection are a request line; there is no `hello` exchange. The exception is a host link: `orch host serve` writes `peer-hello` with id 0, origin and this daemon's token before piping the link (`daemon/client/serve.ts:31-36`). The server checks that token for `peer-hello`, then binds the connection to the supplied origin and replies with its greeting (`daemon/server/rpc.ts:89-99`).

Unix is tried first; if it does not answer, the client reads the advertised port and tries loopback TCP (`daemon/client/rpc.ts:79-90`; `daemon/client/runtime-files.ts:42-59`; `protocol/discovery.ts:10-12`). TCP authentication is enforced by `http-envelope.ts` only for HTTP-envelope calls: it requires `Authorization: Bearer <token>` (`daemon/server/http-envelope.ts:95-101`), and server passes the token only for TCP (`daemon/server/rpc.ts:345-352`). Bare JSON lines on a TCP socket do not go through this HTTP bearer check; the token-file comment describes the intended same-uid identity proof (`daemon/client/rpc.ts:16-23`). Unix has `token:null` and is treated as private.

A normal `rpcCall` creates a new socket, starts request ids at 1, writes one request, waits for matching reply/error id, then destroys the socket (`daemon/client/rpc.ts:29-33,111-132`). `receiveResponse` ignores unrelated response ids and resolves only the reply/error whose id matches (`daemon/client/rpc.ts:95-109`). Thus this client does not pipeline ordinary calls. A subscription keeps one socket and uses incrementing ids for resubscription; events are accepted in arrival order (`daemon/client/rpc.ts:174-226`). Server dispatch is asynchronous and replies can be out of request order; each response preserves its request id (`daemon/server/rpc.ts:153-176`).

Framing: server `encodeLine` serializes JSON followed by LF (`protocol/codec.ts:25-27`); client readers accumulate data until LF (`daemon/client/wire.ts:57-77`). The server strips a trailing CR before parsing (`daemon/server/rpc.ts:337-339`). Invalid JSON/schema/method/params produce the respective error lines (`protocol/codec.ts:40-72`).

## Event subscription and replay

Client request is `subscribe-events` with optional `place:{log,seq}`, `stream` (positive CLI pid), `verb` (`events|monitor`), and `caller` (`protocol/methods.ts:39-43`; place schema `protocol/event-log-place.ts:3-6`). Example: `{"id":1,"method":"subscribe-events","params":{"place":{"log":"store@build","seq":6},"stream":123,"verb":"events"}}`.

Server first replays after `place`, then registers the socket; it replies `{subscribed:true,place}` through the ordinary reply line and streams event lines (`daemon/server/rpc.ts:277-293,300-315`; result schema `protocol/methods.ts:...`). `place` is `{log,seq}`. `log` identifies store plus daemon build; `seq` is the event cursor. Resume fails and produces `snapshot-required` if the log differs, cursor is ahead, history was pruned, or more than the replay window is missed (`daemon/server/replay.ts:9-14,33-42`; `daemon/server/rpc.ts:270-275`). Replay cap is `REPLAY_WINDOW=1_000`, with a 1,001-row read to detect overflow (`daemon/server/replay.ts:27-42`). A linked peer receives only relevant events: origin is compared to the peer host, based on the event agent's origin (`daemon/server/rpc.ts:411-425`).

The client updates its cursor from event `seq`; if it receives `snapshot-required`, it waits for the subscription reply/current place and resubscribes from there (`daemon/client/rpc.ts:198-225`). For a peer resume, caller must reload the agents' state when resume returns null (`daemon/server/replay.ts:29-31`).

Live events are appended to durable event storage, then pushed to watchers and subscribers (`daemon/server/rpc.ts:410-413`; `daemon/server/replay.ts:20-25`). Each subscriber’s queued socket bytes are compared against configured `subscriber_queue_bytes`; if `writableLength > limit`, orchd logs, removes and destroys that socket. No backlog is retained for it; it reconnects from the last event it received (`daemon/server/rpc.ts:414-428`). Default is 8,388,608 bytes; settings schema exposes it and registry explains it (`settings/schema.ts:105,354`; `settings/registry.ts:302`).

Relevant server source:
```ts
function replaySubscription(socket: Socket, params: ParamsOf<"subscribe-events">, state: ConnectionState, shared: ServerShared): void {
  if (params.place === undefined) return;
  const missed = shared.replayBuffer.resume(params.place, state.peer ?? null);
  if (missed === null) lineResponse(socket, { kind: "snapshot-required" });
  else for (const buffered of missed) lineResponse(socket, { kind: "event", ...buffered });
}
```
(`daemon/server/rpc.ts:270-275`)

```ts
resume(place: EventLogPlace, origin: HostId | null): BufferedEvent[] | null {
  if (place.log !== eventLogId(this.orchDir) || place.seq > newestEventSeq(this.orchDir)) return null;
  const oldestSeq = oldestEventSeq(this.orchDir);
  if (oldestSeq !== undefined && place.seq < oldestSeq - 1) return null;
  const missed = selectEventsSince(this.orchDir, place.seq, REPLAY_WINDOW + 1, origin);
  return missed.length > REPLAY_WINDOW ? null : buffered(missed);
}
```
(`daemon/server/replay.ts:33-42`)

## watch and await-pushes

`watch` request has required caller and optional event place (`protocol/methods.ts:31-33`). Server records the watch, replies `{watching:true,place}`, then replays monitor entries from the requested position or emits `snapshot-required` (`daemon/server/rpc.ts:226-241`). Live entries are filtered/rendered for the caller and sent as monitor lines; each carries source seq (`daemon/server/rpc.ts:198-224`). Unlike `subscribe-events`, watch is a held stream on that connection until close; there is no timeout.

`await-pushes` request has optional `watch:{caller,place}`, optional `attach:{key}`, required positive `waitMs` (`protocol/methods.ts:...`). It collects deliveries and monitor entries into one reply `{place,deliveries,monitor}`; `place` is null without watch. It waits until the first eligible delivery or monitor entry, or until `waitMs`; socket close cancels the timer and listeners (`daemon/server/rpc.ts:243-322`). If the supplied watch place cannot resume, this code omits replay (unlike watch’s explicit snapshot-required); live events can still settle the call. At timeout the call settles with collected/empty values. `waitMs` is supplied in the request; there is no separate hardcoded server duration in this handler.

## Attach and bridge

A bridge calls `attach` with the agent key (`protocol/methods.ts:...`). Server detaches any prior bridge on that connection, constructs a link from the target adapter’s declared `bridge.takes`, registers it, answers `{attached:true,open}`, then notifies bridge-attached listeners (`daemon/server/rpc.ts:110-150,153-176`; result schema in `protocol/methods.ts`). Deliveries are pushed as `{kind:"delivery",delivery:{id,message}}`; the bridge acknowledges by delivery id through the normal RPC protocol (bridge delivery shape `protocol/bridge.ts:51-56`; acknowledgement method is `ack` in `protocol/methods.ts:...`). Connection close detaches link (`daemon/server/rpc.ts:327-343`).

`await-pushes` can also attach inline: server installs the link, accumulates first delivery, and answers the combined result. The read set does not specify the pi/Claude extension bridge call sequence, so exact extension-side ordering beyond these daemon operations is **not found** in the assigned files. `peer-hello` → then requests on the same byte pipe is the host-link sequence (`daemon/client/serve.ts:31-36`).

## Discovery, retry, startup

`endpointPaths` uses a live machine-wide registration when available; otherwise it constructs paths under the orch dir (`daemon/client/wire.ts:45-50`; `daemon/client/runtime-files.ts:10-35`). TCP port is read from `orchd.port` as a decimal number validated 1–65535 (`daemon/client/runtime-files.ts:42-59`; `protocol/discovery.ts:13-15,40-42`). `connectDaemon` dials socket first, then TCP port file; these probes are deliberately not retried (`daemon/client/rpc.ts:79-90`). There is a per-dial timeout argument. Subscription reconnects forever using exponential backoff from `daemon.reconnect_base_ms` to `daemon.reconnect_cap_ms` (defaults 250 and 5,000ms), rereading the port path each attempt (`daemon/client/rpc.ts:145-170,174-195`; `settings/schema.ts:105`).

The RPC client itself does not start orchd when absent. The reachability layer’s `ensureDaemon` probes status, assesses lock/liveness, and if no live daemon can answer, calls `daemonize` with `daemonEntrypoint()`, then probes through a bounded startup grace (`daemon/client/reach.ts:198-230`). `daemonEntrypoint` is `ORCHD_ENTRYPOINT` or packaged `dist/daemon/orchd.js` (`daemon/client/process.ts:24-27`). Thus callers that invoke `ensureDaemon` start it; plain `rpcCall` only dials.

## Timeouts and size limits

- Socket connect and RPC response each use the caller-supplied `timeoutMs`; connect timeout rejects without destroying an in-flight native connection, response timeout destroys the socket (`daemon/client/rpc.ts:35-63,95-109`). No wire-level universal value is imposed there.
- Subscription reconnect bounds: configurable `daemon.reconnect_base_ms`/`reconnect_cap_ms`, defaults 250/5,000ms (`daemon/client/rpc.ts:145-151`; `settings/schema.ts:105`).
- `await-pushes.waitMs` and `await-answer.waitMs` are request-level positive integers, with handler timer on `await-pushes` (`protocol/methods.ts:...`; `daemon/server/rpc.ts:243-322`).
- Event replay max: 1,000 (`daemon/server/replay.ts:27-42`). Slow subscriber limit: `daemon.subscriber_queue_bytes`, default 8,388,608 (`daemon/server/rpc.ts:414-428`; `settings/schema.ts:105,354`).
- TCP port is 1–65,535 (`protocol/discovery.ts:13-15,40-42`); daemon bearer token is 32 random bytes rendered as hex (`daemon/server/rpc.ts:46,375-380`).
- No general maximum line length, JSON body size, params size, event size, or number of requests per connection was found in the assigned protocol/client/server files. HTTP REST calls use `Content-Length`; stream calls get an HTTP 200 line-content envelope, while one-shot calls return JSON (`daemon/server/http-envelope.ts:28-35,55-62,134-147`).

*Line-number note:* ellipses above indicate method schema locations in the large `protocol/methods.ts`; relevant schema names and fields are `RPC_PARAMS` (`subscribe-events`, `watch`, `attach`, `ack`, `await-pushes`) and `RPC_RESULTS` (`subscribe-events`, `watch`, `attach`, `await-pushes`).