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

## Built

- Settings through orchd: the RPCs `settings-read`, `settings-write`, `skills-install`, `prompt-entries`; the editor; `orch host add`; `orch settings --host`. `src/commands/settings.ts` runs on a `SettingsSession`.
- Grants decided where the human is (W3 T12 to T17):
  - `src/grants/store.ts`, `src/grants/origin.ts`, `guardFor` in `src/grants/registry.ts`.
  - Protocol `peer-grants`, `peer-grant`; the `grants` result carries `host` and `unreachable`.
  - `src/daemon/server/handlers/grant-linked.ts`, wired in `handlers/table.ts`. `askLinkedHosts` in `handlers/lifecycle.ts` asks the linked hosts, for grants and for questions.
  - `tool-gate.ts` gates with `guardFor`. `orch grant` shows `on host` and the hosts that did not answer.
  - `laws/Operator.bend` has `HandlePeerDecide`. `grant_writers_are_owned` in `laws/LAWS.bend` lists `guardFor` in the tool gate and `guardOf` in `grant-linked.ts`.
  - `test/grant-linked.test.ts`.
- Checkpoint passed: lint, tc, check:bridge, check:layers, check:protocol, `bun run laws`, and the settings, hosts and grant test files.

## Left: Bryan

1. Remove the second orch install on Windows. `orch doctor` now fails its `orch-install` check while two are on PATH.
2. `bun run build:orch:dev`.
3. A two-host walkthrough: spawn on B from A, hit a gated command, run `orch grant` on A, and the agent retries on B.

## Out of scope

- `--local --host`.
- New-space spawn grants on a linked host.
- Notifications for grants.
