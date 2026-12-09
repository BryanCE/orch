# grants-cross-host: where it stands

The plan is `grants-cross-host/PLAN.md`. Tasks are in `grants-cross-host/tasks/`, and the index is `grants-cross-host/INDEX.md`.

## Goals

1. **The human decides grants where they are.** Host A asks host B to run an agent. When that agent hits a gated command on B, the human approves or denies it on A with `orch grant <id>`, as if the request were local. A is the decider unless the human says otherwise.
2. **The rules come from where the work runs.** What is gated on B comes from B's global `settings.json`, with B's project `.orch/settings.json` over it, and the local file wins. Nothing travels from A to B. The same repo on two machines needs nothing extra.
3. **`orch settings --host B` from A.** The human reads and writes a linked host's global settings from here: plain keys, models, skills, notify sinks and prompt entries, plus the editor.
4. **orchd does every settings write.** The CLI only asks. The one exception is `orch setup`, which runs before orchd does. orchd diffs the leaves and applies only the changed keys under lock, so two writers of different keys keep each other's change. orchd also rules on who may write: an agent writes only `agents.writable_settings`, a linked host's orchd never writes `grants.*`, and `--host` is the human's alone.

## Design for goals 1 and 2

- B keeps the request in its own store, with `asked_by: <A's host id>` added to the action. B's own human never answers it, and its approval never passes a local action.
- `guardFor(orchDir, settings, agent)` in `src/grants/registry.ts` gives an agent that another host asked for `originGrants`, and every other agent the normal `guardOf`.
- A lists B's requests over the link with `peer-grants`, next to its own. The `grants` result carries `host` on each request plus an `unreachable` list.
- When the human approves on A, A's own layer approves the same action with `for_host: <B>` added. That is orch's own answer, or garm's signature. A spends that approval at once and sends `peer-grant {id, decided}` to B, which records the decision with the same time to live. The agent retries, and B spends it.
- A deny goes straight to B.

## Done

| Part | State |
|---|---|
| Settings RPCs `settings-read`, `settings-write`, `skills-install`, `prompt-entries` | landed |
| The editor's async saves and prompt row through orchd | landed |
| `orch host add` writing through orchd; `--host` flag on `orch settings` | landed |
| `commands/settings.ts` T3a to T3c | landed |
| Tests: `settings-edits`, `settings-write-rpc`, `settings-prompt-rpc`; shared `test/helpers/rpc-context.ts` | landed |
| W3 T13: protocol `peer-grants`, `peer-grant`, new `grants` result | landed |
| W3 T14a: `approveFor`, `challengeFor`, `approveSignedFor`, `linkedHostsRunningAgents` | landed |
| W3 T12: `grants/store.ts`, `grants/origin.ts`, `guardFor` | mostly landed; check `grants/orch/index.ts` against the task |

## Left to do, in order

1. **W1b T3d.** Finish `src/commands/settings.ts`: `runSettingsVerb`, `settingsRoot`, `settingsThinking` and the provenance table on the session. It was cut off partway through and its edits are uncommitted.
2. **W3 T12 check.** `grants/orch/index.ts` should spread `storeGrants` and drop the imports it no longer uses.
3. **W3 T14b.** New `handlers/grant-linked.ts` and the `table.ts` wiring.
4. **W3 T15.** `tool-gate.ts` uses `guardFor`, and `commands/grant.ts` shows `on host` and the unreachable hosts.
5. **W3 T16.** Add a `HandlePeerDecide` row to `laws/Operator.bend` and `scripts/laws/topics/operator.ts`.
6. **W3 T17.** `test/grant-linked.test.ts`.
7. **Checkpoint.**
   - `bun check`.
   - Tests: the settings-*, `commands-hosts`, and grant-* files.
   - `bun run laws`.
8. **Hand-off to Bryan.**
   - `bun run protocol` regenerates `protocol/rpc.schema.json`, which `check:protocol` needs.
   - `bun run build:orch:dev`.
   - A two-host walkthrough: spawn on B from A, hit a gated command, run `orch grant` on A, and the agent retries on B.

## Out of scope

- `--local --host`.
- New-space spawn grants on a linked host.
- Notifications for grants.
