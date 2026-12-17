import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";



import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettingsThinking } from "../src/settings/write.ts";
import { cmdSettings } from "../src/commands/settings.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { createServices } from "../src/services.ts";
import { machineFromProcess } from "../src/machine.ts";
import { serveFileDaemon } from "./helpers/daemon-state.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { rejection } from "./helpers/rejection.ts";
const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];
const oldDir = process.env.ORCH_DIR;

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-thinking-");
  dirs.push(dir);
  writeSettingsFixture(dir, {});
  process.env.ORCH_DIR = dir;
  return dir;
}

afterEach(async () => {
  while (servers.length > 0) await servers.pop()!.close();
  for (const dir of dirs.splice(0)) removeTempDir(dir);
  if (oldDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = oldDir;
});

// Thinking is user-configurable THROUGH orch, not by
// hand-editing JSON. `orch settings` shows the effective level and sets it.
describe("orch settings thinking", () => {
  test("writes the global default and reads back through loadSettings", () => {
    const dir = fixture();
    writeSettingsThinking(fileSettingsManager(dir, Date.now), { thinking: "high" });
    expect(fileSettingsManager(dir, Date.now).current().defaults.thinking).toBe("high");
  });

  test("writes a per-harness override without disturbing the global default", () => {
    const dir = fixture();
    writeSettingsThinking(fileSettingsManager(dir, Date.now), { thinking: "high" });
    writeSettingsThinking(fileSettingsManager(dir, Date.now), { byHarness: { codex: "medium" } });
    const settings = fileSettingsManager(dir, Date.now).current();
    expect(settings.defaults.thinking).toBe("high");
    expect(settings.defaults.thinking_by_harness?.codex).toBe("medium");
  });

  test("the command sets the level a user names", async () => {
    const dir = fixture();
    // orchd brings the harness files in step with what the command wrote.
    await serveFileDaemon(dir, servers);
    await cmdSettings(createServices({ machine: machineFromProcess(), orchDir: dir, settings: fileSettingsManager(dir, Date.now) }), ["thinking", "xhigh"]);
    expect(fileSettingsManager(dir, Date.now).current().defaults.thinking).toBe("xhigh");
  });

  test("the command sets a per-harness level with --harness", async () => {
    const dir = fixture();
    await serveFileDaemon(dir, servers);
    await cmdSettings(createServices({ machine: machineFromProcess(), orchDir: dir, settings: fileSettingsManager(dir, Date.now) }), ["thinking", "low", "--harness=pi"]);
    const settings = fileSettingsManager(dir, Date.now).current();
    expect(settings.defaults.thinking_by_harness?.pi).toBe("low");
  });

  test("a level orch does not know is refused, naming the valid levels", async () => {
    const dir = fixture();
    await serveFileDaemon(dir, servers);
    expect((await rejection(cmdSettings(createServices({ machine: machineFromProcess(), orchDir: dir, settings: fileSettingsManager(dir, Date.now) }), ["thinking", "ludicrous"]))).message).toMatch(/off.*minimal.*low.*medium.*high.*xhigh.*max/s);
  });

  test("clearing a per-harness override falls back to the global default", () => {
    const dir = fixture();
    writeSettingsThinking(fileSettingsManager(dir, Date.now), { thinking: "high", byHarness: { pi: "low" } });
    writeSettingsThinking(fileSettingsManager(dir, Date.now), { byHarness: { pi: null } });
    const settings = fileSettingsManager(dir, Date.now).current();
    expect(settings.defaults.thinking).toBe("high");
    expect(settings.defaults.thinking_by_harness?.pi).toBeUndefined();
  });
});
