import { afterEach, describe, expect, test } from "bun:test";
import { workerHeaderContextOf } from "../src/policy/spawner.ts";
import { testServices } from "./helpers/services.ts";
import { getAdapter } from "../src/adapters/registry.ts";
import { ADAPTER_IDS } from "../src/types/adapter.ts";
import { promptEntry, type PromptEntry } from "../src/settings/append-system.ts";
import { prepareWorkerTask, stripWorkerHeader, taskWithReferences, TASK_MAX, workerPrompt } from "../src/worker-prompt.ts";
import { workerHeaderFor } from "../src/worker-prompt.ts";
import { transitionEventFromRow } from "../src/daemon/server/status-events.ts";
import type { IntegrationRole } from "../src/types/adapter.ts";
import { seedAgent } from "./helpers/agent.ts";
import { statusRow } from "./helpers/presence.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

import type { OrchDir } from "../src/types/core.ts";
const orchDirs: OrchDir[] = [];

function makeTempOrchDir(): OrchDir {
  const directory = tempOrchDir("orch-worker-prompt-");
  orchDirs.push(directory);
  return directory;
}

afterEach(() => {
  while (orchDirs.length > 0) removeTempDir(orchDirs.pop()!);
});

describe("worker prompt capability composition", () => {
  test("the context a caller sends carries no rules", () => {
    const orchDir = makeTempOrchDir();
    const self: Parameters<typeof workerHeaderContextOf>[0] = {
      id: "caller", kind: "agent", space: null, view: null, depth: 0, stored: null,
    };
    const settings = testServices({ orchDir, settings: { workers: { verify_commands: ["bunx oxlint"] } } }).settings.current();
    const context = workerHeaderContextOf(self, settings, undefined);
    expect("verifyCommands" in context).toBe(false);
    expect("gatedCommands" in context).toBe(false);
  });

  test("a read-only worker is told what it is, and no verify command", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { readOnly: { out: null }, verifyCommands: ["bun check"], gatedCommands: ["git push"], maySpawn: true, worktreeBranch: "orch/a" });
    expect(header).toContain("You are read-only: you have the tools that read files, and no shell. You change no file. Your final reply is your result.");
    expect(header).toContain("Never spawn subagents.");
    for (const omitted of ["Verify", "bun check", "git push", "worktree"]) expect(header).not.toContain(omitted);
  });

  test("a read-only worker with an output directory is told where it writes", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { readOnly: { out: "/repo/out" } });
    expect(header).toContain("You write files only inside /repo/out.");
    expect(header).not.toContain("You change no file");
  });

  test("a read-only header strips like any other", () => {
    expect(stripWorkerHeader(workerPrompt("task", false, getAdapter("pi")?.integrations[0], { readOnly: { out: null } }))).toBe("task");
  });

  test("a worker on a worktree branch is told review reads commits, and the verify path is its own", () => {
    const header = workerHeaderFor(undefined, { cwd: "/repo.orch-alpha", worktreeBranch: "orch/alpha", verifyCommands: ["bun check"] });
    expect(header).toContain("on branch orch/alpha");
    expect(header).toContain("Work only inside /repo.orch-alpha.");
    expect(workerHeaderFor(undefined, { cwd: "/repo" })).not.toContain("worktree");
  });

  test("spawn clause follows maySpawn and stripping preserves the task", () => {
    const never = workerPrompt("bare task", false, getAdapter("pi")?.integrations[0], { maySpawn: false });
    expect(never.toLowerCase()).toContain("never spawn");
    expect(stripWorkerHeader(never)).toBe("bare task");

    const may = workerPrompt("bare task", false, getAdapter("pi")?.integrations[0], { maySpawn: true });
    expect(may.toLowerCase()).toContain("you may `orch spawn`");
    expect(may.toLowerCase()).not.toContain("never spawn");
    expect(stripWorkerHeader(may)).toBe("bare task");
  });

  test("a stored task keeps the instructions when its context references fill the cap", () => {
    const longPath = `/tmp/${"p".repeat(TASK_MAX)}/tasks.md`;
    const task = taskWithReferences("Do section T1.", [{ kind: "file", path: longPath }]);
    expect(prepareWorkerTask(workerPrompt(task, false, getAdapter("pi")?.integrations[0])).startsWith("Do section T1.\n\n")).toBe(true);
  });

  test("orch dispatch composition selects the same header per harness", () => {
    expect(workerPrompt("task", false, getAdapter("codex")?.integrations[0])).toBe(`${workerHeaderFor(getAdapter("codex")?.integrations[0])}\n\ntask`);
    expect(workerPrompt("task", false, getAdapter("pi")?.integrations[0])).toBe(`${workerHeaderFor(getAdapter("pi")?.integrations[0])}\n\ntask`);
  });

  // `orch lock` did not serialize anything: agents ran heavy commands concurrently
  // regardless, so the instruction cost tokens on every dispatch and bought nothing.
  // A rule the tool cannot enforce is worse than no rule — it teaches the worker
  // that orch's instructions are advisory.
  test("the worker header does not instruct a lock that does not lock", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0]);
    expect(header).not.toContain("orch lock run");
    expect(header).toContain("Every orch verb (spawn, dispatch, steer, close, reset, status) stays forbidden");
    expect(header).toContain("Verify the files you edited before you report");
    expect(header.toLowerCase()).toContain("never spawn subagents");
  });

  // A pane is a plexer's word for one place an agent can be shown. A headless worker
  // has none, so a header that names one describes an environment the agent is not in.
  test("the header addresses the agent, and names no plexer furniture", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { maySpawn: true, spawnerRepliable: true });
    expect(header.toLowerCase()).not.toContain("pane");
    expect(header.toLowerCase()).not.toContain("workspace");
  });

  // A reader that ran a verify command over a repository it never touched reported its
  // tool's failure as `blocked` in place of its finding.
  test("a task that edits no file runs no verify command", () => {
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], { verifyCommands: ["bunx oxlint"] })).toContain("a task that edits no file runs no verify command");
  });

  test("the verify clause names the configured commands, and asks for the repository's own when there are none", () => {
    const named = workerHeaderFor(getAdapter("pi")?.integrations[0], { verifyCommands: ["bun check", "bun test"] });
    expect(named).toContain("Verify with, over only the files you edited: bun check, bun test.");
    expect(named).not.toContain("this repository already has");

    const unnamed = workerHeaderFor(getAdapter("pi")?.integrations[0], { verifyCommands: [] });
    expect(unnamed).toContain("Run the tests and typechecks this repository already has.");
  });

  test("the header says nothing about the lock: the harness hook takes it", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { verifyCommands: ["bunx oxlint <files>"], gatedCommands: ["git push"] });
    expect(header).not.toContain("orch lock");
    expect(header).not.toContain("machine-wide");
  });

  test("gated-commands clause names the commands and asks for the request id", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { gatedCommands: ["git push"] });
    expect(header).toContain("need the human's approval: git push");
    expect(header).toContain("request id");
  });

  test("no command clauses when both lists are empty", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { gatedCommands: [] });
    expect(header).not.toContain("approval");
  });

  test("the reply-to-spawner clause needs a reachable spawner, not just a bridge-enabled worker", () => {
    // pi has a bridge, so the worker CAN receive control mail. That says nothing
    // about whether whoever launched it can. Instructing the reply without a live
    // spawner bridge is what made every worker call orch_send and get refused.
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: false })).not.toContain("orch_send");
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], {})).not.toContain("orch_send");
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: true, workerPeerTools: true })).toContain("orch_send target \"spawner\"");
  });

  test("a worker with no peer tools is never told to use orch_send", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: true });
    expect(header).toContain("End your turn with your final report as your last reply");
    expect(header).not.toContain("orch_send");
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: true, maySpawn: true })).toContain("orch_send");
    expect(workerHeaderFor(getAdapter("claude")?.integrations[0], { spawnerRepliable: true, maySpawn: true })).not.toContain("orch_send");
  });

  test("unreachable spawner tells the worker to finish and end without relaying", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: false });
    expect(header).toContain("finish, write your result, END the turn");
    expect(header).toContain("orch collects your final reply as your result");
    expect(header).toContain("NEVER route a report through another agent");
  });

  test("reachable spawner receives the final reply; orch_send is for mid-task needs", () => {
    const header = workerHeaderFor(getAdapter("pi")?.integrations[0], { spawnerRepliable: true, workerPeerTools: true });
    expect(header).toContain("End your turn with your final report as your last reply");
    expect(header).toContain("orch delivers it to the orch");
    expect(header).toContain('Use orch_send target "spawner" (or its name) only for a question, blocker, or finding');
    expect(header).toContain("Never relay through siblings");
  });

  test("a reachable spawner still earns no clause when the worker has no bridge", () => {
    expect(workerHeaderFor(getAdapter("codex")?.integrations[0], { spawnerRepliable: true })).not.toContain("orch_send");
  });

  test("the ask clause follows the bridge actions", () => {
    const integration = getAdapter("pi")?.integrations[0];
    if (integration === undefined) throw new Error("pi adapter missing");
    expect(workerHeaderFor(integration)).toContain("orch_ask");
    const bridgeWithoutAnswer: IntegrationRole = { id: "bridge", bridge: { takes: ["dispatch", "steer", "model"], asks: "tool" }, hooks: null };
    expect(workerHeaderFor(bridgeWithoutAnswer)).not.toContain("orch_ask");
  });

  test("a bridge can ask by ending its turn on the question", () => {
    const header = workerHeaderFor({ id: "bridge", bridge: { takes: ["answer"], asks: "turn" }, hooks: null });
    expect(header).not.toContain("orch_ask");
    expect(header).toContain("end your turn with the question as your last line");
  });

  test("a session whose hooks report each prompt asks by ending its turn on the question", () => {
    const header = workerHeaderFor({ id: "hooks", bridge: null, hooks: { reports: ["start", "prompt"] } });
    expect(header).not.toContain("orch_ask");
    expect(header).toContain("end your turn with the question as your last line");
    expect(workerHeaderFor({ id: "hooks", bridge: null, hooks: { reports: ["start"] } })).not.toContain("end your turn with the question");
  });

  test("events strip both worker header variants", () => {
    const orchDir = makeTempOrchDir();
    for (const adapter of ["codex", "pi"] as const) {
      const key = `${adapter}-events`;
      seedAgent(key, { adapter }, orchDir);
      const event = transitionEventFromRow(orchDir, statusRow({
        agentId: key,
        state: "done",
        task: workerPrompt("real task", false, getAdapter(adapter)?.integrations[0]),
      }), "working", "done");
      expect(event?.type).toBe("transition");
      if (event?.type !== "transition") throw new Error("expected transition event");
      expect(event.task).toBe("real task");
    }
  });
});

describe("the user's prompt entries", () => {
  const entries = ["Rule one.", "Rules:\n- two"].map(promptEntry).filter((entry): entry is PromptEntry => entry !== null);

  test("every harness's header ends with the entries, in order", () => {
    for (const harness of ADAPTER_IDS) {
      expect(workerHeaderFor(getAdapter(harness)?.integrations[0], { appendedEntries: entries }).endsWith("\nRule one.\nRules:\n- two")).toBe(true);
    }
  });

  test("the stored task keeps none of the entries", () => {
    expect(stripWorkerHeader(workerPrompt("task", false, getAdapter("codex")?.integrations[0], { appendedEntries: entries }))).toBe("task");
  });

  test("no entries leave the header as it was", () => {
    expect(workerHeaderFor(getAdapter("pi")?.integrations[0], { appendedEntries: [] })).toBe(workerHeaderFor(getAdapter("pi")?.integrations[0], {}));
  });
});
