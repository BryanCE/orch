import { placeHere } from "../src/process-place.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { deliverControl } from "../src/control/dispatch.ts";
import { attachLink, detachLink, type AgentLink } from "../src/control/agent-links.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";

import { seedStatus } from "./helpers/presence.ts";
import { UNBRIDGED_ADAPTER, seedAgent, seedLiveProcess } from "./helpers/agent.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { testDaemonServices } from "./helpers/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
const links: { readonly key: string; readonly link: AgentLink }[] = [];
const previousDir = process.env.ORCH_DIR;

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-channel-first-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  writeSettingsFixture(dir, { defaults: { adapter: "pi", backend: "headless" } });
  return dir;
}

function fakeLink(directory: OrchDir, key: string): BridgeDelivery[] {
  const deliveries: BridgeDelivery[] = [];
  const link: AgentLink = { takes: ["dispatch", "message", "answer", "model"], abort: null, reset: null, push: (delivery) => deliveries.push(delivery), close: () => undefined };
  attachLink(TEST_HERE, directory, key, link);
  links.push({ key, link });
  return deliveries;
}

afterEach(() => {
  for (const { key, link } of links.splice(0)) detachLink(TEST_HERE, dirs[0]!, key, link);
  while (dirs.length) removeTempDir(dirs.pop()!);
  if (previousDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = previousDir;
});

// Delivery travels over the agent's attached link. A pane is only an optional
// environment shortcut, never the condition for a dispatch to reach an agent.
describe("work reaches an agent through its link", () => {
  test("a headless agent receives a dispatch through the link", async () => {
    const directory = tempDir();
    const target = "detached01";
    seedAgent(target, { adapter: "pi" }, directory);
    seedLiveProcess(directory, target);
    seedStatus(directory, target, { agent: "pi", state: "idle" });
    const deliveries = fakeLink(directory, target);

    const outcome = await deliverControl(TEST_HERE, directory, Date.now(), testDaemonServices({ orchDir: directory, settings: { defaults: { adapter: "pi", backend: "headless" } } }).settingsFor(null).settings, testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, target), { kind: "run", text: "do the work", id: "dispatch-1" }, (name) => process.env[name]);

    expect(outcome).toEqual({ outcome: "invoke", ack: "expected" });
    expect(deliveries).toEqual([{ id: "dispatch-1", message: { action: "dispatch", text: "do the work" } }]);
  });

  test("a capless adapter still gets the not-placed boundary answer", async () => {
    const directory = tempDir();
    const target = "detached02";
    seedAgent(target, { adapter: UNBRIDGED_ADAPTER }, directory);
    seedLiveProcess(directory, target);
    seedStatus(directory, target, { agent: UNBRIDGED_ADAPTER, state: "idle" });

    const outcome = await deliverControl(TEST_HERE, directory, Date.now(), testDaemonServices({ orchDir: directory, settings: { defaults: { adapter: "pi", backend: "headless" } } }).settingsFor(null).settings, testDaemonServices({ orchDir: directory }).models, placeHere(TEST_HERE, directory, target), { kind: "run", text: "do the work", id: "dispatch-2" }, (name) => process.env[name]);

    expect(outcome).toEqual({
      outcome: "answer",
      reason: "not-placed",
      text: `${target} is placed nowhere; run does not apply.`,
    });
  });
});
