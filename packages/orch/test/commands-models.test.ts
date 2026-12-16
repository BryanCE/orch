import { describe, expect, test } from "bun:test";
import { buildSections, pickedSpec, renderSections } from "../src/commands/models.ts";
import type { AdapterId } from "../src/types/adapter.ts";
import type { HarnessModel } from "../src/protocol/shapes/spawn.ts";
import { settingsFixtureValue } from "./helpers/settings.ts";

// `orch models` lists every offered model. models.allowed gates launches, not what this command shows.

const PI_CATALOGUE: HarnessModel[] = [
  { spec: "anthropic/claude-sonnet-4.5", label: "Claude Sonnet 4.5" },
  { spec: "openai/gpt-5.6", label: "GPT-5.6 Luna" },
  { spec: "openrouter/qwen3-coder" },
];
const CLAUDE_CATALOGUE: HarnessModel[] = [{ spec: "sonnet" }, { spec: "opus" }];

const catalogues: Partial<Record<AdapterId, HarnessModel[]>> = { pi: PI_CATALOGUE, claude: CLAUDE_CATALOGUE };
const read = (id: AdapterId): readonly HarnessModel[] => catalogues[id] ?? [];

const settings = () => settingsFixtureValue({
  enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
  defaults: { models: { pi: "openai/gpt-5.6:high", claude: "sonnet" } },
  models: { allowed: { pi: ["anthropic/*"] } },
  skills: { link: ["~/.claude/skills"] },
});

const listAll = (targets: AdapterId[] = ["pi", "claude"]) =>
  buildSections(targets, settings(), {}, read);

describe("orch models lists the whole catalogue", () => {
  test("shows every offered model, allowed or not", () => {
    const [pi] = listAll(["pi"]);

    expect(pi!.models.map((row) => row.spec)).toEqual(PI_CATALOGUE.map((model) => model.spec));
    // models.allowed is "anthropic/*", yet the two models it would refuse are still listed.
    expect(pi!.models.map((row) => row.index)).toEqual([1, 2, 3]);
  });

  test("marks the launch default, thinking suffix removed", () => {
    const [pi] = listAll(["pi"]);

    expect(pi!.default).toBe("openai/gpt-5.6:high");
    expect(pi!.models.find((row) => row.spec === "openai/gpt-5.6")).toMatchObject({ default: true });
    expect(pi!.models.find((row) => row.spec === "anthropic/claude-sonnet-4.5")).toMatchObject({ default: false });
    expect(pi!.models.find((row) => row.spec === "openrouter/qwen3-coder")).toMatchObject({ default: false });
  });

  test("keeps harness sections in configured order", () => {
    expect(listAll().map((section) => section.id)).toEqual(["pi", "claude"]);
  });

  test("a harness that enumerates nothing gets an empty section, not another's models", () => {
    const [codex] = buildSections(["codex"], settings(), {}, read);

    expect(codex!.models).toEqual([]);
    expect(renderSections([codex!])).toContain("no models listed");
  });
});

describe("orch models filters", () => {
  test("--search matches spec and label case-insensitively", () => {
    const bySpec = buildSections(["pi"], settings(), { search: "QWEN" }, read);
    const byLabel = buildSections(["pi"], settings(), { search: "luna" }, read);

    expect(bySpec[0]!.models.map((row) => row.spec)).toEqual(["openrouter/qwen3-coder"]);
    expect(byLabel[0]!.models.map((row) => row.spec)).toEqual(["openai/gpt-5.6"]);
  });

  test("--search with no match is an empty result rather than the full list, and renumbers nothing", () => {
    const none = buildSections(["pi"], settings(), { search: "nope" }, read);
    const [coder] = buildSections(["pi"], settings(), { search: "qwen" }, read);

    expect(none[0]!.models).toEqual([]);
    expect(coder!.models[0]!.index).toBe(1);
  });
});

describe("orch models --pick prints one spec", () => {
  test("a numeric pick reads the displayed index of a single harness", () => {
    expect(pickedSpec(buildSections(["pi"], settings(), {}, read), "2")).toBe("openai/gpt-5.6");
  });

  test("an exact spec pick resolves after filtering", () => {
    expect(pickedSpec(listAll(), "openrouter/qwen3-coder")).toBe("openrouter/qwen3-coder");
  });

  test("ambiguous, missing, zero, and out-of-range picks fail", () => {
    const all = listAll();
    // A numeric pick across two harness sections names two different rows.
    expect(() => pickedSpec(all, "1")).toThrow(/ambiguous/);
    expect(() => pickedSpec(buildSections(["pi"], settings(), {}, read), "0")).toThrow(/out of range/);
    expect(() => pickedSpec(buildSections(["pi"], settings(), {}, read), "9")).toThrow(/out of range/);
    expect(() => pickedSpec(all, "anthropic/nope")).toThrow(/matched no listed model/);
    // Filtered out is picked out: --search hides it, so picking it fails.
    expect(() => pickedSpec(buildSections(["pi"], settings(), { search: "qwen" }, read), "openai/gpt-5.6")).toThrow(/matched no listed model/);
  });
});

describe("orch models --json", () => {
  test("emits the pinned harness/model shape", () => {
    const payload: unknown = JSON.parse(JSON.stringify({ harnesses: buildSections(["claude"], settings(), {}, read) }));

    expect(payload).toEqual({
      harnesses: [{
        id: "claude",
        default: "sonnet",
        models: [
          { index: 1, spec: "sonnet", default: true },
          { index: 2, spec: "opus", default: false },
        ],
      }],
    });
  });
});
