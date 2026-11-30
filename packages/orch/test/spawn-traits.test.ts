import { describe, expect, test } from "bun:test";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { codexAdapter } from "../src/adapters/codex.ts";
import { opencodeAdapter } from "../src/adapters/opencode.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { harnessTraits } from "../src/daemon/server/spawn/index.ts";

describe("a spawn's start-up signal follows the form", () => {
  test("an acp agent is up when its session link attaches", () => {
    expect(harnessTraits(codexAdapter, "acp", codexAdapter.integrations[0]).startup).toBe("bridge");
  });

  test("an opencode server agent is up when its session link attaches", () => {
    expect(harnessTraits(opencodeAdapter, "server", opencodeAdapter.integrations[0]).startup).toBe("bridge");
  });

  test("an opencode tui agent is up when its session link attaches", () => {
    expect(harnessTraits(opencodeAdapter, "tui", opencodeAdapter.integrations[0]).startup).toBe("bridge");
  });

  test("a codex tui agent has no start-up signal", () => {
    expect(harnessTraits(codexAdapter, "tui", codexAdapter.integrations[0]).startup).toBeNull();
  });

  test("a claude tui agent is up when its bridge attaches", () => {
    expect(harnessTraits(claudeAdapter, "tui", claudeAdapter.integrations[0]).startup).toBe("bridge");
  });

  test("a claude tui agent on the hooks is up when its hooks report its start, and takes no model pin", () => {
    const hooks = claudeAdapter.integrations[1];
    if (hooks === undefined) throw new Error("claude offers no hooks integration");
    expect(harnessTraits(claudeAdapter, "tui", hooks)).toEqual({ id: "claude", startup: "start", takesModel: false });
  });

  test("a pi agent is up when its bridge attaches, in any form", () => {
    expect(harnessTraits(piAdapter, "tui", piAdapter.integrations[0]).startup).toBe("bridge");
    expect(harnessTraits(piAdapter, null, piAdapter.integrations[0]).startup).toBe("bridge");
  });
});
