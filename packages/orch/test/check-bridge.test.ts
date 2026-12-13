import { describe, expect, test } from "bun:test";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { readFileSync } from "node:fs";
import { sourceFilesUnder } from "./helpers/sources.ts";
import { join } from "node:path";
import {
  ACP_METHOD_NAMES,
  checkAcpScopeLine,
  CORE_SCOPE_ALLOWLIST,
  IDENTITY_CONSTRUCTION_ALLOWLIST,
  checkCommandsParserLine,
  checkIdentityConstructionLine,
  checkCoreScopeLine,
  checkDispatcherCallLine,
  checkCompositionRootLine,
  checkPackageImportLine,
  checkSpawnerReplyFallbackLine,
  checkLeaseProvenanceLine,
  checkEnvironmentCapabilityLine,
  checkLaunchEnvLine,
  checkIntegrationNameLine,
  checkStateFileLine,
  checkFsWatchLine,
  checkCargoTargetLine,
  ENVIRONMENT_ROLE_NAMES,
  bundleEntries,
  findStoreImportChains,
  findModImportBreaches,
} from "../scripts/check-bridge.ts";

// The static-enforcement rules added for group 10 of fix-audit-findings.
// check-bridge.ts guards its own scan behind `import.meta.main`, so importing it
// here runs no filesystem scan — each rule is exercised as a pure line check.
// Violation fixtures are inline strings; the "clean tree passes" half reads the
// real load-bearing files (the web server, the dispatcher) and asserts the rules
// stay silent on them.

const repoRoot = join(import.meta.dir, "..");
const monorepoRoot = join(import.meta.dir, "..", "..", "..");

function fixtureReader(files: ReadonlyMap<string, string>): (file: string) => string | undefined {
  return (file) => files.get(file.replace(/\\/g, "/"));
}

describe("ACP wire code stays in src/acp/", () => {
  test("rejects an SDK import under src/control/", () => {
    expect(checkAcpScopeLine('import { client } from "@agentclientprotocol/sdk";', "src/control/acp.ts")).toContain("src/acp/");
  });

  test("rejects a wire method under src/adapters/", () => {
    expect(checkAcpScopeLine('const method = "session/prompt";', "src/adapters/example.ts")).toContain("src/acp/");
  });

  test("allows both files under src/acp/", () => {
    expect(checkAcpScopeLine('import { client } from "@agentclientprotocol/sdk";', "src/acp/client.ts")).toBeUndefined();
    expect(checkAcpScopeLine('const method = "session/prompt";', "src/acp/method.ts")).toBeUndefined();
  });

  test("rejects every wire method in nested extensions with each quote style", () => {
    for (const method of ACP_METHOD_NAMES) {
      for (const quote of ['"', "'", "`"]) {
        expect(checkAcpScopeLine(`const method = ${quote}${method}${quote};`, "extensions/pi/nested/acp.ts")).toContain("src/acp/");
      }
    }
  });

  test("normalizes paths and leaves other scopes and method names alone", () => {
    expect(checkAcpScopeLine('const method = "session/prompt";', "src\\acp\\method.ts")).toBeUndefined();
    expect(checkAcpScopeLine('const method = "session/prompt";', "test/fixture.ts")).toBeUndefined();
    expect(checkAcpScopeLine('const method = "session/prompting";', "src/control/method.ts")).toBeUndefined();
  });
});

