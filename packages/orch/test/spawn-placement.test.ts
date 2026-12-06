import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { grantProof } from "../src/daemon/server/guard.ts";
import { isAgentId } from "../src/shared/agent-id.ts";
import type { AgentId } from "../src/types/agent-place.ts";
import { hostIdentity } from "../src/hosts/identity.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { openFleetHome, resolveSpawnPlacement, spawnBackend } from "../src/daemon/server/spawn/placement.ts";
import { openHome } from "../src/daemon/server/home.ts";
import { admitHome } from "../src/daemon/server/handlers/grant.ts";
import { homeHandle } from "../src/store/home-rows.ts";
import { ensureHarness, ensureHost, insertAgent } from "../src/store/agent-rows.ts";
import { approveGrantRequest, grantIsApproved, requestGrant } from "../src/store/grant-rows.ts";
import { hostIdFrom, hostOs } from "../src/host.ts";
import { errorMessage } from "../src/util.ts";
import { FakePanedBackend, fakePane, withRegisteredBackend } from "./helpers/backend.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import type { Backend, CreateHomeRequest, CreatedHome, EnvironmentIdentityRole, GroupHomeRole, HomeSubject, PlexerHome, SpaceHomeRole } from "../src/types/backend.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Services } from "../src/types/services.ts";
import type { GrantAction } from "../src/types/store.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";

import type { OrchDir } from "../src/types/core.ts";
import { testHost } from "./helpers/host.ts";
import { signingOff } from "./helpers/signing.ts";
/**
 * The spawn half.
 *
 * `resolveSpawnSpace` used to hand `home.create(...).coordinate` back as orch's
 * SPACE id. That is E10's failure in one line: a plexer's coordinate wearing an
 * orch noun. It also never wrote a `spaces` row, so `requireSpace` refused the
 * very spawn that had just opened the window.
 *
 * The two are different facts and the seam returns both. `space` is orch's own
 * grouping — user-created and OPTIONAL (A7), never minted from a path. The
 * `workspace` is the plexer coordinate panes open in, and when orch is not
 * itself inside the plexer that coordinate is a home opened for THIS PACK and
 * marked as orch's (E8).
 */

const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

beforeEach(() => {
  isolateOrchEnv();
  // Placement receives identity explicitly from the fake backend; this caller
  // fixture models a human/driver session with no inherited orch stamp.
});

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  while (dirs.length) removeTempDir(dirs.pop()!);
  restoreOrchEnv();
});

