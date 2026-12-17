import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync, existsSync } from "node:fs";
import { join } from "node:path";
import { logLevelFor } from "../src/settings/read.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { createLogger } from "../src/log.ts";
import { LOG_RECORD } from "../src/protocol/shapes/log.ts";
import { testServices } from "./helpers/services.ts";
import { createServices } from "../src/services.ts";
import { machineFromProcess } from "../src/machine.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";

const dirs: OrchDir[] = [];
const previousOrchDir = process.env.ORCH_DIR;
const previousLevel = process.env.ORCH_LOG_LEVEL;

afterEach(() => {
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
  if (previousOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = previousOrchDir;
  if (previousLevel === undefined) delete process.env.ORCH_LOG_LEVEL;
  else process.env.ORCH_LOG_LEVEL = previousLevel;
});

function fixture(settings: Record<string, unknown> = {}): OrchDir {
  const dir = tempOrchDir("orch-log-level-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  writeSettingsFixture(dir, settings);
  return dir;
}

/** Event names off disk, verified through orch's own record guard. */
function events(file: string): string[] {
  if (!existsSync(file)) return [];
  return readFileSync(file, "utf8").split("\n").filter((line) => line.trim())
    .map((line): unknown => JSON.parse(line))
    .flatMap((value) => { const result = LOG_RECORD.safeParse(value); return result.success ? [result.data] : []; })
    .map((record) => record.event);
}

// Logging is a setting, so it has to reach every logger.
// Four call sites hardcoded `level: "info"`, which meant `logging.level` and
// ORCH_LOG_LEVEL were accepted, displayed by `orch settings`, and then ignored
// by the CLI logger and three of the daemon's own loggers.
describe("the configured log level reaches every logger", () => {
  test("the env var wins over settings.json", () => {
    const dir = fixture({ logging: { level: "warn" } });
    process.env.ORCH_LOG_LEVEL = "debug";
    expect(logLevelFor((name: string) => process.env[name], fileSettingsManager(dir, Date.now).current())).toBe("debug");
  });

  test("settings.json is used when the env var is unset", () => {
    const dir = fixture({ logging: { level: "error" } });
    delete process.env.ORCH_LOG_LEVEL;
    expect(logLevelFor((name: string) => process.env[name], fileSettingsManager(dir, Date.now).current())).toBe("error");
  });

  // A junk env value must not silently outrank the file the user actually wrote.
  test("an unrecognised env value falls back to the configured level", () => {
    const dir = fixture({ logging: { level: "error" } });
    process.env.ORCH_LOG_LEVEL = "loud";
    expect(logLevelFor((name: string) => process.env[name], fileSettingsManager(dir, Date.now).current())).toBe("error");
  });

  test("the CLI logger honours the configured level", () => {
    const dir = fixture({ logging: { level: "debug" } });
    delete process.env.ORCH_LOG_LEVEL;
    testServices({ orchDir: dir, settings: { logging: { level: "debug" } } }).logger.debug("cli.debug.record", {});
    expect(events(join(dir, "orch.log"))).toContain("cli.debug.record");
  });

  test("the CLI logger drops records below the configured level", () => {
    const dir = fixture({ logging: { level: "error" } });
    delete process.env.ORCH_LOG_LEVEL;
    testServices({ orchDir: dir, settings: { logging: { level: "error" } } }).logger.info("cli.info.record", {});
    expect(events(join(dir, "orch.log"))).not.toContain("cli.info.record");
  });

  test("the daemon logger resolves through the same helper", () => {
    const dir = fixture({ logging: { level: "debug" } });
    delete process.env.ORCH_LOG_LEVEL;
    createServices({ machine: machineFromProcess(), orchDir: dir, proc: "orchd" }).logger.debug("daemon.debug.record", {});
    expect(events(join(dir, "orch.log"))).toContain("daemon.debug.record");
  });

  test("setLevel updates existing children", () => {
    const dir = fixture();
    const logger = createLogger({ file: join(dir, "orch.log"), level: "info", proc: "cli" });
    const child = logger.forCorrelation("d-1");
    logger.setLevel("trace");
    child.trace("trace.record", {});
    expect(events(join(dir, "orch.log"))).toContain("trace.record");
  });
});
