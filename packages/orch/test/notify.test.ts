import { describe, expect, test } from "bun:test";
import { createNotifierRegistry } from "../src/notify/router.ts";
import { createBuiltinNotifiers } from "../src/notify/sinks.ts";
import { testServices } from "./helpers/services.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HOST } from "./helpers/host.ts";

const orchDir = (): OrchDir => orchDirAt(".");
const settings = () => testServices({ orchDir: orchDir(), settings: {} }).settings.current();

const event: NotifyEvent = { host: TEST_HOST, key: "k", agent: null, tab: null, model: null, type: "transition", oldState: "working", newState: "done", ts: "2026-01-01T00:00:00.000Z" };

describe("notification routing", () => {
  test("an excluded state does not invoke its notifier", async () => {
    let delivered = false;
    const webhook = createBuiltinNotifiers((name) => process.env[name]).find((notifier) => notifier.id === "webhook");
    if (!webhook) throw new Error("webhook notifier missing");
    const registry = createNotifierRegistry(orchDir(), settings(), (name) => process.env[name], [{ ...webhook, available: () => true, deliver: () => { delivered = true; return Promise.resolve(true); } }]);
    expect(await registry.deliver({ id: "webhook", on: ["error"], url: "https://example.test" }, event)).toBe(true);
    expect(delivered).toBe(false);
  });
});