/** A fresh store with the real orchd handler table served on its socket. */
async function fixture(): Promise<Services> {
  const dir = tempOrchDir("orch-placement-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  return servedServices({ orchDir: dir, settings: { defaults: { adapter: "pi", backend: "headless" } } }, servers);
}

function seedOrch(dir: OrchDir, id: string): string {
  ensureHarness(dir, "pi", "pi", 1);
  insertAgent(dir, { host: hostIdentity(), id, harnessId: "pi", cwd: "/work", name: id, createdAt: 1 });
  return id;
}

class RecordingHomeRole implements SpaceHomeRole<string> {
  readonly created: { subject: HomeSubject; request: CreateHomeRequest }[] = [];
  readonly closed: string[] = [];
  readonly renamed: { coordinate: string; label: string }[] = [];
  readonly focused: string[] = [];
  private next = 0;
  /** Every home opened and not yet closed: a recorded home the plexer no longer
   *  lists reads as one the human closed, and is owed again. */
  list(): readonly PlexerHome[] {
    return this.created
      .map((home, index) => ({ coordinate: `w${index + 1}`, label: home.request.label ?? null }))
      .filter((home) => !this.closed.includes(home.coordinate));
  }
  create(subject: HomeSubject, request: CreateHomeRequest): CreatedHome<string> {
    this.created.push({ subject, request });
    const coordinate = `w${++this.next}`;
    return { coordinate, rootGroup: `${coordinate}:t1`, rootHandle: `${coordinate}:p1` };
  }
  rename(coordinate: string, label: string): void { this.renamed.push({ coordinate, label }); }
  close(coordinate: string): void { this.closed.push(coordinate); }
  focus(coordinate: string): void { this.focused.push(coordinate); }
}

/** A plexer that can hold a home, optionally with the calling process inside it.
 *  A SUBCLASS, not a spread: spreading a class instance drops its prototype
 *  methods and the value stops being a Backend at all. */
/** A group role that never opens anything: `spawnBackend` only asks whether one exists. */
const inertGroupHome: GroupHomeRole = {
  list: () => [],
  create: () => { throw new Error("inert group home never creates"); },
  rename: () => undefined,
  close: () => undefined,
  focus: () => undefined,
  move: () => undefined,
};

class HomedBackend extends FakePanedBackend {
  override readonly groupHome: GroupHomeRole | null = inertGroupHome;
  override readonly spaceHome: SpaceHomeRole | null;
  override readonly identity: EnvironmentIdentityRole;
  private readonly inside: boolean;

  constructor(home: SpaceHomeRole | null, inside: boolean, self: string | null) {
    // The one pane this plexer lists, sitting in its coordinate `wF`: what a
    // caller recorded at that handle resolves to.
    super({ id: "herdr", panes: [fakePane("wF:p1", { space: "wF" })] });
    this.spaceHome = home;
    this.inside = inside;
    this.identity = { current: (_id: string | null): AgentId | null => isAgentId(self) ? self : null };
  }

  /** Rule 11: WHERE the caller sits is environment. It is answered by the
   *  plexer's own environment, never by whether orch minted the caller an id. */
  override isInsideSession(): boolean {
    return this.inside;
  }
}

/** `inside` is the environment fact (in a pane of this plexer); `self` is the
 *  identity fact (an orch-minted id, or none for a human's own pane). */
function homedBackend(home: SpaceHomeRole | null, inside: boolean, self: string | null = null): Backend {
  return new HomedBackend(home, inside, self);
}

const HOME_ACTION: GrantAction = { kind: "spawn.new-space", params: { plexer: "herdr", cwd: "/work", agents: "1", name: "w" } };

/** A grant gate that records whether it was asked, so a test can assert orch did
 *  NOT ask the human to approve a window it was never going to open. */
function gate(): { asked: number; grantNewHome: () => GrantAction } {
  const state = { asked: 0, grantNewHome: (): GrantAction => { state.asked += 1; return HOME_ACTION; } };
  return state;
}

/** The refusal text `act` throws, or null when it does not throw. */
function refusalOf(act: () => unknown): string | null {
  try {
    act();
    return null;
  } catch (error: unknown) {
    return errorMessage(error);
  }
}

/** The human approving {@link HOME_ACTION} from a terminal. */
function approveHome(dir: OrchDir): void {
  ensureHost(dir, testHost("host", "host", hostOs()), Date.now());
  signingOff(dir);
  approveGrantRequest(dir, requestGrant(dir, HOME_ACTION, null).id, hostIdFrom("host"), SETTINGS_DEFAULTS.grants.approval_ttl_ms);
}

describe("outside every plexer, spawn is headless unless the human chose one", () => {
  test("a plexer orch only probed, from a plain terminal, spawns headless", async () => {
    const { logger } = await fixture();
    withRegisteredBackend(homedBackend(new RecordingHomeRole(), false), () => {
      expect(spawnBackend(logger, { backend: "herdr", space: null, backendChosen: false }, null, []).id).toBe("headless");
    });
  });

  // `--plexer` and `defaults.backend` are both the human's
  // choice: a plexer set up in settings.json is one orch may open a home in.
  test("a chosen plexer stays selected and its home is what the human grants", async () => {
    const { logger } = await fixture();
    withRegisteredBackend(homedBackend(new RecordingHomeRole(), false), () => {
      expect(spawnBackend(logger, { backend: "herdr", space: null, backendChosen: true }, null, []).id).toBe("herdr");
    });
  });

  test("a chosen plexer that cannot open a home still falls back to headless", async () => {
    const { logger } = await fixture();
    withRegisteredBackend(homedBackend(null, false), () => {
      expect(spawnBackend(logger, { backend: "herdr", space: null, backendChosen: true }, null, []).id).toBe("headless");
    });
  });

  // The caller's plexer is read off its RECORD, so a plain terminal inside
  // herdr — no harness marker, no launch key — is inside all the same.
  test("a caller recorded inside the plexer stays in it, chosen or not", async () => {
    const { logger } = await fixture();
    withRegisteredBackend(homedBackend(new RecordingHomeRole(), true), () => {
      expect(spawnBackend(logger, { backend: "herdr", space: null, backendChosen: false }, "herdr", []).id).toBe("herdr");
    });
  });

  test("a named space is placement enough: no chosen backend needed", async () => {
    const { logger } = await fixture();
    withRegisteredBackend(homedBackend(new RecordingHomeRole(), false), () => {
      expect(spawnBackend(logger, { backend: "herdr", space: "team", backendChosen: false }, null, []).id).toBe("herdr");
    });
  });
});

describe("spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10)", () => {
  test("a named space is orch's own id, and the workspace is its RECORDED home", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    seedSpace(dir, "space00001");
    const home = new RecordingHomeRole();
    openHome({ services, subject: { kind: "space", id: "space00001" }, plexerId: "herdr", home, cwd: "/work", label: "research", actor: null });
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(home, false), space: "space00001",
      packRootId: seedOrch(dir, "packroot01"), callerPlexer: null, callerHandle: null, grantNewHome: grant.grantNewHome,
    });

    // E10: the space orch reports is orch's id. The coordinate is a separate
    // field, and it is the one the plexer gets back.
    expect(placement.space).toBe("space00001");
    expect(placement.workspace).toBe("w1");
    // The space already had a home. Opening a second one would put an unasked
    // window on the human's screen.
    expect(home.created).toHaveLength(1);
    expect(grant.asked).toBe(0);
  });

  test("with no space, orch INSIDE the plexer spawns beside itself and opens nothing", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const home = new RecordingHomeRole();
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(home, true, "insideorch"), space: null,
      packRootId: seedOrch(dir, "packroot02"), callerPlexer: "herdr", callerHandle: "wF:p1", grantNewHome: grant.grantNewHome,
    });

    // A7: a space is optional, and nothing mints one from a path.
    expect(placement.space).toBeNull();
    // The coordinate is the one holding the caller's RECORDED place, so the
    // fleet lands beside the caller and never in whatever the human has focused
    // (bug 7: a `--tab` opened next to another project's tabs).
    expect(placement.workspace).toBe("wF");
    expect(placement.homeToOpen).toBeNull();
    expect(home.created).toEqual([]);
    expect(grant.asked).toBe(0);
  });

  test("a caller INSIDE the plexer whose recorded place is gone resolves no coordinate, never another", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(new RecordingHomeRole(), true, "insideorch"), space: null,
      packRootId: seedOrch(dir, "packroot02c"), callerPlexer: "herdr", callerHandle: "wZ:p9", grantNewHome: grant.grantNewHome,
    });

    // The plexer refuses to place with no coordinate; picking one for the
    // caller is exactly the wrong-workspace landing this exists to prevent.
    expect(placement).toEqual({ space: null, workspace: undefined, homeToOpen: null });
    expect(grant.asked).toBe(0);
  });

  // Rule 11: environment is never identity. A human's own pane has HERDR_PANE_ID
  // and NO launch env — it is inside the plexer and has no orch identity, and
  // those are two different facts. 2026-08-29: the placement answered "inside?"
  // with a non-null identity result, so a Claude session the user launched in
  // a herdr pane was told it was OUTSIDE herdr and asked for a grant to open a
  // window it never needed.
  test("a caller INSIDE the plexer with NO orch identity (a human's pane) spawns beside itself", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const home = new RecordingHomeRole();
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(home, true, null), space: null,
      packRootId: seedOrch(dir, "packroot02b"), callerPlexer: "herdr", callerHandle: "wF:p1", grantNewHome: grant.grantNewHome,
    });

    expect(placement.space).toBeNull();
    expect(placement.workspace).toBe("wF");
    expect(home.created).toEqual([]);
    expect(grant.asked).toBe(0);
  });

  test("with no space and orch OUTSIDE the plexer, the PACK gets its own marked home", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const orch = seedOrch(dir, "packroot03");
    const home = new RecordingHomeRole();
    const grant = gate();

    const backend = homedBackend(home, false);
    approveHome(dir);

    const placement = resolveSpawnPlacement({
      services, backend, space: null,
      packRootId: orch, callerPlexer: null, callerHandle: null, grantNewHome: grant.grantNewHome,
    });

    // E8: allowable, but never unmarked, and never at orch's own discretion -
    // it puts a window on the human's screen, so the human is asked first.
    expect(grant.asked).toBe(1);
    // Deciding opens nothing: the home's root place launches the fleet's first
    // agent, so it is opened once that agent's environment exists.
    const subject: HomeSubject = { kind: "pack", id: orch };
    expect(placement).toEqual({ space: null, workspace: undefined, homeToOpen: { subject, grant: HOME_ACTION } });
    expect(home.created).toEqual([]);

    const opened = openFleetHome({ services, backend, home: { subject, grant: HOME_ACTION }, cwd: "/repo/.orch-worktrees/alpha", labelDirectory: "/home/bryan/work", env: { ROOT_AGENT: "1" }, actor: null });

    expect(home.created[0]?.subject).toEqual(subject);
    expect(home.created[0]?.request.env).toEqual({ ROOT_AGENT: "1" });
    // Marked as orch's, and named for the directory the fleet works in - a
    // workspace a human can find, rather than one named after a pane's slice.
    expect(home.created[0]?.request.label).toBe("orch/work");
    // E9/E10: the coordinate is the workspace and is RECORDED against the pack.
    // It is never orch's space, which stays absent because nobody created one.
    // The root group and place come back with it, for the fleet to take.
    expect(opened).toEqual({ coordinate: "w1", rootGroup: "w1:t1", rootHandle: "w1:p1" });
    expect(homeHandle(dir, { kind: "pack", id: orch }, "herdr")).toBe("w1");
    // The approval is spent by the record of the opened home, and only then.
    expect(grantIsApproved(dir, HOME_ACTION, grantProof(dir, SETTINGS_DEFAULTS.grants))).toBe(false);
  });

  test("the same pack spawning again reuses its home and asks the human nothing", async () => {
    const services = await fixture();
    const orch = seedOrch(services.orchDir, "packroot04");
    const home = new RecordingHomeRole();
    const grant = gate();
    const backend = homedBackend(home, false);
    approveHome(services.orchDir);
    const request = {
      services, backend, space: null,
      packRootId: orch, callerPlexer: null, callerHandle: null, grantNewHome: grant.grantNewHome,
    };

    const subject: HomeSubject = { kind: "pack", id: orch };
    const first = resolveSpawnPlacement(request);
    expect(first.homeToOpen).toEqual({ subject, grant: HOME_ACTION });
    const opened = openFleetHome({ services, backend, home: { subject, grant: HOME_ACTION }, cwd: "/work", labelDirectory: "/repo", env: {}, actor: null });
    const second = resolveSpawnPlacement(request);

    expect(second).toEqual({ space: null, workspace: opened.coordinate, homeToOpen: null });
    // One home, one grant. A second window per wave is exactly the "random
    // agents with no discoverable origin" this row exists to prevent, inverted.
    expect(home.created).toHaveLength(1);
    expect(grant.asked).toBe(1);
  });

  test("an environment that holds nothing answers with an absence, never a refusal", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(null, false), space: null,
      packRootId: seedOrch(dir, "packroot05"), callerPlexer: null, callerHandle: null, grantNewHome: grant.grantNewHome,
    });

    // E13/E14: `spaceHome === null` IS the capability, and orch never reaches
    // for what the environment lacks - there is nothing to catch and nothing to
    // ask a human to approve.
    expect(placement).toEqual({ space: null, workspace: undefined, homeToOpen: null });
    expect(grant.asked).toBe(0);
  });

  test("a space with no home HERE places the fleet without borrowing another plexer's", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    seedSpace(dir, "space00002");
    const home = new RecordingHomeRole();
    openHome({ services, subject: { kind: "space", id: "space00002" }, plexerId: "tmux", home, cwd: "/work", label: "research", actor: null });
    const grant = gate();

    const placement = resolveSpawnPlacement({
      services, backend: homedBackend(home, false), space: "space00002",
      packRootId: seedOrch(dir, "packroot06"), callerPlexer: null, callerHandle: null, grantNewHome: grant.grantNewHome,
    });

    // The user named a space, so that is where the agents are filed. The home
    // belongs to another plexer and is not this one's to drive.
    expect(placement.space).toBe("space00002");
    expect(placement.workspace).toBeUndefined();
  });
});

