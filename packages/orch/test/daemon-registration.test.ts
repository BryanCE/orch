import { afterEach, describe, expect, test } from "bun:test";
import { spawn } from "node:child_process";
import { mkdtempSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { daemonEnv, daemonStartRefusal, readDaemonRegistration } from "../src/daemon/client/process.ts";
import { acquireDaemonRegistration, releaseDaemonRegistration } from "../src/daemon/server/ownership.ts";
import { checkDaemonPresence, checkDaemonRegistration } from "../src/daemon/server/doctor/daemon.ts";
import { endpointPaths } from "../src/daemon/client/wire.ts";
import { daemonDiscoveryFiles, daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { hostOs } from "../src/host.ts";
import { removeTempDir, tempOrchDir } from "../test/helpers/tempdir.ts";
import { writeLock } from "./helpers/lock.ts";
import { posixOnlyTest } from "./helpers/posix.ts";

import type { OrchDir } from "../src/types/core.ts";
const oldDiscovery = process.env.ORCH_DAEMON_DISCOVERY_DIR;
const roots: string[] = [];

function setup(): { orchDir: OrchDir; discovery: string } {
  const orchDir = tempOrchDir("orch-registration-store-");
  const discovery = mkdtempSync(join(tmpdir(), "orch-registration-discovery-"));
  roots.push(orchDir, discovery);
  process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
  return { orchDir, discovery };
}

afterEach(() => {
  releaseDaemonRegistration((name) => process.env[name]);
  if (oldDiscovery === undefined) delete process.env.ORCH_DAEMON_DISCOVERY_DIR;
  else process.env.ORCH_DAEMON_DISCOVERY_DIR = oldDiscovery;
  while (roots.length > 0) removeTempDir(roots.pop()!);
});

describe("machine daemon registration", () => {
  test("refuses a second start and names the live socket", () => {
    const first = setup();
    const second = tempOrchDir("orch-registration-store-");
    roots.push(second);
    expect(acquireDaemonRegistration(first.orchDir, (name) => process.env[name]).acquired).toBe(true);
    const refused = acquireDaemonRegistration(second, (name) => process.env[name]);
    expect(refused.acquired).toBe(false);
    expect(refused.registration?.socket).toBe(join(first.orchDir, "orchd.sock"));
    expect(refused.registration?.token).toBe(join(first.orchDir, "orchd.token"));
  });

  test("the refusal a second start prints names the live daemon's pid", () => {
    const first = setup();
    const second = tempOrchDir("orch-registration-store-");
    roots.push(second);
    expect(acquireDaemonRegistration(first.orchDir, (name) => process.env[name]).acquired).toBe(true);

    const refused = acquireDaemonRegistration(second, (name) => process.env[name]);
    const live = refused.registration;
    if (!live) throw new Error("a refused start must name the live daemon");

    const message = daemonStartRefusal(live);

    // One daemon per machine: the second start is told exactly which process
    // holds it, so the operator can go look at it rather than guess.
    expect(message).toContain(`pid ${process.pid}`);
    expect(message).toContain(live.socket);
    expect(message).toContain(first.orchDir);
  });

  test("doctor names both when a second daemon is live beside the registered one", async () => {
    const { orchDir } = setup();
    const registered = tempOrchDir("orch-registration-store-");
    roots.push(registered);
    expect(acquireDaemonRegistration(registered, (name) => process.env[name]).acquired).toBe(true);

    // A live process holding THIS store's lock while the machine registration
    // names another live daemon is the two-daemon state M6 forbids.
    const keepalive = join(orchDir, "keepalive.ts");
    writeFileSync(keepalive, "setTimeout(() => {}, 30_000);\n");
    const other = spawn(process.execPath, [keepalive], { stdio: "ignore" });
    if (other.pid === undefined) throw new Error("could not start a second live process");
    try {
      writeLock(orchDir, { pid: other.pid });

      const check = await checkDaemonPresence(orchDir, (name) => process.env[name]);

      expect(check.status).toBe("fail");
      expect(check.detail).toContain(`pid ${other.pid}`);
      expect(check.detail).toContain(`pid ${process.pid}`);
    } finally {
      other.kill("SIGKILL");
    }
  });

  test("evicts a registration whose process instance no longer matches", () => {
    const { orchDir, discovery } = setup();
    writeFileSync(join(discovery, "orchd.registration"), JSON.stringify({
      orchDir,
      pid: process.pid,
      startToken: "recycled-instance",
      osSide: hostOs(),
      socket: join(orchDir, "orchd.sock"),
      token: join(orchDir, "orchd.token"),
      port: join(orchDir, "orchd.port"),
    }));
    expect(acquireDaemonRegistration(orchDir, (name) => process.env[name]).acquired).toBe(true);
    expect(readDaemonRegistration((name) => process.env[name])?.pid).toBe(process.pid);
  });

  test("routes a different orch dir to its own runtime files", () => {
    const { orchDir } = setup();
    const otherDir = tempOrchDir("orch-registration-store-");
    roots.push(otherDir);
    expect(acquireDaemonRegistration(orchDir, (name) => process.env[name]).acquired).toBe(true);
    expect(endpointPaths(otherDir, (name) => process.env[name])).toEqual({
      socket: daemonRuntimeFiles(otherDir).socket,
      port: daemonRuntimeFiles(otherDir).port,
      token: daemonRuntimeFiles(otherDir).token,
    });
  });

  test("doctor distinguishes registered-but-dead from live-and-registered", () => {
    const { orchDir, discovery } = setup();
    writeFileSync(join(discovery, "orchd.registration"), JSON.stringify({
      orchDir,
      pid: process.pid,
      startToken: "recycled-instance",
      osSide: hostOs(),
      socket: join(orchDir, "orchd.sock"),
      token: join(orchDir, "orchd.token"),
      port: join(orchDir, "orchd.port"),
    }));
    expect(checkDaemonRegistration((name) => process.env[name]).detail).toContain("registered-but-dead");
    expect(acquireDaemonRegistration(orchDir, (name) => process.env[name]).acquired).toBe(true);
    expect(checkDaemonRegistration((name) => process.env[name]).detail).toContain("live-and-registered");
  });

  posixOnlyTest("the discovery directory is created with mode 0700", () => {
    const orchDir = tempOrchDir("orch-registration-store-");
    roots.push(orchDir);
    const parent = mkdtempSync(join(tmpdir(), "orch-registration-parent-"));
    roots.push(parent);
    const discovery = join(parent, "nested");
    process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
    expect(acquireDaemonRegistration(orchDir, (name) => process.env[name]).acquired).toBe(true);
    expect(statSync(discovery).mode & 0o777).toBe(0o700);
  });

  test("an empty discovery variable is unset and the runtime root is used", () => {
    const runtime = mkdtempSync(join(tmpdir(), "orch-registration-runtime-"));
    roots.push(runtime);
    const previousRuntime = process.env.XDG_RUNTIME_DIR;
    process.env.ORCH_DAEMON_DISCOVERY_DIR = "";
    process.env.XDG_RUNTIME_DIR = runtime;
    try {
      expect(daemonDiscoveryFiles((name) => process.env[name]).registration).toBe(join(runtime, "orchd.registration"));
    } finally {
      if (previousRuntime === undefined) delete process.env.XDG_RUNTIME_DIR;
      else process.env.XDG_RUNTIME_DIR = previousRuntime;
    }
  });
});

describe("the environment orchd starts with", () => {
  test("drops a package runner's node_modules/.bin folders from PATH and keeps the rest", () => {
    const env = daemonEnv({ PATH: ["/repo/node_modules/.bin", "/repo/packages/orch/node_modules/.bin/", "/home/u/.bun/bin", "/usr/bin"].join(delimiter), HOME: "/home/u" });
    expect(env).toEqual({ PATH: ["/home/u/.bun/bin", "/usr/bin"].join(delimiter), HOME: "/home/u" });
  });
});
