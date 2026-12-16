import { describe, expect, test } from "bun:test";
import { piAdapter } from "../src/adapters/pi.ts";
import { ompAdapter } from "../src/adapters/omp.ts";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { codexAdapter } from "../src/adapters/codex.ts";

// 12.6: interactive launches must carry the resolved model. Every adapter's
// interactiveArgv (and pi's restrictedInteractiveArgv) dropped opts.model while
// every headless variant passed it, so pane workers always booted on the
// harness's own saved default and ignored orch's settings/flags.
const MODEL = "openai/gpt-5.6";

describe("interactive launches carry the resolved model (12.6)", () => {
  test("pi.interactiveArgv includes --model when set and omits it cleanly when not", () => {
    expect(piAdapter.interactiveArgv({ model: MODEL }).join(" ")).toBe(`pi --model ${MODEL}`);
    expect(piAdapter.interactiveArgv({}).join(" ")).toBe("pi");
  });

  test("pi.restrictedInteractiveArgv includes --model when set and omits it cleanly when not", () => {
    const withModel = piAdapter.restrictedInteractiveArgv({ model: MODEL }).join(" ");
    expect(withModel).toContain(`--model ${MODEL}`);

    const withoutModel = piAdapter.restrictedInteractiveArgv({}).join(" ");
    expect(withoutModel).not.toContain("--model");
  });

  test("claude.interactiveArgv includes --model when set and omits it cleanly when not", () => {
    expect(claudeAdapter.interactiveArgv({ model: MODEL }).join(" ")).toBe(`claude --model ${MODEL}`);
    expect(claudeAdapter.interactiveArgv({}).join(" ")).toBe("claude");
  });

  test("codex.interactiveArgv includes --model when set and omits it cleanly when not", () => {
    expect(codexAdapter.interactiveArgv({ model: "gpt-5" }).join(" ")).toBe("codex --model gpt-5");
    expect(codexAdapter.interactiveArgv({}).join(" ")).toBe("codex");
  });
});

// The model allowlist also fills the harness's own model picker, through its native --models option.
const ALLOWED = ["anthropic/claude-sonnet-4.5", "openai/gpt-5.6:high"];

describe("the model allowlist fills the harness's native picker", () => {
  for (const [harness, adapter, binary] of [["pi", piAdapter, "pi"], ["omp", ompAdapter, "omp"]] as const) {
    test(`${harness} interactive builders pass the allowlist as one raw --models argument`, () => {
      const opts = { model: MODEL, allowedModels: ALLOWED };
      for (const command of [adapter.interactiveArgv(opts).join(" "), adapter.restrictedInteractiveArgv(opts).join(" ")]) {
        expect(command.startsWith(`${binary} `)).toBe(true);
        expect(command).toContain(`--model ${MODEL}`);
        // The backend owns shell quoting for the raw allowlist.
        expect(command).toContain(`--models ${ALLOWED.join(",")}`);
      }
    });

    test(`${harness} headless builders pass the allowlist as one verbatim argv entry`, () => {
      for (const argv of [
        adapter.headlessCmd("go", { model: MODEL, allowedModels: ALLOWED }),
        adapter.restrictedHeadlessCmd("go", { model: MODEL, allowedModels: ALLOWED }),
      ]) {
        expect(argv[argv.indexOf("--models") + 1]).toBe(ALLOWED.join(","));
        expect(argv[argv.indexOf("--model") + 1]).toBe(MODEL);
        // The prompt stays last; the allowlist is never folded into it.
        expect(argv[argv.length - 1]).toBe("go");
      }
    });

    test(`${harness} omits --models cleanly for an absent or empty allowlist`, () => {
      for (const opts of [{ model: MODEL }, { model: MODEL, allowedModels: [] }]) {
        expect(adapter.interactiveArgv(opts).join(" ")).not.toContain("--models");
        expect(adapter.restrictedInteractiveArgv(opts).join(" ")).not.toContain("--models");
        expect(adapter.headlessCmd("go", opts)).not.toContain("--models");
        expect(adapter.restrictedHeadlessCmd("go", opts)).not.toContain("--models");
      }
    });

    test(`${harness} keeps allowlist order and provider punctuation intact`, () => {
      const punctuated = ["openrouter/meta-llama/llama-3.1-70b", "anthropic/*", "z.ai/glm-4.6:max"];
      const argv = adapter.headlessCmd("go", { allowedModels: punctuated });
      expect(argv[argv.indexOf("--models") + 1]).toBe(punctuated.join(","));
    });
  }
});
