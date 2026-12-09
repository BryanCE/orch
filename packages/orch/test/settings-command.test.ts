import { fileSettingsManager, projectViewSettingsManager } from "../src/settings/manager.ts";
import * as fs from "node:fs";
import * as path from "node:path";
import { afterEach, beforeEach, describe, expect, spyOn, test } from "bun:test";
import { writeProjectSettingsFixture, writeProjectSettingsText, writeSettingsFixture } from "../test/helpers/settings.ts";
import * as registry from "../src/settings/registry.ts";
import { SETTINGS_REGISTRY } from "../src/settings/registry.ts";
import { cmdSettings } from "../src/commands/settings.ts";
import { createServices } from "../src/services.ts";
import { CommandRefusal } from "../src/refusal.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { WRITABLE_SETTINGS_KEY } from "../src/policy/agent-settings.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { isRecord } from "../src/util.ts";
import { removeTempDir, tempOrchDir } from "../test/helpers/tempdir.ts";
import { captureStdout } from "../test/helpers/stdout.ts";
import { serveFileDaemon, servedServices } from "../test/helpers/daemon-state.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { seedAgentRow, seedOperator } from "../test/helpers/agent.ts";
import { HARNESS_SESSION_VARS, isolateOrchEnv, restoreOrchEnv } from "../test/helpers/env.ts";

import type { OrchDir } from "../src/types/core.ts";
const directories: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-settings-cmd-");
  directories.push(directory);
  return directory;
}

beforeEach(() => { isolateOrchEnv(); });

afterEach(() => {
  restoreOrchEnv();
  while (directories.length) removeTempDir(directories.pop()!);
});

/** The vars that would make the runner an agent or a harness session; cleared unless the test sets them. */
const CALLER_VARS = [LAUNCH_ENV, ...HARNESS_SESSION_VARS];

/** Run one `orch settings` in-process with the CLI's environment, against an orchd serving
 *  this dir: the runner's env minus the caller vars, plus what the test sets on purpose. A fresh
 *  Services per run reads the file the way a fresh CLI process does. */
async function runSettingsCli(orchDir: OrchDir, extraEnv: Record<string, string>, args: readonly string[], project: string | null = null): Promise<string> {
  const saved = Object.fromEntries(CALLER_VARS.map((name) => [name, process.env[name]]));
  for (const name of CALLER_VARS) delete process.env[name];
  process.env.ORCH_DIR = orchDir;
  Object.assign(process.env, extraEnv);
  // orchd answers who the caller is; the command never reads the store for it.
  const servers: RpcServer[] = [];
  await serveFileDaemon(orchDir, servers);
  // A bare orch settings opens the editor on a terminal; these tests read its table, whatever
  // terminal runs them.
  const tty = Object.getOwnPropertyDescriptor(process.stdin, "isTTY");
  Object.defineProperty(process.stdin, "isTTY", { value: false, configurable: true });
  try {
    return await captureStdout(() => cmdSettings(project === null ? createServices({ orchDir }) : createServices({ orchDir, settings: projectViewSettingsManager(project, fileSettingsManager(orchDir)) }), [...args]));
  } finally {
    if (tty === undefined) Reflect.deleteProperty(process.stdin, "isTTY");
    else Object.defineProperty(process.stdin, "isTTY", tty);
    while (servers.length > 0) await servers.pop()!.close();
    for (const name of CALLER_VARS) {
      if (saved[name] === undefined) delete process.env[name];
      else process.env[name] = saved[name];
    }
  }
}

function runSettings(orchDir: OrchDir, extraEnv: Record<string, string>, ...args: string[]): Promise<string> {
  return runSettingsCli(orchDir, extraEnv, args);
}

/** The refusal the command raised. The CLI boundary prints this message and exits 1. */
async function runSettingsExpectingFailure(orchDir: OrchDir, extraEnv: Record<string, string>, ...args: string[]): Promise<{ message: string }> {
  try {
    await runSettingsCli(orchDir, extraEnv, args);
  } catch (error: unknown) {
    if (error instanceof CommandRefusal) return { message: error.message };
    throw error;
  }
  throw new Error("orch settings succeeded, expected a refusal");
}

interface SettingReport { readonly value: unknown; readonly source: string; readonly agentWritable: boolean }