describe("mods have no Node API", () => {
  const entry = "extensions/claude/mod.ts";
  function breaches(source: string, middle = 'import "orch/core/util.ts";') {
    return findModImportBreaches(entry, fixtureReader(new Map([
      [join(repoRoot, entry).replace(/\\/g, "/"), source],
      [join(repoRoot, "extensions/claude/middle.ts").replace(/\\/g, "/"), middle],
      [join(repoRoot, "src/util.ts").replace(/\\/g, "/"), 'import "node:fs";'],
      [join(repoRoot, "src/clean.ts").replace(/\\/g, "/"), "export const value = 1;"],
    ])));
  }

  test("allows a clean relative and alias graph", () => {
    expect(breaches('import "./middle.ts";', 'import "orch/core/clean.ts";')).toEqual([]);
  });

  test("names a Node module two files deep", () => {
    expect(breaches('import "./middle.ts";')).toEqual([
      `${entry} reaches node:fs through src/util.ts: a mod has no Node API`,
    ]);
  });

  test("skips whole and named type-only imports", () => {
    for (const source of ['import type { Value } from "./middle.ts";', 'import { type Value, type Other } from "./middle.ts";']) {
      expect(breaches(source)).toEqual([]);
    }
  });

  test("allows an unresolved package import", () => {
    expect(breaches('import "some-package";')).toEqual([]);
  });

  test("rejects a bare Node builtin import", () => {
    expect(breaches('import "fs";')).toEqual([
      `${entry} reaches fs through ${entry}: a mod has no Node API`,
    ]);
  });

  test("allows the mod to read launch env through Claude", () => {
    expect(checkLaunchEnvLine(`$.env.get("${LAUNCH_ENV}")`, entry)).toBeUndefined();
  });
});

describe("harness bundles do not reach the store", () => {
  const packagePath = (path: string) => join(repoRoot, path).replace(/\\/g, "/");

  test("clean entry has no store chain", () => {
    const files = new Map([[packagePath("extensions/clean/index.ts"), 'import { rpcCall } from "orch/core/daemon/client/rpc.ts";']]);
    expect(findStoreImportChains("extensions/clean/index.ts", fixtureReader(files))).toEqual([]);
  });

  test("finds direct and transitive store imports with full chains", () => {
    const entry = packagePath("extensions/fake/index.ts");
    const store = packagePath("src/store/connection.ts");
    expect(findStoreImportChains("extensions/fake/index.ts", fixtureReader(new Map([[entry, 'import "../../src/store/connection.ts";'], [store, ""]])))).toEqual([
      ["extensions/fake/index.ts", "src/store/connection.ts"],
    ]);
    const middle = packagePath("extensions/fake/middle.ts");
    expect(findStoreImportChains("extensions/fake/index.ts", fixtureReader(new Map([
      [entry, 'import "./middle.ts";'], [middle, 'import "orch/core/store/connection.ts";'], [store, ""],
    ])))).toEqual([["extensions/fake/index.ts", "extensions/fake/middle.ts", "src/store/connection.ts"]]);
  });

  test("ignores import type", () => {
    const entry = packagePath("extensions/fake/index.ts");
    expect(findStoreImportChains("extensions/fake/index.ts", fixtureReader(new Map([
      [entry, 'import type { Store } from "../../src/store/types.ts";'],
      [packagePath("src/store/types.ts"), ""],
    ])))).toEqual([]);
  });

  test("parses only bun build entries from build scripts", () => {
    expect(bundleEntries({
      "build:one": "bun build extensions/pi/index.ts --outfile dist/a.js",
      "build:two": "bun build src/daemon/server/orchd.ts --outfile dist/b.js",
      test: "bun test",
    })).toEqual(["extensions/pi/index.ts", "src/daemon/server/orchd.ts"]);
  });
});

describe("presence filenames stay limited to the live protocol", () => {
  test("inbox.jsonl is no longer a presence-filename breach", () => {
    expect(checkCoreScopeLine('const file = "inbox.jsonl";', "src/commands/control.ts")).toBeUndefined();
  });

  test("status.json is a state-file breach", () => {
    expect(checkCoreScopeLine('const file = "status.json";', "src/commands/control.ts")).toContain("state travels over the socket");
  });
});

describe("Rule 18 forbids state files and fs.watch outside their sanctioned sites", () => {
  test("status.json is forbidden under src but allowed outside the scanned scopes", () => {
    expect(checkStateFileLine('const file = "status.json";', "src/presence/schema.ts")).toContain("state travels over the socket");
    expect(checkStateFileLine('const file = "status.json";', "packages/web/src/status.ts")).toBeUndefined();
  });

  test("fs.watch is forbidden outside src/settings/watch.ts", () => {
    expect(checkFsWatchLine("filesystem.watch(directory);", "src/daemon/server/events.ts")).toContain("fs.watch is banned");
    expect(checkFsWatchLine('import { watch } from "node:fs";', "src/daemon/server/events.ts")).toContain("fs.watch is banned");
    expect(checkFsWatchLine('import { watch } from "node:fs";', "src/settings/watch.ts")).toBeUndefined();
  });

  test("a cargo target path is cargo's to name", () => {
    expect(checkCargoTargetLine('join(crate, "target", "debug", "garm")')).toContain("cargoTargetDir()");
    expect(checkCargoTargetLine('const binary = `${crate}/target/release/garm`;')).toContain("cargoTargetDir()");
    expect(checkCargoTargetLine('stdoutOf("rustup", ["target", "list", "--installed"])')).toBeUndefined();
    expect(checkCargoTargetLine("join(cargoTargetDir(), \"debug\", \"garm\")")).toBeUndefined();
  });
});

