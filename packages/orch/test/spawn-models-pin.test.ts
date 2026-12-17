// `pinModels` holds one agent-wait per agent that has a start-up signal, then sends its set-model once.
import { afterEach, describe, expect, test } from "bun:test";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { ParamsOf } from "../src/protocol/methods.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { pinModels } from "../src/commands/spawn/models.ts";
import { captureStdout } from "./helpers/stdout.ts";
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

/** Starts orchd answering agent-wait with `reached`, recording every call in order. */
async function pinServer(reached: boolean, calls: string[], sets: ParamsOf<"set-model">[], waits: ParamsOf<"agent-wait">[]): Promise<OrchDir> {
  const dir = tempOrchDir("orch-spawn-pin-");
  dirs.push(dir);
  servers.push(await startRpcServer(TEST_HERE, dir, stubRpcHandlers({
    "agent-wait": (params) => {
      calls.push("agent-wait");
      waits.push(params);
      return { reached, state: null };
    },
    "set-model": (params) => {
      calls.push("set-model");
      sets.push(params);
      return { ok: true, applied: params.model };
    },
  }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]));
  return dir;
}

const settings = { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless", models: { pi: "openrouter/openai/gpt-5.6-luna" } } };

describe("pinModels waits for each agent to come up, then sets its model once", () => {
  test("an agent that comes up is set once, after its wait", async () => {
    const calls: string[] = [];
    const sets: ParamsOf<"set-model">[] = [];
    const waits: ParamsOf<"agent-wait">[] = [];
    const dir = await pinServer(true, calls, sets, waits);
    const services = testServices({ orchDir: dir, settings });

    let warnings: string[] = [];
    const output = await captureStdout(async () => {
      warnings = await pinModels(services, services.logger, [{ key: "agent-up", handle: "agent-up", name: "agent-up", model: "m", thinking: "off", startup: "bridge" }]);
    });

    expect(output).toBe("");
    expect(warnings).toEqual([]);
    expect(calls).toEqual(["agent-wait", "set-model"]);
    expect(waits).toHaveLength(1);
    expect(waits[0]).toMatchObject({ target: "agent-up", until: { kind: "up", startup: "bridge" }, timeoutMs: services.settings.current().timeouts.spawn_attach_ms });
    expect(sets.map((set) => set.target)).toEqual(["agent-up"]);
  });

  test("an agent that never comes up reports the failure and sends no set-model", async () => {
    const calls: string[] = [];
    const sets: ParamsOf<"set-model">[] = [];
    const waits: ParamsOf<"agent-wait">[] = [];
    const dir = await pinServer(false, calls, sets, waits);
    const services = testServices({ orchDir: dir, settings });

    let warnings: string[] = [];
    await captureStdout(async () => {
      warnings = await pinModels(services, services.logger, [{ key: "agent-stalled", handle: "agent-stalled", name: "agent-stalled", model: "m", thinking: "off", startup: "bridge" }]);
    });

    expect(calls).toEqual(["agent-wait"]);
    expect(sets).toEqual([]);
    expect(warnings).toHaveLength(1);
    expect(warnings.join("\n")).toMatch(/^could not pin agent-stalled \(agent-stalled\) to .*: agent-stalled did not come up$/);
  });

  test("a harness with no start-up signal sets its model at once", async () => {
    const calls: string[] = [];
    const sets: ParamsOf<"set-model">[] = [];
    const waits: ParamsOf<"agent-wait">[] = [];
    const dir = await pinServer(false, calls, sets, waits);
    const services = testServices({ orchDir: dir, settings });

    let warnings: string[] = [];
    const output = await captureStdout(async () => {
      warnings = await pinModels(services, services.logger, [{ key: "agent-plain", handle: "agent-plain", name: "agent-plain", model: "m", thinking: "off", startup: null }]);
    });

    expect(output).toBe("");
    expect(warnings).toEqual([]);
    expect(calls).toEqual(["set-model"]);
    expect(waits).toEqual([]);
    expect(sets.map((set) => set.target)).toEqual(["agent-plain"]);
  });
});
