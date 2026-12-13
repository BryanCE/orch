import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { call, printCalls } from "../calls.ts";
import { bridgeModelArgv, parsePiModelsOutput, settingsDefaultModel, toolPolicyArgv } from "../../../src/adapters/pi.ts";
import type { WorkerPolicy } from "../../../src/types/policy.ts";

const drop = "--no-builtin-tools";

function policy(overrides: Partial<WorkerPolicy>): WorkerPolicy {
  return { inheritMcp: true, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null, ...overrides };
}

/** Records a missing policy or tools as null, so every recorded argument is present. */
function toolArgv(dropBuiltinTools: string, workers: WorkerPolicy | null, tools: string | null): string[] {
  return toolPolicyArgv(dropBuiltinTools, workers ?? undefined, tools ?? undefined);
}

/** Writes `content` as the settings.json of a fresh agent folder (no file when null), reads its default model, and removes the folder. */
function defaultModelOf(content: string | null): string | null {
  const dir = mkdtempSync(join(tmpdir(), "pi-settings-"));
  try {
    if (content !== null) writeFileSync(join(dir, "settings.json"), content);
    return settingsDefaultModel(dir) ?? null;
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

const table = [
  "provider    model                    context  max-out  thinking  images",
  "anthropic   claude-sonnet-4-5        200K     64K      yes       yes",
  "openai      gpt-5                    400K     128K     yes       yes",
  "anthropic   claude-sonnet-4-5        200K     64K      yes       yes",
  "\u001b[32mgoogle\u001b[0m      gemini-2.5               1M       65K      yes       yes",
  "bad provider  x  short",
  "Ünï         model                    1        2        3         4",
].join("\n");

printCalls([
  call("toolPolicyArgv", toolArgv, drop, null, null),
  call("toolPolicyArgv", toolArgv, drop, policy({ allowTools: [] }), null),
  call("toolPolicyArgv", toolArgv, drop, policy({ builtinTools: false }), null),
  call("toolPolicyArgv", toolArgv, drop, policy({ builtinTools: false, allowTools: ["read", "grep"] }), null),
  call("toolPolicyArgv", toolArgv, drop, policy({ allowTools: ["read"] }), "bash,ls"),
  call("toolPolicyArgv", toolArgv, drop, policy({ allowTools: ["read"] }), ""),
  call("toolPolicyArgv", toolArgv, drop, policy({ builtinTools: false, allowTools: ["ünï"] }), null),

  call("parsePiModelsOutput", parsePiModelsOutput, ""),
  call("parsePiModelsOutput", parsePiModelsOutput, "no header here\nanthropic x"),
  call("parsePiModelsOutput", parsePiModelsOutput, table),
  call("parsePiModelsOutput", parsePiModelsOutput, "provider model context a b c\r\nopenai gpt 1 2 3 4\r\n"),

  call("settingsDefaultModel", defaultModelOf, null),
  call("settingsDefaultModel", defaultModelOf, "not json"),
  call("settingsDefaultModel", defaultModelOf, "[]"),
  call("settingsDefaultModel", defaultModelOf, "{}"),
  call("settingsDefaultModel", defaultModelOf, '{"defaultModel": ""}'),
  call("settingsDefaultModel", defaultModelOf, '{"defaultModel": "gpt-5"}'),
  call("settingsDefaultModel", defaultModelOf, '{"defaultModel": "claude", "defaultProvider": "anthropic"}'),
  call("settingsDefaultModel", defaultModelOf, '{"defaultModel": "m", "defaultProvider": 3}'),
  call("settingsDefaultModel", defaultModelOf, '{"defaultModel": "modèle"}'),

  call("bridgeModelArgv", bridgeModelArgv, {}),
  call("bridgeModelArgv", bridgeModelArgv, { model: "m" }),
  call("bridgeModelArgv", bridgeModelArgv, { model: "" }),
  call("bridgeModelArgv", bridgeModelArgv, { preferredModels: ["a", "b"] }),
  call("bridgeModelArgv", bridgeModelArgv, { model: "m", preferredModels: ["a"] }),
  call("bridgeModelArgv", bridgeModelArgv, { model: "modèle", preferredModels: [] }),
  call("bridgeModelArgv", bridgeModelArgv, { preferredModels: [""] }),
]);
