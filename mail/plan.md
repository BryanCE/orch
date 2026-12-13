# mail
`orch message` becomes the one way to put text in front of a running agent. `steer`, `broadcast` and `answer` go away, at every layer: verb, RPC, REST, wire, control kind, adapter method.

## The model
- Two primitives. A task (`dispatch`, the queue, `pipe` of a result is a message) has a lifecycle and a result. A message is one piece of text into an agent's outbox, with no lifecycle.
- The edge between sender and recipient decides who may send. orchd computes it (`messageEdge` in src/daemon/server/handlers/write.ts):
  - across: both are leading orchs. They must be paired (`requirePaired`).
  - up: the recipient is the sender's lead: the holder of its lease, else its spawner (`leadOf` in src/daemon/server/mail.ts). Only the space wall applies.
  - down: anything else, ruled by the drive gate `governWrite` (space wall, live foreign holder, `--steal`). This is exactly what steer obeyed.
- The recipient's state decides how a message lands: the `mail.to_orch` (across), `mail.to_spawner` (up) and `mail.to_worker` (down) settings, as today: prompt, events, or prompt-unless-focused.
- A message down the tree to an agent that is asking a question answers it (`answerHere`); the result says `answered: true`. On any other edge it is plain text.
- Every message opens with `[from <sender>; reply: orch message <sender> "<text>"]`; a leading orch that watches nothing also reads `; to keep talking, arm orch monitor`. A worker runs no orch verb: it reads `; reply: orch_send to <sender>` with `fleet.worker_peer_tools`, else `; your final reply reaches it` from its lead, else the sender alone.
- The sender is always the stamped caller (`params.actor`). No `from` param.
- `abort` stays: cancel the turn, then message the text.
- Harness APIs keep their own words: pi's `deliverAs: "steer"`, opencode's prompt mode `"steer"`. Those are their wire formats, not orch's.

## The shapes every task builds against

### src/protocol/bridge.ts
```ts
const DISPATCH = z.object({ action: z.literal("dispatch").describe("Dispatches a new task to the agent."), text: z.string().describe("The task text the agent receives.") }).strict().readonly();
const MESSAGE = z.object({ action: z.literal("message").describe("Puts text in front of the agent: its next prompt when idle, its next tool-call boundary mid-turn."), text: z.string().describe("The text, its sender header in front.") }).strict().readonly();
const ANSWER = /* unchanged answer object */;
const MODEL = /* unchanged */;
const ABORT = /* unchanged */;
export const BRIDGE_MESSAGE = z.discriminatedUnion("action", [DISPATCH, MESSAGE, ANSWER, MODEL, ABORT]);
/** A message as its outbox row holds it: who sent it and the bare text. The daemon puts the
 *  header in front at delivery, when it knows the recipient's route. */
export const MESSAGE_ROW = z.object({
  action: z.literal("message").describe("Puts text in front of the agent."),
  from: z.string().describe("The id of the agent that sent it."),
  sender: z.string().describe("The sender's name when it sent it."),
  text: z.string().describe("The text, without its header."),
}).strict().readonly();
export type MessageRow = z.infer<typeof MESSAGE_ROW>;
export const OUTBOX_PAYLOAD = z.discriminatedUnion("action", [DISPATCH, MESSAGE_ROW, ANSWER, MODEL, ABORT]);
```
`MAIL_MESSAGE` and `MailMessage` are gone.

### src/types/control.ts
`ControlAction` kind `"steer"` becomes `"message"`: `{ readonly kind: "message"; readonly text: string; readonly id: string }`.

### src/types/adapter.ts
`SteerRequest` becomes `MessageRequest` (same fields). `AgentAdapter.steer(request: SteerRequest)` becomes `message(request: MessageRequest): AdapterCommand | undefined`, doc: "Build the command that puts text in front of a running agent, or undefined when its bridge or typed input carries it."

### src/protocol/methods.ts
- `steer` and `answer` methods are gone.
- `message` params: governance plus `target` (nonblank), `text` (nonblank), `questionId` (nonblank, optional: "When the target is asking, the question this answers. Refused unless it is the one pending."). No `from`.
- `message` result: `MESSAGE_SENT = ACCEPTED.extend({ answered: z.boolean().describe("Whether the message answered the question the target was asking.") })`, meta id `MessageSent`.
- `council-steer` becomes `council-message`, same params and result.

### src/protocol/shapes/pane.ts (peer drive)
- Request: the `steer` and `answer` actions are replaced by one `message` action: `PEER_DRIVE_TARGET.extend({ action: z.literal("message"), text: nonBlank, from: nonBlank, sender: nonBlank, down: z.boolean(), questionId: nonBlank.nullable() })`.
- Result: the `steer` and `answer` results are replaced by `MESSAGE_SENT.extend({ action: z.literal("message") })`.

### Routes (src/protocol/route-table.ts)
- `steer` and `answer` routes are gone.
- `message`: `{ verb: "post", path: "/agents/{target}/messages", tag: "agents", summary: "Put text in front of an agent: your worker, your lead, or a paired orch. To an asking worker it is the answer." }`.
- `council-message`: `{ verb: "post", path: "/councils/{name}/messages", tag: "councils", summary: "Send one message to every member still writing the current round." }`.

### CLI
- `orch message <target>[,<target>...] <text...>` or `orch message --all <text...>`. Flags: `--all` (operator-only, every live agent you hold), `--steal`, `--space`. `orch message read <code>` stays.
- `orch steer`, `orch broadcast`, `orch answer` are gone. `orch council steer` becomes `orch council message`.
- Delivery report actions: `"dispatch" | "message" | "answer" | "pipe" | "task"`. A message whose result says `answered` reports as `answer`.

## Lanes
| Lane | Work | Agents |
|---|---|---|
| luna | mechanical renames, docs, web | 6 |
| haiku | protocol schemas, CLI | 2 |
The server core (write.ts, mail.ts, result-delivery.ts, drive.ts, host.ts, table.ts, council.ts server) is the lead's own.

## Checkpoint 1, after W1
verify: bun check; then tsc's errors in test/ split into W2 test tasks.
