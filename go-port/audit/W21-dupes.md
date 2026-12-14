# W21: structural clones in the protocol schemas

`bunx fallow dupes` fails on the groups below. The tool matches STRUCTURE, not text: two places of a group have the same code shape and differ only in names and string texts.
Each group lists every place with its current lines.

The fix for a group: one small builder function (or one shared constant) that holds the shape once, called at each place with the parts that differ (the action literal, the nouns of the descriptions, the meta id and description).
Model: `capped(...)` in `packages/orch/src/protocol/shapes/fleet.ts`.

Binding:
- The schema each exported constant builds stays exactly as it is: same field names in the same order, same description texts to the letter, same `.meta({ id, description })`. The generated document must not change by one byte.
- Every exported constant keeps its name and stays exported. A builder is a module-private function unless two files need it; then it lives in the `shapes/*.ts` file that owns the shape and is exported.
- Types stay exact: a builder is generic over what differs (`<const A extends string>(action: A) => z.literal(action)`), never widened. No `as`, no `any`.
- If two places of a group are the same schema, declare it once and reference it.
- If the places share nothing but a one-line idiom and a builder would be longer than what it replaces, answer `blocked: <group> <why>` and leave it.
Run nothing. Report one line per group: `done: group <n> <builder or constant>` or `blocked: group <n> <why>`.

## D1 src/protocol/output/control.ts
### Group 1
`packages/orch/src/protocol/output/control.ts:8-11`
```ts
  name: LEASE_RESULT.shape.name.describe("The name of the agent the message was sent to."),
  action: z.enum(["message", "answer"]).describe("Whether the message was a message or an answer."),
  id: z.string().describe("The id of the message delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "MessageSentOutput", description: "A message or answer sent to an agent." });

```
`packages/orch/src/protocol/output/control.ts:22-25`
```ts
  name: LEASE_RESULT.shape.name.describe("The name of the agent the dispatch was sent to."),
  action: z.literal("dispatch").describe("The delivery action."),
  id: z.string().describe("The id of the dispatch delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "DispatchOutput", description: "A dispatch delivered to an agent." });

```
`packages/orch/src/protocol/output/control.ts:30-33`
```ts
  name: LEASE_RESULT.shape.name.describe("The name of the agent the piped text was sent to."),
  action: z.literal("pipe").describe("The delivery action."),
  id: z.string().describe("The id of the pipe delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "PipeOutput", description: "Text piped from one agent to another." });

```
`packages/orch/src/protocol/output/fleet.ts:26-29`
```ts
    name: z.string().describe("The name of the agent receiving the dispatch."),
    key: z.string().describe("The key that identifies the agent."),
    id: z.string().describe("The dispatch identifier."),
    ack: DELIVERY_ACK.describe("The delivery acknowledgement."),
  }).meta({ id: "SpawnDispatchOutput", description: "One prompt dispatch made during spawn." })).describe("The prompt dispatches made during spawn."),
  daemon: z.string().describe("Whether the daemon control plane is available."),
```

### Group 8
`packages/orch/src/protocol/output/control.ts:57-64`
```ts

export const ORPHAN_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The orphan agent's id."),
  name: LEASE_RESULT.shape.name.describe("The orphan agent's name."),
}).meta({ id: "OrphanOutput", description: "One orphan agent available to adopt." });

export const ADOPT_LIST_OUTPUT = z.strictObject({
  orphans: z.array(ORPHAN_OUTPUT).describe("Orphan agents available to adopt."),
}).meta({ id: "AdoptListOutput", description: "The orphan agents available to adopt." });

```
`packages/orch/src/protocol/output/control.ts:70-75`
```ts

export const REAP_DEAD_AGENT_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The reaped agent's id."),
  name: LEASE_RESULT.shape.name.describe("The reaped agent's name."),
}).meta({ id: "ReapDeadAgentOutput", description: "One agent reaped by the caller." });

export const REAP_DEAD_OUTPUT = z.array(REAP_DEAD_AGENT_OUTPUT).meta({ id: "ReapDeadOutput", description: "The agents reaped by the caller." });

```

