# Agent presence files

Agent directories are under `agents/<agent-id>/` in the orch directory. The id is the minted agent id. The orch directory is the `ORCH_DIR` path when set, otherwise `.orch` under the user's home directory.

Live presence is not a file. Harnesses report status and results over the daemon socket; orchd stores current status and results in the store. `loadPresence` composes the stored status, latest result and process liveness. The `PRESENCE_SCHEMA` constant in `src/presence/schema.ts` is `1`. It is the stamp for a `status.json` record, but orch's current live status path does not write or read that file. The JSONL history files below do not carry this stamp.

## History files

Each line is one compact JSON object followed by LF. orchd queues history lines and appends them asynchronously. The containing agent directory supplies the agent identity unless the record also has a `key` field. These files are append-only history; none is read back as state.

### `agents/<agent-id>/status.jsonl`

Written by orchd after an accepted status report changes the agent's state. Each line contains:

| Field | Shape |
|---|---|
| `ts` | Required epoch milliseconds for the report. |
| `agentId` | Not written; the directory identifies the agent. |
| `updatedAt` | Not written. |
| Other status-row fields | Only fields changed from the previous logged status, each under its `AgentStatusRow` name. |
| `question` | Optional question text, present when the new state is `asking` and a pending question exists. |

The possible status-row fields are `state`, `lastError`, `modelProvider`, `modelId`, `thinking`, `task`, `dispatchId`, `lastText`, `currentFile`, `filesTouched`, `tokensIn`, `tokensOut`, `cacheRead`, `cacheWrite`, `cost`, `contextTokens`, `contextPercent`, `turns`, `sessionPath`, `sessionId`, `project`, `extensionHash`, `startedAt`, `finishedAt`, and `blockedMessage`. Their types follow `AgentStatusRow`: `state` is a string; the text fields are string or null; the token, cost, context, turn and time fields are number or null. A given line contains only fields that changed.

The reader is a human or a JSONL tool. orchd does not read these lines back. Retention may inspect the containing directory's modification time, not the record contents.

### `agents/<agent-id>/results.jsonl`

Written by orchd when it accepts an agent's result report. Each line has these fields:

| Field | Shape |
|---|---|
| `ts` | Required epoch milliseconds when orchd accepted the report. |
| `key` | Required agent id. |
| `text` | Required result text. |
| `dispatchId` | Optional string or null. |
| `task` | Optional string or null. |
| `model` | Optional `{ provider: string, id: string }`, or null. |
| `thinking` | Optional string or null. |
| `tokens` | Optional token totals or null. |
| `cost` | Optional number or null. |
| `turns` | Optional number or null. |
| `sessionPath` | Optional string or null. |
| `finishedAt` | Required epoch milliseconds. |

The fields after `key` follow `ResultReport`. orchd does not read this JSONL file back. The current result is read from the store; adapter result extraction reads the composed presence entry, not this file.

### `agents/<agent-id>/outcomes.jsonl`

Written by orchd when it accepts an agent's report of a control command. Each line has:

| Field | Shape |
|---|---|
| `ts` | Required epoch milliseconds when orchd recorded the outcome. |
| `key` | Required agent id. |
| `id` | Required control command id. |
| `command` | Required command name. |
| `requested` | Required `{ model: string }`. |
| `applied` | Optional `{ model: string, thinking?: string }`. |
| `error` | Optional error string. |

No reader reads this file back. The live outcome is delivered over the daemon link and recorded in the store.

### `agents/<agent-id>/scores.jsonl`

Written by orchd when it scores a finished council review. Each line has:

| Field | Shape |
|---|---|
| `ts` | Required epoch milliseconds when scored. |
| `key` | Required agent id. |
| `dispatchId` | Required dispatch id. |
| `council` | Required council name. |
| `round` | Required round number. |
| `member` | Required member name. |
| `score` | Present when scoring succeeded; a number. |
| `problem` | Present when scoring failed; a string. |

`score` and `problem` are mutually exclusive. Nothing reads this file back to decide anything; council scores are in the store.
