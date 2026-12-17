// `orch spawn` holds one `agent-wait` per agent until that agent comes up. The fleet's count is
// the agents whose request answered reached.
import { afterEach, describe, expect, test } from "bun:test";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { ParamsOf } from "../src/protocol/methods.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { reportHeadlessSpawn, type Spawned } from "../src/commands/spawn/report.ts";
import { parseSpawnFlags, resolveSpawnSettings } from "../src/commands/spawn/flags.ts";
import { captureCommand } from "./helpers/stdout.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { testServices } from "./helpers/services.ts";
import { TEST_HERE } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  while (dirs.length) removeTempDir(dirs.pop()!);
});

/** A launched fleet of one pi agent per key, on a headless backend with a bridge start-up signal. */
function fleet(keys: readonly string[]): Spawned {
  return {
    outcome: "spawned",
    backend: "headless",
    headless: true,
    host: null,
    tab: null,
    requested: keys.length,
    agents: keys.map((key) => ({ key, handle: key, name: key, cwd: "/work", branch: null, harness: "pi", model: "m", thinking: "off" })),
    panes: [],
    harnesses: [{ id: "pi", startup: "bridge", takesModel: false }],
    notes: [],
  };
}

describe("orch spawn waits for each agent to come up", () => {
  test("two agents, one reached and one not, counts the one", async () => {
    const dir = tempOrchDir("orch-spawn-attach-");
    dirs.push(dir);
    const waits: ParamsOf<"agent-wait">[] = [];
    servers.push(await startRpcServer(TEST_HERE, dir, stubRpcHandlers({
      "agent-wait": (params) => {
        waits.push(params);
        return { reached: params.target === "agent-up", state: null };
      },
    }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]));
    const services = testServices({ orchDir: dir, settings: { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless", models: { pi: "openrouter/openai/gpt-5.6-luna" } } } });
    const request = resolveSpawnSettings(parseSpawnFlags(["alpha", "beta", "--json"]), services.settings.current());

    const { payload } = await captureCommand(() => reportHeadlessSpawn(services, request, fleet(["agent-up", "agent-stalled"])));

    expect(payload.registered).toBe(1);
    expect(payload.created).toBe(2);
    expect(waits.map((wait) => wait.target).sort()).toEqual(["agent-stalled", "agent-up"]);
    expect(waits.map((wait) => wait.until)).toEqual([{ kind: "up", startup: "bridge" }, { kind: "up", startup: "bridge" }]);
  });
});
