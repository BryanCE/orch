// The Go port ships inside orch: build every command of packages/orch-go into dist/bin/, each named
// `<command>-go` so it sits beside the TypeScript build, and stamped with this package's name and
// version. internal/util/binaries.go finds one Go binary from another by that shared suffix.
import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { packageManifest } from "../src/util.ts";

const GO_MODULE = join(import.meta.dirname, "..", "..", "orch-go");
const OUT = join(import.meta.dirname, "..", "dist", "bin");
/** The Go package whose `PackageName` and `PackageVersion` the linker sets. */
const STAMP = "github.com/BryanCE/orch/packages/orch-go/internal/buildstamp";
/** The commands under cmd/ that write generated code and are no part of an install. */
const BUILD_TOOLS: ReadonlySet<string> = new Set(["apigen"]);
const SUFFIX = process.platform === "win32" ? "-go.exe" : "-go";

const { name, version } = packageManifest();
const commands = readdirSync(join(GO_MODULE, "cmd"), { withFileTypes: true })
  .filter((entry) => entry.isDirectory() && !BUILD_TOOLS.has(entry.name))
  .map((entry) => entry.name)
  .sort();

mkdirSync(OUT, { recursive: true });
for (const command of commands) {
  const built = join(OUT, `${command}${SUFFIX}`);
  execFileSync("go", [
    "build",
    "-ldflags", `-X ${STAMP}.PackageName=${name} -X ${STAMP}.PackageVersion=${version}`,
    "-o", built,
    `./cmd/${command}`,
  ], { cwd: GO_MODULE, stdio: "inherit" });
  process.stdout.write(`build-go: dist/bin/${command}${SUFFIX}\n`);
}