/** `orch settings --json` read back through a guard rather than a cast: the CLI's
 *  stdout is external data, and a cast here would hide a shape change instead of
 *  reporting it (Rule 13). */
function settingsReport(output: string): Record<string, SettingReport> {
  const parsed: unknown = JSON.parse(output);
  if (!isRecord(parsed)) throw new Error("settings --json did not return an object");
  const report: Record<string, SettingReport> = {};
  for (const [key, entry] of Object.entries(parsed)) {
    if (!isRecord(entry) || !("value" in entry) || !("source" in entry) || !("agentWritable" in entry)) {
      throw new Error(`settings --json entry ${key} has no value/source/agentWritable`);
    }
    const { source, agentWritable } = entry;
    if (typeof source !== "string") throw new Error(`settings --json entry ${key} has a non-string source`);
    if (typeof agentWritable !== "boolean") throw new Error(`settings --json entry ${key} has a non-boolean agentWritable`);
    report[key] = { value: entry.value, source, agentWritable };
  }
  return report;
}

describe("orch settings", () => {

  // The registry is the single source of truth for a
  // setting, and a setting the CLI cannot show is a setting nobody can find. A
  // hand-written switch beside the registry loop dropped 23 of the 42 declared
  // keys from both the table and --json — every retention.*, every workers.*,
  // logging.level, fleet.max_agents_per_pack, locked_commands — which is exactly the
  // invisibility this file exists to prevent.
  test("every registered setting is reachable through --json", async () => {
    const dir = tempDir();
    writeSettingsFixture(dir, { defaults: { adapter: "pi", backend: "headless" } });
    const shown = new Set(Object.keys(settingsReport(await runSettings(dir, {}, "--json"))));
    const missing = SETTINGS_REGISTRY.map((spec) => spec.key).filter((key) => !shown.has(key));
    expect(missing).toEqual([]);
  });

  test("every registered setting is printed in the table", async () => {
    const dir = tempDir();
    writeSettingsFixture(dir, { defaults: { adapter: "pi", backend: "headless" } });
    const output = await runSettings(dir, {});
    const missing = SETTINGS_REGISTRY.map((spec) => spec.key).filter((key) => !output.includes(key));
    expect(missing).toEqual([]);
  });
  test("--json reports value + source per setting, settings.json winning over defaults", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, {
      enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
      defaults: { adapter: "pi", backend: "headless" },
    });

    const report = settingsReport(await runSettings(directory, {}, "--json"));
    expect(report["defaults.adapter"]).toEqual({ value: "pi", source: "install", agentWritable: false });
    expect(report["defaults.backend"]).toEqual({ value: "headless", source: "install", agentWritable: false });
    expect(report["model (pi)"]!.source).toBe("default");
    expect(report["model (claude)"]!.source).toBe("default");
    expect(report["fleet.max_depth"]).toEqual({ value: 1, source: "default", agentWritable: false });
    expect(report.enabled!.value).toEqual({ adapters: ["pi", "claude"], backends: ["headless"] });
  });

  test("--harness switches defaults.adapter between enabled ids and rejects a non-enabled id", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, {
      enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
      defaults: { adapter: "pi", backend: "headless" },
    });

    expect(await runSettings(directory, {}, "--harness=claude")).toContain("default adapter = claude");
    const report = settingsReport(await runSettings(directory, {}, "--json"));
    expect(report["defaults.adapter"]!.value).toBe("claude");
    const settingsSource = fs.readFileSync(path.join(import.meta.dir, "../src/commands/settings.ts"), "utf8");
    expect(settingsSource.replaceAll("writeRegisteredSetting", "")).not.toContain("writeSettings");

    const rejected = await runSettingsExpectingFailure(directory, {}, "--harness=codex");
    expect(rejected.message).toContain("codex");
    expect(rejected.message).toContain("enabled");
  });

  test("reports each harness's picker quicklist and launch gate as separate rows", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, {
      enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
      defaults: { adapter: "pi", backend: "headless" },
      models: { preferred: { pi: ["openrouter/a", "openrouter/b"] }, allowed: { pi: ["openrouter/*"] } },
    });

    const printed = await runSettings(directory, {});
    // The quicklist is never labelled "allowed": one is convenience, the other is permission.
    expect(printed).toMatch(/picker \(pi\)\s+2: openrouter\/a, openrouter\/b/);
    expect(printed).toMatch(/allowed \(pi\)\s+1: openrouter\/\*/);
    // A harness with neither list says what empty means for each.
    expect(printed).toMatch(/picker \(claude\)\s+\(none\)/);
    expect(printed).toMatch(/allowed \(claude\)\s+\(all offered\)/);
  });

  test("a load error surfaces loudly with no partial table", async () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), "{ not json");

    const failed = await runSettingsExpectingFailure(directory, {}, "--json");
    expect(failed.message).toContain("settings.json");
    expect(failed.message).toContain("expected valid JSON");
  });

  test("sets a boolean through its registry entry", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    expect(await runSettings(directory, {}, "defaults.worktree", "true")).toContain("defaults.worktree = true");
  });

  test("sets an integer through its registry entry", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    expect(await runSettings(directory, {}, "fleet.max_depth", "5")).toContain("fleet.max_depth = 5");
  });

  test("single-setting set delegates to the registry writer", async () => {
    const directory = tempDir();
    const settings = { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } };
    writeSettingsFixture(directory, settings);
    process.env.ORCH_DIR = directory;
    const writer = spyOn(registry, "writeRegisteredSetting");
    const servers: RpcServer[] = [];
    try {
      const services = await servedServices({ orchDir: directory, settings }, servers);
      await captureStdout(() => cmdSettings(services, ["fleet.max_depth", "6"]));
      expect(writer).toHaveBeenCalledTimes(1);
      expect(writer).toHaveBeenCalledWith(expect.objectContaining({ file: services.settings.file }), "fleet.max_depth", 6);
    } finally {
      writer.mockRestore();
      while (servers.length > 0) await servers.pop()!.close();
    }
  });

  test("sets a choice through its registry entry", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    expect(await runSettings(directory, {}, "tiling.first_split", "columns")).toContain("tiling.first_split = columns");
  });

  test("sets a multi value through its registry entry", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi", "claude"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    expect(await runSettings(directory, {}, "enabled.adapters", "pi,claude")).toContain("enabled.adapters = [\"pi\",\"claude\"]");
  });

  test("sets a list value through its registry entry", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    expect(await runSettings(directory, {}, "skills.link", "[\"/tmp/a\",\"/tmp/b\"]")).toContain("skills.link = [\"/tmp/a\",\"/tmp/b\"]");
  });

  test("refuses an invalid boolean and names the allowed values", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "defaults.worktree", "maybe");
    expect(failed.message).toContain("defaults.worktree");
    expect(failed.message).toContain("true or false");
  });

  test("refuses an invalid integer and names the allowed range", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "fleet.max_depth", "zero");
    expect(failed.message).toContain("fleet.max_depth");
    expect(failed.message).toContain("integer");
  });

  test("refuses an invalid choice and names the allowed choices", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "tiling.first_split", "diagonal");
    expect(failed.message).toContain("tiling.first_split");
    expect(failed.message).toContain("rows");
  });

  test("refuses an invalid multi value and names the allowed choices", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "enabled.adapters", "bogus");
    expect(failed.message).toContain("enabled.adapters");
    expect(failed.message).toContain("pi");
  });

  test("refuses an invalid list and names JSON as the allowed format", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "skills.link", "not-json");
    expect(failed.message).toContain("skills.link");
    expect(failed.message).toContain("JSON array");
  });

  test("refuses an unknown key and suggests nearest valid keys", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "fleet.max_dept", "5");
    expect(failed.message).toContain("fleet.max_dept");
    expect(failed.message).toContain("fleet.max_depth");
  });

  test("refuses read-only runtime and names the editing subcommand", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    const failed = await runSettingsExpectingFailure(directory, {}, "runtime", "node");
    expect(failed.message).toContain("runtime");
    expect(failed.message).toContain("orch setup");
  });
});

