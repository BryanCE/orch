import * as fs from "node:fs";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import * as path from "node:path";
import { afterEach, describe, expect, test } from "bun:test";
import { binaryStatus } from "../src/daemon/server/doctor/bins.ts";
import { checkProvenanceDepth } from "../src/daemon/server/doctor/provenance-depth.ts";
import { checkUnclaimedAgents } from "../src/daemon/server/doctor/unclaimed-agents.ts";
import { checkGrantSigning } from "../src/daemon/server/doctor/grant-signing.ts";
import { chooseSigning, chooseOrchGrants } from "./helpers/signing.ts";
import { claimAgent } from "../src/store/agent-rows.ts";
import { orm } from "../src/store/connection.ts";
import { sql } from "drizzle-orm";
import { checkNotifiers, checkNotifySinks } from "../src/daemon/server/doctor/notify.ts";
import { PREREQUISITES } from "../src/shared/prerequisites.ts";
import { hostOs } from "../src/host.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { seedAgent } from "./helpers/agent.ts";
import { answering } from "./helpers/answering.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { CheckResult } from "../src/types/doctor.ts";
import type { OrchSettings } from "../src/types/settings.ts";
import type { Notifier } from "../src/types/notify.ts";

import type { OrchDir } from "../src/types/core.ts";
const directories: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-doctor-checks-");
  directories.push(directory);
  return directory;
}

/** The one check under test, asked directly. Reaching it through `runDoctor` ran every
 *  other probe — ssh, backend detection, binary scans — to read one result, which is what
 *  made these time out on a slow machine while proving nothing extra. */
function notifyResult(directory: OrchDir): CheckResult {
  return checkNotifySinks(settingsOf(directory), binaryStatus(["pi"], (name) => process.env[name]), (name) => process.env[name]);
}


/** Run `action` with PATH pinned to `value`, restoring it afterwards. A doctor
 *  check is sync or async depending on what it has to ask, and this helper only
 *  owns the environment around it. */
async function withPath<T>(value: string, action: () => T | Promise<T>): Promise<T> {
  const previous = process.env.PATH;
  process.env.PATH = value;
  try {
    return await action();
  } finally {
    if (previous === undefined) delete process.env.PATH;
    else process.env.PATH = previous;
  }
}

function writeSettings(directory: OrchDir, settings: Record<string, unknown>): void {
  writeSettingsFixture(directory, settings);
}

/** The settings a test wrote, read back the way the runner reads them. */
function settingsOf(directory: OrchDir): OrchSettings | null {
  return fileSettingsManager(directory, Date.now).currentOrNull();
}

