// garm ships inside orch: build it for every platform orch carries it for, into dist/garm/,
// named as src/grants/garm/binary.ts looks it up. Under WSL, the Linux build reaches the TPM and Windows
// Hello through the Windows build beside it (WINDOWS_EXE in packages/garm/src/signer.rs).
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const PACKAGE_ROOT = join(import.meta.dirname, "..");
const CRATE = join(PACKAGE_ROOT, "..", "garm");
const OUT = join(PACKAGE_ROOT, "dist", "garm");

/** Each Rust target orch ships, the binary cargo builds for it, and the name node's
 *  `${process.platform}-${process.arch}` gives it. */
const TARGETS: readonly { readonly rust: string; readonly built: string; readonly shipped: string }[] = [
  { rust: "x86_64-unknown-linux-gnu", built: "garm", shipped: "garm-linux-x64" },
  { rust: "x86_64-pc-windows-gnu", built: "garm.exe", shipped: "garm-win32-x64.exe" },
];

mkdirSync(OUT, { recursive: true });
for (const target of TARGETS) {
  execFileSync("cargo", ["zigbuild", "--quiet", "--release", "--target", target.rust], { cwd: CRATE, stdio: "inherit" });
  copyFileSync(join(CRATE, "target", target.rust, "release", target.built), join(OUT, target.shipped));
  process.stdout.write(`build-garm: dist/garm/${target.shipped}\n`);
}
