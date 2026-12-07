/** The garm crate orch builds, and the folder cargo writes its builds to. Cargo owns that folder:
 *  CARGO_TARGET_DIR or a cargo config can move it, so only cargo names it. */
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { z } from "zod";

export const GARM_CRATE = join(import.meta.dirname, "..", "..", "garm");

const CARGO_METADATA = z.object({ target_directory: z.string() });

export function cargoTargetDir(): string {
  const metadata = execFileSync("cargo", ["metadata", "--format-version", "1", "--no-deps"], { cwd: GARM_CRATE, encoding: "utf8" });
  return CARGO_METADATA.parse(JSON.parse(metadata)).target_directory;
}
