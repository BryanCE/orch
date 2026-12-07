import { afterEach, describe, expect, test } from "bun:test";
import { workerHeaderContextOf } from "../src/policy/spawner.ts";
import { testServices } from "./helpers/services.ts";
import { getAdapter } from "../src/adapters/registry.ts";
import { ADAPTER_IDS } from "../src/types/adapter.ts";
import { promptEntry, type PromptEntry } from "../src/settings/append-system.ts";
import { prepareWorkerTask, stripWorkerHeader, taskWithReferences, TASK_MAX, workerPrompt } from "../src/worker-prompt.ts";
import { workerHeaderFor } from "../src/worker-prompt.ts";
import { transitionEventFromRow } from "../src/daemon/server/status-events.ts";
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

  test("a read-only header strips like any other", () => {
    expect(stripWorkerHeader(workerPrompt("task", false, getAdapter("pi")?.integrations[0], { readOnly: { out: null } }))).toBe("task");
  });

  test("stripping preserves the task whatever the spawn clause", () => {
    for (const maySpawn of [false, true]) expect(stripWorkerHeader(workerPrompt("bare task", false, getAdapter("pi")?.integrations[0], { maySpawn }))).toBe("bare task");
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
