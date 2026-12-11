import { describe, expect, test } from "bun:test";
import { whoAmI, refuseNonOperatorOverride } from "../src/commands/self.ts";
import { workerHeaderContextOf } from "../src/policy/spawner.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { seedOperator } from "./helpers/agent.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { settingsFixtureValue } from "./helpers/settings.ts";

const servers: RpcServer[] = [];
const SETTINGS = { defaults: { adapter: "pi", backend: "headless" } };

const workerSettings = (maxDepth: number) => settingsFixtureValue({
  defaults: { adapter: "pi", backend: "headless" },
  fleet: { max_depth: maxDepth },
});

describe("commands/self", () => {
  test.serial("reads the caller identity from the daemon", async () => {
    const root: OrchDir = tempOrchDir("orch-command-self-");
    isolateOrchEnv();
    process.env.ORCH_DIR = root;
    try {
      const id = seedOperator(root);
      const services = await servedServices({ orchDir: root, settings: SETTINGS }, servers);
      const self = await whoAmI(services);
      expect(self.kind).toBe("operator");
      expect(self.id).toBe(id);
      expect(self.depth).toBe(0);
    } finally {
      while (servers.length) await servers.pop()!.close();
      restoreOrchEnv();
      removeTempDir(root);
    }
  });

  test("uses caller depth for worker spawn policy", () => {
    const self = { id: "x", kind: "agent" as const, space: null, view: null, depth: 2, stored: null };
    expect(workerHeaderContextOf(self, workerSettings(3), undefined).maySpawn).toBe(false);
    expect(workerHeaderContextOf(self, workerSettings(4), undefined).maySpawn).toBe(true);
  });

  test("refuses non-operator overrides", () => {
    expect(() => refuseNonOperatorOverride({ kind: "session" }, "--all"))
      .toThrow(/operator-only/);
  });
});
