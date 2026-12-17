import { writeClaudeGlobalSettings } from "./helpers/settings.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { foregroundOf } from "../src/backends/shell-ready.ts";
import { NO_FOREGROUND } from "../src/shared/shell-prompt.ts";
import { ownedAgentKeys } from "../src/commands/lifecycle/index.ts";
import { cmdRestart } from "../src/commands/lifecycle/reload.ts";
import { resolveTuningOrDie } from "../src/shared/tuning.ts";
import { resolveAdapterOrDie } from "../src/daemon/server/spawn/models.ts";
import { agentView } from "../src/store/agent-view.ts";
import { releaseLease } from "../src/store/lease-rows.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { seedAgent, seedLiveProcess, seedOperator } from "./helpers/agent.ts";
import { answering } from "./helpers/answering.ts";
import { FakePanedBackend, withRegisteredBackendAsync } from "./helpers/backend.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import { captureCommand } from "./helpers/stdout.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Services } from "../src/types/services.ts";

const servers: RpcServer[] = [];
const dirs: OrchDir[] = [];

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop()!);
});

/** A1 / Rule 11: ownership is the OPEN LEASE and nothing else. Releasing it
 *  costs a driver, never the agent — and a released lease is history, so it must
 *  stop answering for ownership the instant it closes. */
async function withFleet(body: (root: OrchDir, key: string, orchId: string) => Promise<void>): Promise<void> {
  const root = tempOrchDir("orch-owned-keys-");
  // The runner is the operator: no launch credential, no harness session, one
  // registered parent process (Rule 19).
  isolateOrchEnv();
  process.env.ORCH_DIR = root;
  try {
    writeSettingsFixture(root, {
      enabled: { adapters: ["pi"], backends: ["headless"] },
      defaults: { adapter: "pi", backend: "headless" },
    });
    const orchId = seedOperator(root);
    const key = "worker0001";
    seedSpace(root, "local");
    seedAgent(key, { adapter: "pi", backend: "headless", space: "local", handle: "w1:p1", owner: orchId }, root);
    seedStatus(root, key, { key, pid: process.pid });
    await body(root, key, orchId);
  } finally {
    while (servers.length) await servers.pop()!.close();
    closeAllStores();
    restoreOrchEnv();
    removeTempDir(root);
  }
}

describe("commands/lifecycle", () => {
  test("an environment that reports no foreground reports nothing running", async () => {
    expect(await foregroundOf({ foreground: null }, "p1")).toEqual(NO_FOREGROUND);
  });

  test("--all targets the agents this orch holds a live lease on, and drops them when it releases", async () => {
    await withFleet(async (root, key, orchId) => {
      const services = await servedServices({ orchDir: root, settings: {
        enabled: { adapters: ["pi"], backends: ["headless"] },
        defaults: { adapter: "pi", backend: "headless" },
      } }, servers);
      expect(await ownedAgentKeys(services)).toContain(key);
      releaseLease(root, key, orchId, Date.now());
      expect(await ownedAgentKeys(services)).not.toContain(key);
    });
  });

  test("restart --all with no agent to act on says so, not the usage line", async () => {
    await withFleet(async (root, key, orchId) => {
      const services = await swapServices(root);
      releaseLease(root, key, orchId, Date.now());
      const refusal = await cmdRestart(services, ["--all"]).then(() => null, (error: unknown) => error);
      expect(refusal instanceof Error ? refusal.message : null).toStartWith("orch restart --all: you own no agents");
    });
  });

  test("restart --harness quits with the old harness, launches the new one, and records it", async () => {
    await withFleet(async (root, key) => {
      seedLiveProcess(root, key);
      // A Claude launch refuses an install with no Claude settings file.
      writeClaudeGlobalSettings(root);
      const services = await swapServices(root);
      const submitted: string[] = [];
      const backend = new FakePanedBackend();
      Object.defineProperty(backend, "agentInput", {
        value: {
          shell: "posix",
          submit: answering((_handle: unknown, text: string): void => { submitted.push(text); }),
          sendKeys: answering(() => undefined),
          focus: answering(() => undefined),
        },
      });
      // The old harness quits at once: the shell is the pane's foreground process.
      Object.defineProperty(backend, "foreground", {
        value: { read: answering(() => ({ shellPid: process.pid, foregroundPid: process.pid, processes: [] })) },
      });
      const { payload } = await captureCommand(() => withRegisteredBackendAsync(backend, () =>
        cmdRestart(services, [key, "--harness", "claude", "--model", "claude-opus-5-5", "--json"])));
      const settings = services.settings.current();
      const tuning = resolveTuningOrDie({ adapterFlag: "claude", modelFlag: "claude-opus-5-5" }, settings, "claude", null);
      const quit = resolveAdapterOrDie("pi").lifecycleControl?.lifecycleCmd("restart");
      if (!quit) throw new Error("pi declares no restart command");
      expect(payload).toMatchObject({ ok: 1, total: 1 });
      expect(submitted).toHaveLength(2);
      expect(submitted[0]).toBe(quit.text);
      // The pane's shell still holds the old launch's env: the restart line sets the project's and removes what it dropped.
      expect(submitted[1]).toStartWith("env -u ");
      expect(submitted[1]).toContain(`ORCH_DIR='${root}'`);
      expect(submitted[1]).toContain(`'claude' '--model' '${tuning.model}'`);
      expect(submitted[1]).toMatch(/'--settings' '\S*settings\.[0-9a-f]{64}\.json'/);
      expect(agentView(root, key)).toMatchObject({ harnessId: "claude", tuning: { model: tuning.model, thinking: tuning.thinking } });
    });
  });

  test("restart --harness refuses an agent whose environment takes no input", async () => {
    await withFleet(async (root, key) => {
      const services = await swapServices(root);
      const { payload } = await captureCommand(() => withRegisteredBackendAsync(new FakePanedBackend(), () =>
        cmdRestart(services, [key, "--harness", "claude", "--model", "claude-opus-5-5", "--json"])));
      expect(payload).toMatchObject({ ok: 0, total: 1 });
      expect(JSON.stringify(payload.results)).toContain("cannot relaunch");
      expect(agentView(root, key)?.harnessId).toBe("pi");
    });
  });
});

/** Services with pi and claude enabled, on a model listing that offers nothing, so every
 *  model passes the listing check without running a harness. orchd runs the restart, so the
 *  listing is the one its services hold. */
async function swapServices(root: OrchDir): Promise<Services> {
  return servedServices({ orchDir: root, settings: {
    enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
    defaults: { adapter: "pi", backend: "headless" },
  }, models: { read: () => "", warm: () => Promise.resolve(), forget: () => undefined } }, servers);
}