function readRepoLines(relPath: string): string[] {
  return readFileSync(join(repoRoot, relPath), "utf8").split(/\r?\n/);
}

function readWebRepoLines(relPath: string): string[] {
  return readFileSync(join(monorepoRoot, relPath), "utf8").split(/\r?\n/);
}

describe("10.1 packages must not import concrete backends/adapters (checkPackageImportLine)", () => {
  test("flags a concrete backend implementation import", () => {
    const line = 'import { createHerdrCli } from "../../../../src/backends/herdr/cli.ts";';
    expect(checkPackageImportLine(line)).toContain("concrete backend");
  });

  test("flags a concrete agent adapter import", () => {
    const line = 'import { piAdapter } from "../../../../src/adapters/pi.ts";';
    expect(checkPackageImportLine(line)).toContain("concrete agent adapter");
  });

  test("allows the registry / port / store / settings seams", () => {
    const allowed = [
      'import { resolveBackend } from "../../../../src/backends/registry.ts";',
      'import { resolveAdapter } from "../../../../src/adapters/registry.ts";',
      'import type { Backend } from "../../../../src/backends/backend.ts";',
      'import { loadPresence } from "../../../../src/presence/store.ts";',
      'import { loadSettingsOrNull } from "../../../../src/settings/read.ts";',
      'import { rpcCall } from "../../../../src/daemon/client/rpc.ts";',
    ];
    for (const line of allowed) expect(checkPackageImportLine(line)).toBeUndefined();
  });

  test("passes the clean tree: no line of the real web server is flagged", () => {
    for (const line of readWebRepoLines("packages/web/src/server/orch.ts")) {
      expect(checkPackageImportLine(line)).toBeUndefined();
    }
  });
});

describe("composition happens only at roots (checkCompositionRootLine)", () => {
  test("flags ORCH_DIR reads outside src/orch-dir.ts", () => {
    expect(checkCompositionRootLine("const dir = process.env.ORCH_DIR;", "src/commands/control.ts")).toContain("src/orch-dir.ts");
  });

  test("flags createServices calls in a harness extension", () => {
    for (const relPath of ["extensions/pi/index.ts", "extensions/omp/index.ts"]) {
      expect(checkCompositionRootLine("const services = createServices();", relPath)).toContain("composition root");
    }
  });

  test("flags createServices calls outside the three roots", () => {
    expect(checkCompositionRootLine("const services = createServices();", "src/commands/control.ts")).toContain("composition root");
  });

  test("flags imports of removed global composition exports", () => {
    for (const name of ["loadSettings", "loadSettingsOrNull", "settingsLogLevel", "commandLogger", "orchDir"]) {
      expect(checkCompositionRootLine(`import { ${name} } from "../legacy.ts";`, "src/commands/control.ts")).toContain("legacy");
    }
  });

  test("allows createServices calls in each composition root", () => {
    for (const relPath of [
      "src/commands/index.ts",
      "src/commands/setup.ts",
      "src/daemon/server/orchd.ts",
      "scripts/retire-daemon.ts",
      "scripts/db/migrate.ts",
    ]) {
      expect(checkCompositionRootLine("const services = createServices();", relPath)).toBeUndefined();
    }
  });

  test("allows the ORCH_DIR read in src/orch-dir.ts and the declaration in src/services.ts", () => {
    expect(checkCompositionRootLine("const dir = process.env.ORCH_DIR;", "src/orch-dir.ts")).toBeUndefined();
    expect(checkCompositionRootLine("export function createServices(options: ServicesOptions = {}) {", "src/services.ts")).toBeUndefined();
  });
});

