// garm ships inside orch: build it for every platform orch carries it for, into dist/garm/,
// named as src/grants/garm/binary.ts looks it up. Under WSL, the Linux build reaches the TPM and Windows
// Hello through the Windows build beside it (WINDOWS_EXE in packages/garm/src/signer.rs).
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import { cargoTargetDir, GARM_CRATE } from "./garm-crate.ts";

const OUT = join(import.meta.dirname, "..", "dist", "garm");

/** Each Rust target orch ships, the binary cargo builds for it, and the name node's
 *  `${process.platform}-${process.arch}` gives it. */
const TARGETS: readonly { readonly rust: string; readonly built: string; readonly shipped: string }[] = [
  { rust: "x86_64-unknown-linux-gnu", built: "garm", shipped: "garm-linux-x64" },
  { rust: "x86_64-pc-windows-gnu", built: "garm.exe", shipped: "garm-win32-x64.exe" },
];

/** The cross-compiler, run from uv's cache: cargo-zigbuild, and the zig it finds as the ziglang
 *  module of the python3 that `uv run` puts first on PATH. Nothing is installed. */
const ZIGBUILD = ["run", "--no-project", "--with", "cargo-zigbuild", "--with", "ziglang", "--", "cargo", "zigbuild"];

execFileSync("rustup", ["target", "add", ...TARGETS.map((target) => target.rust)], { stdio: "inherit" });
mkdirSync(OUT, { recursive: true });
const builds = cargoTargetDir();
for (const target of TARGETS) {
  execFileSync("uv", [...ZIGBUILD, "--quiet", "--release", "--target", target.rust], { cwd: GARM_CRATE, stdio: "inherit" });
  copyFileSync(join(builds, target.rust, "release", target.built), join(OUT, target.shipped));
  process.stdout.write(`build-garm: dist/garm/${target.shipped}\n`);
}
