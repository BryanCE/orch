# Server-side Claude mod review

Read-only source review; no runtime claim. Paths below are relative to `packages/orch/`. Defects are ordered most serious first.

## 1. HTTP executes bytes outside the declared body and cannot finish an unterminated last line

**Location:** `src/daemon/server/http-envelope.ts:90-97`; `src/daemon/server/rpc.ts:268`; `src/daemon/client/wire.ts:334-347`.

**Input:** On the private socket, send `POST /rpc HTTP/1.1\r\nContent-Length: 1\r\n\r\n` followed by `{"id":1,"method":"ack","params":{"id":"d"}}\n`. The declared body contains only `{`; the rest is outside it.

**What happens:** The line reader waits for the newline, then passes the entire JSON line to `readBodyLine`. That function subtracts its full size, accepts a negative `unread`, and executes the ack. It never restricts the dispatched bytes to the declared body. Conversely, an otherwise valid JSON request body with its exact Content-Length but no final newline is never dispatched or answered while the connection stays open: the line reader never hands those bytes to the envelope. If a peer closes after a short body, there is no EOF callback to reject the incomplete envelope or flush the final body line.

**Exact fix:** At `rpc.ts:268`, replace HTTP's outer newline framing with a byte-oriented connection reader. Consume headers through CRLFCRLF, then consume exactly Content-Length bytes before interpreting body records; decode those bytes as UTF-8 and split into request lines, including a nonblank final line without a newline. Never pass overflow bytes to a body record; close/discard them under this one-request-per-connection protocol. Reject an incomplete header/body on EOF. Leave the existing bare-RPC newline reader for non-HTTP connections. Do not merely clamp `unread`: that still dispatches bytes outside the body.

## 2. Prompt reports can invent a dispatch or reassign an existing run

**Location:** `src/daemon/server/status-report.ts:121-142`, especially `dispatchId: delivery?.id ?? launchRun`; subsequent run write at `:96-97`. Related: `src/store/run-rows.ts:62-67`.

**Input:** For existing local agent A, send `report-prompt` with `delivery: {"id":"unknown","action":"dispatch"}`. Alternatively use the dispatch id of an unsettled run belonging to agent B.

**What happens:** No outbox lookup checks existence, target, or action. A's status is bound to that supplied id; `runFromRow` and `upsertRun` create the invented run, or update B's run's mutable `agentKey`, task, and state to A. An unknown steer/answer id likewise changes A to working without validating any delivery.

**Exact fix:** Before constructing a delivery-backed patch in `acceptPromptReport`, load the outbox row with `selectOutboxMessage`; reject if absent, if its canonical target differs from `key`, or if its payload action differs from `delivery.action`. Accept already-acked rows: the mod acks before reporting its prompt. For dispatch, also refuse an existing run whose `agentKey` differs from `key`. Only a validated dispatch id may become `dispatchId`.

## 3. A duplicate prompt report revives completed status

**Location:** `src/daemon/server/status-report.ts:121-142`.

**Input:** Report dispatch D entering at time 100, then report its completion/result at time 200, then repeat the same `report-prompt` for D at time 300. Both prompt reports can name a real, correctly targeted delivered row.

**What happens:** The second report sets status back to `working`, replaces `startedAt` with 300, clears `finishedAt` and `lastText`, and can emit a done-to-working transition. The settled-run guard at `:96` protects the run write, not the agent's status. Even a duplicate before completion moves the status start time.

**Exact fix:** Make prompt application idempotent by delivery id independently of transport ack. Before mutating status, return `{ok:true}` if that delivery's prompt application is already recorded. Persist that application marker in the store in the same transaction as the first prompt-status mutation, so replay after daemon restart also cannot revive status. Do not use outbox `delivered` as this marker: that is set before the first prompt report. Do not only compare the current `dispatchId`: replay of an older delivery after a newer run must also be ignored.

## 4. Abort is silently dropped on a just-ended long poll

**Location:** `src/daemon/server/rpc.ts:125-132`; `src/control/dispatch.ts:218-223`.

**Input:** A Claude `/next` receives a normal delivery. Its `push` calls `socket.end()`. Before the socket's close callback detaches its link, another connection requests abort for that agent.