describe("10.2 adapter control strategies are dispatcher-only (checkDispatcherCallLine)", () => {
  test("flags .message / .answer / .setModel called from a command", () => {
    const relPath = "src/commands/control.ts";
    expect(checkDispatcherCallLine("  await adapter.message({ key, text });", relPath)).toContain(".message/.answer/.setModel");
    expect(checkDispatcherCallLine("  adapter.answer({ key, text });", relPath)).toContain(".message/.answer/.setModel");
    expect(checkDispatcherCallLine("  return adapter.setModel({ key, model });", relPath)).toContain(".message/.answer/.setModel");
  });

  test("allows the dispatcher itself and the adapter implementations", () => {
    const call = "  const command = adapter.message({ key: target, text });";
    expect(checkDispatcherCallLine(call, "src/control/dispatch.ts")).toBeUndefined();
    expect(checkDispatcherCallLine(call, "src/adapters/pi.ts")).toBeUndefined();
  });

  test("allows the shared harness model port outside the adapter dispatcher", () => {
    expect(checkDispatcherCallLine("  await harness.setModel(model);", "src/agent/model-control.ts")).toBeUndefined();
  });

  test("passes the clean tree: every .message/.answer/.setModel call lives in dispatch.ts", () => {
    for (const line of readRepoLines("src/control/dispatch.ts")) {
      expect(checkDispatcherCallLine(line, "src/control/dispatch.ts")).toBeUndefined();
    }
  });
});

describe("worktree providers are reached through their registry (checkCoreScopeLine)", () => {
  test("core importing a concrete provider fails, the registry passes", () => {
    expect(checkCoreScopeLine('import { worktrunkWorktrees } from "../worktrees/worktrunk.ts";', "src/commands/review.ts")).toContain("worktree provider");
    expect(checkCoreScopeLine('import { gitWorktrees } from "../worktrees/git.ts";', "src/commands/review.ts")).toContain("worktree provider");
    expect(checkCoreScopeLine('import { worktreeProvider } from "../worktrees/registry.ts";', "src/commands/review.ts")).toBeUndefined();
  });
});

describe("10.4 string-form identity branches are forbidden in core (checkCoreScopeLine)", () => {
  const relPath = "src/commands/somewhere.ts";

  test("flags === / !== against a quoted provider or backend id", () => {
    expect(checkCoreScopeLine('  if (adapterId === "pi") return piFast();', relPath)).toContain("identity branch");
    expect(checkCoreScopeLine('  if ("headless" !== backendId) tile();', relPath)).toContain("identity branch");
    expect(checkCoreScopeLine('  if (backendId === "herdr") reachable();', relPath)).toContain("identity branch");
  });

  test("flags ?? and || default-provider fallbacks", () => {
    expect(checkCoreScopeLine('  const adapter = resolveAdapter(id ?? "pi");', relPath)).toContain("identity branch");
    expect(checkCoreScopeLine('  const adapter = resolveAdapter(id || "claude");', relPath)).toContain("identity branch");
  });

  test("allows a benign line with none of those shapes", () => {
    expect(checkCoreScopeLine("  const adapter = resolveAdapter(spawned.adapter);", relPath)).toBeUndefined();
  });

  test("the setup smoke test holds no exemption: the branch was deleted, not blessed", () => {
    // The shape the smoke test used to carry. It IS still a violation — the rule did not
    // soften — but setup.ts no longer contains it, so nothing exempts it any more (Rule 11:
    // branch on declared capabilities, never on an environment id).
    const formerlyExemptLine =
      'const key = after.find((view) => !before.has(view.id) && view.environment.plexer === "headless")?.id;';
    expect(checkCoreScopeLine(formerlyExemptLine, "src/commands/setup.ts")).toContain("identity branch");
    expect(CORE_SCOPE_ALLOWLIST.get("src/commands/setup.ts")).toBeUndefined();
    expect(CORE_SCOPE_ALLOWLIST.size).toBe(0);
  });

  test("passes the clean tree: setup.ts has no identity-branch line, exempted or otherwise", () => {
    const unexempted: string[] = [];
    for (const line of readRepoLines("src/commands/setup.ts")) {
      const reason = checkCoreScopeLine(line, "src/commands/setup.ts");
      if (reason?.includes("identity branch")) unexempted.push(line.trim());
    }
    expect(unexempted).toEqual([]);
  });
});