describe("orch settings from an agent", () => {
  const fixture = { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } };


  test("the human sets any writable key", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect(await runSettings(directory, {}, "fleet.max_depth", "5")).toContain("fleet.max_depth = 5");
  });

  test("a raw terminal with an orch row is still the human", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    seedOperator(directory);
    expect(await runSettings(directory, {}, "allow", "fleet.max_depth")).toContain("fleet.max_depth");
  });

  test("an agent sets an allowed key", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect(await runSettings(directory, asAgent(), "workers.verify_commands", "[\"bun check\"]")).toContain("workers.verify_commands = [\"bun check\"]");
  });

  test("an agent is refused a key it is not allowed and told what it may set", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    const failed = await runSettingsExpectingFailure(directory, asAgent(), "fleet.max_depth", "5");
    expect(failed.message).toContain("fleet.max_depth is operator-only for an agent");
    expect(failed.message).toContain("workers.verify_commands");
    expect(failed.message).toContain("orch settings allow fleet.max_depth");
  });

  test("an agent never widens its own allow list", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { ...fixture, agents: { ...SETTINGS_DEFAULTS.agents, writable_settings: ["fleet.max_depth", WRITABLE_SETTINGS_KEY] } });
    const failed = await runSettingsExpectingFailure(directory, asAgent(), WRITABLE_SETTINGS_KEY, "[\"fleet.max_depth\"]");
    expect(failed.message).toContain(`${WRITABLE_SETTINGS_KEY} is operator-only for an agent`);
  });

  test("the human allows a key and the agent then sets it", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect(await runSettings(directory, {}, "allow", "fleet.max_depth")).toBe("agents may write: workers.verify_commands, locked_commands.commands, fleet.max_depth\n");
    expect(await runSettings(directory, asAgent(), "fleet.max_depth", "3")).toContain("fleet.max_depth = 3");
  });

  test("the human disallows a key and the agent is refused it", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect(await runSettings(directory, {}, "disallow", "locked_commands.commands")).toBe("agents may write: workers.verify_commands\n");
    expect(await runSettings(directory, {}, "disallow", "workers.verify_commands")).toBe("agents may write: (none)\n");
    const failed = await runSettingsExpectingFailure(directory, asAgent(), "locked_commands.commands", "[\"git push\"]");
    expect(failed.message).toContain("An agent may set: (none)");
  });

  test("allow is idempotent and refuses an unknown, read-only, or self key", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect(await runSettings(directory, {}, "allow", "locked_commands.commands")).toBe("agents may write: workers.verify_commands, locked_commands.commands\n");
    expect((await runSettingsExpectingFailure(directory, {}, "allow", "fleet.max_dept")).message).toContain("fleet.max_depth");
    expect((await runSettingsExpectingFailure(directory, {}, "allow", "runtime")).message).toContain("read-only");
    expect((await runSettingsExpectingFailure(directory, {}, "allow", WRITABLE_SETTINGS_KEY)).message).toContain("guards what agents may do");
  });

  test("an agent never allows or disallows", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    expect((await runSettingsExpectingFailure(directory, asAgent(), "allow", "fleet.max_depth")).message).toContain("operator-only for an agent");
    expect((await runSettingsExpectingFailure(directory, asAgent(), "disallow", "locked_commands.commands")).message).toContain("operator-only for an agent");
  });

  test("the table and --json say which rows an agent may write", async () => {
    const directory = tempDir();
    writeSettingsFixture(directory, fixture);
    const table = await runSettings(directory, {});
    const row = (key: string): string => table.split("\n").find((line) => line.trim().startsWith(`${key} `)) ?? "";
    expect(row("workers.verify_commands")).toMatch(/ agent$/);
    expect(row("fleet.max_depth")).not.toMatch(/agent$/);
    const report = settingsReport(await runSettings(directory, {}, "--json"));
    expect(report["workers.verify_commands"]?.agentWritable).toBe(true);
    expect(report["fleet.max_depth"]?.agentWritable).toBe(false);
  });
});

