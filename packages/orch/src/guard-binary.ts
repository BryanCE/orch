// orch-guard ships inside orch: the build puts one binary per platform in dist/guard/, and both
// orchd and the CLI run the one built for this machine. ORCH_GUARD_BINARY names another build,
// as the tests and the laws name the one cargo builds.
import { join } from "node:path";
import type { OrchDir } from "./types/core.ts";
import { packageRoot } from "./util.ts";

/** The orch-guard orch runs: $ORCH_GUARD_BINARY, else the one orch ships for this platform. */
export function guardBinary(): string {
  const named = process.env.ORCH_GUARD_BINARY;
  if (named !== undefined && named !== "") return named;
  const suffix = process.platform === "win32" ? ".exe" : "";
  return join(packageRoot(), "dist", "guard", `orch-guard-${process.platform}-${process.arch}${suffix}`);
}

/** The folder orch-guard keeps its history and the pin signer's sealed key in, for this orch dir. */
export function guardDir(orchDir: OrchDir): string {
  return join(orchDir, "guard");
}

/** The environment orch runs orch-guard in: this one, with orch-guard's folder set to this orch dir's. */
export function guardEnv(orchDir: OrchDir): NodeJS.ProcessEnv {
  return { ...process.env, ORCH_GUARD_DIR: guardDir(orchDir) };
}