describe("10.4 spawner reply addresses cannot fall back to owner tokens (checkSpawnerReplyFallbackLine)", () => {
  test("flags spawner key and spawnerIdentity key owner-token fallbacks", () => {
    expect(checkSpawnerReplyFallbackLine("  spawnedBy: spawner.key ?? callerOwnerToken(),")).toContain("owner token");
    expect(checkSpawnerReplyFallbackLine("  return spawnerIdentity().key || ORCH_OWNER;")).toContain("owner token");
  });

  test("allows a benign line", () => {
    expect(checkSpawnerReplyFallbackLine("  spawnedBy: spawner.key ?? undefined;")).toBeUndefined();
  });

  test("passes the clean tree: reply addresses never use owner-token fallbacks", () => {
    for (const relPath of ["src/commands/control.ts", "src/commands/target.ts", "src/commands/spawn/index.ts", "src/commands/events.ts"]) {
      for (const line of readRepoLines(relPath)) expect(checkSpawnerReplyFallbackLine(line)).toBeUndefined();
    }
  });
});

describe("10.5 identity construction is issuer-only (checkIdentityConstructionLine)", () => {
  const relPath = "src/commands/somewhere.ts";

  test("flags object literals that synthesize an identity", () => {
    expect(checkIdentityConstructionLine(
      '  return serializeIdentity({ backend: id.backend, workspace: id.workspace, id: "operator" });',
      relPath,
    )).toContain("identity issuer");
  });

  test("flags concatenated and template identity keys", () => {
    expect(checkIdentityConstructionLine('  const key = backend + "~" + workspace + "~" + id;', relPath)).toContain("identity issuer");
    expect(checkIdentityConstructionLine("  const key = `${backend}~${workspace}~${id}`;", relPath)).toContain("identity issuer");
  });

  test("allows a fresh spawn mint and the issuer modules", () => {
    expect(checkIdentityConstructionLine(
      "  const key = serializeIdentity({ backend: backend.id, workspace, id: mintAgentId() });",
      relPath,
    )).toBeUndefined();
    expect(checkIdentityConstructionLine(
      "  const key = serializeIdentity({ backend, workspace, id: \"operator\" });",
      "src/shared/agent-id.ts",
    )).toBeUndefined();
    expect(checkIdentityConstructionLine(
      "  const key = `${backend}~${workspace}~${id}`;",
      "src/daemon/client/registration.ts",
    )).toBeUndefined();
    expect(checkIdentityConstructionLine("  return serializeIdentity(identity);", relPath)).toBeUndefined();
  });

  // selfActor() is deleted, so its exemption is too. The rule
  // now applies with no holes; a future exemption must be argued for, not inherited.
  test("no file is exempt from the identity-construction rule", () => {
    expect(IDENTITY_CONSTRUCTION_ALLOWLIST.size).toBe(0);
  });

  test("passes the clean tree: every identity construction is allowed or registered", () => {
    const unregistered: string[] = [];
    for (const file of ["src/shared/lookup.ts", "src/entities/space.ts", "src/entities/inventory.ts", "src/entities/resolve.ts", "src/commands/spawn/index.ts", "src/daemon/client/registration.ts", "src/shared/agent-id.ts"]) {
      const allowed = IDENTITY_CONSTRUCTION_ALLOWLIST.get(file) ?? new Set<string>();
      for (const line of readRepoLines(file)) {
        if (allowed.has(line.trim())) continue;
        const reason = checkIdentityConstructionLine(line, file);
        if (reason) unregistered.push(`${file}: ${line.trim()}`);
      }
    }
    expect(unregistered).toEqual([]);
  });
});

describe("10.6 per-harness session parser banned from commands (checkCommandsParserLine)", () => {
  test("flags a parseSession import or call", () => {
    expect(checkCommandsParserLine('import { parseSession } from "../session.ts";')).toContain("parseSession");
    expect(checkCommandsParserLine("  const data = parseSession(sessionPath);")).toContain("parseSession");
  });

  test("allows the port-based read", () => {
    expect(checkCommandsParserLine("  const view = adapter.readSessionView({ sessionPath });")).toBeUndefined();
  });

  test("passes the clean tree: no command imports parseSession", () => {
    for (const line of readRepoLines("src/commands/results.ts")) {
      expect(checkCommandsParserLine(line)).toBeUndefined();
    }
  });
});