const asAgent = (): Record<string, string> => ({ [LAUNCH_ENV]: mintAgentId() });

/** An agent orch registered working in `project`, as its launch env names it. */
function asAgentIn(orchDir: OrchDir, project: string): Record<string, string> {
  const id = mintAgentId();
  seedAgentRow(orchDir, { id, cwd: project });
  return { [LAUNCH_ENV]: id };
}

function runProjectSettings(orchDir: OrchDir, project: string, extraEnv: Record<string, string>, ...args: string[]): Promise<string> {
  return runSettingsCli(orchDir, extraEnv, args, project);
}

async function runProjectSettingsExpectingFailure(orchDir: OrchDir, project: string, extraEnv: Record<string, string>, ...args: string[]): Promise<{ message: string }> {
  try {
    await runSettingsCli(orchDir, extraEnv, args, project);
  } catch (error: unknown) {
    if (error instanceof CommandRefusal) return { message: error.message };
    throw error;
  }
  throw new Error("orch settings succeeded, expected a refusal");
}

describe("orch settings in a project", () => {
  let dir: OrchDir;
  let project: OrchDir;
  beforeEach(() => {
    dir = tempDir();
    project = tempDir();
    writeSettingsFixture(dir, { defaults: { adapter: "pi", backend: "headless" } });
  });

  test("a write lands in the global file, which every project inherits", async () => {
    expect(await runProjectSettings(dir, project, {}, "workers.verify_commands", '["go vet"]')).toContain(`global ${path.join(dir, "settings.json")}`);
    expect(fs.readFileSync(path.join(dir, "settings.json"), "utf8")).toContain("go vet");
    expect(fs.existsSync(path.join(project, ".orch", "settings.json"))).toBe(false);
  });

  test("--local writes the project file, created on first write", async () => {
    expect(await runProjectSettings(dir, project, {}, "workers.verify_commands", '["bunx oxlint"]', "--local")).toContain(`local ${path.join(project, ".orch", "settings.json")}`);
    const parsed: unknown = JSON.parse(fs.readFileSync(path.join(project, ".orch", "settings.json"), "utf8"));
    expect(parsed).toMatchObject({ workers: { verify_commands: ["bunx oxlint"] } });
    expect(fs.readFileSync(path.join(dir, "settings.json"), "utf8")).not.toContain("bunx oxlint");
  });

  test("--local refuses a global-only key", async () => {
    expect((await runProjectSettingsExpectingFailure(dir, project, {}, "daemon.tcp_port", "4000", "--local")).message).toContain("global only");
    expect(fs.existsSync(path.join(project, ".orch", "settings.json"))).toBe(false);
  });

  test("an agent in a project writes only with --local", async () => {
    const agent = asAgentIn(dir, project);
    expect((await runProjectSettingsExpectingFailure(dir, project, agent, "workers.verify_commands", '["go vet"]')).message).toContain("--local");
    expect(await runProjectSettings(dir, project, agent, "workers.verify_commands", '["go vet"]', "--local")).toContain("local");
  });

  test("--clear --local removes the project's value", async () => {
    await runProjectSettings(dir, project, {}, "workers.verify_commands", '["bunx oxlint"]', "--local");
    expect(await runProjectSettings(dir, project, {}, "workers.verify_commands", "--clear", "--local")).toContain("cleared in local");
    const parsed: unknown = JSON.parse(fs.readFileSync(path.join(project, ".orch", "settings.json"), "utf8"));
    expect(parsed).not.toHaveProperty("workers");
  });

  test("--local with no key lists the local file's values alone", async () => {
    writeProjectSettingsFixture(project, { workers: { verify_commands: ["bunx oxlint"] } });
    const rows = (await runProjectSettings(dir, project, {}, "--local")).split("\n").filter((line) => line.startsWith("  ") && line.includes(" local "));
    expect(rows.map((line) => line.trim().split(" ")[0])).toEqual(["workers.verify_commands"]);
  });

  test("the table and --json name the project as the source", async () => {
    writeProjectSettingsFixture(project, { workers: { verify_commands: ["bunx oxlint"] } });
    expect(settingsReport(await runProjectSettings(dir, project, {}, "--json"))["workers.verify_commands"]).toEqual({ value: ["bunx oxlint"], source: "project", agentWritable: true });
    expect(await runProjectSettings(dir, project, {})).toContain(`local   ${path.join(project, ".orch", "settings.json")}`);
  });

  test("an invalid project file shows its error and refuses a write", async () => {
    writeProjectSettingsText(project, '{"runtime":"node"}');
    expect(await runProjectSettings(dir, project, {})).toContain("install-only");
    expect((await runProjectSettingsExpectingFailure(dir, project, {}, "workers.verify_commands", '["x"]', "--local")).message).toContain("install-only");
  });
});
