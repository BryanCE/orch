import * as fs from "node:fs";
import * as path from "node:path";
import { afterEach, describe, expect, test } from "bun:test";
import { mintAgentId, isAgentId } from "../src/shared/agent-id.ts";
import { HeadlessBackend } from "../src/backends/headless/index.ts";
import { allBackends, getBackend, resolveBackend } from "../src/backends/registry.ts";
import { HerdrBackend } from "../src/backends/herdr/index.ts";
import { TmuxBackend } from "../src/backends/tmux/index.ts";
import { claudeAdapter } from "../src/adapters/claude.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { resolveAdapter } from "../src/adapters/registry.ts";
import { PRESENCE_SCHEMA } from "../src/presence/schema.ts";
import { agentView } from "../src/store/agent-view.ts";
import { fakeAdapter as makeFakeAdapter } from "../test/helpers/adapter.ts";
import { removeTempDir, tempOrchDir } from "../test/helpers/tempdir.ts";
import { until } from "./helpers/until.ts";
import { rejection } from "./helpers/rejection.ts";

import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE } from "./helpers/host.ts";
const originalOrchDir = process.env.ORCH_DIR;
const dirs: OrchDir[] = [];

function tempDir(prefix: string): OrchDir {
  const directory = tempOrchDir(prefix);
  dirs.push(directory);
  return directory;
}