describe("10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine)", () => {
  // E13 deleted the capability bag and every optional port method. The rule's
  // allow-list still named them, so `if (backend.capabilities…)` and
  // `if (adapter.createWorkspace)` — the exact shapes E13 forbids — were exempt
  // from the check that exists to forbid them. Rule 8: one current shape, and a
  // name that no longer exists on either port is not a role.
  test("a deleted capability bag or optional method is not exempt", () => {
    // `backend.capabilities.panes` is not asserted here: it is a property CHAIN,
    // which this rule deliberately leaves alone, and tsc already rejects it now
    // that `capabilities` is gone from the port. The three below are true
    // presence checks on names E13 deleted, and they must trip.
    expect(checkEnvironmentCapabilityLine("  if (adapter.createWorkspace) return adapter.createWorkspace(name);", "src/commands/space.ts")).toContain("method-presence");
    expect(checkEnvironmentCapabilityLine("  if (backend.handleFor) return backend.handleFor(key);", "src/control/dispatch.ts")).toContain("method-presence");
    expect(checkEnvironmentCapabilityLine("  if (backend.pruneLogs) return backend.pruneLogs(cutoff);", "src/daemon/server/retention.ts")).toContain("method-presence");
  });

  // A hand-kept list beside the ports is a second list to forget, in both
  // directions: a role added to a port is not exempt and trips the rule, and a
  // role DELETED from a port keeps its exemption forever. The list is derived
  // from the port declarations, so both directions fix themselves.
  test("the exempted names are the roles the ports actually declare", () => {
    for (const deleted of ["capabilities", "createWorkspace", "currentIdentity", "handleFor", "pruneLogs", "workspaces", "focusWorkspace"]) {
      expect(ENVIRONMENT_ROLE_NAMES).not.toContain(deleted);
    }
    for (const composed of ["placementInventory", "agentInput", "spaceHome", "identity", "handleLookup", "logPruning", "bridge", "modelControl", "thinking"]) {
      expect(ENVIRONMENT_ROLE_NAMES).toContain(composed);
    }
  });

  // Plain nullable DATA on the port is not a capability. Exempting it would let
  // `if (backend.placementCount)` pass as a capability read.
  test("nullable data on the port is not exempted as a role", () => {
    expect(ENVIRONMENT_ROLE_NAMES).not.toContain("placementCount");
    expect(ENVIRONMENT_ROLE_NAMES).not.toContain("sessionPath");
    expect(checkEnvironmentCapabilityLine("  if (backend.placementCount) return countPanes();", "src/commands/panes.ts")).toContain("method-presence");
  });

  test("flags plexer and harness identity branches", () => {
    expect(checkEnvironmentCapabilityLine('  if (plexer === "herdr") return focus();', "src/commands/panes.ts")).toContain("environment identity");
    expect(checkEnvironmentCapabilityLine('  if (adapter.id === "pi") return run();', "src/commands/spawn.ts")).toContain("environment identity");
    expect(checkEnvironmentCapabilityLine('  if (key.startsWith("headless~")) return runHeadless();', "src/commands/spawn.ts")).toContain("environment identity");
    expect(checkEnvironmentCapabilityLine('  switch (harness) { case "pi": return run(); }', "src/commands/spawn.ts")).toContain("environment identity");
  });

  test("flags method-presence capability checks", () => {
    expect(checkEnvironmentCapabilityLine('  if (typeof backend.zoom === "function") return backend.zoom(target);', "src/commands/panes.ts")).toContain("method-presence");
    expect(checkEnvironmentCapabilityLine("  if (backend.sendKeys) return backend.sendKeys(target, text);", "src/commands/control.ts")).toContain("method-presence");
    expect(checkEnvironmentCapabilityLine('  if ("zoom" in provider) return provider.zoom(target);', "src/commands/panes.ts")).toContain("method-presence");
    expect(checkEnvironmentCapabilityLine("  if (provider.zoom?.()) return focus();", "src/commands/panes.ts")).toContain("method-presence");
  });

  test("allows a branch inside a concrete backend", () => {
    expect(checkEnvironmentCapabilityLine('  if (plexer === "herdr") return focus();', "src/backends/herdr/index.ts")).toBeUndefined();
  });

  // The rule is not "a checker exists", it is that NO
  // behaviour in the tree branches on a plexer or harness id and NONE checks
  // whether a method exists. Every other rule in this file has a clean-tree half;
  // this one had only synthetic fixtures, which is how a rule passes for years
  // while the tree quietly violates it.
  test("passes the clean tree: no file in ANY scanned scope branches on an environment id", () => {
    // Exactly the scopes check-bridge runs this rule over. `src/backends/<plexer>/`
    // is self-exempt inside the checker - a concrete plexer owns its own wire
    // vocabulary - so including it here is deliberate and proves the exemption
    // is the checker's, not this test's.
    const scopes = ["src", "extensions", "packages/web/src"];
    const violations: string[] = [];
    for (const scope of scopes) {
      const root = scope === "packages/web/src" ? monorepoRoot : repoRoot;
      for (const file of sourceFilesUnder(root, scope)) {
        const relPath = file.replace(/\\/g, "/");
        const lines = scope === "packages/web/src" ? readWebRepoLines(file) : readRepoLines(file);
        for (let index = 0; index < lines.length; index++) {
          const reason = checkEnvironmentCapabilityLine(lines[index]!, relPath);
          if (reason) violations.push(`${relPath}:${index + 1}: ${lines[index]!.trim()}`);
        }
      }
    }
    expect(violations).toEqual([]);
  });

  test("the core-scope allowlist is EMPTY, so no line holds a standing exemption", () => {
    // A per-line exemption never fails, so nothing ever tells you it stopped
    // being needed. The allowlist exists as a mechanism and is deliberately unused.
    expect([...CORE_SCOPE_ALLOWLIST.keys()]).toEqual([]);
  });

  test("allows capability-driven code", () => {
    expect(checkEnvironmentCapabilityLine("  if (capabilities.canSendKeys) return sendKeys(target, text);", "src/commands/control.ts")).toBeUndefined();
  });
});

