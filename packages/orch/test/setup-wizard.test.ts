import { describe, expect, test } from "bun:test";
import { selectAllowedModels, selectCouncilModels, selectDefaultModel, selectMemberThinking } from "../src/setup/wizard.ts";
import { recordingPrompter } from "./helpers/prompter.ts";

describe("setup model picker", () => {
  test("switches large catalogues to searchable bounded mode and preserves effort", async () => {
    const offered = Array.from({ length: 16 }, (_, index) => ({ spec: `provider/model-${index}` }));
    offered[0] = { spec: "openai-codex/gpt-5.6-luna" };
    const { ask, asked } = recordingPrompter((question) => question.initial === undefined ? null : [question.initial]);

    const chosen = await selectDefaultModel(ask, "pi", offered, "openai-codex/gpt-5.6-luna:medium");

    expect(asked[0]).toMatchObject({
      kind: "autocomplete",
      initial: "openai-codex/gpt-5.6-luna",
      maxItems: 15,
    });
    expect(asked[0]!.message).toContain("16 available; type to search or browse");
    expect(asked[0]!.options).toHaveLength(16);
    expect(chosen).toBe("openai-codex/gpt-5.6-luna:medium");
  });

  test("keeps the compact selector for small catalogues", async () => {
    const { ask, asked } = recordingPrompter((question) => question.initial === undefined ? null : [question.initial]);
    const chosen = await selectDefaultModel(ask, "omp", [{ spec: "openai-codex/gpt-5.4" }], undefined);

    expect(asked[0]!.kind).toBe("select");
    expect(chosen).toBe("openai-codex/gpt-5.4");
  });
});

// ONE model list per harness: what it may spawn is also what its own picker cycles. Two
// prompts asked the operator the same question twice and recorded the answer in two keys.
describe("setup model list picker", () => {
  const offered = Array.from({ length: 16 }, (_, index) => ({ spec: `provider/model-${index}` }));

  function capture() {
    return recordingPrompter((question) => question.options.filter((option) => option.checked).map((option) => option.value));
  }

  test("large catalogues use the bounded searchable multiselect", async () => {
    const { asked, ask } = capture();

    await selectAllowedModels(ask, "pi", offered, []);

    expect(asked[0]).toMatchObject({ kind: "autocompleteMultiselect", maxItems: 15 });
    expect(asked[0]!.message).toContain("16 available; type to search or browse");
  });

  test("the prompt names both jobs the list does, and that an empty one forbids nothing", async () => {
    const { asked, ask } = capture();

    await selectAllowedModels(ask, "omp", [{ spec: "openai/gpt-5.4" }], []);

    expect(asked[0]!.kind).toBe("multiselect");
    expect(asked[0]!.message).toContain("may spawn");
    expect(asked[0]!.message).toContain("cycle in its own picker");
    expect(asked[0]!.message).toContain("none = allow all");
  });

  test("every row shows the harness's own model name, not only the focused one", async () => {
    const { ask, asked } = recordingPrompter(() => []);

    await selectAllowedModels(ask, "claude", [{ spec: "opus", label: "Opus 5.5" }, { spec: "haiku" }], []);

    expect(asked[0]!.options.map((option) => option.label)).toEqual(["Opus 5.5 · opus", "haiku"]);
  });

  test("the council prompt names the harness, and that an empty pick seats nobody from it", async () => {
    const { asked, ask } = capture();

    const kept = await selectCouncilModels(ask, "claude", [{ spec: "sonnet" }, { spec: "opus" }], ["opus"]);

    expect(asked[0]!.kind).toBe("multiselect");
    expect(asked[0]!.options.filter((option) => option.checked).map((option) => option.value)).toEqual(["opus"]);
    expect(asked[0]!.message).toContain("Council members on claude, one per model");
    expect(asked[0]!.message).toContain("none = no member on claude");
    expect(kept).toEqual(["opus"]);
  });

  test("a member recorded under the concrete name the harness now runs as an alias stays checked", async () => {
    const { ask, asked } = capture();

    await selectCouncilModels(ask, "claude", [{ spec: "fable", resolved: "claude-fable-5-2" }, { spec: "opus" }], ["claude-fable-5-2"]);

    expect(asked[0]!.options.filter((option) => option.checked).map((option) => option.value)).toEqual(["fable"]);
  });

  test("the thinking prompt names the member and its harness, offers every level, and starts on the current one", async () => {
    const { ask, asked } = recordingPrompter(() => ["low"]);

    const level = await selectMemberThinking(ask, "claude", "sonnet", "high");

    expect(asked).toEqual([{
      kind: "select",
      message: "Thinking level for the sonnet member on claude",
      options: ["off", "minimal", "low", "medium", "high", "xhigh", "max"].map((value) => ({ value, label: value })),
      initial: "high",
      maxItems: undefined,
    }]);
    expect(level).toBe("low");
  });

  test("stored values start checked, and clearing them returns an empty selection", async () => {
    const { asked, ask } = capture();

    const kept = await selectAllowedModels(ask, "pi", offered, ["provider/model-2"]);
    expect(asked[0]!.options.filter((option) => option.checked).map((option) => option.value)).toEqual(["provider/model-2"]);
    expect(kept).toEqual(["provider/model-2"]);

    const cleared = await selectAllowedModels(ask, "pi", offered, []);
    expect(cleared).toEqual([]);
  });
});