function restoreOrchDir(): void {
  if (originalOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = originalOrchDir;
}

afterEach(() => {
  restoreOrchDir();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

// A complete fake adapter whose headless command writes a presence status.json so
// the common path (spawn -> identity key -> presence dir) is exercised end-to-end
// without any real agent CLI.
const spawnAdapter = makeFakeAdapter({
  headlessCmd: (_prompt, opts) => {
    const key = opts.key;
    const directory = opts.orchDir;
    if (key === undefined || directory === undefined) throw new Error("test launch requires key and orch dir");
    const statusDir = path.join(directory, "agents", key);
    const statusFile = path.join(statusDir, "status.json");
    const script = [
      "const fs = require(\"node:fs\");",
      `fs.mkdirSync(${JSON.stringify(statusDir)}, { recursive: true });`,
      `fs.writeFileSync(${JSON.stringify(statusFile)}, JSON.stringify({ schema: ${PRESENCE_SCHEMA}, pid: process.pid, state: \"working\", key: ${JSON.stringify(key)} }));`,
      "setTimeout(() => {}, 5000);",
    ].join(" ");
    return [process.execPath, "-e", script];
  },
});

describe("backend registry selection is backend-independent", () => {
  test("herdr, headless, held, tmux, and orca are all registered", () => {
    const ids = allBackends().map((backend) => backend.id).sort();
    expect(ids).toEqual(["headless", "held", "herdr", "orca", "tmux"]);
    expect(getBackend("headless")?.id).toBe("headless");
  });

  test("explicit headless selection resolves the headless backend", () => {
    const backend = resolveBackend({ explicit: "headless", configured: null }, (name) => process.env[name]);
    expect(backend.id).toBe("headless");
  });

  test("unknown explicit backend id throws with the supported list", () => {
    expect(() => resolveBackend({ explicit: "aider", configured: null }, (name) => process.env[name])).toThrow(/Unknown backend/);
  });

  test("unknown adapter is rejected with supported adapter ids", () => {
    expect(() => resolveAdapter("aider")).toThrow(/Supported adapters:.*pi.*codex.*claude/);
  });

  test("Claude fleet selection produces Claude launch commands", () => {
    const commands = Array.from({ length: 2 }, () => claudeAdapter.interactiveArgv({}).join(" "));
    expect(commands).toEqual(["claude", "claude"]);
    expect(claudeAdapter.headlessCmd("task", {}).at(0)).toBe("claude");
  });

  test("Claude and pi remain selectable on every registered backend", () => {
    for (const backend of allBackends()) {
      expect(resolveAdapter("claude").interactiveArgv({}).join(" ")).toBe("claude");
      expect(resolveAdapter("pi").interactiveArgv({}).join(" ")).toBe("pi");
      expect(backend.id).toMatch(/^(herdr|headless|held|tmux|orca)$/);
    }
  });

  // Availability is the whole question: can this environment take an agent at all.
  // Where the CALLER sits is environment (Rule 11) and never decides what orch can
  // drive, so isInsideSession() is not part of the answer.
  test("implicit selection follows the capability probe, never throwing", () => {
    const herdr = getBackend("herdr")!;
    const expected = herdr.isAvailable((name) => process.env[name]) ? "herdr" : "headless";
    expect(resolveBackend({ explicit: null, configured: null }, (name) => process.env[name]).id).toBe(expected);
  });

  test("implicit selection falls back to headless when no plexer answers", () => {
    // eslint-disable-next-line typescript/unbound-method
    const herdrAvailable = HerdrBackend.prototype.isAvailable;
    // eslint-disable-next-line typescript/unbound-method
    const herdrInside = HerdrBackend.prototype.isInsideSession;
    // eslint-disable-next-line typescript/unbound-method
    const tmuxAvailable = TmuxBackend.prototype.isAvailable;
    // eslint-disable-next-line typescript/unbound-method
    const tmuxInside = TmuxBackend.prototype.isInsideSession;
    try {
      HerdrBackend.prototype.isAvailable = () => false;
      HerdrBackend.prototype.isInsideSession = () => false;
      TmuxBackend.prototype.isAvailable = () => false;
      TmuxBackend.prototype.isInsideSession = () => false;
      expect(resolveBackend({ explicit: null, configured: null }, (name) => process.env[name]).id).toBe("headless");
    } finally {
      HerdrBackend.prototype.isAvailable = herdrAvailable;
      HerdrBackend.prototype.isInsideSession = herdrInside;
      TmuxBackend.prototype.isAvailable = tmuxAvailable;
      TmuxBackend.prototype.isInsideSession = tmuxInside;
    }
  });
});

describe("headless common path: identity key -> presence", () => {
  test("spawn uses the caller-minted key verbatim and creates its presence dir", async () => {
    const dir = tempDir("orch-cli-headless-");
    process.env.ORCH_DIR = dir;
    const backend = new HeadlessBackend();

    // The spawner mints the identity BEFORE launch (one id per agent) and passes
    // it via opts.key; the backend never mints its own.
    const key = mintAgentId();
    const handle = await backend.spawn(spawnAdapter, { project: "/fleet/project", form: "oneshot", key, orchDir: dir, cwd: dir, prompt: "write your presence and exit" }, TEST_HERE);

    // The handle carries the caller's key unchanged — the minted id, nothing else.
    expect(handle.key).toBe(key);
    expect(isAgentId(handle.key)).toBe(true);
    expect(handle.key.includes("/")).toBe(false);

    // The agent writes its presence under ~/.orch/agents/<key>/.
    const statusFile = path.join(dir, "agents", handle.key, "status.json");
    await until("the headless agent", () => fs.existsSync(statusFile));

    // The four facts are recorded apart and composed back: the plexer and the
    // handle are ENVIRONMENT, and neither is part of the identity above.
    const view = agentView(dir, key);
    expect(view?.environment.cwd).toBe(dir);
    expect(view?.environment.plexer).toBe("headless");
    expect(JSON.parse(view?.environment.handle ?? "null")).toEqual({ pid: handle.pid, key });

    try { process.kill(handle.pid, "SIGTERM"); } catch {}
  });

  test("spawn refuses a launch with no caller-minted key", async () => {
    const dir = tempDir("orch-cli-headless-nokey-");
    process.env.ORCH_DIR = dir;
    expect((await rejection(new HeadlessBackend().spawn(makeFakeAdapter(), { project: "/fleet/project", form: "oneshot", orchDir: dir, cwd: dir }, TEST_HERE))).message)
      .toMatch(/requires a caller-minted presence key/);
  });

  test("one adapter uses the same opaque key across headless and tmux routes", () => {
    const key = mintAgentId();
    expect(isAgentId(key)).toBe(true);
    expect(claudeAdapter.headlessCmd("task", { key }).at(-1)).toBe("task");
    expect(piAdapter.interactiveArgv({ key }).join(" ")).toBe("pi");
  });

  test("a key carries no environment to read back out of it", () => {
    // The welded <plexer>~<space>~<id> key is gone: neither spelling parses, and
    // a space is read from the agent's environment or it is simply absent.
    expect(isAgentId("headless~local~123-1")).toBe(false);
    expect(isAgentId("wD:p1")).toBe(false);
  });
});
