// garm ships inside orch: the build puts one binary per platform in dist/garm/, and both
// orchd and the CLI run the one built for this machine. ORCH_GARM_BINARY names another build,
// as the tests and the laws name the one cargo builds.
/** One start of garm: the program, its arguments, what goes on its stdin, and its environment. */
export interface GarmCommand {
  readonly binary: string;
  readonly args: readonly string[];
  readonly input: string;
  readonly env: NodeJS.ProcessEnv;
}

/** How one run of garm ended: it never started, or it exited with what it printed. */
export type GarmExit =
  | { readonly kind: "unstarted"; readonly message: string }
  | { readonly kind: "exited"; readonly status: number | null; readonly stdout: string; readonly stderr: string };

/** Starts garm and waits for it. */
export type GarmRunner = (command: GarmCommand) => GarmExit;

import { join } from "node:path";
import type { OrchDir } from "../../types/core.ts";
import type { Machine } from "../../machine.ts";
import { packageRoot } from "../../util.ts";

/** The file a program named `base` is on this platform: Windows names it with `.exe`. */
export function executableName(base: string): string {
  return process.platform === "win32" ? `${base}.exe` : base;
}

/** The garm orch runs: $ORCH_GARM_BINARY, else the one orch ships for this platform. */
export function garmBinary(getenv: Machine["getenv"]): string {
  const named = getenv("ORCH_GARM_BINARY");
  if (named !== undefined && named !== "") return named;
  return join(packageRoot(), "dist", "garm", executableName(`garm-${process.platform}-${process.arch}`));
}

/** The folder garm keeps its history and the pin signer's sealed key in, for this orch dir. */
export function garmDir(orchDir: OrchDir): string {
  return join(orchDir, "garm");
}

/** The environment orch runs garm in: this one, with garm's folder set to this orch dir's. */
export function garmEnv(orchDir: OrchDir, environ: Machine["environ"]): NodeJS.ProcessEnv {
  return { ...environ(), GARM_DIR: garmDir(orchDir) };
}
