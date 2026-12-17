import { afterEach, describe, expect, test } from "bun:test";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { readLock, writeLock } from "./helpers/lock.ts";
import type { OrchDir } from "../src/types/core.ts";
import {
  clearDaemonRuntime,
  computeCodeHash,
  daemonize,
  provenDaemonPid,
  runForeground,
  readDaemonCode,
  readDaemonLock,
} from "../src/daemon/client/process";
import { acquireDaemonLock, acquireDaemonRegistration, releaseDaemonLock, releaseDaemonRegistration, reexecSelf } from "../src/daemon/server/ownership.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const tempDirs: OrchDir[] = [];

function makeOrchDir(): OrchDir {
  const dir = tempOrchDir("orch-daemon-");
  tempDirs.push(dir);
  return dir;
}

afterEach(() => {
  while (tempDirs.length > 0) removeTempDir(tempDirs.pop()!);
});

describe("daemon lifecycle", () => {
  test("acquires once and refuses a second live owner", () => {
    const orchDir = makeOrchDir();

    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => false)).toBe(true);
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => false)).toBe(false);

    const lock = readLock(orchDir);
    expect(lock.pid).toBe(process.pid);
    expect(lock.codeHash).toBe(computeCodeHash(lock.entrypoint));
    expect(typeof lock.startToken).toBe("string");
    releaseDaemonLock(orchDir);
  });

  test("reclaims a dead lock only when its socket does not answer", () => {
    const orchDir = makeOrchDir();
    writeLock(orchDir, { pid: 999999999 });

    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT)).toBe(true);
    releaseDaemonLock(orchDir);

    writeLock(orchDir, { pid: 999999999 });
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => true)).toBe(false);
  });

  test("reclaims an unreadable lock, which a crash truncated and no daemon owns", () => {
    const orchDir = makeOrchDir();
    for (const unreadable of ["", "not json", JSON.stringify({ pid: 1 })]) {
      writeFileSync(join(orchDir, "orchd.lock"), unreadable);
      expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => false)).toBe(true);
      releaseDaemonLock(orchDir);
    }
  });

  test("refuses an unreadable lock while the socket still answers", () => {
    const orchDir = makeOrchDir();
    writeFileSync(join(orchDir, "orchd.lock"), "");
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => true)).toBe(false);
  });

  test("clears the lock, socket and port a departed daemon owned, keeping the log", () => {
    const orchDir = makeOrchDir();
    for (const name of ["orchd.lock", "orchd.sock", "orchd.port", "orch.log"]) {
      writeFileSync(join(orchDir, name), "x");
    }

    expect(clearDaemonRuntime(orchDir).length).toBe(3);
    for (const gone of ["orchd.lock", "orchd.sock", "orchd.port"]) {
      expect(existsSync(join(orchDir, gone))).toBe(false);
    }
    expect(existsSync(join(orchDir, "orch.log"))).toBe(true);
    expect(clearDaemonRuntime(orchDir)).toEqual([]);
  });

  test("refuses a stale lock when the socket probe cannot answer", () => {
    const orchDir = makeOrchDir();
    writeLock(orchDir, { pid: 0 });
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => { /* noop before throwing */ throw new Error("probe failed"); })).toBe(false);
    releaseDaemonLock(orchDir);
  });

  test("retries if a stale lock disappears during reclaim", () => {
    const orchDir = makeOrchDir();
    writeLock(orchDir, { pid: 999999999 });
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, (socket) => {
      rmSync(join(orchDir, "orchd.lock"));
      expect(socket).toBe(join(orchDir, "orchd.sock"));
      return false;
    })).toBe(true);
    releaseDaemonLock(orchDir);
  });

  test("daemonizes to an explicit orch dir and supports attached foreground mode", async () => {
    const orchDir = makeOrchDir();
    const oldOrchDir = process.env.ORCH_DIR;
    delete process.env.ORCH_DIR;
    try {
      const detachedPid = daemonize(orchDir, process.execPath, () => ({ ...process.env }), ["-e", "process.stdout.write('daemon-test')"]);
      expect(detachedPid).toBeGreaterThan(0);
      expect(readFileSync(join(orchDir, "orch.log"), "utf8")).toBeDefined();
      // Foreground mode resolves only once the child is gone, and reports its code.
      expect(await runForeground(process.execPath, () => ({ ...process.env }), ["-e", ""])).toBe(0);
      expect(await runForeground(process.execPath, () => ({ ...process.env }), ["-e", "process.exit(3)"])).toBe(3);
      expect(await runForeground(join(import.meta.dir, "../src/daemon/client/process.ts"), () => ({ ...process.env }))).toBe(0);
    } finally {
      if (oldOrchDir === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = oldOrchDir;
    }
  });

  test("reexecs with the current argv and hands over the lock", () => {
    const orchDir = makeOrchDir();
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => false)).toBe(true);
    const exit = Object.getOwnPropertyDescriptor(process, "exit");
    const oldOrchDir = process.env.ORCH_DIR;
    const oldArgv = [...process.argv];
    process.env.ORCH_DIR = orchDir;
    // Reexec the current runtime with an empty inline script, not a Unix-only helper.
    process.argv.splice(0, process.argv.length, process.execPath, "-e", "");
    Object.defineProperty(process, "exit", {
      value: (code?: number) => { throw new Error(`exit:${code ?? 0}`); },
      configurable: true,
    });
    try {
      expect(() => reexecSelf(orchDir, process.env, (name) => process.env[name])).toThrow("exit:0");
      expect(() => readFileSync(join(orchDir, "orchd.lock"))).toThrow();
    } finally {
      process.argv.splice(0, process.argv.length, ...oldArgv);
      if (exit) Object.defineProperty(process, "exit", exit);
      if (oldOrchDir === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = oldOrchDir;
    }
  });

  test("a lock whose orchd file is gone is an error that names the file and the fix", () => {
    const orchDir = makeOrchDir();
    const removed = join(orchDir, "removed-orchd.js");
    writeLock(orchDir, { entrypoint: removed });
    expect(() => readDaemonCode(orchDir)).toThrow(`orchd (pid ${process.pid}) runs ${removed}, which is gone; fix: orch daemon reload`);
  });

  test("rejects a recycled pid identity", () => {
    const orchDir = makeOrchDir();
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT)).toBe(true);
    writeLock(orchDir, { ...readLock(orchDir), startToken: "not-the-current-process" });

    expect(readDaemonLock(orchDir)).toBeNull();
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT, () => false)).toBe(true);
    releaseDaemonLock(orchDir);
  });

  test("foreign machine registration cannot be signalled for another store", () => {
    const target = makeOrchDir();
    const foreign = makeOrchDir();
    const discovery = makeOrchDir();
    const previous = process.env.ORCH_DAEMON_DISCOVERY_DIR;
    process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
    try {
      expect(acquireDaemonRegistration(foreign, (name) => process.env[name]).acquired).toBe(true);
      expect(provenDaemonPid(target, (name) => process.env[name])).toBeUndefined();
    } finally {
      releaseDaemonRegistration((name) => process.env[name]);
      if (previous === undefined) delete process.env.ORCH_DAEMON_DISCOVERY_DIR;
      else process.env.ORCH_DAEMON_DISCOVERY_DIR = previous;
    }
  });

  test("only a provable lock owner may be signalled", () => {
    const orchDir = makeOrchDir();
    expect(acquireDaemonLock(orchDir, new Date(), TEST_BOOT)).toBe(true);

    // This process really did take the lock, so it is signallable.
    expect(provenDaemonPid(orchDir, (name) => process.env[name])).toBe(process.pid);

    // A live pid with no identity token is a stranger the OS may have handed
    // the number to — exactly the lock that made orch SIGTERM its own caller.
    writeLock(orchDir);
    expect(provenDaemonPid(orchDir, (name) => process.env[name])).toBeUndefined();

    // So is a live pid whose token belongs to a different instance.
    writeLock(orchDir, { startToken: "someone-else" });
    expect(provenDaemonPid(orchDir, (name) => process.env[name])).toBeUndefined();
    releaseDaemonLock(orchDir);
  });

  test("hash is stable and changes when entrypoint content changes", () => {
    const orchDir = makeOrchDir();
    const entrypoint = join(orchDir, "entry.ts");
    writeFileSync(entrypoint, "export const value = 1;\n");
    const first = computeCodeHash(entrypoint);

    expect(computeCodeHash(entrypoint)).toBe(first);
    writeFileSync(entrypoint, "export const value = 2;\n");
    expect(computeCodeHash(entrypoint)).not.toBe(first);
  });
});
