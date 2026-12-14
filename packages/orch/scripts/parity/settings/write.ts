import { call, printCalls } from "../calls.ts";
import { inMemorySettingsManager } from "../../../src/settings/manager.ts";
import { projectSettingsPath } from "../../../src/settings/schema.ts";
import {
  applySettingsRepairs, clearSettingsValue, writeSettingsAllowedModels, writeSettingsDefault, writeSettingsEnabled,
  writeSettingsFullTree, writeSettingsModels, writeSettingsNotify, writeSettingsPreferredModels, writeSettingsRuntime,
  writeSettingsSkills, writeSettingsThinking, writeSettingsValue,
} from "../../../src/settings/write.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";
import type { BackendId } from "../../../src/types/backend.ts";
import type { ThinkingLevel } from "../../../src/types/policy.ts";
import type { SettingsRepair } from "../../../src/types/settings.ts";
import type { NotifyEntry } from "../../../src/settings/schema.ts";
import type { SettingsManager } from "../../../src/types/services.ts";
import { ORCH_RUNTIMES } from "../../../src/runtimes.ts";

const FILE = projectSettingsPath("/orch/settings.json");
const BASE = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","pi"],"backends":["tmux"]}}';
const WITH_DEFAULTS = '{"schemaVersion":1,"enabled":{"adapters":["claude","pi"],"backends":["tmux"]},"defaults":{"adapter":"claude","thinking":"low","thinking_by_harness":{"pi":"high"}},"lock":{"retries":3},"models":{"allowed":{"claude":["opus*"]}}}';

/** The settings text a write leaves behind, parsed so key order does not matter; the file text before is `base`. */
function written(base: string, write: (manager: SettingsManager) => void): unknown {
  const manager = inMemorySettingsManager(base, FILE);
  write(manager);
  const text = manager.text();
  return text === null ? null : JSON.parse(text);
}

const allowed = (base: string, lists: Partial<Record<AdapterId, string[]>>): unknown => written(base, (manager) => writeSettingsAllowedModels(manager, lists));
const preferred = (base: string, lists: Partial<Record<AdapterId, string[]>>): unknown => written(base, (manager) => writeSettingsPreferredModels(manager, lists));
const value = (base: string, key: string, item: unknown): unknown => written(base, (manager) => writeSettingsValue(manager, key, item));
const repairs = (base: string, list: readonly SettingsRepair[]): unknown => written(base, (manager) => applySettingsRepairs(manager, list));
const clear = (base: string, key: string): unknown => written(base, (manager) => clearSettingsValue(manager, key));
const runtime = (base: string, item: (typeof ORCH_RUNTIMES)[number]): unknown => written(base, (manager) => writeSettingsRuntime(manager, item));
const defaultAdapter = (base: string, key: "adapter", item: AdapterId): unknown => written(base, (manager) => writeSettingsDefault(manager, key, item));
const defaultBackend = (base: string, key: "backend", item: BackendId): unknown => written(base, (manager) => writeSettingsDefault(manager, key, item));
const models = (base: string, item: Partial<Record<AdapterId, string>>): unknown => written(base, (manager) => writeSettingsModels(manager, item));
const thinking = (base: string, update: { thinking?: ThinkingLevel; byHarness?: Partial<Record<AdapterId, ThinkingLevel | null>> }): unknown =>
  written(base, (manager) => writeSettingsThinking(manager, update));
const skills = (base: string, update: { install: boolean; store?: string; link?: readonly string[] }): unknown => written(base, (manager) => writeSettingsSkills(manager, update));
const enabled = (base: string, item: { adapters: readonly AdapterId[]; backends: readonly BackendId[] }): unknown => written(base, (manager) => writeSettingsEnabled(manager, item));
const fullTree = (base: string): unknown => written(base, (manager) => writeSettingsFullTree(manager));
const notify = (base: string, entries: readonly NotifyEntry[]): unknown => written(base, (manager) => writeSettingsNotify(manager, entries));

printCalls([
  call("WriteSettingsAllowedModels", allowed, BASE, { claude: ["opus*", "sonnet*"], pi: [] }),
  call("WriteSettingsAllowedModels", allowed, WITH_DEFAULTS, {}),
  call("WriteSettingsPreferredModels", preferred, BASE, { claude: ["opus"], codex: [] }),
  call("WriteSettingsValue", value, BASE, "lock.retries", 7),
  call("WriteSettingsValue", value, BASE, "defaults.adapter", "claude"),
  call("WriteSettingsValue", value, BASE, "defaults.adapter", "codex"),
  call("WriteSettingsValue", value, BASE, "lock.retries", "many"),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, []),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "set", path: "lock.retries", value: 9 }]),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "drop", path: "lock.retries" }]),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "rename", from: "defaults.thinking", to: "defaults.model" }]),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "rename", from: "defaults.missing", to: "lock.retries" }]),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "rename", from: "defaults.missing", to: "defaults.elsewhere" }]),
  call("ApplySettingsRepairs", repairs, WITH_DEFAULTS, [{ kind: "drop", path: "defaults.thinking_by_harness.pi" }]),
  call("ClearSettingsValue", clear, WITH_DEFAULTS, "lock.retries"),
  call("ClearSettingsValue", clear, WITH_DEFAULTS, "lock.stale_ms"),
  call("ClearSettingsValue", clear, WITH_DEFAULTS, "defaults.thinking_by_harness.pi"),
  ...ORCH_RUNTIMES.map((item) => call("WriteSettingsRuntime", runtime, BASE, item)),
  call("WriteSettingsDefault", defaultAdapter, BASE, "adapter", "pi"),
  call("WriteSettingsDefault", defaultAdapter, BASE, "adapter", "codex"),
  call("WriteSettingsDefault", defaultBackend, BASE, "backend", "tmux"),
  call("WriteSettingsDefault", defaultBackend, BASE, "backend", "herdr"),
  call("WriteSettingsModels", models, BASE, { claude: "opus", pi: "gpt-5" }),
  call("WriteSettingsModels", models, WITH_DEFAULTS, {}),
  call("WriteSettingsThinking", thinking, BASE, { thinking: "high" }),
  call("WriteSettingsThinking", thinking, WITH_DEFAULTS, { byHarness: { pi: null, claude: "max" } }),
  call("WriteSettingsThinking", thinking, WITH_DEFAULTS, { thinking: "medium", byHarness: { claude: "low" } }),
  call("WriteSettingsSkills", skills, BASE, { install: false }),
  call("WriteSettingsSkills", skills, BASE, { install: true, store: "/skills", link: ["claude"] }),
  call("WriteSettingsEnabled", enabled, BASE, { adapters: ["pi"], backends: ["tmux", "herdr"] }),
  call("WriteSettingsFullTree", fullTree, BASE),
  call("WriteSettingsNotify", notify, BASE, [{ id: "desktop" }, { id: "webhook", url: "https://example.com/hook", on: ["done"] }]),
  call("WriteSettingsNotify", notify, '{"schemaVersion":1,"notify":[{"id":"desktop"},{"id":"sound"}]}', [{ id: "sound", on: ["error"] }, { id: "tmux" }]),
]);