### Group 9
`packages/orch/src/protocol/output/control.ts:8-17`
```ts
  name: LEASE_RESULT.shape.name.describe("The name of the agent the message was sent to."),
  action: z.enum(["message", "answer"]).describe("Whether the message was a message or an answer."),
  id: z.string().describe("The id of the message delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "MessageSentOutput", description: "A message or answer sent to an agent." });

export const MESSAGE_REFUSED_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the message was refused for."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the message was refused for."),
  refused: z.string().describe("Why the message was refused."),
}).meta({ id: "MessageRefusedOutput", description: "A message refused for one agent." });

```
`packages/orch/src/protocol/output/control.ts:22-42`
```ts
  name: LEASE_RESULT.shape.name.describe("The name of the agent the dispatch was sent to."),
  action: z.literal("dispatch").describe("The delivery action."),
  id: z.string().describe("The id of the dispatch delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "DispatchOutput", description: "A dispatch delivered to an agent." });

export const PIPE_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the piped text was sent to."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the piped text was sent to."),
  action: z.literal("pipe").describe("The delivery action."),
  id: z.string().describe("The id of the pipe delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "PipeOutput", description: "Text piped from one agent to another." });

export const MODEL_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The target agent handle or key."),
  name: LEASE_RESULT.shape.name.describe("The target agent's name."),
  requested: z.string().describe("The model requested by the caller."),
  old: z.string().nullable().describe("The model previously set on the agent, or null when unknown."),
  now: z.string().describe("The model now set on the agent."),
  unchanged: z.boolean().describe("Whether the requested model was already set."),
}).meta({ id: "ModelOutput", description: "The result of setting or retaining an agent's model." });

```

## D2 src/protocol/output/fleet.ts
### Group 2
`packages/orch/src/protocol/output/fleet.ts:8-13`
```ts

export const SPAWN_CREATED_AGENT = z.strictObject({
  key: z.string().describe("The key that identifies the agent."),
  handle: z.string().describe("The handle of the agent's place."),
  name: z.string().describe("The name of the agent."),
  cwd: z.string().describe("The working directory of the agent."),
  branch: z.string().nullable().describe("The agent's branch, or null when it has none."),
}).meta({ id: "SpawnCreatedAgent", description: "One agent named in the spawn output." });
```
`packages/orch/src/protocol/shapes/spawn.ts:79-84`
```ts

export const SPAWNED_AGENT = z.strictObject({
  key: z.string().describe("The key the started agent is registered under."),
  handle: z.string().describe("The handle the started agent is reached by."),
  name: z.string().describe("The name of the started agent."),
  cwd: z.string().describe("Working directory the started agent runs in."),
  branch: z.string().nullable().describe("Git branch the agent's worktree is on, or null when it has no worktree."),
  harness: ADAPTER_ID,
```

### Group 3
`packages/orch/src/protocol/output/fleet.ts:36-37`
```ts
  host: z.string().describe("The host running the agents."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  panes: z.array(z.strictObject({ key: z.string().describe("The agent key."), handle: z.string().describe("The pane handle.") }).meta({ id: "SpawnPaneOutput", description: "A local pane showing an agent on the remote host." })).de
  requested: z.number().describe("The number of agents requested."),
```
`packages/orch/src/protocol/shapes/spawn.ts:134-138`
```ts
  requested: z.number().int().positive().describe("How many agents the spawn asked to launch."),
  agents: z.array(SPAWNED_AGENT).describe("The agents the spawn started, one entry each."),
  panes: z.array(z.strictObject({
    key: z.string().describe("The key of the agent the pane shows."),
    handle: z.string().describe("The plexer handle of the pane."),
  }).meta({ id: "SpawnedPane", description: "A pane on this machine that shows one agent a launch started." })).describe("This machine's panes showing agents on the launch's host, one entry each."),
  harnesses: z.array(HARNESS_TRAITS).describe("The traits of each harness the launch used."),
```

