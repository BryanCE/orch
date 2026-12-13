import { workerHeaderFor, stripWorkerHeader, taskWithReferences, prepareWorkerTask, workerPrompt, workerRules, workerPlaceContext } from "../../src/worker-prompt.ts";
import type { WorkerHeaderContext, ContextReference } from "../../src/types/core.ts";
import type { ExtensionRole } from "../../src/types/adapter.ts";
import { settingsValues } from "../../src/settings/read.ts";
import { promptEntry } from "../../src/settings/append-system.ts";
import { call, printCalls } from "./calls.ts";

const tool: ExtensionRole = { id: "x", bridge: { takes: ["answer", "model"], asks: "tool" }, hooks: null, supported: null };
const turn: ExtensionRole = { id: "x", bridge: { takes: ["answer"], asks: "turn" }, hooks: null, supported: null };
const promptHook: ExtensionRole = { id: "x", bridge: null, hooks: { reports: ["prompt"] }, supported: null };
const context: WorkerHeaderContext = { cwd: "/tmp/😀", maySpawn: true, spawnerRepliable: true, worktreeBranch: "worker", gatedCommands: ["rm"], verifyCommands: ["bun check"], workerPeerTools: true, appendedEntries: [promptEntry("Entry")].filter((entry) => entry !== null) };
const refs: ContextReference[] = [{ path: "a", kind: "file" }, { path: "docs", kind: "directory" }];
const header = (distro: string, extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext>) => { process.env.WSL_DISTRO_NAME = distro; return workerHeaderFor(extension, context); };
const prompt = (distro: string, value: string, raw: boolean, extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext>) => { process.env.WSL_DISTRO_NAME = distro; return workerPrompt(value, raw, extension, context); };
printCalls([
  call("workerRules", workerRules, { ...settingsValues({}), runtime: "node", enabled: { adapters: [], backends: [] } }),
  call("workerPlaceContext", workerPlaceContext, undefined),
  call("workerPlaceContext", workerPlaceContext, { environment: { cwd: "/tmp/😀", branch: null } }),
  call("workerPlaceContext", workerPlaceContext, { environment: { cwd: "/tmp", branch: "work" } }),
  call("workerHeaderFor", header, "", tool, context),
  call("workerHeaderFor", header, "", turn, { maySpawn: false, spawnerRepliable: false }),
  call("workerHeaderFor", header, "", promptHook, {}),
  call("workerHeaderFor", header, "", undefined, { readOnly: { out: null }, spawnerRepliable: false }),
  call("stripWorkerHeader", stripWorkerHeader, "[orch worker] You work for a lead orch. more\n\nTask"),
  call("stripWorkerHeader", stripWorkerHeader, "plain task"),
  call("taskWithReferences", taskWithReferences, "do task", refs),
  call("taskWithReferences", taskWithReferences, "do task", []),
  call("prepareWorkerTask", prepareWorkerTask, "[orch worker] header\n\nTask 😀"),
  call("prepareWorkerTask", prepareWorkerTask, "x".repeat(220)),
  call("workerPrompt", prompt, "", "raw", true, undefined, {}),
  call("workerPrompt", prompt, "", "task", false, tool, context),
]);
