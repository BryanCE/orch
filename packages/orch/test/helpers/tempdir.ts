import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { closeAllStores } from "../../src/store/connection.ts";
import { flushPresenceHistory } from "../../src/presence/history.ts";
import { provenDaemonPid } from "../../src/daemon/client/process.ts";
import { orchDirAt } from "../../src/orch-dir.ts";
import type { OrchDir } from "../../src/types/core.ts";

const undeleted: string[] = [];

/** A fresh temp directory minted as an orch dir. The one way a test gets an OrchDir:
 *  `mkdtempSync` alone yields a string, which nothing taking the orch dir accepts. */
export function tempOrchDir(prefix: string): OrchDir {
  return orchDirAt(mkdtempSync(join(tmpdir(), prefix)));
}

/** A throwaway git repository with one commit. The ONLY cwd a test may hand a
 *  `--worktree` spawn: a worktree or a branch made here can never land in the checkout. */
export function tempGitRepo(prefix: string): string {
  const repo = mkdtempSync(join(tmpdir(), prefix));
  const git = (...args: string[]): void => { execFileSync("git", ["-C", repo, ...args], { stdio: "ignore" }); };
  git("init", "-q", "-b", "main");
  git("-c", "user.name=orch-test", "-c", "user.email=orch-test@localhost", "commit", "-q", "--allow-empty", "-m", "root");
  return repo;
}

/** Kill the detached orchd a CLI-driven test auto-started under this dir; a live daemon holds
 *  the dir's orch.db open. Only a PROVEN owner is signalled — fixtures seed locks naming this
 *  very test runner's pid, and a start-token match is what no seeded record can fake. */
function killTempDirDaemon(dir: string): void {
  // Any temp dir a test removes MAY have been used as an orch dir; a dir that never was
  // one simply holds no lock. The mint here is that "maybe", not a claim about the path.
  const pid = provenDaemonPid(orchDirAt(dir), (name) => process.env[name]);
  if (pid === undefined || pid === process.pid) return;
  try { process.kill(pid, "SIGTERM"); } catch {}
}

/** Remove a test's temp dir, or set it aside for the sweep. Windows keeps a directory locked
 *  until every handle inside it closes, and no test's verdict depends on whether that happened
 *  before the next test started. */
export function removeTempDir(dir: string): void {
  flushPresenceHistory();
  closeAllStores();
  killTempDirDaemon(dir);
  try {
    rmSync(dir, { recursive: true, force: true });
  } catch {
    undeleted.push(dir);
  }
}

/** Delete what the per-test removal could not, once the suite has stopped writing. */
function sweepTempDirs(): void {
  for (const dir of undeleted.splice(0)) {
    try { rmSync(dir, { recursive: true, force: true }); } catch {}
  }
}

process.once("exit", sweepTempDirs);
