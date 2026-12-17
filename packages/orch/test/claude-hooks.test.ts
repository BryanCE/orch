import type { OrchDir } from "../src/types/core.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { claudeHookCommand, claudeHooksSettingsPath } from "../src/adapters/claude-hooks.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { stopWakesLater } from "../extensions/claude/stop.ts";

describe("Claude hook command", () => {
  test("stores the hooks settings under ORCH_DIR", () => {
    const orchDir: OrchDir = orchDirAt("/tmp/orch");
    expect(claudeHooksSettingsPath(orchDir)).toBe(join("/tmp/orch", "claude", "settings.hooks.json"));
  });
  test("runs for every Claude session and lets the shim self-gate", () => {
    const orchDir: OrchDir = orchDirAt("/tmp/orch");
    const command = claudeHookCommand("/tmp/claude-hooks.js", "Stop", "node", orchDir, (name) => process.env[name]);

    expect(command).not.toContain(`$${LAUNCH_ENV}`);
    const source = readFileSync(new URL("../src/adapters/claude-hooks.ts", import.meta.url), "utf8");
    expect(source).not.toContain(LAUNCH_ENV);
  });
});

describe("Claude's Stop", () => {
  test("background work or a session cron in flight wakes the session later, so the run goes on", () => {
    expect(stopWakesLater({ background_tasks: [{ id: "b1" }], session_crons: [] })).toBe(true);
    expect(stopWakesLater({ background_tasks: [], session_crons: [{ id: "c1" }] })).toBe(true);
  });
  test("a Stop with nothing in flight, or with neither list, ends the run", () => {
    expect(stopWakesLater({ background_tasks: [], session_crons: [] })).toBe(false);
    expect(stopWakesLater({})).toBe(false);
  });
});
