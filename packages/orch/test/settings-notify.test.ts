import type { OrchDir } from "../src/types/core.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";


import { cmdSettings } from "../src/commands/settings.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { NOTIFY_DEFAULT_ON, NOTIFY_IDS, NOTIFY_SIMPLE_IDS } from "../src/settings/schema.ts";
import { AGENT_STATES } from "../src/agent-state.ts";
import { registeredSetting, writeRegisteredSetting } from "../src/settings/registry.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { createServices } from "../src/services.ts";
import { machineFromProcess } from "../src/machine.ts";
import { serveDaemon } from "./helpers/daemon-state.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Services } from "../src/types/services.ts";

// `orch settings notify` is the writer for the settings.json `notify` array. Sink ids and the
// fields each takes come from the notifier registry, so nothing here is hardcoded per sink.

let root: OrchDir;
let previousOrchDir: string | undefined;
/** The command's services, reaching the real handler table served in-process on `root`: orchd
 *  probes the notifiers and rewrites the harness files. */
let services: Services;
const servers: RpcServer[] = [];

beforeEach(async () => {
  root = tempOrchDir("orch-settings-notify-");
  previousOrchDir = process.env.ORCH_DIR;
  process.env.ORCH_DIR = root;
  writeSettingsFixture(root, {
    enabled: { adapters: ["pi"], backends: ["headless"] },
    defaults: { adapter: "pi", backend: "headless" },
  });
  services = createServices({ machine: machineFromProcess(), orchDir: root, settings: fileSettingsManager(root, Date.now) });
  servers.push(await serveDaemon(services));
});

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  if (previousOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = previousOrchDir;
  removeTempDir(root);
});

async function captureNotify(args: string[]): Promise<string> {
  const output: string[] = [];
  // eslint-disable-next-line typescript/unbound-method
  const originalWrite = process.stdout.write;
  process.stdout.write = ((chunk: string | Uint8Array) => { output.push(String(chunk)); return true; });
  try { await cmdSettings(services, ["notify", ...args]); } finally { process.stdout.write = originalWrite; }
  return output.join("");
}

describe("orch settings notify", () => {
  test("records a sink with the field that sink declares", async () => {
    await captureNotify(["add", "webhook", "--url=https://example.test/hook"]);
    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([{ id: "webhook", url: "https://example.test/hook" }]);
  });

  test("re-adding one sink replaces it in place and keeps the fields the call omits", async () => {
    await captureNotify(["add", "command", "--command=logger -t orch"]);
    await captureNotify(["add", "desktop"]);
    await captureNotify(["add", "command", "--only=blocked,error,done"]);

    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([
      { id: "command", command: "logger -t orch", on: ["blocked", "error", "done"] },
      { id: "desktop" },
    ]);
  });

  test("accepts asking as a first-class sink state", async () => {
    await captureNotify(["add", "command", "--command=logger -t orch", "--only=asking"]);
    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([
      { id: "command", command: "logger -t orch", on: ["asking"] },
    ]);
  });

  test("remove drops only the named sink", async () => {
    await captureNotify(["add", "desktop"]);
    await captureNotify(["add", "webhook", "--url=https://example.test/hook"]);
    await captureNotify(["remove", "desktop"]);

    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([{ id: "webhook", url: "https://example.test/hook" }]);
  });

  test("list reports each sink with the states it fires on, defaults included", async () => {
    await captureNotify(["add", "desktop"]);
    await captureNotify(["add", "webhook", "--url=https://example.test/hook", "--only=done"]);

    const listed = await captureNotify([]);
    expect(listed).toContain("desktop   blocked,error,done");
    expect(listed).toContain("webhook   done");
    expect(listed).toContain("https://example.test/hook");
    expect(await captureNotify(["--json"])).toContain("\"id\": \"webhook\"");
  });

  test("an empty notify array lists as none configured", async () => {
    expect(await captureNotify(["list"])).toContain("(none configured)");
  });

  test("the notify row lists every sink, the states it may fire on, and the fields each carries", async () => {
    await captureNotify(["add", "webhook", "--url=https://example.test/hook", "--only=done"]);
    const row = registeredSetting("notify");
    expect(row.type).toEqual({
      kind: "sinks",
      choices: NOTIFY_IDS,
      fields: { webhook: { name: "url" }, command: { name: "command" } },
      states: AGENT_STATES,
      defaultStates: NOTIFY_DEFAULT_ON,
    });
    expect(NOTIFY_SIMPLE_IDS).toContain("sound");
    expect(row.read(fileSettingsManager(root, Date.now).current())).toEqual([{ id: "webhook", url: "https://example.test/hook", on: ["done"] }]);
  });

  test("the notify row writes the picked sinks, states included, and drops the ones left off", () => {
    writeRegisteredSetting(fileSettingsManager(root, Date.now), "notify", [
      { id: "webhook", url: "https://example.test/hook", on: ["done"] },
      { id: "sound", on: ["blocked", "asking"] },
      { id: "command", command: "sh -c 'X=1 notify-send orch'" },
    ], services.machine.getenv);
    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([
      { id: "webhook", url: "https://example.test/hook", on: ["done"] },
      { id: "sound", on: ["blocked", "asking"] },
      // A sink naming no states fires on the default ones, so nothing is recorded for it.
      { id: "command", command: "sh -c 'X=1 notify-send orch'" },
    ]);

    writeRegisteredSetting(fileSettingsManager(root, Date.now), "notify", [{ id: "sound" }], services.machine.getenv);
    expect(fileSettingsManager(root, Date.now).current().notify).toEqual([{ id: "sound" }]);
  });

  test("the notify row refuses an unknown sink, a carrying sink with nothing to carry, and an unknown state", () => {
    expect(() => writeRegisteredSetting(fileSettingsManager(root, Date.now), "notify", [{ id: "megaphone" }], services.machine.getenv)).toThrow(/unknown notify sink "megaphone"/);
    expect(() => writeRegisteredSetting(fileSettingsManager(root, Date.now), "notify", [{ id: "webhook" }], services.machine.getenv)).toThrow(/webhook sink needs a url/);
    expect(() => writeRegisteredSetting(fileSettingsManager(root, Date.now), "notify", [{ id: "sound", on: ["whenever"] }], services.machine.getenv)).toThrow(/sound:/);
  });
});