### Group 4
`packages/orch/src/protocol/output/fleet.ts:18-22`
```ts
  backend: z.string().describe("The backend the fleet launched in."),
  tab: z.string().nullable().describe("The tab the fleet launched in, or null when none."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  requested: z.number().describe("The number of agents requested."),
  created: z.number().describe("The number of agents created."),
  registered: z.number().nullable().describe("The number of agents confirmed registered, or null when unknown."),
  warnings: z.array(z.string()).describe("The warnings from pinning models."),
```
`packages/orch/src/protocol/output/fleet.ts:44-48`
```ts
export const SPAWN_HEADLESS_OUTPUT = z.strictObject({
  backend: z.string().describe("The backend the fleet launched in."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  requested: z.number().describe("The number of agents requested."),
  created: z.number().describe("The number of agents created."),
  registered: z.number().nullable().describe("The number of agents confirmed registered, or null when unknown."),
}).meta({ id: "SpawnHeadless", description: "The result of a headless spawn on this host." });
```

## D3 src/protocol/shapes/pane.ts
### Group 5
`packages/orch/src/protocol/shapes/pane.ts:73-76`
```ts
  z.strictObject({ kind: z.literal("result").describe("Discriminator: the wait is for a stored result.") }).meta({ id: "WaitUntilResult", description: "Waits for a result of the agent to be stored." }),
  z.strictObject({ kind: z.literal("registered").describe("Discriminator: the wait is for the agent to be registered.") }).meta({ id: "WaitUntilRegistered", description: "Waits for the agent's row to exist." }),
]).meta({ id: "WaitUntil", description: "What a held wait on an agent waits for: its state, its coming up, a stored result, or its row existing." });

export type WaitUntil = z.infer<typeof WAIT_UNTIL>;

```
`packages/orch/src/protocol/shapes/spawn.ts:25-33`
```ts
  }).meta({ id: "OriginDecisionApprove", description: "The human approves a request held by a linked host for this host's work, for the stated duration." }),
  z.strictObject({ decision: z.literal("deny").describe("Discriminator: the human denies the request.") }).meta({ id: "OriginDecisionDeny", description: "The human denies a request held by a linked host for this host's work." }),
]).meta({ id: "OriginDecision", description: "The human's decision on a request a linked host holds for this host's work: approve for `ttlMs`, or deny." });

export const RELAUNCH = z.strictObject({
  harnessId: nonBlank.describe("Id of the harness the restarted agent launches on."),
  extension: nonBlank.describe("Name of the orch extension that drives the restarted agent's harness."),
  model: nonBlank.describe("The model the restarted agent runs on."),
  thinking: THINKING_LEVEL,
}).meta({ id: "Relaunch", description: "The harness and tuning a restart relaunches an agent on." });

```
`packages/orch/src/protocol/shapes/worktree.ts:27-30`
```ts
  z.strictObject({ action: z.literal("land").describe("Discriminator: orchd landed the worktree's branch."), strategy: WORKTREE_LANDING }).meta({ id: "WorktreeActedLand", description: "An action that landed the worktree's branch."
  z.strictObject({ action: z.literal("remove").describe("Discriminator: orchd removed the worktree.") }).meta({ id: "WorktreeActedRemove", description: "An action that removed the worktree." }),
]).meta({ id: "WorktreeActed", description: "What orchd did with an agent's worktree, on the host the worktree is on." });

export type WorktreeActed = z.infer<typeof WORKTREE_ACTED>;

```

