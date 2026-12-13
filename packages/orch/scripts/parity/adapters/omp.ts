import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { call, printCalls } from "../calls.ts";
import { ompAdapter } from "../../../src/adapters/omp.ts";
import type { ModelCatalogue, SpawnOpts } from "../../../src/types/adapter.ts";
import type { WorkerPolicy } from "../../../src/types/policy.ts";

function models(stdout: string) {
  const catalogue: ModelCatalogue = { read: () => stdout, warm: async () => { await Promise.resolve(); }, forget: () => undefined };
  return ompAdapter.models.listModels(catalogue);
}

function settingsModel(content: string | null): string | null {
  const home = mkdtempSync(join(tmpdir(), "omp-settings-"));
  const previous = process.env.HOME;
  try {
    process.env.HOME = home;
    const agentDir = join(home, ".omp", "agent");
    mkdirSync(agentDir, { recursive: true });
    if (content !== null) writeFileSync(join(agentDir, "settings.json"), content);
    return ompAdapter.defaultModel.defaultModelString() ?? null;
  } finally {
    if (previous === undefined) delete process.env.HOME;
    else process.env.HOME = previous;
    rmSync(home, { recursive: true, force: true });
  }
}

function policy(overrides: Partial<WorkerPolicy>): WorkerPolicy {
  return { inheritMcp: true, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null, ...overrides };
}

const opts = (value: SpawnOpts) => value;
const toolWorker = policy({ builtinTools: false, allowTools: ["read", "grep"] });
const output = JSON.stringify({ models: [
  { provider: "anthropic", id: "claude-sonnet", name: "Sonnet" },
  { provider: "openai", id: "gpt-5" },
  { provider: "", id: "bad" },
  { provider: "broken", id: 3 },
  null,
] });

printCalls([
  call("parseOmpModelsOutput", models, "not json"),
  call("parseOmpModelsOutput", models, "{}"),
  call("parseOmpModelsOutput", models, output),
  call("restrictedInteractiveArgv", (spawn: SpawnOpts) => ompAdapter.restrictedInteractiveArgv(spawn), opts({})),
  call("restrictedInteractiveArgv", (spawn: SpawnOpts) => ompAdapter.restrictedInteractiveArgv(spawn), opts({ workers: toolWorker })),
  call("interactiveArgv", ompAdapter.interactiveArgv.bind(ompAdapter), opts({ model: "modèle", preferredModels: ["a", "b"] })),
  call("restrictedHeadlessCmd", (prompt: string, spawn: SpawnOpts) => ompAdapter.restrictedHeadlessCmd(prompt, spawn), "go", opts({ workers: policy({ inheritSkills: false }), model: "m" })),
  call("settingsDefaultModel", settingsModel, null),
  call("settingsDefaultModel", settingsModel, "not json"),
  call("settingsDefaultModel", settingsModel, '{"defaultModel":"gpt-5"}'),
  call("settingsDefaultModel", settingsModel, '{"defaultModel":"claude","defaultProvider":"anthropic"}'),
]);
