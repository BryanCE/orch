import type { OrchDir } from "../src/types/core.ts";
import * as fs from "node:fs";
import * as path from "node:path";
import { describe, expect, test } from "bun:test";
import { piAdapter } from "../src/adapters/pi.ts";
import { CodexAdapter } from "../src/adapters/codex.ts";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { checkNotifiers } from "../src/daemon/server/doctor/notify.ts";
import { checkExtensionStaleness } from "../src/daemon/server/doctor/extensions.ts";
import { parseSettingsText } from "../src/settings/read.ts";
import { testServices } from "./helpers/services.ts";
import { HeadlessBackend } from "../src/backends/headless/index.ts";
import { hereAgentIfAny } from "../src/process-place.ts";
import { fakeAdapter } from "./helpers/adapter.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { AgentAdapter } from "../src/types/adapter.ts";
import { TEST_HERE } from "./helpers/host.ts";

const temp = (): OrchDir => tempOrchDir("orch-hardening-");

describe("adapter and runtime hardening", () => {
  test("malformed or empty adapter output never throws and yields no result", () => {
    const codex = new CodexAdapter();
    const directory = temp();
    expect(() => piAdapter.extractResult({ key: "missing", sessionPath: "/missing/session.jsonl" }, TEST_HERE, directory)).not.toThrow();
    expect(piAdapter.extractResult({ key: "missing", sessionPath: "/missing/session.jsonl" }, TEST_HERE, directory)).toBeUndefined();
    expect(codex.extractResult({ output: "{broken\n" })).toBeUndefined();
    expect(claudeAdapter.extractResult({ key: "missing", output: "   " }, TEST_HERE, directory)).toBeUndefined();
    removeTempDir(directory);
  });

  test("rejects unknown settings keys with a useful path", () => {
    const directory = temp();
    writeSettingsFixture(directory, { defaults: { modle: "typo" } });
    expect(() => parseSettingsText(fs.readFileSync(path.join(directory, "settings.json"), "utf8"), path.join(directory, "settings.json"))).toThrow(/modle/);
    removeTempDir(directory);
  });

  test("doctor returns failures for malformed notifier config and broken agent directories", async () => {
    const directory = temp();
    writeSettingsFixture(directory, { notify: [{ id: "command", command: ["definitely-missing-notifier"] }] });
    const settings = testServices({ orchDir: directory, settings: { notify: [{ id: "command", command: ["definitely-missing-notifier"] }] } }).settings;
    expect(await checkNotifiers(directory, settings.currentOrNull(), (name) => process.env[name], false)).toMatchObject({ status: "fail", id: "notifiers" });
    const agents = path.join(directory, "agents");
    fs.writeFileSync(agents, "not a directory");
    expect(await checkExtensionStaleness(TEST_HERE, directory, path.join(directory, "missing.js"))).toMatchObject({ status: "fail", id: "extension-staleness" });
    removeTempDir(directory);
  });

  test("headless refuses to spawn without a caller-minted presence key", () => {
    const directory = temp();
    const adapter: AgentAdapter = fakeAdapter({
      interactiveArgv: () => ["true"],
      headlessCmd: () => [process.execPath, "-e", "setTimeout(() => {}, 1000)"],
    });
    const backend = new HeadlessBackend({ pidAlive: () => false });
    const previous = process.env.ORCH_DIR;
    process.env.ORCH_DIR = directory;
    try {
      // The caller mints the identity BEFORE launch (one key per agent); the
      // backend never generates a fallback key of its own.
      expect(() => backend.spawn(adapter, { project: "/fleet/project", form: "oneshot", orchDir: directory }, TEST_HERE)).toThrow(/caller-minted presence key/);
      expect(hereAgentIfAny(TEST_HERE, directory, "any-key")).toBeNull();
    } finally {
      if (previous === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previous;
      removeTempDir(directory);
    }
  });
});