### Group 11
`packages/orch/src/protocol/shapes/pane.ts:73-76`
```ts
  z.strictObject({ kind: z.literal("result").describe("Discriminator: the wait is for a stored result.") }).meta({ id: "WaitUntilResult", description: "Waits for a result of the agent to be stored." }),
  z.strictObject({ kind: z.literal("registered").describe("Discriminator: the wait is for the agent to be registered.") }).meta({ id: "WaitUntilRegistered", description: "Waits for the agent's row to exist." }),
]).meta({ id: "WaitUntil", description: "What a held wait on an agent waits for: its state, its coming up, a stored result, or its row existing." });

export type WaitUntil = z.infer<typeof WAIT_UNTIL>;

```
`packages/orch/src/protocol/shapes/worktree.ts:27-30`
```ts
  z.strictObject({ action: z.literal("land").describe("Discriminator: orchd landed the worktree's branch."), strategy: WORKTREE_LANDING }).meta({ id: "WorktreeActedLand", description: "An action that landed the worktree's branch."
  z.strictObject({ action: z.literal("remove").describe("Discriminator: orchd removed the worktree.") }).meta({ id: "WorktreeActedRemove", description: "An action that removed the worktree." }),
]).meta({ id: "WorktreeActed", description: "What orchd did with an agent's worktree, on the host the worktree is on." });

export type WorktreeActed = z.infer<typeof WORKTREE_ACTED>;

```

### Group 15
`packages/orch/src/protocol/shapes/pane.ts:25-28`
```ts
  z.strictObject({ kind: z.literal("here").describe("Discriminator: the place is this machine."), plexer: z.string().nullable().describe("The plexer the agent's pane is addressed by, or null when it has none."), handle: z.string()
  z.strictObject({ kind: z.literal("host").describe("Discriminator: the place is a linked host."), host: z.string().describe("The name of the linked host that runs the agent.") }).meta({ id: "LifecyclePlaceHost", description: "An 
]).meta({ id: "LifecyclePlace", description: "Where a resolved agent runs. `here`: this machine, with the plexer and handle its pane is addressed by. `host`: a linked host, named; only that host's orchd acts on it." });

export type LifecyclePlace = z.infer<typeof LIFECYCLE_PLACE>;

```
`packages/orch/src/protocol/shapes/pane.ts:35-38`
```ts
  z.strictObject({ outcome: z.literal("aborted").describe("Discriminator: the outcome is aborted.") }).meta({ id: "AbortedAborted", description: "The turn was aborted." }),
  z.strictObject({ outcome: z.literal("answer").describe("Discriminator: the outcome is an answer."), reason: PANE_ANSWER_REASON, text: z.string().describe("The message explaining why abort does not apply to the agent.") }).meta({
]).meta({ id: "Aborted", description: "What an abort did: the turn cancelled, or why abort does not apply to that agent." });

export const PANE_ANSWER = variant("answer", "Selects the answer kind.", { reason: PANE_ANSWER_REASON, text: z.string().describe("The message explaining why the pane verb does not apply to the agent.") }).meta({ id: "PaneAnswer", 

```

## D4 src/protocol/methods.ts
### Group 6
`packages/orch/src/protocol/methods.ts:435-437`
```ts
    z.strictObject({ kind: z.literal("created").describe("Discriminator: a tab was created."), group: BACKEND_GROUP, rootHandle: z.string().describe("The root handle value.") }).meta({ id: "TabResultCreated", description: "A tab w
    z.strictObject({ kind: z.literal("done").describe("Discriminator: the tab operation completed."), tab: z.strictObject({ id: z.string().describe("The identifier."), label: z.string().nullable().describe("The label value.") }).d
  ]).meta({ id: "TabResult", description: "The result of a tab operation." }),
  "agent-closed": z.strictObject({ outcome: SIGNAL_OUTCOME }),
  "adopt-agent": OK,
```
`packages/orch/src/protocol/methods.ts:491-494`
```ts
    z.strictObject({ state: z.literal("asked").describe("Discriminator: a grant test was asked."), requestId: z.string().describe("The request id value."), test: z.string().describe("The test value."), signer: SIGNER_KIND }).meta(
    z.strictObject({ state: z.literal("used").describe("Discriminator: a grant test was used."), accepted: z.boolean().describe("The accepted value.") }).meta({ id: "GrantTestResultUsed", description: "A grant test approval was us
  ]).meta({ id: "GrantTestResult", description: "The result of a grant test operation." }),
  /** null: the human has not chosen, and no grant is approved. */
  "grant-signer": z.strictObject({ signing: SIGNING_VIEW.nullable() }),
  "grant-signer-set": z.discriminatedUnion("state", [
```
`packages/orch/src/protocol/methods.ts:528-536`
```ts
    z.strictObject({ state: z.literal("dropped").describe("Discriminator: the question was dropped.") }).meta({ id: "AwaitAnswerResultDropped", description: "The question was dropped before it was answered." }),
    z.strictObject({ state: z.literal("pending").describe("Discriminator: no answer arrived before the wait ended.") }).meta({ id: "AwaitAnswerResultPending", description: "The question had no answer before the wait ended." }),
  ]).meta({ id: "AwaitAnswerResult", description: "The result of waiting for an answer to a question." }),
  /** `place` is where the watch stands now, null without a watch. A watch whose place the log no
   *  longer holds goes on from the current place. */
  "await-pushes": z.strictObject({
    place: EVENT_LOG_PLACE.nullable(),
    deliveries: z.array(BRIDGE_DELIVERY).describe("The deliveries to the agent."),
    monitor: z.array(MONITOR_ENTRY).describe("The monitor entries rendered for the watch."),
  }),
  ack: OK,
```