describe("10.7 leases and provenance stay in separate columns (checkLeaseProvenanceLine)", () => {
  test("flags INSERT and UPDATE SQL that welds a lease holder into spawned_by", () => {
    const bad = [
      'db.run(sql`INSERT INTO agents (id, spawned_by, root_agent_id) SELECT agent_id, orch_id, agent_id FROM agent_leases`);',
      'db.run(sql`UPDATE agents SET spawned_by = orchId WHERE id = ${id}`);',
      'db.run(sql`INSERT INTO agent_leases (agent_id, spawner, since) VALUES (${agentId}, ${spawner}, ${since})`);',
    ];
    for (const line of bad) expect(checkLeaseProvenanceLine(line, "src/store/lease-rows.ts")).toContain("lease and provenance");
  });

  test("flags lease row types carrying a provenance field", () => {
    const line = "interface LeaseRow { agent_id: string; spawner: string; since: number; }";
    expect(checkLeaseProvenanceLine(line, "src/store/lease-rows.ts")).toContain("lease row");
  });

  test("allows separate lease and provenance rows", () => {
    const clean = [
      'db.run(sql`INSERT INTO agent_leases (agent_id, orch_id, since) VALUES (${agentId}, ${orchId}, ${since})`);',
      "interface LeaseRow { agent_id: string; orch_id: string; since: number; }",
      'db.run(sql`INSERT INTO agents (id, spawned_by, root_agent_id) VALUES (${id}, ${spawnedBy}, ${root})`);',
    ];
    for (const line of clean) expect(checkLeaseProvenanceLine(line, "src/store/lease-rows.ts")).toBeUndefined();
  });

  test("passes the clean tree: no source line crosses lease and provenance columns", () => {
    const offenders: string[] = [];
    for (const relPath of sourceFilesUnder(repoRoot, "src")) {
      readRepoLines(relPath).forEach((line, index) => {
        if (checkLeaseProvenanceLine(line, relPath)) offenders.push(`${relPath}:${index + 1}`);
      });
    }
    expect(offenders).toEqual([]);
  });
});