**What happens:** `attachedLink` still returns that link and `deliverAbort` calls its abort function. `push` sees `writableEnded` and returns without sending anything, but the dispatcher reports successful invocation. Abort has no outbox row, so the following `/next` and the outbox drain cannot resend it.

**Exact fix:** In the shared link `push`, throw `LinkDetachedError(key)` when the socket is destroyed or writable-ended rather than returning success. Make the ephemeral abort path surface that delivery failure to its RPC caller (no success response); the caller can retry after reattach. For successful `/next` delivery, detach this exact link synchronously when ending its response, rather than waiting for socket close. This removes the stale-success window; an abort must never claim invocation when nothing was sent.

## 5. Replacing a `/next` leaves the previous response hanging

**Location:** `src/daemon/server/rpc.ts:137`; `src/control/agent-links.ts:39-40`.

**Input:** Connection A posts `/next` and waits with no pending outbox rows. Before A gets a delivery, connection B posts `/next` for the same agent (for example after a client-side timeout/retry).

**What happens:** `attachLink` overwrites the registry entry without calling the old link's `close`. Future delivery goes to B, correctly. A remains attached in its connection state and its HTTP response never ends from replacement; it waits until its client gives up. A's later detach does not remove B, because `detachLink` checks link identity.

**Exact fix:** In `attachLink`, resolve the canonical key once, save the prior link, install the new link, and call `prior.close()` when the prior link exists and differs from the new link. Installing first preserves the existing identity-based detach protection. Replacement must terminate A's pending response/socket rather than leave it waiting for a delivery it can no longer receive.

## 6. Tool gate allows calls for nonexistent agents

**Location:** `src/daemon/server/handlers/tool-gate.ts:14-26`; caller at `src/daemon/server/handlers/table.ts:129`.

**Input:** `tool-gate` with an unknown nonblank `key`, valid `cwd`, `tool: "Write"`, a file-write input, `command: null`, and `env: {"ORCH_READ_ONLY":"1"}`.

**What happens:** `agentView` is null, so no adapter/tool vocabulary is selected and `readOnlyReason` returns undefined. With a null command the final ruling is `run`. A missing agent bypasses the read-only ruling instead of being rejected. `lockRulingSettings` also falls back to caller-supplied cwd for this unknown agent.

**Exact fix:** At the start of `gateToolCall`, require `agentView(directory, request.key)` to exist; return `{ruling:"refuse", reason: "agent <key> does not exist"}` otherwise. Resolve read-only tools only from that validated view. This keeps unknown identities out of both run and lock rulings.

## Areas with no defect found

- **Chunk boundaries / header block larger than a chunk:** no defect found in newline accumulation itself. `framedLineReader` preserves partial lines across data events and uses the stream's UTF-8 decoder. Headers spanning chunks are accumulated. The body-length boundary defect is entry 1.
- **Two HTTP requests on one connection:** no defect found in ignoring the second request after the first declared body completes. Responses explicitly advertise `Connection: close`, and the envelope enters `closed`. Overshooting the first body inside one line is entry 1.
- **Ordinary `/rpc` answers:** no defect found for complete, correctly framed batches. `owed` increments before handlers run, and `/rpc` waits for body completion and zero outstanding replies. `/next` waits for its delivery after the attach reply.
- **Outbox-backed delivery between `/next` posts:** no permanent-loss defect found in the reviewed retry path. After one delivery ends the response, extra pushes to the ended link may do nothing, but their unacked rows remain open. `src/daemon/server/orchd.ts:167-168` calls `redeliverOpenRows` after reattach; `src/daemon/server/outbox.ts:94-100,124-143` also retains/retries unacked rows. This does not protect ephemeral aborts (entry 4).
- **Prompt with `delivery: null` and a waiting launch run:** no defect found. `waitingRun` reuses the recorded dispatch id only while `startedAt` is null, and `promptStatus` starts that run. A later outside prompt clears the run binding when no unstarted launch run remains.
- **Lock command containing quotes:** no defect found. `lockedCommandLine` (`src/policy/command-gate.ts:64-68`) wraps the whole command with `shellQuote`; `src/util.ts:89-90` escapes embedded single quotes with the POSIX close/escaped-quote/reopen sequence. Double quotes remain literal within the quoted argument. This conclusion covers the POSIX shell contract documented by that helper, not an untested foreign shell.