### Group 12
`packages/orch/src/protocol/methods.ts:435-437`
```ts
    z.strictObject({ kind: z.literal("created").describe("Discriminator: a tab was created."), group: BACKEND_GROUP, rootHandle: z.string().describe("The root handle value.") }).meta({ id: "TabResultCreated", description: "A tab w
    z.strictObject({ kind: z.literal("done").describe("Discriminator: the tab operation completed."), tab: z.strictObject({ id: z.string().describe("The identifier."), label: z.string().nullable().describe("The label value.") }).d
  ]).meta({ id: "TabResult", description: "The result of a tab operation." }),
  "agent-closed": z.strictObject({ outcome: SIGNAL_OUTCOME }),
  "adopt-agent": OK,
```
`packages/orch/src/protocol/methods.ts:528-536`
```ts
    z.strictObject({ state: z.literal("dropped").describe("Discriminator: the question was dropped.") }).meta({ id: "AwaitAnswerResultDropped", description: "The question was dropped before it was answered." }),
    z.strictObject({ state: z.literal("pending").describe("Discriminator: no answer arrived before the wait ended.") }).meta({ id: "AwaitAnswerResultPending", description: "The question had no answer before the wait ended." }),
  ]).meta({ id: "AwaitAnswerResult", description: "The result of waiting for an answer to a question." }),
  /** `place` is where the watch stands now, null without a watch. A watch whose place the log no
   *  longer holds goes on from the current place. */
  "await-pushes": z.strictObject({
    place: EVENT_LOG_PLACE.nullable(),
    deliveries: z.array(BRIDGE_DELIVERY).describe("The deliveries to the agent."),
    monitor: z.array(MONITOR_ENTRY).describe("The monitor entries rendered for the watch."),
  }),
  ack: OK,
```

## D5 src/protocol/shapes/reports.ts
### Group 7
`packages/orch/src/protocol/shapes/reports.ts:9-11`
```ts
  variant("add", "Discriminator: one entry is appended to the prompt entries.", { entry: nonBlank.describe("The prompt entry to append.") }).meta({ id: "PromptChangeAdd", description: "One entry is appended to the prompt entries."
  variant("remove", "Discriminator: the entry at a position is removed.", { position: z.number().int().positive().describe("The position of the entry to remove, counted from one.") }).meta({ id: "PromptChangeRemove", description: 
  variant("clear", "Discriminator: every prompt entry is removed.", {}).meta({ id: "PromptChangeClear", description: "Every prompt entry is removed." }),
  variant("set", "Discriminator: the prompt value is replaced.", { value: nonBlank.describe("The new prompt value."), base: z.string().min(1).nullable().describe("The directory the value is resolved against, or null when the host 
]).meta({ id: "PromptChange", description: "A change to the prompt entries: list, add, remove, clear, or set." });
```
`packages/orch/src/protocol/shapes/session.ts:51-56`
```ts
  variant("tail", "Discriminator: reads the last lines of the agent's session.", {
    lines: z.number().int().positive().describe("How many lines to read."),
  }).meta({ id: "AgentReadTail", description: "A request to read the last lines of the agent's session." }),
  variant("session", "Discriminator: reads the agent's session view.", {}).meta({ id: "AgentReadSession", description: "A request to read the agent's session view." }),
  variant("screen", "Discriminator: reads the agent's screen.", {
    lines: z.number().int().positive().describe("How many lines of the screen to read."),
  }).meta({ id: "AgentReadScreen", description: "A request to read the agent's screen." }),
  variant("log", "Discriminator: reads the agent's log records.", {
```

