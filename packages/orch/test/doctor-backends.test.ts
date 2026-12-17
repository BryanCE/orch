import * as fs from "node:fs";
import * as path from "node:path";
import { afterEach, describe, expect, test } from "bun:test";
import { backendCapabilitiesVerdict, describeBackendEnvironments } from "../src/daemon/server/doctor/backends.ts";
import { checkMalformedPresenceRecords } from "../src/daemon/server/doctor/presence.ts";
import { PRESENCE_SCHEMA } from "../src/presence/schema.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { DoctorBackendReport } from "../src/types/doctor.ts";
import type { OrchDir } from "../src/types/core.ts";

/** One backend's probe result. Injected so the verdict is provable without the
 *  suite happening to run inside a herdr or tmux session. */
function report(id: string, detected: boolean, insideSession: boolean): DoctorBackendReport {
  return { id, detected, insideSession, space: null, roles: ["placementInventory"] };
}

const directories: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-doctor-backends-");
  directories.push(directory);
  return directory;
}

afterEach(() => {
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("doctor backend and presence checks", () => {
  test("reports every registered backend and composed roles", async () => {
    const result = await describeBackendEnvironments((name) => process.env[name]);
    expect(result.backends?.map((backend) => backend.id)).toEqual(["herdr", "headless", "tmux", "orca", "held"]);
    for (const backend of result.backends ?? []) {
      expect(typeof backend.detected).toBe("boolean");
      expect(typeof backend.insideSession).toBe("boolean");
      expect(Array.isArray(backend.roles)).toBe(true);
    }
  });

  // The observed real-world install: herdr is the active pane backend, headless and
  // tmux are also enabled, and tmux is not inside a session because you cannot be
  // inside a herdr session and a tmux session at once. Requiring insideSession of
  // every backend made this permanently unsatisfiable.
  test("passes with herdr active while an enabled tmux sits outside a session", () => {
    const result = backendCapabilitiesVerdict([
      report("herdr", true, true),
      report("headless", true, true),
      report("tmux", true, false),
    ]);

    expect(result.status).toBe("ok");
  });

  test("marks the active backend and renders one backend per line", () => {
    const result = backendCapabilitiesVerdict([
      report("herdr", true, true),
      report("headless", true, true),
      report("tmux", true, false),
    ]);

    expect(result.detail).toContain("herdr (active)");
    expect(result.detail.split("\n")).toHaveLength(3);
    expect(result.detail).not.toContain("\\n");
  });

  // 11.3: an available session-scoped active backend outside its session reflects
  // where the command ran, not a broken install — WARN naming the fix, never FAIL.
  test("warns (not fails) when the available active backend is outside a live session", () => {
    const result = backendCapabilitiesVerdict([
      report("herdr", true, false),
      report("headless", true, true),
    ], "herdr");

    expect(result.status).toBe("warn");
    expect(result.detail).toContain("active backend herdr is not inside a live session");
    expect(result.detail).toContain("open a herdr workspace and re-run");
  });

  test("fails when any enabled backend is unavailable, active or not", () => {
    const result = backendCapabilitiesVerdict([
      report("herdr", true, true),
      report("tmux", false, false),
    ]);

    expect(result.status).toBe("fail");
    expect(result.detail).toContain("unavailable: tmux");
  });

  test("honours the configured default over the probe order", () => {
    const result = backendCapabilitiesVerdict([
      report("herdr", true, true),
      report("headless", true, true),
    ], "headless");

    expect(result.detail).toContain("headless (active)");
    expect(result.status).toBe("ok");
  });

  test("reports only records missing the current schema stamp", () => {
    const directory = tempDir();
    const previous = process.env.ORCH_DIR;
    process.env.ORCH_DIR = directory;
    try {
      const agents = path.join(directory, "agents");
      // A presence directory is named by the agent's minted id and nothing else
      // so a well-formed record is one whose NAME is that id.
      fs.mkdirSync(path.join(agents, "goodrec001"), { recursive: true });
      fs.writeFileSync(path.join(agents, "goodrec001", "status.json"), JSON.stringify({ schema: PRESENCE_SCHEMA }));
      fs.mkdirSync(path.join(agents, "wD-p1"), { recursive: true });
      fs.writeFileSync(path.join(agents, "wD-p1", "status.json"), JSON.stringify({}));

      const result = checkMalformedPresenceRecords(directory);
      expect(result.status).toBe("fail");
      const ignored = result.ignoredRecords ?? [];
      expect(ignored).toHaveLength(1);
      expect(ignored[0]?.path).toBe(path.join(agents, "wD-p1"));
      expect(typeof ignored[0]?.reason).toBe("string");
    } finally {
      if (previous === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previous;
    }
  });
});
