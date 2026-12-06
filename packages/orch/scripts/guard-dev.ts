/** The orch-guard that tests and laws run: the debug build in packages/guard, built on demand so
 *  it matches the source, unless ORCH_GUARD_BINARY already names one. */
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const guardPackage = join(import.meta.dirname, "..", "..", "guard");

export function useDevGuard(): void {
  if (process.env.ORCH_GUARD_BINARY !== undefined) return;
  execFileSync("cargo", ["build", "--quiet", "--bin", "orch-guard", "--manifest-path", join(guardPackage, "Cargo.toml")], { stdio: "inherit" });
  process.env.ORCH_GUARD_BINARY = join(guardPackage, "target", "debug", "orch-guard");
}
