import { afterEach, expect, test } from "bun:test";
import { rpcHandlers } from "../src/daemon/server/handlers/table.ts";
import type { OrchDir } from "../src/types/core.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { collectingHooks, type CollectedHooks } from "./helpers/request-hooks.ts";
import { localContext } from "./helpers/rpc-context.ts";
import { testServices } from "./helpers/services.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const dirs: OrchDir[] = [];

afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop()!);
});

test("reload restarts nothing until the work it queued runs", () => {
  const orchDir = tempOrchDir("orch-reload-after-reply-");
  dirs.push(orchDir);
  const state = idleDaemonState(testServices({ orchDir, settings: {} }), orchDir);
  const collected: CollectedHooks = collectingHooks();
  const result = rpcHandlers(state).reload(undefined, () => undefined, { ...localContext(), ...collected.hooks });
  expect(result).toEqual({ ok: true });
  expect(collected.queued()).toBe(1);
});
