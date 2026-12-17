import { ensureHost } from "../src/store/host-rows.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { agentHosts, agents, harnesses } from "../src/db/schema.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { agentExtension, setExtension } from "../src/store/extension-rows.ts";
import { spawnExtension } from "../src/shared/harness.ts";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { fakeAdapter } from "./helpers/adapter.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HOST } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
afterEach(() => { closeAllStores(); while (dirs.length) removeTempDir(dirs.pop()!); });

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-extension-");
  dirs.push(dir);
  const db = orm(dir);
  db.insert(harnesses).values({ id: "claude", name: "claude", enabledAt: null }).run();
  ensureHost(dir, TEST_HOST, 0);
  db.insert(agents).values({ id: "a", spawnedBy: null, rootAgentId: "a", harnessId: "claude", name: "a", label: null, kind: "agent", createdAt: 0 }).run();
  db.insert(agentHosts).values({ agentId: "a", since: 0, until: null, hostId: TEST_HOST.id, cwd: "/" }).run();
  return dir;
}

describe("an agent's extension", () => {
  test("an agent orch did not launch runs its harness's default", () => {
    expect(agentExtension(fixture(), "a", claudeAdapter).id).toBe("mod");
  });

  test("an agent runs the extension its spawn recorded", () => {
    const dir = fixture();
    setExtension(dir, "a", 5, "hooks");
    expect(agentExtension(dir, "a", claudeAdapter)).toMatchObject({ id: "hooks", bridge: null, hooks: { reports: ["start", "prompt"] } });
  });

  test("a recorded extension the harness does not offer is malformed", () => {
    const dir = fixture();
    setExtension(dir, "a", 5, "extension");
    expect(() => agentExtension(dir, "a", claudeAdapter)).toThrow('Malformed extension for agent a: "extension"');
  });

  test("a restart onto another harness moves the recorded extension", () => {
    const dir = fixture();
    setExtension(dir, "a", 5, "extension");
    setExtension(dir, "a", 6, "mod");
    expect(agentExtension(dir, "a", claudeAdapter).id).toBe("mod");
  });
});

describe("the extension a launch runs", () => {
  const refuse = (message: string): Error => new Error(message);
  /** Claude's extensions on an installed Claude Code of this version; null is one that does not say. */
  const claudeAt = (version: string | null) => fakeAdapter({ id: "claude", extensions: claudeAdapter.extensions, version: { installed: () => version } });

  test("no setting runs the newest extension the installed harness is new enough for", () => {
    expect(spawnExtension(claudeAt("2.1.339"), undefined, 5, refuse, (name) => process.env[name]).id).toBe("mod");
    expect(spawnExtension(claudeAt("3.0.0"), undefined, 5, refuse, (name) => process.env[name]).id).toBe("mod");
    expect(spawnExtension(claudeAt("2.1.338"), undefined, 5, refuse, (name) => process.env[name]).id).toBe("hooks");
    expect(spawnExtension(claudeAt("2.1.145"), undefined, 5, refuse, (name) => process.env[name]).id).toBe("hooks");
    expect(spawnExtension(piAdapter, undefined, 5, refuse, (name) => process.env[name]).id).toBe("extension");
  });

  test("a harness too old for every extension is refused with the version the oldest one needs", () => {
    expect(() => spawnExtension(claudeAt("2.1.144"), undefined, 5, refuse, (name) => process.env[name])).toThrow("claude 2.1.144 is too old for orch's hooks extension, which needs >=2.1.145; update claude");
  });

  test("a harness that does not say its version runs the first extension", () => {
    expect(spawnExtension(claudeAt(null), undefined, 5, refuse, (name) => process.env[name]).id).toBe("mod");
  });

  test("the setting picks one the harness offers", () => {
    expect(spawnExtension(claudeAt("2.1.339"), "hooks", 5, refuse, (name) => process.env[name]).id).toBe("hooks");
  });

  test("a setting that names an extension the installed harness is too old for is refused", () => {
    expect(() => spawnExtension(claudeAt("2.1.200"), "mod", 5, refuse, (name) => process.env[name])).toThrow("claude 2.1.200 is too old for orch's mod extension, which needs >=2.1.339; update claude");
  });

  test("a setting the harness does not offer is refused with the ones it offers", () => {
    expect(() => spawnExtension(claudeAt("2.1.339"), "acp", 5, refuse, (name) => process.env[name])).toThrow("harness claude has no acp extension; it offers mod, hooks");
  });

  test("the harness is asked its version with the command timeout it is given", () => {
    const asked: number[] = [];
    spawnExtension(fakeAdapter({ id: "claude", extensions: claudeAdapter.extensions, version: { installed: (timeoutMs) => { asked.push(timeoutMs); return "2.1.339"; } } }), undefined, 77, refuse, (name) => process.env[name]);
    expect(asked).toEqual([77]);
  });
});
