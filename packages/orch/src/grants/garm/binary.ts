// garm ships inside orch: the build puts one binary per platform in dist/garm/, and both
// orchd and the CLI run the one built for this machine. ORCH_GARM_BINARY names another build,
// as the tests and the laws name the one cargo builds.
import { join } from "node:path";
import type { OrchDir } from "../../types/core.ts";
import { packageRoot } from "../../util.ts";

/** The garm orch runs: $ORCH_GARM_BINARY, else the one orch ships for this platform. */
export function garmBinary(): string {
  const named = process.env.ORCH_GARM_BINARY;
  if (named !== undefined && named !== "") return named;
  const suffix = process.platform === "win32" ? ".exe" : "";
  return join(packageRoot(), "dist", "garm", `garm-${process.platform}-${process.arch}${suffix}`);
}

/** The folder garm keeps its history and the pin signer's sealed key in, for this orch dir. */
export function garmDir(orchDir: OrchDir): string {
  return join(orchDir, "garm");
}

/** The environment orch runs garm in: this one, with garm's folder set to this orch dir's. */
export function garmEnv(orchDir: OrchDir): NodeJS.ProcessEnv {
  return { ...process.env, GARM_DIR: garmDir(orchDir) };
}