/** A plexer whose home never opens, as when the plexer refuses or times out. */
class FailingHomeRole extends RecordingHomeRole {
  override create(): CreatedHome<string> {
    throw new Error("plexer did not answer");
  }
}

describe("a human's approval to open a home is spent only by a home that opened", () => {
  test("asking whether a home is approved spends nothing", async () => {
    const services = await fixture();
    approveHome(services.orchDir);

    expect(admitHome(services.orchDir, HOME_ACTION, null, grantProof(services.orchDir, SETTINGS_DEFAULTS.grants))).toEqual({ granted: true });
    expect(admitHome(services.orchDir, HOME_ACTION, null, grantProof(services.orchDir, SETTINGS_DEFAULTS.grants))).toEqual({ granted: true });
    expect(grantIsApproved(services.orchDir, HOME_ACTION, grantProof(services.orchDir, SETTINGS_DEFAULTS.grants))).toBe(true);
  });

  test("a home that fails to open leaves the approval for the retry", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const orch = seedOrch(dir, "packroot07");
    approveHome(dir);
    const home = { subject: { kind: "pack", id: orch } satisfies HomeSubject, grant: HOME_ACTION };

    const refusal = refusalOf(() => openFleetHome({ services, backend: homedBackend(new FailingHomeRole(), false), home, cwd: "/work", labelDirectory: "/repo", env: {}, actor: null }));
    expect(refusal).toContain("could not open a home for this fleet");
    expect(grantIsApproved(dir, HOME_ACTION, grantProof(dir, SETTINGS_DEFAULTS.grants))).toBe(true);

    const retry = new RecordingHomeRole();
    const opened = openFleetHome({ services, backend: homedBackend(retry, false), home, cwd: "/work", labelDirectory: "/repo", env: {}, actor: null });
    expect(homeHandle(dir, home.subject, "herdr")).toBe(opened.coordinate);
    expect(grantIsApproved(dir, HOME_ACTION, grantProof(dir, SETTINGS_DEFAULTS.grants))).toBe(false);
  });

  test("a spent approval records no home", async () => {
    const services = await fixture();
    const dir = services.orchDir;
    const orch = seedOrch(dir, "packroot08");
    const home = { subject: { kind: "pack", id: orch } satisfies HomeSubject, grant: HOME_ACTION };

    const refusal = refusalOf(() => openFleetHome({ services, backend: homedBackend(new RecordingHomeRole(), false), home, cwd: "/work", labelDirectory: "/repo", env: {}, actor: null }));
    expect(refusal).toContain("already spent");
    expect(homeHandle(dir, home.subject, "herdr")).toBeNull();
  });
});