## D6 src/protocol/output/results.ts
### Group 10
`packages/orch/src/protocol/output/results.ts:45-48`
```ts
  host: z.string().nullable().describe("The host the session came from, or null when it came from this host."),
  sessionPath: z.string().nullable().describe("The path of the session file, or null when none was recorded."),
  model: z.unknown().describe("The model in the session view, or null when absent."),
  provider: z.unknown().describe("The provider in the session view, or null when absent."),
  thinking: z.unknown().describe("The thinking level in the session view, or null when absent."),
  cost: z.unknown().describe("The cost in the session view, or null when absent."),
```
`packages/orch/src/protocol/output/results.ts:64-67`
```ts
  cost: z.number().describe("The session cost, or zero when absent."),
  tokens: z.unknown().describe("The token totals, or null when absent."),
  model: z.unknown().describe("The model, or null when absent."),
  provider: z.unknown().describe("The provider, or null when absent."),
  thinking: z.unknown().describe("The thinking level, or null when absent."),
}).meta({ id: "SessionOutput", description: "The session file and summary fields reported by the session command." });
```

## D7 src/protocol/notify.ts
### Group 13
`packages/orch/src/protocol/notify.ts:84-88`
```ts
    task: z.string().describe("The task that changed state."),
    lastError: z.string().optional().describe("The task's last error, when it has one."),
  }).meta({ id: "NotifyEventTask", description: "A task changed state." }),
]).meta({ id: "NotifyEvent", description: "One event the daemon publishes about an agent or a task: a state change, a question, a mail, a close, a harness event, or a task change." });

export type NotifyEvent = z.infer<typeof NOTIFY_EVENT>;
export type EventIdentity = z.infer<typeof identitySchema>;
```
`packages/orch/src/protocol/shapes/session.ts:60-64`
```ts
    level: LOG_LEVEL.optional(),
    dispatch: nonBlank.optional().describe("Only the records of this dispatch."),
  }).meta({ id: "AgentReadLog", description: "A request to read the agent's log records." }),
]).meta({ id: "AgentRead", description: "What a caller asks to read of one agent." });
/** What a caller asks to read. */
export type AgentRead = z.infer<typeof AGENT_READ>;

```

## D8 src/protocol/shapes/session.ts
### Group 14
`packages/orch/src/protocol/shapes/session.ts:77-81`
```ts
      source: RESULT_SOURCE,
      payload: JSON_VALUE.describe("The result, in the shape its source gave it."),
    }, "Whether the agent's result was found.", "AgentResultLookup").meta({ id: "AgentResultLookup", description: "Whether the agent's result was found." }),
  }).meta({ id: "AgentReadingResult", description: "The answer to a result read." }),
  variant("tail", "Discriminator: the answer to a tail read.", {
    lookup: lookupOf("Marks a lookup that found the session.", {
      sessionPath: z.string().nullable().describe("The path of the agent's session file, or null when it has none."),
```
`packages/orch/src/protocol/shapes/session.ts:89-93`
```ts
      sessionPath: z.string().describe("The path of the agent's session file."),
      view: SESSION_VIEW.nullable(),
    }, "Whether the agent's session was found.", "AgentSessionLookup").meta({ id: "AgentSessionLookup", description: "Whether the agent's session was found." }),
  }).meta({ id: "AgentReadingSession", description: "The answer to a session read." }),
  variant("screen", "Discriminator: the answer to a screen read.", {
    lookup: z.discriminatedUnion("kind", [
      variant("found", "Discriminator: marks a lookup that found the screen.", {
```
