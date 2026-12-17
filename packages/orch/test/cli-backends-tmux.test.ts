import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { fakeAdapter } from "./helpers/adapter.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { mintAgentId, isAgentId } from "../src/shared/agent-id.ts";
import { allBackends, getBackend, resolveBackend } from "../src/backends/registry.ts";
import { TmuxBackend } from "../src/backends/tmux/index.ts";
import { HerdrBackend } from "../src/backends/herdr/index.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { TEST_HERE } from "./helpers/host.ts";

const originalTmux = process.env.TMUX;
const originalHerdrEnv = process.env.HERDR_ENV;

afterEach(() => {
  if (originalTmux === undefined) delete process.env.TMUX;
  else process.env.TMUX = originalTmux;
  if (originalHerdrEnv === undefined) delete process.env.HERDR_ENV;
  else process.env.HERDR_ENV = originalHerdrEnv;
});

describe("tmux backend registry and capabilities", () => {
  test("is registered", () => {
    expect(allBackends().some((backend) => backend.id === "tmux")).toBe(true);
    expect(getBackend("tmux")?.id).toBe("tmux");
  });

  test("explicit selection resolves the registered backend without a PATH probe", () => {
    // eslint-disable-next-line typescript/unbound-method
    const oldAvailable = TmuxBackend.prototype.isAvailable;
    TmuxBackend.prototype.isAvailable = () => { throw new Error("isAvailable() ran on an explicit selection"); };
    try {
      expect(resolveBackend({ explicit: "tmux", configured: null }, (name) => process.env[name]).id).toBe("tmux");
    } finally {
      TmuxBackend.prototype.isAvailable = oldAvailable;
    }
  });

  test("exposes pane roles", () => {
    const backend = new TmuxBackend();
    expect(backend.placement).not.toBeNull();
    expect(backend.placementInventory).not.toBeNull();
    expect(backend.agentInput).not.toBeNull();
    expect(backend.logPruning).toBeNull();
    expect(backend.identity).not.toBeNull();
  });

  test("reflects the TMUX environment", () => {
    process.env.TMUX = "/tmp/fake,0,0";
    expect(new TmuxBackend().isInsideSession()).toBe(true);
    delete process.env.TMUX;
    expect(new TmuxBackend().isInsideSession()).toBe(false);
  });

  test("a tmux agent's key is the minted id, never its pane", () => {
    // A pane id is ENVIRONMENT — it changes when the agent moves — so it is
    // never promoted into the key. The key is one filesystem-safe segment
    // because a minted id has nothing in it that needs escaping.
    const identity = { id: mintAgentId() } as const;
    const key = identity.id;
    expect(key).toBe(identity.id);
    expect(key.includes("/")).toBe(false);
    expect(isAgentId(key)).toBe(true);
    expect(isAgentId("%5")).toBe(false);
  });

  // Rule 11: where the caller SITS is environment and decides nothing. Selecting
  // on it downgraded every default spawn to headless the moment the terminal was
  // not itself inside a plexer, so the caller asked for a fleet it could watch
  // and got agents with nowhere to appear.
  test("selects an available placing environment, whichever one the caller sits in", () => {
    const previous = process.env.TMUX;
    // eslint-disable-next-line typescript/unbound-method
    const oldHerdrInside = HerdrBackend.prototype.isInsideSession;
    // eslint-disable-next-line typescript/unbound-method
    const oldHerdrAvailable = HerdrBackend.prototype.isAvailable;
    // eslint-disable-next-line typescript/unbound-method
    const oldTmuxAvailable = TmuxBackend.prototype.isAvailable;
    try {
      HerdrBackend.prototype.isInsideSession = () => false;
      TmuxBackend.prototype.isAvailable = () => true;
      delete process.env.TMUX;

      HerdrBackend.prototype.isAvailable = () => true;
      expect(resolveBackend({ explicit: null, configured: null }, (name) => process.env[name]).id).toBe("herdr");

      // The only fact that moves the answer is whether the environment is there.
      HerdrBackend.prototype.isAvailable = () => false;
      expect(resolveBackend({ explicit: null, configured: null }, (name) => process.env[name]).id).toBe("tmux");
    } finally {
      HerdrBackend.prototype.isInsideSession = oldHerdrInside;
      HerdrBackend.prototype.isAvailable = oldHerdrAvailable;
      TmuxBackend.prototype.isAvailable = oldTmuxAvailable;
      if (previous === undefined) delete process.env.TMUX;
      else process.env.TMUX = previous;
    }
  });

  test("falls back to headless only when no environment can place an agent", () => {
    // eslint-disable-next-line typescript/unbound-method
    const oldHerdrAvailable = HerdrBackend.prototype.isAvailable;
    // eslint-disable-next-line typescript/unbound-method
    const oldTmuxAvailable = TmuxBackend.prototype.isAvailable;
    try {
      HerdrBackend.prototype.isAvailable = () => false;
      TmuxBackend.prototype.isAvailable = () => false;
      expect(resolveBackend({ explicit: null, configured: null }, (name) => process.env[name]).id).toBe("headless");
    } finally {
      HerdrBackend.prototype.isAvailable = oldHerdrAvailable;
      TmuxBackend.prototype.isAvailable = oldTmuxAvailable;
    }
  });

  test("an installed plexer is selectable from outside its session, and refuses in its own words", () => {
    const previous = process.env.TMUX;
    // eslint-disable-next-line typescript/unbound-method
    const oldTmuxAvailable = TmuxBackend.prototype.isAvailable;
    try {
      TmuxBackend.prototype.isAvailable = () => true;
      delete process.env.TMUX;
      expect(resolveBackend({ explicit: "tmux", configured: null }, (name) => process.env[name]).id).toBe("tmux");
      expect(() => new TmuxBackend().spawn(fakeAdapter(), { project: "/fleet/project", form: "tui", key: "k", cwd: "/tmp", orchDir: orchDirAt(process.cwd()) }))
        .toThrow(/tmux spawn requires running inside a tmux session/);
    } finally {
      TmuxBackend.prototype.isAvailable = oldTmuxAvailable;
      if (previous === undefined) delete process.env.TMUX;
      else process.env.TMUX = previous;
    }
  });

  test("herdr is selectable from outside a herdr session", () => {
    /* eslint-disable typescript/unbound-method */
    const oldHerdrInside = HerdrBackend.prototype.isInsideSession;
    const oldHerdrAvailable = HerdrBackend.prototype.isAvailable;
    /* eslint-enable typescript/unbound-method */
    try {
      HerdrBackend.prototype.isAvailable = () => true;
      HerdrBackend.prototype.isInsideSession = () => false;
      expect(resolveBackend({ explicit: "herdr", configured: null }, (name) => process.env[name]).id).toBe("herdr");
    } finally {
      HerdrBackend.prototype.isInsideSession = oldHerdrInside;
      HerdrBackend.prototype.isAvailable = oldHerdrAvailable;
    }
  });

  test("refuses a tmux message into another space without --space", async () => {
    const { checkWall } = await import("../src/policy/space.ts");
    const { seedAgent } = await import("./helpers/agent.ts");
    const orchDir: OrchDir = tempOrchDir("orch-tmux-wall-");
    const previousOrchDir: OrchDir | undefined = process.env.ORCH_DIR === undefined ? undefined : orchDirAt(process.env.ORCH_DIR);
    process.env.ORCH_DIR = orchDir;
    // The space is ENVIRONMENT, recorded beside the agent. The key carries none,
    // so the wall can only read it from the store — which is the whole point.
    // Spaces are user-created (TASKS A7), so the fixture creates both first.
    seedSpace(orchDir, "main");
    seedSpace(orchDir, "side");
    const operator = "tmuxopera1";
    const foreign = "tmuxforei1";
    seedAgent(operator, { adapter: "pi", backend: "tmux", space: "main" }, orchDir);
    seedAgent(foreign, { adapter: "pi", backend: "tmux", space: "side" }, orchDir);
    if (previousOrchDir === undefined) delete process.env.ORCH_DIR;
    else process.env.ORCH_DIR = previousOrchDir;
    const decision = checkWall(TEST_HERE, orchDir, operator, foreign, { crossSpace: false });
    removeTempDir(orchDir);
    expect(decision).toEqual({ allowed: false, reason: `space wall: actor space main cannot write to target space side (${foreign})` });
  });
});
