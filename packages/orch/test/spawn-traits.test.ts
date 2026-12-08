import { describe, expect, test } from "bun:test";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { codexAdapter } from "../src/adapters/codex.ts";
import { opencodeAdapter } from "../src/adapters/opencode.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { harnessTraits } from "../src/daemon/server/spawn/index.ts";

describe("a spawn's start-up signal follows the form", () => {
  test("an acp agent is up when its session link attaches", () => {
    expect(harnessTraits(codexAdapter, "acp", codexAdapter.extensions[0]).startup).toBe("bridge");
  });

  test("an opencode server agent is up when its session link attaches", () => {
    expect(harnessTraits(opencodeAdapter, "server", opencodeAdapter.extensions[0]).startup).toBe("bridge");
  });

  test("an opencode tui agent is up when its session link attaches", () => {
    expect(harnessTraits(opencodeAdapter, "tui", opencodeAdapter.extensions[0]).startup).toBe("bridge");
  });

  test("a codex tui agent has no start-up signal", () => {
    expect(harnessTraits(codexAdapter, "tui", codexAdapter.extensions[0]).startup).toBeNull();
  });

  test("a claude tui agent is up when its bridge attaches", () => {
    expect(harnessTraits(claudeAdapter, "tui", claudeAdapter.extensions[0]).startup).toBe("bridge");
  });

  test("a claude tui agent on the hooks is up when its hooks report its start, and takes no model pin", () => {
    const hooks = claudeAdapter.extensions[1];
    if (hooks === undefined) throw new Error("claude offers no hooks extension");
    expect(harnessTraits(claudeAdapter, "tui", hooks)).toEqual({ id: "claude", startup: "start", takesModel: false });
  });

  test("a pi agent is up when its bridge attaches, in any form", () => {
    expect(harnessTraits(piAdapter, "tui", piAdapter.extensions[0]).startup).toBe("bridge");
    expect(harnessTraits(piAdapter, null, piAdapter.extensions[0]).startup).toBe("bridge");
  });
});
