import { afterEach, describe, expect, test } from "bun:test";
import { hostIdentity } from "../src/hosts/identity.ts";
import { agentHosts, agents, harnesses } from "../src/db/schema.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { ensureHost } from "../src/store/agent-rows.ts";
import { agentIntegration, setIntegration } from "../src/store/integration-rows.ts";
import { spawnIntegration } from "../src/shared/harness.ts";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";

const dirs: OrchDir[] = [];
afterEach(() => { closeAllStores(); while (dirs.length) removeTempDir(dirs.pop()!); });

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-integration-");
  dirs.push(dir);
  const db = orm(dir);
  db.insert(harnesses).values({ id: "claude", name: "claude", enabledAt: null }).run();
  ensureHost(dir, hostIdentity(), 0);
  db.insert(agents).values({ id: "a", spawnedBy: null, rootAgentId: "a", harnessId: "claude", name: "a", label: null, kind: "agent", createdAt: 0 }).run();
  db.insert(agentHosts).values({ agentId: "a", since: 0, until: null, hostId: hostIdentity().id, cwd: "/" }).run();
  return dir;
}

describe("an agent's integration", () => {
  test("an agent orch did not launch runs its harness's default", () => {
    expect(agentIntegration(fixture(), "a", claudeAdapter).id).toBe("mod");
  });

  test("an agent runs the integration its spawn recorded", () => {
    const dir = fixture();
    setIntegration(dir, "a", 5, "hooks");
    expect(agentIntegration(dir, "a", claudeAdapter)).toEqual({ id: "hooks", bridge: null, hooks: { reports: ["start", "prompt"] } });
  });

  test("a recorded integration the harness does not offer is malformed", () => {
    const dir = fixture();
    setIntegration(dir, "a", 5, "extension");
    expect(() => agentIntegration(dir, "a", claudeAdapter)).toThrow('Malformed integration for agent a: "extension"');
  });

  test("a restart onto another harness moves the recorded integration", () => {
    const dir = fixture();
    setIntegration(dir, "a", 5, "extension");
    setIntegration(dir, "a", 6, "mod");
    expect(agentIntegration(dir, "a", claudeAdapter).id).toBe("mod");
  });
});

describe("the integration a launch runs", () => {
  const refuse = (message: string): Error => new Error(message);

  test("no setting runs the harness's first integration", () => {
    expect(spawnIntegration(claudeAdapter, undefined, refuse).id).toBe("mod");
    expect(spawnIntegration(piAdapter, undefined, refuse).id).toBe("extension");
  });

  test("the setting picks one the harness offers", () => {
    expect(spawnIntegration(claudeAdapter, "hooks", refuse).id).toBe("hooks");
  });

  test("a setting the harness does not offer is refused with the ones it offers", () => {
    expect(() => spawnIntegration(claudeAdapter, "acp", refuse)).toThrow("harness claude has no acp integration; it offers mod, hooks");
  });
});