// The closed plexer-id set has to be spelled once so nothing else has to. That
// one line is the whole exemption: a file that writes an id any other way is
// still hard-coding a plexer, which is what this rule exists to stop.
describe("launch env reads stay in identity/launch.ts (checkLaunchEnvLine)", () => {
  test("flags a launch env read outside launch.ts with the file and constant named", () => {
    const reason = checkLaunchEnvLine(`const key = process.env.${LAUNCH_ENV};`, "src/commands/spawn.ts");
    expect(reason).toContain("src/identity/launch.ts");
    expect(reason).toContain("LAUNCH_ENV");
  });

  test("allows the launch env read inside identity/launch.ts", () => {
    expect(checkLaunchEnvLine(`const key = process.env.${LAUNCH_ENV};`, "src/identity/launch.ts")).toBeUndefined();
  });

  test("flags a bare launch env name literal outside launch.ts", () => {
    const reason = checkLaunchEnvLine(`const name = "${LAUNCH_ENV}";`, "src/commands/spawn.ts");
    expect(reason).toContain("src/identity/launch.ts");
    expect(reason).toContain("LAUNCH_ENV");
  });

  test("flags a comment mentioning the launch env name outside launch.ts", () => {
    expect(checkLaunchEnvLine(`// ${LAUNCH_ENV} is absent for humans`, "src/commands/spawn.ts")).toContain("LAUNCH_ENV");
  });
});

describe("an integration is named only in its own code", () => {
  const CORE = "src/daemon/server/fleet-rows.ts";

  test("every spelling fails in core: literal, key, identifier, type, constant, comment", () => {
    for (const line of [
      'const id = "herdr";',
      "  tmux: { docsUrl: url },",
      "const sink = HERDR_SINK_ID;",
      "export interface HerdrPane {",
      "function readOrcaTerminal() {}",
      "// the pi bridge reports it",
      "/** Plexer id: herdr, tmux. */",
    ]) expect(checkIntegrationNameLine(line, CORE)).toBeDefined();
  });

  test("help pages are core", () => {
    expect(checkIntegrationNameLine("    orch setup --harness claude", "help/setup.md")).toBe('"claude" names an integration outside its own code');
  });

  test("a word that only contains a name passes; a hyphen still splits words", () => {
    expect(checkIntegrationNameLine("const pipeline = spinner;", CORE)).toBeUndefined();
    expect(checkIntegrationNameLine("const omphalos = 1;", CORE)).toBeUndefined();
    expect(checkIntegrationNameLine("an orca-like pane", CORE)).toBe('"orca" names an integration outside its own code');
  });

  test("citing the rule file names no harness", () => {
    expect(checkIntegrationNameLine("// CLAUDE.md Rule 9 forbids it.", CORE)).toBeUndefined();
  });

  test("an integration's own code names itself and its own kind", () => {
    expect(checkIntegrationNameLine('const id = "herdr"; // unlike tmux', "src/backends/herdr/index.ts")).toBeUndefined();
    expect(checkIntegrationNameLine("import { seat } from '../pi/seat/index.ts';", "extensions/omp/index.ts")).toBeUndefined();
    expect(checkIntegrationNameLine("const kind = codexKind;", "src/adapters/claude-hooks.ts")).toBeUndefined();
  });

  test("an integration's own code names no integration of the other kind", () => {
    expect(checkIntegrationNameLine("const kind = piKind;", "src/backends/tmux/index.ts")).toBe('"pi" names an integration outside its own code');
    expect(checkIntegrationNameLine('const id = "herdr";', "extensions/pi/bridge.ts")).toBe('"herdr" names an integration outside its own code');
  });

  test("the id sets are spelled once each, in their own definition line", () => {
    const backends = readRepoLines("src/types/backend.ts");
    const adapters = readRepoLines("src/types/adapter.ts");
    const definitions = [...backends, ...adapters].filter((line) => /^export const (?:PLEXER_IDS|ADAPTER_IDS) = \[/.test(line.trim()));
    expect(definitions).toHaveLength(2);
    for (const line of definitions) {
      expect(checkIntegrationNameLine(line, "src/types/backend.ts")).toBeUndefined();
      expect(checkIntegrationNameLine(line, CORE)).toBeDefined();
    }
  });
});
