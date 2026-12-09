/** The garm that tests and laws run: the debug build in packages/garm, built on demand so
 *  it matches the source, unless ORCH_GARM_BINARY already names one. */
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { cargoTargetDir, GARM_CRATE } from "./garm-crate.ts";
import { executableName } from "../src/grants/garm/binary.ts";

export function useDevGarm(): void {
  // garm keeps each history's key and mark in its keep: a temp one for this run, gone at exit.
  if (process.env.GARM_KEEP === undefined) {
    const keep = mkdtempSync(join(tmpdir(), "orch-garm-keep-"));
    process.env.GARM_KEEP = keep;
    process.on("exit", () => rmSync(keep, { recursive: true, force: true }));
  }
  if (process.env.ORCH_GARM_BINARY !== undefined) return;
  execFileSync("cargo", ["build", "--quiet", "--bin", "garm", "--manifest-path", join(GARM_CRATE, "Cargo.toml")], { stdio: "inherit" });
  process.env.ORCH_GARM_BINARY = join(cargoTargetDir(), "debug", executableName("garm"));
}
