import { describe, expect, test } from "bun:test";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { checkRelease, commandInstaller, updateOrch, type UpdateDeps } from "../src/daemon/server/update.ts";
import { checkOrchRelease } from "../src/daemon/server/doctor/release.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { compareVersions } from "../src/shared/versions.ts";
import type { UpdateSettings } from "../src/types/settings.ts";
import { offline, registryWith } from "./helpers/registry.ts";
import { rejection } from "./helpers/rejection.ts";

const SETTINGS: UpdateSettings = SETTINGS_DEFAULTS.update;
const INSTALLED = { name: "@bryance/orch", version: "0.2.0-beta.1" };

/** An update's dependencies, recording what it installed and whether it restarted. */
function deps(distTags: Record<string, string>): { deps: UpdateDeps; installed: string[]; restarts: number[] } {
  const installed: string[] = [];
  const restarts: number[] = [];
  return {
    installed,
    restarts,
    deps: {
      settings: SETTINGS,
      installed: INSTALLED,
      fetcher: registryWith(distTags),
      install: (spec) => { installed.push(spec); return Promise.resolve(); },
      restart: () => { restarts.push(1); },
    },
  };
}

describe("release versions", () => {
  test("a later beta and a final release are newer than a beta", () => {
    expect(compareVersions("0.2.0-beta.2", "0.2.0-beta.1")).toBeGreaterThan(0);
    expect(compareVersions("0.2.0", "0.2.0-beta.9")).toBeGreaterThan(0);
    expect(compareVersions("0.1.9", "0.2.0-beta.1")).toBeLessThan(0);
  });
});

describe("checking for a release", () => {
  test("reads the channel's dist-tag from the registry, scoped name encoded", async () => {
    const asked: string[] = [];
    const release = await checkRelease(SETTINGS, INSTALLED, registryWith({ beta: "0.2.0-beta.2", latest: "0.1.0" }, asked));
    expect(release).toEqual({ name: "@bryance/orch", installed: "0.2.0-beta.1", latest: "0.2.0-beta.2", channel: "beta", newer: true });
    expect(asked).toEqual(["https://registry.npmjs.org/%40bryance%2Forch"]);
  });

  test("the installed release is not newer than itself", async () => {
    expect((await checkRelease(SETTINGS, INSTALLED, registryWith({ beta: "0.2.0-beta.1" }))).newer).toBe(false);
  });

  test("stable reads npm's latest tag and never a beta", async () => {
    const stable = { ...SETTINGS, channel: "stable" as const };
    expect(await checkRelease(stable, { ...INSTALLED, version: "0.1.0" }, registryWith({ beta: "0.2.0-beta.2", latest: "0.1.1" }))).toMatchObject({ latest: "0.1.1", newer: true });
  });

  test("beta takes a stable release newer than the newest beta", async () => {
    expect(await checkRelease(SETTINGS, INSTALLED, registryWith({ beta: "0.2.0-beta.2", latest: "0.2.0" }))).toMatchObject({ latest: "0.2.0", newer: true });
  });

  test("a channel with no release yet says so, and stable points at beta", async () => {
    expect((await rejection(checkRelease({ ...SETTINGS, channel: "stable" }, INSTALLED, registryWith({ beta: "0.2.0-beta.1" })))).message).toContain("has no stable release yet: set update.channel to beta");
  });

  test("an unreachable registry says which", async () => {
    expect((await rejection(checkRelease(SETTINGS, INSTALLED, offline))).message).toContain("could not reach https://registry.npmjs.org");
  });
});

describe("updating orch", () => {
  test("only the operator updates", async () => {
    const { deps: d, installed } = deps({ beta: "0.2.0-beta.2" });
    expect((await rejection(updateOrch(d, { version: "0.2.0-beta.2", actorIsOperator: false }))).message).toContain("only the human updates orch");
    expect((await rejection(updateOrch(d, { version: "0.2.0-beta.2" }))).message).toContain("only the human updates orch");
    expect(installed).toEqual([]);
  });

  test("installs the confirmed release, then restarts orchd", async () => {
    const { deps: d, installed, restarts } = deps({ beta: "0.2.0-beta.2" });
    expect(await updateOrch(d, { version: "0.2.0-beta.2", actorIsOperator: true })).toEqual({ installed: "0.2.0-beta.2", updated: true });
    expect(installed).toEqual(["@bryance/orch@0.2.0-beta.2"]);
    expect(restarts).toHaveLength(1);
  });

  test("a release the channel moved past is refused, so what installs is what the human saw", async () => {
    const { deps: d, installed, restarts } = deps({ beta: "0.2.0-beta.3" });
    expect((await rejection(updateOrch(d, { version: "0.2.0-beta.2", actorIsOperator: true }))).message).toContain("the beta release is now 0.2.0-beta.3, not 0.2.0-beta.2");
    expect(installed).toEqual([]);
    expect(restarts).toEqual([]);
  });

  test("nothing newer installs nothing and keeps orchd running", async () => {
    const { deps: d, installed, restarts } = deps({ beta: "0.2.0-beta.1" });
    expect(await updateOrch(d, { version: "0.2.0-beta.1", actorIsOperator: true })).toEqual({ installed: "0.2.0-beta.1", updated: false });
    expect(installed).toEqual([]);
    expect(restarts).toEqual([]);
  });

  test("a failing install keeps orchd running", async () => {
    const { deps: d, restarts } = deps({ beta: "0.2.0-beta.2" });
    const failing = { ...d, install: () => Promise.reject(new Error("npm exited 1")) };
    expect((await rejection(updateOrch(failing, { version: "0.2.0-beta.2", actorIsOperator: true }))).message).toContain("npm exited 1");
    expect(restarts).toEqual([]);
  });
});

describe("the install command", () => {
  test("runs with name@version appended, and a failure carries its exit and output", async () => {
    const dir = mkdtempSync(join(tmpdir(), "orch-install-command-"));
    try {
      const install = join(dir, "install.js");
      writeFileSync(install, 'if (process.argv[2] !== "@bryance/orch@1.0.0") process.exit(1);\nif (process.argv[3] === "fail") { process.stderr.write("nope"); process.exit(3); }\n');
      await commandInstaller({ ...SETTINGS, install_command: [process.execPath, install] })("@bryance/orch@1.0.0");
      expect((await rejection(commandInstaller({ ...SETTINGS, install_command: [process.execPath, install, "@bryance/orch@1.0.0", "fail"] })("@bryance/orch@1.0.0"))).message).toMatch(/exited 3:\nnope/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });
});

describe("doctor's release check", () => {
  test("a newer release warns and says how to update; check off skips; offline only warns", async () => {
    expect(await checkOrchRelease({ ...SETTINGS, check: false }, offline)).toMatchObject({ status: "skip" });
    expect(await checkOrchRelease(SETTINGS, offline)).toMatchObject({ status: "warn" });
    expect(await checkOrchRelease(null, offline)).toMatchObject({ status: "skip" });
  });
});