afterEach(() => {
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("doctor provenance-depth checks", () => {
  test("finds a live agent deeper than fleet.max_depth", () => {
    const directory = tempDir();
    writeSettings(directory, { fleet: { max_depth: 1 } });
    seedAgent("root000001", { name: "root" }, directory);
    seedAgent("child00001", { name: "child", spawnedBy: "root000001" }, directory);
    seedAgent("deep000001", { name: "deep-worker", spawnedBy: "child00001" }, directory);

    const result = checkProvenanceDepth(directory, settingsOf(directory));

    expect(result.status).toBe("warn");
    expect(result.detail).toContain("deep-worker");
    expect(result.detail).not.toContain("deep000001");
    expect(result.detail).toContain("depth 2");
    expect(result.detail).toContain("fleet.max_depth (1)");
  });

  test("accepts a live agent at fleet.max_depth", () => {
    const directory = tempDir();
    writeSettings(directory, { fleet: { max_depth: 1 } });
    seedAgent("root000002", { name: "root" }, directory);
    seedAgent("child00002", { name: "child", spawnedBy: "root000002" }, directory);

    const result = checkProvenanceDepth(directory, settingsOf(directory));

    expect(result).toMatchObject({
      id: "provenance-depth",
      label: "Provenance depth",
      status: "ok",
      detail: "no agents exceed fleet.max_depth",
    });
  });
});

describe("doctor unclaimed-agent checks", () => {
  test("finds an old unclaimed live agent with its age", () => {
    const directory = tempDir();
    const now = 600_000;
    writeSettings(directory, { doctor: { unclaimed_after_ms: 120_000 } });
    seedAgent("unclaim001", { name: "stuck-worker" }, directory);
    orm(directory).run(sql`UPDATE agents SET created_at = ${now - 180_000} WHERE id = ${"unclaim001"}`);

    const result = checkUnclaimedAgents(directory, settingsOf(directory), now);

    expect(result).toMatchObject({ id: "unclaimed-agents", label: "Unclaimed agents", status: "warn" });
    expect(result.detail).toContain("stuck-worker");
    expect(result.detail).not.toContain("unclaim001");
    expect(result.detail).toContain("3 min ago");
  });

  test("ignores a claimed agent", () => {
    const directory = tempDir();
    const now = 600_000;
    writeSettings(directory, { doctor: { unclaimed_after_ms: 120_000 } });
    seedAgent("claimed001", { name: "claimed-worker" }, directory);
    orm(directory).run(sql`UPDATE agents SET created_at = ${now - 180_000} WHERE id = ${"claimed001"}`);
    expect(claimAgent(directory, "claimed001", "session-token", now - 100_000)).toEqual({ kind: "stamped" });

    const result = checkUnclaimedAgents(directory, settingsOf(directory), now);

    expect(result).toMatchObject({ status: "ok", detail: "no live agents remain unclaimed past doctor.unclaimed_after_ms" });
  });

  test("ignores a fresh unclaimed agent under the threshold", () => {
    const directory = tempDir();
    const now = 600_000;
    writeSettings(directory, { doctor: { unclaimed_after_ms: 120_000 } });
    seedAgent("fresh00001", { name: "fresh-worker" }, directory);
    orm(directory).run(sql`UPDATE agents SET created_at = ${now - 60_000} WHERE id = ${"fresh00001"}`);

    const result = checkUnclaimedAgents(directory, settingsOf(directory), now);

    expect(result).toMatchObject({ status: "ok", detail: "no live agents remain unclaimed past doctor.unclaimed_after_ms" });
  });
});

describe("doctor notification-sink checks", () => {
  test("reports no sinks as healthy", async () => {
    const directory = tempDir();
    const result = await withPath(path.join(directory, "empty-path"), () => notifyResult(directory));

    expect(result).toMatchObject({
      id: "notify-sinks",
      label: "Notification sinks",
      status: "ok",
      detail: "no notify sinks configured",
    });
  });

  test("rejects a webhook with a malformed URL", () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "webhook", url: "not a url" }] });

    expect(() => fileSettingsManager(directory, Date.now).current()).toThrow(/notify/);
  });

  test.skipIf(hostOs() !== "linux")("uses the notify-send prerequisite install command in desktop remediation", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "desktop" }] });

    const result = await withPath(path.join(directory, "empty-path"), () => checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false));
    const install = PREREQUISITES["notify-send"]!.install!.linux!;
    expect(result.status).toBe("fail");
    expect(result.detail).toContain(`fix: install notify-send (\`${install}\`)`);
  });

  test("warns for a command binary missing from PATH", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "command", command: ["missing-notify-command"] }] });

    const result = await withPath<CheckResult>(path.join(directory, "empty-path"), (): CheckResult => notifyResult(directory));
    expect(result.status).toBe("warn");
    expect(result.detail).toContain('command sink #1 binary "missing-notify-command" is not on PATH');
  });

  test("accepts a command binary present on the injected PATH", async () => {
    const directory = tempDir();
    const binDir = path.join(directory, "bin");
    fs.mkdirSync(binDir);
    // Windows resolves executables through PATHEXT, so the fixture needs a real
    // executable extension there; POSIX needs the execute bit instead.
    const bash = path.join(binDir, process.platform === "win32" ? "bash.exe" : "bash");
    fs.writeFileSync(bash, "#!/bin/sh\n");
    fs.chmodSync(bash, 0o755);
    writeSettings(directory, { notify: [{ id: "command", command: ["bash"] }] });

    const result = await withPath(binDir, () => notifyResult(directory));
    expect(result).toMatchObject({ status: "ok", detail: "1 configured sink, all deliverable" });
  });

  test("warns when a notifier omits done from its on list", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "command", command: [process.execPath], on: ["blocked", "error"] }] });

    const result = await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false);
    expect(result).toMatchObject({
      status: "warn",
      detail: 'command: effective "on" list omits "done"; fix: orch settings notify add command --only=blocked,error,done',
    });
  });

  test("does not warn when a notifier includes done in its on list", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "command", on: ["done"], command: [process.execPath] }] });

    expect(await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false)).toMatchObject({ status: "ok" });
  });

  test("names missing notifier fields in the remediation", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "webhook", url: "https://example.test/hook" }] });
    const notifier: Notifier = {
      id: "webhook",
      label: "webhook",
      metadata: { requiredConfig: [{ name: "token", label: "Token" }] },
      available: () => true,
      deliver: () => Promise.resolve(true),
    };

    const result = await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false, undefined, [notifier]);
    expect(result.status).toBe("fail");
    expect(result.detail).toContain('fix: add token = "..." to [[notify]]');
  });

  test("keeps unavailable notifier failures when done is omitted", async () => {
    const directory = tempDir();
    const missingCommand = path.join(directory, "missing-notifier-command");
    writeSettings(directory, { notify: [{ id: "command", command: [missingCommand] }] });

    const result = await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false);
    expect(result.status).toBe("fail");
    expect(result.detail).toContain(`fix: install ${missingCommand}`);
  });

  /** The plexer notifier as a stand-in that cannot deliver now: `dormant` says its program is
   *  set up and stopped, null that it is not usable at all. */
  function stoppedNotifier(dormant: string | null): Notifier {
    return { id: "herdr", label: "herdr", metadata: { requiredConfig: [] }, available: () => false, dormant: answering(() => dormant), deliver: () => Promise.resolve(false) };
  }

  test("warns for a notifier that is set up and whose program is not running now", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "herdr" }] });

    const result = await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false, undefined, [stoppedNotifier("herdr is installed and enabled, and is not running now")]);
    expect(result).toMatchObject({ status: "warn", detail: "herdr: herdr is installed and enabled, and is not running now" });
  });

  test("fails a notifier that cannot deliver and is not merely stopped", async () => {
    const directory = tempDir();
    writeSettings(directory, { notify: [{ id: "herdr" }] });

    const result = await checkNotifiers(directory, settingsOf(directory), (name) => process.env[name], false, undefined, [stoppedNotifier(null)]);
    expect(result.status).toBe("fail");
    expect(result.detail).toContain("herdr: host integration unavailable");
  });
});

describe("grant signing", () => {
  test("null settings skip the check", () => {
    expect(checkGrantSigning(tempDir(), null, (name) => process.env[name], () => ({ ...process.env }))).toMatchObject({ id: "grant-signing", status: "skip" });
  });

  test("not chosen warns that no grant can be approved", () => {
    expect(checkGrantSigning(tempDir(), SETTINGS_DEFAULTS.grants, (name) => process.env[name], () => ({ ...process.env }))).toMatchObject({ id: "grant-signing", status: "warn" });
  });

  test("off by choice and a signer set are both ok, and say which", () => {
    const off = tempDir();
    chooseOrchGrants(off);
    const offResult = checkGrantSigning(off, SETTINGS_DEFAULTS.grants, (name) => process.env[name], () => ({ ...process.env }));
    expect(offResult.status).toBe("ok");
    expect(offResult.detail).toContain("level 1, orch's own grants");
    const signed = tempDir();
    chooseSigning(signed, "tpm", { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true });
    const signedResult = checkGrantSigning(signed, SETTINGS_DEFAULTS.grants, (name) => process.env[name], () => ({ ...process.env }));
    expect(signedResult.status).toBe("ok");
    expect(signedResult.detail).toContain("tpm key signs every grant");
  });
});
